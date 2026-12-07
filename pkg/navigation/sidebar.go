package navigation

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SidebarProps struct {
	Items     []NavItem
	Label     string
	Width     float32
	Collapsed *ui.Signal[bool]
}

// Sidebar renders grouped route buttons and an optional collapse toggle.
// selected is the current route key and changes when an item is activated.
// It returns the container so callers can choose height and placement.
func Sidebar(selected *ui.Signal[string], p SidebarProps, footer func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	style := sidebarStyleReader()
	width := p.Width
	if width <= 0 {
		width = 256
	}
	collapsed := func() bool { return p.Collapsed != nil && p.Collapsed.Get() }
	paneWidth := func() float32 {
		if collapsed() {
			return 56
		}
		return width
	}
	root := ui.Column().Style(s.Width(paneWidth), s.Gap(8), s.Padding(8), s.Background(func() s.Color { return tokens().Sidebar }), s.TextColor(func() s.Color { return tokens().SidebarForeground }), s.BorderWidth(1),
		s.BorderColor(func() s.Color { return tokens().SidebarBorder })).Role(ui.RoleNavigation).Label(p.Label)
	root.Children(func() {
		theme.WithSurface(tokens().Sidebar, func() {
			if p.Collapsed != nil {
				button := control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall}).Key("collapse").
					Expanded(func() bool { return !collapsed() }).
					Label(func() string {
						if collapsed() {
							return "Expand sidebar"
						}
						return "Collapse sidebar"
					}).
					OnClick(func() { p.Collapsed.Update(func(on bool) bool { return !on }) })
				button.Children(func() {
					ui.DynamicOn(c.Direction, func(direction ui.Direction) {
						icon := outlined.LeftPanelClose()
						if direction == ui.RightToLeft {
							icon = outlined.RightPanelClose()
						}
						ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
					})
				})
			}
			ui.ScrollView().Style(s.Grow(1), s.Gap(func() float32 { return style().menuGap })).Scrollbars(false).Children(func() {
				sidebarItems(selected, p.Items, collapsed, 0)
			})
			if footer != nil {
				ui.Column().Style(s.Padding(8, 0, 0, 0)).Children(footer)
			}
		})
	})
	return root
}

func sidebarItems(selected *ui.Signal[string], items []NavItem, collapsed func() bool, depth int) {
	appearance := sidebarStyleReader()
	mode := sidebarRowRegular
	if depth > 0 {
		mode = sidebarRowSubmenu
	}
	group := ""
	for i, it := range items {
		if it.Group != "" && it.Group != group {
			group = it.Group
			label := group
			ui.Row().Key(sidebarHeadingKey(it.Key)).Style(s.Height(32), sidebarHeadingInset(appearance), s.Align(s.Center)).
				Hidden(collapsed).Children(func() { sidebarLabel(label) })
		}
		button := ui.ButtonBase().Key(it.Key + strconv.Itoa(i))
		if depth > 0 {
			button.Style(s.MarginStart(float32(depth) * 12))
		}
		styleSidebarMenuButton(button, SidebarMenuButtonProps{
			Label: it.Label, Description: it.Description, Icon: it.Icon, IsActive: func() bool { return it.Key == selected.Get() }, Disabled: it.Disabled,
		}, mode, func() {
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
			} else {
				ui.Text(initial(it.Label)).Hidden(func() bool { return !collapsed() }).AccessHidden(true)
			}
			ui.Text(it.Label).Style(s.MinWidth(0), s.SingleLine(true)).Hidden(collapsed)
		})
		button.Style(s.When(collapsed, s.Width(32), s.Height(32), s.Padding(0), s.Justify(s.Center))).
			OnClick(func() { selected.Set(it.Key) })
		if len(it.Children) > 0 {
			ui.Column().Hidden(collapsed).Style(s.Width(s.Fill), s.Gap(func() float32 { return appearance().menuGap })).Children(func() {
				sidebarItems(selected, it.Children, collapsed, depth+1)
			})
		}
	}
}

func initial(label string) string {
	for _, r := range label {
		return string(r)
	}
	return ""
}
