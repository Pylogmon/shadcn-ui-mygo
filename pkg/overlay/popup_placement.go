package overlay

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

// PopoverAlign selects how the popup aligns to the edge of its trigger.
type PopoverAlign uint8

const (
	PopoverAlignDefault PopoverAlign = iota
	PopoverAlignStart
	PopoverAlignCenter
	PopoverAlignEnd
)

func finitePopupOffset(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func popupPlacement(anchor ui.Element, side Placement, align PopoverAlign, gap, offset float32) (ui.Placement, float32) {
	c := ui.Current()
	direction := ui.Untrack(c.Direction)
	anchor.Children(func() { direction = ui.Untrack(c.Direction) })
	rtl := direction == ui.RightToLeft
	if side == InlineStart {
		side = logicalSide(Left, true, direction)
	} else if side == InlineEnd {
		side = logicalSide(Right, true, direction)
	}
	place := ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: gap}
	switch side {
	case Top:
		place.Side = ui.SideTop
	case Left:
		place.Side = ui.SideLeft
	case Right:
		place.Side = ui.SideRight
	}
	switch {
	case align == PopoverAlignStart || align == PopoverAlignDefault && place.Side == ui.SideBottom:
		place.Align = s.Start
	case align == PopoverAlignEnd:
		place.Align = s.End
		offset = -offset
	}
	if rtl && (place.Side == ui.SideBottom || place.Side == ui.SideTop) {
		offset = -offset
	}
	if !finitePopupOffset(offset) {
		offset = 0
	}
	return place, offset
}

func settlePopupMotionOnPreferenceChange() {
	c := ui.Current()
	reduced := ui.Untrack(c.Preferences).ReduceMotion
	ui.Watch(func() bool { return c.Preferences().ReduceMotion }, func(value, _ bool) {
		if value && !reduced {
			// Complete the native exit copies on the next commit.
			c.DisableAnimations()
		}
		reduced = value
	})
}

func popupEntryMotion(panel ui.Element, placement ui.Placement, offset float32, exit bool) {
	reduced := motion.ReducedSource()
	animation := ui.Animation{Duration: motion.Fast, Ease: ui.CubicBezier(.25, .1, .25, 1)}
	progress := ui.NewAnimated(0, animation)
	ui.Watch(reduced, func(reduce, _ bool) {
		if reduce {
			progress.Jump(1)
		} else {
			progress.Set(1)
		}
	})
	panel.Style(s.Opacity(progress.Get), s.Scale(func() float32 { return .95 + .05*progress.Get() }),
		s.Dynamic(func() s.Attr {
			side := panel.AttachedPlacement().Side
			if side == 0 {
				side = placement.Side
			}
			x, y := offset, float32(0)
			if placement.Side == ui.SideLeft || placement.Side == ui.SideRight {
				x, y = 0, offset
			}
			distance := 8 * (1 - progress.Get())
			switch side {
			case ui.SideTop:
				y += distance
			case ui.SideLeft:
				x += distance
			case ui.SideRight:
				x -= distance
			default:
				y -= distance
			}
			return s.Of(s.X(x), s.Y(y))
		}))
	if exit {
		transition := &ui.Transition{Animation: animation, ExitDuration: motion.Fast, Colors: true}
		panel.Style(s.When(func() bool { return !reduced() }, ui.Animate(transition), s.Exit(s.Scale(.95), s.Opacity(0))))
	}
}
