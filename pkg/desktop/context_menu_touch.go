package desktop

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	contextTouchDelay = 500 * time.Millisecond
	contextTouchSlop  = 10
	contextTouchSize  = 10
)

type contextTouchKey struct{ menu string }

type contextTouchPress struct {
	pressed  bool
	deadline time.Time
	origin   ui.Point
}

// Read the native press without replacing the caller's input handlers. The
// target owns the press, so release or capture cancellation ends the gesture.
func (s *contextTouchPress) advance(c *ui.Context, target ui.Element, blocked bool) (ui.Rect, bool) {
	pointer, _, held := target.PressedPointer()
	button, _ := target.PressedButton()
	if !held || pointer != ui.PointerTouch || button != 0 {
		*s = contextTouchPress{}
		return ui.Rect{}, false
	}
	root := c.Root()
	x, y, _ := root.PointerPosition()
	x, y = root.LocalToWindow(x, y)
	zoom := c.Zoom()
	point := ui.Point{X: x * zoom, Y: y * zoom}
	if !s.pressed {
		s.pressed = true
		if target.PressedInside() {
			s.origin, s.deadline = point, c.Now().Add(contextTouchDelay)
		}
	}
	if s.deadline.IsZero() {
		return ui.Rect{}, false
	}
	if blocked || c.WindowHidden() || !c.WindowActive() ||
		math.Abs(float64(point.X-s.origin.X)) > contextTouchSlop || math.Abs(float64(point.Y-s.origin.Y)) > contextTouchSlop {
		s.deadline = time.Time{}
		return ui.Rect{}, false
	}
	if left := s.deadline.Sub(c.Now()); left > 0 {
		c.After(left)
		return ui.Rect{}, false
	}
	s.deadline = time.Time{}
	return ui.Rect{X: s.origin.X / zoom, Y: s.origin.Y / zoom, W: contextTouchSize / zoom, H: contextTouchSize / zoom}, true
}
