package display

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/carouselphysics"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

func carouselControllerContainer(selected *ui.Signal[int], p CarouselContainerProps, children func()) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("display: CarouselContainer requires a selected snap signal")
	}
	p.Count = max(0, p.Count)
	label := p.Label
	if label == "" {
		label = "Carousel"
	}
	root := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0)).
		Role(ui.RoleRegion).RoleDescription("carousel").Label(label).Focusable().Disabled(p.Disabled)
	if p.Key != "" {
		root.Key(carouselContainerKey(p.Key))
	}
	api := p.Controller
	if api == nil {
		api, _ = NewCarouselController(CarouselOptions{})
	}
	request := ui.NewSignal(uint64(0))
	wake := func() {
		c.Post(func() {
			if root.Valid() {
				request.Update(func(n uint64) uint64 { return n + 1 })
			}
		})
	}
	lease := &carouselControllerLease{controller: api, context: c, wake: wake}
	api.attach(lease)
	ui.OnCleanup(func() { lease.Close() })
	if lease.err != nil {
		c.Post(func() {
			if root.Valid() && lease.err != nil {
				lease.reject()
			}
		})
	}
	axis := CarouselHorizontal
	if p.Vertical {
		axis = CarouselVertical
	}
	base := CarouselOptions{Axis: &axis, Align: &CarouselAlignment{Mode: p.Align}, Contain: &p.Contain, Loop: &p.Loop}
	if p.Duration > 0 {
		duration := float64(p.Duration) / float64(10*time.Millisecond)
		base.Duration = &duration
	}
	if p.DragThreshold > 0 && carouselFinite(p.DragThreshold) {
		threshold := float64(p.DragThreshold)
		base.DragThreshold = &threshold
	}
	options := carouselMergeOptions(base, api.baseOptions())
	type optionInput struct {
		patch *CarouselOptions
		err   error
	}
	boundOptions := ui.NewMemo(func() optionInput {
		patch := p.Options
		if p.OptionsSource != nil {
			patch = p.OptionsSource()
		}
		if patch == nil {
			return optionInput{}
		}
		return optionInput{patch, patch.Validate()}
	})
	initialOptions := ui.Untrack(boundOptions.Get)
	frame := &carouselControllerBuild{
		api: api, lease: lease, root: root, hooks: p.Hooks,
		wake: wake, selected: selected, onSelect: p.OnSelect,
	}
	hasInitialPatch := initialOptions.patch != nil && initialOptions.err == nil
	if hasInitialPatch {
		options = carouselMergeOptions(options, *initialOptions.patch)
	}
	e := &carouselControllerEngine{region: root, initialized: true, options: options, lastControlled: selected.Peek(), plugins: api.basePlugins()}
	frame.engine = e
	if hasInitialPatch {
		e.lastProps, e.propsSet = carouselCloneOptions(*initialOptions.patch), true
	}
	var pluginError error
	if p.Plugins != nil {
		pluginError = carouselValidatePlugins(p.Plugins)
		if pluginError == nil {
			e.plugins = slices.Clone(p.Plugins)
		}
	}
	windowSize := c.Size()
	readEnvironment := func() CarouselEnvironment {
		size := windowSize.Get()
		direction := CarouselLTR
		if c.Direction() == ui.RightToLeft {
			direction = CarouselRTL
		}
		return CarouselEnvironment{Width: size.Width, Height: size.Height, Direction: direction, Reduced: motion.ReducedIn(c), Dark: c.Theme() != nil && c.Theme().Dark}
	}
	env := ui.Untrack(readEnvironment)
	e.resolved = carouselResolveOptions(options, env)
	frame.resolvedDirection(root, e.resolved.Direction)
	initial := selected.Peek()
	state := &carouselCompositionState{spacing: 16, bases: make([]CarouselBasis, p.Count)}
	b := &carouselCompositionBuild{
		root: root, state: state, p: p, selected: &initial, seen: make([]bool, p.Count),
		usedKeys: make(map[any]bool), controller: frame, revision: ui.NewSignal(uint64(0)),
	}
	b.choose = func(target int) {
		if p.Disabled || lease.err != nil {
			return
		}
		switch target - e.selected {
		case 1:
			api.ScrollNext(false)
		case -1:
			api.ScrollPrev(false)
		default:
			api.ScrollTo(target, false)
		}
	}
	b.keys = func(element ui.Element) {
		element.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || !element.Focused() || p.Disabled || lease.err != nil {
				return false
			}
			previous, next := ui.KeyLeft, ui.KeyRight
			if e.resolved.Direction == CarouselRTL {
				previous, next = next, previous
			}
			if e.resolved.Axis == CarouselVertical {
				previous, next = ui.KeyUp, ui.KeyDown
			}
			switch ev.Key {
			case previous:
				b.choose(e.selected - 1)
			case next:
				b.choose(e.selected + 1)
			case ui.KeyHome:
				api.ScrollTo(0, false)
			case ui.KeyEnd:
				api.ScrollTo(len(e.geometry.snaps)-1, false)
			default:
				return false
			}
			return true
		})
	}
	b.keys(root)
	root.ObserveInput(func(event ui.InputEvent) {
		if event.Kind == ui.InputKeyDown && event.Key == ui.KeyTab {
			e.lastTab, e.pendingTab = c.Now(), true
			wake()
		}
	})
	hovers := make(map[ui.Element]bool)
	frame.hovered = func(el ui.Element) bool {
		if in, ok := hovers[el]; ok {
			return in
		}
		if el.Valid() {
			hovers[el] = false
			el.OnHover(func(in bool) { hovers[el] = in; wake() })
		}
		return false
	}
	root.Children(func() {
		carouselWithBuild(c, b, children)
		b.linkNavigation()
	})
	if !b.viewport.Valid() {
		return root.Invalid(p.Count > 0)
	}
	size := b.viewport.Size()
	hidden, active := c.WindowHidden(), c.WindowActive()
	tickTime := ui.NewSignal(time.Time{})
	awaitingWindowLayout := false
	frameTick := ui.OnFrame(func(f ui.Frame) bool {
		if awaitingWindowLayout {
			// Surface dimensions arrive before layout. Let the first layout
			// and its size notification finish before applying media rules.
			c.Post(func() {
				if awaitingWindowLayout && root.Valid() {
					awaitingWindowLayout = false
					request.Update(func(n uint64) uint64 { return n + 1 })
				}
			})
		}
		running := e.scheduler.Active() && !e.hidden && !api.Snapshot().Destroyed
		if running {
			tickTime.Set(f.Now)
		}
		return running
	})
	var cancelTimer func()
	ui.OnCleanup(func() {
		if cancelTimer != nil {
			cancelTimer()
		}
	})
	var deadline time.Time
	frame.schedule = func(next time.Time) {
		if deadline.IsZero() || next.Before(deadline) {
			deadline = next
		}
	}
	type layoutInput struct {
		spacing float32
		items   []carouselBoundItem
		bases   []CarouselBasis
	}
	layout := ui.NewMemo(func() *layoutInput {
		items := b.current
		if b.readItems != nil {
			var ready bool
			items, ready = b.readItems()
			if !ready {
				return nil
			}
		}
		bases := make([]CarouselBasis, len(items))
		for i, item := range items {
			bases[i] = item.basis()
		}
		return &layoutInput{state.readSpacing(), items, bases}
	})
	type input struct {
		layout                *layoutInput
		options               optionInput
		env                   CarouselEnvironment
		viewport              ui.Size
		selected              int
		request               uint64
		tick                  time.Time
		focus, hidden, active bool
	}
	ui.Watch(func() input {
		return input{layout.Get(), boundOptions.Get(), readEnvironment(), size.Get(), selected.Get(), request.Get(), tickTime.Get(), frame.track.FocusWithin(), hidden.Get(), active.Get()}
	}, func(value, previous input) {
		if value.layout == nil {
			return
		}
		if e.ready && !value.hidden && value.viewport == previous.viewport &&
			(value.env.Width != previous.env.Width || value.env.Height != previous.env.Height) {
			awaitingWindowLayout = true
			frameTick.Start()
		}
		if awaitingWindowLayout {
			if value.viewport == previous.viewport && !value.hidden {
				return
			}
			awaitingWindowLayout = false
		}
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		deadline = time.Time{}
		if lease.err != nil {
			root.Invalid(true)
			if value.viewport != (ui.Size{}) {
				lease.reject()
			}
			return
		}
		if api.Snapshot().Destroyed {
			e.scheduler.Stop()
			frameTick.Stop()
			e.pointerEvents = nil
			b.revision.Update(func(n uint64) uint64 { return n + 1 })
			return
		}
		frame.now = c.Now()
		frame.tickTime = time.Time{}
		if value.tick != previous.tick {
			frame.tickTime = value.tick
		}
		frame.contextEnvironment = value.env
		frame.options, frame.optionsError = value.options.patch, pluginError
		if frame.optionsError == nil {
			frame.optionsError = value.options.err
		}
		frame.invalidOptions = frame.optionsError != nil
		frame.previousOptions = e.options
		frame.forceReInit = false
		frame.startIndex = nil
		if e.hidden != value.hidden {
			e.hidden = value.hidden
			e.scheduler.Reset()
			e.lastTick = time.Time{}
		}
		resolved := carouselResolveOptions(e.options, value.env)
		if e.ready && (resolved.Axis != e.resolved.Axis || resolved.Direction != e.resolved.Direction ||
			!carouselMediaEnvironmentSame(e.lastEnvironment, value.env, e.options.Breakpoints) ||
			carouselPluginMediaChanged(e.plugins, e.lastEnvironment, value.env)) {
			frame.forceReInit = true
		}
		e.lastEnvironment = value.env
		b.p.Vertical = resolved.Axis == CarouselVertical
		state.rtl = resolved.Direction == CarouselRTL
		state.extent = panelAxisSize(value.viewport, b.p.Vertical)
		state.spacing, state.bases = value.layout.spacing, value.layout.bases
		b.current = value.layout.items
		b.p.Count = len(b.current)
		e.viewportBox = ui.Rect{W: value.viewport.Width, H: value.viewport.Height}
		state.geometry = carouselMeasure(state.extent, state.spacing, state.bases, CarouselAlignStart, CarouselTrimSnaps, false)
		b.geometry = state.geometry
		*b.selected = value.selected
		api.mu.Lock()
		api.pluginFrame, api.lastNow = frame, frame.now
		api.mu.Unlock()
		frame.finalize(b)
		api.mu.Lock()
		api.pluginFrame = nil
		api.mu.Unlock()
		if e.ready {
			if selected.Peek() == value.selected || selected.Peek() == e.selected {
				selected.Set(e.selected)
			}
			b.p.Vertical = e.resolved.Axis == CarouselVertical
			state.rtl = e.resolved.Direction == CarouselRTL
		}
		b.position = float32(e.offset)
		if !e.resolved.Active {
			b.position = 0
		}
		frame.resolvedDirection(root, e.resolved.Direction)
		root.Invalid(e.lastError != nil)
		b.revision.Update(func(n uint64) uint64 { return n + 1 })
		if e.scheduler.Active() && !e.hidden && !value.env.Reduced && p.Duration >= 0 {
			frameTick.Start()
		} else {
			frameTick.Stop()
		}
		if !deadline.IsZero() {
			cancelTimer = c.After(max(0, deadline.Sub(frame.now)), func() { request.Update(func(n uint64) uint64 { return n + 1 }) })
		}
	})
	return root
}

