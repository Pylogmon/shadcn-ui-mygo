package desktop

import (
	"errors"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	tooltipstyle "github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// TooltipProps configures a non-interactive, pointer-transparent native Flyout.
// The default open and close delays are zero, as shadcn's TooltipProvider.
type TooltipProps struct {
	Placement mygo.Placement
	// Side and Align override the corresponding parts of the physical Placement.
	// The default placement is centered above the trigger.
	Side  TooltipSide
	Align PopupAlign
	// AlignOffset follows the signed alignment offset in PopoverProps.
	AlignOffset       float32
	AlignOffsetSource func() float32
	// Description is required by TooltipWith and NativeTooltipWith. Rich
	// visuals do not replace the trigger's assistive-technology description.
	Description string
	// DescriptionSource supplies a live description for both windows.
	DescriptionSource     func() string
	SystemStyleSource     func() bool
	Gap, MaxWidth         int
	OpenDelay, CloseDelay time.Duration
	Disabled              bool
	DisabledSource        func() bool
	// HoverOnly ignores focus when opening or retaining the visual tooltip.
	// The trigger keeps its accessible description and normal keyboard focus.
	HoverOnly       bool
	HoverOnlySource func() bool
	// AllowInactiveHover lets pointer hover show the tooltip while its owner
	// is visible but inactive, such as a floating selection toolbar.
	// Keyboard focus requires an active owner.
	AllowInactiveHover bool
	// KeepOpenOnPress leaves the tooltip active when the trigger is pressed
	// or activated. Escape and ordinary hover and focus dismissal still apply.
	KeepOpenOnPress bool
	// TrackCursorAxis follows the pointer over the trigger on the selected
	// axes. A delayed close stays at the last point. Keyboard-opened tips use
	// the trigger's bounds.
	TrackCursorAxis TooltipCursorAxis
	// Group optionally coordinates handoff and the warm delay across triggers.
	Group          *TooltipGroup
	Revision       uint64
	RevisionSource func() uint64
	// Open binds application state. DefaultOpen seeds a tooltip without a binding.
	// A directly opened tooltip uses the trigger as its anchor.
	Open        *ui.Signal[bool]
	DefaultOpen bool
	// OnOpenChange reports interaction and native dismissal. Setting Open
	// directly applies the state without reporting a user event.
	OnOpenChange func(bool)
}

// HoverCardProps configures an interactive preview in an independent window.
// Zero delays use 700 ms open / 300 ms close; negative delays mean immediate.
// A hover-opened card does not take keyboard focus. Keyboard focus on the
// trigger opens the preview. Down or Tab enters the card, and Escape closes
// it to the trigger.
type HoverCardProps struct {
	Label, Description string
	Placement          mygo.Placement
	// Side and Align override the corresponding parts of the physical Placement.
	Side  PopupSide
	Align PopupAlign
	// AlignOffset follows the signed alignment offset in PopoverProps.
	AlignOffset       float32
	AlignOffsetSource func() float32
	// Width defaults to the active style's 256 or 288 DIPs. NativeHoverCard
	// defaults to 320. MinWidth and MaxWidth let the content size the card.
	Width, Height, Gap                       int
	MinWidth, MinHeight, MaxWidth, MaxHeight int
	OpenDelay, CloseDelay                    time.Duration
	Disabled, NonInteractive                 bool
	Revision                                 uint64
	RevisionSource                           func() uint64
	SystemStyleSource                        func() bool
	// Open binds the application state to the card. DefaultOpen seeds a card
	// without a binding. An explicitly opened card stays up until dismissed
	// or until ordinary trigger/card interaction takes over.
	Open        *ui.Signal[bool]
	DefaultOpen bool
	// OnOpenChange reports interaction and native dismissal. Setting Open
	// directly applies the state without reporting a user event.
	OnOpenChange func(bool)
}

type hoverFlyoutState struct {
	open, suppressed, heldOpen bool
	surfaceOpen                *ui.Signal[bool]
	binding                    *ui.Signal[bool]
	onChange                   func(bool)
	cancelTimer                func()
	epoch                      uint64
	anchor                     ui.Element
	keyboard                   *ui.Signal[bool]
	group                      *TooltipGroup
	host                       *Host
	hot                        func() bool
	boundOpen                  func()
	returnFocus                func()
	removed                    bool
}

func newHoverFlyout(anchor ui.Element, host *Host, binding *ui.Signal[bool], defaultOpen bool, onChange func(bool)) *hoverFlyoutState {
	open := defaultOpen
	if binding != nil {
		open = binding.Peek()
	}
	s := &hoverFlyoutState{open: open, heldOpen: open, surfaceOpen: ui.NewSignal(open),
		binding: binding, onChange: onChange, anchor: anchor, keyboard: ui.NewSignal(false), host: host}
	ui.OnCleanup(func() {
		s.removed = true
		s.stopTimer()
		if s.group != nil {
			s.group.detached(s)
		}
		if binding != nil {
			binding.Set(false)
		}
	})
	if binding != nil {
		ui.Watch(binding.Get, func(on, _ bool) {
			if on == s.open {
				return
			}
			s.stopTimer()
			s.open, s.heldOpen, s.suppressed = on, on, !on
			if on && s.boundOpen != nil {
				s.boundOpen()
			}
			s.surfaceOpen.Set(on)
		})
	}
	return s
}

func (s *hoverFlyoutState) stopTimer() {
	s.epoch++
	if s.cancelTimer != nil {
		s.cancelTimer()
		s.cancelTimer = nil
	}
}

func (s *hoverFlyoutState) setOpen(open bool) {
	if s.open == open {
		return
	}
	s.open = open
	s.surfaceOpen.Set(open)
	if s.binding != nil {
		s.binding.Set(open)
	}
	if s.onChange != nil {
		s.onChange(open)
	}
	if !open && s.group != nil {
		s.group.closed(s, ui.Current().Now())
	}
}

func (s *hoverFlyoutState) dismiss() {
	s.stopTimer()
	s.suppressed, s.heldOpen = s.hot == nil || ui.Untrack(s.hot), false
	if s.keyboard.Peek() {
		s.keyboard.Set(false)
		if s.returnFocus != nil {
			s.returnFocus()
		}
	}
	s.setOpen(false)
}

func hoverArgs(key string, anchor ui.Element) error {
	if !anchor.Valid() || key == "" {
		return errors.New("desktop: hover content needs a key and mounted anchor")
	}
	return nil
}

func (s *hoverFlyoutState) ownerActive(windowActive bool) bool {
	active, known := s.host.ApplicationState()
	return windowActive && (!known || active)
}

func watchHover(s *hoverFlyoutState, hot, immediate, childActive func() bool, allowInactive bool, openDelay, closeDelay time.Duration, disabled func() bool, opening func()) {
	c := ui.Current()
	s.hot = hot
	hidden, active := c.WindowHidden(), c.WindowActive()
	type state struct{ hot, immediate, available bool }
	read := func() state {
		focused := childActive != nil && childActive()
		eligible := allowInactive || s.ownerActive(active.Get() || focused)
		return state{hot: hot(), immediate: immediate(), available: !disabled() && !hidden.Get() && eligible}
	}
	post := func(fn func()) {
		epoch := s.epoch
		c.Post(func() {
			if !s.removed && s.epoch == epoch && s.anchor.Valid() {
				fn()
			}
		})
	}
	ui.Watch(read, func(value, _ state) {
		s.stopTimer()
		if !value.available {
			if s.open {
				s.dismiss()
			}
			return
		}
		if s.suppressed {
			if value.hot {
				return
			}
			s.suppressed = false
		}
		if value.hot {
			s.heldOpen = false
			if s.open {
				return
			}
			start := func() {
				s.cancelTimer = nil
				if opening != nil {
					opening()
				}
				s.setOpen(true)
			}
			if value.immediate || openDelay <= 0 {
				post(start)
			} else {
				s.cancelTimer = c.After(openDelay, start)
			}
		} else if s.open && !s.heldOpen {
			close := func() { s.cancelTimer = nil; s.setOpen(false) }
			if closeDelay <= 0 {
				post(close)
			} else {
				s.cancelTimer = c.After(closeDelay, close)
			}
		}
	})
	ui.Show(s.surfaceOpen, func() {
		ui.Shortcut(0, ui.KeyEscape, s.dismiss)
	})
}

func hoverPointer(anchor ui.Element, onPress func(), moved func(ui.Point)) (overPointer, touchPointer func() bool) {
	c := ui.Current()
	over, touch := ui.NewSignal(false), ui.NewSignal(false)
	var touching bool
	var activeContacts int
	anchor.OnHover(func(in bool) {
		over.Set(in)
		if !in && !touching {
			touch.Set(false)
		}
	}).OnTouch(func(contact ui.Touch) {
		switch contact.Phase {
		case ui.TouchBegan:
			activeContacts++
			touching = true
			touch.Set(true)
			if onPress != nil {
				onPress()
			}
		case ui.TouchEnded, ui.TouchCanceled:
			activeContacts = max(0, activeContacts-1)
			touching = activeContacts > 0
		}
	}).ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputPointerDown:
			touching = activeContacts > 0 || event.Pointer == ui.PointerTouch
			touch.Set(touching)
			if onPress != nil {
				onPress()
			}
		case ui.InputPointerUp:
			touching = activeContacts > 0
		case ui.InputKeyDown:
			touch.Set(false)
		}
	})
	var previous ui.Point
	anchor.OnPointerMove(func(x, y float32) {
		bounds := anchor.LayoutBounds()
		point := ui.Point{X: bounds.X + x, Y: bounds.Y + y}
		if point != previous {
			previous = point
			if !touching {
				touch.Set(false)
			}
		}
		if moved != nil {
			moved(point)
		}
	})
	ui.Watch(anchor.Focused, func(focused, previously bool) {
		if previously && !focused && !touching {
			touch.Set(false)
		}
	})
	return func() bool { return c.Preferences().AnyHover() && over.Get() && !touch.Get() }, touch.Get
}

