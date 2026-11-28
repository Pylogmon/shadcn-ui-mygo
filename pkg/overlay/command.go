package overlay

import (
	"math"
	"sort"
	"strings"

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
	// Groups configures headings and retention by each item's group key.
	Groups                              map[string]CommandGroup
	Label, InputLabel, ListLabel        string
	Placeholder, EmptyText, LoadingText string
	Width, MaxHeight, RowHeight         float32
	AutoFocus, Disabled, Loading        bool
	NoLoop, NoFilter, ShowScrollbar     bool
	// OnQueryChange reports an accepted native edit to the bound search text
	// before filtering. Programmatic updates to the binding are silent.
	OnQueryChange func(string)
	// DefaultActiveKey highlights a matching enabled command on the first
	// nonempty result set. ActiveKey takes precedence when supplied.
	DefaultActiveKey string
	// ActiveKey makes the caller own the highlighted option. It uses an item's
	// Key or, if absent, its effective Value. OnActiveChange requests a new
	// key while ActiveKey is set. Choosing an option still calls OnSelect.
	ActiveKey      *string
	OnActiveChange func(string)
	// LoadingProgress is a percentage. Nil or an invalid value marks progress
	// indeterminate. LoadingLabel names the native progress indicator.
	LoadingProgress *float64
	LoadingLabel    string
	// DisablePointerSelection keeps the active row when the pointer moves
	// across options. Clicking an enabled option still chooses it.
	DisablePointerSelection bool
	// VimBindings uses Ctrl+N/J/P/K to navigate the list. Leave it off to
	// keep these keys with the platform editor.
	VimBindings bool
	// Filter returns a positive match score. Higher scores come first within a
	// group; groups stay together and are ordered by their best matching item.
	// The default uses cmdk's fuzzy score for Label, with a distinct Value and
	// Keywords as aliases. An empty query retains registration order.
	Filter func(CommandItem, string) float64
	// ItemContent builds non-interactive option content with the current row's context.
	ItemContent                  func(*ui.Context, CommandItem, bool)
	EmptyContent, LoadingContent func(*ui.Context)
	// OnSelect is an alternative to using Command's returned event-frame value.
	OnSelect                       func(CommandItem)
	DialogTitle, DialogDescription string
	ShowClose                      bool
	// KeepOpenOnSelect preserves the dialog and its focused search after a
	// choice. ReturnFocus identifies the opener when the dialog is dismissed.
	KeepOpenOnSelect bool
	ReturnFocus      *ui.Handle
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
	list                                            ui.ListState
	items                                           []commandEntry
	actions                                         []commandAction
	active, requested                               commandKey
	hasActive, hasRequested                         bool
	position                                        int
	query, initialActiveKey                         string
	initialized, enabled, noLoop, composing, reveal bool
	vimBindings, controlled, requestReveal, repeat  bool
	height                                          float32
	layout                                          commandListLayout
}

