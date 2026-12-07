package control

import (
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
)

// NumberInputStepperProps opts into two native buttons inside the input group.
// Button props configure variants, icons and accessible Label values; omitted
// icons use minus/plus text and omitted labels use Decrease/Increase value.
// Tooltips use this window's bound desktop Host when available, falling back
// to in-window hints, and also describe each button.
type NumberInputStepperProps struct {
	Decrement, Increment               ButtonProps
	DecrementTooltip, IncrementTooltip string
}

type NumberInputProps struct {
	Label, Placeholder, Description string
	Size                            Size
	// FontSize reaches the actual editor, independently of the layout root.
	FontSize float32
	// Stepper nil preserves the original editor-only layout and keyboard API.
	Stepper                                *NumberInputStepperProps
	Disabled, Invalid, ReadOnly, AutoFocus bool
	DisabledSource, InvalidSource          func() bool
	ReadOnlySource                         func() bool
	Handle                                 *ui.Element
	Traits                                 TextInputTraits
	Min, Max                               *float64
	MinSource, MaxSource                   func() float64
	// Empty optionally controls whether the field has a numeric value. While
	// true, the native editor starts empty and the numeric storage is retained.
	// Nil preserves the required-value behavior of the original API.
	Empty *ui.Signal[bool]
	// OnEmptyChange can synchronously redirect Empty and numeric storage.
	// Rejecting presence retains the old storage unless the callback replaces it.
	OnEmptyChange func(bool)
	// Zero uses one. Step governs Up/Down, not HTML step-mismatch validation.
	Step               float64
	StepSource         func() float64
	OnChange, OnSubmit func(float64)
}
type numberInputStepKey int

