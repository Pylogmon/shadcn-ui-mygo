package display

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ResizableProps struct {
	Vertical bool
	Min, Max float32
}

// Resizable preserves the two-pane native Split API: size, Min and Max are
// DIPs, rather than the percentage units of ResizablePanelGroup.
func Resizable(size *ui.Signal[float32], p ResizableProps, first, second func()) ui.Element {
	if size == nil {
		return ui.Box().Invalid(true)
	}
	valid := panelFinite(float64(p.Min)) && panelFinite(float64(p.Max)) && (p.Min <= 0 || p.Max <= 0 || p.Min <= p.Max)
	ui.Watch(size.Get, func(value, _ float32) {
		if !panelFinite(float64(value)) {
			value = 40
		}
		if valid && p.Min > 0 {
			value = max(value, p.Min)
		}
		if valid && p.Max > 0 {
			value = min(value, p.Max)
		}
		size.Set(value)
	})
	if first == nil {
		first = func() {}
	}
	if second == nil {
		second = func() {}
	}
	var split *ui.SplitElement
	if p.Vertical {
		split = ui.SplitVertical(size, first, second)
	} else {
		split = ui.Split(size, first, second)
	}
	if valid {
		split.Limits(ui.SplitLimits{FirstMin: p.Min, FirstMax: p.Max})
	}
	return split.Element.Invalid(!valid).Disabled(!valid)
}

// ResizableLayout maps stable panel IDs to percentages of the available pane
// space (excluding the separators). It can be saved and restored with encoding/json.
type ResizableLayout map[string]float64

type ResizablePanelProps struct {
	ID, Label string
	// SeparatorLabel names the splitter following this pane. It defaults to
	// "Resize " followed by the pane's label, or its ID when unnamed.
	SeparatorLabel string
	// The numeric size fields are percentages. MaxSize == 0 means 100;
	// an absent layout entry uses DefaultSize, or an equal share if unset.
	DefaultSize, MinSize, MaxSize float64
	Sizes                         ResizablePanelSizes
	SizesSource                   func() ResizablePanelSizes
	Collapsible                   bool
	CollapsedSize                 float64
	Content                       func()
	// OnResize reports the first native measurement and subsequent size changes,
	// including when the group changes size at the same layout percentage.
	OnResize func(ResizablePanelResize)
}

// ResizablePanelSize describes the pane along the group's resize axis.
// Percentage excludes the space occupied by separators.
type ResizablePanelSize struct {
	Percentage float64
	DIPs       float32
}

type ResizablePanelResize struct {
	ID       string
	Size     ResizablePanelSize
	Previous *ResizablePanelSize // nil on the first measurement
}

type ResizablePanelGroupProps struct {
	Panels []ResizablePanelProps
	// PanelsSource supplies the ordered panes. Their IDs retain content and
	// splitters across changes to the order.
	PanelsSource                   func() []ResizablePanelProps
	Label                          string
	Vertical, Disabled, WithHandle bool
	DisabledSource                 func() bool
	ResizeTargetMinimumSize        ResizableTargetSize
	ResizeTargetSource             func() ResizableTargetSize
	// DisableCursor keeps the ordinary pointer cursor over the resize target.
	DisableCursor       bool
	DisableCursorSource func() bool
	// Step is the percentage moved by an arrow key, default 2. Shift moves ten
	// steps. Enter collapses/restores the preceding pane if collapsible. F6 and
	// Shift+F6 move focus among the splitters in the current group.
	Step     float64
	OnLayout func(ResizableLayout)
	// OnLayoutCommitted reports a completed resize for persistence. Pointer
	// gestures commit on release. Keyboard edits and panel commands commit when
	// applied. Each callback receives its own layout snapshot.
	OnLayoutCommitted func(ResizableLayout)
}

// ResizableTargetSize controls the pointer area across each separator in DIPs.
// Nonpositive or nonfinite values use 10 DIPs for Fine and 20 DIPs for Coarse.
// Fine applies to a primary mouse, touchpad or pen. Coarse applies to a
// primary touch screen. The painted separator and keyboard focus keep their size.
type ResizableTargetSize struct {
	Fine, Coarse float32
}

