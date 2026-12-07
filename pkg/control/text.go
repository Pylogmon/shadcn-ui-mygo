package control

import (
	"math"
	"runtime"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// TextInputTraits configures the native keyboard and system suggestions.
// These hints do not validate or rewrite the application's text.
type TextInputTraits struct {
	Keyboard        ui.KeyboardKind
	ReturnKey       ui.ReturnKeyKind // Single-line editors only.
	ReturnKeySource func() ui.ReturnKeyKind
	Autofill        ui.AutofillKind
	Capitalize      ui.CapitalizeKind
	Autocorrect     *bool // Nil uses the platform default.
}

func applyTextInputTraits(e *ui.TextInputElement, traits TextInputTraits) {
	e.Keyboard(traits.Keyboard).ReturnKey(traits.ReturnKey).Autofill(traits.Autofill).Capitalize(traits.Capitalize)
	if traits.ReturnKeySource != nil {
		ui.Watch(traits.ReturnKeySource, func(key, _ ui.ReturnKeyKind) { e.ReturnKey(key) })
	}
	if traits.Autocorrect != nil {
		e.Autocorrect(*traits.Autocorrect)
	}
}

type InputProps struct {
	Placeholder, Label, Description string
	PlaceholderSource               func() string
	Size                            Size
	// FontSize reaches the native editor; zero uses the theme and Size ratio.
	FontSize                              float32
	Disabled, Invalid, ReadOnly, Password bool
	DisabledSource, InvalidSource         func() bool
	Search, AutoFocus                     bool
	Traits                                TextInputTraits
	// MaxLength uses the native editor's UTF-16 limit for typed/pasted/IME text.
	// Application-owned values are not truncated; zero means no limit.
	MaxLength int
	Handle    *ui.Element
	Editor    **ui.TextInputElement
	// Callbacks run with native bound-value input. OnPaste returns true to
	// consume a paste; OnTextKey sees non-text keys before the native editor.
	OnChange, OnSubmit func(string)
	OnPaste            func(string) bool
	OnTextKey          func(ui.TextKey) bool
}

func (p InputProps) isDisabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

var fieldInvalidity sync.Map // map[*ui.Context]func() bool
var inputGroups sync.Map     // map[*ui.Context][]*inputGroupField

type textCompositionState struct{ composing, suppressSubmit bool }

type inputGroupField struct {
	invalid, disabled                            []func() bool
	multiline                                    bool
	inlineStart, inlineEnd, blockStart, blockEnd bool
}

func anyInputState(readers []func() bool) bool {
	for _, read := range readers {
		if read() {
			return true
		}
	}
	return false
}

func inputGroupEditor(fields inputGroupField, build func() ui.Element) (ui.Element, inputGroupField) {
	c := ui.Current()
	previous, nested := inputGroups.Load(c)
	var stack []*inputGroupField
	if nested {
		stack = previous.([]*inputGroupField)
	}
	inputGroups.Store(c, append(stack, &fields))
	defer func() {
		if nested {
			inputGroups.Store(c, previous)
		} else {
			inputGroups.Delete(c)
		}
	}()
	editor := build()
	return editor, fields
}

func fieldInputInvalid(explicit bool) bool {
	return explicit || fieldInvalidSource()()
}

func fieldInvalidSource() func() bool {
	if invalid, ok := fieldInvalidity.Load(ui.Current()); ok {
		return invalid.(func() bool)
	}
	return func() bool { return false }
}

func fieldEditor(invalid bool, build func() ui.Element) ui.Element {
	return fieldEditorFrom(func() bool { return invalid }, build)
}

func fieldEditorFrom(invalid func() bool, build func() ui.Element) ui.Element {
	c := ui.Current()
	inherited := fieldInvalidSource()
	previous, nested := fieldInvalidity.Swap(c, func() bool { return inherited() || invalid() })
	defer func() {
		if nested {
			fieldInvalidity.Store(c, previous)
		} else {
			fieldInvalidity.Delete(c)
		}
	}()
	return build()
}

func inputReferenceFont(size Size, width float32) float32 {
	if size == ExtraSmall || size == IconExtraSmall {
		return 12
	}
	if size == Small || size == IconSmall {
		return 14
	}
	if size == Large || size == IconLarge {
		return 16
	}
	if width >= 768 {
		return 14
	}
	return 16
}

func inputLineHeight(size Size) float32 {
	if size == ExtraSmall || size == IconExtraSmall {
		return 4.0 / 3.0
	}
	return 1.5
}

func textInputAppearance(e ui.Element, invalid bool) {
	t := theme.TokensOf()
	border := t.Input
	if invalid {
		border = t.Destructive
		if t.Dark {
			border = t.Destructive.Alpha(.5)
		}
	}
	e.Style(s.BorderWidth(1), s.BorderColor(border), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(.05)})).FocusRing(false)
	if invalid {
		alpha := float32(.2)
		if t.Dark {
			alpha = .4
		}
		e.Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: t.Destructive.Alpha(alpha)}))
	} else {
		e.Style(s.FocusVisible(s.BorderColor(t.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: t.Ring.Alpha(.5)})))
	}
}