func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func numberLimits(p NumberInputProps) (lo, hi, step float64, valid bool) {
	lo, hi, step = -math.MaxFloat64, math.MaxFloat64, p.Step
	if p.StepSource != nil {
		step = p.StepSource()
	}
	if step == 0 {
		step = 1
	}
	if p.MinSource != nil {
		lo = p.MinSource()
	} else if p.Min != nil {
		lo = *p.Min
	}
	if p.MaxSource != nil {
		hi = p.MaxSource()
	} else if p.Max != nil {
		hi = *p.Max
	}
	return lo, hi, step, finiteNumber(lo) && finiteNumber(hi) && lo <= hi && finiteNumber(step) && step > 0
}
func parseInputNumber(text string, lo, hi float64) (float64, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	return n, err == nil && finiteNumber(n) && n >= lo && n <= hi
}
func formatInputNumber(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

func nextInputNumber(value float64, empty bool, lo, hi, delta float64) (float64, bool) {
	base := value
	if empty {
		base = 0
	}
	if !finiteNumber(base) {
		return value, false
	}
	next := math.Max(lo, math.Min(hi, base+delta))
	return next, finiteNumber(next) && (empty || next != value)
}

// NumberInput is a finite typed adapter around the same native text/IME editor
// as Input. Editable draft and committed numeric value are separate. Incomplete
// or out-of-range text keeps the last value; Submit/blur canonicalizes it. Handle
// targets the actual editor, and Field/InputGroup metadata reaches that editor.
// The returned element is the layout root. Range metadata is published when both
// bounds are supplied; this is not a browser spinbutton/constraint-bubble engine.
func NumberInput(value *ui.Signal[float64], p NumberInputProps) ui.Element {
	if value == nil {
		panic("control: NumberInput requires numeric state")
	}
	c := ui.Current()
	root := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0))
	_, insideGroup := inputGroups.Load(c)
	if p.Stepper != nil && insideGroup {
		root.Style(style.Direction(style.Horizontal), style.Gap(4), style.Align(style.Center))
	}
	type model struct {
		value float64
		empty bool
	}
	read := func() model {
		selected := model{value: value.Get()}
		if p.Empty != nil {
			selected.empty = p.Empty.Get()
		}
		return selected
	}
	text := func(m model) string {
		if m.empty {
			return ""
		}
		return formatInputNumber(m.value)
	}
	equal := func(a, b model) bool {
		return a.empty == b.empty && (a.value == b.value || math.IsNaN(a.value) && math.IsNaN(b.value))
	}
	observed := ui.Untrack(read)
	draft := ui.NewSignal(text(observed))
	appDraft, appWriting := draft.Peek(), true
	writeDraft := func(next string) {
		if draft.Peek() != next {
			appDraft, appWriting = next, true
			draft.Set(next)
		}
	}
	ui.WatchFunc(read, func(next, _ model) {
		if !equal(observed, next) {
			observed = next
			writeDraft(text(next))
		}
	}, equal)
	type bounds struct {
		lo, hi, step float64
		valid        bool
	}
	limits := ui.NewMemo(func() bounds {
		lo, hi, step, valid := numberLimits(p)
		if !valid {
			return bounds{}
		}
		return bounds{lo, hi, step, true}
	})
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	readOnly := func() bool { return p.ReadOnly || p.ReadOnlySource != nil && p.ReadOnlySource() || !limits.Get().valid }
	editable := func() bool { return !disabled() && !readOnly() }
	fieldInvalid := fieldInvalidSource()
	setEmpty := func(empty bool) {
		if p.Empty != nil && p.Empty.Peek() != empty {
			p.Empty.Set(empty)
			if p.OnEmptyChange != nil {
				p.OnEmptyChange(empty)
			}
		}
	}
	update := func(before model) {
		observed = read()
		if !equal(before, observed) {
			root.SetChanged()
		}
	}
	commit := func(n float64) {
		before := read()
		if !before.empty && n == before.value {
			return
		}
		value.Set(n)
		setEmpty(false)
		after := read()
		if after.empty && after.value == n {
			value.Set(before.value)
		}
		if !after.empty && p.OnChange != nil {
			p.OnChange(after.value)
		}
		update(before)
		if observed.empty || observed.value != n {
			writeDraft(text(observed))
		}
	}
	var editor *ui.TextInputElement
	marked := false
	root.ObserveInput(func(event ui.InputEvent) {
		switch event.Kind {
		case ui.InputCompose:
			canceled := marked && event.Text == ""
			marked = event.Text != ""
			if canceled {
				c.Post(func() {
					if root.Valid() && !marked && !editor.Composing() {
						writeDraft(text(read()))
					}
				})
			}
		case ui.InputText:
			marked = false
		}
	})
	stepBy := func(direction numberInputStepKey) {
		if !editable() || editor.Composing() {
			return
		}
		m := read()
		lim := limits.Get()
		if n, ok := nextInputNumber(m.value, m.empty, lim.lo, lim.hi, float64(direction)*lim.step); ok {
			commit(n)
		}
		writeDraft(text(read()))
	}
	buildEditor := func() ui.Element {
		editor = ui.TextInputBase(draft)
		invalid := func() bool {
			lim, m, typed := limits.Get(), read(), draft.Get()
			_, ok := parseInputNumber(typed, lim.lo, lim.hi)
			return p.Invalid || fieldInvalid() || p.InvalidSource != nil && p.InvalidSource() || !lim.valid || !m.empty && !finiteNumber(m.value) ||
				!editor.Composing() && strings.TrimSpace(typed) != "" && !ok
		}
		common := InputProps{Label: p.Label, Placeholder: p.Placeholder, Description: p.Description, Size: p.Size,
			FontSize: p.FontSize, DisabledSource: disabled, InvalidSource: invalid,
			AutoFocus: p.AutoFocus, Handle: p.Handle, Traits: p.Traits}
		// The native field writes Undo/Redo into its binding even when it
		// does not call the ordinary edit callback. Observe both through
		// the draft and exclude model-driven text synchronization.
		ui.Watch(draft.Get, func(typed, _ string) {
			fromApp := appWriting && typed == appDraft
			appWriting = false
			if fromApp || !editable() || marked || editor.Composing() {
				return
			}
			if p.Empty != nil && strings.TrimSpace(typed) == "" {
				before := read()
				setEmpty(true)
				update(before)
				if !observed.empty {
					writeDraft(text(observed))
				}
			} else {
				lim := limits.Get()
				if n, ok := parseInputNumber(typed, lim.lo, lim.hi); ok {
					commit(n)
				}
			}
		})
		common.OnSubmit = func(typed string) {
			lim := limits.Get()
			if n, ok := parseInputNumber(typed, lim.lo, lim.hi); ok && editable() {
				commit(n)
				if m := read(); !m.empty && p.OnSubmit != nil {
					p.OnSubmit(m.value)
				}
			}
			writeDraft(text(read()))
		}
		common.OnTextKey = func(key ui.TextKey) bool {
			if !editable() || key.Mods != 0 {
				return false
			}
			switch key.Key {
			case ui.KeyUp:
				stepBy(1)
			case ui.KeyDown:
				stepBy(-1)
			default:
				return false
			}
			return true
		}
		input := StyleInput(configureTextInput(editor, draft, common), common).
			OnFocus(func(focused bool) {
				if !focused {
					marked = false
					writeDraft(text(read()))
				}
			})
		editor.ReadOnly(readOnly)
		input.ReadOnly(readOnly)
		if (p.Min != nil || p.MinSource != nil) && (p.Max != nil || p.MaxSource != nil) {
			ui.Watch(limits.Get, func(lim, _ bounds) {
				if lim.valid {
					input.Range(lim.lo, lim.hi, value.Get).Step(lim.step)
				} else {
					input.Range(0, 0, 0).Step(0)
				}
			})
		}
		if p.Stepper != nil {
			input.Style(style.Grow(1))
		}
		return input
	}
	stepper := func() {
		ui.Row().Style(style.NoShrink(true), style.Gap(2)).Children(func() {
			stepButton := func(key numberInputStepKey, props ButtonProps, hint string) {
				caption, label := "+", "Increase value"
				if key < 0 {
					caption, label = "−", "Decrease value"
				}
				if props.Label == "" {
					props.Label = label
				}
				if props.Size == DefaultSize {
					props.Size = numberStepperSize(p.Size)
				}
				if props.FontSize == 0 {
					props.FontSize = p.FontSize
				}
				if props.Icon != nil {
					caption = ""
				}
				ownDisabled := props.isDisabled
				props.DisabledSource = func() bool {
					m := read()
					lim := limits.Get()
					_, available := nextInputNumber(m.value, m.empty, lim.lo, lim.hi, float64(key)*lim.step)
					return ownDisabled() || !editable() || !available || editor.Composing()
				}
				button := InputGroupButton(caption, props).Key(key).OnClick(func() { stepBy(key); editor.Focus() })
				tooltip.Show(button, hint)
			}
			stepButton(-1, p.Stepper.Decrement, p.Stepper.DecrementTooltip)
			stepButton(1, p.Stepper.Increment, p.Stepper.IncrementTooltip)
		})
	}
	root.Children(func() {
		if p.Stepper != nil && !insideGroup {
			InputGroup(InputGroupProps{Label: p.Label, InlineEnd: stepper}, buildEditor)
		} else {
			buildEditor()
			if p.Stepper != nil {
				stepper()
			}
		}
	})
	registerEditorTarget(root, editor.Element)
	return root
}

