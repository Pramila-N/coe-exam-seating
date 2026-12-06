package models

import "time"

// SeatAllocation is the authoritative assignment of one candidate to one seat.
// The database enforces uniqueness only for active rows via generated columns.
type SeatAllocation struct {
	ID            uint64    `gorm:"column:id;primaryKey" json:"id"`
	ExaminationID uint64    `gorm:"column:examination_id" json:"examination_id"`
	UserID        uint64    `gorm:"column:user_id" json:"user_id"`
	HallID        uint64    `gorm:"column:hall_id" json:"hall_id"`
	SeatLabel     string    `gorm:"column:seat_label" json:"seat_label"`
	Status        string    `gorm:"column:status" json:"status"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (SeatAllocation) TableName() string { return "exam_seat_allocations" }

// InvigilatorAssignment maps an invigilator to a hall for one examination.
type InvigilatorAssignment struct {
	ID                uint64    `gorm:"column:id;primaryKey" json:"id"`
	ExaminationID     uint64    `gorm:"column:examination_id" json:"examination_id"`
	HallID            uint64    `gorm:"column:hall_id" json:"hall_id"`
	InvigilatorUserID uint64    `gorm:"column:invigilator_user_id" json:"invigilator_user_id"`
	Status            string    `gorm:"column:status" json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (InvigilatorAssignment) TableName() string { return "invigilator_hall_assignments" }

// AuditLog is append-only. The application exposes no update or delete API.
type AuditLog struct {
	ID          uint64    `gorm:"column:id;primaryKey" json:"id"`
	ActorUserID uint64    `gorm:"column:actor_user_id" json:"actor_user_id"`
	Action      string    `gorm:"column:action" json:"action"`
	EntityType  string    `gorm:"column:entity_type" json:"entity_type"`
	EntityID    uint64    `gorm:"column:entity_id" json:"entity_id"`
	Details     string    `gorm:"column:details;type:json" json:"details"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }
