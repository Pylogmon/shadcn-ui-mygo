package overlay

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Toast preserves MyGo's window-owned queue and fallback renderer. For a
// configurable Sonner queue, keep a ToasterState and pass it to ToasterWith.
func Toast(c *ui.Context, toast ui.Toast) string { return c.AddToast(toast) }
func Toaster(c *ui.Context) ui.Element           { return ToasterWith(c, ToasterProps{}) }

type toastLocalKey struct{}
type toastNativeKey struct{ id string }
type toastAppKey struct{ id uint64 }
type toastPositionKey ToastPosition
type toastFocusReturnKey struct{}
type toastFocusCheckKey struct{}
type toastFocusGuardKey bool

type toastFocusPhase uint8

const (
	toastFocusIdle toastFocusPhase = iota
	toastFocusVisiting
	toastFocusReturning
	toastFocusRemoving
	toastFocusChecking
)

type toastViewportState struct {
	mount                *toastMount
	order                map[*toastEntry]uint64
	sequence             uint64
	native               map[string]*toastEntry
	state                ToasterState
	returnFocus          *ui.Handle
	focusPhase           toastFocusPhase
	focusHandoff         uint64
	focused              bool
	hovered, interacting bool
	pointerFocus         bool
}

// A separate overlay lets MyGo remember the focused native control, even
// when it has no application Handle. Taking it away while focused restores
// its opener without remounting the actual toasts or their contents.
func (s *toastViewportState) buildFocusReturn(c *ui.Context) {
	services := c.Services()
	switch s.focusPhase {
	case toastFocusVisiting, toastFocusReturning:
		ui.Overlay(c, func() {
			marker := ui.Box(c.Key(toastFocusReturnKey{})).Absolute().Size(1, 1).PassThrough().Focusable().TabStop(false).FocusRing(false).AccessHidden(true)
			if s.focusPhase == toastFocusReturning {
				marker.Focus(ui.FocusOptions{PreventScroll: true})
				marker.Draw(func(_ *ui.Painter, _ ui.Rect) {
					s.focusPhase = toastFocusRemoving
					services.Invalidate()
				})
			}
		})
	case toastFocusRemoving:
		// Wait for the layout without the marker to commit. Otherwise a second
		// build pass could check focus before the runtime restores its opener.
		ui.Box(c.Key(toastFocusCheckKey{})).Absolute().Size(1, 1).IgnoreInput(true).AccessHidden(true).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				s.focusPhase = toastFocusChecking
				services.Invalidate()
			})
	case toastFocusChecking:
		s.focusPhase = toastFocusIdle
		if s.returnFocus != nil && !c.Root().FocusWithin() {
			if fallback := c.Resolve(*s.returnFocus); fallback.Valid() && !fallback.IsDisabled() {
				fallback.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
	}
}

func (s *toastViewportState) focusGuard(c *ui.Context, after bool) bool {
	if s.focusPhase != toastFocusVisiting {
		return false
	}
	return ui.Box(c.Key(toastFocusGuardKey(after))).Absolute().Size(0, 0).Focusable().FocusRing(false).AccessHidden(true).Focused()
}

func toastShortcutLayouts(entries []*toastEntry, native bool, limit int) (base, sonner bool) {
	if limit <= 0 {
		return false, false
	}
	sonner = native
	for _, e := range entries {
		if !e.closing.IsZero() || e.pending != toastNone {
			continue
		}
		if e.options.Layout == ToastLayoutBase {
			base = true
		} else {
			sonner = true
		}
	}
	return base, sonner
}

func (s *toastViewportState) Close() error {
	if s.focused && s.focusPhase == toastFocusIdle && s.returnFocus != nil {
		s.returnFocus.Focus()
	}
	return nil
}

type toastRenderEntry struct {
	entry  *toastEntry
	native bool
}

