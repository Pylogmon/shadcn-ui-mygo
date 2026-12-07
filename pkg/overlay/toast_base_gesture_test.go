package overlay

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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
			entry := &toastGestureProbe{toastEntry: toastEntry{options: ToastOptions{Layout: ToastLayoutBase}}}
			props, position := ToasterProps{}, ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.UsePointer(test.device, .5)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			r.Advance(10 * time.Millisecond)
			r.MoveTo(ui.Point{X: 220 + test.delta, Y: 150})
			if test.delta == -81 && entry.offset().X != -9 {
				t.Fatalf("reverse travel should use signed square root: %v", entry.offset())
			}
			r.Release(ui.Point{X: 220 + test.delta, Y: 150})
			if got := entry.pending == toastDismiss; got != test.dismiss {
				t.Fatalf("dismiss=%v want=%v drag=%v", got, test.dismiss, entry.offset())
			}
			if !test.dismiss {
				r.Advance(520 * time.Millisecond)
				if entry.offset() != (ui.Point{}) || entry.swiping() || r.FrameRequested() {
					t.Fatalf("card did not settle after short drag: drag=%v frame=%v", entry.offset(), r.FrameRequested())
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
			entry := &toastGestureProbe{toastEntry: toastEntry{options: ToastOptions{Layout: ToastLayoutBase}}}
			props := ToasterProps{SwipeDirections: test.directions}
			position := ToastBottomRight
			r := toastGestureTester(entry, &props, &position)
			r.Press(ui.Point{X: 220, Y: 150}, 0)
			for _, p := range test.moves {
				r.MoveTo(ui.Point{X: 220 + p.X, Y: 150 + p.Y})
			}
			if entry.offset() != test.drag {
				t.Fatalf("dragging painted %v, want %v", entry.offset(), test.drag)
			}
			last := test.moves[len(test.moves)-1]
			r.Release(ui.Point{X: 220 + last.X, Y: 150 + last.Y})
			if got := entry.pending == toastDismiss; got != test.dismiss {
				t.Fatalf("dismiss=%v want=%v", got, test.dismiss)
			}
		})
	}
}

func TestBaseToastSwipeFreezesPaintedStackDuringTouchCapture(t *testing.T) {
	var state ToasterState
	props := ToasterProps{Position: ToastBottomLeft, Width: 200, SwipeDirections: []ToastSwipeDirection{ToastSwipeRight}}
	fill := s.RGB(201, 23, 45)
	showBaseMotionToast(&state, "older", 80, fill, nil)
	showBaseMotionToast(&state, "front", 80, s.RGB(35, 69, 201), nil)
	r := ui.NewTester(toastTestView(&state, &props), 800, 500)
	r.Advance(time.Second)
	r.MoveTo(ui.Point{X: 100, Y: 460})
	r.Advance(160 * time.Millisecond)
	r.Frame()
	before := baseMotionPixels(r, fill)
	if before.Empty() || before.Dx() >= 200 || before.Min.Y >= 392 {
		t.Fatalf("expected the older card to be visibly expanding: %v", before)
	}
	x := float32((before.Min.X + before.Max.X) / 2)
	y := float32((before.Min.Y + before.Max.Y) / 2)
	r.UsePointer(ui.PointerTouch, .5)
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(160 * time.Millisecond)
	if held := baseMotionPixels(r, fill); held != before {
		t.Fatalf("touch-down should hold the painted pose: before=%v held=%v", before, held)
	}
	r.MoveTo(ui.Point{X: x + 55, Y: y})
	dragged := baseMotionPixels(r, fill)
	if math.Abs(float64(dragged.Min.X-before.Min.X-55)) > 1 || dragged.Min.Y != before.Min.Y {
		t.Fatalf("touch should track window DIPs while the card is scaled: before=%v dragged=%v", before, dragged)
	}
	r.CancelPress()
	if len(state.Toasts()) != 2 {
		t.Fatal("system touch cancellation committed a swipe past threshold")
	}
	r.Advance(550 * time.Millisecond)
	if state.viewport.Peek().dragging.Peek() || r.FrameRequested() {
		t.Fatalf("canceled swipe left a drag or requested frames: frame=%v", r.FrameRequested())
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
			r := ui.NewTester(func() {
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).OnHover(func(over bool) { outsideHovered = over })
				view()
			}, 800, 500)
			r.Advance(520 * time.Millisecond)
			front := toastTestNode(t, r, "front").Bounds
			x := front.X + front.W/2
			r.MoveTo(ui.Point{X: x, Y: front.Y + front.H/2})
			if !state.viewport.Peek().expanded.Peek() {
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
			r.MoveTo(ui.Point{X: x, Y: y})
			r.Advance(1500 * time.Millisecond)
			if outsideHovered || !state.viewport.Peek().expanded.Peek() || len(state.Toasts()) != 2 {
				t.Fatalf("moving through the gap lost hover or resumed the timer: underlying hover=%v expanded=%v live=%v", outsideHovered, state.viewport.Peek().expanded.Peek(), state.Toasts())
			}
			r.MoveTo(ui.Point{X: x + front.W, Y: y})
			if !outsideHovered || state.viewport.Peek().expanded.Peek() {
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
			r.MoveTo(ui.Point{X: x, Y: y})
			r.Advance(520 * time.Millisecond)
			if startAtGap {
				y = front.Y - 6
				r.MoveTo(ui.Point{X: x, Y: y})
			}
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x - 250, Y: y})
			r.Advance(3 * time.Second)
			if len(state.Toasts()) != 2 {
				t.Fatal("captured press should pause the timer outside the stack")
			}
			r.Release(ui.Point{X: x - 250, Y: y})
			r.Advance(2300 * time.Millisecond)
			if got := state.Toasts(); len(got) != 1 || got[0].Title != "front" || state.viewport.Peek().expanded.Peek() {
				t.Fatalf("outside release left the stack open or stalled its timer: expanded=%v live=%v", state.viewport.Peek().expanded.Peek(), got)
			}
		})
	}
}
