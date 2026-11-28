package desktop

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/itemlayout"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type MenuProps struct {
	selectList bool
	Items      []overlay.MenuItem
	Label      string
	// Width overrides the root panel width in DIPs. Without an override,
	// ContextMenu measures standard rows and DropdownMenu follows its trigger.
	// Menu and custom rows default to 192.
	Width, MaxHeight float32
	// MinWidth raises the automatic or default root width when Width is unset.
	MinWidth float32
	// ItemHeight is the full height of each themed row, including ItemContent.
	// Non-positive or non-finite values use a font-aware row of at least 32 DIPs. NativeMenu
	// uses the operating system's own metrics and has no custom row-height path.
	ItemHeight float32
	// FontSize overrides all themed row text in unscaled DIPs.
	FontSize float32
	// Placement is physical. Side and Align override its corresponding parts.
	// ContextMenu opens to the right for pointer input by default. Other
	// openings align below the trigger at its reading-direction start.
	Placement mygo.Placement
	Side      PopupSide
	Align     PopupAlign
	// AlignOffset moves the popup along its alignment axis in parent DIPs.
	// Nil uses 4 for pointer-opened context menus and zero for other menus.
	AlignOffset      *float32
	Gap              int
	Revision         uint64
	KeepOpenOnSelect bool
	ItemContent      func(*ui.Context, overlay.MenuItem)
	OnChoose         func(string)
	OnDismiss        func()
}

type menuItemLayoutKey struct{ key string }
type menuItemLayout struct {
	height   float32
	fontSize float32
	stamp    uint64
	revision uint64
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
)

// Menu opens a shadcn-styled, measured menu in its own native Flyout. The Host
// is required when opening, and there is no parent-bounded overlay fallback.
// OnChoose runs in the child UI event; the return reports that key once on the
// next parent build. Use either to dispatch an action, not both.
func Menu(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, state *MenuState, p MenuProps) (string, error) {
	return menu(c, h, key, anchor, open, state, p, plainMenu)
}

