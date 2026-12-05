package datedemo

import (
	"errors"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestRelativeEnglishPhrases(t *testing.T) {
	fractional := time.FixedZone("UTC+05:45", 5*60*60+45*60)
	ref := time.Date(2026, 6, 3, 23, 30, 0, 0, fractional)
	cases := []struct {
		phrase string
		want   time.Time
	}{
		{"Friday at 4pm", time.Date(2026, 6, 5, 16, 0, 0, 0, fractional)},
		{"in 3 hours and 12 minutes", time.Date(2026, 6, 4, 2, 42, 0, 0, fractional)},
		{"tomorrow at noon", time.Date(2026, 6, 4, 12, 0, 0, 0, fractional)},
		{"2026-06-04T09:30:00+02:00", time.Date(2026, 6, 4, 7, 30, 0, 0, time.UTC)},
	}
	for _, tt := range cases {
		t.Run(tt.phrase, func(t *testing.T) {
			got, err := Relative(tt.phrase, ref)
			if err != nil || !got.Equal(tt.want) || got.Location() != ref.Location() {
				t.Fatalf("Relative(%q, %v) = %v, %v; want %v in %s", tt.phrase, ref, got, err, tt.want, ref.Location())
			}
		})
	}
}

func TestRelativeDaylightSavingTransitions(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		phrase string
		ref    time.Time
		want   time.Time
	}{
		{
			name:   "relative skipped hour moves forward",
			phrase: "tomorrow",
			ref:    time.Date(2026, time.March, 7, 2, 30, 0, 0, location),
			want:   time.Date(2026, time.March, 8, 7, 30, 0, 0, time.UTC),
		},
		{
			name:   "repeated hour uses earlier instant",
			phrase: "November 1, 2026 at 1:30am",
			ref:    time.Date(2026, time.October, 31, 12, 0, 0, 0, location),
			want:   time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC),
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Relative(tt.phrase, tt.ref)
			if err != nil || !got.Equal(tt.want) || got.Location() != location {
				t.Fatalf("Relative(%q, %v) = %v, %v; want %v in %s", tt.phrase, tt.ref, got, err, tt.want, location)
			}
		})
	}

	ref := time.Date(2026, time.March, 7, 12, 0, 0, 0, location)
	if got, err := Relative("March 8, 2026 at 2:30am", ref); !errors.Is(err, errDate) || !got.IsZero() {
		t.Fatalf("Relative(explicit skipped hour) = %v, %v; want zero time and invalid date", got, err)
	}
}

func TestRelativeRejectsInvalidInput(t *testing.T) {
	ref := time.Date(2026, time.June, 3, 12, 0, 0, 0, time.UTC)
	for _, phrase := range []string{"  ", "need a date", "February 30, 2026"} {
		if got, err := Relative(phrase, ref); !errors.Is(err, errDate) || !got.IsZero() {
			t.Errorf("Relative(%q) = %v, %v; want zero time and invalid date", phrase, got, err)
		}
	}
}
