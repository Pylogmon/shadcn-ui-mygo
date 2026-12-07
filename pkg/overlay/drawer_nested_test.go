package overlay

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDrawerNestedSurfaceDimmingTracksPresence(t *testing.T) {
	parent, child := ui.NewSignal(true), ui.NewSignal(false)
	r := ui.NewTester(view(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGB(240, 240, 240))).PassThrough(true)
		Drawer(parent, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(120, 160, 200))) }, Title: "Rear surface", Size: 260, NonModal: true, HideHeader: true, HideClose: true}, func() {
			Drawer(child, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(180, 120, 40))) }, Title: "Front surface", Side: Right, Size: 210, HandleOnly: true,
				NonModal: true, PreventOutsideDismiss: true}, nil)
		})
	}), 680, 660)
	surface := func() color.RGBA { return r.Image().RGBAAt(200, 510) }
	front := func() color.RGBA { return r.Image().RGBAAt(650, 330) }
	r.Advance(time.Second)
	base := surface()
	if base != (color.RGBA{R: 120, G: 160, B: 200, A: 255}) {
		t.Fatalf("missing custom rear fill: %v", base)
	}
	child.Set(true)
	r.Frame()
	r.Advance(80 * time.Millisecond)
	middle := surface()
	r.Advance(500 * time.Millisecond)
	dimmed := surface()
	if middle.B >= base.B || middle.B <= dimmed.B || dimmed.R < 113 || dimmed.R > 115 || dimmed.G < 151 || dimmed.G > 153 || dimmed.B < 189 || dimmed.B > 191 {
		t.Fatalf("rear surface should animate to 95%% brightness: base=%v middle=%v dimmed=%v", base, middle, dimmed)
	}
	if got := front(); got != (color.RGBA{R: 180, G: 120, B: 40, A: 255}) {
		t.Fatalf("the front surface should render at its original brightness: %v", got)
	}
	if got := r.Image().RGBAAt(20, 280); got != (color.RGBA{R: 240, G: 240, B: 240, A: 255}) {
		t.Fatalf("only the panel surface should be dimmed: %v", got)
	}
	handle, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok {
		t.Fatal("missing front drag handle")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 70, Y: y})
	r.Advance(500 * time.Millisecond)
	if got := surface(); got != dimmed || !parent.Get() || !child.Get() {
		t.Fatalf("the foreground swipe should leave the rear surface open with its shade: pixel=%v parent=%v child=%v", got, parent.Get(), child.Get())
	}
	r.CancelPress()
	r.Advance(time.Second)
	child.Set(false)
	r.Frame()
	r.Advance(600 * time.Millisecond)
	restoring := surface()
	if restoring.B <= dimmed.B || restoring.B >= base.B {
		t.Fatalf("the covered surface should brighten after the foreground leaves: %v", restoring)
	}
	r.Advance(time.Second)
	if surface() != base || r.FrameRequested() {
		t.Fatal("the rear surface did not restore its original color and become idle")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	child.Set(true)
	r.Frame()
	if surface() != dimmed || r.FrameRequested() {
		t.Fatal("reduced motion should apply the covered brightness immediately")
	}
	child.Set(false)
	r.Frame()
	if surface() != base || r.FrameRequested() {
		t.Fatal("reduced motion should restore the surface immediately")
	}
}

func TestDrawerNestedNonModalCancelsAndBlocksParentSwipe(t *testing.T) {
	parent, child, closes := ui.NewSignal(true), ui.NewSignal(false), 0
	r := ui.NewTesterWith(view(func() {
		Drawer(parent, DrawerProps{Title: "Parent drag", Size: 270, NonModal: true, HideHeader: true, HideClose: true,
			OnOpenChange: func(value bool) {
				if !value {
					closes++
				}
			}}, func() {
			Drawer(child, DrawerProps{Title: "Non-modal child", Side: Right, Size: 200, NonModal: true,
				PreventOutsideDismiss: true, PreventEscapeDismiss: true}, nil)
		})
	}), 640, 700, ui.TesterOptions{ReduceMotion: true})
	parentBounds := func() ui.Rect {
		t.Helper()
		d, ok := r.AccessByRole(ui.RoleDialog, "Parent drag")
		if !ok {
			t.Fatal("missing parent drawer")
		}
		return d.Bounds
	}
	x, y := float32(180), parentBounds().Y+10
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x, Y: y + 45})
	if got := parentBounds(); got.Y < 474 {
		t.Fatalf("the exposed drawer should move before it gains a child: %v", got)
	}
	child.Set(true)
	r.Frame()
	stacked := parentBounds()
	if stacked.Y < 413 || stacked.Y > 415 {
		t.Fatalf("opening a child should clear the captured lower drag: %v", stacked)
	}
	r.MoveTo(ui.Point{X: x, Y: y + 175})
	r.Release(ui.Point{X: x, Y: y + 175})
	if !parent.Get() || !child.Get() || closes != 0 || parentBounds() != stacked {
		t.Fatal("the captured lower drag should discard its release while the child is open")
	}
	y = stacked.Y + 10
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x, Y: y + 155})
	if got := parentBounds(); got != stacked {
		t.Fatalf("the exposed parent background should stay put under a child: %v to %v", stacked, got)
	}
	r.Release(ui.Point{X: x, Y: y + 155})
	r.ClickAt(ui.Point{X: 30, Y: 120})
	r.Key(0, ui.KeyEscape)
	if !parent.Get() || !child.Get() || closes != 0 {
		t.Fatal("outside presses and Escape should only reach the foreground drawer's dismissal policy")
	}
	child.Set(false)
	r.Frame()
	y = parentBounds().Y + 10
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x, Y: y + 155})
	r.Release(ui.Point{X: x, Y: y + 155})
	if parent.Get() || closes != 1 || r.FrameRequested() {
		t.Fatalf("after the child leaves, a new parent swipe should dismiss it: open=%v closes=%d pending=%v", parent.Get(), closes, r.FrameRequested())
	}
}
