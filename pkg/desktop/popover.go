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
	Open(Spec, func(*ui.Context), func()) (Surface, error)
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
	appearance                     popupstyle.Kind
	fittedStyleWidth               bool
	// Grouped tooltips release their active trigger when its view unmounts.
	onAnchorRemoved func()
	// A composed control can offset its own native anchor in content DIPs.
	anchorOffset ui.Point
	gapSpecified bool
	// Private profiles keep menu source motion separate from Popover's preset.
	menuMotion                      menuMotionKind
	menuIdentity                    string
	menuContext, menuKeyboardAnchor bool
	menuPointAnchor                 bool
	Label                           string
	Placement                       mygo.Placement
	// Side and Align override the corresponding parts of the physical Placement.
	// The default placement is below the trigger, aligned to its physical left.
	Side  PopupSide
	Align PopupAlign
	// AlignOffset shifts the popup along its alignment axis in parent content
	// DIPs. Positive values shift toward the opposite edge from start/end
	// alignment, or toward logical end when centered.
	AlignOffset float32
	// SideOffset overrides Gap when set. Zero joins the edges. Negative
	// values overlap the anchor on backends that honor the Flyout gap.
	SideOffset                               *int
	Width, Height, Gap                       int
	FitContent                               bool
	MinWidth, MinHeight, MaxWidth, MaxHeight int
	NonFocusable                             bool
	// InitialFocus identifies a control in the child window. It is focused
	// once when the control is built during the first visible child frame.
	InitialFocus *ui.Handle
	// ReturnFocus identifies a control in the parent window to focus after
	// dismissal. Nil returns focus to the anchor. NoFocusRestore takes precedence.
	ReturnFocus *ui.Handle
	// NoFocusRestore leaves the parent's existing keyboard focus unchanged on
	// dismissal. Hover-opened inactive windows use it to avoid turning a
	// pointer-only preview into anchor focus (and immediately reopening it).
	NoFocusRestore bool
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
	// ContentPadding follows the current style for a styled Popover and
	// defaults to 16 DIPs otherwise. Zero gives content control of its spacing.
	ContentPadding *float32
	// ContentRole replaces the default dialog role; use RoleGroup for a
	// container whose content exposes its own menu/list semantics.
	ContentRole ui.Role
	// ManualTrigger leaves open entirely caller-controlled rather than toggling
	// it for a click on the anchor. Useful for hover cards and tooltips.
	ManualTrigger bool
	// Revision invalidates the child when external content changes. Its own
	// native controls redraw themselves, and theme/anchor changes are detected.
	Revision uint64
	// OnBeforeDismiss may reject a native close request on plain Flyouts with
	// a DismissInterceptor. It does not guard explicit Close or anchor removal.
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
	frame   uint64
}
type entry struct {
	open                                     *bool
	props                                    PopoverProps
	spec                                     Spec
	content                                  func(*ui.Context)
	tokens                                   theme.Tokens
	menu                                     theme.MenuSnapshot
	nativeTheme                              *ui.Theme
	reduced                                  bool
	fontSize                                 float32
	anchor                                   ui.Handle
	parent                                   weak.Pointer[ui.Context]
	surface                                  Surface
	generation                               uint64
	seen                                     uint64
	awaitedAnchor                            bool
	pendingParent                            bool
	observedAnchor                           ui.Rect
	alignmentShift                           ui.Point
	padding                                  float32
	presentation                             ui.MenuPresentation
	direction                                ui.Direction
	closing, nativeDismiss, removeAfterClose bool
	presented, initialFocusHandled           bool
	openPainted, openReported                bool
	closeCompletion                          *popupCloseCompletion
}
type popupReturnFocusKey struct{ popup *entry }

// NewHostWithBackend creates an isolated host, primarily for backend adapters
// and deterministic tests. A nil backend returns an error from Popover.
func NewHostWithBackend(backend Backend) *Host {
	return &Host{backend: backend, entries: make(map[string]*entry)}
}

