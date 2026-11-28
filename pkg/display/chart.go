package display

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ChartKind int

const (
	BarChart ChartKind = iota
	LineChart
	AreaChart
	PieChart
	DonutChart
	RadarChart
	RadialChart
)

// ChartOrientation chooses the direction in which BarChart values grow.
// The zero value preserves vertical bars. Other chart kinds ignore it.
type ChartOrientation uint8

const (
	ChartVertical ChartOrientation = iota
	ChartHorizontal
)

// ChartCartesianProps configures Cartesian axes and marks. Zero values keep
// existing axes, grid, cursor and radius. It has no effect on polar charts.
type ChartCartesianProps struct {
	HideValueAxis, HideCategoryAxis, HideGrid, HideCursor bool
	// ReversedCategory mirrors category positions while preserving logical data
	// indices and grouped series order. The zero value keeps physical LTR order.
	ReversedCategory bool
	// FormatCategory changes axis text only; inspection keeps original labels.
	FormatCategory func(string) string
	// FormatValue formats numeric axis ticks (fractions for normalized stacks).
	// Nil falls back to ChartProps.FormatValue; tooltips always keep raw data.
	FormatValue func(float64) string
	// CategoryAxisMaxWidth bounds category text. Horizontal bars default to 60
	// DIPs; vertical charts have no added cap. Invalid widths use that default.
	CategoryAxisMaxWidth float32
	// BarRadius nil or invalid (negative/nonfinite) uses 3 DIPs; 0 is square.
	BarRadius *float32
	// Margin is inside the chart's outer size, including its axes. Finite
	// negative insets expand that side, as in the source chart examples.
	Margin *ChartInsets
	// Curve's zero value preserves the existing monotone interpolation.
	Curve ChartCurve
	// PointScale places line/area endpoints at 0 and 1 instead of band centers.
	PointScale bool
	// BandPadding changes the fractions of a category step left between and
	// outside bars. GroupGap is the DIP gap between unstacked series (nil: 0).
	BandPadding *ChartBandPadding
	GroupGap    *float32
	// Axis gaps are DIPs; nil preserves 8. ValueTickCount defaults to 4.
	CategoryTickMargin, ValueTickMargin *float32
	// CategoryMinTickGap enables native font-aware tick thinning. It preserves
	// the last tick, as in the source's default preserveEnd axis policy.
	CategoryMinTickGap *float32
	ValueTickCount     int
	// TickContent runs during this build. It may build native text or icons.
	TickContent func(*ui.Context, ChartAxisTick)
	// Cursor nil preserves the inspection rule. Band fills the entire hovered
	// Bar category behind its marks, as the source Tooltip rectangle does.
	Cursor *ChartCursorProps
}

type ChartSeries struct {
	// Data optionally overrides ChartProps.Data for this series' original
	// tooltip rows (for example separate datasets in concentric Pie rings).
	Data []map[string]any
	// DataKey identifies this series in tooltip payloads; nil uses Name.
	DataKey any
	// TooltipName overrides the payload name (nil uses DataKey, then Name).
	TooltipName any
	Name        string
	Values      []float64
	Color       ui.Color
	// Style is evaluated during the current build; only copied paint values
	// and geometry are retained by animation and drawing.
	Style ChartSeriesStyle
}

type ChartProps struct {
	// Data optionally supplies original tooltip rows, indexed like Labels. Marks
	// continue to use Series.Values. A tooltip receives a detached JSON-like
	// snapshot of map[string]any / []any (including nested maps), []string,
	// []float64 and []int. Source rows must be acyclic. Other application-owned
	// objects stay opaque and borrowed, as in ChartPayloadItem.
	Data        []map[string]any
	Labels      []string
	Series      []ChartSeries
	Kind        ChartKind
	Orientation ChartOrientation
	Cartesian   ChartCartesianProps
	// Polar nil preserves the legacy polar profile; a non-nil configuration
	// enables source-oriented degrees, radii, sectors, axes and native content.
	Polar     *ChartPolarProps
	Animation ChartAnimationProps
	Height    float32
	Label     string
	// Stacked uses diverging stacks for bars/areas and concentric rings for
	// pies/donuts. Normalized uses shares of each category's total absolute
	// magnitude, preserving diverging positive/negative sides.
	Stacked, Normalized bool
	// Legend adds semantic series/category keys below the plot.
	Legend bool
	// Selected is a caller-owned category index; -1 means no inspected item.
	// Without it the chart keeps its own local selection, initially -1.
	Selected *int
	// TooltipFollowInspection positions content beside the inspected axis/mark
	// (or pointer), using the source 10-DIP gap and viewport edge flip. False
	// preserves the original fixed upper-left placement.
	TooltipFollowInspection bool
	// HideTooltip hides visual content without disabling keyboard inspection.
	HideTooltip bool
	// FormatValue overrides the localized tooltip and inspection format and
	// also supplies Cartesian axis text when no axis formatter is configured.
	FormatValue    func(float64) string
	TooltipContent func(ChartTooltipData)
	// InnerRadius is the donut hole fraction (default .6), clamped to 0.. .9.
	InnerRadius float32
	// MaxValue is the radial/radar domain maximum; zero derives it from data.
	MaxValue float64
	// CategoryColors overrides fills in pie/donut/unstacked radial plots and
	// single-series bars. That bar mode also uses category legend/tooltip colors.
	CategoryColors []ui.Color
}

