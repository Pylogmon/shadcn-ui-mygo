package control

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/typeahead"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// SelectSelection distinguishes no selection from a selected empty identity.
type SelectSelection struct {
	Value string
	Valid bool
}

// SelectState holds the caller-owned selection and popup visibility.
type SelectState struct {
	Value  SelectSelection
	Values []string
	Open   bool
}

// SelectChange describes a user request. Cancel preserves the current value.
type SelectChange struct {
	Reason   string
	canceled bool
}

func (e *SelectChange) Cancel()        { e.canceled = true }
func (e *SelectChange) Canceled() bool { return e.canceled }

type SelectRootProps struct {
	// Nil Options registers manually rendered Item slots. Non-nil Options also
	// supplies closed-trigger labels and typeahead before content is opened.
	Options       []Option
	OptionsSource func() []Option
	// UnselectedValue identifies an optional item which clears the single
	// selection. Without it, an empty string is an ordinary valid identity.
	UnselectedValue              *string
	Multiple, Disabled, ReadOnly bool
	DisabledSource               func() bool
	ReadOnlySource               func() bool
	OnValueChange                func(SelectSelection, *SelectChange)
	OnValuesChange               func([]string, *SelectChange)
	OnOpenChange                 func(bool, *SelectChange)
	OnChange                     func()
	// SkipDisabled keeps disabled rows out of arrow-key navigation.
	SkipDisabled bool
}

type SelectTriggerProps struct {
	Label                         string
	Size                          Size
	FontSize                      float32
	FontSizeSource                func() float32
	Disabled, Invalid             bool
	DisabledSource, InvalidSource func() bool
	// Render supplies an actual native button. The slot installs select roles,
	// input and focus behavior; its visuals still belong to the application.
	Render func() ui.Element
}

type SelectValueProps struct{ Placeholder string }
type SelectValueView struct {
	Value    SelectSelection
	Values   []string
	Options  []Option
	Multiple bool
}

type SelectSide string
type SelectAlign string

const (
	SelectSideBottom      SelectSide  = "bottom"
	SelectSideTop         SelectSide  = "top"
	SelectSideLeft        SelectSide  = "left"
	SelectSideRight       SelectSide  = "right"
	SelectSideInlineStart SelectSide  = "inline-start"
	SelectSideInlineEnd   SelectSide  = "inline-end"
	SelectAlignStart      SelectAlign = "start"
	SelectAlignCenter     SelectAlign = "center"
	SelectAlignEnd        SelectAlign = "end"
)

type SelectContentProps struct {
	Side  SelectSide
	Align SelectAlign
	// Nil uses the fixed wrapper's 4-DIP offset and item-aligned layout. False
	// opts into ordinary side placement and the source's 100ms content motion.
	SideOffset                   *float32
	AlignItemWithTrigger         *bool
	AlignItemWithTriggerSource   func() bool
	AlignOffset                  float32
	Width, MaxHeight             float32
	WidthSource, MaxHeightSource func() float32
	DirectionSource              func() ui.Direction
	// FontSize overrides styled list text; zero follows the trigger's font.
	FontSize float32
	Anchor   *ui.Element
	Style    func(ui.Element)
}

type SelectListProps struct {
	Label  string
	Scroll *ui.ScrollState
}
type SelectItemProps struct {
	Label          string
	Disabled       bool
	DisabledSource func() bool
}

// SelectScope builds the trigger and the independently composable list slots.
type SelectScope struct {
	ctx     *ui.Context
	model   *ui.Signal[SelectState]
	props   SelectRootProps
	profile selectstyle.Profile
	options *ui.Signal[[]Option]
	active  *ui.Signal[SelectSelection]
	scroll  *ui.ScrollState

	manualOptions                      []Option
	trigger, value, panel, list, group ui.Element
	groupDisabled                      func() bool
	rows                               map[string]selectRow
	optionDisabled                     map[string]func() bool
	rowOrder                           []string
	updateRows                         func(removed, restoreFocus bool)
	renderedOptions                    func() []Option
	reconcilingRows                    bool
	arrows                             [2]selectArrow
	arrowAt                            int
	reveal                             SelectSelection
	maxHeight                          func() float32
	font, contentFont                  func() float32
	triggerDisabled                    func() bool
	inheritedDisabled                  *ui.Signal[bool]
	implicitLabel, hosted              bool
	openDirection                      int
	openedByTouch                      *ui.Signal[bool]
	touchPress, capture, pressHandled  bool
	pressStarted                       time.Time
	pressAt                            ui.Point
	pointer                            *ui.Signal[SelectHostedPointer]
	onTab                              func(bool)

	typeahead                      string
	typeaheadAt                    time.Time
	typeaheadStart, typeaheadMatch SelectSelection
	spaceCommit                    bool
	disposed                       bool
}

type selectRow struct {
	element, text           ui.Element
	group                   ui.Element
	option                  Option
	disabled, groupDisabled func() bool
}

type selectArrow struct {
	element     ui.Element
	visible     func() bool
	start, stop func()
}

const selectTypeaheadTimeout = 750 * time.Millisecond

func NewSelectState(initial SelectState) *ui.Signal[SelectState] {
	initial.Values = slices.Clone(initial.Values)
	return ui.NewSignalFunc(initial, func(a, b SelectState) bool {
		return a.Value == b.Value && a.Open == b.Open && slices.Equal(a.Values, b.Values)
	})
}

func SelectRoot(state *ui.Signal[SelectState], p SelectRootProps, build func(*SelectScope)) {
	if state == nil {
		panic("control.SelectRoot: state is required")
	}
	options := ui.Untrack(func() []Option {
		if p.OptionsSource != nil {
			return p.OptionsSource()
		}
		return p.Options
	})
	validateSelectOptions(options)
	b := &SelectScope{
		ctx: ui.Current(), model: state, props: p, profile: selectstyle.Of(ui.Untrack(theme.TokensOf).Style),
		options: ui.NewSignalFunc(slices.Clone(options), slices.Equal), active: ui.NewSignal(SelectSelection{}), scroll: ui.NewScrollState(),
		rows: make(map[string]selectRow), openedByTouch: ui.NewSignal(false),
		pointer: ui.NewSignal(SelectHostedPointer{}), optionDisabled: make(map[string]func() bool),
	}
	if p.OptionsSource != nil {
		ui.WatchFunc(p.OptionsSource, func(items, _ []Option) {
			validateSelectOptions(items)
			b.options.Set(slices.Clone(items))
		}, slices.Equal)
	}
	build(b)
	ui.OnCleanup(func() { b.disposed = true })
}

