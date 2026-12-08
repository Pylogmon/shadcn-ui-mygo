package overlay

import (
	"fmt"
	"math"
	"slices"
	"sync"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DrawerSnapPoint is a visible extent: Size is in DIPs; Fraction is a share of
// the window along the swipe axis. Set exactly one. Mixed units are supported.
// Resolved points must be strictly increasing; closing is a separate outcome.
type DrawerSnapPoint struct{ Size, Fraction float32 }

// DrawerSnapChangeReason identifies the input requesting another snap point.
type DrawerSnapChangeReason uint8

const (
	DrawerSnapSwipe DrawerSnapChangeReason = iota + 1
	DrawerSnapKeyboard
	DrawerSnapReset
)

type DrawerProps struct {
	Title, Description string
	// Height preserves the original vertical API; Size works for every side.
	Height, Width, Size, MaxSize float32
	// SizeSource replaces Size with a live extent supplied by the caller.
	SizeSource func() float32
	// MaxSizeSource replaces MaxSize with a live limit supplied by the caller.
	MaxSizeSource func() float32
	// FitContent sizes a top or bottom drawer from its content when neither
	// an explicit height nor snap points are supplied.
	FitContent  bool
	Side        Placement
	LogicalSide bool
	SnapPoints  []DrawerSnapPoint
	// SnapPointsSource keeps snap geometry in sync with the caller's layout.
	SnapPointsSource func() []DrawerSnapPoint
	// SnapToSequentialPoints chooses stops by drag distance. A fast short
	// swipe can advance to the adjacent stop without projecting past it.
	SnapToSequentialPoints bool
	// SequentialSource chooses how a swipe projects from the distance it traveled.
	SequentialSource func() bool
	// ActiveSnap indexes SnapPoints (or the single default point), starting at 0.
	// Controlled changes animate without reporting OnSnapChange.
	ActiveSnap *ui.Signal[int]
	// DefaultSnap seeds local state when valid snap points first appear.
	// It also supplies the reset target on user dismissal.
	DefaultSnap int
	// KeepSnapOnDismiss retains the selected stop after user dismissal.
	// Direct updates to open always leave the snap alone.
	KeepSnapOnDismiss bool
	// HandleOnly limits swiping to the real visible handle. Otherwise the
	// panel's unclaimed background also swipes. Interactive children retain
	// their own gestures; MyGo does not hand their presses to parent draggables.
	HandleOnly, ShowSwipeHandle, DisableSwipe bool
	HandleOnlySource, DisableSwipeSource      func() bool
	HideClose, HideHeader, NonModal           bool
	// TrapFocus uses the native keyboard focus scope even with NonModal.
	// The native scope also blocks background pointer input and scrolling.
	TrapFocus                                                        bool
	PreventOutsideDismiss, PreventEscapeDismiss, PreventSwipeDismiss bool
	InitialFocus, ReturnFocus                                        *ui.Element
	ContentPadding, ContentGap                                       *float32
	// Header replaces the visible heading. Title and Description still label
	// the native drawer. NoScroll lets the body provide its own scrolling.
	Header   func()
	NoScroll bool
	Footer   func()
	// ConfigurePanel styles or observes the mounted surface.
	ConfigurePanel func(ui.Element)
	// OnBeforeSnapChange may reject a user-requested stop or dismissal
	// reset. Rejecting a reset still lets the drawer close. Programmatic
	// changes bypass the guard.
	OnBeforeSnapChange func(index int, reason DrawerSnapChangeReason) bool
	OnSnapChange       func(index int)
	// OnBeforeDismiss can reject a user dismissal, including a swipe to close.
	OnBeforeDismiss      func(ModalDismissReason) bool
	OnOpenChange         func(bool)
	OnOpenChangeComplete func(bool)
	// DismissThreshold is the fraction below the smallest snap needed to close,
	// default 1/3, or 1/2 with sequential snapping. A fast flick may also
	// close the drawer.
	DismissThreshold float32
}

func drawerAxis(p ui.Point, side Placement) float32 {
	switch side {
	case Top:
		return -p.Y
	case Left:
		return -p.X
	case Right:
		return p.X
	default:
		return p.Y
	}
}
func drawerPoint(v float32, side Placement) ui.Point {
	switch side {
	case Top:
		return ui.Point{Y: -v}
	case Left:
		return ui.Point{X: -v}
	case Right:
		return ui.Point{X: v}
	default:
		return ui.Point{Y: v}
	}
}
func drawerPoints(p DrawerProps, extent, available float32, side Placement) (full float32, points []float32, valid bool) {
	valid = side >= Bottom && side <= Right
	maximum, good := modalDimension(p.MaxSize, max(float32(1), extent-16))
	valid = valid && good
	maximum = min(available, maximum)
	fallback := p.Height
	if side == Left || side == Right {
		fallback = p.Width
	}
	fallback, good = modalDimension(fallback, 384)
	valid = valid && good
	full, good = modalDimension(p.Size, fallback)
	valid = valid && good
	full = min(maximum, full)
	if len(p.SnapPoints) == 0 {
		return full, []float32{full}, valid
	}
	for _, point := range p.SnapPoints {
		size, fraction := point.Size, point.Fraction
		if !drawerFinite(size) || !drawerFinite(fraction) || size < 0 || fraction < 0 || fraction > 1 || (size > 0) == (fraction > 0) {
			valid = false
			continue
		}
		if fraction > 0 {
			size = extent * fraction
		}
		size = min(maximum, size)
		if size <= 0 || len(points) > 0 && size <= points[len(points)-1] {
			valid = false
		}
		points = append(points, size)
		full = max(full, size)
	}
	if !valid || len(points) != len(p.SnapPoints) {
		return full, []float32{full}, false
	}
	return full, points, true
}
func drawerFinite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

type drawerTravel struct{ full, inset float32 }

func (d drawerTravel) closed() float32 { return d.full + d.inset }

func (d drawerTravel) stop(point float32) float32 {
	if point >= d.full {
		return 0
	}
	// A compact snap crosses the window edge. Include the gutter so the
	// amount still on screen matches the requested visible extent.
	return d.closed() - point
}

// sequentialRelease uses the unprojected release position. A fast
// swipe can reach the adjacent stop even if it falls short of its midpoint.
func (d drawerTravel) sequentialRelease(points []float32, index int, release, velocity float32) (position float32, fastClose bool) {
	position = max(0, min(d.closed(), release))
	delta := release - d.stop(points[index])
	// The source's .5 CSS pixels/ms maps to 500 DIPs/s in MyGo.
	if !drawerFinite(velocity) || math.Abs(float64(velocity)) < 500 || velocity*delta <= 0 {
		return position, false
	}
	if delta > 0 {
		if index == 0 {
			return position, true
		}
		return max(position, d.stop(points[index-1])), false
	}
	if index+1 < len(points) {
		return min(position, d.stop(points[index+1])), false
	}
	return position, false
}

func (d drawerTravel) swipeProgress(points []float32, offset float32) float32 {
	start, span := float32(0), d.closed()
	if len(points) > 1 {
		last := len(points) - 1
		start, span = d.stop(points[last]), points[last]-points[last-1]
		if start == 0 {
			span += d.inset
		}
	}
	return max(0, min(1, (offset-start)/span))
}

func (d drawerTravel) backdropShade(points []float32, offset float32) float32 {
	shade := 1 - d.swipeProgress(points, offset)
	if len(points) > 0 {
		return max(.5, shade)
	}
	return shade
}

func drawerSwipeExitTiming(remaining, velocity float32) time.Duration {
	const defaultDuration = 400 * time.Millisecond
	if !drawerFinite(remaining) || remaining <= 0 || !drawerFinite(velocity) || velocity <= 200 {
		return defaultDuration
	}
	// Base UI estimates the travel time at 0.2–4 DIP/ms, clamps it to
	// 80–360 ms, and maps this range to 0.1–1 of the default exit time.
	estimate := max(80, min(360, remaining*1000/min(velocity, 4000)))
	return time.Duration(float32(defaultDuration) * (.1 + .9*(estimate-80)/280))
}

type drawerLayout struct {
	available, extent, full, inset float32
	points                         []float32
	valid                          bool
	hasSnaps                       bool
}

type drawerLayer struct {
	side             Placement
	extent           *ui.Memo[float32]
	exposure         *ui.Animated
	fraction         *ui.Memo[float32]
	modal            bool
	coversParent     bool
	ancestorBackdrop bool
	dragging         *ui.Signal[bool]
	child            *ui.Signal[*drawerLayer]
	close            func(ModalDismissReason) bool
}

var drawerLayers sync.Map // map[*ui.Context]*drawerLayer

// DrawerClose binds a button to its nearest drawer.
func DrawerClose(button ui.Element) ui.Element {
	if layer, ok := drawerLayers.Load(ui.Current()); ok {
		drawer := layer.(*drawerLayer)
		button.OnClick(func() { drawer.close(ModalDismissCloseButton) })
	}
	return button
}

// Drawer mounts an edge panel with native pointer capture, scroll and focus.
func Drawer(open *ui.Signal[bool], p DrawerProps, content func()) {
	if open == nil {
		return
	}
	if p.LogicalSide && (p.Side == Left || p.Side == Right) {
		ui.DynamicOn(ui.Current().Direction, func(direction ui.Direction) {
			props := p
			props.Side = logicalSide(p.Side, true, direction)
			drawDrawer(open, props, content)
		})
		return
	}
	drawDrawer(open, p, content)
}

func drawDrawer(open *ui.Signal[bool], p DrawerProps, content func()) {
	c := ui.Current()
	reduce := motion.ReducedSource()
	direction := ui.Untrack(c.Direction)
	tokens := theme.TokensReader()
	side := p.Side
	vertical := side != Left && side != Right
	axis := mygostyle.Horizontal
	if vertical {
		axis = mygostyle.Vertical
	}
	swipe := retainDrawerSwipe(c, open)
	fit := p.FitContent && vertical && p.Height <= 0 && p.Size <= 0 && p.SizeSource == nil && len(p.SnapPoints) == 0 && p.SnapPointsSource == nil
	disabled := func() bool {
		if p.DisableSwipeSource != nil {
			return p.DisableSwipeSource()
		}
		return p.DisableSwipe
	}
	handleOnly := func() bool {
		if p.HandleOnlySource != nil {
			return p.HandleOnlySource()
		}
		return p.HandleOnly
	}
	sequentialSnaps := func() bool {
		if p.SequentialSource != nil {
			return p.SequentialSource()
		}
		return p.SnapToSequentialPoints
	}
	snapPoints := func() []DrawerSnapPoint {
		if p.SnapPointsSource != nil {
			return p.SnapPointsSource()
		}
		return p.SnapPoints
	}
	maxSize := func() float32 {
		if p.MaxSizeSource != nil {
			return p.MaxSizeSource()
		}
		return p.MaxSize
	}
	measured := ui.NewSignal(float32(0))
	layout := ui.NewMemoFunc(func() drawerLayout {
		w := c.Size().Get()
		extent := w.Width
		if vertical {
			extent = w.Height
		}
		inset := min(drawerStyleOf(tokens()).inset, max(0, (min(w.Width, w.Height)-1)/2))
		available := max(1, extent-2*inset)
		props := p
		if p.SizeSource != nil {
			props.Size = p.SizeSource()
		}
		props.MaxSize = maxSize()
		props.SnapPoints = snapPoints()
		full, points, valid := drawerPoints(props, extent, available, side)
		if fit {
			limit, good := modalDimension(props.MaxSize, max(1, extent-96))
			full = min(available, limit)
			if actual := measured.Get(); actual > 0 {
				full = min(full, actual)
			}
			points[0], valid = full, valid && good
		}
		return drawerLayout{available: available, extent: extent, full: full, inset: inset, points: points, valid: valid, hasSnaps: len(props.SnapPoints) > 0}
	}, nil)
	index := p.ActiveSnap
	if index == nil {
		index = ui.NewSignal(p.DefaultSnap)
	}
	active := func() int {
		return max(0, min(index.Get(), len(layout.Get().points)-1))
	}
	stop := func() float32 {
		l := layout.Get()
		return (drawerTravel{l.full, l.inset}).stop(l.points[active()])
	}
	animation := ui.Animation{Duration: 450 * time.Millisecond, Ease: motion.EaseOut}
	offset := ui.NewAnimated(ui.Untrack(stop), animation)
	exposure := ui.NewAnimated(0, animation)
	closing := ui.NewSignal(false)
	dragging := ui.NewSignal(false)
	layer := &drawerLayer{
		side: side, extent: ui.NewMemo(func() float32 { return layout.Get().full }), exposure: exposure, modal: !p.NonModal || p.TrapFocus,
		coversParent: !p.NonModal && !p.TrapFocus, child: ui.NewSignal[*drawerLayer](nil), dragging: dragging,
	}
	layer.fraction = ui.NewMemo(func() float32 {
		l := layout.Get()
		travel := drawerTravel{l.full, l.inset}
		if !open.Get() && !closing.Get() {
			return min(1, swipe.distance.Get()/max(1, l.full))
		}
		return min(1, max(0, (travel.closed()-offset.Get())/max(1, l.points[active()])))
	})
	backdrop := layer.coversParent
	if value, ok := drawerLayers.Load(c); ok {
		parent := value.(*drawerLayer)
		layer.ancestorBackdrop = parent.coversParent || parent.ancestorBackdrop
		backdrop = backdrop && !layer.ancestorBackdrop
		ui.Watch(func() bool { return open.Get() || closing.Get() }, func(shown, _ bool) {
			if shown {
				parent.child.Set(layer)
			} else if parent.child.Peek() == layer {
				parent.child.Set(nil)
			}
		})
		ui.OnCleanup(func() {
			if parent.child.Peek() == layer {
				parent.child.Set(nil)
			}
		})
	}
	if value, ok := drawerIndentScopes.Load(c); ok {
		value.(*drawerIndentScope).add(layer.fraction, open)
	}
	swipeTarget := &drawerSwipeTarget{
		extent: func() float32 { return layout.Peek().full },
		onOpening: func() {
			if p.OnOpenChange != nil {
				p.OnOpenChange(true)
			}
		},
	}
	swipe.target = swipeTarget
	ui.OnCleanup(func() {
		if swipe.target == swipeTarget {
			swipe.target = nil
		}
	})
	setSnap := func(next int, reason DrawerSnapChangeReason) {
		next = max(0, min(next, len(layout.Peek().points)-1))
		if next == active() || p.OnBeforeSnapChange != nil && !p.OnBeforeSnapChange(next, reason) {
			return
		}
		index.Set(next)
		if p.OnSnapChange != nil {
			p.OnSnapChange(next)
		}
	}
	moveToStop := func() {
		point := ui.Untrack(stop)
		if reduce() {
			offset.Jump(point)
		} else {
			offset.Set(point)
		}
	}
	var dragExit time.Duration
	dismissedOutside := false
	layer.close = func(reason ModalDismissReason) bool {
		if !open.Peek() || layer.child.Peek() != nil || p.OnBeforeDismiss != nil && !p.OnBeforeDismiss(reason) {
			return false
		}
		dismissedOutside = reason == ModalDismissOutsidePress && (p.NonModal || p.TrapFocus)
		open.Set(false)
		if p.OnOpenChange != nil {
			p.OnOpenChange(false)
		}
		if !p.KeepSnapOnDismiss {
			setSnap(p.DefaultSnap, DrawerSnapReset)
		}
		return true
	}
	release := func(velocity float32, canceled bool) {
		pos := offset.Get()
		dragging.Set(false)
		if canceled || !open.Peek() || layer.child.Peek() != nil {
			moveToStop()
			return
		}
		l := layout.Peek()
		sequential := sequentialSnaps() && l.hasSnaps
		threshold := p.DismissThreshold
		if !drawerFinite(threshold) || threshold <= 0 || threshold >= 1 {
			threshold = 1.0 / 3.0
			if sequential {
				threshold = .5
			}
		}
		travel := drawerTravel{l.full, l.inset}
		closed := travel.closed()
		projected := min(closed, max(0, ui.Project(pos, velocity)))
		closeAt := closed - l.points[0]*(1-threshold)
		passedClose := projected >= closeAt
		if sequential {
			var fastClose bool
			projected, fastClose = travel.sequentialRelease(l.points, active(), pos, velocity)
			passedClose = fastClose || projected > closeAt
		}
		if !p.PreventSwipeDismiss && passedClose {
			dragExit = drawerSwipeExitTiming(closed-pos, velocity)
			if layer.close(ModalDismissSwipe) {
				return
			}
			dragExit = 0
			moveToStop()
			return
		}
		best, distance := active(), float32(math.Inf(1))
		for i, point := range l.points {
			if d := float32(math.Abs(float64(projected - travel.stop(point)))); d < distance || sequential && d == distance {
				best, distance = i, d
			}
		}
		setSnap(best, DrawerSnapSwipe)
		moveToStop()
	}
	ui.Watch(stop, func(value, _ float32) {
		if open.Peek() && !dragging.Peek() {
			if reduce() {
				offset.Jump(value)
			} else {
				offset.Set(value)
			}
		}
	})

	wasOpen := false
	var fromSwipe bool
	var finish func()
	disposed := false
	ready := func() bool { return !fit || measured.Get() > 0 }
	ui.Watch(func() bool { return open.Get() && (ready() || reduce()) }, func(shown, _ bool) {
		if !shown && !wasOpen {
			return
		}
		if finish != nil {
			finish()
			finish = nil
		}
		l := layout.Peek()
		travel := drawerTravel{l.full, l.inset}
		duration := 450 * time.Millisecond
		if reduce() {
			duration = 0
		} else if !shown && dragExit > 0 {
			duration = dragExit
		}
		dragExit = 0
		if shown {
			fromSwipe = swipe.distance.Peek() > 0
			if !closing.Peek() {
				offset.Jump(max(0, travel.closed()-swipe.distance.Peek()))
			}
			closing.Set(false)
			swipe.distance.Set(0)
		} else {
			closing.Set(duration > 0)
		}
		wasOpen = shown
		target, alpha := travel.closed(), float32(0)
		if shown {
			target, alpha = ui.Untrack(stop), 1
		}
		if duration == 0 {
			offset.Jump(target)
			exposure.Jump(alpha)
		} else {
			movement := ui.Animation{Duration: duration, Ease: motion.EaseOut}
			offset.Animate(target, movement)
			exposure.Animate(alpha, movement)
		}
		finish = c.After(max(0, duration), func() {
			finish = nil
			if !shown {
				closing.Set(false)
				if !dismissedOutside && p.ReturnFocus != nil && p.ReturnFocus.Valid() {
					target := *p.ReturnFocus
					target.Focus()
					if !target.Focused() {
						c.Post(func() {
							if !disposed && !open.Peek() {
								target.Focus()
							}
						})
					}
				}
				dismissedOutside = false
			}
			if p.OnOpenChangeComplete != nil {
				p.OnOpenChangeComplete(shown)
			}
		})
	})
	ui.OnCleanup(func() {
		disposed = true
		if finish != nil {
			finish()
		}
	})

	panelPosition := func() ui.Point {
		l := layout.Get()
		out := offset.Get()
		if !open.Get() && !closing.Get() {
			out = max(0, l.full+l.inset-swipe.distance.Get())
		} else if !ready() && !reduce() {
			out = l.full + l.inset
		}
		return drawerPoint(out, side)
	}
	stack := ui.NewMemo(func() float32 {
		var depth float32
		for child := layer.child.Get(); child != nil; child = child.child.Get() {
			depth += min(child.exposure.Get(), child.fraction.Get())
		}
		return depth
	})
	ui.Show(func() bool { return open.Get() || closing.Get() || swipe.distance.Get() > 0 }, func() {
		ui.Overlay(func() {
			back := ui.Box().Direction(direction).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0), mygostyle.Left(0)).
				PassThrough(p.NonModal || p.TrapFocus).IgnoreInput(func() bool { return !open.Get() && !closing.Get() })
			if layer.modal {
				ui.Watch(open.Get, func(shown, _ bool) {
					if shown {
						back.Modal()
					}
				})
			}
			if backdrop {
				back.Style(mygostyle.Background(func() mygostyle.Color {
					l := layout.Get()
					points := l.points
					if !l.hasSnaps {
						points = nil
					}
					travel := drawerTravel{l.full, l.inset}
					shade := travel.backdropShade(points, drawerAxis(panelPosition(), side))
					return mygostyle.RGBA(0, 0, 0, modalStyleOf(tokens()).shade*shade)
				}))
			}
			back.Children(func() {
				t := ui.Untrack(tokens)
				look, modal := drawerStyleOf(t), modalStyleOf(t)
				enteringFit := func() bool { return fit && !fromSwipe && !reduce() && exposure.Get() <= 0 }
				interactive := func() bool { return open.Get() && !enteringFit() }
				panel := ui.Column().Role(ui.RoleDialog).Label(p.Title).Description(p.Description).
					IgnoreInput(func() bool { return !interactive() }).AccessHidden(func() bool { return !interactive() }).
					OnPressOutside(func() {
						if !p.PreventOutsideDismiss {
							layer.close(ModalDismissOutsidePress)
						}
					}).
					OverlayShortcut(0, ui.KeyEscape, func() {
						if !p.PreventEscapeDismiss {
							layer.close(ModalDismissEscape)
						}
					})
				if fit {
					panel.Style(mygostyle.Opacity(func() float32 {
						if open.Get() && enteringFit() {
							return 0
						}
						return 1
					}))
				}
				modal.surface(panel, modal.sheet)
				l := layout.Peek()
				type panelFrame struct {
					style mygostyle.Attr
					radii [4]float32
				}
				frame := ui.NewMemoFunc(func() panelFrame {
					t := tokens()
					styles, radii := drawerStyleOf(t).frame(t, side, layout.Get().inset)
					return panelFrame{mygostyle.Of(styles, mygostyle.Background(t.Popover), mygostyle.TextColor(t.PopoverForeground)), radii}
				}, nil)
				panel.Style(mygostyle.Dynamic(func() mygostyle.Attr { return frame.Get().style }))
				full := func() float32 {
					l := layout.Get()
					extent := l.full
					if vertical {
						limit, _ := modalDimension(maxSize(), l.available)
						for child := layer.child.Get(); child != nil; child = child.child.Get() {
							if child.side == side {
								extent = min(l.available, limit, child.extent.Get())
							}
						}
					}
					return extent
				}
				scale := func() float32 { return max(.8, 1-.05*stack.Get()) }
				originX, originY := float32(.5), float32(.5)
				switch side {
				case Top:
					originY = 0
				case Left:
					originX = 0
				case Right:
					originX = 1
				default:
					originY = 1
				}
				var height *ui.Animated
				if vertical {
					height = ui.NewAnimated(ui.Untrack(full), ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.EaseOut})
					type heightState struct {
						value   float32
						held    bool
						reduced bool
						ready   bool
					}
					ui.Watch(func() heightState {
						return heightState{full(), dragging.Get() || closing.Get(), reduce(), ready()}
					}, func(state, previous heightState) {
						switch {
						case state.held:
							height.Stop()
						case state.reduced || state.ready && !previous.ready:
							height.Jump(state.value)
						default:
							height.Set(state.value)
						}
					})
					panel.Style(mygostyle.Height(height.Get))
				} else {
					panel.Style(mygostyle.Width(full))
				}
				position := ui.NewMemo(func() ui.Point {
					shift := drawerPoint(-16*stack.Get()-full()*(1-scale()), side)
					offset := panelPosition()
					if fit && height != nil && !dragging.Get() && exposure.Get() < 1 {
						l := layout.Get()
						distance := drawerAxis(offset, side)
						offset = drawerPoint(distance*(height.Get()+l.inset)/(l.full+l.inset), side)
					}
					return ui.Point{X: offset.X + shift.X, Y: offset.Y + shift.Y}
				})
				panel.Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Overflow(mygostyle.Clip),
					mygostyle.Origin(originX, originY), mygostyle.Scale(scale),
					mygostyle.X(func() float32 { return position.Get().X }), mygostyle.Y(func() float32 { return position.Get().Y }))
				shade := ui.AnimateTo(func() float32 {
					if layer.child.Get() != nil {
						return .05
					}
					return 0
				}, animation)
				ui.Effect(func() { shade.Get(); panel.Repaint() })
				panel.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
					if alpha := shade.Get(); alpha > 0 {
						painter.FillRadii(bounds, frame.Get().radii, mygostyle.RGBA(0, 0, 0, alpha))
					}
				})
				if look.shadow {
					modal.shadowPanel(panel, false)
				}
				pad := modalSpace(p.ContentPadding, modal.sheetPadding)
				gap := modalSpace(p.ContentGap, look.wideGap)
				panel.Style(mygostyle.Padding(pad), mygostyle.Gap(gap)).Invalid(func() bool { return !layout.Get().valid })
				allowed := func() bool {
					return !disabled() && layout.Peek().valid && open.Peek() && layer.child.Peek() == nil && c.WindowActive().Peek()
				}
				controller := drawerDrag{ctx: c, side: side, offset: offset, dragging: dragging, allowed: allowed,
					limit: func() float32 { l := layout.Peek(); return l.full + l.inset }, release: release}
				if height != nil {
					controller.onBegin = func() {
						if painted := panel.LayoutBounds().H; painted > 0 {
							height.Jump(painted)
						}
					}
					controller.onEnd = func() {
						if open.Peek() {
							height.Set(ui.Untrack(full))
						}
					}
				}
				type gestureOptions struct {
					enabled, handle, sequential bool
					snap                        int
					points                      []DrawerSnapPoint
				}
				ui.WatchFunc(func() gestureOptions {
					enabled := open.Get() && layer.child.Get() == nil && c.WindowActive().Get() && !disabled()
					return gestureOptions{enabled, handleOnly(), sequentialSnaps(), index.Get(), snapPoints()}
				}, func(_, _ gestureOptions) {
					if controller.held {
						controller.end(true)
					}
				}, func(a, b gestureOptions) bool {
					return a.enabled == b.enabled && a.handle == b.handle && a.sequential == b.sequential &&
						a.snap == b.snap && slices.Equal(a.points, b.points)
				})
				if (!p.HandleOnly || p.HandleOnlySource != nil) && (!p.DisableSwipe || p.DisableSwipeSource != nil) {
					panel.DragAxis(axis).OnPointer(func(event ui.PointerEvent) {
						if !handleOnly() {
							controller.pointer(event)
						}
					})
				}
				if p.ConfigurePanel != nil {
					p.ConfigurePanel(panel)
				}
				var grip, header, body, footer, closeButton ui.Element
				panel.Children(func() {
					previous, nested := drawerLayers.Swap(c, layer)
					defer func() {
						if nested {
							drawerLayers.Store(c, previous)
						} else {
							drawerLayers.Delete(c)
						}
					}()
					if p.ShowSwipeHandle || p.HandleOnly || p.HandleOnlySource != nil {
						var paint func() ui.Element
						grip, paint = look.grip(side, func() mygostyle.Color { return tokens().Muted })
						grip.Children(func() { paint() })
						if !p.DisableSwipe || p.DisableSwipeSource != nil {
							grip.DragAxis(axis).OnPointer(controller.pointer)
						}
						if p.HandleOnly || p.HandleOnlySource != nil || l.hasSnaps || p.SnapPointsSource != nil {
							orientation := ui.Horizontal
							if vertical {
								orientation = ui.Vertical
							}
							grip.Focusable().Role(ui.RoleSlider).Label("Resize drawer").Orientation(orientation).Step(1).
								Disabled(func() bool { return disabled() || !layout.Get().valid || !open.Get() }).
								Value(func() string { return fmt.Sprintf("Snap %d of %d", active()+1, len(layout.Get().points)) }).
								OnKey(func(ev ui.KeyEvent) bool {
									if ev.Mods != 0 || !allowed() {
										return false
									}
									next := active()
									switch ev.Key {
									case ui.KeyUp, ui.KeyRight:
										next++
									case ui.KeyDown, ui.KeyLeft:
										next--
									case ui.KeyHome:
										next = 0
									case ui.KeyEnd:
										next = len(layout.Peek().points) - 1
									default:
										return false
									}
									setSnap(next, DrawerSnapKeyboard)
									return true
								})
							ui.Watch(func() [2]int { return [2]int{len(layout.Get().points) - 1, active()} }, func(value, _ [2]int) {
								grip.Range(0, float64(value[0]), float64(value[1]))
							})
						} else if !p.HandleOnly {
							grip.PassThrough(true).AccessHidden(true)
						}
					}
					if !p.HideHeader {
						header = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true)).Children(func() {
							if p.Header != nil {
								p.Header()
							} else {
								styledModalHeader(p.Title, p.Description, look.heading, 0).Style(mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground }))
							}
						})
					}
					if content != nil {
						scroll := ui.NewScrollState()
						var viewport ui.Element
						if p.NoScroll {
							viewport = ui.Column()
						} else {
							viewport = ui.ScrollView().TrackScroll(scroll).Label("Drawer content")
							if vertical && (!p.HandleOnly || p.HandleOnlySource != nil) && (!p.DisableSwipe || p.DisableSwipeSource != nil) {
								bindDrawerBodySwipe(viewport, scroll, &controller, func() bool { return !handleOnly() })
							}
						}
						viewport.Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill)).
							Children(func() {
								body = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true),
									mygostyle.Gap(12), mygostyle.LineHeight(look.bodyLine)).Children(content)
							})
					}
					if p.Footer != nil {
						footer = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Gap(8)).Children(p.Footer)
					}
					if !p.HideClose {
						closeButton = styledModalClose("Close drawer", modal.sheetClose.fit(l.full), layer.close)
					}
				})
				visibility := ui.AnimateTo(func() float32 {
					for child := layer.child.Get(); child != nil; child = child.child.Get() {
						if child.coversParent && !child.dragging.Get() {
							return 0
						}
					}
					return 1
				}, ui.Animation{Duration: 300 * time.Millisecond, Ease: motion.EaseOut})
				for _, part := range []ui.Element{grip, header, body, footer, closeButton} {
					if part.Valid() {
						part.Style(mygostyle.Opacity(visibility.Get))
					}
				}
				if fit {
					sizes := []ui.Reader[ui.Size]{}
					parts := []ui.Element{header, body, footer}
					if side == Bottom {
						parts = append(parts, grip)
					}
					for _, el := range parts {
						if el.Valid() {
							sizes = append(sizes, el.Size())
						}
					}
					ui.Watch(func() float32 {
						border := float32(1)
						if look.inset > 0 {
							border = 2
						}
						size := 2*pad + border + float32(max(0, len(sizes)-1))*gap
						for _, reader := range sizes {
							if reader.Get().Width == 0 && reader.Get().Height == 0 {
								return 0
							}
							size += reader.Get().Height
						}
						if !p.HideClose {
							size = max(size, 2*pad+modal.sheetClose.size)
						}
						return max(1, size)
					}, func(value, _ float32) { measured.Set(value) })
				}
				ui.Watch(interactive, func(shown, _ bool) {
					if shown && p.InitialFocus != nil && p.InitialFocus.Valid() {
						p.InitialFocus.AutoFocus()
					}
				})
			})
		})
	})
}