func (frame *carouselControllerBuild) resolvedDirection(root ui.Element, direction CarouselDirection) {
	if direction == CarouselRTL {
		root.Direction(ui.RightToLeft)
	} else {
		root.Direction(ui.LeftToRight)
	}
}
func carouselMediaEnvironmentSame(a, b CarouselEnvironment, rules []CarouselBreakpoint) bool {
	for _, rule := range rules {
		if rule.When.matches(a) != rule.When.matches(b) {
			return false
		}
	}
	return true
}

func carouselControllerContent(b *carouselCompositionBuild, p CarouselContentProps, children func()) ui.Element {
	c := ui.Current()
	if b.viewport.Valid() {
		panic("display: CarouselContainer accepts one CarouselContent")
	}
	s, frame := b.state, b.controller
	e := frame.engine
	s.readSpacing = func() float32 {
		spacing := float32(16)
		if p.SpacingSource != nil {
			spacing = p.SpacingSource()
		} else if p.Spacing != nil {
			spacing = *p.Spacing
		}
		if !carouselFinite(spacing) || spacing < 0 {
			return 0
		}
		return spacing
	}
	s.spacing = ui.Untrack(s.readSpacing)
	height := b.p.Height
	if !carouselFinite(height) || height < 0 {
		height = 0
	}
	viewport := ui.Box().Key(carouselViewportPart).Style(style.Width(style.Fill), style.MinWidth(0), style.Overflow(style.Clip)).
		Role(ui.RoleGroup).Label("Slides")
	e.root, frame.viewport, b.viewport = viewport, viewport, viewport
	viewport.Style(style.Height(func() style.Length {
		if height > 0 {
			return style.Px(height)
		}
		if b.axis() == style.Vertical {
			return style.Px(240)
		}
		return style.Auto
	}))
	if !b.p.NoDrag && !b.p.Disabled {
		ui.Watch(b.axis, func(axis style.Axis, _ style.Axis) { viewport.DragAxis(axis) })
		viewport.OnPointer(func(ev ui.PointerEvent) {
			if frame.lease.err != nil {
				return
			}
			e.recordPointer(ev, c.Now(), true, nil)
			frame.wake()
		}).OnTouch(func(touch ui.Touch) {
			if frame.lease.err == nil {
				frame.observeTouch(touch, c.Now())
			}
		})
	}
	viewport.ObserveInput(func(ev ui.InputEvent) {
		if frame.lease.err != nil {
			return
		}
		var kind ui.PointerEventKind
		switch ev.Kind {
		case ui.InputPointerDown:
			kind = ui.PointerPress
		case ui.InputPointerUp:
			kind = ui.PointerRelease
			if ev.Canceled {
				kind = ui.PointerCancel
			}
		default:
			return
		}
		px, py := viewport.LocalToWindow(ev.X, ev.Y)
		e.recordPointer(ui.PointerEvent{Kind: kind, Window: ui.Point{X: px, Y: py}, Button: ev.Button,
			Clicks: ev.Clicks, Mods: ev.Mods, Pointer: ev.Pointer}, c.Now(), false, nil)
		frame.wake()
	})
	var track ui.Element
	viewport.Children(func() {
		track = ui.Row().Key(carouselTrackPart).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Direction(b.axis)).
			Style(style.Dynamic(func() style.Attr {
				axis := b.axis()
				spacing := s.spacing
				if axis == style.Vertical {
					return style.Of(style.Height(s.extent+spacing), style.Margin(-spacing, 0, 0, 0), style.Y(b.position))
				}
				width := style.Fill
				if s.extent > 0 {
					width = style.Px(s.extent + spacing)
				}
				offset := b.position
				if e.resolved.Direction == CarouselRTL {
					offset = -offset
				}
				return style.Of(style.Width(width), style.MarginStart(-spacing), style.X(offset), style.When(height > 0, style.Height(height)))
			}))
		e.track, frame.track = track, track
		track.Children(func() {
			b.inContent = true
			defer func() { b.inContent = false }()
			if children != nil {
				children()
			}
		})
	})
	for _, seen := range b.seen {
		if !seen {
			panic("display: CarouselContent must build every declared item exactly once")
		}
	}
	return track
}

