package display

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type itemSizeStyle struct {
	x, y, gap                        float32
	contentGap                       float32
	descriptionFont, descriptionLine float32
	imageSize, imageRadius           float32
}

type itemStyle struct {
	sizes                [3]itemSizeStyle
	radius, font, line   float32
	titleFont, titleLine float32
	titleWeight          int
	titleUppercase       bool
}

func itemStyleOf(style theme.Style) itemStyle {
	s := itemStyle{
		sizes: [3]itemSizeStyle{
			{x: 16, y: 14, gap: 14, contentGap: 4, descriptionFont: 14, descriptionLine: 1.5, imageSize: 40, imageRadius: .6},
			{x: 12, y: 10, gap: 10, contentGap: 4, descriptionFont: 14, descriptionLine: 1.5, imageSize: 32, imageRadius: .6},
			{x: 10, y: 8, gap: 8, descriptionFont: 12, descriptionLine: 1.5, imageSize: 24, imageRadius: .6},
		},
		radius: .8, font: 14, line: 20.0 / 14, titleFont: 14, titleLine: 1.375, titleWeight: 500,
	}
	regular, small, extraSmall := &s.sizes[ItemDefaultSize], &s.sizes[ItemSmall], &s.sizes[ItemExtraSmall]
	switch preset := style.Normalized(); preset {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		regular.x, regular.y, regular.gap = 12, 10, 10
		switch preset {
		case theme.StyleNova:
			s.radius = 1
		case theme.StyleLyra, theme.StyleMira:
			s.font, s.titleFont, s.line = 12, 12, 16.0/12
			for i := range s.sizes {
				s.sizes[i].descriptionFont, s.sizes[i].descriptionLine = 12, 1.625
			}
			if preset == theme.StyleLyra {
				s.radius, s.titleLine = 0, 16.0/12
				regular.imageRadius, small.imageRadius, extraSmall.imageRadius = 0, 0, 0
			} else {
				s.line = 1.625
				extraSmall.gap, extraSmall.contentGap, regular.imageSize = 10, 2, 32
			}
		}
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea, theme.StyleSera:
		s.radius = 1.8
		small.x, small.y, small.gap = 14, 12, 14
		extraSmall.contentGap = 2
		if preset != theme.StyleRhea {
			extraSmall.x, extraSmall.y, extraSmall.gap = 12, 10, 10
		}
		for i := range s.sizes {
			s.sizes[i].descriptionFont, s.sizes[i].descriptionLine = 14, 20.0/14
		}
		switch preset {
		case theme.StyleMaia:
			regular.imageRadius, small.imageRadius, extraSmall.imageRadius = 1, 1, .8
		case theme.StyleSera:
			s.radius, s.titleFont, s.titleWeight, s.titleUppercase = 0, 12, 600, true
			for i := range s.sizes {
				s.sizes[i].imageRadius, s.sizes[i].descriptionLine = 0, 1.625
			}
		default:
			regular.imageRadius, small.imageRadius, extraSmall.imageRadius = 1.4, 1.4, 1
		}
	}
	return s
}

func (s itemStyle) size(size ItemSize) itemSizeStyle {
	if size > ItemExtraSmall {
		return s.sizes[ItemDefaultSize]
	}
	return s.sizes[size]
}
