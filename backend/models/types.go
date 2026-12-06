package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Date is a calendar date (YYYY-MM-DD) that maps to a MySQL DATE column and
// serialises as a plain string in JSON. Using a dedicated type avoids the
// timezone surprises that come with storing dates as DATETIME.
type Date struct {
	time.Time
}

const dateLayout = "2006-01-02"

func NewDate(t time.Time) Date {
	return Date{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

func ParseDate(value string) (Date, error) {
	t, err := time.Parse(dateLayout, strings.TrimSpace(value))
	if err != nil {
		return Date{}, fmt.Errorf("date must use YYYY-MM-DD format")
	}
	return Date{Time: t}, nil
}

func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Format(dateLayout)
}

func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *Date) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	parsed, err := ParseDate(raw)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func (d *Date) Scan(value any) error {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		*d = NewDate(v)
		return nil
	case []byte:
		return d.scanString(string(v))
	case string:
		return d.scanString(v)
	default:
		return fmt.Errorf("unsupported date scan type %T", value)
	}
}

func (d *Date) scanString(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	// MySQL may return "2026-12-15" or "2026-12-15T00:00:00Z".
	if len(value) >= 10 {
		value = value[:10]
	}
	parsed, err := ParseDate(value)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.Format(dateLayout), nil
}

// TimeOfDay stores a MySQL TIME value as HH:MM. Restricting the format keeps
// overlap calculations predictable and makes API payloads easy to read.
type TimeOfDay string

func ParseTimeOfDay(value string) (TimeOfDay, error) {
	value = strings.TrimSpace(value)
	layouts := []string{"15:04", "15:04:05"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return TimeOfDay(t.Format("15:04")), nil
		}
	}
	return "", fmt.Errorf("time must use HH:MM (24-hour) format")
}

func (t TimeOfDay) Minutes() int {
	parsed, err := time.Parse("15:04", string(t))
	if err != nil {
		return -1
	}
	return parsed.Hour()*60 + parsed.Minute()
}

func (t TimeOfDay) Valid() bool {
	return t.Minutes() >= 0
}

func (t TimeOfDay) Value() (driver.Value, error) {
	return string(t), nil
}

func (t *TimeOfDay) Scan(value any) error {
	if value == nil {
		*t = ""
		return nil
	}
	var raw string
	switch v := value.(type) {
	case []byte:
		raw = string(v)
	case string:
		raw = v
	case time.Time:
		raw = v.Format("15:04")
	default:
		return fmt.Errorf("unsupported time scan type %T", value)
	}
	// MySQL TIME may come back as "09:00:00".
	if len(raw) >= 5 {
		raw = raw[:5]
	}
	*t = TimeOfDay(raw)
	return nil
}

// Within reports whether t falls inside the half-open interval [start, end).
// It is useful when checking a point in time against a scheduled exam window.
func (t TimeOfDay) Within(start, end TimeOfDay) bool {
	return t.Minutes() >= start.Minutes() && t.Minutes() < end.Minutes()
}