func carouselControllerItemVisual(b *carouselCompositionBuild, index int, handle ui.Element) (float32, bool) {
	g, frame := b.geometry, b.controller
	e := frame.engine
	shift := float64(0)
	for i, item := range e.selectedItems {
		if item.canonical == handle {
			shift = e.geometry.shift(i, float64(b.position))
			break
		}
	}
	if index >= len(g.sizes) {
		return 0, false
	}
	start := float64(g.starts[index]-g.spacing+b.position) + shift
	return float32(shift), start < float64(g.viewport)-.01 && start+float64(g.sizes[index]) > .01
}

func (frame *carouselControllerBuild) finalize(b *carouselCompositionBuild) {
	c := ui.Current()
	defer frame.activateActions()
	e, s := frame.engine, b.state
	if frame.api.Snapshot().Destroyed {
		return
	}
	if frame.optionsError != nil {
		e.lastError = frame.optionsError
		e.invalidProps = frame.invalidOptions
		frame.api.recordError(frame.optionsError)
		return
	}
	if e.invalidProps {
		e.invalidProps = false
		e.lastError = nil
		frame.publish("")
	}
	if frame.options != nil && !e.propsSet || frame.options != nil && !carouselOptionsSame(e.lastProps, *frame.options) {
		e.options = carouselMergeOptions(e.options, *frame.options)
		e.lastProps = carouselCloneOptions(*frame.options)
		e.propsSet = true
		frame.forceReInit = true
	}
	resolved := carouselResolveOptions(e.options, frame.contextEnvironment)
	live := s.geometry
	if s.extent <= 0 {
		return
	}
	handles := make([]ui.Element, len(b.current))
	for i, item := range b.current {
		handles[i] = item.handle
	}
	slidesChanged := e.ready && !slices.Equal(handles, e.observedHandles)
	resize := e.ready && carouselTrackedResize(e.observedLayout, e.observedHandles, e.selectedItems, live, handles, 0)
	resizeDefault := e.ready && carouselTrackedResize(e.resizeBaseline, e.resizeBaselineHandles, e.selectedItems, live, handles, .5)
	force := frame.forceReInit || !e.ready
	reason := CarouselEventType("")
	if !force && slidesChanged && resolved.Active && resolved.WatchSlides && (frame.hooks.BeforeSlides == nil || frame.hooks.BeforeSlides(frame.api, CarouselSlidesEvent{Previous: slices.Clone(e.observedHandles), Current: slices.Clone(handles)})) {
		force = true
		reason = CarouselSlidesChanged
	}
	if !force && resize && resolved.Active && resolved.WatchResize && (frame.hooks.BeforeResize == nil || frame.hooks.BeforeResize(frame.api, CarouselResizeEvent{Previous: carouselLayoutRects(e.observedLayout), Current: carouselLayoutRects(live)})) && resizeDefault {
		force = true
		reason = CarouselResize
	}
	e.observedHandles = slices.Clone(handles)
	e.observedLayout = live
	commands := frame.api.takeCommands()
	if !e.ready {
		kept := commands[:0]
		for _, command := range commands {
			if command.kind == carouselCommandConfigure || command.kind == carouselCommandReInit || command.kind == carouselCommandPlugins {
				if command.kind == carouselCommandPlugins {
					e.plugins = slices.Clone(command.plugins)
				}
				e.options = carouselMergeOptions(e.options, command.patch)
			} else {
				kept = append(kept, command)
			}
		}
		commands = kept
		resolved = carouselResolveOptions(e.options, frame.contextEnvironment)
	}
	if force {
		if !frame.reinitialize(b, resolved, reason) {
			e.options = frame.previousOptions
			return
		}
	}
	if e.ready && *b.selected != e.lastControlled {
		frame.scroll(*b.selected, 0, false, c.Now())
		e.lastControlled = *b.selected
	}
	for _, command := range commands {
		switch command.kind {
		case carouselCommandConfigure, carouselCommandReInit, carouselCommandPlugins:
			previousPlugins := e.plugins
			if command.kind == carouselCommandPlugins {
				e.plugins = slices.Clone(command.plugins)
			}
			previousOptions := e.options
			e.options = carouselMergeOptions(e.options, command.patch)
			frame.startIndex = command.patch.StartIndex
			resolved = carouselResolveOptions(e.options, frame.contextEnvironment)
			if !frame.reinitialize(b, resolved, "") {
				e.options = previousOptions
				e.plugins = previousPlugins
				continue
			}
		case carouselCommandAutoplay:
			frame.autoplayCommand(command)
		case carouselCommandNext:
			frame.scroll(e.selected+1, -1, command.jump, c.Now())
		case carouselCommandPrevious:
			frame.scroll(e.selected-1, 1, command.jump, c.Now())
		case carouselCommandTo:
			frame.scroll(command.index, 0, command.jump, c.Now())
		}
	}
	*b.selected = e.selected
	e.lastControlled = e.selected
	frame.updatePlugins(b, true)
	var focused ui.Element
	for i, item := range e.selectedItems {
		if item.canonical.FocusWithin() {
			focused = item.canonical
			if e.resolved.Active && e.resolved.WatchFocus && (focused != e.focusedSlide || e.pendingTab) {
				allowed := frame.hooks.BeforeFocus == nil || frame.hooks.BeforeFocus(frame.api, CarouselFocusEvent{Slide: i, Handle: item.public, ViaTab: e.pendingTab, Time: c.Now()})
				if allowed && e.pendingTab && c.Now().Sub(e.lastTab) <= 10*time.Millisecond {
					group := slices.IndexFunc(e.geometry.registry, func(indices []int) bool { return slices.Contains(indices, i) })
					if group >= 0 {
						frame.publish(CarouselSlideFocusStart)
						frame.scroll(group, 0, true, c.Now())
						frame.publish(CarouselSlideFocus)
					}
				}
			}
			break
		}
	}
	e.focusedSlide = focused
	e.pendingTab = false
	frame.processPointers(b)
	frame.updatePlugins(b, false)
	*b.selected = e.selected
	e.lastControlled = e.selected
	if e.scheduler.Active() && !e.hidden {
		instant := motion.Reduced() || b.p.Duration < 0
		if instant {
			frame.tick(frame.now, true)
		} else if !frame.tickTime.IsZero() {
			frame.tick(frame.tickTime, false)
		}
	}
	frame.updateInView(b)
	frame.publish("")

}

