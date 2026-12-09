package popupstyle

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// MenuStyle defines the surface and row geometry shared by styled menus and listboxes.
type MenuStyle struct {
	PanelPadding                  float32
	RowX, RowY, RowGap, RowRadius float32
	panelRadius, ring             float32
	shadow                        int
}

func MenuOf(preset theme.Style) MenuStyle {
	p := MenuStyle{
		PanelPadding: 4, panelRadius: .8, ring: .1, shadow: 1,
		RowX: 8, RowY: 6, RowGap: 8, RowRadius: .6,
	}
	switch preset.Normalized() {
	case theme.StyleNova:
		p.panelRadius, p.RowRadius = 1, .8
		p.RowX, p.RowY, p.RowGap = 6, 4, 6
	case theme.StyleLyra:
		p.PanelPadding, p.panelRadius, p.RowRadius, p.RowY = 0, 0, 0, 8
	case theme.StyleMira:
		p.panelRadius, p.RowRadius, p.RowY = 1, .8, 4
	case theme.StyleMaia, theme.StyleLuma:
		p.panelRadius, p.RowRadius, p.ring, p.shadow = 1.8, 1.4, .05, 3
		p.RowX, p.RowY, p.RowGap = 12, 8, 10
		if preset == theme.StyleLuma {
			p.PanelPadding, p.panelRadius, p.RowRadius, p.shadow = 6, 2.2, 1.8, 2
		}
	case theme.StyleRhea:
		p.panelRadius, p.RowRadius, p.ring, p.shadow = 1.8, 1.4, .05, 2
	case theme.StyleSera:
		p.PanelPadding, p.panelRadius, p.RowRadius = 6, 0, 0
		p.RowX, p.RowY, p.RowGap = 12, 8, 10
	}
	return p
}

func (p MenuStyle) ViewportHeight(maxHeight float32) float32 {
	return max(1, maxHeight-2*(p.PanelPadding+1))
}

func (p MenuStyle) Surface(panel ui.Element, menu theme.MenuSnapshot, shadow bool) {
	t := menu.Tokens
	menu.Surface(panel).Style(style.Radius(t.Radius*p.panelRadius), style.BorderColor(t.Foreground.Alpha(p.ring)))
	if !shadow {
		return
	}
	switch p.shadow {
	case 3:
		panel.Style(style.Shadow(style.BoxShadow{X: 0, Y: 25, Blur: 50, Spread: -12, Color: style.RGBA(0, 0, 0, .25)}))
	case 2:
		panel.Style(style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, .1)}, style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, .1)}))
	default:
		panel.Style(style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, .1)}, style.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: style.RGBA(0, 0, 0, .1)}))
	}
}
