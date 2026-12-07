package desktop

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TooltipSide is the original name for a popup's physical or logical side.
type TooltipSide string

// PopupSide selects a physical side or an inline edge in reading order.
type PopupSide = TooltipSide

const (
	PopupTop         PopupSide = "top"
	PopupBottom      PopupSide = "bottom"
	PopupLeft        PopupSide = "left"
	PopupRight       PopupSide = "right"
	PopupInlineStart PopupSide = "inline-start"
	PopupInlineEnd   PopupSide = "inline-end"

	TooltipTop         = PopupTop
	TooltipBottom      = PopupBottom
	TooltipLeft        = PopupLeft
	TooltipRight       = PopupRight
	TooltipInlineStart = PopupInlineStart
	TooltipInlineEnd   = PopupInlineEnd
)

// PopupAlign aligns the popup along the edge it shares with its anchor.
// Start and end follow reading direction horizontally and top-to-bottom
// order vertically.
type PopupAlign string

const (
	PopupAlignStart  PopupAlign = "start"
	PopupAlignCenter PopupAlign = "center"
	PopupAlignEnd    PopupAlign = "end"
)

// ObservedSide reports the physical side of a live popup when the backend's
// geometry proves it. It returns the zero side for overlapping or unknown
// geometry, including backends that cannot report a common screen space.
func (h *Host) ObservedSide(key string) PopupSide {
	if !h.IsOpen(key) {
		return ""
	}
	entry := h.entries[key]
	entry.geometryRevision.Get()
	switch entry.observedAttachment(0).side {
	case popupSideTop:
		return PopupTop
	case popupSideBottom:
		return PopupBottom
	case popupSideLeft:
		return PopupLeft
	case popupSideRight:
		return PopupRight
	default:
		return ""
	}
}

func resolvePopupPlacement(placement mygo.Placement, side PopupSide, align PopupAlign, direction ui.Direction) (mygo.Placement, error) {
	base, suffix := string(placement), ""
	if separator := strings.IndexByte(base, '-'); separator >= 0 {
		base, suffix = base[:separator], base[separator:]
	}
	switch side {
	case "":
	case PopupTop, PopupBottom, PopupLeft, PopupRight:
		base = string(side)
	case PopupInlineStart, PopupInlineEnd:
		if (side == PopupInlineStart) != (direction == ui.RightToLeft) {
			base = "left"
		} else {
			base = "right"
		}
	default:
		return "", fmt.Errorf("desktop: unknown popup side %q", side)
	}
	if side != "" && suffix != "-start" && suffix != "-end" {
		suffix = ""
	}
	switch align {
	case "":
	case PopupAlignCenter:
		suffix = ""
	case PopupAlignStart, PopupAlignEnd:
		start := align == PopupAlignStart
		if direction == ui.RightToLeft && (base == "top" || base == "bottom") {
			start = !start
		}
		suffix = "-end"
		if start {
			suffix = "-start"
		}
	default:
		return "", fmt.Errorf("desktop: unknown popup alignment %q", align)
	}
	resolved := mygo.Placement(base + suffix)
	switch resolved {
	case mygo.PlacementBottomStart, mygo.PlacementBottom, mygo.PlacementBottomEnd,
		mygo.PlacementTopStart, mygo.PlacementTop, mygo.PlacementTopEnd,
		mygo.PlacementRightStart, mygo.PlacementRight, mygo.PlacementRightEnd,
		mygo.PlacementLeftStart, mygo.PlacementLeft, mygo.PlacementLeftEnd:
		return resolved, nil
	default:
		return "", fmt.Errorf("desktop: unknown placement %q", placement)
	}
}

// The placement already contains any RTL start/end conversion. Center has
// no suffix to convert, but its horizontal offset still follows direction.
func popupAlignmentOffset(placement mygo.Placement, offset float32, direction ui.Direction) ui.Point {
	switch placement {
	case mygo.PlacementTopStart, mygo.PlacementBottomStart:
		return ui.Point{X: offset}
	case mygo.PlacementTopEnd, mygo.PlacementBottomEnd:
		return ui.Point{X: -offset}
	case mygo.PlacementTop, mygo.PlacementBottom:
		if direction == ui.RightToLeft {
			offset = -offset
		}
		return ui.Point{X: offset}
	case mygo.PlacementLeftEnd, mygo.PlacementRightEnd:
		return ui.Point{Y: -offset}
	default:
		return ui.Point{Y: offset}
	}
}

func (p PopoverProps) positionedAnchor(bounds ui.Rect, alignment ui.Point, direction ui.Direction, zoom float32) ui.Rect {
	bounds = p.tooltipCursor.bounds(bounds)
	bounds.X += p.anchorOffset.X + alignment.X
	bounds.Y += p.anchorOffset.Y + alignment.Y
	if p.menuKeyboardAnchor && bounds.W > 0 && bounds.H > 0 {
		if direction == ui.RightToLeft {
			bounds.X += bounds.W - contextMenuAnchorSize
		}
		bounds.Y += bounds.H
		bounds.W, bounds.H = contextMenuAnchorSize, contextMenuAnchorSize
	}
	if p.menuPointAnchor {
		bounds.W, bounds.H = 0, 0
	}
	return nativeAnchorDIPs(bounds, zoom)
}