func (p ResizableTargetSize) width(pointer ui.PointerAccuracy) float32 {
	width, fallback := p.Fine, float32(10)
	if pointer == ui.PointerCoarse {
		width, fallback = p.Coarse, 20
	}
	if width <= 0 || !panelFinite(float64(width)) {
		return fallback
	}
	return max(1, width)
}

type panelLimit struct {
	min, max, collapsed, defaultSize float64
	collapsible, hasDefault          bool
}
type panelSeparatorKey struct{ pane any }

type panelGroupItem struct {
	key   any
	panel ResizablePanelProps
}

type panelDrag struct {
	pane                any
	start, room, sign   float64
	before              []float64
	expanded, collapsed ResizableLayout
}

type panelGroupView struct {
	panels         []ResizablePanelProps
	keys           []any
	indices        map[any]int
	values         []float64
	limits         []panelLimit
	lengths        panelLengthMetrics
	valid, invalid bool
}

// ResizablePanelGroup renders a controlled layout with native focusable
// splitters. Neighbouring panels absorb a resize in order, continuing past
// a pane that reaches its constraint. Normalization of external layouts
// does not fire user-change callbacks.
func ResizablePanelGroup(layout *ui.Signal[ResizableLayout], p ResizablePanelGroupProps) ui.Element {
	return resizablePanelGroup(layout, p).Root
}

// ResizablePanelGroupWith also exposes pane measurements and resize commands.
func ResizablePanelGroupWith(layout *ui.Signal[ResizableLayout], p ResizablePanelGroupProps) ResizablePanelGroupParts {
	return resizablePanelGroup(layout, p)
}

