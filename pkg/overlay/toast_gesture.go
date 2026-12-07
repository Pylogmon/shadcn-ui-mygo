package overlay

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

func toastSwipeDirections(props ToasterProps, position ToastPosition) []ToastSwipeDirection {
	if props.SwipeDirections != nil {
		return props.SwipeDirections
	}
	switch toastValidPosition(position) {
	case ToastTopLeft:
		return []ToastSwipeDirection{ToastSwipeTop, ToastSwipeLeft}
	case ToastTopCenter:
		return []ToastSwipeDirection{ToastSwipeTop}
	case ToastTopRight:
		return []ToastSwipeDirection{ToastSwipeTop, ToastSwipeRight}
	case ToastBottomLeft:
		return []ToastSwipeDirection{ToastSwipeBottom, ToastSwipeLeft}
	case ToastBottomCenter:
		return []ToastSwipeDirection{ToastSwipeBottom}
	default:
		return []ToastSwipeDirection{ToastSwipeBottom, ToastSwipeRight}
	}
}

func toastSwipeAmount(total ui.Point, axis int, directions []ToastSwipeDirection) ui.Point {
	var top, right, bottom, left bool
	for _, direction := range directions {
		switch direction {
		case ToastSwipeTop:
			top = true
		case ToastSwipeRight:
			right = true
		case ToastSwipeBottom:
			bottom = true
		case ToastSwipeLeft:
			left = true
		}
	}
	dampen := func(amount float32, allowed bool) float32 {
		if allowed {
			return amount
		}
		return amount / (1.5 + float32(math.Abs(float64(amount)))/20)
	}
	if axis == 1 && (left || right) {
		return ui.Point{X: dampen(total.X, total.X < 0 && left || total.X > 0 && right)}
	}
	if axis == 2 && (top || bottom) {
		return ui.Point{Y: dampen(total.Y, total.Y < 0 && top || total.Y > 0 && bottom)}
	}
	return ui.Point{}
}

type toastGesture struct {
	x, y     *ui.Animated
	dragging *ui.Signal[bool]
	exit     *ui.Signal[ui.Point]
}

