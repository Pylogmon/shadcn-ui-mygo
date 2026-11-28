package overlay

import (
	"math"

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

type popupMotionKey struct {
	anchor uint64
	open   *bool
}

func animatedPopupBase(c *ui.Context, anchor ui.Element, state, shown *bool, build func(ui.Element)) ui.Element {
	key := popupMotionKey{anchor: anchor.ID(), open: state}
	animated := ui.Local(anchor, key, func() bool { return false })
	reduced := motion.Reduced(c)
	if !*shown && reduced && *animated {
		// MyGo may still have a painted exit for this panel. A hidden
		// transition under the same overlay key discards the old copy.
		ui.Overlay(c, func() {
			ui.Box(c).Key(key).Hidden(true).Transition(ui.ElementTransition{})
		})
		*animated = false
	}
	return ui.PopoverBase(c, anchor, shown, func(panel ui.Element) {
		panel.Key(key)
		*animated = !reduced
		build(panel)
	})
}

func popupEntryMotion(c *ui.Context, panel ui.Element, side Placement) {
	if motion.Reduced(c) {
		panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		return
	}
	entry := ui.Motion{Scale: .95, Flip: true}
	switch side {
	case Top:
		entry.Y = 8
	case Left:
		entry.X = 8
	case Right:
		entry.X = -8
	default:
		entry.Y = -8
	}
	panel.Transition(ui.ElementTransition{
		Duration: motion.Fast, ExitDuration: motion.Fast, Ease: ui.CubicBezier(.25, .1, .25, 1),
		Enter: &entry, Exit: &ui.Motion{Scale: .95},
	})
}

func attachPopup(c *ui.Context, panel, anchor ui.Element, side Placement, align PopoverAlign, gap, offset float32) Placement {
	// MyGo inherits the trigger's direction when attaching. Read that
	// direction even if the trigger itself overrides its parent's direction.
	panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart)
	var rtl bool
	panel.Children(func() { rtl = c.Direction() == ui.RightToLeft })

	switch side {
	case InlineStart:
		side = Left
		if rtl {
			side = Right
		}
	case InlineEnd:
		side = Right
		if rtl {
			side = Left
		}
	case Top, Left, Right:
	default:
		side = Bottom
	}

	if align < PopoverAlignStart || align > PopoverAlignEnd {
		align = PopoverAlignCenter
		if side == Bottom {
			align = PopoverAlignStart
		}
	}
	if !finitePopupOffset(offset) {
		offset = 0
	}
	if align == PopoverAlignEnd {
		offset = -offset
	}
	if rtl && (side == Top || side == Bottom) {
		offset = -offset
	}
	edgeIndex := align - PopoverAlignStart
	top := [...]ui.Anchor{ui.AnchorTopStart, ui.AnchorTop, ui.AnchorTopEnd}
	bottom := [...]ui.Anchor{ui.AnchorBottomStart, ui.AnchorBottom, ui.AnchorBottomEnd}
	left := [...]ui.Anchor{ui.AnchorTopLeft, ui.AnchorLeft, ui.AnchorBottomLeft}
	right := [...]ui.Anchor{ui.AnchorTopRight, ui.AnchorRight, ui.AnchorBottomRight}
	switch side {
	case Top:
		panel.AttachTo(anchor, top[edgeIndex], bottom[edgeIndex]).Margin(0, 0, gap, offset)
	case Left:
		panel.AttachTo(anchor, left[edgeIndex], right[edgeIndex]).Margin(offset, gap, 0, 0)
	case Right:
		panel.AttachTo(anchor, right[edgeIndex], left[edgeIndex]).Margin(offset, 0, 0, gap)
	default:
		panel.AttachTo(anchor, bottom[edgeIndex], top[edgeIndex]).Margin(gap, 0, 0, offset)
	}
	panel.AttachedOrigin()
	return side
}
