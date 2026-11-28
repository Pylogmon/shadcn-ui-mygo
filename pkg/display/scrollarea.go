package display

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ScrollbarVisibility uint8

const (
	// ScrollbarsAuto uses MyGo's default hover and drag visibility.
	ScrollbarsAuto ScrollbarVisibility = iota
	// ScrollbarsAlways keeps MyGo's bars visible whenever their axes overflow.
	ScrollbarsAlways
	// ScrollbarsHidden keeps native wheel, keyboard and AX scrolling available.
	ScrollbarsHidden
)

type ScrollAreaPosition struct{ X, Y, MaxX, MaxY float32 }

// ScrollAreaEdgeThreshold sets how much hidden content, in DIPs, must be
// beyond an edge before it is reported. Start and End are logical directions.
type ScrollAreaEdgeThreshold struct{ XStart, XEnd, YStart, YEnd float32 }

// ScrollAreaOverflow reports which axes overflow and which edges have more
// content beyond the configured thresholds. XStart is on the right in RTL.
type ScrollAreaOverflow struct {
	HasX, HasY                 bool
	XStart, XEnd, YStart, YEnd bool
}

type ScrollAreaProps struct {
	// Zero Orientation is vertical. Horizontal|Vertical scrolls both ways.
	Orientation        ui.Orientation
	State              *ui.ScrollState
	Label, Description string
	// Scrollbars only controls visibility; MyGo owns the style and interaction.
	Scrollbars ScrollbarVisibility
	// Fade masks the selected viewport edges according to the native scroll position.
	Fade ScrollAreaFade
	// OnScroll receives the accepted offset after native layout/clamping.
	// Initial placement is silent; wheel, keyboard, drag and app changes notify.
	OnScroll func(ScrollAreaPosition)
	// OnScrollSettled reports the last accepted position after 100 ms without
	// movement, once any native ScrollTo glide has finished. Initial placement
	// and a replacement scroll-state binding are silent.
	OnScrollSettled       func(ScrollAreaPosition)
	OverflowEdgeThreshold ScrollAreaEdgeThreshold
	// OnOverflowChange receives the first measured state and subsequent changes,
	// including when content, viewport size or thresholds change without scrolling.
	OnOverflowChange func(ScrollAreaOverflow)
}

type ScrollAreaParts struct {
	Root, Viewport ui.Element
	State          *ui.ScrollState
	// Overflow is the latest overflow measured by the native viewport.
	Overflow ScrollAreaOverflow
}

// ScrollTo requests a native programmatic scroll from the current build.
// Call it on an action, such as a button click. Coordinates follow State:
// math.MaxFloat32 reaches the end of an axis. Turning on reduced motion while
// the request is pending or moving immediately places the viewport at its target.
func (p ScrollAreaParts) ScrollTo(c *ui.Context, x, y float32, animation ui.Animation) {
	if p.State == nil || !p.Root.Valid() || !p.Viewport.Valid() || !c.Valid() {
		return
	}
	if !scrollFinite(x) || !scrollFinite(y) || animation.Duration < 0 || animation.Delay < 0 {
		panic("display: ScrollTo requires finite coordinates and non-negative timing")
	}
	s := ui.Local(p.Root, scrollAreaRuntimeKey{}, func() scrollAreaRuntime { return scrollAreaRuntime{} })
	s.pending = scrollAreaRequest{state: p.State, x: x, y: y, animation: animation}
	c.Invalidate()
}

type scrollAreaViewportKey struct{}
type scrollAreaStateKey struct{}
type scrollAreaRuntimeKey struct{}

type scrollAreaRequest struct {
	state     *ui.ScrollState
	x, y      float32
	animation ui.Animation
	measured  bool
}

type scrollAreaRuntime struct {
	width, height        float32
	adoptedX, adoptedY   float32
	position             ScrollAreaPosition
	overflow             ScrollAreaOverflow
	initialized, changed bool
	settleAt             time.Time
	binding              *ui.ScrollState
	pending, glide       scrollAreaRequest
}

func stopScrollGlide(state *ui.ScrollState) {
	if state != nil && state.Scrolling() {
		// MyGo keeps its glide private. Preserve the accepted position and
		// native handle while dropping the animation.
		*state = ui.ScrollState{Handle: state.Handle, X: state.X, Y: state.Y, MaxX: state.MaxX, MaxY: state.MaxY}
	}
}

