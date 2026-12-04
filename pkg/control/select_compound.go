package control

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// SelectSelection distinguishes no selection from a selected empty identity.
type SelectSelection struct {
	Value string
	Valid bool
}

// SelectState holds application values only. Keep its address stable while
// mounted; native gestures update the same values that the application reads.
type SelectState struct {
	Value  SelectSelection
	Values []string
	Open   bool
}

// SelectChange describes a request in the current build. Cancel preserves the
// caller's value. Events and scopes must not be retained as subscriptions.
type SelectChange struct {
	Reason   string
	canceled bool
}

func (e *SelectChange) Cancel()        { e.canceled = true }
func (e *SelectChange) Canceled() bool { return e.canceled }

type SelectRootProps struct {
	// Nil Options registers manually rendered Item slots. Non-nil Options also
	// supplies closed-trigger labels and typeahead before content is opened.
	Options []Option
	// UnselectedValue identifies an optional item which clears the single
	// selection. Without it, an empty string is an ordinary valid identity.
	UnselectedValue              *string
	Multiple, Disabled, ReadOnly bool
	OnValueChange                func(SelectSelection, *SelectChange)
	OnValuesChange               func([]string, *SelectChange)
	OnOpenChange                 func(bool, *SelectChange)
}

type SelectTriggerProps struct {
	Label             string
	Size              Size
	FontSize          float32
	Disabled, Invalid bool
	// Render supplies an actual native button. The slot installs select roles,
	// input and focus behavior; its visuals still belong to the application.
	Render func(*ui.Context) ui.Element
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
	SideOffset           *float32
	AlignItemWithTrigger *bool
	AlignOffset          float32
	Width, MaxHeight     float32
	// FontSize overrides styled list text; zero follows the trigger's font.
	FontSize float32
	Anchor   *ui.Handle
	Style    func(ui.Element)
}

type SelectListProps struct {
	Label  string
	Scroll *ui.ScrollState
}
type SelectItemProps struct {
	Label    string
	Disabled bool
}

// SelectScope contains independently composable, current-build native slots.
// Content does not imply List or Group: callers choose the actual layout.
type SelectScope struct {
	f *selectFrame
}

type selectMountKey struct{ identity any }
type selectItemKey struct{ value string }
type selectIntent struct {
	kind, value, reason string
	text                string
	at                  time.Time
	open, edge          bool
	mouse               bool
	tab, delta          int
}
type selectItemGeometry struct {
	value     string
	box, text ui.Rect
}
type selectMousePress struct {
	started                  time.Time
	startY, x, y             float32
	opening, moved, dragged  bool
	released, canceled, held bool
}

const selectTypeaheadTimeout = 750 * time.Millisecond

type selectRuntime struct {
	style                                            theme.Style
	initialized, closed, open, enabled, multiple     bool
	legacySkipDisabled, touch                        bool
	triggerTouch                                     bool
	active                                           string
	hasActive                                        bool
	options                                          []Option
	nativeDisabled                                   map[string]bool
	selected                                         []string
	intents                                          []selectIntent
	trigger, activeOption                            ui.Handle
	moveFocus, reveal, opening                       bool
	openDirection                                    int
	typeahead                                        string
	typeaheadStart, typeaheadMatch                   SelectSelection
	typeaheadAt                                      time.Time
	composing, typeaheadSpace                        bool
	scroll                                           ui.ScrollState
	motion                                           comboMotion
	positionItem                                     SelectSelection
	geometry                                         []selectItemGeometry
	panelBox, valueBox, triggerBox                   ui.Rect
	contentHeight                                    float32
	alignX, alignY, alignHeight                      float32
	alignPreferredX                                  float32
	alignWindowH, alignLimit                         float32
	aligned, measured, alignedScroll, alignTopPinned bool
	arrowDirection                                   int
	arrowAt                                          time.Time
	hosted                                           bool
	tab                                              int
	mousePress                                       selectMousePress
}

func (s *selectRuntime) Close() error { *s = selectRuntime{closed: true}; return nil }

type selectItemFrame struct {
	option            Option
	item, text, check ui.Element
}

func (row selectItemFrame) canChoose() bool {
	return !row.option.Disabled && !row.item.IsDisabled()
}

type selectValueFrame struct {
	text        ui.Element
	placeholder string
}
type selectFrame struct {
	c                         *ui.Context
	s                         *selectRuntime
	state                     *SelectState
	p                         SelectRootProps
	alive, manual             bool
	changed                   bool
	trigger, value            ui.Element
	panel, list               ui.Element
	scrollArrows              [2]ui.Element
	hostedPointer             *SelectHostedPointer
	group                     ui.Element
	options                   []Option
	intents                   []selectIntent
	itemIntents               []selectIntent
	items                     []selectItemFrame
	values                    []selectValueFrame
	inContent, inList         bool
	content                   SelectContentProps
	style                     selectstyle.Profile
	scroll                    *ui.ScrollState
	itemAligned, hidden       bool
	fontSize, contentFontSize float32
	triggerPlaceholder        string
	measurePanel              func()
	onTab                     func(bool)
}

// SelectRoot is layout-transparent. A zero-size, inaccessible native mount
// releases its runtime when removed. Persistent state contains only values,
// geometry and Handles; callbacks and Elements belong to this build alone.
func SelectRoot(c *ui.Context, state *SelectState, p SelectRootProps, build func(*SelectScope)) {
	selectRoot(c, state, state, p, false, false, build)
}

func selectRoot(c *ui.Context, identity any, state *SelectState, p SelectRootProps, localOpen, legacySkipDisabled bool, build func(*SelectScope)) {
	if state == nil {
		panic("control.SelectRoot: state is required")
	}
	mount := ui.Box(c).Absolute().Size(0, 0).IgnoreInput(true).AccessHidden(true)
	// Convenience bindings may be temporary values reconstructed each build,
	// as in a calendar caption. Their native mount follows ordinary positional/
	// caller-key identity; explicit Root state retains its documented stable key.
	if identity != nil {
		mount.Key(selectMountKey{identity})
	}
	s := ui.Local(mount, "shadcn.control.select", func() selectRuntime { return selectRuntime{} })
	if localOpen {
		state.Open = s.open
	}
	profile := theme.TokensOf(c).Style.Normalized()
	if profile != s.style && s.open {
		s.measured, s.alignedScroll, s.reveal = false, false, true
		s.positionItem = SelectSelection{}
	}
	s.style = profile
	f := &selectFrame{c: c, s: s, state: state, p: p, alive: true, manual: p.Options == nil, scroll: &s.scroll, intents: s.intents, style: selectstyle.Of(profile)}
	s.intents = nil
	if p.Options != nil {
		f.options = slices.Clone(p.Options)
	} else {
		f.options = slices.Clone(s.options)
	}
	f.validateOptions()
	s.enabled, s.multiple, s.legacySkipDisabled = !p.Disabled && !p.ReadOnly, p.Multiple, legacySkipDisabled
	f.selected()
	if !s.initialized {
		s.initialized, s.open = true, state.Open
		if s.open {
			s.opening, s.moveFocus, s.reveal = true, true, true
		}
	} else if state.Open != s.open {
		s.resetTypeahead()
		if state.Open {
			s.touch = false
		} else {
			s.mousePress.opening = false
			s.trigger.Focus()
		}
		s.open, s.opening = state.Open, state.Open
		s.moveFocus, s.reveal = state.Open, state.Open
		s.measured, s.alignedScroll = false, false
	}
	if build != nil {
		build(&SelectScope{f: f})
	}
	f.finish()
}

