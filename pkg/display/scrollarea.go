package display

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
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

type scrollAreaViewportKey struct{}
type scrollAreaStateKey struct{}
type scrollAreaRuntimeKey struct{}

type scrollAreaRuntime struct {
	width, height        float32
	position             ScrollAreaPosition
	overflow             ScrollAreaOverflow
	initialized, changed bool
	settleAt             time.Time
	settleBinding        *ui.ScrollState
}

const scrollAreaSettleDelay = 100 * time.Millisecond

// ScrollArea returns the actual MyGo vertical viewport, including fluent
// TrackScroll/ScrollSnap support and MyGo's standard overlay scrollbars.
func ScrollArea(c *ui.Context, content func()) ui.Element {
	return ui.Scroll(c).Fill().Children(content)
}

// ScrollAreaWith separates the layout surface from its MyGo viewport.
// Size and decorate Root, and use Props.State or Parts.State to move the
// content. Scrollbar painting, geometry and input all belong to MyGo.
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
		viewport := parts.Viewport.Fill().MinWidth(0).MinHeight(0).TrackScroll(state).FocusRing(false).Invalid(!valid).
			Label(p.Label).Description(p.Description)
		if axis&ui.Horizontal != 0 && state.MaxX > .5 || axis&ui.Vertical != 0 && state.MaxY > .5 {
			viewport.Focusable()
		}
		if viewport.FocusVisible() {
			root.Shadow(0, 0, 0, 3, theme.TokensOf(c).Ring.Alpha(.5))
		}
		viewport.Scrollbars(p.Scrollbars != ScrollbarsHidden).KeepScrollbars(p.Scrollbars == ScrollbarsAlways)
		viewport.Draw(func(painter *ui.Painter, bounds ui.Rect) {
			position := ScrollAreaPosition{state.X, state.Y, state.MaxX, state.MaxY}
			geometryChanged := s.width != bounds.W || s.height != bounds.H ||
				s.position.MaxX != position.MaxX || s.position.MaxY != position.MaxY
			offsetChanged := s.initialized && (s.position.X != position.X || s.position.Y != position.Y)
			overflow := scrollOverflow(position, p.OverflowEdgeThreshold)
			overflowChanged := !s.initialized || s.overflow != overflow
			s.width, s.height = bounds.W, bounds.H
			s.position, s.overflow, s.initialized = position, overflow, true
			sameBinding := s.settleBinding == state
			s.settleBinding = state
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
			if !s.settleAt.IsZero() && !state.Scrolling() {
				if remaining := s.settleAt.Sub(painter.Now()); remaining > 0 {
					painter.After(remaining)
				} else {
					s.settleAt = time.Time{}
					p.OnScrollSettled(position)
					c.Invalidate()
				}
			}
			if geometryChanged || offsetChanged || overflowChanged {
				// Reflect the accepted state and keyboard focusability in the next build.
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
