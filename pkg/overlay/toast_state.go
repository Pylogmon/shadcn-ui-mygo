package overlay

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

type ToastPosition string

const (
	ToastTopLeft      ToastPosition = "top-left"
	ToastTopCenter    ToastPosition = "top-center"
	ToastTopRight     ToastPosition = "top-right"
	ToastBottomLeft   ToastPosition = "bottom-left"
	ToastBottomCenter ToastPosition = "bottom-center"
	ToastBottomRight  ToastPosition = "bottom-right"
)

type ToastInsets struct{ Top, Right, Bottom, Left float32 }
type ToastHotkey struct {
	Modifiers ui.Modifiers
	Key       ui.Key
}
type ToastSwipeDirection string

const (
	ToastSwipeTop    ToastSwipeDirection = "top"
	ToastSwipeRight  ToastSwipeDirection = "right"
	ToastSwipeBottom ToastSwipeDirection = "bottom"
	ToastSwipeLeft   ToastSwipeDirection = "left"
)

type ToastIcons struct{ Success, Info, Warning, Error, Loading, Close *ui.SVG }

type ToastLayout uint8

const (
	ToastLayoutSonner ToastLayout = iota
	ToastLayoutBase
)

type ToastPriority uint8

const (
	ToastPriorityLow ToastPriority = iota
	ToastPriorityHigh
)

// ToastPresentation controls the viewport and its default card appearance.
type ToastPresentation struct {
	Position                        ToastPosition
	Expand, CloseButton, RichColors bool
}

type ToasterProps struct {
	State    *ToasterState
	Position ToastPosition
	// Presentation binds live defaults for position, expansion and card styling.
	Presentation         func() ToastPresentation
	Width                float32
	Offset, MobileOffset *ToastInsets
	Gap                  *float32
	VisibleToasts        *int
	Duration             time.Duration
	// DurationSource follows the default lifetime for Sonner notifications.
	DurationSource                          func() time.Duration
	Expand, CloseButton, RichColors, Invert bool
	Label, CloseLabel                       string
	SwipeDirections                         []ToastSwipeDirection
	Hotkey                                  *ToastHotkey
	ReturnFocus                             *ui.Element
	// ReturnFocusTarget resolves the current focus destination on dismissal.
	ReturnFocusTarget func() ui.Element
	Icons             ToastIcons
	// BaseTimeout overrides the Base layout's default lifetime. Zero persists.
	BaseTimeout *time.Duration
	// BaseTimeoutSource supplies the defaults for newly shown Base notifications.
	BaseTimeoutSource func() time.Duration
}

// ToastOptions supplements the compatible native Toast model. A nil boolean
// inherits the viewport default. Content replaces the title/description column;
// with Unstyled it renders the complete notification body without default chrome.
type ToastOptions struct {
	Position ToastPosition
	// Layout selects the card presentation. The zero value uses Sonner.
	Layout ToastLayout
	// Priority controls screen-reader delivery. High priority is assertive.
	Priority                             ToastPriority
	CloseButton, RichColors, Dismissible *bool
	Invert                               bool
	Cancel                               string
	OnCancel                             func()
	Action                               func(*ToastActionEvent)
	OnDismiss, OnAutoClose               func(ui.Toast)
	Icon                                 *ui.SVG
	HideIcon                             bool
	Unstyled                             bool
	Content                              func()
	// Timeout overrides the model and viewport lifetime, including explicit zero.
	Timeout *time.Duration
}

type ToastActionEvent struct {
	Toast     ui.Toast
	prevented bool
}

func (e *ToastActionEvent) PreventDefault() { e.prevented = true }

type toastReason uint8

const (
	toastNone toastReason = iota
	toastDismiss
	toastAutoClose
	toastAction
	toastCancel
)

type toastEntry struct {
	model                             ui.Toast
	options                           ToastOptions
	key                               uint64
	remaining, duration               time.Duration
	last                              time.Time
	reset, paused, announced, closing bool
	pending                           toastReason
	exitAt                            time.Time
	exiting                           *ui.Signal[bool]
	height                            *ui.Signal[float32]
	revision                          *ui.Signal[uint64]
	handle                            ui.Element
}

