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
	// CheckExistByEmail counts non-deleted users with the supplied email address.
	CheckExistByEmail(ctx context.Context, email string) (int64, error)
}

// redisStore defines verification records and operation locks.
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
}
