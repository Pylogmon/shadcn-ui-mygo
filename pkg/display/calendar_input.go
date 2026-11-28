package display

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DatePickerInputState is application-owned text, displayed month and open
// state. Initialize Text explicitly, as in the fixed controlled-input recipes.
// Keep its address stable while mounted. Error records the last parse attempt;
// invalid text preserves the caller's last valid date and displayed month.
type DatePickerInputState struct {
	Text  string
	Month time.Time
	Open  bool
	Error string
}

// DateParser is supplied by the application. The kit does not infer a language,
// evaluate JavaScript Date strings or embed a natural-language parser. The
// returned time keeps the parser's instant, location and wall-clock fields.
type DateParser func(string) (time.Time, error)

type DatePickerInputProps struct {
	Input        control.InputProps
	Calendar     CalendarProps
	Parse        DateParser
	Format       func(time.Time) string
	TriggerLabel string
	// Nil uses the fixed editable recipe's bottom-end placement, 10-DIP gap
	// and -8-DIP alignment offset. The natural-language recipe uses 8 and 0.
	SideOffset, AlignOffset *float32
	// RenderPopup optionally hosts the calendar in a separate context. Return
	// a live panel for same-window rendering or an empty Element for a flyout.
	RenderPopup func(*ui.Context, ui.Element, DatePickerInputPopup) ui.Element
	// OnChange runs in the current build only after an accepted date changes.
	OnChange func(time.Time)
}

// DatePickerInputPopup describes the calendar passed to a custom popup host.
type DatePickerInputPopup struct {
	Open                    *bool
	Label                   string
	SideOffset, AlignOffset float32
	// Content builds the calendar in the context supplied by the host.
	Content func(*ui.Context)
}

type DatePickerInputParts struct {
	Root, Editor, Trigger, Popup ui.Element
	// ValueChanged distinguishes a date publication from raw editing. Root's
	// native Changed also reports raw text edits through the InputGroup.
	ValueChanged bool
}

type dateInputMountKey struct{ state *DatePickerInputState }

type dateInputPopupAction uint8

const (
	dateInputPopupUnchanged dateInputPopupAction = iota
	dateInputPopupOpen
	dateInputPopupClose
)

type dateInputRuntime struct {
	editor, trigger       ui.Handle
	popupAction           dateInputPopupAction
	escapeWhileClosed     bool
	enabled, composing    bool
	marked, commitPending bool
	nativeMarkedSeen      bool
	parsed, closed        bool
	lastText              string
	pending               bool
	pendingDate           time.Time
}

func (s *dateInputRuntime) Close() error { *s = dateInputRuntime{closed: true}; return nil }
func (s *dateInputRuntime) input(open bool, event ui.InputEvent) bool {
	if !s.enabled || event.Kind != ui.InputKeyDown {
		return false
	}
	if event.Key == ui.KeyTab && event.Mods&^ui.Shift == 0 && s.popupAction == dateInputPopupOpen {
		s.popupAction = dateInputPopupUnchanged
		return false
	}
	if event.Mods != 0 || s.marked || s.composing && !s.commitPending {
		return false
	}
	switch event.Key {
	case ui.KeyDown:
		s.popupAction = dateInputPopupOpen
		return true
	case ui.KeyEscape:
		if open || s.popupAction == dateInputPopupOpen {
			s.popupAction = dateInputPopupClose
			return true
		}
		s.escapeWhileClosed = true
	}
	return false
}
func (s *dateInputRuntime) observe(event ui.InputEvent) {
	switch event.Kind {
	case ui.InputCompose:
		s.marked = event.Text != ""
		if !s.marked {
			s.commitPending = true
		}
	case ui.InputText:
		s.marked, s.commitPending = false, true
	}
}

