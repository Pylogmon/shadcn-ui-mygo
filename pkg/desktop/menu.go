package desktop

import (
	"errors"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/itemlayout"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type MenuProps struct {
	selectList bool
	Items      []overlay.MenuItem
	// ItemsSource supplies live menu items to the retained child window.
	ItemsSource func() []overlay.MenuItem
	Label       string
	// Width overrides the root panel width in DIPs. Without an override,
	// ContextMenu measures standard rows and DropdownMenu follows its trigger.
	// Menu and custom rows default to 192.
	Width, MaxHeight float32
	// WidthSource follows a caller-controlled panel width.
	WidthSource func() float32
	// MinWidth raises the automatic or default root width when Width is unset.
	MinWidth       float32
	MinWidthSource func() float32
	// ItemHeight is the full height of each themed row, including ItemContent.
	// Non-positive or non-finite values use the style's font-aware default.
	// NativeMenu uses the operating system's own metrics.
	ItemHeight float32
	// ItemHeightSource follows a caller-controlled row height.
	ItemHeightSource func() float32
	// FontSize overrides all themed row text in unscaled DIPs.
	FontSize float32
	// Placement is physical. Side and Align override its corresponding parts.
	// ContextMenu opens to the right for pointer input by default. Other
	// openings align below the trigger at its reading-direction start.
	Placement mygo.Placement
	// PlacementSource follows a caller-controlled physical placement.
	PlacementSource func() mygo.Placement
	Side            PopupSide
	Align           PopupAlign
	// AlignOffset moves the popup along its alignment axis in parent DIPs.
	// Nil uses 4 for pointer-opened context menus and zero for other menus.
	AlignOffset            *float32
	Gap                    int
	Revision               uint64
	KeepOpenOnSelect       bool
	KeepOpenOnSelectSource func() bool
	ItemContent            func(overlay.MenuItem)
	OnChoose               func(string)
	OnDismiss              func()
	OnError                func(error)
}

func menuPlacement(placement mygo.Placement, direction ui.Direction) mygo.Placement {
	if placement != "" {
		return placement
	}
	if direction == ui.RightToLeft {
		return mygo.PlacementBottomEnd
	}
	return mygo.PlacementBottomStart
}

type menuKind uint8

const (
	plainMenu menuKind = iota
	dropdownMenu
	contextMenu
	menubarMenu
)

// Menu mounts a styled menu in an independent native flyout.
func Menu(host *Host, key string, anchor ui.Element, open *ui.Signal[bool], state *MenuState, p MenuProps) error {
	return menu(host, key, anchor, open, state, p, plainMenu)
}

func DropdownMenu(host *Host, key string, anchor ui.Element, open *ui.Signal[bool], state *MenuState, p MenuProps) error {
	return menu(host, key, anchor, open, state, p, dropdownMenu)
}

