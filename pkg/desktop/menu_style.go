package desktop

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// The pinned shadcn menu classes share metrics across the three Flyout entry points.
type menuProfile struct {
	popupstyle.MenuStyle
	rootMin, submenuMin                              float32
	barHeight, barPadding, barGap, barRadius         float32
	triggerX, triggerY, triggerRadius, triggerOffset float32
	triggerFont, triggerLine                         float32
	contextSubBorder, barShadow                      bool
}

func menuProfileOf(style theme.Style, kind menuKind) menuProfile {
	p := menuProfile{
		MenuStyle: popupstyle.MenuOf(style),
		rootMin:   128, submenuMin: 96,
		barHeight: 36, barPadding: 4, barGap: 4, barRadius: .8,
		triggerX: 8, triggerY: 4, triggerRadius: .6, triggerFont: 14, triggerLine: 20.0 / 14,
	}
	if kind != dropdownMenu {
		p.rootMin, p.submenuMin = 144, 128
	}
	if kind == menubarMenu {
		p.CaptionFont = 14
		p.CaptionMuted = false
	}
	switch style.Normalized() {
	case theme.StyleVega:
		p.contextSubBorder, p.barShadow = true, true
	case theme.StyleNova:
		p.barHeight, p.barPadding, p.barGap, p.barRadius, p.triggerX = 32, 3, 2, 1, 6
		p.triggerY, p.contextSubBorder = 2, true
	case theme.StyleMaia, theme.StyleLuma:
		p.rootMin, p.barRadius, p.triggerRadius = 192, 2.6, 1.4
		p.barGap, p.triggerY = 0, 3
		p.CaptionFont, p.CaptionMuted = 12, true
		if kind == dropdownMenu {
			p.submenuMin = 144
		}
		if kind == menubarMenu {
			p.CaptionX = 14
		}
		p.contextSubBorder = true
		if style == theme.StyleLuma {
			p.barRadius, p.triggerRadius, p.contextSubBorder = 2.2, 1.8, false
		}
	case theme.StyleLyra:
		p.CaptionFont = 12
		p.barHeight, p.barGap, p.barRadius = 32, 2, 0
		p.triggerX, p.triggerRadius, p.triggerFont, p.contextSubBorder = 6, 0, 12, true
		p.triggerY, p.triggerLine = 3.2, 4.0/3
		if kind == menubarMenu {
			p.Inset = 32
		}
	case theme.StyleMira:
		p.rootMin, p.submenuMin = 128, 128
		p.CaptionFont, p.CaptionMuted = 12, true
		p.barRadius, p.triggerRadius, p.triggerOffset, p.triggerFont = 1, .8, -2, 12
		p.triggerY, p.triggerLine = 3.4, 1.625
	case theme.StyleRhea:
		p.CaptionMuted = true
		p.barHeight, p.barPadding, p.barGap, p.barRadius = 32, 3, 0, 1.8
		p.triggerX, p.triggerY, p.triggerRadius = 6, 2, 1.8
	case theme.StyleSera:
		p.rootMin = 192
		p.CaptionFont = 12
		p.barHeight, p.barGap, p.barRadius, p.triggerRadius = 40, 0, 0, 0
		p.triggerY, p.CaptionMuted = 3, true
		if kind == dropdownMenu {
			p.submenuMin = 144
		}
		if kind == menubarMenu {
			p.RowFont, p.RowLine, p.RowWeight, p.UppercaseRow, p.CaptionX = 14, 20.0/14, 0, false, 14
		}
	}
	if kind == menubarMenu {
		p.SeparatorX, p.SeparatorY = 4, 4
	}
	return p
}

type menuLayout struct {
	menuProfile
	font, itemHeight, groupHeight float32
	fontFamily, locale            string
}

func resolveMenuLayout(p MenuContentProps) menuLayout {
	menu := ui.Untrack(theme.MenuOf)
	layout := ui.Untrack(func() menuLayout {
		return resolveMenuLayoutWith(p, menu.Tokens.Style, theme.ControlFontSize)
	})
	layout.fontFamily, layout.locale = menu.Fonts.Body, ui.Current().Locale()
	return layout
}

func menuLayoutSource(p MenuContentProps) func() menuLayout {
	c := ui.Current()
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	fontFamily := ui.Untrack(theme.FontsOf).Body
	return func() menuLayout {
		layout := resolveMenuLayoutWith(p, tokens().Style, fontSize)
		layout.fontFamily, layout.locale = fontFamily, c.Locale()
		return layout
	}
}

func resolveMenuLayoutWith(p MenuContentProps, preset theme.Style, fontSize func(reference, override float32) float32) menuLayout {
	profile := menuProfileOf(preset, p.kind)
	if p.selectList {
		profile = menuProfileOf(theme.StyleVega, plainMenu)
		profile.SeparatorX = 0
	}
	font := fontSize(profile.RowFont, p.FontSize)
	height := p.ItemHeight
	if p.ItemHeightSource != nil {
		height = p.ItemHeightSource()
	}
	if height <= 0 || !menuDimensionFinite(height) {
		height = profile.RowHeight(font)
		if p.ItemContent != nil || p.selectList {
			height = max(32, font*(20.0/14)+12)
		}
	}
	groupHeight := profile.CaptionSize(font)*profile.CaptionLine() + 2*profile.CaptionY
	if p.selectList {
		groupHeight = selectstyle.Of(preset).CaptionHeight(font)
	}
	return menuLayout{menuProfile: profile, font: font, itemHeight: height, groupHeight: groupHeight}
}

func (m menuLayout) panelHeight(items []overlay.MenuItem, maxHeight float32) float32 {
	return min(m.contentHeight(items), m.ViewportHeight(maxHeight)) + 2*(m.PanelPadding+1)
}

func (m menuLayout) contentHeight(items []overlay.MenuItem) float32 {
	var height float32
	group := ""
	for _, item := range items {
		if item.Separator {
			height += 1 + 2*m.SeparatorY
			continue
		}
		if item.Group != "" && item.Group != group {
			group = item.Group
			height += m.groupHeight
		}
		height += m.itemHeight
	}
	return height
}
