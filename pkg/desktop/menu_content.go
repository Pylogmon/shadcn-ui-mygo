package desktop

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/internal/typeahead"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// MenuState belongs to the application. Path identifies open submenu parents;
// Highlighted holds one item key per panel. Keys need be unique only among
// siblings, so duplicate leaf keys in different submenus remain independent.
// Empty MenuItem keys get a positional identity for navigation only.
type MenuState struct {
	Path, Highlighted []string
	ActiveDepth       int
	Chosen            string
	ChosenPath        []string
	search            menuTypeahead
	focus, reveal     bool
	revision          *ui.Signal[uint64]
	contextAnchor     ui.Rect
	contextKeyboard   bool
	contextFocus      ui.Element
}

func menuPathKey(path []string) string { return fmt.Sprintf("%q", path) }

func (s *MenuState) signal() *ui.Signal[uint64] {
	if s.revision == nil {
		s.revision = ui.NewSignal(uint64(0))
	}
	return s.revision
}

func (s *MenuState) Reset() {
	revision := s.signal()
	*s = MenuState{focus: true, revision: revision}
	revision.Update(func(n uint64) uint64 { return n + 1 })
}

type menuTypeahead struct {
	prefix, panel, start string
	at                   time.Time
	ignoreSpaceText      bool
}

type MenuContentProps struct {
	selectList      bool
	kind            menuKind
	layout          menuLayout
	layoutSource    func() menuLayout
	submenuMinWidth float32
	inputItems      func() ([]overlay.MenuItem, bool)
	widthSource     func() float32
	// ItemsSource supplies retained menu data, including disabled items and submenus.
	ItemsSource      func() []overlay.MenuItem
	onClose          func(selected bool)
	Label            string
	Width, MaxHeight float32
	// ItemHeight is the full row height in DIPs, including custom ItemContent.
	// Positive finite values override the style's font-aware default. Group labels and
	// separators keep their own metrics. Match custom row heights to their content.
	ItemHeight float32
	// ItemHeightSource follows a caller-controlled row height.
	ItemHeightSource func() float32
	FontSize         float32
	NoAutoFocus      bool
	// KeepOpenOnSelect prevents closing for every row. By default actions close
	// and checkbox/radio rows stay open; MenuItem.CloseOnSelect overrides a row.
	KeepOpenOnSelect       bool
	KeepOpenOnSelectSource func() bool
	OnChoose               func(string)
	OnClose                func()
	// OnSwitch receives -1/1 for a logical previous/next top-level menu when
	// a horizontal key has no submenu action. Menubars use it across windows.
	OnSwitch func(delta int)
	// OnTab replaces the default Tab close path, allowing a compound menubar
	// to restore its parent focus and then select an explicit adjacent target.
	OnTab       func(backward bool)
	ItemContent func(overlay.MenuItem)
}

func (p MenuContentProps) close(selected bool) {
	if p.onClose != nil {
		p.onClose(selected)
	} else if p.OnClose != nil {
		p.OnClose()
	}
}

// panelIntrinsicWidth uses the same text, padding and adornments as the
// standard MenuContent rows. The caller supplies the source panel's minimum.
func (m menuLayout) panelIntrinsicWidth(items []overlay.MenuItem, minimum float32) float32 {
	width := minimum
	measure := func(label string, size float32, weight int, spacing float32) float32 {
		return ui.ShapeText(label, style.Of(style.Font(m.fontFamily), style.FontSize(size), style.FontWeight(style.Weight(weight)), style.LetterSpacing(spacing)), 0).Width
	}
	group := ""
	for _, item := range items {
		if item.Separator {
			continue
		}
		if item.Group != "" && item.Group != group {
			group = item.Group
			size := m.CaptionSize(m.font)
			label := popupstyle.MenuText(group, m.UppercaseCaption, m.locale)
			spacing := popupstyle.MenuLetterSpacing(size, m.UppercaseCaption)
			caption := measure(label, size, m.CaptionWeight, spacing) + 2*m.PanelPadding + 2*m.CaptionX
			if item.GroupInset {
				caption += m.Inset - m.CaptionX
			}
			width = max(width, caption)
		}
		label := popupstyle.MenuText(item.Label, m.UppercaseRow, m.locale)
		spacing := popupstyle.MenuLetterSpacing(m.font, m.UppercaseRow)
		row := measure(label, m.font, m.RowWeight, spacing) + 2*m.PanelPadding + 2*m.RowX
		if item.Inset {
			row += m.Inset - m.RowX
		}
		if item.Checked != nil || item.Radio {
			row += m.Inset - m.RowX
		}
		if item.Icon != nil {
			row += popupstyle.MenuIconSize + m.RowGap
		}
		if item.Shortcut != "" {
			size := m.font * 12 / m.RowFont
			row += measure(item.Shortcut, size, m.RowWeight, size*.1) + m.RowGap
		}
		if len(item.Children) > 0 {
			row += popupstyle.MenuIconSize + m.RowGap
		}
		width = max(width, row)
	}
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return minimum
	}
	return float32(math.Ceil(float64(width)))
}

