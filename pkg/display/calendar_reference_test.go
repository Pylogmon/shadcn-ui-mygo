package display

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCalendarFixedReferenceArchive(t *testing.T) {
	raw, err := os.ReadFile("testdata/shadcn-calendar/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Commit string
		Files  []struct{ Archive, SHA256 string }
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if m.Commit != "8ab27715521cbd4f87ae6886cd989cbb678f6de7" || len(m.Files) != 31 {
		t.Fatal("wrong fixed calendar references")
	}
	for _, file := range m.Files {
		raw, err := os.ReadFile(filepath.Join("testdata/shadcn-calendar", file.Archive))
		if err != nil {
			t.Fatal(err)
		}
		hash := sha256.Sum256(raw)
		if hex.EncodeToString(hash[:]) != file.SHA256 {
			t.Errorf("changed fixed source %s", file.Archive)
		}
	}
}

func TestCalendarKeyboardMatchesPinnedDayPicker(t *testing.T) {
	raw, err := os.ReadFile("testdata/shadcn-calendar/keyboard-oracle.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Start, Unit, StartMonth, EndMonth, Result string
		Disabled, Hidden                                []string
		Before                                          bool
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 11 {
		t.Fatalf("got %d fixed-source cases, want 11", len(cases))
	}
	keys := map[string][2]ui.Key{
		"day": {ui.KeyRight, ui.KeyLeft}, "week": {ui.KeyDown, ui.KeyUp},
		"month": {ui.KeyPageDown, ui.KeyPageUp}, "year": {ui.KeyPageDown, ui.KeyPageUp},
		"startOfWeek": {ui.KeyHome, ui.KeyHome}, "endOfWeek": {ui.KeyEnd, ui.KeyEnd},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			parse := func(text string) time.Time {
				if text == "" {
					return time.Time{}
				}
				date, err := time.Parse(time.DateOnly, text)
				if err != nil {
					t.Fatal(err)
				}
				return date
			}
			clock := 13*time.Hour + 20*time.Minute + 30*time.Second
			original := parse(tc.Start).Add(clock)
			value := original
			props := CalendarProps{
				Browse: true, AutoFocus: true, Required: true, WeekBoundaryKeys: true,
				Locale: "en-GB", StartMonth: parse(tc.StartMonth), EndMonth: parse(tc.EndMonth),
				Disabled: func(d time.Time) bool { return slices.Contains(tc.Disabled, d.Format(time.DateOnly)) },
				Hidden:   func(d time.Time) bool { return slices.Contains(tc.Hidden, d.Format(time.DateOnly)) },
			}
			r := displayTester(func(c *ui.Context) { CalendarWith(c, &value, props) })
			pair, ok := keys[tc.Unit]
			if !ok {
				t.Fatalf("unexpected fixed-source movement unit %q", tc.Unit)
			}
			key := pair[0]
			if tc.Before {
				key = pair[1]
			}
			var mod ui.Modifiers
			if tc.Unit == "year" {
				mod = ui.Shift
			}
			r.Key(mod, key)
			if value != original {
				t.Fatalf("browsing committed %v", value)
			}
			r.Key(0, ui.KeyEnter)
			if want := parse(tc.Result).Add(clock); value != want {
				t.Fatalf("committed %v, want %v from pinned DayPicker", value, want)
			}
		})
	}
}
