package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDrawerSwipeExitTimingMatchesSourceRange(t *testing.T) {
	for _, test := range []struct {
		remaining, velocity float32
		want                time.Duration
	}{
		{160, 4000, 40 * time.Millisecond},
		{160, 1000, 142857143 * time.Nanosecond},
		{800, 8000, 194285714 * time.Nanosecond},
		{400, 800, 400 * time.Millisecond},
		{160, 200, 400 * time.Millisecond},
		{160, -4000, 400 * time.Millisecond},
		{0, 4000, 400 * time.Millisecond},
	} {
		if got := drawerSwipeExitTiming(test.remaining, test.velocity); (got - test.want).Abs() > time.Microsecond {
			t.Errorf("remaining=%g, velocity=%g: got %v, want %v", test.remaining, test.velocity, got, test.want)
		}
	}
}

func TestDrawerSwipeExitSynchronizesMotionAndFocus(t *testing.T) {
	for _, test := range []struct {
		name       string
		side       Placement
		speed      time.Duration
		handleOnly bool
		touch      bool
		reduced    bool
		finishes   bool
	}{
		{"quick bottom mouse", Bottom, 10 * time.Millisecond, false, false, false, true},
		{"quick top touch", Top, 10 * time.Millisecond, true, true, false, true},
		{"slow right mouse", Right, 330 * time.Millisecond, false, false, false, false},
		{"reduced motion", Left, 330 * time.Millisecond, true, false, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			open, closes := ui.NewSignal(false), 0
			var completed []bool
			var opener ui.Element
			r := ui.NewTesterWith(view(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGB(240, 240, 240))).PassThrough(true).AccessHidden(true)
				// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Open timed drawer").Ref(&opener).OnClick(func() {
					open.Set(true)
				})
				Drawer(open, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(215, 40, 110))) }, Title: "Timed drawer", Side: test.side, Size: 320, HideClose: true,
					HandleOnly: test.handleOnly, ReturnFocus: &opener, OnOpenChange: func(value bool) {
						if !value {
							closes++
						}
					}, OnOpenChangeComplete: func(value bool) {
						if !value && !opener.Focused() {
							t.Fatal("swipe exit completion preceded restored focus")
						}
						completed = append(completed, value)
					}}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: test.reduced})
			if test.touch {
				r.UsePointer(ui.PointerTouch, .5)
			}
			baseline := r.Image()
			if err := r.Click("Open timed drawer"); err != nil {
				t.Fatal(err)
			}
			r.Advance(time.Second)
			if len(completed) != 1 || !completed[0] {
				t.Fatalf("drawer entrance did not complete: %v", completed)
			}
			panel, ok := r.AccessByRole(ui.RoleDialog, "Timed drawer")
			if !ok {
				t.Fatal("missing drawer panel")
			}
			x, y := panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+24
			if test.side == Right {
				x, y = panel.Bounds.X+24, panel.Bounds.Y+panel.Bounds.H/2
			}
			if test.handleOnly {
				h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
				if !ok {
					t.Fatal("missing drag handle")
				}
				x, y = h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
			}
			delta := drawerPoint(132, test.side)
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.Advance(test.speed)
			r.MoveTo(ui.Point{X: x + delta.X, Y: y + delta.Y})
			r.Advance(test.speed)
			r.Release(ui.Point{X: x + delta.X, Y: y + delta.Y})
			if open.Get() || closes != 1 {
				t.Fatalf("swipe should commit a single close: open=%v closes=%d", open.Get(), closes)
			}
			if test.reduced {
				r.Frame()
			} else {
				r.Advance(150 * time.Millisecond)
			}
			if _, exposed := r.AccessByRole(ui.RoleDialog, "Timed drawer"); exposed {
				t.Fatal("a closing drawer should leave the accessibility tree")
			}
			finished := r.Focused("Open timed drawer") && !r.FrameRequested()
			if (len(completed) == 2) != test.finishes {
				t.Fatalf("completion did not follow the visual swipe exit: %v", completed)
			}
			frame := r.Image()
			if finished != test.finishes || (frame.RGBAAt(16, 640) == baseline.RGBAAt(16, 640)) != test.finishes ||
				(frame.RGBAAt(630, 330) == baseline.RGBAAt(630, 330)) != test.finishes {
				t.Fatalf("panel, backdrop and return focus should agree: finished=%v want=%v", finished, test.finishes)
			}
			r.Advance(350 * time.Millisecond)
			if !r.Focused("Open timed drawer") || r.FrameRequested() {
				t.Fatal("dismissal did not restore focus and become idle")
			}
			if len(completed) != 2 || completed[1] {
				t.Fatalf("swipe exit did not complete exactly once: %v", completed)
			}
		})
	}
}

func TestDrawerReopensFromPaintedSwipeExit(t *testing.T) {
	open := ui.NewSignal(true)
	r := ui.NewTester(view(func() {
		Drawer(open, DrawerProps{Title: "Reversible swipe", Size: 320, HideClose: true, HandleOnly: true}, nil)
	}), 640, 660)
	r.Advance(time.Second)
	d, _ := r.AccessByRole(ui.RoleDialog, "Reversible swipe")
	h, _ := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(330 * time.Millisecond)
	r.MoveTo(ui.Point{X: x, Y: y + 132})
	r.Advance(330 * time.Millisecond)
	r.Release(ui.Point{X: x, Y: y + 132})
	r.Advance(80 * time.Millisecond)
	open.Set(true)
	r.Frame()
	if reversed, ok := r.AccessByRole(ui.RoleDialog, "Reversible swipe"); !ok || reversed.Bounds.Y < d.Bounds.Y+132 || reversed.Bounds.Y >= 660 {
		t.Fatalf("reopening should start from the painted exit position: %v to %v", d.Bounds, reversed.Bounds)
	}
	r.Advance(time.Second)
	if restored, ok := r.AccessByRole(ui.RoleDialog, "Reversible swipe"); !ok || restored.Bounds != d.Bounds || r.FrameRequested() {
		t.Fatalf("reopened drawer should reach its original bounds and become idle: %v", restored.Bounds)
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(400 * time.Millisecond)
	if open.Get() || !r.FrameRequested() {
		t.Fatal("Escape should still use the regular 450 ms exit")
	}
	r.Advance(100 * time.Millisecond)
	if r.FrameRequested() {
		t.Fatal("regular exit should finish and become idle")
	}
}