func validateSelectOptions(options []Option) {
	seen := make(map[string]bool, len(options))
	for _, o := range options {
		if o.Separator {
			continue
		}
		if seen[o.Value] {
			panic("control.SelectRoot: duplicate item identity " + o.Value)
		}
		seen[o.Value] = true
	}
}

func (b *SelectScope) isDisabled() bool {
	return b.ownDisabled() || b.inheritedDisabled != nil && b.inheritedDisabled.Get()
}

func (b *SelectScope) ownDisabled() bool {
	return b.props.Disabled || b.props.DisabledSource != nil && b.props.DisabledSource() ||
		b.triggerDisabled != nil && b.triggerDisabled()
}

func (b *SelectScope) readOnly() bool {
	return b.props.ReadOnly || b.props.ReadOnlySource != nil && b.props.ReadOnlySource()
}

func (b *SelectScope) disabled() bool { return b.isDisabled() || b.readOnly() }

func (b *SelectScope) setOpen(open bool, reason string) bool {
	if b.disabled() && open {
		return false
	}
	state := b.model.Peek()
	if state.Open == open {
		return true
	}
	e := &SelectChange{Reason: reason}
	if b.props.OnOpenChange != nil {
		b.props.OnOpenChange(open, e)
	}
	if e.Canceled() {
		return false
	}
	b.typeahead = ""
	state = b.model.Peek()
	state.Open = open
	b.model.Set(state)
	if !open && b.trigger.Valid() && (reason == "escape-key" || reason == "item-press") {
		b.trigger.Focus()
	}
	return true
}

func (b *SelectScope) selection(state SelectState) SelectSelection {
	if b.props.Multiple {
		if n := len(state.Values); n != 0 {
			return SelectSelection{state.Values[n-1], true}
		}
		return SelectSelection{}
	}
	if !state.Value.Valid && b.props.UnselectedValue != nil {
		return SelectSelection{*b.props.UnselectedValue, true}
	}
	return state.Value
}

func (b *SelectScope) isSelected(state SelectState, value string) bool {
	if b.props.Multiple {
		return slices.Contains(state.Values, value)
	}
	selection := b.selection(state)
	return selection.Valid && selection.Value == value
}

func (b *SelectScope) available(o Option) bool {
	if o.Separator || o.Disabled {
		return false
	}
	disabled := b.optionDisabled[o.Value]
	return disabled == nil || !disabled()
}

func (b *SelectScope) currentOptions() []Option {
	if b.renderedOptions != nil {
		return b.renderedOptions()
	}
	if b.props.OptionsSource != nil {
		return b.props.OptionsSource()
	}
	return b.registeredOptions()
}

func (b *SelectScope) registeredOptions() []Option {
	if b.manualOptions != nil {
		return b.manualOptions
	}
	return b.options.Peek()
}

func (b *SelectScope) choose(value string, reason string) {
	if b.disabled() {
		return
	}
	state := b.model.Peek()
	option := slices.IndexFunc(b.currentOptions(), func(o Option) bool {
		return o.Value == value && b.available(o)
	})
	if option < 0 {
		return
	}
	e := &SelectChange{Reason: reason}
	if b.props.Multiple {
		values := slices.Clone(state.Values)
		if slices.Contains(values, value) {
			values = slices.DeleteFunc(values, func(v string) bool { return v == value })
		} else {
			values = append(values, value)
		}
		if b.props.OnValuesChange != nil {
			b.props.OnValuesChange(slices.Clone(values), e)
		}
		if !e.Canceled() {
			state = b.model.Peek()
			state.Values = values
			b.model.Set(state)
			b.changed()
		}
		return
	}
	next := SelectSelection{value, true}
	if b.props.UnselectedValue != nil && value == *b.props.UnselectedValue {
		next = SelectSelection{}
	}
	if b.props.OnValueChange != nil {
		b.props.OnValueChange(next, e)
	}
	if !e.Canceled() {
		state = b.model.Peek()
		if state.Value != next {
			state.Value = next
			b.model.Set(state)
			b.changed()
		}
	}
	if reason != "typeahead" {
		b.setOpen(false, reason)
	}
}

func (b *SelectScope) changed() {
	b.trigger.SetChanged()
	if b.props.OnChange != nil {
		b.props.OnChange()
	}
}

func (b *SelectScope) focus(selection SelectSelection, reveal bool) {
	if b.active.Peek() != selection {
		b.active.Set(selection)
	}
	b.reveal = SelectSelection{}
	if row, exists := b.rows[selection.Value]; selection.Valid && exists {
		row.element.Focus(ui.FocusOptions{PreventScroll: true})
		if reveal {
			b.reveal = selection
			b.revealRow(selection)
		}
		return
	}
	b.panel.Focus()
}

func (b *SelectScope) revealRow(selection SelectSelection) {
	row, viewport := b.rows[selection.Value].element.LayoutBounds(), b.list.LayoutBounds()
	if viewport.H <= 0 || row.H <= 0 || !b.list.Valid() {
		return
	}
	start, end := viewport.Y, viewport.Y+viewport.H
	current, last := b.scroll.Y(), b.scroll.MaxY()
	y := current
	if len(b.rowOrder) > 0 && b.rowOrder[0] == selection.Value {
		y = 0
	} else if len(b.rowOrder) > 0 && b.rowOrder[len(b.rowOrder)-1] == selection.Value {
		y = last
	} else {
		if b.arrows[0].visible != nil && b.arrows[0].visible() {
			start += b.profile.ArrowHeight()
		}
		if b.arrows[1].visible != nil && b.arrows[1].visible() {
			end -= b.profile.ArrowHeight()
		}
		if row.Y < start {
			y += row.Y - start
		} else if bottom := row.Y + max(row.H, b.profile.OptionHeight(b.contentFont())); bottom > end {
			y += bottom - end
		}
	}
	if y = min(max(y, 0), last); y != current {
		b.scroll.ScrollTo(b.scroll.X(), y)
	}
}

func (b *SelectScope) move(delta int, edge bool) {
	items := b.rowOrder
	i := -1
	if delta < 0 {
		i = len(items)
	}
	active := b.active.Peek()
	if !edge && active.Valid {
		if at := slices.Index(items, active.Value); at >= 0 {
			i = at
		}
	}
	for at := i + delta; at >= 0 && at < len(items); at += delta {
		row := b.rows[items[at]]
		if row.element.Valid() && (row.groupDisabled == nil || !row.groupDisabled()) &&
			(row.disabled == nil || !row.disabled() || !edge && !b.props.SkipDisabled) {
			b.focus(SelectSelection{items[at], true}, true)
			return
		}
	}
}