type ChartLegendItem struct {
	Label string
	Color ui.Color
}
type ChartTooltipItem struct {
	Label string
	Value float64
	Color ui.Color
}
type ChartTooltipData struct {
	// Index is the logical category index, or -1 for an absent category.
	Index int
	// Payload contains detached metadata and the original Data row, suitable for
	// ChartTooltipContent formatters. Items remains the simple legacy view.
	Payload     []ChartPayloadItem
	Label       string
	Items       []ChartTooltipItem
	FormatValue func(float64) string
}

// ChartLegend exposes the same human-readable labels used by the marks and
// tooltip. It may also be composed separately from a plot.
func ChartLegend(c *ui.Context, items []ChartLegendItem) ui.Element {
	if len(items) == 0 {
		return ui.Box(c).Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
	}
	// Retain native wrapping so narrow charts keep complete legend items
	// readable; the source's unconstrained single-line layout can overflow.
	return ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Justify(ui.Center).Gap(16).Padding(12, 0, 0, 0).
		FontSize(12).LineHeight(4.0 / 3).Role(ui.RoleGroup).Label("Chart legend").Children(func() {
		for _, item := range items {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(8, 8).Shrink(0).Radius(2).Background(item.Color).AccessHidden(true)
				if item.Label != "" {
					ui.Text(c, item.Label)
				}
			})
		}
	})
}

// ChartTooltip provides the shadcn surface and series indicators. It can be
// used by TooltipContent to compose custom values without replacing selection.
func ChartTooltip(c *ui.Context, data ChartTooltipData) ui.Element {
	if len(data.Items) == 0 {
		return ui.Box(c).Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
	}
	t := theme.TokensOf(c)
	format := chartTooltipFormat(c, data.FormatValue)
	return ui.Column(c).Gap(6).MinWidth(128).Padding(6, 10).Radius(t.RadiusLG()).FontSize(12).LineHeight(4.0/3).
		Background(t.Background).Border(1, t.Border.Alpha(.5)).
		Shadow(0, 20, 25, -5, ui.RGBA(0, 0, 0, .1)).Shadow(0, 8, 10, -6, ui.RGBA(0, 0, 0, .1)).Children(func() {
		if data.Label != "" {
			ui.Text(c, data.Label).FontWeight(500)
		}
		for _, item := range data.Items {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(10, 10).Shrink(0).Radius(2).Background(item.Color).AccessHidden(true)
				ui.Row(c).Grow(1).MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).LineHeight(1).Children(func() {
					if item.Label != "" {
						ui.Text(c, item.Label).TextColor(t.MutedForeground)
					}
					ui.Text(c, format(item.Value)).Font("monospace").FontWeight(500).FontFeatures("tnum").TextColor(t.Foreground)
				})
			})
		}
	})
}

type chartInspection struct {
	hovering, pointer bool
	x, y              float32
	last              int
}

// Chart renders native GPU paths/marks, with one keyboard stop for inspection.
// Arrows/Home/End move between valid categories and Escape clears selection.
// Pie, donut and radial plots use non-negative finite values; missing Cartesian
// observations break a line rather than inventing a measurement.
func Chart(c *ui.Context, p ChartProps) ui.Element {
	// These unstacked polar plots paint one series. Derive the same input for
	// their domain, hit testing, tooltip and accessibility before building.
	if !p.Stacked && len(p.Series) > 1 && (p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart) {
		p.Series = p.Series[:1]
	}
	root := ui.Column(c).FillWidth().Gap(0)
	selected := p.Selected
	if selected == nil {
		selected = ui.Local(root, "chart-selection", func() int { return -1 })
	}
	if *selected < -1 || *selected >= len(p.Labels) {
		*selected = -1
	}
	height := p.Height
	if height <= 0 || !finite(float64(height)) {
		height = 220
	}
	return root.Children(func() {
		switch p.Kind {
		case PieChart, DonutChart, RadialChart, RadarChart:
			polarChart(c, p, selected, height)
		default:
			cartesianChart(c, p, selected, height)
		}
		if p.Legend {
			ChartLegend(c, chartLegendItems(c, p))
		}
	})
}

