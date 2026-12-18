package authmysql

import (
	"context"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ListAdminClients returns all non-deleted clients and their active redirect URI registrations.
func (c *ClientRepo) ListAdminClients(ctx context.Context) ([]domain.AdminClient, error) {
	var clients []domain.Client
	if err := c.pool.WithContext(ctx).Order("id ASC").Find(&clients).Error; err != nil {
		return nil, err
	}
	items := make([]domain.AdminClient, 0, len(clients))
	for _, client := range clients {
		item := domain.AdminClient{
			ID: client.ID, ClientID: client.ClientID, Status: client.Status,
			RedirectURIs: make([]domain.ClientRedirectUri, 0), CreatedAt: client.CreatedAt, UpdatedAt: client.UpdatedAt,
		}
		if err := c.pool.WithContext(ctx).Where("client_record_id = ? AND status = ?", client.ID, 1).
			Order("id ASC").Find(&item.RedirectURIs).Error; err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// CreateAdminClient inserts client and redirect registrations in one transaction.
// A client ID already present, including a soft-deleted one, returns domain.ErrClientAlreadyExists.
func (c *ClientRepo) CreateAdminClient(ctx context.Context, client *domain.Client, uris []domain.ClientRedirectUri) error {
	return c.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(client).Error; err != nil {
			if isDuplicateKey(err) {
				return domain.ErrClientAlreadyExists
			}
			return err
		}
		for i := range uris {
			uris[i].ClientID = client.ClientID
			uris[i].ClientRecordID = client.ID
		}
		if len(uris) > 0 {
			return tx.Create(&uris).Error
		}
		return nil
	})
}

// isDuplicateKey reports whether err is a MySQL unique-key violation (error 1062).
func isDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

// SetAdminClientStatus sets a client's active or disabled state.
// No match returns domain.ErrClientNotSupported.
func (c *ClientRepo) SetAdminClientStatus(ctx context.Context, clientID string, status int8) error {
	result := c.pool.WithContext(ctx).Model(&domain.Client{}).Where("client_id = ?", clientID).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var existing domain.Client
		if err := c.pool.WithContext(ctx).Select("id").Where("client_id = ?", clientID).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrClientNotSupported
		} else if err != nil {
			return err
		}
	}
	return nil
}

// RotateAdminClientSecret replaces the stored digest for clientID.
// No match returns domain.ErrClientNotSupported.
func (c *ClientRepo) RotateAdminClientSecret(ctx context.Context, clientID string, secretHash string) error {
	result := c.pool.WithContext(ctx).Model(&domain.Client{}).Where("client_id = ?", clientID).Update("client_secret_hash", secretHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var existing domain.Client
		if err := c.pool.WithContext(ctx).Select("id").Where("client_id = ?", clientID).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrClientNotSupported
		} else if err != nil {
			return err
		}
	}
	return nil
}

// AddAdminRedirectURI inserts a redirect URI or reactivates a soft-deleted exact match.
// An active exact match returns domain.ErrRedirectURIExists.
func (c *ClientRepo) AddAdminRedirectURI(ctx context.Context, clientID string, uri *domain.ClientRedirectUri) error {
	return c.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var client domain.Client
		if err := tx.Where("client_id = ?", clientID).First(&client).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrClientNotSupported
		} else if err != nil {
			return err
		}
		var existing domain.ClientRedirectUri
		err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("client_record_id = ? AND redirect_uri = ?", client.ID, uri.RedirectUri).First(&existing).Error
		if err == nil {
			if existing.DeletedAt.Valid {
				return tx.Unscoped().Model(&existing).Updates(map[string]any{
					"deleted_at": nil, "status": 1,
					"access_token_expire_sec":  uri.AccessTokenExpireSec,
					"refresh_token_expire_sec": uri.RefreshTokenExpireSec,
				}).Error
			}
			return domain.ErrRedirectURIExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		uri.ClientID = client.ClientID
		uri.ClientRecordID = client.ID
		return tx.Create(uri).Error
	})
}

// DeleteAdminRedirectURI soft-deletes the specified redirect URI under clientID.
// A missing client or URI returns domain.ErrClientNotSupported.
func (c *ClientRepo) DeleteAdminRedirectURI(ctx context.Context, clientID string, uriID int64) error {
	result := c.pool.WithContext(ctx).Where("client_id = ? AND id = ?", clientID, uriID).Delete(&domain.ClientRedirectUri{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrClientNotSupported
	}
	return nil
}

// GetAdminClient returns one non-deleted client and all of its non-deleted redirect URI registrations,
// including disabled ones. No match returns domain.ErrClientNotSupported.
func (c *ClientRepo) GetAdminClient(ctx context.Context, clientID string) (*domain.AdminClient, error) {
	var client domain.Client
	if err := c.pool.WithContext(ctx).Where("client_id = ?", clientID).First(&client).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrClientNotSupported
	} else if err != nil {
		return nil, err
	}
	uris := make([]domain.ClientRedirectUri, 0)
	if err := c.pool.WithContext(ctx).Where("client_record_id = ?", client.ID).
		Order("id ASC").Find(&uris).Error; err != nil {
		return nil, err
	}
	return &domain.AdminClient{
		ID: client.ID, ClientID: client.ClientID, Status: client.Status,
		RedirectURIs: uris, CreatedAt: client.CreatedAt, UpdatedAt: client.UpdatedAt,
	}, nil
}

// UpdateAdminRedirectURI updates fields on a non-deleted redirect URI under clientID and returns
// the updated registration. A missing client or URI returns domain.ErrClientNotSupported.
func (c *ClientRepo) UpdateAdminRedirectURI(ctx context.Context, clientID string, uriID int64, updates map[string]any) (*domain.ClientRedirectUri, error) {
	var updated domain.ClientRedirectUri
	err := c.pool.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing domain.ClientRedirectUri
		if err := tx.Where("client_id = ? AND id = ?", clientID, uriID).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrClientNotSupported
		} else if err != nil {
			return err
		}
		if err := tx.Model(&existing).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", existing.ID).First(&updated).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
