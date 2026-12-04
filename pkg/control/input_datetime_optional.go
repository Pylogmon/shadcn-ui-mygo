package control

import (
	"cmp"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DateTimeOptionalProps enables an empty date or time when Empty is bound.
// Clearing retains the time.Time for its calendar day, clock, and location.
// Opening the picker creates a draft. Apply publishes it, including when it
// equals the retained value. Cancel leaves both bindings unchanged.
type DateTimeOptionalProps struct {
	Empty                               *bool
	Placeholder                         string
	ApplyLabel, CancelLabel, ClearLabel string
	// AutoFocus focuses the optional field on mount. The picker opens only
	// when activated.
	AutoFocus bool
	// OnEmptyChange runs for user changes, before the accepted OnChange.
	OnEmptyChange func(bool)
}

type optionalDateTimeState struct {
	value     *time.Time
	empty     *bool
	clock     bool
	base      time.Time
	baseEmpty bool
	draft     time.Time
	open      bool
}

type optionalDateTimeAction uint8

const (
	optionalDateTimeNoAction optionalDateTimeAction = iota
	optionalDateTimeClear
	optionalDateTimeCancel
	optionalDateTimeApply
)

func optionalDateTimeInput(c *ui.Context, value *time.Time, p InputProps, handle *ui.Handle, opts DateTimeOptionalProps, onChange func(time.Time), clock bool) ui.Element {
	tokens := theme.TokensOf(c)
	placeholder, icon := dateTimePlaceholder(opts, clock), outlined.CalendarMonth
	if clock {
		icon = outlined.Schedule
	}
	p.Label = cmp.Or(p.Label, placeholder)
	p.AutoFocus = p.AutoFocus || opts.AutoFocus
	trigger := dateTimeAppearance(c, ui.ButtonBase(c), p, handle).
		Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8)
	if !trigger.IsDisabled() {
		trigger.Cursor(ui.CursorPointer)
	}
	state := ui.Local(trigger, "optional-date-time", func() optionalDateTimeState { return optionalDateTimeState{} })
	if state.value != value || state.empty != opts.Empty || state.clock != clock {
		*state = optionalDateTimeState{value: value, empty: opts.Empty, clock: clock}
	}
	same := func(a, b time.Time) bool { return a.Equal(b) && a.Location() == b.Location() }
	if trigger.IsDisabled() || state.open && (!same(state.base, *value) || state.baseEmpty != *opts.Empty) {
		state.open = false
	}
	action := optionalDateTimeNoAction
	if !trigger.IsDisabled() {
		switch {
		case !state.open && !*opts.Empty && (trigger.Shortcut(0, ui.KeyBackspace) || trigger.Shortcut(0, ui.KeyDelete)):
			action = optionalDateTimeClear
		case trigger.Clicked():
			if state.open {
				action = optionalDateTimeCancel
			} else {
				state.open, state.base, state.baseEmpty = true, *value, *opts.Empty
				state.draft = *value
				if *opts.Empty && value.IsZero() {
					now := c.Now().In(time.Local)
					y, m, d := now.Date()
					state.draft = time.Date(y, m, d, 0, 0, 0, 0, now.Location())
				}
			}
		}
	}
	if action == optionalDateTimeNoAction {
		panel := ui.PopoverBase(c, trigger, &state.open, func(panel ui.Element) {
			panel.Role(ui.RoleDialog).Label(p.Label).Margin(4, 0, 0, 0).Column().Gap(8).Padding(8).
				Background(tokens.Popover).TextColor(tokens.PopoverForeground).Border(1, tokens.Border).Radius(tokens.RadiusMD()).Transition(motion.Popup(c))
			if clock {
				panel.Focusable().AutoFocus()
				ui.TimeInput(c, &state.draft).Label(p.Label)
			} else {
				ui.Calendar(c, &state.draft).AutoFocus()
			}
			ui.Row(c).Gap(4).Justify(ui.End).Wrap().Children(func() {
				if !*opts.Empty && Button(c.Key("clear"), cmp.Or(opts.ClearLabel, "Clear"), ButtonProps{Variant: Ghost, Size: Small}).Clicked() {
					action = optionalDateTimeClear
				}
				if Button(c.Key("cancel"), cmp.Or(opts.CancelLabel, "Cancel"), ButtonProps{Variant: Outline, Size: Small}).Clicked() {
					action = optionalDateTimeCancel
				}
				if Button(c.Key("apply"), cmp.Or(opts.ApplyLabel, "Apply"), ButtonProps{Size: Small}).Clicked() {
					action = optionalDateTimeApply
				}
			})
		})
		if panel.Valid() {
			trigger.Controls(panel)
			if panel.Dismissed() || state.open && panel.FocusLeft() && !panel.FocusWithin() && !trigger.FocusWithin() {
				state.open, action = false, optionalDateTimeNoAction
				if panel.Dismissed() && !panel.PressedOutside() {
					trigger.Focus()
				}
			}
		}
	}
	if action != optionalDateTimeNoAction {
		state.open = false
		trigger.Focus()
		previous, wasEmpty := *value, *opts.Empty
		switch action {
		case optionalDateTimeClear:
			*opts.Empty = true
		case optionalDateTimeApply:
			*opts.Empty, *value = false, state.draft
		}
		if wasEmpty != *opts.Empty && opts.OnEmptyChange != nil {
			opts.OnEmptyChange(*opts.Empty)
		}
		if action == optionalDateTimeApply && *opts.Empty && same(*value, state.draft) {
			*value = previous
		}
		changed := !*opts.Empty && (wasEmpty || !same(*value, previous))
		if changed && onChange != nil {
			onChange(*value)
		}
		if changed || wasEmpty != *opts.Empty {
			trigger.SetChanged()
		}
		c.Invalidate()
	}
	text, color := placeholder, tokens.MutedForeground
	if !*opts.Empty {
		text, color = formatDateTimeInput(c, *value, clock), tokens.Foreground
		trigger.Value(text)
	}
	trigger.Expanded(state.open).Children(func() {
		ui.Text(c, text).SingleLine().MinWidth(0).TextColor(color).FontFeatures("tnum").AccessHidden(true)
		ui.Icon(c, icon()).Size(16, 16).Shrink(0).TextColor(tokens.MutedForeground).AccessHidden(true)
	})
	return trigger
}

