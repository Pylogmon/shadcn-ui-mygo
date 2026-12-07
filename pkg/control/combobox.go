package control

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// ComboboxValue distinguishes a selected empty string from no selection.
// Values are option identities; their Labels are the text shown to the user.
type ComboboxValue struct {
	Value string
	Valid bool
}

// ComboboxWithProps configures selection comboboxes with a separate query.
// Clearing a single external editor also clears its selected value, matching
// Base UI. AutoHighlight is opt-in; manual loops include the unhighlighted input.
type ComboboxWithProps struct {
	Options                       []Option
	OptionsSource                 func() []Option
	Label, Placeholder, EmptyText string
	// PopupInput uses a native button with combobox/dialog accessibility semantics
	// and places a list-autocomplete combobox editor inside its nonmodal dialog.
	PopupInput                                                bool
	InputPlaceholder                                          string
	Disabled, Invalid, ReadOnly                               bool
	DisabledSource, ReadOnlySource, HideRemoveSource          func() bool
	ChipRemoveTabStop                                         bool
	InvalidSource                                             func() bool
	ShowClear, HideTrigger, AutoHighlight, NoLoop, HideRemove bool
	Size                                                      Size
	MaxSelected                                               int
	MaxHeight                                                 float32
	// Locale controls source search collation, including case, diacritics,
	// width and ignored punctuation within fixed UTF-16 query windows. A custom
	// Filter receives the unmodified query and can search additional metadata.
	Locale         string
	Filter         func(Option, string) bool
	ItemContent    func(Option)
	TriggerContent func(Option)
	OnValueChange  func(ComboboxValue)
	OnValuesChange func([]string)
	OnInputChange  func(string)
	OnOpenChange   func(bool)
	OnSubmit       func()
}

type comboEntry struct {
	option   Option
	selected bool
}

func comboEntries(p ComboboxWithProps, q string, filtering bool, selected []string) []comboEntry {
	out := make([]comboEntry, 0, len(p.Options))
	seen := map[string]bool{}
	var filter comboLabelFilter
	if p.Filter == nil {
		q = comboTrimQuery(q)
	}
	if filtering && q != "" && p.Filter == nil {
		filter = newComboLabelFilter(q, p.Locale)
	}
	for _, o := range p.Options {
		if o.Separator {
			out = append(out, comboEntry{option: o})
			continue
		}
		if seen[o.Value] {
			continue
		}
		seen[o.Value] = true
		if filtering && q != "" {
			if p.Filter != nil {
				if !p.Filter(o, q) {
					continue
				}
			} else if !filter.contains(optionLabel(o)) {
				continue
			}
		}
		selectedItem := slices.Contains(selected, o.Value)
		if p.MaxSelected > 0 && len(selected) >= p.MaxSelected && !selectedItem {
			o.Disabled = true
		}
		out = append(out, comboEntry{o, selectedItem})
	}
	if filtering {
		// Separators are collection boundaries, not surviving results. Empty
		// groups disappear with their children; retain one rule only between
		// two remaining runs, never before/after the filtered collection.
		filtered := out[:0]
		pending := false
		for _, e := range out {
			if e.option.Separator {
				pending = len(filtered) > 0
				continue
			}
			if pending {
				filtered = append(filtered, comboEntry{option: Option{Separator: true, Disabled: true}})
				pending = false
			}
			filtered = append(filtered, e)
		}
		out = filtered
	}
	return out
}