// Resolve queued input only after the current trigger or hosted list has
// supplied its availability. The event may have targeted a previously enabled
// native element, including a trigger inside a newly disabled ancestor.
func (f *selectFrame) resolveInput() {
	s, state := f.s, f.state
	if !s.enabled {
		s.resetTypeahead()
		s.mousePress.opening = false
		s.arrowDirection = 0
	}
	intents := f.intents
	f.intents = nil
	for i, intent := range intents {
		if intent.kind == "move" || intent.kind == "activate" || intent.kind == "typeahead" && (s.open || f.manual) {
			// Preserve input order while the current item slots are built.
			f.itemIntents = intents[i:]
			break
		}
		f.applyIntent(intent)
	}
	if s.open != state.Open {
		s.opening, s.moveFocus, s.reveal = state.Open, state.Open, state.Open
		if state.Open {
			s.touch = false
			s.measured, s.alignedScroll = false, false
		} else {
			s.trigger.Focus()
		}
	}
	s.open = state.Open
	f.selected()
}

func (f *selectFrame) applyIntent(intent selectIntent) {
	s := f.s
	switch intent.kind {
	case "open":
		if intent.open && !f.s.enabled {
			return
		}
		f.setOpen(intent.open, intent.reason)
		if intent.open && intent.mouse && f.state.Open {
			f.s.mousePress.opening = true
		}
		if !f.state.Open {
			f.s.tab = intent.tab
		}
	case "choose":
		f.chooseRendered(intent.value)
	case "activate":
		if s.hasActive {
			f.chooseRendered(s.active)
		}
	case "move":
		if s.open && s.enabled {
			s.move(intent.delta, intent.edge)
		}
	case "typeahead":
		if !s.enabled || !s.open && s.multiple {
			return
		}
		options := f.options
		if s.open {
			options = s.options
		}
		if match := s.match(intent.text, intent.at, options); match.Valid {
			f.choose(match.Value, "typeahead")
		}
	}
}

func (f *selectFrame) check() {
	if f == nil || !f.alive {
		panic("control.SelectScope: slots are valid only during SelectRoot's build callback")
	}
}
func (f *selectFrame) validateOptions() {
	seen := map[string]bool{}
	for _, o := range f.options {
		if o.Separator {
			continue
		}
		if seen[o.Value] {
			panic("control.SelectRoot: duplicate item identity " + o.Value)
		}
		seen[o.Value] = true
	}
}
func (f *selectFrame) selected() {
	f.s.selected = nil
	if f.p.Multiple {
		for _, value := range f.state.Values {
			if !slices.Contains(f.s.selected, value) {
				f.s.selected = append(f.s.selected, value)
			}
		}
	} else if f.state.Value.Valid {
		f.s.selected = []string{f.state.Value.Value}
	} else if f.p.UnselectedValue != nil {
		f.s.selected = []string{*f.p.UnselectedValue}
	}
}
func (f *selectFrame) setOpen(open bool, reason string) {
	if f.state.Open == open {
		f.s.open = open
		return
	}
	e := &SelectChange{Reason: reason}
	if f.p.OnOpenChange != nil {
		f.p.OnOpenChange(open, e)
	}
	if e.canceled {
		f.s.moveFocus = f.state.Open
		f.s.open = f.state.Open
		return
	}
	f.state.Open, f.s.open = open, open
	f.s.resetTypeahead()
	f.s.opening, f.s.moveFocus, f.s.reveal = open, open, open
	if open {
		f.s.touch = false
		f.s.measured, f.s.alignedScroll = false, false
	} else {
		f.s.mousePress.opening = false
		if reason == "escape-key" || reason == "item-press" {
			f.s.trigger.Focus()
		}
	}
}
func (f *selectFrame) choose(value, reason string) {
	if !f.s.enabled {
		return
	}
	for _, o := range f.options {
		if o.Separator || o.Value != value || o.Disabled {
			continue
		}
		e := &SelectChange{Reason: reason}
		if f.p.Multiple {
			next := slices.Clone(f.state.Values)
			if i := slices.Index(next, value); i >= 0 {
				next = slices.DeleteFunc(next, func(v string) bool { return v == value })
			} else {
				next = append(next, value)
			}
			if f.p.OnValuesChange != nil {
				f.p.OnValuesChange(slices.Clone(next), e)
			}
			if !e.canceled {
				f.state.Values, f.changed = next, true
			}
		} else {
			next := SelectSelection{value, true}
			if f.p.UnselectedValue != nil && value == *f.p.UnselectedValue {
				next = SelectSelection{}
			}
			if f.p.OnValueChange != nil {
				f.p.OnValueChange(next, e)
			}
			if !e.canceled && next != f.state.Value {
				f.state.Value, f.changed = next, true
			}
			if reason != "typeahead" {
				f.setOpen(false, reason)
			}
		}
		f.selected()
		return
	}
}

func (f *selectFrame) chooseRendered(value string) {
	if !f.s.open || !f.s.enabled || f.hidden {
		return
	}
	for _, row := range f.items {
		// Final group styles can disable an option after its Item call.
		if row.option.Value == value && row.canChoose() {
			f.choose(value, "item-press")
			return
		}
	}
}

func (s *selectRuntime) canFocus(o Option, skipUnavailable bool) bool {
	return !o.Separator && !s.nativeDisabled[o.Value] && (!o.Disabled || !skipUnavailable)
}

func (f *selectFrame) initialHighlight() {
	s := f.s
	s.active, s.hasActive = "", false
	if len(s.selected) > 0 {
		v := s.selected[len(s.selected)-1]
		for _, o := range s.options {
			if o.Value == v && s.canFocus(o, s.legacySkipDisabled) {
				s.active, s.hasActive = v, true
				return
			}
		}
	}
	if s.openDirection != 0 {
		s.move(s.openDirection, true)
	}
}
func (s *selectRuntime) move(delta int, edge bool) {
	s.arrowDirection = 0
	items := s.options
	i := -1
	if delta < 0 {
		i = len(items)
	}
	if !edge && s.hasActive {
		for j, o := range items {
			if !o.Separator && o.Value == s.active {
				i = j
				break
			}
		}
	}
	for at := i + delta; at >= 0 && at < len(items); at += delta {
		if !s.canFocus(items[at], edge || s.legacySkipDisabled) {
			continue
		}
		s.active, s.hasActive, s.moveFocus, s.reveal = items[at].Value, true, true, true
		return
	}
}

