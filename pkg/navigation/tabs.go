package navigation

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type TabItem struct {
	Key, Label string
	Icon       *ui.SVG
	Disabled   bool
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
type tabsIndicatorKey struct{ selected *int }

// tabsNavigation leaves focus movement with MyGo, which applies it before
// the next input event arrives. Only selection is deferred to the build.
type tabsNavigation struct {
	enabled, choices    []uint64
	from                uint64
	selectOnMove, moved bool
}

func (s *tabsNavigation) bind(c *ui.Context, tab ui.Element, vertical, manual, noLoop bool) {
	if tab.IsDisabled() {
		return
	}
	id := tab.ID()
	back, forth := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	if vertical {
		back, forth = ui.KeyUp, ui.KeyDown
	}
	tab.HandleInput(func(ev ui.InputEvent) bool {
		return s.key(ev, id, back, forth, manual, noLoop)
	})
}

func (s *tabsNavigation) key(ev ui.InputEvent, id uint64, back, forth ui.Key, manual, noLoop bool) bool {
	if ev.Kind != ui.InputKeyDown {
		return false
	}
	s.confirmFocus(id)
	if ev.Mods != 0 {
		return false
	}
	if s.moved && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
		// Use the native tab that owns focus after the navigation keys.
		// A normal, unbatched activation still goes through ButtonBase.
		if !ev.Repeat {
			s.choices = append(s.choices, id)
		}
		return true
	}
	at := slices.Index(s.enabled, id)
	if at < 0 {
		return false
	}
	switch ev.Key {
	case back:
		if noLoop && at == 0 {
			return true
		}
	case forth:
		if noLoop && at == len(s.enabled)-1 {
			return true
		}
	case ui.KeyHome, ui.KeyEnd:
	default:
		return false
	}
	s.from, s.selectOnMove = id, !manual
	return false // FocusGroup moves focus, updates visibility and reveals the tab.
}

func (s *tabsNavigation) confirmFocus(id uint64) {
	if s.from != 0 && s.from != id && slices.Contains(s.enabled, id) {
		s.moved = true
		if s.selectOnMove {
			s.choices = append(s.choices, id)
		}
	}
	s.from = 0
}

func (s *tabsNavigation) finish(tabs []ui.Element, selectTab func(int)) {
	if s.from != 0 {
		focused := uint64(0)
		for _, tab := range tabs {
			if tab.Focused() {
				focused = tab.ID()
				break
			}
		}
		s.confirmFocus(focused)
	}
	s.enabled = s.enabled[:0]
	for _, tab := range tabs {
		if !tab.IsDisabled() {
			s.enabled = append(s.enabled, tab.ID())
		}
	}
	for _, id := range s.choices {
		for i, tab := range tabs {
			if tab.ID() == id && !tab.IsDisabled() {
				selectTab(i)
				break
			}
		}
	}
	s.choices = s.choices[:0]
	s.moved = false
}

func relateTabPanel(c *ui.Context, tab, panel ui.Element) {
	tab.Controls(panel)
	clicked := tab.Clicked()
	if clicked && !tab.Focused() {
		// LabelledBy forwards a pending click to its labelled control. A
		// later key already moved focus, so complete the relation next build.
		c.Invalidate()
		return
	}
	panel.LabelledBy(tab)
	if clicked {
		tab.Focus()
	}
}

func nextTab(items []TabItem, from, direction int, loop bool) int {
	n := len(items)
	for step := 1; step <= n; step++ {
		at := from + direction*step
		if !loop && (at < 0 || at >= n) {
			return from
		}
		at = (at%n + n) % n
		if !items[at].Disabled {
			return at
		}
	}
	return -1
}

// Tabs uses native buttons and a roving focus group. Only the orientation's
// arrows move between tabs; disabled tabs are skipped. The selected trigger
// controls and labels a focusable native region representing its tab panel.
func Tabs(c *ui.Context, selected *int, p TabsProps, panel func(int)) ui.Element {
	if len(p.Items) == 0 {
		*selected = -1
	} else if *selected < 0 || *selected >= len(p.Items) || p.Items[*selected].Disabled {
		*selected = nextTab(p.Items, -1, 1, false)
	}
	appearance := tabsAppearanceOf(c, p.Vertical, p.Variant)
	root := ui.Column(c).Gap(8)
	keyboard := ui.Local(root, "shadcn.tabs.keys", func() tabsNavigation { return tabsNavigation{} })
	if p.Vertical {
		root.Row()
	}
	root.Children(func() {
		list := appearance.list(c, p.Label, ui.Start)
		tabs := make([]ui.Element, len(p.Items))
		list.Children(func() {
			for i, item := range p.Items {
				key := any(i)
				if item.Key != "" {
					key = item.Key
				}
				tab := appearance.trigger(c.Key(key), item.Label, i == *selected, item.Disabled, item.Icon != nil)
				tabs[i] = tab
				keyboard.bind(c, tab, p.Vertical, p.Manual, p.NoLoop)
				tab.Children(func() {
					if i == *selected {
						appearance.indicator(c, tab, tabsIndicatorKey{selected})
					}
					appearance.caption(c, item.Label, item.Icon, false)
				})
			}
		})
		before := *selected
		keyboard.finish(tabs, func(i int) { *selected = i })
		for i, tab := range tabs {
			if tab.Clicked() && !tab.IsDisabled() {
				*selected = i
			}
		}
		if *selected != before {
			c.Invalidate()
		}
		// Selection may change after an earlier tab was built, so publish the
		// current state on every trigger before accessibility commits the frame.
		for i, tab := range tabs {
			tab.Checked(i == *selected)
		}
		if panel != nil && *selected >= 0 && *selected < len(p.Items) {
			active := *selected
			region := tabsPanelStyle(c, ui.Column(c.Key("panel")).Grow(1).MinWidth(0).Role(ui.RoleRegion).RoleDescription("tab panel").Label(p.Items[active].Label).Focusable()).Children(func() { panel(active) })
			relateTabPanel(c, tabs[active], region)
		}
	})
	return root
}
