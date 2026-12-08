// Package desktop bridges shadcn components to independent native windows.
// Each Host belongs to one explicit parent window; it has no global current
// window or shared UI Context. Use it on the UI thread. Background work must
// enter through the parent's Window.Update before changing application state.
package desktop

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"
	"weak"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Surface is one native flyout. Close may deliver its closed callback later.
// Methods run on the same UI thread as the owning Host.
type Surface interface {
	SetAnchor(ui.Rect)
	Invalidate()
	Close()
}

// SizeSurface optionally resizes a live Flyout without discarding its child
// tree. Only the requested width/height use this capability; other immutable
// native options still require a replacement. Dimensions are window DIPs.
type SizeSurface interface{ SetSize(width, height int) }

// FocusSurface reports actual keyboard ownership, independently of a native
// Flyout's inherited active appearance. Backends may expose it for focus-aware
// compositions; a missing capability is reported as unknown by FocusState.
type FocusSurface interface{ IsFocused() bool }

// MaterialSurface updates a live native window material without remounting its content.
type MaterialSurface interface{ SetVibrancy(mygo.Vibrancy) }

// DismissInterceptor is an optional surface capability. The callback returns
// true when Host rejected the dismissal or retained the surface for its exit
// animation. The native MyGo adapter implements it for plain Flyouts.
type DismissInterceptor interface{ SetDismissHandler(func() bool) }

// Backend is injectable so lifecycle and independent-context behavior can be
// tested without a desktop session. Open must install onClosed before showing
// the surface. OnOpenChangeComplete requires onClosed after programmatic Close.
// Open supplies a NEW Context to view, never the parent's context.
type Backend interface {
	Open(Spec, func(), func()) (Surface, error)
	InvalidateParent()
}

// Spec is the normalized native configuration. Parent ownership lives in the
// backend, so a test backend need not fabricate native Window pointers.
type Spec struct {
	Anchor                                   ui.Rect
	Placement                                mygo.Placement
	Width, Height, Gap                       int
	FitContent                               bool
	MinWidth, MinHeight, MaxWidth, MaxHeight int
	Focusable, SystemPopover                 bool
	IgnoreMouseEvents, ShowInactive          bool
	CornerRadius                             int
	Vibrancy                                 mygo.Vibrancy
	// DisableShadow keeps Windows from outlining the rectangular native window
	// around styled content, including transparent gutters and fading pixels.
	DisableShadow bool
}

type PopoverProps struct {
	// Tooltip owns its inverse bubble and transparent arrow gutter.
	tooltipSurface, tooltipInstant bool
	tooltipCursor                  tooltipCursorAnchor
	tooltipPosition                func() tooltipCursorAnchor
	tooltipInstantOnOpen           func() bool
	appearance                     popupstyle.Kind
	fittedStyleWidth               bool
	// Grouped tooltips release their active trigger when its view unmounts.
	onAnchorRemoved   func()
	onDismissAccepted func()
	// Native dismissal may deliver the press to another parent control.
	keepFocusOnNativeDismiss bool
	// A composed control can offset its own native anchor in content DIPs.
	anchorOffset         ui.Point
	showInactive         func() bool
	anchorTarget         func() ui.Element
	resolvePosition      func(PopoverProps, ui.Rect, float32) (PopoverProps, ui.Rect)
	gapSpecified         bool
	systemPopoverByStyle bool
	// Private profiles keep menu source motion separate from Popover's preset.
	menuMotion                      menuMotionKind
	menuDirection                   func() ui.Direction
	menuPlacementSource             func() mygo.Placement
	menuIdentity                    string
	menuContext, menuKeyboardAnchor bool
	menuPointAnchor                 bool
	Label                           string
	labelSource                     func() string
	Placement                       mygo.Placement
	// Side and Align override the corresponding parts of the physical Placement.
	// The default placement is below the trigger, aligned to its physical left.
	Side       PopupSide
	SideSource func() PopupSide
	Align      PopupAlign
	// AlignOffset shifts the popup along its alignment axis in parent content
	// DIPs. Positive values shift toward the opposite edge from start/end
	// alignment, or toward logical end when centered.
	AlignOffset       float32
	AlignOffsetSource func() float32
	// SideOffset overrides Gap when set. Zero joins the edges. Negative
	// values overlap the anchor on backends that honor the Flyout gap.
	SideOffset         *int
	Width, Height, Gap int
	// AnchorBounds supplies a live anchor rectangle in parent content DIPs
	// for composites whose visible anchor can move independently of their root.
	AnchorBounds func() ui.Rect
	// Size follows the requested width and height while the surface is open.
	// Backends with SizeSurface can apply changes to a live window.
	Size                                     func() (width, height int)
	FitContent                               bool
	MinWidth, MinHeight, MaxWidth, MaxHeight int
	NonFocusable                             bool
	NonFocusableSource                       func() bool
	// InitialFocus identifies a control in the child window. It is focused
	// once when the control is built during the first visible child frame.
	InitialFocus *ui.Element
	// ReturnFocus identifies a control in the parent window to focus after
	// dismissal. Nil returns focus to the anchor. NoFocusRestore takes precedence.
	ReturnFocus *ui.Element
	// NoFocusRestore leaves the parent's existing keyboard focus unchanged on
	// dismissal. Hover-opened inactive windows use it to avoid turning a
	// pointer-only preview into anchor focus (and immediately reopening it).
	NoFocusRestore       bool
	NoFocusRestoreSource func() bool
	// IgnoreMouseEvents makes tooltips transparent to pointer input. ShowInactive
	// leaves initial keyboard focus in the parent while permitting later focus.
	IgnoreMouseEvents, ShowInactive bool
	// Plain opts out of macOS's material, arrow and system popover animation.
	// A plain flyout still has its own native window. Windows styled flyouts
	// omit the system shadow and outline so only their content animates. On
	// Windows/Linux the system-popover option has no effect.
	Plain bool
	// SystemStyle keeps the independent child's platform theme instead of
	// inheriting shadcn tokens from the parent. NativePopover sets this; use
	// ui.* controls inside its callback to retain platform control styling.
	SystemStyle bool
	// SystemStyleSource follows a choice between the platform and shadcn
	// presentations while retaining the logical open state and anchor.
	SystemStyleSource func() bool
	// ContentPadding follows the current style for a styled Popover and
	// defaults to 16 DIPs otherwise. Zero gives content control of its spacing.
	ContentPadding       *float32
	ContentPaddingSource func() float32
	// ContentRole replaces the default dialog role; use RoleGroup for a
	// container whose content exposes its own menu/list semantics.
	ContentRole ui.AccessRole
	// ContentRoleSet selects an explicit RoleGroup, whose MyGo value is zero.
	ContentRoleSet bool
	// ManualTrigger leaves open entirely caller-controlled rather than toggling
	// it for a click on the anchor. Useful for hover cards and tooltips.
	ManualTrigger bool
	// Revision invalidates the child when external content changes. Its own
	// native controls redraw themselves, and theme/anchor changes are detected.
	Revision       uint64
	RevisionSource func() uint64
	// OnBeforeDismiss may reject a native close request on plain Flyouts with
	// a DismissInterceptor. It does not guard explicit Close or anchor removal.
	// OnError receives native creation failures when the open signal requests a surface.
	OnError         func(error)
	replaceOwner    bool
	OnBeforeDismiss func() bool
	// OnDismiss runs for native outside/Escape/parent closure, after open has
	// become false. Programmatic Close and disappearing anchors do not call it.
	OnDismiss func()
	// OnOpenChangeComplete reports a committed entrance or native window
	// closure. Styled entrances wait for the animation. System popovers
	// report their first visible content frame since the OS owns their motion.
	OnOpenChangeComplete func(bool)
}