func (b *SelectScope) focusOpening() {
	state := b.model.Peek()
	active := b.selection(state)
	if active.Valid && slices.ContainsFunc(b.registeredOptions(), func(o Option) bool {
		return o.Value == active.Value && b.available(o)
	}) && b.rows[active.Value].element.Valid() {
		b.focus(active, true)
		return
	}
	b.focus(SelectSelection{}, false)
	direction := b.openDirection
	if direction == 0 {
		direction = 1
	}
	b.move(direction, true)
}

func (b *SelectScope) searchClient() *typeahead.Client {
	return &typeahead.Client{Commit: func(text string) {
		if b.spaceCommit && text == " " {
			b.spaceCommit = false
			return
		}
		b.spaceCommit = false
		if !b.disabled() && b.ctx.Modifiers()&^ui.Shift == 0 && (b.model.Peek().Open || !b.props.Multiple) {
			b.match(text)
		}
	}}
}

func (b *SelectScope) key(ev ui.KeyEvent) bool {
	if b.disabled() || ev.Mods&^ui.Shift != 0 {
		return false
	}
	if b.reconcilingRows && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
		return true
	}
	open := b.model.Peek().Open
	if open && ev.Key == ui.KeyTab {
		if !b.setOpen(false, "focus-out") {
			return true
		}
		if b.onTab != nil {
			b.onTab(ev.Mods&ui.Shift != 0)
			return true
		}
		b.trigger.Focus()
		return false
	}
	if ev.Key == ui.KeySpace && (open || !b.props.Multiple) && b.typeahead != "" && b.ctx.Now().Sub(b.typeaheadAt) < selectTypeaheadTimeout {
		b.match(" ")
		b.spaceCommit = true
		return true
	}
	if ev.Mods != 0 {
		return false
	}
	if !open {
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp, ui.KeyEnter, ui.KeySpace:
			b.openDirection = 1
			if ev.Key == ui.KeyUp {
				b.openDirection = -1
			}
			b.openedByTouch.Set(false)
			b.setOpen(true, "trigger-key")
			return true
		}
		return false
	}
	switch ev.Key {
	case ui.KeyEscape:
		b.setOpen(false, "escape-key")
	case ui.KeyDown:
		b.stopArrows()
		b.move(1, false)
	case ui.KeyUp:
		b.stopArrows()
		b.move(-1, false)
	case ui.KeyHome:
		b.stopArrows()
		b.move(1, true)
	case ui.KeyEnd:
		b.stopArrows()
		b.move(-1, true)
	case ui.KeyEnter, ui.KeySpace:
		if active := b.active.Peek(); active.Valid {
			b.choose(active.Value, "item-press")
		}
	default:
		return false
	}
	return true
}

func (b *SelectScope) match(text string) {
	now := b.ctx.Now()
	options := b.currentOptions()
	state := b.model.Peek()
	if now.Sub(b.typeaheadAt) >= selectTypeaheadTimeout {
		b.typeahead = ""
	}
	b.typeaheadAt = now
	lower := cases.Lower(language.Und)
	if b.typeahead == "" {
		b.typeaheadStart = b.active.Peek()
		if selected := b.selection(state); selected.Valid {
			b.typeaheadStart = selected
		}
	} else if b.typeahead == text && utf8.RuneCountInString(text) == 1 && !slices.ContainsFunc(options, func(o Option) bool {
		if !b.available(o) {
			return false
		}
		label := optionLabel(o)
		first, width := utf8.DecodeRuneInString(label)
		second, _ := utf8.DecodeRuneInString(label[width:])
		return width < len(label) && lower.String(string(first)) == lower.String(string(second))
	}) {
		b.typeahead = ""
		b.typeaheadStart = b.typeaheadMatch
	}
	b.typeahead += text
	prefix := lower.String(b.typeahead)
	start := slices.IndexFunc(options, func(o Option) bool {
		return b.typeaheadStart.Valid && !o.Separator && o.Value == b.typeaheadStart.Value
	})
	for offset := range len(options) {
		option := options[(start+1+offset)%len(options)]
		if !b.available(option) || !strings.HasPrefix(lower.String(optionLabel(option)), prefix) {
			continue
		}
		b.typeaheadMatch = SelectSelection{option.Value, true}
		if state.Open {
			b.focus(b.typeaheadMatch, true)
		} else {
			b.choose(option.Value, "typeahead")
		}
		return
	}
	if text != " " {
		b.typeahead = ""
	}
}

func (b *SelectScope) Trigger(p SelectTriggerProps, children func()) ui.Element {
	if b.trigger.Valid() {
		panic("control.SelectScope: only one Trigger is supported")
	}
	var trigger ui.Element
	if p.Render == nil {
		trigger = ui.ButtonBase()
	} else {
		trigger = p.Render()
	}
	b.trigger = trigger
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	b.font = func() float32 {
		profile := selectstyle.Of(tokens().Style)
		return fontSize(selectReferenceFont(profile, p.Size), selectFontOverride(p.FontSize, p.FontSizeSource))
	}
	b.triggerDisabled = func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	b.implicitLabel = p.Render == nil && p.Label == ""
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() || p.InvalidSource != nil && p.InvalidSource() }
	trigger.TextInputClient(b.searchClient()).Role(ui.RoleComboBox).HasPopup(ui.PopupListBox).ReadOnly(b.readOnly).
		Disabled(b.ownDisabled).Invalid(invalid).FocusRing(false).
		Expanded(func() bool { return b.model.Get().Open && !b.disabled() }).OnKey(b.key).
		Style(s.Cursor(s.CursorPointer)).OnPointer(b.triggerPointer).OnClick(func() {
		if !b.pressHandled {
			b.openDirection = 0
			b.openedByTouch.Set(b.touchPress)
			b.setOpen(!b.model.Peek().Open, "trigger-press")
		}
		b.pressHandled = false
		b.touchPress = false
		b.pointer.Set(SelectHostedPointer{})
	}).OnFocusLeave(func() {
		if !b.model.Peek().Open {
			b.typeahead = ""
			b.spaceCommit = false
		}
		b.deferDismissOnBlur()
	})
	if p.Render == nil {
		reduced := motion.ReducedSource()
		trigger.Style(s.Dynamic(func() s.Attr {
			t := tokens()
			profile := selectstyle.Of(t.Style)
			font := b.font()
			transition := profile.Transition()
			animation := ui.Animate(&transition)
			if reduced() {
				animation = ui.Animate(nil)
			}
			return s.Of(profile.TriggerAttrs(t, p.Size == Small, selectExtraHeight(p.Size), font, 4, invalid()), animation)
		}))
		b.inheritedDisabled = ui.NewSignal(false)
		trigger.Draw(func(painter *ui.Painter, _ ui.Rect) {
			inherited := painter.Disabled() && !b.ownDisabled()
			if inherited != b.inheritedDisabled.Peek() {
				b.ctx.Post(func() {
					if trigger.Valid() {
						b.inheritedDisabled.Set(inherited)
					}
				})
			}
		})
	}
	trigger.DimDisabled(false).Style(s.When(b.ownDisabled, s.Opacity(.5), s.Cursor(s.CursorNotAllowed)))
	if p.Label != "" {
		trigger.Label(p.Label)
	}
	trigger.Children(func() {
		if children == nil {
			b.Value(SelectValueProps{}, nil)
		} else {
			children()
		}
		b.profile.Chevron().Style(s.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
	})
	if p.Render == nil {
		return ButtonGroupSelectItem(trigger, invalid())
	}
	return ButtonGroupItem(trigger)
}

