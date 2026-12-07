package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// SidebarMenuButtonProps configures an independently composable native action.
// Content layout (including fixed icon columns/centered labels) belongs to the
// caller. Nil Color follows the official Sidebar semantic tokens.
type SidebarMenuButtonProps struct {
	Label, Description string
	Active, Disabled   bool
	IsActive           func() bool
	DisabledSource     func() bool
	Size               SidebarItemSize
	FontSize           float32
	Icon               *ui.SVG
	Outline            bool
	// Color is a native extension: colored foreground in every state, a soft
	// fill when Active, and a stronger tint on hover/press. Nil uses SidebarAccent.
	Color *style.Color
	// Muted uses MutedForeground at rest, Foreground on hover/focus/press.
	// Color takes precedence. Useful for a free-license/account footer.
	Muted bool
	// Surface overrides the carrying background; nil uses the surface scope,
	// falling back to Sidebar for a standalone menu button.
	Surface *style.Color
}

// SidebarMenuButton owns focus, keyboard activation, disabled/current-page
// semantics and standard motion. Content builds inert children inheriting the
// state foreground; nil renders Icon and Label in a normal start-aligned row.
// Use the returned Element's OnClick/Clicked for application navigation.
func SidebarMenuButton(p SidebarMenuButtonProps, content func()) ui.Element {
	return StyleSidebarMenuButton(ui.ButtonBase(), p, content)
}

// StyleSidebarMenuButton styles an existing native trigger (e.g. Collapsible)
// without replacing its input or accessibility behavior.
func StyleSidebarMenuButton(button ui.Element, p SidebarMenuButtonProps, content func()) ui.Element {
	return styleSidebarMenuButton(button, p, sidebarRowRegular, content)
}

// StyleSidebarMenuAction styles an existing native button or menu trigger for
// use as an independent sidebar row action.
func StyleSidebarMenuAction(button ui.Element, label string, icon *ui.SVG) ui.Element {
	appearance := sidebarStyleReader()
	return sidebarActionFace(button.Label(label)).Children(func() {
		if icon != nil {
			size := func() float32 { return appearance().smallIcon }
			ui.Icon(icon).Style(style.Width(size), style.Height(size)).IgnoreInput(true).AccessHidden(true)
		}
	})
}

func sidebarActionFace(button ui.Element) ui.Element {
	tokens := theme.TokensReader()
	s := sidebarStyleReader()
	motion.ApplyTransition(button.Style(style.Width(20), style.Height(20), style.Padding(0), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer),
		style.Radius(func() float32 { return max(0, tokens().Radius*s().actionRadius+s().actionRadiusOffset) }),
		style.TextColor(func() style.Color { return tokens().SidebarForeground })).FocusRing(false))
	button.Style(style.Dynamic(func() style.Attr {
		t := tokens()
		interactive := style.Of(style.Background(t.SidebarAccent), style.TextColor(t.SidebarAccentForeground))
		return style.Of(style.Hover(interactive), style.Pressed(interactive),
			style.FocusVisible(style.Shadow(style.BoxShadow{Spread: s().ring, Color: t.SidebarRing})))
	}))

	return button
}

