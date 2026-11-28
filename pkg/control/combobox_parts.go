package control

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// comboFrame is deliberately frame-owned. It is the only place that holds UI
// objects, current bindings, render functions and application callbacks.
type comboEmptyFrame struct {
	c       *ui.Context
	element ui.Element
	text    string
}
type comboItemFrame struct {
	c                  *ui.Context
	element, indicator ui.Element
	key                string
	active             bool
}

type comboFrame struct {
	style                                                                                comboStyle
	hosted                                                                               comboHostedFrame
	c                                                                                    *ui.Context
	s                                                                                    *comboRuntime
	p                                                                                    ComboboxWithProps
	single                                                                               *ComboboxValue
	values                                                                               *[]string
	query                                                                                *string
	boundOpen                                                                            *bool
	multiple, alive, justMounted, externalOpen, changed                                  bool
	always, grid, virtualized                                                            bool
	slotDisabled                                                                         map[string]bool
	gridCells                                                                            []comboGridCell
	queryControlled                                                                      bool
	inputBefore                                                                          string
	manual                                                                               bool
	manualEmpty                                                                          []comboEmptyFrame
	manualItems                                                                          []comboItemFrame
	manualListEmpty                                                                      bool
	resolveSelection                                                                     func()
	manualEntries                                                                        []Option
	prepared                                                                             bool
	queryCanceled                                                                        bool
	contentHeight, contentGap                                                            float32
	reveal                                                                               func(int)
	highlighted                                                                          func(string, bool)
	completed                                                                            func(bool)
	label, groupLabel                                                                    func(string) string
	mount, primary, inputRoot, triggerRoot, chipsRoot, editorElement, panel, listElement ui.Element
	inContent                                                                            bool
	itemsSynced                                                                          bool
	labelText                                                                            string
	itemIndex                                                                            int
	row                                                                                  int
	inRow                                                                                bool
	parentGroup                                                                          *groupBuild
	beforeGroupItems                                                                     int
}

func (s *comboRuntime) Close() error { *s = comboRuntime{closed: true}; return nil }

func newComboFrame(c *ui.Context, identity any, single *ComboboxValue, values *[]string, query *string, open *bool, p ComboboxWithProps, multiple bool) *comboFrame {
	mount := ui.Box(c).Key(comboMountKey{identity}).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
	s := ui.Local(mount, "shadcn.control.selection-combobox", func() comboRuntime { return comboRuntime{chips: map[string]*ui.Handle{}} })
	profile := theme.TokensOf(c).Style.Normalized()
	if s.style != profile && s.open && s.hasActive {
		s.reveal, s.virtualRevealRequested = true, false
	}
	s.style = profile
	f := &comboFrame{c: c, s: s, p: p, single: single, values: values, query: query, boundOpen: open, multiple: multiple, alive: true, justMounted: !s.initialized, mount: mount, style: comboStyleOf(profile)}
	if open != nil && !f.justMounted {
		p.PopupInput = s.popupInput
		f.p.PopupInput = p.PopupInput
	}
	f.label = func(key string) string { return comboLabel(f.p.Options, key) }
	f.groupLabel = func(key string) string { return key }
	if scope := groupScope(c); len(scope.active) > 0 {
		f.parentGroup = scope.active[len(scope.active)-1]
		f.beforeGroupItems = len(f.parentGroup.items)
	}
	s.enabled, s.multiple, s.autoHighlight, s.noLoop, s.direction = !mount.IsDisabled() && !p.Disabled && !p.ReadOnly, multiple, p.AutoHighlight, p.NoLoop, c.Direction()
	if open != nil {
		if !s.boundOpenInitialized {
			s.open = *open
			s.wasOpen = *open
			s.lastBoundOpen = *open
			s.boundOpenInitialized = true
		} else if *open != s.lastBoundOpen {
			s.open = *open
			f.externalOpen = true
		}
	}
	if !s.initialized {
		if open == nil && !multiple && single.Valid && *query == "" && !p.PopupInput {
			*query = f.label(single.Value)
		}
		s.committedQuery, s.previousFilterQuery = *query, *query
		s.initialized = true
		s.completeInitialized, s.completeOpen = !s.open, false
	}
	if open == nil && !multiple && !s.open && !p.PopupInput && (*single != s.previousValue || single.Valid && f.label(single.Value) != s.previousLabel) {
		if single.Valid {
			*query = f.label(single.Value)
		} else {
			*query = ""
		}
	}
	if !s.composing && !s.compositionCommit {
		s.committedQuery = *query
		if open != nil && s.previousQuery != *query {
			s.filtering = true
		}
	}
	if !s.enabled {
		s.open, s.hasActive, s.composing = false, false, false
	}
	return f
}
func (f *comboFrame) prepare() {
	if f.prepared {
		return
	}
	f.prepared = true
	s, p, multiple := f.s, f.p, f.multiple
	if s.hasTypeaheadValue {
		s.hasTypeaheadValue = false
		if s.enabled && p.PopupInput && !multiple && !s.open {
			f.change([]string{s.typeaheadValue})
		}
	}
	if s.clear {
		s.clear = false
		f.change(nil)
		f.setQuery("")
		s.hasActive, s.filtering = false, false
		s.input.Focus()
	}
	if s.hasRemove {
		s.hasRemove = false
		f.remove(s.remove)
	}
	s.selected = slices.Clone(*f.values)
	f.syncItems()
	if s.hasPending && !f.manual && !f.virtualized {
		key := s.pending
		s.hasPending = false
		f.choose(key)
	}
}

