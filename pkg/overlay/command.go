package overlay

import (
	"math"
	"slices"
	"sort"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/commandstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// CommandBinding supplies real keys; CommandItem.Shortcut is display text.
// Character keys require Ctrl or Super: ordinary typing, Shift and Alt
// characters stay with the native editor.
type CommandBinding struct {
	Modifiers ui.Modifiers
	Key       ui.Key
}

type CommandItem struct {
	// Key keeps highlight and row state stable when duplicate values are reordered.
	// Without it identity is Value and its occurrence in Items.
	Key, Value, Label, Description, Group, Shortcut string
	// GroupKey identifies a group independently of its visible Group label.
	// An empty key uses Group for both identity and the default heading.
	GroupKey                     string
	Keywords                     []string
	Icon                         *ui.SVG
	Disabled, Separator, Checked bool
	Binding                      *CommandBinding
	// ForceMount keeps this command in the virtual list during filtering.
	// It stays selectable but is excluded from the matching result count.
	ForceMount bool
	// FilterInForcedGroup uses normal search ranking for this item when its
	// group is force-mounted. An item with ForceMount always stays visible.
	FilterInForcedGroup bool
	// AlwaysRender keeps this separator visible during search.
	AlwaysRender bool
}

type CommandGroup struct {
	// Label overrides the heading supplied by the first visible item's Group.
	Label string
	// ForceMount retains the group's commands during filtering. Retained
	// commands do not count as search matches, even when selectable.
	ForceMount bool
}

type CommandProps struct {
	Items []CommandItem
	// ItemsSource supplies the current collection, tracked for live results.
	ItemsSource func() []CommandItem
	// LoadingState controls the loading view while the search editor stays mounted.
	LoadingState *ui.Signal[bool]
	// Groups configures headings and retention by each item's group key.
	Groups                              map[string]CommandGroup
	GroupsSource                        func() map[string]CommandGroup
	Label, InputLabel, ListLabel        string
	Placeholder, EmptyText, LoadingText string
	Width, MaxHeight, RowHeight         float32
	AutoFocus, Disabled, Loading        bool
	NoLoop, NoFilter, ShowScrollbar     bool
	DisabledSource, NoLoopSource        func() bool
	// OnQueryChange reports an accepted native edit to the bound search text
	// before filtering. Programmatic updates to the binding are silent.
	OnQueryChange func(string)
	// DefaultActiveKey highlights a matching enabled command on the first
	// nonempty result set. ActiveKey takes precedence when supplied.
	DefaultActiveKey string
	// ActiveKey makes the caller own the highlighted option. It uses an item's
	// Key or, if absent, its effective Value. OnActiveChange requests a new
	// key while ActiveKey is set. Choosing an option still calls OnSelect.
	ActiveKey      *ui.Signal[string]
	OnActiveChange func(string)
	// LoadingProgress is a percentage. Nil or an invalid value marks progress
	// indeterminate. LoadingLabel names the native progress indicator.
	LoadingProgress *float64
	// ProgressSource supplies progress as it changes. A negative value marks
	// progress indeterminate.
	ProgressSource func() float64
	LoadingLabel   string
	// DisablePointerSelection keeps the active row when the pointer moves
	// across options. Clicking an enabled option still chooses it.
	DisablePointerSelection       bool
	DisablePointerSelectionSource func() bool
	// VimBindings uses Ctrl+N/J/P/K to navigate the list. Leave it off to
	// keep these keys with the platform editor.
	VimBindings       bool
	VimBindingsSource func() bool
	// Filter returns a positive match score. Higher scores come first within a
	// group; groups stay together and are ordered by their best matching item.
	// The default uses cmdk's fuzzy score for Label, with a distinct Value and
	// Keywords as aliases. An empty query retains registration order.
	Filter func(CommandItem, string) float64
	// ItemContent builds non-interactive option content with the current row's context.
	ItemContent                  func(CommandItem, bool)
	EmptyContent, LoadingContent func()
	// OnSelect handles activation of an eligible command.
	OnSelect                       func(CommandItem)
	DialogTitle, DialogDescription string
	ShowClose                      bool
	// KeepOpenOnSelect preserves the dialog and its focused search after a
	// choice. ReturnFocus identifies the opener when the dialog is dismissed.
	KeepOpenOnSelect bool
	ReturnFocus      *ui.Element
}

type commandKey struct {
	explicit, value string
	ordinal         int
}

func (k commandKey) highlightKey() string {
	if k.explicit != "" {
		return k.explicit
	}
	return k.value
}

type commandEntry struct {
	item                 CommandItem
	key                  commandKey
	score                float64
	group, heading       string
	separator, forced    bool
	groupStart, groupEnd bool
	alwaysSeparators     int
}

func (entry commandEntry) separators() int {
	if entry.separator {
		return entry.alwaysSeparators + 1
	}
	return entry.alwaysSeparators
}

type commandState struct {
	items                                          []commandEntry
	active, requested                              commandKey
	hasActive, hasRequested, requestReveal, reveal bool
	initialized, enabled, noLoop, controlled       bool
	position                                       int
	query, initialActiveKey                        string
	height                                         float32
	layout                                         commandListLayout
}

func commandEntries(p CommandProps, query string) ([]commandEntry, int) {
	entries := make([]commandEntry, 0, len(p.Items))
	occurrences := make(map[commandKey]int)
	filtering := query != "" && !p.NoFilter
	emptyQuery := strings.TrimSpace(query) == ""
	separator := false
	alwaysSeparators := 0
	for _, item := range p.Items {
		if item.Separator {
			if item.AlwaysRender {
				alwaysSeparators++
			} else if emptyQuery {
				separator = true
			}
			continue
		}
		if item.Value == "" {
			item.Value = item.Label
		}
		if item.Label == "" {
			item.Label = item.Value
		}
		if item.Value == "" {
			continue
		}
		key := commandKey{explicit: item.Key}
		if item.Key == "" {
			key.value = item.Value
		}
		key.ordinal = occurrences[key]
		occurrences[commandKey{explicit: key.explicit, value: key.value}]++
		group := item.GroupKey
		if group == "" {
			group = item.Group
		}
		forced := item.ForceMount || group != "" && p.Groups[group].ForceMount && !item.FilterInForcedGroup
		score := 1.0
		if filtering {
			if forced {
				score = 0
			} else if p.Filter != nil {
				score = p.Filter(item, query)
			} else {
				score = commandDefaultScore(item, query)
			}
		}
		if forced || score > 0 && !math.IsNaN(score) {
			entries = append(entries, commandEntry{
				item: item, key: key, score: score, group: group, forced: forced,
				separator: separator && len(entries) > 0, alwaysSeparators: alwaysSeparators,
			})
			separator = false
			alwaysSeparators = 0
		}
	}
	if filtering {
		groupScores := make(map[string]float64)
		groupOrder := make(map[string]int)
		groupSeparators := make(map[string]bool)
		groupAlwaysSeparators := make(map[string]int)
		for i, entry := range entries {
			group := entry.group
			if _, exists := groupOrder[group]; !exists {
				groupOrder[group] = i
			}
			groupScores[group] = max(groupScores[group], entry.score)
			groupSeparators[group] = groupSeparators[group] || entry.separator
			// A separator before a group follows its heading when sorting
			// changes which option appears first in the group.
			if entry.alwaysSeparators > 0 && group != "" && (i == 0 || entries[i-1].group != group) {
				groupAlwaysSeparators[group] += entry.alwaysSeparators
				entries[i].alwaysSeparators = 0
			}
		}
		sort.SliceStable(entries, func(i, j int) bool {
			a, b := entries[i], entries[j]
			if a.group == b.group {
				return a.score > b.score
			}
			// cmdk keeps ungrouped results before the ranked group sections.
			if a.group == "" || b.group == "" {
				return a.group == ""
			}
			if groupScores[a.group] != groupScores[b.group] {
				return groupScores[a.group] > groupScores[b.group]
			}
			return groupOrder[a.group] < groupOrder[b.group]
		})
		for i := range entries {
			group := entries[i].group
			if group != "" {
				start := i == 0 || entries[i-1].group != group
				entries[i].separator = i > 0 && start && groupSeparators[group]
				if start {
					entries[i].alwaysSeparators += groupAlwaysSeparators[group]
				}
			}
		}
	}
	if len(entries) > 0 {
		entries[0].separator = false
	}
	for i := range entries {
		entry := &entries[i]
		group := entry.group
		if group == "" {
			continue
		}
		entry.groupStart = i == 0 || entries[i-1].group != group
		entry.groupEnd = i == len(entries)-1 || entries[i+1].group != group
		if entry.groupStart {
			entry.heading = p.Groups[group].Label
			if entry.heading == "" {
				entry.heading = entry.item.Group
			}
		}
	}
	return entries, alwaysSeparators
}

func (s *commandState) eligible(i int) bool {
	return s.enabled && i >= 0 && i < len(s.items) && !s.items[i].item.Disabled
}
func (s *commandState) setActive(i int) {
	if !s.eligible(i) {
		s.hasActive = false
		return
	}
	if !s.hasActive || s.active != s.items[i].key || s.position != i {
		s.reveal = true
	}
	s.position, s.active, s.hasActive = i, s.items[i].key, true
}

func (s *commandState) activeIndex(key string) int {
	for i := range s.items {
		if s.items[i].key.highlightKey() == key && s.eligible(i) {
			return i
		}
	}
	return -1
}

func (s *commandState) applyActiveKey(key string) {
	if i := s.activeIndex(key); i >= 0 {
		s.setActive(i)
	} else {
		s.hasActive, s.reveal = false, false
	}
}

func (s *commandState) requestActive(i int, reveal bool) {
	if !s.controlled {
		s.setActive(i)
		s.reveal = reveal
		return
	}
	key := s.items[i].key
	if s.hasActive && key == s.active {
		s.reveal = reveal
		return
	}
	s.requested, s.hasRequested, s.requestReveal = key, true, reveal
}

func (s *commandState) takeActiveRequest() (string, bool) {
	if !s.hasRequested {
		return "", false
	}
	s.hasRequested = false
	if !s.enabled {
		return "", false
	}
	if s.requested == (commandKey{}) {
		return "", true
	}
	for i := range s.items {
		if s.items[i].key == s.requested && s.eligible(i) {
			return s.requested.highlightKey(), true
		}
	}
	return "", false
}

func (s *commandState) ensureActive(query string) {
	reset := !s.initialized || s.query != query
	if s.initialized && reset {
		s.initialActiveKey = ""
	}
	s.query, s.initialized = query, true
	if s.initialActiveKey != "" && s.enabled && len(s.items) > 0 {
		i := s.activeIndex(s.initialActiveKey)
		s.initialActiveKey = ""
		if i >= 0 {
			s.setActive(i)
			return
		}
	}
	if !reset && s.hasActive {
		for i := range s.items {
			if s.items[i].key == s.active && s.eligible(i) {
				s.setActive(i)
				return
			}
		}
	}
	s.hasActive = false
	start := 0
	if !reset && len(s.items) > 0 {
		start = min(max(0, s.position), len(s.items)-1)
	}
	for i := start; i < len(s.items); i++ {
		if s.eligible(i) {
			s.setActive(i)
			return
		}
	}
	for i := start - 1; i >= 0; i-- {
		if s.eligible(i) {
			s.setActive(i)
			return
		}
	}
}
func (s *commandState) move(delta int, wrap bool) {
	if len(s.items) == 0 {
		return
	}
	i := s.position
	if !s.hasActive {
		i = -1
		if delta < 0 {
			i = len(s.items)
		}
	}
	for range s.items {
		i += delta
		if i < 0 || i >= len(s.items) {
			if !wrap {
				return
			}
			i = (i + len(s.items)) % len(s.items)
		}
		if s.eligible(i) {
			s.requestActive(i, true)
			return
		}
	}
}

func (s *commandState) moveGroup(delta int) {
	if s.hasActive && s.items[s.position].group != "" {
		group := s.items[s.position].group
		i := s.position + delta
		for ; i >= 0 && i < len(s.items) && s.items[i].group == group; i += delta {
		}
		candidate := -1
		for ; i >= 0 && i < len(s.items); i += delta {
			entry := s.items[i]
			if entry.group != "" && s.eligible(i) {
				candidate = i
			}
			// Scanning backward remembers the earliest enabled row until
			// it reaches the start of this group, including an unlabeled group.
			start := i == 0 || s.items[i-1].group != entry.group
			if candidate >= 0 && (delta > 0 || start) {
				s.requestActive(candidate, true)
				return
			}
		}
	}
	s.move(delta, !s.noLoop)
}

func (s *commandState) edge(last bool) {
	start, delta := 0, 1
	if last {
		start, delta = len(s.items)-1, -1
	}
	for i := start; i >= 0 && i < len(s.items); i += delta {
		if s.eligible(i) {
			s.requestActive(i, true)
			return
		}
	}
}

type commandListLayout struct {
	row, describedRow, heading, groupPad, separator, scrollPad float32
}

func commandRowHeight(style commandstyle.Profile, requested, font float32) float32 {
	if requested < 24 || math.IsNaN(float64(requested)) || math.IsInf(float64(requested), 0) {
		return max(28, font*style.Line+2*style.RowY)
	}
	return requested
}

func (l commandListLayout) entryHeight(entry commandEntry) float32 {
	height := l.optionHeight(entry.item) + float32(entry.separators())*l.separator
	if entry.heading != "" {
		height += l.heading
	}
	if entry.groupStart {
		height += l.groupPad
	}
	if entry.groupEnd {
		height += l.groupPad
	}
	return height
}

func (l commandListLayout) optionHeight(item CommandItem) float32 {
	if item.Description != "" {
		return l.describedRow
	}
	return l.row
}

func (s *commandState) page(delta int) {
	if !s.hasActive {
		s.edge(delta < 0)
		return
	}
	start, target := s.position, s.position
	// Keep the current option's height as overlap between pages. Account for
	// description lines, section prefixes and disabled rows that still occupy
	// space, rather than treating every command as a 32-DIP item.
	budget := max(float32(1), s.height-s.layout.optionHeight(s.items[start].item))
	distance := float32(0)
	for i := start + delta; i >= 0 && i < len(s.items); i += delta {
		height := s.layout.entryHeight(s.items[i])
		if target != start && distance+height > budget {
			break
		}
		distance += height
		if s.eligible(i) {
			target = i
		}
		if target != start && distance >= budget {
			break
		}
	}
	s.requestActive(target, true)
}

func commandTypesText(ev ui.KeyEvent) bool {
	if ev.Mods & ^(ui.Shift|ui.Alt) != 0 {
		return false
	}
	switch ev.Key {
	case ui.KeyUnknown, ui.KeySpace, ui.KeyMinus, ui.KeyEqual, ui.KeyComma, ui.KeyPeriod, ui.KeySlash, ui.KeySemicolon, ui.KeyQuote,
		ui.KeyBracketLeft, ui.KeyBracketRight, ui.KeyBackslash, ui.KeyBackquote:
		return true
	}
	return ev.Key >= ui.Key0 && ev.Key <= ui.Key9 || ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ
}

func commandBindingValid(binding *CommandBinding) bool {
	return binding != nil && binding.Key != ui.KeyUnknown && !commandTypesText(ui.KeyEvent{Key: binding.Key, Mods: binding.Modifiers})
}

// Command renders a native search field and a virtual option list.
func Command(query *ui.Signal[string], p CommandProps) ui.Element {
	return command(query, p, nil)
}

type commandResults struct {
	items    []commandEntry
	trailing int
}

type commandHighlight struct {
	key   commandKey
	valid bool
}

func command(query *ui.Signal[string], p CommandProps, dialogHeight func() float32) ui.Element {
	if query == nil {
		panic("overlay.Command: query is required")
	}
	c := ui.Current()

	inDialog := dialogHeight != nil
	tokens := theme.TokensReader()
	fontScale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	look := func() commandstyle.Profile { return commandstyle.Of(tokens().Style) }
	font := func() float32 { return look().Font * fontScale }
	smallFont := 12 * fontScale
	layout := ui.NewMemo(func() commandListLayout {
		profile := look()
		row := commandRowHeight(profile, p.RowHeight, font())
		return commandListLayout{
			row: row, heading: profile.HeadingY*2 + smallFont*4/3,
			separator: 1 + 2*profile.SeparatorY, groupPad: profile.GroupPadding, scrollPad: profile.ScrollPad,
			describedRow: row + smallFont*4/3 + 2,
		}
	})
	height, _ := modalDimension(p.MaxHeight, 288)
	maxHeight := func() float32 {
		if inDialog {
			return min(height, dialogHeight())
		}
		return height
	}
	disabled := func() bool {
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
	}
	noLoop := func() bool {
		return p.NoLoop || p.NoLoopSource != nil && p.NoLoopSource()
	}
	loading := func() bool {
		if p.LoadingState != nil {
			return p.LoadingState.Get()
		}
		return p.Loading
	}
	root := ui.Column().Role(ui.RoleGroup).Label(p.Label).Disabled(disabled).Busy(loading).
		Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip),
			mygostyle.Dynamic(func() mygostyle.Attr {
				t, profile := tokens(), look()
				return mygostyle.Of(mygostyle.Padding(profile.RootPadding), mygostyle.Radius(t.Radius*profile.Radius),
					mygostyle.Background(t.Popover), mygostyle.TextColor(t.PopoverForeground))
			}))
	inheritedDisabled := ui.NewSignal(false)
	lastDisabled := false
	root.Draw(func(painter *ui.Painter, _ ui.Rect) {
		current := painter.Disabled()
		if current != lastDisabled {
			lastDisabled = current
			c.Post(func() {
				if root.Valid() {
					inheritedDisabled.Set(current)
				}
			})
		}
	})
	if !inDialog && p.Width > 0 && finitePopupOffset(p.Width) {
		root.Style(mygostyle.Width(p.Width), mygostyle.MaxWidth(mygostyle.Percent(100)))
	}
	results := ui.NewMemoFunc(func() commandResults {
		q := query.Get()
		if loading() {
			return commandResults{}
		}
		current := p
		if p.ItemsSource != nil {
			current.Items = p.ItemsSource()
		}
		if p.GroupsSource != nil {
			current.Groups = p.GroupsSource()
		}
		items, trailing := commandEntries(current, q)
		return commandResults{items, trailing}
	}, nil)
	highlight := ui.NewSignal(commandHighlight{})
	model := &commandState{enabled: !p.Disabled && !p.Loading, noLoop: p.NoLoop, controlled: p.ActiveKey != nil,
		layout: layout.Peek(), initialActiveKey: p.DefaultActiveKey}
	var list *ui.ListElement[commandEntry, commandKey]
	var input *ui.TextInputElement
	scroll := ui.NewScrollState()
	held := make(map[ui.Key]bool)
	options := make(map[commandKey]ui.Element)
	optionSizes := make(map[commandKey]ui.Reader[ui.Size])
	syncHighlight := func() {
		highlight.Set(commandHighlight{model.active, model.hasActive})
		if !model.hasActive || list == nil {
			return
		}
		if model.reveal {
			entry := model.items[model.position]
			size := layout.Get()
			height := size.optionHeight(entry.item)
			offset := size.entryHeight(entry) - height
			if entry.groupEnd {
				offset -= size.groupPad
			}
			list.Reveal(model.position, offset, height)
			model.reveal = false
		}
	}
	publish := func() {
		if next, ok := model.takeActiveRequest(); ok && p.OnActiveChange != nil {
			if before := p.ActiveKey.Peek(); before != next {
				p.OnActiveChange(next)
				if p.ActiveKey.Peek() == next && !model.requestReveal {
					model.applyActiveKey(next)
					model.reveal = false
				}
			}
		}
		if p.ActiveKey != nil {
			model.applyActiveKey(p.ActiveKey.Peek())
		}
		syncHighlight()
	}
	refresh := func() {
		model.enabled = !disabled() && !inheritedDisabled.Get() && !loading()
		model.noLoop = noLoop()
		r := results.Peek()
		model.items = r.items
		if p.ActiveKey != nil {
			active, currentQuery := p.ActiveKey.Peek(), query.Peek()
			model.applyActiveKey(active)
			if model.enabled && (model.initialized || len(model.items) > 0 || active != "") {
				reset := model.initialized && model.query != currentQuery || !model.initialized && active == ""
				model.query, model.initialized = currentQuery, true
				if reset {
					model.requested, model.hasRequested, model.requestReveal = commandKey{}, true, true
					if model.hasActive {
						model.hasRequested = false
					} else {
						model.edge(false)
					}
					publish()
					return
				}
			}
		} else {
			model.ensureActive(query.Peek())
		}
		syncHighlight()
	}
	choose := func(at int, updateActive bool) {
		if !model.eligible(at) || input.Composing() {
			return
		}
		item := model.items[at].item
		if updateActive {
			model.requestActive(at, false)
			publish()
		}
		if p.OnSelect != nil {
			p.OnSelect(item)
		}
	}
	key := func(k ui.TextKey) bool {
		if !model.enabled || input.Composing() {
			return false
		}
		refresh()
		key, mods := k.Key, k.Mods
		if (p.VimBindings || p.VimBindingsSource != nil && p.VimBindingsSource()) && mods&^ui.Alt == ui.Ctrl {
			switch key {
			case ui.KeyN, ui.KeyJ:
				key, mods = ui.KeyDown, mods&^ui.Ctrl
			case ui.KeyP, ui.KeyK:
				key, mods = ui.KeyUp, mods&^ui.Ctrl
			}
		}
		if mods&^ui.Alt == ui.Super {
			switch key {
			case ui.KeyUp:
				key, mods = ui.KeyHome, 0
			case ui.KeyDown:
				key, mods = ui.KeyEnd, 0
			}
		}
		if mods != 0 && (mods != ui.Alt || key != ui.KeyDown && key != ui.KeyUp) {
			return false
		}
		switch key {
		case ui.KeyDown, ui.KeyUp:
			delta := 1
			if key == ui.KeyUp {
				delta = -1
			}
			if mods == ui.Alt {
				model.moveGroup(delta)
			} else {
				model.move(delta, !model.noLoop)
			}
		case ui.KeyHome:
			model.edge(false)
		case ui.KeyEnd:
			model.edge(true)
		case ui.KeyPageUp, ui.KeyPageDown:
			if list != nil {
				model.height = list.LayoutBounds().H
			}
			delta := 1
			if key == ui.KeyPageUp {
				delta = -1
			}
			model.page(delta)
		case ui.KeyEnter:
			if model.hasActive {
				choose(model.position, false)
			}
			return true
		default:
			return false
		}
		publish()
		return true
	}
	root.Children(func() {
		inputLabel := p.InputLabel
		if inputLabel == "" {
			inputLabel = "Search commands"
		}
		placeholder := p.Placeholder
		if placeholder == "" {
			placeholder = "Type a command or search…"
		}
		search := ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.Dynamic(func() mygostyle.Attr {
			t, profile := tokens(), look()
			endMargin := profile.InputInset
			if inDialog && p.ShowClose {
				close := modalStyleOf(t).dialogClose
				endMargin = close.inset + close.size + 4
			}
			fill := profile.InputFill
			if t.Dark {
				fill = profile.DarkFill
			}
			border := mygostyle.Attr{}
			if profile.Underline {
				border = mygostyle.Of(mygostyle.BorderWidth(0, 0, 1, 0), mygostyle.BorderColor(t.Input))
			} else if !profile.InputDivider {
				border = mygostyle.Of(mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Input.Alpha(profile.InputBorderAlpha)))
			}
			attr := mygostyle.Of(mygostyle.Height(profile.InputHeightForFont(font())),
				mygostyle.Margin(profile.InputInset, profile.InputInset, profile.InputBottom, profile.InputInset),
				mygostyle.MarginEnd(endMargin), mygostyle.Padding(0, profile.SearchStart),
				mygostyle.Radius(t.Radius*profile.InputRadius), mygostyle.Background(t.Input.Alpha(fill)))
			if !profile.InputDivider || profile.Underline {
				return mygostyle.Of(attr, border)
			}
			return attr
		}))
		iconSize := func() float32 { return look().Icon }
		muted := func() mygostyle.Color { return tokens().MutedForeground }
		search.Children(func() {
			ui.Icon(commandSearchIcon).Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize),
				mygostyle.NoShrink(true), mygostyle.Opacity(.5), mygostyle.TextColor(muted)).AccessHidden(true)
			input = ui.TextInputBase(query)
			input.Placeholder(placeholder).AutoComplete(ui.AutoCompleteList).OnTextKey(key).
				OnChange(func() {
					if p.OnQueryChange != nil {
						p.OnQueryChange(query.Peek())
					}
				})
			input.Element.Label(inputLabel).Role(ui.RoleComboBox).HasPopup(ui.PopupListBox).Expanded(true).FocusRing(false).
				Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.FontSize(font),
					mygostyle.Height(func() float32 {
						profile := look()
						height := profile.InputHeightForFont(font())
						if profile.Underline {
							return height - 1
						}
						if !profile.InputDivider {
							return height - 2
						}
						return height
					}),
					mygostyle.LineHeight(func() float32 { return look().Line }),
					mygostyle.Background(mygostyle.Transparent), mygostyle.BorderWidth(0), mygostyle.Padding(0)).
				OnKeyUp(func(ev ui.KeyEvent) bool {
					delete(held, ev.Key)
					return false
				}).OnFocus(func(on bool) {
				if !on {
					clear(held)
				}
			}).OnKey(func(ev ui.KeyEvent) bool {
				if !model.enabled || input.Composing() {
					return false
				}
				if ev.Key == ui.KeyEnter && ev.Mods == 0 {
					if ev.Repeat || held[ev.Key] {
						return true
					}
					held[ev.Key] = true
				}
				if commandTypesText(ev) {
					return false
				}
				refresh()
				for i, entry := range model.items {
					b := entry.item.Binding
					if model.eligible(i) && commandBindingValid(b) && b.Key == ev.Key && b.Modifiers == ev.Mods {
						if !ev.Repeat && !held[ev.Key] {
							held[ev.Key] = true
							choose(i, false)
						}
						return true
					}
				}
				return false
			})
			if p.AutoFocus && !disabled() {
				input.AutoFocus()
			}
		})
		ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(1),
			mygostyle.Background(func() mygostyle.Color { return tokens().Border })).
			Hidden(func() bool { return !look().InputDivider }).AccessHidden(true)
		listLabel := p.ListLabel
		if listLabel == "" {
			listLabel = "Commands"
		}
		hasMatch := ui.NewMemo(func() bool {
			return slices.ContainsFunc(results.Get().items, func(entry commandEntry) bool { return !entry.forced })
		})
		statusHeight := func() float32 { return min(font()*look().Line+48, maxHeight()) }
		visibleHeight := func() float32 {
			r := results.Get()
			if len(r.items) == 0 && r.trailing == 0 {
				return 0
			}
			layout := layout.Get()
			height := 2*layout.scrollPad + float32(r.trailing)*layout.separator
			for _, entry := range r.items {
				height += layout.entryHeight(entry)
			}
			budget := maxHeight()
			if !hasMatch.Get() {
				budget -= min(statusHeight(), budget/3)
			}
			return min(height, budget)
		}
		list = ui.List(func() []commandEntry {
			r := results.Get()
			if r.trailing == 0 {
				return r.items
			}
			return append(slices.Clone(r.items), commandEntry{key: commandKey{ordinal: -1}, alwaysSeparators: r.trailing})
		}, func(e commandEntry) commandKey { return e.key }, func(entry commandEntry, row ui.ListRow) {
			row.Element().Role(ui.RoleNone).TabStop(false)
			ui.Column().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
				for range entry.separators() {
					ui.Box().Role(ui.RoleSeparator).Style(mygostyle.Height(1), mygostyle.Dynamic(func() mygostyle.Attr {
						profile := look()
						return mygostyle.Of(mygostyle.Margin(profile.SeparatorY, -profile.SeparatorX),
							mygostyle.Background(tokens().Border.Alpha(profile.SeparatorAlpha)))
					}))
				}
				if entry.key.ordinal == -1 {
					return
				}
				item := entry.item
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Dynamic(func() mygostyle.Attr {
					padding := layout.Get().groupPad
					top, bottom := float32(0), float32(0)
					if entry.groupStart {
						top = padding
					}
					if entry.groupEnd {
						bottom = padding
					}
					return mygostyle.Padding(top, padding, bottom, padding)
				})).Children(func() {
					if entry.heading != "" {
						ui.Text(func() string {
							if look().UppercaseHeading {
								return cases.Upper(language.Make(c.Locale())).String(entry.heading)
							}
							return entry.heading
						}).Role(ui.RoleHeading).Level(3).Label(entry.heading).Style(mygostyle.FontSize(smallFont),
							mygostyle.TextColor(muted), mygostyle.Dynamic(func() mygostyle.Attr {
								profile := look()
								return mygostyle.Of(mygostyle.Height(layout.Get().heading),
									mygostyle.Padding(profile.HeadingY, profile.HeadingX),
									mygostyle.FontWeight(mygostyle.Weight(profile.HeadingWeight)))
							}))
					}
					active := func() bool {
						return !disabled() && !inheritedDisabled.Get() && highlight.Get() == (commandHighlight{entry.key, true})
					}
					index := func() int { return row.Index() }
					option := ui.ButtonBase().Role(ui.RoleOption).KeepFocus().TabStop(false).Label(item.Label).Description(item.Description).
						Disabled(item.Disabled).DimDisabled(false).FocusRing(false).AccessSelected(active).
						Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontSize(font), mygostyle.Gap(8),
							mygostyle.Cursor(mygostyle.CursorDefault), mygostyle.Dynamic(func() mygostyle.Attr {
								t, profile := tokens(), look()
								radius := profile.RowRadius
								if inDialog {
									radius = profile.DialogRowRadius
								}
								bg, fg := mygostyle.Transparent, t.PopoverForeground
								if active() {
									bg, fg = t.Muted, t.Foreground
								}
								return mygostyle.Of(mygostyle.Height(layout.Get().optionHeight(item)),
									mygostyle.Radius(t.Radius*radius), mygostyle.LineHeight(profile.Line),
									mygostyle.FontWeight(mygostyle.Weight(profile.RowWeight)), mygostyle.Padding(profile.RowY, profile.RowX),
									mygostyle.Background(bg), mygostyle.TextColor(fg))
							})).
						OnClick(func() { refresh(); choose(index(), true) })
					if item.Disabled {
						option.Style(mygostyle.Opacity(.5))
					} else if !p.DisablePointerSelection || p.DisablePointerSelectionSource != nil {
						option.OnPointerMove(func(_, _ float32) {
							if p.DisablePointerSelection || p.DisablePointerSelectionSource != nil && p.DisablePointerSelectionSource() {
								return
							}
							if !ui.Untrack(active) && model.eligible(index()) {
								model.requestActive(index(), false)
								publish()
							}
						})
					}
					if commandBindingValid(item.Binding) {
						option.KeyShortcuts(item.Binding.Modifiers, item.Binding.Key)
					}
					ui.Watch(func() [2]int { return [2]int{row.Index() + 1, len(results.Get().items)} }, func(pos, _ [2]int) {
						option.PositionInSet(pos[0], pos[1])
					})
					options[entry.key] = option
					optionSizes[entry.key] = option.Size()
					ui.OnCleanup(func() {
						if options[entry.key] == option {
							delete(options, entry.key)
							delete(optionSizes, entry.key)
						}
					})
					option.Children(func() {
						ui.Row().Role(ui.RoleNone).IgnoreInput(true).
							Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).
							Children(func() {
								if p.ItemContent != nil {
									ui.DynamicOn(active, func(on bool) { p.ItemContent(item, on) })
									return
								}
								color := func() mygostyle.Color {
									if active() {
										return tokens().Foreground
									}
									return tokens().MutedForeground
								}
								if item.Icon != nil {
									ui.Icon(item.Icon).Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize),
										mygostyle.NoShrink(true), mygostyle.TextColor(color)).AccessHidden(true)
								}
								ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(2)).Children(func() {
									ui.Text(item.Label).Style(mygostyle.SingleLine(true))
									if item.Description != "" {
										ui.Text(item.Description).Style(mygostyle.FontSize(smallFont), mygostyle.FontWeight(400),
											mygostyle.LineHeight(4.0/3), mygostyle.TextColor(muted), mygostyle.SingleLine(true))
									}
								})
								if item.Shortcut != "" {
									shortcutFont := func() float32 { return look().Shortcut * fontScale }
									ui.Text(item.Shortcut).Style(mygostyle.FontSize(shortcutFont), mygostyle.FontWeight(400),
										mygostyle.LetterSpacing(func() float32 { return shortcutFont() * .1 }), mygostyle.TextColor(color))
								} else if item.Checked {
									indicator.Check().Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize), mygostyle.TextColor(color))
								}
							})
					})
				})
			})
		}).EstimatedRowHeight(layout.Peek().row).RowStyle(mygostyle.Of(mygostyle.Padding(0), mygostyle.Gap(0),
			mygostyle.Width(mygostyle.Fill), mygostyle.Direction(mygostyle.Vertical))).
			Role(ui.RoleListBox).Label(listLabel).Style(mygostyle.Height(visibleHeight), mygostyle.Width(mygostyle.Fill),
			mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Padding(layout.Get().scrollPad, 0) }), mygostyle.Gap(0))
		list.Element.TrackScroll(scroll).KeepFocus().TabStop(false).Scrollbars(p.ShowScrollbar).Hidden(func() bool {
			r := results.Get()
			return len(r.items) == 0 && r.trailing == 0
		})
		input.Element.Controls(list.Element)
		ui.WatchFunc(results.Get, func(_, _ commandResults) { refresh() }, nil)
		ui.Watch(func() bool { return disabled() || inheritedDisabled.Get() }, func(_, _ bool) { refresh() })
		if p.ActiveKey != nil {
			ui.Watch(p.ActiveKey.Get, func(_, _ string) { refresh() })
		}
		ui.Watch(layout.Get, func(current, prev commandListLayout) {
			model.layout = current
			if prev.row > 0 && prev.row != current.row {
				list.EstimatedRowHeight(current.row)
			}
			if prev.row > 0 && model.hasActive {
				model.reveal = true
				syncHighlight()
			}
		})
		listSize := list.Size()
		ui.Effect(func() {
			selected := highlight.Get()
			_ = scroll.Y()
			_ = listSize.Get()
			row := options[selected.key]
			if selected.valid && row.Valid() {
				_ = optionSizes[selected.key].Get()
				if box, window := row.LayoutBounds(), list.LayoutBounds(); box.H >= layout.Get().row && box.Y+box.H <= window.Y+window.H+.5 && box.Y >= window.Y-.5 {
					input.Element.ActiveDescendant(row)
					return
				}
			}
			input.Element.ActiveDescendant(ui.Element{})
		})
		ui.Show(loading, func() {
			commandLoading(p, func() float32 { return min(max(80, statusHeight()), maxHeight()) }, font)
		})
		ui.Show(func() bool { return !loading() && !hasMatch.Get() }, func() {
			ui.Column().Role(ui.RoleStatus).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center), mygostyle.Height(func() float32 {
					if len(results.Get().items) > 0 {
						return min(statusHeight(), maxHeight()/3)
					}
					return statusHeight()
				})).Children(func() {
				if p.EmptyContent != nil {
					p.EmptyContent()
					return
				}
				text := p.EmptyText
				if text == "" {
					text = "No results found."
				}
				ui.Text(text).Style(mygostyle.FontSize(font), mygostyle.TextColor(muted))
			})
		})
	})
	return root
}
func commandLoading(p CommandProps, height, font func() float32) {
	text := p.LoadingText
	if text == "" {
		text = "Loading commands…"
	}
	label := p.LoadingLabel
	if label == "" {
		label = text
	}
	value := func() float64 {
		progress := -1.0
		if p.ProgressSource != nil {
			progress = p.ProgressSource()
		} else if p.LoadingProgress != nil {
			progress = *p.LoadingProgress
		}
		if progress < 0 || math.IsNaN(progress) || math.IsInf(progress, 0) {
			return -1
		}
		return min(100, progress)
	}
	ui.Column().Style(mygostyle.Height(height), mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
		Role(ui.RoleProgress).Label(label).Range(0, 100, value).Busy(true).Children(func() {
		if p.LoadingContent != nil {
			ui.Column().Style(mygostyle.Align(mygostyle.Center)).AccessHidden(true).IgnoreInput(true).Children(func() { p.LoadingContent() })
			return
		}
		ui.Text(text).Style(mygostyle.FontSize(font), mygostyle.TextColor(theme.TokensOf().MutedForeground)).AccessHidden(true)
	})
}

var commandSearchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// CommandDialog opens the command palette in a modal layer.
func CommandDialog(open *ui.Signal[bool], query *ui.Signal[string], p CommandProps) {
	c := ui.Current()
	tokens := theme.TokensReader()
	t := ui.Untrack(tokens)
	look := func() commandstyle.Profile { return commandstyle.Of(tokens().Style) }
	modal := modalStyleOf(t)
	p.AutoFocus = true
	title, description := p.DialogTitle, p.DialogDescription
	if title == "" {
		title = "Command palette"
	}
	if description == "" {
		description = "Search for a command to run"
	}
	width := p.Width
	if width <= 0 {
		width = commandstyle.Of(t.Style).DialogWidth
	}
	fontScale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) })
	header := func() float32 {
		profile := look()
		height := profile.InputHeightForFont(profile.Font*fontScale) + profile.InputInset + profile.InputBottom
		if profile.InputDivider {
			height++
		}
		return height + 2*profile.RootPadding + 2
	}
	top := func() float32 {
		profile := look()
		standardRow := commandRowHeight(profile, p.RowHeight, profile.Font*fontScale)
		h := modalViewportSize(c).Height
		return min(h/3, max(0, h-16-max(86, header()+standardRow+8)))
	}
	panelLimit := func() float32 { return max(1, modalViewportSize(c).Height-top()-16) }
	zero := float32(0)
	choose := p.OnSelect
	p.OnSelect = func(item CommandItem) {
		if !open.Peek() {
			return
		}
		if choose != nil {
			choose(item)
		}
		if !p.KeepOpenOnSelect {
			open.Set(false)
		}
	}
	dialogWithStyle(open, DialogProps{Title: title, Description: description, Width: width, HideHeader: true, HideClose: !p.ShowClose,
		NoScroll: true, ContentPadding: &zero, ContentGap: &zero, ReturnFocus: p.ReturnFocus}, func() {
		command(query, p, func() float32 { return max(1, panelLimit()-header()) })
	}, t, modal, modal.dialog, func(panel ui.Element) {
		panel.Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(top), mygostyle.Left(mygostyle.Percent(50)),
			mygostyle.TranslatePercent(-50, 0), mygostyle.MaxWidth(func() float32 { return max(1, modalViewportSize(c).Width-32) }),
			mygostyle.MaxHeight(panelLimit), mygostyle.Radius(func() float32 { return tokens().Radius * look().Radius }),
			mygostyle.Background(func() mygostyle.Color { return tokens().Popover }), mygostyle.TextColor(func() mygostyle.Color { return tokens().PopoverForeground }))
		if p.Width <= 0 {
			panel.Style(mygostyle.Width(func() float32 { return look().DialogWidth }))
		}
	})
}
