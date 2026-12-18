package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"strconv"
	"time"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"github.com/zzzz417/acking/services/pkg/utils"
)

const (
	// authCodeBytes is the random byte length of an authorization code.
	authCodeBytes = 32
	// sessionBytes is the random byte length of a session token.
	sessionBytes = 32
	// refreshTokenBytes is the random byte length of a refresh token.
	refreshTokenBytes = 32

	// TokenTypeBearer is the token_type returned with every access token.
	TokenTypeBearer = "Bearer"
)

// LoginWithPassword validates the client registration and the user's password, then issues
// a login session and a one-time authorization code bound to the client and redirect URI.
// req must be non-nil and contain the caller-validated login fields.
//
// An unsupported identifier type returns domain.ErrIdentifierTypeNotSupported; an unknown
// client or redirect URI returns domain.ErrClientNotSupported; an unknown identifier or a
// mismatched password returns domain.ErrInvalidCredentials; a disabled user with valid
// credentials returns domain.ErrUserDisabled. Other dependency errors propagate.
//
// On success the tokens-version, session, and authorization-code records exist in Redis.
// The writes are not transactional: a later failure can leave an unused session or
// tokens-version record behind until it expires.
func (s *Service) LoginWithPassword(ctx context.Context, req *domain.LoginWithPasswordRequest) (*domain.LoginGrant, error) {
	// now only allow email, temp
	switch req.IdentifierType {
	case TypeEmail:
	default:
		return nil, domain.ErrIdentifierTypeNotSupported
	}

	clientR, err := s.clients.LoginCheck(ctx, req.ClientID, req.RedirectURI)
	if err != nil {
		return nil, err
	}

	var user *domain.User
	switch req.IdentifierType {
	case TypeEmail:
		user, err = s.users.FindByEmail(ctx, req.Identifier)
	default:
		return nil, domain.ErrIdentifierTypeNotSupported
	}
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if !utils.BcryptVerify(user.PasswordHash, req.Password) {
		return nil, domain.ErrInvalidCredentials
	}
	// Status is checked after the password so a disabled state is only revealed to the owner.
	if user.Status != StatusActive {
		return nil, domain.ErrUserDisabled
	}

	// The cached version must outlive every session and refresh token issued against it.
	refreshTTL := time.Duration(clientR.RefreshTokenExpireSec) * time.Second
	version, err := s.syncTokensVersion(ctx, user, max(s.sessionTTL, refreshTTL))
	if err != nil {
		return nil, err
	}

	session, err := utils.RandToken(sessionBytes)
	if err != nil {
		return nil, err
	}
	sessionRecord := &domain.SessionRecord{
		UserID:  user.ID,
		Version: version,
	}
	if err := s.store.SetSession(ctx, session, sessionRecord, s.sessionTTL); err != nil {
		return nil, err
	}

	authCode, err := s.issueAuthCode(ctx, clientR, user.ID, version)
	if err != nil {
		return nil, err
	}

	return &domain.LoginGrant{
		AuthCode:    authCode,
		RedirectURI: clientR.RedirectUri,
		Session:     session,
		SessionTTL:  s.sessionTTL,
	}, nil
}

// LoginWithSession issues a one-time authorization code for the user who owns an existing
// login session, so a logged-in user is not asked for a password again.
// session is the raw session-cookie value and may be empty; req must be non-nil.
//
// An unknown client or redirect URI returns domain.ErrClientNotSupported; an empty, unknown,
// or expired session, or one whose user is missing, disabled, or has a newer tokens version,
// returns domain.ErrInvalidSession. Other dependency errors propagate.
// The returned grant carries no new session: the existing cookie stays in place.
func (s *Service) LoginWithSession(ctx context.Context, session string, req *domain.LoginWithSessionRequest) (*domain.LoginGrant, error) {
	clientR, err := s.clients.LoginCheck(ctx, req.ClientID, req.RedirectURI)
	if err != nil {
		return nil, err
	}

	user, err := s.resolveSession(ctx, session)
	if err != nil {
		return nil, err
	}

	refreshTTL := time.Duration(clientR.RefreshTokenExpireSec) * time.Second
	version, err := s.syncTokensVersion(ctx, user, max(s.sessionTTL, refreshTTL))
	if err != nil {
		return nil, err
	}

	authCode, err := s.issueAuthCode(ctx, clientR, user.ID, version)
	if err != nil {
		return nil, err
	}
	return &domain.LoginGrant{
		AuthCode:    authCode,
		RedirectURI: clientR.RedirectUri,
	}, nil
}

