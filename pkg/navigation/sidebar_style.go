package navigation

import (
	"github.com/egoist/mygo/style"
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
)

func sidebarStyleReader() func() sidebarStyle {
	tokens := theme.TokensReader()
	return func() sidebarStyle { return sidebarStyleOf(tokens().Style) }
}

func sidebarHeadingInset(appearance func() sidebarStyle) style.Attr {
	return style.Dynamic(func() style.Attr {
		inset := appearance().labelInset
		return style.Padding(0, inset, 0, inset)
	})
}

func sidebarLabel(label string) ui.Element {
	return sidebarLabelFrom(func() string { return label })
}

func sidebarLabelFrom(label func() string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	appearance := sidebarStyleReader()
	visual := func() string {
		if appearance().uppercase {
			return cases.Upper(language.Make(c.Locale())).String(label())
		}
		return label()
	}
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(12, 0) })
	heading := ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center)).Role(ui.RoleText).Label(label)
	return heading.Children(func() {
		ui.Text(visual).AccessHidden(true).Style(style.MinWidth(0), style.SingleLine(true), style.FontSize(font), style.LineHeight(4.0/3),
			style.FontWeight(func() style.Weight { return style.Weight(appearance().labelWeight) }),
			style.TextColor(func() style.Color { return tokens().SidebarForeground.Alpha(.7) }),
			style.When(func() bool { return appearance().uppercase }, style.LetterSpacing(.05*font)))
	})
}

// Header and content carry the source's local radius so custom child buttons
// and menus see the same geometry, while the footer uses the ambient radius.
func sidebarContentColumn() ui.Element {
	tokens := theme.TokensReader()
	return theme.ScopeFrom(func() *theme.Tokens {
		t := *tokens()
		t.Radius *= sidebarStyleOf(t.Style).contentScale
		return &t
	}).Style(style.Background(style.Transparent), style.TextColor(func() style.Color { return tokens().SidebarForeground }), style.Width(style.Fill), style.MinWidth(0))
}
