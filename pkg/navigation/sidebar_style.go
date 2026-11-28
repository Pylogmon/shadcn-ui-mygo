package navigation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type sidebarStyle struct {
	heights                                   [3]float32
	font, inset, iconInset                    float32
	groupGap, menuGap, groupY, labelInset     float32
	menuRadius, menuRadiusOffset, subRadius   float32
	actionRadius, ring, subInset, smallIcon   float32
	actionRadiusOffset                        float32
	floatingRadius, insetRadius, contentScale float32
	labelWeight                               int
	uppercase                                 bool
}

func sidebarStyleOf(preset theme.Style) sidebarStyle {
	s := sidebarStyle{
		heights: [3]float32{32, 28, 48}, font: 14, inset: 8, iconInset: 8,
		groupGap: 8, menuGap: 4, groupY: 8, labelInset: 8,
		menuRadius: .8, subRadius: .8, actionRadius: .8, ring: 2, subInset: 8, smallIcon: 16,
		floatingRadius: 1, insetRadius: 1.4, contentScale: 1, labelWeight: 500,
	}
	switch preset.Normalized() {
	case theme.StyleNova:
		s.groupGap, s.menuGap = 0, 0
	case theme.StyleLyra:
		s.font, s.groupGap, s.menuGap = 12, 0, 0
		s.menuRadius, s.subRadius, s.actionRadius, s.floatingRadius, s.insetRadius = 0, 0, 0, 0, 0
		s.labelWeight = 400
	case theme.StyleMira:
		s.font, s.groupGap, s.menuGap, s.groupY = 12, 0, 1, 4
		s.menuRadius, s.menuRadiusOffset = .6, 2
		s.actionRadius, s.actionRadiusOffset = .6, -2
	case theme.StyleMaia:
		s.heights, s.inset, s.iconInset, s.labelInset = [3]float32{36, 32, 56}, 12, 12, 12
		s.menuRadius, s.contentScale = 1, 1.4
	case theme.StyleLuma:
		s.heights, s.inset, s.iconInset, s.labelInset = [3]float32{36, 32, 56}, 12, 12, 12
		s.menuGap, s.subInset, s.menuRadius, s.subRadius, s.actionRadius = 2, 12, 1.4, 1.4, 1.4
		s.floatingRadius, s.insetRadius, s.contentScale = 1.8, 1.8, 1.4
	case theme.StyleRhea:
		s.inset, s.iconInset, s.labelInset, s.subInset = 12, 10, 12, 12
		s.menuGap, s.menuRadius, s.subRadius, s.actionRadius, s.ring = 2, 1.4, 1.4, 1.4, 3
		s.floatingRadius, s.insetRadius, s.contentScale = 1.8, 1.8, 1.4
	case theme.StyleSera:
		s.heights, s.inset, s.iconInset, s.labelInset = [3]float32{36, 32, 56}, 12, 12, 12
		s.menuGap, s.subInset, s.smallIcon = 2, 12, 14
		s.menuRadius, s.subRadius, s.actionRadius, s.floatingRadius, s.insetRadius, s.contentScale = 0, 0, 0, 0, 0, 0
		s.labelWeight, s.uppercase = 600, true
	}
	return s
}

type sidebarRowMode uint8
type sidebarHeadingKey string

const (
	sidebarRowRegular sidebarRowMode = iota
	sidebarRowSubmenu
	sidebarRowIcon
)

func (s sidebarStyle) label(c *ui.Context, label string) ui.Element {
	t := theme.TokensOf(c)
	visual := label
	if s.uppercase {
		visual = cases.Upper(language.Make(c.Locale())).String(label)
	}
	font := theme.ControlFontSize(c, 12, 0)
	heading := ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center)
	if s.uppercase {
		heading.Role(ui.RoleText).Label(label)
	}
	return heading.Children(func() {
		text := ui.Text(c, visual).MinWidth(0).SingleLine().FontSize(font).LineHeight(4.0 / 3).
			FontWeight(s.labelWeight).TextColor(t.SidebarForeground.Alpha(.7))
		if s.uppercase {
			text.AccessHidden(true).LetterSpacing(.05 * font)
		}
	})
}

// Header and content carry the source's local radius so custom child buttons
// and menus see the same geometry, while the footer uses the ambient radius.
func (s sidebarStyle) contentColumn(c *ui.Context) ui.Element {
	t := theme.TokensOf(c)
	t.Radius *= s.contentScale
	return theme.Scope(c, t).Background(ui.Transparent).TextColor(t.SidebarForeground).FillWidth().MinWidth(0)
}
