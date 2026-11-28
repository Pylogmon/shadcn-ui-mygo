package conversation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type questionnaireTypography struct {
	font, line float32
	weight     int
}

func (s questionnaireTypography) apply(c *ui.Context, element ui.Element) ui.Element {
	element.FontSize(theme.ControlFontSize(c, s.font, 0)).LineHeight(s.line)
	if s.weight > 0 {
		element.FontWeight(s.weight)
	}
	return element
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

func (s questionnaireStyle) caption(c *ui.Context, text string, kind questionnaireTypography) ui.Element {
	display := text
	if s.uppercase {
		display = cases.Upper(language.Make(c.Locale())).String(text)
	}
	e := kind.apply(c, ui.Text(c, display))
	if s.uppercase {
		e.Label(text).LetterSpacing(theme.ControlFontSize(c, kind.font, 0) * .025)
	}
	return e
}

func (s questionnaireStyle) paintChoice(button ui.Element, t *theme.Tokens, checked, invalid bool) {
	bg, hover, fill, border, selectedBorder := ui.Transparent, t.Muted.Alpha(.5), t.Muted, t.Input, t.Primary.Alpha(.4)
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
	if button.Hovered() && !button.IsDisabled() {
		bg = hover
	}
	if checked {
		bg, border = fill, selectedBorder
	}
	if invalid {
		border = t.Destructive
	}
	if s.preset == theme.StyleVega {
		button.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .05))
	}
	if button.FocusVisible() && !button.IsDisabled() {
		if s.preset != theme.StyleSera {
			border = t.Ring
		}
		button.Shadow(0, 0, 0, s.choiceRing, t.Ring.Alpha(s.choiceRingAlpha))
	}
	button.Background(bg).Border(1, border).Invalid(invalid)
}

func (s questionnaireStyle) indicator(c *ui.Context, multiple, checked bool, offset float32) (ui.Element, ui.Color, float32) {
	t := theme.TokensOf(c)
	fill, border, ink := ui.Transparent, t.Input, t.PrimaryForeground
	radius, dot := s.indicatorRadius, float32(8)
	if !multiple {
		radius = s.indicatorSize / 2
	}
	switch s.preset {
	case theme.StyleLuma, theme.StyleRhea:
		fill, border = t.Input.Alpha(.9), ui.Transparent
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
			fill, border, ink = ui.Transparent, t.Foreground, t.Foreground
		}
	}
	return ui.Box(c).Size(s.indicatorSize, s.indicatorSize).Shrink(0).Radius(radius).Border(1, border).Background(fill).
		Center().Translate(0, offset).IgnoreInput(true).AccessHidden(true), ink, dot
}

func (s questionnaireStyle) shortcut(c *ui.Context, key string, offset float32) ui.Element {
	t := theme.TokensOf(c)
	fill, border, radius := t.Background, t.Input, t.Radius*s.shortcutRadius
	switch s.preset {
	case theme.StyleMaia:
		fill, radius = fill.Alpha(.8), s.shortcutSize/2
	case theme.StyleLuma, theme.StyleRhea:
		fill, border, radius = fill.Alpha(.8), t.Primary.Alpha(.1), s.shortcutSize/2
	case theme.StyleMira:
		fill = fill.Alpha(.8)
	}
	e := ui.Box(c).Size(s.shortcutSize, s.shortcutSize).Shrink(0).Center().Translate(0, offset).Radius(radius).
		Border(1, border).Background(fill).TextColor(t.MutedForeground).Font("monospace").
		FontSize(theme.ControlFontSize(c, s.shortcutFont, 0)).FontWeight(500).LineHeight(1).IgnoreInput(true).AccessHidden(true)
	if s.preset == theme.StyleVega {
		e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .05))
	}
	return e.Children(func() { ui.Text(c, key) })
}
