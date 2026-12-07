package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// ScrollAreaFadeEdges selects which viewport edges fade while more content
	// can be scrolled into view. Inline edges follow the reading direction.
)

type ScrollAreaFadeEdges uint8

const (
	ScrollAreaFadeInlineStart ScrollAreaFadeEdges = 1 << iota
	ScrollAreaFadeInlineEnd
	ScrollAreaFadeTop
	ScrollAreaFadeBottom
	ScrollAreaFadeLeft
	ScrollAreaFadeRight

	ScrollAreaFadeHorizontal = ScrollAreaFadeInlineStart | ScrollAreaFadeInlineEnd
	ScrollAreaFadeVertical   = ScrollAreaFadeTop | ScrollAreaFadeBottom
	ScrollAreaFadeBoth       = ScrollAreaFadeHorizontal | ScrollAreaFadeVertical
)

// ScrollAreaFadeDepth sets a fade's maximum depth in DIPs or as a percentage
// of the viewport axis. A positive DIP value takes priority over Percent.
// The zero value uses the shared depth or the source default.
type ScrollAreaFadeDepth struct{ DIPs, Percent float32 }

// ScrollAreaFade is opt-in. Zero Edges disables the mask. Unspecified depth
// uses 12% of the viewport axis up to 40 DIPs, revealed over 96 DIPs of travel.
type ScrollAreaFade struct {
	Edges ScrollAreaFadeEdges
	Depth ScrollAreaFadeDepth
	// Individual depths override Depth. InlineStart and InlineEnd also size
	// whichever physical Left or Right edge matches that logical direction.
	InlineStart, InlineEnd, Top, Bottom ScrollAreaFadeDepth
	RevealDistance                      float32
}

const scrollFadeDefaultReveal float32 = 96

var scrollFadeEase = ui.CubicBezier(.42, 0, .58, 1)

func scrollFadeReveal(distance, reveal float32) float32 {
	return scrollFadeEase(min(1, scrollNumber(distance)/reveal))
}

func (d ScrollAreaFadeDepth) fraction(extent float32) float32 {
	if value := scrollNumber(d.DIPs); value > 0 {
		return min(1, value/extent)
	}
	return min(1, scrollNumber(d.Percent)/100)
}

func (f ScrollAreaFade) depth(extent float32, override ScrollAreaFadeDepth) float32 {
	if fraction := override.fraction(extent); fraction > 0 {
		return fraction
	}
	if fraction := f.Depth.fraction(extent); fraction > 0 {
		return fraction
	}
	return min(.12, 40/extent)
}

func (f ScrollAreaFade) apply(viewport ui.Element, axis ui.Orientation, direction ui.Direction, p ScrollAreaPosition, width, height float32) {
	reveal := scrollNumber(f.RevealDistance)
	if reveal == 0 {
		reveal = scrollFadeDefaultReveal
	}
	var masks []ui.Mask
	if axis&ui.Horizontal != 0 && p.MaxX > 0 && width > 0 {
		angle, firstSide, lastSide := float32(90), ScrollAreaFadeLeft, ScrollAreaFadeRight
		if direction == ui.RightToLeft {
			angle, firstSide, lastSide = 270, lastSide, firstSide
		}
		var start, end float32
		if f.Edges&(ScrollAreaFadeInlineStart|firstSide) != 0 {
			start = f.depth(width, f.InlineStart) * scrollFadeReveal(p.X, reveal)
		}
		if f.Edges&(ScrollAreaFadeInlineEnd|lastSide) != 0 {
			end = f.depth(width, f.InlineEnd) * scrollFadeReveal(p.MaxX-p.X, reveal)
		}
		masks = appendScrollFade(masks, angle, start, end)
	}
	if axis&ui.Vertical != 0 && p.MaxY > 0 && height > 0 {
		var top, bottom float32
		if f.Edges&ScrollAreaFadeTop != 0 {
			top = f.depth(height, f.Top) * scrollFadeReveal(p.Y, reveal)
		}
		if f.Edges&ScrollAreaFadeBottom != 0 {
			bottom = f.depth(height, f.Bottom) * scrollFadeReveal(p.MaxY-p.Y, reveal)
		}
		masks = appendScrollFade(masks, 180, top, bottom)
	}
	viewport.Mask(masks...)
}

func appendScrollFade(masks []ui.Mask, angle, start, end float32) []ui.Mask {
	if start == 0 && end == 0 {
		return masks
	}
	if sum := start + end; sum > 1 {
		start /= sum
		end = 1 - start
	}
	opaque := s.RGB(0, 0, 0)
	stops := make([]ui.GradientStop, 0, 4)
	if start > 0 {
		stops = append(stops, ui.GradientStop{Color: s.Transparent})
	}
	stops = append(stops, ui.GradientStop{Color: opaque, At: start}, ui.GradientStop{Color: opaque, At: 1 - end})
	if end > 0 {
		stops = append(stops, ui.GradientStop{Color: s.Transparent, At: 1})
	}
	return append(masks, ui.Mask{Image: ui.LinearGradient{Angle: angle, Stops: stops}, Composite: ui.MaskIntersect})
}
