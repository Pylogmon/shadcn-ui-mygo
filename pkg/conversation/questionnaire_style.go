package conversation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type questionnaireTypography struct {
	font, line float32
	weight     int
}

func (s questionnaireTypography) attrs(scale float32) style.Attr {
	size := s.font * scale
	if s.weight > 0 {
		return style.Of(style.FontSize(size), style.LineHeight(s.line), style.FontWeight(style.Weight(s.weight)))
	}
	return style.Of(style.FontSize(size), style.LineHeight(s.line))
}

func (s questionnaireTypography) apply(element ui.Element) ui.Element {
	return element.Style(s.attrs(theme.ControlFontSize(1, 0)))
}

type questionnaireStyle struct {
	preset                                     theme.Style
	rootGap, itemGap, choicesGap, labelGap     float32
	title, description, progress, errorText    questionnaireTypography
	uppercase                                  bool
	errorTop, actionsGap, actionsHeight        float32
	choiceX, choiceY, choiceGap, choiceRadius  float32
	choice                                     questionnaireTypography
	choiceRing, choiceRingAlpha                float32
	indicatorSize, indicatorRadius             float32
	shortcutSize, shortcutFont, shortcutRadius float32
}

func questionnaireStyleOf(preset theme.Style) questionnaireStyle {
	preset = preset.Normalized()
	sm := questionnaireTypography{font: 14, line: 20.0 / 14}
	xs := questionnaireTypography{font: 12, line: 4.0 / 3}
	relaxed := questionnaireTypography{font: 12, line: 1.625}
	s := questionnaireStyle{
		preset: preset, rootGap: 24, itemGap: 20, choicesGap: 12, labelGap: 4,
		title: questionnaireTypography{16, 1.5, 600}, description: sm, progress: questionnaireTypography{12, 4.0 / 3, 500}, errorText: sm,
		errorTop: 8, actionsGap: 8, actionsHeight: 36,
		choiceX: 16, choiceY: 14, choiceGap: 12, choiceRadius: .8, choice: sm,
		choiceRing: 3, choiceRingAlpha: .5, indicatorSize: 16, indicatorRadius: 4,
		shortcutSize: 20, shortcutFont: 10, shortcutRadius: .8,
	}
	switch preset {
	case theme.StyleVega:
		s.errorTop = 0
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.rootGap, s.itemGap, s.choicesGap, s.labelGap = 16, 16, 8, 2
		s.choiceX, s.choiceY, s.choiceGap = 12, 10, 10
		s.title, s.choiceRadius, s.actionsHeight = questionnaireTypography{16, 1.375, 500}, 1, 32
		switch preset {
		case theme.StyleLyra:
			s.title, s.description, s.choice, s.errorText = questionnaireTypography{14, 20.0 / 14, 500}, relaxed, xs, xs
			s.choiceRadius, s.choiceRing, s.indicatorRadius, s.shortcutRadius = 0, 1, 0, 0
			s.actionsGap, s.shortcutSize = 6, 16
		case theme.StyleMira:
			s.title, s.description, s.choice, s.errorText = questionnaireTypography{14, 20.0 / 14, 600}, relaxed, relaxed, relaxed
			s.progress = questionnaireTypography{10, 1.5, 500}
			s.itemGap, s.choicesGap, s.actionsGap, s.actionsHeight = 12, 6, 6, 28
			s.choiceRadius, s.choiceRing, s.choiceRingAlpha = 1.4, 2, .3
			s.shortcutSize, s.shortcutFont, s.shortcutRadius = 16, 9, .6
		}
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea:
		s.shortcutRadius = 0 // The shortcut uses a pill radius.
		s.choiceRadius, s.indicatorRadius = 2.6, 6
		if preset != theme.StyleMaia {
			s.choiceY, s.choiceRadius, s.indicatorRadius = 12, 1.8, 5
			if preset == theme.StyleLuma {
				s.choiceGap, s.choiceRadius = 10, 2.2
			} else {
				s.actionsHeight = 32
			}
		}
	case theme.StyleSera:
		s.uppercase = true
		s.title = questionnaireTypography{12, 4.0 / 3, 600}
		s.choiceY, s.choiceRadius, s.choiceRing, s.choiceRingAlpha = 16, 0, 2, .3
		s.indicatorSize, s.indicatorRadius, s.shortcutRadius, s.actionsHeight = 18, 0, 0, 40
	}
	return s
}