// Tooltip uses an independent native Flyout with shadcn's inverse surface.
// It never takes focus or mouse input and can extend beyond its parent window.
func Tooltip(h *Host, key string, anchor ui.Element, text string, p TooltipProps) error {
	return tooltip(h, key, anchor, text, p, false, nil)
}

// TooltipWith builds inert rich content in the independent child Context.
// Use DescriptionSource if the accessible description changes while mounted.
// The callback must never capture a parent Context or Element.
func TooltipWith(h *Host, key string, anchor ui.Element, p TooltipProps, content func()) error {
	if p.Description == "" && (p.DescriptionSource == nil || ui.Untrack(p.DescriptionSource) == "") {
		return errors.New("desktop: rich Tooltip needs an accessible Description")
	}
	return tooltip(h, key, anchor, p.Description, p, false, content)
}

// NativeTooltipWith retains the independent window's platform theme for rich
// inert visuals. Like NativeTooltip, it is not an OS tooltip-widget API.
func NativeTooltipWith(h *Host, key string, anchor ui.Element, p TooltipProps, content func()) error {
	if p.Description == "" && (p.DescriptionSource == nil || ui.Untrack(p.DescriptionSource) == "") {
		return errors.New("desktop: rich Tooltip needs an accessible Description")
	}
	return tooltip(h, key, anchor, p.Description, p, true, content)
}

