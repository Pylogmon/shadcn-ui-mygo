package control

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SelectProps struct {
	Options            []Option
	Placeholder, Label string
	Size               Size
	// FontSize overrides both trigger and styled option text in unscaled DIPs.
	// NativeSelect's OS-owned popup keeps the system's typography.
	FontSize          float32
	Disabled, Invalid bool
	// OnChange runs once for a different user-selected value, after storage is
	// updated. desktop.Select calls it directly in the independent child UI
	// event; Changed remains available on the next parent build.
	OnChange func(string)
	// ItemContent customizes option content without replacing native option
	// behavior or its accessible text label.
	ItemContent func(*ui.Context, Option)
	// TriggerContent draws the selected option. NativeSelect keeps the option's
	// accessible value and uses it as the name when no label is supplied.
	TriggerContent func(*ui.Context, Option)
	// Content configures styled listbox placement. NativeSelect uses OS placement.
	Content SelectContentProps
	// ValuesContent renders the multiple convenience trigger.
	ValuesContent func(*ui.Context, SelectValueView)
}

// Select is the original single-string convenience API over SelectRoot. The
// native trigger reports Changed when its bound identity changes. NativeSelect
// remains the separate operating-system menu route.
func Select(c *ui.Context, selected *string, p SelectProps) ui.Element {
	if selected == nil {
		panic("control.Select: selected is required")
	}
	before := *selected
	state := SelectState{Value: SelectSelection{Value: *selected}}
	for _, o := range p.Options {
		if !o.Separator && o.Value == *selected {
			state.Value.Valid = true
			break
		}
	}
	var trigger ui.Element
	selectRoot(c, nil, &state, SelectRootProps{Options: p.Options, Disabled: p.Disabled}, true, true, func(b *SelectScope) {
		var valueContent func(*ui.Context, SelectValueView)
		if p.TriggerContent != nil && state.Value.Valid {
			valueContent = func(child *ui.Context, v SelectValueView) {
				for _, o := range p.Options {
					if !o.Separator && o.Value == v.Value.Value {
						p.TriggerContent(child, o)
						break
					}
				}
			}
		}
		trigger = selectTemplate(c, b, SelectWithProps{
			Trigger: SelectTriggerProps{Label: p.Label, Size: p.Size, FontSize: p.FontSize, Invalid: p.Invalid},
			Content: p.Content, Placeholder: p.Placeholder, ItemContent: p.ItemContent, ValueContent: valueContent,
		})
	})
	if state.Value.Valid {
		*selected = state.Value.Value
	}
	if *selected != before && p.OnChange != nil {
		p.OnChange(*selected)
	}
	return trigger
}

// NativeSelectOptGroup returns a copy of options with a shared system menu
// heading. Disabling the group disables every option without changing its value.
func NativeSelectOptGroup(label string, disabled bool, options ...Option) []Option {
	group := slices.Clone(options)
	for i := range group {
		group[i].Group = label
		group[i].Disabled = disabled || group[i].Disabled
	}
	return group
}