type Host struct {
	backend Backend
	entries map[string]*entry
}

type entry struct {
	open                                     *ui.Signal[bool]
	exit                                     *ui.Signal[bool]
	revision, geometryRevision               *ui.Signal[uint64]
	appearanceRevision, lifetime             *ui.Signal[uint64]
	props                                    PopoverProps
	spec                                     Spec
	content                                  func()
	tokens                                   theme.Tokens
	menu                                     theme.MenuSnapshot
	reduced                                  bool
	anchor                                   ui.Element
	parent                                   weak.Pointer[ui.Context]
	surface                                  Surface
	generation                               uint64
	alignmentShift                           ui.Point
	direction                                ui.Direction
	closing, nativeDismiss, removeAfterClose bool
	presented, initialFocusHandled           bool
	openReported                             bool
	closeCompletion                          *popupCloseCompletion
	cancelExit                               func()
}

// NewHostWithBackend creates an isolated host, primarily for backend adapters
// and deterministic tests. A nil backend returns an error from Popover.
func NewHostWithBackend(backend Backend) *Host {
	return &Host{backend: backend, entries: make(map[string]*entry)}
}

// MyGo elements report content coordinates, while a native Flyout's anchor
// uses the parent window's unzoomed DIPs.
func nativeAnchorDIPs(bounds ui.Rect, zoom float32) ui.Rect {
	return ui.Rect{X: bounds.X * zoom, Y: bounds.Y * zoom, W: bounds.W * zoom, H: bounds.H * zoom}
}

