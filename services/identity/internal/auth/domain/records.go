package domain

import "time"

// LoginGrant is the result of a successful password login.
// The transport layer writes Session to a cookie and returns AuthCode to the login frontend.
type LoginGrant struct {
	// AuthCode is the one-time authorization code for the client backend.
	AuthCode string
	// RedirectURI is the validated redirect URI the code is bound to.
	RedirectURI string
	// Session is the raw session token; only its hash is stored server-side.
	Session string
	// SessionTTL is the lifetime of the session record and cookie.
	SessionTTL time.Duration
}

// SessionRecord is the server-side state stored for a login session.
type SessionRecord struct {
	// UserID identifies the logged-in user.
	UserID int64 `json:"user_id"`
	// Version is the user's tokens version when the session was created.
	Version int64 `json:"version"`
}

// AuthCodeRecord is the server-side state bound to a one-time authorization code.
type AuthCodeRecord struct {
	// ClientID is the client the code was issued to.
	ClientID string `json:"client_id"`
	// UserID identifies the authenticated user.
	UserID int64 `json:"user_id"`
	// RedirectURI is the redirect URI used at login.
	RedirectURI string `json:"redirect_uri"`
	// AccessTokenExpireSec is the access-token lifetime in seconds copied from the client registration.
	AccessTokenExpireSec int64 `json:"access_token_expire_sec"`
	// RefreshTokenExpireSec is the refresh-token lifetime in seconds copied from the client registration.
	RefreshTokenExpireSec int64 `json:"refresh_token_expire_sec"`
	// Version is the user's tokens version at login.
	Version int64 `json:"version"`
}

// RefreshTokenRecord is the server-side state bound to a refresh token.
type RefreshTokenRecord struct {
	// ClientID is the client the token was issued to.
	ClientID string `json:"client_id"`
	// UserID identifies the token owner.
	UserID int64 `json:"user_id"`
	// AccessTokenExpireSec is the lifetime in seconds of access tokens issued by refreshing.
	AccessTokenExpireSec int64 `json:"access_token_expire_sec"`
	// Version is the user's tokens version when the token was issued.
	Version int64 `json:"version"`
}
