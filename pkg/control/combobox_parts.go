package control

import (
	"runtime"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/typeahead"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (b *ComboboxScope[T]) popupRole() ui.Popup {
	if b.props.Grid {
		return ui.PopupGrid
	}
	return ui.PopupListBox
}

func (b *ComboboxScope[T]) Input(p ComboboxInputProps) ComboboxInputParts {
	if p.Label != "" && b.label == "" {
		b.label = p.Label
	}
	b.disabled = b.disabled || p.Addons.Disabled
	p.Invalid = p.Invalid || p.Addons.Invalid
	fieldInvalid, ownInvalid, addonInvalid := fieldInvalidSource(), p.InvalidSource, p.Addons.InvalidSource
	p.InvalidSource = func() bool {
		return fieldInvalid() || ownInvalid != nil && ownInvalid() || addonInvalid != nil && addonInvalid()
	}
	var editor ui.Element
	addons := p.Addons
	addons.Invalid = p.Invalid
	addons.InvalidSource = p.InvalidSource
	customEnd := addons.InlineEnd
	inPopup := b.inPopup
	if p.ShowClear || !p.HideTrigger && !inPopup || customEnd != nil {
		addons.InlineEnd = func() {
			toggle := func() {
				if !p.HideTrigger && !inPopup {
					b.triggerIcon(b.label, p.Size)
				}
			}
			if p.ShowClear {
				ui.Show(b.hasSelection, func() { b.Clear("Clear " + b.label) }, toggle)
			} else {
				toggle()
			}
			if customEnd != nil {
				customEnd()
			}
		}
	}
	root := InputGroup(addons, func() ui.Element {
		editor = b.makeEditor(p, false)
		return editor
	}).Disabled(b.isDisabled)
	if !b.inPopup {
		b.anchor = root
	} else if !b.native {
		// Let the popup column stretch the field within its margins.
		root.Style(s.Width(s.Auto), s.Margin(b.look.popupMargin))
	}
	if b.inPopup && b.native {
		root.Style(s.Padding(b.ctx.Theme().Space(1)))
	}
	return ComboboxInputParts{Root: root, Editor: editor, TextInput: b.editor}
}

func (b *ComboboxScope[T]) makeEditor(p ComboboxInputProps, chips bool) ui.Element {
	label := p.Label
	if label == "" {
		label = b.label
	}
	placeholder := p.Placeholder
	if placeholder == "" && b.inPopup {
		placeholder = "Search…"
	}
	inPopup := b.inPopup
	var editor *ui.TextInputElement
	if b.native {
		editor = ui.TextInput(b.query)
	} else {
		editor = ui.TextInputBase(b.query)
	}
	b.editor = editor
	editor.Placeholder(placeholder).ReadOnly(b.readOnly).AutoComplete(ui.AutoCompleteList)
	composition := textCompositionState{}
	editor.ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputCompose:
			composition.composing = event.Text != ""
		case ui.InputText:
			composition.composing = false
		case ui.InputKeyDown:
			composition.suppressSubmit = composition.composing && event.Key == ui.KeyEnter
		}
	})
	editor.OnTextKey(func(key ui.TextKey) bool {
		if composition.composing || composition.suppressSubmit && key.Key == ui.KeyEnter {
			return false
		}
		if b.query.Peek() != b.editorQuery(b.model.Peek()) {
			b.updateEditor()
		}
		return b.editorKey(key)
	}).OnChange(func() {
		if b.editor == editor && !composition.composing && b.query.Peek() != b.editorQuery(b.model.Peek()) {
			b.updateEditor()
		}
	})
	if p.OnSubmit != nil {
		editor.OnSubmit(func() {
			if !composition.composing && !composition.suppressSubmit {
				p.OnSubmit()
			}
		})
	}
	element := editor.Element
	element.Key("combobox-editor").Role(ui.RoleComboBox).HasPopup(b.popupRole()).
		Expanded(func() bool { return b.model.Get().Open }).Label(label).Invalid(func() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }).
		Disabled(b.isDisabled).OnClick(func() {
		if !b.inPopup {
			b.setOpen(true, "input-press", ui.KeyUnknown)
		}
	})
	if !b.native {
		element = StyleInput(element, InputProps{Label: label, Placeholder: placeholder, Size: p.Size,
			DisabledSource: b.isDisabled, Invalid: p.Invalid, InvalidSource: p.InvalidSource}).ReadOnly(b.readOnly)
		if !b.inPopup && !chips {
			tokens := theme.TokensReader()
			element.Style(s.Height(func() float32 {
				look := comboStyleOf(tokens().Style)
				height := look.field.height
				if p.Size != DefaultSize {
					height, _ = metrics(p.Size)
				}
				font := theme.ControlFontSizeIn(b.ctx, selectReferenceFont(look.list, p.Size), 0)
				return max(height-2, font*look.list.Line)
			}))
		}
	}
	if chips || b.inPopup && !b.native {
		element.Style(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Radius(0), s.Background(s.Transparent),
			s.Shadow(s.BoxShadow{})).FocusRing(false)
	}
	if b.inPopup && !b.native {
		fontSize := theme.ControlFontSizeReader()
		element.Style(s.Height(func() float32 {
			return b.look.popupEditorHeight(fontSize(b.look.list.Font, 0)) - b.look.borderSpace()
		}), s.Padding(4, 8))
	}
	if chips {
		font := ui.Untrack(func() float32 { return b.look.editorFont(p.Size) })
		element.Style(s.Grow(1), s.MinWidth(64), s.Height(font*b.look.list.Line), s.FontSize(font), s.Padding(0))
	}
	if b.list.Valid() {
		element.Controls(b.list)
	}
	if b.inPopup && b.lastSelection != nil {
		selection := *b.lastSelection
		b.lastSelection = nil
		b.ctx.Post(func() {
			if b.editor == editor && b.query.Peek() == selection.query {
				editor.SetTextSelection(selection.start, selection.end)
			}
		})
	}
	ui.OnCleanup(func() {
		if b.editor == editor {
			if inPopup {
				start, end := editor.TextSelection()
				b.lastSelection = &comboEditorSelection{b.query.Peek(), start, end}
			}
			b.editor = nil
		}
	})
	return element
}

