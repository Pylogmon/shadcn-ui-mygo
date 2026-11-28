package datedemo

import (
	"testing"
	"time"
	_ "time/tzdata"
)

func TestRelativeCivilDatesAcrossDST(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	reference := time.Date(2026, time.March, 7, 14, 25, 0, 0, location)
	for _, example := range []struct {
		text string
		days int
	}{
		{" today  ", 0}, {"Tomorrow", 1}, {"yesterday", -1}, {"next week", 7}, {"last week", -7},
		{"In 3 days", 3}, {"in 2 weeks", 14}, {"2 days ago", -2},
		{"next sunday", 1}, {"next Saturday", 7}, {"last Sunday", -6}, {"last Saturday", -7},
	} {
		value, err := Relative(example.text, reference)
		if want := reference.AddDate(0, 0, example.days); err != nil || value != want {
			t.Fatalf("relative date %q = %v / %v, want %v", example.text, value, err, want)
		}
	}
	for _, text := range []string{"February 30, 2026", "2026-02-30", "in 366 weeks", "one word ago"} {
		if value, err := Relative(text, reference); err == nil {
			t.Fatalf("unexpected valid date for %q: %v", text, value)
		}
	}
	for _, text := range []string{" June 01, 2025 ", "June 1, 2025", "2025-06-01"} {
		want := time.Date(2025, time.June, 1, 0, 0, 0, 0, location)
		if value, err := Relative(text, reference); err != nil || value != want {
			t.Fatalf("explicit date %q = %v / %v, want %v", text, value, err, want)
		}
	}
}
