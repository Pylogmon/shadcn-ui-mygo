package overlay

import (
	"fmt"
	"math"
	"strings"
	"time"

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
	// FitContent sizes a top or bottom drawer from its content when neither
	// an explicit height nor snap points are supplied.
	FitContent  bool
	Side        Placement
	LogicalSide bool
	SnapPoints  []DrawerSnapPoint
	// SnapToSequentialPoints chooses stops by drag distance. A fast short
	// swipe can advance to the adjacent stop without projecting past it.
	SnapToSequentialPoints bool
	// ActiveSnap indexes SnapPoints (or the single default point), starting at 0.
	// Controlled changes animate without reporting OnSnapChange.
	ActiveSnap *int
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
	HideClose, HideHeader, NonModal           bool
	// TrapFocus keeps keyboard focus in the drawer while allowing pointer
	// input outside it. It takes precedence over NonModal.
	TrapFocus                                                        bool
	PreventOutsideDismiss, PreventEscapeDismiss, PreventSwipeDismiss bool
	InitialFocus, ReturnFocus                                        *ui.Handle
	ContentPadding, ContentGap                                       *float32
	// Header replaces the visible heading. Title and Description still label
	// the native drawer. NoScroll lets the body provide its own scrolling.
	Header   func()
	NoScroll bool
	Footer   func()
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

type drawerState struct {
	offset, shown                           ui.Point
	index                                   int
	snapInitialized                         bool
	initialized, wasOpen, entering, present bool
	fitHeight                               float32
	fitting, fitOpening                     bool
	backdropShade                           float32
	followingSwipe                          bool
	swipeExitFrom                           float32
	swipeExitDuration                       time.Duration
	openingSwipe                            *drawerOpeningSwipe
	previewing                              bool
	configuration                           string
	bodySwipe                               drawerBodySwipe
	nested                                  int
	frontmost                               drawerFront
	resizingStack                           bool
	nestedSwipeProgress                     float32
	nestedSwiping, coveredByModal           bool
	held, handleDriver                      bool
	cancelGesture, cancelHandle             bool
	cancelStarted                           bool
	suspendedFrames                         int
}
type drawerStack struct{ rendering []*drawerState }
type drawerPresenceKey uint64
type drawerCloseKey struct{}
type drawerFront struct {
	side   Placement
	height float32
}

func (s *drawerState) Close() error {
	if s.openingSwipe != nil {
		s.openingSwipe.occupied = false
		s.openingSwipe.release()
		s.openingSwipe = nil
	}
	return nil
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
func drawerBounds(size float32, side Placement) ui.Rect {
	switch side {
	case Top:
		return ui.Rect{Y: -size, H: size}
	case Left:
		return ui.Rect{X: -size, W: size}
	case Right:
		return ui.Rect{W: size}
	default:
		return ui.Rect{H: size}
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

func (p DrawerProps) acceptSnap(s *drawerState, next int, reason DrawerSnapChangeReason) bool {
	if next == s.index || p.OnBeforeSnapChange != nil && !p.OnBeforeSnapChange(next, reason) {
		return false
	}
	s.index = next
	if p.ActiveSnap != nil {
		*p.ActiveSnap = next
	}
	return true
}

// DrawerClose gives a button in the current Drawer's content, header or footer
// the same dismissal behavior as its built-in close button.
func DrawerClose(c *ui.Context, button ui.Element) ui.Element {
	dismiss := *ui.Local(c.Root(), drawerCloseKey{}, func() func() { return nil })
	if dismiss != nil && button.Clicked() {
		dismiss()
	}
	return button
}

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

var (
	drawerFitEase      = ui.CubicBezier(.22, 1, .36, 1)
	drawerBackdropEase = ui.CubicBezier(.32, .72, 0, 1)
	drawerContentEase  = ui.CubicBezier(.45, 1.005, 0, 1.005)
	drawerHandleEase   = ui.CubicBezier(.4, 0, .2, 1)
)

// Drawer is an independently controlled edge panel inside the parent window.
// A native draggable sheet supplies capture, velocity projection and cancelled
// gesture rollback. Its backdrop fades as the panel moves. HandleOnly uses the
// same native gesture on the actual handle while moving the whole panel with it.
func Drawer(c *ui.Context, open *bool, p DrawerProps, content func()) ui.Element {
	if open == nil {
		return ui.Element{}
	}
	t := theme.TokensOf(c)
	style, modalStyle := drawerStyleOf(t), modalStyleOf(t)
	indent := *drawerIndentScope(c)
	stack := ui.Local(c.Root(), "shadcn.drawer-stack", func() drawerStack { return drawerStack{} })
	for _, parent := range stack.rendering {
		if parent.previewing {
			return ui.Element{}
		}
	}
	side := logicalSide(p.Side, p.LogicalSide, c.Direction())
	width, height := c.Size()
	vertical := side != Left && side != Right
	extent := height
	if !vertical {
		extent = width
	}
	inset := min(style.inset, max(0, (min(width, height)-1)/2))
	available := max(1, extent-2*inset)
	full, points, valid := drawerPoints(p, extent, available, side)
	marker := ui.Box(c).Absolute().Size(0, 0).AccessHidden(true).IgnoreInput(true)
	s := ui.Local(marker, "shadcn.drawer", func() drawerState { return drawerState{} })
	fit := p.FitContent && (side == Top || side == Bottom) && p.Height <= 0 && p.Size <= 0 && len(p.SnapPoints) == 0
	if fit != s.fitting {
		s.fitting, s.fitHeight, s.fitOpening = fit, 0, false
	}
	var fitLimit float32
	measuring := fit && s.fitHeight == 0
	if fit {
		maximum, good := modalDimension(p.MaxSize, max(float32(1), extent-96))
		valid = valid && good
		fitLimit = min(available, maximum)
		full = fitLimit
		if !measuring {
			full = min(fitLimit, s.fitHeight)
		}
		points[0] = full
	}
	positions := drawerTravel{full: full, inset: inset}
	closed := positions.closed()
	sequential := p.SnapToSequentialPoints && len(p.SnapPoints) > 0
	swipe := drawerSwipeFor(c, open)
	if s.openingSwipe != swipe {
		_ = s.Close()
		s.openingSwipe = swipe
		swipe.users++
	}
	swipe.extent = full
	if measuring {
		swipe.extent = 0
	}
	committedSwipe := *open && swipe.committed
	distance := swipe.distance
	if !*open && !swipe.returnAt.IsZero() {
		elapsed := min(1, max(0, float32(c.Now().Sub(swipe.returnAt))/float32(drawerSwipeOpenReturn)))
		if elapsed == 1 || motion.Reduced(c) || distance <= 0 {
			distance = 0
			swipe.distance, swipe.returnAt = 0, time.Time{}
		} else {
			distance *= 1 - drawerFitEase(elapsed)
			c.AnimationFrame()
		}
	}
	travel := min(full, distance)
	swipe.shown = travel
	preview := !*open && travel > 0
	s.previewing = preview
	if *open {
		swipe.committed, swipe.distance, swipe.shown, swipe.returnAt = false, 0, 0, time.Time{}
	}
	modal := !p.NonModal && !p.TrapFocus
	paintBackdrop := modal && len(stack.rendering) == 0
	var visualSnapPoints []float32
	if valid && len(p.SnapPoints) > 0 {
		visualSnapPoints = points
	}
	hadNested := s.nested > 0
	disableSwipe := p.DisableSwipe || hadNested
	s.nested = 0
	s.frontmost = drawerFront{}
	s.nestedSwipeProgress, s.nestedSwiping = 0, false
	s.coveredByModal = false
	if *open || swipe.occupied {
		for _, parent := range stack.rendering {
			parent.nested++
			parent.coveredByModal = parent.coveredByModal || modal
		}
	}
	index := s.index
	if p.ActiveSnap != nil {
		index = *p.ActiveSnap
	} else if !s.snapInitialized {
		index = p.DefaultSnap
	}
	if valid {
		s.snapInitialized = s.snapInitialized || len(p.SnapPoints) > 0
		index = max(0, min(index, len(points)-1))
		if p.ActiveSnap != nil {
			*p.ActiveSnap = index
		}
	} else {
		index = 0
	}
	var config strings.Builder
	fmt.Fprintf(&config, "%v/%v/%v/%t/%t/%t/%t/%t/", side, full, inset, p.HandleOnly, disableSwipe, valid, fit, sequential)
	for _, point := range points {
		fmt.Fprintf(&config, "%g,", point)
	}
	rest := positions.stop(points[index])
	opening := *open && !s.wasOpen
	measuredOpening := *open && !measuring && s.fitOpening
	if !*open {
		s.fitOpening = false
	} else if measuring && opening && !s.present {
		s.fitOpening = true
	} else if measuredOpening {
		opening, s.fitOpening = true, false
	}
	configurationChanged := s.initialized && s.configuration != config.String()
	if (configurationChanged || p.ActiveSnap != nil && index != s.index) && s.held {
		// Stop registering the native gesture until the old capture is over.
		// One disabled build would let the same press resume its old drag.
		s.cancelGesture, s.cancelHandle = true, s.handleDriver
		s.cancelStarted, s.suspendedFrames = false, 0
	}
	if !s.initialized || s.configuration != config.String() {
		s.initialized = true
		s.configuration = config.String()
		s.offset = drawerPoint(rest, side)
	}
	reopeningSwipe := *open && s.swipeExitDuration > 0
	if reopeningSwipe {
		s.swipeExitDuration = 0
	}
	if (opening || reopeningSwipe || committedSwipe) && !measuring {
		s.followingSwipe = false
		if committedSwipe && !motion.Reduced(c) {
			s.offset = drawerPoint(positions.stop(travel), side)
			s.entering = true
		} else if reopeningSwipe && s.present && !motion.Reduced(c) {
			// The native driver was paused during the swipe exit. Restart it
			// from the painted pose, then send it back to its snap point.
			s.offset = s.shown
			s.entering = true
		} else if (!s.present || measuredOpening) && !motion.Reduced(c) {
			s.offset = drawerPoint(closed, side)
			s.entering = true
		} else {
			// Reverse the current native settle instead of retaining the
			// closed target when the caller reopens during the exit.
			s.offset = drawerPoint(rest, side)
			s.entering = false
		}
	} else if s.entering {
		s.offset = drawerPoint(rest, side)
		s.entering = false
	} else if index != s.index && *open {
		s.offset = drawerPoint(rest, side)
	}
	s.index = index
	s.wasOpen = *open
	closeThreshold := p.DismissThreshold
	if !drawerFinite(closeThreshold) || closeThreshold <= 0 || closeThreshold >= 1 {
		closeThreshold = 1.0 / 3
		if sequential {
			closeThreshold = .5
		}
	}
	padding := modalSpace(p.ContentPadding, 16)
	gap := modalSpace(p.ContentGap, 16)
	heading := style.heading
	if width >= 768 {
		heading.gap = style.wideGap
	}
	bodyStyle := heading
	bodyStyle.line = style.bodyLine
	// The optional native close control retains its 24-DIP footprint.
	closeStyle := modalCloseStyle{inset: 16, size: 24, icon: modalStyle.sheetClose.icon, fill: modalStyle.sheetClose.fill}
	exitingSwipe := !*open && s.swipeExitDuration > 0
	presenceDuration := 450 * time.Millisecond
	if exitingSwipe {
		presenceDuration = s.swipeExitDuration
	}
	var shownOffset ui.Point
	var openedAtRest bool
	var previewProgress, entranceProgress float32
	if preview {
		previewProgress = travel / full
	}
	if committedSwipe {
		entranceProgress = travel / full
	}
	dismissed := false
	beforeDismiss := func(reason ModalDismissReason) bool {
		if p.OnBeforeDismiss != nil && !p.OnBeforeDismiss(reason) {
			return false
		}
		dismissed = true
		return true
	}
	onOpenChange := func(next bool) {
		if p.OnOpenChange != nil {
			p.OnOpenChange(next)
		}
		if next || !dismissed || !valid || len(p.SnapPoints) == 0 || p.KeepSnapOnDismiss {
			return
		}
		reset := max(0, min(p.DefaultSnap, len(points)-1))
		if p.acceptSnap(s, reset, DrawerSnapReset) {
			// The exit still uses the painted offset. Reopening, even from
			// the close callback, can then move toward the new default.
			s.wasOpen = false
			if p.OnSnapChange != nil {
				p.OnSnapChange(reset)
			}
			c.Invalidate()
		}
	}
	result := present(c.Key(drawerPresenceKey(marker.ID())), open, modalOptions{
		preventOutside: p.PreventOutsideDismiss, preventEscape: p.PreventEscapeDismiss,
		nonModal: p.NonModal, trapFocus: p.TrapFocus, duration: presenceDuration,
		initialFocus: p.InitialFocus, returnFocus: p.ReturnFocus, onOpenChange: onOpenChange, onBeforeDismiss: beforeDismiss,
		onComplete: p.OnOpenChangeComplete, openSettled: func() bool { return openedAtRest },
		allowDismiss: func() bool { return s.nested == 0 },
		preview:      previewProgress, entranceProgress: entranceProgress,
	}, func(back, panel ui.Element, progress float32) {
		modalStyle.surface(c, panel, t, bodyStyle).Column().Gap(gap).Padding(padding).
			Label(p.Title).Description(p.Description).Absolute().Opacity(progress).Invalid(!valid).Border(1, t.Border)
		if fit {
			panel.MaxHeight(fitLimit)
			if p.HideHeader && content == nil && p.Footer == nil && !p.HideClose {
				panel.MinHeight(min(fitLimit, 2*padding+33))
			}
			if measuring && s.fitOpening && !motion.Reduced(c) {
				// A fitted pane's height is only available after layout.
				panel.TranslatePercent(0, drawerPoint(100, side).Y)
				offset := drawerPoint(inset, side)
				panel.Translate(offset.X, offset.Y)
			}
		} else if vertical {
			panel.Height(full)
		}
		radii := style.frame(panel, t, side, inset, full)
		if !*open {
			s.offset = drawerPoint(closed, side)
		}
		if reopeningSwipe {
			panel.Jump("drawer-offset", drawerAxis(s.offset, side))
		}
		bounds := drawerBounds(closed, side)
		axis := ui.Vertical
		if side == Left || side == Right {
			axis = ui.Horizontal
		}
		animation := ui.Animation{Duration: 450 * time.Millisecond, Ease: motion.EaseOut}
		panelButton, panelHeld := panel.PressedButton()
		var handleButton int
		handleHeld := false
		if s.cancelGesture {
			if !s.cancelStarted {
				panel.Jump("drawer-offset", drawerAxis(s.shown, side))
				s.cancelStarted = true
			}
			s.suspendedFrames++
		}
		var draggable ui.Element
		releaseSwipe := func(position, released, velocity float32, canceled bool) ui.Point {
			if !*open {
				return drawerPoint(closed, side)
			}
			stop := positions.stop(points[s.index])
			if math.Abs(float64(released-stop)) > .1 {
				s.followingSwipe = true
			}
			if canceled || !c.WindowActive() {
				return drawerPoint(stop, side)
			}
			closeAt := closed - points[0]*(1-closeThreshold)
			passedClose := position >= closeAt
			if sequential {
				var fastClose bool
				// MyGo writes the unprojected drag offset before invoking Snap.
				position, fastClose = positions.sequentialRelease(points, s.index, released, velocity)
				passedClose = fastClose || position > closeAt
			}
			if !p.PreventSwipeDismiss && passedClose {
				if !requestModalDismiss(open, beforeDismiss, ModalDismissSwipe) {
					return drawerPoint(stop, side)
				}
				if paintBackdrop {
					// Continue the exit from the visible shade at release.
					shade := positions.backdropShade(visualSnapPoints, released)
					s.backdropShade = panel.Jump("drawer-backdrop", shade)
				}
				s.followingSwipe = true
				s.swipeExitFrom = max(0, min(closed, released))
				s.swipeExitDuration = drawerSwipeExitTiming(closed-s.swipeExitFrom, velocity)
				panel.Jump("drawer-swipe-exit", 0)
				c.Invalidate()
				// Hold the release pose. The next build starts both the timed
				// translation and the shared modal exit from this frame.
				return drawerPoint(s.swipeExitFrom, side)
			}
			best := 0
			distance := float32(math.Inf(1))
			for i, point := range points {
				if d := float32(math.Abs(float64(position - positions.stop(point)))); d < distance || sequential && d == distance {
					best, distance = i, d
				}
			}
			if p.acceptSnap(s, best, DrawerSnapSwipe) {
				if p.OnSnapChange != nil {
					p.OnSnapChange(best)
				}
				c.Invalidate()
			}
			return drawerPoint(positions.stop(points[s.index]), side)
		}
		snap := func(projected ui.Point) ui.Point {
			vx, vy, released := draggable.DragEnded()
			return releaseSwipe(drawerAxis(projected, side), drawerAxis(s.offset, side),
				drawerAxis(ui.Point{X: vx, Y: vy}, side), !released)
		}
		canDrag := valid && !disableSwipe && !s.cancelGesture && !measuring && !exitingSwipe && !preview
		dragEnabled := canDrag && *open
		if preview {
			shownOffset = drawerPoint(positions.stop(travel), side)
			panel.Translate(shownOffset.X, shownOffset.Y)
		} else if exitingSwipe {
			fraction := panel.AnimateWith("drawer-swipe-exit", 1, presenceDuration, drawerFitEase)
			shownOffset = drawerPoint(s.swipeExitFrom+(closed-s.swipeExitFrom)*fraction, side)
			panel.Translate(shownOffset.X, shownOffset.Y)
		} else if !p.HandleOnly && canDrag {
			draggable = panel
			panel.Draggable(&s.offset, ui.DraggableOptions{Axis: axis, Bounds: &bounds, Animation: animation, Snap: snap})
			shownOffset = panel.DragOffset()
		} else if !p.HandleOnly && !measuring {
			shownOffset = drawerPoint(panel.AnimateWith("drawer-offset", drawerAxis(s.offset, side), 450*time.Millisecond, motion.EaseOut), side)
			panel.Translate(shownOffset.X, shownOffset.Y)
		}
		var grip, contents, closeButton, body ui.Element
		var bodyScroll *ui.ScrollState
		panel.Children(func() {
			stack.rendering = append(stack.rendering, s)
			defer func() { stack.rendering = stack.rendering[:len(stack.rendering)-1] }()
			close := ui.Local(c.Root(), drawerCloseKey{}, func() func() { return nil })
			previous := *close
			*close = func() { requestModalDismiss(open, beforeDismiss, ModalDismissCloseButton) }
			defer func() { *close = previous }()
			if p.ShowSwipeHandle || p.HandleOnly {
				keyboardHandle := p.HandleOnly || valid && len(points) > 1
				handle, glyph := style.grip(c, t, side)
				if keyboardHandle {
					handle.Label("Resize drawer").Focusable().Role(ui.RoleSlider).Orientation(axis).
						Range(0, float64(len(points)-1), float64(s.index)).Step(1).Value(fmt.Sprintf("Snap %d of %d", s.index+1, len(points)))
				}
				if !p.HandleOnly {
					handle.PassThrough().AccessHidden(!keyboardHandle)
				}
				if p.HandleOnly || s.cancelGesture && s.cancelHandle {
					handleButton, handleHeld = handle.PressedButton()
				}
				if !dragEnabled {
					handle.Disabled(true)
				}
				handle.Children(func() { grip = glyph() })
				if p.HandleOnly && !measuring && !exitingSwipe && !preview {
					if canDrag {
						draggable = handle
						handle.Draggable(&s.offset, ui.DraggableOptions{Axis: axis, Bounds: &bounds, Animation: animation, Snap: snap})
						shownOffset = handle.DragOffset()
						// Cancel only the handle's own drag transform. The panel
						// receives it below, so the handle follows the pointer once.
						handle.Translate(-shownOffset.X, -shownOffset.Y)
					} else {
						value := drawerAxis(s.offset, side)
						if motion.Reduced(c) {
							value = panel.Jump("drawer-offset", value)
						} else {
							value = panel.AnimateWith("drawer-offset", value, 450*time.Millisecond, motion.EaseOut)
						}
						shownOffset = drawerPoint(value, side)
					}
					panel.Translate(shownOffset.X, shownOffset.Y)
				}
				if dragEnabled && keyboardHandle {
					next := s.index
					switch {
					case handle.Shortcut(0, ui.KeyUp), handle.Shortcut(0, ui.KeyRight):
						next++
					case handle.Shortcut(0, ui.KeyDown), handle.Shortcut(0, ui.KeyLeft):
						next--
					case handle.Shortcut(0, ui.KeyHome):
						next = 0
					case handle.Shortcut(0, ui.KeyEnd):
						next = len(points) - 1
					}
					next = max(0, min(next, len(points)-1))
					if p.acceptSnap(s, next, DrawerSnapKeyboard) {
						s.offset = drawerPoint(positions.stop(points[next]), side)
						if p.OnSnapChange != nil {
							p.OnSnapChange(next)
						}
						c.Invalidate()
					}
				}
			}
			if !p.HideHeader || content != nil || p.Footer != nil {
				contents = ui.Column(c).Grow(1).MinHeight(0).FillWidth().Gap(gap).Children(func() {
					if !p.HideHeader {
						if p.Header != nil {
							p.Header()
						} else {
							reserve := float32(0)
							if !p.HideClose {
								reserve = max(0, closeStyle.inset+closeStyle.size+4-padding)
							}
							header := styledModalHeader(c, p.Title, p.Description, heading, 0).TextColor(t.Foreground)
							if vertical && width < 768 {
								header.TextAlign(ui.Center).Padding(0, reserve, 0, reserve)
							} else {
								header.PaddingEnd(reserve)
							}
						}
					}
					if content != nil {
						if p.NoScroll {
							ui.Column(c).Grow(1).MinHeight(0).FillWidth().Gap(12).Clip().Children(content)
						} else {
							body = ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Label("Drawer content")
							if vertical {
								bodyScroll = ui.Local(body, drawerBodyScrollKey{}, func() ui.ScrollState { return ui.ScrollState{} })
								body.TrackScroll(bodyScroll)
							}
							if fit {
								body.MaxHeight(fitLimit)
							}
							body.Children(func() {
								ui.Column(c).FillWidth().Shrink(0).Gap(12).Children(content)
							})
						}
					}
					if p.Footer != nil {
						ui.Column(c).FillWidth().Shrink(0).Gap(8).Children(p.Footer)
					}
				})
			}
			if !p.HideClose {
				closeButton = styledModalClose(c, open, "Close drawer", closeStyle, beforeDismiss)
			}
		})
		touchSwipe := &s.bodySwipe
		bodyEnabled := dragEnabled && bodyScroll != nil && !p.HandleOnly && s.nested == 0 && c.WindowActive()
		ended, canceled := touchSwipe.update(c, body, bodyScroll, bodyEnabled)
		bodyDragging := touchSwipe.gesture.claimed && !ended
		if ended {
			g := touchSwipe.gesture
			touchSwipe.gesture = drawerBodyGesture{}
			if !canceled {
				touchSwipe.ignoreFlingTo = c.Now().Add(time.Second)
			}
			velocity := g.releaseVelocity(c.Now())
			panel.Jump("drawer-body-offset", g.offset)
			s.offset = releaseSwipe(ui.Project(g.offset, velocity), g.offset, velocity, canceled)
			touchSwipe.settling = true
		}
		if preview || exitingSwipe || p.HandleOnly || !vertical {
			touchSwipe.settling = false
		}
		if bodyDragging || touchSwipe.settling {
			// Keep the native panel driver mounted for mouse gestures.
			// Apply only the difference from its current pose.
			target := drawerAxis(s.offset, side)
			value := float32(0)
			if bodyDragging {
				value = panel.Jump("drawer-body-offset", touchSwipe.gesture.offset)
			} else {
				value = panel.AnimateWith("drawer-body-offset", target, 450*time.Millisecond, motion.EaseOut)
				touchSwipe.settling = math.Abs(float64(value-target)) > .1 ||
					math.Abs(float64(drawerAxis(shownOffset, side)-target)) > .1
			}
			desired := drawerPoint(value, side)
			panel.Translate(desired.X-shownOffset.X, desired.Y-shownOffset.Y)
			shownOffset = desired
		}
		if bodyEnabled && (touchSwipe.gesture.active || c.Now().Before(touchSwipe.ignoreFlingTo)) {
			start := drawerAxis(shownOffset, side)
			body.HandleInput(func(ev ui.InputEvent) bool {
				return touchSwipe.pan(ev, bodyScroll, side, start, closed)
			})
		}
		if style.shadow {
			if s.nested > 0 && side == Bottom {
				panel.Shadow(0, -20, 25, -5, ui.RGBA(0, 0, 0, .1)).Shadow(0, -8, 10, -6, ui.RGBA(0, 0, 0, .1))
			} else {
				modalStyle.shadowPanel(panel, false)
			}
		}
		// The nested modal still owns input while the rear content is revealed.
		// A pass-through drawer leaves the background actions visible.
		visibility := float32(1)
		if s.coveredByModal && s.nestedSwipeProgress <= 0 {
			visibility = 0
		}
		if contents.Valid() || closeButton.Valid() {
			if alpha := panel.AnimateWith("drawer-content-opacity", visibility, 300*time.Millisecond, drawerContentEase); alpha < 1 {
				if contents.Valid() {
					contents.Opacity(alpha)
				}
				if closeButton.Valid() {
					closeButton.Opacity(alpha)
				}
			}
		}
		if grip.Valid() {
			if alpha := panel.AnimateWith("drawer-grip-opacity", visibility, 200*time.Millisecond, drawerHandleEase); alpha < 1 {
				grip.Opacity(alpha)
			}
		}
		stop := positions.stop(points[s.index])
		shown := drawerAxis(shownOffset, side)
		swiping := bodyDragging || dragEnabled && draggable.Dragging()
		s.followingSwipe = s.followingSwipe || swiping
		atRest := *open && !swiping && math.Abs(float64(shown-stop)) <= .1
		openedAtRest = !measuring && atRest
		if atRest {
			shown = stop
		}
		if indent != nil {
			switch {
			case preview:
				indent.track(progress)
			case s.followingSwipe:
				indent.track(min(progress, max(0, (closed-shown)/points[s.index])))
			case *open:
				indent.active = true
			}
		}
		if s.followingSwipe && s.nested == 0 && len(stack.rendering) > 0 {
			// The foremost drawer releases one level. Every ancestor is still
			// rendering, so they can use its actual position in this frame.
			progress := positions.swipeProgress(visualSnapPoints, shown)
			for _, parent := range stack.rendering {
				parent.nestedSwiping = true
				parent.nestedSwipeProgress = max(parent.nestedSwipeProgress, progress)
			}
			if atRest && progress > 0 {
				c.Invalidate() // A settled compact snap gives the stack back its full depth.
			}
		}
		if paintBackdrop {
			if preview {
				s.backdropShade = 1
			} else if *open {
				shade := positions.backdropShade(visualSnapPoints, stop)
				if s.followingSwipe {
					s.backdropShade = panel.Jump("drawer-backdrop", positions.backdropShade(visualSnapPoints, shown))
				} else if motion.Reduced(c) || opening && !s.present {
					s.backdropShade = panel.Jump("drawer-backdrop", shade)
				} else {
					s.backdropShade = panel.AnimateWith("drawer-backdrop", shade, 450*time.Millisecond, drawerBackdropEase)
				}
			}
			modalStyle.backdrop(c, back, progress*s.backdropShade)
		} else {
			back.Background(ui.Transparent)
		}
		if atRest {
			s.followingSwipe = false
		}
		if *open && len(stack.rendering) > 0 {
			front := s.frontmost
			if front.height == 0 && !measuring {
				front = drawerFront{side: side, height: height}
				if vertical {
					front.height = full
				}
			}
			if front.height > 0 {
				stack.rendering[len(stack.rendering)-1].frontmost = front
			}
		}
		if vertical {
			// Align drawers sharing an edge. Drawers on another edge keep their
			// own size and leave unrelated background targets reachable.
			stacked := s.frontmost.height > 0 && s.frontmost.side == side && !measuring
			duration := time.Duration(-1)
			if stacked {
				limit := fitLimit
				if !fit {
					maximum, _ := modalDimension(p.MaxSize, max(float32(1), extent-16))
					limit = min(available, maximum)
				}
				panel.Height(min(limit, s.frontmost.height)).Clip()
			} else if fit {
				measureDrawerHeight(c, panel, s, !s.resizingStack)
			}
			s.resizingStack = stacked || s.resizingStack && !configurationChanged && math.Abs(float64(panel.LayoutBounds().H-full)) > .1
			if fit || s.resizingStack {
				duration = 450 * time.Millisecond
			}
			if fit && !stacked && s.fitHeight > 0 {
				holding := bodyDragging || dragEnabled && (p.HandleOnly && handleHeld && handleButton == 0 || !p.HandleOnly && panelHeld && panelButton == 0)
				if !*open && !preview || holding {
					// Use the painted height for both this capture and the exit distance.
					panel.Height(min(fitLimit, s.fitHeight))
					duration = -1
				}
			}
			// Interpolate the position with the height so the anchored edge
			// stays fixed. Keep the layout record for the first stack change.
			if !motion.Reduced(c) {
				panel.Transition(ui.ElementTransition{Position: true, Height: true, Duration: duration, Ease: drawerFitEase})
			}
		}
		if s.cancelGesture {
			s.held = panelHeld
			if s.cancelHandle {
				s.held = handleHeld
			}
			if !s.held && s.suspendedFrames >= 2 && math.Abs(float64(shownOffset.X-s.offset.X))+math.Abs(float64(shownOffset.Y-s.offset.Y)) < .1 {
				s.cancelGesture, s.cancelStarted = false, false
				c.Invalidate()
			} else if s.suspendedFrames < 2 {
				c.Invalidate()
			}
		} else {
			s.held, s.handleDriver = panelHeld || bodyDragging, p.HandleOnly
			if p.HandleOnly {
				s.held = handleHeld
			}
		}
		s.shown = shownOffset
		depth := float32(s.nested)
		dim := float32(0)
		if s.nested > 0 {
			dim = .05
		}
		if shade := panel.AnimateWith("drawer-stack-shade", dim, 450*time.Millisecond, drawerFitEase); shade > 0 {
			panel.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
				painter.FillRadii(bounds, radii, ui.RGBA(0, 0, 0, shade))
			})
		}
		if s.nestedSwiping {
			depth = panel.Jump("drawer-stack", max(0, depth-s.nestedSwipeProgress))
		} else if motion.Reduced(c) {
			depth = panel.Jump("drawer-stack", depth)
		} else {
			depth = panel.AnimateWith("drawer-stack", depth, 450*time.Millisecond, motion.EaseOut)
		}
		if depth > 0 {
			scale := max(float32(.8), 1-depth*.05)
			x, y := float32(.5), float32(.5)
			switch side {
			case Top:
				y = 0
			case Left:
				x = 0
			case Right:
				x = 1
			default:
				y = 1
			}
			// Compensate for the scaled edge before revealing a strip of
			// each parent behind the frontmost drawer.
			peek := drawerPoint(-16*depth, side)
			shrink := drawerPoint(-100*(1-scale), side)
			panel.TransformOrigin(x, y).Scale(scale, scale).Translate(peek.X, peek.Y).TranslatePercent(shrink.X, shrink.Y)
		}
		if s.entering {
			c.Invalidate()
		}
	})
	nowPresent := result.Valid()
	if occupied := nowPresent && !preview; occupied != swipe.occupied {
		swipe.occupied = occupied
		c.Invalidate()
	}
	if !nowPresent {
		s.fitHeight, s.fitOpening = 0, false
		s.swipeExitDuration = 0
	}
	if s.present != nowPresent {
		s.present = nowPresent
		c.Invalidate()
	}
	if hadNested != (s.nested > 0) {
		c.Invalidate() // Child overlays are discovered while building the panel contents.
	}
	if committedSwipe && *open && p.OnOpenChange != nil {
		p.OnOpenChange(true)
	}
	return result
}

func measureDrawerHeight(c *ui.Context, panel ui.Element, state *drawerState, seedFromLayout bool) {
	services := c.Services()
	measure := func(height float32) {
		if height > 0 && math.Abs(float64(state.fitHeight-height)) > .1 {
			state.fitHeight = height
			services.Invalidate()
		}
	}
	if state.fitHeight == 0 {
		if seedFromLayout {
			measure(panel.LayoutBounds().H)
		}
		c.Invalidate() // The first animated frame can be entirely offscreen.
	}
	panel.Draw(func(_ *ui.Painter, bounds ui.Rect) { measure(bounds.H) })
}
