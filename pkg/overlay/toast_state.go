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

type ToasterProps struct {
	State                                   *ToasterState
	Position                                ToastPosition
	Width                                   float32
	Offset, MobileOffset                    *ToastInsets
	Gap                                     *float32
	VisibleToasts                           *int
	Duration                                time.Duration
	Expand, CloseButton, RichColors, Invert bool
	Label, CloseLabel                       string
	SwipeDirections                         []ToastSwipeDirection
	Hotkey                                  *ToastHotkey
	ReturnFocus                             *ui.Handle
	Icons                                   ToastIcons
	// BaseTimeout overrides the Base layout's default lifetime. Zero persists.
	BaseTimeout *time.Duration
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
	Content                              func(*ui.Context)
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
	model                     ui.Toast
	options                   ToastOptions
	key                       uint64
	remaining                 time.Duration
	duration                  time.Duration
	last                      time.Time
	reset, paused, announced  bool
	closing                   time.Time
	pending                   toastReason
	height                    float32
	baseMeasured, baseLimited bool
	drag                      ui.Point
	// Gesture state contains numeric event data only; never frame elements.
	swipeStart     ui.Point
	swipeAt        time.Time
	swipeAxis      int
	swiping        bool
	swipeExit      bool
	swipeDirection ToastSwipeDirection
	handle         ui.Handle
	version        uint64
}

// ToasterState owns an application notification queue. Keep it in application state,
// and mutate it on the UI thread (or from Window.Update). A zero value is ready
// to use. Unlike MyGo's legacy queue its visible limit is configurable.
type ToasterState struct {
	entries     []*toastEntry
	next        uint64
	services    ui.Services
	expanded    bool
	list        ui.Handle
	focusInside bool
	mount       *toastMount
	alerts      []string // alert text in the last rendered frame
}

// A nonzero-sized marker distinguishes viewport lifetimes without retaining
// an Element or Context. The renderer owns it through ui.Local.
type toastMount struct{ identity byte }

// attach resets presentation state when a viewport is replaced. Base keeps its
// timer and announcement state. Sonner starts a fresh viewport lifetime.
func (s *ToasterState) attach(marker *toastMount) {
	if s.mount == marker {
		return
	}
	s.mount = marker
	s.expanded, s.focusInside = false, false
	s.list = ui.Handle{}
	live := s.entries[:0]
	for _, e := range s.entries {
		if !e.closing.IsZero() {
			continue
		}
		if e.options.Layout != ToastLayoutBase {
			e.reset, e.paused, e.last = true, false, time.Time{}
			if e.options.Priority != ToastPriorityHigh {
				e.announced = false
			}
		}
		e.handle = ui.Handle{}
		e.resetGesture()
		live = append(live, e)
	}
	clear(s.entries[len(live):])
	s.entries = live
}

func (e *toastEntry) resetGesture() {
	e.drag, e.swipeStart = ui.Point{}, ui.Point{}
	e.swipeAt = time.Time{}
	e.swipeAxis, e.swiping = 0, false
	e.swipeExit, e.swipeDirection = false, ""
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
	e := &toastEntry{model: model, key: s.next, reset: true, height: 54, version: 1}
	if len(options) > 0 {
		e.options = toastEntryOptions(options[0])
	}
	s.entries = append(s.entries, e)
	s.services.Invalidate()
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
			if !restart && layout == ToastLayoutBase && (e.pending != toastNone || !e.closing.IsZero()) {
				return false
			}
			wasAnnounced := e.announced && e.options.Priority == ToastPriorityHigh && e.pending == toastNone && e.closing.IsZero() &&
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
			e.version++
			e.pending = toastNone
			e.closing = time.Time{}
			e.resetGesture()
			s.services.Invalidate()
			return true
		}
	}
	return false
}

// Dismiss begins the layout's exit. An empty ID dismisses all notifications.
// Dismissible only controls user dismissal, not this API.
func (s *ToasterState) Dismiss(id string) {
	for _, e := range s.entries {
		if (id == "" || e.model.ID == id) && e.closing.IsZero() && e.pending == toastNone {
			e.pending = toastDismiss
		}
	}
	s.services.Invalidate()
}