func (b *ComboboxScope[T]) Trigger(p ComboboxTriggerProps, children func()) ui.Element {
	b.popupInput = true
	b.label = p.Label
	b.disabled = b.disabled || p.Button.Disabled
	var trigger ui.Element
	if p.Render != nil {
		trigger = p.Render()
	} else {
		trigger = Button("", p.Button)
	}
	b.anchor, b.trigger = trigger, trigger
	t := ui.Untrack(theme.TokensOf)
	typeahead.Attach(trigger, &typeahead.Client{IgnoreComposition: true, Commit: func(text string) {
		if b.spaceCommit && text == " " {
			b.spaceCommit = false
			return
		}
		b.spaceCommit = false
		if !b.blocked() && !b.props.Multiple && !b.model.Peek().Open && b.ctx.Modifiers()&^ui.Shift == 0 {
			b.triggerTypeahead(text)
		}
	}}).Role(ui.RoleComboBox).HasPopup(ui.PopupDialog).Label(p.Label).
		Value(func() string { return b.labelText(b.model.Get(), "") }).
		Disabled(p.Button.Disabled || b.props.Disabled).ReadOnly(b.readOnly).
		Expanded(func() bool { return b.model.Get().Open && !b.blocked() }).
		OnKey(b.triggerKey).OnClick(func() {
		b.setOpen(!b.model.Peek().Open, "trigger-press", ui.KeyUnknown)
	}).OnFocusLeave(func() { b.prefix, b.spaceCommit = "", false }).
		Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).IgnoreInput(true).Children(func() {
				if children != nil {
					children()
				} else {
					b.Value(ComboboxValueProps{Placeholder: "Select an option"})
				}
			})
			b.look.list.Chevron().Style(s.TextColor(t.MutedForeground))
		})
	return trigger
}

func (b *ComboboxScope[T]) triggerIcon(label string, size Size) ui.Element {
	height := float32(24)
	switch size {
	case Small:
		height = 22
	case ExtraSmall:
		height = 14
	}
	return ui.ButtonBase().Label("Show "+label+" options").TabStop(false).KeepFocus().FocusRing(false).
		Disabled(b.blocked).Style(s.Width(20), s.Height(height), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground)).OnClick(func() {
		b.setOpen(!b.model.Peek().Open, "trigger-press", ui.KeyUnknown)
		if b.editor != nil {
			b.editor.Focus()
		}
	}).Children(func() { b.look.list.Chevron() })
}

func (b *ComboboxScope[T]) Clear(label string) ui.Element {
	return ui.ButtonBase().Label(label).Disabled(b.blocked).TabStop(false).KeepFocus().FocusRing(false).
		Style(s.Width(20), s.Height(24), s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground)).Children(func() {
		indicator.Close().Style(s.Width(14), s.Height(14), s.FontSize(14))
	}).OnClick(func() {
		var accepted bool
		if b.props.Multiple {
			accepted = b.setValues(nil, "clear-press")
		} else {
			accepted = b.setValue(ComboboxSelection[T]{}, "clear-press")
		}
		if accepted {
			b.setQuery("", "clear-press")
			b.highlight(SelectSelection{}, "clear-press", false)
		}
		if b.editor != nil {
			b.editor.Focus()
		}
	})
}

