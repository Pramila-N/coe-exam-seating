package repositories

import (
	"context"

	"coe-seating/backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AllocationRepository struct {
	db *gorm.DB
}

func NewAllocationRepository(db *gorm.DB) *AllocationRepository {
	return &AllocationRepository{db: db}
}

func (r *AllocationRepository) WithTx(tx *gorm.DB) *AllocationRepository {
	return &AllocationRepository{db: tx}
}

func (r *AllocationRepository) CreateBatch(ctx context.Context, allocations []models.SeatAllocation) error {
	if len(allocations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&allocations).Error
}

func (r *AllocationRepository) ListActiveByExam(ctx context.Context, examID uint64) ([]models.SeatAllocation, error) {
	var rows []models.SeatAllocation
	err := r.db.WithContext(ctx).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Order("hall_id ASC, seat_label ASC").
		Find(&rows).Error
	return rows, err
}

func (r *AllocationRepository) ListActiveByExamForUpdate(ctx context.Context, examID uint64) ([]models.SeatAllocation, error) {
	var rows []models.SeatAllocation
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Order("hall_id ASC, seat_label ASC").
		Find(&rows).Error
	return rows, err
}

// AllocationView joins the student and hall data needed for charts.
type AllocationView struct {
	ID            uint64 `gorm:"column:id" json:"id"`
	ExaminationID uint64 `gorm:"column:examination_id" json:"examination_id"`
	UserID        uint64 `gorm:"column:user_id" json:"user_id"`
	HallID        uint64 `gorm:"column:hall_id" json:"hall_id"`
	SeatLabel     string `gorm:"column:seat_label" json:"seat_label"`
	StudentName   string `gorm:"column:student_name" json:"student_name"`
	StudentEmail  string `gorm:"column:student_email" json:"student_email"`
	RegisterNo    string `gorm:"column:register_no" json:"register_no"`
	Dept          string `gorm:"column:dept" json:"dept"`
	HallName      string `gorm:"column:hall_name" json:"hall_name"`
	Block         string `gorm:"column:block" json:"block"`
	HallCapacity  int    `gorm:"column:hall_capacity" json:"hall_capacity"`
	HallRows      int    `gorm:"column:hall_rows" json:"hall_rows"`
	SeatsPerRow   int    `gorm:"column:seats_per_row" json:"seats_per_row"`
}

func (r *AllocationRepository) ListActiveByExamWithDetails(ctx context.Context, examID uint64) ([]AllocationView, error) {
	var rows []AllocationView
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations AS a").
		Select(`a.id, a.examination_id, a.user_id, a.hall_id, a.seat_label,
			u.name AS student_name, u.email AS student_email,
			c.register_no, c.dept,
			h.name AS hall_name, h.block, h.capacity AS hall_capacity,
			h.` + "`rows`" + ` AS hall_rows, h.seats_per_row`).
		Joins("JOIN users AS u ON u.id = a.user_id").
		Joins("JOIN exam_candidates AS c ON c.examination_id = a.examination_id AND c.user_id = a.user_id AND c.status = ?", models.StatusActive).
		Joins("JOIN exam_halls AS h ON h.id = a.hall_id").
		Where("a.examination_id = ? AND a.status = ?", examID, models.StatusActive).
		Order("h.name ASC, a.seat_label ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *AllocationRepository) FindActiveByIDForUpdate(ctx context.Context, id uint64) (*models.SeatAllocation, error) {
	var allocation models.SeatAllocation
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", id, models.StatusActive).
		First(&allocation).Error
	if err != nil {
		return nil, err
	}
	return &allocation, nil
}

func (r *AllocationRepository) Update(ctx context.Context, allocation *models.SeatAllocation) error {
	return r.db.WithContext(ctx).Save(allocation).Error
}

func (r *AllocationRepository) SoftDeleteByExam(ctx context.Context, examID uint64) error {
	return r.db.WithContext(ctx).
		Model(&models.SeatAllocation{}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Update("status", models.StatusInactive).Error
}

func (r *AllocationRepository) CountActiveByExam(ctx context.Context, examID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.SeatAllocation{}).
		Where("examination_id = ? AND status = ?", examID, models.StatusActive).
		Count(&count).Error
	return count, err
}

func (r *AllocationRepository) CountActiveByExamAndHall(ctx context.Context, examID, hallID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.SeatAllocation{}).
		Where("examination_id = ? AND hall_id = ? AND status = ?", examID, hallID, models.StatusActive).
		Count(&count).Error
	return count, err
}

// SeatTaken returns true when another active allocation occupies the seat.
func (r *AllocationRepository) SeatTaken(ctx context.Context, examID, hallID uint64, seatLabel string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&models.SeatAllocation{}).
		Where("examination_id = ? AND hall_id = ? AND seat_label = ? AND status = ?",
			examID, hallID, seatLabel, models.StatusActive)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// MySeatRow is the minimal student-facing projection. It deliberately excludes
// every other student's identity and all internal ids except what is needed.
type MySeatRow struct {
	ExaminationID uint64           `gorm:"column:examination_id"`
	CourseCode    string           `gorm:"column:course_code"`
	CourseName    string           `gorm:"column:course_name"`
	ExamDate      models.Date      `gorm:"column:exam_date"`
	StartTime     models.TimeOfDay `gorm:"column:start_time"`
	EndTime       models.TimeOfDay `gorm:"column:end_time"`
	HallName      string           `gorm:"column:hall_name"`
	Block         string           `gorm:"column:block"`
	SeatLabel     string           `gorm:"column:seat_label"`
}

func (r *AllocationRepository) ListPublishedByUser(ctx context.Context, userID uint64) ([]MySeatRow, error) {
	var rows []MySeatRow
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations AS a").
		Select(`a.examination_id, e.course_code, e.course_name, e.exam_date,
			e.start_time, e.end_time, h.name AS hall_name, h.block, a.seat_label`).
		Joins("JOIN examinations AS e ON e.id = a.examination_id").
		Joins("JOIN exam_halls AS h ON h.id = a.hall_id").
		Where(`a.user_id = ? AND a.status = ? AND e.status = ? AND h.status = ?
			AND e.exam_status = ?`, userID, models.StatusActive, models.StatusActive, models.StatusActive, models.ExamPublished).
		Order("e.exam_date ASC, e.start_time ASC").
		Scan(&rows).Error
	return rows, err
}

func (r *AllocationRepository) CountLiveByHall(ctx context.Context, hallID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("exam_seat_allocations AS a").
		Joins("JOIN examinations AS e ON e.id = a.examination_id").
		Where("a.hall_id = ? AND a.status = ? AND e.status = ? AND e.exam_status IN ?",
			hallID, models.StatusActive, models.StatusActive, []string{models.ExamAllocated, models.ExamPublished}).
		Count(&count).Error
	return count, err
}
