// Run the fixed input examples using native text, calendar, time and file controls.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"net/mail"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	appearance                                                      theme.Controller
	dark                                                            *ui.Signal[bool]
	section                                                         *ui.Signal[string]
	email, username, name, password, phone, website, query, address *ui.Signal[string]
	currency, country, dialCode                                     *ui.Signal[string]
	number                                                          *ui.Signal[float64]
	date, clock                                                     *ui.Signal[time.Time]
	dateEmpty, timeEmpty                                            *ui.Signal[bool]
	paths                                                           *ui.Signal[[]string]
	status                                                          *ui.Signal[string]
	attempted                                                       *ui.Signal[bool]
	picker                                                          control.FilePicker
	window                                                          *mygo.Window
}

func newState(dark bool, section string) *appState {
	return &appState{
		appearance: theme.Controller{Preset: "neutral", Mode: theme.LightMode}, dark: ui.NewSignal(dark), section: ui.NewSignal(section),
		currency: ui.NewSignal("usd"), country: ui.NewSignal("us"), dialCode: ui.NewSignal("+1"),
		email: ui.NewSignal(""), username: ui.NewSignal(""), name: ui.NewSignal(""), password: ui.NewSignal(""),
		phone: ui.NewSignal(""), website: ui.NewSignal(""), query: ui.NewSignal(""), address: ui.NewSignal(""), status: ui.NewSignal(""),
		number: ui.NewSignal(float64(123)), date: ui.NewSignal(time.Date(2026, 11, 10, 0, 0, 0, 0, time.Local)),
		clock:     ui.NewSignal(time.Date(2026, 11, 10, 15, 30, 0, 0, time.Local)),
		dateEmpty: ui.NewSignal(true), timeEmpty: ui.NewSignal(true), attempted: ui.NewSignal(false),
		paths: ui.NewSignalFunc([]string(nil), slices.Equal),
	}
}
func emailError(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Enter your email address."
	}
	address, err := mail.ParseAddress(strings.TrimSpace(value))
	if err != nil || address.Address != strings.TrimSpace(value) {
		return "Enter a valid email address."
	}
	return ""
}
func websiteError(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "Enter a full http or https URL."
	}
	return ""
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
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(16), style.Background(t.Background), style.TextColor(t.Foreground)).Children(func() {
		display.Typography("Input examples", display.H2)
		ui.Text("Edit the fields, choose a date and time, or attach a file.").Style(style.TextColor(t.MutedForeground))
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			control.NativeSelect(s.section, control.SelectProps{Label: "Input example", Options: []control.Option{{Value: "types", Label: "Input Types"}, {Value: "states", Label: "Basic and Field states"}, {Value: "composition", Label: "With controls"}, {Value: "form", Label: "Form"}}}).Style(style.Width(230))
			control.Switch(s.dark, control.SwitchProps{Label: "Dark appearance"})
		})
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(740), style.Gap(20)).Children(func() {
				ui.DynamicOn(s.section.Get, func(section string) {
					switch section {
					case "states":
						s.states()
					case "composition":
						s.composition()
					case "form":
						s.form()
					default:
						s.types()
					}
				})
				ui.Show(func() bool { return s.status.Get() != "" }, func() { ui.Text(s.status).Role(ui.RoleStatus) })
			})
		})
	})
}
func field(label string, editor func() ui.Element) {
	control.Field(control.FieldProps{Label: label}, editor)
}

var (
	emailTraits = control.TextInputTraits{Keyboard: ui.KeyboardEmail, Autofill: ui.AutofillEmail, Capitalize: ui.CapitalizeNone}
	phoneTraits = control.TextInputTraits{Keyboard: ui.KeyboardPhone, Autofill: ui.AutofillPhone}
)

