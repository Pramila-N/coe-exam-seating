package repositories

import (
	"context"
	"encoding/json"
	"time"

	"coe-seating/backend/models"

	"gorm.io/gorm"
)

type AuditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) WithTx(tx *gorm.DB) *AuditRepository {
	return &AuditRepository{db: tx}
}

// Create appends an immutable audit event. Details must marshal to JSON.
func (r *AuditRepository) Create(ctx context.Context, log *models.AuditLog) error {
	if log.Details == "" {
		log.Details = "{}"
	}
	if !json.Valid([]byte(log.Details)) {
		log.Details = "{}"
	}
	return r.db.WithContext(ctx).Create(log).Error
}

type AuditView struct {
	ID          uint64    `gorm:"column:id" json:"id"`
	ActorUserID uint64    `gorm:"column:actor_user_id" json:"actor_user_id"`
	ActorName   string    `gorm:"column:actor_name" json:"actor_name"`
	ActorEmail  string    `gorm:"column:actor_email" json:"actor_email"`
	Action      string    `gorm:"column:action" json:"action"`
	EntityType  string    `gorm:"column:entity_type" json:"entity_type"`
	EntityID    uint64    `gorm:"column:entity_id" json:"entity_id"`
	Details     string    `gorm:"column:details" json:"details"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

// ListRecentByActor returns audit events performed by the admin. Because every
// owned-resource mutation is performed by its owner, this is the ownership-safe
// view for the audit page.
func (r *AuditRepository) ListRecentByActor(ctx context.Context, actorID uint64, limit int) ([]AuditView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []AuditView
	err := r.db.WithContext(ctx).
		Table("audit_logs AS l").
		Select(`l.id, l.actor_user_id, u.name AS actor_name, u.email AS actor_email,
			l.action, l.entity_type, l.entity_id, l.details, l.created_at`).
		Joins("JOIN users AS u ON u.id = l.actor_user_id").
		Where("l.actor_user_id = ?", actorID).
		Order("l.created_at DESC, l.id DESC").
		Limit(limit).
		Scan(&rows).Error
	return rows, err
}

func (r *AuditRepository) CountByActor(ctx context.Context, actorID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.AuditLog{}).
		Where("actor_user_id = ?", actorID).
		Count(&count).Error
	return count, err
}
