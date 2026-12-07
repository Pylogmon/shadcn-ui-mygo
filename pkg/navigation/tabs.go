package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TabItem struct {
	Key, Label     string
	Icon           *ui.SVG
	Disabled       bool
	DisabledSource func() bool
}
type TabsVariant uint8

const (
	TabsDefault TabsVariant = iota
	TabsLine
)

type TabsProps struct {
	Items    []TabItem
	Vertical bool
	Label    string
	Variant  TabsVariant
	// Manual keeps arrow navigation separate from selection. Enter or Space
	// activates the focused tab, which suits panels that load asynchronously.
	Manual bool
	// NoLoop stops arrow navigation at the ends instead of wrapping.
	NoLoop bool
}
type tabTrigger struct {
	element  ui.Element
	disabled func() bool
}

func (item TabItem) isDisabled() bool {
	return item.Disabled || item.DisabledSource != nil && item.DisabledSource()
}

func bindTabKeys(items *[]tabTrigger, index int, vertical, manual, noLoop bool, choose func(int)) {
	tab := (*items)[index].element
	tab.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		tabs := *items
		back, forth := ui.KeyLeft, ui.KeyRight
		if vertical {
			back, forth = ui.KeyUp, ui.KeyDown
		} else if len(tabs) > 1 && tabs[0].element.LayoutBounds().X > tabs[len(tabs)-1].element.LayoutBounds().X {
			back, forth = forth, back
		}
		at, step := index, 1
		switch ev.Key {
		case back:
			step = -1
		case forth:
		case ui.KeyHome:
			at = -1
		case ui.KeyEnd:
			at, step = len(tabs), -1
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			return true
		case ui.KeyEnter:
			return ev.Repeat
		default:
			return false
		}
		loop := !noLoop && ev.Key != ui.KeyHome && ev.Key != ui.KeyEnd
		for range tabs {
			at += step
			if at < 0 || at >= len(tabs) {
				if !loop {
					break
				}
				at = (at + len(tabs)) % len(tabs)
			}
			if !tabs[at].disabled() {
				tabs[at].element.Focus()
				if !manual {
					choose(at)
				}
				break
			}
		}
		return true
	})
}

func relateTabPanel(tab, panel ui.Element) {
	// LabelledBy turns its label into a focus proxy for a focusable panel.
	// Keep the tab's activation and give the panel its own accessible name.
	tab.Controls(panel)
}

func nextTab(items []TabItem, from, direction int, loop bool) int {
	n := len(items)
	for step := 1; step <= n; step++ {
		at := from + direction*step
		if !loop && (at < 0 || at >= n) {
			return from
		}
		at = (at%n + n) % n
		if !items[at].isDisabled() {
			return at
		}
	}
	return -1
}

// Tabs binds selection and maintains keyboard focus among the mounted triggers.
func Tabs(selected *ui.Signal[int], p TabsProps, panel func(int)) ui.Element {
	if selected == nil {
		panic("navigation: Tabs requires a selection signal")
	}
	normalize := func(at int) int {
		if at < 0 || at >= len(p.Items) || p.Items[at].isDisabled() {
			return nextTab(p.Items, -1, 1, false)
		}
		return at
	}
	current := func() int { return normalize(selected.Get()) }
	type selection struct{ input, active int }
	ui.Watch(func() selection {
		index := selected.Get()
		return selection{index, normalize(index)}
	}, func(next, _ selection) {
		if next.input != next.active {
			selected.Set(next.active)
		}
	})
	appearance := tabsAppearanceOf(p.Vertical, p.Variant)
	root := ui.Column().Style(style.Gap(8))
	if p.Vertical {
		root.Style(style.Direction(style.Horizontal))
	}
	choose := func(index int) {
		if index != selected.Peek() {
			selected.Set(index)
			root.SetChanged()
		}
	}
	root.Children(func() {
		list := appearance.list(p.Label, style.Start)
		tabs := make([]tabTrigger, 0, len(p.Items))
		list.Children(func() {
			for i, item := range p.Items {
				key := any(i)
				if item.Key != "" {
					key = item.Key
				}
				on := func() bool { return current() == i }
				tab := appearance.trigger(item.Label, on, item.isDisabled, item.Icon != nil).Key(key)
				tabs = append(tabs, tabTrigger{tab, item.isDisabled})
				tab.OnClick(func() { tab.Focus(); choose(i) }).Children(func() {
					ui.Show(on, func() { appearance.indicator(root) })
					appearance.caption(item.Label, item.Icon, false)
				})
				bindTabKeys(&tabs, i, p.Vertical, p.Manual, p.NoLoop, choose)
			}
		})
		if panel != nil {
			ui.DynamicOn(current, func(index int) {
				if index < 0 {
					return
				}
				tab := tabs[index].element
				content := tabsPanel(p.Items[index].Label).Children(func() { panel(index) })
				relateTabPanel(tab, content)
				ui.OnCleanup(func() { tab.Controls(ui.Element{}) })
			})
		}
	})
	return root
}