func (s *selectRuntime) triggerInput(ev ui.InputEvent, open, captureMouse bool) bool {
	if ev.Button == 0 {
		press := &s.mousePress
		switch ev.Kind {
		case ui.InputPointerDown:
			s.triggerTouch = ev.Pointer == ui.PointerTouch
			if captureMouse && ev.Pointer == ui.PointerMouse && s.enabled {
				*press = selectMousePress{started: ev.Time, startY: ev.Y, x: ev.X, y: ev.Y, opening: !open}
				s.openDirection = 0
				s.intents = append(s.intents, selectIntent{kind: "open", open: press.opening, mouse: true, reason: "trigger-press"})
				return true
			}
		case ui.InputPointerMove, ui.InputPointerUp:
			if ev.Canceled {
				s.triggerTouch = false
			}
			if !press.started.IsZero() {
				press.moved = press.moved || press.x != ev.X || press.y != ev.Y
				press.x, press.y = ev.X, ev.Y
				// The source protects the row positioned underneath the opening press.
				deltaY := ev.Y - press.startY
				press.dragged = press.dragged || deltaY >= 8 || deltaY <= -8
				if ev.Kind == ui.InputPointerUp {
					press.released, press.canceled = true, ev.Canceled
					press.held = ev.Time.Sub(press.started) >= 400*time.Millisecond
				}
				return true
			}
		}
	}
	return s.input(ev)
}

func (s *selectRuntime) input(ev ui.InputEvent) bool {
	if !s.enabled {
		return false
	}
	if ev.Kind == ui.InputCompose {
		s.composing = ev.Text != ""
		return false
	}
	if ev.Kind == ui.InputText {
		s.composing = false
		if s.typeaheadSpace && ev.Text == " " {
			s.typeaheadSpace = false
			return true
		}
		if ev.Text != "" && ev.Mods&^(ui.Shift) == 0 && (s.open || !s.multiple) {
			s.intents = append(s.intents, selectIntent{kind: "typeahead", text: ev.Text, at: ev.Time})
			return true
		}
		return false
	}
	if ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace {
		s.typeaheadSpace = false
	}
	if ev.Kind == ui.InputKeyDown && s.composing {
		return ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace || ev.Key == ui.KeyDown || ev.Key == ui.KeyUp
	}
	if ev.Kind != ui.InputKeyDown || ev.Mods&^ui.Shift != 0 {
		return false
	}
	if ev.Key == ui.KeyTab {
		if s.open {
			intent := selectIntent{kind: "open", reason: "focus-out"}
			if s.hosted {
				intent.tab = 1
				if ev.Mods&ui.Shift != 0 {
					intent.tab = -1
				}
			}
			s.intents = append(s.intents, intent)
			return s.hosted
		}
		return false
	}
	if ev.Mods != 0 {
		return false
	}
	if ev.Key == ui.KeySpace && s.typing(ev.Time) {
		// Match once before the native button can treat Space as activation.
		s.intents = append(s.intents, selectIntent{kind: "typeahead", text: " ", at: ev.Time})
		s.typeaheadSpace = true
		return true
	}
	if !s.open {
		switch ev.Key {
		case ui.KeyDown, ui.KeyUp, ui.KeyEnter, ui.KeySpace:
			s.openDirection = 1
			if ev.Key == ui.KeyUp {
				s.openDirection = -1
			}
			s.intents = append(s.intents, selectIntent{kind: "open", open: true, reason: "trigger-key"})
			return true
		}
		return false
	}
	switch ev.Key {
	case ui.KeyEscape:
		s.intents = append(s.intents, selectIntent{kind: "open", reason: "escape-key"})
		return true
	case ui.KeyDown:
		s.intents = append(s.intents, selectIntent{kind: "move", delta: 1})
		return true
	case ui.KeyUp:
		s.intents = append(s.intents, selectIntent{kind: "move", delta: -1})
		return true
	case ui.KeyHome, ui.KeyEnd:
		delta := 1
		if ev.Key == ui.KeyEnd {
			delta = -1
		}
		s.intents = append(s.intents, selectIntent{kind: "move", delta: delta, edge: true})
		return true
	case ui.KeyEnter, ui.KeySpace:
		s.intents = append(s.intents, selectIntent{kind: "activate"})
		return true
	}
	return false
}

func (s *selectRuntime) typing(now time.Time) bool {
	return s.typeahead != "" && now.Sub(s.typeaheadAt) < selectTypeaheadTimeout || slices.ContainsFunc(s.intents, func(intent selectIntent) bool {
		return intent.kind == "typeahead" && now.Sub(intent.at) < selectTypeaheadTimeout
	})
}

func (s *selectRuntime) resetTypeahead() {
	s.typeahead, s.typeaheadSpace, s.composing = "", false, false
	s.typeaheadStart, s.typeaheadMatch = SelectSelection{}, SelectSelection{}
}

func (s *selectRuntime) match(text string, now time.Time, options []Option) SelectSelection {
	if now.Sub(s.typeaheadAt) >= selectTypeaheadTimeout {
		s.typeahead = ""
	}
	s.typeaheadAt = now
	lower := cases.Lower(language.Und)
	if s.typeahead == "" {
		s.typeaheadStart = SelectSelection{s.active, s.open && s.hasActive}
		if n := len(s.selected); n > 0 {
			s.typeaheadStart = SelectSelection{s.selected[n-1], true}
		}
	} else if s.typeahead == text && utf8.RuneCountInString(text) == 1 && !slices.ContainsFunc(options, func(o Option) bool {
		if !s.canFocus(o, true) {
			return false
		}
		label := optionLabel(o)
		first, width := utf8.DecodeRuneInString(label)
		second, _ := utf8.DecodeRuneInString(label[width:])
		return width < len(label) && lower.String(string(first)) == lower.String(string(second))
	}) {
		s.typeahead = ""
		s.typeaheadStart = s.typeaheadMatch
	}
	s.typeahead += text
	prefix := lower.String(s.typeahead)
	start := slices.IndexFunc(options, func(o Option) bool {
		return s.typeaheadStart.Valid && !o.Separator && o.Value == s.typeaheadStart.Value
	})
	for offset := range len(options) {
		option := options[(start+1+offset)%len(options)]
		if !s.canFocus(option, true) || !strings.HasPrefix(lower.String(optionLabel(option)), prefix) {
			continue
		}
		s.typeaheadMatch = SelectSelection{option.Value, true}
		if s.open {
			s.arrowDirection = 0
			s.active, s.hasActive, s.moveFocus, s.reveal = option.Value, true, true, true
			return SelectSelection{}
		}
		return s.typeaheadMatch
	}
	if text != " " {
		s.typeahead = ""
	}
	return SelectSelection{}
}

