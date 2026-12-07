package gallery

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func togglePreviewAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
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
	r.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	r.Frame()
}

func TestCreatorToggleSourceConfigurations(t *testing.T) {
	var single toggleCompositionPreviewState
	var group toggleGroupCompositionPreviewState
	grouped := ui.NewSignal(false)
	r := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(grouped.Get, func(isGrouped bool) {
				if isGrouped {
					group.view(nil, true)
				} else {
					single.view(nil, true)
				}
			})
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
	{
		next0, next1 := "ar", "ar"
		signalField(&single.language).Set(next0)
		signalField(&group.language).Set(next1)
	}
	for _, u := range cases {
		grouped.Set(u.grouped)
		if grouped.Get() {
			signalField(&group.recipe).Set(u.recipe)
		} else {
			signalField(&single.recipe).Set(u.recipe)
		}
		r.Frame()
		if got := toggleNames(); !slices.Equal(got, u.names) {
			t.Errorf("group=%t %s native toggles %v, want %v", u.grouped, u.recipe, got, u.names)
		}
	}

	{
		next1 := "demo"
		signalField(&single.recipe).Set(next1)
		grouped.Set(false)
	}
	r.Frame()
	clickTogglePreview(t, r, "Toggle bookmark")
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("bookmark click did not press the native toggle")
	}
	signalField(&single.recipe).Set("disabled")
	r.Frame()
	clickTogglePreview(t, r, "Toggle disabled outline")
	if a := togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle disabled outline"); !a.Disabled || a.Checked {
		t.Fatal("disabled toggle accepted input")
	}
	signalField(&single.recipe).Set("rtl")
	r.Frame()
	if !r.HasText("إشارة مرجعية") || togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("RTL bookmark lost its translation or inherited another recipe's value")
	}
	signalField(&single.recipe).Set("demo")
	r.Frame()
	if !togglePreviewAccess(t, r, ui.RoleToggleButton, "Toggle bookmark").Checked {
		t.Fatal("bookmark state did not survive recipe changes")
	}

	{
		next1 := "vertical"
		signalField(&group.recipe).Set(next1)
		grouped.Set(true)
	}
	r.Frame()
	clickTogglePreview(t, r, "Toggle bold")
	r.Key(0, ui.KeyDown)
	if !r.Focused("Toggle italic") {
		t.Fatal("Down did not move native focus in the vertical group")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeySpace)
	if got := group.values["vertical:main"].Peek(); !slices.Equal(got, []string{"italic", "underline"}) {
		t.Fatalf("vertical multi-select = %v", got)
	}

	{
		next0, next1 := "rtl", "he"
		signalField(&group.recipe).Set(next0)
		signalField(&group.language).Set(next1)
	}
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
	if got := group.values["rtl:main"].Peek(); !slices.Equal(got, []string{"grid"}) {
		t.Fatalf("RTL single selection = %v", got)
	}

	signalField(&group.recipe).Set("weight")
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
	if len(group.values["weight:main"].Peek()) != 0 || !r.HasText("font-") {
		t.Fatal("single weight could not be deselected")
	}

	choose := func(label, item string) {
		t.Helper()
		button := togglePreviewAccess(t, r, ui.RoleMenuButton, label).Bounds
		r.ClickAt(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
		if err := r.ChooseMenuItem(item); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	choose("Toggle Group configuration", "Create: With Input and Select")
	editor := togglePreviewAccess(t, r, ui.RoleTextField, "Search toggle options")
	r.ClickAt(ui.Point{X: editor.Bounds.X + editor.Bounds.W/2, Y: editor.Bounds.Y + editor.Bounds.H/2})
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
	if signalField(&group.query).Peek() != "Draft query" || signalField(&group.filter).Peek() != "archived" || !slices.Equal(group.values["create-input-select:main"].Peek(), []string{"list"}) {
		t.Fatalf("paired controls did not retain independent values: query=%q filter=%q view=%v", group.query, group.filter, group.values["create-input-select:main"].Peek())
	}
}

func TestCreatorToggleGroupNarrowKeyboardReveal(t *testing.T) {
	group := toggleGroupCompositionPreviewState{sourceRecipePicker: sourceRecipePicker{recipe: ui.NewSignal[string]("create-date")}}
	tokens := theme.Light()
	styleTokens := ui.NewSignal(tokens)
	r := ui.NewTester(func() {
		theme.ScopeFrom(styleTokens.Get).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { group.view(nil, true) })
	}, 240, 300)
	clickTogglePreview(t, r, "Today")
	r.Key(0, ui.KeyEnd)
	r.Frame()
	last := togglePreviewAccess(t, r, ui.RoleToggleButton, "This Year")
	if !r.Focused("This Year") || last.Bounds.X < 0 || last.Bounds.X+last.Bounds.W > 240 {
		t.Fatalf("End did not bring the last toggle into the narrow viewport: %v", last.Bounds)
	}
	r.Key(0, ui.KeySpace)
	if !slices.Equal(group.values["create-date:main"].Peek(), []string{"year"}) {
		t.Fatal("the revealed toggle could not be activated")
	}
	sera := *tokens
	sera.Style = theme.StyleSera
	styleTokens.Set(&sera)
	r.Frame()
	restyled := togglePreviewAccess(t, r, ui.RoleToggleButton, "This Year")
	if restyled.Bounds.H != 36 || !restyled.Focused || !restyled.Checked || restyled.Bounds.X < 0 || restyled.Bounds.X+restyled.Bounds.W > 240 {
		t.Fatalf("Sera lost the existing focus or pressed state in the Gallery: %+v", restyled)
	}
	if !r.HasText("THIS YEAR") {
		t.Fatal("Sera styles did not apply to the text in the Gallery toggle group")
	}
	clickTogglePreview(t, r, "This Year")
	if len(group.values["create-date:main"].Peek()) != 0 {
		t.Fatal("the revealed toggle could not be reached with the pointer")
	}
}

func TestCreatorToggleGroupStyledConfiguration(t *testing.T) {
	var group toggleGroupCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	r := ui.NewTesterWith(func() {

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { group.view(host, false) })
	}, 500, 500, ui.TesterOptions{ReduceMotion: true})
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
	if !menu.didClose || signalField(&group.recipe).Peek() != "usage" || group.popupError != "" {
		t.Fatalf("configuration did not commit and close: recipe=%q closed=%v error=%q", group.recipe, menu.didClose, group.popupError)
	}
	clickTogglePreview(t, r, "B")
	if !slices.Equal(group.values["usage:main"].Peek(), []string{"b"}) {
		t.Fatal("native toggle group did not activate after styled configuration change")
	}
}
