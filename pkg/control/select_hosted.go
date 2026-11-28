package control

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// HostedTrigger builds the parent half of a window-owned Select. A native
// dismissal is processed here with the current OnOpenChange handler.
// The second result tells the child to start from the end on an Up opening.
func (b *SelectScope) HostedTrigger(c *ui.Context, p SelectTriggerProps, placeholder string, render func(*ui.Context, SelectValueView), dismiss bool) (ui.Element, bool) {
	f := b.f
	f.check()
	if dismiss {
		f.intents = append(f.intents, selectIntent{kind: "open", reason: "outside-press"})
	}
	var content func(SelectValueView)
	if render != nil {
		content = func(v SelectValueView) { render(c, v) }
	}
	s, state := f.s, f.state
	trigger := b.Trigger(c, p, func() {
		b.Value(c, SelectValueProps{Placeholder: placeholder}, content)
	}).HandleInput(func(ev ui.InputEvent) bool {
		// Without a coordinate bridge, wait for the completed click before
		// opening a separate window that can take focus from the trigger.
		return s.triggerInput(ev, state.Open, false)
	})
	if trigger.IsDisabled() || f.p.ReadOnly {
		f.state.Open, f.s.open = false, false
	}
	return trigger, f.s.openDirection < 0
}

// HostedOpenedByTouch reports the opening gesture for the current flyout.
// Call after HostedTrigger to choose placement and interaction in the child.
func (b *SelectScope) HostedOpenedByTouch() bool {
	b.f.check()
	return b.f.s.open && b.f.s.touch
}

// ObserveHostedValue reports the measured trigger and value boxes in the
// parent's content coordinates. The callback runs during the current paint.
func (b *SelectScope) ObserveHostedValue(observe func(trigger, value ui.Rect)) {
	f := b.f
	f.check()
	trigger, value := f.trigger, f.value
	value.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		observe(trigger.Bounds(), value.Bounds())
	})
}

// SelectHostedPointer carries a captured trigger gesture between window
// builds. Point uses the receiving window's layout coordinates.
type SelectHostedPointer struct {
	Point                    ui.Point
	Moved, Dragged, Released bool
	Canceled, Held           bool
}

// CaptureHostedPointer enables mouse-down opening on a parent that can show
// the list without activating it. Call after HostedTrigger during the build.
func (b *SelectScope) CaptureHostedPointer() (SelectHostedPointer, bool) {
	f := b.f
	f.check()
	s, state := f.s, f.state
	// The child can close the shared model before the parent rebuilds.
	f.trigger.HandleInput(func(ev ui.InputEvent) bool { return s.triggerInput(ev, state.Open, true) })
	press := f.s.mousePress
	if !press.opening || f.trigger.IsDisabled() || !f.s.enabled {
		return SelectHostedPointer{}, false
	}
	x, y := f.trigger.LocalToWindow(press.x, press.y)
	return SelectHostedPointer{
		Point: ui.Point{X: x, Y: y}, Moved: press.moved, Dragged: press.dragged,
		Released: press.released, Canceled: press.canceled, Held: press.held,
	}, true
}

// CancelHostedOpen cancels a captured opening gesture from the parent build.
func (b *SelectScope) CancelHostedOpen() {
	b.f.check()
	b.f.setOpen(false, "cancel-open")
}

// SelectHostedListProps configures a list rendered in a separate window. The
// window owns popup placement and visibility. MaxHeight must be positive.
type SelectHostedListProps struct {
	Label       string
	Trigger     SelectTriggerProps
	FontSize    float32
	MaxHeight   float32
	OpenFromEnd bool
	// OpenedByTouch keeps pointer hover scroll controls out of a tap-opened list.
	OpenedByTouch bool
	OnTab         func(backward bool)
	ItemContent   func(*ui.Context, Option)
	// Pointer carries a parent-captured gesture into the current child build.
	Pointer *SelectHostedPointer
	// Position consumes the measured local boxes and returns the desired Y
	// scroll offset. Returning ScrollY preserves manual scroll.
	Position func(SelectListGeometry) float32
}

// SelectListGeometry uses the child content's layout coordinates.
type SelectListGeometry struct {
	Value, Row, Viewport ui.Rect
	ScrollY, MaxScrollY  float32
	// OpeningValue follows the opening row by key. If that row disappears,
	// the current active row becomes the new horizontal reference.
	OpeningValue ui.Rect
}

// HostedList builds the standard Select groups, options and scroll controls
// without an in-window overlay. Build it in a Root in the child Context.
func (b *SelectScope) HostedList(c *ui.Context, p SelectHostedListProps) ui.Element {
	f := b.f
	f.check()
	s := f.s
	s.hosted = true
	s.enabled = s.enabled && !p.Trigger.Disabled
	f.resolveInput()
	s.touch = p.OpenedByTouch && s.open
	if p.Pointer != nil && !p.Pointer.Canceled && (p.Pointer.Moved || p.Pointer.Released) {
		f.hostedPointer = p.Pointer
	}
	f.onTab = p.OnTab
	if s.opening {
		s.openDirection = 1
		if p.OpenFromEnd {
			s.openDirection = -1
		}
	}
	menu := theme.MenuOf(c)
	font := p.FontSize
	if font <= 0 || !finiteNumber(float64(font)) {
		font = p.Trigger.FontSize
	}
	f.contentFontSize = theme.ControlFontSize(c, selectReferenceFont(f.style, p.Trigger.Size), font)
	f.content.MaxHeight = max(1, p.MaxHeight-2)
	panel := ui.Themed(c, menu.Theme()).FillWidth().MinWidth(0).MaxHeight(p.MaxHeight).Clip().FontSize(f.contentFontSize).Role(ui.RoleGroup).
		Focusable().TabStop(false).IgnoreInput(!s.open).AccessHidden(!s.open)
	f.style.Panel(c, panel, menu, false)
	panel.HandleInput(s.input)
	f.panel = panel
	f.inContent = true
	panel.Children(func() { b.optionList(c, p.Label, p.ItemContent) })
	f.inContent = false
	f.measurePanel = func() { f.observeGeometry(c, ui.Element{}, c.Direction(), p.Position) }
	return panel
}
