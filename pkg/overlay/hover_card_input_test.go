package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestInWindowHoverCardTapActivatesLinkWithoutPreview(t *testing.T) {
	router := ui.NewRouter("/")
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		router.View(c, func(_ *ui.Route) {
			trigger := ui.Link(c, "Read profile", "/profile").Absolute().Left(40).Top(48)
			InWindowHoverCard(c, trigger, HoverCardProps{OpenDelay: 30 * time.Millisecond}, func() {
				ui.Button(c, "Profile action")
			})
			ui.Button(c, "After link").Absolute().Left(40).Top(180)
		})
	}), 480, 350, ui.TesterOptions{Preferences: ui.Preferences{NoHover: true, NoAnyHover: true, ReduceMotion: true}})
	link := dialogBounds(t, r, ui.RoleLink, "Read profile")
	x, y := link.X+link.W/2, link.Y+link.H/2
	r.FingerDown(x, y)
	r.Advance(100 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleButton, "Profile action"); ok {
		t.Fatal("touch opened the card before the link was activated")
	}
	r.FingerUp(x, y)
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