func (s *ToasterState) Toasts() []ui.Toast {
	result := make([]ui.Toast, 0, len(s.entries))
	for _, e := range s.entries {
		if e.closing.IsZero() && e.pending == toastNone {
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
	if base && props.BaseTimeout != nil {
		return *props.BaseTimeout
	}
	if props.Duration != 0 {
		return props.Duration
	}
	if base {
		return baseToastDefaultTimeout
	}
	return 4 * time.Second
}

func (s *ToasterState) advance(c *ui.Context, props ToasterProps, pause, basePause, viewport bool) {
	s.services = c.Services()
	now := c.Now()
	// Copy the traversal because application callbacks may Show/Update/Dismiss.
	for _, e := range append([]*toastEntry(nil), s.entries...) {
		if !e.closing.IsZero() {
			continue
		}
		base := e.options.Layout == ToastLayoutBase
		if !viewport && !base {
			continue
		}
		paused := pause
		if base {
			paused = basePause || !c.WindowActive()
		}
		duration := e.timeout(props)
		// Base captures the provider timeout when the timer starts. Sonner's
		// existing live duration override still refreshes its current timers.
		if e.reset || (!base && e.duration != duration) {
			e.duration, e.remaining = duration, duration
			e.last = now
			e.reset = false
		}
		if e.pending == toastNone && e.model.Type != "loading" && e.remaining > 0 {
			if !e.paused {
				e.remaining -= now.Sub(e.last)
			}
			if e.remaining <= 0 {
				e.pending = toastAutoClose
			} else if !paused {
				c.After(e.remaining)
			}
		}
		if viewport && !e.announced && e.pending == toastNone && e.options.Priority != ToastPriorityHigh {
			c.Announce(e.model.Title + " " + e.model.Description)
			e.announced = true
		}
		e.paused = paused
		e.last = now
		if reason := e.pending; reason != toastNone {
			e.pending = toastNone
			e.closing = now
			if base && viewport {
				c.Invalidate()
			}
			model, opts := e.model, e.options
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
	live := s.entries[:0]
	for _, e := range s.entries {
		if viewport && !e.closing.IsZero() {
			duration := 200 * time.Millisecond
			if e.options.Layout == ToastLayoutBase {
				duration = baseToastTravel
				if motion.Reduced(c) {
					duration = 0
				}
			}
			left := duration - now.Sub(e.closing)
			if left <= 0 {
				continue
			}
			c.After(left)
		} else if !e.closing.IsZero() && e.options.Layout == ToastLayoutBase {
			continue
		}
		live = append(live, e)
	}
	clear(s.entries[len(live):])
	s.entries = live
}

func toastAnnouncementText(model ui.Toast) string {
	return strings.TrimSpace(strings.TrimSpace(model.Title) + " " + strings.TrimSpace(model.Description))
}

type toastAlertsKey struct{}

func (s *ToasterState) announceAlerts(c *ui.Context) {
	type alert struct {
		entry   *toastEntry
		text    string
		version uint64
	}
	var alerts []alert
	retry := false
	if !c.WindowHidden() && !s.focusInside {
		for _, e := range s.entries {
			if e.options.Priority != ToastPriorityHigh || e.announced || e.pending != toastNone || !e.closing.IsZero() {
				continue
			}
			text := toastAnnouncementText(e.model)
			if text == "" {
				e.announced = true
				continue
			}
			// MyGo coalesces identical native alert text in adjacent trees.
			// Give distinct notifications with the same text a blank frame.
			if slices.Contains(s.alerts, text) || slices.ContainsFunc(alerts, func(a alert) bool { return a.text == text }) {
				retry = true
				continue
			}
			alerts = append(alerts, alert{entry: e, text: text, version: e.version})
		}
	}
	if len(alerts) == 0 && len(s.alerts) == 0 {
		return
	}
	// Keep the card and its interactive descendants in the normal list. The
	// separate, non-interactive alert carries only the message to native AT.
	region := ui.Box(c.Key(toastAlertsKey{})).Absolute().Top(0).Left(0).Size(1, 1).IgnoreInput(true)
	region.Children(func() {
		for _, a := range alerts {
			ui.Box(c.Key(a.entry.key)).Absolute().Size(1, 1).Role(ui.RoleAlert).Label(a.text).IgnoreInput(true)
		}
	})
	region.Draw(func(_ *ui.Painter, _ ui.Rect) {
		// A discarded build pass must not consume an announcement.
		clear(s.alerts)
		s.alerts = s.alerts[:0]
		for _, a := range alerts {
			s.alerts = append(s.alerts, a.text)
			if a.entry.version == a.version {
				a.entry.announced = true
			}
		}
	})
	if len(alerts) != 0 || retry {
		c.Invalidate()
	}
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