// NativeTooltip uses a pointer-transparent native Flyout and its child's
// platform theme. MyGo does not expose an operating-system tooltip-widget API;
// this is deliberately a platform-themed native window, not such a widget.
func NativeTooltip(h *Host, key string, anchor ui.Element, text string, p TooltipProps) error {
	return tooltip(h, key, anchor, text, p, true, nil)
}

func tooltip(host *Host, key string, anchor ui.Element, text string, p TooltipProps, native bool, content func()) error {
	c := ui.Current()
	if err := hoverArgs(key, anchor); err != nil {
		return err
	}
	if p.TrackCursorAxis > TooltipCursorBoth {
		return errors.New("desktop: invalid Tooltip cursor tracking axis")
	}
	host = resolveHost(host)
	if host == nil || host.backend == nil {
		return errors.New("desktop: Tooltip requires a parent-bound Host")
	}
	if p.DescriptionSource == nil {
		anchor.Description(text)
	} else {
		anchor.Description(p.DescriptionSource)
		text = ui.Untrack(p.DescriptionSource)
	}
	placement, err := tooltipPlacement(p, ui.Untrack(c.Direction))
	if err != nil {
		return err
	}
	s := newHoverFlyout(anchor, host, p.Open, p.DefaultOpen, p.OnOpenChange)
	s.group = p.Group
	cursor := ui.NewSignal(tooltipCursorAnchor{})
	hover, touch := hoverPointer(anchor, func() {
		if !p.KeepOpenOnPress {
			s.dismiss()
		}
	}, func(point ui.Point) {
		if p.TrackCursorAxis != TooltipCursorNone {
			cursor.Set(tooltipCursorAnchor{axis: p.TrackCursorAxis, point: point})
		}
	})
	active := c.WindowActive()
	focus := func() bool {
		return !p.HoverOnly && (p.HoverOnlySource == nil || !p.HoverOnlySource()) && !touch() &&
			anchor.FocusVisible() && (!p.AllowInactiveHover || s.ownerActive(active.Get()))
	}
	fromPointer, instant := false, false
	label := p.DescriptionSource
	if label == nil {
		label = func() string { return text }
	}
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() || label() == "" }
	width := p.MaxWidth
	if width <= 0 {
		width = 320
	}
	width = max(32, width)
	windowWidth := width
	if !native || p.SystemStyleSource != nil {
		windowWidth += 2 * tooltipArrowInset
	}
	zero := float32(0)
	props := PopoverProps{
		Label: text, Placement: placement, Side: PopupSide(p.Side), Align: p.Align, AlignOffset: p.AlignOffset, AlignOffsetSource: p.AlignOffsetSource,
		Width: windowWidth, Height: 32, Gap: p.Gap,
		labelSource: p.DescriptionSource,
		Revision:    p.Revision, RevisionSource: p.RevisionSource,
		FitContent: true, MaxWidth: windowWidth, NonFocusable: true, Plain: true, SystemStyle: native, SystemStyleSource: p.SystemStyleSource,
		IgnoreMouseEvents: true, ShowInactive: true, tooltipSurface: true, ContentPadding: &zero,
		ContentRole: ui.RoleTooltip, ManualTrigger: true, OnDismiss: s.dismiss, NoFocusRestore: true,
		tooltipInstantOnOpen: func() bool { return instant },
		tooltipPosition: func() tooltipCursorAnchor {
			if fromPointer {
				return cursor.Get()
			}
			return tooltipCursorAnchor{}
		},
	}
	err = host.Popover(key, anchor, s.surfaceOpen, props, func() {
		styled := !native
		if p.SystemStyleSource != nil {
			// The host rebuilds the tooltip when its presentation changes.
			styled = !ui.Untrack(p.SystemStyleSource)
		}
		tooltipContent(host, key, width, styled, func() {
			if content != nil {
				content()
			} else {
				ui.Text(label).Style(style.MaxWidth(float32(width - 2*tooltipstyle.BubblePaddingX)))
			}
		})
	})
	if err != nil {
		return err
	}
	if s.open && p.Group != nil {
		p.Group.activate(host, key, s)
	}
	s.boundOpen = func() {
		fromPointer, instant = false, false
		if p.Group != nil {
			instant = p.Group.warm(host, c.Now()) && p.Group.active != s
			p.Group.activate(host, key, s)
		}
	}
	watchHover(s, func() bool { return hover() || focus() }, func() bool {
		return focus() || p.Group != nil && p.Group.warm(host, c.Now())
	}, nil, p.AllowInactiveHover, max(0, p.OpenDelay), max(0, p.CloseDelay), disabled, func() {
		fromPointer = !focus()
		if p.Group != nil {
			instant = p.Group.warm(host, c.Now()) && p.Group.active != s
			p.Group.activate(host, key, s)
		}
	})
	return nil
}

