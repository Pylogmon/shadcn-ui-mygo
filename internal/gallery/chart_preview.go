package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type chartPreviewState struct {
	ready                        bool
	orientation, mode            *ui.Signal[string]
	selected                     *ui.Signal[int]
	legend, values, grid, change *ui.Signal[bool]
	updated                      *ui.Signal[bool]
	animate                      *ui.Signal[bool]
	storyUpdated                 *ui.Signal[bool]
	family                       *ui.Signal[string]
	familySelected               *ui.Signal[int]
}

func (p *chartPreviewState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	{
		next0, next1, next2 := "horizontal", "single", -1
		signalField(&p.orientation).Set(next0)
		signalField(&p.mode).Set(next1)
		signalField(&p.selected).Set(next2)
	}
	{
		next0, next1 := "line", -1
		signalField(&p.family).Set(next0)
		signalField(&p.familySelected).Set(next1)
	}
	signalField(&p.animate).Set(true)
}

func (p *chartPreviewState) props(label string, colors [5]style.Color) display.ChartProps {
	radius := float32(5)
	props := display.ChartProps{
		Kind: display.BarChart, Label: label, Height: 260,
		Labels: []string{"January", "February", "March", "April", "May", "June"},
		Series: []display.ChartSeries{
			{Name: "Desktop", Values: []float64{186, 305, 237, 73, 209, 214}},
		},
		Selected: signalField(&p.selected), Legend: signalField(&p.legend).Get(),
		Animation: display.ChartAnimationProps{Disabled: !signalField(&p.animate).Get()},
		Cartesian: display.ChartCartesianProps{
			HideValueAxis: !signalField(&p.values).Get(), HideGrid: !signalField(&p.grid).Get(), HideCursor: true,
			BarRadius: &radius,
			FormatCategory: func(label string) string {
				letters := []rune(label)
				return string(letters[:min(3, len(letters))])
			},
		},
	}
	if signalField(&p.orientation).Get() == "horizontal" {
		props.Orientation = display.ChartHorizontal
	}
	if signalField(&p.change).Get() {
		props.Series[0] = display.ChartSeries{Name: "Desktop change", Values: []float64{186, 205, -207, 173, -209, 214}}
	}
	if signalField(&p.updated).Get() {
		props.Series[0].Values = []float64{220, 328, 252, 105, 231, 246}
		if signalField(&p.change).Get() {
			props.Series[0].Values = []float64{220, 198, -180, 205, -164, 246}
		}
	}
	if signalField(&p.mode).Get() == "grouped" || signalField(&p.mode).Get() == "stacked" || signalField(&p.mode).Get() == "normalized" {
		name := "Mobile"
		values := []float64{80, 200, 120, 190, 130, 140}
		if signalField(&p.change).Get() {
			name, values = "Mobile change", []float64{80, 160, -90, 120, -70, 140}
		}
		props.Series = append(props.Series, display.ChartSeries{Name: name, Values: values})
		props.Stacked = signalField(&p.mode).Get() != "grouped"
		props.Normalized = signalField(&p.mode).Get() == "normalized"
		if props.Normalized {
			props.Cartesian.FormatValue = func(value float64) string { return fmt.Sprintf("%.0f%%", value*100) }
		}
	}
	if signalField(&p.mode).Get() == "browsers" {
		props.Labels = []string{"Chrome", "Safari", "Firefox", "Edge", "Other"}
		props.Series = []display.ChartSeries{{Name: "Visitors", Values: []float64{275, 200, 187, 173, 90}}}
		props.CategoryColors = colors[:]
		props.Cartesian.FormatCategory = nil
		if signalField(&p.updated).Get() {
			props.Series[0].Values = []float64{302, 218, 192, 185, 96}
		}
	}
	return props
}

func (s *State) chartCompositionPreview() {
	p := &s.chartPreview
	p.initialize()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Gap(20)).Children(func() {
		control.Switch(signalField(&p.animate), control.SwitchProps{Label: tr("Animate chart changes"), Size: control.Small})
		s.chartBarPreview()
		s.chartFamilyPreview()
	})
}

