package display

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	mygostyle "github.com/egoist/mygo/style"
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

func progressValues(value float64, p ProgressProps) (progressReading, ProgressProps) {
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
	r.Caption = progressCaption(r, p)
	if p.ValueText == "" && p.DescribeValue != nil {
		p.ValueText = p.DescribeValue(r.ProgressReading)
	}
	if p.ValueText == "" {
		p.ValueText = r.Caption
	}
	return r, p
}

func progressCaption(r progressReading, p ProgressProps) string {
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
	if p.Format != nil {
		return i18n.FormatNumber(locale, r.Value, *p.Format)
	}
	return i18n.FormatNumber(locale, r.fraction, i18n.NumberOptions{Percent: true})
}

// Progress accepts 0..1 fractions by default or the units set by Range.
// Indeterminate shows activity of unknown length. A negative fraction or a
// nonfinite value in a custom range also shows unknown progress.
type progressValue interface {
	float64 | float32 | int | func() float64 | *ui.Signal[float64]
}

func Progress[V progressValue](value V, props ...ProgressProps) ui.Element {
	p := ProgressProps{}
	if len(props) > 0 {
		p = props[0]
	}
	return ProgressWith(value, p, ProgressSlots{}).Track
}

func progressValueReader[V progressValue](value V) func() float64 {
	switch v := any(value).(type) {
	case float64:
		return func() float64 { return v }
	case float32:
		return func() float64 { return float64(v) }
	case int:
		return func() float64 { return float64(v) }
	case func() float64:
		return v
	case *ui.Signal[float64]:
		return v.Get
	default:
		panic("display.Progress: unsupported value")
	}
}

// ProgressSlots optionally build visible captions. Label returns the element
// associated with the native range. Value returns the visual caption; the
// range already announces its own value text.
type ProgressSlots struct {
	Label, Value func(string) ui.Element
	// ValueContent receives the whole reading and takes precedence over Value.
	ValueContent func(ProgressReading) ui.Element
}

type ProgressParts struct {
	Root, Label, Value, Track, Indicator ui.Element
	Reading                              func() ProgressReading
}

type progressSlot uint8

const (
	progressCaptionSlot progressSlot = iota
	progressLabelSlot
	progressValueSlot
	progressTrackSlot
	progressIndicatorSlot
)

var progressEase = ui.CubicBezier(.4, 0, .2, 1)

// ProgressWith exposes a composable track and indicator plus optional captions.
// The native range always reflects the current value, while the painted fill
// transitions to it. Returned Elements belong to the current build.
func ProgressWith[V progressValue](value V, p ProgressProps, slots ProgressSlots) ProgressParts {
	return ProgressWithFrom(value, func() ProgressProps { return p }, slots)
}

