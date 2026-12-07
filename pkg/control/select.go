package control

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SelectProps struct {
	Options            []Option
	OptionsSource      func() []Option
	Placeholder, Label string
	Size               Size
	// FontSize overrides both trigger and styled option text in unscaled DIPs.
	// NativeSelect's OS-owned popup keeps the system's typography.
	FontSize          float32
	FontSizeSource    func() float32
	Disabled, Invalid bool
	DisabledSource    func() bool
	// OnChange runs once for a different user-selected value, after storage is
	// updated. desktop.Select calls it directly in the independent child UI
	// event; Changed remains available on the next parent build.
	OnChange func(string)
	// OnOpenError reports a failure to create the desktop Select surface.
	OnOpenError func(error)
	// ItemContent customizes option content without replacing native option
	// behavior or its accessible text label.
	ItemContent func(Option)
	// TriggerContent draws the selected option. NativeSelect keeps the option's
	// accessible value and uses it as the name when no label is supplied.
	TriggerContent func(Option)
	// Content configures styled listbox placement. NativeSelect uses OS placement.
	Content SelectContentProps
	// ValuesContent renders the multiple convenience trigger.
	ValuesContent func(SelectValueView)
}

// Select binds a single option identity to a styled trigger and listbox.
func Select(selected *ui.Signal[string], p SelectProps) ui.Element {
	if selected == nil {
		panic("control.Select: selected is required")
	}
	option := func(value string) SelectSelection {
		valid := slices.ContainsFunc(p.options(), func(o Option) bool { return !o.Separator && o.Value == value })
		return SelectSelection{value, valid}
	}
	initial := ui.Untrack(func() SelectSelection { return option(selected.Peek()) })
	state := NewSelectState(SelectState{Value: initial})
	var trigger ui.Element
	ui.Watch(func() SelectSelection { return option(selected.Get()) }, func(value, _ SelectSelection) {
		current := state.Peek()
		current.Value = value
		state.Set(current)
	})
	choose := func(value SelectSelection, e *SelectChange) {
		if value.Valid && value.Value != selected.Peek() {
			selected.Set(value.Value)
			trigger.SetChanged()
			if p.OnChange != nil {
				p.OnChange(value.Value)
			}
		}
		// The caller can substitute a value in its change callback.
		e.Cancel()
	}
	var valueContent func(SelectValueView)
	if p.TriggerContent != nil {
		valueContent = func(v SelectValueView) {
			for _, o := range v.Options {
				if v.Value.Valid && !o.Separator && o.Value == v.Value.Value {
					p.TriggerContent(o)
					return
				}
			}
			label := p.Placeholder
			if label == "" {
				label = "Select an option"
			}
			ui.Text(label).Style(s.SingleLine(true))
		}
	}
	trigger = SelectWith(state, SelectWithProps{
		Root:    SelectRootProps{Options: p.Options, OptionsSource: p.OptionsSource, Disabled: p.Disabled, DisabledSource: p.DisabledSource, OnValueChange: choose, SkipDisabled: true},
		Trigger: SelectTriggerProps{Label: p.Label, Size: p.Size, FontSize: p.FontSize, FontSizeSource: p.FontSizeSource, Invalid: p.Invalid},
		Content: p.Content, Placeholder: p.Placeholder, ItemContent: p.ItemContent, ValueContent: valueContent,
	})
	return trigger
}

