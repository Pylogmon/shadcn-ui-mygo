package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

func menuItems(items []NavItem) []overlay.MenuItem {
	out := make([]overlay.MenuItem, len(items))
	for i, it := range items {
		out[i] = overlay.MenuItem{Key: it.Key, Label: it.Label, Icon: it.Icon, Disabled: it.Disabled, Group: it.Group, Children: menuItems(it.Children)}
	}
	return out
}

// InWindowNavigationMenu mounts route menus inside the current window.
func InWindowNavigationMenu(items []NavItem, choose func(string)) ui.Element {
	root := ui.Row().Style(style.Gap(4)).Role(ui.RoleNavigation).Label("Navigation menu")
	selectItem := func(key string) {
		root.SetChanged()
		if choose != nil {
			choose(key)
		}
	}
	return root.Children(func() {
		for i, item := range items {
			if len(item.Children) > 0 {
				overlay.InWindowDropdownMenu(ui.NewSignal(false), overlay.MenuProps{Items: menuItems(item.Children), OnChoose: selectItem}, func(button ui.Element) {
					navButton(button.Disabled(item.Disabled), item.Label+" ⌄")
				}).Key(i)
			} else {
				navButton(ui.ButtonBase().Key(i).Disabled(item.Disabled), item.Label).OnClick(func() { selectItem(item.Key) })
			}
		}
	})
}

func NavigationMenu(items []NavItem, choose func(string)) ui.Element {
	return InWindowNavigationMenu(items, choose)
}