func (s *scrollAreaRuntime) cancelGlide() {
	stopScrollGlide(s.glide.state)
	s.glide = scrollAreaRequest{}
}

func (s *scrollAreaRuntime) horizontalKeys(viewport ui.Element, state *ui.ScrollState) {
	if state.MaxX <= .5 || s.width <= 0 || !viewport.Focused() {
		return
	}
	page := max(s.width-40, s.width/2)
	var target float32
	switch {
	case viewport.Shortcut(0, ui.KeyHome):
		target = 0
	case viewport.Shortcut(0, ui.KeyEnd):
		target = state.MaxX
	case viewport.Shortcut(0, ui.KeyPageUp):
		target = state.X - page
	case viewport.Shortcut(0, ui.KeyPageDown):
		target = state.X + page
	default:
		return
	}
	s.pending, s.glide = scrollAreaRequest{}, scrollAreaRequest{}
	stopScrollGlide(state)
	state.X = min(max(0, target), state.MaxX)
}

func (s *scrollAreaRuntime) Close() error {
	s.cancelGlide()
	s.pending = scrollAreaRequest{}
	return nil
}

const scrollAreaSettleDelay = 100 * time.Millisecond

// ScrollArea returns the actual MyGo vertical viewport, including fluent
// TrackScroll/ScrollSnap support and MyGo's standard overlay scrollbars.
func ScrollArea(c *ui.Context, content func()) ui.Element {
	return ui.Scroll(c).Fill().Children(content)
}