func applyInputStyle(e ui.Element, p InputProps, multiline, sized bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	fieldInvalid := fieldInvalidSource()
	invalid := func() bool { return p.Invalid || fieldInvalid() || p.InvalidSource != nil && p.InvalidSource() }
	var fields []*inputGroupField
	if group, active := inputGroups.Load(c); active {
		fields = group.([]*inputGroupField)
	}
	e.Style(s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Start), s.Cursor(s.CursorText), s.Overflow(s.Clip)).
		Disabled(p.isDisabled).DimDisabled(false).ReadOnly(p.ReadOnly).Invalid(invalid).FocusRing(false)
	for _, field := range fields {
		field.invalid = append(field.invalid, invalid)
		field.multiline = field.multiline || multiline
		field.disabled = append(field.disabled, p.isDisabled)
	}
	windowSize := c.Size()
	scale := theme.ControlFontSize(1, 0)
	override := theme.ControlFontSize(1, p.FontSize)
	fontSize := func(reference float32) float32 {
		if p.FontSize > 0 && !math.IsNaN(float64(p.FontSize)) && !math.IsInf(float64(p.FontSize), 0) {
			return override
		}
		return reference * scale
	}
	e.Style(s.Dynamic(func() s.Attr {
		t := tokens()
		style := t.Style.Normalized()
		look := inputStyles[style]
		dimensions := look.metrics(style, p, multiline, windowSize.Get().Width, fontSize)
		attrs := []s.Attr{s.Padding(dimensions.paddingY, look.paddingX), s.Radius(t.Radius * dimensions.radius), s.FontSize(dimensions.font), s.LineHeight(dimensions.line),
			s.TextColor(t.Foreground), s.PlaceholderColor(t.MutedForeground), look.paintAttrs(t, e.FocusVisible(), invalid(), p.isDisabled())}
		if n := len(fields); n > 0 {
			field := fields[n-1]
			if sized && !field.blockStart && !field.blockEnd {
				// The visible outer border supplies the space removed from the editor.
				dimensions.height -= 2
				if look.underline {
					dimensions.height++
				}
			}
			if style != theme.StyleVega && multiline {
				if style == theme.StyleLuma || style == theme.StyleSera {
					attrs = append(attrs, s.Padding(10, 0, 10, 0))
				} else {
					attrs = append(attrs, s.Padding(8, 0, 8, 0))
				}
			} else if style != theme.StyleVega {
				if field.blockStart || field.blockEnd {
					top, bottom := dimensions.paddingY, dimensions.paddingY
					if field.blockStart {
						bottom = 12
					}
					if field.blockEnd {
						top = 12
					}
					attrs = append(attrs, s.Padding(top, look.paddingX, bottom, look.paddingX))
					dimensions.height = max(dimensions.height, dimensions.font*dimensions.line+top+bottom)
				}
				if field.inlineStart {
					attrs = append(attrs, s.PaddingStart(groupInputInset(look)))
				}
				if field.inlineEnd {
					attrs = append(attrs, s.PaddingEnd(groupInputInset(look)))
				}
			}
		}
		if sized {
			attrs = append(attrs, s.Height(dimensions.height))
		} else if multiline {
			attrs = append(attrs, s.MinHeight(dimensions.height))
		}
		return s.Of(attrs...)
	}))
	if p.Label != "" {
		e.Label(p.Label)
	}
	if p.Description != "" {
		e.Description(p.Description)
	}
	e.Style(s.When(p.isDisabled, s.Opacity(.5), s.Cursor(s.CursorNotAllowed)))
	inputTransition(e, tokens)
	return e
}