func (b *SelectScope) triggerPointer(ev ui.PointerEvent) {
	if ev.Button != 0 || b.disabled() {
		return
	}
	if ev.Kind == ui.PointerPress {
		prefs := b.ctx.Preferences()
		b.touchPress = ev.Pointer == ui.PointerTouch ||
			ev.Pointer == ui.PointerMouse && prefs.Pointer == ui.PointerCoarse && !prefs.AnyHover()
		b.pressHandled = false
		b.pointer.Set(SelectHostedPointer{})
		if b.capture && !b.touchPress && !b.model.Peek().Open {
			b.pressHandled = true
			b.openDirection = 0
			b.openedByTouch.Set(false)
			if b.setOpen(true, "trigger-press") {
				b.pressStarted, b.pressAt = b.ctx.Now(), ev.Window
				b.pointer.Set(SelectHostedPointer{Point: ev.Window, Held: true})
			}
		}
		return
	}
	p := b.pointer.Peek()
	if !p.Held {
		return
	}
	p.Point = ev.Window
	dy := ev.Window.Y - b.pressAt.Y
	p.Dragged = p.Dragged || dy >= 8 || dy <= -8
	switch ev.Kind {
	case ui.PointerMove:
		p.Moved = true
	case ui.PointerRelease:
		p.Held, p.Released = false, true
		p.LongPress = b.ctx.Now().Sub(b.pressStarted) >= 400*time.Millisecond
	case ui.PointerCancel:
		p.Held, p.Canceled = false, true
		b.setOpen(false, "cancel-open")
	}
	b.pointer.Set(p)
	if !b.hosted {
		b.applyPointer(p)
	}
}

func (b *SelectScope) applyPointer(p SelectHostedPointer) {
	if p.Canceled || b.disabled() || !b.model.Peek().Open {
		b.stopPointerArrow()
		return
	}
	if !b.hosted && p.Released && !selectContains(b.panel.Bounds(), p.Point) {
		b.stopPointerArrow()
		box := b.trigger.Bounds()
		if !selectContains(ui.Rect{X: box.X - 2, Y: box.Y - 2, W: box.W + 4, H: box.H + 4}, p.Point) {
			b.setOpen(false, "cancel-open")
		}
		return
	}
	for i, arrow := range b.arrows {
		if arrow.visible == nil || !arrow.visible() {
			continue
		}
		box := arrow.element.Bounds()
		if box.H == 0 {
			box = b.panel.Bounds()
			if i == 1 {
				box.Y += box.H - b.profile.ArrowHeight()
			}
			box.H = b.profile.ArrowHeight()
		}
		if selectContains(box, p.Point) {
			if p.Released {
				b.stopPointerArrow()
			} else if b.arrowAt != i+1 {
				b.stopPointerArrow()
				b.arrowAt = i + 1
				arrow.start()
			}
			return
		}
	}
	b.stopPointerArrow()
	for _, o := range b.registeredOptions() {
		row := b.rows[o.Value]
		if b.available(o) && row.element.Valid() && selectContains(row.element.Bounds(), p.Point) && selectContains(b.list.Bounds(), p.Point) {
			if !p.Released {
				b.focus(SelectSelection{o.Value, true}, false)
			} else if p.LongPress || p.Dragged && !b.isSelected(b.model.Peek(), o.Value) {
				b.choose(o.Value, "item-press")
			}
			return
		}
	}
}

func (b *SelectScope) stopPointerArrow() {
	if b.arrowAt != 0 {
		if stop := b.arrows[b.arrowAt-1].stop; stop != nil {
			stop()
		}
		b.arrowAt = 0
	}
}

func (b *SelectScope) stopArrows() {
	for _, arrow := range b.arrows {
		if arrow.stop != nil {
			arrow.stop()
		}
	}
	b.arrowAt = 0
}

func (b *SelectScope) deferDismissOnBlur() {
	if b.hosted || !b.model.Peek().Open || !b.panel.Valid() {
		return
	}
	b.ctx.Post(func() {
		if !b.reconcilingRows && b.panel.Valid() && b.model.Peek().Open && !b.panel.FocusWithin() && !b.trigger.FocusWithin() && !b.setOpen(false, "focus-out") {
			b.focus(b.active.Peek(), false)
		}
	})
}

func selectContains(box ui.Rect, p ui.Point) bool {
	return p.X >= box.X && p.X < box.X+box.W && p.Y >= box.Y && p.Y < box.Y+box.H
}

func (b *SelectScope) Value(p SelectValueProps, children func(SelectValueView)) ui.Element {
	state := ui.NewMemoFunc(b.model.Get, func(a, v SelectState) bool {
		return a.Value == v.Value && slices.Equal(a.Values, v.Values)
	})
	text := func() string {
		options := b.options.Get()
		value := state.Get()
		values := value.Values
		if !b.props.Multiple {
			selected := b.selection(value)
			values = nil
			if selected.Valid {
				values = []string{selected.Value}
			}
		}
		labels := make([]string, 0, len(values))
		for _, v := range values {
			label := v
			if i := slices.IndexFunc(options, func(o Option) bool { return !o.Separator && o.Value == v }); i >= 0 {
				label = optionLabel(options[i])
			}
			labels = append(labels, label)
		}
		if len(labels) > 0 {
			return strings.Join(labels, ", ")
		}
		if p.Placeholder != "" {
			return p.Placeholder
		}
		return "Select an option"
	}
	b.trigger.Value(text)
	if b.implicitLabel {
		b.trigger.Label(text)
	}
	t := ui.Untrack(theme.TokensOf)
	row := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(6), s.Align(s.Center),
		s.When(func() bool {
			v := state.Get()
			return !b.props.Multiple && !v.Value.Valid || b.props.Multiple && len(v.Values) == 0
		}, s.TextColor(t.MutedForeground))).IgnoreInput(true)
	b.value = row
	row.Children(func() {
		if children == nil {
			ui.Text(text).Style(s.SingleLine(true))
			return
		}
		ui.Dynamic(func() {
			value := state.Get()
			children(SelectValueView{Value: value.Value, Values: slices.Clone(value.Values), Options: slices.Clone(b.options.Get()), Multiple: b.props.Multiple})
		})
	})
	return row
}

