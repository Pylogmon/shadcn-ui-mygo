package display

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

type chartTooltipAnchor struct{ x, y, w, h float32 }

// This is the fixed source getTooltipTranslateXY policy: offset=10, no escape,
// no reverseDirection and no explicit position. Source modules are archived.
func chartTooltipAxisPosition(at, size, extent float32) float32 {
	positive := at + 10
	if positive+size > extent {
		return max(0, at-size-10)
	}
	return max(0, positive)
}
func chartPositionTooltip(tip ui.Element, read func() chartTooltipAnchor) {
	size := tip.Size()
	tip.Style(style.When(func() bool {
		measured := size.Get()
		return measured.Width <= 0 || measured.Height <= 0
	}, style.Invisible(true)), style.Left(func() float32 {
		a := read()
		return chartTooltipAxisPosition(a.x, size.Get().Width, a.w)
	}), style.Top(func() float32 {
		a := read()
		return chartTooltipAxisPosition(a.y, size.Get().Height, a.h)
	}))
}
func chartCartesianTooltipAnchor(area, outer ui.Element, p ChartProps, band chart.Band, index int, size ui.Size, pointer chartPointer) chartTooltipAnchor {
	r := ui.Rect{W: size.Width, H: size.Height}
	a := chartTooltipAnchor{x: r.W / 2, y: r.H / 2, w: r.W, h: r.H}
	// Source defaultIndex takes the non-axis coordinate from the complete
	// chart and its axis offset; category axes are outside the plot viewport.
	box := outer.LayoutBounds()
	ox, oy := outer.LocalToWindow(0, 0)
	ax, ay := area.LocalToWindow(0, 0)
	if box.W > 0 && box.H > 0 {
		a.x = box.W/2 - (ax - ox)
		a.y = box.H/2 - (ay - oy)
	}
	if index >= 0 && index < len(p.Labels) {
		at := chartCategoryAt(p, band.At(index))
		if horizontalBars(p) {
			a.y = at * r.H
		} else {
			a.x = at * r.W
		}
	}
	if pointer.over {
		if horizontalBars(p) {
			a.x = pointer.x
		} else {
			a.y = pointer.y
		}
	}
	return a
}
func chartSourcePolarTooltipAnchor(frame chartPolarFrame, index, series int, r ui.Rect, pointer chartPointer) chartTooltipAnchor {
	a := chartTooltipAnchor{x: r.W / 2, y: r.H / 2, w: r.W, h: r.H}
	if pointer.over {
		a.x, a.y = pointer.x, pointer.y
		return a
	}
	for _, s := range frame.sectors {
		if s.Datum.Index == index && s.Datum.Series == series {
			a.x, a.y = s.Datum.X*r.W, (1-s.Datum.Y)*r.H
			break
		}
	}
	return a
}