// ToasterWith builds one native overlay, combining legacy native notifications
// and the optional application queue in the same position stacks. Native
// notifications retain MyGo's fixed latest-three enumeration and timer policy.
func ToasterWith(c *ui.Context, props ToasterProps) ui.Element {
	return ui.ToastViewportBase(c, func(viewport ui.Element, native []ui.Toast) {
		local := ui.Local(viewport, toastLocalKey{}, func() toastViewportState {
			return toastViewportState{native: map[string]*toastEntry{}, order: map[*toastEntry]uint64{}, mount: &toastMount{}}
		})
		state := props.State
		if provider := toastViewportProvider(c, state); provider != nil {
			state, props.BaseTimeout = provider.state, &provider.timeout
			provider.hasViewport = true
		}
		if state == nil {
			state = &local.state
		}
		state.attach(local.mount)
		limit := 3
		if props.VisibleToasts != nil {
			limit = max(0, *props.VisibleToasts)
		}
		hasBase, hasSonner := toastShortcutLayouts(state.entries, len(native) > 0, limit)
		label := props.Label
		if label == "" {
			label = "Notifications"
		}
		viewport.Role(ui.RoleRegion).Label(label).Padding(0).Gap(0)
		local.returnFocus = props.ReturnFocus
		viewport.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				local.interacting = true
				local.pointerFocus = true
			}
			if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
				local.interacting = false
			}
			if ev.Kind == ui.InputKeyDown {
				local.pointerFocus = false
			}
		})
		focused := viewport.FocusWithin()
		if !focused {
			local.pointerFocus = false
		}
		state.focusInside = focused
		if local.focused && !focused && local.focusHandoff == 0 {
			state.expanded = false
			if local.focusPhase == toastFocusVisiting {
				// Voluntary Tab or pointer focus elsewhere should stay there.
				local.focusPhase = toastFocusIdle
			} else if local.focusPhase == toastFocusIdle && props.ReturnFocus != nil {
				props.ReturnFocus.Focus(c)
			}
		}
		local.focused = focused
		var focusedBase *toastEntry
		if focused {
			focusedBase = focusedBaseToast(c, state.entries)
		}
		focusedOrder := local.order[focusedBase]
		var basePressed, legacyPressed bool
		if props.Hotkey != nil {
			if hasBase || hasSonner {
				hotkey := *props.Hotkey
				viewport.KeyShortcuts(hotkey.Modifiers, hotkey.Key)
				legacyPressed = c.Shortcut(hotkey.Modifiers, hotkey.Key)
			}
		} else {
			if hasBase {
				viewport.KeyShortcuts(0, ui.KeyF6).Focusable().TabStop(false).FocusRing(false)
				basePressed = c.Shortcut(0, ui.KeyF6) && !c.ShortcutRepeated()
			}
			if hasSonner {
				viewport.KeyShortcuts(ui.Alt, ui.KeyT)
				legacyPressed = c.Shortcut(ui.Alt, ui.KeyT)
			}
		}
		if legacyPressed && !basePressed {
			state.expanded = true
			state.list.Focus(c)
		}
		enterBase := basePressed && !focused
		if enterBase {
			local.focusPhase = toastFocusVisiting
		}
		enterRow := false
		escape := focused && viewport.Shortcut(0, ui.KeyEscape)
		if escape && focusedBase != nil {
			if focusedBase.closing.IsZero() && focusedBase.pending == toastNone && toastBool(focusedBase.options.Dismissible, true) {
				focusedBase.pending = toastDismiss
			}
			escape = false // This key belongs to the focused card.
		}
		if focused && local.focusPhase == toastFocusVisiting {
			onViewport := viewport.Focused()
			back := onViewport && viewport.Shortcut(ui.Shift, ui.KeyTab)
			enterRow = onViewport && viewport.Shortcut(0, ui.KeyTab)
			if basePressed || escape || back || !hasBase {
				state.expanded = false
				local.focusPhase = toastFocusReturning
			}
		} else if focused && (escape || basePressed) {
			state.expanded = false
			if props.ReturnFocus != nil {
				props.ReturnFocus.Focus(c)
			}
		}
		hovered := viewport.Hovered()
		if hovered {
			state.expanded = true
		} else if local.hovered && !local.interacting {
			state.expanded = false
		} else if !focused && !legacyPressed && !enterBase && !local.interacting {
			state.expanded = false
		}
		if local.focusPhase == toastFocusVisiting && (focused || enterBase) {
			state.expanded = true
		}
		local.hovered = hovered
		interacting := local.interacting
		for _, e := range state.entries {
			interacting = interacting || e.swiping
		}
		pause := c.WindowHidden() || state.expanded || interacting
		basePause := pause || focused && !local.pointerFocus
		state.advance(c, props, pause, basePause, true)
		closedBeforeRows := focusedBase != nil && !focusedBase.closing.IsZero()
		position := toastValidPosition(props.Position)
		groups := map[ToastPosition][]toastRenderEntry{}
		present := map[string]bool{}
		liveOrder := map[*toastEntry]bool{}
		register := func(e *toastEntry) {
			liveOrder[e] = true
			if local.order[e] == 0 {
				local.sequence++
				local.order[e] = local.sequence
			}
		}
		// Discover each lane oldest first; subsequent arrivals share one ordering.
		for _, model := range native {
			if e := local.native[model.ID]; e != nil {
				register(e)
			}
		}
		for i := 0; i < len(native); i++ {
			model := native[i]
			present[model.ID] = true
			e := local.native[model.ID]
			if e == nil {
				e = &toastEntry{height: 54}
				local.native[model.ID] = e
			}
			e.model = model
			register(e)
			groups[position] = append(groups[position], toastRenderEntry{e, true})
		}
		for id := range local.native {
			if !present[id] {
				delete(local.native, id)
			}
		}
		// Each lane retains its native order; application entries are newest first.
		for i := 0; i < len(state.entries); i++ {
			e := state.entries[i]
			register(e)
			pos := position
			if e.options.Position != "" {
				pos = toastValidPosition(e.options.Position)
			}
			groups[pos] = append(groups[pos], toastRenderEntry{e, false})
		}
		for e := range local.order {
			if !liveOrder[e] {
				delete(local.order, e)
			}
		}
		for pos, entries := range groups {
			sort.SliceStable(entries, func(i, j int) bool { return local.order[entries[i].entry] > local.order[entries[j].entry] })
			groups[pos] = entries
		}
		w, _ := c.Size()
		first := true
		var firstRow ui.Element
		var firstRowOrder uint64
		var firstRowBase bool
		firstGuard := local.focusGuard(c, false)
		for _, pos := range []ToastPosition{ToastTopLeft, ToastTopCenter, ToastTopRight, ToastBottomLeft, ToastBottomCenter, ToastBottomRight} {
			entries := groups[pos]
			if len(entries) == 0 {
				continue
			}
			base := true
			for _, item := range entries {
				base = base && item.entry.options.Layout == ToastLayoutBase
			}
			width, gap, offset := toastStackMetrics(w, props, base)
			expanded := props.Expand || state.expanded
			rows, frontHeight, total := toastStackRows(entries, limit, gap, expanded, base)
			top := strings.HasPrefix(string(pos), "top")
			list := ui.Box(c.Key(toastPositionKey(pos))).Absolute().Width(width).Height(total).PassThrough().Role(ui.RoleList).Label("Notifications")
			if first {
				list.Bind(&state.list).Focusable().TabStop(false)
				first = false
			}
			if top {
				list.Top(offset.Top)
			} else {
				list.Bottom(offset.Bottom)
			}
			if strings.HasSuffix(string(pos), "left") {
				list.Left(offset.Left)
			} else if strings.HasSuffix(string(pos), "center") || base && w < 640 && pos == ToastBottomRight {
				list.LeftPercent(50).TranslatePercent(-50, 0)
			} else {
				list.Right(offset.Right)
			}
			list.Children(func() {
				for index := range entries {
					i := len(entries) - 1 - index
					if local.focusPhase == toastFocusVisiting {
						// The explicit ZIndex preserves the visual stack during Base keyboard navigation.
						i = index
					}
					item := entries[i]
					e := item.entry
					row := rows[i]
					isBase := e.options.Layout == ToastLayoutBase
					var root ui.Element
					var parts ui.ToastParts
					if item.native {
						parts = ui.ToastBase(c, e.model)
						root = parts.Root
					} else {
						name := e.model.Title
						if name == "" {
							name = e.model.Description
						}
						root = ui.Box(c.Key(toastAppKey{e.key})).Role(ui.RoleListItem).Label(name).Focusable().TabStop(true).Bind(&e.handle)
					}
					root.Absolute().Left(0).Right(0).ZIndex(len(entries) - i)
					hidden := row.limited
					inert := hidden || !e.closing.IsZero()
					root.AccessHidden(inert).IgnoreInput(inert).Disabled(inert).DimDisabled(false).TabStop(!inert)
					if enterRow && !inert {
						order := local.order[e]
						if !firstRow.Valid() || isBase && !firstRowBase || isBase == firstRowBase && order > firstRowOrder {
							firstRow, firstRowOrder, firstRowBase = root, order, isBase
						}
					}
					if isBase {
						keyboardVisit := local.focusPhase == toastFocusVisiting && !local.pointerFocus
						toastStyle(c, root, e, props, false, parts, row.back, keyboardVisit)
						wasSwiping := e.swiping
						toastSwipe(c, root, e, props, pos)
						if wasSwiping && !e.swiping && local.interacting {
							// The release can land beyond the viewport's input observer.
							local.interacting = false
							if !hovered && local.focusPhase != toastFocusVisiting {
								state.expanded = false
							}
							c.Invalidate()
						}
						pose, height := placeBaseToast(c, root, e, row, top, frontHeight)
						if expanded && !inert && row.index > 0 && gap > 0 {
							baseToastHoverBridge(c, e.key, gap, height, top, pose, func() { local.interacting = false })
						}
						continue
					}
					if top {
						root.Top(row.distance).TransformOrigin(.5, 0)
					} else {
						root.Bottom(row.distance).TransformOrigin(.5, 1)
					}
					if hidden {
						root.Opacity(0)
					}
					if row.back {
						scale := max(.05, 1-float32(i)*.05)
						root.Height(frontHeight).Scale(scale, scale)
					}
					exitY := float32(0)
					if !e.closing.IsZero() {
						age := c.Now().Sub(e.closing)
						// Sonner removes at 200ms even though normal CSS transitions
						// last 400ms. Collapsed back rows use opacity200/transform500.
						duration := 400 * time.Millisecond
						alphaDuration := duration
						if row.back {
							duration = 500 * time.Millisecond
							alphaDuration = 200 * time.Millisecond
						}
						ease := ui.CubicBezier(.25, .1, .25, 1)
						if e.swipeExit {
							duration = 200 * time.Millisecond
							alphaDuration = duration
							ease = ui.CubicBezier(0, 0, .58, 1)
						}
						travel := ease(min(1, float32(age)/float32(duration)))
						opacity := 1 - ease(min(1, float32(age)/float32(alphaDuration)))
						if motion.Reduced(c) {
							travel = 1
							opacity = 0
						} else {
							c.After(time.Second / 60)
						}
						root.Opacity(opacity)
						if !e.swipeExit {
							exitY = e.height * travel
							if row.back {
								exitY = e.height * .4 * travel
							} else if top {
								exitY = -exitY
							}
						}
					}
					toastStyle(c, root, e, props, item.native, parts, row.back, false)
					if !item.native {
						toastSwipe(c, root, e, props, pos)
						root.Translate(e.drag.X, e.drag.Y+exitY)
					}
					services := c.Services()
					root.Draw(func(_ *ui.Painter, r ui.Rect) {
						if (expanded || i == 0) && r.H > 0 && math.Abs(float64(e.height-r.H)) > .1 {
							e.height = r.H
							services.Invalidate()
						}
					})
					if !motion.Reduced(c) {
						y := float32(100)
						if top {
							y = -100
						}
						root.Transition(ui.ElementTransition{Duration: 400 * time.Millisecond, ExitDuration: 200 * time.Millisecond, Ease: ui.CubicBezier(.25, .1, .25, 1), Enter: &ui.Motion{YPercent: y}})
					}
				}
			})
		}
		lastGuard := local.focusGuard(c, true)
		// Flush dismissals generated by this frame's actual native button events.
		state.advance(c, props, pause, basePause, true)
		closedOrder := uint64(0)
		if focusedBase != nil && !focusedBase.closing.IsZero() && !local.pointerFocus {
			closedOrder = focusedOrder
		}
		if local.focusPhase == toastFocusVisiting || closedOrder != 0 || local.focusHandoff != 0 {
			liveBase, _ := toastShortcutLayouts(state.entries, false, limit)
			if local.focusPhase == toastFocusVisiting && (!liveBase || firstGuard || lastGuard) {
				state.expanded, enterBase = false, false
				local.focusPhase = toastFocusReturning
			}
			if local.focusPhase == toastFocusVisiting || local.focusPhase == toastFocusIdle {
				local.moveClosedBaseFocus(c, state, closedOrder, liveBase && !closedBeforeRows)
			} else {
				local.focusHandoff = 0
			}
		}
		local.buildFocusReturn(c)
		if enterBase {
			viewport.Focus(ui.FocusOptions{PreventScroll: true})
		}
		if firstRow.Valid() && local.focusPhase == toastFocusVisiting {
			firstRow.Focus(ui.FocusOptions{PreventScroll: true})
			c.Invalidate() // Repaint the card now that the keyboard focus has moved.
		}
		state.announceAlerts(c)
	})
}

