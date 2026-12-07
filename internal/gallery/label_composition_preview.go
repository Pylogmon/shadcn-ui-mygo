package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

// Application-owned data only; labels link actual native targets during the
// current build and no Element or FieldScope survives that build.
type labelCompositionPreviewState struct {
	sourceRecipePicker
	action         *ui.Signal[string]
	texts          map[string]*ui.Signal[string]
	checks         map[string]*ui.Signal[bool]
	changes        map[string]int
	editor         *ui.TextInputElement
	paymentSaved   map[string]string
	paymentSubmits int
}

var labelCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Checkbox label (docs)"},
	{Value: "rtl", Label: "Translated checkbox label"},
	{Value: "usage", Label: "Guide: Standalone label"},
	{Value: "field-usage", Label: "Guide: Label in Field"},
	{Value: "field-example", Label: "Related Field payment example"},
	{Value: "create-checkbox", Label: "Create: With Checkbox"},
	{Value: "create-input", Label: "Create: With Input"},
	{Value: "create-disabled", Label: "Create: Disabled"},
	{Value: "create-textarea", Label: "Create: With Textarea"},
}

func (p *labelCompositionPreviewState) text(key string) *ui.Signal[string] {
	key = signalField(&p.recipe).Get() + ":" + key
	if value := p.texts[key]; value != nil {
		return value
	}
	value := ""
	signal := ui.NewSignal(value)
	p.texts[key] = signal
	return signal
}
func (p *labelCompositionPreviewState) checked(key string, initial bool) *ui.Signal[bool] {
	key = signalField(&p.recipe).Get() + ":" + key
	if value := p.checks[key]; value != nil {
		return value
	}
	value := initial
	signal := ui.NewSignal(value)
	p.checks[key] = signal
	return signal
}
func (p *labelCompositionPreviewState) paymentSelect(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) ui.Element {
	if native {
		return control.NativeSelect(value, props).Style(s.MinWidth(0))
	}
	e, err := previewSelect(h, key, value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return e.Style(s.MinWidth(0))
}
func (p *labelCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.texts == nil {
		p.texts, p.checks, p.changes = map[string]*ui.Signal[string]{}, map[string]*ui.Signal[bool]{}, map[string]int{}
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Label compositions")}, display.CardSlots{
		Title: tr("Label compositions"), Description: tr("Source standalone labels and actual native checkbox, input and multiline targets."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-label", "Label configuration", "Label language", labelCompositionRecipes, func() {
				p.draw(h)
			})
			recipeStatus(signalField(&p.action).Get, ui.RoleStatus, s.FontSize(13))
		},
	})
}

func labelSourceTerms(language string) string {
	switch language {
	case "ar":
		return "قبول الشروط والأحكام"
	case "he":
		return "קבל תנאים והגבלות"
	default:
		return "Accept terms and conditions"
	}
}

func (p *labelCompositionPreviewState) checkbox(label string, field bool) {
	build := func() {
		e := control.Checkbox(p.checked("terms", false), "", control.CheckboxProps{OnCheckedChange: func(bool) { p.changes[signalField(&p.recipe).Get()]++ }})
		control.LabelFor(label, e)
	}
	if field {
		control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(_ *control.FieldScope) { build() })
	} else {
		ui.Row().Style(s.Gap(8), s.AlignSelf(s.Center)).Children(build)
	}
}

// A label declared before its target keeps source visual order; the actual
// native editor links back to that same label once constructed.
func (p *labelCompositionPreviewState) plainField(label, placeholder string, multiline, disabled bool) {
	control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
		caption := control.Label(tr(label))
		var input *ui.TextInputElement
		var area *ui.TextAreaElement
		key := signalField(&p.recipe).Peek()
		e := f.Control(func() ui.Element {
			changed := func(string) { p.changes[key]++ }
			if multiline {
				return control.Textarea(p.text("value"), control.TextareaProps{Label: tr(label), Placeholder: tr(placeholder), Disabled: disabled, OnChange: changed, Editor: &area})
			}
			return control.Input(p.text("value"), control.InputProps{Label: tr(label), Placeholder: tr(placeholder), Disabled: disabled, OnChange: changed, Editor: &input})
		})
		if input != nil {
			p.editor = input
			ui.OnCleanup(func() {
				if p.editor == input {
					p.editor = nil
				}
			})
		}
		e.Label(tr(label)).LabelledBy(caption)
		if disabled {
			caption.Style(s.Opacity(.5), s.Cursor(s.CursorNotAllowed))
		}
	})
}

