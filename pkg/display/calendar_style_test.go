package display

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCalendarProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                  string
		Padding, Cell, Radius                         float32
		CaptionHeight, CaptionStart, CaptionEnd       float32
		CaptionRing, CaptionRingAlpha                 float32
		CaptionShadow, CaptionFill, CaptionBorderless bool
		CaptionUppercase                              bool
	}
	data, err := os.ReadFile("testdata/shadcn-calendar/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("calendar style inventory differs from the fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			s, want := calendarStyleOf(preset), fixture[preset]
			got := metrics{
				SourceSHA256: want.SourceSHA256, Padding: s.padding, Cell: s.cell, Radius: s.radius,
				CaptionHeight: s.captionHeight, CaptionStart: s.captionStart, CaptionEnd: s.captionEnd,
				CaptionRing: s.captionRing, CaptionRingAlpha: s.captionRingAlpha,
				CaptionShadow: s.captionShadow, CaptionFill: s.captionFill, CaptionBorderless: s.captionBorderless, CaptionUppercase: s.captionUppercase,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v, fixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Primary = preset, ui.RGB(220, 20, 40)
			selected := civil(2032, 1, 6)
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Padding(10).Children(func() {
					CalendarWith(c, &selected, CalendarProps{Locale: "en-US", Caption: CalendarCaptionDropdown, WeekNumbers: true})
				})
			}, 440, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			day, ok := r.AccessByRole(ui.RoleCell, "January 6, 2032")
			nav, navOK := r.AccessByRole(ui.RoleButton, "Previous month")
			caption, capOK := r.AccessByRole(ui.RoleComboBox, "Month")
			header, headerOK := r.AccessByRole(ui.RoleColumnHeader, "Week number")
			if !ok || !day.Selected || !navOK || !capOK || !headerOK ||
				day.Bounds.W != want.Cell || day.Bounds.H != want.Cell || nav.Bounds.W != want.Cell || nav.Bounds.H != want.Cell ||
				caption.Bounds.H != want.CaptionHeight || header.Bounds.W != want.Cell {
				t.Fatalf("day=%+v nav=%+v month=%+v week=%+v want cell %v and dropdown height %v",
					day.Bounds, nav.Bounds, caption.Bounds, header.Bounds, want.Cell, want.CaptionHeight)
			}
			im := r.Image()
			x, y := int(day.Bounds.X), int(day.Bounds.Y)
			fill := im.RGBAAt(x+int(want.Cell)/2, y+3)
			corner := im.RGBAAt(x+1, y+1)
			if fill.R != 220 || fill.G != 20 || (corner.G < 45) != (want.Radius == 0) {
				t.Fatalf("unexpected selected-day fill or corner: center=%v corner=%v", fill, corner)
			}
		})
	}
}

func TestCalendarStyleChangeKeepsRTLCursorAndCommitsOnce(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleVega
	selected, month := civil(2030, time.November, 29), civil(2030, time.November, 1)
	rtl := ui.RightToLeft
	changes := 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Children(func() {
			if CalendarWith(c, &selected, CalendarProps{Locale: "en-US", Month: &month, Direction: &rtl, Browse: true, AutoFocus: true}).Changed() {
				changes++
			}
		})
	}, 440, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyPageDown)
	if month != civil(2030, time.December, 1) || selected != civil(2030, time.November, 29) || changes != 0 {
		t.Fatalf("browsing modified selection: month=%v selected=%v changes=%d", month, selected, changes)
	}
	tokens.Style = theme.StyleMira
	r.Frame()
	prev, _ := r.AccessByRole(ui.RoleButton, "Previous month")
	next, _ := r.AccessByRole(ui.RoleButton, "Next month")
	if prev.Bounds.X <= next.Bounds.X || prev.Bounds.W != 24 || !r.Focused("December 2030") {
		t.Fatalf("restyling lost RTL navigation or grid focus: previous=%+v next=%+v", prev.Bounds, next.Bounds)
	}
	r.Key(0, ui.KeyLeft)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if selected != civil(2030, time.December, 30) || changes != 1 {
		t.Fatalf("restyled calendar submitted %v with %d changes", selected, changes)
	}
}
