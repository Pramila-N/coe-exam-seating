package models

import "time"

// Examination workflow states. Only the service layer may change these values.
const (
	ExamDraft     = "draft"
	ExamAllocated = "allocated"
	ExamPublished = "published"
	ExamCancelled = "cancelled"
)

// Examination is an exam event owned by a CoE administrator.
type Examination struct {
	ID         uint64    `gorm:"column:id;primaryKey" json:"id"`
	CourseCode string    `gorm:"column:course_code" json:"course_code"`
	CourseName string    `gorm:"column:course_name" json:"course_name"`
	ExamDate   Date      `gorm:"column:exam_date;type:date" json:"exam_date"`
	StartTime  TimeOfDay `gorm:"column:start_time;type:time" json:"start_time"`
	EndTime    TimeOfDay `gorm:"column:end_time;type:time" json:"end_time"`
	ExamStatus string    `gorm:"column:exam_status" json:"exam_status"`
	CreatedBy  uint64    `gorm:"column:created_by" json:"created_by"`
	Status     string    `gorm:"column:status" json:"status"`
	CreatedAt  time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Examination) TableName() string { return "examinations" }

func (e Examination) IsActive() bool { return e.Status == StatusActive }

// Overlaps reports whether this examination shares time with another exam on
// the same date. Both endpoints are half-open intervals.
func (e Examination) Overlaps(other Examination) bool {
	if e.ExamDate.String() != other.ExamDate.String() {
		return false
	}
	return e.StartTime.Minutes() < other.EndTime.Minutes() &&
		other.StartTime.Minutes() < e.EndTime.Minutes()
}