// NativeSelect uses MyGo's system-menu adapter instead of SelectBase's in-window
// listbox. The native OS owns popup placement, keyboard navigation and painting,
// and can display beyond the parent window. It explicitly selects system menus
// for this control without changing its caller's menu policy. Native options use text, groups and
// selected marks; arbitrary ItemContent belongs to the styled Select instead.
func NativeSelect(c *ui.Context, selected *string, p SelectProps) ui.Element {
	if selected == nil {
		panic("control.NativeSelect: selected is required")
	}
	t := theme.TokensOf(c)
	profile := selectstyle.Of(t.Style)
	small := p.Size == Small
	reference := selectReferenceFont(profile, p.Size)
	padY, reserve := float32(4), float32(32)
	profile.End = 10
	switch t.Style.Normalized() {
	case theme.StyleNova, theme.StyleLyra:
		if small {
			padY = 2
		}
	case theme.StyleMira:
		profile.End, padY, reserve = 6, 2, 24
		if small {
			reference, profile.Icon = 10, 12
			profile.Line = 4.0 / 3
		}
	case theme.StyleMaia:
		profile.End = 14
	case theme.StyleRhea:
		profile.Start = 10
	case theme.StyleSera:
		profile.End, padY = 0, 8
	}
	font := theme.ControlFontSize(c, reference, p.FontSize)
	invalid := fieldInputInvalid(c, p.Invalid)
	tr := ui.ButtonBase(c).Role(ui.RoleMenuButton).Disabled(p.Disabled).DimDisabled(false).Invalid(invalid).Cursor(ui.CursorPointer)
	profile.Trigger(c, tr, small, selectExtraHeight(p.Size), font, padY, invalid)
	tr.Gap(reserve - profile.End - profile.Icon)
	if p.Disabled {
		tr.Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	label := p.Placeholder
	var chosen Option
	found := false
	for _, o := range p.Options {
		if !o.Separator && o.Value == *selected {
			label = optionLabel(o)
			chosen = o
			found = true
			break
		}
	}
	if label == "" {
		label = "Select an option"
	}
	customTrigger := found && p.TriggerContent != nil
	name := p.Label
	if name == "" && customTrigger {
		name = label
	}
	tr.Label(name).Value(label).Children(func() {
		if customTrigger {
			ui.Row(c).Grow(1).MinWidth(0).IgnoreInput(true).AccessHidden(true).Children(func() { p.TriggerContent(c, chosen) })
		} else {
			text := ui.Text(c, label).Grow(1).SingleLine()
			if !found {
				text.TextColor(t.MutedForeground)
			}
		}
		profile.Chevron(c).TextColor(t.MutedForeground)
	})
	previousPresentation := c.MenuPresentation()
	c.SetMenuPresentation(ui.SystemMenus)
	disabled := tr.IsDisabled()
	tr.Menu(func(m *ui.Menu) {
		group := ""
		for _, o := range p.Options {
			if o.Separator {
				m.Separator()
				continue
			}
			if o.Group != group {
				if o.Group != "" {
					if group != "" {
						m.Separator()
					}
					m.Item(o.Group).Disabled(true)
				}
				group = o.Group
			}
			if m.Item(optionLabel(o)).ID("option:" + o.Value).Disabled(o.Disabled || disabled).Radio(*selected == o.Value).Chosen() {
				if *selected != o.Value {
					*selected = o.Value
					tr.SetChanged()
					if p.OnChange != nil {
						p.OnChange(o.Value)
					}
				}
			}
		}
	})
	c.SetMenuPresentation(previousPresentation)
	return ButtonGroupSelectItem(c, tr, invalid)
}

func selectReferenceFont(profile selectstyle.Profile, size Size) float32 {
	if size == ExtraSmall || size == IconExtraSmall {
		return 12
	}
	return profile.Font
}

func selectExtraHeight(size Size) float32 {
	if size == DefaultSize || size == Small {
		return 0
	}
	height, _ := metrics(size)
	return height
}

type ComboboxProps struct {
	Options                       []Option
	Placeholder, Label, EmptyText string
	Disabled, Invalid             bool
	ItemContent                   func(*ui.Context, Option)
}

// Combobox supports free text and filtered value/label suggestions. A chosen option writes its Value.
func Combobox(c *ui.Context, value *string, p ComboboxProps) ui.Element {
	profile := theme.TokensOf(c).Style.Normalized()
	style := comboStyleOf(profile)
	parts := ui.ComboboxBase(c, value)
	input := applyInputStyle(c, parts.Input, InputProps{Placeholder: p.Placeholder, Label: p.Label, Disabled: p.Disabled, Invalid: p.Invalid}, profile, false, true).AutoComplete(ui.AutoCompleteList)
	composition := ui.Local(input, "combobox-composition", func() comboboxComposition { return comboboxComposition{} })
	input.ObserveInput(composition.observe)
	composition.composing = input.Composing()
	if input.IsDisabled() {
		parts.SetOpen(false)
	}
	query := strings.ToLower(strings.TrimSpace(*value))
	shown := make([]Option, 0, len(p.Options))
	for _, o := range p.Options {
		if o.Separator {
			continue
		}
		if query == "" || !parts.Filtering() || strings.Contains(strings.ToLower(o.Value+" "+o.Label), query) {
			shown = append(shown, o)
		}
	}
	parts.Popup(func(panel ui.Element) {
		menu := theme.MenuOf(c).ForScene()
		t := &menu.Tokens
		panel.MinWidth(max(style.list.MinimumWidth, input.Bounds().W)).MaxHeight(280).Padding(style.list.GroupPad).Margin(4, 0, 0, 0).Transition(motion.Menu(c))
		style.list.Panel(c, panel, menu, true)
		panel.Children(func() {
			ui.Themed(c, menu.Theme()).Background(ui.Transparent).FillWidth().Children(func() {
				ui.Scroll(c).MaxHeight(272).FillWidth().Children(func() {
					if len(shown) == 0 {
						empty := p.EmptyText
						if empty == "" {
							empty = "No results found."
						}
						ui.Text(c, empty).FontSize(style.editorFont(c, DefaultSize)).Padding(12).TextColor(t.MutedForeground)
					}
					group := ""
					for _, o := range shown {
						if o.Group != "" && o.Group != group {
							group = o.Group
							style.list.Caption(c, group, style.editorFont(c, DefaultSize), t.MutedForeground)
						}
						var item ui.Element
						if o.Disabled {
							item = ui.Row(c.Key(choiceOptionKey{value: o.Value})).Role(ui.RoleListItem).Disabled(true)
						} else {
							item = parts.Item(o.Value)
						}
						item.Padding(style.list.RowY, style.list.RowStart).MinHeight(style.list.RowHeight).
							Radius(t.Radius * style.list.RowRadius).AlignSelf(ui.Stretch).FontSize(style.editorFont(c, DefaultSize)).
							LineHeight(style.list.Line).FontWeight(style.list.RowWeight).Label(optionLabel(o))
						if item.Highlighted() {
							bg, fg := menu.Highlight(false)
							item.Background(bg).TextColor(fg)
						}
						if o.Disabled {
							item.Opacity(.5)
						}
						item.Children(func() {
							if p.ItemContent != nil {
								p.ItemContent(c, o)
							} else {
								ui.Text(c, optionLabel(o)).SingleLine()
							}
						})
					}
				})
			})
		})
	})
	if choice, ok := parts.Chosen(); ok && !input.IsDisabled() && !composition.suppressChoice {
		for _, o := range p.Options {
			if !o.Separator && !o.Disabled && o.Value == choice && *value != choice {
				*value = choice
				input.SetChanged()
				break
			}
		}
	}
	return input
}

func optionSeparator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Margin(4, 0).Background(theme.MenuOf(c).Separator()).AccessHidden(true)
}
func optionGroup(c *ui.Context, label string) {
	ui.Text(c, label).Padding(6, 8).FontSize(12).FontWeight(500).TextColor(theme.TokensOf(c).MutedForeground)
}

