package control

import (
	"sync"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// FieldScope is valid only during FieldWith's build callback. Declare the
// visible parts in any order and register the actual editor or choice with
// Control. Relationships are applied after every part has been built.
type FieldScope struct {
	root             ui.Element
	p                FieldProps
	error            fieldErrorContent
	errorNodes       []ui.Element
	errors           func() fieldErrorContent
	invalid          func() bool
	label            ui.Element
	target           ui.Element
	described        []ui.Element
	labelText        string
	labelTokens      func() *theme.Tokens
	choiceLabel      bool
	choiceFocused    func() bool
	alive            bool
	horizontal       func() bool
	hasContent       bool
	errorBuilt       bool
	descriptionBuilt bool
}

// FieldWith composes a Field's native parts without prescribing their order.
// Unlike the legacy convenience Field, a horizontal Content groups the label
// and description together, alongside its Control. Props.Label supplies a
// fallback accessible name when the composition deliberately omits a label.
// No Context, Element, scope or builder is retained between builds.
func FieldWith(p FieldProps, build func(*FieldScope)) ui.Element {
	errors, liveErrors := fieldErrorsOf(p)
	f := &FieldScope{p: p, error: errors, errors: liveErrors, alive: true}
	f.invalid = func() bool {
		return p.invalid() || f.error.present() || f.errors != nil && f.errors().present() || p.ErrorSource != nil && p.ErrorSource() != ""
	}
	tokens := theme.TokensReader()
	f.horizontal = fieldIsHorizontal(p)
	f.root = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(func() float32 { return fieldStyleOf(tokens().Style).gap })).Role(ui.RoleGroup).Disabled(p.disabled).DimDisabled(false)
	f.root.Style(mygostyle.When(f.horizontal, mygostyle.Direction(mygostyle.Horizontal), mygostyle.Align(mygostyle.Center)))
	f.root.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		if f.invalid() {
			return mygostyle.TextColor(tokens().Destructive)
		}
		return mygostyle.Of()
	}))
	defer func() { f.alive = false }()
	f.root.Children(func() {
		fieldEditorFrom(f.invalid, func() ui.Element {
			if build != nil {
				build(f)
			}
			if !f.descriptionBuilt && p.Description != "" {
				f.Description(p.Description)
			}
			if !f.errorBuilt {
				f.Error()
			}
			return f.root
		})
		f.finish()
	})
	return f.root
}

func fieldIsHorizontal(p FieldProps) func() bool {
	if p.Orientation != FieldResponsive {
		return func() bool { return p.Orientation == FieldHorizontal }
	}
	if p.ResponsiveWidthSource != nil {
		return func() bool { return p.ResponsiveWidthSource() >= 448 }
	}
	if p.ResponsiveWidth > 0 {
		return func() bool { return p.ResponsiveWidth >= 448 }
	}
	c := ui.Current()
	window := c.Size()
	if group, nested := fieldWidths.Load(c); nested {
		size := group.(ui.Reader[ui.Size])
		return func() bool { return size.Get().Width >= 448 }
	}
	return func() bool { return window.Get().Width >= 448 }
}

func (f *FieldScope) check() {
	if f == nil || !f.alive {
		panic("control.FieldScope: parts are valid only during FieldWith's build callback")
	}
}

// Content groups a label and its helper text in one flexible column.
func (f *FieldScope) Content(build func()) ui.Element {
	f.check()
	f.hasContent = true
	return FieldContent(build)
}

// Control registers the composition's single native target. InputGroup and
// TextareaWith roots resolve to their actual editor using the same target
// contract as Field. Button-only layout fields may omit Control entirely.
func (f *FieldScope) Control(build func() ui.Element) ui.Element {
	f.check()
	if f.target.Valid() {
		panic("control.FieldScope: a field has one Control; compose multiple fields in FieldGroup")
	}
	if build == nil {
		return ui.Element{}
	}
	root := fieldEditorFrom(f.invalid, build)
	f.target = fieldTarget(root)
	return root
}