func menuItemKey(item overlay.MenuItem, index int) string {
	if item.Key != "" {
		return item.Key
	}
	return fmt.Sprintf("@%d", index)
}
func menuItemIndex(items []overlay.MenuItem, key string) int {
	for i, item := range items {
		if menuItemKey(item, i) == key {
			return i
		}
	}
	return -1
}
func menuEnabled(item overlay.MenuItem) bool { return !item.Disabled && !item.Separator }
func firstMenuItem(items []overlay.MenuItem) string {
	for i, item := range items {
		if menuEnabled(item) {
			return menuItemKey(item, i)
		}
	}
	return ""
}
func menuLevels(state *MenuState, items []overlay.MenuItem) [][]overlay.MenuItem {
	levels := [][]overlay.MenuItem{items}
	for depth, key := range state.Path {
		index := menuItemIndex(levels[depth], key)
		if index < 0 || !menuEnabled(levels[depth][index]) || len(levels[depth][index].Children) == 0 {
			state.Path = state.Path[:depth]
			break
		}
		levels = append(levels, levels[depth][index].Children)
	}
	if len(state.Highlighted) > len(levels) {
		state.Highlighted = state.Highlighted[:len(levels)]
	}
	for len(state.Highlighted) < len(levels) {
		state.Highlighted = append(state.Highlighted, "")
	}
	for depth, list := range levels {
		if depth < len(state.Path) {
			state.Highlighted[depth] = state.Path[depth]
		} else {
			index := menuItemIndex(list, state.Highlighted[depth])
			if index < 0 || !menuEnabled(list[index]) {
				state.Highlighted[depth] = firstMenuItem(list)
			}
		}
	}
	state.ActiveDepth = max(0, min(state.ActiveDepth, len(levels)-1))
	return levels
}
func menuAtPath(items []overlay.MenuItem, path []string, depth int) []overlay.MenuItem {
	for i := 0; i < depth && i < len(path); i++ {
		index := menuItemIndex(items, path[i])
		if index < 0 {
			return nil
		}
		items = items[index].Children
	}
	return items
}
func menuHighlight(state *MenuState, depth int, key string, reveal bool) {
	for len(state.Highlighted) <= depth {
		state.Highlighted = append(state.Highlighted, "")
	}
	state.Highlighted[depth] = key
	if !reveal && state.ActiveDepth != depth {
		state.search.prefix = ""
	}
	state.ActiveDepth = depth
	if len(state.Path) > depth && state.Path[depth] != key {
		state.Path = state.Path[:depth]
		state.Highlighted = state.Highlighted[:depth+1]
	}
	// Pointer targets are already under the pointer. Only keyboard navigation
	// should scroll: a hover can precede the old highlighted row in this build,
	// which would otherwise reveal that stale row and undo the user's scroll.
	state.focus, state.reveal = true, reveal
}
func menuOpenChild(state *MenuState, items []overlay.MenuItem, depth int, focus bool) {
	list := menuAtPath(items, state.Path, depth)
	if depth >= len(state.Highlighted) {
		return
	}
	index := menuItemIndex(list, state.Highlighted[depth])
	if index < 0 || !menuEnabled(list[index]) || len(list[index].Children) == 0 {
		return
	}
	state.Path = append(slices.Clone(state.Path[:min(depth, len(state.Path))]), menuItemKey(list[index], index))
	if len(state.Highlighted) > depth+1 {
		state.Highlighted = state.Highlighted[:depth+1]
	}
	state.Highlighted = append(state.Highlighted, firstMenuItem(list[index].Children))
	if focus {
		state.ActiveDepth = depth + 1
		state.focus, state.reveal = true, true
		state.search.prefix = ""
	}
}
func menuCloseChild(state *MenuState) {
	if state.ActiveDepth <= 0 {
		return
	}
	state.Path = state.Path[:state.ActiveDepth-1]
	state.ActiveDepth--
	state.Highlighted = state.Highlighted[:state.ActiveDepth+1]
	state.focus, state.reveal = true, true
	state.search.prefix = ""
}
func menuActivate(state *MenuState, items []overlay.MenuItem, depth int, p MenuContentProps) {
	list := menuAtPath(items, state.Path, depth)
	if depth >= len(state.Highlighted) {
		return
	}
	index := menuItemIndex(list, state.Highlighted[depth])
	if index < 0 || !menuEnabled(list[index]) {
		return
	}
	item := &list[index]
	if len(item.Children) > 0 {
		menuOpenChild(state, items, depth, true)
		return
	}
	if item.Checked != nil {
		item.Checked.Set(!item.Checked.Peek())
	} else if item.Radio {
		for i := range list {
			if list[i].Radio && list[i].Group == item.Group {
				list[i].Selected = i == index
			}
		}
	}
	state.Chosen = item.Key
	state.ChosenPath = append(slices.Clone(state.Path[:min(depth, len(state.Path))]), menuItemKey(*item, index))
	if p.OnChoose != nil {
		p.OnChoose(item.Key)
	}
	closeOnSelect := item.Checked == nil && !item.Radio
	if item.CloseOnSelect != nil {
		closeOnSelect = *item.CloseOnSelect
	}
	keepOpen := p.KeepOpenOnSelect
	if p.KeepOpenOnSelectSource != nil {
		keepOpen = p.KeepOpenOnSelectSource()
	}
	if closeOnSelect && !keepOpen {
		p.close(true)
	}
}

