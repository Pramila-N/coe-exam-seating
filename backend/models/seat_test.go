package models

import (
	"reflect"
	"testing"
)

func TestSeatPrefix(t *testing.T) {
	cases := map[string]string{
		"Hall A":          "A",
		"Hall B":          "B",
		"Lab 204":         "204",
		"Main Auditorium": "AUDITO",
		"  ":              "H",
		"Exam Hall - 12":  "12",
		"Very Long Hall Name Here": "HERE",
	}
	for input, want := range cases {
		if got := SeatPrefix(input); got != want {
			t.Errorf("SeatPrefix(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildSeatLabelsIsRowMajor(t *testing.T) {
	labels := BuildSeatLabels("Hall A", 2, 2)
	want := []string{"A-R01-S01", "A-R01-S02", "A-R02-S01", "A-R02-S02"}
	if !reflect.DeepEqual(labels, want) {
		t.Fatalf("BuildSeatLabels() = %v, want %v", labels, want)
	}

	if got := BuildSeatLabels("Hall A", 0, 10); got != nil {
		t.Fatalf("zero rows should return nil, got %v", got)
	}
	if got := BuildSeatLabels("Hall A", 2, -1); got != nil {
		t.Fatalf("negative seats should return nil, got %v", got)
	}

	if got := len(BuildSeatLabels("Hall C", 4, 8)); got != 32 {
		t.Fatalf("expected 32 labels, got %d", got)
	}
}

func TestParseSeatLabel(t *testing.T) {
	cases := []struct {
		label    string
		row, seat int
		ok       bool
	}{
		{"A-R01-S01", 1, 1, true},
		{"A-R06-S10", 6, 10, true},
		{"B-R12-S03", 12, 3, true},
		{" A-R02-S04 ", 2, 4, true},
		{"A-R1-S1", 0, 0, false},
		{"A-R01", 0, 0, false},
		{"a-r01-s01", 0, 0, false},
		{"A-R01-S01-X", 0, 0, false},
	}
	for _, tc := range cases {
		row, seat, ok := ParseSeatLabel(tc.label)
		if ok != tc.ok || row != tc.row || seat != tc.seat {
			t.Errorf("ParseSeatLabel(%q) = (%d,%d,%v), want (%d,%d,%v)",
				tc.label, row, seat, ok, tc.row, tc.seat, tc.ok)
		}
	}
}

func TestIsValidSeatForHall(t *testing.T) {
	hall := Hall{Name: "Hall A", Rows: 3, SeatsPerRow: 4, Capacity: 12}
	valid := []string{"A-R01-S01", "A-R03-S04", "A-R02-S02"}
	for _, label := range valid {
		if !IsValidSeatForHall(label, hall) {
			t.Errorf("expected %q to be valid for %s", label, hall.Name)
		}
	}
	invalid := []string{
		"A-R04-S01", // row out of range
		"A-R01-S05", // seat out of range
		"B-R01-S01", // wrong prefix
		"R01-S01",   // missing prefix
		"",
	}
	for _, label := range invalid {
		if IsValidSeatForHall(label, hall) {
			t.Errorf("expected %q to be invalid for %s", label, hall.Name)
		}
	}
}

func TestHallSeatLabels(t *testing.T) {
	hall := Hall{Name: "Lab 204", Rows: 1, SeatsPerRow: 3}
	want := []string{"204-R01-S01", "204-R01-S02", "204-R01-S03"}
	if got := hall.SeatLabels(); !reflect.DeepEqual(got, want) {
		t.Fatalf("SeatLabels() = %v, want %v", got, want)
	}
}