// ScrollAreaWith separates the layout surface from its MyGo viewport.
// Size and decorate Root and use Parts.ScrollTo or State to move the content.
// Scrollbar painting, geometry and input all belong to MyGo.
func ScrollAreaWith(c *ui.Context, p ScrollAreaProps, content func(*ui.Context)) ScrollAreaParts {
	axis := p.Orientation
	valid := axis == 0 || axis == ui.Horizontal || axis == ui.Vertical || axis == ui.Horizontal|ui.Vertical
	if axis == 0 || !valid {
		axis = ui.Vertical
	}
	if p.Scrollbars > ScrollbarsHidden {
		p.Scrollbars, valid = ScrollbarsAuto, false
	}
	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0).Clip().Role(ui.RoleNone).Invalid(!valid)
	state := p.State
	if state == nil {
		state = ui.Local(root, scrollAreaStateKey{}, func() ui.ScrollState { return ui.ScrollState{} })
	}
	if !scrollFinite(state.X) || !scrollFinite(state.Y) {
		*state = ui.ScrollState{Handle: state.Handle, X: scrollNumber(state.X), Y: scrollNumber(state.Y), MaxX: state.MaxX, MaxY: state.MaxY}
		root.Invalid(true)
	}
	s := ui.Local(root, scrollAreaRuntimeKey{}, func() scrollAreaRuntime { return scrollAreaRuntime{} })
	if s.pending.state != state {
		s.pending = scrollAreaRequest{}
	}
	if s.glide.state != nil && (s.glide.state != state || state.X != s.adoptedX || state.Y != s.adoptedY) {
		// An application offset (including one written by OnScroll) wins over
		// the glide we started. Normal native animation samples are recorded below.
		s.cancelGlide()
	}
	if request := s.pending; request.measured {
		s.pending = scrollAreaRequest{}
		// A position change since measurement already took control of the viewport.
		if state.X == s.position.X && state.Y == s.position.Y {
			state.ScrollTo(request.x, request.y, request.animation)
			s.glide = request
		}
	}
	if s.glide.state == state && state.Scrolling() && motion.Reduced(c) {
		x, y := s.glide.x, s.glide.y
		s.cancelGlide()
		state.X, state.Y = x, y
	}
	if s.changed {
		root.SetChanged()
		s.changed = false
	}
	parts := ScrollAreaParts{Root: root, State: state, Overflow: s.overflow}
	root.Children(func() {
		ctx := c.Key(scrollAreaViewportKey{})
		switch axis {
		case ui.Horizontal:
			parts.Viewport = ui.ScrollHorizontal(ctx)
		case ui.Horizontal | ui.Vertical:
			parts.Viewport = ui.ScrollBoth(ctx)
		default:
			parts.Viewport = ui.Scroll(ctx)
		}
		// A canvas whose height fits still needs page keys on its overflowing
		// horizontal axis. Keep native vertical paging when it can scroll down.
		if axis&ui.Horizontal != 0 && (axis&ui.Vertical == 0 || state.MaxY <= .5) {
			s.horizontalKeys(parts.Viewport, state)
		}
		viewport := parts.Viewport.Fill().MinWidth(0).MinHeight(0).TrackScroll(state).FocusRing(false).Invalid(!valid).
			Label(p.Label).Description(p.Description)
		s.adoptedX, s.adoptedY = state.X, state.Y
		if axis&ui.Horizontal != 0 && state.MaxX > .5 || axis&ui.Vertical != 0 && state.MaxY > .5 {
			viewport.Focusable()
		} else if viewport.Focused() {
			// Keep the current traversal position until focus leaves the viewport.
			viewport.TabStop(false)
		}
		if viewport.FocusVisible() {
			root.Shadow(0, 0, 0, 3, theme.TokensOf(c).Ring.Alpha(.5))
		}
		viewport.Scrollbars(p.Scrollbars != ScrollbarsHidden).KeepScrollbars(p.Scrollbars == ScrollbarsAlways)
		if p.Fade.Edges != 0 && s.binding == state {
			p.Fade.apply(viewport, axis, c.Direction(), s.position, s.width, s.height)
		}
		viewport.Draw(func(painter *ui.Painter, bounds ui.Rect) {
			position := ScrollAreaPosition{state.X, state.Y, state.MaxX, state.MaxY}
			s.adoptedX, s.adoptedY = position.X, position.Y
			geometryChanged := s.width != bounds.W || s.height != bounds.H ||
				s.position.MaxX != position.MaxX || s.position.MaxY != position.MaxY
			offsetChanged := s.initialized && (s.position.X != position.X || s.position.Y != position.Y)
			overflow := scrollOverflow(position, p.OverflowEdgeThreshold)
			overflowChanged := !s.initialized || s.overflow != overflow
			s.width, s.height = bounds.W, bounds.H
			s.position, s.overflow, s.initialized = position, overflow, true
			sameBinding := s.binding == state
			s.binding = state
			if !sameBinding || p.OnScrollSettled == nil {
				s.settleAt = time.Time{}
			}
			if offsetChanged {
				s.changed = true
				if sameBinding && p.OnScrollSettled != nil {
					s.settleAt = painter.Now().Add(scrollAreaSettleDelay)
				}
				if p.OnScroll != nil {
					p.OnScroll(position)
				}
			}
			if overflowChanged && p.OnOverflowChange != nil {
				p.OnOverflowChange(overflow)
			}
			if !state.Scrolling() {
				s.glide = scrollAreaRequest{}
			}
			if s.pending.state == state && !s.pending.measured {
				// Start the glide in the next build, after this layout has
				// published its extent and any removed viewport has closed.
				s.pending.measured = true
				c.Invalidate()
			}
			if !s.settleAt.IsZero() && !state.Scrolling() && s.pending.state == nil {
				if remaining := s.settleAt.Sub(painter.Now()); remaining > 0 {
					painter.After(remaining)
				} else {
					s.settleAt = time.Time{}
					p.OnScrollSettled(position)
					c.Invalidate()
				}
			}
			if geometryChanged || offsetChanged || overflowChanged || !sameBinding && p.Fade.Edges != 0 {
				// Reflect the measured mask and keyboard focusability in the next build.
				c.Invalidate()
			}
		}).Children(func() {
			if content != nil {
				content(c)
			}
		})
	})
	return parts
}

func scrollOverflow(position ScrollAreaPosition, threshold ScrollAreaEdgeThreshold) ScrollAreaOverflow {
	hasX, hasY := position.MaxX > 0, position.MaxY > 0
	return ScrollAreaOverflow{
		HasX:   hasX,
		HasY:   hasY,
		XStart: hasX && position.X > scrollNumber(threshold.XStart),
		XEnd:   hasX && position.MaxX-position.X > scrollNumber(threshold.XEnd),
		YStart: hasY && position.Y > scrollNumber(threshold.YStart),
		YEnd:   hasY && position.MaxY-position.Y > scrollNumber(threshold.YEnd),
	}
}

func scrollFinite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
func scrollNumber(v float32) float32 {
	if !scrollFinite(v) {
		return 0
	}
	return max(0, v)
}
