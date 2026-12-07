package display

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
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
	TickContent func(ChartAxisTick)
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
	Color       style.Color
	// Style supplies paint and native mark content. Animation uses a copy
	// of its paint values.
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
	Selected *ui.Signal[int]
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
	palette        *[5]style.Color
	// InnerRadius is the donut hole fraction (default .6), clamped to 0.. .9.
	InnerRadius float32
	// MaxValue is the radial/radar domain maximum; zero derives it from data.
	MaxValue float64
	// CategoryColors overrides fills in pie/donut/unstacked radial plots and
	// single-series bars. That bar mode also uses category legend/tooltip colors.
	CategoryColors []style.Color
}

type ChartLegendItem struct {
	Label string
	Color style.Color
}
type ChartTooltipItem struct {
	Label string
	Value float64
	Color style.Color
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
func ChartLegend(items []ChartLegendItem) ui.Element {
	return chartLegendFrom(func() []ChartLegendItem { return items })
}

func chartLegendFrom(read func() []ChartLegendItem) ui.Element {
	type row struct {
		ChartLegendItem
		key tableIdentity
	}
	items := ui.NewMemoFunc(func() []row {
		source := read()
		rows := make([]row, len(source))
		seen := make(map[string]int)
		for i, item := range source {
			rows[i] = row{item, tableIdentityFor(1, item.Label, i, seen)}
		}
		return rows
	}, nil)
	empty := func() bool { return len(items.Get()) == 0 }
	// Retain native wrapping so narrow charts keep complete legend items
	// readable; the source's unconstrained single-line layout can overflow.
	return ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.Center),
		style.Gap(16), style.Padding(12, 0, 0, 0), style.FontSize(12), style.LineHeight(4.0/3)).
		Role(ui.RoleGroup).Label("Chart legend").Hidden(empty).AccessHidden(empty).Children(func() {
		ui.ForStore(items, func(item row) tableIdentity { return item.key }, func(item *ui.Store[row]) {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.NoShrink(true), style.Radius(2),
					style.Background(func() style.Color { return item.Get().Color })).AccessHidden(true)
				if label := item.Peek().Label; label != "" {
					ui.Text(label)
				}
			})
		})
	})
}

// ChartTooltip provides the shadcn surface and series indicators. It can be
// used by TooltipContent to compose custom values without replacing selection.
func ChartTooltip(data ChartTooltipData) ui.Element {
	if len(data.Items) == 0 {
		return ui.Box().Style(style.Width(0), style.Height(0)).Hidden(true).IgnoreInput(true).AccessHidden(true)
	}
	t := theme.TokensOf()
	format := chartTooltipFormat(data.FormatValue)
	return chartTooltipSurface(t).Children(func() {
		if data.Label != "" {
			ui.Text(data.Label).Style(style.FontWeight(500))
		}
		for _, item := range data.Items {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(10), style.Height(10), style.NoShrink(true), style.Radius(2), style.Background(item.Color)).AccessHidden(true)
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Justify(style.SpaceBetween), style.Align(style.Center), style.LineHeight(1)).Children(func() {
					if item.Label != "" {
						ui.Text(item.Label).Style(style.TextColor(t.MutedForeground))
					}
					ui.Text(format(item.Value)).Style(style.Font("monospace"), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(t.Foreground))
				})
			})
		}
	})
}

// Chart renders native GPU paths/marks, with one keyboard stop for inspection.
// Arrows/Home/End move between valid categories and Escape clears selection.
// Pie, donut and radial plots use non-negative finite values; missing Cartesian
// observations break a line rather than inventing a measurement.
func Chart(p ChartProps) ui.Element {
	return ChartFrom(func() ChartProps { return p })
}