func (b *ComboboxScope[T]) triggerKey(ev ui.KeyEvent) bool {
	if b.blocked() || ev.Mods&^ui.Shift != 0 {
		return false
	}
	if ev.Key == ui.KeySpace && !b.model.Peek().Open && !b.props.Multiple && b.prefix != "" && b.ctx.Now().Sub(b.prefixAt) < selectTypeaheadTimeout {
		b.spaceCommit = true
		b.triggerTypeahead(" ")
		return true
	}
	if ev.Mods != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyUp, ui.KeyDown:
		b.setOpen(true, "trigger-key", ev.Key)
	case ui.KeySpace:
		b.setOpen(!b.model.Peek().Open, "trigger-key", ev.Key)
	case ui.KeyEscape:
		if !b.model.Peek().Open {
			return false
		}
		b.setOpen(false, "escape-key", ev.Key)
	default:
		return false
	}
	return true
}

func (b *ComboboxScope[T]) Content(p ComboboxContentProps, children func()) {
	anchor := b.anchor
	if p.Anchor != nil && p.Anchor.Valid() {
		anchor = *p.Anchor
	}
	if !anchor.Valid() {
		panic("control.ComboboxScope: Content requires an earlier Input, Chips or Trigger")
	}
	gap := float32(6)
	if p.SideOffset != nil {
		gap = *p.SideOffset
	}
	align := p.Align
	if align == "" {
		align = ComboboxAlignStart
	}
	b.maxHeight = func() float32 {
		height := max(1, b.ctx.Size().Get().Height-10)
		if p.MaxHeight > 0 {
			height = min(height, p.MaxHeight)
		}
		return height
	}
	direction := b.ctx.Direction
	open := func() bool { return b.model.Get().Open && !b.blocked() }
	animation := ui.Animation{Duration: comboMotionDuration, Ease: comboMotionEase}
	opacity, offset := ui.NewAnimated(0, animation), ui.NewAnimated(0, animation)
	mounted := ui.NewSignal(false)
	entrance := ui.OnFrame(func(ui.Frame) bool {
		opacity.Set(1)
		offset.Set(0)
		return false
	})
	entrance.Stop()
	type presence struct{ open, instant bool }
	ui.Watch(func() presence {
		return presence{open(), !b.animated || motion.ReducedIn(b.ctx) || b.ctx.WindowHidden().Get()}
	}, func(next, _ presence) {
		if next.open {
			wasMounted := mounted.Peek()
			if next.instant {
				entrance.Stop()
				opacity.Jump(1)
				offset.Jump(0)
			} else {
				if !wasMounted {
					offset.Jump(1)
				}
				opacity.Jump(opacity.Peek())
				offset.Jump(offset.Peek())
				entrance.Start()
			}
			mounted.Set(true)
		} else if next.instant {
			entrance.Stop()
			opacity.Jump(0)
			offset.Jump(0)
			mounted.Set(false)
		} else {
			entrance.Stop()
			opacity.Set(0)
		}
	})
	ui.Watch(func() bool { return opacity.Settled() && opacity.Get() == 0 && !open() }, func(hidden, _ bool) {
		if hidden {
			mounted.Set(false)
		}
	})
	ui.Show(mounted, func() {
		ui.DynamicOn(direction, func(direction ui.Direction) {
			place := selectPlacement(SelectSide(p.Side), SelectAlign(align), direction, gap)
			place.MatchWidth = p.Width <= 0 && p.Anchor != nil
			ui.AttachTo(anchor, place, func(panel ui.Element) {
				width := p.Width
				if width > 0 {
					panel.Style(s.Width(width))
				} else if !place.MatchWidth {
					anchorSize := anchor.Size()
					panel.Style(s.Width(func() float32 {
						width := anchorSize.Get().Width + 28
						if b.popupInput {
							return max(200, width)
						}
						return width
					}))
				}
				panel.Style(s.MaxWidth(func() float32 { return max(1, b.ctx.Size().Get().Width-10) }), s.MaxHeight(b.maxHeight),
					ui.LiveOpacity(opacity), s.Dynamic(func() s.Attr {
						travel := 8 * offset.Get()
						var x, y float32
						switch panel.AttachedPlacement().Side {
						case ui.SideLeft:
							x, y = travel, p.AlignOffset
						case ui.SideRight:
							x, y = -travel, p.AlignOffset
						case ui.SideTop:
							x, y = p.AlignOffset, travel
						default:
							x, y = p.AlignOffset, -travel
						}
						return s.Of(s.X(x), s.Y(y), s.Scale(.95+.05*opacity.Get()))
					})).IgnoreInput(func() bool { return !open() }).AccessHidden(func() bool { return !open() })
				b.buildContent(panel, children)
				if p.Style != nil {
					p.Style(panel)
				}
			})
		})
	})
}

