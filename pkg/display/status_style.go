package display

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type alertStyle struct {
	radius, x, y, gap, iconGap, icon, iconTop float32
	font, line, descriptionLine, paragraphGap float32
	actionTop, actionEnd                      float32
	weight                                    int
	stripe                                    bool
}

func alertStyleOf(style theme.Style) alertStyle {
	s := alertStyle{
		radius: 1, x: 16, y: 12, gap: 2, iconGap: 10, icon: 16, iconTop: 2,
		font: 14, line: 20.0 / 14, descriptionLine: 20.0 / 14, paragraphGap: 16,
		actionTop: 10, actionEnd: 12, weight: 500,
	}
	switch style.Normalized() {
	case theme.StyleNova, theme.StyleLyra:
		s.x, s.y, s.iconGap, s.actionTop, s.actionEnd = 10, 8, 8, 8, 8
		if style == theme.StyleLyra {
			s.radius, s.iconTop, s.font, s.line, s.descriptionLine, s.paragraphGap = 0, 0, 12, 4.0/3, 1.625, 8
			s.actionTop, s.actionEnd = 5, 5
		}
	case theme.StyleMira:
		s.x, s.y, s.iconGap, s.icon, s.font, s.line, s.descriptionLine = 8, 6, 6, 14, 12, 1.625, 1.625
		s.actionTop, s.actionEnd = 6, 8
	case theme.StyleLuma, theme.StyleRhea:
		s.radius = 1.8
	case theme.StyleSera:
		s.radius, s.gap, s.weight, s.stripe = 0, 4, 600, true
	}
	return s
}

type emptyStyle struct {
	radius, padding, headerGap, descriptionTop float32
	mediaSize, mediaRadius, icon               float32
	font, contentLine, contentGap              float32
	titleFont, titleLine, tracking             float32
	titleWeight                                int
	uppercase                                  bool
}

func emptyStyleOf(style theme.Style) emptyStyle {
	s := emptyStyle{
		radius: 1, padding: 48, headerGap: 8, mediaSize: 40, mediaRadius: 1, icon: 24,
		font: 14, contentLine: 20.0 / 14, contentGap: 16, titleFont: 18, titleLine: 28.0 / 18, tracking: -.025, titleWeight: 500,
	}
	switch style.Normalized() {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.radius, s.padding, s.mediaSize, s.icon, s.contentGap, s.titleFont, s.titleLine = 1.4, 24, 32, 16, 10, 14, 20.0/14
		if style == theme.StyleLyra {
			s.radius, s.mediaRadius, s.font, s.contentLine, s.tracking = 0, 0, 12, 4.0/3, 0
		} else if style == theme.StyleMira {
			s.headerGap, s.mediaRadius, s.font, s.contentLine, s.contentGap = 4, .8, 12, 1.625, 8
		}
	case theme.StyleLuma:
		s.radius, s.mediaRadius, s.icon = 1.8, 1.4, 20
	case theme.StyleRhea:
		s.radius, s.mediaRadius, s.icon = 2.2, 1.4, 20
	case theme.StyleSera:
		s.radius, s.mediaRadius, s.icon, s.descriptionTop = 0, 0, 20, 2
		s.tracking, s.titleWeight, s.uppercase = .05, 600, true
	}
	return s
}
