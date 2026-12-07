package overlay

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverMotionFollowsNativeAttachment(t *testing.T) {
	for _, tc := range []struct {
		name      string
		side      Placement
		direction ui.Direction
		left, top float32
		approach  ui.Point
	}{
		{name: "below", side: Bottom, left: 220, top: 110, approach: ui.Point{Y: -1}},
		{name: "above after flip", side: Bottom, left: 220, top: 320, approach: ui.Point{Y: 1}},
		{name: "right", side: Right, left: 220, top: 110, approach: ui.Point{X: -1}},
		{name: "left after flip", side: Right, left: 400, top: 110, approach: ui.Point{X: 1}},
		{name: "logical start in RTL", side: InlineStart, direction: ui.RightToLeft, left: 220, top: 110, approach: ui.Point{X: -1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var open *ui.Signal[bool] = ui.NewSignal(false)
			var center ui.Point
			r := ui.NewTester(func() {
				trigger := ui.Button("Trigger").Direction(tc.direction).Style(s.Position(s.Absolute), s.Left(tc.left), s.Top(tc.top), s.Width(80), s.Height(30))
				configure := func(panel ui.Element) {
					panel.Draw(func(_ *ui.Painter, b ui.Rect) { center.X, center.Y = panel.LocalToWindow(b.W/2, b.H/2) })
				}
				InWindowPopover(trigger, open, PopoverProps{Placement: tc.side, Align: PopoverAlignCenter, Width: 144, ConfigurePanel: configure}, func() {
					ui.Box().Style(s.Width(50), s.Height(54))
				})
			}, 500, 365)
			open.Set(true)
			r.Frame()
			r.Advance(25 * time.Millisecond)
			mid := center
			r.Advance(75 * time.Millisecond)
			end := center
			r.Advance(100 * time.Millisecond)
			if center != end || end == (ui.Point{}) {
				t.Fatalf("popover did not settle by 100 ms: at 100=%v at 200=%v", end, center)
			}
			dx, dy := mid.X-end.X, mid.Y-end.Y
			if toward, across := dx*tc.approach.X+dy*tc.approach.Y, dx*tc.approach.Y-dy*tc.approach.X; toward < 2 || math.Abs(float64(across)) > .5 {
				t.Fatalf("motion did not approach from the trigger on its actual side: movement=%v,%v", dx, dy)
			}
		})
	}
}

func TestInWindowPopupsFadeOutWithoutKeepingInputAndStopForReducedMotion(t *testing.T) {
	for _, kind := range []string{"popover", "hover card"} {
		t.Run(kind, func(t *testing.T) {
			var open *ui.Signal[bool] = ui.NewSignal(false)
			backgroundClicks := 0
			r := ui.NewTester(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).Children(func() {
					// TODO(mygo 1.0): this handler changes backgroundClicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					ui.Box().Style(s.Position(s.Absolute), s.Top(65), s.Left(0), s.Width(380), s.Height(160)).OnClick(func() {
						backgroundClicks++
					})
					trigger := ui.Button("Trigger").Style(s.Position(s.Absolute), s.Top(28), s.Left(36), s.Width(80), s.Height(32))
					content := func() { ui.Button("Inside").Style(s.Width(60), s.Height(26)) }
					configure := func(panel ui.Element) { panel.Label("Popup").Style(s.Background(s.RGB(25, 70, 180))) }
					if kind == "hover card" {
						InWindowHoverCard(trigger, HoverCardProps{Width: 170, ConfigurePanel: configure}, content)
					} else {
						InWindowPopover(trigger, open, PopoverProps{Width: 170, ConfigurePanel: configure}, content)
					}
				})
			}, 380, 250)
			if kind == "hover card" {
				r.Key(0, ui.KeyTab)
			} else if err := r.Click("Trigger"); err != nil {
				t.Fatal(err)
			}
			r.Advance(100 * time.Millisecond)
			bounds := dialogBounds(t, r, ui.RolePopup, "Popup")
			x, y := int(bounds.X+bounds.W*.7), int(bounds.Y+bounds.H*.5)
			shown := r.Image().RGBAAt(x, y)
			if shown.R != 25 || shown.G != 70 || shown.B != 180 {
				t.Fatalf("popup not fully opaque at 100 ms: pixel=%v", shown)
			}
			r.Key(0, ui.KeyEscape)
			r.Advance(25 * time.Millisecond)
			if _, exists := r.AccessByRole(ui.RoleButton, "Inside"); exists || open.Get() {
				t.Fatal("exiting popup retained its live controls")
			}
			if leaving := r.Image().RGBAAt(x, y); leaving.R <= shown.R || leaving.R >= 255 {
				t.Fatalf("popup did not paint a partial exit: shown=%v leaving=%v", shown, leaving)
			}
			r.ClickAt(ui.Point{X: float32(x), Y: float32(y)})
			if backgroundClicks != 1 {
				t.Fatalf("painted exit intercepted the background click: clicks=%d", backgroundClicks)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			r.Frame()
			if cleared := r.Image().RGBAAt(x, y); cleared.R != 255 || cleared.G != 255 || cleared.B != 255 {
				t.Fatalf("reduced motion kept the exiting copy: pixel=%v", cleared)
			}
		})
	}
}
