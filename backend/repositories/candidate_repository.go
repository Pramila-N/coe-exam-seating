package repositories

import (
	"context"

	"coe-seating/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CandidateRepository struct {
	db *gorm.DB
}

func NewCandidateRepository(db *gorm.DB) *CandidateRepository {
	return &CandidateRepository{db: db}
}

func (r *CandidateRepository) WithTx(tx *gorm.DB) *CandidateRepository {
	return &CandidateRepository{db: tx}
}

func (r *CandidateRepository) CreateBatch(ctx context.Context, candidates []models.ExamCandidate) error {
	if len(candidates) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&candidates).Error
}

func (r *CandidateRepository) ListActiveByExam(ctx context.Context, examID uint64) ([]models.ExamCandidate, error) {
	var rows []models.ExamCandidate
	err := r.db.WithContext(ctx).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Order("register_no ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *CandidateRepository) ListActiveByExamForUpdate(ctx context.Context, examID uint64) ([]models.ExamCandidate, error) {
	var rows []models.ExamCandidate
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Order("register_no ASC, id ASC").
		Find(&rows).Error
	return rows, err
}

func (r *CandidateRepository) ListByExamWithUser(ctx context.Context, examID uint64) ([]models.CandidateView, error) {
	var rows []models.CandidateView
	err := r.db.WithContext(ctx).
		Table("exam_candidates AS c").
		Select(`c.id, c.user_id, u.name AS student_name, u.email AS student_email,
			c.dept, c.register_no, c.created_at`).
		Joins("JOIN users AS u ON u.id = c.user_id").
		Where("c.examination_id = ? AND c.status = ? AND u.status = ?", examID, models.StatusActive, models.StatusActive).
		Order("c.register_no ASC, c.id ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *CandidateRepository) CountActiveByExam(ctx context.Context, examID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ExamCandidate{}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Count(&count).Error
	return count, err
}

func (r *CandidateRepository) FindActiveByExamAndUser(ctx context.Context, examID, userID uint64) (*models.ExamCandidate, error) {
	var candidate models.ExamCandidate
	err := r.db.WithContext(ctx).
		Where("examination_id = ? AND user_id = ? AND status = ?", examID, userID, models.StatusActive).
		First(&candidate).Error
	if err != nil {
		return nil, err
	}
	return &candidate, nil
}

func (r *CandidateRepository) FindActiveByExamAndRegister(ctx context.Context, examID uint64, registerNo string) (*models.ExamCandidate, error) {
	var candidate models.ExamCandidate
	err := r.db.WithContext(ctx).
		Where("examination_id = ? AND register_no = ? AND status = ?", examID, registerNo, models.StatusActive).
		First(&candidate).Error
	if err != nil {
		return nil, err
	}
	return &candidate, nil
}

// StudentExamOnDate is a lightweight row used for clash detection.
type StudentExamOnDate struct {
	UserID     uint64          `gorm:"column:user_id"`
	ExamID     uint64          `gorm:"column:exam_id"`
	CourseCode string          `gorm:"column:course_code"`
	CourseName string          `gorm:"column:course_name"`
	ExamDate   models.Date     `gorm:"column:exam_date"`
	StartTime  models.TimeOfDay `gorm:"column:start_time"`
	EndTime    models.TimeOfDay `gorm:"column:end_time"`
}

// ListCandidaciesForUsersOnDate loads every active candidacy for the supplied
// students on one date (excluding the target exam). One query prevents an
// N+1 explosion when a large candidate batch is validated.
func (r *CandidateRepository) ListCandidaciesForUsersOnDate(
	ctx context.Context, userIDs []uint64, date models.Date, excludeExamID uint64,
) ([]StudentExamOnDate, error) {
	var rows []StudentExamOnDate
	if len(userIDs) == 0 {
		return rows, nil
	}
	query := r.db.WithContext(ctx).
		Table("exam_candidates AS c").
		Select(`c.user_id, e.id AS exam_id, e.course_code, e.course_name,
			e.exam_date, e.start_time, e.end_time`).
		Joins("JOIN examinations AS e ON e.id = c.examination_id").
		Where("c.user_id IN ? AND c.status = ? AND e.status = ? AND e.exam_status <> ? AND e.exam_date = ?",
			userIDs, models.StatusActive, models.StatusActive, models.ExamCancelled, date.String())
	if excludeExamID > 0 {
		query = query.Where("e.id <> ?", excludeExamID)
	}
	err := query.Order("e.start_time ASC").Scan(&rows).Error
	return rows, err
}

func (r *CandidateRepository) SoftDeleteByExam(ctx context.Context, examID uint64) error {
	return r.db.WithContext(ctx).
		Model(&models.ExamCandidate{}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Update("status", models.StatusInactive).Error
}
