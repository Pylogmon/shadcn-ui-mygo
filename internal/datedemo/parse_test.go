package datedemo

import (
	"encoding/json"
	"os"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestRelativeMatchesPinnedChrono(t *testing.T) {
	data, err := os.ReadFile("testdata/chrono.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Location  string
		Reference time.Time
		Cases     []struct {
			Text   string
			Result *time.Time
		}
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, group := range fixtures {
		t.Run(group.Location, func(t *testing.T) {
			loc, err := time.LoadLocation(group.Location)
			if err != nil {
				t.Fatal(err)
			}
			ref := group.Reference.In(loc)
			for _, sample := range group.Cases {
				result, err := Relative(sample.Text, ref)
				if sample.Result == nil {
					if err != errDate || !result.IsZero() {
						t.Errorf("%q = %v / %v, expected no match", sample.Text, result, err)
					}
				} else if err != nil || !result.Equal(*sample.Result) || result.Location() != loc {
					t.Errorf("%q = %v / %v, want %v", sample.Text, result, err, sample.Result.In(loc))
				}
			}
		})
	}
}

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