// BeginFrame/EndFrame bracket the parent view. EndFrame closes popovers whose
// anchors were not registered in this frame, such as after navigation. Calls
// can be omitted only when the caller explicitly closes disappearing content.
func (h *Host) BeginFrame() {
	if h != nil {
		h.frame++
	}
}
func (h *Host) EndFrame() {
	if h == nil {
		return
	}
	for key, e := range h.entries {
		if e.seen != h.frame {
			if e.props.onAnchorRemoved != nil {
				e.props.onAnchorRemoved()
			}
			e.closeCompletion = nil
			h.discardEntry(e)
			delete(h.entries, key)
		}
	}
}

// MyGo elements report content coordinates, while a native Flyout's anchor
// uses the parent window's unzoomed DIPs.
func nativeAnchorDIPs(bounds ui.Rect, zoom float32) ui.Rect {
	return ui.Rect{X: bounds.X * zoom, Y: bounds.Y * zoom, W: bounds.W * zoom, H: bounds.H * zoom}
}

// Popover synchronizes a controlled native flyout with an anchor. Its child
// callback must build using the child Context parameter; never close over and
// reuse the parent's Context. Normal Go app state may be shared on the UI thread.
func (h *Host) Popover(c *ui.Context, key string, anchor ui.Element, open *bool, p PopoverProps, content func(*ui.Context)) error {
	h = resolveHost(c, h)
	if h == nil || h.backend == nil {
		return errors.New("desktop: popover needs a parent-bound Host")
	}
	if key == "" {
		return errors.New("desktop: popover needs a stable nonempty key")
	}
	if c == nil || !c.Valid() || !anchor.Valid() {
		return errors.New("desktop: popover must be registered with a live parent context and anchor")
	}
	if open == nil {
		return errors.New("desktop: popover needs caller-owned open state")
	}
	if h.entries == nil {
		h.entries = make(map[string]*entry)
	}
	e := h.entries[key]
	if e == nil {
		e = &entry{parent: weak.Make(c)}
		h.entries[key] = e
	}
	e.seen = h.frame
	if e.open != nil && e.open != open {
		*e.open = false
	}
	e.open = open
	e.content = content
	anchor.Bind(&e.anchor)
	if !p.ManualTrigger && anchor.Clicked() {
		*open = !*open
	}
	if p.NonFocusable {
		anchor.HasPopup(ui.PopupNone).Expanded(false)
	} else {
		anchor.HasPopup(ui.PopupDialog).Expanded(*open)
	}
	previousMenu := e.menu
	e.menu = theme.MenuOf(c)
	direction := c.Direction()
	if !*open {
		e.props = p
		e.reduced = motion.Reduced(c)
		h.beginClose(e, false, false)
		return nil
	}
	e.closeCompletion = nil
	tokens := *theme.TokensOf(c)
	anchorBounds, zoom := anchor.Bounds(), c.Zoom()
	spec, err := normalize(p, anchorBounds, tokens.Radius, direction, zoom)
	if err != nil {
		return err
	}
	alignment := popupAlignmentOffset(spec.Placement, p.AlignOffset, direction)
	alignmentShift := ui.Point{X: alignment.X * zoom, Y: alignment.Y * zoom}
	if e.closing {
		// The same surface and animation identity survive a close/open reversal.
		e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
		if e.surface != nil {
			e.surface.Invalidate()
		}
	}
	// Read the anchor's committed geometry after parent layout. A single
	// correction frame updates a popup after programmatic layout/scroll moves;
	// stable anchors schedule nothing. This separate, invisible paint observer
	// preserves any custom Draw/DrawOver functions on the caller's anchor.
	c.Root().Children(func() {
		ui.Box(c.Key("shadcn.desktop.anchor:" + key)).Absolute().Fill().IgnoreInput(true).AccessHidden(true).Draw(func(_ *ui.Painter, _ ui.Rect) {
			if h.entries[key] != e || e.open == nil || !*e.open {
				return
			}
			bounds := e.anchor.Bounds(c)
			// Resolve only within this paint pass to include visual transforms
			// (scroll/translation/scale), while retaining only the stable Handle.
			if current := c.Resolve(e.anchor); current.Valid() {
				bounds = current.Bounds()
			}
			bounds = p.positionedAnchor(bounds, alignment, direction, zoom)
			if bounds != e.observedAnchor {
				e.observedAnchor = bounds
				if bounds != e.spec.Anchor {
					c.Invalidate()
				}
			}
		})
	})
	if p.menuMotion != menuMotionNone && !p.SystemStyle && !spec.SystemPopover && e.menu.Translucent() && !c.Preferences().ReduceTransparency && !c.Preferences().HighContrast {
		spec.Vibrancy = mygo.VibrancyMenu
	}
	if anchorBounds.W <= 0 || anchorBounds.H <= 0 {
		if !e.awaitedAnchor {
			e.awaitedAnchor = true
			c.Invalidate()
		}
		return nil
	}
	e.awaitedAnchor = false
	reduced := c.Instant() || c.Preferences().ReduceMotion
	padding := float32(16)
	font := float32(14)
	if p.appearance != 0 {
		style := popupstyle.Of(&tokens, p.appearance)
		padding, font = style.Padding, style.Font
	}
	if p.ContentPadding != nil {
		padding = max(0, *p.ContentPadding)
	}
	presentation := c.MenuPresentation()
	menuSnapshot := theme.MenuOf(c)
	fontSize := theme.ControlFontSize(c, font, 0)
	changed := e.nativeTheme == nil || e.fontSize != fontSize || previousMenu != menuSnapshot || e.tokens != tokens || e.reduced != reduced ||
		e.props.Label != p.Label || e.props.Revision != p.Revision || e.props.SystemStyle != p.SystemStyle || e.padding != padding ||
		e.props.ContentRole != p.ContentRole || e.props.appearance != p.appearance || e.props.fittedStyleWidth != p.fittedStyleWidth ||
		e.props.menuMotion != p.menuMotion || e.props.menuIdentity != p.menuIdentity || e.props.menuContext != p.menuContext ||
		e.props.menuPointAnchor != p.menuPointAnchor || e.direction != direction || e.alignmentShift != alignmentShift || !p.SystemStyle && e.presentation != presentation
	if e.nativeTheme == nil || e.tokens != tokens || previousMenu != menuSnapshot {
		e.tokens = tokens
		e.nativeTheme = tokens.ThemeWithMenus(menuSnapshot.ForNativeWindow())
	}
	e.reduced = reduced
	e.fontSize = fontSize
	e.padding, e.presentation = padding, presentation
	e.direction = direction
	e.alignmentShift = alignmentShift
	// Changing immutable window options needs a fresh native surface. Anchor,
	// complete tokens and content do not require reopening an existing one.
	previous := e.spec
	previous.Anchor = spec.Anchor
	if p.fittedStyleWidth && e.props.fittedStyleWidth {
		// Width is the initial native size. FitContent tracks the rendered
		// profile width after a theme change, on the same child surface.
		previous.Width = spec.Width
	}
	var material MaterialSurface
	if e.surface != nil && previous.Vibrancy != spec.Vibrancy {
		if capability, ok := e.surface.(MaterialSurface); ok {
			previous.Vibrancy = spec.Vibrancy
			material = capability
			changed = true
		}
	}
	var resize SizeSurface
	if e.surface != nil && (previous.Width != spec.Width || previous.Height != spec.Height) {
		if sized, ok := e.surface.(SizeSurface); ok {
			withoutSize := previous
			withoutSize.Width, withoutSize.Height = spec.Width, spec.Height
			if withoutSize == spec {
				previous = withoutSize
				resize = sized
			}
		}
	}
	if e.surface != nil && previous != spec {
		h.releaseSurface(e)
	}
	e.props = p
	oldAnchor := e.spec.Anchor
	e.spec = spec
	if e.surface != nil {
		if material != nil {
			material.SetVibrancy(spec.Vibrancy)
		}
		if resize != nil {
			resize.SetSize(spec.Width, spec.Height)
		}
		h.configureDismiss(e, e.surface, e.generation)
		if oldAnchor != spec.Anchor {
			e.surface.SetAnchor(spec.Anchor)
		}
		if changed {
			e.surface.Invalidate()
		}
		return nil
	}
	e.generation++
	generation := e.generation
	surface, err := h.backend.Open(spec, func(child *ui.Context) { h.view(child, e, generation) }, func() {
		if e.generation != generation {
			h.observeClosed(e, generation)
			return
		}
		wasOpen := e.surface != nil
		e.generation++
		e.surface = nil
		remove := e.removeAfterClose
		e.presented, e.initialFocusHandled = false, false
		e.openPainted, e.openReported = false, false
		e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
		if remove {
			h.deleteEntry(e)
		}
		if e.open != nil {
			*e.open = false
		}
		e.restoreFocus()
		if e.props.OnDismiss != nil {
			e.props.OnDismiss()
		}
		if wasOpen {
			e.reportClose()
		}
		h.backend.InvalidateParent()
	})
	if err != nil {
		*open = false
		return fmt.Errorf("desktop: opening %q: %w", key, err)
	}
	if surface == nil {
		*open = false
		return errors.New("desktop: backend returned an absent native surface")
	}
	if e.generation != generation || !*open {
		surface.Close()
		return nil
	}
	e.surface = surface
	h.configureDismiss(e, surface, generation)
	if e.openPainted {
		surface.Invalidate()
	}
	return nil
}