func (s *MenuState) matchTypeahead(list []overlay.MenuItem, depth int, panel, text string, now time.Time) {
	search := &s.search
	// A double-letter label has to remain spellable. Disabled items and
	// separators are already excluded from navigation and matching.
	cycle := search.prefix == text && utf8.RuneCountInString(text) == 1 && !slices.ContainsFunc(list, menuDoubleInitial)
	if search.prefix == "" || cycle {
		search.prefix = ""
		search.start = s.Highlighted[depth]
		search.panel = panel
	}
	search.prefix += text
	search.at = now
	lower := cases.Lower(language.Und)
	prefix := lower.String(search.prefix)
	start := menuItemIndex(list, search.start) + 1
	for offset := range len(list) {
		index := (start + offset) % len(list)
		if menuEnabled(list[index]) && strings.HasPrefix(lower.String(list[index].Label), prefix) {
			menuHighlight(s, depth, menuItemKey(list[index], index), true)
			return
		}
	}
	if text != " " {
		search.prefix = ""
	}
}

func menuDoubleInitial(item overlay.MenuItem) bool {
	if !menuEnabled(item) {
		return false
	}
	first, width := utf8.DecodeRuneInString(item.Label)
	second, _ := utf8.DecodeRuneInString(item.Label[width:])
	return width < len(item.Label) && unicode.ToLower(first) == unicode.ToLower(second)
}

func menuSearch(state *MenuState, items []overlay.MenuItem, depth int, p MenuContentProps, now time.Time) ([]overlay.MenuItem, int, string) {
	levels := menuLevels(state, items)
	depth = max(0, min(depth, len(levels)-1))
	timeout := 500 * time.Millisecond
	if p.selectList {
		timeout = 750 * time.Millisecond
	}
	path := ""
	if depth > 0 {
		path = menuPathKey(state.Path[:depth])
	}
	if elapsed := now.Sub(state.search.at); elapsed < 0 || elapsed >= timeout || path != state.search.panel {
		state.search.prefix = ""
	}
	return levels[depth], depth, path
}

func menuText(state *MenuState, items []overlay.MenuItem, depth int, p MenuContentProps, text string, now time.Time) bool {
	if p.inputItems != nil {
		var open bool
		items, open = p.inputItems()
		if !open {
			return true
		}
	}
	if state.focus {
		depth = state.ActiveDepth
	}
	list, depth, path := menuSearch(state, items, depth, p, now)
	if state.search.ignoreSpaceText && text == " " {
		state.search.ignoreSpaceText = false
		return true
	}
	state.search.ignoreSpaceText = false
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	if text == "" || state.search.prefix == "" && strings.TrimSpace(text) == "" {
		return false
	}
	state.matchTypeahead(list, depth, path, text, now)
	return true
}