func (b *SelectScope) Trigger(c *ui.Context, p SelectTriggerProps, children func()) ui.Element {
	f := b.f
	f.check()
	if f.trigger.Valid() {
		panic("control.SelectScope: only one Trigger is supported")
	}
	tr := ui.Element{}
	if p.Render != nil {
		tr = p.Render(c)
	} else {
		tr = ui.ButtonBase(c)
	}
	t := theme.TokensOf(c)
	f.fontSize = theme.ControlFontSize(c, selectReferenceFont(f.style, p.Size), p.FontSize)
	invalid := fieldInputInvalid(c, p.Invalid)
	disabled := p.Disabled || f.p.Disabled
	s := f.s
	tr.Role(ui.RoleComboBox).HasPopup(ui.PopupListBox).ReadOnly(f.p.ReadOnly).Disabled(disabled).Invalid(invalid).Bind(&s.trigger).FocusRing(false).Cursor(ui.CursorPointer)
	if p.Render == nil {
		f.style.Trigger(c, tr, p.Size == Small, selectExtraHeight(p.Size), f.fontSize, 4, invalid)
	}
	tr.HandleInput(func(ev ui.InputEvent) bool { return s.triggerInput(ev, s.open, true) })
	if disabled {
		tr.DimDisabled(false).Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	if p.Label != "" {
		tr.Label(p.Label)
	}
	f.trigger = tr
	s.enabled = s.enabled && !tr.IsDisabled()
	f.resolveInput()
	tr.Expanded(s.open)
	tr.Children(func() {
		if children != nil {
			children()
		} else {
			b.Value(c, SelectValueProps{}, nil)
		}
		f.style.Chevron(c).TextColor(t.MutedForeground)
	})
	if tr.Clicked() && !s.mousePress.released && s.enabled {
		opening := !s.open
		f.s.openDirection = 0
		f.setOpen(opening, "trigger-press")
		if opening && s.open {
			s.touch = s.triggerTouch
		}
		s.triggerTouch = false
	} else if _, held := tr.PressedButton(); !held {
		s.triggerTouch = false
	}
	if p.Render == nil {
		return ButtonGroupSelectItem(c, tr, invalid)
	}
	return ButtonGroupItem(c, tr)
}

func (b *SelectScope) Value(c *ui.Context, p SelectValueProps, children func(SelectValueView)) ui.Element {
	f := b.f
	f.check()
	row := ui.Row(c).Grow(1).MinWidth(0).Gap(6).AlignItems(ui.Center)
	f.value = row
	f.triggerPlaceholder = p.Placeholder
	view := SelectValueView{Value: f.state.Value, Values: slices.Clone(f.state.Values), Options: slices.Clone(f.options), Multiple: f.p.Multiple}
	row.Children(func() {
		if children != nil {
			row.IgnoreInput(true)
			children(view)
			return
		}
		f.values = append(f.values, selectValueFrame{row, p.Placeholder})
	})
	if (!f.p.Multiple && !f.state.Value.Valid) || (f.p.Multiple && len(f.state.Values) == 0) {
		row.TextColor(theme.TokensOf(c).MutedForeground)
	}
	return row
}
func (f *selectFrame) valueText(placeholder string) string {
	labels := []string{}
	for _, v := range f.s.selected {
		label := v
		for _, o := range f.options {
			if !o.Separator && o.Value == v {
				label = optionLabel(o)
				break
			}
		}
		labels = append(labels, label)
	}
	if len(labels) > 0 {
		return strings.Join(labels, ", ")
	}
	if placeholder == "" {
		return "Select an option"
	}
	return placeholder
}

func (b *SelectScope) Content(c *ui.Context, p SelectContentProps, children func()) ui.Element {
	f := b.f
	f.check()
	if !f.trigger.Valid() {
		panic("control.SelectScope: Content requires an earlier Trigger")
	}
	f.content = p
	anchor := f.trigger
	if p.Anchor != nil {
		anchor = c.Resolve(*p.Anchor)
	}
	if !anchor.Valid() {
		return ui.Element{}
	}
	f.itemAligned = p.AlignItemWithTrigger == nil || *p.AlignItemWithTrigger
	f.itemAligned = f.itemAligned && !f.s.touch
	var pose comboPose
	var present bool
	if f.itemAligned {
		pose, present = comboPoseShown, f.s.open
		if f.s.open {
			f.s.motion = comboMotion{initialized: true, shown: true, from: comboPoseShown, to: comboPoseShown}
		} else {
			f.s.motion = comboMotion{}
		}
	} else {
		pose, present = f.s.motion.update(c, f.s.open)
	}
	f.hidden = !present
	if !present && !f.manual {
		return ui.Element{}
	}
	menu := theme.MenuOf(c).ForScene()
	f.contentFontSize = f.fontSize
	if f.contentFontSize <= 0 || p.FontSize > 0 && finiteNumber(float64(p.FontSize)) {
		f.contentFontSize = theme.ControlFontSize(c, f.style.Font, p.FontSize)
	}
	direction := c.Direction()
	build := func() {
		panel := ui.Themed(c, menu.Theme()).Key(f.s).Role(ui.RolePopup).FontSize(f.contentFontSize).Clip().IgnoreInput(!f.s.open).AccessHidden(!f.s.open)
		panel.Focusable().TabStop(false).HandleInput(f.s.input)
		f.style.Panel(c, panel, menu, true)
		f.panel = panel
		panel.Clicked()
		w, h := c.Size()
		width := max(f.style.MinimumWidth, anchor.LayoutBounds().W)
		if p.Width > 0 {
			width = p.Width
		}
		width = min(width, max(float32(1), w-10))
		maxHeight := max(float32(1), h-20)
		if p.MaxHeight > 0 {
			maxHeight = min(maxHeight, p.MaxHeight)
		}
		if f.itemAligned && f.s.open {
			s := f.s
			if s.measured && s.aligned {
				if s.alignWindowH != h || s.alignLimit != maxHeight {
					// Re-reveal once when the vertical aperture changes. Width
					// and direction changes keep the user's current scroll.
					s.alignHeight = max(float32(1), min(s.contentHeight, maxHeight))
					s.reveal = true
					c.Invalidate()
				}
				s.alignHeight = max(float32(1), min(s.alignHeight, maxHeight))
				s.alignX = max(float32(5), min(w-width-5, s.alignPreferredX))
				s.alignY = max(float32(10), min(h-s.alignHeight-10, s.alignY))
			}
			s.alignWindowH, s.alignLimit = h, maxHeight
		}
		panel.Width(width).MaxWidth(max(float32(1), w-10)).MaxHeight(maxHeight)
		if f.hidden {
			panel.Absolute().Left(-10000).Top(-10000).Opacity(0).IgnoreInput(true).AccessHidden(true)
		} else {
			side, align := p.Side, p.Align
			if side == "" {
				side = SelectSideBottom
			}
			if align == "" {
				align = SelectAlignCenter
			}
			at, self := comboAnchors(ComboboxSide(side), ComboboxAlign(align), c.Direction())
			panel.AttachTo(anchor, at, self).AttachEdgeMargin(5)
			gap := float32(4)
			if p.SideOffset != nil {
				gap = *p.SideOffset
			}
			physical := comboPhysicalSide(ComboboxSide(side), c.Direction())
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
			if f.itemAligned && f.s.measured && f.s.aligned {
				// AttachTo retains native popover focus/Tab ownership. Its Top/Left
				// offsets apply after edge fitting, so compensate for the fitted
				// top-left origin rather than subtracting the raw anchor position.
				a := anchor.LayoutBounds()
				x := selectTopLeftAttachmentBase(a.X, a.W, width, w, 5)
				y := selectTopLeftAttachmentBase(a.Y, a.H, f.s.alignHeight, h, 5)
				panel.AttachTo(anchor, ui.AnchorTopLeft, ui.AnchorTopLeft).Margin(0).Left(f.s.alignX - x).Top(f.s.alignY - y).Height(f.s.alignHeight).MaxHeight(f.s.alignHeight)
			}
		}
		if p.Style != nil {
			p.Style(panel)
		}
		previous := f.inContent
		f.inContent = true
		panel.Children(children)
		f.inContent = previous
		if f.s.open {
			outside := panel.PressedOutside()
			if outside || panel.OverlayShortcut(0, ui.KeyEscape) {
				reason := "escape-key"
				if outside {
					reason = "outside-press"
				}
				f.setOpen(false, reason)
			}
		}
	}
	ui.Overlay(c, build)
	if !f.panel.Valid() {
		return ui.Element{}
	}
	f.panel.IgnoreInput(!f.s.open).AccessHidden(!f.s.open)
	if !f.hidden {
		f.s.motion.observe(anchor, f.panel)
		if !f.itemAligned {
			f.s.motion.apply(c, anchor, f.panel, pose)
		}
		f.measurePanel = func() { f.observeGeometry(c, anchor, direction, nil) }
	}
	return f.panel
}

// The public top-left attachment can fit on either end of its anchor, then
// move into the window. Account for that base before applying an exact pose.
func selectTopLeftAttachmentBase(start, anchorSize, panelSize, limit, edge float32) float32 {
	overflow := func(at float32) float32 {
		return max(float32(0), edge-at) + max(float32(0), at+panelSize-limit+edge)
	}
	at := start
	if other := start + anchorSize - panelSize; overflow(other) < overflow(at) {
		at = other
	}
	return max(edge, min(at, limit-edge-panelSize))
}

func (b *SelectScope) List(c *ui.Context, p SelectListProps, children func()) ui.Element {
	f := b.f
	f.check()
	if !f.inContent {
		panic("control.SelectScope: List belongs inside Content")
	}
	if p.Scroll != nil {
		f.scroll = p.Scroll
	}
	list := ui.Scroll(c).TrackScroll(f.scroll).MinHeight(0).FillWidth().Scrollbars(false).Role(ui.RoleListBox).Multiselectable(f.p.Multiple).Label(p.Label)
	_, height := c.Size()
	maxHeight := max(float32(1), height-20)
	if f.content.MaxHeight > 0 {
		maxHeight = min(maxHeight, f.content.MaxHeight)
		if f.s.hosted {
			maxHeight = f.content.MaxHeight
		}
	}
	list.MaxHeight(maxHeight)
	if f.itemAligned && f.s.measured && f.s.aligned {
		list.Height(f.s.alignHeight - 2)
	}
	f.list = list
	previous := f.inList
	f.inList = true
	list.Children(children)
	f.inList = previous
	return list
}
func (b *SelectScope) Group(c *ui.Context, label string, children func()) ui.Element {
	f := b.f
	f.check()
	group := ui.Column(c).FillWidth().Padding(f.style.GroupPad).Role(ui.RoleGroup).Label(label)
	group.Children(func() {
		previous := f.group
		f.group = group
		defer func() { f.group = previous }()
		if label != "" {
			b.Label(c, label)
		}
		if children != nil {
			children()
		}
	})
	return group
}
func (b *SelectScope) Label(c *ui.Context, text string) ui.Element {
	b.f.check()
	if !b.f.group.Valid() {
		panic("control.SelectScope: Label belongs inside Group")
	}
	f := b.f
	label := f.style.Caption(c, text, f.contentFontSize, theme.TokensOf(c).MutedForeground)
	f.group.LabelledBy(label)
	return label
}
func (b *SelectScope) Separator(c *ui.Context) ui.Element {
	b.f.check()
	style := b.f.style
	color := theme.TokensOf(c).Border
	if style.HalfSeparator {
		color = color.Alpha(.5)
	}
	return ui.Box(c).FillWidth().Height(1).Margin(style.SeparatorY, -max(float32(4), style.GroupPad)).
		Background(color).IgnoreInput(true).AccessHidden(true)
}
func (b *SelectScope) Collection(c *ui.Context, children func(*ui.Context, Option, int)) {
	f := b.f
	f.check()
	for i, o := range f.options {
		if children != nil {
			children(c.Key(selectItemKey{o.Value}), o, i)
		} else if o.Separator {
			b.Separator(c)
		} else {
			b.Item(c, o.Value, SelectItemProps{}, nil)
		}
	}
}
func (b *SelectScope) Item(c *ui.Context, value string, p SelectItemProps, children func()) ui.Element {
	f := b.f
	f.check()
	if !f.inList {
		panic("control.SelectScope: Item belongs inside List")
	}
	for _, old := range f.items {
		if old.option.Value == value {
			panic("control.SelectScope: duplicate Item " + value)
		}
	}
	o := Option{Value: value, Label: p.Label, Disabled: p.Disabled}
	known := false
	for i, item := range f.options {
		if !item.Separator && item.Value == value {
			o = item
			o.Disabled = o.Disabled || p.Disabled
			if p.Label != "" {
				o.Label = p.Label
			}
			if f.manual {
				o.Disabled = p.Disabled
			}
			f.options[i] = o
			known = true
			break
		}
	}
	if !known {
		if !f.manual {
			panic("control.SelectScope: Item missing from Options: " + value)
		}
		f.options = append(f.options, o)
	}
	menu := theme.MenuOf(c).ForScene()
	t := &menu.Tokens
	style := f.style
	item := ui.ButtonBase(c.Key(selectItemKey{value})).Role(ui.RoleOption).Label(optionLabel(o)).Description(o.Description).
		TabStop(false).MinHeight(style.RowHeight).Padding(style.RowY, style.RowStart).PaddingEnd(style.RowEnd).Gap(style.RowGap).AlignSelf(ui.Stretch).AlignItems(ui.Center).
		Radius(t.Radius * style.RowRadius).LineHeight(style.Line).FontWeight(style.RowWeight).AccessDisabled(o.Disabled).DimDisabled(false).FocusRing(false).Cursor(ui.CursorDefault)
	if o.Disabled {
		item.Opacity(.5)
	}
	runtime := f.s
	item.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputPointerMove {
			return runtime.input(ev)
		}
		if ev.Pointer == ui.PointerTouch || o.Disabled || !runtime.open || !runtime.enabled ||
			(runtime.hasActive && runtime.active == value) {
			return false
		}
		runtime.active, runtime.hasActive, runtime.moveFocus, runtime.reveal = value, true, true, false
		return true
	})

	var text, check ui.Element
	item.Children(func() {
		text = ui.Row(c).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Center).IgnoreInput(true).AccessHidden(true)
		text.Children(func() {
			if children != nil {
				children()
			} else {
				ui.Text(c, optionLabel(o)).SingleLine()
			}
		})
		check = ui.Box(c).Absolute().End(8).TopPercent(50).Size(style.Icon, style.Icon).Translate(0, -style.Icon/2).IgnoreInput(true).AccessHidden(true)
	})
	f.items = append(f.items, selectItemFrame{o, item, text, check})
	if item.Clicked() && !f.hidden {
		f.itemIntents = append(f.itemIntents, selectIntent{kind: "choose", value: value})
	}
	return item
}