func (f *comboFrame) check() { comboRequireScope(f.alive) }
func (f *comboFrame) setQuery(q string) {
	if *f.query != q {
		f.inputBefore = *f.query
		*f.query = q
		if !f.s.composing {
			f.s.committedQuery = q
		}
		if f.p.OnInputChange != nil {
			f.p.OnInputChange(q)
		}
		f.s.committedQuery = *f.query
		f.queryCanceled = false
	}
	f.itemsSynced = false
}
func (f *comboFrame) change(values []string) {
	if f.multiple {
		if !slices.Equal(*f.values, values) {
			*f.values = slices.Clone(values)
			if f.p.OnValuesChange != nil {
				f.p.OnValuesChange(slices.Clone(values))
			}
			f.changed = true
			if f.primary.Valid() {
				f.primary.SetChanged()
			}
		}
	} else {
		v := ComboboxValue{}
		if len(values) > 0 {
			v = ComboboxValue{values[0], true}
		}
		if *f.single != v {
			*f.single = v
			*f.values = slices.Clone(values)
			if f.p.OnValueChange != nil {
				f.p.OnValueChange(v)
			}
			f.changed = true
			if f.primary.Valid() {
				f.primary.SetChanged()
			}
		}
	}
	f.s.selected = slices.Clone(*f.values)
	f.itemsSynced = false
}
func (f *comboFrame) remove(key string) {
	f.change(slices.DeleteFunc(slices.Clone(*f.values), func(v string) bool { return v == key }))
}
func (f *comboFrame) choose(key string) {
	if !f.s.enabled {
		return
	}
	f.syncItems()
	var o Option
	found := false
	for _, e := range f.s.items {
		if e.option.Value == key && !e.option.Separator && !e.option.Disabled {
			o = e.option
			found = true
			break
		}
	}
	if !found {
		return
	}
	filtered := f.s.filtering && comboTrimQuery(*f.query) != ""
	if !f.multiple || filtered && !f.p.PopupInput {
		f.s.captureClose(f.s.filterQuery(*f.query))
	}
	if f.multiple {
		values := slices.Clone(*f.values)
		if slices.Contains(values, key) {
			values = slices.DeleteFunc(values, func(v string) bool { return v == key })
		} else {
			values = append(values, key)
		}
		f.change(values)
		if filtered && !f.p.PopupInput {
			f.s.open = false
		}
		if filtered {
			f.setQuery("")
		}
	} else {
		f.change([]string{key})
		if !f.p.PopupInput {
			f.setQuery(optionLabel(o))
		}
		f.s.open = false
	}
	f.s.filtering, f.s.hasActive, f.s.pointerHighlight = false, false, false
	if f.p.PopupInput {
		f.s.trigger.Focus()
	} else {
		f.s.input.Focus()
	}
}
func (f *comboFrame) syncItems() {
	if f.itemsSynced {
		return
	}
	f.itemsSynced = true
	s := f.s
	query := s.filterQuery(*f.query)
	filtering := s.filtering
	if s.closing {
		query, filtering = s.closeQuery, s.closeFiltering
	}
	s.items = comboEntries(f.p, query, filtering, *f.values)
	for i := range s.items {
		s.items[i].option.Disabled = s.items[i].option.Disabled || s.slotDisabled[s.items[i].option.Value]
	}
	for i := range s.items {
		if s.items[i].option.Separator {
			s.items[i].option.Disabled = true
		}
	}
	if s.previousFilterQuery != query {
		s.hasActive = false
		if s.filtering && f.p.AutoHighlight && comboTrimQuery(query) != "" {
			s.edge(false)
		}
	}
	if s.hasActive {
		valid := false
		for _, e := range s.items {
			if !e.option.Separator && e.option.Value == s.active && (!e.option.Disabled || e.selected) {
				valid = true
				break
			}
		}
		if !valid {
			s.hasActive = false
		}
	}
	if s.open && !s.wasOpen && !s.filtering && !s.hasActive {
		s.highlightSelected()
	}
	if (f.always && s.open || s.filtering && f.p.AutoHighlight && comboTrimQuery(query) != "") && !s.hasActive {
		s.edge(false)
	}
}
func (f *comboFrame) presence() (comboPose, bool) {
	s := f.s
	if s.wasOpen && !s.open {
		s.captureClose(s.filterQuery(*f.query))
	}
	if s.open {
		s.closing = false
	}
	pose, present := s.motion.update(f.c, s.open)
	if s.closing {
		if f.multiple && !f.p.PopupInput {
			f.restoreQuery("")
		}
		if !present {
			s.closing, s.filtering, s.hasActive = false, false, false
			if f.multiple || f.p.PopupInput || !f.single.Valid {
				f.restoreQuery("")
			} else {
				f.restoreQuery(f.label(f.single.Value))
			}
			s.committedQuery = *f.query
		}
	}
	return pose, present
}
func (f *comboFrame) restoreQuery(query string) {
	if f.boundOpen != nil {
		f.setQuery(query)
	} else {
		*f.query = query
	}
}
func (f *comboFrame) bindRoot(root ui.Element) {
	if !f.primary.Valid() {
		f.primary = root
		if f.changed {
			root.SetChanged()
		}
	}
	ref := ui.Local(root, "shadcn.control.combobox-controller", func() comboRuntimeReference { return comboRuntimeReference{f.s} })
	ref.runtime = f.s
	if f.p.Disabled {
		root.Disabled(true)
	}
	root.DimDisabled(false)
}
func (f *comboFrame) input(c *ui.Context, p ComboboxInputProps) ComboboxInputParts {
	f.check()
	f.prepare()
	f.p.Size = p.Size
	if f.hosted.native {
		return f.nativeHostedInput(c, p)
	}
	t := theme.TokensOf(c)
	f.labelText = p.Label
	if f.labelText == "" {
		f.labelText = f.p.Label
	}
	style := f.style
	root := ui.Row(c.Key("combobox-input")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(0).Radius(t.Radius * style.field.groupRadius).TextColor(t.Foreground)
	f.bindRoot(root)
	f.inputRoot = root
	invalid := fieldInputInvalid(c, p.Invalid || p.Addons.Invalid)
	root.Disabled(f.p.Disabled || p.Addons.Disabled)
	height := style.editorHeight(c, p.Size)
	root.MinHeight(height).Padding(0)
	if f.inContent {
		height = style.popupEditorHeight(c)
		root.Margin(style.popupMargin, style.popupMargin, 0, style.popupMargin).MinHeight(height).Height(height)
	}
	var editor ui.Element
	renderInline := func() {
		if p.Addons.InlineStart != nil {
			ui.Row(c.Key("combobox-addon-start")).Shrink(0).Padding(6, 0).PaddingStart(style.field.addonInlineX).Gap(style.field.addonGap).AlignItems(ui.Center).FontSize(style.field.addonFont).TextColor(t.MutedForeground).Children(p.Addons.InlineStart)
		}
		if p.Addons.Prefix != "" {
			ui.Text(c, p.Addons.Prefix).TextColor(t.MutedForeground)
		}
		editor = f.editor(c, p, f.inContent, false)
		if p.Addons.InlineStart != nil || p.Addons.Prefix != "" {
			editor.PaddingStart(6)
		}
		if p.ShowClear && len(*f.values) > 0 {
			f.clear(c, "Clear "+f.labelText)
		} else if !f.inContent {
			if !p.HideTrigger {
				f.triggerIcon(c, f.labelText)
			}
		}
		if p.Addons.Suffix != "" {
			ui.Text(c, p.Addons.Suffix).TextColor(t.MutedForeground)
		}
		if p.Addons.InlineEnd != nil {
			ui.Row(c.Key("combobox-addon-end")).Shrink(0).Padding(6, 0).PaddingEnd(style.field.addonInlineX).Gap(style.field.addonGap).AlignItems(ui.Center).FontSize(style.field.addonFont).TextColor(t.MutedForeground).Children(p.Addons.InlineEnd)
		}
	}
	if p.Addons.BlockStart != nil || p.Addons.BlockEnd != nil {
		root.Column()
		root.Children(func() {
			if p.Addons.BlockStart != nil {
				ui.Row(c).FillWidth().Padding(8, 10, 2, 10).Children(p.Addons.BlockStart)
			}
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(renderInline)
			if p.Addons.BlockEnd != nil {
				ui.Row(c).FillWidth().Padding(2, 10, 8, 10).Children(p.Addons.BlockEnd)
			}
		})
	} else {
		root.Children(renderInline)
	}

	handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
	editor.Bind(handle)
	focused := editor.FocusVisible()
	style.field.paint(c, root, t, focused, invalid, root.IsDisabled())
	if f.inContent {
		root.Background(t.Input.Alpha(style.popupFill))
		if !focused && !invalid {
			root.NoShadow()
			if style.popupBorder && !style.field.underline {
				root.BorderColor(t.Input.Alpha(.3))
			} else if !style.field.underline {
				root.BorderColor(ui.Transparent)
			}
		}
	}
	if root.IsDisabled() {
		root.Opacity(.5)
	}
	if appearance := ui.Local(c.Root(), inputGroupAppearanceKey{}, func() inputGroupAppearance { return inputGroupAppearance{} }); len(appearance.active) > 0 {
		root.Border(0, ui.Transparent).Background(ui.Transparent).NoShadow()
	}
	root.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && f.s.enabled {
			f.s.input.Focus()
		}
		return false
	})
	registerButtonGroupItem(c, root, groupItem{kind: groupInputBox, focused: focused, invalid: invalid})
	return ComboboxInputParts{root, editor}
}
func (f *comboFrame) editor(c *ui.Context, p ComboboxInputProps, inPopup, chips bool) ui.Element {
	f.check()
	f.prepare()
	if !inPopup && !f.multiple && !f.queryControlled && f.single.Valid && ((f.justMounted && *f.query == "") || !f.s.open && (*f.single != f.s.previousValue || f.label(f.single.Value) != f.s.previousLabel)) {
		*f.query = f.label(f.single.Value)
		f.s.committedQuery = *f.query
	}
	f.p.PopupInput = inPopup
	f.s.popupInput = inPopup
	label := p.Label
	if label == "" {
		label = f.labelText
	}
	placeholder := p.Placeholder
	if placeholder == "" && inPopup {
		placeholder = "Search…"
	}
	var input ui.Element
	if f.hosted.native {
		input = ui.TextInput(c.Key("combobox-editor"), f.query).Label(label).Placeholder(placeholder).Disabled(f.p.Disabled).ReadOnly(f.p.ReadOnly).Invalid(p.Invalid)
	} else {
		input = styleInput(c, ui.TextInputBase(c.Key("combobox-editor"), f.query), InputProps{Label: label, Placeholder: placeholder, Disabled: f.p.Disabled, ReadOnly: f.p.ReadOnly, Invalid: p.Invalid, Size: p.Size}).Border(0, ui.Transparent).Radius(0).Background(ui.Transparent).FocusRing(false).NoShadow().Padding(0)
	}
	s := f.s
	input.Bind(&s.input).Role(ui.RoleComboBox).HasPopup(f.listPopup()).AutoComplete(ui.AutoCompleteList).Expanded(s.open).Grow(1).MinWidth(0).
		HandleInput(s.inputEvent).ObserveInput(s.observe).OnTextKey(s.editorKey)
	if !f.hosted.native {
		style := f.style
		font := style.editorFont(c, p.Size)
		height := style.editorHeight(c, p.Size) - style.borderSpace()
		input.Height(height).FontSize(font).LineHeight(style.list.Line)
		if !chips && !inPopup {
			pad := min(style.field.paddingY, max(0, (height-font*style.list.Line)/2))
			input.Padding(pad, 6, pad, style.field.paddingX)
		}
		if inPopup {
			height = style.popupEditorHeight(c) - style.borderSpace()
			font = style.editorFont(c, DefaultSize)
			pad := min(float32(4), max(0, (height-font*style.list.Line)/2))
			input.Height(height).Padding(pad, 8).FontSize(font)
		}
		if chips {
			input.MinWidth(64).Height(font * style.list.Line)
		}
	}
	f.editorElement = input
	f.s.enabled = f.s.enabled && !input.IsDisabled() && !f.p.ReadOnly
	if !f.s.enabled {
		f.s.open, f.s.hasActive, f.s.composing = false, false, false
	}
	wasComposing := f.s.composing
	f.s.composing = input.Composing()
	notified := false
	commit := func() {
		if notified {
			return
		}
		if input.Composing() {
			return
		}
		notified = true
		f.s.compositionCommit = false
		f.inputBefore = f.s.committedQuery
		if f.p.OnInputChange != nil {
			f.p.OnInputChange(*f.query)
		}
		f.s.committedQuery = *f.query
		if f.queryCanceled {
			f.queryCanceled = false
			return
		}
		f.s.open, f.s.filtering, f.s.pointerHighlight = true, true, false
		f.s.hasActive = false
		if !f.multiple && !inPopup && *f.query == "" {
			f.change(nil)
		}
		f.itemsSynced = false
	}
	input.OnChange(commit)
	input.OnSubmit(func() {
		// The native editor delivers changes before submission, including
		// when text and Enter arrive before the same frame.
		dismiss := s.dismissOnSubmit
		s.dismissOnSubmit = false
		if dismiss && f.dismissEditor() {
			c.Invalidate()
		}
	})
	// A native Tab can already have moved focus out by the time this editor
	// builds. Commit its last edit before the root settles that focus change.
	if len(s.editorKeys) > 0 || f.hosted.tab != 0 || !f.hosted.detached && !input.Focused() {
		changed := input.Changed()
		current := !changed || *f.query == s.editorKeyQuery
		if changed {
			commit()
		}
		// An edit after Escape can reopen suggestions in the external editor.
		escape := s.queuedEscape()
		if escape || !current {
			s.editorKeys, s.editorKeyQuery = nil, ""
		}
		if escape && (current || inPopup) {
			f.dismissEditor()
		}
	}
	if f.s.compositionCommit || wasComposing && !f.s.composing {
		commit()
	}
	if input.Clicked() && f.s.enabled {
		f.s.open = true
		f.itemsSynced = false
	}
	f.s.queryEmpty = *f.query == ""
	f.s.selectionStart, f.s.selectionEnd = input.TextSelection()
	if f.listElement.Valid() {
		input.Controls(f.listElement)
	}
	return input
}