func selectPlacement(side SelectSide, align SelectAlign, direction ui.Direction, offset float32) ui.Placement {
	place := ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: offset, EdgeMargin: 5}
	switch side {
	case SelectSideTop:
		place.Side = ui.SideTop
	case SelectSideLeft:
		place.Side = ui.SideLeft
	case SelectSideRight:
		place.Side = ui.SideRight
	case SelectSideInlineStart:
		place.Side = ui.SideLeft
		if direction == ui.RightToLeft {
			place.Side = ui.SideRight
		}
	case SelectSideInlineEnd:
		place.Side = ui.SideRight
		if direction == ui.RightToLeft {
			place.Side = ui.SideLeft
		}
	}
	switch align {
	case SelectAlignStart:
		place.Align = s.Start
	case SelectAlignEnd:
		place.Align = s.End
	}
	return place
}

func (b *SelectScope) Content(p SelectContentProps, children func()) {
	if !b.trigger.Valid() {
		panic("control.SelectScope: Content requires an earlier Trigger")
	}
	anchor := b.trigger
	if p.Anchor != nil && p.Anchor.Valid() {
		anchor = *p.Anchor
	}
	b.capture = true
	offset := float32(4)
	if p.SideOffset != nil {
		offset = *p.SideOffset
	}
	at := ui.NewSignal(anchor.LayoutBounds())
	fitHeight := ui.NewSignal(float32(0))
	// The engine owns anchor placement. The measured width is also used by
	// the styled panel when its minimum is larger than the trigger.
	anchor.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		box := anchor.LayoutBounds()
		if box != at.Peek() {
			b.ctx.Post(func() { at.Set(box) })
		}
	})
	width := func() float32 {
		w := p.Width
		if p.WidthSource != nil {
			w = p.WidthSource()
		}
		if w <= 0 {
			w = max(b.profile.MinimumWidth, at.Get().W)
		}
		return min(w, max(1, b.ctx.Size().Get().Width-10))
	}
	height := func() float32 {
		h := max(1, b.ctx.Size().Get().Height-20)
		limit := p.MaxHeight
		if p.MaxHeightSource != nil {
			limit = p.MaxHeightSource()
		}
		if limit > 0 {
			h = min(h, limit)
		}
		if fit := fitHeight.Get(); fit > 0 {
			h = min(h, fit)
		}
		return h
	}
	b.contentFont = b.font
	if p.FontSize > 0 {
		fontSize := theme.ControlFontSizeReader()
		b.contentFont = func() float32 { return fontSize(b.profile.Font, p.FontSize) }
	}
	b.maxHeight = height
	open := func() bool { return b.model.Get().Open && !b.disabled() }
	mounted := ui.NewSignal(false)
	menuAnimated := ui.Untrack(theme.MenuOf).ForScene().Animated()
	reduced := motion.ReducedSource()
	direction := b.ctx.Direction
	if p.DirectionSource != nil {
		direction = p.DirectionSource
	}
	aligned := func() bool {
		if p.AlignItemWithTriggerSource != nil {
			return p.AlignItemWithTriggerSource() && !b.openedByTouch.Get()
		}
		return (p.AlignItemWithTrigger == nil || *p.AlignItemWithTrigger) && !b.openedByTouch.Get()
	}
	progress := ui.NewAnimated(0, ui.Animation{Duration: motion.Fast, Ease: ui.CubicBezier(.25, .1, .25, 1)})
	ui.Watch(open, func(shown, previous bool) {
		if !shown && b.panel.FocusWithin() && !b.isDisabled() {
			b.trigger.Focus(ui.FocusOptions{PreventScroll: true})
		}
		animate := !aligned() && menuAnimated && !reduced()
		if shown {
			mounted.Set(true)
			if animate {
				progress.Set(1)
			} else {
				progress.Jump(1)
			}
		} else if previous && animate && progress.Peek() > 0 {
			progress.Set(0)
		} else {
			progress.Jump(0)
			mounted.Set(false)
			fitHeight.Set(0)
		}
	})
	ui.Watch(func() bool { return progress.Settled() && progress.Get() == 0 }, func(hidden, _ bool) {
		if hidden && !ui.Untrack(open) {
			mounted.Set(false)
		}
	})
	panel := func(e ui.Element, aligned bool) {
		b.buildPanel(e, true, children)
		e.IgnoreInput(func() bool { return !open() }).AccessHidden(func() bool { return !open() }).Style(s.Width(width), s.MaxHeight(height))
		ui.Watch(open, func(shown, _ bool) {
			if b.panel != e {
				return
			}
			if !aligned && fitHeight.Peek() > 0 {
				fitHeight.Set(0)
			}
			if shown {
				b.prepareFocus(aligned || b.openDirection != 0 || !b.trigger.FocusWithin())
			}
		})
		if !aligned {
			if menuAnimated {
				e.Style(ui.LiveOpacity(progress), s.Scale(func() float32 { return .95 + .05*progress.Get() }))
			}
			if p.Side == SelectSideLeft || p.Side == SelectSideRight || p.Side == SelectSideInlineStart || p.Side == SelectSideInlineEnd {
				e.Style(s.Y(p.AlignOffset))
			} else {
				e.Style(s.X(p.AlignOffset))
			}
		}
		if p.Style != nil {
			p.Style(e)
		}
	}
	ui.Show(mounted.Get, func() {
		ui.DynamicOn(aligned, func(aligned bool) {
			if aligned {
				ui.Overlay(func() {
					e := ui.Box().Style(s.Position(s.Absolute)).Direction(ui.Untrack(direction))
					ui.Watch(direction, func(next, _ ui.Direction) { e.Direction(next) })
					panel(e, true)
					b.alignPanel(e, anchor, at, width, fitHeight, direction)
				})
				return
			}
			ui.DynamicOn(direction, func(next ui.Direction) {
				place := selectPlacement(p.Side, p.Align, next, offset)
				ui.AttachTo(anchor, place, func(e ui.Element) {
					e.Direction(next)
					panel(e, false)
				})
			})
		})
	})
}

