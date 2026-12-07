package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type comboboxPreviewState struct {
	initialized                                                                      bool
	framework, country, city, plan, region, requiredCountry                          *ui.Signal[control.ComboboxValue]
	frameworkQuery, countryQuery, cityQuery, technologyQuery, planQuery, regionQuery *ui.Signal[string]
	requiredCountryQuery                                                             *ui.Signal[string]
	technologies                                                                     *ui.Signal[[]string]
	frameworks                                                                       *ui.Signal[[]control.Option]
	countries, cities, technologyOptions                                             []control.Option
}

func (s *comboboxPreviewState) initialize() {
	if s.initialized {
		return
	}
	s.initialized = true
	s.framework = ui.NewSignal(control.ComboboxValue{Value: "mygo", Valid: true})
	s.frameworks = newSignalValue([]control.Option{
		{Value: "mygo", Label: "MyGo"}, {Value: "fyne", Label: "Fyne"},
		{Value: "gio", Label: "Gio"}, {Value: "wails", Label: "Wails"},
	})
	s.countries = []control.Option{
		{Value: "jp", Label: "Japan", Description: "Tokyo · Asia", Group: "Asia"},
		{Value: "sg", Label: "Singapore", Description: "Singapore · Asia", Group: "Asia"},
		{Separator: true},
		{Value: "de", Label: "Germany", Description: "Berlin · Europe", Group: "Europe"},
		{Value: "fr", Label: "France", Description: "Paris · Europe", Group: "Europe"},
		{Value: "no", Label: "Norway", Description: "Oslo · Currently unavailable", Group: "Europe", Disabled: true},
	}
	s.cities = []control.Option{
		{Value: "london", Label: "London"}, {Value: "new-york", Label: "New York"},
		{Value: "san-francisco", Label: "San Francisco"}, {Value: "tokyo", Label: "Tokyo"},
	}
	s.technologies = newSignalValue([]string{"go", "typescript"})
	s.technologyOptions = []control.Option{
		{Value: "go", Label: "Go"}, {Value: "typescript", Label: "TypeScript"},
		{Value: "rust", Label: "Rust"}, {Value: "swift", Label: "Swift"},
		{Value: "kotlin", Label: "Kotlin"},
	}
	s.plan = ui.NewSignal(control.ComboboxValue{Value: "pro", Valid: true})
	s.region = ui.NewSignal(control.ComboboxValue{Value: "eu", Valid: true})
}