func chartFormat(v float64) string { return fmt.Sprintf("%g", v) }
func finite(v float64) bool        { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func chartColor(c *ui.Context, p ChartProps, series int) ui.Color {
	if series >= 0 && series < len(p.Series) && p.Series[series].Color != (ui.Color{}) {
		return p.Series[series].Color
	}
	colors := theme.TokensOf(c).Charts()
	return colors[max(0, series)%len(colors)]
}
func seriesName(p ChartProps, i int) string {
	if p.Series[i].Name != "" {
		return p.Series[i].Name
	}
	return fmt.Sprintf("Series %d", i+1)
}
func chartLegendItems(c *ui.Context, p ChartProps) []ChartLegendItem {
	var items []ChartLegendItem
	if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart && !p.Stacked || chartCategoryFills(p) {
		for i, label := range p.Labels {
			items = append(items, ChartLegendItem{label, categoryColor(c, p, i)})
		}
	} else {
		for i := range p.Series {
			items = append(items, ChartLegendItem{seriesName(p, i), chartColor(c, p, i)})
		}
	}
	return items
}
func categoryColor(c *ui.Context, p ChartProps, index int) ui.Color {
	if index >= 0 && index < len(p.CategoryColors) && p.CategoryColors[index] != (ui.Color{}) {
		return p.CategoryColors[index]
	}
	return chartColor(c, ChartProps{}, index)
}
func tooltipData(c *ui.Context, p ChartProps, index int) ChartTooltipData {
	d := ChartTooltipData{Index: -1, FormatValue: p.FormatValue}
	if index < 0 || index >= len(p.Labels) {
		return d
	}
	d.Label, d.Index = p.Labels[index], index
	for j, s := range p.Series {
		if index >= len(s.Values) || !finite(s.Values[index]) {
			continue
		}
		color := chartColor(c, p, j)
		if chartCategoryFills(p) {
			color = categoryColor(c, p, index)
		}
		if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart || p.Kind == RadarChart {
			if s.Values[index] < 0 {
				continue
			}
			if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart && !p.Stacked {
				color = categoryColor(c, p, index)
			}
		}
		d.Items = append(d.Items, ChartTooltipItem{seriesName(p, j), s.Values[index], color})
		key := s.DataKey
		if key == nil {
			key = seriesName(p, j)
		}
		name := s.TooltipName
		if name == nil {
			name = key
		}
		var row map[string]any
		rows := p.Data
		if s.Data != nil {
			rows = s.Data
		}
		if index < len(rows) {
			row = chartCopyPayloadRow(rows[index])
		}
		col := color
		d.Payload = append(d.Payload, ChartPayloadItem{Name: name, DataKey: key, Value: s.Values[index], Color: &col, Payload: row})
	}
	return d
}
func describeChart(c *ui.Context, p ChartProps, index int) string {
	d := tooltipData(c, p, index)
	format := chartTooltipFormat(c, d.FormatValue)
	parts := []string{d.Label}
	for _, v := range d.Items {
		parts = append(parts, v.Label+": "+format(v.Value))
	}
	return strings.Join(parts, ", ")
}
func chartTooltipAt(c *ui.Context, p ChartProps, index int, anchors ...chartTooltipAnchor) {
	if p.HideTooltip || index < 0 {
		return
	}
	d := tooltipData(c, p, index)
	if len(d.Items) == 0 {
		return
	}
	tip := ui.Column(c).Absolute().Top(8).Left(8).ZIndex(10).IgnoreInput(true).AccessHidden(true)
	if p.TooltipFollowInspection && len(anchors) > 0 {
		chartPositionTooltip(c, tip, anchors[0])
	}
	tip.Children(func() {
		if p.TooltipContent != nil {
			p.TooltipContent(d)
		} else {
			ChartTooltip(c, d)
		}
	})
}

func validCategories(p ChartProps, positive bool) []int {
	var out []int
	for i := range p.Labels {
		for j, s := range p.Series {
			if positive && !p.Stacked && j > 0 && p.Kind != RadarChart {
				break
			}
			if i < len(s.Values) && finite(s.Values[i]) && (!positive || s.Values[i] > 0) {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// stackSegments sanitizes non-finite values before passing them to the native
// stacking primitive; Infinity must not poison every segment in that category.
func stackSegments(p ChartProps) [][]chart.Segment {
	values := make([][]float64, len(p.Series))
	for j, s := range p.Series {
		values[j] = make([]float64, len(p.Labels))
		for i := range p.Labels {
			if i < len(s.Values) && finite(s.Values[i]) {
				values[j][i] = s.Values[i]
			}
		}
	}
	how := chart.StackStandard
	if p.Normalized {
		how = chart.StackNormalized
	}
	return chart.Stack(values, how)
}

func cartesianChart(c *ui.Context, p ChartProps, selected *int, height float32) ui.Element {
	m := chartMargins(p)
	root := ui.Box(c).Height(height).FillWidth().MinWidth(0)
	metrics := ui.Local(root, "chart-axis-layout", func() chartAxisLayout { return chartAxisLayout{} })
	if (p.Cartesian.CategoryMinTickGap != nil || p.Cartesian.GroupGap != nil) && !metrics.primed {
		metrics.primed = true
		c.Invalidate()
	}
	return root.Children(func() {
		plot := cartesianChartPlot(c, root, p, selected, metrics)
		plot.Absolute().Top(m.Top).Right(m.Right).Bottom(m.Bottom).Left(m.Left)
	})
}

func cartesianChartPlot(c *ui.Context, outer ui.Element, p ChartProps, selected *int, metrics *chartAxisLayout) ui.Element {
	t := theme.TokensOf(c)
	plot, scale := scaledChartValues(p)
	hi, lo := float64(0), float64(0)
	var stacked [][]chart.Segment
	if p.Stacked && p.Kind != LineChart {
		stacked = stackSegments(plot)
	}
	for j, s := range plot.Series {
		for i, v := range s.Values {
			if i >= len(p.Labels) {
				break
			}
			if finite(v) {
				if len(stacked) > 0 {
					lo = min(lo, stacked[j][i].Lo)
					hi = max(hi, stacked[j][i].Hi)
				} else {
					hi = max(hi, v)
					lo = min(lo, v)
				}
			}
		}
	}
	x := chart.NewBand(p.Labels...).Padding(.3, .15)
	if padding := p.Cartesian.BandPadding; padding != nil {
		x = x.Padding(chartFinite32(padding.Inner, .3), chartFinite32(padding.Outer, .15))
	}
	if p.Kind != BarChart && p.Cartesian.PointScale {
		x = x.Padding(1, 0)
	}
	y := cartesianValueScale(p, scale, lo, hi)
	direction := c.Direction()
	extent := metrics.bounds.W
	if horizontalBars(p) {
		extent = metrics.bounds.H
	}
	axes := cartesianAxes(c, p, x, y, direction, scale, extent)
	horizontal := horizontalBars(p)
	valid := validCategories(p, false)
	result := chart.Plot(c, axes, func(area ui.Element) {
		needsMetrics := p.Cartesian.CategoryMinTickGap != nil || p.Cartesian.GroupGap != nil
		if needsMetrics {
			bounds := area.LayoutBounds()
			if math.Abs(float64(bounds.W-metrics.bounds.W)) > .25 || math.Abs(float64(bounds.H-metrics.bounds.H)) > .25 {
				metrics.bounds = bounds
				c.Invalidate()
			}
		}
		label := p.Label
		if label == "" {
			label = "Chart"
		}
		description := "Use Left and Right arrows to inspect values; Home and End move to the first and last category; Escape clears inspection."
		if horizontal {
			description = "Use Up and Down arrows to inspect values; Home and End move to the first and last category; Escape clears inspection."
		}
		area.Label(label).Role(ui.RoleGroup).Description(description).Direction(direction)
		inspectCartesian(c, area, p, selected, x, valid)
		bandCursor := p.Kind == BarChart && p.Cartesian.Cursor != nil && p.Cartesian.Cursor.Band
		if *selected >= 0 && !p.Cartesian.HideCursor && bandCursor {
			step := float32(1)
			if len(p.Labels) > 1 {
				step = x.At(1) - x.At(0)
			}
			center := chartCategoryAt(p, x.At(*selected))
			span := chart.Span{Lo: center - step/2, Hi: center + step/2}
			color := t.Muted
			if p.Cartesian.Cursor.Color != nil {
				color = *p.Cartesian.Cursor.Color
			}
			if horizontal {
				chart.Rect(c, chart.Span{Lo: 0, Hi: 1}, horizontalBarBand(span)).Background(color).IgnoreInput(true).AccessHidden(true)
			} else {
				chart.Rect(c, span, chart.Span{Lo: 0, Hi: 1}).Background(color).IgnoreInput(true).AccessHidden(true)
			}
		}
		drawers := []func(*ui.Painter, ui.Rect){}
		if !p.Cartesian.HideGrid {
			gridScale := y
			gridScale.Format = nil
			gridTicks := gridScale.Ticks(chartTickCount(p))
			drawers = append(drawers, func(painter *ui.Painter, r ui.Rect) {
				for _, tick := range gridTicks {
					if horizontal {
						painter.Line(chart.X(r, tick.At), r.Y, chart.X(r, tick.At), r.Y+r.H, 1, t.Border.Alpha(.5))
					} else {
						painter.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, t.Border.Alpha(.5))
					}
				}
			})
		}

		plans := cartesianAnimationPlans(p, plot, x, y, stacked)
		if p.Kind == BarChart && !p.Stacked && p.Cartesian.GroupGap != nil && len(plans) > 1 {
			extent := area.LayoutBounds().W
			if horizontal {
				extent = area.LayoutBounds().H
			}
			if extent > 0 {
				chartGroupGap(plans, horizontal, chartNonnegative(p.Cartesian.GroupGap, 0)/extent)
			}
		}
		frames := animateChartGeometry(c, area, p.Kind, p.Animation, plans)
		for j, s := range plot.Series {
			color := chartColor(c, p, j)
			n := min(len(s.Values), len(p.Labels))
			frame := frames[j]
			if p.Kind == BarChart {
				for i := range n {
					if !finite(s.Values[i]) {
						continue
					}
					point := frame.points[i]
					// A source-filtered zero rectangle has no animated mark.
					if !point.valid {
						point = plans[j].points[i]
					}
					mark := motion.ApplyTransition(c, chart.Rect(c.Key(chartBarKey{j, i}), chart.Span{Lo: float32(point.v[0]), Hi: float32(point.v[1])}, chart.Span{Lo: float32(point.v[2]), Hi: float32(point.v[3])}).Background(barColor(c, p, j, i)).Radius(chartBarRadius(p)).Label(fmt.Sprintf("%s %s: %g", seriesName(p, j), p.Labels[i], p.Series[j].Values[i])))
					if *selected == i {
						mark.Opacity(.8)
					}
					chartStyleBar(c, p, j, chartDatum(p, j, i, point, barColor(c, p, j, i), *selected), mark)
				}
			} else {
				isArea := p.Kind == AreaChart
				paint := chartCartesianStyle(p, j, color)
				drawers = append(drawers, func(painter *ui.Painter, r ui.Rect) { drawStyledCartesian(painter, r, frame, isArea, paint) })
				if spec := s.Style.Dots; spec != nil && !frame.state.active {
					for i, point := range plans[j].points {
						if point.valid {
							chartBuildDot(c, p, j, i, point, color, *selected, false, spec)
						}
					}
				}
				if *selected >= 0 && *selected < len(plans[j].points) && plans[j].points[*selected].valid {
					// Source active dots use target points outside the animated
					// curve; tooltip/AX already describe the same latest data.
					point := plans[j].points[*selected]
					chartBuildDot(c, p, j, *selected, point, color, *selected, true, s.Style.ActiveDot)
				}
			}
			if !frame.state.active {
				chartBuildLabels(c, p, j, plans[j], *selected, color)
			}
		}

		services := c.Services()
		area.Draw(func(painter *ui.Painter, r ui.Rect) {
			// Size observation uses copied geometry plus weak window services,
			// never Context. It also catches a hidden plot becoming visible.
			if needsMetrics && (math.Abs(float64(r.W-metrics.bounds.W)) > .25 || math.Abs(float64(r.H-metrics.bounds.H)) > .25) {
				metrics.bounds = ui.Rect{W: r.W, H: r.H}
				services.Invalidate()
			}
			for _, draw := range drawers {
				draw(painter, r)
			}
		})
		if *selected >= 0 && !p.Cartesian.HideCursor && !bandCursor {
			if horizontal {
				chart.RuleY(c, 1-chartCategoryAt(p, x.At(*selected)), 1).Background(t.Border).IgnoreInput(true)
			} else {
				chart.RuleX(c, chartCategoryAt(p, x.At(*selected)), 1).Background(t.Border).IgnoreInput(true)
			}
		}
		chartTooltipAt(c, p, *selected, chartCartesianTooltipAnchor(c, area, outer, p, x, *selected))
	}).MinWidth(0).Gap(8).FontSize(12).Direction(ui.LeftToRight)
	categoryGap := chartNonnegative(p.Cartesian.CategoryTickMargin, 8)
	valueGap := chartNonnegative(p.Cartesian.ValueTickMargin, 8)
	if horizontal {
		result.GapX(categoryGap).GapY(valueGap)
	} else {
		result.GapX(valueGap).GapY(categoryGap)
	}
	return result
}

type plotSegment struct{ X, Y, Base []float32 }

// Non-finite measurements are missing observations, so a line must break at
// them rather than connect the observations on either side with invented data.
func finiteSegments(values []float64, x chart.Band, y chart.Linear) []plotSegment {
	var out []plotSegment
	var segment plotSegment
	flush := func() {
		if len(segment.X) > 0 {
			out = append(out, segment)
			segment = plotSegment{}
		}
	}
	for i, v := range values {
		if !finite(v) {
			flush()
			continue
		}
		segment.X = append(segment.X, x.At(i))
		segment.Y = append(segment.Y, y.At(v))
	}
	flush()
	return out
}
func stackedSegments(values []float64, stack []chart.Segment, x chart.Band, y chart.Linear) []plotSegment {
	var out []plotSegment
	var segment plotSegment
	flush := func() {
		if len(segment.X) > 0 {
			out = append(out, segment)
			segment = plotSegment{}
		}
	}
	for i, v := range values {
		if !finite(v) {
			flush()
			continue
		}
		segment.X = append(segment.X, x.At(i))
		segment.Y = append(segment.Y, y.At(stack[i].Hi))
		segment.Base = append(segment.Base, y.At(stack[i].Lo))
	}
	flush()
	return out
}

func polarGeometry(r ui.Rect) (float32, float32, float32) {
	return r.X + r.W/2, r.Y + r.H/2, max(0, min(r.W, r.H)/2-22)
}
func positiveValues(p ChartProps, series int) []float64 {
	values := make([]float64, len(p.Labels))
	if series >= len(p.Series) {
		return values
	}
	for i := range values {
		if i < len(p.Series[series].Values) && finite(p.Series[series].Values[i]) && p.Series[series].Values[i] > 0 {
			values[i] = p.Series[series].Values[i]
		}
	}
	return values
}

// Scale only geometry for extreme magnitudes. Tooltips retain caller values;
// axis labels undo this factor. This avoids overflowing a finite domain/stack.
func scaledChartValues(p ChartProps) (ChartProps, float64) {
	maxValue := 0.0
	for _, series := range p.Series {
		for i, v := range series.Values {
			if i < len(p.Labels) && finite(v) {
				maxValue = max(maxValue, math.Abs(v))
			}
		}
	}
	if maxValue == 0 || maxValue >= 1e-100 && maxValue <= 1e100 {
		return p, 1
	}
	q := p
	q.Series = make([]ChartSeries, len(p.Series))
	for j, series := range p.Series {
		q.Series[j] = series
		q.Series[j].Values = make([]float64, len(series.Values))
		for i, v := range series.Values {
			q.Series[j].Values[i] = v / maxValue
		}
	}
	if finite(q.MaxValue) && q.MaxValue > 0 {
		q.MaxValue /= maxValue
	}
	return q, maxValue
}
func pieSlices(values []float64) []chart.Slice {
	largest := 0.0
	for _, value := range values {
		if finite(value) {
			largest = max(largest, value)
		}
	}
	scaled := make([]float64, len(values))
	if largest > 0 {
		for i, value := range values {
			if finite(value) && value > 0 {
				scaled[i] = value / largest
			}
		}
	}
	return chart.Pie(scaled, .025)
}
func polarMaximum(p ChartProps) float64 {
	if finite(p.MaxValue) && p.MaxValue > 0 {
		return p.MaxValue
	}
	hi := 1.0
	for _, s := range p.Series {
		for i, v := range s.Values {
			if i < len(p.Labels) && finite(v) {
				hi = max(hi, v)
			}
		}
	}
	return hi
}

// polarPaintSnapshot contains only resolved colors and numeric geometry data.
// The painter runs after scoped Children have restored Context.Theme, so it
// must not retain Context or ChartProps callbacks and resolve a theme there.
type polarPaintSnapshot struct {
	kind                         ChartKind
	selected, count              int
	inner                        float32
	categoryColors, seriesColors []ui.Color
	muted, foreground, border    ui.Color
	pies                         []polarPiePaint
	radialValues                 []float64
	radialStacks                 [][]chart.Segment
	radialAngles                 [][]chart.Slice
	radarPoints                  [][]chartGeometryDatum
	radarValues                  [][]float64
	maximum                      float64
}

type polarPiePaint struct {
	values []float64
	slices []chart.Slice
}

func preparePolarPaint(c *ui.Context, p ChartProps, selected int) polarPaintSnapshot {
	t := theme.TokensOf(c)
	paint := polarPaintSnapshot{kind: p.Kind, selected: selected, count: len(p.Labels), muted: t.Muted, foreground: t.Foreground, border: t.Border}
	paint.categoryColors = make([]ui.Color, len(p.Labels))
	for i := range paint.categoryColors {
		paint.categoryColors[i] = categoryColor(c, p, i)
	}
	paint.seriesColors = make([]ui.Color, len(p.Series))
	for j := range paint.seriesColors {
		paint.seriesColors[j] = chartColor(c, p, j)
	}
	plot, _ := scaledChartValues(p)
	switch p.Kind {
	case PieChart, DonutChart:
		rings := min(len(p.Series), 1)
		if p.Stacked {
			rings = len(p.Series)
		}
		if p.Kind == DonutChart {
			paint.inner = p.InnerRadius
			if paint.inner <= 0 {
				paint.inner = .6
			}
			paint.inner = min(.9, max(0, paint.inner))
		}
		paint.pies = make([]polarPiePaint, rings)
		for j := range paint.pies {
			values := positiveValues(p, j)
			paint.pies[j] = polarPiePaint{values: values, slices: pieSlices(values)}
		}
	case RadialChart:
		paint.radialValues = positiveValues(plot, 0)
		paint.maximum = polarMaximum(plot)
		if p.Stacked {
			positive := plot
			positive.Normalized = false
			positive.Series = make([]ChartSeries, len(plot.Series))
			for j, series := range plot.Series {
				positive.Series[j] = series
				positive.Series[j].Values = positiveValues(plot, j)
			}
			paint.radialStacks = stackSegments(positive)
			if p.MaxValue <= 0 {
				for _, series := range paint.radialStacks {
					for _, seg := range series {
						paint.maximum = max(paint.maximum, seg.Hi)
					}
				}
			}
		}
	case RadarChart:
		paint.maximum = polarMaximum(plot)
		paint.radarValues = make([][]float64, len(plot.Series))
		for j, series := range plot.Series {
			paint.radarValues[j] = append([]float64(nil), series.Values...)
		}
	}
	return paint
}

func (paint polarPaintSnapshot) draw(painter *ui.Painter, r ui.Rect) {
	cx, cy, radius := polarGeometry(r)
	if radius <= 0 {
		return
	}
	switch paint.kind {
	case PieChart, DonutChart:
		rings := len(paint.pies)
		if rings == 0 {
			return
		}
		for j, ring := range paint.pies {
			outerR := radius - float32(j)*(radius*(1-paint.inner))/float32(rings)
			innerR := radius - float32(j+1)*(radius*(1-paint.inner))/float32(rings)
			if rings > 1 {
				innerR += 2
			}
			for i, slice := range ring.slices {
				if slice.End-slice.Start <= slice.Pad {
					continue
				}
				outer := outerR
				if paint.selected == i {
					outer += 3
				}
				painter.FillPath(chart.Sector(cx, cy, innerR, outer, slice), paint.categoryColors[i])
			}
		}
	case RadialChart:
		count := len(paint.radialValues)
		if count == 0 {
			return
		}
		band := radius / float32(count+1)
		for i := range paint.radialValues {
			outer := radius - float32(i)*band
			inner := outer - band*.65
			track := chart.Slice{Start: 0, End: 2 * math.Pi}
			painter.FillPath(chart.Sector(cx, cy, inner, outer, track), paint.muted)
			if len(paint.radialStacks) > 0 {
				for j := range paint.radialStacks {
					slice := paint.radialAngles[j][i]
					painter.FillPath(chart.Sector(cx, cy, inner, outer, slice), paint.seriesColors[j])
				}
				if paint.selected == i {
					painter.StrokePath(chart.Sector(cx, cy, inner, outer, track), 2, paint.foreground)
				}
			} else {
				slice := paint.radialAngles[0][i]
				painter.FillPath(chart.Sector(cx, cy, inner, outer, slice), paint.categoryColors[i])
				if paint.selected == i {
					painter.StrokePath(chart.Sector(cx, cy, inner, outer, slice), 2, paint.foreground)
				}
			}
		}
	case RadarChart:
		count := paint.count
		if count < 3 {
			return
		}
		for level := 1; level <= 4; level++ {
			path := radarPath(cx, cy, radius*float32(level)/4, count, nil, paint.maximum)
			painter.StrokePath(path, 1, paint.border)
		}
		for i := range count {
			px, py := chart.Polar(cx, cy, radius, 2*math.Pi*float64(i)/float64(count))
			painter.Line(cx, cy, px, py, 1, paint.border)
		}
		for j, points := range paint.radarPoints {
			color := paint.seriesColors[j]
			complete := len(points) == count
			for _, point := range points {
				if !point.valid {
					complete = false
					break
				}
			}
			path := chartRadarGeometryPath(cx, cy, radius, points, complete)
			if complete {
				painter.FillPath(path, color.Alpha(.15))
			}
			painter.StrokePath(path, 2, color)
			if paint.selected >= 0 && paint.selected < len(points) && points[paint.selected].valid {
				point := points[paint.selected]
				painter.FillPath((&ui.Path{}).Circle(cx+float32(point.v[0])*radius, cy+float32(point.v[1])*radius, 4), color)
			}
		}
	}
}

func polarChart(c *ui.Context, p ChartProps, selected *int, height float32) ui.Element {
	if p.Polar != nil {
		return chartSourcePolar(c, p, selected, height)
	}
	t := theme.TokensOf(c)
	label := p.Label
	if label == "" {
		label = "Chart"
	}
	area := ui.Box(c).Width(height).MaxWidthPercent(100).AspectRatio(1).AlignSelf(ui.Center).Label(label).Role(ui.RoleGroup).Description("Use arrow keys to inspect categories; Home and End move to the first and last category; Escape clears inspection.")
	valid := validCategories(p, true)
	if p.Kind == RadarChart || p.Kind == RadialChart {
		valid = nil
		for i := range p.Labels {
			for j, s := range p.Series {
				if p.Kind == RadialChart && !p.Stacked && j > 0 {
					break
				}
				if i < len(s.Values) && finite(s.Values[i]) && s.Values[i] >= 0 {
					valid = append(valid, i)
					break
				}
			}
		}
	}
	pointerValid := valid
	if p.Kind == PieChart || p.Kind == DonutChart {
		pointerValid = nil
		for i := range p.Labels {
			for _, series := range p.Series {
				if i < len(series.Values) && finite(series.Values[i]) && series.Values[i] >= 0 {
					pointerValid = append(pointerValid, i)
					break
				}
			}
		}
	}
	paint := preparePolarPaint(c, p, *selected)
	animatePolarPaint(c, area, p, &paint)
	inspectPolar(c, area, selected, valid, pointerValid, func(x, y float32, r ui.Rect) int { return polarAnimatedHit(p, paint, x, y, r) }, func(i int) string { return describeChart(c, p, i) })
	paint.selected = *selected
	area.Draw(paint.draw)
	return area.Children(func() {
		if p.Kind == RadarChart && len(p.Labels) >= 3 {
			for i, label := range p.Labels {
				angle := 2 * math.Pi * float64(i) / float64(len(p.Labels))
				ui.Text(c, label).Absolute().LeftPercent(50+44*float32(math.Sin(angle))).TopPercent(50-44*float32(math.Cos(angle))).TranslatePercent(-50, -50).MaxWidth(90).SingleLine().FontSize(11).TextColor(t.MutedForeground).IgnoreInput(true)
			}
		}
		chartTooltipAt(c, p, *selected)
		if len(valid) == 0 {
			ui.Text(c, "No data").FontSize(13).TextColor(t.MutedForeground).Absolute().TopPercent(50).LeftPercent(50).TranslatePercent(-50, -50)
		}
	})
}

func radarPath(cx, cy, radius float32, count int, values []float64, maxValue float64) *ui.Path {
	path := &ui.Path{}
	for i := range count {
		at := float64(1)
		if values != nil {
			at = 0
			if i < len(values) && finite(values[i]) {
				at = min(1, max(0, values[i]/maxValue))
			}
		}
		x, y := chart.Polar(cx, cy, radius*float32(at), 2*math.Pi*float64(i)/float64(max(1, count)))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return path.Close()
}

func radarMissingPaths(cx, cy, radius float32, count int, values []float64, maxValue float64) []*ui.Path {
	var out []*ui.Path
	var path *ui.Path
	for i := range count {
		if i >= len(values) || !finite(values[i]) || values[i] < 0 {
			path = nil
			continue
		}
		x, y := chart.Polar(cx, cy, radius*float32(min(1, max(0, values[i]/maxValue))), 2*math.Pi*float64(i)/float64(count))
		if path == nil {
			path = (&ui.Path{}).MoveTo(x, y)
			out = append(out, path)
		} else {
			path.LineTo(x, y)
		}
	}
	return out
}

func polarHit(p ChartProps, x, y float32, r ui.Rect) int {
	// PointerPosition is relative to the element; use a relative plot box.
	cx, cy, radius := polarGeometry(ui.Rect{W: r.W, H: r.H})
	dx, dy := x-cx, y-cy
	distance := float32(math.Hypot(float64(dx), float64(dy)))
	if distance > radius+3 || radius <= 0 {
		return -1
	}
	switch p.Kind {
	case PieChart, DonutChart:
		inner := float32(0)
		if p.Kind == DonutChart {
			inner = p.InnerRadius
			if inner <= 0 {
				inner = .6
			}
			inner = min(.9, max(0, inner))
		}
		if distance < radius*inner {
			return -1
		}
		rings := min(len(p.Series), 1)
		if p.Stacked {
			rings = len(p.Series)
		}
		if rings == 0 {
			return -1
		}
		ring := min(rings-1, int((radius-distance)/(radius*(1-inner)/float32(rings))))
		if ring < 0 {
			return -1
		}
		slices := pieSlices(positiveValues(p, ring))
		if i, ok := chart.SliceAt(slices, dx, dy, radius*inner, radius+3); ok {
			return i
		}
	case RadialChart:
		count := len(p.Labels)
		if count == 0 {
			return -1
		}
		band := radius / float32(count+1)
		index := int((radius - distance) / band)
		if index >= 0 && index < count {
			outer := radius - float32(index)*band
			if distance >= outer-band*.65 {
				return index
			}
		}
	case RadarChart:
		if distance < 5 {
			return -1
		}
		angle := math.Atan2(float64(dx), float64(-dy))
		if angle < 0 {
			angle += 2 * math.Pi
		}
		if len(p.Labels) > 0 {
			return int(math.Floor(angle/(2*math.Pi)*float64(len(p.Labels))+.5)) % len(p.Labels)
		}
	}
	return -1
}

func inspectPolar(c *ui.Context, area ui.Element, index *int, valid, pointerValid []int, hit func(float32, float32, ui.Rect) int, describe func(int) string) {
	area.Focusable()
	st := ui.Local(area, "polar-inspection", func() chartInspection { return chartInspection{last: -1} })
	if !slices.Contains(valid, *index) && !(st.pointer && slices.Contains(pointerValid, *index)) {
		*index = -1
	}
	cursor := slices.Index(valid, *index)
	keyboard := false
	move := func(at int) {
		if len(valid) > 0 {
			*index = valid[max(0, min(len(valid)-1, at))]
			keyboard = true
		}
	}
	switch {
	case area.Shortcut(0, ui.KeyRight) || area.Shortcut(0, ui.KeyDown):
		move(cursor + 1)
	case area.Shortcut(0, ui.KeyLeft) || area.Shortcut(0, ui.KeyUp):
		if cursor < 0 {
			move(len(valid) - 1)
		} else {
			move(cursor - 1)
		}
	case area.Shortcut(0, ui.KeyHome):
		move(0)
	case area.Shortcut(0, ui.KeyEnd):
		move(len(valid) - 1)
	case area.Shortcut(0, ui.KeyEscape):
		*index = -1
		keyboard = true
	}
	if keyboard {
		st.pointer = false
	}
	if x, y, over := area.PointerPosition(); over {
		if !keyboard && (st.pointer || !st.hovering || x != st.x || y != st.y) {
			candidate := hit(x, y, area.LayoutBounds())
			*index = -1
			if slices.Contains(pointerValid, candidate) {
				*index = candidate
			}
			st.pointer = true
		}
		st.hovering, st.x, st.y = true, x, y
	} else if st.hovering {
		st.hovering, st.pointer = false, false
		*index = -1
	}
	if *index >= 0 {
		value := describe(*index)
		area.Value(value)
		if keyboard && st.last != *index {
			c.Announce(value)
		}
	}
	st.last = *index
}
