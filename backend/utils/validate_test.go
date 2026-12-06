package utils

import (
	"strings"
	"testing"
	"time"
)

func TestParseID(t *testing.T) {
	valid := map[string]uint64{"1": 1, " 42 ": 42, "18446744073709551615": ^uint64(0)}
	for raw, want := range valid {
		got, err := ParseID(raw)
		if err != nil {
			t.Errorf("ParseID(%q): %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("ParseID(%q) = %d, want %d", raw, got, want)
		}
	}

	for _, raw := range []string{"", "0", "-1", "abc", "1.5", "18446744073709551616"} {
		if _, err := ParseID(raw); err == nil {
			t.Errorf("ParseID(%q) should fail", raw)
		}
	}
}

func TestValidEmail(t *testing.T) {
	valid := []string{"ananya.rao@iecc.edu", "a@b.co", " user@example.com "}
	for _, email := range valid {
		if !ValidEmail(email) {
			t.Errorf("expected %q to be valid", email)
		}
	}
	invalid := []string{"", "not-an-email", "a@b", "@example.com", "a b@example.com"}
	for _, email := range invalid {
		if ValidEmail(email) {
			t.Errorf("expected %q to be invalid", email)
		}
	}
}

func TestCourseAndRegisterValidation(t *testing.T) {
	if got := NormalizeCourseCode(" cs301 "); got != "CS301" {
		t.Fatalf("NormalizeCourseCode = %q", got)
	}
	for _, code := range []string{"CS301", "EC-201", "A1"} {
		if !ValidCourseCode(code) {
			t.Errorf("expected course code %q to be valid", code)
		}
	}
	for _, code := range []string{"", "C", "-CS301", "CS 301", "THIS-CODE-IS-TOO-LONG"} {
		if ValidCourseCode(code) {
			t.Errorf("expected course code %q to be invalid", code)
		}
	}

	for _, register := range []string{"IECC-CSE-2023-001", "A1", "2023/CSE/01", "a-b"} {
		if !ValidRegisterNo(register) {
			t.Errorf("expected register %q to be valid", register)
		}
	}
	for _, register := range []string{"", "A", "A B", "A_B", strings.Repeat("A", 65)} {
		if ValidRegisterNo(register) {
			t.Errorf("expected register %q to be invalid", register)
		}
	}
}

func TestValidateExamInput(t *testing.T) {
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	date, start, end, err := ValidateExamInput(tomorrow, "09:00", "12:00", false)
	if err != nil {
		t.Fatalf("valid input failed: %v", err)
	}
	if date.String() != tomorrow || start != "09:00" || end != "12:00" {
		t.Fatalf("unexpected values: %s %s %s", date.String(), start, end)
	}

	if _, _, _, err := ValidateExamInput(tomorrow, "12:00", "12:00", false); err == nil {
		t.Fatal("equal start and end should fail")
	}
	if _, _, _, err := ValidateExamInput(tomorrow, "13:00", "12:00", false); err == nil {
		t.Fatal("end before start should fail")
	}
	if _, _, _, err := ValidateExamInput(yesterday, "09:00", "12:00", false); err == nil {
		t.Fatal("past date should fail when past dates are not allowed")
	}
	if _, _, _, err := ValidateExamInput(yesterday, "09:00", "12:00", true); err != nil {
		t.Fatalf("past date should be allowed when requested: %v", err)
	}
	if _, _, _, err := ValidateExamInput("2026/12/13", "09:00", "12:00", false); err == nil {
		t.Fatal("invalid date format should fail")
	}
	if _, _, _, err := ValidateExamInput(tomorrow, "9am", "12:00", false); err == nil {
		t.Fatal("invalid time format should fail")
	}
}
