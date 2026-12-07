package control

import (
	"fmt"
	"math"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// TextareaResizeState is caller-owned and can be saved with encoding/json.
// Height is in DIPs; zero retains native content sizing within the limits.
type TextareaResizeState struct{ Height float32 }

type TextareaResizeProps struct {
	// A nil State uses state local to this TextareaWith instance.
	State       *ui.Signal[TextareaResizeState]
	StateSource func() *ui.Signal[TextareaResizeState]
	// Zero MinHeight is 64. The minimum also reserves one native text line.
	// Zero MaxHeight uses the window height minus 32, at least MinHeight.
	// An explicit MaxHeight may exceed the window. Zero Step is 8 DIPs;
	// Shift with an arrow key moves ten steps.
	MinHeight, MaxHeight, Step float32
	LimitsSource               func() (minimum, maximum, step float32)
	// Disabled disables resizing; the native editor remains usable.
	Disabled       bool
	DisabledSource func() bool
	Label          string
	// OnResize reports user height changes, including a canceled drag's
	// restored height (zero when the editor previously used auto sizing).
	// External state/configuration changes do not invoke it. Invalid resize
	// configuration disables the handle without changing the caller's height.
	OnResize func(float32)
}

// TextareaParts keeps the native editor and its interactive sibling separate.
// Input retains all Textarea editing/selection/undo semantics. Handle is a
// horizontal native splitter. Root and Handle report Changed for user resizing.
type TextareaParts struct{ Root, Input, Handle ui.Element }

func textareaResizeFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

func textareaResizeLimits(p TextareaResizeProps, t *theme.Tokens, window ui.Size, scale float32) (minimum, maximum, step float32, valid bool) {
	valid = true
	if p.LimitsSource != nil {
		p.MinHeight, p.MaxHeight, p.Step = p.LimitsSource()
	}
	minimum = p.MinHeight
	if minimum == 0 {
		minimum = 64
	} else if !textareaResizeFinite(minimum) || minimum < 0 {
		minimum = 64
		valid = false
	}
	// Padding and border match the actual Textarea native editor. A larger
	// system text size must still fit a caret in an explicitly sized editor.
	style := t.Style.Normalized()
	look := inputStyles[style]
	field := look.metrics(style, InputProps{}, true, window.Width, func(size float32) float32 { return size * scale })
	line := float64(field.font)*float64(field.line) + 2*float64(field.paddingY) + 2
	if line > math.MaxFloat32 {
		line = 64
		valid = false
	}
	minimum = max(minimum, float32(line))
	maximum = max(minimum, window.Height-32)
	if !textareaResizeFinite(maximum) {
		maximum = minimum
		valid = false
	}
	if p.MaxHeight != 0 {
		if !textareaResizeFinite(p.MaxHeight) || p.MaxHeight < minimum {
			valid = false
		} else {
			maximum = p.MaxHeight
		}
	}
	step = p.Step
	if step == 0 {
		step = 8
	} else if !textareaResizeFinite(step) || step < 0 {
		step = 8
		valid = false
	}
	return
}

// TextareaWith adds a keyboard- and pointer-operated resize grip beside a
// native text editor. The height signal can also be updated by the caller.
func TextareaWith(value *ui.Signal[string], p TextareaProps, options ...TextareaResizeProps) TextareaParts {
	c := ui.Current()
	resize := TextareaResizeProps{}
	if len(options) > 0 {
		resize = options[0]
	}
	local := resize.State
	if local == nil {
		local = ui.NewSignal(TextareaResizeState{})
	}
	state := func() *ui.Signal[TextareaResizeState] {
		if resize.StateSource != nil {
			if active := resize.StateSource(); active != nil {
				return active
			}
		}
		return local
	}
	tokens, window := theme.TokensReader(), c.Size()
	type dimensions struct {
		minimum, maximum, step float32
		valid                  bool
	}
	measure := func() dimensions {
		scale := c.Preferences().TextScale
		if !textareaResizeFinite(scale) || scale <= 0 {
			scale = 1
		}
		minimum, maximum, step, valid := textareaResizeLimits(resize, tokens(), window.Get(), scale)
		return dimensions{minimum, maximum, step, valid}
	}
	limits := ui.NewSignal(ui.Untrack(measure))
	ui.Watch(measure, func(next, _ dimensions) { limits.Set(next) })
	minimum := func() float32 { return limits.Get().minimum }
	maximum := func() float32 { return limits.Get().maximum }
	valid := func() bool {
		height := state().Get().Height
		return limits.Get().valid && height >= 0 && textareaResizeFinite(height)
	}
	clamp := func(height float64) float32 {
		return float32(max(float64(minimum()), min(float64(maximum()), height)))
	}
	fixed := func() mygostyle.Length {
		height := state().Get().Height
		if height <= 0 || !textareaResizeFinite(height) {
			return mygostyle.Auto
		}
		return mygostyle.Px(clamp(float64(height)))
	}
	ui.Watch(func() float32 {
		height := state().Get().Height
		if valid() && height > 0 {
			return clamp(float64(height))
		}
		return height
	}, func(height, _ float32) {
		active := state()
		if textareaResizeFinite(height) && active.Peek().Height != height {
			active.Set(TextareaResizeState{Height: height})
		}
	})
	label := resize.Label
	if label == "" {
		label = "Resize textarea"
		if p.Label != "" {
			label = "Resize " + p.Label
		}
	}
	editorDisabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	root := ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(minimum),
		mygostyle.MaxHeight(func() mygostyle.Length { return mygostyle.Px(maximum()) }), mygostyle.Height(fixed)).
		Role(ui.RoleGroup).Disabled(editorDisabled).DimDisabled(false).Invalid(func() bool { return !valid() })
	size := root.Size()
	var input, handle ui.Element
	actual := func() float64 {
		height := state().Get().Height
		if height <= 0 || !textareaResizeFinite(height) {
			height = size.Get().Height
		}
		return float64(clamp(float64(height)))
	}
	disabled := func() bool {
		return editorDisabled() || resize.Disabled || resize.DisabledSource != nil && resize.DisabledSource() || !valid()
	}
	rtl := ui.NewSignal(ui.Untrack(c.Direction) == ui.RightToLeft)
	root.Children(func() {
		input = Textarea(value, p).Style(mygostyle.NoShrink(true), mygostyle.MinHeight(minimum),
			mygostyle.MaxHeight(func() mygostyle.Length { return mygostyle.Px(maximum()) }), mygostyle.Height(fixed))
		handle = ui.Box().Key("resize").Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Bottom(1),
			mygostyle.InsetEnd(1), mygostyle.Width(16), mygostyle.Height(16), mygostyle.ZIndex(1),
			mygostyle.Cursor(mygostyle.CursorResizeNS),
			mygostyle.Disabled(mygostyle.Opacity(.5), mygostyle.Cursor(mygostyle.CursorNotAllowed))).
			Focusable().Role(ui.RoleSplitter).Orientation(ui.Horizontal).Label(label).Controls(input).
			Value(func() string { return fmt.Sprintf("%.0f", actual()) }).Disabled(disabled).Invalid(func() bool { return !valid() }).
			FocusRing(false)
		tokens := theme.TokensReader()
		handle.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			return mygostyle.FocusVisible(mygostyle.Shadow(mygostyle.BoxShadow{Spread: 2, Color: tokens().FocusRingColor()}))
		}))
		handle.Draw(func(painter *ui.Painter, bounds ui.Rect) {
			for row := range 3 {
				for column := 0; column <= row; column++ {
					x := bounds.X + bounds.W - 4 - float32(column*4)
					if rtl.Get() {
						x = bounds.X + 2 + float32(column*4)
					}
					painter.Fill(ui.Rect{X: x, Y: bounds.Y + bounds.H - 4 - float32((row-column)*4), W: 2, H: 2}, tokens().MutedForeground, 0)
				}
			}
		})
	})
	registerEditorTarget(root, input)
	type accessibleRange struct{ min, max, step, value float64 }
	ui.Watch(func() accessibleRange {
		return accessibleRange{float64(minimum()), float64(maximum()), float64(limits.Get().step), actual()}
	}, func(next, _ accessibleRange) {
		handle.Range(next.min, next.max, next.value).Step(next.step)
	})
	write := func(height float32) {
		active := state()
		if active.Peek().Height == height {
			return
		}
		active.Set(TextareaResizeState{Height: height})
		root.SetChanged()
		handle.SetChanged()
		if resize.OnResize != nil {
			resize.OnResize(height)
		}
	}
	type dragState struct{ startY, actual, before, last float32 }
	var drag *dragState
	cancel := func(notify bool) {
		current := drag
		drag = nil
		if current == nil || state().Peek().Height != current.last {
			return
		}
		if notify {
			write(current.before)
		} else {
			state().Set(TextareaResizeState{Height: current.before})
		}
	}
	ui.OnCleanup(func() { cancel(false) })
	ui.Watch(c.WindowActive().Get, func(active, _ bool) {
		if !active {
			cancel(true)
		}
	})
	ui.Watch(c.Direction, func(direction, _ ui.Direction) {
		rtl.Set(direction == ui.RightToLeft)
		handle.Repaint()
		drag = nil
	})
	type configuration struct {
		state    *ui.Signal[TextareaResizeState]
		limits   dimensions
		disabled bool
	}
	ui.Watch(func() configuration { return configuration{state(), limits.Get(), disabled()} }, func(_, _ configuration) { drag = nil })
	handle.DragAxis(mygostyle.Vertical).OnPointer(func(event ui.PointerEvent) {
		if event.Button != 0 {
			return
		}
		switch event.Kind {
		case ui.PointerPress:
			height := state().Peek().Height
			drag = &dragState{startY: event.Window.Y, actual: float32(actual()), before: height, last: height}
		case ui.PointerMove:
			if drag == nil || !textareaResizeFinite(event.Window.Y) {
				return
			}
			if state().Peek().Height != drag.last {
				drag = nil
				return
			}
			next := clamp(float64(drag.actual) + float64(event.Window.Y-drag.startY))
			drag.last = next
			write(next)
		case ui.PointerCancel:
			cancel(true)
		case ui.PointerRelease:
			drag = nil
		}
	}).OnKey(func(event ui.KeyEvent) bool {
		if event.Mods&^ui.Shift != 0 {
			return false
		}
		delta := float64(limits.Peek().step)
		if event.Mods&ui.Shift != 0 {
			delta *= 10
		}
		height := actual()
		switch event.Key {
		case ui.KeyUp, ui.KeyLeft:
			height -= delta
		case ui.KeyDown, ui.KeyRight:
			height += delta
		case ui.KeyHome:
			height = float64(minimum())
		case ui.KeyEnd:
			height = float64(maximum())
		default:
			return false
		}
		drag = nil
		write(clamp(height))
		return true
	})
	return TextareaParts{Root: root, Input: input, Handle: handle}
}