func numberStepperSize(size Size) Size {
	switch size {
	case ExtraSmall, IconExtraSmall:
		return IconExtraSmall
	case Small, IconSmall:
		return IconSmall
	case Large, IconLarge:
		return IconLarge
	default:
		return Icon
	}
}

// DateInputProps configures a native localized date field.
type DateInputProps struct {
	Label, Description                     string
	Size                                   Size
	Disabled, Invalid, AutoFocus, ReadOnly bool
	Handle                                 *ui.Element
	OnChange                               func(time.Time)
	Optional                               DateTimeOptionalProps
}

// TimeInputProps configures the native time field. Handle targets the inline
// group, the optional picker's trigger or the read-only text field.
type TimeInputProps struct {
	Label, Description          string
	Size                        Size
	Disabled, Invalid, ReadOnly bool
	Handle                      *ui.Element
	OnChange                    func(time.Time)
	Optional                    DateTimeOptionalProps
}

func dateTimeAppearance(e ui.Element, p InputProps, handle *ui.Element) ui.Element {
	StyleInput(e, p)
	if handle != nil {
		e.Ref(handle)
	}
	if p.AutoFocus && !p.Disabled {
		e.AutoFocus()
	}
	return e
}

// DateInput uses the native localized calendar and preserves the bound value's
// time-of-day and Location. Optional.Empty enables a separate picker draft.
// ReadOnly presents the localized value in a selectable native text field.
func DateInput(value *ui.Signal[time.Time], p DateInputProps) ui.Element {
	if value == nil {
		panic("control: DateInput requires date state")
	}
	appearance := InputProps{Label: p.Label, Description: p.Description, Size: p.Size, Disabled: p.Disabled, Invalid: p.Invalid,
		AutoFocus: p.AutoFocus, ReadOnly: p.ReadOnly}
	if p.ReadOnly {
		return readOnlyDateTimeInput(value, appearance, p.Handle, p.Optional, false)
	}
	if p.Optional.Empty != nil {
		return optionalDateTimeInput(value, appearance, p.Handle, p.Optional, p.OnChange, false)
	}
	e := dateTimeAppearance(ui.DateInput(value), appearance, p.Handle)
	if p.OnChange != nil {
		e.OnChange(func() { p.OnChange(value.Peek()) })
	}
	return e
}

