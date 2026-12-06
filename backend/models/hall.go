package models

import "time"

// Hall is an examination venue owned by a single CoE administrator.
type Hall struct {
	ID          uint64    `gorm:"column:id;primaryKey" json:"id"`
	Name        string    `gorm:"column:name" json:"name"`
	Block       string    `gorm:"column:block" json:"block"`
	Capacity    int       `gorm:"column:capacity" json:"capacity"`
	Rows        int       `gorm:"column:rows" json:"rows"`
	SeatsPerRow int       `gorm:"column:seats_per_row" json:"seats_per_row"`
	CreatedBy   uint64    `gorm:"column:created_by" json:"created_by"`
	Status      string    `gorm:"column:status" json:"status"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Hall) TableName() string { return "exam_halls" }

func (h Hall) IsActive() bool { return h.Status == StatusActive }

// SeatLabels returns every valid seat label for this hall in row-major order.
// The label format is <prefix>-R01-S01.
func (h Hall) SeatLabels() []string {
	return BuildSeatLabels(h.Name, h.Rows, h.SeatsPerRow)
}