// Label may appear before or after Control, or wrap a whole choice card.
// Rich children require Label (or Text) to name the actual native target.
func (f *FieldScope) Label(p FieldLabelProps, build func()) ui.Element {
	f.check()
	if p.Target.Valid() {
		panic("control.FieldScope: register the target with Control; Target is for standalone FieldLabel")
	}
	if f.label.Valid() {
		panic("control.FieldScope: a field has one Label")
	}
	labelDisabled := p.disabled
	p.DisabledSource = func() bool { return labelDisabled() || f.p.disabled() }
	if p.Text == "" && p.Label == "" && build == nil {
		p.Text = f.p.Label
	}
	if f.p.Required && build == nil && p.Text != "" {
		p.Text += " *"
	}
	tokens := theme.TokensReader()
	label := newFieldLabel(p, tokens, build != nil)
	f.label, f.labelTokens, f.choiceLabel = label, tokens, p.Choice
	if build != nil {
		f.choiceFocused = fieldLabelChildren(label, p.Choice, build)
	} else {
		// Control may be declared before or after Label. Defer its text
		// until the native target is known so either order gets peer styling.
		f.labelText = p.Text
	}
	if !p.Choice {
		label.Style(mygostyle.When(f.horizontal, mygostyle.Grow(1)))
	}
	return label
}

func (f *FieldScope) Description(text string) ui.Element {
	f.check()
	f.descriptionBuilt = true
	e := FieldDescription(text)
	if e.Valid() {
		f.described = append(f.described, e)
	}
	return e
}

// DescriptionFrom binds helper text to a native field without replacing it.
func (f *FieldScope) DescriptionFrom(text func() string) ui.Element {
	f.check()
	f.descriptionBuilt = true
	e := fieldDescriptionFrom(text)
	f.described = append(f.described, e)
	return e
}

func fieldDescriptionFrom(text func() string) ui.Element {
	tokens := theme.TokensReader()
	return ui.Text(text).Hidden(func() bool { return text() == "" }).Style(mygostyle.MinWidth(0),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			return mygostyle.Of(fieldStyleOf(t.Style).description.attrs(), mygostyle.TextColor(t.MutedForeground))
		}))
}

// DescriptionWith supports real native links or other rich helper content.
// Label is the complete accessible description; children are the visible UI.
func (f *FieldScope) DescriptionWith(label string, build func()) ui.Element {
	f.check()
	f.descriptionBuilt = true
	e := FieldDescriptionWith(label, build)
	if e.Valid() {
		f.described = append(f.described, e)
	}
	return e
}

// Error places the FieldProps error at the caller's chosen position. When
// omitted it is appended after the composition. Empty errors create no node.
func (f *FieldScope) Error() ui.Element {
	f.check()
	if f.errorBuilt {
		panic("control.FieldScope: Error may be declared once")
	}
	f.errorBuilt = true
	e := renderFieldError(f.error)
	var nodes []ui.Element
	if e.Valid() {
		nodes = append(nodes, e)
	}
	if f.errors != nil {
		nodes = append(nodes, renderFieldErrorsFrom(f.errors))
	}
	if source := f.p.ErrorSource; source != nil {
		nodes = append(nodes, fieldErrorFrom(source))
	}
	f.errorNodes = nodes
	f.described = append(f.described, nodes...)
	if len(nodes) > 0 {
		return nodes[0]
	}
	return ui.Element{}
}

func (f *FieldScope) finish() {
	if f.hasContent {
		f.root.Style(mygostyle.When(f.horizontal, mygostyle.Align(mygostyle.Start)))
	}
	if f.labelText != "" {
		choice := !f.choiceLabel && isFieldChoiceTarget(f.target)
		f.label.Children(func() {
			fieldText(f.labelText, func() fieldType { return fieldStyleOf(f.labelTokens().Style).composedLabel(choice) }).Unselectable()
		})
	}
	if f.choiceLabel {
		styleFieldCardFocus(f.label, f.labelTokens, func() bool {
			return f.target.FocusVisible() || f.choiceFocused != nil && f.choiceFocused()
		})
	}
	if !f.target.Valid() {
		return
	}
	if f.label.Valid() {
		f.target.LabelledBy(f.label)
	} else if f.p.Label != "" {
		f.target.Label(f.p.Label)
	}
	if f.p.Required {
		f.target.Description("Required")
	}
	for _, d := range f.described {
		f.target.DescribedBy(d)
	}
	if f.p.Invalid || f.p.InvalidSource != nil || len(f.errorNodes) > 0 {
		f.target.Invalid(f.invalid)
		for _, node := range f.errorNodes {
			f.target.ErrorMessage(node)
		}
	}
}

