package repositories

import (
	"context"

	"coe-seating/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type HallRepository struct {
	db *gorm.DB
}

func NewHallRepository(db *gorm.DB) *HallRepository {
	return &HallRepository{db: db}
}

func (r *HallRepository) WithTx(tx *gorm.DB) *HallRepository {
	return &HallRepository{db: tx}
}

func (r *HallRepository) Create(ctx context.Context, hall *models.Hall) error {
	return r.db.WithContext(ctx).Create(hall).Error
}

func (r *HallRepository) Update(ctx context.Context, hall *models.Hall) error {
	return r.db.WithContext(ctx).Save(hall).Error
}

func (r *HallRepository) FindActiveByID(ctx context.Context, id uint64) (*models.Hall, error) {
	var hall models.Hall
	err := r.db.WithContext(ctx).
		Where("id = ? AND status = ?", id, models.StatusActive).
		First(&hall).Error
	if err != nil {
		return nil, err
	}
	return &hall, nil
}

// FindActiveByIDForUpdate locks the hall row for the duration of a transaction.
func (r *HallRepository) FindActiveByIDForUpdate(ctx context.Context, id uint64) (*models.Hall, error) {
	var hall models.Hall
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", id, models.StatusActive).
		First(&hall).Error
	if err != nil {
		return nil, err
	}
	return &hall, nil
}

func (r *HallRepository) FindActiveByIDForOwner(ctx context.Context, id, ownerID uint64) (*models.Hall, error) {
	var hall models.Hall
	err := r.db.WithContext(ctx).
		Where("id = ? AND created_by = ? AND status = ?", id, ownerID, models.StatusActive).
		First(&hall).Error
	if err != nil {
		return nil, err
	}
	return &hall, nil
}

func (r *HallRepository) ListByOwner(ctx context.Context, ownerID uint64, search string) ([]models.Hall, error) {
	var halls []models.Hall
	query := r.db.WithContext(ctx).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive).
		Order("name ASC, id ASC")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("(name LIKE ? OR block LIKE ?)", like, like)
	}
	err := query.Find(&halls).Error
	return halls, err
}

func (r *HallRepository) ListActiveByOwner(ctx context.Context, ownerID uint64) ([]models.Hall, error) {
	var halls []models.Hall
	err := r.db.WithContext(ctx).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive).
		Order("name ASC, id ASC").
		Find(&halls).Error
	return halls, err
}

func (r *HallRepository) ListActiveByOwnerForUpdate(ctx context.Context, ownerID uint64) ([]models.Hall, error) {
	var halls []models.Hall
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive).
		Order("name ASC, id ASC").
		Find(&halls).Error
	return halls, err
}

func (r *HallRepository) SoftDelete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).
		Model(&models.Hall{}).
		Where("id = ?", id).
		Update("status", models.StatusInactive).Error
}

// ExistsActiveName checks owner-scoped hall name uniqueness. The database
// unique index is the final authority; this check produces a friendly 409.
func (r *HallRepository) ExistsActiveName(ctx context.Context, ownerID uint64, name string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&models.Hall{}).
		Where("created_by = ? AND name = ? AND status = ?", ownerID, name, models.StatusActive)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CountLiveAllocations counts active seats in allocated or published exams.
// It is used to block hall deletion and layout changes.
func (r *HallRepository) CountLiveAllocations(ctx context.Context, hallID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations AS a").
		Joins("JOIN examinations AS e ON e.id = a.examination_id").
		Where("a.hall_id = ? AND a.status = ? AND e.status = ? AND e.exam_status IN ?",
			hallID, models.StatusActive, models.StatusActive, []string{models.ExamAllocated, models.ExamPublished}).
		Count(&count).Error
	return count, err
}

func (r *HallRepository) CountActiveAllocations(ctx context.Context, hallID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.SeatAllocation{}).
		Where("hall_id = ? AND status = ?", hallID, models.StatusActive).
		Count(&count).Error
	return count, err
}

func (r *HallRepository) TotalCapacityByOwner(ctx context.Context, ownerID uint64) (int, error) {
	var total *int
	err := r.db.WithContext(ctx).
		Model(&models.Hall{}).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive).
		Select("SUM(capacity)").
		Scan(&total).Error
	if err != nil || total == nil {
		return 0, err
	}
	return *total, nil
}