type MultiComboboxProps struct {
	Options                       []Option
	Label, Placeholder, EmptyText string
	Disabled, Invalid             bool
	// MaxSelected limits new choices; zero has no limit. Existing values stay
	// caller-owned even if an option is removed from the suggestion collection.
	MaxSelected int
	ItemContent func(*ui.Context, Option)
}

// MultiCombobox combines caller-owned stable option values with an independent
// search query. Selected values have keyboard-focusable remove buttons; native
// combo-box semantics retain arrow navigation, IME and clipboard editing.
func MultiCombobox(c *ui.Context, selected *[]string, query *string, p MultiComboboxProps) ui.Element {
	root := ui.Column(c).FillWidth().Gap(6)
	var input ui.Element
	handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
	refocus := false
	root.Children(func() {
		if len(*selected) > 0 {
			ui.Row(c).Wrap().Gap(4).Children(func() {
				for _, value := range slices.Clone(*selected) {
					label := value
					for _, o := range p.Options {
						if !o.Separator && o.Value == value {
							label = optionLabel(o)
							break
						}
					}
					if Button(c.Key(choiceOptionKey{value: value}), label+" ×", ButtonProps{Variant: Secondary, Size: ExtraSmall, Label: "Remove " + label, Disabled: p.Disabled}).Clicked() {
						*selected = slices.DeleteFunc(*selected, func(v string) bool { return v == value })
						refocus = true
					}
				}
			})
		}
		parts := ui.ComboboxBase(c.Key("search"), query)
		input = styleInput(c, parts.Input, InputProps{Placeholder: p.Placeholder, Label: p.Label, Disabled: p.Disabled, Invalid: p.Invalid}).Bind(handle).FillWidth().AutoComplete(ui.AutoCompleteList)
		if refocus {
			input.Focus()
		}
		composition := ui.Local(input, "combobox-composition", func() comboboxComposition { return comboboxComposition{} })
		if input.IsDisabled() {
			parts.SetOpen(false)
		}
		composition.composing = input.Composing()
		input.ObserveInput(func(ev ui.InputEvent) {
			composition.observe(ev)
			if !p.Disabled && !composition.composing && ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyBackspace && *query == "" && len(*selected) > 0 {
				*selected = (*selected)[:len(*selected)-1]
			}
		})
		q := strings.ToLower(strings.TrimSpace(*query))
		shown := make([]Option, 0, len(p.Options))
		for _, o := range p.Options {
			if o.Separator || slices.Contains(*selected, o.Value) {
				continue
			}
			if q == "" || !parts.Filtering() || strings.Contains(strings.ToLower(o.Value+" "+o.Label), q) {
				shown = append(shown, o)
			}
		}
		parts.Popup(func(panel ui.Element) {
			menu := theme.MenuOf(c).ForScene()
			t := &menu.Tokens
			panel.MinWidth(max(float32(160), input.Bounds().W)).MaxHeight(280).Padding(4).Margin(4, 0, 0, 0).Radius(t.RadiusMD()).Border(1, t.Border).Background(t.Popover).TextColor(t.PopoverForeground).Transition(motion.Menu(c))
			menu.Surface(c, panel)
			panel.Children(func() {
				ui.Themed(c, menu.Theme()).Background(ui.Transparent).FillWidth().Children(func() {
					ui.Scroll(c).FillWidth().MaxHeight(272).Children(func() {
						if len(shown) == 0 {
							empty := p.EmptyText
							if empty == "" {
								empty = "No results found."
							}
							ui.Text(c, empty).Padding(12).FontSize(14).TextColor(t.MutedForeground)
						}
						group := ""
						for _, o := range shown {
							if o.Group != "" && o.Group != group {
								group = o.Group
								optionGroup(c, group)
							}
							disabled := o.Disabled || p.MaxSelected > 0 && len(*selected) >= p.MaxSelected
							var item ui.Element
							if disabled {
								item = ui.Row(c.Key(choiceOptionKey{value: o.Value})).Role(ui.RoleListItem).Disabled(true)
							} else {
								item = parts.Item(o.Value)
							}
							item.Label(optionLabel(o)).Padding(6, 8).MinHeight(32).Radius(t.RadiusSM()).AlignSelf(ui.Stretch).FontSize(14)
							if item.Highlighted() {
								bg, fg := menu.Highlight(false)
								item.Background(bg).TextColor(fg)
							}
							if disabled {
								item.Opacity(.5)
							}
							item.Children(func() {
								if p.ItemContent != nil {
									p.ItemContent(c, o)
								} else {
									ui.Text(c, optionLabel(o))
								}
							})
						}
					})
				})
			})
		})
		if value, ok := parts.Chosen(); ok && !input.IsDisabled() && !composition.suppressChoice && !slices.Contains(*selected, value) && (p.MaxSelected <= 0 || len(*selected) < p.MaxSelected) {
			for _, o := range p.Options {
				if !o.Separator && !o.Disabled && o.Value == value {
					*selected = append(*selected, value)
					*query = ""
					parts.SetOpen(true)
					break
				}
			}
		}
	})

	return root
}