func (b *ComboboxScope[T]) triggerTypeahead(text string) {
	now := b.ctx.Now()
	entries := b.options.Peek()
	state := b.model.Peek()
	selected := b.selectedKeys(state, entries)
	if now.Sub(b.prefixAt) >= selectTypeaheadTimeout {
		b.prefix = ""
	}
	type prefixItem struct{ key, label string }
	items := make([]prefixItem, 0, len(entries))
	// The source uses default Unicode lowercasing on the entire string,
	// including contextual final sigma and expansions such as İ → i + dot.
	lower := cases.Lower(language.Und)
	rapid := true
	for _, e := range entries {
		if e.Separator {
			continue
		}
		label := optionLabel(e)
		items = append(items, prefixItem{e.Value, lower.String(label)})
		if rapid && label != "" {
			first, width := utf8.DecodeRuneInString(label)
			if first <= 0xffff && width < len(label) {
				second, _ := utf8.DecodeRuneInString(label[width:])
				rapid = lower.String(string(first)) != lower.String(string(second))
			}
		}
	}
	{
		key := text
		fresh := b.prefix == ""
		if fresh {
			b.prefixFrom = -1
			for i, o := range items {
				if len(selected) > 0 && o.key == selected[0] {
					b.prefixFrom = i
					break
				}
			}
		}
		if rapid && b.prefix == key {
			b.prefix = ""
			b.prefixFrom = b.prefixMatch
		}
		b.prefix += key
		b.prefixAt = now
		prefix := lower.String(b.prefix)
		found := -1
		for n := range len(items) {
			i := (b.prefixFrom + 1 + n + len(items)) % len(items)
			if strings.HasPrefix(items[i].label, prefix) {
				found = i
				break
			}
		}
		if found >= 0 {
			b.prefixMatch = found
			item := b.byKey[items[found].key]
			b.setValue(ComboboxSelection[T]{item, true}, "typeahead")
		} else if key != " " {
			b.prefix = ""
		}
	}
}

func ComboboxWith(selected *ui.Signal[ComboboxValue], query *ui.Signal[string], p ComboboxWithProps) ui.Element {
	if selected == nil || query == nil {
		panic("control.ComboboxWith: selected and query are required")
	}
	return selectionCombobox(selected, nil, query, p, false, false)
}

func MultiComboboxWith(selected *ui.Signal[[]string], query *ui.Signal[string], p ComboboxWithProps) ui.Element {
	if selected == nil || query == nil {
		panic("control.MultiComboboxWith: selected and query are required")
	}
	return selectionCombobox(nil, selected, query, p, true, false)
}

