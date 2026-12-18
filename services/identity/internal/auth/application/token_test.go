package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	authredis "github.com/zzzz417/acking/services/identity/internal/auth/infrastructure/redis"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/identity/internal/platform/jwtx"
	"github.com/zzzz417/acking/services/pkg/utils"
	"go.uber.org/zap"
)

const (
	testClientID     = "client-a"
	testClientSecret = "client-a-secret"
	testRedirectURI  = "https://a.example.com/callback"
	testEmail        = "user@example.com"
	testAdminEmail   = "admin@example.com"
	testAdmin2Email  = "admin2@example.com"
	testPassword     = "correct horse"
)

type fakeUsers struct {
	byID map[int64]*domain.User
}

func (f *fakeUsers) CreateUser(context.Context, *domain.User) error { return nil }
func (f *fakeUsers) CheckExistByEmail(_ context.Context, email string) (int64, error) {
	var cnt int64
	for _, u := range f.byID {
		if u.Email == email {
			cnt++
		}
	}
	return cnt, nil
}
func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range f.byID {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrUserNotFound
}
func (f *fakeUsers) DisableUser(_ context.Context, id int64) (int64, error) {
	u, ok := f.byID[id]
	if !ok {
		return 0, domain.ErrUserNotFound
	}
	if u.Status != StatusActive {
		return 0, domain.ErrUserAlreadyDisabled
	}
	u.Status = StatusDisabled
	u.TokensVersion++
	return u.TokensVersion, nil
}
func (f *fakeUsers) IncrementTokensVersion(_ context.Context, id int64) (int64, error) {
	u, ok := f.byID[id]
	if !ok {
		return 0, domain.ErrUserNotFound
	}
	u.TokensVersion++
	return u.TokensVersion, nil
}
func (f *fakeUsers) FindByID(_ context.Context, id int64) (*domain.User, error) {
	if u, ok := f.byID[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, domain.ErrUserNotFound
}

type fakeClients struct {
	client   domain.Client
	redirect domain.ClientRedirectUri
	created  []domain.Client
}

func (f *fakeClients) LoginCheck(_ context.Context, clientID, redirectURI string) (*domain.ClientRedirectUri, error) {
	if clientID != f.redirect.ClientID || redirectURI != f.redirect.RedirectUri || f.client.Status != StatusActive {
		return nil, domain.ErrClientNotSupported
	}
	cp := f.redirect
	return &cp, nil
}
func (f *fakeClients) FindByClientID(_ context.Context, clientID string) (*domain.Client, error) {
	if clientID != f.client.ClientID {
		return nil, domain.ErrClientNotSupported
	}
	cp := f.client
	return &cp, nil
}

type fixture struct {
	svc     *Service
	mr      *miniredis.Miniredis
	rdb     *redis.Client
	users   *fakeUsers
	clients *fakeClients
	audit   *fakeAudit
	codes   *fakeCodes
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	hash, err := utils.BcryptGen(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUsers{byID: map[int64]*domain.User{
		7: {ID: 7, Email: testEmail, UserName: "alice", PasswordHash: hash, Status: StatusActive, Role: RoleSimpleUser, TokensVersion: 1},
		1: {ID: 1, Email: testAdminEmail, UserName: "root", PasswordHash: hash, Status: StatusActive, Role: RoleRootAdmin, TokensVersion: 1},
		3: {ID: 3, Email: testAdmin2Email, UserName: "admin", PasswordHash: hash, Status: StatusActive, Role: RoleAdmin, TokensVersion: 1},
	}}
	clients := &fakeClients{
		client: domain.Client{ID: 1, ClientID: testClientID, ClientSecretHash: utils.SHA256Hex(testClientSecret), Status: StatusActive},
		redirect: domain.ClientRedirectUri{
			ID: 10, ClientID: testClientID, ClientRecordID: 1, RedirectUri: testRedirectURI, Status: StatusActive,
			AccessTokenExpireSec: 600, RefreshTokenExpireSec: 3600,
		},
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jwtx.NewSigner(key, "https://issuer.test")
	if err != nil {
		t.Fatal(err)
	}

	cfg := &config.Server{VerifyCodeSize: 6, SessionTimeout: 2 * time.Hour, AuthCodeTimeout: 15 * time.Second}
	store := authredis.NewStore(rdb, "identity", time.Minute)
	audit := &fakeAudit{}
	codes := &fakeCodes{}
	svc := NewService(codes, store, users, clients, signer, audit, cfg, nil, zap.NewNop())
	return &fixture{svc: svc, mr: mr, rdb: rdb, users: users, clients: clients, audit: audit, codes: codes}
}

func (f *fixture) login(t *testing.T) *domain.LoginGrant {
	t.Helper()
	return f.loginAs(t, testEmail)
}

func (f *fixture) loginAs(t *testing.T, email string) *domain.LoginGrant {
	t.Helper()
	grant, err := f.svc.LoginWithPassword(context.Background(), &domain.LoginWithPasswordRequest{
		Identifier: email, IdentifierType: TypeEmail, Password: testPassword,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return grant
}

func (f *fixture) exchange(code string) (*domain.ExchangeAuthCodeResponse, error) {
	return f.svc.ExchangeAuthCode(context.Background(), &domain.ExchangeAuthCodeRequest{
		AuthCode: code, ClientID: testClientID, ClientSecret: testClientSecret, RedirectURI: testRedirectURI,
	})
}

func (f *fixture) refresh(token string) (*domain.RefreshAccessTokenResponse, error) {
	return f.svc.RefreshAccessToken(context.Background(), &domain.RefreshAccessTokenRequest{
		ClientID: testClientID, ClientSecret: testClientSecret, RefreshToken: token,
	})
}

func TestFullFlow(t *testing.T) {
	f := newFixture(t)
	grant := f.login(t)
	if grant.AuthCode == "" || grant.Session == "" || grant.RedirectURI != testRedirectURI {
		t.Fatalf("incomplete grant: %+v", grant)
	}

	// The tokens version must outlive the longest session or refresh token.
	ttl := f.mr.TTL("identity://tokens_version://7")
	if ttl < 2*time.Hour {
		t.Fatalf("tokens_version TTL %v shorter than session TTL", ttl)
	}
	// The raw session token must not appear in any key.
	for _, k := range f.mr.Keys() {
		if k == "identity://session://"+grant.Session {
			t.Fatal("session stored under raw token")
		}
	}

	tokens, err := f.exchange(grant.AuthCode)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" || tokens.UserID != 7 || tokens.TokenType != TokenTypeBearer {
		t.Fatalf("unexpected exchange response: %+v", tokens)
	}

	refreshed, err := f.refresh(tokens.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshed.AccessToken == "" || refreshed.ExpiresIn != 600 {
		t.Fatalf("unexpected refresh response: %+v", refreshed)
	}
}

func TestAuthCodeIsSingleUse(t *testing.T) {
	f := newFixture(t)
	grant := f.login(t)
	if _, err := f.exchange(grant.AuthCode); err != nil {
		t.Fatal(err)
	}
	if _, err := f.exchange(grant.AuthCode); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("reused code: want ErrInvalidGrant, got %v", err)
	}
}

func TestAuthCodeExpires(t *testing.T) {
	f := newFixture(t)
	grant := f.login(t)
	f.mr.FastForward(16 * time.Second)
	if _, err := f.exchange(grant.AuthCode); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("expired code: want ErrInvalidGrant, got %v", err)
	}
}

func TestExchangeRejectsWrongSecretWithoutConsumingCode(t *testing.T) {
	f := newFixture(t)
	grant := f.login(t)
	_, err := f.svc.ExchangeAuthCode(context.Background(), &domain.ExchangeAuthCodeRequest{
		AuthCode: grant.AuthCode, ClientID: testClientID, ClientSecret: "wrong", RedirectURI: testRedirectURI,
	})
	if !errors.Is(err, domain.ErrInvalidClient) {
		t.Fatalf("want ErrInvalidClient, got %v", err)
	}
	if _, err := f.exchange(grant.AuthCode); err != nil {
		t.Fatalf("code should survive a failed client authentication: %v", err)
	}
}

func TestExchangeRejectsRedirectMismatch(t *testing.T) {
	f := newFixture(t)
	grant := f.login(t)
	_, err := f.svc.ExchangeAuthCode(context.Background(), &domain.ExchangeAuthCodeRequest{
		AuthCode: grant.AuthCode, ClientID: testClientID, ClientSecret: testClientSecret, RedirectURI: "https://evil.example.com/cb",
	})
	if !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("want ErrInvalidGrant, got %v", err)
	}
}

func TestDatabaseVersionBumpRevokesRefreshEvenWithStaleCache(t *testing.T) {
	f := newFixture(t)
	tokens, err := f.exchange(f.login(t).AuthCode)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a failed cache write: MySQL moved on, Redis still holds the old version.
	f.users.byID[7].TokensVersion = 2
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("want ErrInvalidGrant after version bump, got %v", err)
	}
	// A fresh login repairs the cache and works under the new version.
	tokens, err = f.exchange(f.login(t).AuthCode)
	if err != nil {
		t.Fatalf("login after bump: %v", err)
	}
	if v, _ := f.mr.Get("identity://tokens_version://7"); v != "2" {
		t.Fatalf("cache not repaired, got %q", v)
	}
	if _, err := f.refresh(tokens.RefreshToken); err != nil {
		t.Fatalf("refresh under new version: %v", err)
	}
}

func TestRefreshReloadsEvictedVersionFromDatabase(t *testing.T) {
	f := newFixture(t)
	tokens, err := f.exchange(f.login(t).AuthCode)
	if err != nil {
		t.Fatal(err)
	}
	f.mr.Del("identity://tokens_version://7")
	if _, err := f.refresh(tokens.RefreshToken); err != nil {
		t.Fatalf("refresh with matching database version: %v", err)
	}

	f.mr.Del("identity://tokens_version://7")
	f.users.byID[7].TokensVersion = 2
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("want ErrInvalidGrant after database version bump, got %v", err)
	}
}

