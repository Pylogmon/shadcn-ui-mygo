package control

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type fieldType struct {
	size, line, spacing float32
	weight              int
	uppercase           bool
}

func (s fieldType) apply(e ui.Element) ui.Element {
	return e.FontSize(s.size).LineHeight(s.line).FontWeight(s.weight).LetterSpacing(s.spacing)
}

func (s fieldType) text(c *ui.Context, text string) ui.Element {
	if s.uppercase {
		caption := cases.Upper(language.Make(c.Locale())).String(text)
		return s.apply(ui.Text(c, caption).Label(text))
	}
	return s.apply(ui.Text(c, text))
}

type fieldStyle struct {
	gap, groupGap, setGap, contentGap, legendMargin float32
	label, title, description, message              fieldType
	legend, legendLabel                             fieldType
	cardPadding, cardRadius                         float32
	cardRing                                        choiceRing
	cardFocusBorder, cardInputFill, cardInputHover  bool
	cardSelectedBorder                              bool
}

func fieldStyleOf(profile theme.Style) fieldStyle {
	normal := fieldType{size: 14, line: 20.0 / 14, weight: 400}
	s := fieldStyle{
		gap: 12, groupGap: 28, setGap: 24, contentGap: 4, legendMargin: 12,
		label:       fieldType{size: 14, line: 1, weight: 500},
		title:       fieldType{size: 14, line: 1.375, weight: 500},
		description: normal, message: normal,
		legend:      fieldType{size: 16, line: 1.5, weight: 500},
		legendLabel: fieldType{size: 14, line: 20.0 / 14, weight: 500},
		cardPadding: 12, cardRadius: .8, cardRing: choiceRing{3, .5},
		cardFocusBorder: true, cardSelectedBorder: true,
	}
	s.description.line = 1.5
	profile = profile.Normalized()
	switch profile {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.gap, s.groupGap, s.setGap, s.contentGap = 8, 20, 16, 2
		s.legendMargin, s.cardPadding, s.cardRadius = 6, 10, 1
	case theme.StyleMaia:
		s.cardPadding, s.cardRadius, s.cardInputHover = 16, 1.4, true
	case theme.StyleLuma, theme.StyleRhea:
		s.cardPadding, s.cardRadius = 16, 1.8
		s.cardInputFill, s.cardInputHover, s.cardSelectedBorder = true, true, false
		if profile == theme.StyleRhea {
			s.groupGap = 24
		}
	case theme.StyleSera:
		s.groupGap, s.cardPadding, s.cardRadius = 40, 16, 0
		s.cardRing, s.cardFocusBorder = choiceRing{2, .3}, false
		s.label = fieldType{size: 12, line: 1.625, weight: 600, spacing: .3, uppercase: true}
		s.title = fieldType{size: 12, line: 1.5, weight: 600, uppercase: true}
		s.legend = fieldType{size: 12, line: 4.0 / 3, weight: 600, uppercase: true}
		s.legendLabel = s.legend
	}
	switch profile {
	case theme.StyleLyra, theme.StyleMira:
		s.label.size, s.title.size, s.title.line = 12, 12, 1.625
		s.description.size, s.description.line = 12, 1.625
		s.legend, s.legendLabel = s.legendLabel, fieldType{size: 12, line: 4.0 / 3, weight: 500}
		s.message.size = 12
		if profile == theme.StyleLyra {
			s.legendMargin, s.cardPadding, s.cardRadius = 10, 8, 0
			s.label.weight, s.title.weight = 400, 400
			s.message.line, s.cardRing.width = 4.0/3, 1
		} else {
			s.groupGap, s.legendMargin, s.cardPadding, s.cardRadius = 16, 8, 8, .8
			s.legendLabel.line, s.message.line = 1.625, 1.625
			s.cardRing, s.cardInputHover, s.cardSelectedBorder = choiceRing{2, .3}, true, false
		}
	}
	return s
}

func (s fieldStyle) labelForChoice(choice bool) fieldType {
	if choice && s.label.uppercase {
		return fieldType{size: 14, line: s.label.line, weight: 400}
	}
	return s.label
}

func (s fieldStyle) composedLabel(choice bool) fieldType {
	typeface := s.labelForChoice(choice)
	if !s.label.uppercase {
		typeface.line = 1.375
	}
	return typeface
}

func (s fieldStyle) card(c *ui.Context, e ui.Element, p FieldLabelProps) {
	t := theme.TokensOf(c)
	e.Column().FillWidth().Padding(s.cardPadding).Radius(t.Radius*s.cardRadius).Border(1, t.Border)
	if e.Hovered() && !e.IsDisabled() {
		if s.cardInputHover {
			e.Background(t.Input.Alpha(.4))
		} else {
			e.Background(t.Muted.Alpha(.5))
		}
	} else if p.Selected {
		if s.cardInputFill {
			e.Background(t.Input.Alpha(.3))
		} else {
			alpha := float32(.05)
			if t.Dark {
				alpha = .1
			}
			e.Background(t.Primary.Alpha(alpha))
		}
	}
	if p.Selected && s.cardSelectedBorder {
		alpha := float32(.3)
		if t.Dark {
			alpha = .2
		}
		e.BorderColor(t.Primary.Alpha(alpha))
	}
}

func (s fieldStyle) focusCard(t *theme.Tokens, card ui.Element) {
	if s.cardFocusBorder {
		card.BorderColor(t.Ring)
	}
	card.Shadow(0, 0, 0, s.cardRing.width, t.Ring.Alpha(s.cardRing.alpha))
}

type fieldChoiceCardKey struct{}

// A choice trigger inside a card leaves keyboard focus on the native control
// while the card paints its outline. The scope lasts only during construction.
func fieldChoiceFocus(c *ui.Context, control ui.Element) bool {
	if !control.FocusVisible() {
		return false
	}
	scope := ui.Local(c.Root(), fieldChoiceCardKey{}, func() *bool { return nil })
	if *scope == nil {
		return true
	}
	**scope = true
	return false
}

type fieldChoiceTargetKey struct{}

func isFieldChoiceTarget(target ui.Element) bool {
	if !target.Valid() {
		return false
	}
	return *ui.Local(target, fieldChoiceTargetKey{}, func() bool { return false })
}
