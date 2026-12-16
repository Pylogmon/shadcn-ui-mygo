package desktop

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// Match the grace period used by MyGo's in-window menus.
const menuAimGrace = 300 * time.Millisecond

type menuAim struct {
	panel  *menuPanelView
	anchor ui.Point
	last   ui.Point
	cancel func()
}

func (a *menuAim) stop() {
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
}

func (a *menuAim) reset() {
	a.stop()
	a.panel = nil
}

// A click or a completed hover makes the current row the new origin.
func (a *menuAim) accept() {
	a.stop()
	a.anchor = a.last
}

// move tracks the pointer relative to its panel. Growing a flyout to the
// left can move that panel in window coordinates between pointer events.
func (a *menuAim) move(c *ui.Context, panel *menuPanelView, key string, at ui.Point, hover func()) {
	origin := panel.element.LayoutBounds()
	at.X -= origin.X
	at.Y -= origin.Y
	if a.cancel != nil && a.panel == panel && a.last == at {
		return
	}
	previous, last := a.panel, a.last
	a.panel, a.last = panel, at
	if child := panel.child; previous == panel && child != nil && child.path[len(panel.path)] != key {
		bounds := child.element.LayoutBounds()
		bounds.X -= origin.X
		bounds.Y -= origin.Y
		// Keep the triangle anchored on the trigger across adjacent rows.
		// A single pixel step need not have the slope of the whole trip.
		if towardSubmenu(a.anchor, last, at, bounds) {
			a.stop()
			a.cancel = c.After(menuAimGrace, func() {
				a.cancel = nil
				if panel.child == child {
					a.accept()
					hover()
				}
			})
			return
		}
	}
	a.accept()
	hover()
}

// Interpolate the vertical span of the triangle from the trigger's last
// pointer position to the two corners of the submenu's facing edge.
func towardSubmenu(from, last, to ui.Point, child ui.Rect) bool {
	if child.Empty() {
		return false
	}
	edge := child.X
	if from.X > child.X+child.W {
		edge += child.W
	} else if from.X >= edge {
		return false
	}
	progress := (to.X - from.X) / (edge - from.X)
	if progress <= 0 || progress > 1 || (to.X-last.X)*(edge-from.X) < 0 {
		return false
	}
	// Allow one DIP of rounding near the edges and between samples.
	// A deliberate vertical move should still take effect immediately.
	if to.X == last.X && math.Abs(float64(to.Y-last.Y)) > 1 {
		return false
	}
	top := from.Y + (child.Y-from.Y)*progress
	return to.Y >= top-1 && to.Y <= top+child.H*progress+1
}