// DatePickerInput composes a real native editor and CalendarWith. Parsing is a
// current-build application callback; no Context, Element or callback is saved
// in its mounted runtime. Editor remains mounted while browsing the popup, so
// native selection, undo and Field/OnSubmit integration remain available.
func DatePickerInput(c *ui.Context, date *time.Time, state *DatePickerInputState, p DatePickerInputProps) DatePickerInputParts {
	if date == nil || state == nil || p.Parse == nil {
		panic("display.DatePickerInput: date, state and Parse are required")
	}
	mount := ui.Box(c).Key(dateInputMountKey{state}).Absolute().Size(0, 0).AccessHidden(true).IgnoreInput(true)
	runtime := ui.Local(mount, "date-picker-input", func() dateInputRuntime { return dateInputRuntime{} })
	runtime.enabled = !p.Input.Disabled && !p.Input.ReadOnly
	if !runtime.enabled {
		state.Open = false
	}
	system := p.Calendar.System
	model := modelFor(system)
	format := p.Format
	if format == nil {
		locale := p.Calendar.Locale
		if locale == "" {
			locale = c.Locale()
		}
		format = func(value time.Time) string {
			if value.IsZero() {
				return ""
			}
			if system == CalendarPersian {
				return model.label(locale, value, false)
			}
			return value.Format("January 02, 2006")
		}
	}
	triggerLabel := p.TriggerLabel
	if triggerLabel == "" {
		triggerLabel = "Select date"
	}
	parts := DatePickerInputParts{}
	inputProps := p.Input
	inputProps.Invalid = inputProps.Invalid || state.Error != ""
	parts.Root = control.InputGroup(c, control.InputGroupProps{Disabled: p.Input.Disabled, Invalid: inputProps.Invalid, InlineEnd: func() {
		parts.Trigger = control.InputGroupButton(c, "", control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Label: triggerLabel, Icon: outlined.CalendarMonth(), Disabled: !runtime.enabled}).Bind(&runtime.trigger).HasPopup(ui.PopupDialog).Expanded(state.Open)
		if parts.Trigger.Clicked() {
			state.Open = !state.Open
		}
	}}, func() ui.Element {
		parts.Editor = control.Input(c, &state.Text, inputProps).Bind(&runtime.editor).HandleInput(func(event ui.InputEvent) bool {
			return runtime.input(state.Open, event)
		})
		return parts.Editor
	})
	// Observe the ancestor, preserving control.Input's own native composition/
	// submit observer. Preedit can temporarily delete a selected span before
	// the native editor exposes Composing; the observed marker covers that pass.
	parts.Root.ObserveInput(runtime.observe)
	publishPending := func() {
		if runtime.pending {
			value := runtime.pendingDate
			runtime.pending = false
			parts.ValueChanged = true
			parts.Trigger.Focus()
			if p.OnChange != nil {
				p.OnChange(value)
			}
		}
	}
	publishPending()
	nativeComposing := parts.Editor.Composing()
	if nativeComposing {
		runtime.nativeMarkedSeen = true
	}
	// Native Enter may finish a marked range without a separate InputText.
	// The initial deletion pass is masked until native marked state was seen.
	if runtime.marked && runtime.nativeMarkedSeen && !nativeComposing {
		runtime.marked = false
		runtime.commitPending = true
	}
	composing := runtime.marked || nativeComposing
	committed := !composing && (parts.Editor.Changed() || runtime.composing || runtime.commitPending)
	if committed && (!runtime.parsed || state.Text != runtime.lastText || runtime.composing) {
		runtime.lastText, runtime.parsed = state.Text, true
		parsed, err := p.Parse(state.Text)
		if err == nil && !parsed.IsZero() && unselectableDate(parsed, p.Calendar) {
			err = fmt.Errorf("Date is not available")
		}
		previousError := state.Error
		state.Error = ""
		if err != nil {
			state.Error = err.Error()
		} else {
			changed := !pickerInputEqual(*date, parsed)
			parts.ValueChanged = parts.ValueChanged || changed
			*date = parsed
			if !parsed.IsZero() {
				state.Month = parsed
			}
			if changed && p.OnChange != nil {
				p.OnChange(parsed)
			}
		}
		if previousError != state.Error {
			c.Invalidate()
		}
	}
	runtime.composing = composing
	if !composing {
		runtime.commitPending = false
		runtime.nativeMarkedSeen = false
	}
	parts.Editor.Invalid(p.Input.Invalid || state.Error != "")
	action, escapeWhileClosed := runtime.popupAction, runtime.escapeWhileClosed
	runtime.popupAction, runtime.escapeWhileClosed = dateInputPopupUnchanged, false
	switch action {
	case dateInputPopupOpen:
		if runtime.enabled && !composing && parts.Editor.Focused() {
			if escapeWhileClosed && !state.Open {
				// Let enclosing controls handle their Escape while the
				// calendar is still closed, then honor the later Down.
				runtime.popupAction = dateInputPopupOpen
				c.Invalidate()
			} else {
				state.Open = true
			}
		}
	case dateInputPopupClose:
		if state.Open {
			state.Open = false
			parts.Trigger.Focus()
		}
	}
	gap, offset := float32(10), float32(-8)
	if p.SideOffset != nil {
		gap = *p.SideOffset
	}
	if p.AlignOffset != nil {
		offset = *p.AlignOffset
	}
	if c.Direction() == ui.RightToLeft {
		offset = -offset
	}
	calendar := p.Calendar
	calendar.Month = &state.Month
	calendar.Browse, calendar.AutoFocus = true, true
	popup := DatePickerInputPopup{Open: &state.Open, Label: triggerLabel + " calendar", SideOffset: gap, AlignOffset: offset, Content: func(child *ui.Context) {
		working := *date
		if CalendarWith(child, &working, calendar).Changed() && state.Open && !runtime.closed {
			runtime.pending, runtime.pendingDate = !pickerInputEqual(*date, working), working
			*date = working
			state.Text, state.Error = format(working), ""
			runtime.lastText, runtime.parsed = state.Text, true
			state.Open = false
		}
	}}
	if p.RenderPopup != nil {
		parts.Popup = p.RenderPopup(c, parts.Trigger, popup)
	} else {
		t := theme.TokensOf(c)
		parts.Popup = ui.PopoverBase(c, parts.Trigger, popup.Open, func(panel ui.Element) {
			panel.Role(ui.RoleDialog).Label(popup.Label).AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Left(offset).Margin(gap, 0, 0, 0).Background(t.Popover).TextColor(t.PopoverForeground).Border(1, t.Border).Radius(t.RadiusMD()).Transition(motion.Popup(c))
			panel.Children(func() { popup.Content(c) })
		})
	}
	publishPending()
	if parts.Popup.Valid() {
		parts.Trigger.Controls(parts.Popup)
		if parts.Popup.Dismissed() && !parts.Popup.PressedOutside() {
			parts.Trigger.Focus()
		}
		if state.Open && parts.Popup.FocusLeft() && !parts.Popup.FocusWithin() && !parts.Trigger.FocusWithin() {
			state.Open = false
			c.Invalidate()
		}
	}
	parts.Trigger.Expanded(state.Open)
	if parts.Editor.Changed() || parts.ValueChanged {
		parts.Root.SetChanged()
	}
	return parts
}

func pickerInputEqual(a, b time.Time) bool { return a.Equal(b) && a.Location() == b.Location() }
