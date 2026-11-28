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
	raw      bool
	contact  uint64
	deadline time.Time
	origin   ui.Point
}

func (s *contextTouchPress) advance(c *ui.Context, target ui.Element, blocked bool) (ui.Rect, bool) {
	// The native recognizer starts at finger-down, even inside a scroll
	// view, and consumes the eventual click. Preserve the caller's handlers.
	longPressed := target.LongPressed()
	pointer, _, held := target.PressedPointer()
	button, _ := target.PressedButton()
	held = held && pointer == ui.PointerTouch && button == 0
	blocked = blocked || c.WindowHidden() || !c.WindowActive()
	if contacts := target.Touches(); s.raw || len(contacts) > 0 {
		return s.advanceContact(c, target, contacts, held, longPressed, blocked)
	}
	if !held && !longPressed {
		*s = contextTouchPress{}
		return ui.Rect{}, false
	}
	root := c.Root()
	x, y, _ := root.PointerPosition()
	point := contextTouchPoint(root, x, y, c.Zoom())
	if !s.pressed {
		s.pressed = true
		if longPressed || target.PressedInside() {
			s.origin, s.deadline = point, c.Now().Add(contextTouchDelay)
		}
	}
	if !s.accepts(point, blocked) {
		return ui.Rect{}, false
	}
	if left := s.deadline.Sub(c.Now()); !longPressed && left > 0 {
		// Direct touch pointer presses can be delivered without the
		// native finger recognizer, including on injected backends.
		c.After(left)
		return ui.Rect{}, false
	}
	return s.openAtContact(c.Zoom()), true
}

func (s *contextTouchPress) advanceContact(c *ui.Context, target ui.Element, contacts []ui.Touch, held, longPressed, blocked bool) (ui.Rect, bool) {
	for _, finger := range contacts {
		if finger.Phase >= ui.TouchEnded {
			continue
		}
		zoom := c.Zoom()
		if !s.raw || s.contact != finger.ID {
			*s = contextTouchPress{raw: true, contact: finger.ID}
			if finger.Phase == ui.TouchBegan {
				s.origin = contextTouchPoint(target, finger.StartX, finger.StartY, zoom)
				s.deadline = c.Now().Add(contextTouchDelay)
			}
		}
		for _, other := range c.Root().Touches() {
			if other.ID != finger.ID && other.Phase < ui.TouchEnded {
				blocked = true
				break
			}
		}
		if s.accepts(contextTouchPoint(target, finger.X, finger.Y, zoom), blocked) && longPressed {
			return s.openAtContact(zoom), true
		}
		return ui.Rect{}, false
	}
	// Raw lift can precede the synthesized pointer-up. Keep the old
	// press from arming the direct-pointer fallback in between.
	s.deadline = time.Time{}
	if !held {
		*s = contextTouchPress{}
	}
	return ui.Rect{}, false
}

func contextTouchPoint(element ui.Element, x, y, zoom float32) ui.Point {
	x, y = element.LocalToWindow(x, y)
	return ui.Point{X: x * zoom, Y: y * zoom}
}

func (s *contextTouchPress) accepts(point ui.Point, blocked bool) bool {
	if blocked || math.Abs(float64(point.X-s.origin.X)) > contextTouchSlop || math.Abs(float64(point.Y-s.origin.Y)) > contextTouchSlop {
		s.deadline = time.Time{}
	}
	return !s.deadline.IsZero()
}

func (s *contextTouchPress) openAtContact(zoom float32) ui.Rect {
	s.deadline = time.Time{}
	return ui.Rect{X: s.origin.X / zoom, Y: s.origin.Y / zoom, W: contextTouchSize / zoom, H: contextTouchSize / zoom}
}
