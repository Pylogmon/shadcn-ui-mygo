package display

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type cartesianModel struct {
	raw, scaled ChartProps
	band        chart.Band
	values      chart.Linear
	stacks      [][]chart.Segment
	scale       float64
	valid       []int
	centers     []float32
	grid        []chart.Tick
	paint       []chartCartesianPaint
}

func chartCartesianModel(p ChartProps) *cartesianModel {
	plot, scale := scaledChartValues(p)
	hi, lo := float64(0), float64(0)
	var stacked [][]chart.Segment
	if p.Stacked && p.Kind != LineChart {
		stacked = stackSegments(plot)
	}
	for j, series := range plot.Series {
		for i, value := range series.Values {
			if i >= len(p.Labels) {
				break
			}
			if finite(value) {
				if len(stacked) > 0 {
					lo = min(lo, stacked[j][i].Lo)
					hi = max(hi, stacked[j][i].Hi)
				} else {
					hi = max(hi, value)
					lo = min(lo, value)
				}
			}
		}
	}
	band := chart.NewBand(p.Labels...).Padding(.3, .15)
	if padding := p.Cartesian.BandPadding; padding != nil {
		band = band.Padding(chartFinite32(padding.Inner, .3), chartFinite32(padding.Outer, .15))
	}
	if p.Kind != BarChart && p.Cartesian.PointScale {
		band = band.Padding(1, 0)
	}
	valid := validCategories(p, false)
	centers := make([]float32, len(valid))
	for i, index := range valid {
		centers[i] = band.At(index)
	}
	valueScale := cartesianValueScale(p, scale, lo, hi)
	var grid []chart.Tick
	if !p.Cartesian.HideGrid {
		gridScale := valueScale
		gridScale.Format = nil
		grid = gridScale.Ticks(chartTickCount(p))
	}
	var paint []chartCartesianPaint
	if p.Kind != BarChart {
		paint = make([]chartCartesianPaint, len(p.Series))
		for j := range p.Series {
			paint[j] = chartCartesianStyle(p, j, chartColor(p, j))
		}
	}
	return &cartesianModel{p, plot, band, valueScale, stacked, scale, valid, centers, grid, paint}
}

