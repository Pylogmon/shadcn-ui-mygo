package control

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SliderProps struct {
	// Min and Max default to 0 and 100 when both are zero. Reversed bounds
	// are accepted. Step <= 0 permits continuous pointer input.
	Min, Max, Step float64
	// LargeStep sets the increment for Page Up/Down and Shift+arrows.
	// A non-positive or non-finite value uses the automatic increment.
	LargeStep float64
	Label     string
	Disabled  bool
	// DefaultValues is read once when mounting without a binding. Slider
	// needs one value, RangeSlider needs two, and SliderValues uses the list.
	DefaultValues []float64
	// Invalid marks application validation independently of impossible numeric
	// constraints. It preserves keyboard/pointer editing of a valid domain.
	Invalid  bool
	Vertical bool
	// ThumbAlignment defaults to SliderThumbInset, which keeps the whole thumb
	// inside the track. SliderThumbCenter centers it on the endpoints.
	ThumbAlignment SliderThumbAlignment
	// Ordered values keep the larger of these two gaps;
	// a positive Step rounds the gap up to a whole number of steps.
	MinGap                float64
	MinStepsBetweenValues int
	// ThumbCollision controls pointer collisions. The zero value preserves
	// the existing stop-at-neighbor behavior. Keyboard edits keep their slot.
	ThumbCollision SliderThumbCollision
	// Thumbs keep their ordered slot identity, even when values meet. IDs
	// optionally give slots explicit, unique identities across list edits.
	ThumbIDs    []string
	ThumbLabels []string
	// Locale and Format opt into localized accessible value text. Format
	// uses the window's format locale when Locale is empty.
	Locale string
	Format *i18n.NumberOptions
	// FormatValue supplies accessible value text; the numeric range remains
	// available to assistive technology independently of this text.
	FormatValue func(index int, value float64) string
	// OnBeforeValueChange decides whether to apply a user proposal. Touch taps
	// propose a value after the native release confirms the tap.
	OnBeforeValueChange func(SliderChange) bool
	// OnValueChange reports each applied edit, including a canceled drag's
	// restoration. OnValueCommitted reports the final pointer edit on release
	// or an applied keyboard edit. Both run in the current build.
	OnValueChange    func(SliderChange)
	OnValueCommitted func(SliderChange)
}

// SliderThumbAlignment controls the thumb's alignment to the track endpoints.
type SliderThumbAlignment uint8

const (
	SliderThumbInset SliderThumbAlignment = iota
	SliderThumbCenter
)

// SliderThumbCollision describes how pointer edits interact with adjacent thumbs.
type SliderThumbCollision uint8

const (
	SliderThumbStop SliderThumbCollision = iota
	SliderThumbPush
	SliderThumbSwap
)

// SliderChangeReason identifies what produced a slider value.
type SliderChangeReason uint8

const (
	SliderChangeTrackPress SliderChangeReason = iota + 1
	SliderChangeDrag
	SliderChangeKeyboard
	SliderChangeCancel
)

// SliderChange contains an ordered snapshot for any of the slider entry
// points. Callbacks can retain or modify Values independently.
type SliderChange struct {
	Values     []float64
	ThumbIndex int
	Reason     SliderChangeReason
}

func (edit SliderChange) snapshot() SliderChange {
	edit.Values = slices.Clone(edit.Values)
	return edit
}

func allowSliderChange(current []float64, edit SliderChange, before func(SliderChange) bool) bool {
	return !slices.Equal(current, edit.Values) &&
		(before == nil || edit.Reason == SliderChangeCancel || before(edit.snapshot()))
}

// Slider is a single native focusable slider thumb with shadcn styling.
func Slider(c *ui.Context, value *float64, p SliderProps) ui.Element {
	if value == nil {
		return slider(c, sliderDefaults(p.DefaultValues, 1), p)
	}
	return slider(c, sliderBinding{
		read:  func() []float64 { return []float64{*value} },
		write: func(v []float64) { *value = v[0] },
	}, p)
}

// RangeSlider selects two ordered endpoints. A bound range requires two
// distinct pointers. Two nil pointers allow component-owned defaults.
func RangeSlider(c *ui.Context, low, high *float64, p SliderProps) ui.Element {
	if low == nil && high == nil {
		return slider(c, sliderDefaults(p.DefaultValues, 2), p)
	}
	return slider(c, sliderBinding{
		read: func() []float64 {
			if low == nil || high == nil || low == high {
				return nil
			}
			return []float64{*low, *high}
		},
		write: func(v []float64) { *low, *high = v[0], v[1] },
	}, p)
}

