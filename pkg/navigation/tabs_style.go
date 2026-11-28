package navigation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type tabsStyle struct {
	listHeight, listPad, listRadius       float32
	verticalListPad, verticalListRadius   float32
	x, y, verticalX, verticalY, iconStart float32
	radius, verticalRadius, gap, icon     float32
	font, line, panelFont, panelLine      float32
	weight                                int
	uppercase, shadow, transparentBorder  bool
}

func tabsStyleOf(style theme.Style) tabsStyle {
	s := tabsStyle{
		listHeight: 36, listPad: 3, listRadius: 1, verticalListPad: 3, verticalListRadius: 1,
		x: 8, y: 4, verticalX: 8, verticalY: 4, iconStart: 6,
		radius: .8, verticalRadius: .8, gap: 6, icon: 16,
		font: 14, line: 20.0 / 14, panelFont: 14, panelLine: 20.0 / 14, weight: 500,
	}
	switch style.Normalized() {
	case theme.StyleVega, theme.StyleNova:
		s.shadow = true
		if style == theme.StyleNova {
			s.listHeight, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 32, 6, 2, 6, 2, 4
		}
	case theme.StyleLyra, theme.StyleMira:
		s.listHeight, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 32, 6, 2, 6, 5, 4
		s.font, s.line, s.panelFont, s.panelLine = 12, 4.0/3, 12, 1.625
		if style == theme.StyleLyra {
			s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 0, 0, 0, 0
		} else {
			s.icon = 14
		}
	case theme.StyleMaia:
		s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 2.6, 1.8, 1.4, 1.4
		s.verticalX, s.verticalY = 10, 6
	case theme.StyleLuma:
		s.listPad, s.verticalListPad, s.listRadius, s.verticalListRadius = 4, 4, -1, 1.8
		s.radius, s.verticalRadius, s.x, s.verticalX, s.verticalY, s.iconStart, s.gap = -1, 1.8, 12, 12, 6, 8, 8
		s.transparentBorder = true
	case theme.StyleRhea:
		s.listHeight, s.verticalListPad, s.listRadius, s.verticalListRadius = 32, 4, 1.8, 1.8
		s.radius, s.verticalRadius, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 1.8, 1.8, 6, 2, 12, 2, 0
		s.transparentBorder = true
	case theme.StyleSera:
		s.listHeight, s.listPad, s.verticalListPad = 40, 4, 4
		s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 0, 0, 0, 0
		s.x, s.y, s.verticalX, s.verticalY, s.iconStart, s.icon, s.gap = 16, 6, 16, 8, 10, 14, 8
		s.font, s.line, s.weight, s.uppercase = 12, 4.0/3, 600, true
	}
	return s
}

type tabsAppearance struct {
	tabsStyle
	tokens   *theme.Tokens
	vertical bool
	variant  TabsVariant
}

func tabsAppearanceOf(c *ui.Context, vertical bool, variant TabsVariant) tabsAppearance {
	t := theme.TokensOf(c)
	return tabsAppearance{tabsStyle: tabsStyleOf(t.Style), tokens: t, vertical: vertical, variant: variant}
}

func (a tabsAppearance) corner(scale float32) float32 {
	if scale < 0 {
		return 999
	}
	return a.tokens.Radius * scale
}

func (a tabsAppearance) list(c *ui.Context, label string, align ui.Align) ui.Element {
	pad, radius, orientation := a.listPad, a.listRadius, ui.Horizontal
	if a.vertical {
		pad, radius, orientation = a.verticalListPad, a.verticalListRadius, ui.Vertical
	}
	list := ui.Row(c).Shrink(0).Padding(pad).Gap(0).Radius(a.corner(radius)).Background(a.tokens.Muted).TextColor(a.tokens.MutedForeground).
		Role(ui.RoleTabList).Label(label).Orientation(orientation).FocusGroup(orientation).AlignSelf(align).AlignItems(ui.Center)
	if a.vertical {
		list.Column().AlignItems(ui.Stretch)
	} else {
		font := theme.ControlFontSize(c, a.font, 0)
		list.Height(a.listHeight + max(0, (font-a.font)*a.line))
	}
	if a.variant == TabsLine {
		list.Background(ui.Transparent).Gap(4).Radius(0)
	}
	return list
}