// ToasterState is a caller-owned notification queue. Its zero value is ready
// to use. Make changes on the window's UI thread.
type ToasterState struct {
	entries  []*toastEntry
	next     uint64
	alertID  uint64
	changed  *ui.Signal[uint64]
	rendered *ui.Signal[[]*toastEntry]
	viewport *ui.Signal[*toastViewport]
	provider *toastProviderFrame
}

func (s *ToasterState) init() {
	if s.changed == nil {
		s.changed = ui.NewSignal(uint64(0))
		s.rendered = ui.NewSignalFunc[[]*toastEntry](nil, slices.Equal).OwnedWrite()
		s.viewport = ui.NewSignal[*toastViewport](nil).OwnedWrite()
	}
}

func (s *ToasterState) notify() {
	s.init()
	s.changed.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *ToasterState) close(e *toastEntry, reason toastReason) {
	if !e.closing && e.pending == toastNone {
		e.pending = reason
		s.notify()
	}
}

func toastEntryOptions(opts ToastOptions) ToastOptions {
	if opts.Timeout != nil {
		timeout := *opts.Timeout
		opts.Timeout = &timeout
	}
	return opts
}

func (s *ToasterState) Show(model ui.Toast, options ...ToastOptions) string {
	if model.ID != "" {
		if s.update(model.ID, model, true, options) {
			return model.ID
		}
	}
	s.next++
	if model.ID == "" {
		for {
			model.ID = fmt.Sprintf("sonner-%d", s.next)
			used := false
			for _, e := range s.entries {
				if e.model.ID == model.ID {
					used = true
					break
				}
			}
			if !used {
				break
			}
			s.next++
		}
	}
	e := &toastEntry{model: model, key: s.next, reset: true, exiting: ui.NewSignal(false), height: ui.NewSignal(float32(54)), revision: ui.NewSignal(uint64(1))}
	if len(options) > 0 {
		e.options = toastEntryOptions(options[0])
	}
	s.entries = append(s.entries, e)
	s.notify()
	return model.ID
}

// Update replaces the native model while preserving identity, position in the
// queue and native focus. Omitted options retain the existing options.
// Base ignores updates after dismissal has started. Its content-only updates
// retain the remaining lifetime. Show explicitly restarts a notification.
func (s *ToasterState) Update(id string, model ui.Toast, options ...ToastOptions) bool {
	return s.update(id, model, false, options)
}

func (s *ToasterState) update(id string, model ui.Toast, restart bool, options []ToastOptions) bool {
	for _, e := range s.entries {
		if e.model.ID == id {
			previous := e.model
			layout := e.options.Layout
			if !restart && layout == ToastLayoutBase && (e.pending != toastNone || e.closing) {
				return false
			}
			wasAnnounced := e.announced && e.options.Priority == ToastPriorityHigh && e.pending == toastNone && !e.closing &&
				toastAnnouncementText(previous) == toastAnnouncementText(model)
			oldTimeout, hadOverride := toastTimeoutOverride(previous, e.options)
			explicitTimeout := false
			if len(options) > 0 {
				e.options = toastEntryOptions(options[0])
				explicitTimeout = e.options.Timeout != nil
			}
			timeout, hasOverride := toastTimeoutOverride(model, e.options)
			if restart || e.options.Layout != ToastLayoutBase || layout != e.options.Layout || explicitTimeout ||
				oldTimeout != timeout || hadOverride != hasOverride || (previous.Type == "loading") != (model.Type == "loading") {
				e.reset = true
			}
			model.ID = id
			e.model = model
			e.announced = wasAnnounced && e.options.Priority == ToastPriorityHigh
			e.pending = toastNone
			e.closing = false
			e.exitAt = time.Time{}
			e.exiting.Set(false)
			e.revision.Update(func(v uint64) uint64 { return v + 1 })
			s.notify()
			return true
		}
	}
	return false
}

