package authmysql

import (
	"context"
	"time"

	"github.com/zzzz417/acking/services/identity/internal/auth/domain"
	"gorm.io/gorm"
)

// auditRow maps the persisted administrative audit event.
type auditRow struct {
	ID          int64 `gorm:"primaryKey;autoIncrement"`
	ActorUserID int64
	Action      string
	Target      string
	BeforeJSON  *string `gorm:"type:json"`
	AfterJSON   *string `gorm:"type:json"`
	TraceID     string
	CreatedAt   time.Time
}

// TableName returns the audit table name used by GORM.
func (auditRow) TableName() string { return "admin_audit_log" }

// AuditRepo persists redacted administrative events through a caller-owned GORM handle.
type AuditRepo struct {
	pool *gorm.DB
}

// NewAuditRepo borrows pool without validating it or changing connection ownership.
// pool must be non-nil and remain usable for the repository's lifetime.
func NewAuditRepo(pool *gorm.DB) *AuditRepo { return &AuditRepo{pool: pool} }

// Create persists one administrative event; before and after must contain redacted JSON values.
func (r *AuditRepo) Create(ctx context.Context, event *domain.AdminAuditRecord) error {
	row := auditRow{
		ActorUserID: event.ActorUserID,
		Action:      event.Action,
		Target:      event.Target,
		BeforeJSON:  optionalJSON(event.BeforeJSON),
		AfterJSON:   optionalJSON(event.AfterJSON),
		TraceID:     event.TraceID,
	}
	return r.pool.WithContext(ctx).Create(&row).Error
}

// optionalJSON maps an empty JSON string to SQL NULL.
func optionalJSON(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
