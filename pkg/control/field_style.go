package control

import (
	"sync"

	"github.com/egoist/mygo/style"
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
	return e.Style(s.attrs())
}

func (s fieldType) attrs() style.Attr {
	return style.Of(style.FontSize(s.size), style.LineHeight(s.line), style.FontWeight(style.Weight(s.weight)), style.LetterSpacing(s.spacing))
}

func (s fieldType) text(text string) ui.Element {
	c := ui.Current()
	if s.uppercase {
		caption := cases.Upper(language.Make(c.Locale())).String(text)
		return s.apply(ui.Text(caption).Label(text))
	}
	return s.apply(ui.Text(text))
}

func fieldText(text string, look func() fieldType) ui.Element {
	c := ui.Current()
	return ui.Text(func() string {
		if look().uppercase {
			return cases.Upper(language.Make(c.Locale())).String(text)
		}
		return text
	}).Label(text).Style(style.Dynamic(func() style.Attr { return look().attrs() }))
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

func styleFieldCard(e ui.Element, p FieldLabelProps, tokens func() *theme.Tokens) {
	selected := p.SelectedSource
	if selected == nil {
		selected = func() bool { return p.Selected }
	}
	e.Style(style.Direction(style.Vertical), style.Width(style.Fill), style.BorderWidth(1), style.Dynamic(func() style.Attr {
		t := tokens()
		look := fieldStyleOf(t.Style)
		attrs := []style.Attr{style.Padding(look.cardPadding), style.Radius(t.Radius * look.cardRadius), style.BorderColor(t.Border)}
		if !p.disabled() {
			hover := t.Muted.Alpha(.5)
			if look.cardInputHover {
				hover = t.Input.Alpha(.4)
			}
			attrs = append(attrs, style.Hover(style.Background(hover)))
		}
		if selected() {
			alpha, borderAlpha := float32(.05), float32(.3)
			if t.Dark {
				alpha, borderAlpha = .1, .2
			}
			fill := t.Primary.Alpha(alpha)
			if look.cardInputFill {
				fill = t.Input.Alpha(.3)
			}
			attrs = append(attrs, style.Background(fill))
			if look.cardSelectedBorder {
				attrs = append(attrs, style.BorderColor(t.Primary.Alpha(borderAlpha)))
			}
		}
		return style.Of(attrs...)
	}))
}

func styleFieldCardFocus(card ui.Element, tokens func() *theme.Tokens, focused func() bool) {
	card.Style(style.Dynamic(func() style.Attr {
		t := tokens()
		if t.DisableFocusRings || !focused() {
			return style.Attr{}
		}
		look := fieldStyleOf(t.Style)
		ring := style.Shadow(style.BoxShadow{Spread: look.cardRing.width, Color: t.Ring.Alpha(look.cardRing.alpha)})
		if look.cardFocusBorder {
			return style.Of(ring, style.BorderColor(t.Ring))
		}
		return ring
	}))
}

var fieldCards sync.Map    // map[*ui.Context]*[]ui.Element
var choiceTargets sync.Map // map[ui.Element]func() bool, retaining the disabled source

func fieldChoiceFocus(control ui.Element) func() bool {
	if value, inside := fieldCards.Load(ui.Current()); inside {
		controls := value.(*[]ui.Element)
		*controls = append(*controls, control)
		return func() bool { return false }
	}
	return control.FocusVisible
}

func isFieldChoiceTarget(target ui.Element) bool {
	_, ok := choiceTargets.Load(target)
	return ok && target.Valid()
}