func (b *ComboboxScope[T]) buildContent(panel ui.Element, children func()) {
	b.panel = panel
	panel.Role(ui.RolePopup).Style(s.Overflow(s.Clip))
	if b.hosted {
		// The flyout already owns the dialog and its accessible name.
		panel.Role(ui.RoleGroup).Label(b.label + " content")
	} else if b.popupInput {
		panel.Role(ui.RoleDialog).Label(b.label + " popup")
		b.trigger.Controls(panel)
	} else {
		panel.KeepFocus()
	}
	menu := theme.MenuReader()
	readMenu := func() theme.MenuSnapshot {
		if b.hosted {
			return menu()
		}
		return menu().ForScene()
	}
	if !b.native {
		popupstyle.MenuSurface(panel, readMenu, !b.hosted || runtime.GOOS == "windows")
	}
	panel.OnPressOutside(func() {
		if !b.hosted {
			b.setOpen(false, "outside-press", ui.KeyUnknown)
		}
	}).OnFocusLeave(func() {
		if !b.hosted && b.popupInput && !b.trigger.FocusWithin() {
			b.setOpen(false, "focus-out", ui.KeyUnknown)
		}
	}).Children(func() {
		b.inPopup = true
		defer func() { b.inPopup = false }()
		if b.native {
			children()
		} else {
			ui.Themed(func() *ui.Theme { return popupstyle.MenuTheme(readMenu) }).Style(s.Width(s.Fill), s.MinHeight(0), s.Background(s.Transparent)).Children(children)
		}
	})
	ui.Watch(func() bool { return b.model.Get().Open && !b.blocked() }, func(open, _ bool) {
		if open && b.panel == panel {
			b.focusOpening()
		}
	})
	ui.OnCleanup(func() {
		if b.panel != panel {
			return
		}
		b.trigger.Controls(ui.Element{})
		if b.editor != nil {
			b.editor.Element.Controls(ui.Element{}).ActiveDescendant(ui.Element{})
		}
		b.list, b.panel, b.listScroll = ui.Element{}, ui.Element{}, nil
	})
}

func (b *ComboboxScope[T]) List(p ComboboxListProps, children func()) ui.Element {
	label := p.Label
	if label == "" {
		label = b.label + " options"
	}
	fontSize := theme.ControlFontSizeReader()
	list := ui.ScrollView().Key("combobox-list").TabStop(false).Scrollbars(b.native).
		Role(ui.RoleListBox).Multiselectable(b.props.Multiple).Label(label).
		Style(s.Width(s.Fill), s.MinHeight(0), s.Padding(b.look.list.GroupPad),
			s.MaxHeight(func() float32 {
				height := float32(252)
				if b.maxHeight != nil {
					reserve := float32(0)
					if b.popupInput {
						reserve = b.look.popupEditorHeight(fontSize(b.look.list.Font, 0)) + b.look.popupMargin*2
					}
					height = min(height, max(1, b.maxHeight()-reserve))
				}
				return height
			})).
		OnHover(func(in bool) {
			if !in && b.pointerHighlight {
				b.pointerHighlight = false
				b.highlight(SelectSelection{}, "pointer-leave", false)
			}
		})
	empty := func() bool {
		return !slices.ContainsFunc(b.items.Get(), func(entry comboEntry) bool { return !entry.option.Separator })
	}
	list.Style(s.When(empty, s.Height(0), s.MaxHeight(0), s.Padding(0)))
	if b.props.Grid {
		list.Role(ui.RoleGrid)
		type dimensions struct{ rows, columns int }
		ui.Watch(func() dimensions {
			columns := comboGridColumns(b.currentProps().GridColumns)
			counts := map[string]int{}
			for _, item := range b.items.Get() {
				if !item.option.Separator {
					counts[item.option.Group]++
				}
			}
			rows := 0
			for _, count := range counts {
				rows += (count + columns - 1) / columns
			}
			return dimensions{rows, columns}
		}, func(size, _ dimensions) { list.RowCount(size.rows).ColumnCount(size.columns) })
	}
	b.listScroll = p.Scroll
	if b.listScroll == nil {
		b.listScroll = ui.NewScrollState()
	}
	list.TrackScroll(b.listScroll)
	b.list = list
	if b.props.Virtualized {
		type virtualCursor struct {
			key            SelectSelection
			index, columns int
			open, ready    bool
		}
		size := list.Size()
		ui.Watch(func() virtualCursor {
			return virtualCursor{b.active.Get(), b.HighlightedIndex(), b.currentProps().GridColumns, b.model.Get().Open, size.Get().Height > 0}
		}, func(cursor, _ virtualCursor) {
			if cursor.key.Valid && cursor.index >= 0 && cursor.open && cursor.ready && b.props.Reveal != nil {
				b.props.Reveal(cursor.index)
			}
		})
	}
	ui.Watch(list.Size().Get, func(size, _ ui.Size) {
		if size.Height <= 0 || b.pointerHighlight || b.props.Virtualized {
			return
		}
		if active := b.active.Peek(); active.Valid {
			if row := b.optionsByKey[active.Value]; row.Valid() {
				b.revealRow(active.Value, row)
			}
		}
	})
	if b.editor != nil {
		b.editor.Element.Controls(list)
	}
	list.Children(children)
	return list
}

