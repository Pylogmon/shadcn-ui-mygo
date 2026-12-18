package display

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ScrollbarVisibility uint8

const (
	// ScrollbarsAuto follows the system visibility preference. MyGo shows
	// overlay bars on hover, during a drag and briefly after scrolling.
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
	Scrollbars       ScrollbarVisibility
	ScrollbarsSource func() ScrollbarVisibility
	// Fade masks the selected viewport edges according to the native scroll position.
	Fade ScrollAreaFade
	// FadeSource binds a live mask configuration and takes precedence over Fade.
	FadeSource func() ScrollAreaFade
	// OnScroll receives the accepted offset after native layout/clamping.
	// Initial placement is silent; wheel, keyboard, drag and app changes notify.
	OnScroll func(ScrollAreaPosition)
	// OnScrollSettled reports the last accepted position after 100 ms without
	// movement, once any native ScrollTo glide has finished. Initial placement
	// and a replacement scroll-state binding are silent.
	OnScrollSettled             func(ScrollAreaPosition)
	OverflowEdgeThreshold       ScrollAreaEdgeThreshold
	OverflowEdgeThresholdSource func() ScrollAreaEdgeThreshold
	// OnOverflowChange receives the first measured state and subsequent changes,
	// including when content, viewport size or thresholds change without scrolling.
	OnOverflowChange func(ScrollAreaOverflow)
}

