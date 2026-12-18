package overlay

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Toast preserves MyGo's window-owned queue and fallback renderer. For a
// configurable Sonner queue, keep a ToasterState and pass it to ToasterWith.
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
func toastColors(t *theme.Tokens, e *toastEntry, p ToasterProps) (bg, fg, border, desc style.Color) {
	bg, fg, border = t.Popover, t.PopoverForeground, t.Border
	desc = style.RGB(63, 63, 63)
	if t.Dark {
		desc = style.RGB(232, 232, 232)
	}
	if p.Invert || e.options.Invert {
		if t.Dark {
			bg = style.RGB(255, 255, 255)
			fg = style.RGB(23, 23, 23)
			border = style.RGB(242, 242, 242)
		} else {
			bg = style.RGB(0, 0, 0)
			fg = style.RGB(252, 252, 252)
			border = style.RGB(51, 51, 51)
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
func toastHSL(v [3]float64) style.Color {
	h, s, l := v[0]/60, v[1]/100, v[2]/100
	a := s * math.Min(l, 1-l)
	channel := func(n float64) uint8 {
		k := math.Mod(n+h*2, 12)
		return uint8(math.Round(255 * (l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1)))))
	}
	return style.RGB(channel(0), channel(8), channel(4))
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

func Toast(toast ui.Toast) string { return ui.Current().AddToast(toast) }
func Toaster()                    { ToasterWith(ToasterProps{}) }

type toastAlert struct {
	key  uint64
	text string
}
type toastViewport struct {
	props                              ToasterProps
	hover, focused, dragging, expanded *ui.Signal[bool]
	pointerFocus                       *ui.Signal[bool]
	alerts                             *ui.Signal[[]toastAlert]
	pendingAlerts                      []toastAlert
	alertTimer                         func()
	beforeRemove                       func(*toastEntry)
}

var toastPositions = []ToastPosition{ToastTopLeft, ToastTopCenter, ToastTopRight, ToastBottomLeft, ToastBottomCenter, ToastBottomRight}

func toastPositionStyle(position ToastPosition, insets func() ToastInsets) style.Attr {
	attrs := []style.Attr{style.Position(style.Absolute)}
	if position == ToastTopLeft || position == ToastTopCenter || position == ToastTopRight {
		attrs = append(attrs, style.Top(func() float32 { return insets().Top }))
	} else {
		attrs = append(attrs, style.Bottom(func() float32 { return insets().Bottom }))
	}
	switch position {
	case ToastTopLeft, ToastBottomLeft:
		attrs = append(attrs, style.Left(func() float32 { return insets().Left }))
	case ToastTopCenter, ToastBottomCenter:
		attrs = append(attrs, style.Left(style.Percent(50)), style.TranslatePercent(-50, 0))
	default:
		attrs = append(attrs, style.Right(func() float32 { return insets().Right }))
	}
	return style.Of(attrs...)
}

func ToasterWith(props ToasterProps) {
	c := ui.Current()
	readTokens := theme.TokensReader()
	state := props.State
	provider := toastViewportProvider(state)
	if provider != nil {
		state = provider.state
		props.BaseTimeout = provider.timeout
		props.BaseTimeoutSource = provider.timeoutSource
	}
	if state == nil {
		state = &ToasterState{}
	}
	state.init()
	visiting := ui.NewSignal(false)
	var marker, visitTarget ui.Element
	view := &toastViewport{props: props, hover: ui.NewSignal(false), focused: ui.NewSignal(false), dragging: ui.NewSignal(false),
		expanded: ui.NewSignal(false), pointerFocus: ui.NewSignal(false), alerts: ui.NewSignalFunc([]toastAlert(nil), slices.Equal)}
	for _, entry := range state.entries {
		if entry.options.Layout != ToastLayoutBase {
			entry.reset = true
			entry.paused = false
		}
	}
	state.viewport.Set(view)
	ui.OnCleanup(func() {
		if view.alertTimer != nil {
			view.alertTimer()
		}
		if state.viewport.Peek() == view {
			state.viewport.Set(nil)
		}
	})
	if provider == nil {
		state.schedule(props)
	}

	presentation := props.Presentation
	if presentation == nil {
		presentation = func() ToastPresentation {
			return ToastPresentation{Position: props.Position, Expand: props.Expand, CloseButton: props.CloseButton, RichColors: props.RichColors}
		}
	}
	defaultPosition := func() ToastPosition { return toastValidPosition(presentation().Position) }
	returnFocus := func() ui.Element {
		if props.ReturnFocusTarget != nil {
			return props.ReturnFocusTarget()
		}
		if props.ReturnFocus != nil {
			return *props.ReturnFocus
		}
		return ui.Element{}
	}
	limit := 3
	if props.VisibleToasts != nil {
		limit = max(0, *props.VisibleToasts)
	}
	expanded := view.expanded.Get
	ui.Watch(func() bool {
		return presentation().Expand || visiting.Get() || view.hover.Get() || view.focused.Get() && !view.pointerFocus.Get() || view.dragging.Get()
	}, func(on, _ bool) { view.expanded.Set(on) })
	allAt := func(position ToastPosition) []*toastEntry {
		entries := state.rendered.Get()
		placed := make([]*toastEntry, 0, len(entries))
		for i := len(entries) - 1; i >= 0; i-- {
			entry := entries[i]
			entry.revision.Get()
			itemPos := entry.options.Position
			if itemPos == "" {
				itemPos = defaultPosition()
			}
			if toastValidPosition(itemPos) == position {
				placed = append(placed, entry)
			}
		}
		return placed
	}
	atPosition := func(position ToastPosition) []*toastEntry {
		entries := allAt(position)
		visible := make([]*toastEntry, 0, min(limit, len(entries)))
		for _, entry := range entries {
			if len(visible) == limit {
				break
			}
			if !entry.exiting.Get() {
				visible = append(visible, entry)
			}
		}
		return visible
	}
	label := props.Label
	if label == "" {
		label = "Notifications"
	}
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Role(ui.RoleNone).Style(style.Gap(14), style.Width(func() float32 {
			width, _, _ := toastStackMetrics(c.Size().Get().Width, props, false)
			return width
		}), style.Dynamic(func() style.Attr {
			pos := defaultPosition()
			_, gap, offset := toastStackMetrics(c.Size().Get().Width, props, false)
			entries := atPosition(pos)
			if len(entries) == 0 {
				return toastPositionStyle(pos, func() ToastInsets { return offset })
			}
			height := entries[0].height.Get()
			for _, entry := range entries[1:] {
				if expanded() {
					height += entry.height.Get() + gap
				} else {
					height += gap
				}
			}
			if pos == ToastTopLeft || pos == ToastTopCenter || pos == ToastTopRight {
				offset.Top += height + gap
			} else {
				offset.Bottom += height + gap
			}
			return toastPositionStyle(pos, func() ToastInsets { return offset })
		}))
	}, func(parts ui.ToastParts) {
		entry := &toastEntry{model: parts.Toast}
		toastContents(parts.Root, entry, props, &parts, nil, readTokens, func() bool { return false }, func() float32 { return 1 })
	})

	var returning bool
	endVisit := func() {
		view.expanded.Set(false)
		if visiting.Peek() && marker.Valid() {
			returning = true
			marker.Focus(ui.FocusOptions{PreventScroll: true})
			visiting.Set(false)
			c.Post(func() {
				returning = false
				// An open popover can regain focus in its own layer, outside Root.
				if !c.Root().FocusWithin() && !c.FocusInOverlay() {
					returnFocus().Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		} else {
			returnFocus().Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	ui.Show(visiting, func() {
		// Opening this empty overlay bookmarks the native focused control.
		// Its removal restores that control once the marker receives focus.
		ui.Overlay(func() {
			marker = ui.Box().Style(style.Position(style.Absolute), style.Width(1), style.Height(1)).
				Focusable().TabStop(false).FocusRing(false).AccessHidden(true)
			c.Post(func() {
				if visiting.Peek() && visitTarget.Valid() {
					view.pointerFocus.Set(false)
					visitTarget.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		})
	})
	// This branch goes after the stack and before the focus bookmark during
	// cleanup, so native focus can return even if the caller unmounts the viewport.
	ui.Watch(func() bool { return state.viewport.Get() == view }, func(owned, _ bool) {
		if !owned {
			return
		}
		ui.OnCleanup(func() {
			if state.viewport.Peek() == view && visiting.Peek() && marker.Valid() {
				marker.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	})
	primaryPosition := func() ToastPosition {
		primary := defaultPosition()
		for _, position := range toastPositions {
			if slices.ContainsFunc(atPosition(position), func(e *toastEntry) bool { return e.options.Layout == ToastLayoutBase && !e.exiting.Get() }) {
				return position
			}
		}
		if len(atPosition(primary)) > 0 {
			return primary
		}
		for _, position := range toastPositions {
			if len(atPosition(position)) > 0 {
				return position
			}
		}
		return primary
	}
	ui.Overlay(func() {
		stacks := make(map[ToastPosition]ui.Element)
		hovered := make(map[ToastPosition]bool)
		focused := make(map[ToastPosition]bool)
		updateHover := func() {
			for _, on := range hovered {
				if on {
					view.hover.Set(true)
					return
				}
			}
			view.hover.Set(false)
		}
		updateFocus := func() {
			for _, on := range focused {
				if on {
					view.focused.Set(true)
					return
				}
			}
			view.focused.Set(false)
		}
		visit := func(base bool) {
			if visiting.Peek() {
				endVisit()
				return
			}
			entries := state.rendered.Peek()
			for i := len(entries) - 1; i >= 0; i-- {
				e := entries[i]
				if !e.handle.Valid() || e.exiting.Peek() || (e.options.Layout == ToastLayoutBase) != base {
					continue
				}
				position := e.options.Position
				if position == "" {
					position = defaultPosition()
				}
				if stack := stacks[toastValidPosition(position)]; stack.Valid() {
					visitTarget = stack
					view.expanded.Set(true)
					visiting.Set(true)
					return
				}
			}
		}
		if props.Hotkey != nil {
			hotkey := *props.Hotkey
			ui.Shortcut(hotkey.Modifiers, hotkey.Key, func() {
				visit(false)
				if !visiting.Peek() && !returning {
					visit(true)
				}
			})
		} else {
			ui.Shortcut(0, ui.KeyF6, func() { visit(true) })
			ui.Shortcut(ui.Alt, ui.KeyT, func() { visit(false) })
		}
		ui.For(view.alerts.Get, func(alert toastAlert) uint64 { return alert.key }, func(alert toastAlert) {
			if alert.text != "" {
				ui.Box().Key(alert.key).Role(ui.RoleAlert).Label(alert.text).Style(style.Position(style.Absolute),
					style.Left(0), style.Top(0), style.Width(1), style.Height(1)).IgnoreInput(true)
			}
		})
		view.beforeRemove = func(entry *toastEntry) {
			if !entry.handle.FocusWithin() {
				return
			}
			position := entry.options.Position
			if position == "" {
				position = defaultPosition()
			}
			previous := atPosition(position)
			index := slices.Index(previous, entry)
			c.Post(func() {
				focus := func(candidate *toastEntry) bool {
					if candidate.options.Layout != entry.options.Layout || candidate.exiting.Peek() || !candidate.handle.Valid() {
						return false
					}
					candidate.handle.Focus()
					return candidate.handle.Focused()
				}
				for _, candidate := range append(slices.Clone(previous[max(0, min(index+1, len(previous))):]), previous[:max(0, index)]...) {
					if focus(candidate) {
						return
					}
				}
				for _, candidate := range atPosition(position) {
					if focus(candidate) {
						return
					}
				}
				for _, other := range toastPositions {
					for _, candidate := range atPosition(other) {
						if focus(candidate) {
							return
						}
					}
				}
				endVisit()
			})
		}
		for _, position := range toastPositions {
			entries := ui.NewMemoFunc(func() []*toastEntry { return atPosition(position) }, slices.Equal)
			mounted := ui.NewMemoFunc(func() []*toastEntry { return allAt(position) }, slices.Equal)
			ui.Show(func() bool { return len(mounted.Get()) > 0 }, func() {
				isBase := func() bool {
					list := mounted.Get()
					return len(list) > 0 && list[0].options.Layout == ToastLayoutBase
				}
				metrics := func() (float32, float32, ToastInsets) {
					return toastStackMetrics(c.Size().Get().Width, props, isBase())
				}
				var tabFromStack bool
				stack := ui.Column().Role(ui.RoleRegion).Label(func() string {
					if primaryPosition() == position {
						return label
					}
					return fmt.Sprintf("%s, %s", label, position)
				}).Focusable().TabStop(false).
					Style(style.Dynamic(func() style.Attr {
						at := position
						if at == ToastBottomRight && isBase() && c.Size().Get().Width < 640 {
							at = ToastBottomCenter
						}
						return toastPositionStyle(at, func() ToastInsets { _, _, offset := metrics(); return offset })
					}), style.Width(func() float32 { w, _, _ := metrics(); return w })).
					OnHover(func(on bool) { hovered[position] = on; updateHover() }).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Button != 0 {
							return
						}
						switch ev.Kind {
						case ui.PointerPress:
							view.dragging.Set(true)
						case ui.PointerRelease, ui.PointerCancel:
							view.dragging.Set(false)
						}
					})
				stack.ObserveInput(func(event ui.InputEvent) {
					switch event.Kind {
					case ui.InputPointerDown:
						view.pointerFocus.Set(true)
					case ui.InputKeyDown:
						view.pointerFocus.Set(false)
						if event.Key == ui.KeyTab {
							tabFromStack = true
							c.Post(func() { tabFromStack = false })
						}
					}
				}).OnFocusLeave(func() {
					if !returning && visiting.Peek() {
						tab := tabFromStack
						c.Post(func() {
							for _, other := range stacks {
								if other.FocusWithin() {
									return
								}
							}
							if !visiting.Peek() || returning {
								return
							}
							if tab {
								endVisit()
							} else {
								visiting.Set(false)
								view.expanded.Set(false)
							}
						})
					}
				}).OnKey(func(event ui.KeyEvent) bool {
					if !visiting.Peek() {
						return false
					}
					if (event.Key == ui.KeyEscape && event.Mods == 0) ||
						(event.Key == ui.KeyTab && event.Mods == ui.Shift && stack.Focused()) {
						endVisit()
						return true
					}
					return false
				})
				stacks[position] = stack
				if shortcut := props.Hotkey; shortcut != nil {
					stack.KeyShortcuts(shortcut.Modifiers, shortcut.Key)
				} else {
					stack.KeyShortcuts(ui.Alt, ui.KeyT).KeyShortcuts(0, ui.KeyF6)
				}
				stack.Style(style.Height(func() float32 {
					list := entries.Get()
					if len(list) == 0 {
						return 0
					}
					_, gap, _ := metrics()
					h := list[0].height.Get()
					for _, entry := range list[1:] {
						if expanded() {
							h += entry.height.Get() + gap
						} else {
							h += gap
						}
					}
					return h
				}))
				ui.OnCleanup(func() {
					if stacks[position] == stack {
						delete(stacks, position)
					}
					delete(hovered, position)
					delete(focused, position)
					updateHover()
					updateFocus()
					if visitTarget == stack && visiting.Peek() {
						c.Post(func() {
							if state.viewport.Peek() == view && visiting.Peek() {
								endVisit()
							}
						})
					}
				})
				stack.Children(func() {
					ui.Watch(stack.FocusWithin, func(on, _ bool) { focused[position] = on; updateFocus() })
					ui.For(mounted, func(entry *toastEntry) uint64 { return entry.key }, func(entry *toastEntry) {
						rowIndex := func() int { return slices.Index(entries.Get(), entry) }
						back := func() bool { return rowIndex() > 0 && !expanded() }
						inert := func() bool { return rowIndex() < 0 || entry.exiting.Get() }
						top := position == ToastTopLeft || position == ToastTopCenter || position == ToastTopRight
						measured := ui.NewSignal(false)
						pose := func() toastCardPose {
							_, gap, inset := metrics()
							list, index := entries.Get(), rowIndex()
							edge := inset.Bottom
							if top {
								edge = inset.Top
							}
							data := toastCardPose{index: index, visible: index >= 0, back: back(), height: entry.height.Get(), edge: edge, measured: measured.Get()}
							if len(list) > 0 {
								data.frontHeight = list[0].height.Get()
							}
							if expanded() {
								for _, other := range list[:max(0, index)] {
									data.distance += other.height.Get() + gap
								}
							} else {
								data.distance = float32(max(0, index)) * gap
							}
							return data
						}
						dismiss := func(reason toastReason) { state.close(entry, reason) }
						card := ui.Column().Focusable().Role(ui.RoleListItem).
							Label(func() string {
								entry.revision.Get()
								if entry.model.Title == "" {
									return entry.model.Description
								}
								return entry.model.Title
							}).IgnoreInput(func() bool { return back() || inert() }).AccessHidden(inert).Disabled(inert).DimDisabled(false).
							Style(style.Position(style.Absolute), style.Width(style.Fill), style.Left(0),
								style.ZIndex(func() int { return limit - max(0, rowIndex()) })).
							OnKey(func(ev ui.KeyEvent) bool {
								if ev.Key != ui.KeyEscape || ev.Mods != 0 {
									return false
								}
								if entry.options.Layout != ToastLayoutBase && visiting.Peek() {
									endVisit()
									return true
								}
								if toastBool(entry.options.Dismissible, true) {
									dismiss(toastDismiss)
								}
								return true
							})
						if top {
							card.Style(style.Top(0), style.Origin(.5, 0))
						} else {
							card.Style(style.Bottom(0), style.Origin(.5, 1))
						}
						gesture := bindToastSwipe(card, entry, toastSwipeDirections(props, position), view, dismiss)
						bindToastMotion(card, entry, top, pose, gesture)
						entry.handle = card
						ui.OnCleanup(func() {
							if entry.handle == card {
								entry.handle = ui.Element{}
							}
						})
						bodyHidden := func() bool { return back() && entry.options.Layout == ToastLayoutBase }
						fade := ui.NewAnimated(1, ui.Animation{Duration: 250 * time.Millisecond, Ease: motion.EaseOut})
						ui.Watch(bodyHidden, func(hidden, _ bool) {
							target := float32(1)
							if hidden {
								target = 0
							}
							if !measured.Peek() {
								fade.Jump(target)
							} else {
								fade.Set(target)
							}
						})
						var body ui.Element
						card.Children(func() {
							cardProps := props
							cardProps.Presentation = presentation
							theme.ScopeFrom(readTokens).Style(style.Width(style.Fill)).Children(func() {
								body = ui.Column().Style(style.Width(style.Fill), style.NoShrink(true))
								toastContents(body, entry, cardProps, nil, dismiss, readTokens, bodyHidden, fade.Get)
							})
						})
						height := ui.NewAnimated(entry.height.Peek(), ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut})
						card.Style(style.Height(height.Get))
						size := body.Size()
						ui.Watch(func() float32 { return size.Get().Height }, func(h, _ float32) {
							if h <= 0 {
								return
							}
							if !measured.Peek() {
								height.Jump(h)
							} else {
								height.Set(h)
							}
							entry.height.Set(h)
							measured.Set(true)
						})
					})
				})
			})
		}
	})
}

func toastContents(root ui.Element, e *toastEntry, p ToasterProps, native *ui.ToastParts, dismiss func(toastReason), tokens func() *theme.Tokens, hidden func() bool, opacity func() float32) {
	read := func() (ui.Toast, ToastOptions) {
		if e.revision != nil {
			e.revision.Get()
		}
		return e.model, e.options
	}
	currentProps := func() ToasterProps {
		current := p
		if p.Presentation != nil {
			presentation := p.Presentation()
			current.RichColors, current.CloseButton = presentation.RichColors, presentation.CloseButton
		}
		return current
	}
	unstyled := func() bool { _, options := read(); return options.Unstyled }
	custom := func() bool { _, options := read(); return options.Content != nil }
	title := func() string { model, _ := read(); return model.Title }
	description := func() string { model, _ := read(); return model.Description }
	dismissible := func() bool { _, options := read(); return toastBool(options.Dismissible, true) }
	base := func() bool { _, options := read(); return options.Layout == ToastLayoutBase }
	baseFont := ui.Untrack(func() float32 { return theme.ControlFontSize(14, 0) })
	colors := func() (style.Color, style.Color, style.Color, style.Color) {
		read()
		bg, fg, border, desc := toastColors(tokens(), e, currentProps())
		if base() {
			desc = tokens().MutedForeground
		}
		return bg, fg, border, desc
	}
	root.Style(style.Dynamic(func() style.Attr {
		if unstyled() {
			return style.Attr{}
		}
		bg, fg, border, _ := colors()
		font, gap := float32(13), float32(6)
		if base() {
			font, gap = baseFont, 12
		}
		return style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(gap), style.Padding(16),
			style.Radius(toastCornerRadius(tokens())), style.BorderWidth(1), style.BorderColor(border), style.Background(bg),
			style.Font(""), style.TextColor(fg), style.FontSize(font), style.LineHeight(1.45),
			style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(0, 0, 0, .1)}))
	}))
	renderContent := func() {
		ui.Show(custom, func() {
			_, options := read()
			options.Content()
		}, func() {
			ui.Show(func() bool { return title() != "" }, func() {
				ui.Text(title).Style(style.FontWeight(500))
			})
			ui.Show(func() bool { return description() != "" }, func() {
				ui.Text(description).Style(style.TextColor(func() style.Color { _, _, _, desc := colors(); return desc }))
			})
		})
	}
	hide := func(element ui.Element) ui.Element {
		return element.AccessHidden(hidden).IgnoreInput(hidden).Style(style.Opacity(opacity))
	}
	root.Children(func() {
		ui.Show(unstyled, renderContent, func() {
			type iconContent struct {
				svg     *ui.SVG
				loading bool
			}
			ui.DynamicOn(func() iconContent {
				model, options := read()
				if options.HideIcon {
					return iconContent{}
				}
				return iconContent{svg: toastIcon(e, p), loading: model.Type == "loading"}
			}, func(content iconContent) {
				if content.svg != nil {
					hide(ui.Icon(content.svg).Style(style.Width(16), style.Height(16), style.NoShrink(true))).AccessHidden(true)
				} else if content.loading {
					hide(indicator.Spinner(indicator.Props{Size: 16, Decorative: true}))
				}
			})
			hide(ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(2))).Children(renderContent)
			cancelText := func() string { _, options := read(); return options.Cancel }
			ui.Show(func() bool { return native == nil && cancelText() != "" }, func() {
				button := hide(ui.ButtonBase().Disabled(func() bool { return !dismissible() }))
				labelToastAction(button, cancelText, func() (style.Color, style.Color) { _, fg, _, _ := colors(); return fg, style.RGBA(0, 0, 0, .08) })
				button.OnClick(func() {
					_, options := read()
					if options.OnCancel != nil {
						options.OnCancel()
					}
					dismiss(toastCancel)
				})
			})
			actionText := func() string { model, _ := read(); return model.Action }
			ui.Show(func() bool { return actionText() != "" }, func() {
				var button ui.Element
				if native != nil {
					button = native.ActionButton()
				} else {
					button = ui.ButtonBase().OnClick(func() {
						model, options := read()
						event := ToastActionEvent{Toast: model}
						if model.OnAction != nil {
							model.OnAction()
						}
						if options.Action != nil {
							options.Action(&event)
						}
						if !event.prevented {
							dismiss(toastAction)
						}
					})
				}
				hide(button)
				if base() {
					caption := func() string {
						if tokens().EffectiveButtonStyle() == theme.ButtonSera {
							return strings.ToUpper(actionText())
						}
						return actionText()
					}
					control.StyleButton(button, "", control.ButtonProps{Variant: control.Outline, Size: control.Small}).
						Label(actionText).Style(style.NoShrink(true)).Children(func() { ui.Text(caption) })
				} else {
					labelToastAction(button, actionText, func() (style.Color, style.Color) { bg, fg, _, _ := colors(); return bg, fg })
				}
			})
			ui.Show(func() bool {
				model, options := read()
				return toastBool(options.CloseButton, base() || currentProps().CloseButton) && (base() || model.Type != "loading")
			}, func() {
				var close ui.Element
				if native != nil {
					close = native.CloseButton()
				} else {
					close = ui.ButtonBase().OnClick(func() { dismiss(toastDismiss) })
				}
				hide(close)
				label := p.CloseLabel
				if label == "" {
					label = "Close toast"
				}
				icon := p.Icons.Close
				if icon == nil {
					icon = toastCloseIcon
				}
				control.StyleButton(close, "", control.ButtonProps{Label: label, Icon: icon, Size: control.IconSmall, Variant: control.Ghost,
					DisabledSource: func() bool { return !dismissible() }}).Style(style.NoShrink(true))
				if native == nil && base() {
					close.Children(func() {
						const extra = 8
						ui.Box().Style(style.Position(style.Absolute), style.Left(-extra), style.Right(-extra), style.Top(-extra), style.Bottom(-extra), style.Cursor(style.CursorPointer)).
							AccessHidden(true).Disabled(func() bool { return !dismissible() }).OnClick(func() { dismiss(toastDismiss) }).
							HitTest(func(x, y float32, r ui.Rect) bool {
								button := ui.Rect{X: r.X + extra, Y: r.Y + extra, W: r.W - 2*extra, H: r.H - 2*extra}
								return !button.Contains(ui.Point{X: x, Y: y})
							})
					})
				}
				close.Style(style.Dynamic(func() style.Attr {
					if base() {
						return style.Attr{}
					}
					bg, fg, border, _ := colors()
					return style.Of(style.Position(style.Absolute), style.Top(style.Offset(-7)), style.InsetStart(style.Offset(-7)),
						style.Width(20), style.Height(20), style.Radius(10), style.BorderWidth(1), style.BorderColor(border), style.Background(bg),
						style.TextColor(fg), style.Hover(style.Background(tokens().Muted)))
				}))
			})
		})
	})
}

func labelToastAction(button ui.Element, label func() string, colors func() (style.Color, style.Color)) {
	button.Label(label).Style(style.Height(24), style.Padding(0, 8), style.Radius(4), style.NoShrink(true),
		style.Align(style.Center), style.Justify(style.Center), style.Background(func() style.Color { _, bg := colors(); return bg }),
		style.TextColor(func() style.Color { fg, _ := colors(); return fg }), style.FontSize(12), style.FontWeight(500)).
		Children(func() { ui.Text(label) })
}