func TestLoginErrors(t *testing.T) {
	f := newFixture(t)
	base := domain.LoginWithPasswordRequest{
		Identifier: testEmail, IdentifierType: TypeEmail, Password: testPassword,
		ClientID: testClientID, RedirectURI: testRedirectURI,
	}
	cases := []struct {
		name   string
		mutate func(*domain.LoginWithPasswordRequest)
		want   error
	}{
		{"wrong password", func(r *domain.LoginWithPasswordRequest) { r.Password = "nope" }, domain.ErrInvalidCredentials},
		{"unknown user", func(r *domain.LoginWithPasswordRequest) { r.Identifier = "x@example.com" }, domain.ErrInvalidCredentials},
		{"unknown redirect", func(r *domain.LoginWithPasswordRequest) { r.RedirectURI = "https://evil.example.com" }, domain.ErrClientNotSupported},
		{"phone", func(r *domain.LoginWithPasswordRequest) { r.IdentifierType = TypePhone }, domain.ErrIdentifierTypeNotSupported},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := base
			tc.mutate(&req)
			if _, err := f.svc.LoginWithPassword(context.Background(), &req); !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}

	f.users.byID[7].Status = StatusDisabled
	if _, err := f.svc.LoginWithPassword(context.Background(), &base); !errors.Is(err, domain.ErrUserDisabled) {
		t.Fatalf("disabled user: want ErrUserDisabled, got %v", err)
	}
}