// SliderValues selects an arbitrary number of ordered values. External values
// are sorted, clamped and snapped without reporting a user change. An empty
// slice renders an inert track. Impossible gap constraints are disabled and
// exposed as invalid rather than silently reducing the requested gap.
func SliderValues(c *ui.Context, values *[]float64, p SliderProps) ui.Element {
	if values == nil {
		return slider(c, sliderBinding{defaults: p.DefaultValues}, p)
	}
	return slider(c, boundSliderSlice(values), p)
}

func sliderDefaults(values []float64, count int) sliderBinding {
	if len(values) != count {
		return sliderBinding{}
	}
	return sliderBinding{defaults: values}
}

func boundSliderSlice(values *[]float64) sliderBinding {
	return sliderBinding{
		read:  func() []float64 { return slices.Clone(*values) },
		write: func(v []float64) { copy(*values, v) },
	}
}

type sliderBinding struct {
	read     func() []float64
	write    func([]float64)
	defaults []float64
}

type sliderState struct {
	width, height float32
	thumbInset    float32
	dragging      int
	dragStart     int
	focused       int
	focus         bool
	changed       bool
	before        []float64
	last          SliderChange
	lastPointer   float32
	grabOffset    float32
	touch         sliderTouchGesture
	notifications []sliderNotification
}

type sliderTouchGesture struct {
	active, pending, grabbed, releaseSeen bool
	cross                                 float32
	release                               ui.InputEvent
}

type sliderNotification struct {
	change    SliderChange
	committed bool
}

const sliderTouchSlop = 8 // DIPs used by MyGo to distinguish a press from a pan.

func (s *sliderState) endDrag() {
	s.dragging, s.before, s.last = -1, nil, SliderChange{}
	s.grabOffset = 0
	s.touch = sliderTouchGesture{}
}

type sliderDomain struct {
	lo, hi, step, gap float64
	invalid           bool
}

func sliderRingProgress(thumb ui.Element, target float32, duration time.Duration) float32 {
	const ring = "slider-ring"
	previous := ui.Local(thumb, ring, func() float32 { return target })
	if duration <= 0 {
		*previous = target
		return thumb.Jump(ring, target)
	}
	transition := ui.Animation{Duration: duration, Ease: ui.CubicBezier(.4, 0, .2, 1)}
	if *previous != target {
		current := thumb.AnimateTo(ring, *previous, transition)
		// The endpoints are 0 and 1, so the remaining distance is the CSS
		// shortening factor when an in-flight transition reverses.
		distance := max(target-current, current-target)
		transition.Duration = max(time.Nanosecond, time.Duration(float64(transition.Duration)*float64(distance)))
		*previous = target
	}
	return thumb.AnimateTo(ring, target, transition)
}

