package service

import (
	"context"
	"time"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
)

// CodeService accepts verification-code email delivery requests.
type CodeService interface {
	// SendCode submits code for delivery to emails; success does not confirm delivery.
	SendCode(c context.Context, emails []string, code string) error
}

// userService defines the user persistence operations required by authentication.
type userService interface {
	// CreateUser persists a user whose identifier, password hash, and initial state are set.
	CreateUser(ctx context.Context, user *domain.User) error
	// FindByEmail retrieves a non-deleted user; no match returns domain.ErrUserNotFound.
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	// FindByID retrieves a non-deleted user; no match returns domain.ErrUserNotFound.
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	// CheckExistByEmail counts non-deleted users with the supplied email address.
	CheckExistByEmail(ctx context.Context, email string) (int64, error)
}

// clientService defines the client lookups required by authentication.
type clientService interface {
	// LoginCheck returns the active registration matching clientID and redirectURI under an
	// active client; no match returns domain.ErrClientNotSupported.
	LoginCheck(ctx context.Context, clientID string, redirectURI string) (*domain.ClientRedirectUri, error)
	// FindByClientID returns the non-deleted client regardless of status;
	// no match returns domain.ErrClientNotSupported.
	FindByClientID(ctx context.Context, clientID string) (*domain.Client, error)
}

// redisStore defines verification records, operation locks, and login token records.
type redisStore interface {
	// SetCode returns whether it creates a record without replacing an existing one.
	SetCode(c context.Context, identifier string, code string, namespace string) (bool, error)
	// UnsetCode removes the record for email and returns the number of records removed.
	UnsetCode(c context.Context, identifier string, namespace string) (int64, error)
	// StoredCode atomically consumes a matching code; an absent or mismatched code returns false, nil.
	StoredCode(c context.Context, identifier string, code string, namespace string) (bool, error)

	// TryLock acquires the per-identifier lock with lockSecret as the holder token; false means it is held.
	TryLock(c context.Context, identifier string, namespace string, lockSecret string, lockTimeout time.Duration) (bool, error)
	// Unlock releases the lock only when lockKey matches the holder token; false means it expired or changed hands.
	Unlock(c context.Context, identifier string, namespace string, lockKey string) (bool, error)

	// InitTokensVersion returns the cached tokens version, storing version when none exists,
	// and extends the record so it lives at least ttl.
	InitTokensVersion(c context.Context, userID int64, version int64, ttl time.Duration) (int64, error)
	// SetTokensVersion overwrites the user's cached tokens version; a positive ttl sets its
	// expiry and a non-positive ttl stores it without expiry.
	SetTokensVersion(c context.Context, userID int64, version int64, ttl time.Duration) error
	// GetSession returns the login session record; a missing or expired session returns nil, false, nil.
	GetSession(c context.Context, session string) (*domain.SessionRecord, bool, error)
	// SetSession stores the session record keyed by the session-token hash for ttl.
	SetSession(c context.Context, session string, record *domain.SessionRecord, ttl time.Duration) error
	// SetAuthCode stores the authorization-code record for ttl.
	SetAuthCode(c context.Context, authCode string, record *domain.AuthCodeRecord, ttl time.Duration) error
	// TakeAuthCode atomically reads and deletes the authorization-code record; a missing code returns nil, false, nil.
	TakeAuthCode(c context.Context, authCode string) (*domain.AuthCodeRecord, bool, error)
	// SetRefreshToken stores the refresh-token record keyed by the token hash for ttl.
	SetRefreshToken(c context.Context, refreshToken string, record *domain.RefreshTokenRecord, ttl time.Duration) error
	// GetRefreshToken returns the refresh-token record without consuming it; a missing token returns nil, false, nil.
	GetRefreshToken(c context.Context, refreshToken string) (*domain.RefreshTokenRecord, bool, error)
}

// tokenSigner issues signed access tokens.
type tokenSigner interface {
	// SignAccessToken returns a signed access token for subject and audience that expires after ttl.
	SignAccessToken(subject string, audience string, ttl time.Duration) (string, error)
}