func (f *fixture) sessionLogin(session string) (*domain.LoginGrant, error) {
	return f.svc.LoginWithSession(context.Background(), session, &domain.LoginWithSessionRequest{
		ClientID: testClientID, RedirectURI: testRedirectURI,
	})
}

func TestLoginWithSession(t *testing.T) {
	f := newFixture(t)
	session := f.login(t).Session

	grant, err := f.sessionLogin(session)
	if err != nil {
		t.Fatalf("session login: %v", err)
	}
	if grant.Session != "" {
		t.Fatal("session login must not issue a new session")
	}
	tokens, err := f.exchange(grant.AuthCode)
	if err != nil || tokens.UserID != 7 {
		t.Fatalf("exchange session-issued code: %+v %v", tokens, err)
	}

	for name, s := range map[string]string{"empty": "", "unknown": "not-a-session"} {
		if _, err := f.sessionLogin(s); !errors.Is(err, domain.ErrInvalidSession) {
			t.Fatalf("%s session: want ErrInvalidSession, got %v", name, err)
		}
	}
	_, err = f.svc.LoginWithSession(context.Background(), session, &domain.LoginWithSessionRequest{
		ClientID: testClientID, RedirectURI: "https://evil.example.com/cb",
	})
	if !errors.Is(err, domain.ErrClientNotSupported) {
		t.Fatalf("bad redirect: want ErrClientNotSupported, got %v", err)
	}
}