func (b *SelectScope) buildPanel(e ui.Element, shadow bool, children func()) {
	snapshot := ui.Untrack(theme.MenuOf)
	menuSource := theme.MenuSource()
	readMenu := func() theme.MenuSnapshot {
		current := snapshot
		if menuSource != nil {
			current = menuSource()
		}
		if !b.hosted {
			current = current.ForScene()
		}
		return current
	}
	b.panel = e
	b.rows = make(map[string]selectRow)
	b.rowOrder = nil
	b.reconcilingRows = false
	menu := ui.Untrack(readMenu)
	popupstyle.MenuOf(menu.Tokens.Style).Surface(e, menu, shadow && menu.Backdrop() == theme.MenuOpaque)
	e.TextInputClient(b.searchClient()).Role(ui.RolePopup).Focusable().TabStop(false).OnKey(b.key).
		Style(s.Overflow(s.Clip), s.FontSize(b.contentFont), s.Padding(func() float32 {
			return popupstyle.MenuOf(readMenu().Tokens.Style).PanelPadding
		})).
		OnPressOutside(func() {
			if !b.hosted && !b.trigger.FocusWithin() {
				b.setOpen(false, "outside-press")
			}
		}).OnFocusLeave(b.deferDismissOnBlur).Children(func() {
		ui.Themed(func() *ui.Theme {
			return theme.ThemeWithMenusFrom(func() *theme.Tokens {
				tokens := readMenu().Tokens
				return &tokens
			}, readMenu)
		}).Style(s.MinHeight(0), s.Width(s.Fill), s.Background(s.Transparent)).Children(children)
	})
	b.trigger.Controls(b.list)
	ui.OnCleanup(func() {
		if b.panel != e {
			return
		}
		b.trigger.Controls(ui.Element{})
		b.panel, b.list = ui.Element{}, ui.Element{}
	})
}

func (b *SelectScope) prepareFocus(move bool) {
	if move {
		b.focusOpening()
		panel, selected := b.panel, b.active.Peek()
		b.ctx.Post(func() {
			if b.panel == panel && panel.Valid() && b.active.Peek() == selected && b.model.Peek().Open && !b.panel.FocusWithin() {
				b.focus(selected, true)
			}
		})
		return
	}
	if selected := b.selection(b.model.Peek()); selected.Valid && b.rows[selected.Value].element.Valid() {
		b.active.Set(selected)
		b.reveal = selected
	}
}

// Measure the opening row after the native layout, then keep it centred
// alongside the trigger's text. Subsequent navigation scrolls inside the list.
func (b *SelectScope) alignPanel(panel, anchor ui.Element, at *ui.Signal[ui.Rect], width func() float32, fitHeight *ui.Signal[float32], direction func() ui.Direction) {
	tokens := theme.TokensReader()
	position := ui.NewSignal(ui.Point{})
	measured := ui.NewSignal(false)
	opening := b.active.Peek()
	expanded := false
	ui.Watch(b.active.Get, func(active, _ SelectSelection) {
		if active != opening {
			expanded = true
			fitHeight.Set(0)
		}
	})
	panel.Style(s.Left(func() s.Length {
		if !measured.Get() {
			return s.Offset(at.Get().X)
		}
		return s.Offset(position.Get().X)
	}), s.Top(func() s.Length {
		if !measured.Get() {
			return s.Offset(at.Get().Y)
		}
		return s.Offset(position.Get().Y)
	}))
	var lastHeight, lastRowHeight, lastAnchorY, lastWindowHeight float32
	positioned := false
	panel.Children(func() {
		// Measure after layout without replacing a caller's Draw or DrawOver.
		ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill)).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				a, box := anchor.LayoutBounds(), panel.LayoutBounds()
				if a.W <= 0 || box.H <= 0 {
					return
				}
				value := b.value.LayoutBounds()
				if value.W <= 0 {
					value = a
				}
				row := b.rows[opening.Value].element.LayoutBounds()
				text := b.rows[opening.Value].text.LayoutBounds()
				window := b.ctx.Size().Peek()
				x, y := a.X, position.Peek().Y
				if row.H > 0 {
					x = value.X - (text.X - box.X)
					if direction() == ui.RightToLeft {
						x += value.W - text.W
					}
				}
				fit := fitHeight.Peek()
				alignVertically := !positioned || !expanded && (lastRowHeight != row.H || lastAnchorY != value.Y || lastWindowHeight != window.Height)
				if alignVertically {
					y = a.Y
					if row.H > 0 {
						y = value.Y + value.H/2 - (row.Y + row.H/2 - box.Y)
					}
					// The opening item may need room below it. Restrict the first
					// layout to that space and expand on the first navigation.
					if !expanded && row.H > 0 && y > 10 && y+box.H > window.Height-10 {
						padding := popupstyle.MenuOf(tokens().Style).PanelPadding
						fit = max(row.H+2*(padding+1), window.Height-10-y)
					}
				}
				height := box.H
				if fit > 0 {
					height = min(height, fit)
				}
				next := ui.Point{X: max(5, min(x, window.Width-ui.Untrack(width)-5)), Y: max(10, min(y, window.Height-height-10))}
				scroll := b.scroll.Y()
				alignScroll := alignVertically && row.H > 0 && next.Y != y
				reveal := positioned && lastHeight != box.H
				changed := !positioned || next != position.Peek() || fit != fitHeight.Peek() || reveal
				positioned = true
				lastHeight, lastRowHeight, lastAnchorY, lastWindowHeight = box.H, row.H, value.Y, window.Height
				if !changed {
					return
				}
				b.ctx.Post(func() {
					if !panel.Valid() {
						return
					}
					fitHeight.Set(fit)
					position.Set(next)
					measured.Set(true)
					if alignScroll {
						b.scroll.ScrollTo(b.scroll.X(), max(0, scroll+next.Y-y))
					}
					if reveal && b.active.Peek().Valid {
						b.reveal = b.active.Peek()
						b.list.Repaint()
					}
				})
			})
	})
}