// FieldLabelProps explicitly supplies the pure selection state for a choice
// card. Native controls keep their own checked/selected semantics; this helper
// never creates a second checkbox/radio or a second Tab stop.
type FieldLabelProps struct {
	Text, Label                string
	Choice, Selected, Disabled bool
	SelectedSource             func() bool
	DisabledSource             func() bool
	// Target is optional for standalone labels and must belong to this build.
	// Within FieldWith use Control for order-independent association instead.
	Target ui.Element
}

func (p FieldLabelProps) disabled() bool {
	return p.Disabled || p.DisabledSource != nil && p.DisabledSource()
}

func FieldContent(build func()) ui.Element {
	tokens := theme.TokensReader()
	return ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(func() float32 { return fieldStyleOf(tokens().Style).contentGap }), mygostyle.LineHeight(1.375)).Children(build)
}

func FieldLabel(p FieldLabelProps, build func()) ui.Element {
	tokens := theme.TokensReader()
	e := newFieldLabel(p, tokens, build != nil)
	target := p.Target
	if target.Valid() {
		target = fieldTarget(target)
	}
	if build == nil && p.Text != "" {
		choice := !p.Choice && isFieldChoiceTarget(target)
		build = func() {
			fieldText(p.Text, func() fieldType { return fieldStyleOf(tokens().Style).composedLabel(choice) }).Unselectable()
		}
	}
	focused := fieldLabelChildren(e, p.Choice, build)
	if target.Valid() {
		target.LabelledBy(e)
	}
	if p.Choice {
		styleFieldCardFocus(e, tokens, func() bool {
			return target.FocusVisible() || focused()
		})
	}
	return e
}

func newFieldLabel(p FieldLabelProps, tokens func() *theme.Tokens, rich bool) ui.Element {
	name := p.Label
	if name == "" {
		name = p.Text
	}
	if name == "" && rich {
		panic("control.FieldLabel: rich content needs Label or Text")
	}
	e := ui.Row().Style(mygostyle.MinWidth(0), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center),
		mygostyle.Dynamic(func() mygostyle.Attr { return fieldStyleOf(tokens().Style).composedLabel(false).attrs() }),
		mygostyle.When(p.disabled, mygostyle.Opacity(.5)),
	).Label(name).Disabled(p.disabled).DimDisabled(false)
	if p.Choice {
		styleFieldCard(e, p, tokens)
	}
	return e
}

func fieldLabelChildren(e ui.Element, card bool, build func()) func() bool {
	if !card || build == nil {
		if build != nil {
			e.Children(build)
		}
		return func() bool { return false }
	}
	c := ui.Current()
	var controls []ui.Element
	previous, nested := fieldCards.Swap(c, &controls)
	defer func() {
		if nested {
			fieldCards.Store(c, previous)
		} else {
			fieldCards.Delete(c)
		}
	}()
	e.Children(build)
	return func() bool {
		for _, control := range controls {
			if control.FocusVisible() {
				return true
			}
		}
		return false
	}
}

func FieldTitle(text string) ui.Element {
	tokens := theme.TokensReader()
	return fieldText(text, func() fieldType { return fieldStyleOf(tokens().Style).title }).Style(mygostyle.MinWidth(0))
}

func FieldDescription(text string) ui.Element {
	if text == "" {
		return ui.Element{}
	}
	return fieldDescriptionFrom(func() string { return text })
}

func FieldDescriptionWith(label string, build func()) ui.Element {
	if build == nil {
		return FieldDescription(label)
	}
	if label == "" {
		panic("control.FieldDescriptionWith: rich content needs an accessible label")
	}
	tokens := theme.TokensReader()
	return ui.Column().Style(mygostyle.MinWidth(0), mygostyle.Gap(4),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			return mygostyle.Of(fieldStyleOf(t.Style).description.attrs(), mygostyle.TextColor(t.MutedForeground))
		}),
	).Label(label).Children(build)
}

