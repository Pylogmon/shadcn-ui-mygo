package overlay

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// MenuItem supports nested submenus, checkbox items and radio selections.
// Key identifies the result; Shortcut is display text rather than a key binding.
type MenuItem struct {
	Key, Label, Shortcut string
	Icon                 *ui.SVG
	// NativeIcon is a reusable platform image made by mygo.NewMenuIconSVG.
	NativeIcon                       ui.MenuIcon
	Disabled, Destructive, Separator bool
	Group                            string
	// Inset increases logical-start padding from 8 to 32 pixels. GroupInset
	// applies independently to the group caption introduced by this item.
	// Native system menus ignore both visual-only flags.
	Inset, GroupInset bool
	// CloseOnSelect overrides the styled desktop menu default: actions close,
	// checkboxes and radio items stay open. KeepOpenOnSelect still takes priority.
	// Native menus and legacy InWindow menus retain MyGo selection tracking.
	CloseOnSelect *bool
	Checked       *ui.Signal[bool]
	Radio         bool
	Selected      bool
	Children      []MenuItem
	// SubmenuWidth sets the styled Children panel width in DIPs. Positive
	// values override the component's default width for this child panel.
	// Values must be finite. Native system menus ignore this visual setting.
	SubmenuWidth float32
}

type MenuProps struct {
	Items []MenuItem
	// ItemsSource supplies the menu items when the menu opens.
	ItemsSource func() []MenuItem
	Width       float32
	OnChoose    func(string)
}

func menuPanel(panel ui.Element, width float32) {
	profile := theme.MenuOf().ForScene()
	look := popupstyle.MenuOf(profile.Tokens.Style)
	panel.Style(style.Direction(style.Vertical), style.Padding(look.PanelPadding), style.Gap(0), style.FontSize(14), motion.Menu())
	look.Surface(panel, profile, profile.Backdrop() == theme.MenuOpaque)
	if width <= 0 {
		width = 192
	}
	panel.Style(style.MinWidth(width))
}

// InWindowDropdownMenu opens on pointer press or Enter, Space, Up and Down. The menu
// supports typeahead, disabled-item skipping, nested arrows and Escape.
func InWindowDropdownMenu(open *ui.Signal[bool], p MenuProps, trigger func(ui.Element)) ui.Element {
	validateMenuWidths(p)
	m := ui.MenuBase(open)
	if trigger != nil {
		trigger(m.Trigger)
	} else {
		button(m.Trigger, "Open menu", false)
	}
	buildMenu(m, func() []MenuItem { return menuItemsSource(p) }, p.Width, p.Width, p.OnChoose)
	return m.Trigger
}

func InWindowContextMenu(target ui.Element, p MenuProps) {
	validateMenuWidths(p)
	m := ui.ContextMenuBase(target, ui.NewSignal(false))
	buildMenu(m, func() []MenuItem { return menuItemsSource(p) }, p.Width, p.Width, p.OnChoose)
}

func buildMenu(m *ui.MenuParts, items func() []MenuItem, width, fallbackWidth float32, choose func(string)) {
	m.Popup(func(panel ui.Element) {
		current := items()
		validateMenuWidths(MenuProps{Items: current, Width: width})
		menuPanel(panel, width)
		panel.Children(func() {
			profile := theme.MenuOf().ForScene()
			ui.Themed(profile.Theme()).Style(style.Background(style.Transparent), style.Width(style.Fill)).
				Children(func() { menuItems(m, current, fallbackWidth, choose) })
		})
	})
}

