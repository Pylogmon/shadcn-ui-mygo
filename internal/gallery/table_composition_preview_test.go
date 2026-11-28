package gallery

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorTableSourceConfigurations(t *testing.T) {
	const caption = "A list of your recent invoices."
	var p tableCompositionPreviewState
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		p.view(c, nil, true)
	}, 540, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Table configuration", label)
	}
	for _, tc := range []struct {
		option, label, last string
		rows, columns       int
		footer              bool
	}{
		{"Invoice Table (docs)", caption, "INV007", 9, 4, true},
		{"Table usage (docs)", caption, "INV001", 2, 4, false},
		{"Table Footer (docs)", caption, "INV003", 5, 4, true},
		{"Table Actions (docs)", "Product actions", "USB-C Hub", 4, 3, false},
		{"Translated Table", "قائمة بفواتيرك الأخيرة.", "INV007", 9, 4, true},
		{"Table with Row Spans", "Weekly schedule", "Wednesday", 4, 3, false},
		{"Create: Basic Table", caption, "INV003", 4, 4, false},
		{"Create: Table with Footer", caption, "INV003", 5, 4, true},
		{"Create: Simple Table", "Team members", "emily.watson@acme.com", 4, 3, false},
		{"Create: Table with Badges", "Task priorities", "Write tests", 4, 3, false},
		{"Create: Table with Actions", "Product actions", "USB-C Hub", 4, 3, false},
		{"Create: Table with Select", "Task assignees", "Write tests", 4, 3, false},
		{"Create: Table with Input", "Product quantities", "USB-C Hub", 4, 3, false},
	} {
		choose(tc.option)
		table := routeCompositionAccess(t, r, ui.RoleTable, tc.label)
		last := routeCompositionAccess(t, r, ui.RoleCell, tc.last)
		lastBodyRow := tc.rows
		if tc.footer {
			lastBodyRow--
		}
		if table.RowCount != tc.rows || table.ColumnCount != tc.columns || last.RowIndex != lastBodyRow {
			t.Fatalf("%s: table=%+v last=%+v", tc.option, table, last)
		}
		total, ok := r.AccessByRole(ui.RoleCell, "$2,500.00")
		if ok != tc.footer {
			t.Fatalf("%s: original footer present=%t, want %t", tc.option, ok, tc.footer)
		}
		if tc.footer {
			totalLabel := "Total"
			if p.recipe == "rtl" {
				totalLabel = "المجموع"
			}
			span := routeCompositionAccess(t, r, ui.RoleCell, totalLabel)
			if span.ColumnIndex != 1 || span.ColumnSpan != 3 || total.ColumnIndex != 4 || span.RowIndex != tc.rows {
				t.Fatalf("%s: invalid footer span=%+v amount=%+v", tc.option, span, total)
			}
		}
	}
	choose("Table with Row Spans")
	team := routeCompositionAccess(t, r, ui.RoleRowHeader, "Design")
	tuesday := routeCompositionAccess(t, r, ui.RoleCell, "Tuesday")
	if team.RowSpan != 2 || team.ColumnIndex != 1 || tuesday.ColumnIndex != 2 || tuesday.RowIndex != 3 {
		t.Fatalf("schedule row span did not reserve its column: team=%+v Tuesday=%+v", team, tuesday)
	}
	choose("Create: Simple Table")
	routeCompositionAccess(t, r, ui.RoleCell, "marcus.rodriguez@acme.com")
	choose("Create: Table with Badges")
	for _, label := range []string{"Completed", "High", "In Progress", "Medium", "Pending", "Low"} {
		if !r.HasText(label) {
			t.Fatalf("source badge %q is missing", label)
		}
	}
	choose("Translated Table")
	checkRTL := func(first, amount string) {
		t.Helper()
		firstHead := routeCompositionAccess(t, r, ui.RoleColumnHeader, first)
		lastHead := routeCompositionAccess(t, r, ui.RoleColumnHeader, amount)
		money := routeCompositionAccess(t, r, ui.RoleCell, "$250.00").Bounds
		if firstHead.Bounds.X <= lastHead.Bounds.X || firstHead.ColumnIndex != 1 || lastHead.ColumnIndex != 4 {
			t.Fatalf("RTL columns or reading order are wrong: first=%+v last=%+v", firstHead, lastHead)
		}
		img := r.Image()
		right := int(money.X + money.W)
		lastInk := int(money.X)
		for x := lastInk; x < right; x++ {
			for y := int(money.Y + 8); y < int(money.Y+money.H-8); y++ {
				if px := img.RGBAAt(x, y); px.R < 160 && px.G < 160 && px.B < 160 && px.A == 255 {
					lastInk = x
				}
			}
		}
		if gap := right - lastInk; gap < 7 || gap > 13 {
			t.Fatalf("source amount lost its physical right alignment: cell=%v right glyph inset=%d", money, gap)
		}
	}
	checkRTL("الفاتورة", "المبلغ")
	routeCompositionAccess(t, r, ui.RoleCell, "باي بال")
	chooseRouteComposition(t, r, "Table language", "עברית")
	checkRTL("חשבונית", "סכום")
	routeCompositionAccess(t, r, ui.RoleCell, `סה"כ`)
	routeCompositionAccess(t, r, ui.RoleCell, "PayPal")
	chooseRouteComposition(t, r, "Table language", "English")
	first := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Invoice").Bounds
	last := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Amount").Bounds
	if first.X >= last.X {
		t.Fatal("English did not restore left-to-right invoice columns")
	}

	choose("Invoice Table (docs)")
	r.SetSize(248, 520)
	table := routeCompositionAccess(t, r, ui.RoleTable, caption).Bounds
	ltr := p.scrolls["demo"]
	r.Scroll(150, table.Y+26, 250, 0)
	if ltr.X <= 0 || ltr.X != ltr.MaxX || ltr.Y != 0 {
		t.Fatalf("the narrow invoice viewport did not scroll horizontally: %+v", *ltr)
	}
	choose("Translated Table")
	chooseRouteComposition(t, r, "Table language", "العربية")
	table = routeCompositionAccess(t, r, ui.RoleTable, "قائمة بفواتيرك الأخيرة.").Bounds
	rtl := p.scrolls["rtl"]
	r.Scroll(150, table.Y+26, -250, 0)
	if rtl.X <= 0 || rtl.X != rtl.MaxX {
		t.Fatalf("the narrow RTL table did not respond to physical left scroll: %+v", *rtl)
	}
	choose("Invoice Table (docs)")
	if ltr.X != ltr.MaxX || ltr.X == 0 {
		t.Fatal("reopening the LTR recipe lost its own scroll offset")
	}
}

