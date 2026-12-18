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

// TableName returns the user table name used by GORM.
func (u *User) TableName() string {
	return "user"
}
