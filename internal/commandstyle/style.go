package commandstyle

import (
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type Profile struct {
	Radius, RootPadding, DialogWidth              float32
	InputHeight, InputRadius, InputFill, DarkFill float32
	InputBorderAlpha                              float32
	InputInset, InputBottom, SearchStart          float32
	Underline, InputDivider                       bool
	Font, Line, Icon, Shortcut                    float32
	RowX, RowY, RowRadius, DialogRowRadius        float32
	RowWeight                                     int
	GroupPadding, HeadingX, HeadingY, ScrollPad   float32
	HeadingWeight                                 int
	UppercaseHeading                              bool
	SeparatorX, SeparatorY, SeparatorAlpha        float32
}

func Of(style theme.Style) Profile {
	style = style.Normalized()
	p := Profile{
		Radius: 1.4, RootPadding: 4, DialogWidth: 448,
		InputHeight: 32, InputRadius: 1, InputFill: .3, DarkFill: .3, InputBorderAlpha: .3, InputInset: 4, SearchStart: 8,
		Font: 14, Line: 20.0 / 14, Icon: 16, Shortcut: 12,
		RowX: 8, RowY: 6, RowRadius: .6, DialogRowRadius: 1, RowWeight: 400,
		GroupPadding: 4, HeadingX: 8, HeadingY: 6, ScrollPad: 4, HeadingWeight: 500,
		SeparatorX: 4, SeparatorAlpha: 1,
	}
	switch style {
	case theme.StyleNova:
		p.DialogWidth = 384
	case theme.StyleLyra:
		p.Radius, p.RootPadding, p.DialogWidth = 0, 0, 384
		p.InputRadius, p.InputInset = 0, 0
		p.InputDivider = true
		p.Font, p.Line = 12, 4.0/3
		p.RowY, p.RowRadius, p.DialogRowRadius = 8, 0, 0
		p.GroupPadding, p.ScrollPad, p.HeadingWeight = 0, 0, 400
	case theme.StyleMira:
		p.DialogWidth, p.InputRadius, p.InputFill, p.InputBorderAlpha = 384, .8, .2, 1
		p.Font, p.Line, p.Icon, p.Shortcut = 12, 1.625, 14, 10
		p.RowX, p.RowRadius, p.DialogRowRadius, p.HeadingX = 10, .8, .8, 10
		p.SeparatorY, p.SeparatorAlpha = 4, .5
	case theme.StyleLuma, theme.StyleMaia:
		p.Radius, p.InputHeight, p.InputRadius = 2.6, 36, 2.6
		p.RowX, p.RowY, p.HeadingX, p.HeadingY = 12, 8, 12, 8
		p.RowRadius, p.DialogRowRadius = 1, 1.8
		p.InputBorderAlpha, p.SeparatorX, p.SeparatorY, p.SeparatorAlpha = 0, 0, 4, .5
		p.SearchStart = 12
		if style == theme.StyleLuma {
			p.InputFill, p.DarkFill, p.GroupPadding = .5, .5, 6
			p.RowRadius, p.DialogRowRadius, p.RowWeight, p.SeparatorY = 1.8, 2.2, 500, 6
		} else {
			p.InputBorderAlpha = 1
		}
	case theme.StyleRhea:
		p.Radius, p.InputRadius, p.InputFill, p.DarkFill = 2.2, 1.8, .5, .5
		p.InputBorderAlpha = 0
		p.RowRadius, p.DialogRowRadius = 1.4, 1.8
		p.SeparatorX, p.SeparatorY, p.SeparatorAlpha = 0, 4, .5
	case theme.StyleSera:
		p.Radius, p.RootPadding, p.InputRadius, p.InputHeight = 0, 0, 0, 40
		p.InputFill, p.DarkFill, p.InputBottom, p.SearchStart = 0, 0, 4, 12
		p.Underline, p.Icon = true, 14
		p.RowX, p.RowY, p.RowRadius, p.DialogRowRadius = 12, 8, 0, 0
		p.GroupPadding, p.HeadingX, p.HeadingY, p.HeadingWeight = 6, 12, 8, 600
		p.UppercaseHeading = true
		p.SeparatorX, p.SeparatorY, p.SeparatorAlpha = 6, 6, .5
	}
	return p
}

func (p Profile) ResolvedInputHeight() float32 {
	return p.InputHeightForFont(theme.ControlFontSize(p.Font, 0))
}

func (p Profile) InputHeightForFont(font float32) float32 {
	return max(p.InputHeight, p.InputHeight+(font-p.Font)*p.Line)
}

func (p Profile) InputBlockHeight() float32 {
	height := p.ResolvedInputHeight() + p.InputInset + p.InputBottom
	if p.InputDivider {
		height++
	}
	return height
}