// Popover mounts a controlled native flyout at an anchor. Its content runs
// in the child window. The flyout closes when its owner is removed.
func (h *Host) Popover(key string, anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) error {
	if key == "" || !anchor.Valid() || open == nil {
		return errors.New("desktop: popover needs a key, mounted anchor and open signal")
	}
	c := ui.Current()
	h = resolveHost(h)
	if h == nil || h.backend == nil {
		return errors.New("desktop: popover needs a parent-bound Host")
	}
	previous := h.entries[key]
	if previous != nil && (!p.replaceOwner || !previous.props.replaceOwner) {
		return fmt.Errorf("desktop: popover %q is already mounted", key)
	}
	if p.SystemStyleSource != nil {
		p.SystemStyle = ui.Untrack(p.SystemStyleSource)
	}
	alwaysNonFocusable := p.NonFocusable
	if p.NonFocusableSource != nil {
		p.NonFocusable = p.NonFocusable || ui.Untrack(p.NonFocusableSource)
	}
	if p.systemPopoverByStyle {
		p.Plain = !p.SystemStyle
	}
	tokens := *ui.Untrack(theme.TokensOf)
	menu := ui.Untrack(theme.MenuOf)
	readTokens := theme.TokensSource()
	readMenus := theme.MenuSource()
	reducedMotion := motion.ReducedSource()
	directionSource := func() ui.Direction { return anchorDirection(c, anchor) }
	direction := ui.Untrack(directionSource)
	currentDirection := ui.NewSignal(direction)
	ui.Watch(directionSource, func(next, _ ui.Direction) { currentDirection.Set(next) })
	validate := func() error {
		_, err := normalize(p, anchor.Bounds(), tokens.Radius, direction, c.Zoom())
		return err
	}
	if err := ui.Untrack(validate); err != nil {
		return err
	}
	e := &entry{
		open: open, props: p, content: content, tokens: tokens, menu: menu,
		reduced: ui.Untrack(reducedMotion), anchor: anchor, parent: weak.Make(c), direction: direction,
		exit: ui.NewSignal(false), revision: ui.NewSignal(p.Revision), geometryRevision: ui.NewSignal(uint64(0)),
		appearanceRevision: ui.NewSignal(uint64(0)), lifetime: ui.NewSignal(uint64(0)),
	}
	if h.entries == nil {
		h.entries = make(map[string]*entry)
	}
	h.entries[key] = e
	if !p.ManualTrigger {
		anchor.OnClick(func() { open.Update(func(value bool) bool { return !value }) })
	}
	if p.NonFocusable {
		anchor.HasPopup(ui.PopupNone).Expanded(false)
	} else {
		anchor.HasPopup(ui.PopupDialog).Expanded(open)
	}
	ui.OnCleanup(func() {
		if h.entries[key] != e {
			return
		}
		if p.onAnchorRemoved != nil {
			p.onAnchorRemoved()
		}
		e.closeCompletion = nil
		h.discardEntry(e)
		delete(h.entries, key)
	})
	lastBounds := ui.Rect{}
	var lastZoom float32
	lastDirection := direction
	lastSystemStyle, lastNonFocusable := p.SystemStyle, p.NonFocusable
	var lastGeometry struct {
		anchor, content ui.Rect
		known           bool
	}
	anchorBounds := func() (ui.Element, ui.Rect) {
		target := anchor
		if p.anchorTarget != nil {
			if next := p.anchorTarget(); next.Valid() {
				target = next
			}
		}
		if p.AnchorBounds != nil {
			return target, p.AnchorBounds()
		}
		return target, target.Bounds()
	}
	syncAnchor := func() {
		if h.entries[key] != e || !anchor.Valid() || !open.Peek() {
			return
		}
		target, bounds := anchorBounds()
		e.anchor = target
		zoom := c.Zoom()
		if bounds.W <= 0 || bounds.H <= 0 {
			return
		}
		cursorChanged := false
		if p.tooltipPosition != nil {
			cursor := p.tooltipPosition()
			cursorChanged = cursor != e.props.tooltipCursor
			e.props.tooltipCursor = cursor
		}
		if p.menuDirection != nil {
			e.direction = p.menuDirection()
		}
		if e.surface == nil || bounds != lastBounds || zoom != lastZoom || lastDirection != e.direction || lastSystemStyle != e.props.SystemStyle || lastNonFocusable != e.props.NonFocusable || e.closing || cursorChanged || p.resolvePosition != nil || p.Size != nil || p.AlignOffsetSource != nil || p.SideSource != nil {
			lastBounds, lastZoom, lastDirection = bounds, zoom, e.direction
			lastSystemStyle = e.props.SystemStyle
			lastNonFocusable = e.props.NonFocusable
			if err := h.updatePopover(key, e, bounds, zoom); err != nil && p.OnError != nil {
				p.OnError(err)
			}
		}
		if surface, ok := e.surface.(GeometrySurface); ok {
			anchor, content, known := surface.Geometry()
			next := struct {
				anchor, content ui.Rect
				known           bool
			}{anchor, content, known}
			if next != lastGeometry {
				lastGeometry = next
				e.geometryRevision.Update(func(value uint64) uint64 { return value + 1 })
			}
		}
	}
	ui.Watch(open.Get, func(on, _ bool) {
		if previous != nil {
			old := previous
			previous = nil
			if old.props.onAnchorRemoved != nil {
				old.props.onAnchorRemoved()
			}
			old.closeCompletion = nil
			h.discardEntry(old)
		}
		if h.entries[key] != e {
			return
		}
		if on {
			syncAnchor()
		} else if e.surface != nil || e.closing {
			generation := e.generation
			h.backend.InvalidateParent()
			c.Post(func() {
				if e.generation == generation && !open.Peek() {
					h.beginClose(e, false, false)
				}
			})
		}
	})
	// The anchor can move when a parent scrolls or animates without changing
	// size. Sample its painted position on those frames and update the native
	// window after paint. An open, stationary popup asks for no frames.
	type anchorFrame struct {
		target        ui.Element
		spec          Spec
		zoom          float32
		cursor        tooltipCursorAnchor
		nativeAnchor  ui.Rect
		nativeContent ui.Rect
		geometryKnown bool
	}
	ui.Show(open, func() {
		var previous anchorFrame
		var queued bool
		sample := func(_ *ui.Painter, _ ui.Rect) {
			if h.entries[key] != e || !anchor.Valid() || !open.Peek() {
				return
			}
			target, bounds := anchorBounds()
			zoom := c.Zoom()
			props := p
			if props.resolvePosition != nil {
				props, bounds = props.resolvePosition(props, bounds, zoom)
			}
			if props.Size != nil {
				props.Width, props.Height = props.Size()
			}
			spec, err := normalize(props, bounds, tokens.Radius, e.direction, zoom)
			if err != nil {
				return
			}
			next := anchorFrame{target: target, spec: spec, zoom: zoom}
			if p.tooltipPosition != nil {
				next.cursor = p.tooltipPosition()
			}
			if surface, ok := e.surface.(GeometrySurface); ok {
				next.nativeAnchor, next.nativeContent, next.geometryKnown = surface.Geometry()
			}
			if next == previous {
				return
			}
			previous = next
			if !queued {
				queued = true
				c.Post(func() {
					queued = false
					syncAnchor()
				})
			}
		}
		ui.DynamicOn(func() ui.Element {
			t, _ := anchorBounds()
			return t
		}, func(target ui.Element) {
			if target.Valid() {
				ui.AttachTo(target, ui.Placement{Side: ui.SideBottom}, func(probe ui.Element) {
					probe.Style(s.Width(1), s.Height(1)).IgnoreInput(true).AccessHidden(true).Draw(sample)
				})
			}
		})
	})
	anchorSize := anchor.Size()
	ui.Watch(anchorSize.Get, func(size, _ ui.Size) {
		if size.Width > 0 && size.Height > 0 {
			syncAnchor()
		}
	})
	if p.AnchorBounds != nil {
		ui.Watch(func() ui.Rect {
			if open.Get() {
				return p.AnchorBounds()
			}
			return ui.Rect{}
		}, func(_, _ ui.Rect) { syncAnchor() })
	}
	if p.Size != nil {
		ui.Watch(func() [2]int {
			if !open.Get() {
				return [2]int{}
			}
			width, height := p.Size()
			return [2]int{width, height}
		}, func(_, previous [2]int) {
			if p.menuMotion == menuMotionBar && previous != ([2]int{}) {
				c.Post(syncAnchor)
			} else {
				syncAnchor()
			}
		})
	}
	if p.AlignOffsetSource != nil || p.SideSource != nil {
		type alignmentState struct {
			offset float32
			side   PopupSide
		}
		ui.Watch(func() alignmentState {
			if !open.Get() {
				return alignmentState{}
			}
			state := alignmentState{offset: p.alignmentOffset(), side: p.Side}
			if p.SideSource != nil {
				state.side = p.SideSource()
			}
			return state
		}, func(_, _ alignmentState) { syncAnchor() })
	}
	if p.tooltipPosition != nil {
		ui.Watch(func() tooltipCursorAnchor {
			if open.Get() {
				return p.tooltipPosition()
			}
			return tooltipCursorAnchor{}
		}, func(_, _ tooltipCursorAnchor) { syncAnchor() })
	}
	if p.menuDirection != nil {
		ui.Watch(p.menuDirection, func(_, _ ui.Direction) { syncAnchor() })
	}
	if p.menuPlacementSource != nil {
		ui.Watch(p.menuPlacementSource, func(_, _ mygo.Placement) { syncAnchor() })
	}
	type appearanceState struct {
		tokens    theme.Tokens
		menu      theme.MenuSnapshot
		direction ui.Direction
		reduced   bool
	}
	initial := appearanceState{tokens, menu, direction, e.reduced}
	ui.Watch(func() appearanceState {
		state := appearanceState{tokens, menu, currentDirection.Get(), reducedMotion()}
		if p.menuDirection != nil {
			state.direction = p.menuDirection()
		}
		if readTokens != nil {
			state.tokens = *readTokens()
		}
		if readMenus != nil {
			state.menu = readMenus()
		}
		return state
	}, func(state, _ appearanceState) {
		if state == initial {
			return
		}
		previous := initial
		initial = state
		e.tokens, e.menu, e.reduced, e.direction = state.tokens, state.menu, state.reduced, state.direction
		e.appearanceRevision.Update(func(value uint64) uint64 { return value + 1 })
		if previous.direction != state.direction || p.menuMotion != menuMotionNone {
			syncAnchor()
		}
		h.Refresh(key)
	})
	if p.RevisionSource != nil {
		lastRevision := ui.Untrack(p.RevisionSource)
		ui.Watch(p.RevisionSource, func(revision, _ uint64) {
			if revision != lastRevision {
				lastRevision = revision
				e.revision.Update(func(value uint64) uint64 { return value + 1 })
				h.Refresh(key)
			}
		})
	}
	if p.SystemStyleSource != nil {
		ui.Watch(p.SystemStyleSource, func(native, _ bool) {
			if native == e.props.SystemStyle {
				return
			}
			e.props.SystemStyle = native
			if p.systemPopoverByStyle {
				e.props.Plain = !native
			}
			generation := e.generation
			syncAnchor()
			if e.surface != nil && generation == e.generation {
				e.revision.Update(func(value uint64) uint64 { return value + 1 })
				h.configureDismiss(e, e.surface, generation)
				h.Refresh(key)
			}
		})
	}
	if p.NonFocusableSource != nil {
		ui.Watch(p.NonFocusableSource, func(nonFocusable, _ bool) {
			next := alwaysNonFocusable || nonFocusable
			if e.props.NonFocusable == next {
				return
			}
			e.props.NonFocusable = next
			if next {
				anchor.HasPopup(ui.PopupNone).Expanded(false)
			} else {
				anchor.HasPopup(ui.PopupDialog).Expanded(open)
			}
			syncAnchor()
		})
	}
	if p.ContentPaddingSource != nil {
		ui.Watch(p.ContentPaddingSource, func(value, previous float32) {
			if value != previous {
				h.Refresh(key)
			}
		})
	}
	return nil
}

