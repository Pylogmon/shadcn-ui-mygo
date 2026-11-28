package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
