package overlay

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// NativeDropdownMenu uses MyGo's platform menu adapter. With the default
// ui.SystemMenus policy the OS owns the popup, so it may extend beyond the
// parent window. SetMenuPresentation(ui.PopoverMenus) deliberately opts into
// MyGo's in-window fallback, useful for embedded previews and headless demos.
func NativeDropdownMenu(p MenuProps, trigger func(ui.Element)) ui.Element {
	b := ui.ButtonBase()
	if trigger != nil {
		trigger(b)
	} else {
		button(b, "Open menu", false)
	}
	b.Menu(nativeMenuBuilder(p))
	return b
}

// NativeContextMenu preserves the system's context-key/secondary-click menu,
// including nested submenus, checked/radio states and disabled actions.
func NativeContextMenu(target ui.Element, p MenuProps) {
	target.ContextMenu(nativeMenuBuilder(p))
}

func nativeMenuBuilder(p MenuProps) func(*ui.Menu) {
	return func(m *ui.Menu) {
		// Keep the open-time item snapshot in MyGo's reactive in-window fallback.
		items := ui.Untrack(func() []MenuItem { return menuItemsSource(p) })
		nativeMenuItems(m, items, "", p.OnChoose)
	}
}

func menuItemsSource(p MenuProps) []MenuItem {
	if p.ItemsSource != nil {
		return p.ItemsSource()
	}
	return p.Items
}

// NativeMenubar is a group of native popup triggers. It is distinct from an
// application's top-level operating-system menu bar, owned by mygo.Window.
func NativeMenubar(items []MenubarItem, choose func(string)) ui.Element {
	t := theme.TokensOf()
	return ui.Row().Style(s.Gap(2), s.Padding(3), s.Radius(t.RadiusMD()), s.BorderWidth(1),
		s.BorderColor(t.Border), s.Background(t.Background)).
		FocusGroup(ui.Horizontal).Role(ui.RoleMenuBar).Label("Menu bar").Children(func() {
		for i, item := range items {
			key := any(i)
			if item.Key != "" {
				key = item.Key
			}
			NativeDropdownMenu(MenuProps{Items: item.Items, OnChoose: choose}, func(b ui.Element) {
				button(b.Key(key).Disabled(item.Disabled), item.Label, false).
					Style(s.Height(28), s.BorderWidth(0), s.BorderColor(s.Transparent))
			})
		}
	})
}

func nativeMenuItems(m *ui.Menu, items []MenuItem, path string, choose func(string)) {
	group := ""
	for i, item := range items {
		if item.Separator {
			m.Separator()
			continue
		}
		if item.Group != "" && item.Group != group {
			group = item.Group
			m.Item(group).Disabled(true)
		}
		id := path + item.Key
		if item.Key == "" {
			id = path + strconv.Itoa(i)
		}
		var row *ui.MenuItem
		if len(item.Children) > 0 {
			row = m.Submenu(item.Label, func(sub *ui.Menu) { nativeMenuItems(sub, item.Children, id+"/", choose) })
		} else {
			row = m.Item(item.Label)
		}
		row.ID(id).Disabled(item.Disabled)
		if item.Checked != nil {
			row.Checked(item.Checked.Peek())
		} else if item.Radio {
			row.Radio(item.Selected)
		}
		if item.NativeIcon != nil {
			row.Icon(item.NativeIcon)
		}
		if item.Destructive {
			row.Danger()
		}
		if item.Shortcut != "" {
			row.Trailing(item.Shortcut)
		}
		if len(item.Children) == 0 {
			row.OnClick(func() {
				if item.Checked != nil {
					item.Checked.Set(!item.Checked.Peek())
				}
				if choose != nil {
					choose(item.Key)
				}
			})
		}
	}
}