// Dismiss begins the layout's exit. An empty ID dismisses all notifications.
// Dismissible only controls user dismissal, not this API.
func (s *ToasterState) Dismiss(id string) {
	for _, e := range s.entries {
		if (id == "" || e.model.ID == id) && !e.closing && e.pending == toastNone {
			e.pending = toastDismiss
		}
	}
	s.notify()
}

func (s *ToasterState) Toasts() []ui.Toast {
	s.init()
	_ = s.changed.Get()
	_ = s.rendered.Get()
	result := make([]ui.Toast, 0, len(s.entries))
	for _, e := range s.entries {
		if !e.closing && e.pending == toastNone {
			result = append(result, e.model)
		}
	}
	return result
}

func toastTimeoutOverride(model ui.Toast, options ToastOptions) (time.Duration, bool) {
	if options.Timeout != nil {
		return *options.Timeout, true
	}
	return model.Timeout, model.Timeout != 0
}

func (e *toastEntry) timeout(props ToasterProps) time.Duration {
	if duration, ok := toastTimeoutOverride(e.model, e.options); ok {
		return duration
	}
	base := e.options.Layout == ToastLayoutBase
	if base {
		if props.BaseTimeoutSource != nil {
			return props.BaseTimeoutSource()
		}
		if props.BaseTimeout != nil {
			return *props.BaseTimeout
		}
	}
	duration := props.Duration
	if props.DurationSource != nil {
		duration = props.DurationSource()
	}
	if duration != 0 {
		return duration
	}
	if base {
		return baseToastDefaultTimeout
	}
	return 4 * time.Second
}

func toastAnnouncementText(model ui.Toast) string {
	return strings.TrimSpace(strings.TrimSpace(model.Title) + " " + strings.TrimSpace(model.Description))
}

func toastBool(value *bool, fallback bool) bool {
	if value != nil {
		return *value
	}
	return fallback
}
func toastValidPosition(position ToastPosition) ToastPosition {
	switch position {
	case ToastTopLeft, ToastTopCenter, ToastTopRight, ToastBottomLeft, ToastBottomCenter, ToastBottomRight:
		return position
	}
	return ToastBottomRight
}

func (s *ToasterState) advance(c *ui.Context, props ToasterProps, mounted, paused, inactive bool) time.Duration {
	now, next := c.Now(), time.Duration(0)
	nextAfter := func(delay time.Duration) {
		if delay > 0 && (next == 0 || delay < next) {
			next = delay
		}
	}
	for _, entry := range slices.Clone(s.entries) {
		base := entry.options.Layout == ToastLayoutBase
		if entry.closing {
			nextAfter(entry.exitAt.Sub(now))
			continue
		}
		if !mounted && !base {
			continue
		}
		pause := paused || base && inactive
		duration := entry.timeout(props)
		if entry.reset || !base && entry.duration != duration {
			entry.duration, entry.remaining, entry.last = duration, duration, now
			entry.reset = false
		}
		if entry.pending == toastNone && entry.model.Type != "loading" && entry.remaining > 0 {
			if !entry.paused {
				entry.remaining -= now.Sub(entry.last)
			}
			if entry.remaining <= 0 {
				entry.pending = toastAutoClose
			} else if !pause {
				nextAfter(entry.remaining)
			}
		}
		entry.paused, entry.last = pause, now
		if reason := entry.pending; reason != toastNone {
			if view := s.viewport.Peek(); view != nil && view.beforeRemove != nil {
				view.beforeRemove(entry)
			}
			entry.closing = true
			entry.pending = toastNone
			entry.exitAt = now
			if mounted && entry.handle.Valid() && !motion.ReducedIn(c) {
				entry.exitAt = now.Add(toastExitTime(entry.options.Layout))
				nextAfter(toastExitTime(entry.options.Layout))
			}
			entry.exiting.Set(true)
			model, opts := entry.model, entry.options
			if model.OnClose != nil {
				model.OnClose()
			}
			if reason == toastAutoClose && opts.OnAutoClose != nil {
				opts.OnAutoClose(model)
			}
			if reason == toastDismiss && opts.OnDismiss != nil {
				opts.OnDismiss(model)
			}
		}
	}
	s.entries = slices.DeleteFunc(s.entries, func(entry *toastEntry) bool {
		return entry.closing && !entry.exitAt.After(now)
	})
	s.rendered.Set(slices.Clone(s.entries))
	return next
}

