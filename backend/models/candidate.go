package models

import "time"

// ExamCandidate links a student account to an examination.
type ExamCandidate struct {
	ID            uint64    `gorm:"column:id;primaryKey" json:"id"`
	ExaminationID uint64    `gorm:"column:examination_id" json:"examination_id"`
	UserID        uint64    `gorm:"column:user_id" json:"user_id"`
	Dept          string    `gorm:"column:dept" json:"dept"`
	RegisterNo    string    `gorm:"column:register_no" json:"register_no"`
	Status        string    `gorm:"column:status" json:"status"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (ExamCandidate) TableName() string { return "exam_candidates" }

// CandidateView is returned to administrators. It intentionally contains only
// student information needed for seating administration.
type CandidateView struct {
	ID         uint64    `json:"id"`
	UserID     uint64    `json:"user_id"`
	StudentName string   `json:"student_name"`
	StudentEmail string  `json:"student_email"`
	Dept       string    `json:"dept"`
	RegisterNo string    `json:"register_no"`
	CreatedAt  time.Time `json:"created_at"`
}
