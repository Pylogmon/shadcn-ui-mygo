package desktop

import (
	"errors"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DatePickerProps configures the paired independent-window date pickers.
// The native pair uses a native Popover container and a platform-themed Go
// calendar; MyGo does not expose a system date-grid widget. Calendar rules are
// identical in both styles.
type DatePickerProps struct {
	Placeholder, Label, Format string
	// FormatDate optionally localizes the trigger's selected dates. It takes
	// precedence over the Go Format layout.
	FormatDate func(time.Time) string
	// BuildTrigger optionally builds the real parent-window button.
	BuildTrigger   func(func() string) ui.Element
	Disabled       bool
	DisabledSource func() bool
	Calendar       display.CalendarProps
	// CalendarSource supplies the live geometry and constraints for the calendar.
	// Its Month can be a caller-owned signal.
	CalendarSource func() display.CalendarProps
	ShowTime       bool
	TimeLabel      string
	Presets        []display.DatePreset
	RangePresets   []display.DateRangePreset
	// Popup controls the independent window. Structural calendar options and
	// controlled values refresh automatically; increment Popup.Revision when
	// mutable matcher/renderer closures change without structural data changes.
	Popup PopoverProps
	// Confirm defers publication until Apply. ShowTime implies Confirm so a
	// date can be chosen and its time edited before the window closes.
	Confirm                 bool
	ApplyLabel, CancelLabel string
	// KeepOpenOnSelect leaves an immediately published selection open. Apply
	// and Cancel always close a confirming picker.
	KeepOpenOnSelect bool
	// LiveRange publishes the first endpoint as well as complete ranges when
	// KeepOpenOnSelect is enabled and the picker does not require confirmation.
	LiveRange bool
	// Footer receives the CHILD context. Calendar.Footer is deliberately
	// rejected because a zero-argument callback may retain a parent frame.
	Footer        func()
	OnChange      func(time.Time)
	OnRangeChange func(display.DateRange)
	OnCancel      func()
}

// DatePicker mounts a calendar in an independent styled window. The host
// must be bound when the trigger is built.
func DatePicker(h *Host, key string, date *ui.Signal[time.Time], p DatePickerProps) (ui.Element, error) {
	return datePicker(h, key, date, nil, p, false)
}

// NativeDatePicker uses the child window's platform theme.
func NativeDatePicker(h *Host, key string, date *ui.Signal[time.Time], p DatePickerProps) (ui.Element, error) {
	return datePicker(h, key, date, nil, p, true)
}

func DateRangePicker(h *Host, key string, dates *ui.Signal[display.DateRange], p DatePickerProps) (ui.Element, error) {
	return datePicker(h, key, nil, dates, p, false)
}

func NativeDateRangePicker(h *Host, key string, dates *ui.Signal[display.DateRange], p DatePickerProps) (ui.Element, error) {
	return datePicker(h, key, nil, dates, p, true)
}

func datePicker(host *Host, key string, date *ui.Signal[time.Time], dates *ui.Signal[display.DateRange], p DatePickerProps, native bool) (ui.Element, error) {
	if key == "" || date == nil && dates == nil {
		return ui.Element{}, errors.New("desktop: date picker needs a key and selection signal")
	}
	host = resolveHost(host)
	c := ui.Current()
	var selection *time.Time
	var selectionRange *display.DateRange
	if date != nil {
		value := date.Peek()
		selection = &value
	} else {
		value := dates.Peek()
		selectionRange = &value
	}
	calendar := ui.NewMemoFunc(func() *display.CalendarProps {
		config := p.Calendar
		if p.CalendarSource != nil {
			config = p.CalendarSource()
		}
		if p.Popup.RevisionSource != nil {
			p.Popup.RevisionSource()
		}
		config.Location = pickerLocation(config, selection, selectionRange)
		return &config
	}, nil)
	if calendar.Peek().Footer != nil {
		return ui.Element{}, errors.New("desktop: set DatePickerProps.Footer for child window content")
	}
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	text := func() string {
		if date != nil {
			value := date.Get()
			return pickerText(&value, nil, p, calendar.Get().Location)
		}
		next := dates.Get()
		return pickerText(nil, &next, p, calendar.Get().Location)
	}
	label := func() string {
		if p.Label != "" {
			return p.Label
		}
		return text()
	}
	var anchor ui.Element
	switch {
	case p.BuildTrigger != nil:
		anchor = p.BuildTrigger(text)
	case native:
		anchor = ui.Button("").Children(func() { ui.Text(text).Style(style.NoWrap(true), style.MaxLines(1)) })
	default:
		anchor = ui.ButtonBase()
		control.StyleButtonSurface(anchor, anchor, control.ButtonProps{Variant: control.Outline})
		anchor.Children(func() { ui.Text(text) })
	}
	if !anchor.Valid() {
		return anchor, errors.New("desktop: date picker trigger must return a mounted button")
	}
	open := ui.NewSignal(false)
	if p.Disabled || p.DisabledSource != nil {
		anchor.Disabled(disabled)
	}
	anchor.Label(label).Value(text).HasPopup(ui.PopupDialog).Expanded(open)
	if host == nil || host.backend == nil {
		return anchor, errors.New("desktop: date picker requires a parent-bound Host")
	}
	popup := p.Popup
	popup.ManualTrigger, popup.FitContent = true, true
	if popup.Label == "" {
		popup.Label = p.Label
	}
	if popup.Width == 0 {
		popup.Width = 300
		if dates != nil {
			popup.Width = 600
		}
	}
	if popup.ContentPadding == nil {
		padding := float32(4)
		popup.ContentPadding = &padding
	}
	restoreFocus := func() {
		if popup.NoFocusRestore || popup.NonFocusable || disabled() {
			return
		}
		target := anchor
		if popup.ReturnFocus != nil {
			target = *popup.ReturnFocus
		}
		if target.Valid() {
			target.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	confirm := p.Confirm || p.ShowTime
	committed, canceled := false, false
	var opening uint64
	reportCancel := func() {
		if !committed && !canceled {
			canceled = true
			if p.OnCancel != nil {
				p.OnCancel()
			}
		}
	}
	cancel := func() {
		reportCancel()
		open.Set(false)
		restoreFocus()
	}
	if p.DisabledSource != nil {
		ui.Watch(disabled, func(off, _ bool) {
			if off && open.Peek() {
				cancel()
			}
		})
	}
	anchor.OnClick(func() {
		if disabled() {
			return
		}
		if open.Peek() {
			cancel()
			return
		}
		committed, canceled = false, false
		opening++
		open.Set(true)
	})
	dismiss := popup.OnDismiss
	popup.OnDismiss = func() {
		session := opening
		c.Post(func() {
			if opening == session && !open.Peek() {
				reportCancel()
			}
			if dismiss != nil {
				dismiss()
			}
		})
	}
	content := func() {
		session := opening
		build := func() {
			draft := datePickerDraft{
				day: ui.NewSignal(time.Time{}), span: ui.NewSignal(display.DateRange{}),
				month: ui.NewSignal(time.Time{}), endpointTimes: ui.NewSignal(display.DateRange{}),
			}
			initialized := false
			followDate := func(value time.Time) {
				if initialized && !value.IsZero() && calendar.Get().Month == nil {
					draft.month.Set(value)
				}
				initialized = true
			}
			if date != nil {
				ui.Watch(date.Get, func(value, _ time.Time) {
					draft.previousDay = value
					draft.day.Set(value)
					followDate(value)
				})
			} else {
				ui.Watch(dates.Get, func(value, _ display.DateRange) {
					draft.previousSpan = value
					draft.span.Set(value)
					draft.endpointTimes.Set(value)
					followDate(value.From)
				})
			}
			commit := func() {
				single, r := draft.day.Peek(), draft.span.Peek()
				c.Post(func() {
					if opening != session || !open.Peek() || !anchor.Valid() || disabled() {
						return
					}
					config := calendar.Get()
					rangeProps := p
					rangeProps.Calendar = *config
					if date != nil && !pickerValidDate(single, *config, config.Location) ||
						dates != nil && !pickerRangePublishable(r, rangeProps, config.Location) {
						return
					}
					committed = true
					if !p.KeepOpenOnSelect || confirm {
						open.Set(false)
						restoreFocus()
					}
					changed := false
					if date != nil && !pickerEqual(date.Peek(), single) {
						date.Set(single)
						changed = true
						if p.OnChange != nil {
							p.OnChange(single)
						}
					} else if dates != nil && !pickerRangeEqual(dates.Peek(), r) {
						dates.Set(r)
						changed = true
						if p.OnRangeChange != nil {
							p.OnRangeChange(r)
						}
					}
					if changed {
						anchor.SetChanged()
					}
				})
			}
			datePickerContent(&draft, p, calendar.Get, dates != nil, native, commit, func() {
				c.Post(func() {
					if session == opening && open.Peek() {
						cancel()
					}
				})
			})
		}
		if native {
			theme.NativeScope().Style(style.Background(style.Transparent)).Children(build)
		} else {
			build()
		}
	}
	if native {
		return anchor, NativePopover(host, key, anchor, open, popup, content)
	}
	return anchor, Popover(host, key, anchor, open, popup, content)
}

type datePickerDraft struct {
	day, month          *ui.Signal[time.Time]
	span, endpointTimes *ui.Signal[display.DateRange]
	previousDay         time.Time
	previousSpan        display.DateRange
}

func datePickerContent(state *datePickerDraft, p DatePickerProps, calendar func() *display.CalendarProps, rangeMode, native bool, commit, cancel func()) {
	draft, times, clocks := state.day, state.span, state.endpointTimes
	c := ui.Current()
	confirm := p.Confirm || p.ShowTime
	button := func(text string, disabled func() bool, primary bool) ui.Element {
		var e ui.Element
		if native {
			e = ui.Button(text)
		} else {
			variant := control.Ghost
			if primary {
				variant = control.Default
			}
			e = control.Button(text, control.ButtonProps{Variant: variant, Size: control.Small})
		}
		return e.Disabled(disabled)
	}
	enabled := func() bool { return false }
	var previousGrid ui.Element
	keepClocks := func(value display.DateRange) {
		clocks.Update(func(previous display.DateRange) display.DateRange {
			if !value.From.IsZero() {
				previous.From = value.From
			}
			if !value.To.IsZero() {
				previous.To = value.To
			}
			return previous
		})
	}
	loc := func() *time.Location { return calendar().Location }
	ui.Column().Style(style.Gap(8)).Children(func() {
		if rangeMode && len(p.RangePresets) > 0 {
			ui.Row().Style(style.Gap(4), style.Wrap(true), style.Padding(4)).Children(func() {
				for i, preset := range p.RangePresets {
					value := func() display.DateRange {
						return display.DateRange{From: pickerIn(preset.Range.From, loc()), To: pickerIn(preset.Range.To, loc())}
					}
					button(preset.Label, func() bool { return preset.Disabled || !pickerValidRange(value(), *calendar(), loc()) }, false).Key(i).OnClick(func() {
						next := value()
						times.Set(next)
						state.previousSpan = next
						keepClocks(next)
						if !confirm {
							commit()
						}
					})
				}
			})
		} else if !rangeMode && len(p.Presets) > 0 {
			ui.Row().Style(style.Gap(4), style.Wrap(true), style.Padding(4)).Children(func() {
				for i, preset := range p.Presets {
					value := func() time.Time { return pickerWithDay(draft.Get(), preset.Date, loc()) }
					button(preset.Label, func() bool {
						return preset.Disabled || preset.Date.IsZero() || !pickerValidDate(value(), *calendar(), loc())
					}, false).Key(i).OnClick(func() {
						next := value()
						draft.Set(next)
						state.previousDay = next
						if !confirm {
							commit()
						}
					})
				}
			})
		}
		ui.DynamicOn(calendar, func(config *display.CalendarProps) {
			props := *config
			props.Browse = true
			props.AutoFocus = !previousGrid.Valid() || previousGrid.FocusWithin()
			props.Footer = p.Footer
			if props.Month == nil {
				props.Month = state.month
			}
			if native && props.CaptionSelect == nil {
				props.CaptionSelect = control.NativeSelect
			}
			if rangeMode && props.NumberOfMonths <= 0 {
				props.NumberOfMonths = 2
			}
			var grid ui.Element
			if rangeMode {
				grid = display.CalendarRange(times, props).OnChange(func() {
					next := times.Peek()
					if p.ShowTime {
						each := clocks.Peek()
						next.From = pickerWithDay(each.From, next.From, loc())
						next.To = pickerWithDay(each.To, next.To, loc())
					}
					if !pickerValidDraftRange(next, props, loc()) {
						times.Set(state.previousSpan)
						return
					}
					times.Set(next)
					state.previousSpan = next
					keepClocks(next)
					rangeProps := p
					rangeProps.Calendar = props
					if !confirm && pickerRangePublishable(next, rangeProps, loc()) {
						commit()
					}
				})
			} else {
				grid = display.CalendarWith(draft, props).OnChange(func() {
					value := draft.Peek()
					if !pickerValidDate(value, props, loc()) {
						draft.Set(state.previousDay)
						return
					}
					state.previousDay = value
					if !confirm {
						commit()
					}
				})
			}
			previousGrid = grid
			if native {
				grid.Style(style.When(c.Vibrancy().Get, style.Background(style.Transparent)))
			}
		})

		if p.ShowTime {
			ui.Row().Style(style.Gap(12), style.Padding(8)).Children(func() {
				if !rangeMode {
					label := p.TimeLabel
					if label == "" {
						label = "Time"
					}
					pickerTime(draft.Get, label, calendar, loc, func(value time.Time) bool {
						state.previousDay = value
						draft.Set(value)
						return true
					})
					return
				}
				for i, label := range []string{"Start time", "End time"} {
					read := func() time.Time {
						if i == 0 {
							return times.Get().From
						}
						return times.Get().To
					}
					pickerTime(read, label, calendar, loc, func(value time.Time) bool {
						next := times.Peek()
						if i == 0 {
							next.From = value
						} else {
							next.To = value
						}
						if !pickerValidDraftRange(next, *calendar(), loc()) {
							return false
						}
						times.Set(next)
						state.previousSpan = next
						keepClocks(next)
						return true
					})
				}
			})
		}
		if confirm {
			ui.Row().Style(style.Gap(8), style.Padding(8), style.Justify(style.End)).Children(func() {
				cancelText, applyText := p.CancelLabel, p.ApplyLabel
				if cancelText == "" {
					cancelText = "Cancel"
				}
				if applyText == "" {
					applyText = "Apply"
				}
				button(cancelText, enabled, false).OnClick(cancel)
				button(applyText, func() bool {
					if rangeMode {
						return !pickerValidRange(times.Get(), *calendar(), loc())
					}
					return !pickerValidDate(draft.Get(), *calendar(), loc())
				}, true).OnClick(commit)
			})
		}
	})
}

func pickerTime(read func() time.Time, label string, p func() *display.CalendarProps, loc func() *time.Location, accept func(time.Time) bool) {
	c := ui.Current()
	ui.Column().Style(style.Gap(4)).Children(func() {
		ui.Text(label).Style(style.FontSize(12))
		clock := ui.NewSignal(read())
		ui.Watch(read, func(value, _ time.Time) {
			if value.IsZero() {
				value = c.Now().In(loc())
			}
			clock.Set(value)
		})
		ui.TimeInput(clock).Label(label).Disabled(func() bool { return read().IsZero() }).OnChange(func() {
			next := clock.Peek()
			if !pickerValidDate(next, *p(), loc()) || !accept(next) {
				clock.Set(read())
			}
		})
	})
}

func pickerText(date *time.Time, dates *display.DateRange, p DatePickerProps, loc *time.Location) string {
	format := p.Format
	if format == "" {
		format = "Jan 2, 2006"
	}
	formatDate := p.FormatDate
	if formatDate == nil {
		formatDate = func(value time.Time) string { return value.Format(format) }
	}
	text := p.Placeholder
	if dates != nil {
		if text == "" {
			text = "Pick a date range"
		}
		if !dates.From.IsZero() {
			text = formatDate(dates.From.In(loc))
			if !dates.To.IsZero() {
				text += " – " + formatDate(dates.To.In(loc))
			}
		}
	} else {
		if text == "" {
			text = "Pick a date"
		}
		if !date.IsZero() {
			text = formatDate(date.In(loc))
		}
	}
	return text
}

func pickerRangePublishable(value display.DateRange, p DatePickerProps, loc *time.Location) bool {
	if p.LiveRange && p.KeepOpenOnSelect && !p.Confirm && !p.ShowTime {
		return pickerValidDraftRange(value, p.Calendar, loc)
	}
	return pickerValidRange(value, p.Calendar, loc)
}
func pickerLocation(p display.CalendarProps, date *time.Time, dates *display.DateRange) *time.Location {
	if p.Location != nil {
		return p.Location
	}
	if date != nil && !date.IsZero() {
		return date.Location()
	}
	if dates != nil && !dates.From.IsZero() {
		return dates.From.Location()
	}
	return time.Local
}
func pickerIn(date time.Time, loc *time.Location) time.Time {
	if date.IsZero() {
		return date
	}
	return date.In(loc)
}
func pickerWithDay(clock, day time.Time, loc *time.Location) time.Time {
	if day.IsZero() {
		return day
	}
	clock, day = pickerIn(clock, loc), day.In(loc)
	h, m, s := clock.Clock()
	return time.Date(day.Year(), day.Month(), day.Day(), h, m, s, clock.Nanosecond(), loc)
}
func pickerCivil(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
func pickerAllowed(date time.Time, p display.CalendarProps, loc *time.Location) bool {
	if date.IsZero() {
		return false
	}
	date = date.In(loc)
	day := pickerCivil(date)
	return (p.MinDate.IsZero() || !day.Before(pickerCivil(p.MinDate.In(loc)))) &&
		(p.MaxDate.IsZero() || !day.After(pickerCivil(p.MaxDate.In(loc)))) &&
		(p.Disabled == nil || !p.Disabled(date)) && (p.Hidden == nil || !p.Hidden(date))
}
func pickerValidDate(date time.Time, p display.CalendarProps, loc *time.Location) bool {
	if date.IsZero() {
		return !p.Required
	}
	return pickerAllowed(date, p, loc)
}
func pickerValidDraftRange(value display.DateRange, p display.CalendarProps, loc *time.Location) bool {
	if value.From.IsZero() {
		return value.To.IsZero() && !p.Required
	}
	if !pickerAllowed(value.From, p, loc) {
		return false
	}
	if value.To.IsZero() {
		return true
	}
	return pickerValidRange(value, p, loc)
}
func pickerValidRange(value display.DateRange, p display.CalendarProps, loc *time.Location) bool {
	if value.From.IsZero() || value.To.IsZero() || !pickerAllowed(value.From, p, loc) || !pickerAllowed(value.To, p, loc) {
		return false
	}
	from, to := value.From.In(loc), value.To.In(loc)
	if to.Before(from) {
		return false
	}
	nights := int((pickerCivil(to).Unix() - pickerCivil(from).Unix()) / 86400)
	if nights < max(0, p.Min) || p.Max > 0 && nights > p.Max {
		return false
	}
	if p.ExcludeDisabled {
		for day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc); !pickerCivil(day).After(pickerCivil(to)); day = day.AddDate(0, 0, 1) {
			if p.Disabled != nil && p.Disabled(day) {
				return false
			}
		}
	}
	return true
}
func pickerEqual(a, b time.Time) bool {
	return a.Equal(b) && (a.IsZero() || a.Location() == b.Location())
}
func pickerRangeEqual(a, b display.DateRange) bool {
	return pickerEqual(a.From, b.From) && pickerEqual(a.To, b.To)
}