type commandAction struct {
	key          ui.Key
	group, fixed bool
	query        string
	target       commandKey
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

func drawCommandSeparators(c *ui.Context, count int, style commandstyle.Profile, border ui.Color) {
	for range count {
		ui.Box(c).Height(1).Margin(style.SeparatorY, -style.SeparatorX).Background(border.Alpha(style.SeparatorAlpha)).Role(ui.RoleSeparator)
	}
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

// Match explicit accelerators in native shortcut order. Their stable keys
// are checked again against the current results before an action is run.
func (s *commandState) bindingKey(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || !s.enabled || s.composing || commandTypesText(ev) {
		return false
	}
	for i := range s.items {
		binding := s.items[i].item.Binding
		if s.eligible(i) && binding != nil && binding.Key != ui.KeyUnknown && binding.Key == ev.Key && binding.Modifiers == ev.Mods {
			if !ev.Repeat {
				s.actions = append(s.actions, commandAction{target: s.items[i].key})
			}
			return true
		}
	}
	return false
}

func (s *commandState) textKey(input ui.TextKey) bool {
	if !s.enabled || s.composing {
		return false
	}
	key, mods := input.Key, input.Mods
	if s.vimBindings && mods&^ui.Alt == ui.Ctrl {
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
	case ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter:
		if key != ui.KeyEnter || !s.repeat {
			s.queueEditorAction(key, mods == ui.Alt, input.Text())
		}
		return true
	}
	return false
}

func (s *commandState) queueEditorAction(key ui.Key, group bool, query string) {
	action := commandAction{key: key, group: group, query: query}
	if key == ui.KeyEnter && query == s.query {
		// A standalone Enter targets the highlight the user saw. An earlier
		// navigation key in this batch can deliberately change that target.
		action.fixed = true
		if s.hasActive {
			action.target = s.active
		}
		for _, queued := range s.actions {
			if queued.query == query && queued.key != ui.KeyUnknown && queued.key != ui.KeyEnter {
				action.fixed = false
				break
			}
		}
	}
	s.actions = append(s.actions, action)
}

// applyAction uses the filtered results for the editor's accepted query.
// A later edit or an application change can supersede a queued navigation key.
func (s *commandState) applyAction(action commandAction, query string) int {
	if !s.enabled {
		return -1
	}
	if action.key != ui.KeyUnknown && (action.query != query || action.query != s.query) {
		return -1
	}
	if action.key == ui.KeyUnknown || action.fixed {
		for i, entry := range s.items {
			if entry.key == action.target && s.eligible(i) {
				return i
			}
		}
		return -1
	}
	switch action.key {
	case ui.KeyDown, ui.KeyUp:
		delta := 1
		if action.key == ui.KeyUp {
			delta = -1
		}
		if action.group {
			s.moveGroup(delta)
		} else {
			s.move(delta, !s.noLoop)
		}
	case ui.KeyHome:
		s.edge(false)
	case ui.KeyEnd:
		s.edge(true)
	case ui.KeyPageUp, ui.KeyPageDown:
		delta := 1
		if action.key == ui.KeyPageUp {
			delta = -1
		}
		s.page(delta)
	case ui.KeyEnter:
		if s.hasActive {
			return s.position
		}
		return -1
	}
	if s.hasActive && !s.controlled {
		s.reveal = true
	}
	return -1
}

func (s *commandState) takeSelection(query *string, publishActive func()) int {
	if len(s.actions) == 0 {
		return -1
	}
	defer func() {
		clear(s.actions)
		s.actions = s.actions[:0]
	}()
	publishActive()
	for _, action := range s.actions {
		if i := s.applyAction(action, *query); i >= 0 {
			return i
		}
		publishActive()
	}
	return -1
}

// Native TextInput handles text/composition through its platform text adapter,
// before HandleInput. Observe the edit stream so a candidate-choosing Enter or
// navigation key never becomes a command, even if native caret editing clears
// the marked text before the next frame.
func (s *commandState) observe(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputKeyDown:
		s.repeat = ev.Repeat
	case ui.InputCompose:
		s.composing = ev.Text != ""
	case ui.InputText:
		s.composing = false
	}
}

// Match MyGo's native text editor: Shift and Alt can produce characters, so
// they alone never turn a character key into a command accelerator.
func commandTypesText(ev ui.InputEvent) bool {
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
	return binding != nil && binding.Key != ui.KeyUnknown && !commandTypesText(ui.InputEvent{Key: binding.Key, Mods: binding.Modifiers})
}

// Command provides a native text input and virtual command list. The highlight
// follows stable keys, skips disabled items and scrolls with arrows, Home/End,
// Page Up/Down and Super+Up/Down. Enter and Binding choose once. Command returns
// the chosen Value in the event frame, or an empty string; OnSelect is an
// alternative notification.
func Command(c *ui.Context, query *string, p CommandProps) string {
	selected := command(c, query, p, false)
	if selected.Value != "" && p.OnSelect != nil {
		p.OnSelect(selected)
	}
	return selected.Value
}

func command(c *ui.Context, query *string, p CommandProps, inDialog bool) CommandItem {
	if query == nil {
		panic("overlay.Command: query must not be nil")
	}
	t := theme.TokensOf(c)
	style := commandstyle.Of(t.Style)
	font := theme.ControlFontSize(c, style.Font, 0)
	smallFont := theme.ControlFontSize(c, 12, 0)
	shortcutFont := theme.ControlFontSize(c, style.Shortcut, 0)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Padding(style.RootPadding).Radius(t.Radius * style.Radius).
		Clip().Background(t.Popover).TextColor(t.PopoverForeground).Role(ui.RoleGroup).Label(p.Label).Disabled(p.Disabled).Busy(p.Loading)
	if !inDialog && p.Width > 0 && !math.IsInf(float64(p.Width), 0) {
		root.Width(p.Width)
	}
	s := ui.Local(root, "shadcn.command", func() commandState {
		return commandState{position: -1, initialActiveKey: p.DefaultActiveKey}
	})
	s.enabled, s.noLoop, s.vimBindings = !p.Disabled && !root.IsDisabled() && !p.Loading, p.NoLoop, p.VimBindings
	s.controlled = p.ActiveKey != nil
	rowHeight := commandRowHeight(style, p.RowHeight, font)
	layout := commandListLayout{
		row: rowHeight, describedRow: max(48, rowHeight, font*style.Line+smallFont*(4.0/3)+2+2*style.RowY),
		heading: smallFont*(4.0/3) + 2*style.HeadingY, groupPad: style.GroupPadding,
		separator: 1 + 2*style.SeparatorY, scrollPad: style.ScrollPad,
	}
	if s.layout.row > 0 && s.layout != layout {
		// A ListState caches measurements for rows outside the viewport.
		// Clear those measurements without remounting the native editor.
		s.list = ui.ListState{}
		s.reveal = s.hasActive
	}
	s.layout = layout
	maxHeight := p.MaxHeight
	if maxHeight <= 0 || math.IsNaN(float64(maxHeight)) || math.IsInf(float64(maxHeight), 0) {
		maxHeight = 288
	}
	var selected CommandItem
	selectItem := func(i int) bool {
		if selected.Value != "" || !s.eligible(i) {
			return false
		}
		selected = s.items[i].item
		return true
	}
	publishActive := func() {
		if key, ok := s.takeActiveRequest(); ok && p.ActiveKey != nil && p.OnActiveChange != nil && key != *p.ActiveKey {
			previous := *p.ActiveKey
			p.OnActiveChange(key)
			if current := *p.ActiveKey; current != previous {
				s.applyActiveKey(current)
				if current == key && !s.requestReveal {
					s.reveal = false
				}
				c.Invalidate()
			}
		}
	}
	root.Children(func() {
		placeholder := p.Placeholder
		if placeholder == "" {
			placeholder = "Type a command or search…"
		}
		inputLabel := p.InputLabel
		if inputLabel == "" {
			inputLabel = "Search commands"
		}
		var input ui.Element
		endMargin := style.InputInset
		if inDialog && p.ShowClose {
			close := modalStyleOf(t).dialogClose
			endMargin = close.inset + close.size + 4
		}
		inputHeight := style.ResolvedInputHeight(c)
		innerHeight := inputHeight
		fill := style.InputFill
		if t.Dark {
			fill = style.DarkFill
		}
		search := ui.Row(c).Height(inputHeight).Margin(style.InputInset, style.InputInset, style.InputBottom, style.InputInset).
			MarginEnd(endMargin).Padding(0, style.SearchStart).Gap(8).AlignItems(ui.Center).Radius(t.Radius * style.InputRadius).Background(t.Input.Alpha(fill))
		if style.Underline {
			search.Border(1, t.Input).BorderWidth(0, 0, 1, 0)
			innerHeight--
		} else if !style.InputDivider {
			search.Border(1, t.Input.Alpha(style.InputBorderAlpha))
			innerHeight -= 2
		}
		search.Children(func() {
			ui.Icon(c, commandSearchIcon).Size(style.Icon, style.Icon).FontSize(style.Icon).Shrink(0).TextColor(t.MutedForeground).Opacity(.5).AccessHidden(true)
			input = ui.TextInputBase(c, query).Grow(1).MinWidth(0).Height(innerHeight).FontSize(font).LineHeight(style.Line).Label(inputLabel).Placeholder(placeholder).Background(ui.Transparent).Border(0, ui.Transparent).Padding(0).FocusRing(false).Role(ui.RoleComboBox).HasPopup(ui.PopupListBox).AutoComplete(ui.AutoCompleteList).Expanded(true).
				HandleInput(s.bindingKey).ObserveInput(s.observe).OnTextKey(s.textKey)
			if p.AutoFocus && !input.IsDisabled() {
				input.AutoFocus()
			}
			if !input.Focused() {
				s.composing = false
			}
			// Commit native text, including a same-batch paste or typing,
			// before filtering or acting on the user's key presses.
			if input.Changed() && p.OnQueryChange != nil {
				accepted := *query
				p.OnQueryChange(accepted)
				if *query != accepted {
					c.Invalidate()
				}
			}
		})
		if style.InputDivider {
			ui.Box(c).Height(1).FillWidth().Background(t.Border).AccessHidden(true)
		}
		var trailingSeparators int
		s.items, trailingSeparators = commandEntries(p, *query)
		if s.controlled {
			s.initialActiveKey = ""
			s.applyActiveKey(*p.ActiveKey)
			if s.enabled && (s.initialized || len(s.items) > 0 || *p.ActiveKey != "") {
				reset := s.initialized && s.query != *query || !s.initialized && *p.ActiveKey == ""
				s.query, s.initialized = *query, true
				if reset {
					s.requested, s.hasRequested, s.requestReveal = commandKey{}, true, true
					s.edge(false)
				}
			}
		} else {
			s.hasRequested = false
			s.ensureActive(*query)
		}
		selectItem(s.takeSelection(query, publishActive))
		// Prefix headings/separators keep native virtual row identities and AX set
		// positions counting commands rather than decorative section rows.
		height := 2*layout.scrollPad + float32(trailingSeparators)*layout.separator
		hasMatch := false
		for _, entry := range s.items {
			height += layout.entryHeight(entry)
			hasMatch = hasMatch || !entry.forced
		}
		count := len(s.items)
		if trailingSeparators > 0 {
			count++
		}
		if p.Loading {
			count = 0
		}
		statusHeight := min(font*style.Line+48, maxHeight)
		if p.Loading {
			statusHeight = min(max(80, statusHeight), maxHeight)
		}
		listBudget := maxHeight
		if count == 0 {
			listBudget = 0
		} else if !hasMatch {
			// Share the existing result viewport with the empty state while
			// keeping the retained actions usable in a short dialog.
			statusHeight = min(statusHeight, maxHeight/3)
			listBudget -= statusHeight
		}
		s.height = min(height, listBudget)
		listLabel := p.ListLabel
		if listLabel == "" {
			listLabel = "Commands"
		}
		list := ui.List(c, &s.list, count).Height(s.height).FillWidth().PaddingY(layout.scrollPad).Gap(0).Role(ui.RoleListBox).Label(listLabel).Busy(p.Loading).Scrollbars(p.ShowScrollbar)
		input.Controls(list)
		list.Draw(func(_ *ui.Painter, r ui.Rect) { s.height = r.H })
		s.list.Key = func(i int) any {
			if i >= len(s.items) {
				return "trailing-command-separators"
			}
			return s.items[i].key
		}
		if s.reveal && s.hasActive {
			s.list.ScrollIntoView(s.position)
			s.reveal = false
		}
		firstVisible, lastVisible := s.list.Visible()
		list.Rows(func(row ui.ListRow) {
			rc, i := row.Context, row.Index
			if i == len(s.items) {
				ui.Column(rc).FillWidth().Gap(0).Children(func() {
					drawCommandSeparators(rc, trailingSeparators, style, t.Border)
				})
				return
			}
			entry := s.items[i]
			item := entry.item
			rowContent := func() {
				if entry.heading != "" {
					heading := entry.heading
					if style.UppercaseHeading {
						heading = cases.Upper(language.Make(rc.Locale())).String(heading)
					}
					title := ui.Text(rc, heading).Label(entry.heading).Height(layout.heading).Padding(style.HeadingY, style.HeadingX).
						FontSize(smallFont).LineHeight(4.0 / 3).FontWeight(style.HeadingWeight).TextColor(t.MutedForeground).Role(ui.RoleHeading).Level(3)
					if style.UppercaseHeading {
						title.LetterSpacing(smallFont * .05)
					}
				}
				radius := t.Radius * style.RowRadius
				if inDialog {
					radius = t.Radius * style.DialogRowRadius
				}
				option := ui.ButtonBase(rc).Role(ui.RoleOption).KeepFocus().TabStop(false).Label(item.Label).Description(item.Description).
					Disabled(item.Disabled || p.Loading).DimDisabled(false).Padding(style.RowY, style.RowX).Gap(8).Height(layout.optionHeight(item)).
					FillWidth().Radius(radius).FontSize(font).LineHeight(style.Line).FontWeight(style.RowWeight).
					FocusRing(false).Cursor(ui.CursorDefault).PositionInSet(i+1, len(s.items))
				if !p.DisablePointerSelection && s.eligible(i) {
					option.HandleInput(func(ev ui.InputEvent) bool {
						if ev.Kind != ui.InputPointerMove || (s.hasActive && s.active == entry.key) {
							return false
						}
						s.requestActive(i, false)
						return true
					})
				}
				if option.Clicked() && selectItem(i) {
					s.requestActive(i, false)
					c.Invalidate()
				}
				active := s.hasActive && s.active == entry.key
				option.AccessSelected(active)
				if active {
					option.Background(t.Muted).TextColor(t.Foreground)
					// Native List exposes the last laid-out visible range and asks
					// for another build when it changes. Never point AX focus at
					// overscan, or at an option below its visible section heading.
					if i >= firstVisible && i <= lastVisible {
						box, viewport := option.Bounds(), list.Bounds()
						pad := layout.scrollPad
						if viewport.W > 8 && viewport.H > max(8, 2*pad) {
							if box.W == 0 && box.H == 0 {
								c.Invalidate() // one pass to lay out a newly keyed option
							} else if box.W > 0 && box.H > 0 && box.Y+box.H > viewport.Y+pad && box.Y < viewport.Y+viewport.H-pad {
								input.ActiveDescendant(option)
							}
						}
					}
				}
				if item.Disabled || p.Loading {
					option.Opacity(.5)
				}
				if commandBindingValid(item.Binding) {
					option.KeyShortcuts(item.Binding.Modifiers, item.Binding.Key)
				}
				option.Children(func() {
					if p.ItemContent != nil {
						p.ItemContent(rc, item, active)
						return
					}
					secondary := t.MutedForeground
					if active {
						secondary = t.Foreground
					}
					if item.Icon != nil {
						ui.Icon(rc, item.Icon).Size(style.Icon, style.Icon).FontSize(style.Icon).Shrink(0).TextColor(secondary).AccessHidden(true)
					}
					ui.Column(rc).Grow(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(rc, item.Label).SingleLine()
						if item.Description != "" {
							ui.Text(rc, item.Description).FontSize(smallFont).FontWeight(400).LineHeight(4.0 / 3).TextColor(t.MutedForeground).SingleLine()
						}
					})
					if item.Shortcut != "" {
						ui.Text(rc, item.Shortcut).FontSize(shortcutFont).LineHeight(4.0 / 3).FontWeight(400).LetterSpacing(shortcutFont * .1).TextColor(secondary)
					} else if item.Checked {
						indicator.Check(rc).Size(style.Icon, style.Icon).FontSize(style.Icon).TextColor(secondary)
					}
				})
			}
			ui.Column(rc).FillWidth().Gap(0).Children(func() {
				drawCommandSeparators(rc, entry.separators(), style, t.Border)
				if entry.group == "" {
					rowContent()
					return
				}
				top, bottom := float32(0), float32(0)
				if entry.groupStart {
					top = layout.groupPad
				}
				if entry.groupEnd {
					bottom = layout.groupPad
				}
				ui.Column(rc).FillWidth().Padding(top, layout.groupPad, bottom, layout.groupPad).Children(rowContent)
			})
		})
		if p.Loading {
			commandLoading(c, p, statusHeight, font)
		} else if !hasMatch {
			// A status outside the list is never a selectable synthetic command.
			ui.Column(c).Height(statusHeight).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleStatus).Children(func() {
				if p.EmptyContent != nil {
					p.EmptyContent(c)
				} else {
					text := p.EmptyText
					if text == "" {
						text = "No results found."
					}
					ui.Text(c, text).FontSize(font).LineHeight(style.Line).TextColor(t.MutedForeground).Role(ui.RoleStatus)
				}
			})
		}
	})
	publishActive()
	return selected
}

