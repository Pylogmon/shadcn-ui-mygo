package chartcatalog

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const SourceCommit = "8ab27715521cbd4f87ae6886cd989cbb678f6de7"

func catalogLocale(c *ui.Context) string {
	if tag := c.Region().Get().Locale; tag != "" {
		return tag
	}
	return c.Locale()
}

func catalogNumber(value float64) string {
	return i18n.FormatNumber(catalogLocale(ui.Current()), value, i18n.NumberOptions{})
}

type Entry struct{ ID, Title, Family, Section, Source string }

// Entries returns 70 catalogue entries, 8 documentation examples and 6 Create
// cards. It is an inventory, not a claim of 84 independent visual checks.
func Entries() []Entry {
	var out []Entry
	for _, r := range CartesianRecipes() {
		family := strings.Split(r.ID, "-")[1]
		out = append(out, Entry{r.ID, r.Title, family, "catalogue", "apps/v4/registry/new-york-v4/charts/" + r.ID + ".tsx"})
	}
	for _, r := range PolarRecipes() {
		family := strings.Split(r.ID, "-")[1]
		out = append(out, Entry{r.ID, r.Title, family, "catalogue", "apps/v4/registry/new-york-v4/charts/" + r.ID + ".tsx"})
	}
	for _, r := range AdditionalRecipes() {
		out = append(out, Entry{r.ID, r.Title, r.Family, r.Section, r.Source})
	}
	return out
}

type Model struct {
	Selected, SelectedSeries       *ui.Signal[int]
	Range, Series, Month, Language *ui.Signal[string]
}
type State struct {
	// Translate localizes catalogue controls when embedded in an application.
	// Source IDs, data keys and per-example language choices stay stable.
	Translate                     func(string) string
	Collection, Family, Query, ID *ui.Signal[string]
	Animate                       *ui.Signal[bool]
	models                        map[string]*Model
}

func (s *State) text(source string) string {
	if s.Translate != nil {
		return s.Translate(source)
	}
	return source
}

func (s *State) localizedOptions(options []control.Option) []control.Option {
	options = append([]control.Option(nil), options...)
	for i := range options {
		options[i].Label = s.text(options[i].Label)
	}
	return options
}

func New() *State {
	return &State{Collection: ui.NewSignal("catalogue"), Family: ui.NewSignal("all"), Query: ui.NewSignal(""), ID: ui.NewSignal("chart-tooltip-advanced"), Animate: ui.NewSignal(true)}
}
func (s *State) Initialize() {
	if s.Collection == nil {
		translate := s.Translate
		*s = *New()
		s.Translate = translate
	}
}
func (s *State) Model(id string) *Model {
	if s.models == nil {
		s.models = map[string]*Model{}
	}
	if m := s.models[id]; m != nil {
		return m
	}
	initialSelection := -1
	if strings.HasPrefix(id, "chart-tooltip-") {
		initialSelection = 1
	}
	m := &Model{Selected: ui.NewSignal(initialSelection), SelectedSeries: ui.NewSignal(0), Range: ui.NewSignal("90d"), Series: ui.NewSignal("desktop"), Month: ui.NewSignal("january"), Language: ui.NewSignal("ar")}
	s.models[id] = m
	return m
}
func (s *State) options(id string) Options {
	m := s.Model(id)
	return Options{Selected: m.Selected, SelectedSeries: m.SelectedSeries, Animate: s.Animate.Get(), Range: m.Range.Get(), Series: m.Series.Get(), Month: m.Month.Get()}
}
func recipeConfig(labels map[string]string, colors map[string]int) display.ChartConfig {
	config := display.ChartConfig{}
	palette := theme.TokensOf().Charts()
	for key, label := range labels {
		entry := display.ChartConfigItem{Label: label}
		if n, ok := colors[key]; ok {
			col := palette[n%len(palette)]
			entry.Color = &col
		}
		config[key] = entry
		config[title(key)] = entry
	}
	return config
}

// Props builds the same public API configurations used by the two standalone
// apps. The caller installs returned config with ChartContainer.Children.
func (s *State) Props(id string) (display.ChartProps, display.ChartConfig) {
	return s.props(id, s.options(id), s.Model(id).Language.Get())
}