func cartesianChartFrom(read func() *ChartProps, selected *ui.Signal[int], tokens func() *theme.Tokens, animation *chartGeometryAnimation, mounted func(ui.Element)) ui.Element {
	c := ui.Current()
	model := ui.NewMemoFunc(func() *cartesianModel { return chartCartesianModel(*read()) }, nil)
	margins := ui.NewMemo(func() ChartInsets { return chartMargins(*read()) })
	root := ui.Box().Style(style.Height(func() float32 { return chartHeight(read().Height) }), style.Width(style.Fill), style.MinWidth(0))
	areaSize := ui.NewSignal(ui.Size{})
	extent := func() float32 {
		size := areaSize.Get()
		if horizontalBars(model.Get().raw) {
			return size.Height
		}
		return size.Width
	}
	direction := ui.Untrack(c.Direction)
	axesFor := ui.NewMemoFunc(func() chart.Axes {
		m := model.Get()
		available := float32(0)
		if m.raw.Cartesian.CategoryMinTickGap != nil {
			available = extent()
		}
		return cartesianAxes(c, m.raw, m.band, m.values, direction, chartNumberLocaleIn(c), m.scale, available)
	}, nil)
	axes := chart.Axes{
		Ticks: func(side chart.Side) []chart.Tick {
			current := axesFor.Get()
			switch side {
			case chart.Left:
				return current.Left
			case chart.Bottom:
				return current.Bottom
			}
			return nil
		},
		Label: func(side chart.Side, tick chart.Tick) {
			ui.Dynamic(func() { axesFor.Get().Label(side, tick) })
		},
	}
	return root.Children(func() {
		chart.Plot(axes, func(area ui.Element) {
			size := area.Size()
			ui.Watch(size.Get, func(next, _ ui.Size) { areaSize.Set(next) })
			area.Role(ui.RoleGroup).Label(func() string { return chartAccessibleLabel(read()) }).Direction(direction)
			ui.Watch(func() bool { return horizontalBars(*read()) }, func(horizontal, _ bool) {
				description := "Use Left and Right arrows to inspect values; Home and End move to the first and last category; Escape clears inspection."
				if horizontal {
					description = "Use Up and Down arrows to inspect values; Home and End move to the first and last category; Escape clears inspection."
				}
				area.Description(description)
			})
			pointer := inspectCartesian(area, model.Get, selected)
			if mounted != nil {
				mounted(area)
			}
			plans := ui.NewMemoFunc(func() []chartGeometryPlan {
				m := model.Get()
				p := m.raw
				plans := cartesianAnimationPlans(p, m.scaled, m.band, m.values, m.stacks)
				if p.Kind == BarChart && !p.Stacked && p.Cartesian.GroupGap != nil && len(plans) > 1 {
					if width := extent(); width > 0 {
						chartGroupGap(plans, horizontalBars(p), chartNonnegative(p.Cartesian.GroupGap, 0)/width)
					}
				}
				return plans
			}, nil)
			clock, run := chartLiveClock(area, read, animation)
			frames := ui.NewMemoFunc(func() []chartGeometryFrame {
				p := read()
				return animation.step(p.Kind, p.Animation, plans.Get(), clock())
			}, nil)
			bars := func() []chartBarKey {
				p := read()
				if p.Kind != BarChart {
					return nil
				}
				var result []chartBarKey
				for j, series := range p.Series {
					custom := reflect.ValueOf(series.Style.BarContent).Pointer()
					for i := range min(len(series.Values), len(p.Labels)) {
						if finite(series.Values[i]) {
							result = append(result, chartBarKey{j, i, custom})
						}
					}
				}
				return result
			}
			ui.For(bars, func(key chartBarKey) chartBarKey { return key }, func(key chartBarKey) {
				j, i := key.Series, key.Category
				item := func() *ChartProps {
					p := read()
					if p.Kind == BarChart && j < len(p.Series) && i < len(p.Labels) && i < len(p.Series[j].Values) {
						return p
					}
					return nil
				}
				mark := ui.Box().Label(func() string {
					if p := item(); p != nil {
						return fmt.Sprintf("%s %s: %g", seriesName(*p, j), p.Labels[i], p.Series[j].Values[i])
					}
					return ""
				}).Style(
					style.When(func() bool { return selected.Get() == i }, style.Opacity(.8)),
					style.Dynamic(func() style.Attr {
						if p := item(); p != nil {
							return chartStyleBar(*p, j, barColor(*p, j, i))
						}
						return style.Attr{}
					}),
					style.Dynamic(func() style.Attr {
						visible := frames.Get()
						if j >= len(visible) || i >= len(visible[j].points) {
							return style.Attr{}
						}
						return chartBarPlacement(visible[j].points[i], areaSize.Get())
					}), motion.Feedback(motion.Transition()))
				if p := ui.Untrack(item); p != nil && p.Series[j].Style.BarContent != nil {
					point := plans.Peek()[j].points[i]
					p.Series[j].Style.BarContent(chartDatum(*p, j, i, point, barColor(*p, j, i), selected.Peek()), mark)
				}
			})
			area.Draw(func(painter *ui.Painter, bounds ui.Rect) {
				drawCartesian(painter, bounds, model.Get(), frames.Get(), selected.Peek(), tokens())
			})
			ui.Effect(func() {
				selected.Get()
				frames.Get()
				area.Repaint()
				if animation.active() {
					run()
				}
			})
			ui.Dynamic(func() {
				p := read()
				plot := model.Get()
				index := selected.Get()
				target := plans.Get()
				for j, series := range p.Series {
					color := chartColor(*p, j)
					if p.Kind != BarChart && index >= 0 && index < len(target[j].points) && target[j].points[index].valid {
						chartBuildDot(*p, j, index, target[j].points[index], color, index, true, series.Style.ActiveDot)
					}
					ui.Show(func() bool {
						current := frames.Get()
						return j < len(current) && !current[j].state.active
					}, func() {
						if spec := series.Style.Dots; p.Kind != BarChart && spec != nil {
							for i, point := range target[j].points {
								if point.valid {
									chartBuildDot(*p, j, i, point, color, index, false, spec)
								}
							}
						}
						chartBuildLabels(*p, j, target[j], index, color)
					})
				}
				chartTooltipAt(*p, index, func() chartTooltipAnchor {
					return chartCartesianTooltipAnchor(area, root, *p, plot.band, index, size.Get(), pointer.Get())
				})
			})
		}).Style(style.MinWidth(0), style.Gap(0), style.FontSize(12), style.Position(style.Absolute),
			style.Top(func() style.Length { return style.Offset(margins.Get().Top) }),
			style.Right(func() style.Length { return style.Offset(margins.Get().Right) }),
			style.Bottom(func() style.Length { return style.Offset(margins.Get().Bottom) }),
			style.Left(func() style.Length { return style.Offset(margins.Get().Left) })).Direction(ui.LeftToRight)
	})
}

