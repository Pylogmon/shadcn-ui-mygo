// The 31 fixed shadcn Pie, Radar and Radial recipes through module-local shared
// public-API builders. See chart-composition for an external sample.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/chartcatalog"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type recipe chartcatalog.PolarRecipe

func recipes() []recipe {
	source := chartcatalog.PolarRecipes()
	out := make([]recipe, len(source))
	for i, r := range source {
		out[i] = recipe(r)
	}
	return out
}
func ptr[T any](v T) *T { return &v }
func title(v string) string {
	if v == "" {
		return v
	}
	return strings.ToUpper(v[:1]) + v[1:]
}

type app struct {
	appearance               theme.Controller
	all                      []recipe
	id, month                *ui.Signal[string]
	selected, selectedSeries *ui.Signal[int]
	dark, animate            *ui.Signal[bool]
}

func newApp(id string) *app {
	return &app{appearance: theme.Controller{Preset: "blue"}, all: recipes(), id: ui.NewSignal(id), month: ui.NewSignal("january"), selected: ui.NewSignal(-1), animate: ui.NewSignal(true), dark: ui.NewSignal(false), selectedSeries: ui.NewSignal(0)}
}
func (a *app) recipe() recipe {
	for _, r := range a.all {
		if r.ID == a.id.Get() {
			return r
		}
	}
	return a.all[0]
}
func (r recipe) rows() []map[string]any {
	if rows := r.Arrays["chartData"]; rows != nil {
		return rows
	}
	return r.Arrays["desktopData"]
}
func (r recipe) category() string {
	if _, ok := r.rows()[0]["browser"]; ok {
		return "browser"
	}
	return "month"
}
func (a *app) props() display.ChartProps {
	return chartcatalog.PolarProps(chartcatalog.PolarRecipe(a.recipe()), chartcatalog.Options{Selected: a.selected, Animate: a.animate.Get(), SelectedSeries: a.selectedSeries, Month: a.month.Get()})
}

func (a *app) view() {
	ui.DynamicOn(a.dark.Get, a.render)
}
func (a *app) render(dark bool) {
	a.appearance.Mode = theme.LightMode
	if dark {
		a.appearance.Mode = theme.DarkMode
	}
	a.appearance.Apply()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28), s.Gap(16)).Children(func() {
			display.Typography("Polar charts", display.H2)
			options := make([]control.Option, len(a.all))
			for i, r := range a.all {
				options[i] = control.Option{Value: r.ID, Label: r.Title}
			}
			control.Select(a.id, control.SelectProps{Label: "Chart example", Options: options}).OnChange(func() { a.selected.Set(-1); a.selectedSeries.Set(0) })
			ui.Row().Style(s.Gap(18)).Children(func() {
				control.Switch(a.dark, control.SwitchProps{Label: "Dark appearance"})
				control.Switch(a.animate, control.SwitchProps{Label: "Animate chart changes"})
			})
			ui.DynamicOn(a.id.Get, func(_ string) {
				r := a.recipe()
				display.Card(func() {
					ui.Text(r.Title).Style(s.FontSize(20), s.FontWeight(600))
					ui.Text("Source: "+r.ID).Style(s.FontSize(12), s.TextColor(theme.TokensOf().MutedForeground))
					if r.ID == "chart-pie-interactive" {
						options := make([]control.Option, len(r.rows()))
						for i, row := range r.rows() {
							key := row[r.category()].(string)
							options[i] = control.Option{Value: key, Label: r.Labels[key]}
						}
						control.Select(a.month, control.SelectProps{Label: "Active month", Options: options})
					}
					config := display.ChartConfig{}
					palette := theme.TokensOf().Charts()
					for key, label := range r.Labels {
						item := display.ChartConfigItem{Label: label}
						if index, ok := r.Colors[key]; ok {
							col := palette[index%len(palette)]
							item.Color = &col
						}
						config[key] = item
						config[title(key)] = item
					}
					type plotSettings struct {
						animate bool
						month   string
					}
					ui.DynamicOn(func() plotSettings { return plotSettings{a.animate.Get(), a.month.Get()} }, func(_ plotSettings) {
						display.ChartContainer(display.ChartContainerProps{Key: "source-polar", Config: config}, func() {
							ui.Column().Style(s.Width(s.Fill)).Children(func() {
								display.Chart(a.props())
								if r.ID == "chart-pie-legend" {
									payload := make([]display.ChartPayloadItem, len(r.rows()))
									for i, row := range r.rows() {
										key := row[r.category()].(string)
										col := palette[r.Colors[key]%len(palette)]
										payload[i] = display.ChartPayloadItem{DataKey: "visitors", Name: key, Color: &col, Fields: row, Payload: row}
									}
									display.ChartLegendContent(display.ChartLegendContentProps{Payload: payload, NameKey: "browser"})
								}
								if r.ID == "chart-radar-icons" {
									for _, key := range []string{"desktop", "mobile"} {
										item := config[key]
										arrow := "↗"
										if key == "desktop" {
											arrow = "↘"
										}
										item.Icon = func() ui.Element { return ui.Text(arrow).AccessHidden(true) }
										config[key] = item
									}
									display.ChartContainer(display.ChartContainerProps{Config: config}, func() {
										display.ChartLegendContent(display.ChartLegendContentProps{Payload: []display.ChartPayloadItem{{DataKey: "desktop", Color: &palette[0]}, {DataKey: "mobile", Color: &palette[1]}}})
									}).Style(s.AspectRatio(0))
								}
							})
						}).Style(s.AspectRatio(0))
					})
					ui.Text("Inspect with the pointer or arrow keys. Page Up / Page Down change stacked Pie rings.").Style(s.FontSize(12), s.TextColor(theme.TokensOf().MutedForeground))
				})
			})
		})
	})
}
func main() {
	id := flag.String("example", "chart-pie-donut-text", "one of the 31 source IDs")
	snapshot := flag.String("snapshot", "", "write completed PNG")
	dark := flag.Bool("dark", false, "dark appearance")
	flag.Parse()
	a := newApp(*id)
	a.dark.Set(*dark)
	if *snapshot != "" {
		a.animate.Set(false)
		f, e := os.Create(*snapshot)
		if e != nil {
			log.Fatal(e)
		}
		if e = png.Encode(f, ui.Render(a.view, 900, 700, 1)); e != nil {
			log.Fatal(e)
		}
		if e = f.Close(); e != nil {
			log.Fatal(e)
		}
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Polar charts", Width: 900, Height: 720, Content: ui.View(a.view)})
		w.Show()
	})
	if e := mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}