func toastStackMetrics(windowWidth float32, props ToasterProps, base bool) (width, gap float32, offset ToastInsets) {
	offset = ToastInsets{24, 24, 24, 24}
	width, gap = 356, 14
	mobile := windowWidth <= 600
	if base {
		offset = ToastInsets{16, 16, 16, 16}
		width, gap = 384, 12
		mobile = windowWidth < 640
	}
	if props.Offset != nil {
		offset = *props.Offset
	}
	if mobile {
		if !base {
			offset = ToastInsets{16, 16, 16, 16}
		}
		if props.MobileOffset != nil {
			offset = *props.MobileOffset
		}
	}
	offset = toastSafeInsets(offset)
	if toastFinite(props.Width) && props.Width > 0 {
		width = props.Width
	}
	available := max(float32(1), windowWidth-offset.Left-offset.Right)
	width = min(available, width)
	if mobile && !base {
		width = available
	}
	if props.Gap != nil && toastFinite(*props.Gap) && *props.Gap >= 0 {
		gap = *props.Gap
	}
	return width, gap, offset
}

func toastStyle(c *ui.Context, root ui.Element, e *toastEntry, props ToasterProps, native bool, parts ui.ToastParts, back, keyboardVisit bool) {
	t := theme.TokensOf(c)
	bg, fg, border, desc := toastColors(t, e, props)
	family := c.Theme().Font
	if family == "" {
		family = "system-ui"
	}
	base := e.options.Layout == ToastLayoutBase
	if e.options.Unstyled {
		root.Font(family).Children(func() {
			if base {
				body := ui.Column(c).Shrink(0)
				body.Children(func() { toastUnstyledBody(c, e) })
				measureBaseToast(c, body, e, 0)
			} else {
				toastUnstyledBody(c, e)
			}
		})
		return
	}
	fontSize, gap, textGap := float32(13), float32(6), float32(2)
	titleLine, descLine := float32(1.5), float32(1.4)
	if base {
		fontSize, gap, textGap = theme.ControlFontSize(c, 14, 0), 12, 4
		titleLine, descLine = 20.0/14, 20.0/14
		desc = t.MutedForeground
	}
	showClose := toastBool(e.options.CloseButton, base || props.CloseButton) && (base || e.model.Type != "loading" && !back)
	root.Radius(toastCornerRadius(t)).Border(1, border).Background(bg).TextColor(fg).Font(family).FontSize(fontSize).LineHeight(titleLine)
	if base {
		shadow := ui.RGBA(0, 0, 0, .1)
		root.Column().FocusRing(false).Shadow(0, 10, 15, -3, shadow).Shadow(0, 4, 6, -4, shadow)
		if !root.IsDisabled() && (root.FocusVisible() || keyboardVisit && root.Focused()) {
			root.BorderColor(t.Ring).Shadow(0, 0, 0, 3, t.Ring.Alpha(.5))
		}
	} else {
		root.Row().AlignItems(ui.Center).Gap(gap).Padding(16).
			FocusRingColor(ui.RGBA(0, 0, 0, .2)).FocusRingOffset(0).Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, .1))
	}
	root.Children(func() {
		content := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(gap)
		if base {
			content.Shrink(0).Padding(16)
			content.Opacity(content.AnimateWith(baseToastContentOpacity, baseToastAlpha(back), 250*time.Millisecond, baseToastEase))
			measureBaseToast(c, content, e, 2) // One DIP for each root border.
		} else {
			content.Grow(1)
		}
		if back {
			if base {
				content.Disabled(true).DimDisabled(false)
			} else {
				content.Opacity(0)
			}
			content.IgnoreInput(true).AccessHidden(true)
		}
		content.Children(func() {
			icon := toastIcon(e, props)
			if !e.options.HideIcon && (icon != nil || e.model.Type == "loading") {
				box := ui.Box(c).Size(16, 16).Shrink(0).Center()
				if !base {
					box.MarginStart(-3).MarginEnd(4)
				}
				box.Children(func() {
					if icon != nil {
						image := ui.Icon(c, icon).Size(16, 16).AccessHidden(true)
						if !base {
							image.MarginStart(-1)
						} else if e.model.Type == "error" {
							image.TextColor(t.Destructive)
						}
					} else {
						indicator.Spinner(c, indicator.Props{Size: 16, Decorative: true})
					}
				})
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(textGap).Children(func() {
				if e.options.Content != nil {
					e.options.Content(c)
				} else {
					if e.model.Title != "" {
						ui.Text(c, e.model.Title).FontSize(fontSize).FontWeight(500).LineHeight(titleLine)
					}
					if e.model.Description != "" {
						ui.Text(c, e.model.Description).FontSize(fontSize).FontWeight(400).LineHeight(descLine).TextColor(desc)
					}
				}
			})
			dismissible := toastBool(e.options.Dismissible, true)
			if e.options.Cancel != "" {
				b := toastActionButton(c, ui.ButtonBase(c), e.options.Cancel, fg, ui.RGBA(0, 0, 0, .08))
				if t.Dark {
					b.Background(ui.RGBA(255, 255, 255, .3))
				}
				b.Disabled(!dismissible).DimDisabled(false)
				if b.Clicked() && dismissible {
					if e.options.OnCancel != nil {
						e.options.OnCancel()
					}
					if native {
						c.CloseToast(e.model.ID)
					} else {
						e.pending = toastCancel
						c.Invalidate()
					}
				}
			}
			if e.model.Action != "" {
				var b ui.Element
				if native {
					b = parts.ActionButton()
				} else {
					b = ui.ButtonBase(c)
				}
				if base {
					control.StyleButton(c, b, e.model.Action, control.ButtonProps{Label: e.model.Action, Variant: control.Outline, Size: control.Small}).Shrink(0)
				} else {
					toastActionButton(c, b, e.model.Action, bg, fg)
				}
				if !native && b.Clicked() {
					model, options := e.model, e.options
					event := ToastActionEvent{Toast: model}
					if model.OnAction != nil {
						model.OnAction()
					}
					if options.Action != nil {
						options.Action(&event)
					}
					if !event.prevented {
						e.pending = toastAction
						c.Invalidate()
					}
				}
			}
			if base && showClose {
				toastCloseButton(c, e, props, native, parts, bg, fg, border)
			}
		})
		if !base && showClose {
			toastCloseButton(c, e, props, native, parts, bg, fg, border)
		}
	})
}