// issueAuthCode stores a new one-time authorization code bound to the client registration,
// user, and tokens version, and returns the raw code.
func (s *Service) issueAuthCode(ctx context.Context, clientR *domain.ClientRedirectUri, userID int64, version int64) (string, error) {
	authCode, err := utils.RandToken(authCodeBytes)
	if err != nil {
		return "", err
	}
	record := &domain.AuthCodeRecord{
		ClientID:              clientR.ClientID,
		UserID:                userID,
		RedirectURI:           clientR.RedirectUri,
		AccessTokenExpireSec:  clientR.AccessTokenExpireSec,
		RefreshTokenExpireSec: clientR.RefreshTokenExpireSec,
		Version:               version,
	}
	if err := s.store.SetAuthCode(ctx, authCode, record, s.authCodeTTL); err != nil {
		return "", err
	}
	return authCode, nil
}

// ExchangeAuthCode authenticates the client, redeems a one-time authorization code, and
// issues an access token and a refresh token.
// req must be non-nil and contain the caller-validated exchange fields.
//
// Client authentication runs before the code is read, so a wrong secret leaves the code intact;
// once the code is taken, any later failure still invalidates it.
// Failed client authentication returns domain.ErrInvalidClient; an
// unknown, expired, or reused code, a client or redirect-URI mismatch, a revoked tokens
// version, or a missing or disabled user returns domain.ErrInvalidGrant. Other dependency errors propagate.
func (s *Service) ExchangeAuthCode(ctx context.Context, req *domain.ExchangeAuthCodeRequest) (*domain.ExchangeAuthCodeResponse, error) {
	if err := s.authenticateClient(ctx, req.ClientID, req.ClientSecret); err != nil {
		return nil, err
	}

	record, ok, err := s.store.TakeAuthCode(ctx, req.AuthCode)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrInvalidGrant
	}
	if record.ClientID != req.ClientID || record.RedirectURI != req.RedirectURI {
		return nil, domain.ErrInvalidGrant
	}

	refreshTTL := time.Duration(record.RefreshTokenExpireSec) * time.Second
	if err := s.checkGrantUser(ctx, record.UserID, record.Version, refreshTTL); err != nil {
		return nil, err
	}

	accessTTL := time.Duration(record.AccessTokenExpireSec) * time.Second
	accessToken, err := s.signer.SignAccessToken(strconv.FormatInt(record.UserID, 10), record.ClientID, accessTTL)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.RandToken(refreshTokenBytes)
	if err != nil {
		return nil, err
	}
	refreshRecord := &domain.RefreshTokenRecord{
		ClientID:             record.ClientID,
		UserID:               record.UserID,
		AccessTokenExpireSec: record.AccessTokenExpireSec,
		Version:              record.Version,
	}
	if err := s.store.SetRefreshToken(ctx, refreshToken, refreshRecord, refreshTTL); err != nil {
		return nil, err
	}

	return &domain.ExchangeAuthCodeResponse{
		AccessToken:      accessToken,
		TokenType:        TokenTypeBearer,
		ExpiresIn:        record.AccessTokenExpireSec,
		RefreshToken:     refreshToken,
		RefreshExpiresIn: record.RefreshTokenExpireSec,
		UserID:           record.UserID,
	}, nil
}