func TestSessionExpires(t *testing.T) {
	f := newFixture(t)
	session := f.login(t).Session
	f.mr.FastForward(2*time.Hour + time.Second)
	if _, err := f.sessionLogin(session); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("want ErrInvalidSession, got %v", err)
	}
}

func TestDisableUserRevokesEverything(t *testing.T) {
	f := newFixture(t)
	admin := f.loginAs(t, testAdminEmail).Session
	userGrant := f.login(t)
	tokens, err := f.exchange(userGrant.AuthCode)
	if err != nil {
		t.Fatal(err)
	}
	pendingCode := f.login(t).AuthCode

	if err := f.svc.DisableUser(context.Background(), admin, 7); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if v, _ := f.mr.Get("identity://tokens_version://7"); v != "2" {
		t.Fatalf("redis tokens_version = %q, want 2", v)
	}
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("refresh after disable: want ErrInvalidGrant, got %v", err)
	}
	if _, err := f.exchange(pendingCode); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("pending code after disable: want ErrInvalidGrant, got %v", err)
	}
	if _, err := f.sessionLogin(userGrant.Session); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("session after disable: want ErrInvalidSession, got %v", err)
	}
	if err := f.svc.DisableUser(context.Background(), admin, 7); !errors.Is(err, domain.ErrUserAlreadyDisabled) {
		t.Fatalf("second disable: want ErrUserAlreadyDisabled, got %v", err)
	}
}

func TestDisableUserPermissions(t *testing.T) {
	f := newFixture(t)
	root := f.loginAs(t, testAdminEmail).Session
	admin := f.loginAs(t, testAdmin2Email).Session
	user := f.login(t).Session
	ctx := context.Background()

	cases := []struct {
		name    string
		session string
		target  int64
		want    error
	}{
		{"no session", "", 7, domain.ErrInvalidSession},
		{"regular user", user, 3, domain.ErrForbidden},
		{"self", root, 1, domain.ErrForbidden},
		{"admin disables root", admin, 1, domain.ErrForbidden},
		{"missing target", root, 999, domain.ErrUserNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.svc.DisableUser(ctx, tc.session, tc.target); !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
	if err := f.svc.DisableUser(ctx, root, 3); err != nil {
		t.Fatalf("root disables admin: %v", err)
	}
}

func TestRevokeUserTokens(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	admin := f.loginAs(t, testAdminEmail).Session
	user := f.login(t).Session
	tokens, err := f.exchange(f.login(t).AuthCode)
	if err != nil {
		t.Fatal(err)
	}

	self, err := f.svc.RevokeUserTokens(ctx, admin, 7)
	if err != nil || self {
		t.Fatalf("admin revokes user: self=%v err=%v", self, err)
	}
	if _, err := f.refresh(tokens.RefreshToken); !errors.Is(err, domain.ErrInvalidGrant) {
		t.Fatalf("refresh after revoke: want ErrInvalidGrant, got %v", err)
	}
	if _, err := f.sessionLogin(user); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("session after revoke: want ErrInvalidSession, got %v", err)
	}
	if f.users.byID[7].Status != StatusActive {
		t.Fatal("revoke must not disable the user")
	}

	user = f.login(t).Session
	if _, err := f.svc.RevokeUserTokens(ctx, user, 1); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("user revokes admin: want ErrForbidden, got %v", err)
	}
	self, err = f.svc.RevokeUserTokens(ctx, user, 7)
	if err != nil || !self {
		t.Fatalf("self revoke: self=%v err=%v", self, err)
	}
	if _, err := f.sessionLogin(user); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("own session after self revoke: want ErrInvalidSession, got %v", err)
	}
}
