package services

import (
	"context"
	"encoding/json"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"

	"gorm.io/gorm"
)

type AuditService struct {
	repo *repositories.AuditRepository
}

func NewAuditService(repo *repositories.AuditRepository) *AuditService {
	return &AuditService{repo: repo}
}

// Record appends an audit event inside the caller's transaction. If the audit
// insert fails, the business transaction rolls back too.
func (s *AuditService) Record(ctx context.Context, tx *gorm.DB, actorID uint64, action, entityType string, entityID uint64, details any) error {
	data, err := json.Marshal(details)
	if err != nil {
		data = []byte("{}")
	}
	log := &models.AuditLog{
		ActorUserID: actorID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Details:     string(data),
	}
	return s.repo.WithTx(tx).Create(ctx, log)
}

func (s *AuditService) List(ctx context.Context, actor *models.User, limit int) ([]repositories.AuditView, error) {
	if actor.Role != models.RoleAdmin {
		return nil, apperrors.Forbidden("Only CoE administrators can view audit logs")
	}
	return s.repo.ListRecentByActor(ctx, actor.ID, limit)
}

func (s *AuditService) Count(ctx context.Context, actorID uint64) (int64, error) {
	return s.repo.CountByActor(ctx, actorID)
}
