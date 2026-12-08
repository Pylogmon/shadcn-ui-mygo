package desktop

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// MenubarState binds which top-level menu is active and whether it is open.
type MenubarState struct {
	Open   *ui.Signal[bool]
	Active *ui.Signal[string]
}

func NewMenubarState(active string) *MenubarState {
	return &MenubarState{Open: ui.NewSignal(false), Active: ui.NewSignal(active)}
}

type MenubarProps struct {
	Items []overlay.MenubarItem
	// ItemsSource supplies live triggers and submenu items to the retained bar.
	ItemsSource func() []overlay.MenubarItem
	Label       string
	// Width is the shared panel width in DIPs. A positive MenubarItem.Width
	// overrides it. With neither width set, standard rows size the panel
	// with a 144-DIP minimum. Custom ItemContent defaults to 144 DIPs.
	Width, MaxHeight float32
	WidthSource      func() float32
	// Placement is physical when specified. The default aligns below the
	// active trigger at its reading-direction start edge.
	Placement mygo.Placement
	Gap       int
	// Structural menu changes refresh automatically. Revision covers data used
	// by ItemContent or callbacks without a structural item change.
	Revision         uint64
	KeepOpenOnSelect bool
	ItemContent      func(overlay.MenuItem)
	OnChoose         func(string)
	OnDismiss        func()
	OnError          func(error)
	// OnTab runs after dismissing and restoring the parent trigger. Applications
	// can focus an adjacent parent control with a stable Handle; MyGo has no
	// cross-window Tab-forwarding API. Without it, the next Tab leaves the bar.
	OnTab func(backward bool)
}

func menubarKey(item overlay.MenubarItem, index int) string {
	if item.Key != "" {
		return item.Key
	}
	return fmt.Sprintf("@%d", index)
}

func menubarIndex(items []overlay.MenubarItem, key string) int {
	for i, item := range items {
		if menubarKey(item, i) == key {
			return i
		}
	}
	return -1
}

func menubarNext(items []overlay.MenubarItem, from, delta int) string {
	if len(items) == 0 {
		return ""
	}
	for step := 1; step <= len(items); step++ {
		index := ((from+delta*step)%len(items) + len(items)) % len(items)
		if !items[index].Disabled {
			return menubarKey(items[index], index)
		}
	}
	return ""
}

func menubarPanelWidth(item overlay.MenubarItem, p MenubarProps, layout menuLayout) float32 {
	if item.Width > 0 {
		return item.Width
	}
	if p.Width > 0 {
		return p.Width
	}
	if p.ItemContent == nil {
		return layout.panelIntrinsicWidth(item.Items, layout.rootMin)
	}
	return layout.rootMin
}