func toastUnstyledBody(c *ui.Context, e *toastEntry) {
	if e.options.Content != nil {
		e.options.Content(c)
		return
	}
	ui.Text(c, e.model.Title)
	if e.model.Description != "" {
		ui.Text(c, e.model.Description)
	}
}

func toastCloseButton(c *ui.Context, e *toastEntry, props ToasterProps, native bool, parts ui.ToastParts, bg, fg, border ui.Color) {
	t := theme.TokensOf(c)
	var close ui.Element
	if native {
		close = parts.CloseButton()
	} else {
		close = ui.ButtonBase(c)
	}
	label := props.CloseLabel
	if label == "" {
		label = "Close toast"
	}
	dismissible := toastBool(e.options.Dismissible, true)
	icon := props.Icons.Close
	if icon == nil {
		icon = toastCloseIcon
	}
	var expandedTarget ui.Element
	if e.options.Layout == ToastLayoutBase {
		control.StyleButton(c, close, "", control.ButtonProps{Label: label, Variant: control.Ghost, Size: control.IconSmall, Icon: icon, Disabled: !dismissible}).Shrink(0)
		close.TextColor(t.MutedForeground)
		if !close.IsDisabled() && close.Hovered() {
			close.TextColor(t.Foreground)
		}
		if !native && dismissible {
			close.Children(func() {
				const slop = 8
				expandedTarget = ui.Box(c).Absolute().Left(-slop).Right(-slop).Top(-slop).Bottom(-slop).
					AccessHidden(true).Cursor(ui.CursorPointer).HitTest(func(x, y float32, r ui.Rect) bool {
					button := ui.Rect{X: r.X + slop, Y: r.Y + slop, W: r.W - 2*slop, H: r.H - 2*slop}
					return !button.Contains(x, y)
				})
			})
		}
	} else {
		close.Label(label).FocusRingColor(ui.RGBA(0, 0, 0, .2)).FocusRingOffset(0).Center().Disabled(!dismissible).DimDisabled(false)
		closeFg, closeBorder := fg, border
		rich := toastBool(e.options.RichColors, props.RichColors) && (e.model.Type == "success" || e.model.Type == "info" || e.model.Type == "warning" || e.model.Type == "error")
		if !t.Dark && !rich {
			closeFg = ui.RGB(23, 23, 23)
			closeBorder = ui.RGB(237, 237, 237)
		}
		close.Absolute().Top(-7).Start(-7).Size(20, 20).Radius(10).Border(1, closeBorder).Background(bg).TextColor(closeFg)
		if close.Hovered() {
			close.Background(ui.RGB(248, 248, 248)).Border(1, ui.RGB(232, 232, 232))
			if t.Dark {
				close.Background(ui.RGB(31, 31, 31)).Border(1, ui.RGB(64, 64, 64))
			}
		}
		close.Children(func() { ui.Icon(c, icon).Size(12, 12).AccessHidden(true) })
	}
	if !native && (close.Clicked() || expandedTarget.Clicked()) {
		e.pending = toastDismiss
		c.Invalidate()
	}
}
func toastActionButton(c *ui.Context, b ui.Element, label string, fg, bg ui.Color) ui.Element {
	b.Label(label).Height(24).PaddingX(8).Radius(4).Shrink(0).Center().Background(bg).TextColor(fg).FontSize(12).FontWeight(500)
	if b.FocusVisible() {
		b.FocusRing(true).FocusRingColor(ui.RGBA(0, 0, 0, .4)).FocusRingOffset(0)
	}
	return b.Children(func() { ui.Text(c, label) })
}
func toastIcon(e *toastEntry, p ToasterProps) *ui.SVG {
	if e.options.Icon != nil {
		return e.options.Icon
	}
	switch e.model.Type {
	case "success":
		if p.Icons.Success != nil {
			return p.Icons.Success
		}
		return toastSuccessIcon
	case "info":
		if p.Icons.Info != nil {
			return p.Icons.Info
		}
		return toastInfoIcon
	case "warning":
		if p.Icons.Warning != nil {
			return p.Icons.Warning
		}
		return toastWarningIcon
	case "error":
		if p.Icons.Error != nil {
			return p.Icons.Error
		}
		return toastErrorIcon
	case "loading":
		return p.Icons.Loading
	}
	return nil
}
func toastColors(t *theme.Tokens, e *toastEntry, p ToasterProps) (bg, fg, border, desc ui.Color) {
	bg, fg, border = t.Popover, t.PopoverForeground, t.Border
	desc = ui.RGB(63, 63, 63)
	if t.Dark {
		desc = ui.RGB(232, 232, 232)
	}
	if p.Invert || e.options.Invert {
		if t.Dark {
			bg = ui.RGB(255, 255, 255)
			fg = ui.RGB(23, 23, 23)
			border = ui.RGB(242, 242, 242)
		} else {
			bg = ui.RGB(0, 0, 0)
			fg = ui.RGB(252, 252, 252)
			border = ui.RGB(51, 51, 51)
		}
	}
	if toastBool(e.options.RichColors, p.RichColors) {
		var palette [3][3]float64
		ok := true
		if t.Dark {
			switch e.model.Type {
			case "success":
				palette = [3][3]float64{{150, 100, 6}, {147, 100, 12}, {150, 86, 65}}
			case "info":
				palette = [3][3]float64{{215, 100, 6}, {223, 43, 17}, {216, 87, 65}}
			case "warning":
				palette = [3][3]float64{{64, 100, 6}, {60, 100, 9}, {46, 87, 65}}
			case "error":
				palette = [3][3]float64{{358, 76, 10}, {357, 89, 16}, {358, 100, 81}}
			default:
				ok = false
			}
		} else {
			switch e.model.Type {
			case "success":
				palette = [3][3]float64{{143, 85, 96}, {145, 92, 87}, {140, 100, 27}}
			case "info":
				palette = [3][3]float64{{208, 100, 97}, {221, 91, 93}, {210, 92, 45}}
			case "warning":
				palette = [3][3]float64{{49, 100, 97}, {49, 91, 84}, {31, 92, 45}}
			case "error":
				palette = [3][3]float64{{359, 100, 97}, {359, 100, 94}, {360, 100, 45}}
			default:
				ok = false
			}
		}
		if ok {
			bg = toastHSL(palette[0])
			border = toastHSL(palette[1])
			fg = toastHSL(palette[2])
			desc = fg
		}
	}
	return
}
func toastHSL(v [3]float64) ui.Color {
	h, s, l := v[0]/60, v[1]/100, v[2]/100
	a := s * math.Min(l, 1-l)
	channel := func(n float64) uint8 {
		k := math.Mod(n+h*2, 12)
		return uint8(math.Round(255 * (l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1)))))
	}
	return ui.RGB(channel(0), channel(8), channel(4))
}
func toastFinite(n float32) bool { return !math.IsNaN(float64(n)) && !math.IsInf(float64(n), 0) }
func toastSafeInsets(v ToastInsets) ToastInsets {
	fields := []*float32{&v.Top, &v.Right, &v.Bottom, &v.Left}
	for _, p := range fields {
		if !toastFinite(*p) || *p < 0 {
			*p = 0
		}
	}
	return v
}