func (b *ComboboxScope[T]) Empty(text string) {
	if text == "" {
		text = "No results found."
	}
	ui.Show(func() bool {
		return !slices.ContainsFunc(b.items.Get(), func(e comboEntry) bool { return !e.option.Separator })
	}, func() {
		ui.Text(text).Role(ui.RoleStatus).Style(s.Width(s.Fill), s.Padding(12, 8), s.TextAlign(s.Center),
			s.TextColor(theme.TokensOf().MutedForeground))
	})
}

func (b *ComboboxScope[T]) Separator() ui.Element {
	look := b.look.list
	readMenu := theme.MenuReader()
	return ui.Box().Role(ui.RoleSeparator).Orientation(ui.Horizontal).
		Style(s.Height(1), s.Width(s.Fill), s.Margin(look.SeparatorY, -max(4, look.GroupPad)), s.Background(func() s.Color {
			color := readMenu().Separator()
			if look.HalfSeparator {
				return color.Alpha(.5)
			}
			return color
		}))
}

func (b *ComboboxScope[T]) Label(label string) ui.Element {
	if b.native {
		return ui.Text(label).Style(s.Padding(b.ctx.Theme().Space(1.5), b.ctx.Theme().Space(2.5)),
			s.FontSize(b.ctx.Theme().FontSize), s.TextColor(s.Palette.TextMuted))
	}
	fontSize := theme.ControlFontSizeReader()
	readMenu := theme.MenuReader()
	return b.look.list.Caption(func() string { return label }, func() float32 { return fontSize(b.look.list.Font, 0) },
		ui.Untrack(readMenu).Tokens.MutedForeground).Style(s.TextColor(func() s.Color { return readMenu().Tokens.MutedForeground }))
}

func (b *ComboboxScope[T]) registerManual(value T, group string) {
	option := b.describe(value, group)
	if _, exists := b.byKey[option.Value]; !exists {
		b.byKey[option.Value] = value
		b.options.Set(append(slices.Clone(b.options.Peek()), option))
	}
}