func groupInputInset(style inputStyle) float32 {
	if style.underline {
		return 8
	}
	return 6
}

// StyleInput applies shadcn's input appearance to a native editor.
func StyleInput(e ui.Element, p InputProps) ui.Element {
	return applyInputStyle(e, p, false, true)
}

func configureTextInput(editor *ui.TextInputElement, value *ui.Signal[string], p InputProps) ui.Element {
	editor.Placeholder(p.Placeholder).ReadOnly(p.ReadOnly).MaxLength(p.MaxLength).OnPaste(p.OnPaste)
	if p.PlaceholderSource != nil {
		editor.Placeholder(p.PlaceholderSource)
	}
	applyTextInputTraits(editor, p.Traits)
	composition := textCompositionState{}
	var observe func(ui.InputEvent)
	if p.OnSubmit != nil || p.OnTextKey != nil {
		observe = func(event ui.InputEvent) {
			switch event.Kind {
			case ui.InputCompose:
				composition.composing = event.Text != ""
			case ui.InputText:
				composition.composing = false
			case ui.InputKeyDown:
				composition.suppressSubmit = composition.composing && event.Key == ui.KeyEnter
			}
		}
	}
	if p.OnTextKey != nil {
		editor.OnTextKey(func(key ui.TextKey) bool {
			return !composition.composing && p.OnTextKey(key)
		})
	}
	if p.OnSubmit != nil {
		editor.OnSubmit(func() {
			if !composition.composing && !composition.suppressSubmit {
				p.OnSubmit(value.Peek())
			}
		})
	}
	return bindEditor(editor.Element, value, p, observe)
}

func bindEditor(e ui.Element, value *ui.Signal[string], p InputProps, observe func(ui.InputEvent)) ui.Element {
	if p.Handle != nil {
		e.Ref(p.Handle)
	}
	if p.AutoFocus && !p.isDisabled() {
		e.AutoFocus()
	}
	var notifications uint64
	notify := func() {
		notifications++
		p.OnChange(value.Peek())
	}
	if p.OnChange != nil {
		e.OnChange(notify)
	}
	if p.OnChange != nil || observe != nil {
		c := ui.Current()
		e.ObserveInput(func(event ui.InputEvent) {
			if observe != nil {
				observe(event)
			}
			if p.OnChange == nil || !e.Focused() {
				return
			}
			undo := event.Kind == ui.InputCommand && (event.Text == "undo" || event.Text == "redo")
			if event.Kind == ui.InputKeyDown {
				undo = event.Key == ui.KeyZ && event.Mods&^ui.Shift == ui.Cmd ||
					runtime.GOOS != "darwin" && event.Key == ui.KeyY && event.Mods == ui.Ctrl
			}
			if undo {
				before, delivered := value.Peek(), notifications
				c.Post(func() {
					if e.Valid() && delivered == notifications && before != value.Peek() {
						notify()
					}
				})
			}
		})
	}
	return e
}

