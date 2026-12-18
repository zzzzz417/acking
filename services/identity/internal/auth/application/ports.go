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
	// DisableUser atomically disables the user and increments its tokens version.
	// No match returns domain.ErrUserNotFound; an already-disabled user returns domain.ErrUserAlreadyDisabled.
	DisableUser(ctx context.Context, id int64) (int64, error)
	// IncrementTokensVersion increments the user's tokens version for forced logout.
	// No match returns domain.ErrUserNotFound.
	IncrementTokensVersion(ctx context.Context, id int64) (int64, error)
	// EnableUser enables a disabled user and increments its tokens version.
	EnableUser(ctx context.Context, id int64) (int64, error)
	// SetUserRole changes a non-root user's role and increments its tokens version.
	SetUserRole(ctx context.Context, id int64, role int8) (int64, error)
	// ListAdminUsers returns a page matching filter and optionally hides root accounts.
	ListAdminUsers(ctx context.Context, filter domain.AdminUserFilter, hideRoot bool) ([]domain.AdminUserSummary, int64, error)
	// CheckExistByEmail counts non-deleted users with the supplied email address.
	CheckExistByEmail(ctx context.Context, email string) (int64, error)
	// UpdateUserName updates the display name of a non-deleted user and returns the updated record.
	UpdateUserName(ctx context.Context, id int64, userName string) (*domain.User, error)
	// UpdatePassword replaces the user's password hash and increments its tokens version.
	UpdatePassword(ctx context.Context, id int64, passwordHash string) (int64, error)
	// UpdateEmail replaces the user's email address and increments its tokens version.
	UpdateEmail(ctx context.Context, id int64, newEmail string) (int64, error)
}

// clientService defines the client lookups required by authentication.
type clientService interface {
	// LoginCheck returns the active registration matching clientID and redirectURI under an
	// active client; no match returns domain.ErrClientNotSupported.
	LoginCheck(ctx context.Context, clientID string, redirectURI string) (*domain.ClientRedirectUri, error)
	// FindByClientID returns the non-deleted client regardless of status;
	// no match returns domain.ErrClientNotSupported.
	FindByClientID(ctx context.Context, clientID string) (*domain.Client, error)
	// ListAdminClients returns all clients and their active redirect URI registrations.
	ListAdminClients(ctx context.Context) ([]domain.AdminClient, error)
	// GetAdminClient returns one client and all of its non-deleted redirect URI registrations.
	GetAdminClient(ctx context.Context, clientID string) (*domain.AdminClient, error)
	// CreateAdminClient creates the client and redirect URI registrations in one transaction.
	CreateAdminClient(ctx context.Context, client *domain.Client, uris []domain.ClientRedirectUri) error
	// SetAdminClientStatus sets a client's active or disabled status.
	SetAdminClientStatus(ctx context.Context, clientID string, status int8) error
	// RotateAdminClientSecret replaces the persisted client secret digest.
	RotateAdminClientSecret(ctx context.Context, clientID string, secretHash string) error
	// AddAdminRedirectURI inserts or reactivates an exact redirect URI for clientID.
	AddAdminRedirectURI(ctx context.Context, clientID string, uri *domain.ClientRedirectUri) error
	// UpdateAdminRedirectURI updates fields on a non-deleted redirect URI under clientID.
	UpdateAdminRedirectURI(ctx context.Context, clientID string, uriID int64, updates map[string]any) (*domain.ClientRedirectUri, error)
	// DeleteAdminRedirectURI soft-deletes uriID under clientID.
	DeleteAdminRedirectURI(ctx context.Context, clientID string, uriID int64) error
}

// auditWriter stores and queries redacted audit events for administrative mutations.
type auditWriter interface {
	// Create persists one audit event.
	Create(ctx context.Context, event *domain.AdminAuditRecord) error
	// List returns a filtered page of audit events ordered newest first and the total count.
	List(ctx context.Context, filter domain.AdminAuditFilter) ([]domain.AdminAuditRecord, int64, error)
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
	// DeleteSession removes the session record; a missing session is not an error.
	DeleteSession(c context.Context, session string) error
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
	// DeleteRefreshToken removes the refresh-token record; a missing token is not an error.
	DeleteRefreshToken(c context.Context, refreshToken string) error
}

// tokenSigner issues and verifies signed access tokens.
type tokenSigner interface {
	// SignAccessToken returns a signed access token for subject and audience that expires after ttl.
	SignAccessToken(subject string, audience string, ttl time.Duration) (string, error)
	// VerifyAccessToken validates tokenString and returns its subject and first audience.
	VerifyAccessToken(tokenString string) (string, string, error)
}