func (b *SelectScope) ScrollUpButton(c *ui.Context) ui.Element   { return b.scrollArrow(c, -1) }
func (b *SelectScope) ScrollDownButton(c *ui.Context) ui.Element { return b.scrollArrow(c, 1) }
func (b *SelectScope) scrollArrow(c *ui.Context, direction int) ui.Element {
	f := b.f
	f.check()
	if !f.inContent {
		panic("control.SelectScope: scroll buttons belong inside Content")
	}
	s := f.s
	if f.hidden || s.touch {
		return ui.Element{}
	}
	visible := f.scroll.Y > 0
	if direction > 0 {
		visible = f.scroll.Y < f.scroll.MaxY
	}
	if !visible {
		if s.arrowDirection == direction {
			s.arrowDirection = 0
		}
		return ui.Element{}
	}
	t := theme.TokensOf(c)
	height := f.style.ArrowHeight()
	e := ui.Box(c).Absolute().Start(0).End(0).Height(height).ZIndex(10).Background(t.Popover).AccessHidden(true).AlignItems(ui.Center).Justify(ui.Center)
	if direction < 0 {
		e.Top(0)
		f.scrollArrows[0] = e
	} else {
		e.Bottom(0)
		f.scrollArrows[1] = e
	}
	e.Children(func() {
		glyph := f.style.Chevron(c)
		if direction < 0 {
			glyph.Rotate(180)
		}
	})
	// Layout or keyboard reveal can put an arrow under a stationary pointer.
	// Begin scrolling on pointer motion, as the source arrow does.
	e.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerMove && ev.Pointer != ui.PointerTouch && s.open && s.arrowDirection != direction {
			s.arrowDirection, s.arrowAt = direction, ev.Time
			return true
		}
		return false
	})
	hovered := e.Hovered()
	capturedHover := false
	press := s.mousePress
	if press.opening && press.moved && !press.released {
		x, y := f.trigger.LocalToWindow(press.x, press.y)
		capturedHover = selectPointerContains(e, x, y, 0)
		hovered = capturedHover
	}
	if pointer := f.hostedPointer; pointer != nil && pointer.Moved && !pointer.Released {
		capturedHover = selectPointerContains(e, pointer.Point.X, pointer.Point.Y, 0)
		hovered = capturedHover
	}
	if capturedHover && s.arrowDirection != direction {
		s.arrowDirection, s.arrowAt = direction, c.Now()
	}
	if s.arrowDirection != direction {
		return e
	}
	if !hovered {
		s.arrowDirection = 0
		return e
	}
	remaining := 40*time.Millisecond - c.Now().Sub(s.arrowAt)
	if remaining <= 0 {
		s.hasActive = false
		s.arrowAt = c.Now()
		f.scroll.Y = selectArrowTarget(s.geometry, s.panelBox, direction, f.scroll.Y, f.scroll.MaxY, height)
		c.Invalidate()
		remaining = 40 * time.Millisecond
	}
	c.After(remaining)
	return e
}
func selectArrowTarget(items []selectItemGeometry, panel ui.Rect, direction int, y, maxY, arrowHeight float32) float32 {
	if direction < 0 {
		for i, g := range items {
			if g.box.Y >= panel.Y+arrowHeight-1 {
				if i > 0 {
					return max(float32(0), min(maxY, y+items[i-1].box.Y-panel.Y-arrowHeight))
				}
				return 0
			}
		}
		return 0
	}
	for _, g := range items {
		if g.box.Y+g.box.H > panel.Y+panel.H-arrowHeight+1 {
			return min(maxY, max(float32(0), y+g.box.Y+g.box.H-panel.Y-panel.H+arrowHeight))
		}
	}
	return maxY
}

