package desktop

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

type selectOriginAttempt struct {
	content ui.Rect
	x, y    int
}

type selectAlignment struct {
	valueOffset, itemOffset ui.Point
	arrowHeight             float32
	hasValue, hasItem       bool
	rtl                     bool
	generation              uint64
	attempt                 selectOriginAttempt
}

func (a *selectAlignment) observeValue(trigger, value ui.Rect, rtl bool) bool {
	if trigger.W <= 0 || value.W <= 0 || value.H <= 0 {
		return false
	}
	// Match nativeRect's rounded anchor origin while preserving fractional text
	// positions until the final window move.
	offset := ui.Point{
		X: inlineStart(value, rtl) - float32(math.Floor(float64(trigger.X))),
		Y: value.Y + value.H/2 - float32(math.Floor(float64(trigger.Y))),
	}
	if a.rtl != rtl {
		a.attempt = selectOriginAttempt{}
	}
	changed := !a.hasValue || a.valueOffset != offset || a.rtl != rtl
	a.valueOffset, a.hasValue, a.rtl = offset, true, rtl
	return changed
}

func (a *selectAlignment) retainsPlacement(e *entry) bool {
	if e == nil || e.closing || !a.hasItem || e.generation != a.generation {
		return false
	}
	surface, ok := e.surface.(ItemAlignedSurface)
	if !ok {
		return false
	}
	_, _, _, ok = a.geometry(surface)
	return ok
}

func (a *selectAlignment) geometry(surface ItemAlignedSurface) (value ui.Point, content, work ui.Rect, known bool) {
	anchor, content, known := surface.Geometry()
	work, workKnown := surface.WorkArea()
	if !known || !workKnown || content.W > work.W || content.H > work.H {
		return ui.Point{}, ui.Rect{}, ui.Rect{}, false
	}
	value = ui.Point{X: anchor.X + a.valueOffset.X, Y: anchor.Y + a.valueOffset.Y}
	return value, content, work, selectRectContains(work, value.X, value.Y)
}

func (a *selectAlignment) position(e *entry, layout control.SelectListGeometry, zoom float32, rtl bool) float32 {
	current := layout.ScrollY
	if e == nil || e.closing || !a.hasValue || a.rtl != rtl || zoom <= 0 {
		return current
	}
	surface, ok := e.surface.(ItemAlignedSurface)
	if !ok {
		return current
	}
	if a.generation != e.generation {
		a.generation, a.hasItem, a.attempt = e.generation, false, selectOriginAttempt{}
	}
	value, content, work, known := a.geometry(surface)
	if !known {
		return current
	}
	if !a.hasItem {
		if layout.Value.H <= 0 || layout.Viewport.H <= 0 {
			return current
		}
		offset := (layout.Value.Y + layout.Value.H/2) * zoom
		top := selectPopupOrigin(value.Y-offset, work.Y, work.H, content.H)
		// Where the work area prevents moving farther, use remaining scroll
		// room to line up the item. Preserve reachability at the arrow gutters.
		current = max(0, min(layout.MaxScrollY, layout.ScrollY+(top+offset-value.Y)/zoom))
		if !selectAlignedRowVisible(layout, current, a.arrowHeight) {
			current = layout.ScrollY
		}
		a.itemOffset = ui.Point{X: inlineStart(layout.Value, rtl) * zoom, Y: offset + (layout.ScrollY-current)*zoom}
		a.hasItem = true
	}
	if layout.OpeningValue.H > 0 {
		// Horizontal geometry can reflow while the list is open. Keep the
		// opening row's leading edge aligned without reapplying initial scroll.
		a.itemOffset.X = inlineStart(layout.OpeningValue, rtl) * zoom
	} else if layout.Value.H > 0 {
		a.itemOffset.X = inlineStart(layout.Value, rtl) * zoom
	}
	x := int(math.Round(float64(selectPopupOrigin(value.X-a.itemOffset.X, work.X, work.W, content.W))))
	y := int(math.Round(float64(selectPopupOrigin(value.Y-a.itemOffset.Y, work.Y, work.H, content.H))))
	if float32(x) == content.X && float32(y) == content.Y {
		a.attempt = selectOriginAttempt{}
	} else if next := (selectOriginAttempt{content, x, y}); next != a.attempt {
		// A compositor that declines an exact move must not create a repaint
		// loop, even when it reports the same measurable geometry each frame.
		a.attempt = next
		surface.SetContentOrigin(x, y)
	}
	return current
}

func inlineStart(box ui.Rect, rtl bool) float32 {
	if rtl {
		return box.X + box.W
	}
	return box.X
}

func selectPopupOrigin(ideal, start, span, size float32) float32 {
	margin := min(float32(5), max(0, (span-size)/2))
	return max(start+margin, min(start+span-size-margin, ideal))
}

func selectAlignedRowVisible(layout control.SelectListGeometry, y, arrowHeight float32) bool {
	if arrowHeight <= 0 {
		arrowHeight = 24
	}
	top, bottom := layout.Viewport.Y, layout.Viewport.Y+layout.Viewport.H
	if y > 0 {
		top += arrowHeight
	}
	if y < layout.MaxScrollY {
		bottom -= arrowHeight
	}
	delta := layout.ScrollY - y
	return layout.Row.Y+delta >= top-.5 && layout.Row.Y+layout.Row.H+delta <= bottom+.5
}

func selectRectContains(r ui.Rect, x, y float32) bool { return r.Contains(ui.Point{X: x, Y: y}) }
