package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorNativeSelectSourceConfigurations(t *testing.T) {
	var p nativeSelectCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native := ui.NewSignal(true)
	p.nativeSource = native.Get
	r := ui.NewTesterWith(func() {
		theme.Apply()

		p.view(host, native.Peek())
	}, 380, 270, ui.TesterOptions{ReduceMotion: true})
	choose := func(configuration string) {
		t.Helper()
		chooseRouteComposition(t, r, "Native Select configuration", configuration)
	}
	const fruit = "Fruit"
	for _, tc := range []struct {
		configuration, label, value string
		disabled, invalid           bool
	}{
		{"Status (docs)", "Select status", "Select status", false, false},
		{"Native Select usage (docs)", fruit, "Select a fruit", false, false},
		{"Department Groups (docs)", "Department", "Select department", false, false},
		{"Disabled Native Select (docs)", fruit, "Disabled", true, false},
		{"Invalid Native Select (docs)", fruit, "Error state", false, true},
		{"Translated Native Select", "اختر الحالة", "اختر الحالة", false, false},
		{"Create: Basic Native Select", fruit, "Select a fruit", false, false},
		{"Create: Native Select with Groups", "Food", "Select a food", false, false},
		{"Create: Native Select Sizes", "Fruit (small)", "Select a fruit", false, false},
		{"Create: Native Select with Field", "Country", "Select a country", false, false},
		{"Create: Disabled Native Select", fruit, "Disabled", true, false},
		{"Create: Invalid Native Select", fruit, "Error state", false, true},
	} {
		choose(tc.configuration)
		got := routeCompositionAccess(t, r, ui.RoleMenuButton, tc.label)
		if got.Value != tc.value || got.Disabled != tc.disabled || got.Invalid != tc.invalid {
			t.Fatalf("%q: source trigger semantics changed: %+v", tc.configuration, got)
		}
	}

	choose("Department Groups (docs)")
	clickRouteComposition(t, r, ui.RoleMenuButton, "Department")
	expectedDepartments := []string{"Select department", "Engineering", "Frontend", "Backend", "DevOps", "-", "Sales",
		"Sales Rep", "Account Manager", "Sales Director", "-", "Operations", "Customer Support", "Product Manager", "Operations Manager"}
	if !slices.Equal(r.Menu(), expectedDepartments) {
		t.Fatalf("source department choices or groups changed: %v", r.Menu())
	}
	if err := r.ChooseMenuItem("Operations Manager"); err != nil {
		t.Fatal(err)
	}
	if p.values["groups"].Peek() != "ops-manager" || !r.Focused("Department") {
		t.Fatal("native choice failed to update the department and return focus")
	}
	choose("Create: Native Select with Groups")
	clickRouteComposition(t, r, ui.RoleMenuButton, "Food")
	if !slices.Equal(r.Menu(), []string{"Select a food", "Fruits", "Apple", "Banana", "Blueberry", "-", "Vegetables", "Carrot", "Broccoli", "Spinach"}) {
		t.Fatalf("source food groups changed: %v", r.Menu())
	}
	if err := r.ChooseMenuItem("Spinach"); err != nil {
		t.Fatal(err)
	}
	choose("Create: Basic Native Select")
	clickRouteComposition(t, r, ui.RoleMenuButton, fruit)
	if !slices.Equal(r.Menu(), []string{"Select a fruit", "Apple", "Banana", "Blueberry", "Grapes", "Pineapple"}) {
		t.Fatalf("source Create fruits changed: %v", r.Menu())
	}
	if err := r.ChooseMenuItem("Grapes"); err == nil || p.values["create-basic"].Peek() != "" {
		t.Fatal("the source disabled Grapes option was selectable")
	}
	if err := r.ChooseMenuItem("Pineapple"); err != nil {
		t.Fatal(err)
	}
	choose("Disabled Native Select (docs)")
	clickRouteComposition(t, r, ui.RoleMenuButton, fruit)
	if len(r.Menu()) != 0 || p.values["disabled"].Peek() != "" {
		t.Fatal("the disabled example opened a system menu")
	}

	choose("Create: Native Select Sizes")
	small := routeCompositionAccess(t, r, ui.RoleMenuButton, "Fruit (small)").Bounds
	normal := routeCompositionAccess(t, r, ui.RoleMenuButton, "Fruit (default)").Bounds
	if small.H != 32 || normal.H != 36 || normal.Y-small.Y-small.H != 16 {
		t.Fatalf("Vega native select size and separation changed: small=%v default=%v", small, normal)
	}
	chooseRouteComposition(t, r, "Fruit (small)", "Banana")
	if p.values["create-sizes-small"].Peek() != "banana" || p.values["create-sizes"].Peek() != "" {
		t.Fatal("the two size examples share their selection")
	}
	choose("Create: Native Select with Field")
	country := routeCompositionAccess(t, r, ui.RoleMenuButton, "Country")
	if !slices.Equal(country.DescribedBy, []string{"Select your country of residence."}) {
		t.Fatalf("the source Field description was not associated: %+v", country)
	}
	chooseRouteComposition(t, r, "Country", "United Kingdom")

	choose("Translated Native Select")
	r.Resize(224, 270)
	ar := routeCompositionAccess(t, r, ui.RoleMenuButton, "اختر الحالة")
	chooseRouteComposition(t, r, "اختر الحالة", "قيد التنفيذ")
	chooseRouteComposition(t, r, "Native Select language", "עברית")
	if got := routeCompositionAccess(t, r, ui.RoleMenuButton, "בחר סטטוס").Value; got != "בתהליך" {
		t.Fatalf("Hebrew did not translate the retained value: %q", got)
	}
	chooseRouteComposition(t, r, "Native Select language", "English")
	en := routeCompositionAccess(t, r, ui.RoleMenuButton, "Select status")
	if en.Value != "In Progress" || ar.Bounds.X <= en.Bounds.X || ar.Bounds.X+ar.Bounds.W > 224 {
		t.Fatalf("the RTL example did not mirror or restore inside the narrow window: ar=%+v en=%+v", ar, en)
	}
	chooseRouteComposition(t, r, "Select status", "Select status")
	if p.values["rtl"].Peek() != "" {
		t.Fatal("the source empty option could not be reselected")
	}

	native.Set(false)
	r.Resize(380, 270)
	clickRouteComposition(t, r, ui.RoleComboBox, "Native Select configuration")
	if len(backend.surfaces) != 1 {
		t.Fatal("the Gallery configuration did not use its Flyout")
	}
	config := backend.surfaces[0]
	clickRouteComposition(t, config.tester, ui.RoleListItem, "Create: Basic Native Select")
	r.Frame()
	if got := routeCompositionAccess(t, r, ui.RoleMenuButton, fruit).Value; got != "Pineapple" {
		t.Fatalf("returning to the Create recipe lost its draft: %q", got)
	}
	clickRouteComposition(t, r, ui.RoleMenuButton, fruit)
	if len(backend.surfaces) != 1 || !slices.Contains(r.Menu(), "Pineapple") {
		t.Fatal("the source Native Select did not always use the system route")
	}
}
