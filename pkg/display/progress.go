package display

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type ProgressProps struct {
	Label, ValueText string
	// Height overrides the progress track thickness of the current theme style.
	Height                 float32
	Indeterminate, Reverse bool
	// Range gives the value's units and the native minimum and maximum.
	// A nil or invalid Range preserves the default 0..1 fraction input.
	Range *ProgressRange
	// Locale localizes the percentage caption. Format formats the current
	// value in its own units, using Locale or the context's format locale.
	// With either option, ValueText can override the spoken text separately.
	Locale string
	Format *i18n.NumberOptions
	// DescribeValue supplies accessible text from the current reading.
	// An explicit ValueText takes precedence. An empty result uses the caption.
	DescribeValue func(ProgressReading) string
}

// ProgressRange is a finite interval with Min strictly less than Max.
type ProgressRange struct{ Min, Max float64 }

// ProgressStatus describes whether the task has a known value or has completed.
type ProgressStatus uint8

const (
	ProgressIndeterminate ProgressStatus = iota
	ProgressRunning
	ProgressComplete
)

// ProgressReading contains the accepted value and formatted visual caption.
// When Status is ProgressIndeterminate, Value is Min and represents no measurement.
type ProgressReading struct {
	Status          ProgressStatus
	Min, Max, Value float64
	Caption         string
}

type progressReading struct {
	ProgressReading
	now, fraction float64
}

type progressStyle struct {
	height, radiusScale  float32
	labelFont, labelLine float32
	valueFont, valueLine float32
	labelWeight          int
	uppercase            bool
}

func progressStyleOf(style theme.Style) progressStyle {
	s := progressStyle{height: 6, radiusScale: -1, labelFont: 14, labelLine: 20.0 / 14, valueFont: 14, valueLine: 20.0 / 14, labelWeight: 500}
	switch style.Normalized() {
	case theme.StyleNova:
		s.height = 4
	case theme.StyleMaia:
		s.height, s.radiusScale = 12, 2.6
	case theme.StyleLyra:
		s.height, s.radiusScale = 4, 0
		s.labelFont, s.labelLine, s.valueFont, s.valueLine, s.labelWeight = 12, 4.0/3, 12, 4.0/3, 400
	case theme.StyleMira:
		s.height, s.radiusScale = 4, .8
		s.labelFont, s.labelLine, s.valueFont, s.valueLine = 12, 1.625, 12, 1.625
	case theme.StyleLuma:
		s.height = 12
	case theme.StyleRhea:
		s.height, s.radiusScale = 8, 1.8
	case theme.StyleSera:
		s.height, s.radiusScale = 2, 0
		s.labelFont, s.labelLine, s.labelWeight, s.uppercase = 12, 4.0/3, 600, true
	}
	return s
}

func (s progressStyle) track(height, themeRadius float32) (float32, float32) {
	if height <= 0 || !finite(float64(height)) {
		height = s.height
	}
	if s.radiusScale < 0 {
		return height, 999
	}
	return height, themeRadius * s.radiusScale
}

func progressValues(c *ui.Context, value float64, p ProgressProps) (progressReading, ProgressProps) {
	r := progressReading{ProgressReading: ProgressReading{Max: 1}, now: -1, fraction: -1}
	customRange := p.Range != nil && finite(p.Range.Min) && finite(p.Range.Max) && p.Range.Min < p.Range.Max
	if customRange {
		r.Min, r.Max = p.Range.Min, p.Range.Max
		// MyGo reports indeterminate progress with a value below its minimum.
		r.now = math.Nextafter(r.Min, math.Inf(-1))
		p.Indeterminate = p.Indeterminate || !finite(value)
	} else {
		p.Indeterminate = p.Indeterminate || math.IsNaN(value) || value < 0
	}
	r.Value = r.Min
	if !p.Indeterminate {
		r.now = max(r.Min, min(r.Max, value))
		r.Value = r.now
		r.Status = ProgressRunning
		if r.now == r.Max {
			r.Status = ProgressComplete
		}
		span, distance := r.Max-r.Min, r.now-r.Min
		if math.IsInf(span, 1) {
			span, distance = r.Max/2-r.Min/2, r.now/2-r.Min/2
		}
		r.fraction = distance / span
	}
	if p.Label == "" {
		p.Label = "Progress"
	}
	r.Caption = progressCaption(c, r, p)
	if p.ValueText == "" && p.DescribeValue != nil {
		p.ValueText = p.DescribeValue(r.ProgressReading)
	}
	if p.ValueText == "" {
		p.ValueText = r.Caption
	}
	return r, p
}

func progressCaption(c *ui.Context, r progressReading, p ProgressProps) string {
	if p.Indeterminate || p.Locale == "" && p.Format == nil {
		if p.ValueText != "" {
			return p.ValueText
		}
		if p.Indeterminate {
			return "Loading"
		}
		return fmt.Sprintf("%.0f%%", r.fraction*100)
	}
	locale := p.Locale
	if locale == "" {
		locale = c.Region().Locale
		if locale == "" {
			locale = c.Locale()
		}
	}
	if p.Format != nil {
		return i18n.FormatNumber(locale, r.Value, *p.Format)
	}
	return i18n.FormatNumber(locale, r.fraction, i18n.NumberOptions{Percent: true})
}

