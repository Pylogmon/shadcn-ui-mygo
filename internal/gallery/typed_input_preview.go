package gallery

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// The Gallery owns this model across page changes. The optional picker is a
// value-only application service; nil selects the real operating-system dialog.
type typedInputPreviewState struct {
	ready               bool
	amount              *ui.Signal[float64]
	date                *ui.Signal[time.Time]
	draft               display.DatePickerInputState
	calendar            *ui.Signal[string]
	paths               *ui.Signal[[]string]
	fileError, feedback *ui.Signal[string]
	saved               *ui.Signal[string]
	picker              control.FilePicker
}

func bookingDateText(date time.Time) string { return date.Format("January 02, 2006") }

func (p *typedInputPreviewState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	signalField(&p.amount).Set(125.50)
	signalField(&p.date).Set(time.Date(2026, 11, 10, 15, 30, 0, 0, time.Local))
	signalField(&p.calendar).Set("gregorian")
	p.draft = *display.NewDatePickerInputState(bookingDateText(p.date.Peek()), p.date.Peek())
}

func (p *typedInputPreviewState) restoreDateDraft() {
	{
		next0, next1, next2 := bookingDateText(signalField(&p.date).Get()), signalField(&p.date).Get(), ""
		signalField(&p.draft.Text).Set(next0)
		signalField(&p.draft.Month).Set(next1)
		signalField(&p.draft.Error).Set(next2)
	}
}

func (p *typedInputPreviewState) parseDate(text string) (time.Time, error) {
	for _, layout := range []string{"January 02, 2006", "2006-01-02"} {
		day, err := time.ParseInLocation(layout, strings.TrimSpace(text), signalField(&p.date).Get().Location())
		if err == nil {
			h, m, s := signalField(&p.date).Get().Clock()
			return time.Date(day.Year(), day.Month(), day.Day(), h, m, s, signalField(&p.date).Get().Nanosecond(), signalField(&p.date).Get().Location()), nil
		}
	}
	return time.Time{}, fmt.Errorf("Use November 12, 2026 or 2026-11-12.")
}

func (p *typedInputPreviewState) summary() string {
	return fmt.Sprintf("$%.2f · %s · %d attachment(s)", signalField(&p.amount).Get(), signalField(&p.date).Get().Format("2006-01-02 15:04 MST"), len(signalField(&p.paths).Get()))
}