func menu(host *Host, key string, anchor ui.Element, open *ui.Signal[bool], state *MenuState, p MenuProps, kind menuKind) error {
	c := ui.Current()
	if !anchor.Valid() || open == nil || state == nil || key == "" {
		return errors.New("desktop: Menu needs a key, mounted anchor, open signal and MenuState")
	}
	host = resolveHost(host)
	itemsSource := func() []overlay.MenuItem { return p.Items }
	if p.ItemsSource != nil {
		source := ui.NewMemoFunc(p.ItemsSource, nil)
		itemsSource = source.Get
	}
	widthSource := p.WidthSource
	if widthSource == nil {
		widthSource = func() float32 { return p.Width }
	}
	minWidth := p.MinWidthSource
	if minWidth == nil {
		minWidth = func() float32 { return p.MinWidth }
	}
	valid := ui.Untrack(func() bool {
		return menuDimensionFinite(minWidth()) && menuDimensionsFinite(widthSource(), p.MaxHeight, itemsSource()) &&
			(p.AlignOffset == nil || menuDimensionFinite(*p.AlignOffset))
	})
	if !valid {
		return errors.New("desktop: menu dimensions must be finite")
	}
	isContext := kind == contextMenu
	fromEnd := false
	if !isContext {
		anchor.OnClick(func() { open.Update(func(value bool) bool { return !value }) }).OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || ev.Key != ui.KeyUp && ev.Key != ui.KeyDown {
				return false
			}
			fromEnd = ev.Key == ui.KeyUp
			open.Set(true)
			return true
		})
	}
	ui.Watch(open.Get, func(on, _ bool) {
		if !on {
			return
		}
		if host != nil && !fromEnd {
			if entry := host.entries[key]; entry != nil && entry.closing {
				return
			}
		}
		point, keyboard, focus := state.contextAnchor, state.contextKeyboard, state.contextFocus
		state.Reset()
		state.contextAnchor, state.contextKeyboard, state.contextFocus = point, keyboard, focus
		if fromEnd {
			items := ui.Untrack(itemsSource)
			for i := len(items) - 1; i >= 0; i-- {
				if menuEnabled(items[i]) {
					state.Highlighted = []string{menuItemKey(items[i], i)}
					break
				}
			}
			fromEnd = false
		}
	})
	if host == nil || host.backend == nil {
		err := errors.New("desktop: opening Menu requires a parent-bound Host")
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
			return err
		}
		anchor.HasPopup(menuPopup(p)).Expanded(false)
		return nil
	}
	maxHeight := p.MaxHeight
	if maxHeight <= 0 {
		maxHeight = 480
	}
	content := MenuContentProps{Label: p.Label, kind: kind, selectList: p.selectList, FontSize: p.FontSize, ItemHeight: p.ItemHeight, ItemHeightSource: p.ItemHeightSource,
		ItemContent: p.ItemContent, KeepOpenOnSelect: p.KeepOpenOnSelect, KeepOpenOnSelectSource: p.KeepOpenOnSelectSource, ItemsSource: itemsSource}
	if kind == dropdownMenu && p.ItemContent != nil {
		content.ItemContent = func(item overlay.MenuItem) { itemlayout.WithDropdown(func() { p.ItemContent(item) }) }
	}
	metricSource := ui.NewMemo(menuLayoutSource(content))
	content.layoutSource = metricSource.Get
	anchorSize := anchor.Size()
	widthRead := func() float32 {
		if width := widthSource(); width > 0 {
			return width
		}
		metrics := metricSource.Get()
		minimum := max(metrics.rootMin, minWidth())
		switch {
		case isContext && p.ItemContent == nil:
			return metrics.panelIntrinsicWidth(itemsSource(), minimum)
		case kind == dropdownMenu && p.ItemContent == nil:
			return max(minimum, float32(math.Ceil(float64(anchorSize.Get().Width*c.Zoom()))))
		default:
			return max(192, minimum)
		}
	}
	dimensions := ui.NewMemo(func() [2]int {
		w := widthRead()
		h := metricSource.Get().panelHeight(itemsSource(), maxHeight)
		if !menuDimensionsFinite(w, maxHeight, itemsSource()) || !menuDimensionFinite(widthSource()) || !menuDimensionFinite(minWidth()) {
			return [2]int{}
		}
		return [2]int{int(math.Ceil(float64(w))), int(math.Ceil(float64(h)))}
	})
	initial := dimensions.Peek()
	content.widthSource = func() float32 { return float32(dimensions.Get()[0]) }
	ui.Watch(dimensions.Get, func(size, _ [2]int) {
		if size == [2]int{} {
			open.Set(false)
			if p.OnError != nil {
				p.OnError(errors.New("desktop: menu dimensions must be finite"))
			}
			return
		}
	})
	zero := float32(0)
	direction := ui.NewMemo(c.Direction)
	placementSource := p.PlacementSource
	if placementSource == nil {
		placementSource = func() mygo.Placement { return p.Placement }
	}
	base := menuPlacement(ui.Untrack(placementSource), direction.Peek())
	align := p.Align
	if p.Placement == "" && p.Side != "" && align == "" {
		align = PopupAlignStart
	}
	props := PopoverProps{Label: p.Label, Placement: base, Side: p.Side, Align: align, Width: initial[0], Height: initial[1],
		Size: func() (int, int) { size := dimensions.Get(); return size[0], size[1] }, Gap: p.Gap, FitContent: true,
		MaxHeight: int(math.Ceil(float64(maxHeight))), Plain: true, ManualTrigger: true, ContentPadding: &zero, ContentRole: ui.RoleGroup, ContentRoleSet: true,
		keepFocusOnNativeDismiss: true,
		menuMotion:               menuMotionPopup, menuContext: isContext, OnDismiss: p.OnDismiss, OnError: p.OnError, menuDirection: direction.Get, menuPlacementSource: p.PlacementSource,
	}

	if p.AlignOffset != nil {
		props.AlignOffset = *p.AlignOffset
	}
	if isContext {
		props.ReturnFocus = &state.contextFocus
		props.resolvePosition = func(pop PopoverProps, bounds ui.Rect, zoom float32) (PopoverProps, ui.Rect) {
			pop.Placement = menuPlacement(placementSource(), direction.Peek())
			point := state.contextAnchor
			pointer := !state.contextKeyboard && point != (ui.Rect{})
			if !pointer {
				pop.menuKeyboardAnchor = true
				return pop, bounds
			}
			if placementSource() == "" {
				pop.Placement = mygo.PlacementRightStart
			}
			if p.AlignOffset == nil {
				pop.AlignOffset = 4
			}
			pop.gapSpecified = true
			pop.menuPointAnchor = point.W <= 0 || point.H <= 0
			return pop, point
		}
	} else {
		props.resolvePosition = func(pop PopoverProps, bounds ui.Rect, _ float32) (PopoverProps, ui.Rect) {
			pop.Placement = menuPlacement(placementSource(), direction.Peek())
			return pop, bounds
		}
	}
	content.inputItems = func() ([]overlay.MenuItem, bool) { return itemsSource(), open.Get() }
	content.OnChoose = func(value string) {
		if anchor.Valid() && p.OnChoose != nil {
			p.OnChoose(value)
		}
	}
	content.onClose = func(selected bool) {
		open.Set(false)
		if !selected && p.OnDismiss != nil {
			c.Post(p.OnDismiss)
		}
	}
	err := host.Popover(key, anchor, open, props, func() {
		view := content
		view.Width, view.MaxHeight = float32(dimensions.Peek()[0]), maxHeight
		view.layout = metricSource.Peek()
		if p.ItemContent == nil && (kind == dropdownMenu || isContext) {
			view.submenuMinWidth = view.layout.submenuMin
		}
		MenuContent(state, ui.Untrack(itemsSource), view)
	})
	anchor.HasPopup(menuPopup(p)).Expanded(open)
	return err
}

