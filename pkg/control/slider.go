package control

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/egoist/mygo/i18n"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// SliderLimits describes the range and spacing between thumbs.
type SliderLimits struct {
	Min, Max, Step, MinGap float64
	MinStepsBetweenValues  int
}

// SliderValueFormat supplies a locale, number options or custom accessible text.
type SliderValueFormat struct {
	Locale  string
	Options *i18n.NumberOptions
	Text    func(index int, value float64) string
}

type SliderProps struct {
	// Min and Max default to 0 and 100 when both are zero. Reversed bounds
	// are accepted. Step <= 0 permits continuous pointer input.
	Min, Max, Step float64
	// LimitsSource binds live bounds, steps and gaps when supplied.
	LimitsSource func() SliderLimits
	// LargeStep sets the increment for Page Up/Down and Shift+arrows.
	// A non-positive or non-finite value uses the automatic increment.
	LargeStep       float64
	LargeStepSource func() float64
	Label           string
	Disabled        bool
	// DisabledSource allows disabling a mounted slider and cancels its drag.
	DisabledSource func() bool
	// DefaultValues is read once when mounting without a binding. Slider
	// needs one value, RangeSlider needs two, and SliderValues uses the list.
	DefaultValues []float64
	// Invalid marks application validation independently of impossible numeric
	// constraints. It preserves keyboard/pointer editing of a valid domain.
	Invalid  bool
	Vertical bool
	// ThumbAlignment defaults to SliderThumbInset, which keeps the whole thumb
	// inside the track. SliderThumbCenter centers it on the endpoints.
	ThumbAlignment       SliderThumbAlignment
	ThumbAlignmentSource func() SliderThumbAlignment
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
	ThumbLabel  func(index int) string
	// Locale and Format opt into localized accessible value text. Format
	// uses the window's format locale when Locale is empty.
	Locale string
	Format *i18n.NumberOptions
	// FormatValue supplies accessible value text; the numeric range remains
	// available to assistive technology independently of this text.
	FormatValue func(index int, value float64) string
	// FormatSource overrides Locale, Format and FormatValue while mounted.
	FormatSource func() SliderValueFormat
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

// Slider binds a single value. A nil signal uses the supplied default.
func Slider(value *ui.Signal[float64], p SliderProps) ui.Element {
	if value == nil {
		return slider(sliderDefaults(p.DefaultValues, 1), p)
	}
	return slider(sliderBinding{
		read:  func() []float64 { return []float64{value.Get()} },
		write: func(v []float64) { value.Set(v[0]) },
	}, p)
}

// RangeSlider selects two ordered endpoints from distinct signals.
func RangeSlider(low, high *ui.Signal[float64], p SliderProps) ui.Element {
	if low == nil && high == nil {
		return slider(sliderDefaults(p.DefaultValues, 2), p)
	}
	if low == nil || high == nil || low == high {
		return slider(sliderBinding{}, p)
	}
	return slider(sliderBinding{
		read:  func() []float64 { return []float64{low.Get(), high.Get()} },
		write: func(v []float64) { low.Set(v[0]); high.Set(v[1]) },
	}, p)
}

// SliderValues binds an ordered list. Invalid configurations render a
// non-interactive track with accessible validation feedback.
func SliderValues(values *ui.Signal[[]float64], p SliderProps) ui.Element {
	if values == nil {
		return slider(sliderBinding{defaults: p.DefaultValues}, p)
	}
	return slider(boundSliderSlice(values), p)
}

func sliderDefaults(values []float64, count int) sliderBinding {
	if len(values) != count {
		return sliderBinding{}
	}
	return sliderBinding{defaults: values}
}

func boundSliderSlice(values *ui.Signal[[]float64]) sliderBinding {
	return sliderBinding{read: values.Get, write: func(v []float64) { values.Set(slices.Clone(v)) }}
}

type sliderBinding struct {
	read     func() []float64
	write    func([]float64)
	defaults []float64
}

type sliderDrag struct {
	before                         []float64
	index, start                   int
	last                           SliderChange
	lastPointer, grabOffset, cross float32
	pending, grabbed               bool
	move                           func()
}

const sliderTouchSlop = 8

type sliderDomain struct {
	lo, hi, step, gap float64
	invalid           bool
}

func slider(binding sliderBinding, p SliderProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	readTokens := theme.TokensSource()
	type sliderAppearance struct {
		tokens theme.Tokens
		style  sliderStyle
	}
	appearance := ui.NewMemo(func() sliderAppearance {
		current := tokens
		if readTokens != nil {
			current = readTokens()
		}
		return sliderAppearance{*current, sliderStyleOf(current.Style)}
	})
	if binding.read == nil {
		binding = boundSliderSlice(ui.NewSignalFunc(slices.Clone(binding.defaults), slices.Equal))
	}
	type model struct {
		values []float64
		domain sliderDomain
	}
	read := func() model {
		values := slices.Clone(binding.read())
		current := p
		if p.LimitsSource != nil {
			limits := p.LimitsSource()
			current.Min, current.Max, current.Step = limits.Min, limits.Max, limits.Step
			current.MinGap, current.MinStepsBetweenValues = limits.MinGap, limits.MinStepsBetweenValues
		}
		return model{values, sliderLimits(current, len(values))}
	}
	equal := func(a, b model) bool { return a.domain == b.domain && slices.Equal(a.values, b.values) }
	raw := ui.NewMemoFunc(read, equal)
	state := ui.NewMemoFunc(func() model {
		current := raw.Get()
		values, domain := slices.Clone(current.values), current.domain
		if domain.invalid {
			for i, value := range values {
				values[i] = finiteClamp(value, domain.lo, domain.hi)
			}
		} else {
			domain.normalize(values)
		}
		return model{values, domain}
	}, equal)
	normalize := func(current model) {
		if current.domain.invalid {
			return
		}
		normalized := current.domain.normalize(slices.Clone(current.values))
		if !slices.Equal(normalized, current.values) {
			binding.write(normalized)
		}
	}
	initialized, pending, mounted := false, false, true
	ui.OnCleanup(func() { mounted = false })
	ui.WatchFunc(raw.Get, func(current, _ model) {
		if !initialized {
			initialized = true
			normalize(current)
			return
		}
		if !pending && !current.domain.invalid && !slices.Equal(current.values, state.Peek().values) {
			// A range may receive both endpoint updates before the next frame.
			// Reconcile the latest pair so neither update normalizes the other early.
			pending = true
			c.Post(func() {
				pending = false
				if mounted {
					normalize(raw.Peek())
				}
			})
		}
	}, equal)

	disabled := func() bool {
		m := state.Get()
		return p.Disabled || p.DisabledSource != nil && p.DisabledSource() || m.domain.invalid || m.domain.lo == m.domain.hi || len(m.values) == 0
	}
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() || state.Get().domain.invalid }
	root := ui.Box().Role(ui.RoleGroup).Label(p.Label).Disabled(disabled).Invalid(invalid).
		Style(mygostyle.NoShrink(true), mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.Disabled(mygostyle.Cursor(mygostyle.CursorNotAllowed)))
	crossSize := func() float32 {
		look := appearance.Get().style
		return max(20, look.thumbCross+2*look.hitSlop)
	}
	axis, orientation := mygostyle.Horizontal, ui.Horizontal
	if p.Vertical {
		axis, orientation = mygostyle.Vertical, ui.Vertical
		root.Style(mygostyle.Width(crossSize), mygostyle.Height(160))
	} else {
		root.Style(mygostyle.Height(crossSize), mygostyle.Width(mygostyle.Fill))
	}
	root.Orientation(orientation)
	readingDirection := ui.NewMemo(c.Direction)
	readingDirection.Peek()
	rtl := func() bool { return !p.Vertical && readingDirection.Get() == ui.RightToLeft }
	reversed := func() bool { return p.Vertical || rtl() }
	inset := func() float32 {
		alignment := p.ThumbAlignment
		if p.ThumbAlignmentSource != nil {
			alignment = p.ThumbAlignmentSource()
		}
		if alignment == SliderThumbCenter {
			return 0
		}
		return appearance.Get().style.thumbLength / 2
	}
	fractionAt := func(value float64, d sliderDomain) float32 {
		fraction := float32(d.fraction(value))
		if reversed() {
			return 1 - fraction
		}
		return fraction
	}
	position := func(value float64, d sliderDomain, size float32) float32 {
		edge := inset()
		return edge + fractionAt(value, d)*max(0, size-2*edge)
	}
	size := root.Size()
	dragIndex := ui.NewSignal(-1)
	front := ui.NewSignal(-1)
	pointerFocus := ui.NewSignal(-1)
	var drag *sliderDrag
	thumbs := make(map[int]ui.Element)
	focus := func(index int) {
		front.Set(index)
		pointerFocus.Set(index)
		if target := thumbs[index]; target.Valid() && !target.Focused() {
			target.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	change := func(m model, v []float64, thumb int, reason SliderChangeReason) (SliderChange, bool) {
		edit := SliderChange{Values: v, ThumbIndex: thumb, Reason: reason}
		if !allowSliderChange(m.values, edit, p.OnBeforeValueChange) {
			return SliderChange{}, false
		}
		binding.write(v)
		root.SetChanged()
		if p.OnValueChange != nil {
			p.OnValueChange(edit.snapshot())
		}
		return edit, true
	}
	committed := func(edit SliderChange) {
		if edit.Values != nil && p.OnValueCommitted != nil {
			p.OnValueCommitted(edit.snapshot())
		}
	}
	release := func() { drag = nil; dragIndex.Set(-1) }
	type gestureLimits struct {
		domain   sliderDomain
		disabled bool
		inset    float32
	}
	ui.Watch(func() gestureLimits { return gestureLimits{state.Get().domain, disabled(), inset()} }, func(current, previous gestureLimits) {
		if drag == nil {
			return
		}
		m := state.Peek()
		if current.disabled || current.domain != previous.domain || drag.index >= len(m.values) {
			release()
		} else if current.inset != previous.inset {
			bounds := size.Get()
			extent := bounds.Width
			if p.Vertical {
				extent = bounds.Height
			}
			drag.grabOffset = drag.lastPointer - position(m.values[drag.index], m.domain, extent)
		}
	})
	pointer := func(ev ui.PointerEvent) {
		if ev.Button != 0 || disabled() {
			release()
			return
		}
		m := state.Get()
		if drag != nil && len(m.values) != len(drag.before) {
			release()
		}
		if ev.Kind == ui.PointerCancel {
			if drag != nil {
				if _, restored := change(m, drag.before, drag.start, SliderChangeCancel); restored {
					focus(drag.start)
				}
				release()
			}
			return
		}
		x, y, ok := root.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !ok {
			return
		}
		bounds := size.Get()
		at, extent, cross, across := x, bounds.Width, y, bounds.Height
		if p.Vertical {
			at, extent, cross, across = y, bounds.Height, x, bounds.Width
		}
		move := func(reason SliderChangeReason) {
			m := state.Get()
			if drag == nil || len(m.values) != len(drag.before) || disabled() {
				return
			}
			edge := inset()
			fraction := float64((at - drag.grabOffset - edge) / max(float32(1), extent-2*edge))
			if reversed() {
				fraction = 1 - fraction
			}
			fraction = max(0, min(1, fraction))
			d := m.domain
			target := d.lo*(1-fraction) + d.hi*fraction
			index := drag.index
			var next []float64
			switch p.ThumbCollision {
			case SliderThumbPush:
				next = d.push(m.values, index, target, nil)
			case SliderThumbSwap:
				next, index = d.swap(m.values, drag.before, index, target)
			default:
				next = d.move(m.values, index, target)
			}
			if edit, applied := change(m, next, index, reason); applied {
				drag.last = edit
				if index != drag.index {
					drag.index = index
					dragIndex.Set(index)
					focus(index)
				}
			}
		}
		switch ev.Kind {
		case ui.PointerPress:
			offset := func(value float64) float32 { return at - position(value, m.domain, extent) }
			look := appearance.Get()
			radius := sliderCorner(look.style.thumbRadius, look.tokens.Radius, min(look.style.thumbLength, look.style.thumbCross))
			index, grab, grabbed := sliderPressTarget(m.values, front.Peek(), m.domain.hi, offset, look.style.grabLimit(cross-across/2, radius))
			touch := ev.Pointer == ui.PointerTouch || ev.Pointer == ui.PointerMouse && c.Preferences().Pointer == ui.PointerCoarse
			drag = &sliderDrag{before: slices.Clone(m.values), index: index, start: index, lastPointer: at, grabOffset: grab,
				cross: cross, pending: touch, grabbed: grabbed}
			dragIndex.Set(index)
			focus(index)
			if !touch && !grabbed {
				move(SliderChangeTrackPress)
			}
		case ui.PointerMove:
			if drag == nil {
				return
			}
			if drag.pending {
				along, perpendicular := math.Abs(float64(at-drag.lastPointer)), math.Abs(float64(cross-drag.cross))
				if perpendicular > along || perpendicular == along && !p.Vertical || math.Hypot(along, perpendicular) < sliderTouchSlop {
					return
				}
				drag.pending = false
			}
			if at != drag.lastPointer {
				drag.lastPointer = at
				if ev.Pointer == ui.PointerTouch || ev.Pointer == ui.PointerMouse && c.Preferences().Pointer == ui.PointerCoarse {
					// A canceled native touch can send a final move before cancel.
					// Apply the move after the event so it can be discarded together.
					active := drag
					if drag.move == nil {
						c.Post(func() {
							if drag == active && active.move != nil {
								apply := active.move
								active.move = nil
								apply()
							}
						})
					}
					drag.move = func() { move(SliderChangeDrag) }
				} else {
					move(SliderChangeDrag)
				}
			}
		case ui.PointerRelease:
			if drag == nil {
				return
			}
			if drag.pending && !drag.grabbed {
				move(SliderChangeTrackPress)
			} else if !drag.pending && at != drag.lastPointer {
				move(SliderChangeDrag)
			} else if drag.move != nil {
				drag.move()
			}
			committed(drag.last)
			release()
		}
	}
	root.DragAxis(axis).OnPointer(pointer)
	keyStep := func(d sliderDomain) float64 {
		if d.step > 0 {
			return d.step
		}
		return d.hi/100 - d.lo/100
	}
	keyboard := func(index int, event ui.KeyEvent) bool {
		m := state.Get()
		if disabled() || index >= len(m.values) || event.Mods&^ui.Shift != 0 {
			return false
		}
		d := m.domain
		step := keyStep(d)
		large := p.LargeStep
		if p.LargeStepSource != nil {
			large = p.LargeStepSource()
		}
		if !finite(large) || large <= 0 {
			large = max(step, d.hi/10-d.lo/10)
		}
		if event.Mods&ui.Shift != 0 {
			step = large
		}
		key := event.Key
		if rtl() && (key == ui.KeyLeft || key == ui.KeyRight) {
			if key == ui.KeyLeft {
				key = ui.KeyRight
			} else {
				key = ui.KeyLeft
			}
		}
		next := m.values[index]
		switch key {
		case ui.KeyLeft, ui.KeyDown:
			next -= step
		case ui.KeyRight, ui.KeyUp:
			next += step
		case ui.KeyPageDown:
			next -= large
		case ui.KeyPageUp:
			next += large
		case ui.KeyHome:
			next, _ = d.bounds(m.values, index)
		case ui.KeyEnd:
			_, next = d.bounds(m.values, index)
		default:
			return false
		}
		if edit, applied := change(m, d.move(m.values, index, next), index, SliderChangeKeyboard); applied {
			committed(edit)
		}
		return true
	}
	valueFormat := ui.NewMemoFunc(func() SliderValueFormat {
		if p.FormatSource != nil {
			return p.FormatSource()
		}
		return SliderValueFormat{Locale: p.Locale, Options: p.Format, Text: p.FormatValue}
	}, nil)
	formatter := ui.NewMemo(func() *i18n.NumberFormatter {
		format := valueFormat.Get()
		if format.Text != nil || format.Locale == "" && format.Options == nil {
			return nil
		}
		var options i18n.NumberOptions
		if format.Options != nil {
			options = *format.Options
		}
		locale := format.Locale
		if locale == "" {
			locale = c.Region().Get().Locale
			if locale == "" {
				locale = c.Locale()
			}
		}
		return i18n.NewNumberFormatter(locale, options)
	})
	slots := ui.NewMemoFunc(func() []int {
		out := make([]int, len(state.Get().values))
		for i := range out {
			out[i] = i
		}
		return out
	}, slices.Equal)
	edge := func() mygostyle.Length { return mygostyle.Px(inset()) }
	root.Children(func() {
		travel := ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0))
		if p.Vertical {
			travel.Style(mygostyle.Top(edge), mygostyle.Bottom(edge))
		} else {
			travel.Style(mygostyle.Left(edge), mygostyle.Right(edge))
		}
		travel.Children(func() {
			ui.For(slots, func(index int) int { return index }, func(i int) {
				key := any(i)
				if i < len(p.ThumbIDs) && p.ThumbIDs[i] != "" {
					key = p.ThumbIDs[i]
				}
				thumb := ui.Box().Key(key).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Cursor(mygostyle.CursorPointer),
					mygostyle.When(func() bool { return front.Get() == i }, mygostyle.ZIndex(1)),
					mygostyle.Dynamic(func() mygostyle.Attr {
						look := appearance.Get()
						return look.style.thumbAttributes(look.tokens, p.Vertical, dragIndex.Get() == i, pointerFocus.Get() != i, motion.ReducedIn(c))
					}),
				).Focusable().Role(ui.RoleSlider).Label(func() string { return sliderThumbLabel(p, i, len(state.Get().values)) }).
					Disabled(disabled).DimDisabled(false).Invalid(invalid).FocusRing(false).Orientation(orientation).
					DragAxis(axis).OnPointer(pointer).OnKey(func(k ui.KeyEvent) bool {
					pointerFocus.Set(-1)
					return keyboard(i, k)
				}).
					OnFocus(func(on bool) {
						if on {
							front.Set(i)
						} else if pointerFocus.Peek() == i {
							pointerFocus.Set(-1)
						}
					})
				thumbs[i] = thumb
				ui.OnCleanup(func() {
					if thumbs[i] == thumb {
						delete(thumbs, i)
					}
				})
				value := func() float64 {
					values := state.Get().values
					if i >= len(values) {
						return 0
					}
					return values[i]
				}
				offset := func() mygostyle.Length {
					m := state.Get()
					return mygostyle.Percent(100 * fractionAt(value(), m.domain))
				}
				if p.Vertical {
					thumb.Style(mygostyle.Top(offset), mygostyle.Left(mygostyle.Percent(50)))
				} else {
					thumb.Style(mygostyle.Left(offset), mygostyle.Top(mygostyle.Percent(50)))
				}
				thumb.Value(func() string {
					v := value()
					if custom := valueFormat.Get().Text; custom != nil {
						return custom(i, v)
					}
					if number := formatter.Get(); number != nil {
						return number.Format(v)
					}
					return strconv.FormatFloat(v, 'f', -1, 64)
				})
				type accessRange struct{ low, high, value, step float64 }
				ui.Watch(func() accessRange {
					m := state.Get()
					if i >= len(m.values) {
						return accessRange{}
					}
					lo, hi := m.domain.reachableBounds(m.values, i)
					return accessRange{lo, hi, m.values[i], keyStep(m.domain)}
				}, func(bounds, _ accessRange) { thumb.Range(bounds.low, bounds.high, bounds.value).Step(bounds.step) })
			})
		})
	})
	layoutRTL := ui.NewMemo(rtl)
	trackInset := ui.NewMemo(inset)
	ui.Effect(func() { state.Get(); layoutRTL.Get(); trackInset.Get(); appearance.Get(); root.Repaint() })
	root.Draw(func(pt *ui.Painter, r ui.Rect) {
		model := state.Peek()
		values, d, rtl := model.values, model.domain, layoutRTL.Peek()
		inset := trackInset.Peek()
		look := appearance.Peek()
		t, style := look.tokens, look.style
		trackColor := t.Muted
		if style.trackAlpha > 0 {
			trackColor = t.Input.Alpha(style.trackAlpha)
		}
		trackRadius := sliderCorner(style.trackRadius, t.Radius, style.trackSize)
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
			travel := max(float32(0), r.H-2*inset)
			y0, y1 := r.Y+inset+(1-f1)*travel, r.Y+inset+(1-f0)*travel
			if len(values) == 1 {
				y1 = r.Y + r.H
			}
			track = ui.Rect{X: r.X + r.W/2 - halfTrack, Y: r.Y, W: style.trackSize, H: r.H}
			fill = ui.Rect{X: track.X, Y: y0, W: track.W, H: y1 - y0}
		} else {
			if rtl {
				f0, f1 = 1-f1, 1-f0
			}
			travel := max(float32(0), r.W-2*inset)
			x0, x1 := r.X+inset+f0*travel, r.X+inset+f1*travel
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
		if len(values) > 0 {
			pt.Clip(track, trackRadius, func() { pt.Fill(fill, t.Primary, 0) })
		}
	})
	return root
}

func sliderThumbLabel(p SliderProps, i, count int) string {
	if p.ThumbLabel != nil {
		if label := p.ThumbLabel(i); label != "" {
			return label
		}
	}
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