func resizablePanelGroup(layout *ui.Signal[ResizableLayout], p ResizablePanelGroupProps) ResizablePanelGroupParts {
	c := ui.Current()
	t := theme.TokensOf()
	p.Panels = slices.Clone(p.Panels)
	items := ui.NewMemoFunc(func() []panelGroupItem {
		panels := p.Panels
		if p.PanelsSource != nil {
			panels = p.PanelsSource()
		}
		rows := make([]panelGroupItem, len(panels))
		seen := make(map[string]bool, len(panels))
		for i, panel := range panels {
			key := any(panel.ID)
			if panel.ID == "" || seen[panel.ID] {
				key = i
			}
			seen[panel.ID] = true
			rows[i] = panelGroupItem{key, panel}
		}
		return rows
	}, nil)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0)).
		Role(ui.RoleGroup).Label(p.Label)
	var row ui.Element
	root.Children(func() {
		row = ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Align(style.Stretch))
	})
	axis := style.Horizontal
	if p.Vertical {
		axis = style.Vertical
		row.Style(style.Direction(axis))
	}
	readLayout := func() ResizableLayout {
		if layout == nil {
			return nil
		}
		return layout.Get()
	}
	rowSize, rootSize := row.Size(), root.Size()
	room := func() float64 {
		available := panelAxisSize(rowSize.Get(), p.Vertical)
		if available <= 0 {
			available = panelAxisSize(rootSize.Get(), p.Vertical)
		}
		return max(0, float64(available)-float64(max(0, len(items.Get())-1)))
	}
	view := ui.NewSignalFunc(panelGroupView{}, nil)
	root.Invalid(func() bool { return view.Get().invalid })
	inactive := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	disabled := func() bool {
		current := view.Get()
		return inactive() || !current.valid || len(current.keys) < 2
	}
	expanded, collapsed := make(ResizableLayout), make(ResizableLayout)
	remember := func(panels []ResizablePanelProps, values []float64, limits []panelLimit) {
		for i, value := range values {
			panel, limit := panels[i], limits[i]
			delete(collapsed, panel.ID)
			if limit.collapsible && value <= limit.collapsed+1e-7 {
				if panel.Sizes.Collapsed != "" {
					collapsed[panel.ID] = value
				}
			} else if limit.collapsible {
				expanded[panel.ID] = value
			}
		}
	}
	store := func(snapshot ResizableLayout, panels []ResizablePanelProps, values []float64) {
		if layout != nil && !panelMatchesLayout(snapshot, panels, values) {
			next := panelClone(snapshot)
			panelWrite(&next, panels, values)
			layout.Set(next)
		}
	}
	var drag *panelDrag
	write := func(values []float64) bool {
		current := view.Peek()
		if panelEqual(current.values, values) {
			return false
		}
		remember(current.panels, values, current.limits)
		current.values = values
		view.Set(current)
		store(layout.Peek(), current.panels, values)
		root.SetChanged()
		if p.OnLayout != nil {
			p.OnLayout(panelClone(layout.Peek()))
		}
		return true
	}
	commit := func() {
		if p.OnLayoutCommitted != nil {
			p.OnLayoutCommitted(panelClone(layout.Peek()))
		}
	}
	finishDrag := func(cancel bool) {
		previous := drag
		drag = nil
		current := view.Peek()
		if previous == nil || !panelMatchesLayout(layout.Peek(), current.panels, current.values) {
			return
		}
		if cancel {
			expanded, collapsed = previous.expanded, previous.collapsed
			write(previous.before)
		} else if !panelEqual(previous.before, current.values) {
			commit()
		} else {
			expanded, collapsed = previous.expanded, previous.collapsed
		}
	}
	ui.Watch(inactive, func(on, _ bool) {
		if on {
			finishDrag(true)
		}
	})
	ui.OnCleanup(func() {
		current := view.Peek()
		if drag != nil && panelMatchesLayout(layout.Peek(), current.panels, current.values) {
			store(layout.Peek(), current.panels, drag.before)
		}
		drag = nil
	})
	resizeTo := func(index int, target float64) {
		finishDrag(true)
		current := view.Peek()
		if write(panelResizeTo(current.values, current.limits, index, target)) {
			commit()
		}
	}
	var commands []panelCommand
	request := func(command panelCommand) bool {
		current := view.Peek()
		if !root.Valid() || layout == nil || inactive() || len(current.keys) < 2 || !panelFinite(command.length.value) {
			return false
		}
		index := slices.IndexFunc(current.panels, func(panel ResizablePanelProps) bool { return panel.ID == command.id })
		if index < 0 {
			return false
		}
		if current.invalid {
			return false
		}
		if !current.valid || command.kind == panelResizeLength && command.length.unit != "%" && current.lengths.room <= 0 {
			commands = append(commands, command)
			return true
		}
		target := panelCommandTarget(command, current.limits[index], current.values[index], expanded[command.id], current.lengths)
		resizeTo(index, target)
		return true
	}

	window := c.Size()
	direction := ui.NewMemo(c.Direction)
	direction.Get()
	rtl := func() bool { return !p.Vertical && direction.Get() == ui.RightToLeft }
	readTokens := theme.TokensSource()
	type input struct {
		layout          ResizableLayout
		window          ui.Size
		room            float64
		font, textScale float32
		rtl             bool
		rows            []panelGroupItem
		panels          []ResizablePanelProps
	}
	ui.WatchFunc(func() input {
		font := t.FontSize
		if readTokens != nil {
			font = readTokens().FontSize
		}
		rows := items.Get()
		panels := make([]ResizablePanelProps, len(rows))
		for i, row := range rows {
			panel := row.panel
			if panel.SizesSource != nil {
				panel.Sizes = panel.SizesSource()
			}
			panels[i] = panel
		}
		return input{readLayout(), window.Get(), room(), font, c.Preferences().TextScale, rtl(), rows, panels}
	}, func(next, before input) {
		previous := view.Peek()
		snapshot := next.layout
		if drag != nil {
			if !panelMatchesLayout(snapshot, previous.panels, previous.values) {
				drag = nil
			} else if !slices.EqualFunc(next.panels, before.panels, samePanelConstraints) {
				finishDrag(true)
				snapshot = layout.Peek()
			} else if next.room != previous.lengths.room || next.rtl != before.rtl {
				expanded, collapsed = drag.expanded, drag.collapsed
				snapshot = panelClone(snapshot)
				panelWrite(&snapshot, previous.panels, drag.before)
				drag = nil
			}
		}
		panels := next.panels
		lengths := measurePanelLengths(next.room, panelRoomKey{width: next.window.Width, height: next.window.Height}, next.font, next.textScale)
		limits, _, valid, usesRoom := panelLimits(panels, lengths)
		waiting := usesRoom && next.room <= 0
		valid = valid && layout != nil && !waiting
		values := panelStartingSizes(panels, limits, &snapshot, collapsed)
		if valid {
			values, valid = panelNormalize(values, limits)
		}
		if valid {
			remember(panels, values, limits)
			store(layout.Peek(), panels, values)
		} else {
			for i := range values {
				values[i] = 100 / float64(len(panels))
				limits[i] = panelLimit{max: 100}
			}
		}
		keys := make([]any, len(next.rows))
		indices := make(map[any]int, len(keys))
		for i, row := range next.rows {
			keys[i], indices[row.key] = row.key, i
		}
		view.Set(panelGroupView{panels: panels, keys: keys, indices: indices, values: values, limits: limits,
			lengths: lengths, valid: valid, invalid: layout == nil || !waiting && !valid})
		if valid && next.room > 0 && len(commands) > 0 {
			pending := commands
			commands = nil
			for _, command := range pending {
				request(command)
			}
		}
	}, func(a, b input) bool {
		return a.room == b.room && a.window == b.window && a.font == b.font && a.textScale == b.textScale &&
			a.rtl == b.rtl && maps.Equal(a.layout, b.layout) && slices.EqualFunc(a.panels, b.panels, samePanelConstraints)
	})

	step := p.Step
	if !panelFinite(step) || step <= 0 {
		step = 2
	}
	step = min(step, 100)
	targetSize := ui.NewMemo(func() float32 {
		size := p.ResizeTargetMinimumSize
		if p.ResizeTargetSource != nil {
			size = p.ResizeTargetSource()
		}
		return size.width(c.Preferences().Pointer)
	})
	cursorAllowed := func() bool {
		return !p.DisableCursor && (p.DisableCursorSource == nil || !p.DisableCursorSource()) && !disabled()
	}
	gripRadius := resizableGripRadius(t)
	separators := make(map[any]ui.Element)
	panes := make(map[any]ui.Element)
	paneSizes := make(map[any]ui.Reader[ui.Size])
	readingFromRight := func(current panelGroupView) bool {
		if p.Vertical || len(current.keys) < 2 {
			return false
		}
		// In a retained handler the current Context can be at the window root.
		// The layout reflects the direction of this splitter's own scope.
		first := panes[current.keys[0]].LayoutBounds()
		last := panes[current.keys[len(current.keys)-1]].LayoutBounds()
		if first.X != last.X {
			return first.X > last.X
		}
		return rtl()
	}
	row.Children(func() {
		ui.ForStore(items, func(row panelGroupItem) any { return row.key }, func(item *ui.Store[panelGroupItem]) {
			initial := item.Peek()
			key, panel := initial.key, initial.panel
			label := func() string { return panelLabel(item.Get().panel) }
			isCollapsed := func() bool {
				current := view.Get()
				index, mounted := current.indices[key]
				if !mounted {
					return true
				}
				value, limit := current.values[index], current.limits[index]
				return value <= 1e-7 || current.valid && limit.collapsible && value <= limit.collapsed+1e-7
			}
			pane := ui.Box().Key(key).
				Style(style.Basis(0), style.Grow(func() float32 {
					current := view.Get()
					if i, ok := current.indices[key]; ok {
						return float32(current.values[i] / 100)
					}
					return 0
				}),
					style.Shrink(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip)).
				Role(ui.RoleGroup).Label(label)
			panes[key], paneSizes[key] = pane, pane.Size()
			ui.OnCleanup(func() {
				delete(panes, key)
				delete(paneSizes, key)
			})
			if panel.Content != nil {
				pane.Children(panel.Content)
			}
			if panel.OnResize != nil {
				watchPanelMeasurement(pane, panel, p.Vertical, room, func() (float64, bool) {
					current := view.Get()
					if i, ok := current.indices[key]; ok {
						return current.values[i], current.valid && !current.invalid
					}
					return 0, false
				})
			}
			ui.Watch(isCollapsed, func(on, _ bool) {
				if on && pane.FocusWithin() && !disabled() {
					current := view.Peek()
					at := min(current.indices[key], len(current.keys)-2)
					separators[current.keys[at]].Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
			pane.AccessHidden(isCollapsed).IgnoreInput(isCollapsed)
			ui.Show(func() bool {
				current := view.Get()
				index, ok := current.indices[key]
				return ok && index < len(current.keys)-1
			}, func() {
				separatorLabel := func() string {
					if value := item.Get().panel.SeparatorLabel; value != "" {
						return value
					}
					return "Resize " + label()
				}
				sep := ui.Box().Key(panelSeparatorKey{pane: key}).Style(style.NoShrink(true)).
					Focusable().PassThrough(true).Role(ui.RoleSplitter).Label(separatorLabel).Controls(pane).
					Disabled(disabled).Invalid(func() bool { return view.Get().invalid }).FocusRing(false)
				separators[key] = sep
				ui.OnCleanup(func() { delete(separators, key) })
				cursor := style.CursorResizeEW
				if p.Vertical {
					sep.Style(style.Height(8), style.Margin(-3.5, 0, -3.5, 0)).Orientation(ui.Horizontal).Direction(ui.LeftToRight)
					cursor = style.CursorResizeNS
				} else {
					sep.Style(style.Width(8), style.Margin(0, -3.5, 0, -3.5)).Orientation(ui.Vertical)
				}
				layer := func() int {
					if rtl() {
						current := view.Get()
						return len(current.keys) - 1 - current.indices[key]
					}
					return 1
				}
				var target ui.Element
				sep.Style(style.When(cursorAllowed, style.Cursor(cursor)), style.Dynamic(func() style.Attr { return style.ZIndex(layer()) })).Children(func() {
					target = ui.Box().Style(style.Position(style.Absolute)).AccessHidden(true).IgnoreInput(disabled).
						HitTest(func(x, y float32, _ ui.Rect) bool { return row.Bounds().Contains(ui.Point{X: x, Y: y}) })
					offset := func() float32 { return -targetSize.Get() / 2 }
					if p.Vertical {
						target.Style(style.Left(0), style.Right(0), style.Top(style.Percent(50)), style.Height(targetSize.Get), style.MarginTop(offset))
					} else {
						target.Style(style.Top(0), style.Bottom(0), style.Left(style.Percent(50)), style.Width(targetSize.Get), style.MarginLeft(offset))
					}
				})
				sep.Draw(func(painter *ui.Painter, bounds ui.Rect) {
					drawResizableSeparator(painter, bounds, t, gripRadius, p.Vertical, p.WithHandle, !disabled() && sep.FocusVisible())
				})
				target.DragAxis(axis).OnPointer(func(ev ui.PointerEvent) {
					if disabled() || ev.Button != 0 {
						return
					}
					at := float64(ev.Window.X)
					if p.Vertical {
						at = float64(ev.Window.Y)
					}
					current := view.Peek()
					index, mounted := current.indices[key]
					if !mounted || index >= len(current.keys)-1 {
						return
					}
					if ev.Kind == ui.PointerPress {
						if current.lengths.room <= 0 {
							return
						}
						sign := float64(1)
						if readingFromRight(current) {
							sign = -1
						}
						sep.Focus()
						drag = &panelDrag{pane: key, start: at, room: current.lengths.room, sign: sign,
							before: current.values, expanded: panelClone(expanded), collapsed: panelClone(collapsed)}
						return
					}
					if drag == nil || drag.pane != key {
						return
					}
					if !panelMatchesLayout(layout.Peek(), current.panels, current.values) {
						drag = nil
						return
					}
					if ev.Kind == ui.PointerCancel {
						finishDrag(true)
						return
					}
					reset := ev.Kind == ui.PointerRelease && ev.Clicks == 2 && math.Abs(at-drag.start) < .5
					if reset {
						finishDrag(true)
						if pane := panelDefaultAtSeparator(current.limits, index); pane >= 0 {
							resizeTo(pane, current.limits[pane].defaultSize)
						}
						return
					}
					delta := (at - drag.start) * 100 / drag.room * drag.sign
					write(panelResize(drag.before, current.limits, index, delta))
					if ev.Kind == ui.PointerRelease {
						finishDrag(false)
					}
				})
				sep.OnKey(func(ev ui.KeyEvent) bool {
					if disabled() || ev.Mods & ^ui.Shift != 0 {
						return false
					}
					current := view.Peek()
					index, mounted := current.indices[key]
					separatorCount := len(current.keys) - 1
					if !mounted || index >= separatorCount {
						return false
					}
					back, forth := ui.KeyLeft, ui.KeyRight
					if p.Vertical {
						back, forth = ui.KeyUp, ui.KeyDown
					} else if readingFromRight(current) {
						back, forth = forth, back
					}
					shift := ev.Mods == ui.Shift
					var delta float64
					switch {
					case ev.Key == back:
						delta = -step
					case ev.Key == forth:
						delta = step
					case !shift && (!p.Vertical && ev.Key == ui.KeyDown || p.Vertical && ev.Key == ui.KeyLeft):
						delta = -step
					case !shift && (!p.Vertical && ev.Key == ui.KeyUp || p.Vertical && ev.Key == ui.KeyRight):
						delta = step
					case !shift && ev.Key == ui.KeyHome:
						delta = -100
					case !shift && ev.Key == ui.KeyEnd:
						delta = 100
					case ev.Key == ui.KeyF6:
						offset := 1
						if shift {
							offset = separatorCount - 1
						}
						separators[current.keys[(index+offset)%separatorCount]].Focus()
						return true
					case !shift && ev.Key == ui.KeyEnter:
						limit := current.limits[index]
						if limit.collapsible {
							target := limit.collapsed
							if current.values[index] <= target+1e-7 {
								target = min(limit.max, max(limit.min, expanded[panel.ID]))
							}
							delta = target - current.values[index]
						}
					default:
						return false
					}
					if shift {
						delta *= 10
					}
					if delta != 0 {
						distance := panelKeyboardDelta(current.values, current.limits, index, delta)
						if write(panelResize(current.values, current.limits, index, distance)) && drag == nil {
							commit()
						}
					}
					return true
				})
				ui.WatchFunc(view.Get, func(current, _ panelGroupView) {
					index, ok := current.indices[key]
					if !ok || index >= len(current.keys)-1 {
						return
					}
					now := current.values[index]
					minimum := panelResize(current.values, current.limits, index, -100)[index]
					maximum := panelResize(current.values, current.limits, index, 100)[index]
					sep.Range(minimum, maximum, now).Step(step).Value(fmt.Sprintf("%.1f%%", now))
				}, nil)
			})
		})
	})
	return ResizablePanelGroupParts{Root: root, command: request, panel: func(id string) (ResizablePanelState, bool) {
		current := view.Get()
		if !root.Valid() || !current.valid {
			return ResizablePanelState{}, false
		}
		for i, part := range current.panels {
			if part.ID == id {
				value, limit := current.values[i], current.limits[i]
				size := paneSizes[current.keys[i]]
				if size == nil {
					return ResizablePanelState{}, false
				}
				return ResizablePanelState{
					Size:      ResizablePanelSize{Percentage: value, DIPs: panelAxisSize(size.Get(), p.Vertical)},
					Collapsed: limit.collapsible && value <= limit.collapsed+1e-7,
				}, true
			}
		}
		return ResizablePanelState{}, false
	}}
}

func samePanelConstraints(a, b ResizablePanelProps) bool {
	return a.ID == b.ID && a.DefaultSize == b.DefaultSize && a.MinSize == b.MinSize && a.MaxSize == b.MaxSize &&
		a.Sizes == b.Sizes && a.Collapsible == b.Collapsible && a.CollapsedSize == b.CollapsedSize
}

func panelLabel(p ResizablePanelProps) string {
	if p.Label != "" {
		return p.Label
	}
	return p.ID
}
func panelFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func panelSum(v []float64) float64 {
	s := float64(0)
	for _, n := range v {
		s += n
	}
	return s
}
func panelEqual(a, b []float64) bool {
	return slices.EqualFunc(a, b, func(a, b float64) bool { return math.Abs(a-b) < 1e-7 })
}
func panelClone(p ResizableLayout) ResizableLayout {
	r := make(ResizableLayout, len(p))
	for k, v := range p {
		r[k] = v
	}
	return r
}
func panelWrite(layout *ResizableLayout, panels []ResizablePanelProps, values []float64) {
	if *layout == nil {
		*layout = make(ResizableLayout, len(panels))
	}
	for i, p := range panels {
		(*layout)[p.ID] = values[i]
	}
}
func panelMatchesLayout(layout ResizableLayout, panels []ResizablePanelProps, values []float64) bool {
	for i, panel := range panels {
		if value, ok := layout[panel.ID]; !ok || value != values[i] {
			return false
		}
	}
	return true
}
func panelLimits(panels []ResizablePanelProps, lengths panelLengthMetrics) ([]panelLimit, string, bool, bool) {
	limits := make([]panelLimit, len(panels))
	ids := map[string]bool{}
	var config strings.Builder
	valid := len(panels) > 0
	usesRoom := false
	minTotal, maxTotal := float64(0), float64(0)
	resolve := func(override ResizableLength, value float64) float64 {
		if override == "" {
			return value
		}
		length, ok := parsePanelLength(override)
		valid = valid && ok
		usesRoom = usesRoom || ok && length.unit != "%"
		return lengths.percent(length)
	}
	for i, p := range panels {
		hi := p.MaxSize
		if hi == 0 {
			hi = 100
		}
		lo := resolve(p.Sizes.Min, p.MinSize)
		hi = resolve(p.Sizes.Max, hi)
		if p.Sizes.Max != "" {
			hi = min(hi, 100)
		}
		collapsed := resolve(p.Sizes.Collapsed, p.CollapsedSize)
		hasDefault := p.Sizes.Default != "" || panelFinite(p.DefaultSize) && p.DefaultSize > 0
		defaultSize := resolve(p.Sizes.Default, p.DefaultSize)
		if p.ID == "" || ids[p.ID] || !panelFinite(lo) || !panelFinite(hi) || !panelFinite(collapsed) || lo < 0 || hi < lo || hi > 100 || collapsed < 0 || collapsed > lo {
			valid = false
		}
		ids[p.ID] = true
		limits[i] = panelLimit{min: lo, max: hi, collapsed: collapsed, collapsible: p.Collapsible, defaultSize: defaultSize, hasDefault: hasDefault}
		if p.Collapsible {
			minTotal += collapsed
		} else {
			minTotal += lo
		}
		maxTotal += hi
		fmt.Fprintf(&config, "%q/%g/%g/%g/%t;", p.ID, lo, hi, collapsed, p.Collapsible)
	}
	return limits, config.String(), valid && minTotal <= 100+1e-7 && maxTotal >= 100-1e-7, usesRoom
}
func panelNormalize(values []float64, limits []panelLimit) ([]float64, bool) {
	v := slices.Clone(values)
	lo, hi := make([]float64, len(v)), make([]float64, len(v))
	fits := math.Abs(panelSum(v)-100) <= 1e-10
	for i, l := range limits {
		lo[i], hi[i] = l.min, l.max
		if l.collapsible && v[i] < (l.collapsed+l.min)/2 {
			lo[i], hi[i] = l.collapsed, l.collapsed
		}
		fits = fits && v[i] >= lo[i] && v[i] <= hi[i]
	}
	if fits {
		// Avoid shifting an already valid layout by floating-point roundoff.
		return v, true
	}
	if panelSum(lo) > 100+1e-7 || panelSum(hi) < 100-1e-7 {
		// Collapsible panes have two valid ranges, not a continuous minimum.
		// Preserve the requested collapsed modes when possible; otherwise find
		// a feasible combination rather than marking a satisfiable group invalid.
		remainingMin, remainingMax := make([]float64, len(v)+1), make([]float64, len(v)+1)
		for i := len(v) - 1; i >= 0; i-- {
			l := limits[i]
			minimum := l.min
			if l.collapsible {
				minimum = l.collapsed
			}
			remainingMin[i] = remainingMin[i+1] + minimum
			remainingMax[i] = remainingMax[i+1] + l.max
		}
		var fit func(int, float64, float64) bool
		fit = func(index int, minimum, maximum float64) bool {
			if minimum+remainingMin[index] > 100+1e-7 || maximum+remainingMax[index] < 100-1e-7 {
				return false
			}
			if index == len(v) {
				return true
			}
			l := limits[index]
			preferred := l.collapsible && v[index] < (l.collapsed+l.min)/2
			for attempt := 0; attempt < 2; attempt++ {
				closed := preferred
				if attempt == 1 {
					if !l.collapsible {
						return false
					}
					closed = !closed
				}
				lo[index], hi[index] = l.min, l.max
				if closed {
					lo[index], hi[index] = l.collapsed, l.collapsed
				}
				if fit(index+1, minimum+lo[index], maximum+hi[index]) {
					return true
				}
			}
			return false
		}
		if !fit(0, 0, 0) {
			return v, false
		}
	}
	// Euclidean projection on the capped simplex, preserving requested shares
	// rather than letting panel order determine normalization.
	low, high := float64(-1000), float64(1000)
	for range 80 {
		mid := (low + high) / 2
		sum := float64(0)
		for i, x := range v {
			sum += max(lo[i], min(hi[i], x+mid))
		}
		if sum > 100 {
			high = mid
		} else {
			low = mid
		}
	}
	for i, x := range v {
		v[i] = max(lo[i], min(hi[i], x+(low+high)/2))
	}
	return v, true
}
func panelResize(v []float64, limits []panelLimit, boundary int, delta float64) []float64 {
	if len(v) < 2 || !panelFinite(delta) || math.Abs(delta) < 1e-7 {
		return slices.Clone(v)
	}
	left, right := make([]int, 0, boundary+1), make([]int, 0, len(v)-boundary-1)
	for i := boundary; i >= 0; i-- {
		left = append(left, i)
	}
	for i := boundary + 1; i < len(v); i++ {
		right = append(right, i)
	}
	positive := delta > 0
	want := math.Abs(delta)
	for range len(v) + 2 {
		a, usedA := panelAdjust(v, limits, left, positive, want, true)
		b, usedB := panelAdjust(v, limits, right, !positive, want, true)
		if math.Abs(usedA-usedB) < 1e-7 {
			for _, i := range right {
				a[i] = b[i]
			}
			return a
		}
		next := max(usedA, usedB)
		if math.Abs(next-want) < 1e-7 {
			break
		}
		want = next
	}
	// A collapse jump needs room on both sides. If the opposite side cannot
	// absorb that jump, stop at the expanded constraint instead of crossing it.
	want = math.Abs(delta)
	for range len(v) + 2 {
		out, a := panelAdjust(v, limits, left, positive, want, false)
		r, b := panelAdjust(v, limits, right, !positive, want, false)
		if math.Abs(a-b) < 1e-7 {
			for _, i := range right {
				out[i] = r[i]
			}
			return out
		}
		next := min(a, b)
		if next >= want-1e-7 {
			break
		}
		want = next
	}
	return slices.Clone(v)
}
func panelAdjust(v []float64, limits []panelLimit, indices []int, increase bool, amount float64, snap bool) ([]float64, float64) {
	out := slices.Clone(v)
	left := amount
	for _, i := range indices {
		l := limits[i]
		lo := l.min
		if l.collapsible && (snap || v[i] <= l.collapsed+1e-7) {
			lo = l.collapsed
		}
		to := max(lo, v[i]-left)
		if increase {
			to = min(l.max, v[i]+left)
		}
		if l.collapsible && to > l.collapsed && to < l.min {
			if snap && to >= (l.min+l.collapsed)/2 {
				to = l.min
			} else if snap {
				to = l.collapsed
			} else {
				to = v[i]
			}
		}
		used := math.Abs(to - v[i])
		out[i] = to
		left -= used
		if left <= 1e-7 {
			break
		}
	}
	return out, amount - left
}

// Discrete keys step across a collapsed-size gap in one action; unlike a drag,
// repeated keys do not accumulate an uncommitted pointer distance.
func panelKeyboardDelta(v []float64, limits []panelLimit, boundary int, delta float64) float64 {
	amount := math.Abs(delta)
	for _, pair := range []struct {
		index    int
		increase bool
	}{{boundary, delta > 0}, {boundary + 1, delta < 0}} {
		i, l := pair.index, limits[pair.index]
		if !l.collapsible {
			continue
		}
		if pair.increase && v[i] <= l.collapsed+1e-7 || !pair.increase && v[i] <= l.min+1e-7 && v[i] > l.collapsed+1e-7 {
			amount = max(amount, l.min-l.collapsed)
		}
	}
	return math.Copysign(amount, delta)
}