func slider(c *ui.Context, binding sliderBinding, p SliderProps) ui.Element {
	t := theme.TokensOf(c)
	style := sliderStyleOf(t.Style)
	root := ui.Box(c).Role(ui.RoleGroup).Label(p.Label).Shrink(0).Cursor(ui.CursorPointer)
	if binding.read == nil {
		local := ui.Local(root, "shadcn.slider.values", func() []float64 { return slices.Clone(binding.defaults) })
		binding = boundSliderSlice(local)
	}
	values := binding.read()
	d := sliderLimits(p, len(values))
	if !d.invalid && len(values) > 0 {
		values = d.normalize(values)
		binding.write(values)
	}
	// Even an invalid domain has finite display/accessibility metadata.
	if d.invalid {
		for i, v := range values {
			values[i] = finiteClamp(v, d.lo, d.hi)
		}
	}
	disabled := p.Disabled || d.invalid || d.lo == d.hi || len(values) == 0
	invalid := fieldInputInvalid(c, p.Invalid) || d.invalid
	root.Disabled(disabled).Invalid(invalid)
	crossSize := max(20, style.thumbCross+2*style.hitSlop)
	if p.Vertical {
		root.Width(crossSize).Height(160).Orientation(ui.Vertical)
	} else {
		root.Height(crossSize).FillWidth().Orientation(ui.Horizontal)
	}
	if disabled {
		root.DimDisabled(false).Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	st := ui.Local(root, "shadcn.slider", func() sliderState { return sliderState{dragging: -1, focused: -1} })
	if disabled || st.dragging >= 0 && len(st.before) != len(values) {
		st.endDrag()
	}
	rtl := c.Direction() == ui.RightToLeft && !p.Vertical
	reversed := p.Vertical || rtl
	thumbAlong, thumbAcross := style.thumbLength/2, style.thumbCross/2
	thumbRadius := sliderCorner(style.thumbRadius, t.Radius, min(style.thumbLength, style.thumbCross))
	thumbInset := thumbAlong
	if p.ThumbAlignment == SliderThumbCenter {
		thumbInset = 0
	}
	position := func(value float64, size float32) float32 {
		fraction := float32(d.fraction(value))
		if reversed {
			fraction = 1 - fraction
		}
		return thumbInset + fraction*(size-2*thumbInset)
	}
	if st.dragging >= 0 && st.thumbInset != thumbInset {
		// A new thumb length changes the usable travel. Keep the pointer's
		// current grip relative to the accepted value during a style change.
		size := st.width
		if p.Vertical {
			size = st.height
		}
		st.grabOffset = st.lastPointer - position(values[st.dragging], size)
	}
	st.thumbInset = thumbInset
	count := len(values)
	ringDuration := style.ringDuration
	if disabled || motion.Reduced(c) {
		ringDuration = 0
	}
	// Native pointer capture includes cancellation and moves beyond the control.
	input := func(ev ui.InputEvent) bool {
		if disabled || ev.Button != 0 && ev.Kind != ui.InputPointerMove {
			return false
		}
		current := binding.read()
		if len(current) != count {
			st.endDrag()
			return false
		}
		pointer, size, cross, crossSize := ev.X, st.width, ev.Y, st.height
		if p.Vertical {
			pointer, size, cross, crossSize = ev.Y, st.height, ev.X, st.width
		}
		at := func() float64 {
			f := float64((pointer - st.grabOffset - thumbInset) / max(float32(1), size-2*thumbInset))
			if reversed {
				f = 1 - f
			}
			f = max(0, min(1, f))
			return d.lo*(1-f) + d.hi*f
		}
		change := func(v []float64, thumb int, reason SliderChangeReason) {
			edit := SliderChange{Values: v, ThumbIndex: thumb, Reason: reason}
			if allowSliderChange(current, edit, p.OnBeforeValueChange) {
				binding.write(v)
				st.changed = true
				if thumb != st.dragging {
					st.dragging, st.focused, st.focus = thumb, thumb, true
				}
				if p.OnValueChange != nil {
					st.notifications = append(st.notifications, sliderNotification{change: edit})
				}
				if reason != SliderChangeCancel {
					st.last = edit
				}
			}
		}
		move := func(reason SliderChangeReason) {
			index, target := st.dragging, at()
			switch p.ThumbCollision {
			case SliderThumbPush:
				change(d.push(current, index, target, nil), index, reason)
			case SliderThumbSwap:
				values, index := d.swap(current, st.before, index, target)
				change(values, index, reason)
			default:
				change(d.move(current, index, target), index, reason)
			}
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			st.before = slices.Clone(current)
			st.last = SliderChange{}
			st.lastPointer = pointer
			offset := func(value float64) float32 { return pointer - position(value, size) }
			across := cross - crossSize/2
			var grabbed bool
			st.dragging, st.grabOffset, grabbed = sliderPressTarget(current, st.focused, d.hi, offset, style.grabLimit(across, thumbRadius))
			touch := ev.Pointer == ui.PointerTouch
			st.touch = sliderTouchGesture{active: touch, pending: touch, grabbed: grabbed, cross: cross}
			st.dragStart = st.dragging
			st.focused, st.focus = st.dragging, true
			if !grabbed && !touch {
				move(SliderChangeTrackPress)
			}
			return true
		case ui.InputPointerMove:
			if st.dragging < 0 || st.touch.release.Kind == ui.InputPointerUp {
				return false
			}
			if st.touch.pending {
				// Until the native touch slop is crossed, a small sideways
				// movement may still become an ancestor scroll gesture.
				along := math.Abs(float64(pointer - st.lastPointer))
				across := math.Abs(float64(cross - st.touch.cross))
				if across > along || across == along && !p.Vertical || math.Hypot(along, across) < sliderTouchSlop {
					return true
				}
				st.touch.pending = false
			}
			if pointer != st.lastPointer {
				st.lastPointer = pointer
				move(SliderChangeDrag)
			}
			return true
		case ui.InputPointerUp:
			if st.dragging < 0 {
				return false
			}
			if ev.Canceled {
				change(st.before, st.dragStart, SliderChangeCancel)
				if st.focused != st.dragStart {
					st.focused, st.focus = st.dragStart, true
				}
			} else {
				// Native release can follow a move to the same coordinate.
				// Keep a rejected last proposal from being offered twice.
				if st.touch.pending && !st.touch.grabbed {
					move(SliderChangeTrackPress)
				} else if !st.touch.pending && pointer != st.lastPointer {
					move(SliderChangeDrag)
				}
				if st.last.Values != nil && p.OnValueCommitted != nil {
					st.notifications = append(st.notifications, sliderNotification{change: st.last, committed: true})
				}
			}
			st.endDrag()
			return true
		}
		return false
	}
	root.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && st.touch.active && !ev.Canceled {
			st.touch.release = ev
			return true
		}
		return input(ev)
	})
	if !disabled {
		// Let MyGo route an along-axis finger gesture to the slider even in
		// a scroll view. The slider's value, rather than the box, moves.
		axis := ui.Horizontal
		if p.Vertical {
			axis = ui.Vertical
		}
		root.Draggable(nil, ui.DraggableOptions{Axis: axis, Bounds: &ui.Rect{}, Rigid: true}).Dragged()
		root.ObserveInput(func(ev ui.InputEvent) {
			if st.touch.active && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
				st.touch.releaseSeen = !ev.Canceled
			}
		})
		if st.touch.release.Kind == ui.InputPointerUp {
			if _, held := root.PressedButton(); held {
				c.Invalidate() // MyGo still has the last move to deliver.
			} else {
				// MyGo also sends PointerUp when it hands the finger off. An
				// actual release appears in ObserveInput when over the slider,
				// or as DragEnded when a captured drag finishes outside it.
				_, _, released := root.DragEnded()
				ev := st.touch.release
				ev.Canceled = !released && !st.touch.releaseSeen
				input(ev)
				values = binding.read()
			}
		}
	}
	if st.changed {
		root.SetChanged()
		st.changed = false
	}
	keyStep := d.step
	if keyStep <= 0 {
		keyStep = d.hi/100 - d.lo/100
	}
	largeStep := p.LargeStep
	if !finite(largeStep) || largeStep <= 0 {
		largeStep = max(keyStep, d.hi/10-d.lo/10)
	}
	var numberFormatter *i18n.NumberFormatter
	if p.FormatValue == nil && (p.Locale != "" || p.Format != nil) {
		locale := p.Locale
		if locale == "" {
			locale = c.Region().Locale
			if locale == "" {
				locale = c.Locale()
			}
		}
		var options i18n.NumberOptions
		if p.Format != nil {
			options = *p.Format
		}
		numberFormatter = i18n.NewNumberFormatter(locale, options)
	}
	thumbWidth, thumbHeight := style.thumbLength, style.thumbCross
	if p.Vertical {
		thumbWidth, thumbHeight = thumbHeight, thumbWidth
	}
	thumbFill, thumbBorder := ui.RGB(255, 255, 255), t.Ring
	if style.primaryFill {
		thumbFill = t.Primary
	}
	if style.primaryBorder {
		thumbBorder = t.Primary
	}
	root.Children(func() {
		thumbs := make([]ui.Element, len(values))
		for i := range values {
			key := any(i)
			if i < len(p.ThumbIDs) && p.ThumbIDs[i] != "" {
				key = p.ThumbIDs[i]
			}
			thumb := ui.Box(c).Key(key).Absolute().Size(thumbWidth, thumbHeight).Focusable().
				Role(ui.RoleSlider).Label(sliderThumbLabel(p, i, len(values))).
				Disabled(disabled).DimDisabled(false).Invalid(invalid).FocusRing(false).
				Cursor(ui.CursorPointer).Radius(thumbRadius).Background(thumbFill)
			if style.border {
				thumb.Border(1, thumbBorder)
			}
			if style.raised {
				thumb.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, .1)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, .1)).
					Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, .1))
			} else if style.shadow {
				thumb.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .05))
			}
			thumbs[i] = thumb
			if thumb.Focused() && !st.focus {
				st.focused = i
			}
			if st.focus && st.focused == i && !disabled {
				thumb.Focus()
				st.focus = false
			}
			if !disabled {
				back, forth := ui.KeyLeft, ui.KeyRight
				if rtl {
					back, forth = forth, back
				}
				v, next, handled := values[i], values[i], true
				from, to := d.bounds(values, i)
				switch {
				case thumb.Shortcut(0, back), thumb.Shortcut(0, ui.KeyDown):
					next = v - keyStep
				case thumb.Shortcut(0, forth), thumb.Shortcut(0, ui.KeyUp):
					next = v + keyStep
				case thumb.Shortcut(0, ui.KeyPageDown), thumb.Shortcut(ui.Shift, back), thumb.Shortcut(ui.Shift, ui.KeyDown):
					next = v - largeStep
				case thumb.Shortcut(0, ui.KeyPageUp), thumb.Shortcut(ui.Shift, forth), thumb.Shortcut(ui.Shift, ui.KeyUp):
					next = v + largeStep
				case thumb.Shortcut(0, ui.KeyHome):
					next = from
				case thumb.Shortcut(0, ui.KeyEnd):
					next = to
				default:
					handled = false
				}
				if handled {
					updated := d.move(values, i, next)
					edit := SliderChange{Values: updated, ThumbIndex: i, Reason: SliderChangeKeyboard}
					if allowSliderChange(values, edit, p.OnBeforeValueChange) {
						values = updated
						binding.write(values)
						root.SetChanged()
						if p.OnValueChange != nil {
							st.notifications = append(st.notifications, sliderNotification{change: edit})
						}
						if p.OnValueCommitted != nil {
							st.notifications = append(st.notifications, sliderNotification{change: edit, committed: true})
						}
					}
				}
			}
		}
		// A thumb edited late in the group can change an earlier thumb's
		// range. Publish all metadata from the same accepted values.
		for i, thumb := range thumbs {
			from, to := d.reachableBounds(values, i)
			thumb.Range(from, to, values[i]).Step(keyStep)
			var text string
			switch {
			case p.FormatValue != nil:
				text = p.FormatValue(i, values[i])
			case numberFormatter != nil:
				text = numberFormatter.Format(values[i])
			default:
				text = strconv.FormatFloat(values[i], 'f', -1, 64)
			}
			thumb.Value(text)
			frac := float32(d.fraction(values[i]))
			if reversed {
				frac = 1 - frac
			}
			offset := thumbInset - thumbAlong - frac*(2*thumbInset)
			if p.Vertical {
				thumb.TopPercent(frac*100).Margin(offset, 0, 0, 0).
					LeftPercent(50).MarginX(-thumbAcross).Orientation(ui.Vertical)
			} else {
				thumb.LeftPercent(frac*100).Margin(0, 0, 0, offset).
					TopPercent(50).MarginY(-thumbAcross).Orientation(ui.Horizontal)
			}
			var ringTarget float32
			if !disabled && (thumb.Hovered() || thumb.FocusVisible() || style.activeRing && st.dragging == i) {
				ringTarget = 1
			}
			if ring := sliderRingProgress(thumb, ringTarget, ringDuration); ring > 0 {
				thumb.Shadow(0, 0, 0, style.ringWidth*ring, t.Ring.Alpha(style.ringAlpha*ring))
			}
		}
		if len(values) > 1 && st.focused >= 0 && st.focused < len(values) {
			thumbs[st.focused].ZIndex(1)
		}
	})
	trackColor := t.Muted
	if style.trackAlpha > 0 {
		trackColor = t.Input.Alpha(style.trackAlpha)
	}
	trackRadius := sliderCorner(style.trackRadius, t.Radius, style.trackSize)
	root.Draw(func(pt *ui.Painter, r ui.Rect) {
		st.width, st.height = r.W, r.H
		f0, f1 := float32(0), float32(0)
		if len(values) > 0 {
			f1 = float32(d.fraction(values[len(values)-1]))
			if len(values) > 1 {
				f0 = float32(d.fraction(values[0]))
			}
		}
		var track, fill ui.Rect
		halfTrack := style.trackSize / 2
		if p.Vertical {
			travel := max(float32(0), r.H-2*thumbInset)
			y0, y1 := r.Y+thumbInset+(1-f1)*travel, r.Y+thumbInset+(1-f0)*travel
			if len(values) == 1 {
				y1 = r.Y + r.H
			}
			track = ui.Rect{X: r.X + r.W/2 - halfTrack, Y: r.Y, W: style.trackSize, H: r.H}
			fill = ui.Rect{X: track.X, Y: y0, W: track.W, H: y1 - y0}
		} else {
			if rtl {
				f0, f1 = 1-f1, 1-f0
			}
			travel := max(float32(0), r.W-2*thumbInset)
			x0, x1 := r.X+thumbInset+f0*travel, r.X+thumbInset+f1*travel
			// A single-value fill starts at the track edge. A range fill
			// runs between the thumb centers.
			if len(values) == 1 {
				if rtl {
					x1 = r.X + r.W
				} else {
					x0 = r.X
				}
			}
			track = ui.Rect{X: r.X, Y: r.Y + r.H/2 - halfTrack, W: r.W, H: style.trackSize}
			fill = ui.Rect{X: x0, Y: track.Y, W: x1 - x0, H: track.H}
		}
		pt.Fill(track, trackColor, trackRadius)
		pt.Clip(track, trackRadius, func() { pt.Fill(fill, t.Primary, 0) })
	})
	notifications := st.notifications
	st.notifications = nil
	for _, note := range notifications {
		notify := p.OnValueChange
		if note.committed {
			notify = p.OnValueCommitted
		}
		if notify != nil {
			notify(note.change.snapshot())
		}
	}
	return root
}

