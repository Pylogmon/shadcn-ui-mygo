package conversation

import (
	"cmp"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func MessageScrollerProvider(state *MessageScrollerState, p MessageScrollerProviderProps, content func()) {
	if state == nil {
		panic("conversation: MessageScrollerProvider requires caller-owned state")
	}
	c := ui.Current()
	state.ctx = c
	state.providerMount++
	mount := state.providerMount
	if state.Scroll == nil {
		state.Scroll = ui.NewScrollState()
	}
	if state.changed == nil {
		state.changed = ui.NewSignal(uint64(0))
	}
	if p.AutoScrollSource != nil {
		p.AutoScroll = ui.Untrack(p.AutoScrollSource)
	}
	state.autoChanged = state.initialized && state.props.AutoScroll != p.AutoScroll
	state.props = p
	state.now = c.Now()
	state.invalid = false
	for _, v := range []*float32{p.ScrollMargin, p.ScrollPreviousItemPeek, p.ScrollEdgeThreshold} {
		if v != nil && !scrollerFinite(*v) {
			state.invalid = true
		}
	}
	position := p.DefaultScrollPosition
	if p.DefaultScrollPositionSource != nil {
		position = ui.Untrack(p.DefaultScrollPositionSource)
	}
	position, badPosition := normalizeScrollerPosition(position)
	state.invalid = state.invalid || badPosition
	if !state.initialized {
		state.initialized = true
		state.pending = position != MessageScrollerStart && !state.defaultApplied
		state.mode = MessageScrollerFree
		if p.AutoScroll {
			state.mode = MessageScrollerFollowing
		}
		state.handled = make(map[*messageScrollerItem]bool)
	} else if position != state.defaultPosition {
		state.defaultApplied = false
	}
	state.defaultPosition = position
	if p.DefaultScrollPositionSource != nil {
		ui.Watch(p.DefaultScrollPositionSource, func(value, _ MessageScrollerPosition) {
			position, _ := normalizeScrollerPosition(value)
			if state.defaultPosition != position {
				state.defaultPosition = position
				state.defaultApplied = false
				state.schedule()
			}
		})
	}
	if p.AutoScrollSource != nil {
		ui.Watch(p.AutoScrollSource, func(auto, _ bool) {
			if state.props.AutoScroll != auto {
				state.autoChanged = true
				state.props.AutoScroll = auto
				state.schedule()
			}
		})
	}
	ui.OnCleanup(func() {
		if state.providerMount != mount {
			return
		}
		if state.autoTimer != nil {
			state.autoTimer()
			state.autoTimer = nil
		}
		if state.measureTimer != nil {
			state.measureTimer()
			state.measureTimer = nil
		}
		state.ctx = nil
	})
	if content != nil {
		content()
	}
}

func normalizeScrollerPosition(position MessageScrollerPosition) (MessageScrollerPosition, bool) {
	switch position {
	case MessageScrollerStart, MessageScrollerEnd, MessageScrollerLastAnchor:
		return position, false
	case "":
		return MessageScrollerEnd, false
	default:
		return MessageScrollerEnd, true
	}
}

func MessageScrollerWith(state *MessageScrollerState, p MessageScrollerProviderProps, content func()) ui.Element {
	var root ui.Element
	MessageScrollerProvider(state, p, func() { root = MessageScrollerRoot(state, content) })
	return root
}

func MessageScrollerRoot(state *MessageScrollerState, content func()) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Invalid(state.invalid)
	state.root = root
	state.mounted = true
	ui.OnCleanup(func() {
		if state.root == root {
			state.root = ui.Element{}
			state.mounted = false
			state.request, state.move, state.smoothTarget = nil, nil, nil
		}
	})
	return root.Children(content)
}

func (s *MessageScrollerState) track() {
	if s.changed != nil {
		_ = s.changed.Get()
	}
}

func (s *MessageScrollerState) schedule() {
	if s.ctx == nil || !s.viewportMounted || s.measureTimer != nil {
		return
	}
	s.measureTimer = s.ctx.After(0, func() {
		s.measureTimer = nil
		if s.viewport.Valid() {
			s.measure()
		}
	})
}

