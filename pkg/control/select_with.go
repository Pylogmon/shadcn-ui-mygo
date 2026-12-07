package control

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// SelectWithProps is the standard shadcn template over independent Select slots.
// ItemContent and ValueContent build non-interactive native visuals. The select
// owns listbox activation, accessible labels, focus and selected indicators.
type SelectWithProps struct {
	Root         SelectRootProps
	Trigger      SelectTriggerProps
	Content      SelectContentProps
	Placeholder  string
	ItemContent  func(Option)
	ValueContent func(SelectValueView)
}

func SelectWith(state *ui.Signal[SelectState], p SelectWithProps) ui.Element {
	var trigger ui.Element
	SelectRoot(state, p.Root, func(b *SelectScope) {
		trigger = selectTemplate(b, p)
	})
	return trigger
}

func selectTemplate(b *SelectScope, p SelectWithProps) ui.Element {
	trigger := b.Trigger(p.Trigger, func() {
		var content func(SelectValueView)
		if p.ValueContent != nil {
			content = func(v SelectValueView) { p.ValueContent(v) }
		}
		b.Value(SelectValueProps{Placeholder: p.Placeholder}, content)
	})
	b.Content(p.Content, func() {
		b.optionList("", p.ItemContent)
	})
	return trigger
}

func (b *SelectScope) optionList(label string, render func(Option)) {
	b.List(SelectListProps{Label: label}, func() {
		snapshot := ui.NewMemo(func() *[]Option {
			options := b.options.Get()
			return &options
		})
		ui.DynamicOn(snapshot.Get, func(current *[]Option) {
			options := *current
			active, previous := b.active.Peek(), b.rowOrder
			inList := ui.Untrack(b.panel.FocusWithin)
			b.rows, b.rowOrder = make(map[string]selectRow), nil
			for i := 0; i < len(options); {
				if options[i].Separator {
					b.Separator()
					i++
					continue
				}
				start, group := i, options[i].Group
				for i < len(options) && !options[i].Separator && options[i].Group == group {
					i++
				}
				build := func() {
					for _, option := range options[start:i] {
						var content func()
						if render != nil {
							content = func() { render(option) }
						}
						b.Item(option.Value, SelectItemProps{}, content)
					}
				}
				if group == "" {
					build()
				} else {
					b.Group(group, build)
				}
			}
			b.optionPositions()
			if inList {
				row := b.rows[active.Value]
				if active.Valid && row.element.Valid() && b.available(row.option) {
					b.focus(active, true)
				} else {
					b.reconcilingRows = true
					list := b.list
					b.ctx.Post(func() {
						b.reconcilingRows = false
						if b.list == list && list.Valid() && b.model.Peek().Open && b.active.Peek() == active {
							b.restoreOptionFocus(active, previous)
						}
					})
				}
			}
		})
	})
	b.ScrollUpButton()
	b.ScrollDownButton()
}

func (b *SelectScope) restoreOptionFocus(active SelectSelection, previous []string) {
	if active.Valid && b.rows[active.Value].element.Valid() && b.available(b.rows[active.Value].option) {
		b.focus(active, true)
		return
	}
	start := min(max(0, slices.Index(previous, active.Value)), max(0, len(b.rowOrder)-1))
	for i := range len(b.rowOrder) {
		key := b.rowOrder[(start+i)%len(b.rowOrder)]
		if b.available(b.rows[key].option) {
			b.focus(SelectSelection{key, true}, true)
			return
		}
	}
	b.focus(SelectSelection{}, false)
}

// MultiSelect is a no-editor, multiple-selection listbox using the same native
// slots as SelectWith. Selections stay open and toggle without editing a query.
// NativeSelect remains the operating system's single-selection menu adapter.

func MultiSelect(selected *ui.Signal[[]string], p SelectProps) ui.Element {
	if selected == nil {
		panic("control.MultiSelect: selected is required")
	}
	state := NewSelectState(SelectState{Values: selected.Peek()})
	ui.WatchFunc(selected.Get, func(values, _ []string) {
		next := state.Peek()
		next.Values = values
		state.Set(next)
	}, slices.Equal)
	return SelectWith(state, SelectWithProps{
		Root: SelectRootProps{Options: p.Options, OptionsSource: p.OptionsSource, Multiple: true, Disabled: p.Disabled, DisabledSource: p.DisabledSource, SkipDisabled: true,
			OnValuesChange: func(values []string, _ *SelectChange) { selected.Set(slices.Clone(values)) }},
		Trigger: SelectTriggerProps{Label: p.Label, Size: p.Size, FontSize: p.FontSize, FontSizeSource: p.FontSizeSource, Invalid: p.Invalid},
		Content: p.Content, Placeholder: p.Placeholder, ItemContent: p.ItemContent, ValueContent: p.ValuesContent,
	})
}