func carouselTrackedResize(baseline carouselGeometry, baselineHandles []ui.Element, selectedItems []carouselSelectedItem, live carouselGeometry, handles []ui.Element, threshold float64) bool {
	changed := func(a, b float32) bool {
		difference := math.Abs(float64(a - b))
		return difference > 0 && difference >= threshold
	}
	if changed(baseline.view, live.view) {
		return true
	}
	for _, item := range selectedItems {
		old := slices.Index(baselineHandles, item.canonical)
		current := slices.Index(handles, item.canonical)
		before, after := float32(0), float32(0)
		if old >= 0 && old < len(baseline.sizes) {
			before = baseline.sizes[old]
		}
		if current >= 0 && current < len(live.sizes) {
			after = live.sizes[current]
		}
		if changed(before, after) {
			return true
		}
	}
	return false
}
func carouselLayoutRects(g carouselGeometry) []ui.Rect {
	out := make([]ui.Rect, len(g.sizes))
	for i, size := range g.sizes {
		out[i] = ui.Rect{X: g.starts[i], W: size}
	}
	return out
}

func (frame *carouselControllerBuild) reinitialize(b *carouselCompositionBuild, options CarouselResolvedOptions, reason CarouselEventType) bool {
	c := ui.Current()
	e := frame.engine
	live := b.state.geometry
	if e.ready {
		start := e.selected
		if frame.startIndex != nil {
			start = *frame.startIndex
		}
		e.options = carouselMergeOptions(e.options, CarouselOptions{StartIndex: &start})
		options = carouselResolveOptions(e.options, frame.contextEnvironment)
	}
	if (options.Axis == CarouselVertical) != b.p.Vertical && e.viewportBox.W > 0 {
		extent := e.viewportBox.W
		if options.Axis == CarouselVertical {
			extent = e.viewportBox.H
		}
		live = carouselMeasure(extent, b.state.spacing, b.state.bases, CarouselAlignStart, CarouselTrimSnaps, false)
	}
	selected := make([]carouselSelectedItem, 0, len(b.current))
	indices := make([]int, 0, len(b.current))
	if options.HasContainer && (options.Container) != frame.track {
		e.lastError = &CarouselOptionError{Field: "Nodes.Container", Code: CarouselForeignNode}
		frame.publish("")
		return false
	}
	if options.HasSlides {
		for _, handle := range options.Slides {
			if handle == (ui.Element{}) || !(handle).Valid() {
				e.lastError = &CarouselOptionError{Field: "Nodes.Slides", Code: CarouselUnresolvedNode}
				frame.publish("")
				return false
			}
			element := (handle)
			index := slices.IndexFunc(b.current, func(item carouselBoundItem) bool { return item.handle == element })
			if index < 0 {
				e.lastError = &CarouselOptionError{Field: "Nodes.Slides", Code: CarouselForeignNode}
				frame.publish("")
				return false
			}
			indices = append(indices, index)
			selected = append(selected, carouselSelectedItem{canonical: b.current[index].handle, public: handle})
		}
	} else {
		for i, item := range b.current {
			indices = append(indices, i)
			selected = append(selected, carouselSelectedItem{canonical: item.handle, public: item.handle})
		}
	}
	var starts, sizes []float64
	for _, index := range indices {
		starts = append(starts, float64(live.starts[index]))
		sizes = append(sizes, float64(live.sizes[index]))
	}
	g, err := carouselMeasureEngine(float64(live.viewport), float64(live.spacing), starts, sizes, indices, options)
	if err != nil {
		e.lastError = err
		frame.publish("")
		return false
	}
	if err := frame.validatePlugins(e.plugins, len(g.snaps), options.Active); err != nil {
		e.lastError = err
		frame.publish("")
		return false
	}
	frame.api.destroyPlugins(frame)
	wasReady := e.ready
	index := e.selected
	if !wasReady {
		index = options.StartIndex
		if *b.selected != 0 && e.options.StartIndex == nil {
			index = *b.selected
		}
	} else {
		index = options.StartIndex
	}
	e.geometry, e.resolved, e.selectedItems = g, options, selected
	e.resolved.Loop = g.loop
	e.observedLayout = live
	e.resizeBaseline = live
	e.resizeBaselineHandles = slices.Clone(e.observedHandles)
	frame.api.acceptOptions(e.options)
	e.selected = g.counter(index)
	e.previous = e.selected
	e.ready, e.initialized, e.lastError = true, true, nil
	e.location = 0
	if len(g.snaps) > 0 {
		e.location = g.snaps[e.selected]
	}
	e.offset, e.previousLocation, e.target = e.location, e.location, e.location
	e.body = carouselphysics.NewBody(e.location, e.resolved.Duration, .68)
	e.scheduler.Stop()
	e.epoch = c.Now()
	e.lastTick = time.Time{}
	e.captured, e.pressed = false, false
	if e.pointerAction != nil {
		e.pointerAction.suppressed = true
		e.pointerAction = nil
	}
	e.pointerKind = ui.PointerMouse
	e.suppressClick, e.preventScroll = false, false
	e.inView, e.notInView = nil, nil
	e.intersections = nil
	*b.selected = e.selected
	e.lastControlled = e.selected
	frame.publish("")
	frame.initPlugins()
	if !wasReady {
		frame.publish(CarouselInit)
	} else {
		frame.publish(CarouselReInit)
	}
	if reason != "" {
		frame.publish(reason)
	}
	return true
}

