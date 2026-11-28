package overlay

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

const drawerSwipeOpenReturn = 400 * time.Millisecond

// DrawerSwipeAreaProps configures the window edge from which a user can pull
// a drawer open. Thickness defaults to 24 DIPs and can be styled by the caller.
type DrawerSwipeAreaProps struct {
	Side        Placement
	LogicalSide bool
	Thickness   float32
	Disabled    bool
}

type drawerSwipeRegistryKey struct{}
type drawerSwipeRegistry map[*bool]*drawerOpeningSwipe

type drawerOpeningSwipe struct {
	registry                drawerSwipeRegistry
	open                    *bool
	users                   int
	capture                 *drawerSwipeCapture
	distance, shown, extent float32
	returnAt                time.Time
	committed               bool
	occupied                bool
}

func drawerSwipeRegistryFor(c *ui.Context) drawerSwipeRegistry {
	return *ui.Local(c.Root(), drawerSwipeRegistryKey{}, func() drawerSwipeRegistry { return make(drawerSwipeRegistry) })
}

func drawerSwipeFor(c *ui.Context, open *bool) *drawerOpeningSwipe {
	registry := drawerSwipeRegistryFor(c)
	swipe := registry[open]
	if swipe == nil {
		swipe = &drawerOpeningSwipe{registry: registry, open: open}
		registry[open] = swipe
	}
	return swipe
}

func (s *drawerOpeningSwipe) release() {
	s.users--
	if s.users == 0 {
		delete(s.registry, s.open)
	}
}

type drawerSwipeCapture struct {
	swipe                      *drawerOpeningSwipe
	edge                       Placement
	delta, window              ui.Point
	thickness                  float32
	base, prior, peak, speed   float32
	sampled                    time.Time
	started, rejected, blocked bool
}

func (s *drawerSwipeCapture) Close() error {
	if s.swipe != nil {
		if s.swipe.capture == s {
			s.swipe.capture = nil
			s.swipe.distance, s.swipe.shown = 0, 0
		}
		s.swipe.release()
		s.swipe = nil
	}
	return nil
}

func (s *drawerSwipeCapture) finish(now time.Time) {
	s.swipe.capture = nil
	s.swipe.returnAt = now
}

func (s *drawerSwipeCapture) move(dx, dy float32, now time.Time) {
	s.delta.X += dx
	s.delta.Y += dy
	inward := -drawerAxis(s.delta, s.edge)
	cross := s.delta.X
	if s.edge == Left || s.edge == Right {
		cross = s.delta.Y
	}
	if !s.started && !s.rejected && max(float32(math.Abs(float64(inward))), float32(math.Abs(float64(cross)))) >= 1 {
		s.started = inward >= 1 && inward > float32(math.Abs(float64(cross)))
		s.rejected = !s.started
	}
	if !s.started {
		return
	}
	if inward != s.prior {
		deltaTime := max(16*time.Millisecond, now.Sub(s.sampled))
		s.speed = (inward - s.prior) / float32(deltaTime.Seconds())
		s.prior, s.sampled = inward, now
	}
	s.peak = max(s.peak, inward)
	s.swipe.distance = max(0, s.base+inward)
}

// DrawerSwipeArea adds a pointer-only opening gesture to the Drawer that
// shares open. Pair it with a regular button for keyboard and AT access.
// The area is transparent by default. It previews the drawer while held and
// only updates open when the user completes the opening swipe.
func DrawerSwipeArea(c *ui.Context, open *bool, p DrawerSwipeAreaProps) ui.Element {
	area := ui.Box(c).Absolute().KeepFocus().AccessHidden(true)
	if open == nil {
		return area.Size(0, 0).IgnoreInput(true)
	}
	edge := logicalSide(p.Side, p.LogicalSide, c.Direction())
	thickness, valid := modalDimension(p.Thickness, 24)
	switch edge {
	case Top:
		area.Top(0).Left(0).Right(0).Height(thickness)
	case Left:
		area.Left(0).Top(0).Bottom(0).Width(thickness)
	case Right:
		area.Right(0).Top(0).Bottom(0).Width(thickness)
	default:
		area.Bottom(0).Left(0).Right(0).Height(thickness)
	}
	swipe := drawerSwipeFor(c, open)
	s := ui.Local(area, "shadcn.drawer-swipe-area", func() drawerSwipeCapture { return drawerSwipeCapture{} })
	width, height := c.Size()
	window := ui.Point{X: width, Y: height}
	enabled := !*open && !swipe.occupied && !p.Disabled && valid && edge >= Bottom && edge <= Right && c.WindowActive()
	_, held := area.PressedButton()
	if !held {
		s.blocked = false
	}
	if s.swipe != nil && s.swipe.capture == s && (!enabled || s.swipe != swipe || s.edge != edge || s.thickness != thickness || s.window != window) {
		s.finish(c.Now())
		s.blocked = held
		c.Invalidate()
	}
	if s.swipe != swipe {
		_ = s.Close()
		s.swipe = swipe
		swipe.users++
	}
	if !enabled {
		return area.IgnoreInput(true)
	}
	// Register the axis with MyGo so a touch can start this drag inside
	// a scroll view. The gesture area stays fixed while the drawer moves.
	axis := ui.Vertical
	if edge == Left || edge == Right {
		axis = ui.Horizontal
	}
	area.Draggable(nil, ui.DraggableOptions{Axis: axis, Bounds: &ui.Rect{}, Rigid: true})
	dx, dy, dragging := area.Dragged()
	now := c.Now()
	if swipe.capture == nil && dragging && !s.blocked {
		*s = drawerSwipeCapture{swipe: swipe, edge: edge, thickness: thickness, window: window, base: swipe.shown, sampled: now}
		swipe.capture, swipe.distance, swipe.returnAt = s, swipe.shown, time.Time{}
	}
	if swipe.capture != s {
		return area
	}
	if dragging {
		s.move(dx, dy, now)
		return area
	}
	_, _, released := area.DragEnded()
	threshold := float32(40)
	if swipe.extent > 0 {
		threshold = swipe.extent / 2
	}
	fast := now.Sub(s.sampled) <= 80*time.Millisecond && s.speed >= 100 && s.peak-s.prior < 10
	if released && s.started && s.prior >= 1 && (swipe.distance >= threshold || fast) {
		swipe.capture, swipe.committed = nil, true
		*open = true
	} else {
		s.finish(now)
	}
	c.Invalidate()
	return area
}
