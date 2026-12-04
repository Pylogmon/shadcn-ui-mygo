package control

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// TextInputTraits configures the native keyboard and system suggestions.
// These hints do not validate or rewrite the application's text.
type TextInputTraits struct {
	Keyboard    ui.KeyboardType
	ReturnKey   ui.ReturnKeyType // Single-line editors only.
	Autofill    ui.AutofillKind
	Capitalize  ui.Capitalization
	Autocorrect *bool // Nil uses the platform default.
}

func applyTextInputTraits(e ui.Element, traits TextInputTraits) {
	e.Keyboard(traits.Keyboard).ReturnKey(traits.ReturnKey).Autofill(traits.Autofill).Capitalize(traits.Capitalize)
	if traits.Autocorrect != nil {
		e.Autocorrect(*traits.Autocorrect)
	}
}

type InputProps struct {
	Placeholder, Label, Description string
	Size                            Size
	// FontSize reaches the native editor; zero uses the theme and Size ratio.
	FontSize                              float32
	Disabled, Invalid, ReadOnly, Password bool
	Search, AutoFocus                     bool
	Traits                                TextInputTraits
	// MaxLength uses the native editor's UTF-16 limit for typed/pasted/IME text.
	// Application-owned values are not truncated; zero means no limit.
	MaxLength int
	Handle    *ui.Handle
	// Callbacks run with native bound-value input. OnPaste returns true to
	// consume a paste; OnTextKey sees non-text keys before the native editor.
	OnChange, OnSubmit func(string)
	OnPaste            func(string) bool
	OnTextKey          func(ui.TextKey) bool
}

type fieldAppearanceKey struct{}
type fieldAppearanceScope struct{ invalid bool }
type textCompositionKey struct{}
type textCompositionState struct{ composing, suppressSubmit bool }
type inputGroupAppearanceKey struct{}
type inputGroupAppearance struct{ active []*inputGroupField }

type inputGroupField struct {
	invalid, multiline, disabled                 bool
	inlineStart, inlineEnd, blockStart, blockEnd bool
}

func inputGroupEditor(c *ui.Context, fields inputGroupField, build func() ui.Element) (ui.Element, inputGroupField) {
	scope := ui.Local(c.Root(), inputGroupAppearanceKey{}, func() inputGroupAppearance { return inputGroupAppearance{} })
	before := len(scope.active)
	scope.active = append(scope.active, &fields)
	defer func() { scope.active = scope.active[:before] }()
	editor := build()
	return editor, fields
}

func fieldInputInvalid(c *ui.Context, explicit bool) bool {
	scope := ui.Local(c.Root(), fieldAppearanceKey{}, func() fieldAppearanceScope { return fieldAppearanceScope{} })
	return explicit || scope.invalid
}

func fieldEditor(c *ui.Context, invalid bool, build func() ui.Element) ui.Element {
	scope := ui.Local(c.Root(), fieldAppearanceKey{}, func() fieldAppearanceScope { return fieldAppearanceScope{} })
	previous := *scope
	scope.invalid = invalid
	defer func() { *scope = previous }()
	return build()
}

func inputReferenceFont(c *ui.Context, size Size) float32 {
	if size == ExtraSmall || size == IconExtraSmall {
		return 12
	}
	if size == Small || size == IconSmall {
		return 14
	}
	if size == Large || size == IconLarge {
		return 16
	}
	width, _ := c.Size()
	if width >= 768 {
		return 14
	}
	return 16
}

func inputFont(c *ui.Context, size Size) float32 {
	return theme.ControlFontSize(c, inputReferenceFont(c, size), 0)
}

func inputLineHeight(size Size) float32 {
	if size == ExtraSmall || size == IconExtraSmall {
		return 4.0 / 3.0
	}
	return 1.5
}

func textInputAppearance(c *ui.Context, e ui.Element, invalid bool) {
	t := theme.TokensOf(c)
	border := t.Input
	if invalid {
		border = t.Destructive
		if t.Dark {
			border = t.Destructive.Alpha(.5)
		}
	}
	e.Border(1, border).FocusRing(false).Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
	if invalid {
		alpha := float32(.2)
		if t.Dark {
			alpha = .4
		}
		e.Shadow(0, 0, 0, 3, t.Destructive.Alpha(alpha))
	} else if e.FocusVisible() {
		e.Border(1, t.Ring).Shadow(0, 0, 0, 3, t.Ring.Alpha(.5))
	}
}

func styleInput(c *ui.Context, e ui.Element, p InputProps) ui.Element {
	return applyInputStyle(c, e, p, theme.StyleVega, false, false)
}

