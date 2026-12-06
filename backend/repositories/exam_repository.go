package repositories

import (
	"context"
	"time"

	"coe-seating/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ExamFilters struct {
	Search string
	Status string
	Date   string
}

type ExamRepository struct {
	db *gorm.DB
}

func NewExamRepository(db *gorm.DB) *ExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) WithTx(tx *gorm.DB) *ExamRepository {
	return &ExamRepository{db: tx}
}

func (r *ExamRepository) Create(ctx context.Context, exam *models.Examination) error {
	return r.db.WithContext(ctx).Create(exam).Error
}

func (r *ExamRepository) Update(ctx context.Context, exam *models.Examination) error {
	return r.db.WithContext(ctx).Save(exam).Error
}

func (r *ExamRepository) FindActiveByID(ctx context.Context, id uint64) (*models.Examination, error) {
	var exam models.Examination
	err := r.db.WithContext(ctx).
		Where("id = ? AND status = ?", id, models.StatusActive).
		First(&exam).Error
	if err != nil {
		return nil, err
	}
	return &exam, nil
}

func (r *ExamRepository) FindActiveByIDForUpdate(ctx context.Context, id uint64) (*models.Examination, error) {
	var exam models.Examination
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", id, models.StatusActive).
		First(&exam).Error
	if err != nil {
		return nil, err
	}
	return &exam, nil
}

func (r *ExamRepository) FindActiveByIDForOwner(ctx context.Context, id, ownerID uint64) (*models.Examination, error) {
	var exam models.Examination
	err := r.db.WithContext(ctx).
		Where("id = ? AND created_by = ? AND status = ?", id, ownerID, models.StatusActive).
		First(&exam).Error
	if err != nil {
		return nil, err
	}
	return &exam, nil
}

func (r *ExamRepository) ListByOwner(ctx context.Context, ownerID uint64, filters ExamFilters) ([]models.Examination, error) {
	var exams []models.Examination
	query := r.db.WithContext(ctx).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive)
	if filters.Search != "" {
		like := "%" + filters.Search + "%"
		query = query.Where("(course_code LIKE ? OR course_name LIKE ?)", like, like)
	}
	if filters.Status != "" {
		query = query.Where("exam_status = ?", filters.Status)
	}
	if filters.Date != "" {
		query = query.Where("exam_date = ?", filters.Date)
	}
	err := query.Order("exam_date DESC, start_time DESC, id DESC").Find(&exams).Error
	return exams, err
}

func (r *ExamRepository) UpdateStatus(ctx context.Context, id uint64, status string) error {
	return r.db.WithContext(ctx).
		Model(&models.Examination{}).
		Where("id = ?", id).
		Update("exam_status", status).Error
}

func (r *ExamRepository) SoftDelete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).
		Model(&models.Examination{}).
		Where("id = ?", id).
		Update("status", models.StatusInactive).Error
}

func (r *ExamRepository) CountByOwnerAndStatus(ctx context.Context, ownerID uint64, examStatus string) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&models.Examination{}).
		Where("created_by = ? AND status = ?", ownerID, models.StatusActive)
	if examStatus != "" {
		query = query.Where("exam_status = ?", examStatus)
	}
	err := query.Count(&count).Error
	return count, err
}

func (r *ExamRepository) CountActiveCandidates(ctx context.Context, ownerID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("exam_candidates AS c").
		Joins("JOIN examinations AS e ON e.id = c.examination_id").
		Where("e.created_by = ? AND e.status = ? AND c.status = ?", ownerID, models.StatusActive, models.StatusActive).
		Count(&count).Error
	return count, err
}

func (r *ExamRepository) CountActiveAllocations(ctx context.Context, ownerID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations AS a").
		Joins("JOIN examinations AS e ON e.id = a.examination_id").
		Where("e.created_by = ? AND e.status = ? AND a.status = ?", ownerID, models.StatusActive, models.StatusActive).
		Count(&count).Error
	return count, err
}

// CountCandidatesByExamIDs returns a map used to avoid N+1 queries on lists.
func (r *ExamRepository) CountCandidatesByExamIDs(ctx context.Context, ids []uint64) (map[uint64]int64, error) {
	result := make(map[uint64]int64)
	if len(ids) == 0 {
		return result, nil
	}
	type row struct {
		ExamID uint64
		Total  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("exam_candidates").
		Select("examination_id AS exam_id, COUNT(*) AS total").
		Where("examination_id IN ? AND status = ?", ids, models.StatusActive).
		Group("examination_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.ExamID] = item.Total
	}
	return result, nil
}

func (r *ExamRepository) CountAllocationsByExamIDs(ctx context.Context, ids []uint64) (map[uint64]int64, error) {
	result := make(map[uint64]int64)
	if len(ids) == 0 {
		return result, nil
	}
	type row struct {
		ExamID uint64
		Total  int64
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations").
		Select("examination_id AS exam_id, COUNT(*) AS total").
		Where("examination_id IN ? AND status = ?", ids, models.StatusActive).
		Group("examination_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, item := range rows {
		result[item.ExamID] = item.Total
	}
	return result, nil
}

// ListActiveForStudentOnDate loads the student's active candidacies on a date.
// The caller compares time intervals in Go so the half-open overlap rule is
// explicit and unit-testable.
func (r *ExamRepository) ListActiveForStudentOnDate(ctx context.Context, userID uint64, date models.Date, excludeExamID uint64) ([]models.Examination, error) {
	var exams []models.Examination
	query := r.db.WithContext(ctx).
		Table("examinations AS e").
		Select("e.*").
		Joins("JOIN exam_candidates AS c ON c.examination_id = e.id").
		Where("c.user_id = ? AND c.status = ? AND e.status = ? AND e.exam_status <> ? AND e.exam_date = ?",
			userID, models.StatusActive, models.StatusActive, models.ExamCancelled, date.String())
	if excludeExamID > 0 {
		query = query.Where("e.id <> ?", excludeExamID)
	}
	err := query.Order("e.start_time ASC").Find(&exams).Error
	return exams, err
}

func (r *ExamRepository) CountUpcomingByOwner(ctx context.Context, ownerID uint64, from time.Time, limit int) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Examination{}).
		Where("created_by = ? AND status = ? AND exam_status <> ? AND exam_date >= ?",
			ownerID, models.StatusActive, models.ExamCancelled, from.Format("2006-01-02")).
		Count(&count).Error
	return count, err
}
