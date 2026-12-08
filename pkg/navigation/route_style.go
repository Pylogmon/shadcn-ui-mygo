package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type routeStyle struct {
	crumbFont, crumbLine                 float32
	crumbGap, crumbWideGap, crumbItemGap float32
	crumbEllipsis, crumbDots             float32
	crumbUppercase                       bool
	pageGap, pageEllipsis, pageDots      float32
	pageArrowPadding                     float32
}

func routeStyleOf(style theme.Style) routeStyle {
	s := routeStyle{
		crumbFont: 14, crumbLine: 20.0 / 14, crumbGap: 6, crumbWideGap: 10, crumbItemGap: 6,
		crumbEllipsis: 20, crumbDots: 16, pageGap: 4, pageEllipsis: 36, pageDots: 16, pageArrowPadding: 8,
	}
	switch preset := style.Normalized(); preset {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.crumbWideGap, s.crumbItemGap = 6, 4
		s.pageGap, s.pageEllipsis, s.pageArrowPadding = 2, 32, 6
		if preset == theme.StyleLyra {
			s.crumbFont, s.crumbLine = 12, 16.0/12
		} else if preset == theme.StyleMira {
			s.crumbFont, s.crumbLine, s.crumbEllipsis, s.crumbDots = 12, 1.625, 16, 14
			s.pageEllipsis, s.pageDots, s.pageArrowPadding = 28, 14, 8
		}
	case theme.StyleRhea:
		s.pageEllipsis, s.pageArrowPadding = 32, 6
	case theme.StyleSera:
		s.crumbFont, s.crumbLine, s.crumbUppercase = 12, 16.0/12, true
	}
	return s
}

func (s routeStyle) crumbTypography(element ui.Element) ui.Element {
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(s.crumbFont, 0) })
	element.Style(style.FontSize(font), style.LineHeight(s.crumbLine))
	if s.crumbUppercase {
		element.Style(style.LetterSpacing(font * .025))
	}
	return element
}