func (h *Host) updatePopover(key string, e *entry, anchorBounds ui.Rect, zoom float32) error {
	p, tokens, direction := e.props, e.tokens, e.direction
	if p.tooltipInstantOnOpen != nil && e.surface == nil {
		e.props.tooltipInstant = p.tooltipInstantOnOpen()
	}
	if p.showInactive != nil {
		if e.surface == nil {
			p.ShowInactive = p.showInactive()
		} else {
			p.ShowInactive = e.spec.ShowInactive
		}
	}
	if p.resolvePosition != nil {
		p, anchorBounds = p.resolvePosition(p, anchorBounds, zoom)
	}
	if p.Size != nil {
		p.Width, p.Height = p.Size()
	}
	spec, err := normalize(p, anchorBounds, tokens.Radius, direction, zoom)
	if err != nil {
		return err
	}
	alignment := popupAlignmentOffset(spec.Placement, p.alignmentOffset(), direction)
	e.alignmentShift = ui.Point{X: alignment.X * zoom, Y: alignment.Y * zoom}
	c := ui.Current()
	if p.menuMotion != menuMotionNone && !p.SystemStyle && !spec.SystemPopover && e.menu.Translucent() &&
		!c.Preferences().ReduceTransparency && !c.Preferences().HighContrast {
		spec.Vibrancy = mygo.VibrancyMenu
	}
	e.closeCompletion = nil
	e.stopExitTimer()
	e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
	e.exit.Set(false)
	old := e.spec
	if e.surface != nil {
		changes := old
		changes.Anchor = spec.Anchor
		if changes.Width != spec.Width || changes.Height != spec.Height {
			if resize, ok := e.surface.(SizeSurface); ok {
				resize.SetSize(spec.Width, spec.Height)
				changes.Width, changes.Height = spec.Width, spec.Height
			}
		}
		if changes.Vibrancy != spec.Vibrancy {
			if material, ok := e.surface.(MaterialSurface); ok {
				material.SetVibrancy(spec.Vibrancy)
				changes.Vibrancy = spec.Vibrancy
			}
		}
		if changes != spec {
			reported := e.openReported
			h.releaseSurface(e)
			e.openReported = reported
		}
	}
	e.spec = spec
	e.props.menuPointAnchor = p.menuPointAnchor
	e.props.menuKeyboardAnchor = p.menuKeyboardAnchor
	if e.surface != nil {
		if old.Anchor != spec.Anchor {
			e.surface.SetAnchor(spec.Anchor)
		}
		return nil
	}
	e.advanceGeneration()
	generation := e.generation
	surface, err := h.backend.Open(spec, func() { h.view(e, generation) }, func() {
		if e.generation != generation {
			h.observeClosed(e, generation)
			return
		}
		wasOpen := e.surface != nil
		e.advanceGeneration()
		e.surface = nil
		e.presented, e.initialFocusHandled, e.openReported = false, false, false
		remove := e.removeAfterClose
		e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
		if remove {
			h.deleteEntry(e)
		}
		e.open.Set(false)
		e.restoreFocus(true)
		if e.props.OnDismiss != nil {
			e.props.OnDismiss()
		}
		if wasOpen {
			e.reportClose()
		}
	})
	if err != nil {
		e.open.Set(false)
		return fmt.Errorf("desktop: opening %q: %w", key, err)
	}
	if surface == nil {
		e.open.Set(false)
		return errors.New("desktop: backend returned an absent native surface")
	}
	if e.generation != generation || !e.open.Peek() {
		surface.Close()
		return nil
	}
	e.surface = surface
	if observable, ok := surface.(interface{ setGeometryObserver(func()) }); ok {
		observable.setGeometryObserver(func() {
			c.Post(func() {
				if e.generation == generation && e.surface == surface {
					e.geometryRevision.Update(func(value uint64) uint64 { return value + 1 })
				}
			})
		})
	}
	h.configureDismiss(e, surface, generation)
	return nil
}