func (s *State) chartBarPreview() {

	p := &s.chartPreview
	display.Card(func() {
		s.cardHeader("A different view of the numbers", "Compare visitors, explore a change and inspect the values that matter.")
		control.RadioGroup(signalField(&p.orientation), control.RadioGroupProps{
			Label: tr("Bar orientation"), Horizontal: true,
			Options: localizedOptions([]control.Option{{Value: "horizontal", Label: "Horizontal bars"}, {Value: "vertical", Label: "Vertical bars"}}),
		}).Style(style.Wrap(true), style.MinWidth(0))
		control.RadioGroup(signalField(&p.mode), control.RadioGroupProps{
			Label: tr("Visitor view"), Horizontal: true,
			Options: localizedOptions([]control.Option{
				{Value: "single", Label: "Desktop only"}, {Value: "grouped", Label: "Side by side"},
				{Value: "stacked", Label: "Stacked totals"}, {Value: "normalized", Label: "Share of total"},
				{Value: "browsers", Label: "Browsers"},
			}),
		}).Style(style.Wrap(true), style.MinWidth(0))
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			control.Switch(signalField(&p.values), control.SwitchProps{Label: tr("Show axis values"), Size: control.Small})
			control.Switch(signalField(&p.grid), control.SwitchProps{Label: tr("Show grid"), Size: control.Small})
			control.Switch(signalField(&p.legend), control.SwitchProps{Label: tr("Show chart legend"), Size: control.Small})
			control.Switch(signalField(&p.change), control.SwitchProps{Label: tr("Month-to-month change"), Size: control.Small}).Disabled(func() bool { return signalField(&p.mode).Get() == "browsers" })
		})
		label := tr("Visitor comparison")
		colors := theme.TokensOf().Charts()
		translation := ui.Current()
		plot := ui.NewMemoFunc(func() display.ChartProps {
			return localizeChart(translation, p.props(label, colors))
		}, nil)
		display.ChartFrom(plot.Get).Style(style.NoShrink(true))
		empty := tr("Choose a category in the chart to compare its values.")
		inspectedValues := func() string {
			props := plot.Get()
			index := signalField(&p.selected).Get()
			if index < 0 || index >= len(props.Labels) {
				return empty
			}
			var values []string
			for _, series := range props.Series {
				if index < len(series.Values) && !math.IsNaN(series.Values[index]) && !math.IsInf(series.Values[index], 0) {
					values = append(values, fmt.Sprintf("%s: %g", series.Name, series.Values[index]))
				}
			}
			return props.Labels[index] + " · " + strings.Join(values, " · ")
		}
		ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			updated := signalField(&p.updated)
			control.Button(tr("Update visitor counts"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).
				Disabled(updated.Get).OnClick(func() { updated.Set(true) })
			control.Button(tr("Restore visitor counts"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).
				Disabled(func() bool { return !updated.Get() }).OnClick(func() { updated.Set(false) })
		})
		ui.Text(inspectedValues).Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
	}).Label(tr("Visitor explorer"))
}

func (s *State) chartFamilyPreview() {

	p := &s.chartPreview
	display.Card(func() {
		s.cardHeader("Find the shape of the story", "Follow a trend, compare a share or see how the months fit together.")
		control.RadioGroup(signalField(&p.family), control.RadioGroupProps{
			Label: tr("More chart styles"), Horizontal: true,
			Options: localizedOptions([]control.Option{
				{Value: "line", Label: "Line"}, {Value: "area", Label: "Area"},
				{Value: "pie", Label: "Pie"}, {Value: "donut", Label: "Donut"},
				{Value: "radar", Label: "Radar"}, {Value: "radial", Label: "Radial"},
			}),
		}).Style(style.Wrap(true), style.MinWidth(0))
		label := tr("Visitor story")
		display.ChartFrom(func() display.ChartProps {
			family := signalField(&p.family).Get()
			updated := signalField(&p.storyUpdated).Get()
			props := display.ChartProps{
				Kind: display.LineChart, Label: label, Height: 240, Legend: true,
				Animation: display.ChartAnimationProps{Disabled: !signalField(&p.animate).Get()},
				Selected:  signalField(&p.familySelected),
				Labels:    []string{"January", "February", "March", "April", "May", "June"},
				Series: []display.ChartSeries{
					{Name: "Desktop", Values: []float64{186, 305, 237, 73, 209, 214}},
					{Name: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
				Cartesian: display.ChartCartesianProps{FormatCategory: func(label string) string {
					letters := []rune(label)
					return string(letters[:min(3, len(letters))])
				}},
			}
			if updated {
				props.Series[0].Values = []float64{286, 145, 312, 173, 126, 280}
				props.Series[1].Values = []float64{140, 110, 240, 86, 210, 90}
			}
			switch family {
			case "area":
				props.Kind, props.Stacked = display.AreaChart, true
			case "pie", "donut", "radial":
				props.Kind = display.PieChart
				if family == "donut" {
					props.Kind = display.DonutChart
				} else if family == "radial" {
					props.Kind = display.RadialChart
				}
				props.Labels = []string{"Chrome", "Safari", "Firefox", "Edge", "Other"}
				props.Series = []display.ChartSeries{{Name: "Visitors", Values: []float64{275, 200, 187, 173, 90}}}
				if updated {
					props.Series[0].Values = []float64{160, 310, 125, 240, 185}
				}
			case "radar":
				props.Kind = display.RadarChart
			}
			return props
		}).Style(style.NoShrink(true))
		ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			updated := signalField(&p.storyUpdated)
			control.Button(tr("Update story counts"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).
				Disabled(updated.Get).OnClick(func() { updated.Set(true) })
			control.Button(tr("Restore story counts"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).
				Disabled(func() bool { return !updated.Get() }).OnClick(func() { updated.Set(false) })
		})
	}).Label(tr("Chart style explorer"))
}
