package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInWindowHoverCardTapActivatesLinkWithoutPreview(t *testing.T) {
	router := ui.NewRouter("/")
	r := ui.NewTesterWith(view(func() {
		router.View(func(_ *ui.Route) {
			trigger := ui.Link("Read profile", "/profile").Style(s.Position(s.Absolute), s.Left(40), s.Top(48))
			InWindowHoverCard(trigger, HoverCardProps{OpenDelay: 30 * time.Millisecond}, func() {
				ui.Button("Profile action")
			})
			ui.Button("After link").Style(s.Position(s.Absolute), s.Left(40), s.Top(180))
		})
	}), 480, 350, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{NoHover: true, NoAnyHover: true}})
	link := dialogBounds(t, r, ui.RoleLink, "Read profile")
	x, y := link.X+link.W/2, link.Y+link.H/2
	r.FingerDown(ui.Point{X: x, Y: y})
	r.Advance(100 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleButton, "Profile action"); ok {
		t.Fatal("touch opened the card before the link was activated")
	}
	r.FingerUp(ui.Point{X: x, Y: y})
	if _, ok := r.AccessByRole(ui.RoleButton, "Profile action"); ok || router.Location() != "/profile" {
		t.Fatalf("touch route=%q, preview visible=%t", router.Location(), ok)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Read profile") {
		r.Key(ui.Shift, ui.KeyTab)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Profile action"); !ok || !r.Focused("Read profile") {
		t.Fatal("keyboard focus did not open the in-window preview")
	}
}
