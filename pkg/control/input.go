package control

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func Label(c *ui.Context, text string) ui.Element {
	return fieldCaption(c, text, false)
}

func fieldCaption(c *ui.Context, text string, choice bool) ui.Element {
	t := theme.TokensOf(c)
	return fieldStyleOf(t.Style).labelForChoice(choice).text(c, text).TextColor(t.Foreground).Unselectable()
}

type FieldProps struct {
	Label, Description, Error string
	// Errors extends the single Error convenience with deduplicated messages.
	// ErrorContent replaces their visual text/list in the current build only;
	// ErrorLabel supplies its accessible summary, defaulting to Error/Errors.
	Errors             []string
	ErrorLabel         string
	ErrorContent       func(*ui.Context)
	Required, Disabled bool
	// Invalid marks the field independently of whether error text is present.
	Invalid     bool
	Orientation FieldOrientation
	// LabelWidth reserves label room in horizontal layouts; zero uses 140 DIPs.
	LabelWidth float32
	// ResponsiveWidth is the enclosing FieldGroup's width for responsive fields.
	// Without a FieldGroup or this override the window width is used.
	ResponsiveWidth float32
}

type FieldOrientation uint8

const (
	FieldVertical FieldOrientation = iota
	FieldHorizontal
	FieldResponsive
)

type fieldGroupLayout struct {
	width  float32
	active bool
}

// FieldGroup stacks fields and supplies its measured width for responsive
// fields. A changed layout requests one correction frame; stable groups do not
// schedule an idle render loop.
func FieldGroup(c *ui.Context, content func()) ui.Element {
	root := ui.Column(c).FillWidth().Gap(fieldStyleOf(theme.TokensOf(c).Style).groupGap)
	s := ui.Local(c.Root(), "shadcn.control.field-group", func() fieldGroupLayout { return fieldGroupLayout{} })
	previous := *s
	measured := ui.Local(root, "responsive-width", func() float32 { return 0 })
	root.Draw(func(_ *ui.Painter, r ui.Rect) {
		difference := *measured - r.W
		if difference > .25 || difference < -.25 {
			*measured = r.W
			c.Invalidate()
		}
	})
	width := *measured
	if width <= 0 {
		width, _ = c.Size()
	}
	s.width, s.active = width, true
	defer func() { *s = previous }()
	return root.Children(content)
}

type FieldSetProps struct {
	Legend, Description string
	Disabled            bool
}

func FieldSet(c *ui.Context, p FieldSetProps, content func()) ui.Element {
	style := fieldStyleOf(theme.TokensOf(c).Style)
	root := ui.Column(c).FillWidth().Gap(style.setGap).Role(ui.RoleGroup).Label(p.Legend).Disabled(p.Disabled)
	return root.Children(func() {
		if p.Legend != "" {
			style.legend.text(c, p.Legend)
		}
		if p.Description != "" {
			root.DescribedBy(FieldDescription(c, p.Description))
		}
		if content != nil {
			content()
		}
	})
}

// LabelFor associates an independently built label with its editor. Native
// label activation focuses text fields and toggles checkboxes/radios/switches.
func LabelFor(c *ui.Context, text string, editor ui.Element) ui.Element {
	target := fieldTarget(c, editor)
	label := fieldCaption(c, text, isFieldChoiceTarget(target))
	if target.IsDisabled() {
		label.Cursor(ui.CursorNotAllowed)
		// A normally disabled ancestor already supplies the native dim layer.
		// A disabled peer needs the source label treatment independently.
		if !label.IsDisabled() {
			label.Opacity(.5)
		}
	}
	target.Label(text).LabelledBy(label)
	return label
}

func fieldTarget(c *ui.Context, root ui.Element) ui.Element {
	handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
	if target := c.Resolve(*handle); target.Valid() {
		return target
	}
	return root
}