func (h *Host) configureDismiss(e *entry, surface Surface, generation uint64) {
	if interceptor, ok := surface.(DismissInterceptor); ok {
		if e.props.SystemStyle || e.spec.SystemPopover {
			interceptor.SetDismissHandler(nil)
			return
		}
		interceptor.SetDismissHandler(func() bool {
			if e.generation != generation || e.surface != surface {
				return false
			}
			if !e.closing && e.open != nil && *e.open && e.props.OnBeforeDismiss != nil {
				if !e.props.OnBeforeDismiss() || e.generation != generation || e.surface != surface {
					return true
				}
			}
			return h.beginClose(e, true, false)
		})
	}
}

func (h *Host) view(c *ui.Context, e *entry, generation uint64) {
	// Native destruction is queued after the current frame. Even an obsolete
	// callback must clear the default theme background during that interval.
	c.Root().Background(ui.Transparent)
	if e.generation != generation {
		return
	}
	if !e.props.SystemStyle {
		c.SetTheme(e.nativeTheme)
		c.SetMenuPresentation(e.presentation)
	}
	// SetTheme also paints the window root. The content below owns the whole
	// surface: a stationary backing would defeat its opacity/scale and cover
	// NSPopover's material while its arrow still showed the system material.
	c.Root().Background(ui.Transparent)
	if e.reduced {
		c.DisableAnimations()
	}
	t := e.tokens
	surfaceColor := t.Popover
	root := ui.Column(c).Direction(e.direction)
	if e.props.appearance != 0 {
		popupstyle.Of(&t, e.props.appearance).Apply(root, &t, e.padding, e.fontSize)
	} else {
		root.Gap(12).Padding(e.padding).Background(t.Popover).TextColor(t.PopoverForeground).FontSize(e.fontSize).Radius(t.Radius)
	}
	if e.spec.DisableShadow && e.props.appearance == 0 && !e.props.tooltipSurface && e.props.menuMotion == menuMotionNone {
		// These surfaces previously relied on the Windows window outline.
		// Paint their boundary on the same node as the animated background.
		border, radius := t.Border, t.Radius
		root.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, border, radius, 1) }).
			Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, .12))
	}
	frame := menuFrame{}
	entered := true
	if e.props.menuMotion != menuMotionNone && !e.props.SystemStyle && !e.spec.SystemPopover {
		root.Background(ui.Transparent).Gap(0).Padding(0)
		state := ui.Local(root, menuRootMotionKey{}, func() menuRootMotion { return menuRootMotion{identity: e.props.menuIdentity} })
		if state.identity != e.props.menuIdentity {
			*state = menuRootMotion{identity: e.props.menuIdentity}
		}
		attachment := popupAttachment{x: .5, y: .5}
		observed := menuGeometry{context: e.props.menuContext}
		if geometry, ok := e.surface.(GeometrySurface); ok {
			if anchor, content, known := geometry.Geometry(); known {
				observed.anchor, observed.content, observed.known = anchor, content, true
				padding := float32(5)
				if observed.context {
					padding = 0
				}
				if e.props.menuPointAnchor {
					attachment = menuPointAttachment(anchor, content, e.spec.Placement)
				} else {
					attachment = popupActualAttachment(anchor, content, padding)
				}
			}
		}
		pose := state.tween.update(c, !e.closing, attachment, !theme.MenuOf(c).Animated())
		entered = pose == popupPoseShown
		frame = menuFrame{active: true, closing: e.closing, pose: pose, attachment: attachment, geometry: observed}
		e.presented = true
		if e.closing {
			root.IgnoreInput(true).AccessHidden(true)
		}
		if e.closing && pose.opacity <= 0 {
			h.finishExit(e)
			return
		}
	} else if (e.props.appearance != 0 && e.props.appearance != popupstyle.NavigationMenu || e.props.tooltipSurface) && !e.props.SystemStyle && !e.spec.SystemPopover {
		attachment := e.observedAttachment(5)
		duration := popupMotionDuration
		if e.props.tooltipSurface {
			attachment = e.tooltipAttachment()
			duration = 150 * time.Millisecond // Default tw-animate-css duration.
		}
		tween := ui.Local(root, popupTweenKey{}, func() popupTween { return popupTween{} })
		pose := tween.updateTimed(c, !e.closing, attachment, duration, e.props.tooltipInstant && !e.closing)
		entered = pose == popupPoseShown
		popupApplyPose(root, pose, attachment)
		e.presented = true
		if e.closing {
			root.IgnoreInput(true).AccessHidden(true)
			if pose.opacity <= 0 {
				h.finishExit(e)
				return
			}
		}
	} else if !e.props.SystemStyle && !e.spec.SystemPopover {
		// Seed one reversible animation on the final content tree. Combining a
		// keyed enter transition with AnimateWith remounted native editors and
		// applied two independent animations to the same pixels.
		const presence = "shadcn.desktop.presence"
		seeded := ui.Local(root, "shadcn.desktop.entered", func() bool { return false })
		if !*seeded {
			root.Jump(presence, 0)
			*seeded = true
		}
		// Keep one measurable native surface alive while its styled content
		// exits. Input and accessibility leave immediately, pixels leave over
		// 100 ms; switching back to open reverses from the current opacity.
		target, duration := float32(1), 150*time.Millisecond
		if e.closing {
			target, duration = 0, 100*time.Millisecond
		}
		if c.WindowHidden() {
			root.Jump(presence, target)
		}
		progress := root.AnimateWith(presence, target, duration, motion.EaseOut)
		entered = progress >= 1 && root.Settled(presence)
		root.Opacity(progress).Scale(.95+.05*progress, .95+.05*progress).Translate(0, -4*(1-progress))
		e.presented = true
		if e.closing {
			root.IgnoreInput(true).AccessHidden(true)
		}
		if e.closing && (motion.Reduced(c) || progress <= 0) {
			h.finishExit(e)
			return
		}
	}
	if e.props.SystemStyle {
		native := c.Theme()
		surfaceColor = native.Surface
		root.Background(surfaceColor).TextColor(native.Text).FontSize(native.FontSize).Radius(native.Radius)
	}
	if e.props.tooltipSurface {
		root.Background(ui.Transparent).Radius(0).Gap(0).IgnoreInput(true).Disabled(true).DimDisabled(false)
	}
	if !e.spec.FitContent {
		root.Fill()
	} else if e.props.fittedStyleWidth {
		root.Width(float32(e.spec.Width)).MaxWidthPercent(100)
	} else {
		root.FillWidth()
	}
	if c.Vibrancy() {
		root.Background(ui.Transparent)
	}
	label := e.props.Label
	if label == "" {
		label = "Popover"
	}
	role := e.props.ContentRole
	if role == ui.RoleAuto {
		role = ui.RoleDialog
		if e.props.NonFocusable {
			role = ui.RoleGroup
		}
	}
	root.Role(role).Label(label)
	root.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputText, ui.InputCommand, ui.InputPointerUp:
			e.pendingParent = true
		}
	}).Children(func() {
		if e.content != nil {
			theme.WithSurface(c, surfaceColor, func() {
				if frame.active {
					withMenuFrame(c, frame, func() { e.content(c) })
				} else if e.props.appearance == popupstyle.Popover && role != ui.RoleNone {
					buildPopoverContent(c, root, e.props.Label == "", e.content)
				} else {
					e.content(c)
				}
			})
		}
	})
	target := e.props.InitialFocus
	if e.closing {
		// The exit makes the child tree inert. If that exit reverses, the
		// newly interactive child needs its opening focus again.
		e.initialFocusHandled = false
	} else if !e.initialFocusHandled && e.open != nil && *e.open && (target == nil || !c.WindowHidden()) {
		e.initialFocusHandled = true
		if target != nil && !e.props.NonFocusable {
			if element := c.Resolve(*target); element.Valid() && !element.IsDisabled() {
				target.Focus(c)
			}
		}
	}
	if entered && e.isOpening(generation) {
		h.observeEntrance(c, e, generation)
	}
	// Native input arrives before controls process their Clicked/Changed
	// state. Notify the parent only after the child content has applied it.
	// Closing itself by writing *open=false is also observed here; the parent
	// then reconciles the native window after this child's frame has finished.
	if e.pendingParent || e.open != nil && !*e.open && !e.closing {
		e.pendingParent = false
		h.backend.InvalidateParent()
	}
}