func (f *selectFrame) observeGeometry(c *ui.Context, anchor ui.Element, direction ui.Direction, position func(SelectListGeometry) float32) {
	panel, value, list := f.panel, f.value, f.list
	items := slices.Clone(f.items)
	s, scroll := f.s, f.scroll
	itemAligned, maxHeight := f.itemAligned, f.content.MaxHeight
	if s.opening || !s.open || (!itemAligned && position == nil) {
		s.positionItem = SelectSelection{}
	}
	previousAnchor := anchor.LayoutBounds()
	reveal := s.reveal
	arrowHeight := f.style.ArrowHeight()
	panel.Draw(func(_ *ui.Painter, _ ui.Rect) {
		s.panelBox = panel.LayoutBounds()
		if itemAligned {
			s.triggerBox = anchor.LayoutBounds()
			if value.Valid() {
				s.valueBox = value.LayoutBounds()
			} else {
				s.valueBox = s.triggerBox
			}
		}
		s.geometry = s.geometry[:0]
		for _, item := range items {
			s.geometry = append(s.geometry, selectItemGeometry{item.option.Value, item.item.LayoutBounds(), item.text.LayoutBounds()})
		}
		if len(items) > 0 {
			s.contentHeight = items[len(items)-1].item.LayoutBounds().Y + items[len(items)-1].item.LayoutBounds().H - items[0].item.LayoutBounds().Y + 10
		}
		if list.Valid() {
			s.contentHeight = scroll.MaxY + list.LayoutBounds().H + 2
		}
		// Native ScrollIntoView sees the scroll viewport, but not the two
		// overlaid arrow gutters. Correct only a requested keyboard/open reveal;
		// ordinary wheel/arrow scrolling must remain free to leave active behind.
		if reveal && s.open && s.hasActive && list.Valid() {
			viewport := list.LayoutBounds()
			top, bottom := viewport.Y, viewport.Y+viewport.H
			if scroll.Y > 0 {
				top += arrowHeight
			}
			if scroll.Y < scroll.MaxY {
				bottom -= arrowHeight
			}
			for _, item := range s.geometry {
				if item.value != s.active {
					continue
				}
				y := scroll.Y
				if item.box.Y < top {
					y -= top - item.box.Y
				} else if item.box.Y+item.box.H > bottom {
					y += item.box.Y + item.box.H - bottom
				}
				y = max(float32(0), min(scroll.MaxY, y))
				if y-scroll.Y > .5 || scroll.Y-y > .5 {
					scroll.Y, s.reveal = y, true
					c.Invalidate()
					if position != nil {
						// Measure after the changed scroll is reflected in layout.
						return
					}
				}
				break
			}
		}
		if position != nil && s.open && list.Valid() {
			g := SelectListGeometry{Viewport: list.LayoutBounds(), ScrollY: scroll.Y, MaxScrollY: scroll.MaxY}
			foundPositionItem := false
			for _, item := range s.geometry {
				if s.hasActive && item.value == s.active {
					g.Value, g.Row = item.text, item.box
				}
				if s.positionItem.Valid && item.value == s.positionItem.Value {
					g.OpeningValue, foundPositionItem = item.text, true
				}
			}
			if !foundPositionItem {
				s.positionItem = SelectSelection{Value: s.active, Valid: g.Value.H > 0}
				g.OpeningValue = g.Value
			}
			if y := position(g); finiteNumber(float64(y)) && y != scroll.Y {
				scroll.Y = max(0, min(scroll.MaxY, y))
				c.Invalidate()
			}
		}
		if !itemAligned || !s.open || (s.measured && !s.aligned) {
			return
		}
		w, h := c.Size()
		a, p := s.triggerBox, s.panelBox
		if !s.measured && (a.Y < 20 || a.Y+a.H > h-40 || p.H < min(float32(100), s.contentHeight)) {
			s.measured, s.aligned = true, false
			return
		}
		text := s.alignmentText()
		x := a.X
		if text.W > 0 {
			x = p.X + s.valueBox.X - text.X
			if direction == ui.RightToLeft {
				x += s.valueBox.W - text.W
			}
		}
		previousX := s.alignPreferredX
		s.alignPreferredX = x
		if s.measured {
			// Attachment offsets used the previous frame's anchor bounds.
			if x-previousX > .5 || previousX-x > .5 || a != previousAnchor {
				c.Invalidate()
			}
			limit := h - 20
			if maxHeight > 0 {
				limit = min(limit, maxHeight)
			}
			remaining := max(float32(0), limit-s.alignHeight)
			if remaining <= .5 {
				return
			}
			delta := scroll.Y
			if s.alignTopPinned {
				delta = max(float32(0), s.contentHeight-s.alignHeight-scroll.Y)
			}
			growth := min(remaining, delta)
			if s.alignTopPinned {
				growth = min(growth, max(float32(0), h-10-s.alignY-s.alignHeight))
			} else {
				growth = min(growth, max(float32(0), s.alignY-10))
			}
			if growth > .5 {
				s.alignHeight += growth
				if !s.alignTopPinned {
					s.alignY -= growth
					scroll.Y = max(float32(0), scroll.Y-growth)
				}
				c.Invalidate()
			}
			return
		}
		s.measured, s.aligned = true, true
		s.alignX = max(float32(5), min(w-p.W-5, x))
		// The selected item's measured text center, rather than a fixed row
		// estimate, stays over the value. Bounded overflow uses the native scroll.
		itemOffset := text.Y - p.Y + scroll.Y + text.H/2
		valueCenter := s.valueBox.Y + s.valueBox.H/2
		idealTop := valueCenter - itemOffset
		top := max(float32(10), idealTop)
		height := min(s.contentHeight, h-10-top)
		topLimit := s.contentHeight - max(float32(0), 10+itemOffset-valueCenter)
		s.alignTopPinned = topLimit < height
		height = min(height, topLimit)
		if maxHeight > 0 {
			height = min(height, maxHeight)
		}
		if height+1 < min(float32(100), s.contentHeight) {
			s.aligned = false
			return
		}
		s.alignHeight = max(float32(1), height)
		s.alignY = max(float32(10), min(h-height-10, idealTop))
		if !s.alignedScroll {
			scroll.Y = max(float32(0), min(max(float32(0), s.contentHeight-height), s.alignY+itemOffset-valueCenter))
			s.alignedScroll = true
		}

		c.Invalidate()
	})
}