func (b *ComboboxScope[T]) Item(value T, p ComboboxItemProps, children func()) ui.Element {
	key := b.props.Adapter.Key(value)
	o := b.describe(value, "")
	_, known := b.byKey[key]
	if !known {
		b.registerManual(value, "")
	}
	look := b.look.list
	readMenu := theme.MenuReader()
	selected := func() bool {
		for _, e := range b.items.Get() {
			if !e.option.Separator && e.option.Value == key {
				return e.selected
			}
		}
		return false
	}
	label := func() string {
		for _, option := range b.options.Get() {
			if !option.Separator && option.Value == key {
				return optionLabel(option)
			}
		}
		return optionLabel(o)
	}
	disabled := func() bool {
		if p.Disabled || b.blocked() {
			return true
		}
		for _, e := range b.items.Get() {
			if !e.option.Separator && e.option.Value == key {
				return e.option.Disabled
			}
		}
		return o.Disabled
	}
	active := func() bool { return b.active.Get() == (SelectSelection{key, true}) }
	visible := func() bool {
		return slices.ContainsFunc(b.items.Get(), func(e comboEntry) bool { return !e.option.Separator && e.option.Value == key })
	}
	option := ui.ButtonBase().Key(key).Role(ui.RoleOption).Label(label).Hidden(func() bool { return !visible() }).TabStop(false).
		Selected(selected).Disabled(disabled).DimDisabled(false).FocusRing(false).KeepFocus().
		Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(look.RowHeight), s.Align(s.Center),
			s.Padding(look.RowY, look.RowStart), s.PaddingEnd(look.RowEnd), s.Gap(look.RowGap),
			s.Radius(func() float32 { return readMenu().Tokens.Radius * look.RowRadius }), s.LineHeight(look.Line), s.FontWeight(s.Weight(look.RowWeight)),
			s.When(disabled, s.Opacity(.5)), s.Dynamic(func() s.Attr {
				if !active() {
					return s.Attr{}
				}
				fill, text := readMenu().Highlight(false)
				return s.Of(s.Background(fill), s.TextColor(text))
			})).
		OnClick(func() { b.choose(key) }).OnPointerMove(func(_, _ float32) {
		if b.model.Peek().Open && b.ctx.Preferences().AnyHover() && !ui.Untrack(disabled) {
			b.pointerHighlight = true
			b.highlight(SelectSelection{key, true}, "pointer-move", false)
		}
	}).OnHover(func(in bool) {
		if !in && b.pointerHighlight {
			b.ctx.Post(func() {
				if b.pointerHighlight && b.active.Peek() == (SelectSelection{key, true}) {
					b.pointerHighlight = false
					b.highlight(SelectSelection{}, "pointer-leave", false)
				}
			})
		}
	})
	if b.props.Grid {
		option.Role(ui.RoleCell).Style(s.Width(s.Fill), s.MinWidth(0), s.Grow(1))
		if b.inRow {
			option.RowIndex(b.row + 1).ColumnIndex(b.column + 1)
			b.gridCells[key] = comboGridCell{key, b.row, b.column}
			b.column++
		}
	}
	if b.props.Virtualized {
		entries := b.FilteredItems()
		index := slices.IndexFunc(entries, func(v T) bool { return b.props.Adapter.Key(v) == key })
		option.PositionInSet(index+1, len(entries))
	}
	if b.native {
		option.Style(s.MinHeight(28), s.Padding(3, 8), s.FontSize(b.ctx.Theme().FontSize),
			s.When(active, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
	}
	option.Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0)).IgnoreInput(true).AccessHidden(true).Children(func() {
			if children == nil {
				ui.Text(label).Style(s.SingleLine(true))
			} else {
				children()
			}
		})
		ui.Show(selected, func() {
			indicator.Check().Style(s.Position(s.Absolute), s.InsetEnd(8), s.Top(s.Percent(50)), s.Y(-look.Icon/2),
				s.Width(look.Icon), s.Height(look.Icon), s.FontSize(look.Icon)).IgnoreInput(true).AccessHidden(true)
		})
	})
	b.optionsByKey[key], b.slotsDisabled[key] = option, p.Disabled
	if b.editor != nil && b.active.Peek() == (SelectSelection{key, true}) {
		b.editor.Element.ActiveDescendant(option)
	}
	if b.pendingVirtualChoice == (SelectSelection{key, true}) {
		b.pendingVirtualChoice = SelectSelection{}
		if !p.Disabled && !o.Disabled {
			b.ctx.Post(func() {
				if b.model.Peek().Open && b.active.Peek() == (SelectSelection{key, true}) && b.optionsByKey[key] == option && option.Valid() {
					b.choose(key)
				}
			})
		}
	}
	ui.OnCleanup(func() {
		if b.optionsByKey[key] == option {
			delete(b.optionsByKey, key)
			delete(b.slotsDisabled, key)
			delete(b.gridCells, key)
			if !known && !b.disposed {
				delete(b.byKey, key)
				b.options.Update(func(options []Option) []Option {
					return slices.DeleteFunc(slices.Clone(options), func(option Option) bool { return !option.Separator && option.Value == key })
				})
			}
		}
	})
	return option
}

func (b *ComboboxScope[T]) FilteredItems() []T {
	items := b.items.Get()
	result := make([]T, 0, len(items))
	for _, e := range items {
		if !e.option.Separator {
			result = append(result, b.byKey[e.option.Value])
		}
	}
	return result
}

type comboIndexedItem struct {
	key   string
	index int
}

func (b *ComboboxScope[T]) Collection(render func(T, int)) {
	b.collection(b.group, b.grouped, render)
}

func (b *ComboboxScope[T]) collection(group string, grouped bool, render func(T, int)) {
	ui.For(func() []comboIndexedItem {
		var result []comboIndexedItem
		for _, e := range b.items.Get() {
			o := e.option
			if !o.Separator && (!grouped || o.Group == group) {
				result = append(result, comboIndexedItem{o.Value, len(result)})
			}
		}
		return result
	}, func(v comboIndexedItem) string { return v.key }, func(v comboIndexedItem) {
		value := b.byKey[v.key]
		if render == nil {
			b.Item(value, ComboboxItemProps{}, nil)
		} else {
			render(value, v.index)
		}
	})
}