func (s *appState) types() {
	display.Typography("Input Types", display.H3)
	ui.Row().Style(style.Width(style.Fill), style.Gap(24), style.Align(style.Start)).Children(func() {
		ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(0), style.Gap(20)).Children(func() {
			field("Password", func() ui.Element {
				return control.Input(s.password, control.InputProps{Password: true, Placeholder: "Password"})
			})
			field("Phone", func() ui.Element {
				return control.Input(s.phone, control.InputProps{Placeholder: "+1 (555) 123-4567", Traits: phoneTraits})
			})
			validatedField("URL", "", func() string { return websiteError(s.website.Get()) }, func() ui.Element {
				return control.Input(s.website, control.InputProps{Placeholder: "https://example.com", Traits: control.TextInputTraits{Keyboard: ui.KeyboardURL, Capitalize: ui.CapitalizeNone}})
			})
			field("Search", func() ui.Element {
				return control.Input(s.query, control.InputProps{Search: true, Placeholder: "Search", OnSubmit: func(v string) { s.status.Set("Search: " + v) }})
			})
		})
		ui.Column().Style(style.Basis(0), style.Grow(1), style.MinWidth(0), style.Gap(20)).Children(func() {
			field("Number", func() ui.Element {
				return control.NumberInput(s.number, control.NumberInputProps{Placeholder: "123", Traits: control.TextInputTraits{Keyboard: ui.KeyboardDecimal}})
			})
			field("Date", func() ui.Element {
				return control.DateInput(s.date, control.DateInputProps{Label: "Date", Optional: control.DateTimeOptionalProps{Empty: s.dateEmpty}})
			})
			field("Time", func() ui.Element {
				return control.TimeInput(s.clock, control.TimeInputProps{Label: "Time", Optional: control.DateTimeOptionalProps{Empty: s.timeEmpty}})
			})
			control.Field(control.FieldProps{Label: "File", Description: "Choose an attachment."}, func() ui.Element {
				return control.FileInput(s.paths, control.FileInputProps{Parent: s.window, Picker: s.picker, OnError: func(error) { s.status.Set("The file could not be opened. Try again.") }})
			})
		})
	})
	control.Button("Review values", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
		date, clock := "No date", "No time"
		if !s.dateEmpty.Peek() {
			date = s.date.Peek().Format(time.DateOnly)
		}
		if !s.timeEmpty.Peek() {
			clock = s.clock.Peek().Format("15:04")
		}
		s.status.Set(fmt.Sprintf("Number %g · %s · %s · %d attachment(s)", s.number.Peek(), date, clock, len(s.paths.Peek())))
	})
}
func (s *appState) states() {
	display.Typography("Basic and Field states", display.H3)
	control.Input(s.email, control.InputProps{Label: "Basic email", Placeholder: "Email", Traits: emailTraits})
	control.Input(s.username, control.InputProps{Label: "Invalid input", Placeholder: "Error", Invalid: true})
	field("Email", func() ui.Element {
		return control.Input(s.email, control.InputProps{Placeholder: "name@example.com", Traits: emailTraits})
	})
	control.Field(control.FieldProps{Label: "Username", Description: "Choose a unique username for your account."}, func() ui.Element {
		return control.Input(s.username, control.InputProps{Placeholder: "Enter your username"})
	})
	field("Disabled email", func() ui.Element {
		return control.Input(s.email, control.InputProps{Placeholder: "Email", Disabled: true, Traits: emailTraits})
	})
	field("Scheduled date", func() ui.Element {
		return control.DateInput(s.date, control.DateInputProps{ReadOnly: true})
	})
	field("Scheduled time", func() ui.Element {
		return control.TimeInput(s.clock, control.TimeInputProps{ReadOnly: true})
	})
}
func (s *appState) composition() {
	display.Typography("With controls", display.H3)
	control.Field(control.FieldProps{Label: "Amount", Description: "Enter an amount and choose its currency."}, func() ui.Element {
		return control.InputGroup(control.InputGroupProps{Prefix: "$", InlineEnd: func() {
			control.NativeSelect(s.currency, control.SelectProps{Label: "Currency", Options: []control.Option{{Value: "usd", Label: "USD"}, {Value: "eur", Label: "EUR"}, {Value: "gbp", Label: "GBP"}}}).Style(style.Width(84))
		}}, func() ui.Element { return control.NumberInput(s.number, control.NumberInputProps{Step: .5}) })
	})
	ui.Row().Style(style.Gap(8)).Children(func() {
		control.Input(s.query, control.InputProps{Label: "Search text", Search: true, Placeholder: "Search...", OnSubmit: func(v string) { s.status.Set("Search: " + v) }})
		control.Button("Search", control.ButtonProps{}).OnClick(func() { s.status.Set("Search: " + s.query.Peek()) })
	})
	ui.Row().Style(style.Gap(8)).Children(func() {
		control.Input(s.phone, control.InputProps{Label: "Phone number", Placeholder: "(555) 123-4567", Traits: phoneTraits})
		control.NativeSelect(s.dialCode, control.SelectProps{Label: "Country code", Options: []control.Option{{Value: "+1", Label: "+1"}, {Value: "+44", Label: "+44"}, {Value: "+46", Label: "+46"}}}).Style(style.Width(90))
	})
	control.Field(control.FieldProps{Label: "Picture", Description: "Select a picture to upload."}, func() ui.Element {
		return control.FileInput(s.paths, control.FileInputProps{Picker: s.picker, Parent: s.window, Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg"}}}})
	})
}
func (s *appState) form() {
	display.Typography("Form", display.H3)
	control.FieldGroup(func() {
		nameError := func() string {
			if s.attempted.Get() && strings.TrimSpace(s.name.Get()) == "" {
				return "Enter your name."
			}
			return ""
		}
		emailErr := func() string {
			if s.attempted.Get() {
				return emailError(s.email.Get())
			}
			return ""
		}
		validatedField("Name", "", nameError, func() ui.Element {
			return control.Input(s.name, control.InputProps{Placeholder: "John Doe"})
		})
		validatedField("Email", "We'll never share your email with anyone.", emailErr, func() ui.Element {
			return control.Input(s.email, control.InputProps{Placeholder: "john@example.com", Traits: emailTraits})
		})
		ui.Row().Style(style.Gap(16)).Children(func() {
			field("Phone", func() ui.Element {
				return control.Input(s.phone, control.InputProps{Placeholder: "+1 (555) 123-4567", Traits: phoneTraits})
			})
			field("Country", func() ui.Element {
				return control.NativeSelect(s.country, control.SelectProps{Options: []control.Option{{Value: "us", Label: "United States"}, {Value: "uk", Label: "United Kingdom"}, {Value: "ca", Label: "Canada"}}})
			})
		})
		field("Address", func() ui.Element { return control.Input(s.address, control.InputProps{Placeholder: "123 Main St"}) })
		ui.Row().Style(style.Gap(8)).Children(func() {
			control.Button("Cancel", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				s.name.Set("")
				s.email.Set("")
				s.phone.Set("")
				s.address.Set("")
				s.attempted.Set(false)
				s.status.Set("Form cleared.")
			})
			control.Button("Submit", control.ButtonProps{}).OnClick(func() {
				s.attempted.Set(true)
				if nameError() != "" || emailErr() != "" {
					s.status.Set("Check the highlighted fields.")
				} else {
					s.status.Set("Submitted for " + s.name.Peek() + " · " + s.email.Peek())
				}
			})
		})
	})
}
func validatedField(label, description string, message func() string, editor func() ui.Element) {
	ui.Column().Style(style.Gap(8), style.Width(style.Fill)).Role(ui.RoleGroup).Children(func() {
		caption := control.Label(label)
		input := editor().LabelledBy(caption).Invalid(func() bool { return message() != "" })
		if description != "" {
			input.DescribedBy(control.FieldDescription(description))
		}
		ui.DynamicOn(message, func(text string) {
			input.ErrorMessage(control.FieldError(control.FieldErrorProps{Errors: []string{text}}))
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "render example as PNG")
	dark := flag.Bool("dark", false, "dark appearance")
	section := flag.String("section", "types", "types, states, composition, or form")
	flag.Parse()
	s := newState(*dark, *section)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err = png.Encode(f, ui.Render(s.view, 880, 720, 1)); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		s.window = mygo.NewWindow(mygo.WindowOptions{Title: "Input examples", Width: 880, Height: 720, Content: ui.View(s.view)})
		s.window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