func (p *typedInputPreviewState) view(window *mygo.Window) {

	p.initialize()
	t := theme.TokensOf()
	display.Card(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(18)).Children(func() {
			display.Typography(tr("Plan a booking"), display.H3)
			ui.Text(tr("Set a budget and departure, attach an itinerary, then save your booking.")).Style(style.TextColor(t.MutedForeground))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(24), style.Align(style.Start)).Children(func() {
				ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(260), style.Gap(16)).Children(func() {
					control.Field(control.FieldProps{Label: tr("Booking amount"), Description: tr("USD; use the arrow keys to adjust by 0.50.")}, func() ui.Element {
						return control.InputGroup(control.InputGroupProps{Prefix: "$", Suffix: "USD"}, func() ui.Element {
							minimum := float64(0)
							return control.NumberInput(signalField(&p.amount), control.NumberInputProps{Min: &minimum, Step: .5, OnSubmit: func(float64) {
								signalField(&p.feedback).Set(fmt.Sprintf("Budget updated to $%.2f.", signalField(&p.amount).Get()))
							}})
						})
					})
					control.Field(control.FieldProps{Label: tr("Booking date")}, func() ui.Element {
						return control.DateInput(signalField(&p.date), control.DateInputProps{OnChange: func(time.Time) {
							p.restoreDateDraft()
							signalField(&p.feedback).Set("Departure date updated.")
						}})
					})
					control.Field(control.FieldProps{Label: tr("Booking time"), Description: tr("Uses your local hour format.")}, func() ui.Element {
						return control.TimeInput(signalField(&p.date), control.TimeInputProps{OnChange: func(time.Time) {
							p.restoreDateDraft()
							signalField(&p.feedback).Set("Departure time updated.")
						}})
					})
					control.Field(control.FieldProps{Label: tr("Booking attachment"), Description: tr("Choose documents from your computer."), ErrorSource: signalField(&p.fileError).Get}, func() ui.Element {
						return control.FileInput(signalField(&p.paths), control.FileInputProps{
							Parent: window, Picker: p.picker, Title: tr("Attach booking documents"), ChooseLabel: "Choose documents", Multiple: true,
							Filters: []mygo.FileFilter{{Name: "Documents", Extensions: []string{"txt", "pdf", "csv"}}},
							OnChange: func(paths []string) {
								signalField(&p.fileError).Set("")
								signalField(&p.feedback).Set(fmt.Sprintf("Attached %d document(s).", len(paths)))
							},
							OnError: func(error) {
								signalField(&p.fileError).Set("The documents could not be selected. Try again.")
								signalField(&p.feedback).Set(signalField(&p.fileError).Peek())
							},
						})
					})
				})
				ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(260), style.Gap(16)).Children(func() {
					control.Field(control.FieldProps{Label: tr("Departure calendar"), Description: tr("Choose how the popup displays the same departure date.")}, func() ui.Element {
						return control.NativeSelect(signalField(&p.calendar), control.SelectProps{Options: localizedOptions([]control.Option{{Value: "gregorian", Label: "Gregorian"}, {Value: "persian", Label: "Persian / Jalali"}})})
					})
					control.Field(control.FieldProps{Label: tr("Departure query"), Description: tr("Type an exact date or press ArrowDown to browse."), ErrorSource: p.draft.Error.Get}, func() ui.Element {
						calendar := func() display.CalendarProps {
							system := display.CalendarGregorian
							if signalField(&p.calendar).Get() == "persian" {
								system = display.CalendarPersian
							}
							return display.CalendarProps{System: system, Location: signalField(&p.date).Get().Location()}
						}
						return display.DatePickerInput(signalField(&p.date), &p.draft, display.DatePickerInputProps{
							Input: control.InputProps{Placeholder: "2026-11-12", OnSubmit: func(string) {
								if p.draft.Error.Get() == "" {
									signalField(&p.feedback).Set("Departure date confirmed.")
								}
							}},
							TriggerLabel: "Choose departure date", CalendarSource: calendar, Parse: p.parseDate, Format: bookingDateText,
							OnChange: func(time.Time) { signalField(&p.feedback).Set("Departure date updated.") },
						}).Root
					})
					control.Button(tr("Restore departure"), control.ButtonProps{Variant: control.Outline, DisabledSource: func() bool {
						return p.draft.Text.Get() == bookingDateText(signalField(&p.date).Get()) && p.draft.Error.Get() == ""
					}}).OnClick(func() {
						p.restoreDateDraft()
						signalField(&p.draft.Open).Set(false)
						signalField(&p.feedback).Set("Restored the accepted departure date.")
					})
					ui.Text(func() string {
						value := signalField(&p.date).Get()
						day, err := display.PersianDateOf(value)
						if err != nil {
							return ""
						}
						return fmt.Sprintf("Departure: %s\nJalali: %04d/%02d/%02d", value.Format("2006-01-02 15:04 MST"), day.Year, day.Month, day.Day)
					}).Style(style.TextColor(t.MutedForeground))
				})
			})
			current, documents, savedLabel := tr("Current booking: "), tr("Documents: "), tr("Booking saved: ")
			ui.Text(func() string { return current + p.summary() }).Style(style.FontWeight(500))
			paths := signalField(&p.paths)
			ui.Show(func() bool { return len(paths.Get()) > 0 }, func() {
				ui.Text(func() string {
					sources := paths.Get()
					names := make([]string, len(sources))
					for i, path := range sources {
						names[i] = filepath.Base(path)
					}
					return documents + strings.Join(names, ", ")
				}).Style(style.TextColor(t.MutedForeground))
			})
			saved := signalField(&p.saved)
			control.Button(tr("Save booking"), control.ButtonProps{DisabledSource: func() bool { return p.draft.Error.Get() != "" }}).OnClick(func() {
				saved.Set(p.summary())
				signalField(&p.feedback).Set("Booking saved.")
			})
			ui.Show(func() bool { return saved.Get() != "" }, func() {
				ui.Text(func() string { return savedLabel + saved.Get() }).Role(ui.RoleStatus)
			})
			recipeStatus(signalField(&p.feedback).Get, ui.RoleStatus)
		})
	}).Key("booking-inputs").Role(ui.RoleGroup).Label(tr("Booking planner"))
}
