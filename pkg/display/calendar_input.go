package display

import (
	"errors"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DatePickerInputState holds the editable text, displayed month and popup
// state. Invalid text preserves the last valid date and displayed month.
type DatePickerInputState struct {
	Text  *ui.Signal[string]
	Month *ui.Signal[time.Time]
	Open  *ui.Signal[bool]
	Error *ui.Signal[string]
}

func NewDatePickerInputState(text string, month time.Time) *DatePickerInputState {
	return &DatePickerInputState{
		Text: ui.NewSignal(text), Month: ui.NewSignal(month),
		Open: ui.NewSignal(false), Error: ui.NewSignal(""),
	}
}

// DateParser is supplied by the application and controls the instant,
// location and wall-clock fields returned for the edited text.
type DateParser func(string) (time.Time, error)

type DatePickerInputProps struct {
	Input    control.InputProps
	Calendar CalendarProps
	// CalendarSource supplies the configuration when the calendar opens.
	CalendarSource func() CalendarProps
	Parse          DateParser
	Format         func(time.Time) string
	TriggerLabel   string
	// Nil uses a bottom-end placement, 10-DIP gap and -8-DIP alignment offset.
	SideOffset, AlignOffset *float32
	// RenderPopup optionally hosts the calendar in a separate context.
	RenderPopup func(ui.Element, DatePickerInputPopup)
	// OnChange runs after an accepted date changes.
	OnChange func(time.Time)
}

// DatePickerInputPopup describes the calendar passed to a custom popup host.
type DatePickerInputPopup struct {
	Open                    *ui.Signal[bool]
	Label                   string
	SideOffset, AlignOffset float32
	// Content builds the calendar in the context supplied by the host.
	Content func()
}

type DatePickerInputParts struct {
	Root, Editor, Trigger ui.Element
}

// DatePickerInput composes a native editor and calendar. Raw text edits are
// reported by Root's OnChange and accepted dates through the props' OnChange.
func DatePickerInput(date *ui.Signal[time.Time], state *DatePickerInputState, p DatePickerInputProps) DatePickerInputParts {
	c := ui.Current()
	if date == nil || state == nil || state.Text == nil || state.Open == nil || state.Month == nil || state.Error == nil || p.Parse == nil {
		panic("display.DatePickerInput: date, initialized state and Parse are required")
	}
	enabled := !p.Input.Disabled && !p.Input.ReadOnly
	if !enabled && state.Open.Peek() {
		ui.Watch(state.Open.Get, func(value, _ bool) {
			if value {
				state.Open.Set(false)
			}
		})
	}
	format := p.Format
	if format == nil {
		locale := p.Calendar.Locale
		if locale == "" {
			locale = c.Locale()
		}
		model := modelFor(p.Calendar.System)
		format = func(value time.Time) string {
			if value.IsZero() {
				return ""
			}
			if p.Calendar.System == CalendarPersian {
				return model.label(locale, value, false)
			}
			return value.Format("January 02, 2006")
		}
	}
	triggerLabel := p.TriggerLabel
	if triggerLabel == "" {
		triggerLabel = "Select date"
	}
	publish := func(value time.Time) {
		changed := !pickerInputEqual(date.Peek(), value)
		date.Set(value)
		if changed && p.OnChange != nil {
			p.OnChange(value)
		}
	}
	parts := DatePickerInputParts{}
	input := p.Input
	invalid := func() bool {
		return p.Input.Invalid || p.Input.InvalidSource != nil && p.Input.InvalidSource() || state.Error.Get() != ""
	}
	input.InvalidSource = invalid
	input.OnTextKey = func(key ui.TextKey) bool {
		if p.Input.OnTextKey != nil && p.Input.OnTextKey(key) {
			return true
		}
		if !enabled || key.Mods != 0 {
			return false
		}
		switch key.Key {
		case ui.KeyDown:
			state.Open.Set(true)
			return true
		case ui.KeyEscape:
			if state.Open.Peek() {
				state.Open.Set(false)
				parts.Trigger.Focus()
				return true
			}
		}
		return false
	}
	composing := false
	input.OnChange = func(text string) {
		if p.Input.OnChange != nil {
			p.Input.OnChange(text)
		}
		if !composing {
			value, err := p.Parse(text)
			if err == nil && !value.IsZero() && unselectableDate(value, p.Calendar) {
				err = errors.New("Date is not available")
			}
			if err != nil {
				state.Error.Set(err.Error())
			} else {
				state.Error.Set("")
				if !value.IsZero() {
					state.Month.Set(value)
				}
				publish(value)
			}
		}
		parts.Root.SetChanged()
	}
	parts.Root = control.InputGroup(control.InputGroupProps{Disabled: p.Input.Disabled, Invalid: p.Input.Invalid, InlineEnd: func() {
		parts.Trigger = control.InputGroupButton("", control.ButtonProps{
			Variant: control.Ghost, Size: control.IconExtraSmall, Label: triggerLabel,
			Icon: outlined.CalendarMonth(), Disabled: !enabled,
		}).HasPopup(ui.PopupDialog).Expanded(state.Open).OnClick(func() {
			state.Open.Update(func(value bool) bool { return !value })
		})
	}}, func() ui.Element {
		parts.Editor = control.Input(state.Text, input).Invalid(invalid)
		return parts.Editor
	})
	parts.Root.ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputCompose:
			composing = event.Text != ""
		case ui.InputText:
			composing = false
		}
	})
	t := ui.Untrack(theme.TokensOf)
	parts.Root.Invalid(invalid).Style(style.When(invalid, style.BorderColor(t.Destructive)))
	gap, offset := float32(10), float32(-8)
	if p.SideOffset != nil {
		gap = *p.SideOffset
	}
	if p.AlignOffset != nil {
		offset = *p.AlignOffset
	}
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		offset = -offset
	}
	mounted := true
	ui.OnCleanup(func() { mounted = false })
	popup := DatePickerInputPopup{Open: state.Open, Label: triggerLabel + " calendar", SideOffset: gap, AlignOffset: offset, Content: func() {
		host := ui.Current()
		calendar := p.Calendar
		if p.CalendarSource != nil {
			calendar = p.CalendarSource()
		}
		calendar.Month = state.Month
		calendar.Browse, calendar.AutoFocus = true, true
		working := ui.NewSignal(date.Peek())
		CalendarWith(working, calendar).OnChange(func() {
			value := working.Peek()
			save := func() {
				if !mounted || !state.Open.Peek() {
					return
				}
				state.Text.Set(format(value))
				state.Error.Set("")
				state.Open.Set(false)
				parts.Trigger.Focus()
				publish(value)
				parts.Root.SetChanged()
			}
			if host == c {
				save()
			} else {
				c.Post(save)
			}
		})
	}}
	if p.RenderPopup != nil {
		p.RenderPopup(parts.Trigger, popup)
	} else {
		datePickerPanel(parts.Trigger, state.Open, popup.Label, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: gap}, offset, true, popup.Content)
	}
	return parts
}

func pickerInputEqual(a, b time.Time) bool { return a.Equal(b) && a.Location() == b.Location() }