// Menubar mounts one flyout and reanchors it as the active trigger changes.
func Menubar(host *Host, key string, state *MenubarState, p MenubarProps) (ui.Element, error) {
	c := ui.Current()
	if state == nil || key == "" {
		return ui.Element{}, errors.New("desktop: Menubar needs state and a key")
	}
	items := p.Items
	var itemsSource *ui.Memo[[]overlay.MenubarItem]
	if p.ItemsSource != nil {
		itemsSource = ui.NewMemoFunc(p.ItemsSource, nil)
		items = itemsSource.Peek()
	}
	width := p.Width
	if p.WidthSource != nil {
		width = ui.Untrack(p.WidthSource)
	}
	if !menuDimensionFinite(width) || !menuDimensionFinite(p.MaxHeight) {
		return ui.Element{}, errors.New("desktop: Menubar dimensions must be finite")
	}
	validItems := func(items []overlay.MenubarItem) error {
		keys := make(map[string]bool, len(items))
		for i, item := range items {
			id := menubarKey(item, i)
			if keys[id] {
				return fmt.Errorf("desktop: Menubar top-level key %q is duplicated", id)
			}
			if !menuDimensionsFinite(item.Width, 0, item.Items) {
				return errors.New("desktop: Menubar dimensions must be finite")
			}
			keys[id] = true
		}
		return nil
	}
	if err := validItems(items); err != nil {
		return ui.Element{}, err
	}
	if state.Open == nil {
		state.Open = ui.NewSignal(false)
	}
	if state.Active == nil {
		state.Active = ui.NewSignal("")
	}
	readItems := ui.NewSignalFunc(items, nil)
	if itemsSource != nil {
		ui.WatchFunc(itemsSource.Get, func(items, _ []overlay.MenubarItem) {
			if err := validItems(items); err != nil {
				state.Open.Set(false)
				if p.OnError != nil {
					p.OnError(err)
				}
				return
			}
			readItems.Set(items)
		}, nil)
	}
	host = resolveHost(host)
	t := ui.Untrack(theme.TokensOf)
	layout := resolveMenuLayout(MenuContentProps{kind: menubarMenu, ItemContent: p.ItemContent})
	triggerFont := ui.Untrack(func() float32 { return theme.ControlFontSize(layout.triggerFont, 0) })
	triggerHeight := triggerFont*layout.triggerLine + 2*layout.triggerY
	barHeight := max(layout.barHeight, triggerHeight+2*layout.barPadding)
	label := p.Label
	if label == "" {
		label = "Menu bar"
	}
	root := ui.Row().Key("menubar:"+key).Style(style.Height(barHeight), style.Gap(layout.barGap), style.Padding(layout.barPadding),
		style.Align(style.Center), style.Radius(t.Radius*layout.barRadius), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Background)).
		Role(ui.RoleMenuBar).Label(label).FocusGroup(ui.Horizontal)
	if layout.barShadow {
		root.Style(style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, .05)}))
	}
	active, open := state.Active, state.Open
	fallbackWidth := ui.NewSignal(width)
	if p.WidthSource != nil {
		ui.Watch(p.WidthSource, func(value, _ float32) {
			if !menuDimensionFinite(value) {
				open.Set(false)
				if p.OnError != nil {
					p.OnError(errors.New("desktop: Menubar dimensions must be finite"))
				}
				return
			}
			fallbackWidth.Set(value)
		})
	}
	anchors := make(map[string]ui.Element)
	focusActive := func() { anchors[active.Peek()].Focus() }
	ui.Watch(func() bool {
		id := active.Get()
		items := readItems.Get()
		i := menubarIndex(items, id)
		return i >= 0 && !items[i].Disabled
	}, func(valid, _ bool) {
		if !valid {
			wasOpen := open.Peek()
			open.Set(false)
			active.Set(menubarNext(readItems.Peek(), -1, 1))
			if wasOpen {
				c.Post(focusActive)
			}
		}
	})
	fromEnd := false
	var hoverTarget string
	var hoverRetargeted time.Time
	closingTab := 0
	type triggerItem struct {
		key  string
		item overlay.MenubarItem
	}
	root.Children(func() {
		ui.ForStore(func() []triggerItem {
			items := readItems.Get()
			triggerItems := make([]triggerItem, 0, len(items))
			for i, item := range items {
				triggerItems = append(triggerItems, triggerItem{key: menubarKey(item, i), item: item})
			}
			return triggerItems
		}, func(item triggerItem) string { return item.key }, func(store *ui.Store[triggerItem]) {
			id := store.Peek().key
			label := func() string { return store.Get().item.Label }
			disabled := func() bool { return store.Get().item.Disabled }
			expanded := func() bool { return open.Get() && active.Get() == id }
			trigger := motion.ApplyTransition(ui.ButtonBase().Key(id).Role(ui.RoleMenuItem).Label(label).Disabled(disabled).
				Style(style.Height(triggerHeight), style.Padding(0, layout.triggerX, 0, layout.triggerX),
					style.Radius(max(0, t.Radius*layout.triggerRadius+layout.triggerOffset)), style.FontSize(triggerFont), style.LineHeight(layout.triggerLine),
					style.FontWeight(500), style.TextColor(t.Foreground), style.Cursor(style.CursorPointer),
					style.When(expanded, style.Background(t.Muted)), style.Hover(style.Background(t.Muted)))).
				HasPopup(ui.PopupMenu).Expanded(expanded)
			anchors[id] = trigger
			ui.OnCleanup(func() {
				if anchors[id] == trigger {
					delete(anchors, id)
				}
			})
			trigger.DimDisabled(false).Style(style.When(disabled, style.Opacity(.5), style.Cursor(style.CursorNotAllowed)))
			trigger.OnClick(func() {
				retargeting := hoverTarget == id && c.Now().Sub(hoverRetargeted) < 100*time.Millisecond
				hoverTarget = ""
				if expanded() && !retargeting {
					open.Set(false)
					return
				}
				fromEnd = false
				active.Set(id)
				open.Set(true)
			}).OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || ev.Key != ui.KeyUp && ev.Key != ui.KeyDown {
					return false
				}
				fromEnd = ev.Key == ui.KeyUp
				active.Set(id)
				open.Set(true)
				return true
			}).OnPointerMove(func(_, _ float32) {
				if open.Peek() && !disabled() && active.Peek() != id {
					hoverTarget, hoverRetargeted = id, c.Now()
					fromEnd = false
					active.Set(id)
				}
			}).Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
		})
	})
	if host == nil || host.backend == nil {
		err := errors.New("desktop: opening Menubar requires a parent-bound Host")
		initiallyOpen := open.Peek()
		ui.Watch(open.Get, func(on, _ bool) {
			if on {
				open.Set(false)
				if !initiallyOpen && p.OnError != nil {
					p.OnError(err)
				}
			}
		})
		if initiallyOpen {
			return root, err
		}
		return root, nil
	}
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 480
	}
	gap := p.Gap
	if gap == 0 {
		gap = 8
	}
	zero := float32(0)
	direction := ui.NewMemo(c.Direction)
	metrics := ui.NewMemo(menuLayoutSource(MenuContentProps{kind: menubarMenu, ItemContent: p.ItemContent}))
	widthOf := func(item overlay.MenubarItem) float32 {
		props := p
		props.Width = fallbackWidth.Get()
		return menubarPanelWidth(item, props, metrics.Get())
	}
	selectedSize := ui.NewMemo(func() [2]int {
		items := readItems.Get()
		layout := metrics.Get()
		width, height := layout.rootMin, float32(200)
		if i := menubarIndex(items, active.Get()); i >= 0 {
			width = widthOf(items[i])
			height = layout.panelHeight(items[i].Items, maxHeight)
		}
		return [2]int{int(math.Ceil(float64(width))), int(math.Ceil(float64(height)))}
	})
	initial := selectedSize.Peek()
	// The parent focus target is ready at logical dismissal, even on a
	// backend where the native close acknowledgement comes later.
	ui.Watch(open.Get, func(on, wasOpen bool) {
		if on || !wasOpen {
			return
		}
		tab := closingTab
		closingTab = 0
		c.Post(func() {
			if open.Peek() || !root.Valid() {
				return
			}
			focusActive()
			if tab != 0 && p.OnTab != nil {
				p.OnTab(tab < 0)
			}
		})
	})
	popup := PopoverProps{menuMotion: menuMotionBar, Label: label, Placement: menuPlacement(p.Placement, direction.Peek()), Gap: gap,
		Width: initial[0], Height: initial[1], FitContent: true, MaxHeight: int(math.Ceil(float64(maxHeight))), ManualTrigger: true,
		Size:           func() (int, int) { size := selectedSize.Get(); return size[0], size[1] },
		NoFocusRestore: true, ContentPadding: &zero, ContentRole: ui.RoleGroup, ContentRoleSet: true,
		anchorTarget:  func() ui.Element { return anchors[active.Peek()] },
		menuDirection: direction.Get,
		resolvePosition: func(props PopoverProps, bounds ui.Rect, _ float32) (PopoverProps, ui.Rect) {
			props.Placement = menuPlacement(p.Placement, direction.Peek())
			return props, bounds
		},
		OnDismiss: p.OnDismiss, OnError: p.OnError,
	}
	err := Popover(host, key, root, open, popup, func() {
		first := true
		ui.DynamicOn(active.Get, func(id string) {
			items := readItems.Peek()
			i := menubarIndex(items, id)
			if i < 0 || items[i].Disabled {
				return
			}
			item := items[i]
			list := func() []overlay.MenuItem {
				items := readItems.Get()
				index := menubarIndex(items, id)
				if index < 0 || items[index].Disabled {
					return nil
				}
				return items[index].Items
			}
			menuState := &MenuState{focus: true}
			if fromEnd {
				for k := len(item.Items) - 1; k >= 0; k-- {
					if menuEnabled(item.Items[k]) {
						menuState.Highlighted = []string{menuItemKey(item.Items[k], k)}
						break
					}
				}
				fromEnd = false
			}
			panelWidth := func() float32 {
				items := readItems.Get()
				if at := menubarIndex(items, id); at >= 0 {
					return widthOf(items[at])
				}
				return widthOf(item)
			}
			content := MenuContentProps{kind: menubarMenu, Label: item.Label, Width: ui.Untrack(panelWidth), MaxHeight: maxHeight,
				layout: layout, layoutSource: metrics.Get, KeepOpenOnSelect: p.KeepOpenOnSelect, ItemContent: p.ItemContent, ItemsSource: list, widthSource: panelWidth,
				inputItems: func() ([]overlay.MenuItem, bool) { return list(), open.Get() && active.Get() == id },
				OnChoose: func(value string) {
					if root.Valid() && p.OnChoose != nil {
						p.OnChoose(value)
					}
				},
				onClose: func(chosen bool) {
					open.Set(false)
					if !chosen && p.OnDismiss != nil {
						c.Post(p.OnDismiss)
					}
				},
				OnSwitch: func(delta int) {
					current := readItems.Peek()
					if next := menubarNext(current, menubarIndex(current, id), delta); next != "" && next != id && open.Peek() {
						active.Set(next)
					}
				},
				OnTab: func(backward bool) {
					closingTab = 1
					if backward {
						closingTab = -1
					}
					open.Set(false)
					if p.OnDismiss != nil {
						c.Post(p.OnDismiss)
					}
				},
			}
			if fallbackWidth.Peek() <= 0 && p.ItemContent == nil {
				content.submenuMinWidth = layout.submenuMin
			}
			panel := MenuContent(menuState, item.Items, content)
			if !first && theme.MenuOf().Animated() && !motion.Reduced() {
				animation := ui.Animation{Duration: popupMotionDuration, Ease: popupMotionEase}
				appearance := ui.NewAnimated(0, animation)
				ui.Watch(active.Get, func(selected, _ string) {
					if selected == id {
						appearance.Set(1)
					}
				})
				panel.Style(style.Opacity(appearance.Get), style.Scale(func() float32 { return .95 + .05*appearance.Get() }))
			}
			first = false
		})
	})
	root.HasPopup(ui.PopupNone)
	return root, err
}

func NativeMenubar(items []overlay.MenubarItem, choose func(string)) ui.Element {
	return overlay.NativeMenubar(items, choose)
}
