package desktop

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tooltipstyle "github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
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

// The transparent gutter accommodates the 10-DIP rotated arrow.
const tooltipArrowInset = 7

func (e *entry) tooltipAttachment() popupAttachment {
	radius := tooltipstyle.ProfileOf(&e.tokens).BubbleRadius * e.tokens.Radius
	return e.observedAttachment(tooltipArrowInset + max(6, min(radius, 12)))
}

func tooltipContent(h *Host, key string, maxWidth int, styled bool, content func()) {
	outer := ui.Column().Style(s.MinWidth(0), s.MaxWidth(float32(maxWidth+2*tooltipArrowInset)))
	if styled {
		tokens := theme.TokensReader()
		outer.Style(s.Padding(tooltipArrowInset))
		entry := h.entries[key]
		if entry != nil {
			ui.Watch(func() [2]uint64 { return [2]uint64{entry.geometryRevision.Get(), entry.appearanceRevision.Get()} }, func(_, _ [2]uint64) { outer.Repaint() })
		}
		outer.Draw(func(p *ui.Painter, r ui.Rect) {
			if entry == nil {
				return
			}
			attachment := entry.tooltipAttachment()
			if !attachment.originKnown {
				return
			}
			current := tokens()
			profile := tooltipstyle.ProfileOf(current)
			x, y := r.X+r.W*attachment.x, r.Y+r.H*attachment.y
			switch attachment.side {
			case popupSideTop:
				y = r.Y + r.H - tooltipArrowInset
			case popupSideBottom:
				y = r.Y + tooltipArrowInset
			case popupSideLeft:
				x = r.X + r.W - tooltipArrowInset - profile.ArrowInset
			case popupSideRight:
				x = r.X + tooltipArrowInset + profile.ArrowInset
			}
			p.Transform(ui.Rotation(45).Around(x, y), func() {
				p.Fill(ui.Rect{X: x - 5, Y: y - 5, W: 10, H: 10}, current.Foreground, profile.ArrowRadius)
			})
		})
	}
	outer.Children(func() {
		bubble := ui.Row().Style(s.MinWidth(0), s.MaxWidth(float32(maxWidth)), s.Wrap(true), s.Align(s.Center))
		if styled {
			tooltipstyle.Bubble(bubble, func() { content() })
		} else {
			background, foreground := s.Palette.Inverse, s.Palette.InverseText
			if background == s.Transparent {
				background = s.Palette.Text
			}
			if foreground == s.Transparent {
				foreground = s.Palette.Background
			}
			bubble.Style(s.Gap(6), s.Padding(6, 12), s.Radius(6), s.Background(background), s.TextColor(foreground), s.FontSize(12)).
				Children(func() { content() })
		}
	})
}