// RefreshAccessToken authenticates the client and issues a new access token for a valid
// refresh token. The refresh token is not rotated and stays valid until its original expiry.
// req must be non-nil and contain the caller-validated refresh fields.
//
// Failed client authentication returns domain.ErrInvalidClient; an unknown or expired token,
// a token issued to another client, a revoked tokens version, or a missing or disabled user
// returns domain.ErrInvalidGrant. Other dependency errors propagate.
// Every refresh reads the user from MySQL, which stays the source of truth for status and version.
func (s *Service) RefreshAccessToken(ctx context.Context, req *domain.RefreshAccessTokenRequest) (*domain.RefreshAccessTokenResponse, error) {
	if err := s.authenticateClient(ctx, req.ClientID, req.ClientSecret); err != nil {
		return nil, err
	}

	record, ok, err := s.store.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	if !ok || record.ClientID != req.ClientID {
		return nil, domain.ErrInvalidGrant
	}

	if err := s.checkGrantUser(ctx, record.UserID, record.Version, s.sessionTTL); err != nil {
		return nil, err
	}

	accessTTL := time.Duration(record.AccessTokenExpireSec) * time.Second
	accessToken, err := s.signer.SignAccessToken(strconv.FormatInt(record.UserID, 10), record.ClientID, accessTTL)
	if err != nil {
		return nil, err
	}

	return &domain.RefreshAccessTokenResponse{
		AccessToken: accessToken,
		TokenType:   TokenTypeBearer,
		ExpiresIn:   record.AccessTokenExpireSec,
	}, nil
}

// authenticateClient checks that clientID names an active client whose stored secret hash
// matches clientSecret. Every failure returns domain.ErrInvalidClient so callers cannot tell
// unknown clients from wrong secrets; other dependency errors propagate.
func (s *Service) authenticateClient(ctx context.Context, clientID string, clientSecret string) error {
	client, err := s.clients.FindByClientID(ctx, clientID)
	if errors.Is(err, domain.ErrClientNotSupported) {
		return domain.ErrInvalidClient
	}
	if err != nil {
		return err
	}
	if client.Status != StatusActive {
		return domain.ErrInvalidClient
	}
	hash := utils.SHA256Hex(clientSecret)
	if subtle.ConstantTimeCompare([]byte(hash), []byte(client.ClientSecretHash)) != 1 {
		return domain.ErrInvalidClient
	}
	return nil
}

// resolveSession returns the active user who owns session.
// An empty, unknown, or expired session, a missing or disabled user, or a session created
// under an older tokens version returns domain.ErrInvalidSession; other errors propagate.
func (s *Service) resolveSession(ctx context.Context, session string) (*domain.User, error) {
	if session == "" {
		return nil, domain.ErrInvalidSession
	}
	record, ok, err := s.store.GetSession(ctx, session)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrInvalidSession
	}
	user, err := s.users.FindByID(ctx, record.UserID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, domain.ErrInvalidSession
	}
	if err != nil {
		return nil, err
	}
	if user.Status != StatusActive || user.TokensVersion != record.Version {
		return nil, domain.ErrInvalidSession
	}
	return user, nil
}

// checkGrantUser verifies that the grant owner still exists, is active, and has the tokens
// version the grant was issued under, then refreshes the cached version for at least ttl.
// Any mismatch returns domain.ErrInvalidGrant; other dependency errors propagate.
func (s *Service) checkGrantUser(ctx context.Context, userID int64, version int64, ttl time.Duration) error {
	user, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.ErrInvalidGrant
	}
	if err != nil {
		return err
	}
	if user.Status != StatusActive || user.TokensVersion != version {
		return domain.ErrInvalidGrant
	}
	_, err = s.syncTokensVersion(ctx, user, ttl)
	return err
}

// syncTokensVersion makes the Redis tokens-version record equal the MySQL value in user and
// keeps it alive for at least ttl, then returns that value. MySQL is the source of truth:
// a cached value that differs, for example after a failed cache write, is overwritten.
func (s *Service) syncTokensVersion(ctx context.Context, user *domain.User, ttl time.Duration) (int64, error) {
	cached, err := s.store.InitTokensVersion(ctx, user.ID, user.TokensVersion, ttl)
	if err != nil {
		return 0, err
	}
	if cached != user.TokensVersion {
		if err := s.store.SetTokensVersion(ctx, user.ID, user.TokensVersion, ttl); err != nil {
			return 0, err
		}
	}
	return user.TokensVersion, nil
}