func (s *MessageScrollerState) measure() {
	if s.itemLayoutPending {
		return
	}
	s.now = s.ctx.Now()
	box := s.viewport.LayoutBounds()
	s.width, s.height = box.W, box.H
	s.content = s.contentRoot.LayoutBounds()
	for _, item := range s.items {
		bounds := item.element.LayoutBounds()
		item.top, item.height = bounds.Y-s.content.Y, bounds.H
		item.measured = bounds.W > 0
		if !item.measured && s.content.W > 0 && item.element.Valid() {
			width, height := item.element.MeasureWithin(s.content.W, 1e30)
			item.height, item.measured = height, width > 0
		}
	}
	slices.SortStableFunc(s.items, func(a, b *messageScrollerItem) int { return cmp.Compare(a.top, b.top) })
	if s.contentRoot.Valid() {
		s.reconcile()
	} else if req := s.request; req != nil && req.edge != "" {
		s.contentBottom = s.Scroll.MaxY() + s.height
		s.edge(req.edge, req.options.Smooth)
		s.request = nil
	}
	if s.move != nil {
		target, smooth := *s.move, s.moveSmooth
		s.move = nil
		if smooth && !motion.ReducedIn(s.ctx) {
			s.Scroll.ScrollTo(s.Scroll.X(), target, ui.Smooth)
			s.smoothTarget = &target
		} else {
			s.Scroll.ScrollTo(s.Scroll.X(), target)
			s.smoothTarget = nil
		}
	} else if !s.Scroll.Scrolling() {
		s.smoothTarget = nil
	}
	s.changed.Update(func(v uint64) uint64 { return v + 1 })
}

func MessageScrollerViewport(state *MessageScrollerState, p MessageScrollerViewportProps, content func()) ui.Element {
	c := ui.Current()
	state.viewportMounted = true
	label := p.Label
	if label == "" {
		label = "Messages"
	}
	state.preserve = p.PreserveScrollOnPrepend == nil || *p.PreserveScrollOnPrepend
	viewport := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
		TrackScroll(state.Scroll).Role(ui.RoleRegion).Label(label).Focusable().FocusRing(false)
	state.viewport = viewport
	viewport.Style(s.When(state.Pending, s.Opacity(0))).IgnoreInput(state.Pending).AccessHidden(state.Pending)
	touches := 0
	viewport.OnTouch(func(touch ui.Touch) {
		switch touch.Phase {
		case ui.TouchBegan:
			touches++
		case ui.TouchMoved:
			state.userIntent()
		case ui.TouchEnded, ui.TouchCanceled:
			touches = max(0, touches-1)
		}
	}).ObserveInput(func(event ui.InputEvent) {
		if event.Kind == ui.InputPointerDown && event.Button == 0 && event.Pointer != ui.PointerTouch && touches == 0 {
			state.userIntent()
		}
	}).
		OnKey(func(event ui.KeyEvent) bool {
			if messageScrollerScrollKey(event.Key) {
				state.userIntent()
			}
			return false
		}).
		OnScroll(func(event ui.ScrollEvent) bool {
			state.userIntent()
			return p.ContainScrollAtEdges && (event.DY < 0 && state.Scroll.Y() <= 0 || event.DY > 0 && state.Scroll.Y() >= state.Scroll.MaxY())
		})
	size := viewport.Size()
	fade := ui.CubicBezier(.42, 0, .58, 1)
	ui.Watch(func() [3]float32 {
		return [3]float32{size.Get().Height, state.Scroll.Y(), state.Scroll.MaxY()}
	}, func(v, _ [3]float32) {
		if v[0] > 0 && v[2] > 0 {
			fraction := min(float32(.12), 40/v[0]) * fade(min(1, max(0, (v[2]-v[1])/96)))
			viewport.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: s.RGB(0, 0, 0), At: 0}, {Color: s.RGB(0, 0, 0), At: 1 - fraction}, {Color: s.Transparent, At: 1},
			}}})
		} else {
			viewport.Mask()
		}
		if v[0] > 0 && state.viewport == viewport {
			if state.contentRoot.LayoutBounds().W > 0 {
				state.itemLayoutPending = false
			}
			state.measure()
		} else {
			state.schedule()
		}
	})
	ui.OnCleanup(func() {
		if state.viewport != viewport {
			return
		}
		state.stopScrollAnimation()
		state.viewportMounted = false
		state.viewport = ui.Element{}
		state.scrollable = MessageScrollerScrollable{}
		state.request, state.move, state.smoothTarget = nil, nil, nil
		state.changed.Update(func(n uint64) uint64 { return n + 1 })
		if state.measureTimer != nil {
			state.measureTimer()
			state.measureTimer = nil
		}
	})
	ui.Watch(func() bool { return motion.ReducedIn(c) }, func(reduced, _ bool) {
		if reduced && state.smoothTarget != nil {
			viewport.ScrollTo(state.Scroll.X(), *state.smoothTarget)
			state.smoothTarget = nil
			state.schedule()
		}
	})
	return viewport.Children(content)
}

