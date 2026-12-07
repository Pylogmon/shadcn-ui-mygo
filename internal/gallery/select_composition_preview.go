package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Only values and public SelectState survive a build. Scopes, native Elements
// and view callbacks belong to the current parent or selector child context.
type selectCompositionPreviewState struct {
	sourceRecipePicker
	action *ui.Signal[string]
	drafts map[string]*selectCompositionDraft
}
type selectCompositionDraft struct {
	choices          map[string]*ui.Signal[control.SelectState]
	align, dialog    *ui.Signal[bool]
	query, sort      *ui.Signal[string]
	changes, submits int
	submitted        []string
}

var selectCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Fruit group (docs)"}, {Value: "align", Label: "Align Item switch"},
	{Value: "groups", Label: "Fruit and vegetable groups"}, {Value: "scrollable", Label: "Timezone groups"},
	{Value: "disabled", Label: "Disabled (docs)"}, {Value: "invalid", Label: "Invalid Field (docs)"},
	{Value: "rtl", Label: "Translated groups"},
	{Value: "create-basic", Label: "Create: Basic"}, {Value: "create-sides", Label: "Create: Six sides"},
	{Value: "create-icons", Label: "Create: Chart icons"}, {Value: "create-groups", Label: "Create: Groups and labels"},
	{Value: "create-large", Label: "Create: 100 items"}, {Value: "create-multiple", Label: "Create: Multiple selection"},
	{Value: "create-sizes", Label: "Create: Two sizes"}, {Value: "create-plan", Label: "Create: Subscription Plan"},
	{Value: "create-button", Label: "Create: With Button"}, {Value: "create-aligned", Label: "Create: Item Aligned"},
	{Value: "create-field", Label: "Create: With Field"}, {Value: "create-invalid", Label: "Create: Two invalid layouts"},
	{Value: "create-inline", Label: "Create: Input, filter and NativeSelect"}, {Value: "create-disabled", Label: "Create: Disabled"},
	{Value: "create-dialog", Label: "Create: In Dialog"},
}

const selectSourceNone = "source-null"

func (p *selectCompositionPreviewState) draft() *selectCompositionDraft {
	recipe := p.recipe.Peek()
	if d := p.drafts[recipe]; d != nil {
		return d
	}
	d := &selectCompositionDraft{choices: map[string]*ui.Signal[control.SelectState]{}, align: ui.NewSignal(true)}
	p.drafts[recipe] = d
	return d
}
func (d *selectCompositionDraft) choice(key string) *ui.Signal[control.SelectState] {
	if s := d.choices[key]; s != nil {
		return s
	}
	s := control.SelectState{}
	if key == "aligned-demo" {
		s.Value = control.SelectSelection{Value: "banana", Valid: true}
	}
	if key == "plan" {
		s.Value = control.SelectSelection{Value: "Starter", Valid: true}
	}
	model := control.NewSelectState(s)
	d.choices[key] = model
	return model
}
func (p *selectCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = map[string]*selectCompositionDraft{}
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Select compositions")}, display.CardSlots{
		Title: tr("Select compositions"), Description: tr("Source listboxes, grouped choices, rich plans and independent selections."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-select", "Select configuration", "Select language", selectCompositionRecipes, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() { p.draw(p.draft()) })
			})
			action := signalField(&p.action)
			message := func() string { return tr(action.Get()) }
			ui.Show(func() bool { return action.Get() != "" }, func() {
				ui.Text(message).Style(style.FontSize(13)).Role(ui.RoleStatus).Label(message)
			})
		},
	})
}

