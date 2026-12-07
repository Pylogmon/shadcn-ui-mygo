package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

// Application drafts and selection values only. Field scopes and native editor
// Elements are constructed by the current view and are never retained here.
type textareaCompositionPreviewState struct {
	sourceRecipePicker
	action    *ui.Signal[string]
	drafts    map[string]*ui.Signal[string]
	changes   map[string]int
	submitted map[string]string
	sends     int
}

var textareaCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Basic (docs)"},
	{Value: "field", Label: "Field with preceding description"},
	{Value: "disabled", Label: "Disabled field (docs)"},
	{Value: "invalid", Label: "Invalid field (docs)"},
	{Value: "button", Label: "Send message"},
	{Value: "rtl", Label: "Translated feedback"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-invalid", Label: "Create: Invalid editor"},
	{Value: "create-label", Label: "Create: Label with six rows"},
	{Value: "create-description", Label: "Create: Six rows and following description"},
	{Value: "create-disabled", Label: "Create: Disabled editor"},
}

func (p *textareaCompositionPreviewState) draft(key string) *ui.Signal[string] {
	if value := p.drafts[key]; value != nil {
		return value
	}
	value := ""
	signal := ui.NewSignal(value)
	p.drafts[key] = signal
	return signal
}

func (p *textareaCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts, p.changes = map[string]*ui.Signal[string]{}, map[string]int{}
		p.submitted = map[string]string{}
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Textarea compositions")}, display.CardSlots{
		Title: tr("Textarea compositions"), Description: tr("Source multiline editors, field order, native selection and local message drafts."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-textarea", "Textarea configuration", "Textarea language", textareaCompositionRecipes, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(p.draw)
			})
			recipeStatus(signalField(&p.action).Get, ui.RoleStatus, s.FontSize(13))
		},
	})
}

func textareaSourceWords(language string) (label, placeholder, description string) {
	switch language {
	case "ar":
		return "التعليقات", "تعليقاتك تساعدنا على التحسين...", "شاركنا أفكارك حول خدمتنا."
	case "he":
		return "משוב", "המשוב שלך עוזר לנו להשתפר...", "שתף את מחשבותיך על השירות שלנו."
	default:
		return "Feedback", "Your feedback helps us improve...", "Share your thoughts about our service."
	}
}

func (p *textareaCompositionPreviewState) draw() {
	label, placeholder, description := "", "Type your message here.", ""
	rows, field, before := 0, false, false
	disabled, fieldDisabled, invalid := false, false, false
	width := float32(0)
	switch signalField(&p.recipe).Get() {
	case "demo", "button":
		width = 320
	case "field":
		label, description, field, before, width = "Message", "Enter your message below.", true, true, 320
	case "disabled":
		label, field, disabled, fieldDisabled, width = "Message", true, true, true, 320
	case "invalid":
		label, description, field, invalid, width = "Message", "Please enter a valid message.", true, true, 320
	case "rtl":
		label, placeholder, description = textareaSourceWords(signalField(&p.language).Get())
		rows, field, width = 4, true, 320
	case "create-invalid":
		invalid = true
	case "create-label":
		label, rows, field = "Message", 6, true
	case "create-description":
		label, description, rows, field = "Message", "Type your message and press enter to send.", 6, true
	case "create-disabled":
		label, field, disabled = "Message", true, true
	}
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8))
	if width > 0 {
		container.Style(s.MaxWidth(width))
	}
	container.Children(func() {
		name := label
		if name == "" {
			name = placeholder
		}
		editor := func() ui.Element {
			key := signalField(&p.recipe).Peek()
			return control.Textarea(p.draft(key), control.TextareaProps{Label: tr(name), Placeholder: tr(placeholder), Rows: rows, Disabled: disabled, Invalid: invalid, OnChange: func(string) {
				p.changes[key]++
			}})
		}
		if field {
			control.FieldWith(control.FieldProps{Disabled: fieldDisabled, Invalid: invalid}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
				if before {
					f.Description(tr(description))
				}
				f.Control(editor)
				if !before && description != "" {
					f.Description(tr(description))
				}
			})
		} else {
			editor()
		}
		if signalField(&p.recipe).Get() == "button" {
			control.Button(tr("Send message"), control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(func() {
				p.submitted[p.recipe.Get()] = p.draft(signalField(&p.recipe).Get()).Get()
				p.sends++
				signalField(&p.action).Set("Local textarea action: Send message")
			})
		}
	})
}