// DropdownMenu opens a themed Flyout at the trigger. Standard panels follow
// the trigger width with a 128-DIP minimum when Width is unspecified.
func DropdownMenu(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, state *MenuState, p MenuProps) (string, error) {
	return menu(c, h, key, anchor, open, state, p, dropdownMenu)
}
func menu(c *ui.Context, h *Host, key string, anchor ui.Element, open *bool, state *MenuState, p MenuProps, kind menuKind) (string, error) {
	if c == nil || !c.Valid() || !anchor.Valid() {
		return "", errors.New("desktop: Menu needs a live parent context and anchor")
	}
	if open == nil || state == nil {
		return "", errors.New("desktop: Menu needs caller-owned open state and MenuState")
	}
	h = resolveHost(c, h)
	result := state.Chosen
	state.Chosen = ""
	if !menuDimensionFinite(p.MinWidth) || !menuDimensionsFinite(p.Width, p.MaxHeight, p.Items) ||
		p.AlignOffset != nil && !menuDimensionFinite(*p.AlignOffset) {
		*open, state.wasOpen = false, false
		if h != nil {
			h.Close(key)
		}
		return result, errors.New("desktop: menu dimensions must be finite")
	}
	manual := kind == contextMenu
	if !manual {
		anchor.Bind(&state.contextFocus)
	}
	willOpen := *open
	if !manual && anchor.Clicked() {
		willOpen = !willOpen
	}
	fromUp := !manual && anchor.Shortcut(0, ui.KeyUp)
	fromDown := !manual && anchor.Shortcut(0, ui.KeyDown)
	if fromDown || fromUp {
		willOpen = true
		*open = true
	}
	if willOpen && !state.wasOpen {
		focus, anchor, keyboard := state.contextFocus, state.contextAnchor, state.contextKeyboard
		state.Reset()
		state.contextFocus, state.contextAnchor, state.contextKeyboard = focus, anchor, keyboard
		if fromUp {
			for i := len(p.Items) - 1; i >= 0; i-- {
				if menuEnabled(p.Items[i]) {
					state.Highlighted = []string{menuItemKey(p.Items[i], i)}
					break
				}
			}
		}
	}
	state.wasOpen = willOpen
	if h == nil {
		if willOpen {
			*open = false
			state.wasOpen = false
			return result, errors.New("desktop: opening a themed Menu requires a parent-bound Host; create desktop.NewHost(parentWindow)")
		}
		anchor.HasPopup(menuPopup(p)).Expanded(false)
		return result, nil
	}
	width, maxHeight := p.Width, p.MaxHeight
	fontSize := theme.ControlFontSize(c, 14, p.FontSize)
	contextMinimumWidth := max(144, p.MinWidth)
	fitContextWidth := manual && p.Width <= 0 && p.ItemContent == nil
	var submenuMinWidth float32
	if p.ItemContent == nil {
		switch kind {
		case contextMenu:
			submenuMinWidth = 128
		case dropdownMenu:
			submenuMinWidth = 96
			if width <= 0 {
				anchorWidth := nativeAnchorDIPs(anchor.Bounds(), c.Zoom()).W
				width = max(128, float32(math.Ceil(float64(anchorWidth))))
			}
		}
	}
	if width <= 0 {
		width = 192
	}
	if p.Width <= 0 {
		width = max(width, p.MinWidth)
	}
	if fitContextWidth && willOpen {
		width = menuPanelIntrinsicWidth(c, p.Items, fontSize, contextMinimumWidth)
	}
	if maxHeight <= 0 {
		maxHeight = 480
	}
	itemHeight := themedMenuItemHeight(p.ItemHeight, fontSize)
	groupHeight := menuGroupHeight(fontSize)
	if p.selectList {
		groupHeight = selectstyle.Of(theme.TokensOf(c).Style).CaptionHeight(fontSize)
	}
	stamp := menuItemsStamp(p.Items)
	layout := ui.Local(anchor, menuItemLayoutKey{key}, func() menuItemLayout { return menuItemLayout{height: itemHeight, stamp: stamp} })
	if layout.height != itemHeight || layout.fontSize != fontSize || layout.stamp != stamp {
		layout.height = itemHeight
		layout.fontSize = fontSize
		layout.stamp = stamp
		layout.revision++
	}
	pointerContext := manual && !state.contextKeyboard
	direction := c.Direction()
	basePlacement := menuPlacement(p.Placement, direction)
	align := p.Align
	if p.Placement == "" && p.Side != "" && align == "" {
		align = PopupAlignStart
	}
	if pointerContext && p.Placement == "" {
		basePlacement = mygo.PlacementRightStart
	}
	placement, err := resolvePopupPlacement(basePlacement, p.Side, align, direction)
	if err != nil {
		state.wasOpen = false
		return result, err
	}
	alignOffset := float32(0)
	if pointerContext {
		alignOffset = 4
	}
	if p.AlignOffset != nil {
		alignOffset = *p.AlignOffset
	}
	zero := float32(0)
	props := PopoverProps{menuMotion: menuMotionPopup, menuContext: manual, Label: p.Label, Placement: placement, Width: int(math.Ceil(float64(width))), Height: int(math.Ceil(float64(menuPanelHeight(p.Items, itemHeight, maxHeight, groupHeight)))), Gap: p.Gap, FitContent: true, MaxHeight: int(math.Ceil(float64(maxHeight))), Plain: true, ManualTrigger: manual, Revision: p.Revision + layout.revision, ContentPadding: &zero, ContentRole: ui.RoleGroup,
		anchorOffset: popupAlignmentOffset(placement, alignOffset, direction), gapSpecified: pointerContext,
		menuKeyboardAnchor: manual && state.contextKeyboard, menuPointAnchor: pointerContext && state.contextAnchor.W == 0, NoFocusRestore: manual,
		OnDismiss: func() {
			state.wasOpen = false
			if manual {
				state.contextFocus.Focus()
			}
			if p.OnDismiss != nil {
				p.OnDismiss()
			}
		}}
	closeMenu := func(selected bool) {
		*open = false
		state.wasOpen = false
		h.Close(key)
		state.contextFocus.Focus()
		if !selected && p.OnDismiss != nil {
			p.OnDismiss()
		}
	}
	err = Popover(c, h, key, anchor, open, props, func(child *ui.Context) {
		// An independently scheduled child may render changed item data before
		// the parent can report its normal dimensions error.
		if !menuDimensionsFinite(width, maxHeight, p.Items) {
			closeMenu(false)
			return
		}
		currentWidth := width
		if fitContextWidth {
			currentWidth = menuPanelIntrinsicWidth(child, p.Items, fontSize, contextMinimumWidth)
		}
		itemContent := p.ItemContent
		if kind == dropdownMenu && itemContent != nil {
			itemContent = func(current *ui.Context, item overlay.MenuItem) {
				itemlayout.WithDropdown(current, func() { p.ItemContent(current, item) })
			}
		}
		MenuContent(child, state, p.Items, MenuContentProps{selectList: p.selectList, fontSize: fontSize, submenuMinWidth: submenuMinWidth, Label: p.Label, Width: currentWidth, MaxHeight: maxHeight, ItemHeight: itemHeight, KeepOpenOnSelect: p.KeepOpenOnSelect, ItemContent: itemContent,
			inputItems: func() ([]overlay.MenuItem, bool) { return p.Items, *open },
			OnChoose: func(value string) {
				if p.OnChoose != nil {
					p.OnChoose(value)
				}
				h.backend.InvalidateParent()
			}, onClose: closeMenu})
	})
	anchor.HasPopup(menuPopup(p)).Expanded(*open)
	if err != nil {
		state.wasOpen = false
	}
	return result, err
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

// Only item data participates in automatic refresh. Custom content and callback
// changes continue to use the caller's explicit Revision contract.
func menuItemsStamp(items []overlay.MenuItem) uint64 {
	hash := fnv.New64a()
	var visit func([]overlay.MenuItem)
	visit = func(items []overlay.MenuItem) {
		fmt.Fprint(hash, "[")
		for _, item := range items {
			closeOnSelect, checked := "default", "none"
			if item.CloseOnSelect != nil {
				closeOnSelect = fmt.Sprint(*item.CloseOnSelect)
			}
			if item.Checked != nil {
				checked = fmt.Sprint(*item.Checked)
			}
			fmt.Fprintf(hash, "%q/%q/%q/%q/%t/%t/%t/%t/%t/%t/%t/%s/%s/%p/%g;", item.Key, item.Label, item.Shortcut, item.Group,
				item.Disabled, item.Destructive, item.Separator, item.Radio, item.Selected, item.Inset, item.GroupInset, checked, closeOnSelect, item.Icon, item.SubmenuWidth)
			visit(item.Children)
		}
		fmt.Fprint(hash, "]")
	}
	visit(items)
	return hash.Sum64()
}

const contextMenuAnchorSize = 1

// ContextMenu opens the themed Flyout at a secondary click or touch long
// press. Keyboard opening tracks the target's bottom start corner. A stable
// native handle restores target focus.
func ContextMenu(c *ui.Context, h *Host, key string, target ui.Element, open *bool, state *MenuState, p MenuProps) (string, error) {
	if state == nil || open == nil {
		return "", errors.New("desktop: ContextMenu needs caller-owned open state and MenuState")
	}
	if c == nil || !c.Valid() || !target.Valid() {
		return "", errors.New("desktop: ContextMenu needs a live target")
	}
	target.Bind(&state.contextFocus)
	keyboard := target.Shortcut(ui.Shift, ui.KeyF10) || target.Shortcut(0, ui.KeyContextMenu)
	pointer := target.RightClicked() || target.Clicked() && target.ClickModifiers()&ui.Ctrl != 0
	press := ui.Local(target, contextTouchKey{key}, func() contextTouchPress { return contextTouchPress{} })
	touchAnchor, touch := press.advance(c, target, *open || keyboard || pointer)
	if keyboard || pointer || touch {
		state.contextKeyboard = keyboard
		switch {
		case touch:
			state.contextAnchor = touchAnchor
		case !keyboard:
			r := target.Bounds()
			x, y := r.X, r.Y+r.H
			if localX, localY, over := target.PointerPosition(); over {
				x, y = target.LocalToWindow(localX, localY)
			}
			state.contextAnchor = ui.Rect{X: x, Y: y}
		}
		*open = true
		state.wasOpen = false
	}
	anchor := target
	if *open && !state.contextKeyboard {
		bounds := state.contextAnchor
		// Keep a measurable stand-in until layout commits the position. A
		// secondary click is sent to the native placer as a zero-area point.
		if bounds.W <= 0 {
			bounds.W, bounds.H = contextMenuAnchorSize, contextMenuAnchorSize
		}
		ui.Overlay(c.Key("context-menu-anchor:"+key), func() {
			anchor = ui.Box(c).Absolute().Left(bounds.X).Top(bounds.Y).
				Size(bounds.W, bounds.H).IgnoreInput(true).AccessHidden(true)
		})
	}
	value, err := menu(c, h, key, anchor, open, state, p, contextMenu)
	target.HasPopup(ui.PopupMenu).Expanded(*open)
	return value, err
}

// NativeMenu always registers MyGo's OS menu adapter, independently of the
// surrounding preview policy. The previous policy is restored in this frame.
func NativeMenu(c *ui.Context, p overlay.MenuProps, trigger func(ui.Element)) (string, error) {
	if c == nil || !c.Valid() {
		return "", errors.New("desktop: NativeMenu needs a live context")
	}
	policy := c.MenuPresentation()
	c.SetMenuPresentation(ui.SystemMenus)
	defer c.SetMenuPresentation(policy)
	return overlay.NativeDropdownMenu(c, p, trigger), nil
}
func NativeDropdownMenu(c *ui.Context, p overlay.MenuProps, trigger func(ui.Element)) (string, error) {
	return NativeMenu(c, p, trigger)
}
func NativeContextMenu(c *ui.Context, target ui.Element, p overlay.MenuProps) (string, error) {
	if c == nil || !c.Valid() || !target.Valid() {
		return "", errors.New("desktop: NativeContextMenu needs a live context and target")
	}
	policy := c.MenuPresentation()
	c.SetMenuPresentation(ui.SystemMenus)
	defer c.SetMenuPresentation(policy)
	return overlay.NativeContextMenu(c, target, p), nil
}
