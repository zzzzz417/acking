package authmysql

import (
	"context"
	"errors"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"gorm.io/gorm"
)

// UserRepo reads and inserts identity users through a caller-owned GORM handle.
type UserRepo struct {
	pool *gorm.DB
}

// NewUserRepo borrows pool without validating it or changing connection ownership.
// pool must be non-nil and remain usable for the repository's lifetime.
func NewUserRepo(pool *gorm.DB) *UserRepo {
	return &UserRepo{
		pool: pool,
	}
}

// CreateUser inserts the supplied user's identity, password hash, and initial state.
// user must be non-nil and already contain its ID and password hash.
// The database supplies timestamps; this method does not copy them back into user.
// SQL execution and constraint errors are returned without domain-error translation.
func (u *UserRepo) CreateUser(ctx context.Context, user *domain.User) error {
	var err error
	err = u.pool.WithContext(ctx).Create(user).Error
	return err
}

// FindByEmail returns the first non-deleted user with the supplied email.
// No match returns nil and domain.ErrUserNotFound; other query errors propagate unchanged.
func (u *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user = new(domain.User)
	err := u.pool.WithContext(ctx).Where("email = ?", email).First(user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// FindByID returns the non-deleted user with the supplied ID.
// No match returns nil and domain.ErrUserNotFound; other query errors propagate unchanged.
func (u *UserRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var user = new(domain.User)
	err := u.pool.WithContext(ctx).Where("id = ?", id).First(user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// CheckExistByEmail returns the number of non-deleted users with the supplied email.
// A missing user produces a zero count rather than gorm.ErrRecordNotFound.
func (u *UserRepo) CheckExistByEmail(ctx context.Context, email string) (int64, error) {
	var cnt int64
	err := u.pool.WithContext(ctx).Where("email = ?", email).Model(&domain.User{}).Count(&cnt).Error
	return cnt, err
}
