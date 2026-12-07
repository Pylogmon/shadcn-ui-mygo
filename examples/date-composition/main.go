package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/datedemo"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/fonts"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	appearance                              theme.Controller
	dark, dropdown                          *ui.Signal[bool]
	system                                  *ui.Signal[string]
	location                                *time.Location
	selected, month, exactDate, naturalDate *ui.Signal[time.Time]
	reference                               time.Time
	exact, natural                          *display.DatePickerInputState
	feedback                                *ui.Signal[string]
}

func newState() *appState {
	if err := fonts.Vazirmatn().Register(); err != nil {
		panic(err)
	}
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		panic(err)
	}
	reference := time.Date(2025, 6, 10, 14, 35, 0, 0, loc)
	selected := reference.AddDate(0, 0, 2)
	const schedule = "In 2 days"
	natural, err := datedemo.Relative(schedule, reference)
	if err != nil {
		panic(err)
	}
	return &appState{
		appearance: theme.Controller{Preset: "blue"}, system: ui.NewSignal("persian"), location: loc,
		dark: ui.NewSignal(false), dropdown: ui.NewSignal(false), feedback: ui.NewSignal(""), reference: reference,
		selected: ui.NewSignal(selected), month: ui.NewSignal(selected), exactDate: ui.NewSignal(selected), naturalDate: ui.NewSignal(natural),
		exact: display.NewDatePickerInputState(formatDate(selected), selected), natural: display.NewDatePickerInputState(schedule, natural),
	}
}
func formatDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}
	return date.Format("January 02, 2006")
}
func (s *appState) parseExact(text string) (time.Time, error) {
	if value, err := datedemo.Exact(text, s.location); err == nil {
		return value, nil
	}
	return time.Time{}, fmt.Errorf("Use June 12, 2025 or 2025-06-12.")
}