type readOnlyDateTimeKey uint64
type readOnlyDateTimeIdentity struct{}

func readOnlyDateTimeInput(c *ui.Context, value time.Time, p InputProps, handle *ui.Handle, opts DateTimeOptionalProps, clock bool) ui.Element {
	label := "Date"
	if clock {
		label = "Time"
	}
	text := ""
	if opts.Empty != nil {
		p.Placeholder = dateTimePlaceholder(opts, clock)
		p.AutoFocus = p.AutoFocus || opts.AutoFocus
	}
	p.Label = cmp.Or(p.Label, label)
	if opts.Empty == nil || !*opts.Empty {
		text = formatDateTimeInput(c, value, clock)
	}
	// Derive a separate identity from a child of the caller's scope. Reading
	// the child's ID leaves the wrapper free to take its read-only key before
	// it builds the editor, so the editable picker's old state can unmount.
	root := ui.Box(c).FillWidth().MinWidth(0)
	var identity uint64
	root.Children(func() {
		identity = ui.Box(c.Key(readOnlyDateTimeIdentity{})).Hidden(true).ID()
	})
	root.Key(readOnlyDateTimeKey(identity))
	var field ui.Element
	root.Children(func() {
		field = dateTimeAppearance(c, ui.TextInputBase(c, &text).FontFeatures("tnum"), p, handle)
	})
	return field
}

func dateTimePlaceholder(opts DateTimeOptionalProps, clock bool) string {
	if clock {
		return cmp.Or(opts.Placeholder, "Select time")
	}
	return cmp.Or(opts.Placeholder, "Select date")
}

func formatDateTimeInput(c *ui.Context, value time.Time, clock bool) string {
	region := c.Region()
	if region.HourCycle != 12 && region.HourCycle != 24 {
		region = i18n.RegionFor(c.Locale())
		region.Locale = ""
	}
	format := i18n.DateOptions{Skeleton: "yMd"}
	if clock {
		format = i18n.DateOptions{Skeleton: "jmm", HourCycle: region.HourCycle}
		if region.HourCycle == 24 {
			format.Skeleton = "HHmm"
		}
	}
	return i18n.FormatDate(region.FormatLocale(c.Locale()), value, format)
}
