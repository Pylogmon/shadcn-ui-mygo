package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Application-owned drafts only. Every Field scope, Element and callback is
// constructed with the current view Context and is consumed during that build.
type radioCompositionPreviewState struct {
	sourceRecipePicker
	action  string
	values  map[string]*ui.Signal[string]
	changes map[string]int
}

var radioCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Spacing"},
	{Value: "description", Label: "Spacing descriptions"},
	{Value: "choice-card", Label: "Plan choice cards"},
	{Value: "fieldset", Label: "Subscription plan fieldset"},
	{Value: "disabled", Label: "One disabled option"},
	{Value: "invalid", Label: "Invalid notification preferences"},
	{Value: "rtl", Label: "Translated spacing descriptions"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-descriptions", Label: "Create: With Descriptions"},
	{Value: "create-fieldset", Label: "Create: With FieldSet"},
	{Value: "create-grid", Label: "Create: Grid Layout"},
	{Value: "create-disabled", Label: "Create: Disabled Group"},
	{Value: "create-invalid", Label: "Create: Invalid"},
}

type radioSourceOption struct {
	value, label, description string
	disabled                  bool
}
type radioSourceRecipe struct {
	initial, legend, description  string
	options                       []radioSourceOption
	card, grid, invalid, disabled bool
	legendLabel, medium           bool
	width                         float32
}

func radioSourceRecipeFor(key, language string) radioSourceRecipe {
	spacing := []radioSourceOption{{value: "default", label: "Default"}, {value: "comfortable", label: "Comfortable"}, {value: "compact", label: "Compact"}}
	r := radioSourceRecipe{initial: "comfortable", options: spacing, width: 384}
	switch key {
	case "demo":
		r.medium = true
	case "description", "rtl":
		words := radioSourceWords(language)
		if key != "rtl" {
			words = radioSourceWords("en")
		}
		for i, value := range []string{"default", "comfortable", "compact"} {
			r.options[i].label, r.options[i].description = words[value], words[value+"Description"]
		}
		r.medium = true
	case "choice-card", "create-descriptions":
		r.initial, r.card, r.medium = "plus", true, true
		r.options = []radioSourceOption{
			{value: "plus", label: "Plus", description: "For individuals and small teams"},
			{value: "pro", label: "Pro", description: "For growing businesses"},
			{value: "enterprise", label: "Enterprise", description: "For large teams and enterprises"},
		}
		if key == "choice-card" {
			for i := range r.options {
				r.options[i].description += "."
			}
		}
	case "fieldset":
		r.initial, r.legend, r.description, r.legendLabel, r.width = "monthly", "Subscription Plan", "Yearly and lifetime plans offer significant savings.", true, 320
		r.options = []radioSourceOption{{value: "monthly", label: "Monthly ($9.99/month)"}, {value: "yearly", label: "Yearly ($99.99/year)"}, {value: "lifetime", label: "Lifetime ($299.99)"}}
	case "disabled":
		r.initial = "option2"
		r.options = []radioSourceOption{{value: "option1", label: "Disabled", disabled: true}, {value: "option2", label: "Option 2"}, {value: "option3", label: "Option 3"}}
	case "invalid", "create-invalid":
		r.initial, r.legend, r.description, r.invalid = "email", "Notification Preferences", "Choose how you want to receive notifications.", true
		r.legendLabel = key == "invalid"
		if key == "invalid" {
			r.width = 320
		}
		r.options = []radioSourceOption{{value: "email", label: "Email only"}, {value: "sms", label: "SMS only"}, {value: "both", label: "Both Email & SMS"}}
	case "create-fieldset":
		r.initial, r.legend, r.description = "medium", "Battery Level", "Choose your preferred battery level."
		r.options = []radioSourceOption{{value: "high", label: "High"}, {value: "medium", label: "Medium"}, {value: "low", label: "Low"}}
	case "create-grid":
		r.initial, r.card, r.grid, r.medium = "medium", true, true, true
		r.options = []radioSourceOption{{value: "small", label: "Small"}, {value: "medium", label: "Medium"}, {value: "large", label: "Large"}, {value: "xlarge", label: "X-Large"}}
	case "create-disabled":
		r.initial, r.disabled = "option2", true
		r.options = []radioSourceOption{{value: "option1", label: "Option 1"}, {value: "option2", label: "Option 2"}, {value: "option3", label: "Option 3"}}
	}
	return r
}