func (h *Host) configureDismiss(e *entry, surface Surface, generation uint64) {
	if interceptor, ok := surface.(DismissInterceptor); ok {
		if e.spec.SystemPopover || e.props.SystemStyle && e.props.OnBeforeDismiss == nil {
			interceptor.SetDismissHandler(nil)
			return
		}
		interceptor.SetDismissHandler(func() bool {
			if e.generation != generation || e.surface != surface {
				return false
			}
			if !e.closing && e.open != nil && e.open.Peek() && e.props.OnBeforeDismiss != nil {
				if !e.props.OnBeforeDismiss() || e.generation != generation || e.surface != surface {
					return true
				}
			}
			retained := h.beginClose(e, true, false)
			if e.props.onDismissAccepted != nil {
				e.props.onDismissAccepted()
			}
			return retained
		})
	}
}

func (h *Host) view(e *entry, generation uint64) {
	c := ui.Current()
	c.Root().Style(s.Background(s.Transparent))
	ui.Show(func() bool { return e.lifetime.Get() == generation }, func() {
		ui.DynamicOn(e.revision.Get, func(_ uint64) { h.surfaceView(e, generation) })
	})
}

func (h *Host) surfaceView(e *entry, generation uint64) {
	// Native destruction is queued after the current frame. Even an obsolete
	// callback must clear the default theme background during that interval.
	c := ui.Current()
	c.Root().Style(s.Background(s.Transparent))
	if e.generation != generation {
		return
	}
	if !e.props.SystemStyle {
		type childTheme struct {
			tokens theme.Tokens
			menus  theme.MenuSnapshot
		}
		look := ui.NewMemo(func() childTheme {
			e.appearanceRevision.Get()
			tokens := e.tokens
			tokens.ReduceMotion = e.reduced
			return childTheme{tokens, e.menu.ForNativeWindow()}
		})
		readTokens := func() *theme.Tokens {
			tokens := look.Get().tokens
			return &tokens
		}
		readMenus := func() theme.MenuSnapshot {
			return look.Get().menus
		}
		ui.Watch(look.Get, func(_, _ childTheme) {
			c.SetTheme(theme.ThemeWithMenusFrom(readTokens, readMenus))
			c.Root().Style(s.Background(s.Transparent))
		})
		c.SetMenuPresentation(ui.PopoverMenus)
	} else if e.props.SystemStyleSource != nil {
		c.SetTheme(nil)
		c.SetMenuPresentation(ui.SystemMenus)
	}
	// SetTheme also paints the window root. The content below owns the whole
	// surface: a stationary backing would defeat its opacity/scale and cover
	// NSPopover's material while its arrow still showed the system material.
	c.Root().Style(s.Background(s.Transparent))
	var root ui.Element
	if e.props.SystemStyle {
		root = theme.NativeScopeFrom(func() bool {
			e.appearanceRevision.Get()
			return e.tokens.DisableFocusRings
		})
	} else {
		root = ui.Column()
	}
	root.Direction(e.direction)
	ui.Watch(func() ui.Direction { e.appearanceRevision.Get(); return e.direction }, func(direction, _ ui.Direction) { root.Direction(direction) })
	root.Style(s.Dynamic(func() s.Attr {
		e.appearanceRevision.Get()
		t := e.tokens
		padding, font := float32(16), float32(14)
		appearance := popupstyle.Of(&t, e.props.appearance)
		if e.props.appearance != 0 {
			padding, font = appearance.Padding, appearance.Font
		}
		if e.props.ContentPadding != nil {
			padding = *e.props.ContentPadding
		}
		if e.props.ContentPaddingSource != nil {
			if value := e.props.ContentPaddingSource(); value >= 0 && !math.IsInf(float64(value), 0) {
				padding = value
			}
		}
		if e.props.SystemStyle {
			native := c.Theme()
			return s.Of(s.Gap(12), s.Padding(padding), s.Background(native.Surface), s.TextColor(native.Text), s.FontSize(native.FontSize), s.Radius(native.Radius))
		}
		font = theme.ControlFontSizeIn(c, font, 0)
		if e.props.appearance != 0 {
			return appearance.Attributes(&t, padding, font)
		}
		return s.Of(s.Gap(12), s.Padding(padding), s.Background(t.Popover), s.TextColor(t.PopoverForeground), s.FontSize(font), s.Radius(t.Radius))
	}))
	if e.props.appearance != 0 && !e.props.SystemStyle {
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			tokens := e.tokens
			appearance := popupstyle.Of(&tokens, e.props.appearance)
			alpha := appearance.Ring
			if tokens.Dark {
				alpha = appearance.DarkRing
			}
			p.Border(r, tokens.Foreground.Alpha(alpha), 1, tokens.Radius*appearance.Radius)
		})
	}
	if e.spec.DisableShadow && e.props.appearance == 0 && !e.props.tooltipSurface && e.props.menuMotion == menuMotionNone {
		// These surfaces previously relied on the Windows window outline.
		// Paint their boundary on the same node as the animated background.
		root.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Border(r, e.tokens.Border, 1, e.tokens.Radius) }).
			Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: s.RGBA(0, 0, 0, .12)}))
	}
	frame := menuFrame{}
	isMenu := e.props.menuMotion != menuMotionNone && !e.props.SystemStyle && !e.spec.SystemPopover
	if isMenu {
		root.Style(s.Background(s.Transparent), s.Gap(0), s.Padding(0))
		frame.active = true
		frame.direction = func() ui.Direction {
			e.appearanceRevision.Get()
			return e.direction
		}
	}
	animated := !e.props.SystemStyle && !e.spec.SystemPopover
	entered := func() bool { return true }
	if animated {
		hidden := c.WindowHidden()
		duration := popupMotionDuration
		if e.props.tooltipSurface || e.props.appearance == 0 && !isMenu {
			duration = 150 * time.Millisecond
		}
		progress := ui.NewAnimated(0, ui.Animation{Duration: duration, Ease: popupMotionEase})
		firstFrame := ui.NewSignal(false)
		ui.OnFrame(func(ui.Frame) bool { firstFrame.Set(true); return false })
		ui.Watch(func() [4]bool {
			e.appearanceRevision.Get()
			return [4]bool{e.exit.Get(), hidden.Get(), e.reduced || isMenu && !e.menu.Animated(), firstFrame.Get()}
		}, func(state, _ [4]bool) {
			target, at := float32(1), duration
			if state[0] {
				target, at = 0, popupExitDuration
			}
			if state[2] || state[1] && state[0] || e.props.tooltipInstant && target == 1 {
				progress.Jump(target)
			} else if state[3] && !state[1] {
				progress.Animate(target, ui.Animation{Duration: at, Ease: popupMotionEase})
			}
		})
		entered = func() bool { return progress.Get() >= 1 && progress.Settled() }
		menuSize := root.Size()
		root.Style(s.Opacity(progress.Get), s.Dynamic(func() s.Attr {
			e.geometryRevision.Get()
			attachment := e.observedAttachment(5)
			if e.props.tooltipSurface {
				attachment = e.tooltipAttachment()
			}
			if isMenu && e.props.menuPointAnchor {
				if surface, ok := e.surface.(GeometrySurface); ok {
					if anchor, content, known := surface.Geometry(); known {
						attachment = menuPointAttachment(anchor, content, e.spec.Placement)
					}
				}
			}
			f := progress.Get()
			seed := popupPoseHidden(attachment, !e.exit.Get())
			scale := .95 + .05*f
			x, y := seed.x*(1-f), seed.y*(1-f)
			originX, originY := attachment.x, attachment.y
			if isMenu {
				// The native style clamps transform origins to the element.
				// Represent a pivot beyond an edge with the equivalent shift.
				originX, originY = max(0, min(1, originX)), max(0, min(1, originY))
				size := menuSize.Get()
				x += (attachment.x - originX) * size.Width * (1 - scale)
				y += (attachment.y - originY) * size.Height * (1 - scale)
			}
			return s.Of(s.Origin(originX, originY), s.Scale(scale), s.X(x), s.Y(y))
		})).IgnoreInput(e.exit).AccessHidden(e.exit)
		if isMenu {
			root.Disabled(e.exit).DimDisabled(false)
		}
		ui.Watch(func() bool { return e.exit.Get() && progress.Get() <= 0 && progress.Settled() }, func(done, _ bool) {
			if done && e.generation == generation && e.closing {
				c.Post(func() {
					if e.generation == generation && e.closing && !e.open.Peek() {
						h.finishExit(e)
					}
				})
			}
		})
	}
	e.presented = true
	if e.props.tooltipSurface {
		root.Style(s.Background(s.Transparent), s.Radius(0), s.Gap(0)).IgnoreInput(true).Disabled(true).DimDisabled(false)
	}
	if !e.spec.FitContent {
		root.Style(s.Width(s.Fill), s.Height(s.Fill))
	} else if e.props.fittedStyleWidth {
		root.Style(s.Width(func() float32 {
			e.appearanceRevision.Get()
			if e.props.SystemStyle {
				return 320
			}
			return float32(popupstyle.Of(&e.tokens, e.props.appearance).HoverWidth)
		}), s.MaxWidth(s.Percent(100)))
	} else {
		root.Style(s.Width(s.Fill))
	}
	vibrancy := c.Vibrancy()
	root.Style(s.Dynamic(func() s.Attr {
		if vibrancy.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))
	label := e.props.Label
	if label == "" {
		label = "Popover"
	}
	role := ui.RoleDialog
	if e.props.ContentRoleSet || e.props.ContentRole != 0 {
		role = e.props.ContentRole
	} else if e.props.NonFocusable {
		role = ui.RoleGroup
	}
	root.Role(role).Label(label)
	if e.props.labelSource != nil {
		root.Label(e.props.labelSource)
	}
	if role == ui.RoleDialog && !e.props.NonFocusable {
		root.OnKey(func(event ui.KeyEvent) bool {
			if event.Key != ui.KeyEscape || event.Mods != 0 || e.generation != generation || !e.open.Peek() {
				return false
			}
			if e.props.OnBeforeDismiss == nil || e.props.OnBeforeDismiss() {
				if !h.beginClose(e, true, false) {
					h.closeAfterTransition(e, true, false)
				}
			}
			return true
		})
	}
	root.Children(func() {
		if e.content != nil {
			surfaceColor := e.tokens.Popover
			if e.props.SystemStyle {
				surfaceColor = ui.Untrack(c.Theme).Surface
			}
			theme.WithSurface(surfaceColor, func() {
				if frame.active {
					withMenuFrame(frame, func() { e.content() })
				} else if !e.props.SystemStyle && e.props.appearance == popupstyle.Popover && role != ui.RoleNone {
					buildPopoverContent(root, e.props.Label == "", e.content)
				} else {
					e.content()
				}
			})
		}
	})
	target := e.props.InitialFocus
	hidden := c.WindowHidden()
	ui.Watch(func() bool { return e.open.Get() && !e.exit.Get() && !hidden.Get() }, func(ready, _ bool) {
		if !ready {
			e.initialFocusHandled = false
		} else if !e.initialFocusHandled && target != nil && target.Valid() && !e.props.NonFocusable {
			e.initialFocusHandled = true
			target.Focus()
			if !target.Focused() {
				c.Post(func() {
					if e.generation == generation && e.open.Peek() && !e.exit.Peek() && target.Valid() {
						target.Focus()
					}
				})
			}
		}
	})
	h.observeEntrance(e, generation, entered)

}