func (s *State) props(id string, o Options, language string) (props display.ChartProps, config display.ChartConfig) {
	defer func() {
		props.Label = s.text(props.Label)
		for key, item := range config {
			item.Label = s.text(item.Label)
			config[key] = item
		}
	}()
	for _, r := range CartesianRecipes() {
		if r.ID == id {
			return CartesianProps(r, o), recipeConfig(r.Labels, r.Colors)
		}
	}
	for _, r := range PolarRecipes() {
		if r.ID == id {
			return PolarProps(r, o), recipeConfig(r.Labels, r.Colors)
		}
	}
	for _, r := range AdditionalRecipes() {
		if r.ID == id {
			switch r.Section {
			case "catalogue":
				return TooltipProps(r, o), tooltipConfig(r)
			case "docs":
				return DocsProps(r, o, language)
			case "create":
				return CreateProps(r, o)
			}
		}
	}
	panic("chartcatalog: unknown source ID " + id)
}
func (s *State) matches() []Entry {
	var out []Entry
	query := strings.ToLower(strings.TrimSpace(s.Query.Get()))
	for _, e := range Entries() {
		if e.Section != s.Collection.Get() {
			continue
		}
		if s.Family.Get() != "all" && s.Collection.Get() == "catalogue" && e.Family != s.Family.Get() {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(e.ID+" "+e.Title+" "+s.text(e.Title)), query) {
			continue
		}
		out = append(out, e)
	}
	return out
}
func (s *State) View() {
	s.Initialize()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		ui.Text(s.text("Chart source catalogue")).Style(style.FontSize(20), style.FontWeight(600))
		ui.Text(s.text("70 chart examples · 8 documentation examples · 6 Create cards")).Style(style.FontSize(12), style.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
		control.Select(s.Collection, control.SelectProps{Label: s.text("Chart collection"), Options: s.localizedOptions([]control.Option{{Value: "catalogue", Label: "Chart examples (70)"}, {Value: "docs", Label: "Documentation (8)"}, {Value: "create", Label: "Create chart preview (6)"}})})
		ui.Show(func() bool { return s.Collection.Get() == "catalogue" }, func() {
			opts := []control.Option{{Value: "all", Label: "All chart families"}}
			for _, f := range []string{"area", "bar", "line", "pie", "radar", "radial", "tooltip"} {
				opts = append(opts, control.Option{Value: f, Label: title(f)})
			}
			control.Select(s.Family, control.SelectProps{Label: s.text("Chart family"), Options: s.localizedOptions(opts)})
		})
		control.Input(s.Query, control.InputProps{Label: s.text("Find chart example"), Placeholder: s.text("Search title or source ID"), Search: true})
		control.Switch(s.Animate, control.SwitchProps{Label: s.text("Animate source charts"), Size: control.Small})
		matches := ui.NewMemoFunc(s.matches, slices.Equal)
		ui.WatchFunc(matches.Get, func(entries, _ []Entry) {
			if len(entries) > 0 && !slices.ContainsFunc(entries, func(entry Entry) bool { return entry.ID == s.ID.Peek() }) {
				s.ID.Set(entries[0].ID)
			}
		}, slices.Equal)
		ui.Show(func() bool { return len(matches.Get()) == 0 }, func() { ui.Text(s.text("No chart examples match this search.")) })
		ui.Show(func() bool { return s.Collection.Get() != "create" }, func() {
			ui.Dynamic(func() {
				entries := matches.Get()
				if len(entries) == 0 {
					return
				}
				opts := make([]control.Option, len(entries))
				for i, entry := range entries {
					opts[i] = control.Option{Value: entry.ID, Label: s.text(entry.Title)}
				}
				control.Select(s.ID, control.SelectProps{Label: s.text("Source chart example"), Options: opts})
			})
			ui.DynamicOn(s.ID.Get, func(id string) {
				for _, entry := range Entries() {
					if entry.ID == id {
						ui.Show(func() bool { return slices.Contains(matches.Get(), entry) }, func() { s.Render(entry) })
						return
					}
				}
			})
		}, func() {
			ui.For(matches.Get, func(entry Entry) string { return entry.ID }, s.Render)
		})

	})
}
func (s *State) controls(e Entry) {
	m := s.Model(e.ID)
	if e.ID == "chart-area-interactive" {
		control.Select(m.Range, control.SelectProps{Label: s.text("Date range"), Options: s.localizedOptions([]control.Option{{Value: "90d", Label: "Last 3 months"}, {Value: "30d", Label: "Last 30 days"}, {Value: "7d", Label: "Last 7 days"}})})
	}
	if e.ID == "chart-bar-interactive" || e.ID == "chart-line-interactive" || e.ID == "docs-chart-demo" {
		var rows []map[string]any
		for _, r := range CartesianRecipes() {
			if r.ID == e.ID {
				rows = r.Data
			}
		}
		for _, r := range AdditionalRecipes() {
			if r.ID == e.ID {
				rows = r.Data
			}
		}
		ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			c := ui.Current()
			locale := func() string { return catalogLocale(c) }
			for _, key := range []string{"desktop", "mobile"} {
				total := 0.0
				for _, row := range rows {
					v, _ := row[key].(float64)
					total += v
				}
				ui.DynamicOn(locale, func(tag string) {
					amount := i18n.FormatNumber(tag, total, i18n.NumberOptions{})
					control.Button(s.text(title(key))+" · "+amount, control.ButtonProps{Variant: control.Outline}).OnClick(func() { m.Series.Set(key) })
				})
			}
		})
	}
	if e.ID == "chart-pie-interactive" {
		for _, r := range PolarRecipes() {
			if r.ID == e.ID {
				opts := []control.Option{}
				for _, row := range r.rows() {
					key := row[r.category()].(string)
					opts = append(opts, control.Option{Value: key, Label: r.Labels[key]})
				}
				control.Select(m.Month, control.SelectProps{Label: s.text("Active month"), Options: s.localizedOptions(opts)})
			}
		}
	}
	if e.ID == "docs-chart-rtl" {
		control.Select(m.Language, control.SelectProps{Label: s.text("Chart language"), Options: []control.Option{{Value: "en", Label: "English"}, {Value: "ar", Label: "العربية"}, {Value: "he", Label: "עברית"}}})
	}
}
func (s *State) Render(e Entry) {
	// Key the entire recipe, including its plot and controls, so changing an ID
	// mounts new animation geometry without resetting caller-owned inspection.
	display.Card(func() {
		ui.Text(s.text(e.Title)).Style(style.FontSize(18), style.FontWeight(600))
		for _, r := range AdditionalRecipes() {
			if r.ID == e.ID && r.Description != "" {
				ui.Text(s.text(r.Description)).Style(style.FontSize(12), style.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
			}
		}
		s.controls(e)
		if e.ID == "docs-chart-tooltip" {
			Anatomy()
			return
		}
		c := ui.Current()
		m := s.Model(e.ID)
		type plotSettings struct {
			options  Options
			language string
			theme    *ui.Theme
		}
		ui.DynamicOn(func() plotSettings {
			return plotSettings{s.options(e.ID), m.Language.Get(), c.Theme()}
		}, func(settings plotSettings) {
			props, config := s.props(e.ID, settings.options, settings.language)
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Direction(ui.LeftToRight).Children(func() {
				if e.ID == "docs-chart-rtl" && settings.language != "en" {
					ui.Column().Style(style.Width(style.Fill)).Direction(ui.RightToLeft).Children(func() { s.plot(e, props, config) })
				} else {
					s.plot(e, props, config)
				}
			})
		})

		if e.Section == "create" {
			ui.Text(s.text("Trending up by 5.2% this month ↗")).Style(style.FontSize(14), style.FontWeight(500))
			caption := "Showing total visitors for the last 6 months"
			if e.Family == "area" || e.Family == "bar" || e.Family == "line" {
				caption = "January - June 2024"
			}
			ui.Text(s.text(caption)).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
		}
		ui.Text(s.text("Inspect with the pointer or arrow keys; Escape clears inspection.")).Style(style.FontSize(12), style.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
	}).Key("source-card-" + e.ID)
}
func (s *State) plot(e Entry, p display.ChartProps, config display.ChartConfig) {
	if e.ID == "chart-area-icons" || e.ID == "chart-radar-icons" {
		for _, key := range []string{"desktop", "mobile"} {
			item := config[key]
			arrow := "↗"
			if key == "desktop" {
				arrow = "↘"
			}
			item.Icon = func() ui.Element { return ui.Text(arrow).AccessHidden(true) }
			config[key] = item
		}
		p.Legend = false
	}
	if e.ID == "docs-chart-example-legend" {
		p.Legend = false
	}
	display.ChartContainer(display.ChartContainerProps{Key: e.ID, Config: config}, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			display.Chart(p)
			switch e.ID {
			case "chart-area-icons", "chart-radar-icons", "docs-chart-example-legend", "docs-chart-rtl":
				payload := []display.ChartPayloadItem{}
				keys := []string{"desktop", "mobile"}
				if e.ID == "chart-area-icons" {
					keys = []string{"mobile", "desktop"}
				}
				for _, key := range keys {
					item := config[key]
					payload = append(payload, display.ChartPayloadItem{DataKey: key, Name: key, Color: item.Color})
				}
				display.ChartLegendContent(display.ChartLegendContentProps{Payload: payload})
			case "chart-pie-legend":
				payload := []display.ChartPayloadItem{}
				for i, label := range p.Labels {
					color := p.CategoryColors[i]
					payload = append(payload, display.ChartPayloadItem{Name: label, DataKey: "visitors", Color: &color, Payload: p.Data[i]})
				}
				display.ChartLegendContent(display.ChartLegendContentProps{Payload: payload, NameKey: "browser"})
			}
		})
	}).Style(style.AspectRatio(0))
}