func selectionCombobox(single *ui.Signal[ComboboxValue], selected *ui.Signal[[]string], query *ui.Signal[string], p ComboboxWithProps, multiple, freeText bool) ui.Element {
	options := p.OptionsSource
	if options == nil {
		options = func() []Option { return p.Options }
	}
	initialOptions := ui.Untrack(options)
	items := make([]Option, 0, len(initialOptions))
	for _, option := range initialOptions {
		if !option.Separator && !slices.ContainsFunc(items, func(o Option) bool { return o.Value == option.Value }) {
			items = append(items, option)
		}
	}
	optionFor := func(value string) Option {
		for _, option := range ui.Untrack(options) {
			if !option.Separator && option.Value == value {
				return option
			}
		}
		return Option{Value: value}
	}
	valuesFor := func(values []string) []Option {
		items := make([]Option, 0, len(values))
		for _, value := range values {
			if !slices.ContainsFunc(items, func(o Option) bool { return o.Value == value }) {
				items = append(items, optionFor(value))
			}
		}
		return items
	}
	initial := ComboboxState[Option]{Query: query.Peek()}
	if multiple {
		initial.Values = valuesFor(selected.Peek())
	} else if single != nil {
		v := single.Peek()
		initial.Value = ComboboxSelection[Option]{optionFor(v.Value), v.Valid}
	}
	state := NewComboboxState(initial)
	ui.Watch(query.Get, func(q, _ string) {
		v := state.Peek()
		v.Query = q
		state.Set(v)
	})
	ui.Watch(func() string { return state.Get().Query }, func(q, _ string) { query.Set(q) })
	root := ComboboxRootProps[Option]{
		Items: items, Adapter: ComboboxOptionAdapter(), Multiple: multiple, Disabled: p.Disabled, ReadOnly: p.ReadOnly,
		DisabledSource: p.DisabledSource, ReadOnlySource: p.ReadOnlySource,
		NoLoop: p.NoLoop, Locale: p.Locale, Filter: p.Filter, QueryControlled: freeText,
		OnOpenChange: func(open bool, _ *ComboboxChange) {
			if p.OnOpenChange != nil {
				p.OnOpenChange(open)
			}
		},
		OnQueryChange: func(q string, e *ComboboxChange) {
			query.Set(q)
			if p.OnInputChange != nil && e.Reason != "close-reset" {
				p.OnInputChange(q)
			}
			if query.Peek() != q {
				e.Cancel()
			}
		},
	}
	if p.AutoHighlight {
		root.AutoHighlight = ComboboxHighlightOnInput
	}
	switch {
	case multiple:
		ui.WatchFunc(selected.Get, func(values, _ []string) {
			next := state.Peek()
			next.Values = valuesFor(values)
			state.Set(next)
		}, slices.Equal)
		root.OnValuesChange = func(items []Option, e *ComboboxChange) {
			values := make([]string, 0, len(items))
			for _, option := range items {
				values = append(values, option.Value)
			}
			selected.Set(values)
			if p.OnValuesChange != nil {
				p.OnValuesChange(slices.Clone(values))
			}
			if !slices.Equal(selected.Peek(), values) {
				e.Cancel()
			}
		}
	case single != nil:
		ui.Watch(single.Get, func(v, _ ComboboxValue) {
			next := state.Peek()
			next.Value = ComboboxSelection[Option]{optionFor(v.Value), v.Valid}
			if !p.PopupInput && !next.Open {
				next.Query = ""
				if v.Valid {
					next.Query = optionLabel(optionFor(v.Value))
				}
			}
			state.Set(next)
		})
		root.OnValueChange = func(next ComboboxSelection[Option], e *ComboboxChange) {
			v := ComboboxValue{next.Value.Value, next.Valid}
			single.Set(v)
			if p.OnValueChange != nil {
				p.OnValueChange(v)
			}
			if single.Peek() != v {
				e.Cancel()
			}
		}
	}
	var trigger ui.Element
	ComboboxRoot(state, root, func(b *ComboboxScope[Option]) {
		b.maxSelected, b.freeText = p.MaxSelected, freeText
		b.options.Set(slices.Clone(initialOptions))
		if p.OptionsSource != nil {
			ui.WatchFunc(options, func(current, _ []Option) {
				clear(b.byKey)
				for _, option := range current {
					if _, exists := b.byKey[option.Value]; !exists && !option.Separator {
						b.byKey[option.Value] = option
					}
				}
				b.options.Set(slices.Clone(current))
				next := state.Peek()
				if key := next.Value.Value.Value; next.Value.Valid {
					if updated, exists := b.byKey[key]; exists {
						previous := optionLabel(next.Value.Value)
						next.Value.Value = updated
						if !p.PopupInput && !next.Open && next.Query == previous {
							next.Query = optionLabel(updated)
						}
					}
				}
				if len(next.Values) > 0 {
					next.Values = slices.Clone(next.Values)
					for i, previous := range next.Values {
						if updated, exists := b.byKey[previous.Value]; exists {
							next.Values[i] = updated
						}
					}
				}
				state.Set(next)
			}, slices.Equal)
		}
		input := ComboboxInputProps{Label: p.Label, Placeholder: p.Placeholder, Size: p.Size, Invalid: p.Invalid,
			InvalidSource: p.InvalidSource, ShowClear: p.ShowClear, HideTrigger: p.HideTrigger, OnSubmit: p.OnSubmit}
		switch {
		case p.PopupInput:
			trigger = b.Trigger(ComboboxTriggerProps{Label: p.Label, Button: ButtonProps{Variant: Outline, Size: p.Size, Invalid: p.Invalid, InvalidSource: p.InvalidSource}}, func() {
				b.Value(ComboboxValueProps{Placeholder: p.Placeholder}, func(v ComboboxValueView[Option]) {
					if !v.Multiple && v.Value.Valid && p.TriggerContent != nil {
						p.TriggerContent(v.Value.Value)
						return
					}
					ui.Text(b.labelText(ComboboxState[Option]{Value: v.Value, Values: v.Values}, p.Placeholder)).Style(s.SingleLine(true))
				})
			}).Style(s.Width(s.Fill))
		case multiple:
			trigger = b.Chips(ComboboxChipsProps{Label: p.Label, Invalid: p.Invalid}, func() {
				ui.For(func() []Option { return state.Get().Values }, func(o Option) string { return o.Value }, func(o Option) {
					b.Chip(o, ComboboxChipProps{HideRemove: p.HideRemove, HideRemoveSource: p.HideRemoveSource, RemoveTabStop: p.ChipRemoveTabStop}, nil)
				})
				b.ChipsInput(input)
				chevron := func() {
					if !p.HideTrigger {
						b.triggerIcon(p.Label, p.Size)
					}
				}
				if p.ShowClear {
					ui.Show(b.hasSelection, func() { b.Clear("Clear " + p.Label) }, chevron)
				} else {
					chevron()
				}
			})
		default:
			trigger = b.Input(input).Root
		}
		b.Content(ComboboxContentProps{MaxHeight: p.MaxHeight}, func() {
			if p.PopupInput {
				search := input
				search.Placeholder, search.HideTrigger = p.InputPlaceholder, true
				b.Input(search)
			}
			empty := p.EmptyText
			if empty == "" {
				empty = "No items found."
			}
			b.Empty(empty)
			b.List(ComboboxListProps{}, func() {
				ui.Dynamic(func() { b.optionRuns(b.options.Get(), p.ItemContent) })
			})
		})
	})
	return trigger
}