// Popover opens an independent native flyout with the current shadcn style.
// It can extend outside its parent window.
func Popover(h *Host, key string, anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) error {
	p.Plain = true
	p.SystemStyle = false
	p.systemPopoverByStyle = p.SystemStyleSource != nil
	if p.menuMotion == menuMotionNone {
		p.appearance = popupstyle.Popover
	}
	return h.Popover(key, anchor, open, p, content)
}

// NavigationMenuPopover hosts navigation content with the current shadcn
// navigation panel surface. The caller controls content layout and transitions.
func NavigationMenuPopover(h *Host, key string, anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) error {
	p.Plain = true
	p.SystemStyle = false
	p.appearance = popupstyle.NavigationMenu
	return h.Popover(key, anchor, open, p, content)
}

// NativePopover chooses system popover material/shape/animation and the child
// window's own platform theme. It deliberately does not inherit a parent
// shadcn preset. Platform ui.* controls may be composed in its child callback.
// macOS positions its system popover at the center of the requested side.
func NativePopover(h *Host, key string, anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) error {
	p.Plain = false
	p.SystemStyle = true
	return h.Popover(key, anchor, open, p, content)
}

func (p PopoverProps) alignmentOffset() float32 {
	if p.AlignOffsetSource != nil {
		return p.AlignOffsetSource()
	}
	return p.AlignOffset
}

