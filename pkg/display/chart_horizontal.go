package display

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func chartCategoryAt(p ChartProps, at float32) float32 {
	if p.Cartesian.ReversedCategory {
		return 1 - at
	}
	return at
}
func chartCategoryBand(p ChartProps, span chart.Span) chart.Span {
	if p.Cartesian.ReversedCategory {
		return chart.Span{Lo: 1 - span.Hi, Hi: 1 - span.Lo}
	}
	return span
}
func horizontalBars(p ChartProps) bool { return p.Kind == BarChart && p.Orientation == ChartHorizontal }
func chartCategoryFills(p ChartProps) bool {
	return p.Kind == BarChart && len(p.Series) == 1 && len(p.CategoryColors) > 0
}
func barColor(p ChartProps, series, category int) s.Color {
	if chartCategoryFills(p) {
		return categoryColor(p, category)
	}
	return chartColor(p, series)
}

type chartBarKey struct {
	Series, Category int
	Custom           uintptr
}

func chartBarRadius(p ChartProps) float32 {
	if v := p.Cartesian.BarRadius; v != nil && finite(float64(*v)) && *v >= 0 {
		return *v
	}
	return 3
}

// A band scale grows from zero. Plot Y fractions grow upward, so reflect the
// category band after grouping it to keep both categories and series top down.
func horizontalBarBand(band chart.Span) chart.Span {
	return chart.Span{Lo: 1 - band.Hi, Hi: 1 - band.Lo}
}

func cartesianAxes(c *ui.Context, p ChartProps, band chart.Band, value chart.Linear, direction ui.Direction, locale string, scale float64, extent float32) chart.Axes {
	var categoryTicks []chart.Tick
	if !p.Cartesian.HideCategoryAxis {
		categoryTicks = band.Ticks()
	}
	for i := range categoryTicks {
		categoryTicks[i].At = chartCategoryAt(p, categoryTicks[i].At)
		if horizontalBars(p) {
			categoryTicks[i].At = 1 - categoryTicks[i].At
		}
		if p.Cartesian.FormatCategory != nil {
			categoryTicks[i].Label = p.Cartesian.FormatCategory(categoryTicks[i].Label)
		}
	}
	if p.Cartesian.CategoryMinTickGap != nil {
		gap := chartNonnegative(p.Cartesian.CategoryMinTickGap, 0)
		slices.SortStableFunc(categoryTicks, func(a, b chart.Tick) int {
			aa, bb := a.At, b.At
			if horizontalBars(p) {
				aa, bb = 1-aa, 1-bb
			}
			if aa < bb {
				return -1
			}
			if aa > bb {
				return 1
			}
			return 0
		})
		kept := make([]chart.Tick, 0, len(categoryTicks))
		edge := float32(math.Inf(1))
		for i := len(categoryTicks) - 1; i >= 0; i-- {
			tick := categoryTicks[i]
			line := c.ShapeText(tick.Label, s.FontSize(12), 0)
			w, h := line.Width, line.Height
			at, size := tick.At, w
			if horizontalBars(p) {
				at, size = 1-tick.At, h
			}
			center := at * extent
			if len(kept) == 0 || center+size/2+gap <= edge {
				kept = append(kept, tick)
				edge = center - size/2
			}
		}
		slices.Reverse(kept)
		categoryTicks = kept
	}
	var valueTicks []chart.Tick
	if !p.Cartesian.HideValueAxis {
		valueTicks = value.Ticks(chartTickCount(p))
		if p.Cartesian.FormatValue == nil && p.FormatValue == nil {
			for i := range valueTicks {
				valueTicks[i].Label = chartNumberLabel(locale, valueTicks[i].Label)
			}
		}
	}
	axes := chart.Axes{Left: valueTicks, Bottom: categoryTicks}
	if horizontalBars(p) {
		axes.Left, axes.Bottom = categoryTicks, valueTicks
	}
	cap := p.Cartesian.CategoryAxisMaxWidth
	if !finite(float64(cap)) || cap <= 0 {
		cap = 0
		if horizontalBars(p) {
			cap = 60
		}
	}
	axes.Label = func(side chart.Side, tick chart.Tick) {
		categorySide := side == chart.Bottom
		if horizontalBars(p) {
			categorySide = side == chart.Left
		}
		margin := chartNonnegative(p.Cartesian.ValueTickMargin, 8)
		if categorySide {
			margin = chartNonnegative(p.Cartesian.CategoryTickMargin, 8)
		}
		padding := s.Padding(margin, 0, 0, 0)
		if side == chart.Left {
			padding = s.Padding(0, margin, 0, 0)
		}
		ui.Box().Style(padding).Children(func() {
			if p.Cartesian.TickContent != nil {
				index := -1
				if categorySide {
					for i := range p.Labels {
						at := chartCategoryAt(p, band.At(i))
						if horizontalBars(p) {
							at = 1 - at
						}
						if math.Abs(float64(at-tick.At)) < 1e-5 {
							index = i
							break
						}
					}
				}
				v := tick.Value
				if !categorySide && !(p.Stacked && p.Normalized && p.Kind != LineChart) {
					v *= scale
				}
				p.Cartesian.TickContent(ChartAxisTick{Side: side, Category: categorySide, Index: index, Value: v, Label: tick.Label})
				return
			}
			label := ui.Text(tick.Label).Style(s.NoWrap(true), s.TextColor(theme.TokensOf().MutedForeground)).Direction(direction)
			if categorySide && cap > 0 {
				label.Style(s.MaxWidth(cap), s.SingleLine(true))
			}
		})
	}
	return axes
}

func cartesianValueScale(p ChartProps, scale, lo, hi float64) chart.Linear {
	if lo == hi {
		hi = lo + 1
	}
	value := chart.NewLinear(lo, hi).Nice(chartTickCount(p))
	format := p.Cartesian.FormatValue
	if format == nil {
		format = p.FormatValue
	}
	normalized := p.Stacked && p.Normalized && p.Kind != LineChart
	if scale != 1 && !normalized {
		value.Format = func(v float64) string {
			original := v * scale
			if !finite(original) || v != 0 && original == 0 {
				return fmt.Sprintf("%g × %g", v, scale)
			}
			if format != nil {
				return format(original)
			}
			return chartFormat(original)
		}
	} else {
		value.Format = format
	}
	return value
}