// ChartFrom reads chart properties from signals. When the plot changes,
// its geometry animates from the last painted values.
func ChartFrom(read func() ChartProps) ui.Element {
	selection := ui.NewSignal(-1)
	config, scoped := chartCompositionScopes.Load(ui.Current())
	tokens := theme.TokensReader()
	properties := ui.NewMemoFunc(func() *ChartProps {
		p := read()
		if p.Selected == nil {
			p.Selected = selection
		}
		if !p.Stacked && len(p.Series) > 1 && (p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart) {
			p.Series = p.Series[:1]
		}
		palette := tokens().Charts()
		p.palette = &palette
		if scoped && p.TooltipContent != nil {
			build := p.TooltipContent
			p.TooltipContent = func(data ChartTooltipData) {
				withChartConfig(config.(ChartConfig), func() { build(data) })
			}
		}
		return &p
	}, nil)
	var inspected ui.Element
	remember := func(plot ui.Element) {
		if inspected.Valid() && inspected != plot && inspected.Focused() {
			plot.AutoFocus(ui.FocusOptions{PreventScroll: true})
		}
		inspected = plot
	}
	type mountKey struct {
		profile   int
		selection *ui.Signal[int]
	}
	keyOf := func(p *ChartProps) mountKey {
		key := mountKey{selection: p.Selected}
		if p.Kind >= PieChart && p.Kind <= RadialChart {
			key.profile = 1
			if p.Polar != nil {
				key.profile = 2
			}
		}
		return key
	}
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).Children(func() {
		ui.DynamicOn(func() mountKey { return keyOf(properties.Get()) }, func(key mountKey) {
			current := ui.Untrack(properties.Get)
			read := func() *ChartProps {
				if p := properties.Get(); keyOf(p) == key {
					current = p
				}
				return current
			}
			animation := &chartGeometryAnimation{}
			switch key.profile {
			case 0:
				cartesianChartFrom(read, key.selection, tokens, animation, remember)
			case 1:
				polarChartFrom(read, key.selection, tokens, animation, remember)
			case 2:
				chartSourcePolarFrom(read, key.selection, tokens, animation, remember)
			}
			chartLegendFrom(func() []ChartLegendItem {
				p := read()
				if p.Legend {
					return chartLegendItems(*p)
				}
				return nil
			})
		})
	})
}

func chartHeight(height float32) float32 {
	if height <= 0 || !finite(float64(height)) {
		return 220
	}
	return height
}

