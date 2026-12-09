package popupstyle

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const MenuIconSize = 16

// MenuStyle defines the surface and typography shared by styled menus.
type MenuStyle struct {
	PanelPadding                    float32
	RowX, RowY, RowGap, RowRadius   float32
	RowFont, RowLine, Inset         float32
	CaptionFont, CaptionX, CaptionY float32
	SeparatorX, SeparatorY          float32
	RowWeight, CaptionWeight        int
	UppercaseRow, UppercaseCaption  bool
	CaptionMuted                    bool
	panelRadius, ring               float32
	shadow                          int
}

func MenuOf(preset theme.Style) MenuStyle {
	p := MenuStyle{
		PanelPadding: 4, panelRadius: .8, ring: .1, shadow: 1,
		RowX: 8, RowY: 6, RowGap: 8, RowRadius: .6,
		RowFont: 14, RowLine: 20.0 / 14, Inset: 32,
		CaptionFont: 12, CaptionX: 8, CaptionY: 6, CaptionWeight: 500, CaptionMuted: true,
		SeparatorX: 4, SeparatorY: 4,
	}
	switch preset.Normalized() {
	case theme.StyleNova:
		p.panelRadius, p.RowRadius = 1, .8
		p.RowX, p.RowY, p.RowGap, p.Inset = 6, 4, 6, 28
		p.CaptionX, p.CaptionY = 6, 4
	case theme.StyleLyra:
		p.PanelPadding, p.panelRadius, p.RowRadius, p.RowY = 0, 0, 0, 8
		p.RowFont, p.RowLine, p.Inset = 12, 4.0/3, 28
		p.CaptionY, p.CaptionWeight, p.SeparatorY = 8, 400, 0
	case theme.StyleMira:
		p.panelRadius, p.RowRadius, p.RowY = 1, .8, 4
		p.RowFont, p.RowLine, p.Inset, p.CaptionWeight = 12, 1.625, 30, 400
	case theme.StyleMaia, theme.StyleLuma:
		p.panelRadius, p.RowRadius, p.ring, p.shadow = 1.8, 1.4, .05, 3
		p.RowX, p.RowY, p.RowGap, p.Inset = 12, 8, 10, 38
		p.CaptionX, p.CaptionY, p.CaptionWeight = 12, 10, 400
		if preset == theme.StyleLuma {
			p.PanelPadding, p.panelRadius, p.RowRadius, p.shadow = 6, 2.2, 1.8, 2
			p.SeparatorX, p.SeparatorY, p.RowWeight = 6, 6, 500
		}
	case theme.StyleRhea:
		p.panelRadius, p.RowRadius, p.ring, p.shadow = 1.8, 1.4, .05, 2
		p.Inset, p.CaptionY, p.CaptionWeight = 28, 4, 400
	case theme.StyleSera:
		p.PanelPadding, p.panelRadius, p.RowRadius = 6, 0, 0
		p.RowX, p.RowY, p.RowGap, p.Inset = 12, 8, 10, 38
		p.RowFont, p.RowLine, p.RowWeight = 12, 4.0/3, 500
		p.CaptionX, p.CaptionY, p.CaptionWeight = 12, 8, 600
		p.SeparatorX, p.SeparatorY, p.UppercaseCaption, p.UppercaseRow = 6, 6, true, true
	}
	return p
}

func (p MenuStyle) ViewportHeight(maxHeight float32) float32 {
	return max(1, maxHeight-2*(p.PanelPadding+1))
}

func (p MenuStyle) RowHeight(font float32) float32 {
	return max(MenuIconSize, font*p.RowLine) + 2*p.RowY
}

func (p MenuStyle) RowAttrs(radius, font float32) style.Attr {
	return style.Of(style.Padding(0, p.RowX), style.Gap(p.RowGap), style.Radius(radius*p.RowRadius),
		style.FontSize(font), style.LineHeight(p.RowLine), style.FontWeight(style.Weight(p.RowWeight)))
}

func (p MenuStyle) CaptionLine() float32 {
	if p.CaptionFont == 14 {
		return 20.0 / 14
	}
	return 4.0 / 3
}

func (p MenuStyle) CaptionSize(font float32) float32 {
	return font * p.CaptionFont / p.RowFont
}

func (p MenuStyle) CaptionAttrs(font float32, tokens theme.Tokens) style.Attr {
	size := p.CaptionSize(font)
	color := tokens.PopoverForeground
	if p.CaptionMuted {
		color = tokens.MutedForeground
	}
	return style.Of(style.Padding(p.CaptionY, p.CaptionX), style.FontSize(size), style.LineHeight(p.CaptionLine()),
		style.FontWeight(style.Weight(p.CaptionWeight)), style.TextColor(color), style.LetterSpacing(MenuLetterSpacing(size, p.UppercaseCaption)))
}

func (p MenuStyle) SeparatorMargin() style.Attr {
	return style.Margin(p.SeparatorY, -min(p.SeparatorX, p.PanelPadding))
}

func MenuText(value string, uppercase bool, locale string) string {
	if uppercase {
		return cases.Upper(language.Make(locale)).String(value)
	}
	return value
}

func MenuLetterSpacing(font float32, uppercase bool) float32 {
	if uppercase {
		return font * .05
	}
	return 0
}

func MenuForeground(menu theme.MenuSnapshot, destructive bool) style.Color {
	if destructive {
		if menu.Translucent() {
			return menu.Tokens.AccentForeground
		}
		return menu.Tokens.Destructive
	}
	return menu.Tokens.PopoverForeground
}

// MenuTheme retains the popup's palette reader for descendants and submenus.
func MenuTheme(read func() theme.MenuSnapshot) *ui.Theme {
	return theme.ThemeWithMenusFrom(func() *theme.Tokens {
		tokens := read().Tokens
		return &tokens
	}, read)
}

func MenuSurface(panel ui.Element, read func() theme.MenuSnapshot, shadow bool) {
	c := ui.Current()
	theme.MenuSurfaceFrom(panel, read).Style(style.Dynamic(func() style.Attr {
		menu := read()
		t := menu.Tokens
		p := MenuOf(t.Style)
		appearance := style.Of(style.Radius(t.Radius*p.panelRadius), style.BorderColor(t.Foreground.Alpha(p.ring)))
		if shadow && menu.BackdropIn(c) == theme.MenuOpaque {
			return style.Of(appearance, shadowAttrs(p.shadow))
		}
		return appearance
	}))
}