func (f *comboFrame) dismissEditor() bool {
	s := f.s
	if !s.enabled || !s.open {
		return false
	}
	if !f.hosted.detached {
		s.captureClose(s.committedQuery)
	}
	s.open, s.hasActive = false, false
	if s.popupInput {
		s.trigger.Focus()
	}
	return true
}

func (f *comboFrame) triggerIcon(c *ui.Context, label string) ui.Element {
	t := theme.TokensOf(c)
	height := f.style.editorHeight(c, f.p.Size)
	size := min(float32(24), height-2)
	button := ui.ButtonBase(c.Key("combobox-trigger-icon")).Size(size, size).MarginEnd(4).KeepFocus().TabStop(false).Label("Show " + label + " options").Disabled(!f.s.enabled).FocusRing(false).Children(func() {
		f.style.list.Chevron(c).TextColor(t.MutedForeground)
	})
	if button.Clicked() {
		f.s.toggle(*f.query)
		f.itemsSynced = false
		f.s.input.Focus()
	}
	return button
}
func (f *comboFrame) trigger(c *ui.Context, p ComboboxTriggerProps, children func()) ui.Element {
	f.check()
	f.prepare()
	root := ui.Element{}
	if p.Render != nil {
		root = p.Render(c)
	} else {
		root = ui.ButtonBase(c)
		button := p.Button
		if button.Variant == Default {
			button.Variant = Outline
		}
		button.Label = p.Label
		button.Disabled = button.Disabled || f.p.Disabled
		StyleButton(c, root, "", button)
	}
	f.bindRoot(root)
	f.triggerRoot = root
	f.labelText = p.Label
	inside := !f.editorElement.Valid() || f.inContent
	f.p.PopupInput = inside
	f.s.popupInput = inside
	f.s.enabled = f.s.enabled && !root.IsDisabled()
	if !f.s.enabled {
		f.s.open, f.s.hasActive = false, false
	}
	root.ReadOnly(f.p.ReadOnly).Bind(&f.s.trigger).Role(ui.RoleComboBox).HasPopup(ui.PopupDialog).Expanded(f.s.open).Gap(8).Focusable().FocusRing(false).HandleInput(f.s.triggerEvent).Label(p.Label)
	selected, hasSelection := "", false
	if f.multiple && len(*f.values) > 0 {
		labels := make([]string, len(*f.values))
		for i, key := range *f.values {
			labels[i] = f.label(key)
		}
		selected, hasSelection = strings.Join(labels, ", "), true
	} else if !f.multiple && f.single.Valid {
		selected, hasSelection = f.label(f.single.Value), true
	}
	if inside {
		root.Value(selected)
	} else {
		root.HasPopup(f.listPopup()).TabStop(false).KeepFocus()
	}
	handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
	root.Bind(handle)
	root.Children(func() {
		if children != nil {
			children()
		} else {
			label := f.p.Placeholder
			if hasSelection {
				label = selected
			}
			if label == "" {
				label = "Select an option"
			}
			ui.Text(c, label).Grow(1).SingleLine()
		}
		f.style.list.Chevron(c).TextColor(theme.TokensOf(c).MutedForeground)
	})
	if root.Clicked() && f.s.enabled {
		f.s.toggle(*f.query)
		f.itemsSynced = false
	}
	registerButtonGroupItem(c, root, groupItem{kind: groupComboboxTrigger})
	return root
}
func (f *comboFrame) clear(c *ui.Context, label string) ui.Element {
	f.check()
	if len(*f.values) == 0 {
		return ui.Element{}
	}
	height := f.style.editorHeight(c, f.p.Size)
	size := min(float32(24), height-2)
	button := ui.ButtonBase(c.Key("combobox-clear")).Size(size, size).MarginEnd(4).KeepFocus().TabStop(false).Label(label).Disabled(!f.s.enabled).FocusRing(false).Children(func() { indicator.Close(c) })
	if button.Clicked() {
		f.change(nil)
		f.setQuery("")
		f.s.hasActive, f.s.filtering = false, false
		f.s.input.Focus()
	}
	return button
}
func (f *comboFrame) chips(c *ui.Context, p ComboboxChipsProps, children func()) ui.Element {
	f.check()
	f.prepare()
	t := theme.TokensOf(c)
	style := f.style
	root := ui.Row(c.Key("combobox-chips")).FillWidth().MinWidth(0).Wrap().MinHeight(style.field.height).
		Padding(style.chipsY, style.chipsX).Gap(style.chipsGap).AlignItems(ui.Center).Radius(t.Radius * style.field.radius).TextColor(t.Foreground).Role(ui.RoleToolbar)
	if len(*f.values) > 0 {
		root.PaddingX(style.chipsWithValuesX)
	}
	f.bindRoot(root)
	f.chipsRoot = root
	f.inputRoot = root
	f.labelText = p.Label
	root.Children(children)
	if f.editorElement.Valid() {
		handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
		f.editorElement.Bind(handle)
	}
	focused, invalid := root.FocusWithin(), fieldInputInvalid(c, p.Invalid)
	style.field.paint(c, root, t, focused, invalid, root.IsDisabled())
	root.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && f.s.enabled {
			f.s.input.Focus()
		}
		return false
	})
	registerButtonGroupItem(c, root, groupItem{kind: groupInputBox, focused: focused, invalid: invalid})
	return root
}
func (f *comboFrame) chip(c *ui.Context, key, label string, p ComboboxChipProps, children func()) ui.Element {
	f.check()
	t := theme.TokensOf(c)
	if f.s.chips[key] == nil {
		f.s.chips[key] = &ui.Handle{}
	}
	style := f.style
	font := theme.ControlFontSize(c, 12, 0)
	line := float32(4.0 / 3)
	if style.list.Font == 12 {
		line = style.list.Line
	}
	height := style.chipHeight + max(0, (font-12)*line)
	chip := ui.Row(c.Key(choiceOptionKey{value: key})).Height(height).Padding(0, style.chipPadding).Gap(4).AlignItems(ui.Center).
		Radius(max(0, t.Radius*style.chipRadius+style.chipRadiusOffset)).Background(style.chipFill(t)).TextColor(t.Foreground).
		FontSize(font).LineHeight(line).FontWeight(500).Focusable().TabStop(false).Label(label).Bind(f.s.chips[key]).
		HandleInput(func(ev ui.InputEvent) bool { return f.s.chipEvent(key, ev) })
	if !p.HideRemove {
		chip.PaddingEnd(style.removePadding)
	}
	chip.Children(func() {
		if children != nil {
			children()
		} else {
			ui.Text(c, label).SingleLine()
		}
		if !p.HideRemove {
			remove := ui.ButtonBase(c).Size(style.removeSize, min(height, style.removeSize)).MarginStart(style.removeInset).
				KeepFocus().TabStop(false).Label("Remove " + label).Disabled(!f.s.enabled).FocusRing(false).Opacity(.5).
				Children(func() { indicator.Close(c).Size(12, 12).FontSize(12) })
			if remove.Hovered() {
				remove.Opacity(1)
			}
			if remove.Clicked() {
				f.remove(key)
				f.s.input.Focus()
			}
		}
	})
	return chip
}
func (f *comboFrame) empty(c *ui.Context, text string) ui.Element {
	f.check()
	f.syncItems()
	n := 0
	for _, entry := range f.s.items {
		if !entry.option.Separator {
			n++
		}
	}
	status := ui.Row(c.Key("combobox-empty")).FillWidth().Role(ui.RoleStatus).Justify(ui.Center).TextAlign(ui.Center).
		FontSize(f.style.editorFont(c, DefaultSize)).LineHeight(f.style.list.Line).TextColor(theme.TokensOf(c).MutedForeground)
	if f.hosted.native {
		status.FontSize(c.Theme().FontSize).TextColor(c.Theme().TextMuted)
	}
	if f.manual {
		// Manual items register later in this build. Populate this owned status
		// once from the final collection, before native layout/AX are submitted.
		f.manualEmpty = append(f.manualEmpty, comboEmptyFrame{c: c, element: status, text: text})
		return status
	}
	if n == 0 {
		status.Padding(8, 0).Children(func() { ui.Text(c, text) })
	} else {
		status.Height(0).IgnoreInput(true).AccessHidden(true)
	}
	return status
}
func (f *comboFrame) groupTitle(c *ui.Context, label string) ui.Element {
	if f.hosted.native {
		return ui.Text(c, label).Padding(c.Theme().Space(1.5), c.Theme().Space(2.5)).FontSize(c.Theme().FontSize).TextColor(c.Theme().TextMuted)
	}
	return f.style.list.Caption(c, label, f.style.editorFont(c, DefaultSize), theme.TokensOf(c).MutedForeground)
}
func (f *comboFrame) separator(c *ui.Context) ui.Element {
	style := f.style.list
	color := theme.MenuOf(c).Separator()
	if f.hosted.native {
		return ui.Box(c).Height(1).FillWidth().Margin(4, -4).Background(color).Role(ui.RoleSeparator).Orientation(ui.Horizontal)
	}
	if style.HalfSeparator {
		color = color.Alpha(.5)
	}
	return ui.Box(c).Height(1).FillWidth().Margin(style.SeparatorY, -max(float32(4), style.GroupPad)).
		Background(color).Role(ui.RoleSeparator).Orientation(ui.Horizontal)
}
func (f *comboFrame) listPopup() ui.Popup {
	if f.grid {
		return ui.PopupGrid
	}
	return ui.PopupListBox
}