func sliderThumbLabel(p SliderProps, i, count int) string {
	if i < len(p.ThumbLabels) && p.ThumbLabels[i] != "" {
		return p.ThumbLabels[i]
	}
	if count == 1 {
		return p.Label
	}
	suffix := fmt.Sprintf("Thumb %d", i+1)
	if count == 2 {
		suffix = []string{"minimum", "maximum"}[i]
	}
	if p.Label != "" {
		return p.Label + " " + suffix
	}
	return suffix
}

func sliderLimits(p SliderProps, count int) sliderDomain {
	d := sliderDomain{lo: p.Min, hi: p.Max, step: p.Step}
	if !finite(d.lo) || !finite(d.hi) {
		d.lo, d.hi, d.invalid = 0, 100, true
	}
	if d.lo == 0 && d.hi == 0 {
		d.hi = 100
	}
	if d.hi < d.lo {
		d.lo, d.hi = d.hi, d.lo
	}
	if !finite(d.step) || !finite(p.MinGap) {
		d.step, d.invalid = 0, true
	}
	d.step = max(0, d.step)
	d.gap = max(0, p.MinGap, float64(max(0, p.MinStepsBetweenValues))*d.step)
	if d.step > 0 && d.gap > 0 {
		// Multiplying a decimal step first can put an exact step count one
		// floating-point unit above its integer (3 * .1 / .1, for example).
		d.gap = math.Ceil(math.Nextafter(d.gap/d.step, math.Inf(-1))) * d.step
	}
	if !finite(d.gap) || count > 1 && d.gap > d.hi/float64(count-1)-d.lo/float64(count-1) {
		d.gap, d.invalid = 0, true
	}
	return d
}

