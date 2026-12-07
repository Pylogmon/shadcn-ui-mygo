package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// The pinned shadcn menu classes share metrics across the three Flyout entry points.
type menuProfile struct {
	panelPadding, panelRadius, ring                         float32
	rootMin, submenuMin                                     float32
	rowFont, rowLine, rowX, rowY, rowGap, rowRadius, inset  float32
	captionFont, captionX, captionY, separatorX, separatorY float32
	rowWeight, captionWeight, shadow                        int
	uppercaseRow, uppercaseCaption, contextSubBorder        bool
	barHeight, barPadding, barGap, barRadius                float32
	triggerX, triggerY, triggerRadius, triggerOffset        float32
	triggerFont, triggerLine                                float32
	captionMuted, barShadow                                 bool
}

func menuProfileOf(style theme.Style, kind menuKind) menuProfile {
	p := menuProfile{
		panelPadding: 4, panelRadius: .8, ring: .1, shadow: 1,
		rootMin: 128, submenuMin: 96,
		rowFont: 14, rowLine: 20.0 / 14, rowX: 8, rowY: 6, rowGap: 8, rowRadius: .6, inset: 32,
		captionFont: 12, captionX: 8, captionY: 6, captionWeight: 500, captionMuted: true, separatorX: 4, separatorY: 4,
		barHeight: 36, barPadding: 4, barGap: 4, barRadius: .8,
		triggerX: 8, triggerY: 4, triggerRadius: .6, triggerFont: 14, triggerLine: 20.0 / 14,
	}
	if kind != dropdownMenu {
		p.rootMin, p.submenuMin = 144, 128
	}
	if kind == menubarMenu {
		p.captionFont = 14
		p.captionMuted = false
	}
	switch style.Normalized() {
	case theme.StyleVega:
		p.contextSubBorder, p.barShadow = true, true
	case theme.StyleNova:
		p.panelRadius, p.rowRadius = 1, .8
		p.rowX, p.rowY, p.rowGap, p.inset = 6, 4, 6, 28
		p.captionX, p.captionY = 6, 4
		p.barHeight, p.barPadding, p.barGap, p.barRadius, p.triggerX = 32, 3, 2, 1, 6
		p.triggerY = 2
		p.contextSubBorder = true
	case theme.StyleMaia, theme.StyleLuma:
		p.rootMin, p.ring = 192, .05
		p.panelRadius, p.rowRadius, p.barRadius, p.triggerRadius, p.shadow = 1.8, 1.4, 2.6, 1.4, 3
		p.rowX, p.rowY, p.rowGap, p.inset = 12, 8, 10, 38
		p.captionFont, p.captionX, p.captionY, p.captionWeight = 12, 12, 10, 400
		p.barGap, p.triggerY, p.captionMuted = 0, 3, true
		if kind == dropdownMenu {
			p.submenuMin = 144
		}
		if kind == menubarMenu {
			p.captionX = 14
		}
		p.contextSubBorder = true
		if style == theme.StyleLuma {
			p.panelPadding, p.separatorX, p.separatorY = 6, 6, 6
			p.panelRadius, p.rowRadius, p.barRadius, p.triggerRadius, p.shadow = 2.2, 1.8, 2.2, 1.8, 2
			p.rowWeight, p.contextSubBorder = 500, false
		}
	case theme.StyleLyra:
		p.panelPadding, p.panelRadius, p.rowRadius, p.separatorY = 0, 0, 0, 0
		p.rowFont, p.rowLine, p.rowY, p.inset = 12, 4.0/3, 8, 28
		p.captionFont, p.captionY, p.captionWeight = 12, 8, 400
		p.barHeight, p.barGap, p.barRadius = 32, 2, 0
		p.triggerX, p.triggerRadius, p.triggerFont, p.contextSubBorder = 6, 0, 12, true
		p.triggerY, p.triggerLine = 3.2, 4.0/3
		if kind == menubarMenu {
			p.inset = 32
		}
	case theme.StyleMira:
		p.rootMin, p.submenuMin, p.panelRadius, p.rowRadius = 128, 128, 1, .8
		p.rowFont, p.rowLine, p.rowY, p.inset = 12, 1.625, 4, 30
		p.captionFont, p.captionWeight, p.captionMuted = 12, 400, true
		p.barRadius, p.triggerRadius, p.triggerOffset, p.triggerFont = 1, .8, -2, 12
		p.triggerY, p.triggerLine = 3.4, 1.625
	case theme.StyleRhea:
		p.panelRadius, p.rowRadius, p.ring, p.shadow, p.inset = 1.8, 1.4, .05, 2, 28
		p.captionY, p.captionWeight, p.captionMuted = 4, 400, true
		p.barHeight, p.barPadding, p.barGap, p.barRadius = 32, 3, 0, 1.8
		p.triggerX, p.triggerY, p.triggerRadius = 6, 2, 1.8
	case theme.StyleSera:
		p.rootMin, p.panelPadding, p.panelRadius, p.rowRadius = 192, 6, 0, 0
		p.rowFont, p.rowLine, p.rowX, p.rowY, p.rowGap, p.inset = 12, 4.0/3, 12, 8, 10, 38
		p.captionFont, p.captionX, p.captionY, p.captionWeight, p.rowWeight = 12, 12, 8, 600, 500
		p.separatorX, p.separatorY, p.uppercaseCaption, p.uppercaseRow = 6, 6, true, true
		p.barHeight, p.barGap, p.barRadius, p.triggerRadius = 40, 0, 0, 0
		p.triggerY, p.captionMuted = 3, true
		if kind == dropdownMenu {
			p.submenuMin = 144
		}
		if kind == menubarMenu {
			p.rowFont, p.rowLine, p.rowWeight, p.uppercaseRow, p.captionX = 14, 20.0/14, 0, false, 14
		}
	}
	if kind == menubarMenu {
		p.separatorX, p.separatorY = 4, 4
	}
	return p
}