func (f *comboFrame) list(c *ui.Context, p ComboboxListProps, children func()) ui.Element {
	f.check()
	f.syncItems()
	label := p.Label
	if label == "" {
		label = f.labelText + " options"
	}
	list := ui.Scroll(c.Key("combobox-list")).TabStop(false).FillWidth().Padding(f.style.list.GroupPad).Scrollbars(false).Role(ui.RoleListBox).Multiselectable(f.multiple).Label(label).HandleInput(f.s.pointerEvent)
	if f.grid {
		list.Role(ui.RoleGrid).ColumnCount(f.s.gridColumns)
	}
	n := 0
	for _, e := range f.s.items {
		if !e.option.Separator {
			n++
		}
	}
	if n == 0 {
		list.Padding(0)
	}
	f.manualListEmpty = n == 0
	maxHeight := float32(252)
	if f.panel.Valid() {
		reserve := f.style.popupHeight + f.style.popupMargin
		if f.p.PopupInput && !f.hosted.native {
			reserve = f.style.popupEditorHeight(c) + f.style.popupMargin
		}
		available := f.contentAvailable(f.panel)
		maxHeight = max(float32(0), min(maxHeight, available.H-reserve))
		if f.contentHeight > 0 {
			maxHeight = max(float32(1), min(maxHeight, f.contentHeight-reserve))
		}
	}
	if f.hosted.native {
		list.Scrollbars(true).Padding(c.Theme().Space(1))
		// Native text metrics can exceed the source's 36DIP input allowance.
		// Keep the scroll viewport inside the independent window at large fonts.
		inputHeight := f.inputRoot.LayoutBounds().H
		if inputHeight <= 0 {
			inputHeight = c.Theme().FontSize*1.4 + c.Theme().Space(3) + 2
		}
		if f.contentHeight > 0 {
			maxHeight = min(maxHeight, max(float32(1), f.contentHeight-inputHeight-2*c.Theme().Space(1)))
		}
	}
	list.MaxHeight(maxHeight)
	if p.Scroll != nil {
		list.TrackScroll(p.Scroll)
	}
	f.listElement = list
	f.itemIndex = 0
	if f.editorElement.Valid() {
		f.editorElement.Controls(list).Expanded(f.s.open)
	}
	_, _, over := list.PointerPosition()
	if f.s.pointerOver && !over && f.s.pointerHighlight {
		f.s.hasActive, f.s.pointerHighlight = false, false
	}
	f.s.pointerOver = over
	list.Children(children)
	f.s.pointerMoved = false
	return list
}
func (f *comboFrame) item(c *ui.Context, key string, p ComboboxItemProps, children func()) ui.Element {
	f.check()
	f.syncItems()
	entry := comboEntry{}
	found := false
	index := -1
	n := 0
	for _, e := range f.s.items {
		if e.option.Separator {
			continue
		}
		if e.option.Value == key {
			entry, found, index = e, true, n
		}
		n++
	}
	if !found {
		return ui.Element{}
	}
	if f.slotDisabled == nil {
		f.slotDisabled = map[string]bool{}
	}
	f.slotDisabled[key] = p.Disabled
	for i := range f.s.items {
		if f.s.items[i].option.Value == key {
			baseDisabled := false
			for _, option := range f.p.Options {
				if option.Value == key {
					baseDisabled = option.Disabled
					break
				}
			}
			f.s.items[i].option.Disabled = baseDisabled || p.Disabled
			entry.option.Disabled = baseDisabled || p.Disabled
		}
	}
	if f.virtualized && f.s.open && f.s.hasActive && f.s.active == key && f.s.hasPending && f.s.pending == key {
		// Validate the current slot's disabled state before a virtual choice.
		f.s.hasPending = false
		f.choose(key)
		entry.selected = slices.Contains(*f.values, key)
		f.c.Invalidate()
	}
	t := theme.TokensOf(c)
	style := f.style.list
	option := ui.ButtonBase(c.Key(choiceOptionKey{value: key})).Role(ui.RoleOption).KeepFocus().TabStop(false).Disabled(entry.option.Disabled || !f.s.enabled).
		DimDisabled(false).Label(optionLabel(entry.option)).PositionInSet(index+1, n).AccessSelected(entry.selected).FillWidth().MinWidth(0).
		AlignItems(ui.Center).FocusRing(false).HandleInput(f.s.pointerEvent)
	if !f.hosted.native {
		font := f.style.editorFont(c, DefaultSize)
		option.MinHeight(style.OptionHeight(font)).Padding(style.RowY, style.RowStart).PaddingEnd(style.RowEnd).Gap(style.RowGap).
			Radius(t.Radius * style.RowRadius).FontSize(font).LineHeight(style.Line).FontWeight(style.RowWeight)
	}
	if f.grid && f.inRow {
		option.Role(ui.RoleCell).RowIndex(f.row + 1).ColumnIndex(f.itemIndex + 1)
	}
	if f.grid {
		row, col := index/comboGridColumns(f.s.gridColumns), index%comboGridColumns(f.s.gridColumns)
		if f.inRow {
			row, col = f.row, f.itemIndex
		}
		f.gridCells = append(f.gridCells, comboGridCell{key: key, row: row, column: col})
	}
	f.itemIndex++
	active := f.s.hasActive && f.s.active == key
	pointerMoved := f.s.pointerMoved && !f.s.pointerTouch
	if active && f.s.pointerHighlight && pointerMoved && !option.Hovered() {
		f.s.hasActive, f.s.pointerHighlight = false, false
		active = false
	}
	if pointerMoved && option.Hovered() && !entry.option.Disabled && f.s.enabled {
		f.s.active, f.s.hasActive, f.s.pointerHighlight = key, true, true
		active = true
	}
	if active {
		background, foreground := theme.MenuOf(c).Highlight(false)
		option.Background(background).TextColor(foreground)
		if f.editorElement.Valid() {
			f.editorElement.ActiveDescendant(option)
		}
		if f.s.reveal {
			option.ScrollIntoView()
			f.s.reveal = false
		}
	}
	if f.hosted.native {
		native := c.Theme()
		option.Padding(native.Space(1.5), native.Space(2.5)).PaddingEnd(native.Space(7)).Gap(8).
			MinHeight(native.FontSize + native.Space(3)).Radius(native.Radius).FontSize(native.FontSize).DimDisabled(true)
		if active {
			option.Background(native.Accent).TextColor(native.AccentText)
		} else if option.Hovered() {
			option.Background(native.SurfaceHover).TextColor(native.Text)
		}
	}
	if entry.option.Disabled && !f.hosted.native {
		option.Opacity(.5)
	}
	icon := f.style.list.Icon
	if f.hosted.native {
		icon = 16
	}
	option.Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).Children(func() {
			if children != nil {
				children()
			} else {
				ui.Text(c, optionLabel(entry.option)).SingleLine()
			}
		})
		if f.manual {
			check := ui.Box(c).Absolute().End(8).TopPercent(50).Size(icon, icon).Translate(0, -icon/2).IgnoreInput(true).AccessHidden(true)
			f.manualItems = append(f.manualItems, comboItemFrame{c: c, element: option, indicator: check, key: key, active: active})
		} else if entry.selected {
			ui.Box(c).Absolute().End(8).TopPercent(50).Size(icon, icon).Translate(0, -icon/2).
				Children(func() { indicator.Check(c).Size(icon, icon).FontSize(icon) })
		}
	})
	if option.Clicked() {
		f.choose(key)
	}
	return option
}
func (f *comboFrame) content(c *ui.Context, p ComboboxContentProps, children func()) ui.Element {
	f.check()
	f.prepare()
	f.syncItems()
	_, present := f.presence()
	if !present {
		return ui.Element{}
	}
	anchor := f.editorElement
	if f.p.PopupInput || !anchor.Valid() {
		anchor = f.triggerRoot
	}
	explicit := p.Anchor != nil
	if explicit {
		anchor = c.Resolve(*p.Anchor)
	}
	if !anchor.Valid() {
		return ui.Element{}
	}
	side := p.Side
	if side == "" {
		side = ComboboxSideBottom
	}
	align := p.Align
	if align == "" {
		align = ComboboxAlignStart
	}
	gap := float32(6)
	if p.SideOffset != nil {
		gap = *p.SideOffset
	}
	f.contentGap = gap
	at, self := comboAnchors(side, align, c.Direction())
	menu := theme.MenuOf(c).ForScene()
	var panel ui.Element
	ui.Overlay(c, func() {
		panel = ui.Themed(c, menu.Theme()).Key(f.s).Role(ui.RolePopup).AttachTo(anchor, at, self).AttachEdgeMargin(5).Clip().IgnoreInput(!f.s.open).AccessHidden(!f.s.open)
		f.style.list.Panel(c, panel, menu, true)
		panel.Clicked()
		f.panel = panel
		if f.p.PopupInput {
			panel.Role(ui.RoleDialog).Label(f.labelText + " popup")
			if f.triggerRoot.Valid() {
				f.triggerRoot.Controls(panel)
			}
		} else {
			panel.KeepFocus()
		}
		physical := comboPhysicalSide(side, c.Direction())
		switch physical {
		case ComboboxSideTop:
			panel.Margin(0, 0, gap, 0)
		case ComboboxSideLeft:
			panel.Margin(0, gap, 0, 0)
		case ComboboxSideRight:
			panel.Margin(0, 0, 0, gap)
		default:
			panel.Margin(gap, 0, 0, 0)
		}
		if physical == ComboboxSideTop || physical == ComboboxSideBottom {
			offset := p.AlignOffset
			if c.Direction() == ui.RightToLeft {
				offset = -offset
			}
			panel.Left(offset)
		} else {
			panel.Top(p.AlignOffset)
		}
		bounds := anchor.LayoutBounds()
		width := bounds.W
		if !explicit {
			width = max(f.style.list.MinimumWidth, width+28)
		}
		if p.Width > 0 {
			width = max(width, p.Width)
		}
		avail := f.contentAvailable(panel)
		width = min(max(float32(1), width), avail.W)
		panel.Width(width).MaxWidth(avail.W)
		height := p.MaxHeight
		if height <= 0 || math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) {
			height = 288
		}
		f.contentHeight = min(height, avail.H)
		panel.MaxHeight(f.contentHeight)
		if p.Style != nil {
			p.Style(panel)
		}
		previous := f.inContent
		f.inContent = true
		panel.Children(children)
		f.inContent = previous
		if f.s.open {
			outside := panel.PressedOutside()
			if panel.OverlayShortcut(0, ui.KeyEscape) || outside {
				f.s.captureClose(f.s.filterQuery(*f.query))
				f.s.open = false
				if f.p.PopupInput && !outside {
					f.s.trigger.Focus()
				}
			}
		}
	})
	f.s.motion.observe(anchor, panel)
	pose, _ := f.presence()
	panel.IgnoreInput(!f.s.open).AccessHidden(!f.s.open)
	f.s.motion.apply(c, anchor, panel, pose)
	if f.p.PopupInput && f.s.open && (f.justMounted || !f.s.wasOpen) && f.editorElement.Valid() {
		f.editorElement.Focus()
	}
	return panel
}
func comboPhysicalSide(side ComboboxSide, direction ui.Direction) ComboboxSide {
	if side == ComboboxSideInlineStart {
		if direction == ui.RightToLeft {
			return ComboboxSideRight
		}
		return ComboboxSideLeft
	}
	if side == ComboboxSideInlineEnd {
		if direction == ui.RightToLeft {
			return ComboboxSideLeft
		}
		return ComboboxSideRight
	}
	return side
}
func comboAnchors(side ComboboxSide, align ComboboxAlign, direction ui.Direction) (ui.Anchor, ui.Anchor) {
	side = comboPhysicalSide(side, direction)
	if side == ComboboxSideLeft {
		switch align {
		case ComboboxAlignCenter:
			return ui.AnchorLeft, ui.AnchorRight
		case ComboboxAlignEnd:
			return ui.AnchorBottomLeft, ui.AnchorBottomRight
		default:
			return ui.AnchorTopLeft, ui.AnchorTopRight
		}
	}
	if side == ComboboxSideRight {
		switch align {
		case ComboboxAlignCenter:
			return ui.AnchorRight, ui.AnchorLeft
		case ComboboxAlignEnd:
			return ui.AnchorBottomRight, ui.AnchorBottomLeft
		default:
			return ui.AnchorTopRight, ui.AnchorTopLeft
		}
	}
	if side == ComboboxSideTop {
		switch align {
		case ComboboxAlignCenter:
			return ui.AnchorTop, ui.AnchorBottom
		case ComboboxAlignEnd:
			return ui.AnchorTopEnd, ui.AnchorBottomEnd
		default:
			return ui.AnchorTopStart, ui.AnchorBottomStart
		}
	}
	switch align {
	case ComboboxAlignCenter:
		return ui.AnchorBottom, ui.AnchorTop
	case ComboboxAlignEnd:
		return ui.AnchorBottomEnd, ui.AnchorTopEnd
	default:
		return ui.AnchorBottomStart, ui.AnchorTopStart
	}
}
func (f *comboFrame) contentAvailable(panel ui.Element) ui.Rect {
	w, h := f.c.Size()
	available := ui.Rect{W: max(float32(1), w-10), H: max(float32(1), h-10)}
	// The first pass uses the containing window. Native AttachTo measures and
	// flips within it; later passes use its observed side and actual anchor gap.
	a, b := f.s.motion.anchorBounds, f.s.motion.panelBounds
	if b.W > 0 && b.H > 0 {
		switch f.s.motion.attachment.side {
		case comboSideTop:
			available.H = max(float32(1), a.Y-f.contentGap-5)
		case comboSideBottom:
			available.H = max(float32(1), h-a.Y-a.H-f.contentGap-5)
		case comboSideLeft:
			available.W = max(float32(1), a.X-f.contentGap-5)
		case comboSideRight:
			available.W = max(float32(1), w-a.X-a.W-f.contentGap-5)
		}
	}
	return available
}
func (f *comboFrame) finish() {
	defer func() {
		f.alive = false
		f.reveal = nil
		f.highlighted = nil
		f.completed = nil
		f.label = nil
		f.groupLabel = nil
		f.resolveSelection = nil
		f.hosted.onTab = nil
		f.manualEmpty, f.manualItems = nil, nil
	}()
	f.reconcileManual()
	if !f.hosted.detached && f.primary.Valid() && f.primary.FocusLeft() && !comboFocusWithin(f.inputRoot) && !comboFocusWithin(f.triggerRoot) && !comboFocusWithin(f.chipsRoot) && !comboFocusWithin(f.panel) {
		f.s.open, f.s.composing = false, false
		f.s.typeahead, f.s.typeaheadSpace = "", false
	}
	if !f.hosted.detached {
		f.presence()
	}
	if f.s.wasOpen != f.s.open && !f.externalOpen && f.p.OnOpenChange != nil {
		f.p.OnOpenChange(f.s.open)
	}
	if f.boundOpen != nil {
		*f.boundOpen = f.s.open
		f.s.lastBoundOpen = *f.boundOpen
	}
	if !f.s.open && f.hosted.onTab != nil {
		f.hosted.onTab(f.hosted.tab < 0)
	}
	f.s.gridCells = slices.Clone(f.gridCells)
	if keys := f.s.editorKeys; len(keys) > 0 {
		f.s.editorKeys, f.s.editorKeyQuery = nil, ""
		if f.s.open && f.s.enabled && f.editorElement.Valid() {
			f.syncItems()
			for _, key := range keys {
				f.s.moveEditor(key)
			}
			f.c.Invalidate()
		}
	}
	openKey := f.s.openKey
	f.s.openKey = ui.KeyUnknown
	if f.grid && f.s.open && openKey != ui.KeyUnknown {
		selected := f.s.highlightSelected()
		if !selected || !f.virtualized && !slices.ContainsFunc(f.gridCells, func(cell comboGridCell) bool { return cell.key == f.s.active }) {
			f.s.hasActive, f.s.reveal = false, false
			f.s.gridMove(openKey)
		}
		if f.s.hasActive {
			f.c.Invalidate()
		}
	}
	confirmReveal := false
	if f.virtualized && f.s.hasPending {
		if f.s.open && f.s.hasActive && f.s.active == f.s.pending && f.reveal != nil && !f.s.pendingRevealed {
			f.s.pendingRevealed, f.s.reveal = true, true
			confirmReveal = true
		} else {
			f.s.hasPending, f.s.reveal = false, false
		}
	}
	f.updateVirtualReveal(confirmReveal)
	if f.highlighted != nil && (f.s.lastHasActive != f.s.hasActive || f.s.hasActive && f.s.lastActive != f.s.active) {
		f.highlighted(f.s.active, f.s.hasActive)
	}
	f.s.lastActive, f.s.lastHasActive = f.s.active, f.s.hasActive
	if f.grid && f.listElement.Valid() {
		rows, cols := 0, f.s.gridColumns
		if f.virtualized {
			// A uniform virtual grid exposes the full filtered row count even
			// while only a window of Row slots exists in the native tree.
			n := 0
			for _, item := range f.s.items {
				if !item.option.Separator {
					n++
				}
			}
			if n > 0 {
				rows = (n-1)/cols + 1
			}
		}
		for _, cell := range f.gridCells {
			rows, cols = max(rows, cell.row+1), max(cols, cell.column+1)
		}
		f.listElement.RowCount(rows).ColumnCount(cols)
	}
	if f.manual && (f.manualEntries != nil || f.panel.Valid()) {
		f.s.manualOptions = slices.Clone(f.manualEntries)
	}
	if !f.virtualized || f.slotDisabled != nil {
		f.s.slotDisabled = f.slotDisabled
	}
	if f.completed != nil && f.completionReady() && (!f.s.completeInitialized || f.s.completeOpen != f.s.open) {
		f.s.completeOpen, f.s.completeInitialized = f.s.open, true
		f.completed(f.s.open)
	}
	f.s.wasOpen = f.s.open
	f.s.previousQuery = *f.query
	f.s.previousFilterQuery = f.s.filterQuery(*f.query)
	if !f.multiple {
		f.s.previousValue = *f.single
		f.s.previousLabel = f.label(f.single.Value)
	}
	if f.s.open {
		f.s.typeahead, f.s.typeaheadSpace = "", false
	}
	if f.parentGroup != nil {
		primary := groupItem{}
		for _, item := range f.parentGroup.items[f.beforeGroupItems:] {
			if item.element == f.primary {
				primary = item
				break
			}
		}
		f.parentGroup.items = f.parentGroup.items[:f.beforeGroupItems]
		if f.primary.Valid() {
			registerButtonGroupItem(f.c, f.primary, primary)
		}
	}
}