type ScrollAreaParts struct {
	Root, Viewport ui.Element
	State          *ui.ScrollState
	// Overflow is the latest overflow measured by the native viewport.
	Overflow func() ScrollAreaOverflow
	scrollTo func(float32, float32, ui.Animation)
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

func (p ScrollAreaParts) ScrollTo(x, y float32, animation ui.Animation) {
	if p.scrollTo != nil && p.Viewport.Valid() {
		p.scrollTo(x, y, animation)
	}
}

const scrollAreaSettleDelay = 100 * time.Millisecond

func ScrollArea(content func()) ui.Element {
	return ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(content)
}

func ScrollAreaWith(p ScrollAreaProps, content func()) ScrollAreaParts {
	c := ui.Current()
	tokens := theme.TokensReader()
	direction := ui.NewMemo(c.Direction)
	axis := p.Orientation
	valid := axis == 0 || axis == ui.Horizontal || axis == ui.Vertical || axis == ui.Horizontal|ui.Vertical
	if !valid || axis == 0 {
		axis = ui.Vertical
	}
	bars := func() ScrollbarVisibility {
		if p.ScrollbarsSource != nil {
			return p.ScrollbarsSource()
		}
		return p.Scrollbars
	}
	invalid := func() bool { return !valid || bars() > ScrollbarsHidden }
	root := ui.Box().Role(ui.RoleNone).Invalid(invalid).Style(style.Width(style.Fill), style.Height(style.Fill),
		style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
	state := p.State
	if state == nil {
		state = ui.NewScrollState()
	}
	parts := ScrollAreaParts{Root: root, State: state}
	position := func() ScrollAreaPosition { return ScrollAreaPosition{state.X(), state.Y(), state.MaxX(), state.MaxY()} }
	overflow := ui.NewMemo(func() ScrollAreaOverflow {
		threshold := p.OverflowEdgeThreshold
		if p.OverflowEdgeThresholdSource != nil {
			threshold = p.OverflowEdgeThresholdSource()
		}
		return scrollOverflow(position(), threshold)
	})
	parts.Overflow = overflow.Get
	var target *ui.Point
	targetStarted := false
	parts.scrollTo = func(x, y float32, a ui.Animation) {
		if !scrollFinite(x) || !scrollFinite(y) || a.Duration < 0 || a.Delay < 0 {
			panic("display: ScrollTo requires finite coordinates and non-negative timing")
		}
		if motion.ReducedIn(c) || a.Duration == 0 && a.Delay == 0 {
			state.ScrollTo(x, y)
			target = nil
			return
		}
		to := ui.Point{X: x, Y: y}
		target, targetStarted = &to, false
		state.ScrollTo(x, y, a)
	}
	root.Children(func() {
		var viewport ui.Element
		switch axis {
		case ui.Horizontal:
			viewport = ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX))
		case ui.Horizontal | ui.Vertical:
			viewport = ui.ScrollView().Style(style.Overflow(style.ScrollBoth))
		default:
			viewport = ui.ScrollView()
		}
		parts.Viewport = viewport.Key("scroll-area").TrackScroll(state).FocusRing(false).Invalid(invalid).Label(p.Label).Description(p.Description).
			Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0))
		setBars := func(visibility ScrollbarVisibility) {
			viewport.Scrollbars(visibility != ScrollbarsHidden).KeepScrollbars(visibility == ScrollbarsAlways)
		}
		if p.ScrollbarsSource == nil {
			setBars(p.Scrollbars)
		} else {
			ui.Watch(p.ScrollbarsSource, func(visibility, _ ScrollbarVisibility) { setBars(visibility) })
		}
		root.Style(style.Dynamic(func() style.Attr {
			if viewport.FocusVisible() {
				return style.Shadow(style.BoxShadow{Spread: 3, Color: tokens().FocusRingColor().Alpha(.5)})
			}
			return style.Attr{}
		}))
		viewportSize := viewport.Size()
		viewport.OnKey(func(event ui.KeyEvent) bool {
			if event.Mods != 0 || !viewport.Focused() {
				return false
			}
			target = nil
			if axis&ui.Horizontal == 0 || state.MaxX() <= .5 || axis&ui.Vertical != 0 && state.MaxY() > .5 {
				return false
			}
			w := viewportSize.Peek().Width
			page := max(w-40, w/2)
			x := state.X()
			switch event.Key {
			case ui.KeyHome:
				x = 0
			case ui.KeyEnd:
				x = state.MaxX()
			case ui.KeyPageUp:
				x -= page
			case ui.KeyPageDown:
				x += page
			default:
				return false
			}
			state.ScrollTo(x, state.Y())
			return true
		}).OnScroll(func(ui.ScrollEvent) bool { target = nil; return false }).
			OnPointer(func(event ui.PointerEvent) {
				if event.Kind == ui.PointerPress {
					target = nil
				}
			})
		ui.Watch(func() bool {
			p := position()
			return axis&ui.Horizontal != 0 && p.MaxX > .5 || axis&ui.Vertical != 0 && p.MaxY > .5
		}, func(focusable, _ bool) {
			if focusable {
				viewport.Focusable().TabStop(true)
			} else {
				viewport.TabStop(false)
			}
		})
		type sample struct {
			position  ScrollAreaPosition
			viewport  ui.Size
			overflow  ScrollAreaOverflow
			scrolling bool
			fade      ScrollAreaFade
			direction ui.Direction
		}
		var last sample
		var cancel func()
		initialized, moved := false, false
		var readyPosted bool
		var pendingOverflow bool
		fade := p.FadeSource
		if fade == nil {
			fade = func() ScrollAreaFade { return p.Fade }
		}
		ui.Watch(func() sample {
			return sample{position(), viewportSize.Get(), overflow.Get(), state.Scrolling(), fade(), direction.Get()}
		}, func(now, _ sample) {
			if now.viewport.Width <= 0 || now.viewport.Height <= 0 {
				return
			}
			if now.fade.Edges != 0 || last.fade.Edges != 0 {
				now.fade.apply(viewport, axis, now.direction, now.position, now.viewport.Width, now.viewport.Height)
			}
			if !initialized && !readyPosted {
				readyPosted = true
				// Layout publishes size before TrackScroll publishes its first offset.
				c.Post(func() { initialized = viewport.Valid() })
			}
			if cancel != nil {
				cancel()
				cancel = nil
			}
			changed := initialized && (now.position.X != last.position.X || now.position.Y != last.position.Y)
			if changed {
				moved = true
				root.SetChanged()
				if p.OnScroll != nil {
					p.OnScroll(now.position)
				}
			}
			if p.OnOverflowChange != nil && !pendingOverflow && (!initialized || last.overflow != now.overflow) {
				pendingOverflow = true
				c.Post(func() {
					pendingOverflow = false
					if viewport.Valid() {
						p.OnOverflowChange(overflow.Peek())
					}
				})
			}
			last = now
			if !now.scrolling && moved && p.OnScrollSettled != nil {
				cancel = c.After(scrollAreaSettleDelay, func() {
					cancel = nil
					moved = false
					p.OnScrollSettled(now.position)
				})
			}
			if target != nil {
				// Size and position are published separately after layout.
				// An initial size update can arrive before the glide starts.
				if now.scrolling {
					targetStarted = true
				} else if targetStarted {
					target = nil
				}
			}
		})
		ui.Watch(func() bool { return motion.ReducedIn(c) }, func(reduced, _ bool) {
			if reduced && target != nil {
				state.ScrollTo(target.X, target.Y)
				target = nil
			}
		})
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		viewport.Children(content)
	})
	return parts
}
