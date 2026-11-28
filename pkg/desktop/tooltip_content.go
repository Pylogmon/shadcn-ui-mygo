package desktop

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// TooltipCursorAxis selects a window-coordinate axis to follow during hover.
type TooltipCursorAxis uint8

const (
	TooltipCursorNone TooltipCursorAxis = iota
	TooltipCursorX
	TooltipCursorY
	TooltipCursorBoth
)

type tooltipCursorAnchor struct {
	axis  TooltipCursorAxis
	point ui.Point
}

func (cursor tooltipCursorAnchor) bounds(rect ui.Rect) ui.Rect {
	if cursor.axis == TooltipCursorX || cursor.axis == TooltipCursorBoth {
		rect.X, rect.W = cursor.point.X, 0
	}
	if cursor.axis == TooltipCursorY || cursor.axis == TooltipCursorBoth {
		rect.Y, rect.H = cursor.point.Y, 0
	}
	return rect
}

func tooltipPlacement(p TooltipProps, direction ui.Direction) (mygo.Placement, error) {
	placement := p.Placement
	if placement == "" {
		placement = mygo.PlacementTop
	}
	return resolvePopupPlacement(placement, p.Side, p.Align, direction)
}

// A 10-DIP square with 2-DIP rounded corners, rotated by 45 degrees, fits
// inside this transparent gutter. No pixels are drawn beyond a native window.
const tooltipArrowInset = 7

func tooltipContent(c *ui.Context, h *Host, key string, maxWidth int, background, foreground ui.Color, arrow bool, content func(*ui.Context)) {
	outer := ui.Column(c).MinWidth(0).MaxWidth(float32(maxWidth + 2*tooltipArrowInset))
	if arrow {
		outer.Padding(tooltipArrowInset)
		attachment := popupAttachment{}
		if entry := h.entries[key]; entry != nil {
			if geometry, ok := entry.surface.(GeometrySurface); ok {
				if anchor, window, known := geometry.Geometry(); known {
					attachment = popupActualAttachment(anchor, window, tooltipArrowInset+6)
				}
			}
		}
		// Only copied colors/geometry enter Draw. Unknown native geometry
		// omits the arrow instead of pointing toward an unverified side.
		outer.Draw(func(p *ui.Painter, r ui.Rect) {
			if !attachment.originKnown {
				return
			}
			x, y := r.X+r.W*attachment.x, r.Y+r.H*attachment.y
			switch attachment.side {
			case popupSideTop:
				y = r.Y + r.H - tooltipArrowInset
			case popupSideBottom:
				y = r.Y + tooltipArrowInset
			case popupSideLeft:
				x = r.X + r.W - tooltipArrowInset
			case popupSideRight:
				x = r.X + tooltipArrowInset
			}
			p.Transform(ui.Rotation(45), x, y, func() {
				p.Fill(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, background, 2)
			})
		})
	}
	outer.Children(func() {
		ui.Row(c).MinWidth(0).MaxWidth(float32(maxWidth)).Wrap().AlignItems(ui.Center).Gap(6).
			Padding(6, 12).Radius(6).Background(background).TextColor(foreground).FontSize(12).
			Children(func() { content(c) })
	})
}
