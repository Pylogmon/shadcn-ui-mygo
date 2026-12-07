package display

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type calendarStyle struct {
	padding, cell, radius                         float32
	captionHeight, captionStart, captionEnd       float32
	captionRing, captionRingAlpha                 float32
	captionShadow, captionFill, captionBorderless bool
	captionUppercase                              bool
}

func calendarStyleOf(preset theme.Style) calendarStyle {
	s := calendarStyle{padding: 12, cell: 32, radius: .8, captionHeight: 32, captionStart: 8, captionEnd: 4, captionRing: 3, captionRingAlpha: .5}
	switch preset.Normalized() {
	case theme.StyleVega:
		s.captionShadow = true
	case theme.StyleNova, theme.StyleLyra:
		s.padding, s.cell, s.captionHeight, s.captionStart = 8, 28, 24, 6
		if preset == theme.StyleLyra {
			s.radius, s.captionRing = 0, 1
		}
	case theme.StyleMira:
		s.cell, s.captionHeight, s.captionEnd, s.captionRing, s.captionRingAlpha = 24, 28, 6, 2, .3
		s.captionFill = true
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea, theme.StyleSera:
		s.captionStart, s.captionEnd = 12, 8
		switch preset {
		case theme.StyleMaia:
			s.radius = 2.6
		case theme.StyleLuma:
			s.radius, s.captionRingAlpha = 2.6, .3
		case theme.StyleRhea:
			s.radius, s.captionRingAlpha, s.captionBorderless = 1.8, .3, true
		case theme.StyleSera:
			s.radius, s.captionRing, s.captionRingAlpha, s.captionUppercase = 0, 2, .3, true
		}
	}
	return s
}

// CalendarCellSize reports the default day square for the current shared style.
// Responsive layouts may use it as an upper bound for CalendarProps.CellSize.
func CalendarCellSize() float32 { return calendarStyleOf(theme.TokensOf().Style).cell }

func (s calendarStyle) captionText(title, locale string) ui.Element {
	font, weight, tracking := float32(14), 500, float32(0)
	display := title
	if s.captionUppercase {
		display = cases.Upper(language.Make(locale)).String(title)
		font, weight, tracking = 12, 600, .025
	}
	font = theme.ControlFontSize(font, 0)
	return ui.Text(display).Label(title).Style(style.FontSize(font), style.FontWeight(style.Weight(weight)), style.LetterSpacing(font*tracking), style.SingleLine(true))
}

func (s calendarStyle) captionSelect(trigger ui.Element) ui.Element {
	t := theme.TokensOf()
	border, fill := t.Input, style.Transparent
	if s.captionBorderless {
		border = style.Transparent
	}
	if s.captionFill {
		opacity := float32(.2)
		if t.Dark {
			opacity = .3
		}
		fill = t.Input.Alpha(opacity)
	}
	height := max(s.captionHeight, theme.ControlFontSize(14, 0)+8)
	trigger.Style(style.Height(height), style.MinHeight(height), style.Padding(0, s.captionEnd, 0, s.captionEnd), style.PaddingStart(s.captionStart), style.Gap(4), style.Background(fill), style.Radius(t.Radius*s.radius), style.Shadow(style.BoxShadow{})).FocusRing(false)
	if s.captionShadow {
		trigger.Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.RGBA(0, 0, 0, .05)}))
	}
	return trigger.Style(style.BorderWidth(1), style.BorderColor(border),
		style.FocusVisible(style.BorderColor(t.Ring), style.Shadow(style.BoxShadow{
			Spread: s.captionRing, Color: t.Ring.Alpha(s.captionRingAlpha),
		})))
}

func calendarNavVariant(p CalendarProps) control.Variant {
	if p.NavigationVariant != nil {
		return *p.NavigationVariant
	}
	return control.Ghost
}

func (s calendarStyle) navigationButton(label string, disabled func() bool, previous bool, size func() float32, variant control.Variant) ui.Element {
	c := ui.Current()
	button := ui.ButtonBase().Label(label).Style(style.Position(style.Absolute), style.Top(s.padding), style.ZIndex(1))
	control.StyleButtonSurface(button, button, control.ButtonProps{Variant: variant, Size: control.Icon})
	return button.Disabled(disabled).Style(style.Width(size), style.Height(size), style.Padding(0)).Children(func() {
		angle := float32(-90)
		if previous != (c.Direction() == ui.RightToLeft) {
			angle = 90
		}
		icon := func() float32 { return min(size(), 16) }
		indicator.ChevronDown().Style(style.Width(icon), style.Height(icon), style.Rotate(angle))
	})
}
