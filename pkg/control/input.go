package control

import (
	"strings"
	"sync"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func Label(text string) ui.Element {
	return fieldCaption(text, false)
}

func fieldCaption(text string, choice bool) ui.Element {
	tokens := theme.TokensReader()
	return fieldText(text, func() fieldType { return fieldStyleOf(tokens().Style).labelForChoice(choice) }).
		Style(mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground })).Unselectable()
}

type FieldProps struct {
	Label, Description, Error string
	// ErrorSource supplies an additional live message for a retained editor.
	ErrorSource func() string
	// Errors extends the single Error convenience with deduplicated messages.
	// ErrorContent replaces their visual text/list in the current build only;
	// ErrorLabel supplies its accessible summary, defaulting to Error/Errors.
	Errors []string
	// ErrorsSource follows validation messages or custom error content.
	ErrorsSource       func() FieldErrorProps
	ErrorLabel         string
	ErrorContent       func()
	Required, Disabled bool
	// Invalid marks the field independently of whether error text is present.
	Invalid                       bool
	InvalidSource, DisabledSource func() bool
	Orientation                   FieldOrientation
	// LabelWidth reserves label room in horizontal layouts; zero uses 140 DIPs.
	LabelWidth float32
	// ResponsiveWidth is the enclosing FieldGroup's width for responsive fields.
	// Without a FieldGroup or this override the window width is used.
	ResponsiveWidth       float32
	ResponsiveWidthSource func() float32
}

func (p FieldProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}
func (p FieldProps) invalid() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }

type FieldOrientation uint8

const (
	FieldVertical FieldOrientation = iota
	FieldHorizontal
	FieldResponsive
)

var fieldWidths sync.Map // map[*ui.Context]ui.Reader[ui.Size]

// FieldGroup supplies its measured width to responsive fields.
func FieldGroup(content func()) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(func() float32 { return fieldStyleOf(tokens().Style).groupGap }))
	previous, nested := fieldWidths.Swap(c, root.Size())
	defer func() {
		if nested {
			fieldWidths.Store(c, previous)
		} else {
			fieldWidths.Delete(c)
		}
	}()
	return root.Children(content)
}

type FieldSetProps struct {
	Legend, Description string
	Disabled            bool
	DisabledSource      func() bool
	DescriptionSource   func() string
}

func (p FieldSetProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

func FieldSet(p FieldSetProps, content func()) ui.Element {
	tokens := theme.TokensReader()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(func() float32 { return fieldStyleOf(tokens().Style).setGap })).Role(ui.RoleGroup).Label(p.Legend).Disabled(p.disabled)
	return root.Children(func() {
		if p.Legend != "" {
			fieldText(p.Legend, func() fieldType { return fieldStyleOf(tokens().Style).legend })
		}
		if p.Description != "" {
			root.DescribedBy(FieldDescription(p.Description))
		}
		if p.DescriptionSource != nil {
			root.DescribedBy(fieldDescriptionFrom(p.DescriptionSource))
		}
		if content != nil {
			content()
		}
	})
}

// LabelFor associates an independently built label with its editor. Native
// label activation focuses text fields and toggles checkboxes/radios/switches.
func LabelFor(text string, editor ui.Element) ui.Element {
	target := fieldTarget(editor)
	label := fieldCaption(text, isFieldChoiceTarget(target))
	if disabled, ok := choiceTargets.Load(target); ok {
		label.Disabled(disabled.(func() bool))
	}

	target.Label(text).LabelledBy(label)
	return label
}

var editorTargets sync.Map // map[ui.Element]ui.Element

func registerEditorTarget(root, target ui.Element) {
	editorTargets.Store(root, target)
	ui.OnCleanup(func() { editorTargets.Delete(root) })
}

func fieldTarget(root ui.Element) ui.Element {
	if value, ok := editorTargets.Load(root); ok {
		if target := value.(ui.Element); target.Valid() {
			return target
		}
	}
	return root
}