func chartFormat(v float64) string { return fmt.Sprintf("%g", v) }
func finite(v float64) bool        { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func chartColor(p ChartProps, series int) style.Color {
	if series >= 0 && series < len(p.Series) && p.Series[series].Color != (style.Color{}) {
		return p.Series[series].Color
	}
	return chartPaletteColor(p, series)
}

func chartPaletteColor(p ChartProps, index int) style.Color {
	if p.palette != nil {
		return p.palette[max(0, index)%len(p.palette)]
	}
	colors := theme.TokensOf().Charts()
	return colors[max(0, index)%len(colors)]
}
func seriesName(p ChartProps, i int) string {
	if p.Series[i].Name != "" {
		return p.Series[i].Name
	}
	return fmt.Sprintf("Series %d", i+1)
}
func chartLegendItems(p ChartProps) []ChartLegendItem {
	var items []ChartLegendItem
	if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart && !p.Stacked || chartCategoryFills(p) {
		for i, label := range p.Labels {
			items = append(items, ChartLegendItem{label, categoryColor(p, i)})
		}
	} else {
		for i := range p.Series {
			items = append(items, ChartLegendItem{seriesName(p, i), chartColor(p, i)})
		}
	}
	return items
}
func categoryColor(p ChartProps, index int) style.Color {
	if index >= 0 && index < len(p.CategoryColors) && p.CategoryColors[index] != (style.Color{}) {
		return p.CategoryColors[index]
	}
	return chartPaletteColor(p, index)
}
func tooltipData(p ChartProps, index int) ChartTooltipData {
	d := ChartTooltipData{Index: -1, FormatValue: p.FormatValue}
	if index < 0 || index >= len(p.Labels) {
		return d
	}
	d.Label, d.Index = p.Labels[index], index
	for j, s := range p.Series {
		if index >= len(s.Values) || !finite(s.Values[index]) {
			continue
		}
		color := chartColor(p, j)
		if chartCategoryFills(p) {
			color = categoryColor(p, index)
		}
		if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart || p.Kind == RadarChart {
			if s.Values[index] < 0 {
				continue
			}
			if p.Kind == PieChart || p.Kind == DonutChart || p.Kind == RadialChart && !p.Stacked {
				color = categoryColor(p, index)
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
	d := tooltipData(p, index)
	format := chartTooltipFormatIn(c, d.FormatValue)
	parts := []string{d.Label}
	for _, v := range d.Items {
		parts = append(parts, v.Label+": "+format(v.Value))
	}
	return strings.Join(parts, ", ")
}
func chartTooltipAt(p ChartProps, index int, anchors ...func() chartTooltipAnchor) {
	if p.HideTooltip || index < 0 {
		return
	}
	d := tooltipData(p, index)
	if len(d.Items) == 0 {
		return
	}
	tip := ui.Column().Style(style.Position(style.Absolute), style.Top(8), style.Left(8), style.ZIndex(10)).IgnoreInput(true).AccessHidden(true)
	if p.TooltipFollowInspection && len(anchors) > 0 {
		chartPositionTooltip(tip, anchors[0])
	}
	tip.Children(func() {
		if p.TooltipContent != nil {
			p.TooltipContent(d)
		} else {
			ChartTooltip(d)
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
	categoryColors, seriesColors []style.Color
	muted, foreground, border    style.Color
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

func preparePolarPaint(p ChartProps, selected int, t *theme.Tokens) polarPaintSnapshot {
	paint := polarPaintSnapshot{kind: p.Kind, selected: selected, count: len(p.Labels), muted: t.Muted, foreground: t.Foreground, border: t.Border}
	paint.categoryColors = make([]style.Color, len(p.Labels))
	for i := range paint.categoryColors {
		paint.categoryColors[i] = categoryColor(p, i)
	}
	paint.seriesColors = make([]style.Color, len(p.Series))
	for j := range paint.seriesColors {
		paint.seriesColors[j] = chartColor(p, j)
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

func polarChartFrom(read func() *ChartProps, selected *ui.Signal[int], tokens func() *theme.Tokens, animation *chartGeometryAnimation, mounted func(ui.Element)) ui.Element {
	area := ui.Box().Style(style.Width(func() float32 { return chartHeight(read().Height) }), style.MaxWidth(style.Percent(100)),
		style.AspectRatio(1), style.AlignSelf(style.Center)).Label(func() string { return chartAccessibleLabel(read()) }).
		Role(ui.RoleGroup).Description("Use arrow keys to inspect categories; Home and End move to the first and last category; Escape clears inspection.")
	valid := ui.NewMemoFunc(func() []int {
		p := *read()
		if p.Kind == RadarChart || p.Kind == RadialChart {
			return chartSourcePolarValid(p)
		}
		return validCategories(p, true)
	}, slices.Equal)
	pointerValid := ui.NewMemoFunc(func() []int {
		p := *read()
		if p.Kind == PieChart || p.Kind == DonutChart {
			var indices []int
			for i := range p.Labels {
				for _, series := range p.Series {
					if i < len(series.Values) && finite(series.Values[i]) && series.Values[i] >= 0 {
						indices = append(indices, i)
						break
					}
				}
			}
			return indices
		}
		return valid.Get()
	}, slices.Equal)
	clock, run := chartLiveClock(area, read, animation)
	paint := ui.NewMemoFunc(func() polarPaintSnapshot {
		p := *read()
		value := preparePolarPaint(p, selected.Get(), tokens())
		animatePolarPaint(animation, clock(), p, &value)
		return value
	}, nil)
	c := ui.Current()
	inspectPolar(area, selected, clock, valid.Get, func(x, y float32, r ui.Rect) int {
		hit := polarAnimatedHit(*read(), paint.Get(), x, y, r)
		if !slices.Contains(pointerValid.Get(), hit) {
			return -1
		}
		return hit
	}, func(i int) string { return describeChart(c, *read(), i) }, nil)
	if mounted != nil {
		mounted(area)
	}
	ui.Watch(func() bool { i := selected.Get(); return i < -1 || i >= len(read().Labels) }, func(reset, _ bool) {
		if reset {
			selected.Set(-1)
		}
	})
	area.Draw(func(painter *ui.Painter, bounds ui.Rect) { paint.Get().draw(painter, bounds) })
	ui.Effect(func() {
		paint.Get()
		area.Repaint()
		if animation.active() {
			run()
		}
	})
	return area.Children(func() {
		ui.Dynamic(func() {
			p := read()
			if p.Kind == RadarChart && len(p.Labels) >= 3 {
				for i, label := range p.Labels {
					angle := 2 * math.Pi * float64(i) / float64(len(p.Labels))
					ui.Text(label).Style(style.Position(style.Absolute), style.Left(style.Percent(50+44*float32(math.Sin(angle)))),
						style.Top(style.Percent(50-44*float32(math.Cos(angle)))), style.MaxWidth(90), style.SingleLine(true), style.FontSize(11),
						style.TextColor(func() style.Color { return tokens().MutedForeground }), style.TranslatePercent(-50, -50)).IgnoreInput(true)
				}
			}
			_ = chartNumberLocaleIn(c)
			chartTooltipAt(*p, selected.Get())
		})
		ui.Show(func() bool { return len(valid.Get()) == 0 }, func() {
			ui.Text("No data").Style(style.FontSize(13), style.TextColor(func() style.Color { return tokens().MutedForeground }),
				style.Position(style.Absolute), style.Top(style.Percent(50)), style.Left(style.Percent(50)), style.TranslatePercent(-50, -50))
		})
	})
}

func chartAccessibleLabel(p *ChartProps) string {
	if p.Label == "" {
		return "Chart"
	}
	return p.Label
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

type chartPointer struct {
	x, y float32
	over bool
}

func inspectChart(area ui.Element, selected *ui.Signal[int], valid func() []int, navigate func(ui.Key) int, hit func(float32, float32, ui.Rect) int, describe func(int) string, extraKey func(ui.Key) bool) *ui.Signal[chartPointer] {
	c := ui.Current()
	pointer := ui.NewSignal(chartPointer{})
	area.Focusable().Value(func() string {
		if index := selected.Get(); index >= 0 {
			return describe(index)
		}
		return ""
	}).OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		choices := valid()
		current := selected.Peek()
		cursor := slices.Index(choices, current)
		if extraKey != nil && extraKey(ev.Key) {
			if index := selected.Peek(); index >= 0 {
				c.Announce(describe(index))
			}
			return true
		}
		step := navigate(ev.Key)
		switch {
		case step > 0:
			cursor++
		case step < 0:
			if cursor < 0 {
				cursor = len(choices)
			}
			cursor--
		case ev.Key == ui.KeyHome:
			cursor = 0
		case ev.Key == ui.KeyEnd:
			cursor = len(choices) - 1
		case ev.Key == ui.KeyEscape && current >= 0:
			selected.Set(-1)
			return true
		default:
			return false
		}
		if len(choices) == 0 {
			return false
		}
		pointer.Set(chartPointer{})
		next := choices[min(len(choices)-1, max(0, cursor))]
		selected.Set(next)
		if current != next {
			c.Announce(describe(next))
		}
		return true
	}).OnPointerMove(func(x, y float32) {
		if next := (chartPointer{x, y, true}); next != pointer.Peek() {
			pointer.Set(next)
			selected.Set(hit(x, y, area.LayoutBounds()))
		}
	}).OnHover(func(inside bool) {
		if !inside && pointer.Peek().over {
			pointer.Set(chartPointer{})
			selected.Set(-1)
		}
	})
	return pointer
}

func inspectPolar(area ui.Element, selected *ui.Signal[int], clock func() chartClock, valid func() []int, hit func(float32, float32, ui.Rect) int, describe func(int) string, extraKey func(ui.Key) bool) *ui.Signal[chartPointer] {
	pointer := inspectChart(area, selected, valid, func(key ui.Key) int {
		switch key {
		case ui.KeyRight, ui.KeyDown:
			return 1
		case ui.KeyLeft, ui.KeyUp:
			return -1
		}
		return 0
	}, hit, describe, extraKey)
	ui.Watch(clock, func(_, _ chartClock) {
		if at := pointer.Peek(); at.over {
			selected.Set(hit(at.x, at.y, area.LayoutBounds()))
		}
	})
	return pointer
}
