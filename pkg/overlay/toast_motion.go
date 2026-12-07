package overlay

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

const (
	baseToastMotionDuration = 500 * time.Millisecond
	toastExitDuration       = 200 * time.Millisecond
)

func toastExitTime(layout ToastLayout) time.Duration {
	if layout == ToastLayoutBase {
		return baseToastMotionDuration
	}
	return toastExitDuration
}

type toastCardPose struct {
	distance, frontHeight, height, edge float32
	index                               int
	visible, back, measured             bool
}

func bindToastMotion(card ui.Element, e *toastEntry, top bool, pose func() toastCardPose, gesture *toastGesture) {
	c := ui.Current()
	base := e.options.Layout == ToastLayoutBase
	duration := 400 * time.Millisecond
	if base {
		duration = baseToastMotionDuration
	}
	movement := ui.Animation{Duration: duration, Ease: motion.EaseOut}
	stack := ui.NewAnimated(0, movement)
	scale := ui.NewAnimated(1, movement)
	alpha := ui.NewAnimated(1, movement)
	exitX := ui.NewAnimated(0, movement)
	exitY := ui.NewAnimated(0, movement)
	entryY := ui.NewAnimated(0, movement)
	initial := true
	direction := float32(-1)
	if top {
		direction = 1
	}
	card.Style(style.Scale(scale.Get), style.Opacity(alpha.Get), style.X(func() float32 {
		return gesture.x.Get() + exitX.Get()
	}), style.Y(func() float32 {
		return direction*stack.Get() + entryY.Get() + gesture.y.Get() + exitY.Get()
	}))
	ui.Watch(func() struct {
		geometry                 toastCardPose
		dragging, exiting, quiet bool
	} {
		return struct {
			geometry                 toastCardPose
			dragging, exiting, quiet bool
		}{pose(), gesture.dragging.Get(), e.exiting.Get(), motion.ReducedIn(c)}
	}, func(next, previous struct {
		geometry                 toastCardPose
		dragging, exiting, quiet bool
	}) {
		p := next.geometry
		set := func(value *ui.Animated, v float32) {
			if next.quiet || initial {
				value.Jump(v)
			} else {
				value.Set(v)
			}
		}
		if next.exiting {
			if previous.exiting {
				return
			}
			travel := gesture.exit.Peek()
			animation := ui.Animation{Duration: toastExitTime(e.options.Layout), Ease: motion.EaseOut}
			if travel == (ui.Point{}) {
				travel.Y = -direction * (p.height + p.edge + stack.Peek())
			} else {
				travel.X -= gesture.x.Peek()
				travel.Y -= gesture.y.Peek()
				if base {
					travel.X *= 1.6
					travel.Y *= 1.6
				}
			}
			exitX.Animate(travel.X, animation)
			exitY.Animate(travel.Y, animation)
			if !base {
				alpha.Animate(0, animation)
			}
			return
		}
		if next.dragging {
			stack.Stop()
			scale.Stop()
			entryY.Stop()
			return
		}
		zoom, opacity := float32(1), float32(1)
		offset := p.distance
		if p.back {
			factor := float32(.05)
			if base {
				factor = .1
			}
			zoom = max(.75, 1-factor*float32(p.index))
			offset += max(0, p.frontHeight-p.height*zoom)
		}
		if !p.visible {
			opacity = 0
		}
		set(stack, offset)
		set(scale, zoom)
		set(alpha, opacity)
		set(exitX, 0)
		set(exitY, 0)
		if p.visible && !next.quiet && (initial || p.measured && !previous.geometry.measured) {
			entryY.Jump(-direction * (p.height + p.edge + offset + 44))
			if p.measured {
				entryY.Set(0)
			}
		}
		initial = false
	})
}
