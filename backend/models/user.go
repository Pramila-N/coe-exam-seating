package models

import "time"

// Role values accepted by users.role (also enforced by a CHECK constraint).
const (
	RoleAdmin       = "coe_admin"
	RoleStudent     = "student"
	RoleInvigilator = "invigilator"
)

// Status values used by every soft-deletable table.
const (
	StatusActive   = "1"
	StatusInactive = "0"
)

// User represents an application account.
//
// PasswordHash is tagged json:"-" so it can never leak through a handler that
// serialises a User by mistake.
type User struct {
	ID           uint64    `gorm:"column:id;primaryKey" json:"id"`
	Name         string    `gorm:"column:name" json:"name"`
	Email        string    `gorm:"column:email" json:"email"`
	PasswordHash string    `gorm:"column:password_hash" json:"-"`
	Role         string    `gorm:"column:role" json:"role"`
	Status       string    `gorm:"column:status" json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (User) TableName() string { return "users" }

func (u User) IsActive() bool { return u.Status == StatusActive }

// PublicUser is the safe representation returned by auth/profile endpoints.
type PublicUser struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (u User) Public() PublicUser {
	return PublicUser{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, CreatedAt: u.CreatedAt}
}