func MessageScrollerContent(state *MessageScrollerState, p MessageScrollerContentProps, content func()) ui.Element {
	valid := scrollerFinite(p.PaddingStart) && scrollerFinite(p.PaddingEnd) && (p.Gap == nil || scrollerFinite(*p.Gap))
	state.paddingStart, state.paddingEnd = attachmentGroupPadding(p.PaddingStart), attachmentGroupPadding(p.PaddingEnd)
	initial := ui.Untrack(theme.TokensOf)
	tokens := theme.TokensSource()
	gap := func() float32 {
		t := initial
		if tokens != nil {
			t = tokens()
		}
		return max(0, scrollerValue(p.Gap, messageStyleOf(t.Style).scrollGap))
	}
	state.gap = ui.Untrack(gap)
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(s.Percent(100)), s.NoShrink(true),
		s.Gap(gap), s.Padding(state.paddingStart, 0, state.paddingEnd, 0)).Role(ui.RoleLog).Invalid(!valid)
	state.contentRoot = root
	if tokens != nil && p.Gap == nil {
		ui.Watch(gap, func(next, _ float32) {
			if next != state.gap {
				state.captureRestylePosition()
				state.gap = next
				state.itemLayoutPending = true
				state.schedule()
			}
		})
	}
	if p.Label != "" {
		root.Label(p.Label)
	}
	ui.OnCleanup(func() {
		if state.contentRoot != root {
			return
		}
		state.stopScrollAnimation()
		state.contentRoot = ui.Element{}
		state.rows = nil
		state.scrollable = MessageScrollerScrollable{}
		state.request, state.move, state.smoothTarget = nil, nil, nil
		state.schedule()
	})
	ui.Watch(root.Size().Get, func(_, _ ui.Size) { state.schedule() })
	// A paint after keyed rows move also detects reordering at a fixed size.
	root.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if state.itemLayoutPending {
			state.itemLayoutPending = false
			state.schedule()
			return
		}
		box := root.LayoutBounds()
		for _, item := range state.items {
			r := item.element.LayoutBounds()
			if !item.measured || r.Y-box.Y != item.top || r.W > 0 && r.H != item.height {
				state.schedule()
				return
			}
		}
	})
	return root.Children(func() {
		if content != nil {
			content()
		}
		ui.Show(func() bool { return state.TailSpace() > 0 }, func() {
			ui.Box().Style(s.Height(state.TailSpace), s.MarginTop(func() float32 { return -gap() }), s.NoShrink(true)).AccessHidden(true).IgnoreInput(true)
		})
	})
}

func MessageScrollerItem(state *MessageScrollerState, p MessageScrollerItemProps, content func()) ui.Element {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
	if p.Key != nil {
		root.Key(p.Key)
	} else if p.ID != "" {
		root.Key(p.ID)
	}
	item := &messageScrollerItem{id: p.ID, anchor: p.ScrollAnchor, element: root}
	state.items = append(state.items, item)
	state.itemLayoutPending = true
	ui.OnCleanup(func() {
		state.items = slices.DeleteFunc(state.items, func(it *messageScrollerItem) bool { return it == item })
		state.itemLayoutPending = state.contentRoot.Valid()
		state.schedule()
	})
	ui.Watch(root.Size().Get, func(size, _ ui.Size) {
		if size.Width > 0 {
			state.schedule()
		}
	})
	return root.Children(content)
}

func messageScrollerScrollKey(key ui.Key) bool {
	switch key {
	case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeySpace:
		return true
	}
	return false
}

func scrollerFinite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