// Popover opens an independent native flyout with the current shadcn style.
// It can extend outside its parent window.
func Popover(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, p PopoverProps, content func(*ui.Context)) error {
	p.Plain = true
	p.SystemStyle = false
	if p.menuMotion == menuMotionNone {
		p.appearance = popupstyle.Popover
	}
	return h.Popover(c, key, anchor, open, p, content)
}

// NavigationMenuPopover hosts navigation content with the current shadcn
// navigation panel surface. The caller controls content layout and transitions.
func NavigationMenuPopover(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, p PopoverProps, content func(*ui.Context)) error {
	p.Plain = true
	p.SystemStyle = false
	p.appearance = popupstyle.NavigationMenu
	return h.Popover(c, key, anchor, open, p, content)
}

// NativePopover chooses system popover material/shape/animation and the child
// window's own platform theme. It deliberately does not inherit a parent
// shadcn preset. Platform ui.* controls may be composed in its child callback.
// macOS positions its system popover at the center of the requested side.
func NativePopover(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, p PopoverProps, content func(*ui.Context)) error {
	p.Plain = false
	p.SystemStyle = true
	return h.Popover(c, key, anchor, open, p, content)
}

func normalize(p PopoverProps, anchor ui.Rect, radius float32, direction ui.Direction, zoom float32) (Spec, error) {
	placement := p.Placement
	if placement == "" {
		placement = mygo.PlacementBottomStart
	}
	placement, err := resolvePopupPlacement(placement, p.Side, p.Align, direction)
	if err != nil {
		return Spec{}, err
	}
	anchor = p.positionedAnchor(anchor, popupAlignmentOffset(placement, p.AlignOffset, direction), direction, zoom)
	for _, v := range []float32{anchor.X, anchor.Y, anchor.W, anchor.H, radius} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return Spec{}, errors.New("desktop: nonfinite anchor or radius")
		}
	}
	if p.appearance != 0 || p.tooltipSurface || p.SystemStyle {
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

// beginClose returns whether native destruction is being retained for an exit.
// A removed anchor or destroyed parent uses closeEntry instead: no orphan
// window or animation timer may outlive its owning UI.
func (h *Host) beginClose(e *entry, native, remove bool) bool {
	if e.open != nil {
		*e.open = false
	}
	e.openPainted, e.openReported = false, false
	if e.closing {
		e.nativeDismiss = e.nativeDismiss || native
		e.removeAfterClose = e.removeAfterClose || remove
		return true
	}
	_, capable := e.surface.(DismissInterceptor)
	if e.surface != nil && capable && e.presented && !e.reduced && (e.props.menuMotion == menuMotionNone || e.menu.Animated()) && !e.props.SystemStyle && !e.spec.SystemPopover {
		e.closing, e.nativeDismiss, e.removeAfterClose = true, native, remove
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

func (h *Host) releaseSurface(e *entry) {
	e.generation++
	surface := e.surface
	e.surface = nil
	e.presented, e.initialFocusHandled = false, false
	e.openPainted = false
	e.closing, e.nativeDismiss, e.removeAfterClose = false, false, false
	if surface != nil {
		if interceptor, ok := surface.(DismissInterceptor); ok {
			interceptor.SetDismissHandler(nil)
		}
		surface.Close()
	}
}
func (h *Host) closeEntry(e *entry) {
	if e.surface != nil {
		e.restoreFocus()
	}
	h.discardEntry(e)
}

func (e *entry) restoreFocus() {
	if e.props.NonFocusable || e.props.NoFocusRestore {
		return
	}
	parent := e.parent.Value()
	if parent == nil {
		return
	}
	target := e.props.ReturnFocus
	if target == nil {
		e.anchor.Focus(parent)
		return
	}
	if !parent.Valid() {
		if bounds := target.Bounds(parent); bounds.W > 0 && bounds.H > 0 {
			target.Focus(parent)
		}
		return
	}
	// A close during the parent build may remove the destination or build it
	// later in the same frame. Check the committed parent before requesting focus.
	parent.Root().Children(func() {
		ui.Box(parent.Key(popupReturnFocusKey{e})).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if e.open != nil && *e.open {
					return
				}
				element := parent.Resolve(*target)
				if !element.Valid() || element.IsDisabled() {
					return
				}
				if bounds := element.Bounds(); bounds.W > 0 && bounds.H > 0 {
					target.Focus(parent)
				}
			})
	})
}

// An unmounted anchor has no active focus destination.
func (h *Host) discardEntry(e *entry) {
	if e.open != nil {
		*e.open = false
	}
	e.awaitedAnchor = false
	h.releaseSurface(e)
}

// Close is a programmatic dismissal. A late native OnClosed from this surface
// cannot close a later flyout with the same key.
func (h *Host) Close(key string) {
	if h == nil {
		return
	}
	if e := h.entries[key]; e != nil {
		h.beginClose(e, false, true)
		h.backend.InvalidateParent()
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
		h.closeEntry(e)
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
		e.surface.Invalidate()
	}
}
func (h *Host) IsOpen(key string) bool {
	if h == nil {
		return false
	}
	e := h.entries[key]
	return e != nil && e.surface != nil && !e.closing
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
