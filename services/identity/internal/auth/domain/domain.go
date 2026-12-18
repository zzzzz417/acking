package domain

import (
	"time"

	"gorm.io/gorm"
)

// User represents a persisted identity user and supplies its GORM table mapping.
type User struct {
	// ID is the application-assigned user identifier.
	ID int64 `json:"id"`
	// Email is the user's unique registration and verification address.
	Email string `json:"email"`
	// UserName is the user's display name.
	UserName string `json:"user_name"`
	// PasswordHash stores the password digest generated during registration.
	PasswordHash string `json:"password_hash"`
	// Status stores the user state: 1 is active and 2 is disabled.
	Status int8 `json:"status"`
	// Role stores the user role: 1 is root administrator, 2 is regular user, and 3 is administrator.
	Role int8 `json:"role"`
	// TokensVersion is the token-invalidation version; tokens issued under an older version are rejected.
	TokensVersion int64 `json:"-"`

	// CreatedAt records when the database row was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt records the most recent database-row update.
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt marks soft deletion for GORM queries and is omitted from JSON.
	DeletedAt gorm.DeletedAt `json:"-"`
}

// Client represents a persisted authentication client and its token-lifetime settings.
type Client struct {
	// ID is the internal database identifier for the client record.
	ID int64 `json:"id"`
	// ClientID is the public identifier used to select the client.
	ClientID string `json:"client_id"`
	// ClientSecretHash stores a digest of the client's shared secret.
	ClientSecretHash string `json:"client_secret_hash"`
	// Status stores the client state: 1 is active and 2 is disabled.
	Status int8 `json:"status"`

	// CreatedAt records when the database row was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt records the most recent database-row update.
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt marks soft deletion for GORM queries and is omitted from JSON.
	DeletedAt gorm.DeletedAt `json:"-"`
}

// TableName returns the user table name used by GORM.
func (u *User) TableName() string {
	return "user"
}

// TableName returns the client table name used by GORM.
func (c *Client) TableName() string {
	return "client"
}

// ClientRedirectUri represents one redirect URI registered for a client and the token lifetimes
// issued through it.
type ClientRedirectUri struct {
	// ID is the internal database identifier for the registration.
	ID int64 `json:"id" gorm:"column:id"`
	// ClientID is the public client identifier, duplicated from the parent client.
	ClientID string `json:"client_id"`
	// ClientRecordID references the parent client's internal ID.
	ClientRecordID int64 `json:"client_record_id"`
	// RedirectUri is the exact URI the login flow may redirect to.
	RedirectUri string `json:"redirect_uri"`
	// Status stores the registration state: 1 is active and 2 is disabled.
	Status int8 `json:"status"`

	// AccessTokenExpireSec is the access-token lifetime in seconds.
	AccessTokenExpireSec int64 `json:"access_token_expire_sec"`
	// RefreshTokenExpireSec is the refresh-token lifetime in seconds.
	RefreshTokenExpireSec int64 `json:"refresh_token_expire_sec"`

	// CreatedAt records when the database row was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt records the most recent database-row update.
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt marks soft deletion for GORM queries and is omitted from JSON.
	DeletedAt gorm.DeletedAt `json:"-"`
}

// TableName returns the client redirect-URI table name used by GORM.
func (c *ClientRedirectUri) TableName() string {
	return "client_redirect_uri"
}
