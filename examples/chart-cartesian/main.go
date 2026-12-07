// The 30 fixed shadcn Cartesian examples, through module-local shared builders
// implemented with public kit/native APIs. See chart-composition for an external sample.
package main

import (
	"flag"
	"fmt"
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

type recipe chartcatalog.CartesianRecipe

func recipes() []recipe {
	source := chartcatalog.CartesianRecipes()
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
	controller            theme.Controller
	id, rangeID, seriesID *ui.Signal[string]
	selected              *ui.Signal[int]
	dark, animate         *ui.Signal[bool]
	all                   []recipe
}

func newApp(id string) *app {
	return &app{controller: theme.Controller{Preset: "blue"}, id: ui.NewSignal(id), rangeID: ui.NewSignal("90d"), seriesID: ui.NewSignal("desktop"), selected: ui.NewSignal(-1), animate: ui.NewSignal(true), all: recipes(), dark: ui.NewSignal(false)}
}
func (a *app) recipe() recipe {
	for _, r := range a.all {
		if r.ID == a.id.Get() {
			return r
		}
	}
	return a.all[0]
}

func (a *app) props() display.ChartProps {
	return chartcatalog.CartesianProps(chartcatalog.CartesianRecipe(a.recipe()), chartcatalog.Options{Selected: a.selected, Animate: a.animate.Get(), Range: a.rangeID.Get(), Series: a.seriesID.Get()})
}

func (a *app) view() {
	ui.DynamicOn(a.dark.Get, a.render)
}
func (a *app) render(dark bool) {
	a.controller.Mode = theme.LightMode
	if dark {
		a.controller.Mode = theme.DarkMode
	}
	a.controller.Apply()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28), s.Gap(16)).Children(func() {
			display.Typography("Cartesian charts", display.H2)
			options := make([]control.Option, len(a.all))
			for i, r := range a.all {
				options[i] = control.Option{Value: r.ID, Label: r.Title}
			}
			control.Select(a.id, control.SelectProps{Label: "Chart example", Options: options}).OnChange(func() { a.selected.Set(-1) })
			ui.Row().Style(s.Gap(18)).Children(func() {
				control.Switch(a.dark, control.SwitchProps{Label: "Dark appearance"})
				control.Switch(a.animate, control.SwitchProps{Label: "Animate chart changes"})
			})
			ui.DynamicOn(a.id.Get, func(_ string) {
				r := a.recipe()
				display.Card(func() {
					ui.Text(r.Title).Style(s.FontSize(20), s.FontWeight(600))
					ui.Text("Source: "+r.ID).Style(s.FontSize(12), s.TextColor(theme.TokensOf().MutedForeground))
					if r.ID == "chart-area-interactive" {
						control.Select(a.rangeID, control.SelectProps{Label: "Date range", Options: []control.Option{{Value: "90d", Label: "Last 3 months"}, {Value: "30d", Label: "Last 30 days"}, {Value: "7d", Label: "Last 7 days"}}})
					}
					if r.ID == "chart-bar-interactive" || r.ID == "chart-line-interactive" {
						ui.Row().Style(s.Gap(12)).Children(func() {
							for _, key := range []string{"desktop", "mobile"} {
								total := float64(0)
								for _, row := range r.Data {
									total += row[key].(float64)
								}
								control.Button(fmt.Sprintf("%s · %.0f", title(key), total), control.ButtonProps{Variant: control.Outline}).OnClick(func() { a.seriesID.Set(key) })
							}
						})
					}
					config := display.ChartConfig{}
					for key, label := range r.Labels {
						colors := theme.TokensOf().Charts()
						col := colors[r.Colors[key]%len(colors)]
						entry := display.ChartConfigItem{Label: label}
						if _, ok := r.Colors[key]; ok {
							entry.Color = &col
						}
						config[key] = entry
						config[title(key)] = config[key]
					}
					type plotSettings struct {
						animate           bool
						rangeID, seriesID string
					}
					ui.DynamicOn(func() plotSettings { return plotSettings{a.animate.Get(), a.rangeID.Get(), a.seriesID.Get()} }, func(_ plotSettings) {
						display.ChartContainer(display.ChartContainerProps{Key: "source-cartesian", Config: config}, func() {
							ui.Column().Style(s.Width(s.Fill)).Children(func() {
								props := a.props()
								if r.ID == "chart-area-icons" {
									props.Legend = false
								}
								display.Chart(props)
								if r.ID == "chart-area-icons" {
									colors := theme.TokensOf().Charts()
									for _, key := range []string{"mobile", "desktop"} {
										entry := config[key]
										down := key == "desktop"
										entry.Icon = func() ui.Element {
											col := theme.TokensOf().MutedForeground
											return ui.Box().Style(s.Width(12), s.Height(12)).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
												y1, y2 := r.Y+r.H*.7, r.Y+r.H*.2
												if down {
													y1, y2 = y2, y1
												}
												p.StrokePath((&ui.Path{}).MoveTo(r.X, y1).LineTo(r.X+r.W*.35, r.Y+r.H*.45).LineTo(r.X+r.W*.6, r.Y+r.H*.65).LineTo(r.X+r.W, y2).MoveTo(r.X+r.W*.65, y2).LineTo(r.X+r.W, y2).LineTo(r.X+r.W, y2+r.H*.3), 1.5, col)
											})
										}
										config[key] = entry
									}
									display.ChartContainer(display.ChartContainerProps{Config: config}, func() {
										display.ChartLegendContent(display.ChartLegendContentProps{Payload: []display.ChartPayloadItem{{DataKey: "mobile", Color: &colors[1]}, {DataKey: "desktop", Color: &colors[0]}}})
									}).Style(s.AspectRatio(0))
								}
							})
						}).Style(s.AspectRatio(0))
					})
					ui.Text("Trending up by 5.2% this month ↗").Style(s.FontSize(14))
					ui.Text("Inspect values with the pointer or focus the plot and use the arrow keys.").Style(s.FontSize(12), s.TextColor(theme.TokensOf().MutedForeground))
				})
			})
		})
	})
}
func main() {
	id := flag.String("example", "chart-area-default", "one of the 30 source example IDs")
	snapshot := flag.String("snapshot", "", "write a completed PNG instead of opening a window")
	dark := flag.Bool("dark", false, "dark appearance")
	inspect := flag.Bool("inspect", false, "initially inspect the third point")
	flag.Parse()
	a := newApp(*id)
	a.dark.Set(*dark)
	if *inspect {
		a.selected.Set(2)
	}
	if *snapshot != "" {
		a.animate.Set(false)
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err = png.Encode(f, ui.Render(a.view, 1000, 650, 1)); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Cartesian charts", Width: 1000, Height: 700, Content: ui.View(a.view)})
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