func (b *ComboboxScope[T]) Group(group ComboboxGroupData[T], children func()) ui.Element {
	for _, v := range group.Items {
		b.registerManual(v, group.Key)
	}
	return ui.Column().Key(group.Key).Role(ui.RoleGroup).Label(group.Label).Style(s.Width(s.Fill)).Children(func() {
		previous, grouped := b.group, b.grouped
		b.group, b.grouped = group.Key, true
		defer func() { b.group, b.grouped = previous, grouped }()
		if children != nil {
			children()
		}
	})
}

func (b *ComboboxScope[T]) Groups(render func(ComboboxGroupData[T], int)) {
	type groupIndex struct{ index, visibleIndex int }
	ui.For(func() []groupIndex {
		items := b.items.Get()
		var groups []groupIndex
		for i, g := range b.props.Groups {
			if slices.ContainsFunc(items, func(e comboEntry) bool { return !e.option.Separator && e.option.Group == g.Key }) {
				groups = append(groups, groupIndex{i, len(groups)})
			}
		}
		return groups
	}, func(v groupIndex) int { return v.index }, func(v groupIndex) {
		g := b.props.Groups[v.index]
		if render != nil {
			copy := g
			copy.Items = nil
			for _, e := range b.items.Get() {
				if !e.option.Separator && e.option.Group == g.Key {
					copy.Items = append(copy.Items, b.byKey[e.option.Value])
				}
			}
			render(copy, v.visibleIndex)
		} else {
			b.Group(g, func() {
				b.Label(g.Label)
				b.collection(g.Key, true, nil)
			})
		}
	})
}

func (b *ComboboxScope[T]) Value(p ComboboxValueProps, render ...func(ComboboxValueView[T])) {
	if len(render) > 0 && render[0] != nil {
		ui.Dynamic(func() {
			state := b.model.Get()
			render[0](ComboboxValueView[T]{Value: state.Value, Values: slices.Clone(state.Values), Multiple: b.props.Multiple})
		})
		return
	}
	ui.Text(func() string { return b.labelText(b.model.Get(), p.Placeholder) }).Style(s.SingleLine(true))
}

func (b *ComboboxScope[T]) labelText(state ComboboxState[T], placeholder string) string {
	if b.props.Multiple {
		if len(state.Values) > 0 {
			labels := make([]string, 0, len(state.Values))
			for _, v := range state.Values {
				labels = append(labels, b.props.Adapter.Label(v))
			}
			return strings.Join(labels, ", ")
		}
	} else if state.Value.Valid {
		return b.props.Adapter.Label(state.Value.Value)
	}
	return placeholder
}

func (b *ComboboxScope[T]) Chips(p ComboboxChipsProps, children func()) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	look := b.look
	b.label = p.Label
	root := ui.Row().Role(ui.RoleToolbar).Label(p.Label).Disabled(b.props.Disabled).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.MinHeight(look.field.height),
			s.Padding(look.chipsY, look.chipsX), s.Gap(look.chipsGap), s.Align(s.Center),
			s.Radius(t.Radius*look.field.radius), s.TextColor(t.Foreground),
			s.When(b.hasSelection, s.Padding(0, look.chipsWithValuesX))).
		OnFocusLeave(func() { b.setOpen(false, "focus-out", ui.KeyUnknown) })
	b.anchor = root
	root.Children(children)
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() }
	look.field.paint(root, t, root.FocusWithin, invalid, b.props.Disabled)
	registerButtonGroupItem(root, groupItem{kind: groupInputBox, focused: root.FocusWithin, invalidSource: invalid})
	if b.editor != nil {
		registerEditorTarget(root, b.editor.Element)
	}
	return root
}

func (b *ComboboxScope[T]) ChipsInput(p ComboboxInputProps) ui.Element { return b.makeEditor(p, true) }