type FieldLegendVariant uint8

const (
	FieldLegendDefault FieldLegendVariant = iota
	FieldLegendLabel
)

func FieldLegend(text string, variant ...FieldLegendVariant) ui.Element {
	tokens := theme.TokensReader()
	look := func() fieldStyle { return fieldStyleOf(tokens().Style) }
	isLabel := len(variant) > 0 && variant[0] == FieldLegendLabel
	legend := fieldText(text, func() fieldType {
		if isLabel {
			return look().legendLabel
		}
		return look().legend
	}).Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Margin(0, 0, look().legendMargin, 0) }))
	fieldLegends.Store(legend, fieldLegendInfo{text, isLabel})
	ui.OnCleanup(func() { fieldLegends.Delete(legend) })
	return legend
}

type fieldLegendInfo struct {
	text  string
	label bool
}

var fieldLegends sync.Map // map[ui.Element]fieldLegendInfo

type FieldSetSlots struct {
	Legend, Description func() ui.Element
	Content             func()
}

// FieldSetWith allows native rich legend/description content while keeping
// the group named and described. Callbacks are consumed in this build only.
func FieldSetWith(p FieldSetProps, slots FieldSetSlots) ui.Element {
	tokens := theme.TokensReader()
	setGap := func() float32 { return fieldStyleOf(tokens().Style).setGap }
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(setGap)).Role(ui.RoleGroup).Label(p.Legend).Disabled(p.disabled).DimDisabled(false)
	root.Children(func() {
		if slots.Legend != nil || slots.Description != nil || p.Legend != "" || p.Description != "" || p.DescriptionSource != nil {
			// HTML's legend is outside the fieldset's flex formatting context.
			// A native header group preserves its 12px margin and the following
			// description's -6px adjustment without adding the content gap.
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(func() {
				var legend, description ui.Element
				var legendInfo fieldLegendInfo
				if slots.Legend != nil {
					legend = slots.Legend()
				} else if p.Legend != "" {
					legend = FieldLegend(p.Legend)
				}
				if legend.Valid() {
					if info, ok := fieldLegends.Load(legend); ok {
						legendInfo = info.(fieldLegendInfo)
						if p.Legend == "" {
							root.Label(legendInfo.text)
						}
					}
					root.LabelledBy(legend)
				}
				if slots.Description != nil {
					description = slots.Description()
				} else if p.DescriptionSource != nil {
					description = fieldDescriptionFrom(p.DescriptionSource)
					root.Style(mygostyle.Gap(func() float32 {
						if p.DescriptionSource() == "" {
							return 0
						}
						return setGap()
					}))
				} else if p.Description != "" {
					description = FieldDescription(p.Description)
				}
				if description.Valid() {
					if legend.Valid() && !legendInfo.label {
						description.Style(mygostyle.Margin(-6, 0, 0, 0))
					}
					root.DescribedBy(description)
				} else {
					// A lone HTML legend's margin is the only spacing before
					// the fieldset body; it is not also a flex-gap participant.
					root.Style(mygostyle.Gap(0))
				}
			})
		}
		if slots.Content != nil {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(setGap)).Children(func() { slots.Content() })
		}
	})
	return root
}

// FieldSeparator draws a decorative rule, optionally interrupted by real text.
func FieldSeparator(text string) ui.Element {
	t := theme.TokensOf()
	typography := fieldStyleOf(t.Style).message
	line := func() {
		ui.Box().Style(mygostyle.Height(1), mygostyle.Grow(1), mygostyle.Background(t.Border)).AccessHidden(true).IgnoreInput(true)
	}
	return ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Height(20), mygostyle.Margin(-8, 0, -8, 0), mygostyle.Align(mygostyle.Center)).Children(func() {
		line()
		if text != "" {
			typography.text(text).Style(mygostyle.Padding(0, 8, 0, 8), mygostyle.TextColor(t.MutedForeground), mygostyle.Background(t.Background), mygostyle.NoShrink(true))
			line()
		}
	})
}