func (p *radioCompositionPreviewState) selected(key string) *ui.Signal[string] {
	if value := p.values[key]; value != nil {
		return value
	}
	value := radioSourceRecipeFor(key, signalField(&p.language).Get()).initial
	signal := ui.NewSignal(value)
	p.values[key] = signal
	return signal
}

func (p *radioCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.values == nil {
		p.values = make(map[string]*ui.Signal[string])
		p.changes = make(map[string]int)
	}
	p.sourceRecipePicker.view(h, native, "source-radio", "Radio Group compositions", "Radio Group configuration",
		"Radio Group language", radioCompositionRecipes, p.draw)
}

func (p *radioCompositionPreviewState) draw() {
	key := p.recipe.Peek()
	r := radioSourceRecipeFor(key, p.language.Peek())
	value := p.selected(key)
	prefix := tr("Selected value: ")
	tokens := theme.TokensReader()
	group := func() {
		g := ui.RadioGroup(func() {
			for _, option := range r.options {
				p.option(value, option, r, func() {
					p.action = "Local radio choice: " + option.label
					p.changes[key]++
				})
			}
		}).Style(s.Gap(12), s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleRadioGroup).Label(tr("Source radio group")).FocusGroup(ui.Horizontal | ui.Vertical).Disabled(r.disabled).DimDisabled(false).Invalid(r.invalid)
		if r.grid {
			g.Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8))
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(r.width), s.Gap(12)).Children(func() {
		if r.legend != "" {
			control.FieldSetWith(control.FieldSetProps{Legend: r.legend, Description: tr(r.description)}, control.FieldSetSlots{
				Legend: func() ui.Element {
					variant := control.FieldLegendDefault
					if r.legendLabel {
						variant = control.FieldLegendLabel
					}
					return control.FieldLegend(tr(r.legend), variant)
				},
				Content: group,
			})
		} else {
			group()
		}
		status := func() string {
			for _, option := range r.options {
				if option.value == value.Get() {
					return prefix + option.label
				}
			}
			return prefix
		}
		ui.Text(status).Style(s.FontSize(12), s.TextColor(func() s.Color { return tokens().MutedForeground })).Role(ui.RoleStatus).Label(status)
	})
}

func (p *radioCompositionPreviewState) option(selected *ui.Signal[string], option radioSourceOption, r radioSourceRecipe, changed func()) {
	disabled := r.disabled || option.disabled
	control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal, Disabled: disabled, Invalid: r.invalid}, func(f *control.FieldScope) {
		buildControl := func() {
			f.Control(func() ui.Element {
				return control.RadioWith(selected, option.value, "", control.RadioProps{Disabled: disabled, Invalid: r.invalid}).OnChange(changed)
			})
		}
		if r.card {
			f.Label(control.FieldLabelProps{Label: tr(option.label), Choice: true, SelectedSource: func() bool { return selected.Get() == option.value }}, func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
					caption := func() {
						f.Content(func() { control.FieldTitle(tr(option.label)); f.Description(tr(option.description)) })
					}
					if r.grid {
						buildControl()
						caption()
					} else {
						caption()
						buildControl()
					}
				})
			})
			return
		}
		buildControl()
		caption := func() {
			label := f.Label(control.FieldLabelProps{Text: tr(option.label), Disabled: disabled}, nil)
			if !r.medium {
				label.Style(s.FontWeight(400))
			}
			f.Description(tr(option.description))
		}
		if option.description != "" {
			f.Content(caption)
		} else {
			caption()
		}
	})
}

func radioSourceWords(language string) map[string]string {
	switch language {
	case "ar":
		return map[string]string{"default": "افتراضي", "defaultDescription": "تباعد قياسي لمعظم حالات الاستخدام.", "comfortable": "مريح", "comfortableDescription": "مساحة أكبر بين العناصر.", "compact": "مضغوط", "compactDescription": "تباعد أدنى للتخطيطات الكثيفة."}
	case "he":
		return map[string]string{"default": "ברירת מחדל", "defaultDescription": "ריווח סטנדרטי לרוב מקרי השימוש.", "comfortable": "נוח", "comfortableDescription": "יותר מקום בין האלמנטים.", "compact": "קומפקטי", "compactDescription": "ריווח מינימלי לפריסות צפופות."}
	default:
		return map[string]string{"default": "Default", "defaultDescription": "Standard spacing for most use cases.", "comfortable": "Comfortable", "comfortableDescription": "More space between elements.", "compact": "Compact", "compactDescription": "Minimal spacing for dense layouts."}
	}
}