func (s *selectRuntime) alignmentText() ui.Rect {
	if len(s.geometry) == 0 {
		s.positionItem = SelectSelection{}
		return ui.Rect{}
	}
	fallback := s.geometry[0]
	preferred := fallback.value
	if s.measured && s.hasActive {
		preferred = s.active
	} else if len(s.selected) > 0 {
		preferred = s.selected[len(s.selected)-1]
	}
	for _, item := range s.geometry {
		if item.text.H <= 0 {
			continue
		}
		if s.positionItem.Valid && item.value == s.positionItem.Value {
			return item.text
		}
		if item.value == preferred {
			fallback = item
		}
	}
	s.positionItem = SelectSelection{Value: fallback.value, Valid: fallback.text.H > 0}
	return fallback.text
}

// The trigger owns the captured press. Hit the previously displayed bounds
// at the actual release point, while validating options in the current build.
func selectPointerContains(e ui.Element, x, y, margin float32) bool {
	px, py, ok := e.WindowToLocal(x, y)
	box := e.LayoutBounds()
	return ok && box.W > 0 && box.H > 0 &&
		(ui.Rect{X: -margin, Y: -margin, W: box.W + 2*margin, H: box.H + 2*margin}).Contains(px, py)
}

func (f *selectFrame) finishMousePress() {
	s := f.s
	press := s.mousePress
	if press.released {
		s.mousePress = selectMousePress{}
	} else if !s.enabled || f.trigger.IsDisabled() {
		// Keep consuming the former trigger press through its release.
		s.mousePress.opening = false
		return
	} else if !press.started.IsZero() {
		if button, down := f.trigger.PressedButton(); !down || button != 0 {
			s.mousePress = selectMousePress{}
			return
		}
	}
	if !press.opening || !s.open || !s.enabled || !f.panel.Valid() || f.hidden || f.trigger.IsDisabled() {
		return
	}
	if press.canceled {
		f.setOpen(false, "cancel-open")
		return
	}
	if !press.released && !press.moved {
		return
	}
	x, y := f.trigger.LocalToWindow(press.x, press.y)
	if !selectPointerContains(f.panel, x, y, 0) {
		if press.released && !selectPointerContains(f.trigger, x, y, 2) {
			f.setOpen(false, "cancel-open")
		}
		return
	}
	f.applyPointer(x, y, press.released, press.held, press.dragged)
}

func (f *selectFrame) applyPointer(x, y float32, released, held, dragged bool) {
	s := f.s
	if f.list.Valid() && !selectPointerContains(f.list, x, y, 0) {
		return
	}
	for _, arrow := range f.scrollArrows {
		if selectPointerContains(arrow, x, y, 0) {
			return
		}
	}
	for _, item := range f.items {
		if !item.canChoose() || !selectPointerContains(item.item, x, y, 0) {
			continue
		}
		key := item.option.Value
		if !released {
			if !s.hasActive || s.active != key {
				s.active, s.hasActive, s.moveFocus = key, true, true
			}
		} else if held || (dragged && !slices.Contains(s.selected, key)) {
			f.choose(key, "item-press")
		}
		return
	}
}