func Input(value *ui.Signal[string], p InputProps) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	editor := ui.TextInputBase(value).Password(p.Password)
	if p.Editor != nil {
		*p.Editor = editor
	}
	if p.Search {
		editor.Search()
		if p.Traits.Keyboard == ui.KeyboardDefault {
			p.Traits.Keyboard = ui.KeyboardSearch
		}
		if p.Traits.ReturnKey == ui.ReturnDefault {
			p.Traits.ReturnKey = ui.ReturnSearch
		}
	}
	e := StyleInput(configureTextInput(editor, value, p), p)
	fieldInvalid := fieldInvalidSource()
	return registerButtonGroupItem(e, groupItem{
		kind: groupInput, focused: e.FocusVisible, invalid: p.Invalid,
		invalidSource: func() bool { return fieldInvalid() || p.InvalidSource != nil && p.InvalidSource() },
	})
}

type TextareaProps struct {
	Placeholder, Label, Description string
	// Rows requests a fixed native line count. Otherwise the editor grows with
	// wrapped content, bounded by positive MinRows/MaxRows; zero max is unlimited.
	Rows, MinRows, MaxRows int
	RowsSource             func() int
	// NoWrap keeps long lines intact and enables horizontal scrolling.
	NoWrap                        bool
	Disabled, Invalid, ReadOnly   bool
	DisabledSource, InvalidSource func() bool
	ReadOnlySource                func() bool
	AutoFocus                     bool
	Traits                        TextInputTraits
	MaxLength                     int
	Handle                        *ui.Element
	Editor                        **ui.TextAreaElement
	OnChange                      func(string)
	OnPaste                       func(string) bool
	OnTextKey                     func(ui.TextKey) bool
}

func Textarea(value *ui.Signal[string], p TextareaProps) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	lo, hi := max(1, p.MinRows), p.MaxRows
	if hi <= 0 {
		hi = math.MaxInt32
	}
	hi = max(lo, hi)
	p.Traits.ReturnKey = ui.ReturnDefault
	input := InputProps{Placeholder: p.Placeholder, Label: p.Label, Description: p.Description, Disabled: p.Disabled, DisabledSource: p.DisabledSource, Traits: p.Traits,
		Invalid: p.Invalid, InvalidSource: p.InvalidSource, ReadOnly: p.ReadOnly, AutoFocus: p.AutoFocus, MaxLength: p.MaxLength, Handle: p.Handle,
		OnChange: p.OnChange, OnPaste: p.OnPaste, OnTextKey: p.OnTextKey}
	editor := ui.TextAreaBase(value).
		Placeholder(p.Placeholder).ReadOnly(p.ReadOnly).MaxLength(p.MaxLength).OnPaste(p.OnPaste).
		Keyboard(p.Traits.Keyboard).Autofill(p.Traits.Autofill).Capitalize(p.Traits.Capitalize)
	if p.RowsSource != nil {
		ui.Watch(p.RowsSource, func(rows, _ int) {
			if rows > 0 {
				editor.Lines(rows, rows)
			} else {
				editor.Lines(lo, hi)
			}
		})
	} else if p.Rows > 0 {
		editor.Lines(p.Rows, p.Rows)
	} else {
		editor.Lines(lo, hi)
	}
	if p.Editor != nil {
		*p.Editor = editor
	}
	if p.Traits.Autocorrect != nil {
		editor.Autocorrect(*p.Traits.Autocorrect)
	}
	if p.OnTextKey != nil {
		editor.OnTextKey(func(key ui.TextKey) bool { return !editor.Composing() && p.OnTextKey(key) })
	}
	e := applyInputStyle(bindEditor(editor.Element, value, input, nil), input, true, false)
	if p.ReadOnlySource != nil {
		editor.ReadOnly(func() bool { return p.ReadOnly || p.ReadOnlySource() })
	}
	if p.NoWrap {
		e.Style(s.NoWrap(true))
	}
	return e
}