func TestCreatorTableSourceCellControls(t *testing.T) {
	var p tableCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native := true
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		host.BeginFrame()
		defer host.EndFrame()
		p.view(c, host, native)
	}, 540, 520, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	chooseRouteComposition(t, r, "Table configuration", "Table Actions (docs)")
	clickAction := func(role ui.Role, product string) {
		t.Helper()
		for _, item := range r.AccessAll() {
			if item.Role == role && item.Name == "Open menu" && item.Description == product {
				b := item.Bounds
				r.ClickAt(b.X+b.W/2, b.Y+b.H/2)
				r.Frame()
				return
			}
		}
		t.Fatalf("missing actions row %q", product)
	}
	clickAction(ui.RoleMenuButton, "Mechanical Keyboard")
	if err := r.ChooseMenuItem("Delete"); err != nil {
		t.Fatal(err)
	}
	routeCompositionAccess(t, r, ui.RoleCell, "Mechanical Keyboard")

	chooseRouteComposition(t, r, "Table configuration", "Create: Table with Input")
	r.SetSize(280, 520)
	table := routeCompositionAccess(t, r, ui.RoleTable, "Product quantities").Bounds
	r.Scroll(160, table.Y+26, 250, 0)
	if p.scrolls["create-input"].X <= 0 {
		t.Fatal("quantity table did not overflow at 280 DIPs")
	}
	const quantity = "Quantity · Mechanical Keyboard"
	field := routeCompositionAccess(t, r, ui.RoleTextField, quantity)
	if field.Value != "2" || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > 280 {
		t.Fatalf("horizontal scroll did not reveal the original editor: %+v", field)
	}
	clickRouteComposition(t, r, ui.RoleTextField, quantity)
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("7")
	r.Key(0, ui.KeyUp)
	if p.quantities != [3]float64{1, 8, 1} {
		t.Fatalf("updating one row affected the quantity fixtures: %v", p.quantities)
	}
	clickRouteComposition(t, r, ui.RoleTextField, "Quantity · USB-C Hub")
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(0, ui.KeyBackspace)
	if p.empty != [3]bool{false, false, true} {
		t.Fatalf("clearing a row did not preserve independent empty state: %v", p.empty)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyDown)
	if p.empty[2] || p.quantities[2] != 0 {
		t.Fatalf("numeric arrow keys exceeded the source minimum: empty=%t value=%g", p.empty[2], p.quantities[2])
	}

	r.SetSize(540, 520)
	chooseRouteComposition(t, r, "Table configuration", "Create: Table with Select")
	const design = "Assignee · Design homepage"
	const api = "Assignee · Implement API"
	if got := routeCompositionAccess(t, r, ui.RoleMenuButton, design).Value; got != "Sarah Chen" {
		t.Fatalf("design assignee default=%q", got)
	}
	chooseRouteComposition(t, r, design, "David Kim")
	if p.assignees[0].Value.Value != "david" || p.assignees[1].Value.Value != "marcus" {
		t.Fatalf("native select did not update a single assignee: %+v", p.assignees)
	}

	native = false
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, api)
	if len(backend.surfaces) != 1 || !p.assignees[1].Open {
		t.Fatal("a real hosted listbox did not open from the assignee cell")
	}
	selectMenu := backend.surfaces[0]
	current := routeCompositionAccess(t, selectMenu.tester, ui.RoleOption, "Marc Rodriguez")
	if !current.Selected || !current.Focused {
		t.Fatalf("the source default was not selected and focused: %+v", current)
	}
	clickRouteComposition(t, selectMenu.tester, ui.RoleOption, "Emily Watson")
	r.Frame()
	if !selectMenu.didClose || !r.Focused(api) || p.assignees[1].Value.Value != "emily" {
		t.Fatalf("assignee choice did not close, update or restore focus: %+v", p.assignees[1])
	}

	clickRouteComposition(t, r, ui.RoleComboBox, "Table configuration")
	configMenu := backend.surfaces[len(backend.surfaces)-1]
	clickRouteComposition(t, configMenu.tester, ui.RoleOption, "Create: Table with Actions")
	r.Frame()
	r.SetSize(248, 520)
	table = routeCompositionAccess(t, r, ui.RoleTable, "Product actions").Bounds
	r.Scroll(150, table.Y+26, 250, 0)
	if p.scrolls["create-actions"].X <= 0 {
		t.Fatal("the source action column did not require horizontal scrolling")
	}
	clickAction(ui.RoleButton, "USB-C Hub")
	actionsMenu := backend.surfaces[len(backend.surfaces)-1]
	if !p.createActions[2].Open || actionsMenu.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatalf("the correct row did not open a menu at its end: %+v", actionsMenu.spec)
	}
	for _, label := range []string{"Edit", "Duplicate", "Delete"} {
		routeCompositionAccess(t, actionsMenu.tester, ui.RoleMenuItem, label)
	}
	clickRouteComposition(t, actionsMenu.tester, ui.RoleMenuItem, "Duplicate")
	r.Frame()
	if !actionsMenu.didClose || p.createActions[2].Open {
		t.Fatal("row action did not close after choosing an item")
	}
	routeCompositionAccess(t, r, ui.RoleCell, "USB-C Hub")

	native = true
	r.SetSize(540, 520)
	chooseRouteComposition(t, r, "Table configuration", "Create: Table with Input")
	if got := routeCompositionAccess(t, r, ui.RoleTextField, quantity).Value; got != "8" {
		t.Fatalf("returning to the input recipe lost its row draft: %s", got)
	}
	chooseRouteComposition(t, r, "Table configuration", "Create: Table with Select")
	if got := routeCompositionAccess(t, r, ui.RoleMenuButton, api).Value; got != "Emily Watson" {
		t.Fatalf("returning to the select recipe lost its popup selection: %s", got)
	}
}