func menuInput(state *MenuState, items []overlay.MenuItem, depth int, p MenuContentProps, rtl bool, ev ui.KeyEvent, now time.Time) bool {
	if p.inputItems != nil {
		var open bool
		items, open = p.inputItems()
		if !open {
			return true
		}
	}
	if state.focus {
		depth = state.ActiveDepth
	}
	list, depth, panel := menuSearch(state, items, depth, p, now)
	search := &state.search
	search.ignoreSpaceText = false
	if ev.Mods != 0 && !(ev.Key == ui.KeyTab && ev.Mods == ui.Shift) {
		return false
	}
	current := menuItemIndex(list, state.Highlighted[depth])
	openKey, closeKey := ui.KeyRight, ui.KeyLeft
	if rtl {
		openKey, closeKey = closeKey, openKey
	}
	switch ev.Key {
	case ui.KeyUp, ui.KeyDown:
		delta := 1
		if ev.Key == ui.KeyUp {
			delta = -1
		}
		index := current
		if index < 0 {
			if delta > 0 {
				index = -1
			} else {
				index = 0
			}
		}
		for range len(list) {
			index = (index + delta + len(list)) % len(list)
			if menuEnabled(list[index]) {
				menuHighlight(state, depth, menuItemKey(list[index], index), true)
				break
			}
		}
		search.prefix = ""
		return true
	case ui.KeyHome, ui.KeyEnd:
		index, delta := 0, 1
		if ev.Key == ui.KeyEnd {
			index, delta = len(list)-1, -1
		}
		for index >= 0 && index < len(list) {
			if menuEnabled(list[index]) {
				menuHighlight(state, depth, menuItemKey(list[index], index), true)
				break
			}
			index += delta
		}
		search.prefix = ""
		return true
	case openKey:
		if current >= 0 && menuEnabled(list[current]) && len(list[current].Children) > 0 {
			menuOpenChild(state, items, depth, true)
		} else if p.OnSwitch != nil {
			p.OnSwitch(1)
		}
		return true
	case closeKey:
		if depth > 0 {
			state.ActiveDepth = depth
			menuCloseChild(state)
			return true
		}
		if p.OnSwitch != nil {
			p.OnSwitch(-1)
			return true
		}
	case ui.KeySpace:
		if search.prefix != "" {
			// Consume the key before activation and ignore its paired text event.
			state.matchTypeahead(list, depth, panel, " ", now)
			search.ignoreSpaceText = true
			return true
		}
		fallthrough
	case ui.KeyEnter:
		menuActivate(state, items, depth, p)
		return true
	case ui.KeyEscape:
		if depth > 0 {
			state.ActiveDepth = depth
			menuCloseChild(state)
		} else {
			p.close(false)
		}
		return true
	case ui.KeyTab:
		if p.OnTab != nil {
			p.OnTab(ev.Mods&ui.Shift != 0)
		} else {
			p.close(false)
		}
		return true
	}
	return false
}

type menuPanelView struct {
	path          []string
	child         *menuPanelView // live submenu, excluding panels animating out
	list          *ui.Signal[[]overlay.MenuItem]
	live          *ui.Signal[bool]
	width, offset *ui.Signal[float32]
	label         *ui.Signal[string]
	element       ui.Element
	rows          map[string]ui.Element
}

type menuRowView struct {
	key, group string
	item       overlay.MenuItem
}

func menuRows(list []overlay.MenuItem) []menuRowView {
	rows := make([]menuRowView, 0, len(list))
	group := ""
	for i, item := range list {
		row := menuRowView{key: menuItemKey(item, i), item: item}
		if !item.Separator && item.Group != "" && item.Group != group {
			group, row.group = item.Group, item.Group
		}
		rows = append(rows, row)
	}
	return rows
}

