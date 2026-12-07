// Package motion contains shadcn's feedback and presence styles.
package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const (
	Fast   = 100 * time.Millisecond
	Normal = 150 * time.Millisecond
	Slow   = 300 * time.Millisecond
)

var EaseOut = ui.CubicBezier(.16, 1, .3, 1)

func Reduced() bool {
	return ReducedIn(ui.Current())
}

// ReducedIn reads a captured window's preferences from a style binding.
func ReducedIn(c *ui.Context) bool {
	return c.Preferences().ReduceMotion || theme.ReducesMotion(c) || c.Instant()
}

// ReducedSource captures the local theme and window preferences for use by
// retained bindings that run outside the original theme scope.
func ReducedSource() func() bool {
	c := ui.Current()
	tokens := theme.TokensSource()
	if tokens == nil {
		return func() bool { return ReducedIn(c) }
	}
	return func() bool { return c.Preferences().ReduceMotion || tokens().ReduceMotion || c.Instant() }
}

func Transition() ui.Transition {
	return ui.Transition{Animation: ui.Animation{Duration: Normal, Ease: EaseOut}, Colors: true}
}

// Feedback follows the desktop preference while the styled element is mounted.
func Feedback(transition ui.Transition) s.Attr {
	reduced := ReducedSource()
	return s.Dynamic(func() s.Attr {
		if reduced() {
			return ui.Animate(nil)
		}
		return ui.Animate(&transition)
	})
}

func ApplyTransition(element ui.Element) ui.Element {
	return element.Style(Feedback(Transition()))
}

func presence(transition ui.Transition, enter, exit s.Attr) s.Attr {
	if Reduced() {
		return ui.Animate(nil)
	}
	return s.Of(ui.Animate(&transition), enter, exit)
}

func Popup() s.Attr {
	return presence(ui.Transition{
		Animation:    ui.Animation{Duration: Normal, Ease: EaseOut},
		ExitDuration: Fast, Pose: true, Opacity: true, Flip: true,
	}, s.Enter(s.Scale(.95), s.Y(-4), s.Opacity(0)), s.Exit(s.Scale(.95), s.Y(-4), s.Opacity(0)))
}

func Modal() s.Attr {
	return presence(ui.Transition{
		Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
		ExitDuration: Normal, Pose: true, Opacity: true,
	}, s.Enter(s.Scale(.95), s.Opacity(0)), s.Exit(s.Scale(.95), s.Opacity(0)))
}

func Backdrop() s.Attr {
	return presence(ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:   true,
	}, s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
}

func Collapse() s.Attr {
	inset := s.ClipInset(s.Inset{Bottom: 100, Percent: true})
	return presence(ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
		ClipInset: true, Height: true,
	}, s.Enter(inset), s.Exit(inset))
}

type Side uint8

const (
	Bottom Side = iota
	Top
	Left
	Right
)

func Drawer(side Side) s.Attr {
	x, y := float32(0), float32(0)
	switch side {
	case Top:
		y = -100
	case Left:
		x = -100
	case Right:
		x = 100
	default:
		y = 100
	}
	offset := s.TranslatePercent(x, y)
	return presence(ui.Transition{
		Animation:    ui.Animation{Duration: Slow, Ease: EaseOut},
		ExitDuration: 200 * time.Millisecond, Pose: true,
	}, s.Enter(offset), s.Exit(offset))
}

func Toast() s.Attr {
	return presence(ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut},
		Pose:      true, Opacity: true,
	}, s.Enter(s.Y(20), s.Opacity(0)), s.Exit(s.Y(20), s.Opacity(0)))
}

func Thumb() ui.Animation {
	if Reduced() {
		return ui.Animation{Duration: -1}
	}
	return ui.Animation{Duration: Normal, Ease: EaseOut}
}

// Menu uses the shared Base/Vega motion for opaque menu panels.
func Menu() s.Attr {
	if !theme.MenuOf().Animated() {
		return ui.Animate(nil)
	}
	return presence(ui.Transition{
		Animation:    ui.Animation{Duration: Fast, Ease: ui.CubicBezier(.25, .1, .25, 1)},
		ExitDuration: Fast, Pose: true, Opacity: true, Flip: true,
	}, s.Enter(s.Scale(.95), s.Y(-8), s.Opacity(0)), s.Exit(s.Scale(.95), s.Opacity(0)))
}