// MyGo coalesces simultaneous assertive messages with identical text.
// Pass duplicates through distinct accessibility frames and remove each
// published batch before posting another.
func (v *toastViewport) announce(c *ui.Context, alerts []toastAlert) {
	v.pendingAlerts = append(v.pendingAlerts, alerts...)
	if v.alertTimer != nil || len(v.pendingAlerts) == 0 {
		return
	}
	var deliver func()
	deliver = func() {
		v.alertTimer = nil
		if len(v.alerts.Peek()) != 0 {
			v.alerts.Set(nil)
			if len(v.pendingAlerts) != 0 {
				v.alertTimer = c.After(32*time.Millisecond, deliver)
			}
			return
		}
		if c.WindowHidden().Peek() || v.focused.Peek() || len(v.pendingAlerts) == 0 {
			return
		}
		seen := make(map[string]bool)
		var batch, pending []toastAlert
		for _, alert := range v.pendingAlerts {
			if !seen[alert.text] {
				seen[alert.text] = true
				batch = append(batch, alert)
			} else {
				pending = append(pending, alert)
			}
		}
		v.pendingAlerts = pending
		v.alerts.Set(batch)
		v.alertTimer = c.After(32*time.Millisecond, deliver)
	}
	deliver()
}

func (s *ToasterState) schedule(props ToasterProps) {
	c := ui.Current()
	s.init()
	var cancel func()
	type update struct {
		view                     *toastViewport
		tick                     uint64
		paused, inactive, hidden bool
		baseTimeout, duration    time.Duration
	}
	var current update
	alive, queued := true, false
	read := func() update {
		view := s.viewport.Get()
		state := update{view: view, tick: s.changed.Get(), inactive: !c.WindowActive().Get(), hidden: c.WindowHidden().Get()}
		state.paused = state.hidden || view != nil && (view.hover.Get() || view.focused.Get() && !view.pointerFocus.Get() || view.dragging.Get())
		settings := props
		if view != nil {
			settings = view.props
		}
		if settings.DurationSource != nil {
			state.duration = settings.DurationSource()
		}
		if settings.BaseTimeoutSource != nil {
			state.baseTimeout = settings.BaseTimeoutSource()
		}
		return state
	}
	var advance func()
	advance = func() {
		if !alive {
			return
		}
		if cancel != nil {
			cancel()
			cancel = nil
		}
		state := current
		style := props
		if state.view != nil {
			style = state.view.props
		}
		delay := s.advance(c, style, state.view != nil, state.paused, state.inactive || state.hidden)
		if state.view != nil && !state.hidden && !state.view.focused.Peek() {
			var alerts []toastAlert
			for _, e := range s.entries {
				if e.announced || e.pending != toastNone || e.closing {
					continue
				}
				e.announced = true
				message := toastAnnouncementText(e.model)
				if e.options.Priority == ToastPriorityHigh {
					s.alertID++
					alerts = append(alerts, toastAlert{key: s.alertID, text: message})
				} else {
					c.Announce(message)
				}
			}
			state.view.announce(c, alerts)
		}
		if delay > 0 {
			cancel = c.After(delay, func() { cancel = nil; advance() })
		}
	}
	ui.Watch(read, func(next, _ update) {
		current = next
		if queued {
			return
		}
		queued = true
		c.Post(func() { queued = false; advance() })
	})
	ui.OnCleanup(func() {
		alive = false
		if cancel != nil {
			cancel()
		}
	})
}