type menuLayout struct {
	menuProfile
	font, itemHeight, groupHeight float32
	fontFamily, locale            string
}

func resolveMenuLayout(p MenuContentProps) menuLayout {
	layout := resolveMenuLayoutWith(p, theme.MenuOf().Tokens.Style, theme.ControlFontSize)
	layout.fontFamily, layout.locale = theme.FontsOf().Body, ui.Current().Locale()
	return layout
}

func menuLayoutSource(p MenuContentProps) func() menuLayout {
	c := ui.Current()
	tokens := theme.TokensReader()
	currentFont, currentScale := theme.ControlFontSize(14, 0), theme.TextScale()
	initialFont := ui.Untrack(tokens).FontSize
	fontFamily := theme.FontsOf().Body
	return func() menuLayout {
		t := tokens()
		scale := c.Preferences().TextScale
		if scale <= 0 || !menuDimensionFinite(scale) {
			scale = 1
		}
		layout := resolveMenuLayoutWith(p, t.Style, func(reference, override float32) float32 {
			if override > 0 && menuDimensionFinite(override) {
				return override * scale
			}
			base := currentFont / currentScale
			if initialFont > 0 && t.FontSize > 0 {
				base *= t.FontSize / initialFont
			}
			return reference * base * scale / 14
		})
		layout.fontFamily, layout.locale = fontFamily, c.Locale()
		return layout
	}
}

func resolveMenuLayoutWith(p MenuContentProps, preset theme.Style, fontSize func(reference, override float32) float32) menuLayout {
	profile := menuProfileOf(preset, p.kind)
	if p.selectList {
		profile = menuProfileOf(theme.StyleVega, plainMenu)
		profile.separatorX = 0
	}
	font := fontSize(profile.rowFont, p.FontSize)
	height := p.ItemHeight
	if p.ItemHeightSource != nil {
		height = p.ItemHeightSource()
	}
	if height <= 0 || !menuDimensionFinite(height) {
		height = max(menuIconSize, font*profile.rowLine) + 2*profile.rowY
		if p.ItemContent != nil || p.selectList {
			height = max(32, font*(20.0/14)+12)
		}
	}
	groupHeight := font*profile.captionFont/profile.rowFont*profile.captionLine() + 2*profile.captionY
	if p.selectList {
		groupHeight = selectstyle.Of(preset).CaptionHeight(font)
	}
	return menuLayout{menuProfile: profile, font: font, itemHeight: height, groupHeight: groupHeight}
}

func (p menuProfile) captionLine() float32 {
	if p.captionFont == 14 {
		return 20.0 / 14
	}
	return 4.0 / 3
}

func menuDisplayText(value string, font float32, uppercase bool, locale string) (string, float32) {
	if uppercase {
		return cases.Upper(language.Make(locale)).String(value), font * .05
	}
	return value, 0
}

func (m menuLayout) viewport(maxHeight float32) float32 {
	return max(1, maxHeight-2*(m.panelPadding+1))
}

func (m menuLayout) panelHeight(items []overlay.MenuItem, maxHeight float32) float32 {
	return min(m.contentHeight(items), m.viewport(maxHeight)) + 2*(m.panelPadding+1)
}

func (m menuLayout) contentHeight(items []overlay.MenuItem) float32 {
	var height float32
	group := ""
	for _, item := range items {
		if item.Separator {
			height += 1 + 2*m.separatorY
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

func (p menuProfile) surface(panel ui.Element, menu theme.MenuSnapshot, contextSubmenu, shadow bool) {
	t := menu.Tokens
	border := t.Foreground.Alpha(p.ring)
	if contextSubmenu && p.contextSubBorder {
		border = t.Border
	}
	menu.Surface(panel).Style(s.Radius(t.Radius*p.panelRadius), s.BorderWidth(1), s.BorderColor(border))
	if shadow {
		switch p.shadow {
		case 3:
			panel.Style(s.Shadow(s.BoxShadow{X: 0, Y: 25, Blur: 50, Spread: -12, Color: s.RGBA(0, 0, 0, .25)}))
		case 2:
			panel.Style(s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, .10)}, s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, .10)}))
		default:
			panel.Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, .10)}, s.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, .10)}))
		}
	}
}
