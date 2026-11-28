package overlay

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type drawerBodySwipe struct {
	gesture       drawerBodyGesture
	ignoreFlingTo time.Time
	settling      bool
}

type drawerBodyScrollKey struct{}

type drawerBodyGesture struct {
	id                               uint64
	active, moved, scrolled, claimed bool
	pendingCrossing                  bool
	lastY, expectedY                 float32
	offset, velocity                 float32
	panAt, movedAt                   time.Time
}

func (s *drawerBodySwipe) update(c *ui.Context, body ui.Element, scroll *ui.ScrollState, enabled bool) (ended, canceled bool) {
	g := &s.gesture
	if !enabled {
		g.active = false
		return g.claimed, true
	}
	var tracked bool
	canceled = true
	for _, touch := range body.Touches() {
		if !g.active && !g.claimed && touch.Phase == ui.TouchBegan {
			*g = drawerBodyGesture{id: touch.ID, active: true}
		}
		if !g.active || touch.ID != g.id {
			continue
		}
		tracked = touch.Phase < ui.TouchEnded
		canceled = touch.Phase != ui.TouchEnded
		g.moved = g.moved || touch.Phase == ui.TouchMoved ||
			touch.Phase == ui.TouchBegan && (touch.X != touch.StartX || touch.Y != touch.StartY)
		break
	}
	if tracked {
		contacts := 0
		for _, touch := range c.Root().Touches() {
			if touch.Phase < ui.TouchEnded {
				contacts++
			}
		}
		if contacts > 1 {
			tracked, canceled = false, true
		}
	}
	if tracked || !canceled {
		g.observeScroll(scroll.Y)
	}
	g.active = tracked
	return !tracked && g.claimed, canceled
}

func (s *drawerBodySwipe) pan(ev ui.InputEvent, scroll *ui.ScrollState, side Placement, shown, closed float32) bool {
	g := &s.gesture
	if ev.Kind != ui.InputScroll || ev.Mods != 0 {
		return false
	}
	if ev.Momentum {
		// The native pan recognizer still sees the release. Its fling
		// belongs to the drawer once the body handed that gesture over.
		return ev.Precise && (g.claimed || ev.Time.Before(s.ignoreFlingTo))
	}
	s.ignoreFlingTo = time.Time{}
	if !g.active || !g.moved || !ev.Precise {
		return false
	}

	distance := drawerAxis(ui.Point{Y: -ev.DY}, side)
	y := scroll.Y
	remaining := y
	if side == Top {
		remaining = scroll.MaxY - y
	}
	// Input is offered before MyGo applies it to its chosen native
	// scroller. A Y change since the last pan identifies this body as
	// that scroller, rather than a nested list or editor.
	g.observeScroll(y)
	g.lastY, g.expectedY = y, min(scroll.MaxY, max(0, y+ev.DY))
	prior := g.panAt
	g.panAt = ev.Time
	if !g.claimed {
		if distance <= remaining || !g.scrolled && remaining <= 0 {
			return false
		}
		distance -= max(0, remaining)
		g.offset = shown
		if !g.scrolled {
			// The first moving packet can cross the edge. Let it scroll
			// natively and keep the excess until the body's offset confirms
			// that this packet belonged to it.
			g.pendingCrossing = true
		} else {
			scroll.Y = g.expectedY
			g.claimed = true
		}
	}
	if distance != 0 {
		if !prior.IsZero() {
			seconds := float32(max(16*time.Millisecond, ev.Time.Sub(prior)).Seconds())
			g.velocity = min(4000, max(-4000, distance/seconds))
		}
		g.offset = min(closed, max(0, g.offset+distance))
		g.movedAt = ev.Time
	}
	return g.claimed
}

func (g *drawerBodyGesture) observeScroll(y float32) {
	if g.lastY != g.expectedY && y != g.lastY && math.Abs(float64(y-g.expectedY)) <= .125 {
		g.scrolled = true
		g.claimed = g.claimed || g.pendingCrossing
	}
	g.pendingCrossing = false
}

func (g drawerBodyGesture) releaseVelocity(now time.Time) float32 {
	if g.movedAt.IsZero() || now.Sub(g.movedAt) > 100*time.Millisecond {
		return 0
	}
	return g.velocity
}