// Field links its label and helper text to the returned editor for assistive technology.
func Field(c *ui.Context, p FieldProps, editor func() ui.Element) ui.Element {
	style := fieldStyleOf(theme.TokensOf(c).Style)
	messages := p.Errors
	if p.Error != "" {
		messages = append([]string{p.Error}, messages...)
	}
	errorContent := resolveFieldError(FieldErrorProps{Errors: messages, Label: p.ErrorLabel, Content: p.ErrorContent})
	root := ui.Column(c).Gap(style.gap).FillWidth().Disabled(p.Disabled).Role(ui.RoleGroup)
	horizontal := fieldIsHorizontal(c, p)
	if horizontal {
		root.Row().AlignItems(ui.Start)
	}
	return root.Children(func() {
		label := p.Label
		if p.Required {
			label += " *"
		}
		var title ui.Element
		if label != "" {
			title = ui.Row(c).Role(ui.RoleText).Label(label)
			if horizontal {
				width := p.LabelWidth
				if width <= 0 {
					width = 140
				}
				title.Width(width).Shrink(0).PaddingY(8)
			}
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(style.contentGap).Children(func() {
			input := fieldTarget(c, fieldEditor(c, p.Invalid || errorContent.present(), editor))
			if p.Invalid {
				input.Invalid(true)
			}
			if label != "" {
				title.Children(func() { fieldCaption(c, label, isFieldChoiceTarget(input)).AccessHidden(true) })
				input.Label(label).LabelledBy(title)
			}
			if p.Required {
				input.Description("Required")
			}
			if p.Description != "" {
				input.DescribedBy(FieldDescription(c, p.Description))
			}
			if errorContent.present() {
				desc := renderFieldError(c, errorContent)
				input.Invalid(true).ErrorMessage(desc).DescribedBy(desc)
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
	InlineStart, InlineEnd, BlockStart, BlockEnd func()
	Label                                        string
	// StyleAddon styles each populated addon in the current build.
	StyleAddon func(InputGroupAlign, ui.Element)
}

// InputGroup surrounds an editor with units, shortcuts, or supporting text.
func InputGroup(c *ui.Context, p InputGroupProps, editor func() ui.Element) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	t := theme.TokensOf(c)
	style := t.Style.Normalized()
	look := inputStyles[style]
	root := ui.Column(c).FillWidth().MinWidth(0).Role(ui.RoleGroup).Disabled(p.Disabled)
	// Treat the compound control as one joined group item, rather than
	// accidentally joining the action buttons inside its addons.
	scope := groupScope(c)
	var parent *groupBuild
	before := 0
	if len(scope.active) > 0 {
		parent = scope.active[len(scope.active)-1]
		before = len(parent.items)
	}
	var input ui.Element
	var field inputGroupField
	positions := inputGroupField{
		inlineStart: p.Prefix != "" || p.InlineStart != nil,
		inlineEnd:   p.Suffix != "" || p.InlineEnd != nil,
		blockStart:  p.BlockStart != nil,
		blockEnd:    p.BlockEnd != nil,
	}
	handle := ui.Local(root, "shadcn.control.editor-target", func() ui.Handle { return ui.Handle{} })
	// Buttons inside an addon retain native activation; unhandled addon pointer
	// presses focus the editor, matching input-group icon/text click behavior.
	addon := func(align InputGroupAlign, content func()) {
		if content == nil {
			return
		}
		a := ui.Row(c.Key(string(align))).Gap(look.addonGap).AlignItems(ui.Center).TextColor(t.MutedForeground).FontSize(look.addonFont)
		if align == InputGroupBlockStart || align == InputGroupBlockEnd {
			a.FillWidth().Padding(look.addonBlockY, look.addonBlockX)
		} else {
			a.PaddingX(look.addonInlineX).Shrink(0)
			if style == theme.StyleVega {
				a.PaddingY(4)
			}
		}
		if p.StyleAddon != nil {
			p.StyleAddon(align, a)
		}
		a.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 && !p.Disabled {
				handle.Focus()
			}
			return false
		}).Children(content)
	}
	root.Children(func() {
		addon(InputGroupBlockStart, p.BlockStart)
		ui.Row(c.Key("control")).FillWidth().Gap(0).AlignItems(ui.Center).Children(func() {
			if positions.inlineStart {
				addon(InputGroupInlineStart, func() {
					if p.Prefix != "" {
						ui.Text(c, p.Prefix)
					}
					if p.InlineStart != nil {
						p.InlineStart()
					}
				})
			}
			var container ui.Element
			container, field = inputGroupEditor(c, positions, editor)
			container.Grow(1).MinWidth(0)
			input = fieldTarget(c, container)
			p.Invalid = p.Invalid || field.invalid
			input.Bind(handle).Grow(1).MinWidth(0).Radius(0).Border(0, ui.Transparent).Background(ui.Transparent).FocusRing(false).Shadow(0, 0, 0, 0, ui.Transparent)
			// The enclosing disabled group is inherited. Do not overwrite an
			// editor's explicit Disabled/Invalid with the wrapper's false values.
			if p.Disabled {
				input.Disabled(true)
			}
			if p.Invalid {
				input.Invalid(true)
			}
			if p.Label != "" {
				input.Label(p.Label)
			}
			if positions.inlineEnd {
				addon(InputGroupInlineEnd, func() {
					if p.Suffix != "" {
						ui.Text(c, p.Suffix)
					}
					if p.InlineEnd != nil {
						p.InlineEnd()
					}
				})
			}
		})
		addon(InputGroupBlockEnd, p.BlockEnd)
	})
	radius := look.groupRadius
	if positions.blockStart || positions.blockEnd {
		radius = look.blockGroupRadius
	}
	if field.multiline {
		radius = look.textareaRadius
	}
	root.Radius(t.Radius * radius).Invalid(p.Invalid)
	look.paint(c, root, t, input.FocusVisible(), p.Invalid, p.Disabled || field.disabled)
	if style == theme.StyleVega {
		// Match the legacy Vega group surface when nested in a custom root.
		if !t.Dark {
			root.Background(t.Background)
		}
		if p.Invalid {
			root.BorderColor(t.Destructive)
		}
	}
	if p.Disabled || look.disabledFill && field.disabled {
		root.Opacity(.5)
		if style != theme.StyleVega {
			input.Opacity(1)
		}
	}

	if parent != nil {
		parent.items = parent.items[:before]
	}
	return registerButtonGroupItem(c, root, groupItem{kind: groupInputBox, focused: input.FocusVisible(), invalid: p.Invalid})
}

func InputGroupButton(c *ui.Context, label string, props ...ButtonProps) ui.Element {
	p := ButtonProps{Variant: Ghost, Size: ExtraSmall}
	if len(props) > 0 {
		p = props[0]
	}
	if p.Size == DefaultSize {
		p.Size = ExtraSmall
	}
	return styleButton(c, ui.ButtonBase(c), label, p, true)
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
