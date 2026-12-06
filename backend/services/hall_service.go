package services

import (
	"context"
	"errors"
	"strings"

	"coe-seating/backend/apperrors"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"

	"gorm.io/gorm"
)

type HallInput struct {
	Name        string `json:"name" binding:"required"`
	Block       string `json:"block" binding:"required"`
	Capacity    int    `json:"capacity" binding:"required"`
	Rows        int    `json:"rows" binding:"required"`
	SeatsPerRow int    `json:"seats_per_row" binding:"required"`
}

type HallView struct {
	models.Hall
	ActiveAllocations  int64   `json:"active_allocations"`
	UtilizationPercent float64 `json:"utilization_percent"`
}

type HallService struct {
	db       *gorm.DB
	halls    *repositories.HallRepository
	audits   *AuditService
}

func NewHallService(db *gorm.DB, halls *repositories.HallRepository, audits *AuditService) *HallService {
	return &HallService{db: db, halls: halls, audits: audits}
}

func (s *HallService) Create(ctx context.Context, actor *models.User, input HallInput) (*models.Hall, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if err := validateHallInput(&input); err != nil {
		return nil, err
	}

	exists, err := s.halls.ExistsActiveName(ctx, actor.ID, input.Name, 0)
	if err != nil {
		return nil, apperrors.Internal("Could not validate hall name")
	}
	if exists {
		return nil, apperrors.Conflict("You already have an active hall with this name")
	}

	hall := &models.Hall{
		Name:        input.Name,
		Block:       input.Block,
		Capacity:    input.Capacity,
		Rows:        input.Rows,
		SeatsPerRow: input.SeatsPerRow,
		CreatedBy:   actor.ID,
		Status:      models.StatusActive,
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.halls.WithTx(tx)
		if err := repo.Create(ctx, hall); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("You already have an active hall with this name")
			}
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "hall.created", "hall", hall.ID, map[string]any{
			"name": hall.Name, "block": hall.Block, "capacity": hall.Capacity,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not create hall")
	}
	return hall, nil
}

// Update refuses any change while the hall has active allocations in an
// allocated or published examination. This protects both the live chart and
// the generated seat labels.
func (s *HallService) Update(ctx context.Context, actor *models.User, hallID uint64, input HallInput) (*models.Hall, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	if err := validateHallInput(&input); err != nil {
		return nil, err
	}

	var updated *models.Hall
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.halls.WithTx(tx)
		hall, err := repo.FindActiveByIDForUpdate(ctx, hallID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Hall not found")
			}
			return err
		}
		if hall.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this hall")
		}

		live, err := repo.CountLiveAllocations(ctx, hall.ID)
		if err != nil {
			return err
		}
		if live > 0 {
			return apperrors.Conflict("This hall has seats allocated in an allocated or published examination. Clear those allocations or use another hall.")
		}

		exists, err := repo.ExistsActiveName(ctx, actor.ID, input.Name, hall.ID)
		if err != nil {
			return err
		}
		if exists {
			return apperrors.Conflict("You already have an active hall with this name")
		}

		hall.Name = input.Name
		hall.Block = input.Block
		hall.Capacity = input.Capacity
		hall.Rows = input.Rows
		hall.SeatsPerRow = input.SeatsPerRow
		if err := repo.Update(ctx, hall); err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return apperrors.Conflict("You already have an active hall with this name")
			}
			return err
		}
		if err := s.audits.Record(ctx, tx, actor.ID, "hall.updated", "hall", hall.ID, map[string]any{
			"name": hall.Name, "block": hall.Block, "capacity": hall.Capacity,
			"rows": hall.Rows, "seats_per_row": hall.SeatsPerRow,
		}); err != nil {
			return err
		}
		updated = hall
		return nil
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return nil, err
		}
		return nil, apperrors.Internal("Could not update hall")
	}
	return updated, nil
}

func (s *HallService) Delete(ctx context.Context, actor *models.User, hallID uint64) error {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := s.halls.WithTx(tx)
		hall, err := repo.FindActiveByIDForUpdate(ctx, hallID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperrors.NotFound("Hall not found")
			}
			return err
		}
		if hall.CreatedBy != actor.ID {
			return apperrors.Forbidden("You do not own this hall")
		}
		live, err := repo.CountLiveAllocations(ctx, hall.ID)
		if err != nil {
			return err
		}
		if live > 0 {
			return apperrors.Conflict("This hall is used by an allocated or published examination and cannot be deleted")
		}
		if err := repo.SoftDelete(ctx, hall.ID); err != nil {
			return err
		}
		return s.audits.Record(ctx, tx, actor.ID, "hall.deleted", "hall", hall.ID, map[string]any{
			"name": hall.Name, "block": hall.Block,
		})
	})
	if err != nil {
		if _, ok := apperrors.As(err); ok {
			return err
		}
		return apperrors.Internal("Could not delete hall")
	}
	return nil
}

func (s *HallService) Get(ctx context.Context, actor *models.User, hallID uint64) (*HallView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	hall, err := s.halls.FindActiveByIDForOwner(ctx, hallID, actor.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound("Hall not found")
		}
		return nil, apperrors.Internal("Could not load hall")
	}
	active, _ := s.halls.CountLiveAllocations(ctx, hall.ID)
	return &HallView{Hall: *hall, ActiveAllocations: active, UtilizationPercent: utilization(active, hall.Capacity)}, nil
}

func (s *HallService) List(ctx context.Context, actor *models.User, search string) ([]HallView, error) {
	if err := requireRole(actor, models.RoleAdmin); err != nil {
		return nil, err
	}
	halls, err := s.halls.ListByOwner(ctx, actor.ID, cleanText(search))
	if err != nil {
		return nil, apperrors.Internal("Could not load halls")
	}
	views := make([]HallView, 0, len(halls))
	for _, hall := range halls {
		active, _ := s.halls.CountLiveAllocations(ctx, hall.ID)
		views = append(views, HallView{
			Hall: hall, ActiveAllocations: active,
			UtilizationPercent: utilization(active, hall.Capacity),
		})
	}
	return views, nil
}

func validateHallInput(input *HallInput) error {
	input.Name = cleanText(input.Name)
	input.Block = cleanText(input.Block)
	if err := validateLength("Hall name", input.Name, 2, 120); err != nil {
		return err
	}
	if err := validateLength("Block", input.Block, 1, 120); err != nil {
		return err
	}
	if input.Capacity <= 0 || input.Rows <= 0 || input.SeatsPerRow <= 0 {
		return apperrors.BadRequest("Capacity, rows and seats per row must all be positive")
	}
	if input.Capacity != input.Rows*input.SeatsPerRow {
		return apperrors.BadRequest("Capacity must equal rows multiplied by seats per row", map[string]any{
			"rows": input.Rows, "seats_per_row": input.SeatsPerRow,
			"expected_capacity": input.Rows * input.SeatsPerRow, "received_capacity": input.Capacity,
		})
	}
	if input.Capacity > 10000 {
		return apperrors.BadRequest("A hall capacity above 10,000 is not supported")
	}
	return nil
}

func utilization(occupied int64, capacity int) float64 {
	if capacity <= 0 {
		return 0
	}
	return round2(float64(occupied) / float64(capacity) * 100)
}

func round2(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}

func normalizedSeatLabel(value string) string {
	return strings.ToUpper(strings.TrimSpace(value))
}