func (d sliderDomain) normalize(v []float64) []float64 {
	for i := range v {
		v[i] = finiteClamp(v[i], d.lo, d.hi)
	}
	slices.Sort(v)
	// Walk backwards instead of multiplying gap by the number of slots:
	// the latter can overflow even when the endpoints themselves are finite.
	upper := make([]float64, len(v))
	limit := d.hi
	for i := len(v) - 1; i >= 0; i-- {
		upper[i] = limit
		limit -= d.gap
	}
	for i := range v {
		from, to := d.lo, upper[i]
		if i > 0 {
			from = max(from, v[i-1]+d.gap)
		}
		v[i] = d.snap(v[i], from, to)
	}
	return v
}

func (d sliderDomain) bounds(v []float64, i int) (float64, float64) {
	from, to := d.lo, d.hi
	if i > 0 {
		from = max(from, v[i-1]+d.gap)
	}
	if i+1 < len(v) {
		to = min(to, v[i+1]-d.gap)
	}
	return min(from, to), max(from, to)
}

// reachableBounds uses the same snapping as move at the Home and End targets.
// A neighboring thumb at an off-step endpoint can leave a fractional limit
// that the keyboard cannot reach.
func (d sliderDomain) reachableBounds(v []float64, i int) (float64, float64) {
	from, to := d.bounds(v, i)
	return d.snap(from, from, to), d.snap(to, from, to)
}

