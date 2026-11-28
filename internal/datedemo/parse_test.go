package datedemo

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestExactStillRequiresACompleteDate(t *testing.T) {
	location := time.FixedZone("Test", 5*3600+30*60)
	for _, text := range []string{" June 01, 2025 ", "June 1, 2025", "2025-06-01"} {
		want := time.Date(2025, time.June, 1, 0, 0, 0, 0, location)
		if value, err := Exact(text, location); err != nil || value != want {
			t.Fatalf("explicit date %q = %v / %v, want %v", text, value, err, want)
		}
	}
	for _, text := range []string{"June 1st, 2025", "next week", "2026-02-30"} {
		if value, err := Exact(text, location); err == nil {
			t.Fatalf("unexpected exact date for %q: %v", text, value)
		}
	}
}