func (b *SelectScope) List(p SelectListProps, children func()) ui.Element {
	tokens := theme.TokensReader()
	if p.Scroll != nil {
		b.scroll = p.Scroll
	}
	list := ui.ScrollView().TrackScroll(b.scroll).Scrollbars(false).Role(ui.RoleListBox).
		Multiselectable(b.props.Multiple).Label(p.Label).Style(s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(func() float32 {
		return popupstyle.MenuOf(tokens().Style).ViewportHeight(b.maxHeight())
	}))
	b.list = list
	b.updateRows = nil
	list.Children(children)
	b.optionPositions()
	var scheduled bool
	var restore SelectSelection
	var previousOrder []string
	restoreFocus := func(sameOption bool) {
		pending := restore
		restore = SelectSelection{}
		b.reconcilingRows = false
		if b.model.Peek().Open && b.active.Peek() == pending && b.panel.FocusWithin() {
			if sameOption {
				b.focus(pending, true)
			} else {
				b.restoreOptionFocus(pending, previousOrder)
			}
		}
	}
	b.updateRows = func(removed, focused bool) {
		if b.list != list || !list.Valid() {
			return
		}
		if removed && previousOrder == nil {
			previousOrder = slices.Clone(b.rowOrder)
		}
		if focused && b.model.Peek().Open {
			restore = b.active.Peek()
			b.reconcilingRows = true
			// Keep keyboard input in the popup if a row is replaced before
			// its new element receives focus.
			b.panel.Focus(ui.FocusOptions{PreventScroll: true})
		}
		row := b.rows[restore.Value]
		if !removed && restore.Valid && row.element.Valid() && ui.Untrack(func() bool { return b.available(row.option) }) {
			// Refocus the same option before the next native key event. A
			// fallback changes the active option, so choose it after build.
			b.optionPositions()
			restoreFocus(true)
		}
		if scheduled {
			return
		}
		scheduled = true
		b.ctx.Post(func() {
			scheduled = false
			if b.list != list || !list.Valid() {
				return
			}
			b.optionPositions()
			if restore.Valid {
				restoreFocus(false)
			}
			previousOrder = nil
		})
	}
	ui.Watch(b.scroll.MaxY, func(next, previous float32) {
		if next != previous && b.active.Peek().Valid && b.model.Peek().Open {
			active := b.active.Peek()
			if len(b.rowOrder) > 0 && (active.Value == b.rowOrder[0] || active.Value == b.rowOrder[len(b.rowOrder)-1]) {
				b.revealRow(active)
			}
			b.reveal = active
			list.Repaint()
		}
	})
	list.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		selection := b.reveal
		if !selection.Valid {
			return
		}
		b.reveal = SelectSelection{}
		b.ctx.Post(func() {
			if b.list == list && list.Valid() && b.active.Peek() == selection {
				b.revealRow(selection)
			}
		})
	})
	return list
}

func (b *SelectScope) optionPositions() {
	for i, key := range b.rowOrder {
		b.rows[key].element.PositionInSet(i+1, len(b.rowOrder))
	}
}

func (b *SelectScope) Group(label string, children func()) ui.Element {
	return b.GroupFrom(label, nil, children)
}

// GroupFrom binds the group's availability to native option input and
// closed-trigger typeahead as well as its accessibility state.
func (b *SelectScope) GroupFrom(label string, disabled func() bool, children func()) ui.Element {
	group := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	group.Children(func() {
		parent, inherited := b.group, b.groupDisabled
		b.group, b.groupDisabled = group, disabled
		if inherited != nil {
			b.groupDisabled = func() bool { return inherited() || disabled != nil && disabled() }
		}
		defer func() { b.group, b.groupDisabled = parent, inherited }()
		if label != "" {
			b.Label(label)
		}
		if children != nil {
			children()
		}
	})
	if disabled != nil {
		group.AccessDisabled(disabled)
		ui.Watch(disabled, func(off, previous bool) {
			active := b.active.Peek()
			if off && !previous && active.Valid && b.rows[active.Value].group == group && b.model.Peek().Open {
				b.ctx.Post(func() {
					if group.Valid() && disabled() && b.active.Peek() == active && b.model.Peek().Open {
						b.restoreOptionFocus(active, b.rowOrder)
					}
				})
			}
		})
	}
	return group
}

func (b *SelectScope) Label(text string) ui.Element {
	label := b.profile.Caption(func() string { return text }, b.contentFont, ui.Untrack(theme.TokensOf).MutedForeground)
	b.group.LabelledBy(label)
	return label
}

func (b *SelectScope) Separator() ui.Element {
	color := theme.TokensOf().Border
	if b.profile.HalfSeparator {
		color = color.Alpha(.5)
	}
	return ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(b.profile.SeparatorY, 0),
		s.Background(color)).IgnoreInput(true).AccessHidden(true)
}

func (b *SelectScope) Collection(children func(Option, int)) {
	for i, option := range b.registeredOptions() {
		if children != nil {
			children(option, i)
		} else if option.Separator {
			b.Separator()
		} else {
			b.Item(option.Value, SelectItemProps{}, nil)
		}
	}
}

// CollectionFrom renders an ordered, retained collection of options inside
// a List. Option values identify the native rows across insertions and moves.
func (b *SelectScope) CollectionFrom(items func() []Option) {
	type itemKey struct {
		value     string
		separator int
	}
	type entry struct {
		key    itemKey
		option Option
	}
	options := ui.NewMemoFunc(items, slices.Equal)
	b.renderedOptions = items
	ui.ForStore(func() []entry {
		values := options.Get()
		validateSelectOptions(values)
		list := make([]entry, 0, len(values))
		separators := 0
		for _, option := range values {
			key := itemKey{value: option.Value}
			if option.Separator {
				separators++
				key = itemKey{separator: separators}
			}
			list = append(list, entry{key, option})
		}
		return list
	}, func(row entry) itemKey { return row.key }, func(row *ui.Store[entry]) {
		option := row.Peek().option
		if option.Separator {
			b.Separator()
			return
		}
		b.Item(option.Value, SelectItemProps{
			Label: option.Label, DisabledSource: func() bool { return row.Get().option.Disabled },
		}, nil)
	})
	ui.WatchFunc(options.Get, func(values, previous []Option) {
		order := make([]string, 0, len(previous))
		for _, option := range previous {
			if !option.Separator {
				order = append(order, option.Value)
			}
		}
		b.rowOrder = make([]string, 0, len(values))
		for _, option := range values {
			if !option.Separator {
				b.rowOrder = append(b.rowOrder, option.Value)
			}
		}
		b.optionPositions()
		active := b.active.Peek()
		removed := len(previous) != 0 && active.Valid && !b.rows[active.Value].element.Valid()
		repopulated := len(previous) == 0 && len(values) > 0 && !active.Valid && b.panel.FocusWithin()
		if removed || repopulated {
			b.reconcilingRows = true
			list := b.list
			b.ctx.Post(func() {
				b.reconcilingRows = false
				if b.list == list && list.Valid() && b.model.Peek().Open && b.active.Peek() == active {
					b.restoreOptionFocus(active, order)
				}
			})
		}
	}, slices.Equal)
}

