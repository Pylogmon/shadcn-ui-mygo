package desktop

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

func TestContextMenuTouchLongPressOpensAtTheInitialPoint(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var state MenuState
	var open *ui.Signal[bool] = ui.NewSignal(false)
	dismissed, targetKeys := 0, 0
	var now func() time.Time
	parent := ui.NewTesterWith(func() {
		c := ui.Current()
		c.SetZoom(1.25)
		now = c.Now

		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		target := ui.Box().Style(s.Position(s.Absolute), s.Left(30), s.Top(25), s.Width(140), s.Height(64)).Style(s.Scale(1.2), s.X(8), s.Y(6)).
			Focusable().Role(ui.RoleGroup).Label("Touch region").OnKey(func(event ui.KeyEvent) bool {
			if event.Key == ui.KeyF2 {
				targetKeys++
				return true
			}
			return false
		})
		if err := ContextMenu(host, "touch", target, open, &state, MenuProps{
			Items: []overlay.MenuItem{{Key: "open", Label: "Open"}}, OnDismiss: func() { dismissed++ },
		}); err != nil {
			t.Fatal(err)
		}
	}, 400, 300, ui.TesterOptions{ReduceMotion: true})
	// FingerDown first moves the pointer, which renders one tester frame.
	start := now().Add(16 * time.Millisecond)
	parent.FingerDown(ui.Point{X: 95, Y: 80})
	parent.Advance(250 * time.Millisecond)
	parent.FingerMove(ui.Point{X: 100, Y: 84})
	parent.Advance(499*time.Millisecond - now().Sub(start) - 16*time.Millisecond)
	if open.Get() || len(backend.surfaces) != 0 {
		t.Fatal("context menu opened before 500 milliseconds")
	}
	parent.Advance(time.Millisecond)
	if !open.Get() {
		t.Fatal("touch held for 500 ms did not request a menu")
	}
	parent.Frame()
	if len(backend.surfaces) != 1 {
		t.Fatalf("touch opened %d surfaces, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	anchor := surface.spec.Anchor
	if math.Abs(float64(anchor.X-95)) > .01 || math.Abs(float64(anchor.Y-85)) > .01 || anchor.W != 10 || anchor.H != 10 {
		t.Fatalf("touch anchor=%+v, want the original point plus the zoomed alignment offset and a 10-DIP contact area", anchor)
	}
	child := ui.NewTester(surface.view, 144, 100)
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	parent.Advance(time.Second)
	if open.Get() || dismissed != 1 || len(backend.surfaces) != 1 || !parent.Focused("Touch region") {
		t.Fatalf("dismissal while held: open=%v dismissed=%d surfaces=%d focus=%v", open.Get(), dismissed, len(backend.surfaces), parent.Focused("Touch region"))
	}
	parent.FingerUp(ui.Point{X: 100, Y: 84})
	parent.Key(0, ui.KeyF2)
	if targetKeys != 1 {
		t.Fatalf("long press replaced the target's existing input handler: %d F2 events", targetKeys)
	}
	parent.FingerDown(ui.Point{X: 90, Y: 80})
	parent.Advance(500 * time.Millisecond)
	parent.Frame()
	if !open.Get() || len(backend.surfaces) != 2 {
		t.Fatalf("a new long press did not open: open=%v surfaces=%d", open.Get(), len(backend.surfaces))
	}
}

func TestContextMenuTouchLongPressCancelsWhenTheGestureEnds(t *testing.T) {
	for _, action := range []string{"release", "movement", "system cancellation", "window deactivation", "window hidden", "disabled", "removed", "mouse", "pen"} {
		t.Run(action, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			var state MenuState
			var (
				open     *ui.Signal[bool] = ui.NewSignal(false)
				disabled bool
			)
			visible := true
			parent := ui.NewTester(func() {

				if visible {
					target := ui.Box().Style(s.Width(220), s.Height(100)).Disabled(disabled).Focusable().Label("Area")
					err := ContextMenu(host, "touch", target, open, &state, MenuProps{Items: []overlay.MenuItem{{Label: "Open"}}})
					if err != nil {
						t.Fatal(err)
					}
				}
			}, 320, 240)
			pointer := ui.PointerTouch
			switch action {
			case "mouse":
				pointer = ui.PointerMouse
			case "pen":
				pointer = ui.PointerPen
			}
			parent.UsePointer(pointer, .5)
			parent.Press(ui.Point{X: 50, Y: 40}, 0)
			parent.Advance(499 * time.Millisecond)
			switch action {
			case "release":
				parent.Release(ui.Point{X: 50, Y: 40})
			case "movement":
				parent.MoveTo(ui.Point{X: 61, Y: 40})
				parent.MoveTo(ui.Point{X: 50, Y: 40})
			case "system cancellation":
				parent.MoveTo(ui.Point{X: 55, Y: 45})
				parent.CancelPress()
			case "window deactivation":
				parent.SetWindowActive(false)
			case "window hidden":
				parent.SetWindowHidden(true)
			case "disabled":
				disabled = true
				parent.Frame()
			case "removed":
				visible = false
				parent.Frame()
			}
			parent.Advance(time.Second)
			visible, disabled = true, false
			parent.SetWindowActive(true)
			parent.SetWindowHidden(false)
			parent.Frame()
			parent.Advance(time.Second)
			if open.Get() || len(backend.surfaces) != 0 || parent.FrameRequested() {
				t.Fatalf("%s left a pending opener: open=%v surfaces=%d pending=%v", action, open.Get(), len(backend.surfaces), parent.FrameRequested())
			}
		})
	}
}

func TestContextMenuNativeTouchInsideScrollUsesContactDeadline(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var state MenuState
	var scroll ui.ScrollState = *ui.NewScrollState()
	var open *ui.Signal[bool] = ui.NewSignal(false)
	clicks := 0
	var now func() time.Time
	parent := ui.NewTesterWith(func() {
		now = ui.Current().Now

		ui.ScrollView().Style(s.Width(260), s.Height(180)).TrackScroll(&scroll).Children(func() {
			target := ui.Box().Style(s.Width(s.Fill), s.Height(100), s.NoShrink(true)).Focusable().Label("Scrollable target")
			target.Children(func() {
				// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Open item").Style(s.Width(s.Fill), s.Height(s.Fill)).OnClick(func() {
					clicks++
				})
			})
			err := ContextMenu(host, "touch", target, open, &state, MenuProps{
				Items: []overlay.MenuItem{{Label: "Open"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			ui.Box().Style(s.Height(380), s.NoShrink(true))
		})
	}, 360, 280, ui.TesterOptions{ReduceMotion: true})

	parent.Touch(1, ui.TouchBegan, ui.Point{X: 80, Y: 75})
	parent.FingerDown(ui.Point{X: 80, Y: 75})
	parent.Touch(1, ui.TouchMoved, ui.Point{X: 80, Y: 55})
	parent.FingerMove(ui.Point{X: 80, Y: 55})
	parent.Touch(1, ui.TouchMoved, ui.Point{X: 80, Y: 30})
	parent.FingerMove(ui.Point{X: 80, Y: 30})
	parent.Touch(1, ui.TouchEnded, ui.Point{X: 80, Y: 30})
	parent.FingerUp(ui.Point{X: 80, Y: 30})
	parent.Advance(time.Second)
	if open.Get() || scroll.Y() <= 0 || len(backend.surfaces) != 0 {
		t.Fatalf("vertical touch should scroll without opening a menu: open=%v Y=%v", open.Get(), scroll.Y())
	}
	scroll.ScrollTo(scroll.X(), 0)
	parent.Frame()

	parent.Touch(2, ui.TouchBegan, ui.Point{X: 80, Y: 75})
	parent.FingerDown(ui.Point{X: 80, Y: 75})
	parent.Advance(200 * time.Millisecond)
	parent.Touch(3, ui.TouchBegan, ui.Point{X: 310, Y: 140})
	parent.Advance(400 * time.Millisecond)
	parent.Frame()
	if open.Get() || len(backend.surfaces) != 0 {
		t.Fatal("a second finger should cancel the pending long press")
	}
	parent.Touch(3, ui.TouchEnded, ui.Point{X: 310, Y: 140})
	parent.Touch(2, ui.TouchEnded, ui.Point{X: 80, Y: 75})
	parent.FingerUp(ui.Point{X: 80, Y: 75})

	parent.Touch(4, ui.TouchBegan, ui.Point{X: 80, Y: 75})
	start := now().Add(16 * time.Millisecond)
	parent.FingerDown(ui.Point{X: 80, Y: 75})
	parent.Advance(230 * time.Millisecond)
	parent.Touch(4, ui.TouchMoved, ui.Point{X: 82, Y: 77})
	parent.FingerMove(ui.Point{X: 82, Y: 77})
	parent.Advance(499*time.Millisecond - now().Sub(start) - 16*time.Millisecond)
	if open.Get() {
		t.Fatal("the menu opened before the contact deadline")
	}
	parent.Advance(time.Millisecond)
	parent.Frame()
	if !open.Get() {
		t.Fatal("native press delay must not extend the 500 ms hold")
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("native hold should open one window, got %d", len(backend.surfaces))
	}
	if anchor := backend.surfaces[0].spec.Anchor; anchor != (ui.Rect{X: 80, Y: 79, W: 10, H: 10}) {
		t.Fatalf("menu did not use the original screen contact: anchor=%+v", anchor)
	}
	parent.Touch(4, ui.TouchEnded, ui.Point{X: 82, Y: 77})
	parent.FingerUp(ui.Point{X: 82, Y: 77})
	if !open.Get() || len(backend.surfaces) != 1 || clicks != 0 {
		t.Fatalf("lifting the long press should leave one menu and no child activation: menus=%d clicks=%d", len(backend.surfaces), clicks)
	}
	child := ui.NewTester(backend.surfaces[0].view, 144, 100)
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	parent.Touch(5, ui.TouchBegan, ui.Point{X: 80, Y: 75})
	parent.FingerDown(ui.Point{X: 80, Y: 75})
	parent.Touch(5, ui.TouchEnded, ui.Point{X: 80, Y: 75})
	parent.FingerUp(ui.Point{X: 80, Y: 75})
	if clicks != 1 || open.Get() {
		t.Fatalf("an ordinary tap should still activate the child once: clicks=%d open=%v", clicks, open.Get())
	}
}
