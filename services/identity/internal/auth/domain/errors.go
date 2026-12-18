package domain

import "errors"

var (
	// ErrServiceNotFound is a reserved sentinel for missing service dependencies.
	ErrServiceNotFound = errors.New("service not found")
	// ErrIdentifierAlreadyRegistered indicates that a non-deleted user already uses the email.
	ErrIdentifierAlreadyRegistered = errors.New("email already registered")
	// ErrIdentifierNotVerified indicates that no matching verification code was consumed.
	ErrIdentifierNotVerified = errors.New("email not verified")
	// ErrVerifyCodeExists indicates that an outstanding code prevented record creation.
	ErrVerifyCodeExists = errors.New("verify code exists")

	// ErrLockContention indicates that another request holds the per-identifier operation lock.
	ErrLockContention = errors.New("lock contention")
	// ErrIdentifierTypeNotSupported indicates an identifier type other than the supported ones.
	ErrIdentifierTypeNotSupported = errors.New("identifier type not supported")
	// ErrClientNotSupported indicates that no active client registration matches the client ID and redirect URI.
	ErrClientNotSupported = errors.New("client not supported")
	// ErrUserNotFound indicates that no non-deleted user matches the lookup.
	ErrUserNotFound = errors.New("user not found")
	// ErrInvalidCredentials indicates an unknown identifier or a mismatched password.
	// Both cases share this error so responses do not reveal which identifiers exist.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrUserDisabled indicates that the credentials are valid but the user is disabled.
	ErrUserDisabled = errors.New("user disabled")
	// ErrInvalidClient indicates that client authentication failed: the client is unknown,
	// disabled, or the client secret does not match.
	ErrInvalidClient = errors.New("invalid client")
	// ErrInvalidGrant indicates that an authorization code or refresh token is unknown, expired,
	// already used, issued to another client or redirect URI, or revoked by a tokens-version change.
	ErrInvalidGrant = errors.New("invalid grant")
	// ErrInvalidSession indicates that a login session is unknown, expired, disabled, or revoked.
	ErrInvalidSession = errors.New("invalid session")
	// ErrForbidden indicates that an authenticated user lacks the required administrator role.
	ErrForbidden = errors.New("forbidden")
	// ErrUserAlreadyDisabled indicates that the target user is already disabled.
	ErrUserAlreadyDisabled = errors.New("user already disabled")
	// ErrUserAlreadyActive indicates that the target user is already active.
	ErrUserAlreadyActive = errors.New("user already active")
	// ErrInvalidAdminFilter indicates an unsupported status or role in a user-listing filter.
	ErrInvalidAdminFilter = errors.New("invalid admin filter")
	// ErrInvalidAdminInput indicates a malformed client ID, redirect URI, or status in an administration request.
	ErrInvalidAdminInput = errors.New("invalid admin input")
	// ErrClientAlreadyExists indicates that a non-deleted or soft-deleted client already uses the client ID.
	ErrClientAlreadyExists = errors.New("client already exists")
	// ErrRedirectURIExists indicates that the exact redirect URI is already registered for a client.
	ErrRedirectURIExists = errors.New("redirect uri already exists")
	// ErrInvalidPassword indicates that a plaintext password fails length constraints (8 to 72 bytes).
	ErrInvalidPassword = errors.New("invalid password")
	// ErrInvalidUserInput indicates a malformed email address or display name in a user request.
	ErrInvalidUserInput = errors.New("invalid user input")
	// ErrInvalidAccessToken indicates a missing, malformed, expired, or untrusted bearer access token,
	// or one whose owner no longer exists or is disabled.
	ErrInvalidAccessToken = errors.New("invalid access token")

	// ErrKVNotExists is a legacy missing-record sentinel; the current store uses false, nil.
	ErrKVNotExists = errors.New("KV does not exists")
	// ErrRedisServiceError classifies Redis failures in the HTTP handler.
	// The current store returns execution errors without adding this sentinel.
	ErrRedisServiceError = errors.New("redis service error")
)
