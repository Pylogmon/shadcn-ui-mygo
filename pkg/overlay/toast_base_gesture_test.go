package overlay

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBaseToastSwipeUsesAllowedDistanceForMouseAndTouch(t *testing.T) {
	for _, test := range []struct {
		name    string
		device  ui.PointerType
		delta   float32
		dismiss bool
	}{
		{name: "mouse distance exactly 40", device: ui.PointerMouse, delta: 40},
		{name: "mouse distance over 40", device: ui.PointerMouse, delta: 41, dismiss: true},
		{name: "touch short flick", device: ui.PointerTouch, delta: 20},
		{name: "touch distance over 40", device: ui.PointerTouch, delta: 41, dismiss: true},
		{name: "touch fast opposite direction", device: ui.PointerTouch, delta: -81},
	} {
		t.Run(test.name, func(t *testing.T) {
			entry := &toastEntry{options: ToastOptions{Layout: ToastLayoutBase}}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.UsePointer(test.device, .5)
			r.Press(220, 150)
			r.Advance(10 * time.Millisecond)
			r.Move(220+test.delta, 150)
			if test.delta == -81 && entry.drag.X != -9 {
				t.Fatalf("reverse travel should use signed square root: %v", entry.drag)
			}
			r.Release(220+test.delta, 150)
			if got := entry.pending == toastDismiss; got != test.dismiss {
				t.Fatalf("dismiss=%v want=%v drag=%v", got, test.dismiss, entry.drag)
			}
			if !test.dismiss {
				r.Advance(520 * time.Millisecond)
				if entry.drag != (ui.Point{}) || entry.swiping || r.FramePending() {
					t.Fatalf("card did not settle after short drag: drag=%v frame=%v", entry.drag, r.FramePending())
				}
			}
		})
	}
}

func TestBaseToastSwipeReversalAndDirectionLock(t *testing.T) {
	for _, test := range []struct {
		name       string
		directions []ToastSwipeDirection
		moves      []ui.Point
		drag       ui.Point
		dismiss    bool
	}{
		{"reversing cancels past threshold", nil, []ui.Point{{X: 15}, {X: 70}, {X: 55}}, ui.Point{X: 55}, false},
		{"another 41 DIP restores dismissal", nil, []ui.Point{{X: 15}, {X: 70}, {X: 55}, {X: 96}}, ui.Point{X: 96}, true},
		{"two-way direction accepts reversal", []ToastSwipeDirection{ToastSwipeRight, ToastSwipeLeft}, []ui.Point{{X: 15}, {X: 70}, {X: 55}}, ui.Point{X: 55}, true},
		{"one axis accepts diagonal travel", []ToastSwipeDirection{ToastSwipeRight}, []ui.Point{{X: 42, Y: 70}}, ui.Point{X: 42}, true},
		{"two axes lock to first real movement", nil, []ui.Point{{X: .5}, {X: 1, Y: 3}, {X: 58, Y: 10}}, ui.Point{Y: 10}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			entry := &toastEntry{options: ToastOptions{Layout: ToastLayoutBase}}
			props := ToasterProps{SwipeDirections: test.directions}
			position := ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.Press(220, 150)
			for _, p := range test.moves {
				r.Move(220+p.X, 150+p.Y)
			}
			if entry.drag != test.drag {
				t.Fatalf("dragging painted %v, want %v", entry.drag, test.drag)
			}
			last := test.moves[len(test.moves)-1]
			r.Release(220+last.X, 150+last.Y)
			if got := entry.pending == toastDismiss; got != test.dismiss {
				t.Fatalf("dismiss=%v want=%v", got, test.dismiss)
			}
		})
	}
}

func TestBaseToastSwipeFreezesPaintedStackDuringTouchCapture(t *testing.T) {
	var state ToasterState
	props := ToasterProps{Position: ToastBottomLeft, Width: 200, SwipeDirections: []ToastSwipeDirection{ToastSwipeRight}}
	fill := ui.RGB(201, 23, 45)
	showBaseMotionToast(&state, "older", 80, fill, nil)
	showBaseMotionToast(&state, "front", 80, ui.RGB(35, 69, 201), nil)
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	r.Move(100, 460)
	r.Advance(160 * time.Millisecond)
	r.Frame()
	before := baseMotionPixels(r, fill)
	if before.Empty() || before.Dx() >= 200 || before.Min.Y >= 392 {
		t.Fatalf("expected the older card to be visibly expanding: %v", before)
	}
	x := float32((before.Min.X + before.Max.X) / 2)
	y := float32((before.Min.Y + before.Max.Y) / 2)
	r.UsePointer(ui.PointerTouch, .5)
	r.Press(x, y)
	r.Advance(160 * time.Millisecond)
	if held := baseMotionPixels(r, fill); held != before {
		t.Fatalf("touch-down should hold the painted pose: before=%v held=%v", before, held)
	}
	r.Move(x+55, y)
	dragged := baseMotionPixels(r, fill)
	if math.Abs(float64(dragged.Min.X-before.Min.X-55)) > 1 || dragged.Min.Y != before.Min.Y {
		t.Fatalf("touch should track window DIPs while the card is scaled: before=%v dragged=%v", before, dragged)
	}
	r.CancelPress()
	if len(state.Toasts()) != 2 {
		t.Fatal("system touch cancellation committed a swipe past threshold")
	}
	r.Advance(550 * time.Millisecond)
	if state.entries[0].drag != (ui.Point{}) || state.entries[0].swiping || r.FramePending() {
		t.Fatalf("canceled swipe left a drag or requested frames: drag=%v frame=%v", state.entries[0].drag, r.FramePending())
	}
}