func (s *appState) parseRelative(text string) (time.Time, error) {
	if value, err := datedemo.Relative(text, s.reference); err == nil {
		return value, nil
	}
	return time.Time{}, fmt.Errorf("Try tomorrow, next week, in 2 days, or an exact date.")
}
func (s *appState) describe(date time.Time) string {
	if date.IsZero() {
		return "No date selected"
	}
	p, err := display.PersianDateOf(date)
	if err != nil {
		return date.Format(time.RFC3339)
	}
	return fmt.Sprintf("%s · Jalali %04d/%02d/%02d", date.Format("2006-01-02 15:04 MST"), p.Year, p.Month, p.Day)
}
func (s *appState) view() {
	ui.DynamicOn(s.dark.Get, s.render)
}
func (s *appState) render(dark bool) {
	s.appearance.Mode = theme.LightMode
	if dark {
		s.appearance.Mode = theme.DarkMode
	}
	s.appearance.Apply()
	t := theme.TokensOf()
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(t.Background)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1000), style.Margin(0, style.AutoMargin, 0, style.AutoMargin), style.Padding(24), style.Gap(20)).Children(func() {
			display.Typography("Calendar and editable dates", display.H2)
			ui.Text("A Persian month model and application-defined date parsers share real dates and local time.").Style(style.TextColor(t.MutedForeground))
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				control.Switch(s.dark, control.SwitchProps{Label: "Dark appearance"})
				control.NativeSelect(s.system, control.SelectProps{Label: "Calendar model", Options: []control.Option{{Value: "persian", Label: "Persian / Jalali"}, {Value: "gregorian", Label: "Gregorian"}}}).Style(style.Width(200))
				control.Switch(s.dropdown, control.SwitchProps{Label: "Month and year menus"})
			})
			display.Card(func() {
				ui.Column().Style(style.Gap(16)).Children(func() {
					display.Typography("One instant, two civil calendars", display.H3)
					ui.Row().Style(style.Wrap(true), style.Gap(28), style.Align(style.Start)).Children(func() {
						type calendarSettings struct {
							system   string
							dropdown bool
						}
						ui.DynamicOn(func() calendarSettings { return calendarSettings{s.system.Get(), s.dropdown.Get()} }, func(config calendarSettings) {
							props := display.CalendarProps{Label: "Civil calendar", Location: s.location, Month: s.month, Browse: true, WeekBoundaryKeys: true}
							if config.system == "persian" {
								props.System = display.CalendarPersian
							}
							if config.dropdown {
								props.Caption = display.CalendarCaptionDropdown
								props.StartMonth = time.Date(2020, 1, 1, 0, 0, 0, 0, s.location)
								props.EndMonth = time.Date(2030, 12, 1, 0, 0, 0, 0, s.location)
							}
							roles := theme.FontsOf()
							if config.system == "persian" {
								roles.Body, roles.Heading = fonts.Vazirmatn().Family(), theme.FontInherit
							}
							theme.FontScope(roles).Style(style.Direction(style.Vertical), style.NoShrink(true)).Children(func() {
								display.CalendarWith(s.selected, props)
							})
						})
						ui.Column().Style(style.Gap(10), style.MaxWidth(440)).Children(func() {
							ui.Text("Selected date").Style(style.FontWeight(500))
							ui.Text(func() string { return s.describe(s.selected.Get()) }).Role(ui.RoleStatus)
							ui.Text("Changing the calendar or browsing a month keeps the selected instant. Choosing a day keeps its local clock.").Style(style.TextColor(t.MutedForeground))
						})
					})
				})
			})
			display.Card(func() {
				ui.Column().Style(style.Gap(16)).Children(func() {
					display.Typography("Editable date recipes", display.H3)
					ui.Row().Style(style.Wrap(true), style.Gap(28), style.Align(style.Start)).Children(func() {
						ui.Column().Style(style.Width(390), style.Gap(8)).Children(func() {
							control.Field(control.FieldProps{Label: "Subscription date", Description: "Type June 12, 2025 or 2025-06-12; ArrowDown opens the calendar."}, func() ui.Element {
								return display.DatePickerInput(s.exactDate, s.exact, display.DatePickerInputProps{Input: control.InputProps{Label: "Subscription query", Placeholder: "June 01, 2025"}, TriggerLabel: "Choose subscription date", Calendar: display.CalendarProps{Location: s.location, WeekBoundaryKeys: true}, Parse: s.parseExact, Format: formatDate, OnChange: func(date time.Time) { s.feedback.Set("Subscription: " + s.describe(date)) }}).Root
							})
							ui.DynamicOn(s.exact.Error.Get, func(message string) { control.FieldError(control.FieldErrorProps{Errors: []string{message}}) })
							ui.Text(func() string { return s.describe(s.exactDate.Get()) }).Style(style.TextColor(t.MutedForeground))
						})
						ui.Column().Style(style.Width(390), style.Gap(8)).Children(func() {
							gap, offset := float32(8), float32(0)
							control.Field(control.FieldProps{Label: "Schedule date", Description: "Try tomorrow, next week or in 2 days. Relative dates use June 10, 2025."}, func() ui.Element {
								return display.DatePickerInput(s.naturalDate, s.natural, display.DatePickerInputProps{Input: control.InputProps{Label: "Schedule query", Placeholder: "Tomorrow or next week"}, TriggerLabel: "Choose schedule date", Calendar: display.CalendarProps{Location: s.location, Caption: display.CalendarCaptionDropdown, WeekBoundaryKeys: true}, SideOffset: &gap, AlignOffset: &offset, Parse: s.parseRelative, Format: formatDate, OnChange: func(date time.Time) { s.feedback.Set("Schedule: " + s.describe(date)) }}).Root
							})
							ui.DynamicOn(s.natural.Error.Get, func(message string) { control.FieldError(control.FieldErrorProps{Errors: []string{message}}) })
							ui.Text(func() string { return s.describe(s.naturalDate.Get()) }).Style(style.TextColor(t.MutedForeground))
						})
					})
					ui.Text(s.feedback).Role(ui.RoleStatus)
				})
			})
		})
	})
}
func main() {
	snapshot := flag.String("snapshot", "", "write a native PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use dark appearance")
	open := flag.Bool("open", false, "show the editable-date calendar")
	flag.Parse()
	s := newState()
	s.dark.Set(*dark)
	s.exact.Open.Set(*open)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(f, ui.Render(func() { c := ui.Current(); c.DisableAnimations(); s.view() }, 1000, 1000, 1))
		closeErr := f.Close()
		if err != nil {
			log.Fatal(err)
		}
		if closeErr != nil {
			log.Fatal(closeErr)
		}
		return
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Calendar and editable dates", Width: 1000, Height: 1000, Content: ui.View(s.view)}).Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
