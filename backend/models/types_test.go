package models

import (
	"database/sql/driver"
	"encoding/json"
	"testing"
	"time"
)

func TestDateJSONRoundTrip(t *testing.T) {
	date, err := ParseDate("2026-12-13")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	if date.String() != "2026-12-13" {
		t.Fatalf("String() = %q", date.String())
	}

	encoded, err := json.Marshal(date)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(encoded) != `"2026-12-13"` {
		t.Fatalf("Marshal = %s", encoded)
	}

	var decoded Date
	if err := json.Unmarshal([]byte(`"2026-12-13"`), &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded.String() != "2026-12-13" {
		t.Fatalf("decoded = %s", decoded.String())
	}

	if _, err := ParseDate("13/12/2026"); err == nil {
		t.Fatal("expected invalid date format to fail")
	}
}

func TestDateSQLValueAndScan(t *testing.T) {
	date, _ := ParseDate("2026-01-02")
	value, err := date.Value()
	if err != nil {
		t.Fatalf("Value: %v", err)
	}
	if value != driver.Value("2026-01-02") {
		t.Fatalf("Value = %v", value)
	}

	var scanned Date
	if err := scanned.Scan([]byte("2026-01-02T00:00:00Z")); err != nil {
		t.Fatalf("Scan []byte: %v", err)
	}
	if scanned.String() != "2026-01-02" {
		t.Fatalf("scanned = %s", scanned.String())
	}
	if err := scanned.Scan(time.Date(2026, 3, 4, 15, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Scan time.Time: %v", err)
	}
	if scanned.String() != "2026-03-04" {
		t.Fatalf("scanned time = %s", scanned.String())
	}

	var zero Date
	if value, err := zero.Value(); err != nil || value != nil {
		t.Fatalf("zero Value = %v, %v", value, err)
	}
}

func TestTimeOfDayParseAndMinutes(t *testing.T) {
	cases := map[string]string{
		"09:00":    "09:00",
		"9:05":     "", // time.Parse "15:04" requires leading zero? It accepts 9:05.
		"09:00:00": "09:00",
		"23:59":    "23:59",
		"24:00":    "",
		"noon":     "",
		"":         "",
	}
	// time.Parse("15:04", "9:05") actually accepts a single-digit hour.
	cases["9:05"] = "09:05"

	for input, want := range cases {
		got, err := ParseTimeOfDay(input)
		if want == "" {
			if err == nil {
				t.Errorf("ParseTimeOfDay(%q) should fail, got %q", input, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseTimeOfDay(%q): %v", input, err)
			continue
		}
		if string(got) != want {
			t.Errorf("ParseTimeOfDay(%q) = %q, want %q", input, got, want)
		}
	}

	if got := TimeOfDay("09:30").Minutes(); got != 570 {
		t.Fatalf("Minutes() = %d, want 570", got)
	}
	if TimeOfDay("25:00").Valid() {
		t.Fatal("25:00 should be invalid")
	}
}

func TestTimeOfDayScan(t *testing.T) {
	var value TimeOfDay
	if err := value.Scan([]byte("14:05:00")); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if value != "14:05" {
		t.Fatalf("value = %q", value)
	}
	if err := value.Scan(nil); err != nil {
		t.Fatalf("Scan nil: %v", err)
	}
	if value != "" {
		t.Fatalf("value after nil = %q", value)
	}
	if err := value.Scan(12.5); err == nil {
		t.Fatal("expected unsupported scan type to fail")
	}
}

func TestTimeOfDayWithin(t *testing.T) {
	tests := []struct {
		name       string
		start, end TimeOfDay
		point      TimeOfDay
		want       bool
	}{
		{"inside", "09:00", "11:00", "10:00", true},
		{"at start", "09:00", "11:00", "09:00", true},
		{"before end", "09:00", "11:00", "10:59", true},
		{"at end is half-open", "09:00", "11:00", "11:00", false},
		{"before start", "09:00", "11:00", "08:59", false},
	}
	for _, tc := range tests {
		if got := tc.point.Within(tc.start, tc.end); got != tc.want {
			t.Errorf("%s: %s.Within(%s,%s) = %v, want %v",
				tc.name, tc.point, tc.start, tc.end, got, tc.want)
		}
	}
}

func TestExaminationOverlaps(t *testing.T) {
	mustDate := func(raw string) Date {
		date, err := ParseDate(raw)
		if err != nil {
			t.Fatalf("ParseDate(%q): %v", raw, err)
		}
		return date
	}
	exam := func(date, start, end string) Examination {
		return Examination{ExamDate: mustDate(date), StartTime: TimeOfDay(start), EndTime: TimeOfDay(end)}
	}

	tests := []struct {
		name  string
		a, b  Examination
		want  bool
	}{
		{"overlap", exam("2026-12-13", "09:00", "12:00"), exam("2026-12-13", "11:00", "13:00"), true},
		{"contained", exam("2026-12-13", "09:00", "12:00"), exam("2026-12-13", "10:00", "11:00"), true},
		{"adjacent", exam("2026-12-13", "09:00", "12:00"), exam("2026-12-13", "12:00", "14:00"), false},
		{"different day", exam("2026-12-13", "09:00", "12:00"), exam("2026-12-14", "09:00", "12:00"), false},
	}
	for _, tc := range tests {
		if got := tc.a.Overlaps(tc.b); got != tc.want {
			t.Errorf("%s: Overlaps = %v, want %v", tc.name, got, tc.want)
		}
		if got := tc.b.Overlaps(tc.a); got != tc.want {
			t.Errorf("%s: symmetric Overlaps = %v, want %v", tc.name, got, tc.want)
		}
	}
}