func (d sliderDomain) move(v []float64, i int, to float64) []float64 {
	result := slices.Clone(v)
	from, until := d.bounds(v, i)
	result[i] = d.snap(to, from, until)
	return result
}

func (d sliderDomain) push(values []float64, index int, target float64, restore []float64) []float64 {
	from, to := d.lo, d.hi
	// Reserve room for every other thumb. Repeated additions and subtractions
	// keep room calculations finite even when multiplying a gap would overflow.
	for range index {
		from += d.gap
	}
	for range len(values) - index - 1 {
		to -= d.gap
	}
	next := slices.Clone(values)
	next[index] = d.snap(target, from, to)
	for i := index + 1; i < len(next); i++ {
		if restore != nil {
			next[i] = min(next[i], restore[i])
		}
		next[i] = max(next[i], next[i-1]+d.gap)
	}
	for i := index - 1; i >= 0; i-- {
		if restore != nil {
			next[i] = max(next[i], restore[i])
		}
		next[i] = min(next[i], next[i+1]-d.gap)
	}
	return d.normalize(next)
}

func (d sliderDomain) swap(values, start []float64, index int, target float64) ([]float64, int) {
	target = d.snap(target, d.lo, d.hi)
	next := d.move(values, index, target)
	adjacent := index
	switch {
	case index+1 < len(values) && target > values[index] && target >= values[index+1]:
		adjacent++
	case index > 0 && target < values[index] && target <= values[index-1]:
		adjacent--
	default:
		return next, index
	}
	// Keep the departing thumb at its constrained position. Other slots can
	// recover space from the start of the drag as the active thumb moves back.
	restore := slices.Clone(start)
	restore[index] = next[index]
	return d.push(next, adjacent, target, restore), adjacent
}

