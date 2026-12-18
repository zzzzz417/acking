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

// List returns one page of administrative audit events matching filter, ordered newest first,
// together with the total match count. filter.Page and filter.PageSize must already be positive.
func (r *AuditRepo) List(ctx context.Context, filter domain.AdminAuditFilter) ([]domain.AdminAuditRecord, int64, error) {
	query := r.pool.WithContext(ctx).Model(&auditRow{})
	if filter.ActorUserID > 0 {
		query = query.Where("actor_user_id = ?", filter.ActorUserID)
	}
	if filter.Action != "" {
		query = query.Where("action = ?", filter.Action)
	}
	if filter.Target != "" {
		query = query.Where("target = ?", filter.Target)
	}
	if filter.From != nil {
		query = query.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("created_at <= ?", *filter.To)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []auditRow
	err := query.Order("created_at DESC, id DESC").
		Limit(filter.PageSize).Offset((filter.Page - 1) * filter.PageSize).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.AdminAuditRecord, 0, len(rows))
	for _, row := range rows {
		item := domain.AdminAuditRecord{
			ID:          row.ID,
			ActorUserID: row.ActorUserID,
			Action:      row.Action,
			Target:      row.Target,
			TraceID:     row.TraceID,
			CreatedAt:   row.CreatedAt,
		}
		if row.BeforeJSON != nil {
			item.BeforeJSON = *row.BeforeJSON
		}
		if row.AfterJSON != nil {
			item.AfterJSON = *row.AfterJSON
		}
		items = append(items, item)
	}
	return items, total, nil
}

// optionalJSON maps an empty JSON string to SQL NULL.
func optionalJSON(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