func (p SelectProps) options() []Option {
	if p.OptionsSource != nil {
		return p.OptionsSource()
	}
	return p.Options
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
// and can display beyond the parent window. Native options use text, groups and
// selected marks; arbitrary ItemContent belongs to the styled Select instead.
func NativeSelect(selected *ui.Signal[string], p SelectProps) ui.Element {
	if selected == nil {
		panic("control.NativeSelect: selected is required")
	}
	fontSize := theme.ControlFontSizeReader()
	tokens := theme.TokensReader()
	small := p.Size == Small
	type nativeLook struct {
		profile                      selectstyle.Profile
		reference, paddingY, reserve float32
	}
	look := ui.NewMemo(func() nativeLook {
		t := tokens()
		profile := selectstyle.Of(t.Style)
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
		return nativeLook{profile, reference, padY, reserve}
	})
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() }
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	reduced := motion.ReducedSource()
	tr := ui.ButtonBase().Role(ui.RoleMenuButton).Disabled(disabled).DimDisabled(false).Invalid(invalid).FocusRing(false).Style(
		s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			size := look.Get()
			transition := size.profile.Transition()
			animation := ui.Animate(&transition)
			if reduced() {
				animation = ui.Animate(nil)
			}
			return s.Of(size.profile.TriggerAttrs(tokens(), small, selectExtraHeight(p.Size), fontSize(size.reference, selectFontOverride(p.FontSize, p.FontSizeSource)), size.paddingY, invalid()),
				s.Gap(size.reserve-size.profile.End-size.profile.Icon), animation)
		}))
	tr.Style(s.When(disabled, s.Opacity(.5), s.Cursor(s.CursorNotAllowed)))
	chosen := func() Option {
		value := selected.Get()
		for _, o := range p.options() {
			if !o.Separator && o.Value == value {
				return o
			}
		}
		return Option{Separator: true}
	}
	label := func() string {
		if o := chosen(); !o.Separator {
			return optionLabel(o)
		}
		if p.Placeholder != "" {
			return p.Placeholder
		}
		return "Select an option"
	}
	tr.Label(func() string {
		if p.Label != "" {
			return p.Label
		}
		return label()
	}).Value(label).Children(func() {
		text := func() {
			ui.Text(label).Style(s.Grow(1), s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					if chosen().Separator {
						return s.TextColor(tokens().MutedForeground)
					}
					return s.Of()
				}))
		}
		if p.TriggerContent == nil {
			text()
		} else {
			ui.DynamicOn(chosen, func(o Option) {
				if o.Separator {
					text()
					return
				}
				ui.Row().Style(s.Grow(1), s.MinWidth(0)).IgnoreInput(true).AccessHidden(true).
					Children(func() { p.TriggerContent(o) })
			})
		}
		iconSize := func() float32 { return look.Get().profile.Icon }
		indicator.ChevronDown().Style(s.Width(iconSize), s.Height(iconSize), s.FontSize(iconSize), s.TextColor(func() s.Color { return tokens().MutedForeground }))
	})
	tr.Menu(func(m *ui.Menu) {
		group := ""
		for _, o := range p.options() {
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
			m.Item(optionLabel(o)).ID("option:" + o.Value).Disabled(o.Disabled || disabled()).
				Radio(selected.Peek() == o.Value).OnClick(func() {
				if disabled() || selected.Peek() == o.Value || !slices.ContainsFunc(p.options(), func(current Option) bool {
					return !current.Separator && current.Value == o.Value && !current.Disabled
				}) {
					return
				}
				selected.Set(o.Value)
				tr.SetChanged()
				if p.OnChange != nil {
					p.OnChange(o.Value)
				}
			})
		}
	})
	return ButtonGroupSelectItem(tr, invalid())
}

func selectFontOverride(size float32, source func() float32) float32 {
	if source != nil {
		return source()
	}
	return size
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
	DisabledSource                func() bool
	ItemContent                   func(Option)
}

// Combobox supports free text and filtered value/label suggestions. A chosen option writes its Value.
func Combobox(value *ui.Signal[string], p ComboboxProps) ui.Element {
	if value == nil {
		panic("control.Combobox: value is required")
	}
	return selectionCombobox(nil, nil, value, ComboboxWithProps{
		Options: p.Options, Placeholder: p.Placeholder, Label: p.Label, EmptyText: p.EmptyText, Disabled: p.Disabled, DisabledSource: p.DisabledSource,
		Invalid: p.Invalid, ItemContent: p.ItemContent, HideTrigger: true,
	}, false, true)
}

type MultiComboboxProps struct {
	Options                       []Option
	Label, Placeholder, EmptyText string
	Disabled, Invalid             bool
	DisabledSource                func() bool
	// MaxSelected limits new choices; zero has no limit. Existing values stay
	// caller-owned even if an option is removed from the suggestion collection.
	MaxSelected int
	ItemContent func(Option)
}

// MultiCombobox combines caller-owned stable option values with an independent
// search query. Selected values have keyboard-focusable remove buttons; native
// combo-box semantics retain arrow navigation, IME and clipboard editing.
func MultiCombobox(selected *ui.Signal[[]string], query *ui.Signal[string], p MultiComboboxProps) ui.Element {
	return MultiComboboxWith(selected, query, ComboboxWithProps{
		Options: p.Options, Label: p.Label, Placeholder: p.Placeholder, EmptyText: p.EmptyText,
		Disabled: p.Disabled, DisabledSource: p.DisabledSource, Invalid: p.Invalid, MaxSelected: p.MaxSelected, ItemContent: p.ItemContent, HideTrigger: true, AutoHighlight: true, ChipRemoveTabStop: true,
	})
}