func chartBarPlacement(point chartGeometryDatum, size ui.Size) style.Attr {
	x := chart.Span{Lo: float32(point.v[0]), Hi: float32(point.v[1])}
	y := chart.Span{Lo: float32(point.v[2]), Hi: float32(point.v[3])}
	if size.Width <= 0 || size.Height <= 0 {
		return chart.RectStyle(x, y)
	}
	left, right := min(x.Lo, x.Hi), max(x.Lo, x.Hi)
	bottom, top := min(y.Lo, y.Hi), max(y.Lo, y.Hi)
	return style.Of(style.Position(style.Absolute), style.Left(left*size.Width),
		style.Top((1-top)*size.Height), style.Width((right-left)*size.Width), style.Height((top-bottom)*size.Height))
}

func drawCartesian(painter *ui.Painter, r ui.Rect, m *cartesianModel, frames []chartGeometryFrame, index int, t *theme.Tokens) {
	p, x := m.raw, m.band
	horizontal := horizontalBars(p)
	bandCursor := p.Kind == BarChart && p.Cartesian.Cursor != nil && p.Cartesian.Cursor.Band
	if index >= 0 && index < len(p.Labels) && !p.Cartesian.HideCursor && bandCursor {
		color := t.Muted
		if p.Cartesian.Cursor.Color != nil {
			color = *p.Cartesian.Cursor.Color
		}
		step := float32(1)
		if len(p.Labels) > 1 {
			step = x.At(1) - x.At(0)
		}
		center := chartCategoryAt(p, x.At(index))
		if horizontal {
			painter.Fill(ui.Rect{X: r.X, Y: r.Y + (center-step/2)*r.H, W: r.W, H: step * r.H}, color, 0)
		} else {
			painter.Fill(ui.Rect{X: r.X + (center-step/2)*r.W, Y: r.Y, W: step * r.W, H: r.H}, color, 0)
		}
	}
	for _, tick := range m.grid {
		if horizontal {
			at := chart.X(r, tick.At)
			painter.Line(at, r.Y, at, r.Y+r.H, 1, t.Border.Alpha(.5))
		} else {
			at := chart.Y(r, tick.At)
			painter.Line(r.X, at, r.X+r.W, at, 1, t.Border.Alpha(.5))
		}
	}

	if p.Kind != BarChart {
		for j, frame := range frames {
			drawStyledCartesian(painter, r, frame, p.Kind == AreaChart, m.paint[j])
		}
	}
	if index >= 0 && index < len(p.Labels) && !p.Cartesian.HideCursor && !bandCursor {
		at := chartCategoryAt(p, x.At(index))
		if horizontal {
			y := r.Y + at*r.H
			painter.Line(r.X, y, r.X+r.W, y, 1, t.Border)
		} else {
			x := r.X + at*r.W
			painter.Line(x, r.Y, x, r.Y+r.H, 1, t.Border)
		}
	}
}

func inspectCartesian(area ui.Element, model func() *cartesianModel, selected *ui.Signal[int]) *ui.Signal[chartPointer] {
	c := ui.Current()
	valid := func() []int { return model().valid }
	ui.Watch(func() bool { index := selected.Get(); return index != -1 && !slices.Contains(valid(), index) }, func(reset, _ bool) {
		if reset {
			selected.Set(-1)
		}
	})
	return inspectChart(area, selected, valid, func(key ui.Key) int {
		p := model().raw
		forward, back := ui.KeyRight, ui.KeyLeft
		if horizontalBars(p) {
			forward, back = ui.KeyDown, ui.KeyUp
		}
		if p.Cartesian.ReversedCategory {
			forward, back = back, forward
		}
		switch key {
		case forward:
			return 1
		case back:
			return -1
		}
		return 0
	}, func(x, y float32, bounds ui.Rect) int {
		m := model()
		extent, at := bounds.W, x
		if horizontalBars(m.raw) {
			extent, at = bounds.H, y
		}
		if extent <= 0 || len(m.valid) == 0 {
			return -1
		}
		fraction := at / extent
		if m.raw.Cartesian.ReversedCategory {
			fraction = 1 - fraction
		}
		return m.valid[chart.Nearest(m.centers, fraction)]
	}, func(index int) string { return describeChart(c, model().raw, index) }, nil)
}
