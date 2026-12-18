package authmysql

import (
	"context"
	"errors"
	"strings"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// userStatusActive mirrors the user.status value for an enabled account.
	userStatusActive int8 = 1
	// userStatusDisabled mirrors the user.status value for a disabled account.
	userStatusDisabled int8 = 2
	// userRoleRoot mirrors the user.role value for a root administrator.
	userRoleRoot int8 = 1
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

// DisableUser atomically changes an active user to disabled and increments tokens_version
// in one transaction, returning the new tokens version.
// It returns domain.ErrUserAlreadyDisabled if the user is already disabled and
// domain.ErrUserNotFound if no non-deleted user matches id; other errors propagate unchanged.
func (u *UserRepo) DisableUser(ctx context.Context, id int64) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.User{}).
			Where("id = ? AND status = ?", id, userStatusActive).
			Updates(map[string]any{
				"status":         userStatusDisabled,
				"tokens_version": gorm.Expr("tokens_version + 1"),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			var existing domain.User
			err := tx.Select("id", "status").Where("id = ?", id).First(&existing).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			}
			if err != nil {
				return err
			}
			return domain.ErrUserAlreadyDisabled
		}
		return tx.Model(&domain.User{}).Select("tokens_version").Where("id = ?", id).Scan(&version).Error
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

// IncrementTokensVersion increments tokens_version for a non-deleted user in one transaction
// and returns the new value. No match returns domain.ErrUserNotFound.
func (u *UserRepo) IncrementTokensVersion(ctx context.Context, id int64) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.User{}).
			Where("id = ?", id).
			Update("tokens_version", gorm.Expr("tokens_version + 1"))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrUserNotFound
		}
		return tx.Model(&domain.User{}).Select("tokens_version").Where("id = ?", id).Scan(&version).Error
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

// EnableUser atomically enables a disabled user and increments tokens_version so old credentials stay revoked.
// It returns domain.ErrUserAlreadyActive when the user is already active and domain.ErrUserNotFound
// when no non-deleted user matches id.
func (u *UserRepo) EnableUser(ctx context.Context, id int64) (int64, error) {
	return u.changeUserStatus(ctx, id, userStatusDisabled, userStatusActive, domain.ErrUserAlreadyActive)
}

// SetUserRole changes a non-root user's role and increments tokens_version in one transaction,
// returning the resulting tokens version. Root accounts are never modified, and assigning the role
// a user already holds changes nothing and returns the current version.
// No non-root match returns domain.ErrUserNotFound.
func (u *UserRepo) SetUserRole(ctx context.Context, id int64, role int8) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing domain.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "role", "tokens_version").
			Where("id = ? AND role <> ?", id, userRoleRoot).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrUserNotFound
		}
		if err != nil {
			return err
		}
		version = existing.TokensVersion
		if existing.Role == role {
			return nil
		}
		version++
		return tx.Model(&domain.User{}).Where("id = ?", id).
			Updates(map[string]any{"role": role, "tokens_version": version}).Error
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

// ListAdminUsers returns a page of non-deleted users matching filter and the total match count.
// Email is a substring match with LIKE wildcards escaped; hideRoot excludes root accounts.
// filter.Page and filter.PageSize must already be positive.
func (u *UserRepo) ListAdminUsers(ctx context.Context, filter domain.AdminUserFilter, hideRoot bool) ([]domain.AdminUserSummary, int64, error) {
	query := u.pool.WithContext(ctx).Model(&domain.User{})
	if filter.Email != "" {
		query = query.Where("email LIKE ?", "%"+escapeLike(filter.Email)+"%")
	}
	if filter.Status != 0 {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Role != 0 {
		query = query.Where("role = ?", filter.Role)
	}
	if hideRoot {
		query = query.Where("role <> ?", userRoleRoot)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []domain.User
	err := query.Select("id", "email", "user_name", "status", "role", "created_at", "updated_at").
		Order("id ASC").Limit(filter.PageSize).Offset((filter.Page - 1) * filter.PageSize).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.AdminUserSummary, 0, len(users))
	for _, user := range users {
		items = append(items, domain.AdminUserSummary{
			ID: user.ID, Email: user.Email, UserName: user.UserName, Status: user.Status,
			Role: user.Role, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
		})
	}
	return items, total, nil
}

// escapeLike escapes the LIKE wildcards % and _ and the default escape character.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}

// changeUserStatus switches the expected status to next, incrementing tokens_version in the same transaction.
func (u *UserRepo) changeUserStatus(ctx context.Context, id int64, expected int8, next int8, duplicate error) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.User{}).Where("id = ? AND status = ?", id, expected).
			Updates(map[string]any{"status": next, "tokens_version": gorm.Expr("tokens_version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			var existing domain.User
			if err := tx.Select("id").Where("id = ?", id).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			} else if err != nil {
				return err
			}
			return duplicate
		}
		return tx.Model(&domain.User{}).Select("tokens_version").Where("id = ?", id).Scan(&version).Error
	})
	return version, err
}

// CheckExistByEmail returns the number of non-deleted users with the supplied email.
// A missing user produces a zero count rather than gorm.ErrRecordNotFound.
func (u *UserRepo) CheckExistByEmail(ctx context.Context, email string) (int64, error) {
	var cnt int64
	err := u.pool.WithContext(ctx).Where("email = ?", email).Model(&domain.User{}).Count(&cnt).Error
	return cnt, err
}

// UpdateUserName updates the display name of a non-deleted user and returns the updated record.
// No match returns domain.ErrUserNotFound.
func (u *UserRepo) UpdateUserName(ctx context.Context, id int64, userName string) (*domain.User, error) {
	var updated domain.User
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing domain.User
		if err := tx.Select("id").Where("id = ?", id).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrUserNotFound
		} else if err != nil {
			return err
		}
		if err := tx.Model(&domain.User{}).Where("id = ?", id).Update("user_name", userName).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).First(&updated).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// UpdatePassword replaces the user's password digest and increments tokens_version in one transaction,
// returning the new tokens version. No match returns domain.ErrUserNotFound.
func (u *UserRepo) UpdatePassword(ctx context.Context, id int64, passwordHash string) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.User{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"password_hash":  passwordHash,
				"tokens_version": gorm.Expr("tokens_version + 1"),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrUserNotFound
		}
		return tx.Model(&domain.User{}).Select("tokens_version").Where("id = ?", id).Scan(&version).Error
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}

// UpdateEmail replaces the user's email address and increments tokens_version in one transaction,
// returning the new tokens version. A duplicate email returns domain.ErrIdentifierAlreadyRegistered;
// no match returns domain.ErrUserNotFound.
func (u *UserRepo) UpdateEmail(ctx context.Context, id int64, newEmail string) (int64, error) {
	var version int64
	err := u.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.User{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"email":          newEmail,
				"tokens_version": gorm.Expr("tokens_version + 1"),
			})
		if result.Error != nil {
			if isDuplicateKey(result.Error) {
				return domain.ErrIdentifierAlreadyRegistered
			}
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domain.ErrUserNotFound
		}
		return tx.Model(&domain.User{}).Select("tokens_version").Where("id = ?", id).Scan(&version).Error
	})
	if err != nil {
		return 0, err
	}
	return version, nil
}