func menuPopup(p MenuProps) ui.Popup {
	if p.selectList {
		return ui.PopupListBox
	}
	return ui.PopupMenu
}

func menuDimensionFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

func menuDimensionsFinite(width, height float32, items []overlay.MenuItem) bool {
	if !menuDimensionFinite(width) || !menuDimensionFinite(height) {
		return false
	}
	for _, item := range items {
		if !menuDimensionsFinite(item.SubmenuWidth, 0, item.Children) {
			return false
		}
	}
	return true
}

const contextMenuAnchorSize = 1

// ContextMenu opens the themed Flyout at a secondary click or touch long
// press. Keyboard opening tracks the target's bottom start corner. A stable
// native handle restores target focus.
func ContextMenu(host *Host, key string, target ui.Element, open *ui.Signal[bool], state *MenuState, p MenuProps) error {
	if state == nil || open == nil || !target.Valid() {
		return errors.New("desktop: ContextMenu needs a mounted target, open signal and MenuState")
	}
	state.contextFocus = target
	touch := watchContextTouch(target, open, func(bounds ui.Rect) {
		state.contextAnchor, state.contextKeyboard = bounds, false
		open.Set(true)
	})
	target.ObserveInput(func(event ui.InputEvent) {
		touch(event)
		if event.Kind == ui.InputPointerUp && !event.Canceled && (event.Button == 1 || event.Button == 0 && event.Mods&ui.Ctrl != 0) {
			x, y := target.LocalToWindow(event.X, event.Y)
			state.contextAnchor, state.contextKeyboard = ui.Rect{X: x, Y: y}, false
			open.Set(true)
		}
	}).OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyContextMenu || ev.Mods != 0 {
			if ev.Key != ui.KeyF10 || ev.Mods != ui.Shift {
				return false
			}
		}
		state.contextKeyboard = true
		open.Set(true)
		return true
	})

	return menu(host, key, target, open, state, p, contextMenu)
}

func NativeMenu(p overlay.MenuProps, trigger func(ui.Element)) ui.Element {
	return overlay.NativeDropdownMenu(p, trigger)
}

func NativeDropdownMenu(p overlay.MenuProps, trigger func(ui.Element)) ui.Element {
	return NativeMenu(p, trigger)
}

func NativeContextMenu(target ui.Element, p overlay.MenuProps) {
	overlay.NativeContextMenu(target, p)
}
