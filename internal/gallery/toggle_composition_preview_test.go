package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func togglePreviewAccess(t *testing.T, r *ui.Tester, role ui.Role, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func clickTogglePreview(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	b := togglePreviewAccess(t, r, ui.RoleToggleButton, name).Bounds
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("unusable bounds for %q: %v", name, b)
	}
	r.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	r.Frame()
}

func TestCreatorToggleSourceConfigurations(t *testing.T) {
	var single toggleCompositionPreviewState
	var group toggleGroupCompositionPreviewState
	var grouped bool
	r := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().MinWidth(0).Children(func() {
			if grouped {
				group.view(c, nil, true)
			} else {
				single.view(c, nil, true)
			}
		})
	}, 500, 480)
	toggleNames := func() []string {
		var names []string
		for _, a := range r.AccessAll() {
			if a.Role == ui.RoleToggleButton {
				names = append(names, a.Name)
			}
		}
		return names
	}
	cases := []struct {
		grouped bool
		recipe  string
		names   []string
	}{
		{false, "demo", []string{"Toggle bookmark"}},
		{false, "usage", []string{"Toggle"}},
		{false, "outline", []string{"Toggle italic", "Toggle bold"}},
		{false, "text", []string{"Toggle italic"}},
		{false, "sizes", []string{"Toggle small", "Toggle default", "Toggle large"}},
		{false, "disabled", []string{"Toggle disabled", "Toggle disabled outline"}},
		{false, "rtl", []string{"Toggle bookmark"}},
		{false, "create-basic", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{false, "create-outline", []string{"Toggle italic", "Toggle bold"}},
		{false, "create-sizes", []string{"Toggle small", "Toggle default", "Toggle large"}},
		{false, "create-button-text", []string{"Toggle sm", "Toggle default", "Toggle lg"}},
		{false, "create-button-icon", []string{"Toggle sm icon", "Toggle default icon", "Toggle lg icon"}},
		{false, "create-button-icon-text", []string{"Toggle sm icon text", "Toggle default icon text", "Toggle lg icon text"}},
		{false, "create-disabled", []string{"Toggle disabled", "Toggle disabled outline"}},
		{false, "create-icon", []string{"Toggle bookmark", "Toggle bookmark outline"}},
		{true, "demo", []string{"Toggle bold", "Toggle italic", "Toggle strikethrough"}},
		{true, "usage", []string{"A", "B", "C"}},
		{true, "outline", []string{"Toggle all", "Toggle missed"}},
		{true, "sizes", []string{"Toggle top", "Toggle bottom", "Toggle left", "Toggle right", "Toggle top", "Toggle bottom", "Toggle left", "Toggle right"}},
		{true, "spacing", []string{"Toggle top", "Toggle bottom", "Toggle left", "Toggle right"}},
		{true, "vertical", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{true, "disabled", []string{"Toggle bold", "Toggle italic", "Toggle strikethrough"}},
		{true, "weight", []string{"Light", "Normal", "Medium", "Bold"}},
		{true, "rtl", []string{"قائمة", "شبكة", "بطاقات"}},
		{true, "create-basic", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{true, "create-outline", []string{"Toggle all", "Toggle missed"}},
		{true, "create-outline-icons", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{true, "create-sizes", []string{"Toggle top", "Toggle bottom", "Toggle left", "Toggle right", "Toggle top", "Toggle bottom", "Toggle left", "Toggle right"}},
		{true, "create-spacing", []string{"Toggle top", "Toggle bottom", "Toggle left", "Toggle right"}},
		{true, "create-icons", []string{"Toggle star", "Toggle heart", "Toggle bookmark"}},
		{true, "create-filter", []string{"All", "Active", "Completed", "Archived"}},
		{true, "create-date", []string{"Today", "This Week", "This Month", "This Year"}},
		{true, "create-sort", []string{"Newest", "Oldest", "Popular"}},
		{true, "create-input-select", []string{"Grid view", "List view"}},
		{true, "create-vertical", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{true, "create-vertical-outline", []string{"Toggle all", "Toggle active", "Toggle completed", "Toggle archived"}},
		{true, "create-vertical-icons", []string{"Toggle bold", "Toggle italic", "Toggle underline"}},
		{true, "create-vertical-spacing", []string{"Toggle top", "Toggle bottom", "Toggle left", "Toggle right"}},
		{true, "create-weight", []string{"Light", "Normal", "Medium", "Bold"}},
	}
	single.language, group.language = "ar", "ar"
	for _, u := range cases {
		grouped = u.grouped
		if grouped {
			group.recipe = u.recipe
		} else {
			single.recipe = u.recipe
		}
		r.Frame()
		if got := toggleNames(); !slices.Equal(got, u.names) {
			t.Errorf("group=%t %s native toggles %v, want %v", grouped, u.recipe, got, u.names)
		}
	}

	grouped, single.recipe = false, "demo"
	r.Frame()
	clickTogglePreview(t, r, "Toggle bookmark")
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("bookmark click did not press the native toggle")
	}
	single.recipe = "disabled"
	r.Frame()
	clickTogglePreview(t, r, "Toggle disabled outline")
	if a := togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle disabled outline"); !a.Disabled || a.Checked {
		t.Fatal("disabled toggle accepted input")
	}
	single.recipe = "rtl"
	r.Frame()
	if !r.HasText("إشارة مرجعية") || togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("RTL bookmark lost its translation or inherited another recipe's value")
	}
	single.recipe = "demo"
	r.Frame()
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("bookmark state did not survive recipe changes")
	}

	grouped, group.recipe = true, "vertical"
	r.Frame()
	clickTogglePreview(t, r, "Toggle bold")
	r.Key(0, ui.KeyDown)
	if !r.Focused("Toggle italic") {
		t.Fatal("Down did not move native focus in the vertical group")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeySpace)
	if got := *group.values["vertical:main"]; !slices.Equal(got, []string{"italic", "underline"}) {
		t.Fatalf("vertical multi-select = %v", got)
	}

	group.recipe, group.language = "rtl", "he"
	r.Frame()
	list := togglePreviewAccess(t, r, ui.RoleToggleButton, "רשימה")
	grid := togglePreviewAccess(t, r, ui.RoleToggleButton, "רשת")
	if !list.Checked || list.Bounds.X <= grid.Bounds.X {
		t.Fatalf("native RTL group geometry: list=%+v grid=%+v", list, grid)
	}
	clickTogglePreview(t, r, "רשימה")
	r.Key(0, ui.KeyLeft)
	if !r.Focused("רשת") {
		t.Fatal("Left did not move to the next logical RTL option")
	}
	r.Key(0, ui.KeySpace)
	if got := *group.values["rtl:main"]; !slices.Equal(got, []string{"grid"}) {
		t.Fatalf("RTL single selection = %v", got)
	}

	group.recipe = "weight"
	r.Frame()
	normal := togglePreviewAccess(t, r, ui.RoleToggleButton, "Normal")
	if !normal.Checked || normal.Bounds.W != 64 || normal.Bounds.H != 64 || !r.HasText("font-normal") {
		t.Fatalf("initial font weight geometry or label: %+v", normal)
	}
	clickTogglePreview(t, r, "Bold")
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Bold").Checked || togglePreviewAccess(t, r, ui.RoleToggleButton, "Normal").Checked || !r.HasText("font-bold") {
		t.Fatal("weight selection did not update both native buttons and preview description")
	}
	clickTogglePreview(t, r, "Bold")
	if len(*group.values["weight:main"]) != 0 || !r.HasText("font-") {
		t.Fatal("single weight could not be deselected")
	}

	choose := func(label, item string) {
		t.Helper()
		button := togglePreviewAccess(t, r, ui.RoleMenuButton, label).Bounds
		r.ClickAt(button.X+button.W/2, button.Y+button.H/2)
		if err := r.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	choose("Toggle Group configuration", "Create: With Input and Select")
	editor := togglePreviewAccess(t, r, ui.RoleTextField, "Search toggle options")
	r.ClickAt(editor.Bounds.X+editor.Bounds.W/2, editor.Bounds.Y+editor.Bounds.H/2)
	r.Type("Draft query")
	r.Frame()
	clickTogglePreview(t, r, "List view")
	choose("Toggle Group filter", "Archived")
	choose("Toggle Group configuration", "Translated View Options")
	choose("Toggle Group language", "English")
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Grid").Checked {
		t.Fatal("changing language reset the RTL recipe selection")
	}
	choose("Toggle Group configuration", "Create: With Input and Select")
	if group.query != "Draft query" || group.filter != "archived" || !slices.Equal(*group.values["create-input-select:main"], []string{"list"}) {
		t.Fatalf("paired controls did not retain independent values: query=%q filter=%q view=%v", group.query, group.filter, *group.values["create-input-select:main"])
	}
}