func (f *comboFrame) updateVirtualReveal(confirm bool) {
	s := f.s
	previous := s.virtualPosition
	s.virtualPosition = comboVirtualPosition{}
	if f.virtualized && s.open && s.hasActive {
		columns := 0
		if f.grid {
			columns = s.gridColumns
		}
		index := 0
		for _, entry := range s.items {
			if entry.option.Separator {
				continue
			}
			if entry.option.Value == s.active {
				s.virtualPosition = comboVirtualPosition{key: s.active, index: index, columns: columns, valid: true}
				break
			}
			index++
		}
	}
	position := s.virtualPosition
	if previous != position || !position.valid {
		s.virtualRevealRequested = false
	}
	if !position.valid {
		return
	}
	// A stable highlight follows data or column changes. Scrolling alone keeps
	// the same position and must not pull the viewport back to that highlight.
	moved := previous.valid && previous.key == position.key && previous != position
	if _, rendered := f.slotDisabled[position.key]; rendered {
		s.virtualRevealRequested = false
		if moved {
			s.reveal = true
			f.c.Invalidate()
		}
		return
	}
	if (s.reveal || moved) && f.reveal != nil && (!s.virtualRevealRequested || confirm) {
		// The virtualizer can mount the item later. Its eventual Item build
		// still performs ScrollIntoView, without polling for it each frame.
		s.virtualRevealRequested, s.reveal = true, true
		f.reveal(position.index)
		f.c.Invalidate()
	}
}

