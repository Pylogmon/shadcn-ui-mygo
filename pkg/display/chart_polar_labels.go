package display

import (
	"math"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type chartPolarLabelKey struct{ Series, Index, Label int }

func chartPolarAnchor(bounds ui.Rect, x, y float32, h, v mygostyle.Alignment, build func()) ui.Element {
	return chart.Anchor(x/max(1, bounds.W), 1-y/max(1, bounds.H), h, v, build)
}
func chartPolarRadarDots(p ChartProps, frame func() chartPolarFrame, bounds func() ui.Rect, selected *ui.Signal[int]) {
	for j, series := range p.Series {
		color := chartColor(p, j)
		look := series.Style
		for i, value := range series.Values[:min(len(series.Values), len(p.Labels))] {
			if !finite(value) || value < 0 {
				continue
			}
			point := func(active bool) ui.Point {
				field := bounds()
				box := chartSourcePolarBox(p, field)
				geometry := frame()
				series := geometry.radar
				if active {
					series = geometry.radarTargets
				}
				if j >= len(series) || i >= len(series[j]) {
					return ui.Point{X: .5, Y: .5}
				}
				x, y := series[j][i].v[0], series[j][i].v[1]
				return ui.Point{X: (box.cx + float32(x)) / max(1, field.W), Y: 1 - (box.cy+float32(y))/max(1, field.H)}
			}
			// The content callback gets a raw datum; its mounted dot moves
			// with the animated polygon on every frame.
			current := ui.Untrack(func() ui.Point { return point(false) })
			datum := chartGeometryDatum{valid: true, v: [4]float64{float64(current.X), float64(current.Y)}}
			if look.Dots != nil {
				chartBuildDot(p, j, i, datum, color, selected.Peek(), false, look.Dots, func() ui.Point { return point(false) })
			}
			ui.Show(func() bool { return selected.Get() == i }, func() {
				spec := look.ActiveDot
				if spec == nil {
					background := theme.TokensOf().Background
					width := float32(2)
					spec = &ChartDotProps{Radius: 4, Stroke: &background, StrokeWidth: &width}
				}
				chartBuildDot(p, j, i, datum, color, i, true, spec, func() ui.Point { return point(true) })
			})
		}
	}
}

func chartPolarNativeContent(p ChartProps, frame chartPolarFrame, selected, selectedSeries int, bounds ui.Rect) {
	t := theme.TokensOf()
	locale := chartNumberLocale()
	box := chartSourcePolarBox(p, ui.Rect{W: bounds.W, H: bounds.H})
	start, end := chartPolarAngles(p)
	inner, outer := chartPolarRadii(p, 0)
	if axis := p.Polar.AngleAxis; axis != nil && !axis.HideLabels {
		color := t.MutedForeground
		if axis.Color != nil {
			color = *axis.Color
		}
		radius := outer.resolve(box.maximum) + chartNonnegative(axis.TickSize, 8)
		for i, label := range p.Labels {
			angle := start + (end-start)*float64(i)/float64(max(1, len(p.Labels)))
			x, y := chartPolarPoint(box.cx, box.cy, radius, angle)
			h := mygostyle.Center
			cos := math.Cos(angle * math.Pi / 180)
			if cos > 1e-5 {
				h = mygostyle.Start
			} else if cos < -1e-5 {
				h = mygostyle.End
			}
			values := make([]float64, len(p.Series))
			for j, s := range p.Series {
				if i < len(s.Values) {
					values[j] = s.Values[i]
				}
			}
			chartPolarAnchor(bounds, x, y, h, mygostyle.Center, func() {
				ui.Box().Style(mygostyle.FontSize(12), mygostyle.TextColor(color)).Children(func() {
					if axis.Content != nil {
						axis.Content(ChartPolarTick{Index: i, Label: label, Values: values, Angle: angle, TextAlign: h})
					} else {
						ui.Text(label).Style(mygostyle.NoWrap(true))
					}
				})
			}).IgnoreInput(true)
		}
	}
	if axis := p.Polar.RadiusAxis; axis != nil && p.Kind == RadarChart {
		axisAngle := axis.Angle
		if !finite(axisAngle) {
			axisAngle = 0
		}
		color := t.MutedForeground
		if axis.Color != nil {
			color = *axis.Color
		}
		if !axis.HideLine {
			x0, y0 := chartPolarPoint(box.cx, box.cy, inner.resolve(box.maximum), axisAngle)
			x1, y1 := chartPolarPoint(box.cx, box.cy, outer.resolve(box.maximum), axisAngle)
			ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).IgnoreInput(true).Draw(func(p *ui.Painter, r ui.Rect) { p.Line(r.X+x0, r.Y+y0, r.X+x1, r.Y+y1, 1, color) })
		}
		if !axis.HideLabels {
			for i := 0; i < 5; i++ {
				value := frame.maximum * float64(i) / 4
				radius := chartRadiusMix(inner, outer, float32(i)/4).resolve(box.maximum)
				x, y := chartPolarPoint(box.cx, box.cy, radius, axisAngle)
				var text string
				if axis.Formatter != nil {
					text = axis.Formatter(value)
				} else {
					text = chartNumberLabel(locale, chartFormat(value))
				}
				chartPolarAnchor(bounds, x, y, axis.TextAlign, mygostyle.Center, func() {
					ui.Text(text).Style(mygostyle.NoWrap(true), mygostyle.FontSize(12), mygostyle.TextColor(color))
				}).IgnoreInput(true)
			}
		}
	}

	if frame.finished {
		for _, sector := range frame.sectors {
			style := p.Series[sector.Datum.Series].Style.Polar
			if style == nil {
				continue
			}
			for _, label := range style.Labels {
				d := sector.Datum
				d.Active = d.Index == selected
				angle := (sector.StartAngle + sector.EndAngle) / 2
				radius := (sector.InnerRadius.resolve(box.maximum) + sector.OuterRadius.resolve(box.maximum)) / 2
				offset := float32(0)
				h := mygostyle.Center
				if label.Position == ChartPolarLabelOutside {
					offset = chartNonnegative(label.Offset, 20)
					radius = sector.OuterRadius.resolve(box.maximum) + offset
					if math.Cos(angle*math.Pi/180) >= 0 {
						h = mygostyle.Start
					} else {
						h = mygostyle.End
					}
				}
				color := t.Foreground
				if label.Color != nil {
					color = *label.Color
				}
				font := label.FontSize
				if font <= 0 || !finite(float64(font)) {
					font = 12
				}
				var text string
				if label.Formatter != nil {
					text = label.Formatter(d)
				} else {
					text = chartNumberLabel(locale, chartFormat(d.Value))
				}
				if label.Position == ChartPolarLabelInsideStart {
					margin := ChartInsets{Top: 5, Right: 5, Bottom: 5, Left: 5}
					if p.Polar.Margin != nil {
						margin = *p.Polar.Margin
					}
					chartPolarCurvedLabel(margin, sector, text, font, color, chartNonnegative(label.Offset, 5))
					continue
				}
				x, y := chartPolarPoint(box.cx, box.cy, radius, angle)
				d.X, d.Y = x/max(1, bounds.W), 1-y/max(1, bounds.H)
				chartPolarAnchor(bounds, x, y, h, mygostyle.Center, func() {
					ui.Box().Style(mygostyle.FontSize(font), mygostyle.TextColor(color)).Children(func() {
						if label.Content != nil {
							label.Content(d)
						} else {
							ui.Text(text).Style(mygostyle.NoWrap(true))
						}
					})
				}).IgnoreInput(true).AccessHidden(true)
			}
		}
	}
	if p.Polar.Center != nil {
		data := ChartPolarCenter{Selected: selected, SelectedSeries: selectedSeries}
		centerProps := chartPolarInspectionProps(p, selectedSeries)
		if selected >= 0 && selected < len(p.Labels) {
			data.Label = p.Labels[selected]
			if len(centerProps.Series) > 0 && selected < len(centerProps.Series[0].Values) {
				data.Value = centerProps.Series[0].Values[selected]
			}
		}
		if len(centerProps.Series) > 0 {
			series := centerProps.Series[:1]
			if p.Kind == RadialChart && p.Stacked {
				series = centerProps.Series
			}
			for _, s := range series {
				for i, v := range s.Values {
					if i < len(p.Labels) && finite(v) && v > 0 {
						data.Total += v
					}
				}
			}
		}
		chartPolarAnchor(bounds, box.cx, box.cy, mygostyle.Center, mygostyle.Center, func() { p.Polar.Center(data) })
	}
}

