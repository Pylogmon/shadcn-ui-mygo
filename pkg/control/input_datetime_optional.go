package control

import (
	"cmp"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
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
	Empty                               *ui.Signal[bool]
	Placeholder                         string
	ApplyLabel, CancelLabel, ClearLabel string
	// AutoFocus focuses the optional field on mount. The picker opens only
	// when activated.
	AutoFocus bool
	// OnEmptyChange runs for user changes, before the accepted OnChange.
	OnEmptyChange func(bool)
}

func optionalDateTimeInput(value *ui.Signal[time.Time], p InputProps, handle *ui.Element, opts DateTimeOptionalProps, onChange func(time.Time), clock bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	placeholder, icon := dateTimePlaceholder(opts, clock), outlined.CalendarMonth
	if clock {
		icon = outlined.Schedule
	}
	p.Label = cmp.Or(p.Label, placeholder)
	p.AutoFocus = p.AutoFocus || opts.AutoFocus
	trigger := dateTimeAppearance(ui.ButtonBase(), p, handle).Role(ui.RolePopUpButton).HasPopup(ui.PopupDialog).
		Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer))
	open := ui.NewSignal(false)
	draft := ui.NewSignal(value.Peek())
	type current struct {
		value time.Time
		empty bool
	}
	read := func() current { return current{value.Get(), opts.Empty.Get()} }
	ui.Watch(read, func(_, _ current) {
		if open.Peek() {
			open.Set(false)
		}
	})
	trigger.OnClick(func() {
		if open.Peek() {
			open.Set(false)
			return
		}
		start := value.Peek()
		if opts.Empty.Peek() && start.IsZero() {
			now := c.Now().In(time.Local)
			y, m, d := now.Date()
			start = time.Date(y, m, d, 0, 0, 0, 0, now.Location())
		}
		draft.Set(start)
		open.Set(true)
	})
	finish := func(apply, clear bool) {
		before := read()
		open.Set(false)
		if clear {
			opts.Empty.Set(true)
		}
		if apply {
			value.Set(draft.Peek())
			opts.Empty.Set(false)
		}
		if before.empty != opts.Empty.Peek() && opts.OnEmptyChange != nil {
			opts.OnEmptyChange(opts.Empty.Peek())
		}
		if apply && opts.Empty.Peek() && value.Peek() == draft.Peek() {
			value.Set(before.value)
		}
		after := read()
		changed := !after.empty && (before.empty || before.value != after.value)
		if changed && onChange != nil {
			onChange(after.value)
		}
		if changed || before.empty != after.empty {
			trigger.SetChanged()
		}
		trigger.Focus()
	}
	trigger.OnKey(func(key ui.KeyEvent) bool {
		if key.Mods != 0 || open.Peek() || opts.Empty.Peek() || key.Key != ui.KeyDelete && key.Key != ui.KeyBackspace {
			return false
		}
		finish(false, true)
		return true
	})
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		trigger.Controls(panel)
		panel.Role(ui.RoleDialog).Label(p.Label).Style(s.Direction(s.Vertical), s.Gap(8), s.Padding(8),
			s.Background(tokens.Popover), s.TextColor(tokens.PopoverForeground), s.BorderWidth(1),
			s.BorderColor(tokens.Border), s.Radius(tokens.RadiusMD()), motion.Popup()).
			OnFocusLeave(func() {
				if !trigger.Focused() {
					open.Set(false)
				}
			})
		if clock {
			panel.Focusable().AutoFocus()
			ui.TimeInput(draft).Label(p.Label)
		} else {
			ui.Calendar(draft).AutoFocus()
		}
		ui.Row().Style(s.Gap(4), s.Justify(s.End), s.Wrap(true)).Children(func() {
			ui.Show(func() bool { return !opts.Empty.Get() }, func() {
				Button(cmp.Or(opts.ClearLabel, "Clear"), ButtonProps{Variant: Ghost, Size: Small}).OnClick(func() { finish(false, true) })
			})
			Button(cmp.Or(opts.CancelLabel, "Cancel"), ButtonProps{Variant: Outline, Size: Small}).OnClick(func() { finish(false, false) })
			Button(cmp.Or(opts.ApplyLabel, "Apply"), ButtonProps{Size: Small}).OnClick(func() { finish(true, false) })
		})
	}, ui.Placement{Side: ui.SideBottom, Offset: 4})
	valueText := func() string {
		if opts.Empty.Get() {
			return ""
		}
		return formatDateTimeInput(c, value.Get(), clock)
	}
	trigger.Value(valueText).Children(func() {
		ui.Text(func() string { return cmp.Or(valueText(), placeholder) }).
			Style(s.SingleLine(true), s.MinWidth(0), s.TextColor(tokens.Foreground),
				s.When(opts.Empty.Get, s.TextColor(tokens.MutedForeground)), s.FontFeatures("tnum")).AccessHidden(true)
		ui.Icon(icon()).Style(s.Width(16), s.Height(16), s.NoShrink(true), s.TextColor(tokens.MutedForeground)).AccessHidden(true)
	})
	return trigger
}

func readOnlyDateTimeInput(value *ui.Signal[time.Time], p InputProps, handle *ui.Element, opts DateTimeOptionalProps, clock bool) ui.Element {
	c := ui.Current()
	label := "Date"
	if clock {
		label = "Time"
	}
	if opts.Empty != nil {
		p.Placeholder = dateTimePlaceholder(opts, clock)
		p.AutoFocus = p.AutoFocus || opts.AutoFocus
	}
	p.Label = cmp.Or(p.Label, label)
	text := func() string {
		if opts.Empty != nil && opts.Empty.Get() {
			return ""
		}
		return formatDateTimeInput(c, value.Get(), clock)
	}
	formatted := ui.NewSignal(ui.Untrack(text))
	ui.Watch(text, func(next, _ string) { formatted.Set(next) })
	editor := ui.TextInputBase(formatted).ReadOnly(true).Placeholder(p.Placeholder)
	return dateTimeAppearance(editor.Element.Style(s.FontFeatures("tnum")), p, handle)
}

func dateTimePlaceholder(opts DateTimeOptionalProps, clock bool) string {
	if clock {
		return cmp.Or(opts.Placeholder, "Select time")
	}
	return cmp.Or(opts.Placeholder, "Select date")
}

func formatDateTimeInput(c *ui.Context, value time.Time, clock bool) string {
	region := c.Region().Get()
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
