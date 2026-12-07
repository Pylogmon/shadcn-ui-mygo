package gallery

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
)

type nativeSelectCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*ui.Signal[string]
}

var nativeSelectCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Status (docs)"},
	{Value: "usage", Label: "Native Select usage (docs)"},
	{Value: "groups", Label: "Department Groups (docs)"},
	{Value: "disabled", Label: "Disabled Native Select (docs)"},
	{Value: "invalid", Label: "Invalid Native Select (docs)"},
	{Value: "rtl", Label: "Translated Native Select"},
	{Value: "create-basic", Label: "Create: Basic Native Select"},
	{Value: "create-groups", Label: "Create: Native Select with Groups"},
	{Value: "create-sizes", Label: "Create: Native Select Sizes"},
	{Value: "create-field", Label: "Create: Native Select with Field"},
	{Value: "create-disabled", Label: "Create: Disabled Native Select"},
	{Value: "create-invalid", Label: "Create: Invalid Native Select"},
}

var nativeSelectSourceStatus = []control.Option{
	{Label: "Select status"},
	{Value: "todo", Label: "Todo"},
	{Value: "in-progress", Label: "In Progress"},
	{Value: "done", Label: "Done"},
	{Value: "cancelled", Label: "Cancelled"},
}

var nativeSelectStatusTranslations = map[string][5]string{
	"ar": {"اختر الحالة", "مهام", "قيد التنفيذ", "منجز", "ملغي"},
	"he": {"בחר סטטוס", "לעשות", "בתהליך", "הושלם", "בוטל"},
}

var nativeSelectSourceFruits = []control.Option{
	{Value: "apple", Label: "Apple"},
	{Value: "banana", Label: "Banana"},
	{Value: "blueberry", Label: "Blueberry"},
}

var nativeSelectPineapple = control.Option{Value: "pineapple", Label: "Pineapple"}

var nativeSelectSourceDepartments = slices.Concat(
	[]control.Option{{Label: "Select department"}},
	control.NativeSelectOptGroup("Engineering", false,
		control.Option{Value: "frontend", Label: "Frontend"},
		control.Option{Value: "backend", Label: "Backend"},
		control.Option{Value: "devops", Label: "DevOps"}),
	control.NativeSelectOptGroup("Sales", false,
		control.Option{Value: "sales-rep", Label: "Sales Rep"},
		control.Option{Value: "account-manager", Label: "Account Manager"},
		control.Option{Value: "sales-director", Label: "Sales Director"}),
	control.NativeSelectOptGroup("Operations", false,
		control.Option{Value: "support", Label: "Customer Support"},
		control.Option{Value: "product-manager", Label: "Product Manager"},
		control.Option{Value: "ops-manager", Label: "Operations Manager"}),
)

var nativeSelectSourceFood = slices.Concat(
	[]control.Option{{Label: "Select a food"}},
	control.NativeSelectOptGroup("Fruits", false, nativeSelectSourceFruits...),
	control.NativeSelectOptGroup("Vegetables", false,
		control.Option{Value: "carrot", Label: "Carrot"},
		control.Option{Value: "broccoli", Label: "Broccoli"},
		control.Option{Value: "spinach", Label: "Spinach"}),
)

var nativeSelectSourceCountries = []control.Option{
	{Label: "Select a country"},
	{Value: "us", Label: "United States"},
	{Value: "uk", Label: "United Kingdom"},
	{Value: "ca", Label: "Canada"},
	{Value: "au", Label: "Australia"},
}

func (p *nativeSelectCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.values == nil {
		p.values = make(map[string]*ui.Signal[string])
	}
	p.sourceRecipePicker.view(host, native, "source-native-select", "Native Select compositions",
		"Native Select configuration", "Native Select language", nativeSelectCompositionRecipes, p.draw)
}

func (p *nativeSelectCompositionPreviewState) selectValue(key string, props control.SelectProps) ui.Element {

	if p.values[key] == nil {
		p.values[key] = ui.NewSignal("")
	}
	return control.NativeSelect(p.values[key], props).Key(key).Style(s.AlignSelf(s.Start), s.MaxWidth(s.Percent(100)))
}

func (p *nativeSelectCompositionPreviewState) draw() {
	fruits := slices.Concat([]control.Option{{Label: "Select a fruit"}}, nativeSelectSourceFruits)
	props := control.SelectProps{Label: "Fruit", Options: fruits}
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "demo", "rtl":
		props.Label, props.Options = "Select status", nativeSelectSourceStatus
		if signalField(&p.recipe).Get() == "rtl" {
			if labels, ok := nativeSelectStatusTranslations[signalField(&p.language).Get()]; ok {
				props.Options = slices.Clone(nativeSelectSourceStatus)
				for i, label := range labels {
					props.Options[i].Label = label
				}
				props.Label = labels[0]
			}
		}
	case "usage":
		props.Options = append(fruits, nativeSelectPineapple)
	case "groups":
		props.Label, props.Options = "Department", nativeSelectSourceDepartments
	case "disabled", "create-disabled":
		props.Disabled = true
		props.Options[0].Label = "Disabled"
	case "invalid", "create-invalid":
		props.Invalid = true
		props.Options[0].Label = "Error state"
	case "create-basic":
		props.Options = append(fruits, control.Option{Value: "grapes", Label: "Grapes", Disabled: true}, nativeSelectPineapple)
	case "create-groups":
		props.Label, props.Options = "Food", nativeSelectSourceFood
	case "create-sizes":
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(16)).Children(func() {
			small := props
			small.Size, small.Label = control.Small, "Fruit (small)"
			p.selectValue("create-sizes-small", small)
			props.Label = "Fruit (default)"
			p.selectValue(signalField(&p.recipe).Get(), props)
		})
		return
	case "create-field":
		control.FieldWith(control.FieldProps{}, func(scope *control.FieldScope) {
			scope.Label(control.FieldLabelProps{Text: "Country"}, nil)
			scope.Control(func() ui.Element {
				return p.selectValue(signalField(&p.recipe).Get(), control.SelectProps{Options: nativeSelectSourceCountries})
			})
			scope.Description("Select your country of residence.")
		})
		return
	}
	p.selectValue(signalField(&p.recipe).Get(), props)
}