func TestBaseToastKeepsStackOpenAcrossCardGap(t *testing.T) {
	for _, position := range []ToastPosition{ToastBottomLeft, ToastTopLeft} {
		t.Run(string(position), func(t *testing.T) {
			var state ToasterState
			props := ToasterProps{Position: position, Width: 200}
			state.Show(ui.Toast{Title: "older", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
			state.Show(ui.Toast{Title: "front", Timeout: time.Second}, ToastOptions{Layout: ToastLayoutBase})
			var outsideHovered bool
			view := toastTestView(&state, &props)
			r := ui.NewTester(func(c *ui.Context) {
				outsideHovered = ui.Box(c).Fill().Hovered()
				view(c)
			}, 800, 500)
			r.Advance(520 * time.Millisecond)
			front := toastTestNode(t, r, "front").Bounds
			x := front.X + front.W/2
			r.Move(x, front.Y+front.H/2)
			if !state.expanded {
				t.Fatal("hover did not open the stack")
			}
			r.Advance(520 * time.Millisecond)
			front = toastTestNode(t, r, "front").Bounds
			older := toastTestNode(t, r, "older").Bounds
			low, high := older.Y+older.H, front.Y
			if position == ToastTopLeft {
				low, high = front.Y+front.H, older.Y
			}
			if high-low != 12 {
				t.Fatalf("expected a 12 DIP gap: front=%v older=%v gap=%v", front, older, high-low)
			}
			y := (low + high) / 2
			r.Move(x, y)
			r.Advance(1500 * time.Millisecond)
			if outsideHovered || !state.expanded || len(state.Toasts()) != 2 {
				t.Fatalf("moving through the gap lost hover or resumed the timer: underlying hover=%v expanded=%v live=%v", outsideHovered, state.expanded, state.Toasts())
			}
			r.Move(x+front.W, y)
			if !outsideHovered || state.expanded {
				t.Fatal("moving past the stack did not collapse it and return hover to the app")
			}
			r.Advance(1100 * time.Millisecond)
			if len(state.Toasts()) != 1 {
				t.Fatal("timer did not resume when the pointer left the gap")
			}
		})
	}
}

func TestBaseToastResumesTimerAfterReleaseOutsideStack(t *testing.T) {
	for _, startAtGap := range []bool{false, true} {
		name := "card"
		if startAtGap {
			name = "gap"
		}
		t.Run(name, func(t *testing.T) {
			var state ToasterState
			props := ToasterProps{Width: 200, SwipeDirections: []ToastSwipeDirection{ToastSwipeRight}}
			state.Show(ui.Toast{Title: "older", Timeout: 2 * time.Second}, ToastOptions{Layout: ToastLayoutBase})
			state.Show(ui.Toast{Title: "front", Timeout: -1}, ToastOptions{Layout: ToastLayoutBase})
			r := ui.NewTester(toastTestView(&state, &props), 800, 500)
			r.Advance(520 * time.Millisecond)
			front := toastTestNode(t, r, "front").Bounds
			x, y := front.X+front.W/2, front.Y+front.H/2
			r.Move(x, y)
			r.Advance(520 * time.Millisecond)
			if startAtGap {
				y = front.Y - 6
				r.Move(x, y)
			}
			r.Press(x, y)
			r.Move(x-250, y)
			r.Advance(3 * time.Second)
			if len(state.Toasts()) != 2 {
				t.Fatal("captured press should pause the timer outside the stack")
			}
			r.Release(x-250, y)
			r.Advance(2300 * time.Millisecond)
			if got := state.Toasts(); len(got) != 1 || got[0].Title != "front" || state.expanded {
				t.Fatalf("outside release left the stack open or stalled its timer: expanded=%v live=%v", state.expanded, got)
			}
		})
	}
}
