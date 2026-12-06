package database

import (
	"errors"
	"time"

	"coe-seating/backend/seed"

	"gorm.io/gorm"
)

// SeedIfEmpty runs the development seed only when no users exist. This keeps
// repeated server restarts safe during demos.
func SeedIfEmpty(db *gorm.DB) error {
	var count int64
	if err := db.Table("users").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return seed.Run(db)
}

// WaitForDatabase retries a ping for a short period; useful in Docker/CI.
func WaitForDatabase(db *gorm.DB, attempts int, delay time.Duration) error {
	var lastErr error
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	for i := 0; i < attempts; i++ {
		if err := sqlDB.Ping(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(delay)
	}
	return errors.New("database did not become ready: " + lastErr.Error())
}
