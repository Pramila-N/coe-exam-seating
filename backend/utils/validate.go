package utils

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"coe-seating/backend/models"
)

var (
	courseCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,19}$`)
	emailPattern      = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	registerPattern   = regexp.MustCompile(`^[A-Za-z0-9/-]{2,64}$`)
)

// ParseID converts a path/query identifier. Empty, zero, negative and
// non-numeric values are rejected so handlers can return HTTP 400.
func ParseID(raw string) (uint64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, errors.New("id is required")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidEmail(email string) bool {
	return emailPattern.MatchString(strings.TrimSpace(email))
}

func NormalizeCourseCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func ValidCourseCode(code string) bool {
	return courseCodePattern.MatchString(NormalizeCourseCode(code))
}

func ValidRegisterNo(register string) bool {
	return registerPattern.MatchString(strings.TrimSpace(register))
}

// ValidateExamInput validates and normalises exam date/time fields.
func ValidateExamInput(dateRaw, startRaw, endRaw string, allowPast bool) (models.Date, models.TimeOfDay, models.TimeOfDay, error) {
	date, err := models.ParseDate(dateRaw)
	if err != nil {
		return models.Date{}, "", "", err
	}

	start, err := models.ParseTimeOfDay(startRaw)
	if err != nil {
		return models.Date{}, "", "", err
	}
	end, err := models.ParseTimeOfDay(endRaw)
	if err != nil {
		return models.Date{}, "", "", err
	}
	if end.Minutes() <= start.Minutes() {
		return models.Date{}, "", "", errors.New("end time must be later than start time")
	}
	if !allowPast {
		today := models.NewDate(time.Now())
		if date.Time.Before(today.Time) {
			return models.Date{}, "", "", errors.New("exam date cannot be in the past")
		}
	}
	return date, start, end, nil
}
