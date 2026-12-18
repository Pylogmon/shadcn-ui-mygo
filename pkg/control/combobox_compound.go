package control

import (
	"reflect"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// ComboboxSelection represents a selected value, including a valid zero value.
type ComboboxSelection[T any] struct {
	Value T
	Valid bool
}

// ComboboxState contains the caller-owned selection, query and popup visibility.
type ComboboxState[T any] struct {
	Value  ComboboxSelection[T]
	Values []T
	Query  string
	Open   bool
}

// ComboboxAdapter separates stable widget identity, display, submission and
// selection equality. Key is required. Equal defaults to comparing keys.
// Keep the identity of an item stable while it is in the collection.
type ComboboxAdapter[T any] struct {
	Key       func(T) string
	Label     func(T) string
	FormValue func(T) string
	Equal     func(T, T) bool
	Disabled  func(T) bool
}

func ComboboxStringAdapter() ComboboxAdapter[string] {
	return ComboboxAdapter[string]{Key: func(v string) string { return v }, Label: func(v string) string { return v }, FormValue: func(v string) string { return v }, Equal: func(a, b string) bool { return a == b }}
}
func ComboboxOptionAdapter() ComboboxAdapter[Option] {
	return ComboboxAdapter[Option]{Key: func(v Option) string { return v.Value }, Label: optionLabel, FormValue: func(v Option) string { return v.Value }, Equal: func(a, b Option) bool { return a.Value == b.Value }, Disabled: func(v Option) bool { return v.Disabled }}
}

type ComboboxGroupData[T any] struct {
	Key, Label string
	Items      []T
}
type ComboboxAutoHighlight uint8

const (
	ComboboxHighlightOff ComboboxAutoHighlight = iota
	ComboboxHighlightOnInput
	ComboboxHighlightAlways
)

// ComboboxChange describes a user request. Cancel rejects the proposed change.
type ComboboxChange struct {
	Reason   string
	canceled bool
	openKey  ui.Key
}

func (e *ComboboxChange) Cancel()        { e.canceled = true }
func (e *ComboboxChange) Canceled() bool { return e.canceled }

// OpenKey returns Up or Down when that key triggered this opening.
// Other changes return ui.KeyUnknown.
func (e *ComboboxChange) OpenKey() ui.Key { return e.openKey }

type ComboboxRootProps[T any] struct {
	// Nil Items and Groups register manually rendered Item slots. An explicit
	// empty slice represents an empty data collection.
	Items                                []T
	Groups                               []ComboboxGroupData[T]
	Adapter                              ComboboxAdapter[T]
	Multiple, Disabled, ReadOnly, NoLoop bool
	DisabledSource, ReadOnlySource       func() bool
	// QueryControlled keeps an explicit empty query independent of the chosen
	// label; otherwise external inputs derive that label on mount/value changes.
	QueryControlled bool
	AutoHighlight   ComboboxAutoHighlight
	Locale          string
	Filter          func(T, string) bool
	// Grid enables spatial navigation and grid/gridcell accessibility. Layout
	// remains the caller's: Item geometry supplies its rows and columns.
	Grid bool
	// GridColumns defaults to two for uniform rows. Row slots support ragged rows.
	GridColumns int
	// Virtualized uses caller-rendered indexed items and Reveal to bring an
	// offscreen active index into the external native list's rendered range.
	Virtualized          bool
	Reveal               func(int)
	OnValueChange        func(ComboboxSelection[T], *ComboboxChange)
	OnValuesChange       func([]T, *ComboboxChange)
	OnQueryChange        func(string, *ComboboxChange)
	OnOpenChange         func(bool, *ComboboxChange)
	OnHighlighted        func(ComboboxSelection[T], *ComboboxChange)
	OnOpenChangeComplete func(bool)
	OnChange             func()
}

type ComboboxSide string

const (
	ComboboxSideBottom      ComboboxSide = "bottom"
	ComboboxSideTop         ComboboxSide = "top"
	ComboboxSideLeft        ComboboxSide = "left"
	ComboboxSideRight       ComboboxSide = "right"
	ComboboxSideInlineStart ComboboxSide = "inline-start"
	ComboboxSideInlineEnd   ComboboxSide = "inline-end"
)

type ComboboxAlign string

const (
	ComboboxAlignStart  ComboboxAlign = "start"
	ComboboxAlignCenter ComboboxAlign = "center"
	ComboboxAlignEnd    ComboboxAlign = "end"
)

type ComboboxContentProps struct {
	Side  ComboboxSide
	Align ComboboxAlign
	// Nil uses the source's 6DIP default; a pointer to zero requests no gap.
	SideOffset  *float32
	AlignOffset float32
	// An explicit anchor follows the source data-chips sizing branch, whether
	// it refers to chips or to a caller-supplied native element.
	Anchor           *ui.Element
	Width, MaxHeight float32
	Style            func(ui.Element)
}
type ComboboxInputProps struct {
	Label, Placeholder              string
	Size                            Size
	Invalid, HideTrigger, ShowClear bool
	InvalidSource                   func() bool
	Addons                          InputGroupProps
	OnSubmit                        func()
}
type ComboboxInputParts struct {
	Root, Editor ui.Element
	// TextInput exposes the mounted native editor, including its selection.
	TextInput *ui.TextInputElement
}
type ComboboxTriggerProps struct {
	Label  string
	Button ButtonProps
	// Set any custom Access callback on the element returned by Trigger,
	// after it installs typeahead on the button supplied by Render.
	Render func() ui.Element
}

type ComboboxListProps struct {
	Label  string
	Scroll *ui.ScrollState
}
type ComboboxItemProps struct {
	Disabled bool
}
type ComboboxChipsProps struct {
	Label   string
	Invalid bool
}
type ComboboxChipProps struct {
	HideRemove       bool
	HideRemoveSource func() bool
	RemoveTabStop    bool
}
type ComboboxValueProps struct{ Placeholder string }
type ComboboxValueView[T any] struct {
	Value    ComboboxSelection[T]
	Values   []T
	Multiple bool
}

// ComboboxScope composes input, trigger, content, list and option slots.
type ComboboxScope[T any] struct {
	ctx                  *ui.Context
	model                *ui.Signal[ComboboxState[T]]
	props                ComboboxRootProps[T]
	config               *ui.Memo[ComboboxRootProps[T]]
	look                 comboStyle
	query                *ui.Signal[string]
	items                *ui.Memo[[]comboEntry]
	options              *ui.Signal[[]Option]
	byKey                map[string]T
	filtering            *ui.Signal[bool]
	exitQuery            *ui.Signal[*string]
	active               *ui.Signal[SelectSelection]
	pendingVirtualChoice SelectSelection
	pointerHighlight     bool

	disabled, popupInput, inPopup, hosted, native, freeText bool
	disposed                                                bool
	maxSelected                                             int
	label                                                   string
	maxHeight                                               func() float32
	anchor, trigger, panel, list                            ui.Element
	editor                                                  *ui.TextInputElement
	listScroll                                              *ui.ScrollState
	optionsByKey                                            map[string]ui.Element
	slotsDisabled                                           map[string]bool
	chips                                                   map[string]ui.Element

	group                   string
	grouped                 bool
	row, column             int
	inRow                   bool
	gridCells               map[string]comboGridCell
	onTab                   func(bool)
	openKey                 ui.Key
	closeReason             string
	cancelComplete          func()
	cancelReset             func()
	animated                bool
	lastSelection           *comboEditorSelection
	prefix                  string
	prefixAt                time.Time
	prefixFrom, prefixMatch int
	spaceCommit             bool
}

type comboEditorSelection struct {
	query      string
	start, end int
}

// NewComboboxState creates a signal for the query, open state and selection.
// Set a new Values slice when changing the multiple selection.
func NewComboboxState[T any](initial ComboboxState[T]) *ui.Signal[ComboboxState[T]] {
	initial.Values = slices.Clone(initial.Values)
	return ui.NewSignalFunc(initial, func(a, b ComboboxState[T]) bool {
		return a.Query == b.Query && a.Open == b.Open && reflect.DeepEqual(a.Value, b.Value) &&
			slices.EqualFunc(a.Values, b.Values, func(a, b T) bool { return reflect.DeepEqual(a, b) })
	})
}

func ComboboxRoot[T any](state *ui.Signal[ComboboxState[T]], p ComboboxRootProps[T], build func(*ComboboxScope[T])) {
	mountCombobox(state, normalizeComboboxProps(p), nil, build)
}

// ComboboxRootFrom binds changing collection data, options and callbacks to a
// mounted combobox. Keep the adapter and the composition's slots stable.
func ComboboxRootFrom[T any](state *ui.Signal[ComboboxState[T]], read func() ComboboxRootProps[T], build func(*ComboboxScope[T])) {
	config := ui.NewMemoFunc(func() ComboboxRootProps[T] { return normalizeComboboxProps(read()) }, nil)
	mountCombobox(state, config.Peek(), config, build)
}

func normalizeComboboxProps[T any](p ComboboxRootProps[T]) ComboboxRootProps[T] {
	if p.Adapter.Key == nil {
		panic("control.ComboboxRoot: Adapter.Key is required")
	}
	if len(p.Items) > 0 && len(p.Groups) > 0 {
		panic("control.ComboboxRoot: provide Items or Groups")
	}
	if p.Adapter.Label == nil {
		p.Adapter.Label = p.Adapter.Key
	}
	if p.Adapter.FormValue == nil {
		p.Adapter.FormValue = p.Adapter.Key
	}
	if p.Adapter.Equal == nil {
		key := p.Adapter.Key
		p.Adapter.Equal = func(a, b T) bool { return key(a) == key(b) }
	}
	return p
}

func mountCombobox[T any](state *ui.Signal[ComboboxState[T]], p ComboboxRootProps[T], config *ui.Memo[ComboboxRootProps[T]], build func(*ComboboxScope[T])) {
	if state == nil {
		panic("control.ComboboxRoot: state is required")
	}
	b := &ComboboxScope[T]{
		ctx: ui.Current(), model: state, props: p, config: config, look: comboStyleOf(ui.Untrack(theme.TokensOf).Style),
		byKey: make(map[string]T), filtering: ui.NewSignal(false), active: ui.NewSignal(SelectSelection{}),
		exitQuery:    ui.NewSignal[*string](nil),
		optionsByKey: make(map[string]ui.Element), slotsDisabled: make(map[string]bool),
		chips: make(map[string]ui.Element), gridCells: make(map[string]comboGridCell),
		animated: ui.Untrack(theme.MenuOf).Animated(),
	}
	b.options = ui.NewSignalFunc([]Option(nil), slices.Equal).OwnedWrite()
	b.installOptions()
	if config != nil {
		ui.WatchFunc(config.Get, func(current, previous ComboboxRootProps[T]) {
			b.props = current
			if current.Items != nil || current.Groups != nil || previous.Items != nil || previous.Groups != nil {
				b.installOptions()
			}
		}, nil)
	}
	v := state.Peek()
	b.query = ui.NewSignal(v.Query)
	b.items = ui.NewMemoFunc(func() []comboEntry {
		model := b.model.Get()
		options := b.options.Get()
		current := b.currentProps()
		p := ComboboxWithProps{Options: options, Locale: current.Locale, MaxSelected: b.maxSelected}
		if current.Filter != nil {
			p.Filter = func(o Option, query string) bool { return current.Filter(b.byKey[o.Value], query) }
		}
		query := model.Query
		if exiting := b.exitQuery.Get(); exiting != nil && !model.Open {
			query = *exiting
		}
		return comboEntries(p, query, b.filtering.Get(), b.selectedKeys(model, options))
	}, slices.Equal)
	build(b)
	ui.Watch(func() string { return b.editorQuery(b.model.Get()) }, func(query, _ string) { b.query.Set(query) })
	ui.Watch(b.query.Get, func(query, _ string) {
		if b.editor != nil && query != b.editorQuery(b.model.Peek()) {
			b.updateEditor()
		}
	})
	ui.Watch(func() bool { return b.model.Get().Open }, func(open, previous bool) {
		if open && b.cancelReset != nil {
			b.cancelReset()
			b.cancelReset = nil
			b.exitQuery.Set(nil)
		}
		if !open {
			if previous {
				b.cleanClose(b.closeReason)
				b.closeReason = ""
			}
		}
		if b.hosted || b.props.OnOpenChangeComplete == nil {
			return
		}
		if b.cancelComplete != nil {
			b.cancelComplete()
		}
		delay := comboMotionDuration
		if !b.animated || motion.ReducedIn(b.ctx) {
			delay = 0
		}
		b.cancelComplete = b.ctx.After(delay, func() {
			b.cancelComplete = nil
			if complete := b.props.OnOpenChangeComplete; complete != nil {
				complete(open)
			}
		})
	})
	ui.OnCleanup(func() {
		b.disposed = true
		if b.cancelComplete != nil {
			b.cancelComplete()
		}
		if b.cancelReset != nil {
			b.cancelReset()
		}
	})
}

func (b *ComboboxScope[T]) installOptions() {
	clear(b.byKey)
	p := b.props
	var options []Option
	add := func(item T, group string) {
		o := b.describe(item, group)
		if _, exists := b.byKey[o.Value]; exists {
			panic("control.ComboboxRoot: duplicate item key " + o.Value)
		}
		b.byKey[o.Value] = item
		options = append(options, o)
	}
	for _, item := range p.Items {
		add(item, "")
	}
	groups := make(map[string]bool)
	for _, g := range p.Groups {
		if groups[g.Key] {
			panic("control.ComboboxRoot: duplicate group key " + g.Key)
		}
		groups[g.Key] = true
		for _, item := range g.Items {
			add(item, g.Key)
		}
	}
	b.options.Set(options)
}

func (b *ComboboxScope[T]) currentProps() ComboboxRootProps[T] {
	if b.config != nil {
		return b.config.Get()
	}
	return b.props
}

func (b *ComboboxScope[T]) readOnly() bool {
	p := b.currentProps()
	return p.ReadOnly || p.ReadOnlySource != nil && p.ReadOnlySource()
}

func (b *ComboboxScope[T]) isDisabled() bool {
	p := b.currentProps()
	return b.disabled || p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

func (b *ComboboxScope[T]) blocked() bool {
	return b.isDisabled() || b.readOnly()
}

func (b *ComboboxScope[T]) editorQuery(state ComboboxState[T]) string {
	if !b.popupInput && !b.props.Multiple && !b.props.QueryControlled && state.Value.Valid && state.Query == "" {
		return b.props.Adapter.Label(state.Value.Value)
	}
	return state.Query
}

func (b *ComboboxScope[T]) describe(value T, group string) Option {
	o := Option{Value: b.props.Adapter.Key(value), Label: b.props.Adapter.Label(value), Group: group}
	if b.props.Adapter.Disabled != nil {
		o.Disabled = b.props.Adapter.Disabled(value)
	}
	return o
}

func (b *ComboboxScope[T]) selectedKeys(state ComboboxState[T], options []Option) []string {
	values := state.Values
	if !b.props.Multiple {
		if !state.Value.Valid {
			return nil
		}
		values = []T{state.Value.Value}
	}
	keys := make([]string, 0, len(values))
	for _, v := range values {
		key := b.props.Adapter.Key(v)
		for _, o := range options {
			if !o.Separator && b.props.Adapter.Equal(v, b.byKey[o.Value]) {
				key = o.Value
				break
			}
		}
		if item, ok := b.byKey[key]; ok && !b.props.Adapter.Equal(v, item) {
			continue
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func (b *ComboboxScope[T]) hasSelection() bool {
	v := b.model.Get()
	if b.props.Multiple {
		return len(v.Values) != 0
	}
	return v.Value.Valid
}

func (b *ComboboxScope[T]) setValue(next ComboboxSelection[T], reason string) bool {
	state := b.model.Peek()
	if state.Value.Valid == next.Valid && (!next.Valid || b.props.Adapter.Equal(state.Value.Value, next.Value)) {
		return true
	}
	e := &ComboboxChange{Reason: reason}
	if b.props.OnValueChange != nil {
		b.props.OnValueChange(next, e)
	}
	if e.Canceled() {
		return false
	}
	state = b.model.Peek()
	state.Value = next
	b.model.Set(state)
	b.changed()
	return true
}

func (b *ComboboxScope[T]) setValues(next []T, reason string) bool {
	if slices.EqualFunc(b.model.Peek().Values, next, b.props.Adapter.Equal) {
		return true
	}
	e := &ComboboxChange{Reason: reason}
	if b.props.OnValuesChange != nil {
		b.props.OnValuesChange(slices.Clone(next), e)
	}
	if e.Canceled() {
		return false
	}
	state := b.model.Peek()
	state.Values = next
	b.model.Set(state)
	b.changed()
	return true
}

func (b *ComboboxScope[T]) changed() {
	target := b.trigger
	if !target.Valid() {
		target = b.anchor
	}
	target.SetChanged()
	if b.props.OnChange != nil {
		b.props.OnChange()
	}
}

func (b *ComboboxScope[T]) setQuery(query, reason string) bool {
	state := b.model.Peek()
	if state.Query != query {
		e := &ComboboxChange{Reason: reason}
		if b.props.OnQueryChange != nil {
			b.props.OnQueryChange(query, e)
		}
		if e.Canceled() {
			b.query.Set(b.model.Peek().Query)
			return false
		}
		state = b.model.Peek()
		state.Query = query
		b.model.Set(state)
	}
	b.query.Set(query)
	return true
}

func (b *ComboboxScope[T]) setOpen(open bool, reason string, key ui.Key) bool {
	if open && b.blocked() {
		return false
	}
	state := b.model.Peek()
	if state.Open == open {
		return true
	}
	e := &ComboboxChange{Reason: reason, openKey: key}
	if b.props.OnOpenChange != nil {
		b.props.OnOpenChange(open, e)
	}
	if e.Canceled() {
		return false
	}
	b.openKey = key
	b.prefix = ""
	if !open {
		b.closeReason = reason
		b.pendingVirtualChoice = SelectSelection{}
	}
	state = b.model.Peek()
	state.Open = open
	b.model.Set(state)
	return true
}

func (b *ComboboxScope[T]) cleanClose(reason string) {
	b.active.Set(SelectSelection{})
	b.pointerHighlight = false
	if b.hosted {
		b.filtering.Set(false)
		return
	}
	if b.popupInput && (reason == "escape-key" || reason == "item-press" || reason == "focus-out" || reason == "submit" || reason == "" && b.panel.FocusWithin()) {
		b.trigger.Focus()
	}
	query := b.model.Peek().Query
	deferReset := b.animated && !motion.ReducedIn(b.ctx) && !b.ctx.WindowHidden().Get()
	if deferReset && b.filtering.Peek() {
		b.exitQuery.Set(&query)
	}
	if b.props.Multiple && !b.popupInput {
		b.setQuery("", "close-reset")
	}
	reset := func() {
		b.cancelReset = nil
		b.exitQuery.Set(nil)
		b.filtering.Set(false)
		b.lastSelection = nil
		model := b.model.Peek()
		if model.Open || model.Query != query {
			return
		}
		switch {
		case b.popupInput || b.props.Multiple:
			b.setQuery("", "close-reset")
		case !b.freeText:
			label := ""
			if model.Value.Valid {
				label = b.props.Adapter.Label(model.Value.Value)
			}
			b.setQuery(label, "close-reset")
		}
	}
	if deferReset {
		b.cancelReset = b.ctx.After(comboMotionDuration, reset)
	} else {
		reset()
	}
}

func (b *ComboboxScope[T]) updateEditor() {
	if b.blocked() || b.editor.Composing() || !b.setQuery(b.query.Peek(), "input-change") {
		return
	}
	b.filtering.Set(true)
	if !b.props.Multiple && !b.popupInput && !b.freeText && b.query.Peek() == "" {
		b.setValue(ComboboxSelection[T]{}, "input-clear")
	}
	if b.setOpen(true, "input-change", ui.KeyUnknown) {
		if b.props.AutoHighlight != ComboboxHighlightOff && comboTrimQuery(b.query.Peek()) != "" {
			b.move(1, true)
		} else {
			b.highlight(SelectSelection{}, "input-change", false)
		}
	}
}

func (b *ComboboxScope[T]) choose(key string) {
	if b.blocked() {
		return
	}
	var entry comboEntry
	found := false
	for _, e := range b.items.Peek() {
		if e.option.Value == key && !e.option.Separator && b.available(e) {
			entry, found = e, true
			break
		}
	}
	if !found {
		return
	}
	value := b.byKey[key]
	state := b.model.Peek()
	filtered := b.filtering.Peek() && comboTrimQuery(state.Query) != ""
	if b.props.Multiple {
		values := slices.Clone(state.Values)
		if slices.ContainsFunc(values, func(v T) bool { return b.props.Adapter.Equal(v, value) }) {
			values = slices.DeleteFunc(values, func(v T) bool { return b.props.Adapter.Equal(v, value) })
		} else {
			values = append(values, value)
		}
		if !b.setValues(values, "item-press") {
			return
		}
		if filtered {
			if !b.popupInput {
				b.setOpen(false, "item-press", ui.KeyUnknown)
			} else {
				b.setQuery("", "item-press")
				b.filtering.Set(false)
			}
		}
	} else {
		if !b.setValue(ComboboxSelection[T]{value, true}, "item-press") {
			return
		}
		if !b.popupInput {
			query := entry.option.Label
			if b.freeText {
				query = b.props.Adapter.Key(value)
			}
			b.setQuery(query, "item-press")
		}
		b.setOpen(false, "item-press", ui.KeyUnknown)
	}
}

func (b *ComboboxScope[T]) available(e comboEntry) bool {
	return !e.option.Separator && !e.option.Disabled && !b.slotsDisabled[e.option.Value]
}

func (b *ComboboxScope[T]) highlight(next SelectSelection, reason string, reveal bool) {
	if next != b.active.Peek() {
		b.pendingVirtualChoice = SelectSelection{}
		e := &ComboboxChange{Reason: reason}
		if b.props.OnHighlighted != nil {
			b.props.OnHighlighted(ComboboxSelection[T]{Value: b.byKey[next.Value], Valid: next.Valid}, e)
		}
		if e.Canceled() {
			return
		}
		b.active.Set(next)
	}
	if b.editor != nil {
		b.editor.Element.ActiveDescendant(b.optionsByKey[next.Value])
	}
	if !next.Valid || !reveal || b.props.Virtualized {
		return
	}
	if row := b.optionsByKey[next.Value]; row.Valid() {
		b.revealRow(next.Value, row)
	}
}

func (b *ComboboxScope[T]) revealRow(key string, row ui.Element) {
	list, scroll := b.list, b.listScroll
	if !list.Valid() || scroll == nil {
		return
	}
	b.ctx.Post(func() {
		if b.list != list || !list.Valid() || b.optionsByKey[key] != row || b.active.Peek() != (SelectSelection{key, true}) {
			return
		}
		view, item := list.LayoutBounds(), row.LayoutBounds()
		if item.H <= 0 {
			_, item.H = row.MeasureWithin(view.W, 1e30)
		}
		if view.H <= 0 || item.H <= 0 {
			return
		}
		if item.Y < view.Y {
			scroll.ScrollTo(scroll.X(), scroll.Y()+item.Y-view.Y)
		} else if item.Y+item.H > view.Y+view.H {
			scroll.ScrollTo(scroll.X(), scroll.Y()+item.Y+item.H-view.Y-view.H)
		}
	})
}

func (b *ComboboxScope[T]) move(delta int, edge bool) {
	items := b.items.Peek()
	n := len(items)
	active := b.active.Peek()
	index := -1
	if delta < 0 {
		index = n
	}
	if !edge && active.Valid {
		if i := slices.IndexFunc(items, func(e comboEntry) bool { return !e.option.Separator && e.option.Value == active.Value }); i >= 0 {
			index = i
		}
	}
	step := delta
	b.pointerHighlight = false
	for attempt := 0; attempt < n; attempt++ {
		index += step
		if index < 0 || index >= n {
			if edge || b.props.NoLoop {
				break
			}
			if b.props.AutoHighlight == ComboboxHighlightOff {
				b.highlight(SelectSelection{}, "keyboard", false)
				return
			}
			index = (index + n) % n
		}
		if entry := items[index]; b.available(entry) {
			b.highlight(SelectSelection{entry.option.Value, true}, "keyboard", true)
			return
		}
	}
	if active.Valid && !slices.ContainsFunc(items, func(entry comboEntry) bool { return entry.option.Value == active.Value && b.available(entry) }) {
		b.highlight(SelectSelection{}, "keyboard", false)
	}
}

func (b *ComboboxScope[T]) focusOpening() {
	if b.editor != nil && b.popupInput {
		b.editor.Focus()
	}
	for _, e := range b.items.Peek() {
		if e.selected && !e.option.Separator {
			b.highlight(SelectSelection{e.option.Value, true}, "opening", true)
			return
		}
	}
	if b.props.Grid && (b.openKey == ui.KeyUp || b.openKey == ui.KeyDown) && b.gridMove(b.openKey) {
		return
	}
	if b.openKey == ui.KeyUp {
		b.move(-1, true)
	} else if b.openKey == ui.KeyDown || b.props.AutoHighlight == ComboboxHighlightAlways {
		b.move(1, true)
	}
}

func (b *ComboboxScope[T]) editorKey(key ui.TextKey) bool {
	if b.blocked() {
		return false
	}
	open := b.model.Peek().Open
	if open && key.Key == ui.KeyTab && key.Mods&^ui.Shift == 0 {
		return b.tabFromContent(key.Mods&ui.Shift != 0)
	}
	if key.Mods != 0 {
		return false
	}
	if (key.Key == ui.KeyDown || key.Key == ui.KeyUp) && !open && b.setOpen(true, "trigger-key", key.Key) {
		return true
	}
	if open && b.gridMove(key.Key) {
		return true
	}
	switch key.Key {
	case ui.KeyUp, ui.KeyDown:
		if open {
			delta := 1
			if key.Key == ui.KeyUp {
				delta = -1
			}
			b.move(delta, false)
			return true
		}
	case ui.KeyEnter:
		if open {
			if current := b.active.Peek(); current.Valid {
				if b.props.Virtualized && !b.optionsByKey[current.Value].Valid() && b.props.Reveal != nil {
					b.revealChoice(current)
					return true
				}
				for _, entry := range b.items.Peek() {
					if !entry.option.Separator && entry.option.Value == current.Value && (b.available(entry) || entry.selected) {
						b.choose(current.Value)
						return true
					}
				}
			}
			b.setOpen(false, "submit", ui.KeyUnknown)
		}
	case ui.KeyEscape:
		if open {
			b.setOpen(false, "escape-key", ui.KeyUnknown)
			return true
		}
		if !b.popupInput && !b.props.Multiple && !b.freeText && !b.props.QueryControlled && b.model.Peek().Value.Valid {
			if b.setValue(ComboboxSelection[T]{}, "escape-key") {
				b.setQuery("", "escape-key")
			}
			return true
		}
	case ui.KeyLeft, ui.KeyRight, ui.KeyBackspace:
		return b.editChips(key.Key)
	}
	return false
}

func (b *ComboboxScope[T]) revealChoice(choice SelectSelection) {
	b.pendingVirtualChoice = choice
	scroll := b.listScroll
	var startX, startY float32
	if scroll != nil {
		startX, startY = scroll.X(), scroll.Y()
	}
	b.props.Reveal(b.HighlightedIndex())
	// The native scroll position and its rows are projected during layout.
	// Retry after that frame, and allow one more projection if it moved.
	var follow func(ui.Frame) bool
	frames := 0
	follow = func(ui.Frame) bool {
		frames++
		b.ctx.Post(func() {
			if b.disposed || b.pendingVirtualChoice != choice {
				return
			}
			if b.optionsByKey[choice.Value].Valid() {
				b.pendingVirtualChoice = SelectSelection{}
				b.choose(choice.Value)
			} else if frames == 1 && scroll != nil && (scroll.X() != startX || scroll.Y() != startY) {
				ui.OnFrame(follow)
			} else {
				b.pendingVirtualChoice = SelectSelection{}
			}
		})
		return false
	}
	ui.OnFrame(follow)
}

func (b *ComboboxScope[T]) tabFromContent(backward bool) bool {
	if !b.setOpen(false, "focus-out", ui.KeyUnknown) {
		return true
	}
	if b.onTab != nil {
		b.onTab(backward)
		return true
	}
	return false
}

func (b *ComboboxScope[T]) HighlightedIndex() int {
	active := b.active.Get()
	if !active.Valid {
		return -1
	}
	index := 0
	for _, e := range b.items.Get() {
		if e.option.Separator {
			continue
		}
		if e.option.Value == active.Value {
			return index
		}
		index++
	}
	return -1
}

func (b *ComboboxScope[T]) FormValues() []string {
	if b.disposed {
		panic("control.ComboboxScope: slots must be built during ComboboxRoot")
	}
	state := b.model.Get()
	if b.props.Multiple {
		result := make([]string, 0, len(state.Values))
		for _, value := range state.Values {
			result = append(result, b.props.Adapter.FormValue(value))
		}
		return result
	}
	if state.Value.Valid {
		return []string{b.props.Adapter.FormValue(state.Value.Value)}
	}
	return nil
}