func normalize(p PopoverProps, anchor ui.Rect, radius float32, direction ui.Direction, zoom float32) (Spec, error) {
	placement := p.Placement
	if placement == "" {
		placement = mygo.PlacementBottomStart
	}
	side := p.Side
	if p.SideSource != nil {
		side = p.SideSource()
	}
	placement, err := resolvePopupPlacement(placement, side, p.Align, direction)
	if err != nil {
		return Spec{}, err
	}
	anchor = p.positionedAnchor(anchor, popupAlignmentOffset(placement, p.alignmentOffset(), direction), direction, zoom)
	for _, v := range []float32{anchor.X, anchor.Y, anchor.W, anchor.H, radius} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return Spec{}, errors.New("desktop: nonfinite anchor or radius")
		}
	}
	if p.appearance != 0 || p.tooltipSurface || p.SystemStyle || p.menuMotion != menuMotionNone {
		// These surfaces get their corners from their own content or the OS.
		// A parent preset change should not alter the native window clip.
		radius = 0
	}
	if p.ContentPadding != nil {
		padding := float64(*p.ContentPadding)
		if math.IsNaN(padding) || math.IsInf(padding, 0) || padding < 0 {
			return Spec{}, errors.New("desktop: content padding must be finite and nonnegative")
		}
	}
	if p.Width < 0 || p.Height < 0 || (p.SideOffset == nil && p.Gap < 0) || p.MinWidth < 0 || p.MinHeight < 0 || p.MaxWidth < 0 || p.MaxHeight < 0 {
		return Spec{}, errors.New("desktop: flyout dimensions and gap must be nonnegative")
	}
	if p.MaxWidth > 0 && p.MinWidth > p.MaxWidth || p.MaxHeight > 0 && p.MinHeight > p.MaxHeight {
		return Spec{}, errors.New("desktop: flyout minimum exceeds maximum")
	}
	width, height, gap := p.Width, p.Height, p.Gap
	if width == 0 {
		width = 288
	}
	if height == 0 {
		height = 200
	}
	if p.SideOffset != nil {
		gap = *p.SideOffset
	} else if gap == 0 && !p.gapSpecified {
		gap = 4
	}
	systemPopover := !p.Plain && !p.NonFocusable
	return Spec{Anchor: anchor, Placement: placement, Width: width, Height: height, Gap: gap, FitContent: p.FitContent, MinWidth: p.MinWidth, MinHeight: p.MinHeight, MaxWidth: p.MaxWidth, MaxHeight: p.MaxHeight, Focusable: !p.NonFocusable, SystemPopover: systemPopover, IgnoreMouseEvents: p.IgnoreMouseEvents, ShowInactive: p.ShowInactive, CornerRadius: max(0, int(math.Round(float64(radius)))), DisableShadow: runtime.GOOS == "windows" && !p.SystemStyle && !systemPopover}, nil
}

const popupExitDuration = 100 * time.Millisecond

// beginClose returns whether native destruction is being retained for an exit.
// A removed anchor or destroyed parent uses closeEntry instead: no orphan
// window or animation timer may outlive its owning UI.
func (h *Host) beginClose(e *entry, native, remove bool) bool {
	if e.open != nil {
		e.open.Set(false)
	}
	e.openReported = false
	e.initialFocusHandled = false
	if e.closing {
		e.nativeDismiss = e.nativeDismiss || native
		e.removeAfterClose = e.removeAfterClose || remove
		return true
	}
	_, capable := e.surface.(DismissInterceptor)
	if e.surface != nil && capable && e.presented && !e.reduced && (e.props.menuMotion == menuMotionNone || e.menu.Animated()) && !e.props.SystemStyle && !e.spec.SystemPopover {
		e.closing, e.nativeDismiss, e.removeAfterClose = true, native, remove
		e.exit.Set(true)
		if parent := e.parent.Value(); parent != nil {
			generation := e.generation
			// A child that stopped presenting frames still has to be destroyed.
			e.cancelExit = parent.After(popupExitDuration+25*time.Millisecond, func() {
				if e.generation == generation && e.closing && !e.open.Peek() {
					h.finishExit(e)
				}
			})
		}
		e.surface.Invalidate()
		h.backend.InvalidateParent()
		return true
	}
	if native {
		return false
	}
	h.closeAfterTransition(e, false, remove)
	return false
}
func (h *Host) deleteEntry(e *entry) {
	for key, current := range h.entries {
		if current == e {
			delete(h.entries, key)
			return
		}
	}
}
func (h *Host) finishExit(e *entry) {
	native, remove := e.nativeDismiss, e.removeAfterClose
	e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
	h.closeAfterTransition(e, native, remove)
	h.backend.InvalidateParent()
}