func applyInputStyle(c *ui.Context, e ui.Element, p InputProps, style theme.Style, multiline, sized bool) ui.Element {
	t, look := theme.TokensOf(c), inputStyles[style]
	dimensions := look.metrics(c, style, p, multiline)
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	group := ui.Local(c.Root(), inputGroupAppearanceKey{}, func() inputGroupAppearance { return inputGroupAppearance{} })
	e.FillWidth().MinWidth(0).Padding(dimensions.paddingY, look.paddingX).Radius(t.Radius * dimensions.radius).
		FontSize(dimensions.font).LineHeight(dimensions.line).TextAlign(ui.Start).TextColor(t.Foreground).
		PlaceholderColor(t.MutedForeground).Placeholder(p.Placeholder).Disabled(p.Disabled).DimDisabled(false).ReadOnly(p.ReadOnly).
		Invalid(p.Invalid).Cursor(ui.CursorText)
	for _, field := range group.active {
		field.invalid = field.invalid || p.Invalid
		field.multiline = field.multiline || multiline
		field.disabled = field.disabled || e.IsDisabled()
	}
	if n := len(group.active); n > 0 {
		field := group.active[n-1]
		if sized && !field.blockStart && !field.blockEnd {
			// The visible outer border supplies the space removed from the editor.
			dimensions.height -= 2
			if look.underline {
				dimensions.height++
			}
		}
		if style != theme.StyleVega && multiline {
			if style == theme.StyleLuma || style == theme.StyleSera {
				e.PaddingY(10)
			} else {
				e.PaddingY(8)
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
				e.Padding(top, look.paddingX, bottom, look.paddingX)
				dimensions.height = max(dimensions.height, dimensions.font*dimensions.line+top+bottom)
			}
			if field.inlineStart {
				e.PaddingStart(groupInputInset(look))
			}
			if field.inlineEnd {
				e.PaddingEnd(groupInputInset(look))
			}
		}
	}
	if sized {
		e.Height(dimensions.height)
	} else if multiline {
		e.MinHeight(dimensions.height)
	}
	if p.Label != "" {
		e.Label(p.Label)
	}
	if p.Description != "" {
		e.Description(p.Description)
	}
	if p.Disabled {
		e.Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	look.paint(c, e, t, e.FocusVisible(), p.Invalid, e.IsDisabled())
	return e
}

func groupInputInset(style inputStyle) float32 {
	if style.underline {
		return 8
	}
	return 6
}

func configureTextInput(c *ui.Context, e ui.Element, value *string, p InputProps) ui.Element {
	e.MaxLength(p.MaxLength).OnPaste(p.OnPaste)
	applyTextInputTraits(e, p.Traits)
	var composition *textCompositionState
	if p.OnSubmit != nil || p.OnTextKey != nil {
		composition = ui.Local(e, textCompositionKey{}, func() textCompositionState { return textCompositionState{} })
		composition.composing = e.Composing()
		e.ObserveInput(func(event ui.InputEvent) {
			switch event.Kind {
			case ui.InputCompose:
				composition.composing = event.Text != ""
			case ui.InputText:
				composition.composing = false
			case ui.InputKeyDown:
				composition.suppressSubmit = composition.composing && event.Key == ui.KeyEnter
			}
		})
	}
	if p.OnTextKey != nil {
		e.OnTextKey(func(key ui.TextKey) bool {
			if composition.composing {
				return false
			}
			return p.OnTextKey(key)
		})
	}
	if p.Handle != nil {
		e.Bind(p.Handle)
	}
	if p.AutoFocus && !e.IsDisabled() {
		e.AutoFocus()
	}
	if p.OnChange != nil {
		e.OnChange(func() { p.OnChange(*value) })
	}
	if p.OnSubmit != nil {
		e.OnSubmit(func() {
			// A raw candidate-choosing Enter can commit native marked text and
			// also raise Submitted. Observe composition before that key so the
			// same gesture never submits the form or sends a message.
			if !composition.composing && !composition.suppressSubmit {
				p.OnSubmit(*value)
			}
		})
	}
	return e
}

func Input(c *ui.Context, value *string, p InputProps) ui.Element {
	e := StyleInput(c, ui.TextInputBase(c, value), p)
	if p.Password {
		e.Password()
	}
	if p.Search {
		e.Search()
		if p.Traits.Keyboard == ui.KeyboardDefault {
			p.Traits.Keyboard = ui.KeyboardSearch
		}
		if p.Traits.ReturnKey == ui.ReturnDefault {
			p.Traits.ReturnKey = ui.ReturnSearch
		}
	}
	configureTextInput(c, e, value, p)
	return registerButtonGroupItem(c, e, groupItem{kind: groupInput, focused: e.FocusVisible(), invalid: fieldInputInvalid(c, p.Invalid)})
}

type TextareaProps struct {
	Placeholder, Label, Description string
	// Rows requests a fixed native line count. Otherwise the editor grows with
	// wrapped content, bounded by positive MinRows/MaxRows; zero max is unlimited.
	Rows, MinRows, MaxRows int
	// NoWrap keeps long lines intact and enables horizontal scrolling.
	NoWrap                      bool
	Disabled, Invalid, ReadOnly bool
	AutoFocus                   bool
	Traits                      TextInputTraits
	MaxLength                   int
	Handle                      *ui.Handle
	OnChange                    func(string)
	OnPaste                     func(string) bool
	OnTextKey                   func(ui.TextKey) bool
}

func Textarea(c *ui.Context, value *string, p TextareaProps) ui.Element {
	lo, hi := max(1, p.MinRows), p.MaxRows
	if hi <= 0 {
		hi = math.MaxInt32
	}
	hi = max(lo, hi)
	if p.Rows > 0 {
		lo, hi = p.Rows, p.Rows
	}
	p.Traits.ReturnKey = ui.ReturnDefault
	input := InputProps{Placeholder: p.Placeholder, Label: p.Label, Description: p.Description, Disabled: p.Disabled, Traits: p.Traits,
		Invalid: p.Invalid, ReadOnly: p.ReadOnly, AutoFocus: p.AutoFocus, MaxLength: p.MaxLength, Handle: p.Handle,
		OnChange: p.OnChange, OnPaste: p.OnPaste, OnTextKey: p.OnTextKey}
	e := applyInputStyle(c, ui.TextAreaBase(c, value).Lines(lo, hi), input, theme.TokensOf(c).Style.Normalized(), true, false)
	if p.NoWrap {
		e.NoWrap()
	}
	// MyGo skips editor metadata for disabled fields. Supply the model
	// value so the visible draft stays readable even when disabled.
	e.Value(*value)
	return configureTextInput(c, e, value, input)
}
