package control

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type comboStyle struct {
	field                                                 inputStyle
	list                                                  selectstyle.Profile
	popupHeight, popupMargin, popupFill                   float32
	popupBorder                                           bool
	chipsX, chipsWithValuesX, chipsY, chipsGap            float32
	chipHeight, chipPadding, chipRadius, chipRadiusOffset float32
	chipUsesInput, chipUsesForeground                     bool
	removeSize, removeInset, removePadding                float32
}

func comboStyleOf(style theme.Style) comboStyle {
	style = style.Normalized()
	s := comboStyle{
		field: inputStyles[style], list: selectstyle.Of(style),
		popupHeight: 32, popupMargin: 4, popupFill: .3, popupBorder: true,
		chipsX: 10, chipsWithValuesX: 6, chipsY: 6, chipsGap: 6,
		chipHeight: 22, chipPadding: 6, chipRadius: .6, removeSize: 24, removeInset: -4,
	}
	switch style {
	case theme.StyleNova, theme.StyleLyra, theme.StyleRhea:
		s.chipsWithValuesX, s.chipsY, s.chipsGap = 4, 4, 4
		s.chipHeight = 21
		switch style {
		case theme.StyleNova:
			s.list.CaptionX, s.list.CaptionY = 8, 6
		case theme.StyleLyra:
			s.chipRadius = 0
		case theme.StyleRhea:
			s.list.CaptionY, s.popupFill = 6, .5
			s.chipUsesInput, s.chipRadius = true, 1.8
			s.removeSize, s.removeInset, s.removePadding = 18, -2, 2
		}
	case theme.StyleMira:
		s.popupHeight, s.popupFill, s.popupBorder = 28, .2, false
		s.chipsX, s.chipsWithValuesX, s.chipsY, s.chipsGap = 8, 4, 2, 4
		s.chipHeight, s.chipRadiusOffset, s.chipUsesForeground = 19, -2, true
	case theme.StyleMaia:
		s.list.CaptionX = 14
		s.popupHeight, s.popupBorder = 36, false
		s.chipPadding, s.chipRadius, s.chipUsesForeground = 8, 2.6, true
	case theme.StyleLuma:
		s.popupMargin, s.popupFill = 6, .5
		s.chipsX, s.chipPadding, s.chipRadius, s.chipUsesInput = 12, 8, 2.2, true
	case theme.StyleSera:
		s.popupMargin, s.popupFill = 6, 0
		s.chipsX, s.chipsWithValuesX, s.chipRadius, s.chipPadding = 0, 0, 0, 8
	}
	return s
}

func (s comboStyle) editorFont(c *ui.Context, size Size) float32 {
	return theme.ControlFontSize(c, selectReferenceFont(s.list, size), 0)
}

func (s comboStyle) editorHeight(c *ui.Context, size Size) float32 {
	height := s.field.height
	if size != DefaultSize {
		height, _ = metrics(size)
	}
	return max(height, s.editorFont(c, size)*s.list.Line+2)
}

func (s comboStyle) popupEditorHeight(c *ui.Context) float32 {
	return max(s.popupHeight, s.editorFont(c, DefaultSize)*s.list.Line+s.popupHeight-s.list.Font*s.list.Line)
}

func (s comboStyle) borderSpace() float32 {
	if s.field.underline {
		return 1
	}
	return 2
}

func (s comboStyle) chipFill(t *theme.Tokens) ui.Color {
	if s.chipUsesInput {
		if t.Dark {
			return t.Input.Alpha(.6)
		}
		return t.Input
	}
	if s.chipUsesForeground {
		return t.MutedForeground.Alpha(.1)
	}
	return t.Muted
}