func (s *State) comboboxPreview() {
	p := &s.comboboxes
	p.initialize()
	window := ui.Current()
	tokens := theme.TokensReader()
	muted := func() style.Color { return tokens().MutedForeground }
	frameworks := func() []control.Option { return optionsInLocale(p.frameworks.Get(), window.Locale()) }
	columns(func() {
		framework := display.Card(func() {
			s.cardHeader("Combobox", "Search a framework, choose one, or clear your selection.")
			control.Field(control.FieldProps{Label: tr("Framework search")}, func() ui.Element {
				return control.ComboboxWith(signalField(&p.framework), signalField(&p.frameworkQuery), control.ComboboxWithProps{
					Label: tr("Framework search"), Placeholder: tr("Choose a framework"), ShowClear: true, OptionsSource: frameworks,
				})
			})
			selected := tr("Selected: ")
			ui.Text(func() string { return selected + comboboxChoiceLabel(frameworks(), p.framework.Get()) }).Style(style.FontSize(12), style.TextColor(muted))
		}).Key("combobox-basic").Role(ui.RoleGroup).Label(tr("Framework selection"))
		s.revealComponent("combobox", framework)
		display.Card(func() {
			s.cardHeader("Grouped suggestions", "Find a destination by country or city.")
			control.Field(control.FieldProps{Label: tr("Destination country")}, func() ui.Element {
				return control.ComboboxWith(signalField(&p.country), signalField(&p.countryQuery), control.ComboboxWithProps{
					Label: tr("Destination country"), Placeholder: tr("Search destinations"), EmptyText: tr("No destinations found."),
					ShowClear: true, AutoHighlight: true, Options: localizedOptions(p.countries),
					Filter: func(option control.Option, query string) bool {
						return strings.Contains(strings.ToLower(option.Label+" "+option.Description), strings.ToLower(strings.TrimSpace(query)))
					},
					ItemContent: func(option control.Option) {
						ui.Column().Style(style.MinWidth(0), style.Gap(2)).Children(func() {
							ui.Text(tr(option.Label)).Style(style.FontSize(14), style.SingleLine(true))
							ui.Text(tr(option.Description)).Style(style.FontSize(12), style.TextColor(muted), style.SingleLine(true))
						})
					},
				})
			})
		}).Key("combobox-groups").Role(ui.RoleGroup).Label(tr("Destination selection"))
	}, func() {
		display.Card(func() {
			s.cardHeader("Search in a popup", "Choose an office with the search field inside the menu.")
			control.Field(control.FieldProps{Label: tr("Office city")}, func() ui.Element {
				return control.ComboboxWith(signalField(&p.city), signalField(&p.cityQuery), control.ComboboxWithProps{
					Label: tr("Office city"), Placeholder: tr("Select an office"), InputPlaceholder: "Search cities…",
					PopupInput: true, AutoHighlight: true, Options: localizedOptions(p.cities),
				})
			})
		}).Key("combobox-popup").Role(ui.RoleGroup).Label(tr("Office selection"))
		multiple := display.Card(func() {
			s.cardHeader("Multiple selection", "Add technologies or use the arrow keys to move between selected items.")
			control.Field(control.FieldProps{Label: tr("Project technologies")}, func() ui.Element {
				return control.MultiComboboxWith(signalField(&p.technologies), signalField(&p.technologyQuery), control.ComboboxWithProps{
					Label: tr("Project technologies"), Placeholder: tr("Add technology"), Options: localizedOptions(p.technologyOptions), AutoHighlight: true,
				})
			})
		}).Key("combobox-multiple").Role(ui.RoleGroup).Label(tr("Technology selection"))
		s.revealComponent("multi-combobox", multiple)
	})
	display.Card(func() {
		s.cardHeader("Selection states", "Required choices and editing permissions.")
		columns(func() {
			control.Field(control.FieldProps{Label: tr("Billing plan"), Description: tr("Read only")}, func() ui.Element {
				return control.ComboboxWith(signalField(&p.plan), signalField(&p.planQuery), control.ComboboxWithProps{
					Label: tr("Billing plan"), ReadOnly: true, Options: localizedOptions([]control.Option{{Value: "free", Label: tr("Free")}, {Value: "pro", Label: tr("Pro")}}),
				})
			})
		}, func() {
			control.Field(control.FieldProps{Label: tr("Managed region"), Description: tr("Managed by your organization")}, func() ui.Element {
				return control.ComboboxWith(signalField(&p.region), signalField(&p.regionQuery), control.ComboboxWithProps{
					Label: tr("Managed region"), Disabled: true, Options: localizedOptions([]control.Option{{Value: "eu", Label: "Europe"}, {Value: "us", Label: tr("United States")}}),
				})
			})
		}, func() {
			selected := signalField(&p.requiredCountry)
			invalid := func() bool { return !selected.Get().Valid }
			message := func() string {
				if invalid() {
					return messages.Format(window.Locale(), "Choose a destination.", nil)
				}
				return ""
			}
			control.Field(control.FieldProps{Label: tr("Required destination"), Required: true, ErrorSource: message}, func() ui.Element {
				return control.ComboboxWith(selected, signalField(&p.requiredCountryQuery), control.ComboboxWithProps{
					Label: tr("Required destination"), Placeholder: tr("Select a country"), InvalidSource: invalid, Options: localizedOptions(p.countries),
				})
			})
		})
	}).Key("combobox-states").Role(ui.RoleGroup).Label(tr("Selection permissions"))
}

func comboboxChoiceLabel(options []control.Option, selected control.ComboboxValue) string {
	if selected.Valid {
		for _, option := range options {
			if !option.Separator && option.Value == selected.Value {
				return option.Label
			}
		}
		return selected.Value
	}
	return "None"
}