// Field links its label and helper text to the returned editor for assistive technology.
func Field(p FieldProps, editor func() ui.Element) ui.Element {
	tokens := theme.TokensReader()
	look := func() fieldStyle { return fieldStyleOf(tokens().Style) }
	errorContent, liveErrors := fieldErrorsOf(p)
	invalid := func() bool {
		return p.invalid() || errorContent.present() || liveErrors != nil && liveErrors().present() || p.ErrorSource != nil && p.ErrorSource() != ""
	}
	root := ui.Column().Style(mygostyle.Gap(func() float32 { return look().gap }), mygostyle.Width(mygostyle.Fill)).Disabled(p.disabled).Role(ui.RoleGroup)
	horizontal := fieldIsHorizontal(p)
	root.Style(mygostyle.When(horizontal, mygostyle.Direction(mygostyle.Horizontal), mygostyle.Align(mygostyle.Start)))
	return root.Children(func() {
		label := p.Label
		if p.Required {
			label += " *"
		}
		var title ui.Element
		if label != "" {
			title = ui.Row().Role(ui.RoleText).Label(label)
			width := p.LabelWidth
			if width <= 0 {
				width = 140
			}
			title.Style(mygostyle.When(horizontal,
				mygostyle.Width(width), mygostyle.NoShrink(true), mygostyle.Padding(8, 0, 8, 0),
			))
		}
		ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(func() float32 { return look().contentGap })).Children(func() {
			input := fieldTarget(fieldEditorFrom(invalid, editor))
			if p.Invalid || p.InvalidSource != nil {
				input.Invalid(invalid)
			}
			if label != "" {
				title.Children(func() { fieldCaption(label, isFieldChoiceTarget(input)).AccessHidden(true) })
				input.Label(label).LabelledBy(title)
			}
			if p.Required {
				input.Description("Required")
			}
			if p.Description != "" {
				input.DescribedBy(FieldDescription(p.Description))
			}
			if errorContent.present() {
				desc := renderFieldError(errorContent)
				input.Invalid(true).ErrorMessage(desc).DescribedBy(desc)
			}
			if p.ErrorSource != nil {
				desc := fieldErrorFrom(p.ErrorSource)
				input.Invalid(invalid).ErrorMessage(desc).DescribedBy(desc)
			}
			if liveErrors != nil {
				desc := renderFieldErrorsFrom(liveErrors)
				input.Invalid(invalid).ErrorMessage(desc).DescribedBy(desc)
			}
		})
	})
}

type InputGroupAlign string

const (
	InputGroupInlineStart InputGroupAlign = "inline-start"
	InputGroupInlineEnd   InputGroupAlign = "inline-end"
	InputGroupBlockStart  InputGroupAlign = "block-start"
	InputGroupBlockEnd    InputGroupAlign = "block-end"
)

type InputGroupProps struct {
	Prefix, Suffix                               string
	Disabled, Invalid                            bool
	DisabledSource, InvalidSource                func() bool
	InlineStart, InlineEnd, BlockStart, BlockEnd func()
	Label                                        string
	// StyleAddon styles each populated addon in the current build.
	StyleAddon func(InputGroupAlign, ui.Element)
}