func commandLoading(c *ui.Context, p CommandProps, height, font float32) {
	text := p.LoadingText
	if text == "" {
		text = "Loading commands…"
	}
	label := p.LoadingLabel
	if label == "" {
		label = text
	}
	value := -1.0
	if progress := p.LoadingProgress; progress != nil && *progress >= 0 && !math.IsInf(*progress, 0) {
		value = min(100, *progress)
	}
	ui.Column(c).Height(height).FillWidth().AlignItems(ui.Center).Justify(ui.Center).
		Role(ui.RoleProgress).Label(label).Range(0, 100, value).Busy(true).Children(func() {
		if p.LoadingContent != nil {
			ui.Column(c).AlignItems(ui.Center).AccessHidden(true).IgnoreInput(true).Children(func() { p.LoadingContent(c) })
			return
		}
		ui.Text(c, text).FontSize(font).TextColor(theme.TokensOf(c).MutedForeground).AccessHidden(true)
	})
}

var commandSearchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// CommandDialog combines Command with a focus-trapping dialog. Choosing closes
// the dialog by default; keep query in caller state to preserve the search.
func CommandDialog(c *ui.Context, open *bool, query *string, p CommandProps) string {
	var selected CommandItem
	t := theme.TokensOf(c)
	style := commandstyle.Of(t.Style)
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
		width = style.DialogWidth
	}
	windowWidth, windowHeight := c.Size()
	// The palette starts one third down the window. Bound its own virtual
	// viewport to the remaining space instead of nesting another Scroll.
	// Normally top is one third down. On a short window move upwards to leave
	// room for the input, optional close button and at least one standard row.
	header := style.InputBlockHeight(c) + 2*style.RootPadding + 2
	standardRow := commandRowHeight(style, p.RowHeight, theme.ControlFontSize(c, style.Font, 0))
	top := min(windowHeight/3, max(float32(0), windowHeight-16-max(86, header+standardRow+8)))
	panelLimit := max(float32(1), windowHeight-top-16)
	listLimit := max(float32(1), panelLimit-header)
	if p.MaxHeight <= 0 || math.IsNaN(float64(p.MaxHeight)) || math.IsInf(float64(p.MaxHeight), 0) {
		p.MaxHeight = min(288, listLimit)
	} else {
		p.MaxHeight = min(p.MaxHeight, listLimit)
	}
	zero := float32(0)
	panel := Dialog(c, open, DialogProps{Title: title, Description: description, Width: width, MaxHeight: panelLimit, HideHeader: true, HideClose: !p.ShowClose, NoScroll: true, ContentPadding: &zero, ContentGap: &zero, ReturnFocus: p.ReturnFocus}, func() {
		selected = command(c, query, p, true)
	})
	panel.Absolute().Top(top).LeftPercent(50).TranslatePercent(-50, 0).MaxWidth(max(float32(1), windowWidth-32)).MaxHeight(panelLimit).Radius(t.Radius * style.Radius).Clip()
	// Native dismissal settles as Dialog returns. A selection queued in the
	// same batch cannot run a command from a palette the user dismissed.
	if selected.Value == "" || !*open {
		return ""
	}
	if p.OnSelect != nil {
		p.OnSelect(selected)
	}
	if !p.KeepOpenOnSelect {
		*open = false
		c.Invalidate()
	}
	return selected.Value
}
