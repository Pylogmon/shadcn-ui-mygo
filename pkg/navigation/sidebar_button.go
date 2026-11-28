package navigation

import (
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
	Size               SidebarItemSize
	FontSize           float32
	Icon               *ui.SVG
	Outline            bool
	// Color is a native extension: colored foreground in every state, a soft
	// fill when Active, and a stronger tint on hover/press. Nil uses SidebarAccent.
	Color *ui.Color
	// Muted uses MutedForeground at rest, Foreground on hover/focus/press.
	// Color takes precedence. Useful for a free-license/account footer.
	Muted bool
	// Surface overrides the carrying background; nil uses the surface scope,
	// falling back to Sidebar for a standalone menu button.
	Surface *ui.Color
}

// SidebarMenuButton owns focus, keyboard activation, disabled/current-page
// semantics and standard motion. Content builds inert children inheriting the
// state foreground; nil renders Icon and Label in a normal start-aligned row.
// Use the returned Element's OnClick/Clicked for application navigation.
func SidebarMenuButton(c *ui.Context, p SidebarMenuButtonProps, content func(*ui.Context)) ui.Element {
	return StyleSidebarMenuButton(c, ui.ButtonBase(c), p, content)
}

// StyleSidebarMenuButton styles an existing native trigger (e.g. Collapsible)
// without replacing its input or accessibility behavior.
func StyleSidebarMenuButton(c *ui.Context, button ui.Element, p SidebarMenuButtonProps, content func(*ui.Context)) ui.Element {
	return styleSidebarMenuButton(c, button, p, sidebarRowRegular, content)
}

// StyleSidebarMenuAction styles an existing native button or menu trigger for
// use as an independent sidebar row action.
func StyleSidebarMenuAction(c *ui.Context, button ui.Element, label string, icon *ui.SVG) ui.Element {
	t := theme.TokensOf(c)
	s := sidebarStyleOf(t.Style)
	return sidebarActionFace(c, button.Label(label), t, s).Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(s.smallIcon, s.smallIcon).IgnoreInput(true).AccessHidden(true)
		}
	})
}

func sidebarActionFace(c *ui.Context, button ui.Element, t *theme.Tokens, s sidebarStyle) ui.Element {
	motion.ApplyTransition(c, button.Size(20, 20).Padding(0).Shrink(0).Center().Cursor(ui.CursorPointer).
		Radius(max(0, t.Radius*s.actionRadius+s.actionRadiusOffset)).TextColor(t.SidebarForeground).FocusRing(false))
	if button.IsDisabled() {
		return button
	}
	if button.Hovered() || button.Pressed() {
		button.Background(t.SidebarAccent).TextColor(t.SidebarAccentForeground)
	}
	if button.FocusVisible() {
		button.Shadow(0, 0, 0, s.ring, t.SidebarRing)
	}
	return button
}

func styleSidebarMenuButton(c *ui.Context, button ui.Element, p SidebarMenuButtonProps, mode sidebarRowMode, content func(*ui.Context)) ui.Element {
	t := theme.TokensOf(c)
	s := sidebarStyleOf(t.Style)
	height, reference := s.heights[SidebarItemDefault], s.font
	if p.Size == SidebarItemSmall {
		height, reference = s.heights[SidebarItemSmall], 12
	} else if p.Size == SidebarItemLarge {
		height = s.heights[SidebarItemLarge]
	}
	x, start, glyph := s.inset, s.inset, float32(16)
	radius := t.Radius*s.menuRadius + s.menuRadiusOffset
	if p.Icon != nil {
		start = s.iconInset
	}
	if mode == sidebarRowSubmenu {
		height, x, start, glyph = 28, s.subInset, s.subInset, s.smallIcon
		radius = t.Radius * s.subRadius
	}
	line := float32(20.0 / 14)
	if reference == 12 {
		line = 4.0 / 3
	}
	font := theme.ControlFontSize(c, reference, p.FontSize)
	motion.ApplyTransition(c, button.Height(max(height, font*line+8)).Padding(4, x).PaddingStart(start).Gap(8).
		AlignItems(ui.Center).Justify(ui.Start).Radius(radius).FontSize(font).LineHeight(line).
		Label(p.Label).Description(p.Description).Disabled(p.Disabled).DimDisabled(false).
		FocusRing(false).Cursor(ui.CursorPointer))
	if mode == sidebarRowIcon {
		button.Size(32, 32).Basis(32).Grow(0).Shrink(0).Padding(0).Center()
	}
	if p.Active {
		button.Current(ui.CurrentPage).FontWeight(500)
	}
	disabled := button.IsDisabled()
	interacting := !disabled && (button.Hovered() || button.Pressed())
	bg, fg := ui.Transparent, t.SidebarForeground
	if p.Outline {
		bg = t.Background
		border := t.SidebarBorder
		if interacting {
			border = t.SidebarAccent
		}
		button.Shadow(0, 0, 0, 1, border)
	}
	if p.Active || interacting {
		bg, fg = t.SidebarAccent, t.SidebarAccentForeground
	}
	if p.Muted {
		fg = t.MutedForeground
		if interacting || !disabled && button.Focused() || p.Active {
			fg = t.Foreground
		}
	}
	// The sidebar fallback applies only outside a known enclosing surface.
	surface := theme.SurfaceOr(c, t.Sidebar)
	if p.Surface != nil {
		surface = theme.Composite(*p.Surface, surface)
	}
	if p.Color != nil {
		bg = ui.Transparent
		tint := float32(.1)
		if t.Dark {
			tint = .2
		}
		if p.Active {
			bg = p.Color.Alpha(tint)
			if interacting {
				bg = p.Color.Alpha(tint + .1)
			}
		} else if interacting {
			bg = p.Color.Alpha(tint)
		}
		quiet, active := ui.Transparent, p.Color.Alpha(tint)
		if p.Active {
			quiet, active = active, p.Color.Alpha(tint+.1)
		}
		backgrounds := []ui.Color{theme.Composite(bg, surface), surface, theme.Composite(quiet, surface), theme.Composite(active, surface)}
		fg = theme.ReadableForeground(c, *p.Color, backgrounds...)
		for _, background := range backgrounds {
			if theme.Contrast(theme.Composite(fg, background), background) < 4.5 {
				button.Transition(ui.ElementTransition{Duration: -1, Colors: true})
			}
		}
	}
	button.Background(bg).TextColor(fg)
	if disabled {
		button.Opacity(.5).Cursor(ui.CursorNotAllowed)
	} else if button.FocusVisible() {
		button.Shadow(0, 0, 0, s.ring, t.SidebarRing)
	}
	button.Children(func() {
		theme.WithSurface(c, theme.Composite(bg, surface), func() {
			if content != nil {
				content(c)
				return
			}
			if p.Icon != nil {
				ui.Icon(c, p.Icon).Size(glyph, glyph).Shrink(0).AccessHidden(true)
			}
			ui.Text(c, p.Label).MinWidth(0).SingleLine()
		})
	})
	return button
}
