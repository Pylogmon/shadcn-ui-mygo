package overlay

import "github.com/egoist/mygo/ui"

// DropdownMenu is the first-version window-bounded menu.
// Deprecated: use desktop.DropdownMenu for a shadcn Flyout, NativeDropdownMenu
// for a system menu, or InWindowDropdownMenu for an explicit embedded surface.
func DropdownMenu(open *ui.Signal[bool], p MenuProps, trigger func(ui.Element)) ui.Element {
	return InWindowDropdownMenu(open, p, trigger)
}

// ContextMenu is the first-version window-bounded context menu.
// Deprecated: use desktop.ContextMenu, NativeContextMenu or InWindowContextMenu.
func ContextMenu(target ui.Element, p MenuProps) {
	InWindowContextMenu(target, p)
}

// Menubar is the first-version window-bounded menu bar.
// Deprecated: use NativeMenubar for platform menus or InWindowMenubar explicitly.
func Menubar(items []MenubarItem, choose func(string)) ui.Element {
	return InWindowMenubar(items, choose)
}

// Popover is the first-version window-bounded popover.
// Deprecated: use desktop.Popover, desktop.NativePopover or InWindowPopover.
// Independent windows require a callback receiving their own *ui.Context.
func Popover(anchor ui.Element, open *ui.Signal[bool], p PopoverProps, content func()) {
	InWindowPopover(anchor, open, p, content)
}

// Tooltip is the first-version window-bounded tooltip.
// Deprecated: use InWindowTooltip to request this surface explicitly.
func Tooltip(anchor ui.Element, text string, p TooltipProps) {
	InWindowTooltip(anchor, text, p)
}

// HoverCard is the first-version window-bounded hover card.
// Deprecated: use InWindowHoverCard to request this surface explicitly.
func HoverCard(anchor ui.Element, p HoverCardProps, content func()) {
	InWindowHoverCard(anchor, p, content)
}