func TestCreatorToggleGroupNarrowKeyboardReveal(t *testing.T) {
	group := toggleGroupCompositionPreviewState{sourceRecipePicker: sourceRecipePicker{recipe: "create-date"}}
	tokens := theme.Light()
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).FillWidth().MinWidth(0).Children(func() { group.view(c, nil, true) })
	}, 240, 300)
	clickTogglePreview(t, r, "Today")
	r.Key(0, ui.KeyEnd)
	r.Frame()
	last := togglePreviewAccess(t, r, ui.RoleToggleButton, "This Year")
	if !r.Focused("This Year") || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 240 {
		t.Fatalf("End did not bring the last toggle into the narrow viewport: %v", last.Bounds)
	}
	r.Key(0, ui.KeySpace)
	if !slices.Equal(*group.values["create-date:main"], []string{"year"}) {
		t.Fatal("the revealed toggle could not be activated")
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	restyled := togglePreviewAccess(t, r, ui.RoleToggleButton, "This Year")
	if restyled.Bounds.H != 36 || !restyled.Focused || !restyled.Checked || restyled.Bounds.X < 0 || restyled.Bounds.X+restyled.Bounds.W > 240 {
		t.Fatalf("Sera lost the existing focus or pressed state in the Gallery: %+v", restyled)
	}
	if !r.HasText("THIS YEAR") {
		t.Fatal("Sera styles did not apply to the text in the Gallery toggle group")
	}
	clickTogglePreview(t, r, "This Year")
	if len(*group.values["create-date:main"]) != 0 {
		t.Fatal("the revealed toggle could not be reached with the pointer")
	}
}

func TestCreatorToggleGroupStyledConfiguration(t *testing.T) {
	var group toggleGroupCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	r := ui.NewTesterWith(func(c *ui.Context) {
		host.BeginFrame()
		defer host.EndFrame()
		ui.Column(c).FillWidth().MinWidth(0).Children(func() { group.view(c, host, false) })
	}, 500, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Toggle Group configuration"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("configuration opened %d styled windows", len(backend.surfaces))
	}
	menu := backend.surfaces[0]
	menu.tester.Key(0, ui.KeyHome)
	menu.tester.Key(0, ui.KeyDown)
	menu.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if !menu.didClose || group.recipe != "usage" || group.popupError != "" {
		t.Fatalf("configuration did not commit and close: recipe=%q closed=%v error=%q", group.recipe, menu.didClose, group.popupError)
	}
	clickTogglePreview(t, r, "B")
	if !slices.Equal(*group.values["usage:main"], []string{"b"}) {
		t.Fatal("native toggle group did not activate after styled configuration change")
	}
}