func (b *ComboboxScope[T]) Chip(value T, p ComboboxChipProps, children func()) ui.Element {
	key, label := b.props.Adapter.Key(value), b.props.Adapter.Label(value)
	t := ui.Untrack(theme.TokensOf)
	look := b.look
	font := ui.Untrack(func() float32 { return theme.ControlFontSize(12, 0) })
	line := float32(4.0 / 3.0)
	if look.list.Font == 12 {
		line = look.list.Line
	}
	height := look.chipHeight + max(0, (font-12)*line)
	chip := ui.Row().Key(key).Focusable().TabStop(false).Label(label).
		Style(s.Height(height), s.Padding(0, look.chipPadding), s.Gap(4), s.Align(s.Center),
			s.Radius(max(0, t.Radius*look.chipRadius+look.chipRadiusOffset)), s.Background(look.chipFill(t)),
			s.TextColor(t.Foreground), s.FontSize(font), s.LineHeight(line), s.FontWeight(500)).
		OnKey(func(ev ui.KeyEvent) bool { return b.chipKey(value, ev) })
	typeahead.Attach(chip, &typeahead.Client{Commit: func(text string) {
		if b.blocked() || b.editor == nil || b.ctx.Modifiers()&^ui.Shift != 0 {
			return
		}
		editor := b.editor
		editor.Focus()
		b.ctx.Post(func() {
			if b.editor == editor && editor.Focused() {
				start, end := editor.TextSelection()
				editor.ReplaceText(start, end, text)
			}
		})
	}})
	showRemove := func() bool { return !p.HideRemove && (p.HideRemoveSource == nil || !p.HideRemoveSource()) }
	chip.Style(s.When(showRemove, s.PaddingEnd(look.removePadding)))
	chip.Children(func() {
		if children == nil {
			ui.Text(label).Style(s.SingleLine(true))
		} else {
			children()
		}
		ui.Show(showRemove, func() {
			ui.ButtonBase().Label("Remove "+label).KeepFocus().TabStop(p.RemoveTabStop).Disabled(b.blocked).FocusRing(false).
				Style(s.Width(look.removeSize), s.Height(min(height, look.removeSize)), s.MarginStart(look.removeInset),
					s.Opacity(.5), s.Hover(s.Opacity(1))).
				OnClick(func() {
					b.removeChip(value)
					if b.editor != nil {
						b.editor.Focus()
					}
				}).
				Children(func() { indicator.Close().Style(s.Width(12), s.Height(12), s.FontSize(12)) })
		})
	})
	b.chips[key] = chip
	ui.OnCleanup(func() {
		if b.chips[key] == chip {
			delete(b.chips, key)
		}
	})
	return chip
}

func (b *ComboboxScope[T]) removeChip(value T) {
	if b.blocked() || b.describe(value, "").Disabled {
		return
	}
	values := slices.Clone(b.model.Peek().Values)
	b.setValues(slices.DeleteFunc(values, func(v T) bool { return b.props.Adapter.Equal(v, value) }), "chip-remove")
}

func (b *ComboboxScope[T]) towardChips(key ui.Key) bool {
	if b.editor == nil || len(b.model.Peek().Values) == 0 {
		return false
	}
	values := b.model.Peek().Values
	last := b.chips[b.props.Adapter.Key(values[len(values)-1])].LayoutBounds()
	editor := b.editor.LayoutBounds()
	rtl := b.ctx.Direction() == ui.RightToLeft
	if last.W > 0 && editor.W > 0 && last.Y < editor.Y+editor.H && editor.Y < last.Y+last.H && last.X != editor.X {
		rtl = last.X > editor.X
	}
	return key == ui.KeyLeft && !rtl || key == ui.KeyRight && rtl
}

func (b *ComboboxScope[T]) editChips(key ui.Key) bool {
	if !b.props.Multiple || b.editor == nil || b.editor.Composing() {
		return false
	}
	values := b.model.Peek().Values
	if len(values) == 0 {
		return false
	}
	start, end := b.editor.TextSelection()
	if start != 0 || end != 0 {
		return false
	}
	last := values[len(values)-1]
	if key == ui.KeyBackspace && b.query.Peek() == "" {
		b.removeChip(last)
		return true
	}
	if b.towardChips(key) {
		chip := b.chips[b.props.Adapter.Key(last)]
		if chip.Valid() {
			chip.Focus()
			return true
		}
	}
	return false
}

func (b *ComboboxScope[T]) chipKey(value T, ev ui.KeyEvent) bool {
	if b.blocked() || ev.Mods&^ui.Shift != 0 || b.editor == nil {
		return false
	}
	values := b.model.Peek().Values
	index := slices.IndexFunc(values, func(v T) bool { return b.props.Adapter.Equal(v, value) })
	if index < 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyLeft, ui.KeyRight:
		if b.towardChips(ev.Key) {
			index--
		} else {
			index++
		}
	case ui.KeyBackspace, ui.KeyDelete:
		b.removeChip(value)
		values = b.model.Peek().Values
		if ev.Key == ui.KeyBackspace {
			index--
		}
	case ui.KeyEnter:
		b.editor.Focus()
		return true
	default:
		return false
	}
	if index >= 0 && index < len(values) {
		b.chips[b.props.Adapter.Key(values[index])].Focus()
	} else {
		b.editor.Focus()
	}
	return true
}
