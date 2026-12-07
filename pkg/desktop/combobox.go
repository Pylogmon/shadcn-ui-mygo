package desktop

import (
	"errors"
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// ComboboxView reads application state for each window's retained combobox.
// Use signals to change the collection, its options and event callbacks.
// Build window-specific elements in ComboboxSlots.
type ComboboxView[T any] func() control.ComboboxRootProps[T]

// ComboboxSlots supplies optional current-window rendering. Value runs in the
// parent. Popup runs inside the child panel and can compose any ComboboxScope
// slots there, including a tracked virtual list. Use the supplied search
// defaults when creating an Input, and return its parts for SearchHandle.
type ComboboxSlots[T any] struct {
	Value func(control.ComboboxValueView[T])
	Popup func(*control.ComboboxScope[T], control.ComboboxInputProps) control.ComboboxInputParts
}

type ComboboxProps struct {
	Label, Placeholder, SearchPlaceholder, EmptyText string
	Size                                             control.Size
	Invalid, ShowClear                               bool
	Button                                           control.ButtonProps
	// Popup configures the independently hosted content surface.
	Popup        PopoverProps
	SearchHandle *ui.Element
	// OnTab runs in the next current parent build after accepting the close.
	// MyGo has no cross-window Tab-forward operation; focus an adjacent public
	// Handle here. Without it, Tab returns to the trigger, as ordinary dismissal.
	OnTab func(backward bool)
}

// Combobox opens an editable, shadcn-styled popup in an independent Flyout.
// State is application-owned; selected typed values are updated in the child
// event, while the parent trigger reports Changed once on its next build.
func Combobox[T any](h *Host, key string, state *ui.Signal[control.ComboboxState[T]], p ComboboxProps, view ComboboxView[T]) (ui.Element, error) {
	return hostedCombobox(h, key, state, p, view, ComboboxSlots[T]{}, false)
}

// NativeCombobox uses an independent plain Flyout with the child's platform
// theme and native base controls. It is not an operating-system ComboBox or
// static OS menu. Standard MyGo Flyouts can intercept an outside dismissal,
// allowing the current OnOpenChange handler to cancel without losing the editor.
func NativeCombobox[T any](h *Host, key string, state *ui.Signal[control.ComboboxState[T]], p ComboboxProps, view ComboboxView[T]) (ui.Element, error) {
	return hostedCombobox(h, key, state, p, view, ComboboxSlots[T]{}, true)
}

// ComboboxWith composes a styled independent Combobox with optional slots.
func ComboboxWith[T any](h *Host, key string, state *ui.Signal[control.ComboboxState[T]], p ComboboxProps, view ComboboxView[T], slots ComboboxSlots[T]) (ui.Element, error) {
	return hostedCombobox(h, key, state, p, view, slots, false)
}

// NativeComboboxWith composes the same slots with the child platform theme.
func NativeComboboxWith[T any](h *Host, key string, state *ui.Signal[control.ComboboxState[T]], p ComboboxProps, view ComboboxView[T], slots ComboboxSlots[T]) (ui.Element, error) {
	return hostedCombobox(h, key, state, p, view, slots, true)
}

func hostedCombobox[T any](host *Host, key string, state *ui.Signal[control.ComboboxState[T]], p ComboboxProps, view ComboboxView[T], slots ComboboxSlots[T], native bool) (ui.Element, error) {
	c := ui.Current()
	if key == "" || state == nil || view == nil {
		return ui.Element{}, errors.New("desktop: Combobox needs a key, state signal and view")
	}
	host = resolveHost(host)
	config := ui.NewMemoFunc(view, nil)
	openKey := ui.KeyUnknown
	parentConfig := func() control.ComboboxRootProps[T] {
		props := config.Get()
		requestOpen := props.OnOpenChange
		props.OnOpenChange = func(open bool, event *control.ComboboxChange) {
			if requestOpen != nil {
				requestOpen(open, event)
			}
			if open && !event.Canceled() {
				openKey = event.OpenKey()
			}
		}
		props.OnOpenChangeComplete = nil
		return props
	}
	var anchor ui.Element
	var setupErr error
	control.ComboboxRootFrom(state, parentConfig, func(scope *control.ComboboxScope[T]) {
		button := p.Button
		button.Size, button.Invalid = p.Size, p.Invalid
		if button.Variant == control.Default {
			button.Variant = control.Outline
		}
		trigger := control.ComboboxTriggerProps{Label: p.Label, Button: button}
		if native {
			trigger.Render = func() ui.Element { return ui.Button("").Invalid(p.Invalid) }
		}
		anchor = scope.HostedTrigger(trigger, func() {
			placeholder := p.Placeholder
			if placeholder == "" {
				placeholder = "Select an option"
			}
			value := control.ComboboxValueProps{Placeholder: placeholder}
			if slots.Value == nil {
				scope.Value(value)
			} else {
				scope.Value(value, slots.Value)
			}
		}).Style(style.Width(style.Fill))
		if host == nil || host.backend == nil {
			setupErr = errors.New("desktop: Combobox needs a parent-bound Host")
			return
		}
		popup := p.Popup
		popup.Plain, popup.SystemStyle, popup.ManualTrigger = true, native, true
		popup.NonFocusable, popup.ContentRole = false, ui.RoleDialog
		if popup.Label == "" {
			popup.Label = p.Label + " popup"
		}
		if popup.Placement == "" && popup.Align == "" {
			popup.Align = PopupAlignStart
		}
		if popup.Width <= 0 {
			popup.Width = max(280, int(math.Ceil(float64(anchor.Bounds().W*c.Zoom()+28))))
		}
		if popup.Height <= 0 {
			popup.Height = 200
		}
		if popup.MaxHeight <= 0 {
			popup.MaxHeight = 288
		}
		popup.FitContent = true
		if popup.Gap == 0 {
			popup.Gap = 6
		}
		zero := float32(0)
		if popup.ContentPadding == nil {
			padding := zero
			if native {
				// Keep the platform surface visible around the search field.
				padding = 4
			}
			popup.ContentPadding = &padding
		}
		if !native {
			popup.menuMotion, popup.menuIdentity = menuMotionPopup, "combobox:"+key
		}
		open := ui.NewSignal(state.Peek().Open)
		before, dismiss, complete, onError := popup.OnBeforeDismiss, popup.OnDismiss, popup.OnOpenChangeComplete, popup.OnError
		popup.OnBeforeDismiss = func() bool { return (before == nil || before()) && scope.DismissHosted() }
		popup.OnDismiss = func() {
			if state.Peek().Open {
				scope.DismissHosted()
			}
			if dismiss != nil {
				dismiss()
			}
		}
		popup.OnError = func(err error) {
			scope.DismissHosted()
			if onError != nil {
				onError(err)
			}
		}
		var tab int
		popup.OnOpenChangeComplete = func(on bool) {
			if !on {
				scope.ResetHostedQuery()
				if tab != 0 && p.OnTab != nil {
					p.OnTab(tab < 0)
				}
				tab = 0
			}
			if sessionComplete := config.Peek().OnOpenChangeComplete; sessionComplete != nil {
				sessionComplete(on)
			}
			if complete != nil {
				complete(on)
			}
		}
		setupErr = host.Popover(key, anchor, open, popup, func() {
			read := func() {
				childReader := ui.NewMemoFunc(view, nil)
				childConfig := func() control.ComboboxRootProps[T] {
					child := childReader.Get()
					change := child.OnChange
					child.OnChange = func() {
						if change != nil {
							change()
						}
						c.Post(func() { anchor.SetChanged() })
					}
					child.OnOpenChangeComplete = nil
					return child
				}
				control.ComboboxRootFrom(state, childConfig, func(b *control.ComboboxScope[T]) {
					b.HostedContent(control.ComboboxHostedContentProps{Label: p.Label, Native: native, MaxHeight: float32(popup.MaxHeight),
						OpenKey: openKey, OnTab: func(backward bool) {
							if p.OnTab == nil {
								return
							}
							tab = 1
							if backward {
								tab = -1
							}
							if e := host.entries[key]; e != nil {
								e.props.NoFocusRestore = true
							}
						},
					}, func() {
						search := control.ComboboxInputProps{Label: p.Label + " search", Placeholder: p.SearchPlaceholder,
							Size: p.Size, Invalid: p.Invalid, HideTrigger: true, ShowClear: p.ShowClear}
						var input control.ComboboxInputParts
						if slots.Popup != nil {
							input = slots.Popup(b, search)
						} else {
							input = b.Input(search)
							buildHostedComboboxOptions(b, childReader.Get, p)
						}
						if p.SearchHandle != nil {
							input.Editor.Ref(p.SearchHandle)
						}
					})
				})
			}
			if native {
				theme.NativeScope().Style(style.Background(style.Transparent)).Children(read)
			} else {
				read()
			}
		})
		if setupErr != nil {
			return
		}
		anchor.HasPopup(ui.PopupListBox)
		ui.Watch(func() bool { return state.Get().Open }, func(on, _ bool) {
			if on {
				if e := host.entries[key]; e != nil {
					e.props.NoFocusRestore = p.Popup.NoFocusRestore
				}
			} else {
				openKey = ui.KeyUnknown
			}
			open.Set(on)
		})
	})
	return anchor, setupErr
}

func buildHostedComboboxOptions[T any](b *control.ComboboxScope[T], read func() control.ComboboxRootProps[T], p ComboboxProps) {
	empty := p.EmptyText
	if empty == "" {
		empty = "No items found."
	}
	b.Empty(empty)
	b.List(control.ComboboxListProps{Label: p.Label + " options"}, func() {
		type layout struct {
			grid, grouped bool
			columns       int
		}
		ui.DynamicOn(func() layout {
			root := read()
			cols := root.GridColumns
			if cols <= 0 {
				cols = 2
			}
			return layout{root.Grid, len(root.Groups) > 0, cols}
		}, func(layout layout) {
			if !layout.grid {
				if layout.grouped {
					b.Groups(nil)
				} else {
					b.Collection(nil)
				}
				return
			}
			ui.Dynamic(func() {
				root := read()
				row := 0
				addRows := func(group []T) {
					for chunk := range slices.Chunk(group, layout.columns) {
						b.Row(row, func() {
							for _, value := range chunk {
								b.Item(value, control.ComboboxItemProps{}, nil).Style(style.Width(style.Percent(100 / float32(layout.columns))))
							}
						})
						row++
					}
				}
				values := b.FilteredItems()
				if !layout.grouped {
					addRows(values)
					return
				}
				visible := make(map[string]bool, len(values))
				for _, value := range values {
					visible[root.Adapter.Key(value)] = true
				}
				for _, group := range root.Groups {
					items := slices.DeleteFunc(slices.Clone(group.Items), func(value T) bool { return !visible[root.Adapter.Key(value)] })
					if len(items) > 0 {
						b.Group(group, func() { b.Label(group.Label); addRows(items) })
					}
				}
			})
		})
	})
}