func (s questionnaireStyle) caption(text string, kind questionnaireTypography) ui.Element {
	c := ui.Current()
	display := text
	if s.uppercase {
		display = cases.Upper(language.Make(c.Locale())).String(text)
	}
	e := kind.apply(ui.Text(display))
	if s.uppercase {
		e.Label(text).Style(style.LetterSpacing(theme.ControlFontSize(kind.font, 0) * .025))
	}
	return e
}

func (s questionnaireStyle) choiceFace(t *theme.Tokens, checked, invalid bool) style.Attr {
	bg, hover, fill, border, selectedBorder := style.Transparent, t.Muted.Alpha(.5), t.Muted, t.Input, t.Primary.Alpha(.4)
	switch s.preset {
	case theme.StyleVega, theme.StyleNova:
		if t.Dark {
			bg = t.Input.Alpha(.2)
		}
	case theme.StyleMaia, theme.StyleMira, theme.StyleLuma, theme.StyleRhea:
		hover, fill = t.Input.Alpha(.4), t.Primary.Alpha(.1)
	case theme.StyleLyra:
		selectedBorder = t.Foreground.Alpha(.3)
	case theme.StyleSera:
		fill, selectedBorder = t.Primary.Alpha(.05), t.Primary.Alpha(.3)
		if t.Dark {
			fill, selectedBorder = t.Primary.Alpha(.1), t.Primary.Alpha(.2)
		}
	}
	var attrs []style.Attr
	if s.preset == theme.StyleVega {
		attrs = append(attrs, style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, .05)}))
	}
	if checked {
		bg, hover, border = fill, fill, selectedBorder
	}
	if !t.DisableFocusRings {
		focus := style.Shadow(style.BoxShadow{Spread: s.choiceRing, Color: t.Ring.Alpha(s.choiceRingAlpha)})
		if s.preset != theme.StyleSera {
			focus = style.Of(focus, style.BorderColor(t.Ring))
		}
		attrs = append(attrs, style.FocusVisible(focus))
	}
	if invalid {
		border = t.Destructive
	}
	return style.Of(append(attrs, style.Background(bg), style.BorderWidth(1), style.BorderColor(border),
		style.Hover(style.Background(hover)))...)
}

func (s questionnaireStyle) indicator(t *theme.Tokens, multiple, checked bool) (style.Attr, style.Color, float32) {
	fill, border, ink := style.Transparent, t.Input, t.PrimaryForeground
	radius, dot := s.indicatorRadius, float32(8)
	if !multiple {
		radius = s.indicatorSize / 2
	}
	switch s.preset {
	case theme.StyleLuma, theme.StyleRhea:
		fill, border = t.Input.Alpha(.9), style.Transparent
		if t.Dark {
			dot = 10
		}
	case theme.StyleVega, theme.StyleNova, theme.StyleMaia, theme.StyleMira:
		if t.Dark {
			fill = t.Input.Alpha(.3)
		}
	}
	if checked {
		fill, border = t.Primary, t.Primary
		if s.preset == theme.StyleSera && !multiple {
			fill, border, ink = style.Transparent, t.Foreground, t.Foreground
		}
	}
	return style.Of(style.Width(s.indicatorSize), style.Height(s.indicatorSize), style.Radius(radius), style.BorderWidth(1), style.BorderColor(border), style.Background(fill)), ink, dot
}

func (s questionnaireStyle) shortcut(scale float32, t *theme.Tokens) style.Attr {
	fill, border, radius := t.Background, t.Input, t.Radius*s.shortcutRadius
	switch s.preset {
	case theme.StyleMaia:
		fill, radius = fill.Alpha(.8), s.shortcutSize/2
	case theme.StyleLuma, theme.StyleRhea:
		fill, border, radius = fill.Alpha(.8), t.Primary.Alpha(.1), s.shortcutSize/2
	case theme.StyleMira:
		fill = fill.Alpha(.8)
	}
	face := style.Of(style.Width(s.shortcutSize), style.Height(s.shortcutSize), style.Radius(radius), style.BorderWidth(1),
		style.BorderColor(border), style.Background(fill), style.TextColor(t.MutedForeground),
		style.FontSize(s.shortcutFont*scale))
	if s.preset == theme.StyleVega {
		face = style.Of(face, style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, .05)}))
	}
	return face
}