func menuItems(m *ui.MenuParts, items []MenuItem, width float32, choose func(string)) {
	c := ui.Current()
	profile := theme.MenuOf()
	t := &profile.Tokens
	look := popupstyle.MenuOf(t.Style)
	group := ""
	for i, it := range items {
		if it.Separator {
			m.Separator().Key(i).Style(style.Height(1), style.Margin(4, -4), style.Background(profile.Separator()))
			continue
		}
		if it.Group != group && it.Group != "" {
			caption := ui.Text(it.Group).Style(style.Padding(6, 8), style.FontSize(12), style.FontWeight(500), style.TextColor(t.MutedForeground))
			if it.GroupInset {
				caption.Style(style.PaddingStart(32))
			}
		}
		group = it.Group
		var row ui.Element
		check := it.Checked
		switch {
		case len(it.Children) > 0:
			sub := m.Submenu()
			row = sub.Trigger
			panelWidth := width
			if it.SubmenuWidth > 0 {
				panelWidth = it.SubmenuWidth
			}
			buildMenu(sub, func() []MenuItem { return it.Children }, panelWidth, width, choose)
		case check != nil:
			row = m.CheckItem(check)
		case it.Radio:
			check = ui.NewSignal(it.Selected)
			row = m.RadioItem(check, true)
		default:
			row = m.Item()
		}
		row.Key(i).Label(it.Label).Disabled(it.Disabled).
			Style(style.MinHeight(32), style.Padding(look.RowY, look.RowX), style.Gap(look.RowGap), style.Radius(t.Radius*look.RowRadius), style.FontSize(14))
		if len(it.Children) == 0 && choose != nil {
			row.OnClick(func() { choose(it.Key) })
		}
		if it.CloseOnSelect != nil && !*it.CloseOnSelect {
			row.KeepOpen()
		}
		if it.Inset {
			row.Style(style.PaddingStart(32))
		}
		if check != nil {
			row.Style(style.PaddingEnd(32))
		}
		if profile.Animated() {
			motion.ApplyTransition(row)
		}
		fg := t.PopoverForeground
		if it.Destructive {
			fg = t.Destructive
			if profile.Translucent() {
				fg = t.AccentForeground
			}
		}
		bg, highlight := profile.Highlight(it.Destructive)
		row.Style(style.TextColor(fg), style.Focused(style.Background(bg), style.TextColor(highlight)))
		if it.Disabled {
			row.DimDisabled(false).Style(style.Opacity(.5))
		}
		row.Children(func() {
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(style.Width(16), style.Height(16)).AccessHidden(true)
			}
			if check != nil {
				ui.Show(check, func() {
					indicator.Check().Style(style.Position(style.Absolute), style.InsetEnd(look.RowX), style.Top(style.Percent(50)),
						style.Y(-8), style.Width(16), style.Height(16)).AccessHidden(true)
				})
			}
			ui.Text(it.Label).Style(style.Grow(1), style.SingleLine(true))
			if it.Shortcut != "" {
				shortcutColor := t.MutedForeground
				if it.Destructive && profile.Translucent() {
					shortcutColor = t.AccentForeground
				}
				ui.Text(it.Shortcut).Style(style.FontSize(12), style.TextColor(shortcutColor))
			}
			if len(it.Children) > 0 {
				angle := float32(-90)
				if c.Direction() == ui.RightToLeft {
					angle = 90
				}
				indicator.ChevronDown().Style(style.Rotate(angle))
			}
		})
	}
}

func validateMenuWidths(p MenuProps) {
	var finiteItems func([]MenuItem) bool
	finiteItems = func(items []MenuItem) bool {
		for _, item := range items {
			if math.IsNaN(float64(item.SubmenuWidth)) || math.IsInf(float64(item.SubmenuWidth), 0) || !finiteItems(item.Children) {
				return false
			}
		}
		return true
	}
	if math.IsNaN(float64(p.Width)) || math.IsInf(float64(p.Width), 0) || !finiteItems(p.Items) {
		panic("overlay: styled menu dimensions must be finite")
	}
}

type MenubarItem struct {
	Key      string
	Label    string
	Items    []MenuItem
	Disabled bool
	// Width overrides the styled popup panel width for this top-level menu.
	// Nonpositive values inherit MenubarProps.Width (or the legacy default).
	// Native system menus retain their operating system's width.
	Width float32
}

// InWindowMenubar is a horizontal focus group of native menu triggers.
func InWindowMenubar(items []MenubarItem, choose func(string)) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	root := ui.Row().Style(style.Gap(2), style.Padding(3), style.Radius(t.Radius), style.BorderWidth(1),
		style.BorderColor(t.Border), style.Background(t.Background)).FocusGroup(ui.Horizontal).Role(ui.RoleMenuBar).Label("Menu bar")
	open := make([]*ui.Signal[bool], len(items))
	for i := range open {
		open[i] = ui.NewSignal(false)
	}
	return root.Children(func() {
		for i, item := range items {
			width := item.Width
			if !finitePopupOffset(width) {
				width = 0
			}
			InWindowDropdownMenu(open[i], MenuProps{Items: item.Items, Width: width, OnChoose: choose}, func(trigger ui.Element) {
				button(trigger.Disabled(item.Disabled), item.Label, false).Key(i).
					Style(style.BorderWidth(0), style.Height(28), style.When(open[i], style.Background(t.Accent))).
					OnHover(func(hover bool) {
						if !hover || item.Disabled {
							return
						}
						for j, state := range open {
							if j != i && state.Peek() {
								state.Set(false)
								open[i].Set(true)
							}
						}
					})
			})
		}
	})
}