func (b *SelectScope) Item(value string, p SelectItemProps, children func()) ui.Element {
	if b.rows[value].element.Valid() {
		panic("control.SelectScope: duplicate Item " + value)
	}
	options := b.registeredOptions()
	index := slices.IndexFunc(options, func(o Option) bool { return !o.Separator && o.Value == value })
	o := Option{Value: value, Label: p.Label, Disabled: p.Disabled}
	if index >= 0 {
		o = options[index]
		o.Disabled = o.Disabled || p.Disabled
		if p.Label != "" {
			o.Label = p.Label
		}
	} else if b.props.Options != nil || b.props.OptionsSource != nil {
		panic("control.SelectScope: Item missing from Options: " + value)
	} else {
		// Opening focus uses the registered rows immediately. Publish their
		// labels to the trigger once the view has finished building.
		if len(b.manualOptions) == len(b.options.Peek()) {
			b.ctx.Post(func() {
				if !b.disposed {
					b.options.Set(slices.Clone(b.manualOptions))
				}
			})
		}
		b.manualOptions = append(b.manualOptions, o)
	}
	tokens := theme.TokensReader()
	menu := ui.Untrack(theme.MenuOf)
	menuSource := theme.MenuSource()
	selected := func() bool { return b.isSelected(b.model.Get(), value) }
	groupDisabled := b.groupDisabled
	itemBlocked := func() bool {
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource() || groupDisabled != nil && groupDisabled()
	}
	disabled := func() bool { return o.Disabled || itemBlocked() }
	row := ui.ButtonBase().TextInputClient(b.searchClient()).Key(value).Role(ui.RoleOption).Label(optionLabel(o)).Description(o.Description).
		TabStop(false).AccessDisabled(disabled).FocusRing(false).Selected(selected).
		Style(s.AlignSelf(s.Stretch), s.Align(s.Center), s.Cursor(s.CursorDefault), s.Dynamic(func() s.Attr {
			t := tokens()
			profile := selectstyle.Of(t.Style)
			look := popupstyle.MenuOf(t.Style)
			attrs := []s.Attr{s.MinHeight(profile.RowHeight), s.Padding(look.RowY, look.RowX), s.PaddingEnd(look.RowX + look.RowGap + profile.Icon),
				s.Gap(look.RowGap), s.Radius(t.Radius * look.RowRadius), s.LineHeight(profile.Line), s.FontWeight(s.Weight(profile.RowWeight))}
			if b.active.Get() == (SelectSelection{value, true}) {
				current := menu
				if menuSource != nil {
					current = menuSource()
				}
				bg, fg := current.Highlight(false)
				attrs = append(attrs, s.Background(bg), s.TextColor(fg))
			}
			return s.Of(attrs...)
		})).
		OnClick(func() {
			if disabled() {
				b.focus(b.active.Peek(), false)
				return
			}
			b.choose(value, "item-press")
		}).
		OnPointerMove(func(_, _ float32) {
			if !b.openedByTouch.Peek() && b.model.Peek().Open && !disabled() {
				b.focus(SelectSelection{value, true}, false)
			}
		})
	row.Style(s.When(disabled, s.Opacity(.5)))
	var text ui.Element
	row.Children(func() {
		text = ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).IgnoreInput(true).AccessHidden(true).Children(func() {
			if children == nil {
				ui.Text(optionLabel(o)).Style(s.SingleLine(true))
			} else {
				children()
			}
		})
		ui.Show(selected, func() {
			indicator.Check().Style(s.Position(s.Absolute), s.Top(s.Percent(50)), s.Dynamic(func() s.Attr {
				preset := tokens().Style
				size := selectstyle.Of(preset).Icon
				return s.Of(s.InsetEnd(popupstyle.MenuOf(preset).RowX), s.Y(-size/2), s.Width(size), s.Height(size), s.FontSize(size))
			})).
				IgnoreInput(true).AccessHidden(true)
		})
	})
	b.rows[value] = selectRow{element: row, text: text, group: b.group, option: o, disabled: disabled, groupDisabled: groupDisabled}
	b.optionDisabled[value] = itemBlocked
	b.rowOrder = append(b.rowOrder, value)
	if b.updateRows != nil {
		b.updateRows(false, false)
	}
	var focused bool
	ui.Watch(row.Focused, func(on, _ bool) { focused = on })
	ui.OnCleanup(func() {
		if b.rows[value].element == row {
			if b.updateRows != nil {
				b.updateRows(true, focused && b.active.Peek() == (SelectSelection{value, true}))
			}
			delete(b.rows, value)
			b.rowOrder = slices.DeleteFunc(b.rowOrder, func(key string) bool { return key == value })
		}
	})
	return row
}

func (b *SelectScope) ScrollUpButton()   { b.scrollArrow(-1) }
func (b *SelectScope) ScrollDownButton() { b.scrollArrow(1) }

func (b *SelectScope) scrollArrow(direction int) {
	visible := func() bool {
		if b.openedByTouch.Get() {
			return false
		}
		if direction < 0 {
			return b.scroll.Y() > 0
		}
		return b.scroll.Y() < b.scroll.MaxY()
	}
	height, t := b.profile.ArrowHeight(), ui.Untrack(theme.TokensOf)
	move := func() {
		b.focus(SelectSelection{}, false)
		b.scroll.ScrollTo(b.scroll.X(), b.scroll.Y()+float32(direction)*b.profile.OptionHeight(b.contentFont()))
	}
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	var repeat func()
	repeat = func() {
		if !visible() || !b.model.Peek().Open {
			stop()
			return
		}
		move()
		cancel = b.ctx.After(90*time.Millisecond, repeat)
	}
	arrow := ui.ButtonBase().Hidden(func() bool { return !visible() }).AccessHidden(true).TabStop(false).OnClick(move).
		OnHover(func(in bool) {
			if !in && !b.pointer.Peek().Held {
				stop()
			}
		}).OnPointerMove(func(_, _ float32) {
		if cancel == nil && !b.pointer.Peek().Held {
			repeat()
		}
	}).Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Height(height),
		s.Align(s.Center), s.Justify(s.Center), s.Background(t.Popover), s.TextColor(t.PopoverForeground))
	index := 0
	if direction < 0 {
		arrow.Style(s.Top(0))
	} else {
		index = 1
		arrow.Style(s.Bottom(0))
	}
	arrow.Children(func() {
		icon := b.profile.Chevron()
		if direction < 0 {
			icon.Style(s.Rotate(180))
		}
	})
	b.arrows[index] = selectArrow{element: arrow, visible: visible, start: repeat, stop: stop}
	ui.OnCleanup(func() {
		stop()
		if b.arrows[index].element == arrow {
			b.arrows[index] = selectArrow{}
		}
	})
}

func (b *SelectScope) FormValues() []string {
	if b.disposed {
		panic("control.SelectScope: FormValues called after unmount")
	}
	state := b.model.Get()
	if b.props.Multiple {
		return slices.Clone(state.Values)
	}
	if state.Value.Valid {
		return []string{state.Value.Value}
	}
	return nil
}