func (e *entry) stopExitTimer() {
	if e.cancelExit != nil {
		e.cancelExit()
		e.cancelExit = nil
	}
}

func (h *Host) releaseSurface(e *entry) {
	e.stopExitTimer()
	e.advanceGeneration()
	surface := e.surface
	e.surface = nil
	e.presented, e.initialFocusHandled = false, false
	e.openReported = false
	e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
	if surface != nil {
		if interceptor, ok := surface.(DismissInterceptor); ok {
			interceptor.SetDismissHandler(nil)
		}
		surface.Close()
	}
}

func (e *entry) advanceGeneration() {
	e.generation++
	e.lifetime.Set(e.generation)
}
func (h *Host) closeEntry(e *entry, native bool) {
	if e.surface != nil {
		e.restoreFocus(native)
	}
	h.discardEntry(e)
}

func (e *entry) restoreFocus(native bool) {
	if native && e.props.keepFocusOnNativeDismiss {
		return
	}
	if e.props.NonFocusable || e.props.NoFocusRestore || e.props.NoFocusRestoreSource != nil && ui.Untrack(e.props.NoFocusRestoreSource) {
		return
	}
	parent := e.parent.Value()
	if parent == nil {
		return
	}
	target := e.anchor
	if e.props.ReturnFocus != nil {
		target = *e.props.ReturnFocus
	}
	parent.Post(func() {
		if !e.open.Peek() && target.Valid() {
			target.Focus()
		}
	})
}

// An unmounted anchor has no active focus destination.
func (h *Host) discardEntry(e *entry) {
	if e.open != nil {
		e.open.Set(false)
	}
	h.releaseSurface(e)
}

// Close is a programmatic dismissal. A late native OnClosed from this surface
// cannot close a later flyout with the same key.
func (h *Host) Close(key string) {
	if h == nil {
		return
	}
	if e := h.entries[key]; e != nil {
		h.beginClose(e, false, false)
		h.backend.InvalidateParent()
	}
}

// A hidden owner may stop drawing. Release its surfaces immediately while
// keeping their registrations for when the same window is shown again.
func (h *Host) closeOnHide() {
	for _, e := range h.entries {
		if e.surface == nil && !e.open.Peek() {
			continue
		}
		e.closeCompletion = nil
		h.discardEntry(e)
		if parent := e.parent.Value(); parent != nil && e.props.OnDismiss != nil {
			generation := e.generation
			parent.Post(func() {
				if e.generation == generation && !e.open.Peek() {
					e.props.OnDismiss()
				}
			})
		}
	}
}

func (h *Host) CloseAll() {
	if h == nil {
		return
	}
	hadEntries := len(h.entries) > 0
	for key, e := range h.entries {
		if e.props.onAnchorRemoved != nil {
			e.props.onAnchorRemoved()
		}
		e.closeCompletion = nil
		h.closeEntry(e, false)
		delete(h.entries, key)
	}
	if hadEntries && h.backend != nil {
		h.backend.InvalidateParent()
	}
}

// Refresh redraws external content without moving or recreating the window.
func (h *Host) Refresh(key string) {
	if h == nil {
		return
	}
	if e := h.entries[key]; e != nil && e.surface != nil {
		e.geometryRevision.Update(func(value uint64) uint64 { return value + 1 })
		e.surface.Invalidate()
	}
}
func (h *Host) IsOpen(key string) bool {
	if h == nil {
		return false
	}
	e := h.entries[key]
	return e != nil && e.surface != nil && e.open.Peek() && !e.closing
}

// IsPresent includes a surface retained briefly for its exit animation.
func (h *Host) IsPresent(key string) bool {
	if h == nil {
		return false
	}
	e := h.entries[key]
	return e != nil && e.surface != nil
}

// Focus enters an already-present, focusable flyout on explicit keyboard intent.
// Hover opening can remain inactive until the user asks to enter its content.
func (h *Host) Focus(key string) bool {
	if h == nil {
		return false
	}
	e := h.entries[key]
	if e == nil || e.surface == nil || e.closing || e.props.NonFocusable {
		return false
	}
	if focusable, ok := e.surface.(interface{ Focus() }); ok {
		focusable.Focus()
		return true
	}
	return false
}

// FocusState reports a live surface's actual keyboard focus when the backend
// supports FocusSurface. Active appearance alone does not prove keyboard focus.
func (h *Host) FocusState(key string) (focused, known bool) {
	if h == nil {
		return false, false
	}
	entry := h.entries[key]
	if entry == nil || entry.surface == nil || entry.closing {
		return false, false
	}
	if surface, ok := entry.surface.(FocusSurface); ok {
		return surface.IsFocused(), true
	}
	return false, false
}

// ApplicationState reports whether the backend's owning application is active.
// ApplicationActive is an optional Backend capability; unknown backends do not
// infer application activity from a Flyout's active appearance.
func (h *Host) ApplicationState() (active, known bool) {
	if h != nil {
		if backend, ok := h.backend.(interface{ ApplicationActive() bool }); ok {
			return backend.ApplicationActive(), true
		}
	}
	return false, false
}

// NativeWindow exposes the MyGo surface for desktop-only geometry/automation
// integration. An injected backend that has no native window returns nil.
func (h *Host) NativeWindow(key string) *mygo.Window {
	if h == nil {
		return nil
	}
	if e := h.entries[key]; e != nil {
		if native, ok := e.surface.(interface{ NativeWindow() *mygo.Window }); ok {
			return native.NativeWindow()
		}
	}
	return nil
}
