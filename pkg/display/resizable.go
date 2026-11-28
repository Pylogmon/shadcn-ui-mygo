package display

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ResizableProps struct {
	Vertical bool
	Min, Max float32
}

// Resizable preserves the two-pane native Split API: size, Min and Max are
// DIPs, rather than the percentage units of ResizablePanelGroup.
func Resizable(c *ui.Context, size *float32, p ResizableProps, first, second func()) ui.Element {
	if size == nil {
		return ui.Box(c).Invalid(true)
	}
	valid := panelFinite(float64(p.Min)) && panelFinite(float64(p.Max)) && (p.Min <= 0 || p.Max <= 0 || p.Min <= p.Max)
	if !panelFinite(float64(*size)) {
		*size = 40
	}
	if panelFinite(float64(p.Min)) && p.Min > 0 {
		*size = max(p.Min, *size)
	}
	if panelFinite(float64(p.Max)) && p.Max > 0 {
		*size = min(p.Max, *size)
	}
	if first == nil {
		first = func() {}
	}
	if second == nil {
		second = func() {}
	}
	var split ui.Element
	if p.Vertical {
		split = ui.SplitVertical(c, size, first, second)
	} else {
		split = ui.Split(c, size, first, second)
	}
	return split.Invalid(!valid).Disabled(!valid)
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
	Collapsible                   bool
	CollapsedSize                 float64
	Content                       func(*ui.Context)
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
	Panels                         []ResizablePanelProps
	Label                          string
	Vertical, Disabled, WithHandle bool
	ResizeTargetMinimumSize        ResizableTargetSize
	// DisableCursor keeps the ordinary pointer cursor over the resize target.
	DisableCursor bool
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

type panelDrag struct {
	boundary            int
	start, room, sign   float64
	panels              []string
	before              []float64
	binding             *ResizableLayout
	expanded, collapsed map[string]float64
	releasing, reset    bool
	release             float64
}

func (d *panelDrag) ownsPreview(layout *ResizableLayout, preview []float64) bool {
	if layout == nil || layout != d.binding || len(preview) != len(d.panels) {
		return false
	}
	for i, id := range d.panels {
		if value, ok := (*layout)[id]; !ok || value != preview[i] {
			return false
		}
	}
	return true
}

type panelGroupState struct {
	services       ui.Services
	room           float64
	lengthRoom     panelRoomKey
	bounds         ui.Rect
	origins        map[int]float64
	drag           *panelDrag
	changed        bool
	config         string
	last           []float64
	expanded       map[string]float64
	collapsed      map[string]float64
	layoutBinding  *ResizableLayout
	commits        []ResizableLayout
	commands       []panelCommand
	commandBinding *ResizableLayout
}

func (s *panelGroupState) discardDrag() {
	if s.drag != nil {
		s.expanded, s.drag = s.drag.expanded, nil
	}
}

func (s *panelGroupState) rollbackDrag(layout *ResizableLayout) bool {
	drag := s.drag
	s.discardDrag()
	if drag == nil || !drag.ownsPreview(layout, s.last) {
		return false
	}
	s.collapsed = drag.collapsed
	if panelEqual(drag.before, s.last) {
		return false
	}
	for i, id := range drag.panels {
		(*layout)[id] = drag.before[i]
	}
	s.last, s.changed = drag.before, true
	return true
}

func (s *panelGroupState) Close() error {
	if s.rollbackDrag(s.layoutBinding) {
		s.services.Invalidate()
	}
	return nil
}

func (s *panelGroupState) rememberPanelSizes(panels []ResizablePanelProps, limits []panelLimit, values []float64) {
	for i, value := range values {
		panel := panels[i]
		delete(s.collapsed, panel.ID)
		if limits[i].collapsible && value <= limits[i].collapsed+1e-7 {
			if panel.Sizes.Collapsed != "" {
				if s.collapsed == nil {
					s.collapsed = make(map[string]float64)
				}
				s.collapsed[panel.ID] = value
			}
			continue
		}
		if limits[i].collapsible {
			s.expanded[panel.ID] = value
		}
	}
}

// ResizablePanelGroup renders a controlled group with real native focusable
// splitters and captured pointer input. Neighbouring panels absorb a resize in
// order, continuing past a pane that reaches its constraint. External layouts
// are normalized without Changed/OnLayout; impossible constraints are exposed as
// invalid and disable resizing without overwriting the caller's layout.
func ResizablePanelGroup(c *ui.Context, layout *ResizableLayout, p ResizablePanelGroupProps) ui.Element {
	return resizablePanelGroup(c, layout, p, false).Root
}

// ResizablePanelGroupWith builds the same group and exposes its panel commands
// and measurements to the current UI build.
func ResizablePanelGroupWith(c *ui.Context, layout *ResizableLayout, p ResizablePanelGroupProps) ResizablePanelGroupParts {
	return resizablePanelGroup(c, layout, p, true)
}

func resizablePanelGroup(c *ui.Context, layout *ResizableLayout, p ResizablePanelGroupProps, expose bool) ResizablePanelGroupParts {
	t := theme.TokensOf(c)
	gripRadius := resizableGripRadius(t)
	root := ui.Box(c).Fill().MinWidth(0).MinHeight(0).Role(ui.RoleGroup).Label(p.Label)
	s := ui.Local(root, "shadcn.resizable", func() panelGroupState {
		return panelGroupState{services: c.Services(), origins: make(map[int]float64), expanded: make(map[string]float64)}
	})
	width, height := c.Size()
	roomKey := panelRoomKey{width: width, height: height, separators: max(0, len(p.Panels)-1), vertical: p.Vertical}
	room := float64(0)
	if s.lengthRoom == roomKey {
		room = s.room
	}
	lengths := measurePanelLengths(c, room, roomKey)
	limits, config, valid, usesRoom := panelLimits(p.Panels, lengths)
	commandUsesRoom := slices.ContainsFunc(s.commands, func(command panelCommand) bool {
		return command.kind == panelResizeLength && command.length.unit != "%"
	})
	waitingForLengths := usesRoom && lengths.room <= 0
	valid = valid && layout != nil && !waitingForLengths
	if s.layoutBinding != layout {
		s.layoutBinding = layout
		clear(s.collapsed)
	}
	config = fmt.Sprintf("%t/%v/%s", p.Vertical, c.Direction(), config)
	if drag := s.drag; drag != nil {
		switch {
		case p.Disabled || !valid || len(p.Panels) < 2 || s.config != config:
			// Restore by ID before applying the new order and constraints.
			s.rollbackDrag(layout)
		case !drag.ownsPreview(layout, s.last):
			s.discardDrag()
		}
	}
	values := panelStartingSizes(p.Panels, limits, layout, s.collapsed)
	if valid {
		var ok bool
		values, ok = panelNormalize(values, limits)
		valid = ok
	}
	if valid {
		panelWrite(layout, p.Panels, values)
	} else if waitingForLengths && layout != nil && len(s.last) == len(values) && panelMatchesLayout(*layout, p.Panels, s.last) {
		values = slices.Clone(s.last)
	} else {
		for i := range values {
			values[i] = 100 / float64(max(1, len(values)))
		}
	}
	if !valid {
		for i := range limits {
			limits[i] = panelLimit{max: 100}
		}
	}
	disabled := p.Disabled || !valid || len(values) < 2
	invalid := layout == nil || !waitingForLengths && !valid
	root.Invalid(invalid)
	if valid {
		// Bound layouts can collapse panes without going through an input handler.
		s.rememberPanelSizes(p.Panels, limits, values)
	}
	s.config = config
	s.last = slices.Clone(values)
	changed := s.changed
	s.changed = false
	step := p.Step
	if !panelFinite(step) || step <= 0 {
		step = 2
	}
	step = min(step, 100)
	write := func(next []float64) bool {
		if panelEqual(values, next) {
			return false
		}
		s.rememberPanelSizes(p.Panels, limits, next)
		values = next
		panelWrite(layout, p.Panels, next)
		s.last = slices.Clone(next)
		s.changed = true
		return true
	}
	commit := func() {
		if p.OnLayoutCommitted != nil {
			s.commits = append(s.commits, panelClone(*layout))
		}
	}
	resizeTo := func(index int, target float64) {
		next := panelResizeTo(values, limits, index, target)
		if !panelEqual(values, next) {
			s.discardDrag()
			write(next)
			commit()
		}
	}
	parts := ResizablePanelGroupParts{Root: root, state: s, layout: layout, vertical: p.Vertical, valid: valid}
	rtl := !p.Vertical && c.Direction() == ui.RightToLeft
	targetSize := p.ResizeTargetMinimumSize.width(c.Preferences().Pointer)
	root.Children(func() {
		row := ui.Row(c).Fill().MinWidth(0).MinHeight(0).AlignItems(ui.Stretch)
		var measurements []panelMeasurement
		separatorCount := max(0, len(values)-1)
		if p.Vertical {
			row.Column()
		}
		commands, binding := s.commands, s.commandBinding
		s.commands, s.commandBinding = nil, nil
		if waitingForLengths && binding == layout {
			s.commands, s.commandBinding = commands, binding
		}
		if valid && separatorCount > 0 && binding == layout {
			for n, command := range commands {
				index := slices.IndexFunc(p.Panels, func(panel ResizablePanelProps) bool { return panel.ID == command.id })
				if index < 0 {
					continue
				}
				if command.kind == panelResizeLength && command.length.unit != "%" && lengths.room <= 0 {
					s.commands, s.commandBinding = commands[n:], layout
					break
				}
				resizeTo(index, panelCommandTarget(command, limits[index], values[index], s.expanded[command.id], lengths))
			}
		}
		row.Draw(func(_ *ui.Painter, r ui.Rect) {
			s.bounds = r
			s.lengthRoom = roomKey
			if room := panelGroupRoom(r, separatorCount, p.Vertical); room != s.room {
				s.room = room
				c.Invalidate()
			}
		})
		row.Children(func() {
			var previousSeparator ui.Element
			separators := make([]ui.Element, 0, separatorCount)
			nextFocus := -1
			keys := make(map[string]bool, len(p.Panels))
			for i, panel := range p.Panels {
				key := any(panel.ID)
				if panel.ID == "" || keys[panel.ID] {
					key = i
				}
				keys[panel.ID] = true
				collapsed := valid && limits[i].collapsible && values[i] <= limits[i].collapsed+1e-7 || values[i] <= 1e-7
				pane := ui.Box(c.Key(key)).Basis(0).Grow(float32(values[i] / 100)).Shrink(1).MinWidth(0).MinHeight(0).Clip().
					Role(ui.RoleGroup).Label(panelLabel(panel)).AccessHidden(collapsed).IgnoreInput(collapsed)
				if expose && valid {
					parts.panels = append(parts.panels, resizablePanelPart{id: panel.ID, pane: pane})
				}
				if panel.OnResize != nil {
					measurements = append(measurements, observePanelSize(pane, panel))
				}
				pane.Children(func() {
					if panel.Content != nil {
						panel.Content(c)
					}
				})
				if i+1 == len(values) {
					if collapsed && pane.FocusWithin() && previousSeparator.Valid() && !disabled {
						previousSeparator.Focus()
					}
					continue
				}
				boundary := i
				label := panel.SeparatorLabel
				if label == "" {
					label = "Resize " + panelLabel(panel)
				}
				sep := ui.Box(c.Key(panelSeparatorKey{pane: key})).Shrink(0).Focusable().PassThrough().Role(ui.RoleSplitter).
					Label(label).Controls(pane).Disabled(p.Disabled || invalid).Invalid(invalid).FocusRing(false)
				cursor := ui.CursorResizeEW
				if p.Vertical {
					sep.Height(8).MarginY(-3.5).Orientation(ui.Horizontal).Direction(ui.LeftToRight)
					cursor = ui.CursorResizeNS
				} else {
					sep.Width(8).MarginX(-3.5).Orientation(ui.Vertical)
				}
				if !disabled {
					if !p.DisableCursor {
						sep.Cursor(cursor)
					}
					// Keep the hit area above both neighboring panes. When hit
					// areas overlap, prefer the later one in physical order.
					layer := 1
					if rtl {
						layer = separatorCount - boundary
					}
					sep.ZIndex(layer).Children(func() {
						target := ui.Box(c).Absolute().AccessHidden(true).HitTest(func(x, y float32, _ ui.Rect) bool {
							return s.bounds.Contains(x, y)
						})
						if p.Vertical {
							target.Left(0).Right(0).TopPercent(50).Height(targetSize).MarginY(-targetSize / 2)
						} else {
							target.Top(0).Bottom(0).LeftPercent(50).Width(targetSize).MarginX(-targetSize / 2)
						}
					})
				}
				if collapsed && pane.FocusWithin() && !disabled {
					sep.Focus()
				}
				previousSeparator = sep
				separators = append(separators, sep)
				sep.Draw(func(painter *ui.Painter, r ui.Rect) {
					origin := float64(r.X)
					if p.Vertical {
						origin = float64(r.Y)
					}
					s.origins[boundary] = origin
					drawResizableSeparator(painter, r, t, gripRadius, p.Vertical, p.WithHandle, !disabled && sep.FocusVisible())
				})
				move := func(at float64) {
					d := s.drag
					delta := (at - d.start) * 100 / d.room * d.sign
					write(panelResize(d.before, limits, boundary, delta))
				}
				finish := func(canceled bool) {
					if canceled {
						if s.rollbackDrag(layout) {
							values = s.last
						}
						return
					}
					if panelEqual(values, s.drag.before) {
						s.discardDrag()
					} else {
						commit()
						s.drag = nil
					}
				}
				sep.HandleInput(func(ev ui.InputEvent) bool {
					if disabled || ev.Button != 0 && ev.Kind != ui.InputPointerMove {
						return false
					}
					at := float64(ev.X)
					if p.Vertical {
						at = float64(ev.Y)
					}
					at += s.origins[boundary]
					switch ev.Kind {
					case ui.InputPointerDown:
						if s.room <= 0 {
							return false
						}
						sign := float64(1)
						if rtl {
							sign = -1
						}
						ids := make([]string, len(p.Panels))
						for i, panel := range p.Panels {
							ids[i] = panel.ID
						}
						s.drag = &panelDrag{
							boundary: boundary, start: at, room: s.room, sign: sign, panels: ids,
							before: slices.Clone(values), binding: layout, expanded: panelClone(s.expanded),
							collapsed: panelClone(s.collapsed),
						}
						return true
					case ui.InputPointerMove, ui.InputPointerUp:
						if s.drag == nil || s.drag.boundary != boundary {
							return false
						}
						if ev.Canceled {
							finish(true)
							return true
						}
						// An application can update the binding before the next
						// frame has a chance to cancel the captured gesture.
						if !panelMatchesLayout(*layout, p.Panels, s.last) {
							s.discardDrag()
							return true
						}
						switch {
						case ev.Kind == ui.InputPointerUp:
							s.drag.releasing, s.drag.release = true, at
							// Captured presses report the runtime's click count on release.
							s.drag.reset = ev.Clicks == 2 && math.Abs(at-s.drag.start) < .5
						default:
							move(at)
						}
						return true
					}
					return false
				})
				if disabled {
					continue
				}
				// A native drag target claims finger presses inside scroll
				// views. The pane layout supplies all visual motion.
				sep.Dragged()
				if s.drag != nil && s.drag.boundary == boundary && s.drag.releasing {
					if _, held := sep.PressedButton(); held {
						// MyGo may still be delivering the final move for this release.
						c.Invalidate()
					} else {
						// Touch cancellation can also arrive as a pointer-up.
						_, _, released := sep.DragEnded()
						reset := s.drag.reset && !released && !sep.PressCanceled()
						if released {
							move(s.drag.release)
						}
						finish(!released)
						if reset {
							if index := panelDefaultAtSeparator(limits, boundary); index >= 0 {
								resizeTo(index, limits[index].defaultSize)
							}
						}
					}
				}
				back, forth := ui.KeyLeft, ui.KeyRight
				if rtl {
					back, forth = forth, back
				}
				if p.Vertical {
					back, forth = ui.KeyUp, ui.KeyDown
				}
				delta := float64(0)
				switch {
				// MyGo's native AccessIncrement/Decrement bridge sends Right/Left,
				// or Up/Down for RTL. Accept those aliases while retaining physical
				// vertical Up/Down resize semantics. A vertical splitter's own LTR
				// direction keeps its native bridge on the unambiguous Right/Left.
				case sep.Shortcut(0, back), !p.Vertical && sep.Shortcut(0, ui.KeyDown), p.Vertical && sep.Shortcut(0, ui.KeyLeft):
					delta = -step
				case sep.Shortcut(0, forth), !p.Vertical && sep.Shortcut(0, ui.KeyUp), p.Vertical && sep.Shortcut(0, ui.KeyRight):
					delta = step
				case sep.Shortcut(ui.Shift, back):
					delta = -10 * step
				case sep.Shortcut(ui.Shift, forth):
					delta = 10 * step
				case sep.Shortcut(0, ui.KeyHome):
					delta = -100
				case sep.Shortcut(0, ui.KeyEnd):
					delta = 100
				case sep.Shortcut(0, ui.KeyF6):
					nextFocus = (boundary + 1) % separatorCount
				case sep.Shortcut(ui.Shift, ui.KeyF6):
					nextFocus = (boundary + separatorCount - 1) % separatorCount
				case sep.Shortcut(0, ui.KeyEnter):
					limit := limits[boundary]
					if limit.collapsible {
						to := limit.collapsed
						if values[boundary] <= to+1e-7 {
							to = min(limit.max, max(limit.min, s.expanded[panel.ID]))
						}
						delta = to - values[boundary]
					}
				}
				if delta != 0 {
					distance := panelKeyboardDelta(values, limits, boundary, delta)
					if write(panelResize(values, limits, boundary, distance)) && s.drag == nil {
						commit()
					}
				}
			}
			// A later splitter can resize earlier panes too. Expose the final
			// pane sizes after all keyboard input for this build has been applied.
			for boundary, sep := range separators {
				now := values[boundary]
				minimum := panelResize(values, limits, boundary, -100)[boundary]
				maximum := panelResize(values, limits, boundary, 100)[boundary]
				sep.Range(minimum, maximum, now).Step(step).Value(fmt.Sprintf("%.1f%%", now))
			}
			for i := range parts.panels {
				parts.panels[i].Size.Percentage = values[i]
				parts.panels[i].Collapsed = limits[i].collapsible && values[i] <= limits[i].collapsed+1e-7
			}
			if nextFocus >= 0 {
				separators[nextFocus].Focus()
			}
		})
		var syncRoom func(float64) bool
		if usesRoom || commandUsesRoom {
			syncRoom = func(room float64) bool {
				s.room, s.lengthRoom = room, roomKey
				return room != lengths.room
			}
		}
		if waitingForLengths {
			measurements = nil
		}
		watchPanelMeasurements(c, row, measurements, separatorCount, p.Vertical, syncRoom)
	})
	commits := s.commits
	s.commits = nil
	if changed || s.changed {
		root.SetChanged()
		s.changed = false
		c.Invalidate()
		if p.OnLayout != nil && layout != nil {
			p.OnLayout(panelClone(*layout))
		}
	}
	if p.OnLayoutCommitted != nil {
		for _, snapshot := range commits {
			p.OnLayoutCommitted(snapshot)
		}
	}
	return parts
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
