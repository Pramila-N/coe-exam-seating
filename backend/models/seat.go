package models

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// SeatPrefix derives a short, deterministic prefix from a hall name.
// "Hall A" -> "A", "Lab 204" -> "204", "Main Auditorium" -> "AUDITO".
// The prefix is cosmetic: seat uniqueness is always enforced per hall, not
// globally, so two halls may safely use the same prefix.
func SeatPrefix(hallName string) string {
	fields := strings.Fields(strings.TrimSpace(hallName))
	candidate := ""
	if len(fields) > 0 {
		candidate = fields[len(fields)-1]
	}

	var cleaned strings.Builder
	for _, r := range strings.ToUpper(candidate) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cleaned.WriteRune(r)
		}
	}
	value := cleaned.String()
	if value == "" {
		return "H"
	}
	if len(value) > 6 {
		value = value[:6]
	}
	return value
}

// BuildSeatLabels returns every valid seat label for a hall in row-major order:
// A-R01-S01, A-R01-S02, ... A-R06-S10.
func BuildSeatLabels(hallName string, rows, seatsPerRow int) []string {
	if rows <= 0 || seatsPerRow <= 0 {
		return nil
	}
	prefix := SeatPrefix(hallName)
	labels := make([]string, 0, rows*seatsPerRow)
	for r := 1; r <= rows; r++ {
		for s := 1; s <= seatsPerRow; s++ {
			labels = append(labels, FormatSeatLabel(prefix, r, s))
		}
	}
	return labels
}

func FormatSeatLabel(prefix string, row, seat int) string {
	return fmt.Sprintf("%s-R%02d-S%02d", prefix, row, seat)
}

var seatLabelPattern = regexp.MustCompile(`^[A-Z0-9]{1,6}-R(\d{2,3})-S(\d{2,3})$`)

// ParseSeatLabel extracts the row and desk numbers from a label.
func ParseSeatLabel(label string) (row int, seat int, ok bool) {
	match := seatLabelPattern.FindStringSubmatch(strings.TrimSpace(label))
	if match == nil {
		return 0, 0, false
	}
	_, errRow := fmt.Sscanf(match[1], "%d", &row)
	_, errSeat := fmt.Sscanf(match[2], "%d", &seat)
	if errRow != nil || errSeat != nil {
		return 0, 0, false
	}
	return row, seat, true
}

// IsValidSeatForHall checks that a label matches the hall's dimensions and
// prefix. This is the authoritative layout check used before allocation moves.
func IsValidSeatForHall(label string, hall Hall) bool {
	row, seat, ok := ParseSeatLabel(label)
	if !ok || row < 1 || row > hall.Rows || seat < 1 || seat > hall.SeatsPerRow {
		return false
	}
	return FormatSeatLabel(SeatPrefix(hall.Name), row, seat) == strings.TrimSpace(label)
}
