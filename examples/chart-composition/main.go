// This application composes raw MyGo chart marks with the kit's chart surfaces.
// The range filter and bar labels are application code, not Recharts Brush or
// LabelList implementations. No display.Chart is involved.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var months = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

// This simple geometric icon is authored here for the example.
var targetIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><path d="M1 6h10" fill="none" stroke="currentColor" stroke-width="2" stroke-dasharray="2 2"/></svg>`))

type appState struct {
	appearance                       theme.Controller
	dark, hide                       *ui.Signal[bool]
	low, high                        *ui.Signal[float64]
	revenue                          []*ui.Signal[float64]
	selected                         *ui.Signal[int]
	indicator, edit, note, editError *ui.Signal[string]
}

func newState(dark, inspect bool) *appState {
	s := &appState{
		appearance: theme.Controller{Preset: "blue"}, dark: ui.NewSignal(dark), hide: ui.NewSignal(false),
		low: ui.NewSignal(float64(0)), high: ui.NewSignal(float64(5)), selected: ui.NewSignal(-1), indicator: ui.NewSignal("dot"),
		edit: ui.NewSignal(""), editError: ui.NewSignal(""),
		note: ui.NewSignal("Compare the quieter spring months with the monthly target."),
	}
	for _, value := range []float64{186, 305, 237, 173, 209, 214, 287, 319, 246, 278, 330, 352} {
		s.revenue = append(s.revenue, ui.NewSignal(value))
	}
	if inspect {
		s.inspect(2)
	}
	return s
}

func (s *appState) inspect(index int) {
	if index == s.selected.Peek() {
		return
	}
	s.selected.Set(index)
	s.editError.Set("")
	text := ""
	if index >= 0 {
		text = strconv.FormatFloat(s.revenue[index].Peek(), 'f', -1, 64)
	}
	s.edit.Set(text)
}

func (s *appState) applyEdit() {
	index := s.selected.Peek()
	if index < 0 {
		return
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s.edit.Peek()), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 400 {
		s.editError.Set("Enter a number from 0 to 400.")
		return
	}
	s.revenue[index].Set(v)
	s.editError.Set("")
}

func (s *appState) view() {
	settings := ui.NewSignal(s.appearance)
	ui.Watch(s.dark.Get, func(dark, _ bool) {
		appearance := s.appearance
		appearance.Mode = theme.LightMode
		if dark {
			appearance.Mode = theme.DarkMode
		}
		settings.Set(appearance)
	})
	theme.BindController(settings)

	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1000), style.Margin(0, style.AutoMargin, 0, style.AutoMargin), style.Padding(24), style.Gap(18)).Children(func() {
			display.Typography("Monthly revenue", display.H2)
			ui.Text("Choose a month to inspect its revenue, then edit a value or narrow the date range.").Style(style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				control.RadioGroup(s.indicator, control.RadioGroupProps{Label: "Tooltip indicator", Horizontal: true, Options: []control.Option{
					{Value: "dot", Label: "Dot"}, {Value: "line", Label: "Line"}, {Value: "dashed", Label: "Dashed"},
				}})
				control.Switch(s.hide, control.SwitchProps{Label: "Hide indicator"})
				control.Switch(s.dark, control.SwitchProps{Label: "Dark appearance"})
			})
			s.composition()
		})
	})
}

func (s *appState) composition() {
	config := display.ChartConfig{
		"revenue": {Label: "Revenue", Theme: &display.ChartThemeColors{Light: style.RGB(37, 99, 235), Dark: style.RGB(147, 197, 253)}},
		"target": {Label: "Monthly target", Theme: &display.ChartThemeColors{Light: style.RGB(234, 88, 12), Dark: style.RGB(251, 146, 60)},
			Icon: func() ui.Element { return ui.Icon(targetIcon).AccessHidden(true) }},
	}
	display.ChartContainer(display.ChartContainerProps{Key: "revenue-composition", Label: "Revenue workspace", Config: config}, func() {
		barColors, targetColors := config["revenue"].Theme, config["target"].Theme
		barColor := style.LightDark(barColors.Light, barColors.Dark)
		targetColor := style.LightDark(targetColors.Light, targetColors.Dark)
		gridColor := style.Palette.Border.Alpha(.5)
		ui.Column().Style(style.Width(style.Fill), style.Gap(14)).Children(func() {
			ui.Text("Visible months").Style(style.FontWeight(500))
			control.RangeSlider(s.low, s.high, control.SliderProps{
				Min: 0, Max: 11, Step: 1, MinGap: 1, Label: "Month range",
				ThumbIDs: []string{"from", "through"}, ThumbLabels: []string{"First month", "Last month"},
				FormatValue: func(_ int, v float64) string { return months[int(v)] },
			}).Key("month-range")
			type monthRange struct{ first, last int }
			readRange := func() monthRange { return monthRange{int(s.low.Get()), int(s.high.Get())} }
			ui.Watch(readRange, func(span, _ monthRange) {
				if index := s.selected.Peek(); index < span.first || index > span.last {
					s.inspect(-1)
				}
			})
			ui.Text(func() string {
				span := readRange()
				return fmt.Sprintf("%s – %s", months[span.first], months[span.last])
			}).Style(style.TextColor(style.Palette.TextMuted))
			ui.DynamicOn(readRange, func(span monthRange) {
				lo, hi := span.first, span.last
				labels := months[lo : hi+1]
				x := chart.NewBand(labels...).Padding(.34, .24)
				y := chart.NewLinear(0, 400)
				y.Format = func(v float64) string { return fmt.Sprintf("$%.0fk", v) }
				ticks := y.Ticks(4)
				xs := make([]float32, len(labels))
				for i := range xs {
					xs[i] = x.At(i)
				}
				axes := chart.Axes{Left: ticks, Bottom: x.Ticks(), Label: func(side chart.Side, tick chart.Tick) {
					label := tick.Label
					if side == chart.Bottom {
						label = label[:3]
					}
					ui.Text(label).Style(style.NoWrap(true), style.TextColor(style.Palette.TextMuted))
				}}
				chart.Plot(axes, func(area ui.Element) {
					area.Key("monthly-plot").Role(ui.RoleGroup).Label("Monthly revenue plot").Description("Revenue in thousands of dollars. Left and Right inspect months; Escape clears the inspection.")
					area.Draw(func(p *ui.Painter, r ui.Rect) {
						for _, tick := range ticks {
							p.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, gridColor)
						}
					})
					selected := s.selected.Peek()
					index := -1
					if selected >= lo && selected <= hi {
						index = selected - lo
					}
					current := ui.NewSignal(index)
					describe := func(i int) string {
						return fmt.Sprintf("%s: $%.0fk revenue", labels[i], s.revenue[lo+i].Get())
					}
					chart.Select(area, chart.Selection{Index: current, Xs: func() []float32 { return xs }, Label: "Monthly revenue plot"}).Label("Monthly revenue plot")
					area.OnKey(func(ev ui.KeyEvent) bool {
						if ev.Mods != 0 || ev.Key != ui.KeyEscape {
							return false
						}
						s.inspect(-1)
						current.Set(-1)
						return true
					})
					ui.Watch(current.Get, func(index, _ int) {
						if index >= 0 {
							s.inspect(lo + index)
						}
					})
					area.Value(func() string {
						index := s.selected.Get()
						if index < lo || index > hi {
							return ""
						}
						return describe(index - lo)
					})
					for i, month := range labels {
						absolute := lo + i
						value := s.revenue[absolute]
						ui.Box().Key(month).Style(style.Dynamic(func() style.Attr { return chart.RectStyle(x.Band(i), y.Span(0, value.Get())) }),
							style.Background(func() style.Color {
								col := barColor
								if at := s.selected.Get(); at >= 0 && at != absolute {
									return col.Alpha(.5)
								}
								return col
							}), style.Radius(4)).
							Role(ui.RoleImage).Label(func() string { return fmt.Sprintf("%s revenue %.0f", month, value.Get()) })
					}
					chart.RuleY(y.At(250), 2).Style(style.Background(targetColor)).AccessHidden(true)
					for i := range labels {
						ui.DynamicOn(s.revenue[lo+i].Get, func(value float64) {
							chart.Anchor(x.At(i), y.At(value), style.Center, style.End, func() {
								ui.Textf("%.0f", value).Style(style.NoWrap(true), style.NoShrink(true), style.TextColor(style.Palette.Text), style.Background(style.Palette.Background), style.Padding(0, 2, 0, 2), style.Margin(0, 0, 4, 0)).AccessHidden(true)
							})
						})
					}
					chart.Anchor(.99, y.At(250), style.End, style.End, func() {
						ui.Text("Target $250k").Style(style.NoWrap(true), style.Background(style.Palette.Background), style.TextColor(targetColor), style.Padding(0, 4, 0, 4), style.Margin(0, 0, 4, 0))
					})
				}).Key("revenue-axes").Style(style.Width(style.Fill), style.Height(290), style.NoShrink(true), style.Gap(12), style.Padding(12, 0, 0, 0)).
					// Native Select uses physical X and Bounds().W. This application
					// deliberately keeps its timeline LTR and untransformed, including
					// in an RTL window. Do not scale/rotate this plot without adapting
					// pointer selection yourself.
					Direction(ui.LeftToRight)
			})
			display.ChartLegendContent(display.ChartLegendContentProps{Config: config, Payload: []display.ChartPayloadItem{
				{DataKey: "revenue", Color: new(barColor)}, {DataKey: "target", Color: new(targetColor)},
			}})
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(18), style.Align(style.Start)).Children(func() {
				ui.Column().Style(style.Width(220), style.Gap(8)).Children(func() {
					ui.Dynamic(func() {
						index := s.selected.Get()
						if index < 0 {
							ui.Text("Point at a bar or focus the plot and use the arrow keys.").Style(style.TextColor(style.Palette.TextMuted))
							return
						}
						indicator := display.ChartIndicatorDot
						if s.indicator.Get() == "line" {
							indicator = display.ChartIndicatorLine
						} else if s.indicator.Get() == "dashed" {
							indicator = display.ChartIndicatorDashed
						}
						display.ChartTooltipContent(display.ChartTooltipContentProps{
							Active: true, Config: config, Label: &display.ChartContentLabel{Text: months[index]},
							Indicator: indicator, HideIndicator: s.hide.Get(),
							Payload: []display.ChartPayloadItem{{Name: "revenue", DataKey: "revenue", Value: s.revenue[index].Get(), Color: new(barColor)}},
						}).Key("inspection").Role(ui.RoleGroup).Label("Inspected month")
					})
				})
				ui.Column().Style(style.Grow(1), style.Basis(260), style.MinWidth(180), style.Gap(8)).Children(func() {
					disabled := func() bool { return s.selected.Get() < 0 }
					control.Input(s.edit, control.InputProps{Label: "Inspected revenue", Placeholder: "Choose a month", OnSubmit: func(string) { s.applyEdit() }}).
						Key("revenue-editor").Disabled(disabled).Invalid(func() bool { return s.editError.Get() != "" })
					control.Button("Apply revenue", control.ButtonProps{Variant: control.Outline}).Disabled(disabled).OnClick(s.applyEdit)
					ui.Show(func() bool { return s.editError.Get() != "" }, func() {
						ui.Text(s.editError).Style(style.TextColor(style.Palette.Danger)).Role(ui.RoleAlert)
					})
				})
			})
			control.Textarea(s.note, control.TextareaProps{Label: "Chart note", Rows: 2}).Key("chart-note")
		})
	}).Style(style.AspectRatio(0))
}

func main() {
	snapshot := flag.String("snapshot", "", "render a PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use the dark chart theme")
	inspect := flag.Bool("inspect", false, "initially inspect March, useful for a snapshot")
	flag.Parse()
	s := newState(*dark, *inspect)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, ui.Render(s.view, 1000, 960, 1)); err != nil {
			f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Chart composition", Width: 1000, Height: 960, Content: ui.View(s.view)})
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