func (f *selectFrame) finish() {
	defer func() {
		f.alive = false
		f.c, f.state = nil, nil
		f.p = SelectRootProps{}
		f.options, f.items, f.values = nil, nil, nil
		f.intents, f.itemIntents, f.measurePanel, f.onTab = nil, nil, nil, nil
		f.trigger, f.value, f.panel, f.list = ui.Element{}, ui.Element{}, ui.Element{}, ui.Element{}
		f.scrollArrows = [2]ui.Element{}
		f.hostedPointer = nil
		f.group = ui.Element{}
	}()
	s := f.s
	previous := s.options
	f.syncRenderedOptions()
	if s.opening && len(f.itemIntents) != 0 {
		f.updateOptionFocus(previous)
		s.opening = false
	}
	f.validateOptions()
	mouseReleased := s.mousePress.released
	openBeforeMouse := s.open
	f.finishMousePress()
	if pointer := f.hostedPointer; pointer != nil && s.open && s.enabled && !f.hidden {
		mouseReleased = pointer.Released
		f.applyPointer(pointer.Point.X, pointer.Point.Y, pointer.Released, pointer.Held, pointer.Dragged)
	}
	for _, intent := range f.itemIntents {
		f.applyIntent(intent)
	}
	if (mouseReleased && openBeforeMouse != s.open) || ((mouseReleased || len(f.itemIntents) != 0) && f.changed) {
		// Value and popup motion were built before these inputs were resolved.
		f.c.Invalidate()
	}
	if s.hosted && s.tab != 0 {
		if f.onTab != nil {
			f.onTab(s.tab < 0)
		}
		s.tab = 0
	}
	// Application callbacks may control open directly in the same build, for
	// example closing a multiple list after a domain-specific maximum is met.
	if f.state.Open != s.open {
		if !f.state.Open {
			s.open = false
			s.mousePress.opening = false
			s.trigger.Focus()
		}
		f.c.Invalidate()
	}
	if openBeforeMouse && !s.open {
		s.options = slices.Clone(f.options)
	}
	f.selected()
	f.updateOptionFocus(previous)
	f.renderSelection()
}

func (f *selectFrame) syncRenderedOptions() {
	s := f.s
	clear(s.nativeDisabled)
	if f.panel.Valid() {
		rendered := make([]Option, 0, len(f.items))
		for _, row := range f.items {
			rendered = append(rendered, row.option)
			if row.item.IsDisabled() {
				if s.nativeDisabled == nil {
					s.nativeDisabled = make(map[string]bool)
				}
				s.nativeDisabled[row.option.Value] = true
			}
		}
		if f.manual {
			f.options = rendered
		}
		if s.open && !f.hidden {
			s.options = rendered
			return
		}
	}
	s.options = slices.Clone(f.options)
}

func (f *selectFrame) renderSelection() {
	s := f.s
	for _, v := range f.values {
		v.text.Children(func() { ui.Text(f.c, f.valueText(v.placeholder)).SingleLine() })
	}
	for i, item := range f.items {
		value := item.option.Value
		active := s.open && s.hasActive && s.active == value
		selected := slices.Contains(s.selected, value)
		item.item.PositionInSet(i+1, len(f.items)).AccessSelected(selected)
		if active {
			bg, fg := theme.MenuOf(f.c).ForScene().Highlight(false)
			item.item.Background(bg).TextColor(fg)
			// An option can keep its value and position but acquire a new
			// native identity under a different group. Follow it only when
			// its previous native row still owns the keyboard focus.
			if s.enabled && !s.moveFocus && s.activeOption.Focused(f.c) && !item.item.Focused() {
				s.moveFocus, s.reveal = true, true
			}
			item.item.Bind(&s.activeOption)
		}
		if selected {
			item.check.Children(func() { indicator.Check(f.c).Size(f.style.Icon, f.style.Icon).FontSize(f.style.Icon) })
		}
		if active && s.moveFocus && s.enabled {
			// Hover updates focus in place. Keyboard navigation requests its
			// own reveal, including the space reserved for scroll arrows.
			item.item.Focus(ui.FocusOptions{PreventScroll: !s.reveal})
		}
		if active && s.reveal && (!f.itemAligned || s.measured) {
			item.item.ScrollIntoView()
		}
	}

	leftPanel := f.panel.FocusLeft()
	if (leftPanel || f.trigger.FocusLeft()) && !f.trigger.FocusWithin() && !f.panel.FocusWithin() {
		s.resetTypeahead()
		// A separately attached panel's focus scope need not include the trigger.
		if !s.hosted && s.open && (leftPanel || f.content.Anchor != nil) {
			f.setOpen(false, "focus-out")
		}
	}
	if f.trigger.Valid() {
		f.trigger.Expanded(s.open).TabStop(!s.open).Value(f.valueText(f.triggerPlaceholder))
		if s.open && f.list.Valid() {
			f.trigger.Controls(f.list)
		}
		if f.changed {
			f.trigger.SetChanged()
		}
	}
	if !s.open && f.panel.Valid() {
		f.panel.AccessHidden(true).IgnoreInput(true)
		if !s.hosted && (f.itemAligned || !theme.MenuOf(f.c).Animated()) {
			f.panel.Opacity(0)
		}
	}
	if f.measurePanel != nil {
		f.measurePanel()
	}
	s.moveFocus, s.reveal, s.opening = false, false, false
	if !s.open {
		s.arrowDirection = 0
	}
}

func (f *selectFrame) updateOptionFocus(previous []Option) {
	s := f.s
	if !s.open || !s.enabled || !f.panel.Valid() || f.hidden {
		return
	}
	if s.opening {
		f.initialHighlight()
		if !s.hasActive && f.itemAligned && s.openDirection == 0 {
			for _, option := range s.options {
				if s.canFocus(option, s.legacySkipDisabled) {
					s.active, s.hasActive = option.Value, true
					break
				}
			}
		}
		if !s.hasActive && (s.hosted || f.itemAligned || s.openDirection != 0) {
			f.panel.Focus()
		}
		return
	}
	if !s.hasActive && !s.moveFocus && !f.panel.Focused() {
		return
	}
	var start int
	if s.hasActive {
		match := func(o Option) bool { return !o.Separator && o.Value == s.active }
		previousIndex := slices.IndexFunc(previous, match)
		currentIndex := slices.IndexFunc(s.options, match)
		if currentIndex >= 0 && s.canFocus(s.options[currentIndex], s.legacySkipDisabled) {
			if previousIndex >= 0 && previousIndex != currentIndex {
				s.moveFocus, s.reveal = true, true
			}
			return
		}
		start = min(len(s.options), max(0, previousIndex))
	}
	// A removed row gives focus to the next enabled row at its former index,
	// or the nearest preceding row at the end of the list.
	next := slices.IndexFunc(s.options[start:], func(o Option) bool { return s.canFocus(o, true) })
	if next >= 0 {
		next += start
	} else {
		for i := start - 1; i >= 0; i-- {
			if s.canFocus(s.options[i], true) {
				next = i
				break
			}
		}
	}
	if next >= 0 {
		s.active, s.hasActive = s.options[next].Value, true
		s.moveFocus, s.reveal = true, true
	} else {
		s.hasActive = false
		if !f.panel.Focused() {
			f.panel.Focus()
		}
	}
}

// FormValues returns a copy suitable for application-owned form submission.
func (b *SelectScope) FormValues() []string {
	b.f.check()
	if b.f.p.Multiple {
		return slices.Clone(b.f.state.Values)
	}
	if b.f.state.Value.Valid {
		return []string{b.f.state.Value.Value}
	}
	return nil
}