func (p *labelCompositionPreviewState) draw(h *desktop.Host) {
	width := float32(384)
	if signalField(&p.recipe).Get() == "field-example" {
		width = 448
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.Gap(28)).Children(func() {
		switch signalField(&p.recipe).Get() {
		case "demo":
			p.checkbox("Accept terms and conditions", false)
		case "rtl":
			p.checkbox(labelSourceTerms(signalField(&p.language).Get()), false)
		case "usage":
			control.Label(tr("Your email address"))
		case "field-usage":
			control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr("Your email address")}, nil)
				f.Control(func() ui.Element {
					return control.Input(p.text("value"), control.InputProps{Label: tr("Your email address"), OnChange: func(string) { p.changes[signalField(&p.recipe).Get()]++ }})
				})
			})
		case "create-checkbox":
			p.checkbox("Accept terms and conditions", true)
		case "create-input":
			p.plainField("Username", "Username", false, false)
		case "create-disabled":
			p.plainField("Disabled", "Disabled", false, true)
		case "create-textarea":
			p.plainField("Message", "Message", true, false)
		case "field-example":
			p.payment(h)
		}
	})
}

func (p *labelCompositionPreviewState) paymentField(key, label, placeholder, description string, required, multiline bool) {

	control.FieldWith(control.FieldProps{Required: required}, func(f *control.FieldScope) {
		// Required belongs to the real editor; the source caption has no star.
		f.Label(control.FieldLabelProps{Label: tr(label)}, func() { ui.Text(tr(label)) })
		f.Control(func() ui.Element {
			if multiline {
				return control.Textarea(p.text(key), control.TextareaProps{Label: tr(label), Placeholder: tr(placeholder), OnChange: func(string) { p.changes[signalField(&p.recipe).Get()]++ }})
			}
			return control.Input(p.text(key), control.InputProps{Label: tr(label), Placeholder: tr(placeholder), OnChange: func(string) { p.changes[signalField(&p.recipe).Get()]++ }})
		})
		if description != "" {
			f.Description(tr(description))
		}
	}).Key(key)
}

func (p *labelCompositionPreviewState) payment(h *desktop.Host) {
	control.FieldGroup(func() {
		control.FieldSetWith(control.FieldSetProps{Legend: "Payment Method", Description: tr("All transactions are secure and encrypted")}, control.FieldSetSlots{Content: func() {

			control.FieldGroup(func() {
				p.paymentField("name", "Name on Card", "Evil Rabbit", "", true, false)
				p.paymentField("number", "Card Number", "1234 5678 9012 3456", "Enter your 16-digit card number", true, false)
				ui.Column().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(16), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					for _, kind := range []string{"month", "year"} {
						label, placeholder := "Month", "MM"
						options := []control.Option{{Value: "", Label: "MM"}}
						if kind == "year" {
							label, placeholder = "Year", "YYYY"
							options = []control.Option{{Value: "", Label: "YYYY"}}
							for year := 2024; year <= 2029; year++ {
								value := fmt.Sprint(year)
								options = append(options, control.Option{Value: value, Label: tr(value)})
							}
						} else {
							for month := 1; month <= 12; month++ {
								value := fmt.Sprintf("%02d", month)
								options = append(options, control.Option{Value: value, Label: tr(value)})
							}
						}
						ui.DynamicOn(func() bool {
							if p.nativeSource != nil {
								return p.nativeSource()
							}
							return p.native
						}, func(native bool) {
							control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
								f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
								f.Control(func() ui.Element {
									return p.paymentSelect(h, native, "source-label-"+kind, p.text(kind), control.SelectProps{Label: tr(label), Placeholder: tr(placeholder), Options: localizedOptions(options)}).Style(s.Width(s.Fill))
								})
							}).Key(kind)
						})
					}
					p.paymentField("cvv", "CVV", "123", "", true, false)
				})
			})
		}})
		control.FieldSeparator("")
		control.FieldSetWith(control.FieldSetProps{Legend: "Billing Address", Description: tr("The billing address associated with your payment method")}, control.FieldSetSlots{Content: func() {
			control.FieldGroup(func() {
				control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
					f.Control(func() ui.Element {
						return control.Checkbox(p.checked("shipping", true), "", control.CheckboxProps{OnCheckedChange: func(bool) { p.changes[signalField(&p.recipe).Get()]++ }})
					})
					f.Label(control.FieldLabelProps{Text: tr("Same as shipping address")}, nil).Style(s.FontWeight(400))
				})
			})
		}})
		control.FieldSetWith(control.FieldSetProps{}, control.FieldSetSlots{Content: func() {
			control.FieldGroup(func() { p.paymentField("comments", "Comments", "Add any additional comments", "", false, true) })
		}})
		control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(_ *control.FieldScope) {
			control.Button(tr("Submit"), control.ButtonProps{}).OnClick(func() {
				if p.text("name").Get() == "" || p.text("number").Get() == "" || p.text("cvv").Get() == "" {
					p.action.Set("Local Label validation: Complete the required payment fields.")
				} else {
					p.paymentSaved = map[string]string{}
					for _, key := range []string{"name", "number", "month", "year", "cvv", "comments"} {
						p.paymentSaved[key] = p.text(key).Get()
					}
					p.paymentSaved["shipping"] = fmt.Sprint(p.checked("shipping", true).Get())
					p.paymentSubmits++
					p.action.Set("Local Label action: Submit")
				}
			})
			control.Button(tr("Cancel"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				p.action.Set("Local Label action: Cancel")
			})
		})
	})
}