func (d sliderDomain) snap(v, from, to float64) float64 {
	v = finiteClamp(v, from, to)
	if d.step <= 0 || v == d.hi {
		return v
	}
	n := (v - d.lo) / d.step
	if !finite(n) {
		return v // A sub-ulp step or overflowing span cannot be represented.
	}
	snapped := d.lo + math.Round(n)*d.step
	// Summing decimal gaps and constructing a step on the grid can put
	// the same mathematical value a little apart. Clamp that roundoff to
	// the actual bound instead of discarding an entire step.
	roundoff := d.step * 1e-12
	if from-snapped > roundoff {
		snapped = d.lo + math.Ceil((from-d.lo)/d.step)*d.step
	}
	if snapped-to > roundoff {
		snapped = d.lo + math.Floor((to-d.lo)/d.step)*d.step
	}
	return finiteClamp(snapped, from, to)
}

func (d sliderDomain) fraction(v float64) float64 {
	scale := max(math.Abs(d.lo), math.Abs(d.hi), 1)
	span := d.hi/scale - d.lo/scale
	if span == 0 {
		return 0
	}
	return max(0, min(1, (v/scale-d.lo/scale)/span))
}

func sliderPressTarget(values []float64, front int, maximum float64, offset func(float64) float32, grabLimit float32) (int, float32, bool) {
	grabbed := -1
	var grabOffset float32
	if front >= 0 && front < len(values) {
		along := offset(values[front])
		if along*along <= grabLimit {
			grabbed, grabOffset = front, along
		}
	}
	if grabbed < 0 {
		nearest, distance := len(values)-1, float32(math.Inf(1))
		for i := len(values) - 1; i >= 0; i-- {
			along := offset(values[i])
			if along*along <= grabLimit {
				grabbed, grabOffset = i, along
				break
			}
			if dist := max(along, -along); dist < distance {
				nearest, distance = i, dist
			}
		}
		if grabbed < 0 {
			return nearest, 0, false
		}
	}
	// The first thumb at a shared maximum can move back down the track.
	for grabbed > 0 && values[grabbed] == maximum && values[grabbed-1] == maximum {
		grabbed--
	}
	return grabbed, grabOffset, true
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func finiteClamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return max(lo, min(hi, v))
}
