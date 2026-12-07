package navigation

import (
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabsRootProps configures one independently composed single-selection group.
// Value is application-owned; initialize it to the desired source defaultValue.
// An unmatched value can address a panel without a trigger. Empty selects none.
type TabsRootProps struct {
	Key, Label               string
	Vertical, Manual, NoLoop bool
	OnValueChange            func(string)
}
type TabsListProps struct {
	// AlignSelf positions the list in its immediate parent; zero is Start.
	AlignSelf s.Alignment
	Label     string
	Variant   TabsVariant
}
type TabsTriggerProps struct {
	Key, Label          string
	Icon                *ui.SVG
	Disabled, HideLabel bool
	DisabledSource      func() bool
	// Content replaces the default icon/text drawing. Label remains its native
	// accessible name; the callback is used only during the current build.
	Content func()
}
type TabsContentProps struct {
	Label string
	// KeepMounted builds the panel even when unselected. Hidden panels retain
	// local state and do not participate in layout, input, or accessibility.
	KeepMounted bool
}

type tabsCompositionRootKey string
type tabsCompositionTriggerKey string
type tabsCompositionContentKey string

type composedTabPanel struct {
	element ui.Element
	label   string
}

type tabsCompositionBuild struct {
	root              ui.Element
	value             *ui.Signal[string]
	props             TabsRootProps
	listBuilt, inList bool
	appearance        tabsAppearance
	list              *ui.TabsParts
	index             *ui.Signal[int]
	triggers          []tabTrigger
	values            []string
	labels            []string
	panels            map[string]composedTabPanel
}

var tabsScopes sync.Map // map[*ui.Context]*tabsCompositionBuild

func currentTabs() *tabsCompositionBuild {
	if value, ok := tabsScopes.Load(ui.Current()); ok {
		return value.(*tabsCompositionBuild)
	}
	panic("navigation: Tabs slots require TabsRoot Children")
}

// TabsRoot scopes the list, triggers and panels mounted in its children.
func TabsRoot(value *ui.Signal[string], p TabsRootProps, children func()) ui.Element {
	if value == nil {
		panic("navigation: TabsRoot requires a selection signal")
	}
	c := ui.Current()
	root := ui.Column().Style(s.Gap(8), s.MinWidth(0))
	if p.Key != "" {
		root.Key(tabsCompositionRootKey(p.Key))
	}
	if p.Vertical {
		root.Style(s.Direction(s.Horizontal), s.Align(s.Stretch))
	}
	b := &tabsCompositionBuild{root: root, value: value, props: p, panels: make(map[string]composedTabPanel)}
	root.Children(func() {
		previous, nested := tabsScopes.Swap(c, b)
		defer func() {
			if nested {
				tabsScopes.Store(c, previous)
			} else {
				tabsScopes.Delete(c)
			}
		}()
		if children != nil {
			children()
		}
	})
	for i, id := range b.values {
		tab := b.triggers[i].element
		if panel, ok := b.panels[id]; ok {
			if panel.label == "" {
				panel.element.Label(b.labels[i])
			}
			relateTabPanel(tab, panel.element)
		}
	}
	if b.list != nil {
		ui.Watch(value.Get, func(selected, _ string) { b.index.Set(slices.Index(b.values, selected)) })
	}
	return root
}

func TabsList(p TabsListProps, children func()) ui.Element {
	b := currentTabs()
	if b.listBuilt {
		panic("navigation: TabsRoot accepts one TabsList")
	}
	b.listBuilt, b.inList = true, true
	defer func() { b.inList = false }()
	label := p.Label
	if label == "" {
		label = b.props.Label
	}
	b.index = ui.NewSignal(-1)
	b.list = ui.TabsBase(b.index)
	b.appearance = tabsAppearanceOf(b.props.Vertical, p.Variant)
	list := b.appearance.styleList(b.list.List, label, p.AlignSelf)
	list.OnChange(func() {
		if i := b.index.Peek(); i >= 0 && i < len(b.values) {
			b.selectTab(b.values[i])
		}
	})
	if children != nil {
		list.Children(children)
	}
	return list
}

func (b *tabsCompositionBuild) selectTab(value string) {
	if b.value.Peek() == value {
		return
	}
	b.value.Set(value)
	b.root.SetChanged()
	if b.props.OnValueChange != nil {
		b.props.OnValueChange(value)
	}
}

func TabsTrigger(value string, p TabsTriggerProps) ui.Element {
	b := currentTabs()
	if !b.inList {
		panic("navigation: TabsTrigger requires TabsList Children")
	}
	if value == "" || slices.Contains(b.values, value) {
		panic("navigation: TabsTrigger requires a unique nonempty value")
	}
	label, key := p.Label, p.Key
	if label == "" {
		label = value
	}
	if key == "" {
		key = value
	}
	on := func() bool { return b.value.Get() == value }
	appearance := b.appearance
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	tab := appearance.styleTrigger(b.list.Tab(), label, on, disabled, p.Content == nil && p.Icon != nil && !p.HideLabel).Key(tabsCompositionTriggerKey(key))
	index := len(b.values)
	b.values = append(b.values, value)
	b.labels = append(b.labels, label)
	b.triggers = append(b.triggers, tabTrigger{tab, disabled})
	bindTabKeys(&b.triggers, index, b.props.Vertical, b.props.Manual, b.props.NoLoop, func(i int) { b.selectTab(b.values[i]) })
	tab.Children(func() {
		ui.Show(on, func() { appearance.indicator(b.root) })
		if p.Content != nil {
			p.Content()
		} else {
			appearance.caption(label, p.Icon, p.HideLabel)
		}
	})
	return tab
}

// TabsContent mounts its children while selected, or keeps them mounted when requested.
func TabsContent(value string, p TabsContentProps, children func()) ui.Element {
	b := currentTabs()
	if b.inList {
		panic("navigation: TabsContent belongs outside TabsList")
	}
	if value == "" {
		return ui.Element{}
	}
	if _, exists := b.panels[value]; exists {
		panic("navigation: duplicate TabsContent value")
	}
	label := p.Label
	if label == "" {
		label = value
	}
	active := func() bool { return b.value.Get() == value }
	panel := tabsPanel(label).Key(tabsCompositionContentKey(value))
	b.panels[value] = composedTabPanel{element: panel, label: p.Label}
	c := ui.Current()
	ui.Watch(active, func(on, _ bool) {
		if !on && panel.FocusWithin() {
			c.Post(func() {
				if next := b.panels[b.value.Peek()].element; panel.Valid() && next.Valid() {
					next.Focus()
				}
			})
		}
	})
	panel.Hidden(func() bool { return !active() })
	if children != nil {
		panel.Children(func() {
			if p.KeepMounted {
				children()
			} else {
				ui.Show(active, children)
			}
		})
	}
	return panel
}
