package overlay

import (
	"github.com/egoist/mygo/ui"
	"math"
	"slices"
)

const baseToastSwipeThreshold = 40

type baseToastSwipeState struct {
	start, previous, reversal, initialDrag ui.Point
	axis                                   int
	real, reversed                         bool
	intended                               ToastSwipeDirection
	intendedDistance                       float32
}

func (s *baseToastSwipeState) begin(at, drag ui.Point) {
	s.start, s.previous, s.reversal = at, at, at
	s.initialDrag = drag
	s.axis, s.intended, s.intendedDistance = 0, "", 0
	s.real, s.reversed = false, false
}

func (s *baseToastSwipeState) move(at ui.Point, directions []ToastSwipeDirection) ui.Point {
	left, right := slices.Contains(directions, ToastSwipeLeft), slices.Contains(directions, ToastSwipeRight)
	up, down := slices.Contains(directions, ToastSwipeTop), slices.Contains(directions, ToastSwipeBottom)
	horizontal, vertical := left || right, up || down
	if (at.X < s.previous.X && at.X > s.reversal.X) || (at.X > s.previous.X && at.X < s.reversal.X) {
		s.reversal.X = at.X
	}
	if (at.Y < s.previous.Y && at.Y > s.reversal.Y) || (at.Y > s.previous.Y && at.Y < s.reversal.Y) {
		s.reversal.Y = at.Y
	}
	s.previous = at
	delta := ui.Point{X: at.X - s.start.X, Y: at.Y - s.start.Y}
	absX, absY := math.Abs(float64(delta.X)), math.Abs(float64(delta.Y))
	if !s.real && math.Hypot(absX, absY) >= 1 {
		s.real = true
		if horizontal && vertical {
			s.axis = 2
			if absX > absY {
				s.axis = 1
			}
		}
	}
	if s.intended == "" {
		candidate := baseToastSwipeDirection(delta, s.axis, absX >= absY)
		if slices.Contains(directions, candidate) {
			s.intended = candidate
			s.intendedDistance = baseToastDisplacement(candidate, delta)
		}
	} else {
		recent := ui.Point{X: at.X - s.reversal.X, Y: at.Y - s.reversal.Y}
		distance := baseToastDisplacement(s.intended, recent)
		if distance > baseToastSwipeThreshold {
			s.reversed = false
		} else if !(left && right) && !(up && down) && s.intendedDistance-distance >= 10 {
			s.reversed = true
		}
	}
	drag := s.initialDrag
	if horizontal && s.axis != 2 {
		drag.X += baseToastDampen(delta.X, left, right)
	}
	if vertical && s.axis != 1 {
		drag.Y += baseToastDampen(delta.Y, up, down)
	}
	return drag
}

func baseToastSwipeDirection(delta ui.Point, axis int, horizontal bool) ToastSwipeDirection {
	if axis == 1 || axis == 0 && horizontal {
		if delta.X < 0 {
			return ToastSwipeLeft
		}
		if delta.X > 0 {
			return ToastSwipeRight
		}
	} else if delta.Y < 0 {
		return ToastSwipeTop
	} else if delta.Y > 0 {
		return ToastSwipeBottom
	}
	return ""
}

func baseToastDisplacement(direction ToastSwipeDirection, delta ui.Point) float32 {
	switch direction {
	case ToastSwipeLeft:
		return -delta.X
	case ToastSwipeRight:
		return delta.X
	case ToastSwipeTop:
		return -delta.Y
	case ToastSwipeBottom:
		return delta.Y
	}
	return 0
}

func baseToastDampen(delta float32, negative, positive bool) float32 {
	if delta < 0 && !negative || delta > 0 && !positive {
		return float32(math.Copysign(math.Sqrt(math.Abs(float64(delta))), float64(delta)))
	}
	return delta
}