type comboOptionRun struct {
	index     int
	name      string
	separator bool
	keys      []string
}

func (b *ComboboxScope[T]) optionRuns(options []Option, render func(Option)) {
	runs := []comboOptionRun{}
	for _, option := range options {
		if option.Separator {
			runs = append(runs, comboOptionRun{index: len(runs), separator: true})
			continue
		}
		if i := len(runs) - 1; i >= 0 && !runs[i].separator && runs[i].name == option.Group {
			runs[i].keys = append(runs[i].keys, option.Value)
		} else {
			runs = append(runs, comboOptionRun{index: len(runs), name: option.Group, keys: []string{option.Value}})
		}
	}
	visible := ui.NewMemoFunc(func() []comboOptionRun {
		keys := make(map[string]bool)
		for _, e := range b.items.Get() {
			if !e.option.Separator {
				keys[e.option.Value] = true
			}
		}
		var out []comboOptionRun
		pending := -1
		for _, run := range runs {
			if run.separator {
				if len(out) > 0 {
					pending = run.index
				}
				continue
			}
			if !slices.ContainsFunc(run.keys, func(k string) bool { return keys[k] }) {
				continue
			}
			if pending >= 0 {
				out = append(out, runs[pending])
				pending = -1
			}
			out = append(out, run)
		}
		return out
	}, func(a, b []comboOptionRun) bool {
		return slices.EqualFunc(a, b, func(a, b comboOptionRun) bool { return a.index == b.index })
	})
	ui.For(visible, func(run comboOptionRun) int { return run.index }, func(run comboOptionRun) {
		if run.separator {
			b.Separator()
			return
		}
		rows := func() {
			ui.For(func() []Option {
				var options []Option
				for _, e := range b.items.Get() {
					if !e.option.Separator && slices.Contains(run.keys, e.option.Value) {
						options = append(options, e.option)
					}
				}
				return options
			}, func(o Option) string { return o.Value }, func(o Option) {
				content := func() {
					if render != nil {
						render(o)
					} else {
						ui.Text(optionLabel(o)).Style(s.SingleLine(true))
					}
				}
				b.Item(b.byKey[o.Value], ComboboxItemProps{}, content)
			})
		}
		if run.name == "" {
			rows()
		} else {
			ui.Column().Role(ui.RoleGroup).Label(run.name).Style(s.Width(s.Fill)).Children(func() {
				b.Label(run.name)
				rows()
			})
		}
	})
}
