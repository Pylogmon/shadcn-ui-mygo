package display

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ProgressProps struct {
	Label, ValueText       string
	Height                 float32
	Indeterminate, Reverse bool
}

func progressValues(value float64, p ProgressProps) (float64, ProgressProps) {
	if p.Indeterminate || math.IsNaN(value) || value < 0 {
		value = -1
	} else {
		value = min(1, value)
	}
	if p.Height <= 0 || math.IsNaN(float64(p.Height)) || math.IsInf(float64(p.Height), 0) {
		p.Height = 6
	}
	if p.Label == "" {
		p.Label = "Progress"
	}
	if p.ValueText == "" {
		if value < 0 {
			p.ValueText = "Loading"
		} else {
			p.ValueText = fmt.Sprintf("%.0f%%", value*100)
		}
	}
	return value, p
}

// Progress accepts fractions in 0..1; a negative value or Indeterminate shows
// activity of unknown length without pretending zero percent is known.
func Progress(c *ui.Context, value float64, props ...ProgressProps) ui.Element {
	p := ProgressProps{}
	if len(props) > 0 {
		p = props[0]
	}
	value, p = progressValues(value, p)
	t := theme.TokensOf(c)
	e := ui.Progress(c, value).Height(p.Height).Radius(999).Background(t.Muted).TextColor(t.Primary).Label(p.Label).Value(p.ValueText)
	if p.Reverse {
		e.Reverse()
	}
	if value < 0 && motion.Reduced(c) {
		e.Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.Fill(ui.Rect{X: r.X + r.W*.35, Y: r.Y, W: r.W * .3, H: r.H}, t.Primary, r.H/2)
		})
	}
	return e
}

// ProgressSlots optionally build visible captions using the same strings the
// track exposes. Label returns the element associated with the native range.
// Value returns the visual caption; the range already announces its value.
type ProgressSlots struct {
	Label, Value func(*ui.Context, string) ui.Element
}

type ProgressParts struct {
	Root, Label, Value, Track, Indicator ui.Element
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
	value, p = progressValues(value, p)
	t := theme.TokensOf(c)
	parts := ProgressParts{Root: ui.Column(c).FillWidth().MinWidth(0).Gap(12)}
	parts.Root.Children(func() {
		if slots.Label != nil || slots.Value != nil {
			ui.Row(c.Key(progressCaptionSlot)).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Start).Children(func() {
				if slots.Label != nil {
					parts.Label = slots.Label(c.Key(progressLabelSlot), p.Label)
				}
				if slots.Value != nil {
					ui.Box(c.Key(progressValueSlot)).Grow(1).MinWidth(0).AlignItems(ui.End).Children(func() {
						parts.Value = slots.Value(c, p.ValueText)
						parts.Value.AccessHidden(true)
					})
				}
			})
		}
		parts.Track = ui.Box(c.Key(progressTrackSlot)).FillWidth().MinWidth(0).Height(p.Height).Radius(p.Height/2).Clip().
			Background(t.Muted).Role(ui.RoleProgress).Range(0, 1, value).Label(p.Label).Value(p.ValueText)
		if parts.Label.Valid() {
			parts.Track.LabelledBy(parts.Label)
		}
		amount, offset := progressFill(c, parts.Track, value)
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
	return ui.Text(c, text).MinWidth(0).FontSize(14).FontWeight(500)
}

func ProgressValue(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).SingleLine().FontSize(14).FontFeatures("tnum").TextColor(theme.TokensOf(c).MutedForeground)
}