func (frame *carouselControllerBuild) updateInView(b *carouselCompositionBuild) {
	e := frame.engine
	if !e.ready || !e.resolved.Active {
		return
	}
	var inside, outside []int
	states := make([]carouselIntersection, len(e.selectedItems))
	changed := len(e.intersections) != len(states)
	for i, item := range e.selectedItems {
		index := slices.IndexFunc(b.current, func(candidate carouselBoundItem) bool { return candidate.handle == item.canonical })
		intersects := false
		ratio := float64(0)
		if index >= 0 && index < len(b.state.geometry.sizes) {
			g := b.state.geometry
			start := float64(g.starts[index]-g.spacing) + e.offset + e.geometry.shift(i, e.offset)
			intersects = start <= float64(g.viewport) && start+float64(g.sizes[index]) >= 0
			if g.sizes[index] > 0 {
				ratio = max(0, min(float64(g.viewport), start+float64(g.sizes[index]))-max(0, start)) / float64(g.sizes[index])
			}
		}
		if intersects {
			inside = append(inside, i)
		} else {
			outside = append(outside, i)
		}
		threshold := 0
		for _, value := range e.resolved.InViewThreshold {
			if ratio >= value {
				threshold++
			}
		}
		states[i] = carouselIntersection{intersecting: intersects, threshold: threshold}
		if i < len(e.intersections) && states[i] != e.intersections[i] {
			changed = true
		}
	}
	e.intersections = states
	e.inView, e.notInView = inside, outside
	if changed {
		frame.publish(CarouselSlidesInView)
	}
}
