package overlay

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

// DrawerSwipeAreaProps configures an opening gesture at a window edge.
type DrawerSwipeAreaProps struct {
	Side           Placement
	LogicalSide    bool
	Thickness      float32
	Disabled       bool
	DisabledSource func() bool
}

type drawerSwipeKey struct {
	ctx  *ui.Context
	open *ui.Signal[bool]
}

type drawerOpeningSwipe struct {
	distance *ui.Signal[float32]
	target   *drawerSwipeTarget
	users    int
	capture  *drawerEdgeGesture
}

type drawerSwipeTarget struct {
	extent    func() float32
	onOpening func()
}

var drawerSwipes sync.Map // map[drawerSwipeKey]*drawerOpeningSwipe

func retainDrawerSwipe(c *ui.Context, open *ui.Signal[bool]) *drawerOpeningSwipe {
	key := drawerSwipeKey{c, open}
	value, ok := drawerSwipes.Load(key)
	var swipe *drawerOpeningSwipe
	if ok {
		swipe = value.(*drawerOpeningSwipe)
	} else {
		swipe = &drawerOpeningSwipe{distance: ui.NewSignal(float32(0))}
		drawerSwipes.Store(key, swipe)
	}
	swipe.users++
	ui.OnCleanup(func() {
		swipe.users--
		if swipe.users == 0 {
			drawerSwipes.Delete(key)
		}
	})
	return swipe
}

type drawerEdgeGesture struct {
	origin                    ui.Point
	start, prior, peak, speed float32
	started, rejected         bool
	sampled                   time.Time
}

func DrawerSwipeArea(open *ui.Signal[bool], p DrawerSwipeAreaProps) ui.Element {
	c := ui.Current()
	reduce := motion.ReducedSource()
	area := ui.Box().Style(style.Position(style.Absolute)).KeepFocus().AccessHidden(true)
	if open == nil {
		return area.Style(style.Width(0), style.Height(0)).IgnoreInput(true)
	}
	side := ui.NewMemo(func() Placement { return logicalSide(p.Side, p.LogicalSide, c.Direction()) })
	thickness, valid := modalDimension(p.Thickness, 24)
	axis := style.Vertical
	if p.Side == Left || p.Side == Right {
		axis = style.Horizontal
	}
	area.Style(style.Dynamic(func() style.Attr {
		switch side.Get() {
		case Top:
			return style.Of(style.Top(0), style.Left(0), style.Right(0), style.Height(thickness))
		case Left:
			return style.Of(style.Left(0), style.Top(0), style.Bottom(0), style.Width(thickness))
		case Right:
			return style.Of(style.Right(0), style.Top(0), style.Bottom(0), style.Width(thickness))
		default:
			return style.Of(style.Bottom(0), style.Left(0), style.Right(0), style.Height(thickness))
		}
	}))
	if !valid {
		return area.IgnoreInput(true)
	}
	enabled := func() bool {
		disabled := p.Disabled
		if p.DisabledSource != nil {
			disabled = p.DisabledSource()
		}
		return !disabled && c.WindowActive().Get()
	}
	swipe := retainDrawerSwipe(c, open)
	gesture := &drawerEdgeGesture{}
	rollback := ui.NewAnimated(0, ui.Animation{Duration: 400 * time.Millisecond, Ease: motion.EaseOut})
	rollingBack := false
	ui.Watch(rollback.Get, func(distance, _ float32) {
		if rollingBack && swipe.capture == gesture {
			swipe.distance.Set(distance)
			if distance <= 0 {
				rollingBack = false
				swipe.capture = nil
			}
		}
	})
	finish := func(commit bool) {
		if swipe.capture != gesture {
			return
		}
		if commit {
			target := swipe.target
			swipe.capture = nil
			open.Set(true)
			if target != nil && target.onOpening != nil {
				target.onOpening()
			}
			return
		}
		if swipe.distance.Peek() == 0 || reduce() {
			swipe.distance.Set(0)
			swipe.capture = nil
			return
		}
		rollingBack = true
		rollback.Jump(swipe.distance.Peek())
		rollback.Set(0)
	}
	ui.OnCleanup(func() {
		if swipe.capture == gesture {
			swipe.capture = nil
			swipe.distance.Set(0)
		}
	})
	type edgeConfiguration struct {
		active bool
		side   Placement
		size   ui.Size
	}
	ui.Watch(func() edgeConfiguration {
		return edgeConfiguration{enabled(), side.Get(), c.Size().Get()}
	}, func(active, previous edgeConfiguration) {
		if !active.active || previous != (edgeConfiguration{}) && previous != active {
			finish(false)
		}
	})
	area.IgnoreInput(func() bool { return open.Get() || !enabled() }).
		DragAxis(axis).OnPointer(func(event ui.PointerEvent) {
		if event.Button != 0 || open.Peek() || !enabled() {
			return
		}
		now := c.Now()
		if event.Kind == ui.PointerPress {
			if swipe.capture != nil && swipe.capture != gesture {
				return
			}
			rollingBack = false
			*gesture = drawerEdgeGesture{origin: event.Window, start: swipe.distance.Peek(), sampled: now}
			swipe.capture = gesture
			return
		}
		if swipe.capture != gesture || rollingBack {
			return
		}
		switch event.Kind {
		case ui.PointerMove:
			delta := ui.Point{X: event.Window.X - gesture.origin.X, Y: event.Window.Y - gesture.origin.Y}
			inward := -drawerAxis(delta, side.Peek())
			cross := delta.X
			if axis == style.Horizontal {
				cross = delta.Y
			}
			if !gesture.started && !gesture.rejected && max(math.Abs(float64(inward)), math.Abs(float64(cross))) >= 1 {
				gesture.started = inward >= 1 && float64(inward) > math.Abs(float64(cross))
				gesture.rejected = !gesture.started
			}
			if gesture.started {
				if inward != gesture.prior {
					dt := max(16*time.Millisecond, now.Sub(gesture.sampled))
					gesture.speed = (inward - gesture.prior) / float32(dt.Seconds())
					gesture.prior, gesture.sampled = inward, now
				}
				gesture.peak = max(gesture.peak, inward)
				swipe.distance.Set(max(0, gesture.start+inward))
			}
		case ui.PointerRelease:
			threshold := float32(40)
			if swipe.target != nil {
				threshold = swipe.target.extent() / 2
			}
			fast := now.Sub(gesture.sampled) <= 80*time.Millisecond && gesture.speed >= 100 && gesture.peak-gesture.prior < 10
			finish(gesture.started && gesture.prior >= 1 && (swipe.distance.Peek() >= threshold || fast))
		case ui.PointerCancel:
			finish(false)
		}
	})
	return area
}