// TimeInput uses native localized segments and preserves the date and Location.
// Optional.Empty places the segments in a picker with an explicit Apply action.
// ReadOnly presents the localized value in a selectable native text field.
func TimeInput(value *ui.Signal[time.Time], p TimeInputProps) ui.Element {
	if value == nil {
		panic("control: TimeInput requires time state")
	}
	appearance := InputProps{Label: p.Label, Description: p.Description, Size: p.Size, Disabled: p.Disabled, Invalid: p.Invalid, ReadOnly: p.ReadOnly}
	if p.ReadOnly {
		return readOnlyDateTimeInput(value, appearance, p.Handle, p.Optional, true)
	}
	if p.Optional.Empty != nil {
		return optionalDateTimeInput(value, appearance, p.Handle, p.Optional, p.OnChange, true)
	}
	e := dateTimeAppearance(ui.TimeInput(value), appearance, p.Handle)
	if p.OnChange != nil {
		e.OnChange(func() { p.OnChange(value.Peek()) })
	}
	return e
}

// FilePicker is application-owned, runs off the UI thread and may block. It
// receives only dialog values/a native Window, never a Context or Element.
type FilePicker func(mygo.OpenDialogOptions) ([]string, error)

type FileInputProps struct {
	Label, Description, Placeholder, ChooseLabel string
	Size                                         Size
	Disabled, Invalid                            bool
	Handle                                       *ui.Element
	Parent                                       *mygo.Window
	Title                                        string
	Filters                                      []mygo.FileFilter
	Multiple                                     bool
	Picker                                       FilePicker
	OnChange                                     func([]string)
	OnError                                      func(error)
}

func cloneFileFilters(filters []mygo.FileFilter) []mygo.FileFilter {
	out := slices.Clone(filters)
	for i := range out {
		out[i].Extensions = slices.Clone(out[i].Extensions)
		out[i].MIMETypes = slices.Clone(out[i].MIMETypes)
	}
	return out
}

// FileInput opens a file picker asynchronously from the button's handler.
func FileInput(value *ui.Signal[[]string], p FileInputProps) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("control: FileInput requires file path state")
	}
	busy := ui.NewSignal(false)
	failure := ui.NewSignal("")
	root := ui.ButtonBase()
	StyleInput(root, InputProps{Label: p.Label, Description: p.Description, Size: p.Size, Disabled: p.Disabled, Invalid: p.Invalid})
	root.Style(style.Cursor(style.CursorPointer), style.Align(style.Center), style.Justify(style.Start), style.Gap(10)).
		Busy(busy).Disabled(func() bool { return p.Disabled || busy.Get() }).
		Invalid(func() bool { return p.Invalid || failure.Get() != "" })
	if p.Handle != nil {
		root.Ref(p.Handle)
	}
	choose := p.ChooseLabel
	if choose == "" {
		choose = "Choose file"
		if p.Multiple {
			choose = "Choose files"
		}
	}
	names := ui.NewMemo(func() string {
		paths := value.Get()
		names := make([]string, 0, len(paths))
		for _, path := range paths {
			names = append(names, filepath.Base(path))
		}
		return strings.Join(names, ", ")
	})
	root.Description(func() string {
		description := p.Description
		if names.Get() != "" {
			description += " Selected: " + names.Get()
		}
		return strings.TrimSpace(description + " " + failure.Get())
	})
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = "No file selected"
	}
	root.Children(func() {
		ui.Box().Style(style.NoShrink(true), style.Padding(2, 6)).
			Children(func() { ui.Text(choose).Style(style.FontWeight(500)) })
		ui.Text(func() string {
			if text := names.Get(); text != "" {
				return text
			}
			return placeholder
		}).Style(style.MinWidth(0), style.Shrink(1), style.SingleLine(true))
	})
	root.OnClick(func() {
		if busy.Peek() {
			return
		}
		busy.Set(true)
		failure.Set("")
		options := mygo.OpenDialogOptions{Parent: p.Parent, Title: p.Title, Filters: cloneFileFilters(p.Filters), Multiple: p.Multiple}
		picker := p.Picker
		if picker == nil {
			picker = mygo.Dialog.Open
		}
		go func() {
			paths, err := picker(options)
			paths = slices.Clone(paths)
			if !options.Multiple && len(paths) > 1 {
				paths = paths[:1]
			}
			c.Post(func() {
				if !root.Valid() {
					return
				}
				busy.Set(false)
				if err != nil {
					failure.Set(err.Error())
					if p.OnError != nil {
						p.OnError(err)
					}
					return
				}
				if len(paths) == 0 || slices.Equal(value.Peek(), paths) {
					return
				}
				value.Set(paths)
				root.SetChanged()
				if p.OnChange != nil {
					p.OnChange(slices.Clone(paths))
				}
			})
		}()
	})
	return root
}