// HoverCard shows interactive shadcn content in a Flyout without stealing
// keyboard focus on hover. content must build with its child Context.
func HoverCard(h *Host, key string, anchor ui.Element, p HoverCardProps, content func()) error {
	return hoverCard(h, key, anchor, p, content, false)
}

// NativeHoverCard retains the independent child's platform theme. It uses a
// plain native Flyout shown inactive: macOS NSPopover always takes focus, so
// it is intentionally not used for a pointer-opened preview card.
func NativeHoverCard(h *Host, key string, anchor ui.Element, p HoverCardProps, content func()) error {
	return hoverCard(h, key, anchor, p, content, true)
}

func hoverCard(host *Host, key string, anchor ui.Element, p HoverCardProps, content func(), native bool) error {
	if err := hoverArgs(key, anchor); err != nil {
		return err
	}
	host = resolveHost(host)
	if host == nil || host.backend == nil {
		return errors.New("desktop: HoverCard requires a parent-bound Host")
	}
	parent := ui.Current()
	s := newHoverFlyout(anchor, host, p.Open, p.DefaultOpen, p.OnOpenChange)
	parentActive := parent.WindowActive()
	s.returnFocus = func() {
		if anchor.Focused() || !parentActive.Get() {
			anchor.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	if p.Description != "" {
		anchor.Description(p.Description)
	}
	hover, touch := hoverPointer(anchor, nil, nil)
	interactive := !p.NonInteractive
	childHover, childFocus := ui.NewSignal(false), ui.NewSignal(false)
	pendingFocus := ui.NewSignal(false)
	childActivity := ui.NewSignal(uint64(0))
	openDelay, closeDelay := p.OpenDelay, p.CloseDelay
	if openDelay == 0 {
		openDelay = 700 * time.Millisecond
	}
	if closeDelay == 0 {
		closeDelay = 300 * time.Millisecond
	}
	width, minWidth, maxWidth := p.Width, p.MinWidth, p.MaxWidth
	fitted := !native && width == 0 && minWidth == 0 && maxWidth == 0
	if width == 0 {
		width = 320
	}
	if fitted {
		width = popupstyle.Of(ui.Untrack(theme.TokensOf), popupstyle.HoverCard).HoverWidth
	} else if minWidth == 0 && maxWidth == 0 {
		minWidth, maxWidth = width, width
	}
	label := p.Label
	if label == "" {
		label = "Preview"
	}
	props := PopoverProps{
		Label: label, Placement: p.Placement, Side: p.Side, Align: p.Align, AlignOffset: p.AlignOffset, AlignOffsetSource: p.AlignOffsetSource,
		Width: width, Height: p.Height, Gap: p.Gap,
		FitContent: true, MinWidth: minWidth, MinHeight: p.MinHeight, MaxWidth: maxWidth, MaxHeight: p.MaxHeight,
		NonFocusable: !interactive, Plain: true, SystemStyle: native, ShowInactive: true, IgnoreMouseEvents: !interactive,
		ContentRole: ui.RoleNone, ManualTrigger: true, NoFocusRestore: true, OnDismiss: s.dismiss,
		onDismissAccepted: s.dismiss, Revision: p.Revision, RevisionSource: p.RevisionSource,
		SystemStyleSource: p.SystemStyleSource,
		showInactive:      func() bool { return !s.keyboard.Peek() },
	}
	if !native {
		props.appearance, props.fittedStyleWidth = popupstyle.HoverCard, fitted
	}
	err := host.Popover(key, anchor, s.surfaceOpen, props, func() {
		c := ui.Current()
		body := ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Role(ui.RoleGroup).Label(label).Disabled(!interactive)
		if interactive {
			body.Focusable().OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key == ui.KeyEscape && ev.Mods == 0 || ev.Key == ui.KeyTab && ev.Mods == ui.Shift && body.Focused() {
					parent.Post(s.dismiss)
					return true
				}
				return false
			})
			body.OnHover(func(inside bool) { parent.Post(func() { childHover.Set(inside) }) })
			active := c.WindowActive()
			ui.Watch(func() [2]bool {
				windowActive := active.Get()
				focused, known := host.FocusState(key)
				if !known {
					focused = windowActive && body.FocusWithin()
				}
				return [2]bool{windowActive, focused}
			}, func(state, _ [2]bool) {
				parent.Post(func() {
					childFocus.Set(state[1])
					if state[1] {
						pendingFocus.Set(false)
					}
					childActivity.Update(func(n uint64) uint64 { return n + 1 })
				})
			})
			hidden := c.WindowHidden()
			ui.Watch(func() bool { return s.keyboard.Get() && !hidden.Get() }, func(enter, _ bool) {
				if enter {
					body.Focus()
				}
			})
			ui.OnCleanup(func() { parent.Post(func() { childHover.Set(false); childFocus.Set(false) }) })
		}
		if content != nil {
			body.Children(content)
		}
	})
	if err != nil {
		return err
	}
	anchor.HasPopup(ui.PopupNone).Expanded(false)
	if interactive {
		anchor.OnKey(func(ev ui.KeyEvent) bool {
			if p.Disabled || ev.Mods != 0 || ev.Key != ui.KeyDown && !(ev.Key == ui.KeyTab && s.open) {
				return false
			}
			s.suppressed, s.heldOpen = false, false
			pendingFocus.Set(true)
			s.keyboard.Set(true)
			s.setOpen(true)
			if !host.Focus(key) {
				parent.Post(func() {
					if s.keyboard.Peek() && s.open {
						host.Focus(key)
					}
				})
			}
			return true
		})
	}
	ui.Watch(s.surfaceOpen.Get, func(open, _ bool) {
		if !open {
			s.keyboard.Set(false)
			pendingFocus.Set(false)
		}
	})
	keyboard := func() bool { return !touch() && anchor.FocusVisible() }
	childActive := func() bool {
		childActivity.Get()
		active, known := host.ApplicationState()
		return childFocus.Get() || known && active && pendingFocus.Get()
	}
	watchHover(s, func() bool { return hover() || keyboard() || childHover.Get() || childActive() }, keyboard,
		childActive, false, openDelay, closeDelay, func() bool { return p.Disabled }, nil)
	return nil
}