// MenuContent mounts a retained panel for each open submenu path.
// Moving toward an open submenu keeps it open across other rows until
// the pointer rests on one for 300 ms. Clicks and keys take priority.
// Retiring panels keep their geometry and custom controls until exit completes.
func MenuContent(state *MenuState, items []overlay.MenuItem, p MenuContentProps) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("desktop: MenuContent requires a MenuState")
	}
	if p.ItemsSource != nil {
		items = ui.Untrack(p.ItemsSource)
	}
	if !menuDimensionsFinite(p.Width, p.MaxHeight, items) {
		panic("desktop: menu dimensions must be finite")
	}
	revision := state.signal()
	state.focus = state.focus || state.ActiveDepth > 0
	readMenu := theme.MenuReader()
	menu := ui.Untrack(readMenu)
	t := &menu.Tokens
	selectProfile := selectstyle.Of(t.Style)
	width, maxHeight := p.Width, p.MaxHeight
	if width <= 0 {
		width = 192
	}
	if maxHeight <= 0 {
		maxHeight = 480
	}
	rootWidth := p.widthSource
	if rootWidth == nil {
		rootWidth = func() float32 { return width }
	}
	frame := menuFrameOf()
	layout := p.layout
	if layout.font <= 0 {
		layout = resolveMenuLayout(p)
	}
	readLayout := p.layoutSource
	if readLayout == nil {
		readLayout = menuLayoutSource(p)
	}
	rowHeight := func() float32 { return readLayout().itemHeight }
	viewportHeight := func() float32 { return readLayout().ViewportHeight(maxHeight) }
	label := p.Label
	if label == "" {
		label = "Menu"
	}
	var aim menuAim
	ui.OnCleanup(aim.reset)
	direction := ui.NewSignal(ui.Untrack(c.Direction))
	directionFrom := c.Direction
	if frame.direction != nil {
		directionFrom = frame.direction
	}
	ui.Watch(directionFrom, func(value, _ ui.Direction) {
		aim.reset()
		direction.Set(value)
	})
	heightOf := func(panel *menuPanelView) float32 {
		return readLayout().contentHeight(panel.list.Get())
	}
	inventory := ui.NewSignalFunc([]*menuPanelView(nil), nil)
	panels := make(map[string]*menuPanelView)
	envelopeWidth := func() float32 {
		byDepth := make([]float32, 0, len(inventory.Get()))
		for _, panel := range inventory.Get() {
			depth := len(panel.path)
			for len(byDepth) <= depth {
				byDepth = append(byDepth, 0)
			}
			width := panel.width.Get()
			if depth == 0 {
				width = rootWidth()
			}
			byDepth[depth] = max(byDepth[depth], width)
		}
		sum := float32(0)
		for _, width := range byDepth {
			sum += width
		}
		return sum + 4*float32(max(0, len(byDepth)-1))
	}
	envelopeHeight := func() float32 {
		height := float32(0)
		for _, panel := range inventory.Get() {
			padding := readLayout().PanelPadding + 1
			height = max(height, min(heightOf(panel), viewportHeight())+2*padding)
		}
		return height
	}
	root := ui.Themed(func() *ui.Theme { return popupstyle.MenuTheme(readMenu) }).Style(style.Background(style.Transparent), style.Width(envelopeWidth), style.Height(envelopeHeight)).
		Role(ui.RoleGroup).Label(label)
	root.OnHover(func(inside bool) {
		if !inside {
			aim.reset()
		}
	}).ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputPointerDown:
			aim.stop()
		case ui.InputKeyDown, ui.InputText:
			aim.reset()
		}
	})
	active := func() bool {
		if p.inputItems == nil {
			return true
		}
		_, open := p.inputItems()
		return open
	}
	notify := func() {
		revision.Update(func(n uint64) uint64 { return n + 1 })
	}
	removePanel := func(panel *menuPanelView) {
		if panels[menuPathKey(panel.path)] != panel {
			return
		}
		delete(panels, menuPathKey(panel.path))
		inventory.Set(slices.DeleteFunc(slices.Clone(inventory.Peek()), func(item *menuPanelView) bool { return item == panel }))
	}
	isPathAvailable := func(items []overlay.MenuItem, path []string) bool {
		for _, key := range path {
			index := menuItemIndex(items, key)
			if index < 0 || !menuEnabled(items[index]) || len(items[index].Children) == 0 {
				return false
			}
			items = items[index].Children
		}
		return true
	}
	focusPanel := func() {
		depth := min(max(0, state.ActiveDepth), len(state.Path))
		panel := panels[menuPathKey(state.Path[:depth])]
		if panel == nil || !panel.element.Valid() || !panel.live.Peek() {
			return
		}
		if state.focus {
			panel.element.Focus()
			state.focus = !panel.element.Focused()
		}
		if depth < len(state.Highlighted) {
			row := panel.rows[state.Highlighted[depth]]
			panel.element.ActiveDescendant(row)
			if state.reveal && row.Valid() {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		}
		state.reveal = false
	}
	type itemSnapshot struct{ items []overlay.MenuItem }
	readItems := ui.NewMemo(func() *itemSnapshot {
		if p.ItemsSource != nil {
			return &itemSnapshot{p.ItemsSource()}
		}
		return &itemSnapshot{items}
	})
	type menuInputSnapshot struct {
		items    *itemSnapshot
		width    float32
		revision uint64
		metrics  menuLayout
	}
	var previousPath []string
	ui.Watch(func() menuInputSnapshot {
		return menuInputSnapshot{items: readItems.Get(), width: rootWidth(), revision: revision.Get(), metrics: readLayout()}
	}, func(snapshot, previous menuInputSnapshot) {
		dataChanged := snapshot.items != previous.items
		if dataChanged || snapshot.width != previous.width || snapshot.metrics != previous.metrics {
			aim.reset()
		} else if slices.Equal(previousPath, state.Path) {
			focusPanel()
			return
		} else {
			aim.stop()
		}
		if !menuDimensionsFinite(snapshot.width, maxHeight, snapshot.items.items) {
			return
		}
		items = snapshot.items.items
		path := slices.Clone(state.Path)
		highlight := slices.Clone(state.Highlighted)
		levels := menuLevels(state, items)
		if !slices.Equal(path, state.Path) || !slices.Equal(highlight, state.Highlighted) {
			notify()
		}
		if previous.items != nil && len(levels)-1 < len(previousPath) {
			state.focus = true
		}
		current := make([]*menuPanelView, 0, len(levels))
		offset := float32(0)
		for depth, level := range levels {
			path := slices.Clone(state.Path[:depth])
			pathKey := menuPathKey(path)
			panel := panels[pathKey]
			panelWidth := snapshot.width
			panelLabel := label
			if depth > 0 {
				minimum := p.submenuMinWidth
				if minimum > 0 {
					minimum = snapshot.metrics.submenuMin
				}
				panelWidth = snapshot.metrics.pathWidth(items, path, snapshot.width, minimum)
				panelLabel = listLabel(items, path, depth)
			}
			if panel == nil {
				panel = &menuPanelView{path: path, list: ui.NewSignalFunc(level, nil), live: ui.NewSignal(true),
					width: ui.NewSignal(panelWidth), offset: ui.NewSignal(offset), label: ui.NewSignal(panelLabel), rows: make(map[string]ui.Element)}
				panels[pathKey] = panel
			} else {
				if dataChanged {
					panel.list.Set(level)
				}
				panel.width.Set(panelWidth)
				panel.offset.Set(offset)
				panel.label.Set(panelLabel)
				panel.live.Set(true)
			}
			panel.child = nil
			if depth > 0 {
				current[depth-1].child = panel
			}
			current = append(current, panel)
			offset += panelWidth + 4
		}
		for _, panel := range inventory.Peek() {
			if !slices.Contains(current, panel) {
				if !isPathAvailable(items, panel.path) || !menu.Animated() || motion.Reduced() {
					delete(panels, menuPathKey(panel.path))
					continue
				}
				panel.live.Set(false)
				current = append(current, panel)
			}
		}
		inventory.Set(current)
		previousPath = slices.Clone(state.Path)
		focusPanel()
	})
	rowRole := func(item overlay.MenuItem) ui.AccessRole {
		switch {
		case p.selectList:
			return ui.RoleOption
		case item.Checked != nil:
			return ui.RoleMenuItemCheckBox
		case item.Radio:
			return ui.RoleMenuItemRadio
		default:
			return ui.RoleMenuItem
		}
	}
	render := func(view *menuPanelView) {
		path, depth := view.path, len(view.path)
		role := ui.RoleMenu
		if p.selectList {
			role = ui.RoleListBox
		}
		inert := func() bool { return !view.live.Get() }
		panelPadding := func() float32 { return readLayout().PanelPadding }
		if depth > 0 {
			ui.Show(inert, func() {
				// A press over the departing panel should leave focus on the
				// active submenu or parent while the old pixels fade.
				ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.InsetStart(view.offset),
					style.Width(view.width), style.Height(func() float32 { return min(heightOf(view), viewportHeight()) + 2*(panelPadding()+1) })).
					KeepFocus().AccessHidden(true).OnClick(func() {})
			})
		}
		width := view.width.Get
		if depth == 0 {
			width = rootWidth
		}
		panel := ui.Column().Key(menuPanelKey(menuPathKey(path))).Style(style.Position(style.Absolute), style.Top(0), style.InsetStart(view.offset),
			style.Width(width), style.Padding(panelPadding), style.MinHeight(func() float32 { return 2*panelPadding() + 2 }), style.When(view.live, style.ZIndex(1))).
			Role(role).Label(view.label).Focusable().TabStop(depth == state.ActiveDepth).IgnoreInput(inert).AccessHidden(inert).Disabled(inert).DimDisabled(false)
		view.element = panel
		windowsShadow := runtime.GOOS == "windows" && frame.active
		if p.selectList {
			selectProfile.Panel(panel, menu, windowsShadow && menu.Backdrop() == theme.MenuOpaque)
		} else {
			popupstyle.MenuSurface(panel, readMenu, windowsShadow)
			if depth > 0 && p.kind == contextMenu {
				panel.Style(style.Dynamic(func() style.Attr {
					if readLayout().contextSubBorder {
						return style.BorderColor(readMenu().Tokens.Border)
					}
					return style.Attr{}
				}))
			}
		}
		if depth > 0 && menu.Animated() && !motion.Reduced() {
			animation := ui.Animation{Duration: popupMotionDuration, Ease: popupMotionEase}
			progress := ui.NewAnimated(0, animation)
			panel.Style(style.Opacity(progress.Get), style.Scale(func() float32 { return .95 + .05*progress.Get() }),
				style.Dynamic(func() style.Attr {
					if direction.Get() == ui.RightToLeft {
						return style.Origin(1, .25)
					}
					return style.Origin(0, .25)
				}),
				style.X(func() float32 {
					if !view.live.Get() {
						return 0
					}
					offset := float32(-8)
					if direction.Get() == ui.RightToLeft {
						offset = -offset
					}
					return offset * (1 - progress.Get())
				}))
			ui.Watch(view.live.Get, func(live, _ bool) {
				value := float32(0)
				if live {
					value = 1
				}
				progress.Animate(value, animation)
			})
			ui.Watch(func() bool { return !view.live.Get() && progress.Settled() }, func(done, _ bool) {
				if done {
					removePanel(view)
				}
			})
		}
		if depth == state.ActiveDepth && !p.NoAutoFocus {
			panel.AutoFocus()
		}
		typeahead.Attach(panel, &typeahead.Client{Commit: func(text string) {
			if view.live.Peek() && active() && menuText(state, items, depth, p, text, c.Now()) {
				notify()
			}
		}}).OnKey(func(ev ui.KeyEvent) bool {
			if !view.live.Peek() || !active() || ev.Repeat && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				return true
			}
			if menuInput(state, items, depth, p, direction.Peek() == ui.RightToLeft, ev, c.Now()) {
				notify()
				return true
			}
			return false
		})
		ui.Watch(func() bool { revision.Get(); return view.live.Get() && depth == state.ActiveDepth }, func(at, _ bool) { panel.TabStop(at) })
		panel.Children(func() {
			body := ui.ScrollView().Style(style.Width(style.Fill), style.Height(func() float32 { return min(heightOf(view), viewportHeight()) }))
			body.Children(func() {
				ui.ForStore(func() []menuRowView { return menuRows(view.list.Get()) }, func(row menuRowView) string { return row.key }, func(store *ui.Store[menuRowView]) {
					initial := store.Peek()
					key, item := initial.key, initial.item
					read := func() overlay.MenuItem { return store.Get().item }
					if item.Separator {
						ui.Box().Key(key).Style(style.Height(1), style.NoShrink(true), style.Dynamic(func() style.Attr {
							return readLayout().SeparatorMargin()
						}), style.Background(func() style.Color { return readMenu().Separator() })).Role(ui.RoleSeparator)
						return
					}
					group := func() string { return store.Get().group }
					ui.Show(func() bool { return group() != "" }, func() {
						var caption ui.Element
						if p.selectList {
							caption = selectProfile.Caption(group, func() float32 { return readLayout().font }, t.MutedForeground)
						} else {
							title := func() string {
								metrics := readLayout()
								return popupstyle.MenuText(group(), metrics.UppercaseCaption, metrics.locale)
							}
							caption = ui.Text(title).Label(group).Style(style.Dynamic(func() style.Attr {
								metrics := readLayout()
								return metrics.CaptionAttrs(metrics.font, readMenu().Tokens)
							}))
						}
						caption.Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
							if read().GroupInset {
								return style.PaddingStart(readLayout().Inset)
							}
							return style.Attr{}
						}))
					})
					row := ui.Row().Key(key).Style(style.Width(style.Fill), style.Height(rowHeight), style.NoShrink(true), style.Align(style.Center),
						style.Dynamic(func() style.Attr {
							metrics := readLayout()
							attrs := metrics.RowAttrs(readMenu().Tokens.Radius, metrics.font)
							item := read()
							if item.Inset {
								attrs = style.Of(attrs, style.PaddingStart(metrics.Inset))
							}
							if item.Checked != nil || item.Radio {
								attrs = style.Of(attrs, style.PaddingEnd(metrics.Inset))
							}
							return attrs
						})).
						Role(rowRole(item)).Label(func() string { return read().Label }).Disabled(func() bool { return read().Disabled }).TabStop(false)
					if p.selectList {
						row.Style(style.PaddingStart(selectProfile.RowStart), style.PaddingEnd(selectProfile.RowEnd), style.Gap(selectProfile.RowGap), style.Radius(t.Radius*selectProfile.RowRadius), style.LineHeight(selectProfile.Line), style.FontWeight(style.Weight(selectProfile.RowWeight)))
					}
					if menu.Animated() && !ui.Untrack(motion.Reduced) {
						motion.ApplyTransition(row)
					}
					view.rows[key] = row
					ui.OnCleanup(func() {
						if view.rows[key] == row {
							delete(view.rows, key)
						}
					})
					highlighted := func() bool {
						revision.Get()
						return depth < len(state.Highlighted) && state.Highlighted[depth] == key
					}
					checked := func() bool {
						item := read()
						if item.Checked != nil {
							return item.Checked.Get()
						}
						revision.Get()
						index := menuItemIndex(view.list.Get(), key)
						return item.Radio && index >= 0 && view.list.Get()[index].Selected
					}
					row.Style(style.Dynamic(func() style.Attr {
						menu := readMenu()
						destructive := read().Destructive
						if !highlighted() {
							return style.TextColor(popupstyle.MenuForeground(menu, destructive))
						}
						bg, fg := menu.Highlight(destructive)
						return style.Of(style.Background(bg), style.TextColor(fg))
					}))
					if p.selectList {
						row.AccessSelected(checked)
					} else if item.Checked != nil || item.Radio {
						row.Checked(checked)
					}
					if len(item.Children) > 0 {
						subPath := append(slices.Clone(path), key)
						submenu := menuPathKey(subPath)
						row.HasPopup(ui.PopupMenu).Expanded(func() bool {
							revision.Get()
							return depth < len(state.Path) && state.Path[depth] == key
						})
						ui.Watch(func() ui.Element {
							inventory.Get()
							if child := panels[submenu]; child != nil && child.live.Get() {
								return child.element
							}
							return ui.Element{}
						}, func(target, _ ui.Element) { row.Controls(target) })
					}
					row.DimDisabled(false).Style(style.When(func() bool { return read().Disabled }, style.Opacity(.5), style.Cursor(style.CursorNotAllowed)))
					row.Children(func() {
						ui.DynamicOn(func() *ui.SVG { return read().Icon }, func(icon *ui.SVG) {
							if icon != nil {
								ui.Icon(icon).Style(style.Width(popupstyle.MenuIconSize), style.Height(popupstyle.MenuIconSize)).AccessHidden(true)
							}
						})
						ui.Show(checked, func() {
							size := float32(16)
							if p.selectList {
								size = selectProfile.Icon
							}
							ui.Box().Style(style.Position(style.Absolute), style.InsetEnd(func() float32 { return readLayout().RowX }), style.Top(style.Percent(50)), style.Width(size), style.Height(size), style.Y(-size/2)).
								Children(func() {
									indicator.Check().Style(style.Width(size), style.Height(size), style.FontSize(size)).AccessHidden(true)
								})
						})
						if p.ItemContent != nil {
							ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() { p.ItemContent(item) })
						} else {
							text := func() string {
								metrics := readLayout()
								return popupstyle.MenuText(read().Label, metrics.UppercaseRow, metrics.locale)
							}
							ui.Text(text).Label(func() string { return read().Label }).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.LetterSpacing(func() float32 {
								metrics := readLayout()
								return popupstyle.MenuLetterSpacing(metrics.font, metrics.UppercaseRow)
							}))
						}
						ui.Show(func() bool { return read().Shortcut != "" }, func() {
							ui.Text(func() string { return read().Shortcut }).Style(style.Dynamic(func() style.Attr {
								metrics, menu := readLayout(), readMenu()
								size := metrics.font * 12 / metrics.RowFont
								color := menu.Tokens.MutedForeground
								if menu.Translucent() && read().Destructive {
									color = menu.Tokens.AccentForeground
								}
								appearance := style.Of(style.FontSize(size), style.TextColor(color))
								if !p.selectList {
									return style.Of(appearance, style.LetterSpacing(size*.1))
								}
								return appearance
							}))
						})
						ui.Show(func() bool { return len(read().Children) > 0 }, func() {
							indicator.ChevronDown().Style(style.Rotate(func() float32 {
								if direction.Get() == ui.RightToLeft {
									return 90
								}
								return -90
							}))
						})
					})
					// Recheck the live row even when hover runs after a delay.
					available := func() bool {
						return row.Valid() && view.live.Peek() && active() && !read().Disabled && isPathAvailable(readItems.Get().items, path)
					}
					hover := func() {
						if !available() {
							return
						}
						hasChildren := len(read().Children) > 0
						already := depth == state.ActiveDepth && depth < len(state.Highlighted) && state.Highlighted[depth] == key
						if already && (!hasChildren || depth < len(state.Path) && state.Path[depth] == key) {
							return
						}
						menuHighlight(state, depth, key, false)
						if hasChildren {
							menuOpenChild(state, items, depth, false)
						}
						notify()
					}
					row.OnHover(func(inside bool) {
						if !inside {
							aim.stop()
						}
					}).OnPointerMove(func(x, y float32) {
						item := read()
						if item.Disabled {
							return
						}
						if view.child == nil && len(item.Children) == 0 {
							aim.reset()
							hover()
							return
						}
						bounds := row.LayoutBounds()
						aim.move(c, view, key, ui.Point{X: bounds.X + x, Y: bounds.Y + y}, hover)
					}).OnClick(func() {
						aim.accept()
						if !available() {
							return
						}
						menuHighlight(state, depth, key, false)
						menuActivate(state, items, depth, p)
						notify()
					})
				})
			})
		})
		focusPanel()
	}
	root.Children(func() {
		if panels := inventory.Peek(); len(panels) > 0 {
			render(panels[0])
		}
		ui.For(func() []*menuPanelView {
			panels := inventory.Get()
			if len(panels) == 0 {
				return nil
			}
			return panels[1:]
		}, func(panel *menuPanelView) string { return menuPathKey(panel.path) }, render)
	})
	ui.Watch(active, func(open, previous bool) {
		if !open {
			aim.reset()
		}
		if open && !previous && !p.NoAutoFocus {
			c.Post(func() {
				if root.Valid() && active() {
					state.focus = true
					focusPanel()
				}
			})
		}
	})
	return root
}

// Each submenu can override the original fallback or size its standard rows.
// Resolve the current owner on every independent child build.
func (m menuLayout) pathWidth(items []overlay.MenuItem, path []string, fallback, minimum float32) float32 {
	var owner *overlay.MenuItem
	for _, key := range path {
		index := menuItemIndex(items, key)
		if index < 0 {
			break
		}
		owner = &items[index]
		items = owner.Children
	}
	if owner == nil {
		return fallback
	}
	if owner.SubmenuWidth > 0 {
		return owner.SubmenuWidth
	}
	if minimum > 0 {
		return m.panelIntrinsicWidth(items, minimum)
	}
	return fallback
}
func listLabel(items []overlay.MenuItem, path []string, depth int) string {
	label := "Submenu"
	for i := 0; i < depth && i < len(path); i++ {
		index := menuItemIndex(items, path[i])
		if index < 0 {
			break
		}
		label = items[index].Label
		items = items[index].Children
	}
	return label
}
