package desktop

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

func TestContextMenuTouchLongPressOpensAtTheInitialPoint(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var state MenuState
	var open bool
	dismissed, targetKeys := 0, 0
	parent := ui.NewTesterWith(func(c *ui.Context) {
		c.SetZoom(1.25)
		host.BeginFrame()
		defer host.EndFrame()
		target := ui.Box(c).Absolute().Left(30).Top(25).Size(140, 64).Scale(1.2, 1.2).Translate(8, 6).
			Focusable().Role(ui.RoleGroup).Label("Touch region").HandleInput(func(event ui.InputEvent) bool {
			if event.Kind == ui.InputKeyDown && event.Key == ui.KeyF2 {
				targetKeys++
				return true
			}
			return false
		})
		if _, err := ContextMenu(c, host, "touch", target, &open, &state, MenuProps{
			Items: []overlay.MenuItem{{Key: "open", Label: "Open"}}, OnDismiss: func() { dismissed++ },
		}); err != nil {
			t.Fatal(err)
		}
	}, 400, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	parent.UsePointer(ui.PointerTouch, .5)
	parent.Press(95, 80)
	parent.Advance(250 * time.Millisecond)
	parent.Move(105, 90)
	parent.Advance(249 * time.Millisecond)
	if open || len(backend.surfaces) != 0 {
		t.Fatal("context menu opened before 500 milliseconds")
	}
	parent.Advance(time.Millisecond)
	if !open {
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
	if open || dismissed != 1 || len(backend.surfaces) != 1 || !parent.Focused("Touch region") {
		t.Fatalf("dismissal while held: open=%v dismissed=%d surfaces=%d focus=%v", open, dismissed, len(backend.surfaces), parent.Focused("Touch region"))
	}
	parent.Release(105, 90)
	parent.Key(0, ui.KeyF2)
	if targetKeys != 1 {
		t.Fatalf("long press replaced the target's existing input handler: %d F2 events", targetKeys)
	}
	parent.Press(90, 80)
	parent.Advance(500 * time.Millisecond)
	parent.Frame()
	if !open || len(backend.surfaces) != 2 {
		t.Fatalf("a new long press did not open: open=%v surfaces=%d", open, len(backend.surfaces))
	}
}

func TestContextMenuTouchLongPressCancelsWhenTheGestureEnds(t *testing.T) {
	for _, action := range []string{"release", "movement", "system cancellation", "window deactivation", "window hidden", "disabled", "removed", "mouse", "pen"} {
		t.Run(action, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			var state MenuState
			var open, disabled bool
			visible := true
			parent := ui.NewTester(func(c *ui.Context) {
				host.BeginFrame()
				defer host.EndFrame()
				if visible {
					target := ui.Box(c).Size(220, 100).Disabled(disabled).Focusable().Label("Area")
					_, err := ContextMenu(c, host, "touch", target, &open, &state, MenuProps{Items: []overlay.MenuItem{{Label: "Open"}}})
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
			parent.Press(50, 40)
			parent.Advance(499 * time.Millisecond)
			switch action {
			case "release":
				parent.Release(50, 40)
			case "movement":
				parent.Move(61, 40)
				parent.Move(50, 40)
			case "system cancellation":
				parent.Move(55, 45)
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
			if open || len(backend.surfaces) != 0 || parent.FramePending() {
				t.Fatalf("%s left a pending opener: open=%v surfaces=%d pending=%v", action, open, len(backend.surfaces), parent.FramePending())
			}
		})
	}
}

func TestContextMenuNativeTouchInsideScrollUsesContactDeadline(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var state MenuState
	var scroll ui.ScrollState
	var open bool
	clicks := 0
	parent := ui.NewTesterWith(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		ui.Scroll(c).Size(260, 180).TrackScroll(&scroll).Children(func() {
			target := ui.Box(c).FillWidth().Height(100).Shrink(0).Focusable().Label("Scrollable target")
			target.Children(func() {
				if ui.Button(c, "Open item").Fill().Clicked() {
					clicks++
				}
			})
			_, err := ContextMenu(c, host, "touch", target, &open, &state, MenuProps{
				Items: []overlay.MenuItem{{Label: "Open"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			ui.Box(c).Height(380).Shrink(0)
		})
	}, 360, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	parent.TouchDown(1, 80, 75)
	parent.FingerDown(80, 75)
	parent.TouchMove(1, 80, 55)
	parent.FingerMove(80, 55)
	parent.TouchMove(1, 80, 30)
	parent.FingerMove(80, 30)
	parent.TouchUp(1, 80, 30)
	parent.FingerUp(80, 30)
	parent.Advance(time.Second)
	if open || scroll.Y <= 0 || len(backend.surfaces) != 0 {
		t.Fatalf("vertical touch should scroll without opening a menu: open=%v Y=%v", open, scroll.Y)
	}
	scroll.Y = 0
	parent.Frame()

	parent.TouchDown(2, 80, 75)
	parent.FingerDown(80, 75)
	parent.Advance(200 * time.Millisecond)
	parent.TouchDown(3, 310, 140)
	parent.Advance(400 * time.Millisecond)
	parent.Frame()
	if open || len(backend.surfaces) != 0 {
		t.Fatal("a second finger should cancel the pending long press")
	}
	parent.TouchUp(3, 310, 140)
	parent.TouchUp(2, 80, 75)
	parent.FingerUp(80, 75)

	parent.TouchDown(4, 80, 75)
	parent.FingerDown(80, 75)
	parent.Advance(230 * time.Millisecond)
	parent.TouchMove(4, 82, 77)
	parent.FingerMove(82, 77)
	parent.Advance(269 * time.Millisecond)
	if open {
		t.Fatal("the menu opened before the contact deadline")
	}
	parent.Advance(time.Millisecond)
	parent.Frame()
	if !open {
		t.Fatal("native press delay must not extend the 500 ms hold")
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("native hold should open one window, got %d", len(backend.surfaces))
	}
	if anchor := backend.surfaces[0].spec.Anchor; anchor != (ui.Rect{X: 80, Y: 79, W: 10, H: 10}) {
		t.Fatalf("menu did not use the original screen contact: anchor=%+v", anchor)
	}
	parent.TouchUp(4, 82, 77)
	parent.FingerUp(82, 77)
	if !open || len(backend.surfaces) != 1 || clicks != 0 {
		t.Fatalf("lifting the long press should leave one menu and no child activation: menus=%d clicks=%d", len(backend.surfaces), clicks)
	}
	child := ui.NewTester(backend.surfaces[0].view, 144, 100)
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	parent.TouchDown(5, 80, 75)
	parent.FingerDown(80, 75)
	parent.TouchUp(5, 80, 75)
	parent.FingerUp(80, 75)
	if clicks != 1 || open {
		t.Fatalf("an ordinary tap should still activate the child once: clicks=%d open=%v", clicks, open)
	}
}