// reconcileManual completes only frame-owned native slots. It never calls
// the application's build/render functions a second time or waits for a frame.
func (f *comboFrame) reconcileManual() {
	if !f.manual || f.manualEntries == nil && !f.panel.Valid() {
		return
	}
	f.p.Options = slices.Clone(f.manualEntries)
	f.s.slotDisabled = f.slotDisabled
	if f.resolveSelection != nil {
		f.resolveSelection()
	}
	f.itemsSynced = false
	f.syncItems()
	f.s.hasPending = false
	count := 0
	positions := map[string]int{}
	selected := map[string]bool{}
	for _, entry := range f.s.items {
		if entry.option.Separator {
			continue
		}
		count++
		positions[entry.option.Value] = count
		selected[entry.option.Value] = entry.selected
	}
	for _, empty := range f.manualEmpty {
		if count == 0 {
			empty.element.Padding(8, 0).Children(func() { ui.Text(empty.c, empty.text) })
		} else {
			empty.element.Height(0).IgnoreInput(true).AccessHidden(true)
		}
	}
	if f.listElement.Valid() && f.manualListEmpty != (count == 0) {
		if count == 0 {
			f.listElement.Padding(0)
		} else {
			pad := f.style.list.GroupPad
			if f.hosted.native {
				pad = f.c.Theme().Space(1)
			}
			f.listElement.Padding(pad)
		}
	}
	if f.editorElement.Valid() {
		f.editorElement.ActiveDescendant(ui.Element{})
	}
	for _, item := range f.manualItems {
		position, exists := positions[item.key]
		item.element.PositionInSet(position, count).AccessSelected(selected[item.key])
		if !exists {
			item.element.IgnoreInput(true).AccessHidden(true)
			continue
		}
		active := f.s.hasActive && f.s.active == item.key
		if active != item.active {
			t := theme.TokensOf(item.c)
			if active {
				background, foreground := theme.MenuOf(item.c).Highlight(false)
				item.element.Background(background).TextColor(foreground)
			} else {
				item.element.Background(ui.Transparent).TextColor(t.PopoverForeground)
			}
		}
		if active {
			if f.editorElement.Valid() {
				f.editorElement.ActiveDescendant(item.element)
			}
			if f.s.reveal {
				item.element.ScrollIntoView()
				f.s.reveal = false
			}
		}
		if selected[item.key] {
			size := f.style.list.Icon
			if f.hosted.native {
				size = 16
			}
			item.indicator.Children(func() { indicator.Check(item.c).Size(size, size).FontSize(size) })
		}
	}
}

func comboFocusWithin(element ui.Element) bool { return element.Valid() && element.FocusWithin() }
