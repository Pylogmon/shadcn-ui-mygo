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
	// Inset increases logical-start padding using the current style preset.
	// GroupInset applies independently to the group caption for this item.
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
		source := theme.MenuReader()
		readMenu := func() theme.MenuSnapshot { return source().ForScene() }
		if width <= 0 {
			width = 192
		}
		panel.Style(style.Direction(style.Vertical), style.Gap(0), style.MinWidth(width), motion.Menu(),
			style.Padding(func() float32 { return popupstyle.MenuOf(readMenu().Tokens.Style).PanelPadding }))
		popupstyle.MenuSurface(panel, readMenu, true)
		panel.Children(func() {
			ui.Themed(func() *ui.Theme { return popupstyle.MenuTheme(readMenu) }).
				Style(style.Background(style.Transparent), style.Width(style.Fill)).
				Children(func() { menuItems(m, current, fallbackWidth, choose) })
		})
	})
}

func menuItems(m *ui.MenuParts, items []MenuItem, width float32, choose func(string)) {
	c := ui.Current()
	locale := c.Locale()
	readMenu := theme.MenuReader()
	look := func() popupstyle.MenuStyle { return popupstyle.MenuOf(readMenu().Tokens.Style) }
	fontSize := theme.ControlFontSizeReader()
	font := func() float32 { return fontSize(look().RowFont, 0) }
	inset := func() float32 { return look().Inset }
	group := ""
	for i, it := range items {
		if it.Separator {
			m.Separator().Key(i).Style(style.Height(1), style.NoShrink(true),
				style.Dynamic(func() style.Attr { return look().SeparatorMargin() }),
				style.Background(func() style.Color { return readMenu().Separator() }))
			continue
		}
		if it.Group != group && it.Group != "" {
			group = it.Group
			title := func() string {
				return popupstyle.MenuText(it.Group, look().UppercaseCaption, locale)
			}
			caption := ui.Text(title).Label(it.Group).Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
				return look().CaptionAttrs(font(), readMenu().Tokens)
			}))
			if it.GroupInset {
				caption.Style(style.PaddingStart(inset))
			}
		}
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
			Style(style.Height(func() float32 { return look().RowHeight(font()) }), style.NoShrink(true), style.Align(style.Center),
				style.Dynamic(func() style.Attr { return look().RowAttrs(readMenu().Tokens.Radius, font()) }))
		if len(it.Children) == 0 && choose != nil {
			row.OnClick(func() { choose(it.Key) })
		}
		if it.CloseOnSelect != nil && !*it.CloseOnSelect {
			row.KeepOpen()
		}
		if it.Inset {
			row.Style(style.PaddingStart(inset))
		}
		if check != nil {
			row.Style(style.PaddingEnd(inset))
		}
		if ui.Untrack(readMenu).Animated() {
			motion.ApplyTransition(row)
		}
		row.Style(style.Dynamic(func() style.Attr {
			menu := readMenu()
			bg, highlight := menu.Highlight(it.Destructive)
			return style.Of(style.TextColor(popupstyle.MenuForeground(menu, it.Destructive)),
				style.Focused(style.Background(bg), style.TextColor(highlight)))
		}))
		if it.Disabled {
			row.DimDisabled(false).Style(style.Opacity(.5))
		}
		row.Children(func() {
			const iconSize = popupstyle.MenuIconSize
			if it.Icon != nil {
				ui.Icon(it.Icon).Style(style.Width(iconSize), style.Height(iconSize)).AccessHidden(true)
			}
			if check != nil {
				ui.Show(check, func() {
					indicator.Check().Style(style.Position(style.Absolute), style.InsetEnd(func() float32 { return look().RowX }), style.Top(style.Percent(50)),
						style.Y(-iconSize/2), style.Width(iconSize), style.Height(iconSize)).AccessHidden(true)
				})
			}
			text := func() string {
				return popupstyle.MenuText(it.Label, look().UppercaseRow, locale)
			}
			ui.Text(text).Label(it.Label).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.LetterSpacing(func() float32 {
				return popupstyle.MenuLetterSpacing(font(), look().UppercaseRow)
			}))
			if it.Shortcut != "" {
				ui.Text(it.Shortcut).Style(style.Dynamic(func() style.Attr {
					menu := readMenu()
					color := menu.Tokens.MutedForeground
					if it.Destructive && menu.Translucent() {
						color = menu.Tokens.AccentForeground
					}
					size := font() * 12 / look().RowFont
					return style.Of(style.FontSize(size), style.TextColor(color), style.LetterSpacing(size*.1))
				}))
			}
			if len(it.Children) > 0 {
				indicator.ChevronDown().Style(style.Rotate(func() float32 {
					if c.Direction() == ui.RightToLeft {
						return 90
					}
					return -90
				}))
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
