package navigation

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SidebarProps struct {
	Items     []NavItem
	Label     string
	Width     float32
	Collapsed *bool
}

// Sidebar renders grouped route buttons and an optional collapse toggle.
// selected is the current route key and changes when an item is activated.
// It returns the container so callers can choose height and placement.
func Sidebar(c *ui.Context, selected *string, p SidebarProps, footer func()) ui.Element {
	t := theme.TokensOf(c)
	style := sidebarStyleOf(t.Style)
	width := p.Width
	if width <= 0 {
		width = 256
	}
	collapsed := p.Collapsed != nil && *p.Collapsed
	if collapsed {
		width = 56
	}
	root := ui.Column(c).Width(width).Gap(8).Padding(8).Background(t.Sidebar).TextColor(t.SidebarForeground).Border(1, t.SidebarBorder).Role(ui.RoleNavigation).Label(p.Label)
	root.Children(func() {
		theme.WithSurface(c, t.Sidebar, func() {
			if p.Collapsed != nil {
				label := "Collapse sidebar"
				if collapsed {
					label = "Expand sidebar"
				}
				icon := outlined.LeftPanelClose()
				if c.Direction() == ui.RightToLeft {
					icon = outlined.RightPanelClose()
				}
				b := control.Button(c.Key("collapse"), "", control.ButtonProps{Label: label, Icon: icon, Variant: control.Ghost, Size: control.IconSmall})
				if b.Clicked() {
					*p.Collapsed = !*p.Collapsed
				}
			}
			ui.Scroll(c).Grow(1).Gap(style.menuGap).Scrollbars(false).Children(func() { sidebarItems(c, selected, p.Items, collapsed, 0) })
			if footer != nil {
				ui.Column(c).Padding(8, 0, 0, 0).Children(footer)
			}
		})
	})
	return root
}

func sidebarItems(c *ui.Context, selected *string, items []NavItem, collapsed bool, depth int) {
	style := sidebarStyleOf(theme.TokensOf(c).Style)
	mode := sidebarRowRegular
	if collapsed {
		mode = sidebarRowIcon
	} else if depth > 0 {
		mode = sidebarRowSubmenu
	}
	group := ""
	for i, it := range items {
		if it.Group != "" && it.Group != group && !collapsed {
			group = it.Group
			ui.Row(c.Key(sidebarHeadingKey(it.Key))).Height(32).PaddingX(style.labelInset).AlignItems(ui.Center).Children(func() {
				style.label(c, group)
			})
		}
		button := ui.ButtonBase(c.Key(it.Key + strconv.Itoa(i)))
		if depth > 0 && !collapsed {
			button.MarginStart(float32(depth) * 12)
		}
		var content func(*ui.Context)
		if collapsed {
			content = func(c *ui.Context) {
				if it.Icon != nil {
					ui.Icon(c, it.Icon).Size(16, 16).AccessHidden(true)
				} else {
					ui.Text(c, initial(it.Label)).AccessHidden(true)
				}
			}
		}
		styleSidebarMenuButton(c, button, SidebarMenuButtonProps{
			Label: it.Label, Description: it.Description, Icon: it.Icon, Active: it.Key == *selected, Disabled: it.Disabled,
		}, mode, content)
		if button.Clicked() {
			*selected = it.Key
		}
		if !collapsed && len(it.Children) > 0 {
			sidebarItems(c, selected, it.Children, false, depth+1)
		}
	}
}

func initial(label string) string {
	for _, r := range label {
		return string(r)
	}
	return ""
}