func selectSourceFruits(count int, includeEmpty, disabledGrapes bool) []control.Option {
	all := []control.Option{{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"}, {Value: "blueberry", Label: "Blueberry"}, {Value: "grapes", Label: "Grapes", Disabled: disabledGrapes}, {Value: "pineapple", Label: "Pineapple"}, {Value: "strawberry", Label: "Strawberry"}, {Value: "watermelon", Label: "Watermelon"}}
	items := slices.Clone(all[:count])
	if includeEmpty {
		items = append([]control.Option{{Value: selectSourceNone, Label: "Select a fruit"}}, items...)
	}
	return items
}
func selectSourceGroups(language string, full bool) (string, []control.Option) {
	words := []string{"Select a fruit", "Fruits", "Apple", "Banana", "Blueberry", "Grapes", "Pineapple", "Vegetables", "Carrot", "Broccoli", "Spinach"}
	if language == "ar" {
		words = []string{"اختر فاكهة", "الفواكه", "تفاح", "موز", "توت أزرق", "عنب", "أناناس", "الخضروات", "جزر", "بروكلي", "سبانخ"}
	} else if language == "he" {
		words = []string{"בחר פרי", "פירות", "תפוח", "בננה", "אוכמניה", "ענבים", "אננס", "ירקות", "גזר", "ברוקולי", "תרד"}
	}
	items := []control.Option{}
	keys := []string{"apple", "banana", "blueberry", "grapes", "pineapple"}
	count := 3
	if full {
		count = 5
	}
	for i := range count {
		items = append(items, control.Option{Value: keys[i], Label: words[i+2], Group: words[1]})
	}
	items = append(items, control.Option{Separator: true})
	for i, key := range []string{"carrot", "broccoli", "spinach"} {
		items = append(items, control.Option{Value: key, Label: words[i+8], Group: words[7]})
	}
	return words[0], items
}

var selectSourceTimezones = []control.Option{
	{Value: "est", Label: "Eastern Standard Time", Group: "North America"}, {Value: "cst", Label: "Central Standard Time", Group: "North America"}, {Value: "mst", Label: "Mountain Standard Time", Group: "North America"}, {Value: "pst", Label: "Pacific Standard Time", Group: "North America"}, {Value: "akst", Label: "Alaska Standard Time", Group: "North America"}, {Value: "hst", Label: "Hawaii Standard Time", Group: "North America"},
	{Value: "gmt", Label: "Greenwich Mean Time", Group: "Europe & Africa"}, {Value: "cet", Label: "Central European Time", Group: "Europe & Africa"}, {Value: "eet", Label: "Eastern European Time", Group: "Europe & Africa"}, {Value: "west", Label: "Western European Summer Time", Group: "Europe & Africa"}, {Value: "cat", Label: "Central Africa Time", Group: "Europe & Africa"}, {Value: "eat", Label: "East Africa Time", Group: "Europe & Africa"},
	{Value: "msk", Label: "Moscow Time", Group: "Asia"}, {Value: "ist", Label: "India Standard Time", Group: "Asia"}, {Value: "cst_china", Label: "China Standard Time", Group: "Asia"}, {Value: "jst", Label: "Japan Standard Time", Group: "Asia"}, {Value: "kst", Label: "Korea Standard Time", Group: "Asia"}, {Value: "ist_indonesia", Label: "Indonesia Central Standard Time", Group: "Asia"},
	{Value: "awst", Label: "Australian Western Standard Time", Group: "Australia & Pacific"}, {Value: "acst", Label: "Australian Central Standard Time", Group: "Australia & Pacific"}, {Value: "aest", Label: "Australian Eastern Standard Time", Group: "Australia & Pacific"}, {Value: "nzst", Label: "New Zealand Standard Time", Group: "Australia & Pacific"}, {Value: "fjt", Label: "Fiji Time", Group: "Australia & Pacific"},
	{Value: "art", Label: "Argentina Time", Group: "South America"}, {Value: "bot", Label: "Bolivia Time", Group: "South America"}, {Value: "brt", Label: "Brasilia Time", Group: "South America"}, {Value: "clt", Label: "Chile Standard Time", Group: "South America"},
}

type selectSourcePlan struct{ name, description string }

var selectSourcePlans = []selectSourcePlan{{"Starter", "Perfect for individuals getting started."}, {"Professional", "Ideal for growing teams and businesses."}, {"Enterprise", "Advanced features for large organizations."}}

type selectSourceProps struct {
	key, label, placeholder string
	options                 []control.Option
	width                   float32
	size                    control.Size
	disabled, invalid       bool
	icons, plan, multiple   bool
	align                   *bool
	alignSource             func() bool
	side                    control.SelectSide
}

func selectSourcePlanVisual(key string) {
	for _, plan := range selectSourcePlans {
		if plan.name == key {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(0)).Children(func() {
				ui.Text(plan.name).Style(style.FontSize(14), style.FontWeight(500), style.LineHeight(20.0/14))
				ui.Text(tr(plan.description)).Style(style.FontSize(12), style.FontWeight(400), style.LineHeight(4.0/3), style.TextColor(theme.TokensOf().MutedForeground))
			})
		}
	}
}
func selectSourceIcon(key string) {
	icon := outlined.ShowChart()
	switch key {
	case "bar":
		icon = outlined.BarChart()
	case "pie":
		icon = outlined.PieChart()
	}
	ui.Icon(icon).Style(style.Width(16), style.Height(16)).AccessHidden(true)
}
func (p *selectCompositionPreviewState) selectView(d *selectCompositionDraft, props selectSourceProps) ui.Element {

	state := d.choice(props.key)
	var trigger ui.Element
	control.SelectRoot(state, control.SelectRootProps{Options: localizedOptions(props.options), Disabled: props.disabled, Multiple: props.multiple, UnselectedValue: stringPointer(selectSourceNone),
		OnValueChange: func(next control.SelectSelection, _ *control.SelectChange) {
			if next != state.Get().Value {
				d.changes++
				p.action.Set("Local select choice: " + next.Value)
			}
		}, OnValuesChange: func(next []string, _ *control.SelectChange) {
			if !slices.Equal(next, state.Get().Values) {
				d.changes++
				p.action.Set("Local select choices: " + strings.Join(next, ", "))
			}
		}}, func(b *control.SelectScope) {
		trigger = b.Trigger(control.SelectTriggerProps{Label: tr(props.label), Size: props.size, Invalid: props.invalid}, func() {
			var content func(control.SelectValueView)
			if props.plan || props.icons || props.multiple {
				content = func(v control.SelectValueView) {
					if props.plan {
						selectSourcePlanVisual(v.Value.Value)
						return
					}
					text, key := props.placeholder, selectSourceNone
					if props.multiple {
						if len(v.Values) > 1 {
							text = fmt.Sprintf("%d fruits selected", len(v.Values))
						} else if len(v.Values) == 1 {
							key = v.Values[0]
						}
					} else if v.Value.Valid {
						key = v.Value.Value
					}
					for _, o := range props.options {
						if o.Value == key && !o.Separator && (key != selectSourceNone || !props.multiple) {
							text = o.Label
						}
					}
					if props.icons {
						selectSourceIcon(key)
					}
					ui.Text(tr(text)).Style(style.SingleLine(true))
				}
			}
			b.Value(control.SelectValueProps{Placeholder: tr(props.placeholder)}, content)
		}).Style(style.MinWidth(0))
		if props.width > 0 {
			trigger.Style(style.Width(props.width), style.MaxWidth(style.Percent(100)))
		} else {
			trigger.Style(style.Width(style.Fill))
		}
		if props.plan {
			trigger.Style(style.MinHeight(0), style.Padding(8, 0, 8, 0))
		}
		b.Content(control.SelectContentProps{Side: props.side, AlignItemWithTrigger: props.align, AlignItemWithTriggerSource: props.alignSource}, func() {
			b.List(control.SelectListProps{Label: props.label + " options"}, func() {
				for i := 0; i < len(props.options); {
					if props.options[i].Separator {
						b.Separator()
						i++
						continue
					}
					start, group := i, props.options[i].Group
					for i < len(props.options) && !props.options[i].Separator && props.options[i].Group == group {
						i++
					}
					b.Group(group, func() {
						for _, o := range props.options[start:i] {
							var content func()
							if props.plan {
								content = func() { selectSourcePlanVisual(o.Value) }
							} else if props.icons {
								content = func() { selectSourceIcon(o.Value); ui.Text(tr(o.Label)).Style(style.SingleLine(true)) }
							}
							b.Item(o.Value, control.SelectItemProps{}, content)
						}
					}).Key(start)
				}
			})
			b.ScrollUpButton()
			b.ScrollDownButton()
		})
	})
	return trigger.Key(props.key)
}
func stringPointer(v string) *string { return &v }

func (p *selectCompositionPreviewState) field(d *selectCompositionDraft, label, description, errorText string, props selectSourceProps) {

	control.FieldWith(control.FieldProps{Invalid: props.invalid, Error: tr(errorText)}, func(f *control.FieldScope) {
		f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
		f.Control(func() ui.Element { return p.selectView(d, props) })
		if description != "" {
			f.Description(tr(description))
		}
		if errorText != "" {
			f.Error()
		}
	}).Key(props.key + ":field")
}
func (p *selectCompositionPreviewState) draw(d *selectCompositionDraft) {
	width := float32(384)
	switch signalField(&p.recipe).Get() {
	case "demo", "groups", "disabled", "invalid":
		width = 192
	case "scrollable":
		width = 256
	case "align":
		width = 320
	case "rtl":
		width = 128
	case "create-plan", "create-multiple":
		width = 288
	case "create-sides", "create-inline":
		width = 560
	}
	gap := float32(16)
	if signalField(&p.recipe).Get() == "align" {
		gap = 28
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width), style.Gap(gap)).Children(func() {
		base := selectSourceProps{key: "main", label: "Source fruit", placeholder: "Select a fruit", options: selectSourceFruits(5, true, false)}
		switch signalField(&p.recipe).Get() {
		case "demo":
			for i := range base.options {
				base.options[i].Group = "Fruits"
			}
			p.selectView(d, base)
		case "align":
			control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
				f.Content(func() {
					f.Label(control.FieldLabelProps{Text: tr("Align Item")}, nil)
					f.Description(tr("Toggle to align the item with the trigger."))
				})
				f.Control(func() ui.Element {
					return control.Switch(signalField(&d.align), control.SwitchProps{Label: tr("Align Item")})
				})
			})
			base.key, base.alignSource = "aligned-demo", d.align.Get
			p.selectView(d, base)
		case "groups", "create-groups", "rtl":
			language := "en"
			if signalField(&p.recipe).Get() == "rtl" {
				language = signalField(&p.language).Get()
			}
			base.placeholder, base.options = selectSourceGroups(language, signalField(&p.recipe).Get() == "rtl")
			p.selectView(d, base)
		case "scrollable":
			base.label, base.placeholder, base.options = "Source timezone", "Select a timezone", selectSourceTimezones
			p.selectView(d, base)
		case "disabled", "create-disabled":
			base.disabled, base.options = true, selectSourceFruits(5, true, true)
			p.selectView(d, base)
		case "invalid":
			base.label, base.invalid, base.options = "Fruit", true, selectSourceFruits(3, true, false)
			p.field(d, "Fruit", "", "Please select a fruit.", base)
		case "create-basic":
			p.selectView(d, base)
		case "create-aligned":
			base.options, base.alignSource = selectSourceFruits(5, true, true), d.align.Get
			p.selectView(d, base)
		case "create-sizes", "create-icons", "create-button":
			for i, size := range []control.Size{control.Small, control.DefaultSize} {
				base.key, base.label, base.size = fmt.Sprint(i), []string{"Small fruit", "Default fruit"}[i], size
				base.options = selectSourceFruits(3, true, false)
				if signalField(&p.recipe).Get() == "create-icons" {
					base.label, base.placeholder, base.icons = []string{"Small chart type", "Default chart type"}[i], "Chart Type", true
					base.options = []control.Option{{Value: selectSourceNone, Label: tr("Chart Type")}, {Value: "line", Label: tr("Line")}, {Value: "bar", Label: tr("Bar")}, {Value: "pie", Label: tr("Pie")}}
				}
				if signalField(&p.recipe).Get() == "create-button" {
					props := base
					ui.Row().Key(i).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() {
						p.selectView(d, props).Style(style.Grow(1))
						control.Button(tr("Submit"), control.ButtonProps{Variant: control.Outline, Size: size, Label: tr([]string{"Submit small fruit", "Submit default fruit"}[i])}).OnClick(func() {
							d.submits++
							d.submitted = nil
							if v := d.choice(props.key).Get().Value; v.Valid {
								d.submitted = []string{v.Value}
							}
							p.action.Set("Local select action: Submit")
						})
					})
				} else {
					p.selectView(d, base)
				}
			}
		case "create-sides":
			ui.Row().Style(style.Wrap(true), style.Width(style.Fill), style.Gap(8), style.Justify(style.Center)).Children(func() {
				aligned := false
				for _, side := range []control.SelectSide{control.SelectSideInlineStart, control.SelectSideLeft, control.SelectSideTop, control.SelectSideBottom, control.SelectSideRight, control.SelectSideInlineEnd} {
					base.key, base.side, base.align, base.width = string(side), side, &aligned, 112
					base.label, base.placeholder, base.options = "Side "+string(side), strings.Title(strings.ReplaceAll(string(side), "-", " ")), selectSourceFruits(3, true, false)
					base.options[0].Label = "Select"
					p.selectView(d, base)
				}
			})
		case "create-large":
			base.placeholder, base.options = "Select an item", []control.Option{{Value: selectSourceNone, Label: tr("Select an item")}}
			for i := range 100 {
				base.options = append(base.options, control.Option{Value: fmt.Sprintf("item-%d", i), Label: fmt.Sprintf(tr("Item %d"), i)})
			}
			p.selectView(d, base)
		case "create-multiple":
			base.label, base.multiple, base.placeholder, base.options = "Source fruits", true, "Select fruits", selectSourceFruits(7, false, false)
			p.selectView(d, base)
		case "create-plan":
			base.key, base.label, base.plan, base.options = "plan", "Subscription Plan", true, nil
			for _, plan := range selectSourcePlans {
				base.options = append(base.options, control.Option{Value: plan.name, Label: tr(plan.name)})
			}
			p.selectView(d, base)
		case "create-field":
			base.label = "Favorite Fruit"
			p.field(d, "Favorite Fruit", "Choose your favorite fruit from the list.", "", base)
		case "create-invalid":
			base.invalid, base.label = true, "Invalid fruit"
			p.selectView(d, base)
			base.key, base.label = "field", "Favorite Fruit"
			p.field(d, "Favorite Fruit", "", "Please select a valid fruit.", base)
		case "create-inline":
			ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill), style.MinWidth(0)).Children(func() {
				ui.Row().Style(style.MinWidth(328), style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
					control.Input(signalField(&d.query), control.InputProps{Label: tr("Source inline search"), Placeholder: tr("Search...")}).Style(style.Grow(1), style.MinWidth(32))
					base.label, base.placeholder, base.width = "Source filter", "Filter", 140
					base.options = []control.Option{{Value: selectSourceNone, Label: tr("Filter")}, {Value: "all", Label: tr("All")}, {Value: "active", Label: tr("Active")}, {Value: "inactive", Label: tr("Inactive")}}
					p.selectView(d, base).Style(style.NoShrink(true))
					control.NativeSelect(signalField(&d.sort), control.SelectProps{Label: tr("Source sort order"), Options: localizedOptions([]control.Option{{Value: "", Label: "Sort by"}, {Value: "name", Label: "Name"}, {Value: "date", Label: "Date"}, {Value: "status", Label: "Status"}})}).Style(style.MinWidth(0), style.Width(140), style.NoShrink(true))
				})
			})
		case "create-dialog":
			control.Button(tr("Open Dialog"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				signalField(&d.dialog).Set(true)
			})
			overlay.Dialog(signalField(&d.dialog), overlay.DialogProps{Title: tr("Select Example"), Description: tr("Use the select below to choose a fruit.")}, func() {
				base.label = "Dialog fruit"
				p.selectView(d, base)
			})
		}
	})
}
