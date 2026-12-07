package desktop

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

// Select opens a single-selection listbox in a separate styled window.
func Select(host *Host, key string, selected *ui.Signal[string], p control.SelectProps) (ui.Element, error) {
	if selected == nil {
		panic("desktop.Select: selected signal is required")
	}
	parent := ui.Current()
	options := p.OptionsSource
	if options == nil {
		options = func() []control.Option { return p.Options }
	}
	option := func(value string) control.SelectSelection {
		valid := slices.ContainsFunc(options(), func(o control.Option) bool { return !o.Separator && o.Value == value })
		return control.SelectSelection{Value: value, Valid: valid}
	}
	initial := ui.Untrack(func() control.SelectSelection { return option(selected.Peek()) })
	model := control.NewSelectState(control.SelectState{Value: initial})
	ui.Watch(func() control.SelectSelection { return option(selected.Get()) }, func(value, _ control.SelectSelection) {
		model.Update(func(state control.SelectState) control.SelectState {
			state.Value = value
			return state
		})
	})
	var anchor ui.Element
	var valueContent func(control.SelectValueView)
	if p.TriggerContent != nil {
		valueContent = func(value control.SelectValueView) {
			for _, o := range value.Options {
				if value.Value.Valid && !o.Separator && o.Value == value.Value.Value {
					p.TriggerContent(o)
					return
				}
			}
			label := p.Placeholder
			if label == "" {
				label = "Select an option"
			}
			ui.Text(label).Style(style.SingleLine(true))
		}
	}
	var err error
	anchor, err = SelectWith(host, key, model, SelectWithProps{ListFontSize: p.Content.FontSize, Popup: PopoverProps{OnError: p.OnOpenError}}, func() SelectViewProps {
		return SelectViewProps{
			Root: control.SelectRootProps{Options: p.Options, OptionsSource: p.OptionsSource, Disabled: p.Disabled, DisabledSource: p.DisabledSource, OnValueChange: func(value control.SelectSelection, event *control.SelectChange) {
				if value.Valid && value.Value != selected.Peek() {
					selected.Set(value.Value)
					if p.OnChange != nil {
						p.OnChange(value.Value)
					}
					parent.Post(func() {
						if anchor.Valid() {
							anchor.SetChanged()
						}
					})
				}
				event.Cancel()
			}},
			Trigger:     control.SelectTriggerProps{Label: p.Label, Size: p.Size, FontSize: p.FontSize, FontSizeSource: p.FontSizeSource, Invalid: p.Invalid},
			Placeholder: p.Placeholder, ItemContent: p.ItemContent, ValueContent: valueContent,
		}
	})
	return anchor, err
}

// NativeSelect uses the operating system menu.
func NativeSelect(selected *ui.Signal[string], p control.SelectProps) ui.Element {
	return control.NativeSelect(selected, p)
}