func styleSidebarMenuButton(button ui.Element, p SidebarMenuButtonProps, mode sidebarRowMode, content func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	appearance := sidebarStyleReader()
	fontScale := theme.ControlFontSize(1, 0)
	override := theme.ControlFontSize(0, p.FontSize)
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	active := func() bool { return p.Active || p.IsActive != nil && p.IsActive() }
	motion.ApplyTransition(button.Style(style.Gap(8), style.Align(style.Center), style.Justify(style.Start), style.Cursor(style.CursorPointer)).
		Label(p.Label).Description(p.Description).Disabled(disabled).DimDisabled(false).FocusRing(false))
	button.Style(style.Dynamic(func() style.Attr {
		t, look := tokens(), appearance()
		height, reference := look.heights[SidebarItemDefault], look.font
		if p.Size == SidebarItemSmall {
			height, reference = look.heights[SidebarItemSmall], 12
		} else if p.Size == SidebarItemLarge {
			height = look.heights[SidebarItemLarge]
		}
		x, start := look.inset, look.inset
		radius := t.Radius*look.menuRadius + look.menuRadiusOffset
		if p.Icon != nil {
			start = look.iconInset
		}
		if mode == sidebarRowSubmenu {
			height, x, start = 28, look.subInset, look.subInset
			radius = t.Radius * look.subRadius
		}
		line := float32(20.0 / 14)
		if reference == 12 {
			line = 4.0 / 3
		}
		font := reference * fontScale
		if override > 0 {
			font = override
		}
		return style.Of(style.Height(max(height, font*line+8)), style.Padding(4, x), style.PaddingStart(start),
			style.Radius(radius), style.FontSize(font), style.LineHeight(line))
	}))
	ui.Watch(active, func(on, _ bool) {
		if on {
			button.Current(ui.CurrentPage)
		} else {
			button.Current(ui.CurrentNone)
		}
	})

	initial := tokens()
	surface := theme.SurfaceOr(initial.Sidebar)
	ownSurface := surface == theme.Composite(initial.Sidebar, style.RGB(255, 255, 255))
	carrier := func(t *theme.Tokens) style.Color {
		color := surface
		if ownSurface {
			color = theme.Composite(t.Sidebar, style.RGB(255, 255, 255))
		}
		if p.Surface != nil {
			color = theme.Composite(*p.Surface, color)
		}
		return color
	}
	button.Style(style.Dynamic(func() style.Attr {
		t, look := tokens(), appearance()
		selected := active()
		bg, fg := style.Transparent, t.SidebarForeground
		selectedBG, selectedFG := t.SidebarAccent, t.SidebarAccentForeground
		hoverBG, hoverFG := selectedBG, selectedFG
		var attrs []style.Attr
		var hoverEdge style.Attr
		if p.Outline {
			bg = t.Background
			attrs = append(attrs, style.Shadow(style.BoxShadow{Spread: 1, Color: t.SidebarBorder}))
			hoverEdge = style.Shadow(style.BoxShadow{Spread: 1, Color: t.SidebarAccent})
		}
		if p.Muted {
			fg, selectedFG, hoverFG = t.MutedForeground, t.Foreground, t.Foreground
			attrs = append(attrs, style.Focused(style.TextColor(t.Foreground)))
		}
		if p.Color != nil {
			tint := float32(.1)
			if t.Dark {
				tint = .2
			}
			bg, selectedBG, hoverBG = style.Transparent, p.Color.Alpha(tint), p.Color.Alpha(tint)
			strong := p.Color.Alpha(tint + .1)
			if selected {
				hoverBG = strong
			}
			surface := carrier(t)
			idle := surface
			if selected {
				idle = theme.Composite(selectedBG, surface)
			}
			hovered := theme.Composite(hoverBG, surface)
			highContrast := c.Preferences().HighContrast
			minimum := 4.5
			if highContrast {
				minimum = 7
			}
			fg = theme.ReadableForegroundOn(*p.Color, highContrast, idle, hovered)
			selectedFG, hoverFG = fg, fg
			if theme.Contrast(theme.Composite(fg, hovered), hovered) < minimum {
				hoverFG = theme.ReadableForegroundOn(*p.Color, highContrast, hovered)
				attrs = append(attrs, ui.Animate(nil))
			}
		}
		if selected {
			bg, fg = selectedBG, selectedFG
			attrs = append(attrs, style.FontWeight(500))
		}
		hover := style.Of(style.Background(hoverBG), style.TextColor(hoverFG))
		if p.Outline {
			hover = style.Of(hover, hoverEdge)
		}
		return style.Of(append(attrs, style.Background(bg), style.TextColor(fg), style.Hover(hover), style.Pressed(hover),
			style.FocusVisible(style.Shadow(style.BoxShadow{Spread: look.ring, Color: t.SidebarRing})),
			style.Disabled(style.Opacity(.5), style.Cursor(style.CursorNotAllowed)))...)
	}))

	button.Children(func() {
		fill := style.Transparent
		if active() {
			fill = initial.SidebarAccent
			if p.Color != nil {
				tint := float32(.1)
				if initial.Dark {
					tint = .2
				}
				fill = p.Color.Alpha(tint)
			}
		} else if p.Outline && p.Color == nil {
			fill = initial.Background
		}
		theme.WithSurface(theme.Composite(fill, carrier(initial)), func() {
			if content != nil {
				content()
				return
			}
			if p.Icon != nil {
				glyph := func() float32 {
					if mode == sidebarRowSubmenu {
						return appearance().smallIcon
					}
					return 16
				}
				ui.Icon(p.Icon).Style(style.Width(glyph), style.Height(glyph), style.NoShrink(true)).AccessHidden(true)
			}
			ui.Text(p.Label).Style(style.MinWidth(0), style.SingleLine(true))
		})
	})
	return button
}
