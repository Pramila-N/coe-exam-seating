package repositories

import (
	"context"
	"time"

	"coe-seating/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AssignmentRepository struct {
	db *gorm.DB
}

func NewAssignmentRepository(db *gorm.DB) *AssignmentRepository {
	return &AssignmentRepository{db: db}
}

func (r *AssignmentRepository) WithTx(tx *gorm.DB) *AssignmentRepository {
	return &AssignmentRepository{db: tx}
}

func (r *AssignmentRepository) Create(ctx context.Context, assignment *models.InvigilatorAssignment) error {
	return r.db.WithContext(ctx).Create(assignment).Error
}

type AssignmentView struct {
	ID                uint64           `gorm:"column:id" json:"id"`
	ExaminationID     uint64           `gorm:"column:examination_id" json:"examination_id"`
	HallID            uint64           `gorm:"column:hall_id" json:"hall_id"`
	InvigilatorUserID uint64           `gorm:"column:invigilator_user_id" json:"invigilator_user_id"`
	ExamCourseCode    string           `gorm:"column:course_code" json:"course_code"`
	ExamCourseName    string           `gorm:"column:course_name" json:"course_name"`
	ExamDate          models.Date      `gorm:"column:exam_date" json:"exam_date"`
	StartTime         models.TimeOfDay `gorm:"column:start_time" json:"start_time"`
	EndTime           models.TimeOfDay `gorm:"column:end_time" json:"end_time"`
	ExamStatus        string           `gorm:"column:exam_status" json:"exam_status"`
	HallName          string           `gorm:"column:hall_name" json:"hall_name"`
	Block             string           `gorm:"column:block" json:"block"`
	InvigilatorName   string           `gorm:"column:invigilator_name" json:"invigilator_name"`
	InvigilatorEmail  string           `gorm:"column:invigilator_email" json:"invigilator_email"`
	CreatedAt         time.Time        `gorm:"column:created_at" json:"created_at"`
}

func (r *AssignmentRepository) ListByExamWithDetails(ctx context.Context, examID uint64) ([]AssignmentView, error) {
	var rows []AssignmentView
	err := r.db.WithContext(ctx).
		Table("invigilator_hall_assignments AS ia").
		Select(`ia.id, ia.examination_id, ia.hall_id, ia.invigilator_user_id,
			e.course_code, e.course_name, e.exam_date, e.start_time, e.end_time, e.exam_status,
			h.name AS hall_name, h.block,
			u.name AS invigilator_name, u.email AS invigilator_email, ia.created_at`).
		Joins("JOIN examinations AS e ON e.id = ia.examination_id").
		Joins("JOIN exam_halls AS h ON h.id = ia.hall_id").
		Joins("JOIN users AS u ON u.id = ia.invigilator_user_id").
		Where("ia.examination_id = ? AND ia.status = ?", examID, models.StatusActive).
		Order("h.name ASC, u.name ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *AssignmentRepository) ListByInvigilator(ctx context.Context, invigilatorID uint64, publishedOnly bool) ([]AssignmentView, error) {
	var rows []AssignmentView
	query := r.db.WithContext(ctx).
		Table("invigilator_hall_assignments AS ia").
		Select(`ia.id, ia.examination_id, ia.hall_id, ia.invigilator_user_id,
			e.course_code, e.course_name, e.exam_date, e.start_time, e.end_time, e.exam_status,
			h.name AS hall_name, h.block,
			u.name AS invigilator_name, u.email AS invigilator_email, ia.created_at`).
		Joins("JOIN examinations AS e ON e.id = ia.examination_id").
		Joins("JOIN exam_halls AS h ON h.id = ia.hall_id").
		Joins("JOIN users AS u ON u.id = ia.invigilator_user_id").
		Where("ia.invigilator_user_id = ? AND ia.status = ? AND e.status = ? AND h.status = ?",
			invigilatorID, models.StatusActive, models.StatusActive, models.StatusActive)
	if publishedOnly {
		query = query.Where("e.exam_status = ?", models.ExamPublished)
	}
	err := query.Order("e.exam_date ASC, e.start_time ASC, h.name ASC").Scan(&rows).Error
	return rows, err
}

func (r *AssignmentRepository) FindActiveByIDAndExamForUpdate(ctx context.Context, id, examID uint64) (*models.InvigilatorAssignment, error) {
	var assignment models.InvigilatorAssignment
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND examination_id = ? AND status = ?", id, examID, models.StatusActive).
		First(&assignment).Error
	if err != nil {
		return nil, err
	}
	return &assignment, nil
}

func (r *AssignmentRepository) SoftDelete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).
		Model(&models.InvigilatorAssignment{}).
		Where("id = ?", id).
		Update("status", models.StatusInactive).Error
}

func (r *AssignmentRepository) Exists(ctx context.Context, examID, hallID, invigilatorID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.InvigilatorAssignment{}).
		Where("examination_id = ? AND hall_id = ? AND invigilator_user_id = ? AND status = ?",
			examID, hallID, invigilatorID, models.StatusActive).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *AssignmentRepository) AssignedHallIDs(ctx context.Context, examID, invigilatorID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.WithContext(ctx).
		Model(&models.InvigilatorAssignment{}).
		Where("examination_id = ? AND invigilator_user_id = ? AND status = ?",
			examID, invigilatorID, models.StatusActive).
		Pluck("hall_id", &ids).Error
	return ids, err
}