// ProgressWithFrom follows the value and configuration without replacing the
// native track. The slots describe the stable structure of the progress bar.
func ProgressWithFrom[V progressValue](value V, props func() ProgressProps, slots ProgressSlots) ProgressParts {
	c := ui.Current()
	tokens := theme.TokensReader()
	reduced := motion.ReducedSource()
	reader := progressValueReader(value)
	type reading struct {
		value              progressReading
		label, description string
	}
	current := ui.NewMemo(func() reading {
		p := props()
		if p.Format != nil && p.Locale == "" {
			p.Locale = c.Region().Get().Locale
		}
		value, p := progressValues(reader(), p)
		return reading{value, p.Label, p.ValueText}
	})
	parts := ProgressParts{Reading: func() ProgressReading { return current.Get().value.ProgressReading }}
	buildTrack := func(track ui.Element) {
		parts.Track = track.Role(ui.RoleProgress).
			Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip),
				mygostyle.Dynamic(func() mygostyle.Attr {
					t := tokens()
					height, radius := progressStyleOf(t.Style).track(props().Height, t.Radius)
					return mygostyle.Of(mygostyle.Height(height), mygostyle.Radius(radius), mygostyle.Background(t.Muted))
				})).Label(func() string { return current.Get().label }).Value(func() string { return current.Get().description })
		if parts.Label.Valid() {
			parts.Track.LabelledBy(parts.Label)
		}
		ui.Watch(current.Get, func(r, _ reading) { track.Range(r.value.Min, r.value.Max, r.value.now) })
		fraction := func() float64 { return current.Get().value.fraction }
		initial := current.Peek().value.fraction
		known := initial >= 0
		animated := ui.NewAnimated(float32(max(0, initial)*100), ui.Animation{Duration: 150 * time.Millisecond, Ease: progressEase})
		type fillTarget struct {
			fraction float64
			still    bool
		}
		ui.Watch(func() fillTarget { return fillTarget{fraction(), reduced()} }, func(next, _ fillTarget) {
			if next.fraction < 0 {
				known = false
				return
			}
			amount := float32(next.fraction * 100)
			if !known || next.still {
				animated.Jump(amount)
			} else {
				animated.Set(amount)
			}
			known = true
		})
		offset := ui.NewSignal(float32(35))
		track.Children(func() {
			ui.Show(func() bool { return fraction() < 0 && !reduced() }, func() {
				phase := ui.Loop(1400*time.Millisecond, ui.Linear)
				ui.Watch(phase.Get, func(value, _ float32) { offset.Set(-30 + 130*value) })
				ui.OnCleanup(func() { offset.Set(35) })
			})
			parts.Indicator = ui.Box().Key(progressIndicatorSlot).IgnoreInput(true).AccessHidden(true).
				Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Height(mygostyle.Fill),
					mygostyle.Dynamic(func() mygostyle.Attr {
						position, width := mygostyle.Percent(0), mygostyle.Percent(animated.Get())
						if fraction() < 0 {
							position, width = mygostyle.Percent(offset.Get()), mygostyle.Percent(30)
						}
						inset := mygostyle.InsetStart(position)
						if props().Reverse {
							inset = mygostyle.InsetEnd(position)
						}
						return mygostyle.Of(inset, mygostyle.Width(width), mygostyle.Background(tokens().Primary))
					}))
		})
	}
	hasValue := slots.Value != nil || slots.ValueContent != nil
	if slots.Label == nil && !hasValue {
		parts.Root = ui.Box()
		buildTrack(parts.Root)
		return parts
	}
	parts.Root = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(12))
	parts.Root.Children(func() {
		ui.Row().Key(progressCaptionSlot).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0),
			mygostyle.Gap(12), mygostyle.Align(mygostyle.Start)).Children(func() {
			if slots.Label != nil {
				parts.Label = slots.Label(current.Peek().label).Key(progressLabelSlot)
			}
			if hasValue {
				parts.Value = ui.Box().Key(progressValueSlot).AccessHidden(true).
					Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.End)).
					Children(func() {
						ui.DynamicOn(parts.Reading, func(v ProgressReading) {
							if slots.ValueContent != nil {
								slots.ValueContent(v)
							} else {
								slots.Value(v.Caption)
							}
						})
					})
			}
		})
		buildTrack(ui.Box().Key(progressTrackSlot))
	})
	return parts
}

func ProgressLabel(text string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	look := func() progressStyle { return progressStyleOf(tokens().Style) }
	return ui.Text(func() string {
		if look().uppercase {
			return cases.Upper(language.Make(c.Locale())).String(text)
		}
		return text
	}).Label(text).Style(mygostyle.MinWidth(0), mygostyle.Dynamic(func() mygostyle.Attr {
		s := look()
		font := theme.ControlFontSizeIn(c, s.labelFont, 0)
		spacing := float32(0)
		if s.uppercase {
			spacing = font * .025
		}
		return mygostyle.Of(mygostyle.FontSize(font), mygostyle.LineHeight(s.labelLine),
			mygostyle.FontWeight(mygostyle.Weight(s.labelWeight)), mygostyle.LetterSpacing(spacing))
	}))
}

func ProgressValue(text string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	return ui.Text(text).Style(mygostyle.SingleLine(true), mygostyle.FontFeatures("tnum"), mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		s := progressStyleOf(t.Style)
		return mygostyle.Of(mygostyle.FontSize(theme.ControlFontSizeIn(c, s.valueFont, 0)),
			mygostyle.LineHeight(s.valueLine), mygostyle.TextColor(t.MutedForeground))
	}))
}