// InputGroup surrounds an editor with units, shortcuts, or supporting text.
func InputGroup(p InputGroupProps, editor func() ui.Element) ui.Element {
	p.Invalid = fieldInputInvalid(p.Invalid)
	tokens := theme.TokensReader()
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Role(ui.RoleGroup).Disabled(disabled)
	// Treat the compound control as one joined group item, rather than
	// accidentally joining the action buttons inside its addons.
	scope := groupScope()
	var parent *groupBuild
	before := 0
	if len(scope.active) > 0 {
		parent = scope.active[len(scope.active)-1]
		before = len(parent.items)
	}
	var input ui.Element
	var field inputGroupField
	invalid := func() bool {
		return p.Invalid || p.InvalidSource != nil && p.InvalidSource() || anyInputState(field.invalid)
	}
	positions := inputGroupField{
		inlineStart: p.Prefix != "" || p.InlineStart != nil,
		inlineEnd:   p.Suffix != "" || p.InlineEnd != nil,
		blockStart:  p.BlockStart != nil,
		blockEnd:    p.BlockEnd != nil,
	}
	var handle ui.Element
	// Buttons inside an addon retain native activation; unhandled addon pointer
	// presses focus the editor, matching input-group icon/text click behavior.
	addon := func(align InputGroupAlign, content func()) {
		if content == nil {
			return
		}
		a := ui.Row().Key(string(align)).Style(mygostyle.Align(mygostyle.Center), mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			style := t.Style.Normalized()
			look := inputStyles[style]
			base := mygostyle.Of(mygostyle.Gap(look.addonGap), mygostyle.TextColor(t.MutedForeground), mygostyle.FontSize(look.addonFont))
			if align == InputGroupBlockStart || align == InputGroupBlockEnd {
				return mygostyle.Of(base, mygostyle.Width(mygostyle.Fill), mygostyle.Padding(look.addonBlockY, look.addonBlockX))
			}
			pad := mygostyle.Padding(0, look.addonInlineX, 0, look.addonInlineX)
			if style == theme.StyleVega {
				pad = mygostyle.Padding(4, 0)
			}
			return mygostyle.Of(base, pad, mygostyle.NoShrink(true))
		}))
		if p.StyleAddon != nil {
			p.StyleAddon(align, a)
		}
		a.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 && !disabled() {
				handle.Focus()
			}
		}).Children(content)
	}
	root.Children(func() {
		addon(InputGroupBlockStart, p.BlockStart)
		ui.Row().Key("control").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(0), mygostyle.Align(mygostyle.Center)).Children(func() {
			if positions.inlineStart {
				addon(InputGroupInlineStart, func() {
					if p.Prefix != "" {
						ui.Text(p.Prefix)
					}
					if p.InlineStart != nil {
						p.InlineStart()
					}
				})
			}
			var container ui.Element
			container, field = inputGroupEditor(positions, editor)
			container.Style(mygostyle.Grow(1), mygostyle.MinWidth(0))
			input = fieldTarget(container)
			input.Ref(&handle).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Radius(0), mygostyle.BorderWidth(0), mygostyle.BorderColor(mygostyle.Transparent), mygostyle.Background(mygostyle.Transparent), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0, Color: mygostyle.Transparent})).FocusRing(false)
			// The enclosing disabled group is inherited. Do not overwrite an
			// editor's explicit Disabled/Invalid with the wrapper's false values.
			if p.Invalid || p.InvalidSource != nil || len(field.invalid) > 0 {
				input.Invalid(invalid)
			}
			if p.Label != "" {
				input.Label(p.Label)
			}
			if positions.inlineEnd {
				addon(InputGroupInlineEnd, func() {
					if p.Suffix != "" {
						ui.Text(p.Suffix)
					}
					if p.InlineEnd != nil {
						p.InlineEnd()
					}
				})
			}
		})
		addon(InputGroupBlockEnd, p.BlockEnd)
	})
	registerEditorTarget(root, input)
	root.Invalid(invalid).FocusRing(false).Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		style := t.Style.Normalized()
		look := inputStyles[style]
		radius := look.groupRadius
		if positions.blockStart || positions.blockEnd {
			radius = look.blockGroupRadius
		}
		if field.multiline {
			radius = look.textareaRadius
		}
		bad := invalid()
		editorDisabled := anyInputState(field.disabled)
		attrs := []mygostyle.Attr{mygostyle.Radius(t.Radius * radius), look.paintAttrs(t, input.FocusVisible(), bad, disabled() || editorDisabled)}
		if style == theme.StyleVega {
			if !t.Dark {
				attrs = append(attrs, mygostyle.Background(t.Background))
			}
			if bad {
				attrs = append(attrs, mygostyle.BorderColor(t.Destructive))
			}
		}
		if disabled() || look.disabledFill && editorDisabled {
			attrs = append(attrs, mygostyle.Opacity(.5))
		}
		return mygostyle.Of(attrs...)
	}))
	inputStyles[tokens().Style.Normalized()].transition(root)
	input.Style(mygostyle.When(func() bool {
		style := tokens().Style.Normalized()
		return style != theme.StyleVega && (disabled() || inputStyles[style].disabledFill && anyInputState(field.disabled))
	}, mygostyle.Opacity(1)))

	if parent != nil {
		parent.items = parent.items[:before]
	}
	return registerButtonGroupItem(root, groupItem{kind: groupInputBox, focused: input.FocusVisible, invalidSource: invalid})
}

func InputGroupButton(label string, props ...ButtonProps) ui.Element {
	p := ButtonProps{Variant: Ghost, Size: ExtraSmall}
	if len(props) > 0 {
		p = props[0]
	}
	if p.Size == DefaultSize {
		p.Size = ExtraSmall
	}
	return styleButton(ui.ButtonBase(), label, p, true)
}

// Validator returns an empty string for a valid value, or a user-facing error.
type Validator func(string) string

func Required(message string) Validator {
	return func(s string) string {
		if strings.TrimSpace(s) == "" {
			return message
		}
		return ""
	}
}

func Validate(value string, validators ...Validator) string {
	for _, check := range validators {
		if err := check(value); err != "" {
			return err
		}
	}
	return ""
}