func bindToastSwipe(card ui.Element, e *toastEntry, directions []ToastSwipeDirection, view *toastViewport, dismiss func(toastReason)) *toastGesture {
	base := e.options.Layout == ToastLayoutBase
	returnAnimation := ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.CubicBezier(.25, .1, .25, 1)}
	if base {
		returnAnimation = ui.Animation{Duration: 500 * time.Millisecond, Ease: motion.EaseOut}
	}
	gesture := &toastGesture{x: ui.NewAnimated(0, returnAnimation), y: ui.NewAnimated(0, returnAnimation),
		dragging: ui.NewSignal(false), exit: ui.NewSignal(ui.Point{})}
	if len(directions) == 0 {
		return gesture
	}
	c := ui.Current()
	var origin ui.Point
	var started time.Time
	var baseState baseToastSwipeState
	held, axis := false, 0
	endDrag := func() {
		if held {
			view.dragging.Set(false)
		}
		held = false
		gesture.dragging.Set(false)
	}
	reset := func() {
		endDrag()
		if motion.ReducedIn(c) {
			gesture.x.Jump(0)
			gesture.y.Jump(0)
		} else {
			gesture.x.Set(0)
			gesture.y.Set(0)
		}
	}
	ui.OnCleanup(endDrag)
	ui.Watch(c.WindowActive().Get, func(active, _ bool) {
		if !active {
			reset()
		}
	})
	if e.revision != nil {
		ui.Watch(e.revision.Get, func(next, previous uint64) {
			if next != previous && held {
				endDrag()
				gesture.x.Jump(0)
				gesture.y.Jump(0)
			}
		})
	}
	horizontal := slices.Contains(directions, ToastSwipeLeft) || slices.Contains(directions, ToastSwipeRight)
	vertical := slices.Contains(directions, ToastSwipeTop) || slices.Contains(directions, ToastSwipeBottom)
	if horizontal {
		card.DragAxis(style.Horizontal)
	} else if vertical {
		card.DragAxis(style.Vertical)
	}
	handle := func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if e.model.Type == "loading" || !toastBool(e.options.Dismissible, true) || e.closing || e.pending != toastNone {
				return
			}
			held, origin, started = true, ev.Window, c.Now()
			view.dragging.Set(true)
			if base {
				gesture.dragging.Set(true)
			}
			axis = 0
			baseState.begin(ev.Window, ui.Point{X: gesture.x.Peek(), Y: gesture.y.Peek()})
		case ui.PointerMove:
			if !held {
				return
			}
			delta := ui.Point{X: ev.Window.X - origin.X, Y: ev.Window.Y - origin.Y}
			var offset ui.Point
			if base {
				offset = baseState.move(ev.Window, directions)
				if !baseState.real {
					return
				}
			} else {
				if axis == 0 {
					x, y := math.Abs(float64(delta.X)), math.Abs(float64(delta.Y))
					if max(x, y) <= 1 {
						return
					}
					axis = 2
					if x > y {
						axis = 1
					}
				}
				offset = toastSwipeAmount(delta, axis, directions)
			}
			gesture.dragging.Set(true)
			view.dragging.Set(true)
			gesture.x.Jump(offset.X)
			gesture.y.Jump(offset.Y)
		case ui.PointerCancel:
			reset()
		case ui.PointerRelease:
			if !held {
				return
			}
			var exitDirection ToastSwipeDirection
			if base && baseState.real && !baseState.reversed {
				delta := ui.Point{X: gesture.x.Peek() - baseState.initialDrag.X, Y: gesture.y.Peek() - baseState.initialDrag.Y}
				for _, direction := range directions {
					if baseToastDisplacement(direction, delta) > baseToastSwipeThreshold {
						exitDirection = direction
						break
					}
				}
			} else if !base && axis != 0 {
				delta := ui.Point{X: ev.Window.X - origin.X, Y: ev.Window.Y - origin.Y}
				direction := baseToastSwipeDirection(delta, axis, false)
				distance := baseToastDisplacement(direction, delta)
				elapsed := c.Now().Sub(started).Seconds()
				if slices.Contains(directions, direction) && (distance >= 45 || float64(distance) > 110*elapsed) {
					exitDirection = direction
				}
			}
			if exitDirection == "" {
				reset()
				return
			}
			endDrag()
			bounds := card.LayoutBounds()
			travel := ui.Point{X: gesture.x.Peek(), Y: gesture.y.Peek()}
			switch exitDirection {
			case ToastSwipeLeft:
				travel.X -= bounds.W
			case ToastSwipeRight:
				travel.X += bounds.W
			case ToastSwipeTop:
				travel.Y -= bounds.H
			case ToastSwipeBottom:
				travel.Y += bounds.H
			}
			gesture.exit.Set(travel)
			dismiss(toastDismiss)
		}
	}
	var finger uint64
	rawTouch := false
	card.OnTouch(func(t ui.Touch) {
		var kind ui.PointerEventKind
		switch t.Phase {
		case ui.TouchBegan:
			if rawTouch {
				return
			}
			finger, rawTouch, kind = t.ID, true, ui.PointerPress
		case ui.TouchMoved:
			kind = ui.PointerMove
		case ui.TouchEnded:
			kind = ui.PointerRelease
		case ui.TouchCanceled:
			kind = ui.PointerCancel
		}
		if t.ID != finger || !rawTouch {
			return
		}
		x, y := card.LocalToWindow(t.X, t.Y)
		handle(ui.PointerEvent{Kind: kind, Window: ui.Point{X: x, Y: y}, Pointer: ui.PointerTouch})
		if kind == ui.PointerRelease || kind == ui.PointerCancel {
			rawTouch = false
		}
	}).OnPointer(func(event ui.PointerEvent) {
		// A native touch contact already supplies both axes. Some adapters
		// also send a compatibility press for the same finger.
		if !rawTouch {
			handle(event)
		}
	})
	return gesture
}