func (a tabsAppearance) trigger(c *ui.Context, label string, selected, disabled, leadingIcon bool) ui.Element {
	t := a.tokens
	font := theme.ControlFontSize(c, a.font, 0)
	x, y, radius := a.x, a.y, a.radius
	if a.vertical {
		x, y, radius = a.verticalX, a.verticalY, a.verticalRadius
	}
	fg := t.Foreground.Alpha(.6)
	if t.Dark {
		fg = t.MutedForeground
	}
	tab := motion.ApplyTransition(c, ui.ButtonBase(c).Role(ui.RoleTab).Label(label).Checked(selected).
		Cursor(ui.CursorPointer).Padding(y, x).Gap(a.gap).Radius(a.corner(radius)).Border(1, ui.Transparent).FocusRing(false).
		FontSize(font).LineHeight(a.line).FontWeight(a.weight).TextColor(fg))
	inheritedDisabled := tab.IsDisabled()
	tab.Disabled(disabled)
	if a.vertical {
		tab.Justify(ui.Start)
	} else {
		tab.Height(a.listHeight - 2*a.listPad - 1 + max(0, (font-a.font)*a.line))
	}
	if leadingIcon && a.iconStart > 0 {
		tab.PaddingStart(a.iconStart)
	}
	if a.uppercase {
		tab.LetterSpacing(font * .05)
	}
	if disabled || inheritedDisabled {
		tab.Cursor(ui.CursorNotAllowed)
		if disabled {
			tab.DimDisabled(false)
			if !inheritedDisabled {
				tab.Opacity(.5)
			}
		}
	} else {
		if tab.Hovered() || tab.Pressed() {
			tab.TextColor(t.Foreground)
		}
		if tab.FocusVisible() {
			if !a.transparentBorder {
				tab.Border(1, t.Ring)
			}
			tab.Shadow(0, 0, 0, 3, t.Ring.Alpha(.5))
		}
	}
	return tab
}

func (a tabsAppearance) indicator(c *ui.Context, tab ui.Element, match any) {
	t := a.tokens
	indicator := ui.Box(c).Absolute().ZIndex(-1).IgnoreInput(true).AccessHidden(true)
	if !motion.Reduced(c) {
		tr := motion.Transition(c)
		tr.Match = match
		indicator.Transition(tr)
	}
	tab.TextColor(t.Foreground)
	if a.variant == TabsLine {
		if a.vertical {
			indicator.End(-4).Top(0).Bottom(0).Width(2)
		} else {
			indicator.Left(0).Right(0).Bottom(-5).Height(2)
		}
		indicator.Background(t.Foreground)
		return
	}
	radius := a.radius
	if a.vertical {
		radius = a.verticalRadius
	}
	indicator.Top(0).Bottom(0).Left(0).Right(0).Radius(a.corner(radius)).Background(t.Background)
	if a.shadow {
		indicator.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .06))
	}
	if t.Dark {
		indicator.Background(t.Input.Alpha(.3))
		if !a.transparentBorder {
			indicator.Border(1, t.Input)
		}
	}
}

func (a tabsAppearance) caption(c *ui.Context, label string, icon *ui.SVG, hide bool) {
	if icon != nil {
		ui.Icon(c, icon).Size(a.icon, a.icon).FontSize(a.icon).Shrink(0).AccessHidden(true)
	}
	if !hide {
		if a.uppercase {
			label = cases.Upper(language.Make(c.Locale())).String(label)
		}
		ui.Text(c, label).SingleLine()
	}
}

func tabsPanel(c *ui.Context, label string) ui.Element {
	s := tabsStyleOf(theme.TokensOf(c).Style)
	return ui.Column(c).Grow(1).MinWidth(0).Role(ui.RoleTabPanel).Label(label).Focusable().
		FontSize(theme.ControlFontSize(c, s.panelFont, 0)).LineHeight(s.panelLine)
}
