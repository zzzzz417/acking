package authmysql

import (
	"context"
	"errors"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"gorm.io/gorm"
)

// ClientRepo reads authentication clients and their redirect URIs through a caller-owned GORM handle.
type ClientRepo struct {
	pool *gorm.DB
}

// NewClientRepo borrows pool without validating it or changing connection ownership.
// pool must be non-nil and remain usable for the repository's lifetime.
func NewClientRepo(pool *gorm.DB) *ClientRepo {
	return &ClientRepo{
		pool: pool,
	}
}

// FindByClientID returns the non-deleted client whose public client ID equals clientID,
// regardless of its status. No match returns nil and domain.ErrClientNotSupported;
// other query errors propagate unchanged.
func (c *ClientRepo) FindByClientID(ctx context.Context, clientID string) (*domain.Client, error) {
	var client = new(domain.Client)
	err := c.pool.WithContext(ctx).Where("client_id = ?", clientID).First(client).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrClientNotSupported
	}
	if err != nil {
		return nil, err
	}
	return client, nil
}

// LoginCheck returns the active, non-deleted redirect-URI registration that exactly matches
// clientID and redirectURI and whose parent client is also active and non-deleted.
// No match returns nil and domain.ErrClientNotSupported; other query errors propagate unchanged.
func (c *ClientRepo) LoginCheck(ctx context.Context, clientID string, redirectURI string) (*domain.ClientRedirectUri, error) {
	var clientRedirectUri = new(domain.ClientRedirectUri)
	err := c.pool.WithContext(ctx).
		Joins("JOIN client ON client.id = client_redirect_uri.client_record_id AND client.status = 1 AND client.deleted_at IS NULL").
		Where("client_redirect_uri.client_id = ? AND client_redirect_uri.redirect_uri = ? AND client_redirect_uri.status = 1", clientID, redirectURI).
		First(clientRedirectUri).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrClientNotSupported
	}
	if err != nil {
		return nil, err
	}
	return clientRedirectUri, nil
}