// Progress accepts 0..1 fractions by default or the units set by Range.
// Indeterminate shows activity of unknown length. A negative fraction or a
// nonfinite value in a custom range also shows unknown progress.
func Progress(c *ui.Context, value float64, props ...ProgressProps) ui.Element {
	p := ProgressProps{}
	if len(props) > 0 {
		p = props[0]
	}
	r, p := progressValues(c, value, p)
	t := theme.TokensOf(c)
	height, radius := progressStyleOf(t.Style).track(p.Height, t.Radius)
	e := ui.Progress(c, r.fraction).Height(height).Radius(radius).Background(t.Muted).TextColor(t.Primary).
		Range(r.Min, r.Max, r.now).Label(p.Label).Value(p.ValueText)
	if p.Reverse {
		e.Reverse()
	}
	if p.Indeterminate && motion.Reduced(c) {
		e.Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.Fill(ui.Rect{X: r.X + r.W*.35, Y: r.Y, W: r.W * .3, H: r.H}, t.Primary, min(radius, r.H/2))
		})
	}
	return e
}

// ProgressSlots optionally build visible captions. Label returns the element
// associated with the native range. Value returns the visual caption; the
// range already announces its own value text.
type ProgressSlots struct {
	Label, Value func(*ui.Context, string) ui.Element
	// ValueContent receives the whole reading and takes precedence over Value.
	ValueContent func(*ui.Context, ProgressReading) ui.Element
}

type ProgressParts struct {
	Root, Label, Value, Track, Indicator ui.Element
	Reading                              ProgressReading
}

type progressSlot uint8

const (
	progressCaptionSlot progressSlot = iota
	progressLabelSlot
	progressValueSlot
	progressTrackSlot
	progressIndicatorSlot
	progressModeSlot
	progressAmountSlot
	progressMotionSlot
)

var progressEase = ui.CubicBezier(.4, 0, .2, 1)

// ProgressWith exposes a composable track and indicator plus optional captions.
// The native range always reflects the current value, while the painted fill
// transitions to it. Returned Elements belong to the current build.
func ProgressWith(c *ui.Context, value float64, p ProgressProps, slots ProgressSlots) ProgressParts {
	r, p := progressValues(c, value, p)
	t := theme.TokensOf(c)
	height, radius := progressStyleOf(t.Style).track(p.Height, t.Radius)
	parts := ProgressParts{Root: ui.Column(c).FillWidth().MinWidth(0).Gap(12), Reading: r.ProgressReading}
	hasValue := slots.Value != nil || slots.ValueContent != nil
	parts.Root.Children(func() {
		if slots.Label != nil || hasValue {
			ui.Row(c.Key(progressCaptionSlot)).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Start).Children(func() {
				if slots.Label != nil {
					parts.Label = slots.Label(c.Key(progressLabelSlot), p.Label)
				}
				if hasValue {
					ui.Box(c.Key(progressValueSlot)).Grow(1).MinWidth(0).AlignItems(ui.End).Children(func() {
						if slots.ValueContent != nil {
							parts.Value = slots.ValueContent(c, r.ProgressReading)
						} else {
							parts.Value = slots.Value(c, r.Caption)
						}
						parts.Value.AccessHidden(true)
					})
				}
			})
		}
		parts.Track = ui.Box(c.Key(progressTrackSlot)).FillWidth().MinWidth(0).Height(height).Radius(radius).Clip().
			Background(t.Muted).Role(ui.RoleProgress).Range(r.Min, r.Max, r.now).Label(p.Label).Value(p.ValueText)
		if parts.Label.Valid() {
			parts.Track.LabelledBy(parts.Label)
		}
		amount, offset := progressFill(c, parts.Track, r.fraction)
		fromRight := p.Reverse != (c.Direction() == ui.RightToLeft)
		parts.Track.Children(func() {
			fill := ui.Box(c.Key(progressIndicatorSlot)).Absolute().Top(0).FillHeight().WidthPercent(amount).
				Background(t.Primary).IgnoreInput(true).AccessHidden(true)
			if fromRight {
				fill.RightPercent(offset)
			} else {
				fill.LeftPercent(offset)
			}
			parts.Indicator = fill
		})
	})
	return parts
}

func progressFill(c *ui.Context, track ui.Element, value float64) (amount, offset float32) {
	known := ui.Local(track, progressModeSlot, func() bool { return false })
	reduced := motion.Reduced(c)
	if value < 0 {
		*known = false
		if reduced {
			return 30, 35
		}
		return 30, -30 + 130*track.Loop(progressMotionSlot, 1400*time.Millisecond, ui.Linear)
	}
	amount = float32(value * 100)
	if reduced || !*known {
		track.Jump(progressAmountSlot, amount)
		*known = true
		return amount, 0
	}
	return track.AnimateWith(progressAmountSlot, amount, 150*time.Millisecond, progressEase), 0
}

func ProgressLabel(c *ui.Context, text string) ui.Element {
	s := progressStyleOf(theme.TokensOf(c).Style)
	font := theme.ControlFontSize(c, s.labelFont, 0)
	caption := text
	if s.uppercase {
		caption = cases.Upper(language.Make(c.Locale())).String(text)
	}
	e := ui.Text(c, caption).Label(text).MinWidth(0).FontSize(font).LineHeight(s.labelLine).FontWeight(s.labelWeight)
	if s.uppercase {
		e.LetterSpacing(font * .025)
	}
	return e
}

func ProgressValue(c *ui.Context, text string) ui.Element {
	t := theme.TokensOf(c)
	s := progressStyleOf(t.Style)
	return ui.Text(c, text).SingleLine().FontSize(theme.ControlFontSize(c, s.valueFont, 0)).LineHeight(s.valueLine).
		FontFeatures("tnum").TextColor(t.MutedForeground)
}