// Shape once using the public native text engine, then place complete glyphs
// along the source insideStart arc. No rune splitting, private font fields or
// application callback is used by Draw; kerning/ligature clusters are retained.
func chartPolarCurvedLabel(margin ChartInsets, sector ChartPolarSector, text string, fontSize float32, color mygostyle.Color, offset float32) {
	c := ui.Current()
	font := ui.Font{Family: c.Theme().Font, Size: fontSize}
	glyphs := ui.Shape(text, font)
	metrics := font.Metrics()
	baseline := (metrics.Ascent - metrics.Descent) / 2
	// Center and radii are expressed as ratios plus DIP offsets; resize therefore
	// updates the curve even before the following build observes the new size.
	ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		box := chartPolarPaintBox(margin, r)
		cx, cy := box.cx, box.cy
		radius := (sector.InnerRadius.resolve(box.maximum) + sector.OuterRadius.resolve(box.maximum)) / 2
		if radius <= 0 {
			return
		}
		sign := math.Copysign(1, sector.EndAngle-sector.StartAngle)
		for _, original := range glyphs {
			glyph := original
			angle := sector.StartAngle + sign*(float64(offset)+float64(glyph.X+glyph.Advance/2)/float64(radius)*180/math.Pi)
			x, y := chartPolarPoint(cx, cy, radius, angle)
			rotation := -angle - sign*90
			glyph.X = -glyph.Advance / 2
			p.Transform(ui.Rotation(float32(rotation)).Around(x, y), func() { p.Glyphs([]ui.Glyph{glyph}, x, y+baseline, color) })
		}
	})
}
