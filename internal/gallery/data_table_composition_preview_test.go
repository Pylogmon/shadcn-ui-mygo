package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func dataTableSourceTester(p *dataTableCompositionPreviewState, demo *paymentsPreviewState, host *desktop.Host, native *ui.Signal[bool], width int, dark bool) *ui.Tester {
	return ui.NewTesterWith(func() {
		t := theme.Preset("blue", dark)

		theme.Scope(t).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Background), s.TextColor(t.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOn(native.Get, func(system bool) { p.view(host, system, demo) })
			})
		})
	}, float32(width), 875, ui.TesterOptions{ReduceMotion: true, Dark: dark})
}

func chooseDataTable(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	chooseRouteComposition(t, r, "Data Table configuration", label)
}

func TestCreatorDataTableSourceTutorial(t *testing.T) {
	var p dataTableCompositionPreviewState
	var demo paymentsPreviewState
	native := ui.NewSignal(true)
	r := dataTableSourceTester(&p, &demo, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, 740, false)
	if len(dataTableSourceOptions) != 11 {
		t.Fatal("expected two guide previews, eight tutorial steps and reusable controls")
	}
	for _, option := range dataTableSourceOptions {
		chooseDataTable(t, r, option.Label)
		table := "Recent payments"
		if option.Value == "rtl" {
			table = "المدفوعات الأخيرة"
		}
		if signalField(&p.recipe).Peek() != option.Value || p.popupError != "" {
			t.Fatalf("failed to mount %q: %q / %q", option.Label, p.recipe, p.popupError)
		}
		routeCompositionAccess(t, r, ui.RoleTable, table)
	}
	chooseDataTable(t, r, "Basic Data Table (docs)")
	routeCompositionAccess(t, r, ui.RoleCell, "100")
	if r.HasText("$100.00") {
		t.Fatal("the basic table no longer shows the unformatted guide amount")
	}
	if _, hasSort := r.AccessNamed("Sort payment emails"); hasSort {
		t.Fatal("the basic table displayed controls before their tutorial stage")
	}
	chooseDataTable(t, r, "Data Table Cell Formatting (docs)")
	routeCompositionAccess(t, r, ui.RoleCell, "$100.00")
	popupCompositionSnapshot(t, r, "data-table-cell-formatting")
	chooseDataTable(t, r, "Data Table Row Actions (docs)")
	chooseRouteComposition(t, r, "Payment actions 728ed52f", "Copy payment ID")
	if r.Clipboard() != "728ed52f" || p.drafts["actions"].copiedID != "728ed52f" {
		t.Fatal("the row action did not copy the exact tutorial payment ID")
	}
	chooseDataTable(t, r, "Data Table Pagination (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Next payments page")
	if p.drafts["pagination"].table.Page != 1 || len(paymentsEmails(r)) != 10 || r.HasText("m@example.com") {
		t.Fatal("the native tutorial pager did not reach its second page")
	}
	chooseDataTable(t, r, "Data Table Sorting (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Sort payment emails")
	if order := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Email"); order.Sort != ui.SortAscending || paymentsEmails(r)[0] != "Abe45@example.com" {
		t.Fatalf("the raw email column was not sorted and announced: %+v", order)
	}
	chooseDataTable(t, r, "Data Table Filtering (docs)")
	paymentsFilter(t, r, "sample18")
	if emails := paymentsEmails(r); !slices.Equal(emails, []string{"sample18@example.com"}) || p.drafts["filtering"].table.Page != 0 {
		t.Fatalf("the filter did not reset pagination or keep only the matched address: %v", emails)
	}
	chooseDataTable(t, r, "Data Table Visibility (docs)")
	chooseRouteComposition(t, r, "Payment columns", "Amount")
	if _, stillVisible := r.AccessByRole(ui.RoleColumnHeader, "Amount"); stillVisible {
		t.Fatal("the visibility control did not hide the amount column")
	}

	chooseDataTable(t, r, "Data Table Row Selection (docs)")
	clickRouteComposition(t, r, ui.RoleCheckBox, "Select payment 728ed52f")
	if !routeCompositionAccess(t, r, ui.RoleCheckBox, "Select all payments on page").Mixed {
		t.Fatal("selecting part of the page did not expose a mixed header checkbox")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Next payments page")
	clickRouteComposition(t, r, ui.RoleCheckBox, "Select all payments on page")
	paymentsFilter(t, r, "m@example.com")
	if !r.HasText("1 of 1 row(s) selected.") || p.drafts["selection"].table.Selection.Len() != 11 {
		t.Fatal("filtering did not keep selection keys on other pages")
	}
	popupCompositionSnapshot(t, r, "data-table-filtered-selection")

	chooseDataTable(t, r, "Data Table Filtering (docs)")
	if query := p.drafts["filtering"].table.Query; query.Peek() != "sample18" || !r.HasText("sample18@example.com") {
		t.Fatal("returning to its configuration lost the tutorial filter")
	}
	if signalField(&demo.table.Query).Peek() != "" || demo.table.Selection.Len() != 0 {
		t.Fatal("the progressive tutorial changed the existing Payments draft")
	}
}

func TestCreatorDataTableSourceReusableControls(t *testing.T) {
	var p dataTableCompositionPreviewState
	var demo paymentsPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := dataTableSourceTester(&p, &demo, desktop.NewHostWithBackend(backend), native, 1050, false)
	chooseDataTable(t, r, "Data Table Reusable Components (docs)")
	draft := p.drafts["reusable"]
	chooseRouteComposition(t, r, "Email", "Desc")
	if header := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Email"); header.Sort != ui.SortDescending {
		t.Fatalf("the reusable column menu did not publish descending sort: %+v", header)
	}
	chooseRouteComposition(t, r, "Email", "Hide")
	r.Frame()
	if !draft.table.Hidden["email"] || !r.Focused("View") {
		t.Fatal("hiding the focused column did not move keyboard focus to its visibility control")
	}
	chooseRouteComposition(t, r, "View", "Email")
	if header := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Email"); header.Sort != ui.SortDescending {
		t.Fatal("restoring the column lost its sort order")
	}

	// Use the unfiltered, original record order to check the retained page index.
	chooseRouteComposition(t, r, "Email", "Asc")
	clickRouteComposition(t, r, ui.RoleButton, "Go to last page")
	if draft.table.Page != 2 || !r.HasText("Page 3 of 3") {
		t.Fatal("the last-page button did not reach the third page")
	}
	popupCompositionSnapshot(t, r, "data-table-reusable")
	chooseRouteComposition(t, r, "Rows per page", "20")
	if draft.table.PageSize != 20 || draft.table.Page != 1 || !r.HasText("Page 2 of 2") {
		t.Fatalf("the page-size select did not retain the first visible index: %d/%d", draft.table.Page, draft.table.PageSize)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Go to first page")
	if draft.table.Page != 0 {
		t.Fatal("the first-page button did not return to the beginning")
	}

	r.SetLocale(LocaleChinese)

	chooseRouteComposition(t, r, "数据表示例配置", "数据表排序（文档）")
	if signalField(&p.recipe).Peek() != "sorting" {
		t.Fatal("the Chinese picker did not select the sorting step")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "数据表示例配置")
	picker := backend.surfaces[len(backend.surfaces)-1]
	if picker.spec.SystemPopover {
		t.Fatal("changing the popup style did not open the styled picker")
	}
	picker.tester.Key(0, ui.KeyEnd)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.recipe).Peek() != "rtl" || !picker.didClose {
		t.Fatal("the translated configuration was not reachable in the styled picker")
	}
}

func TestCreatorDataTableSourceTranslationsAndRTL(t *testing.T) {
	var p dataTableCompositionPreviewState
	var demo paymentsPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := dataTableSourceTester(&p, &demo, desktop.NewHostWithBackend(backend), native, 720, true)
	chooseDataTable(t, r, "Translated Data Table")
	const arabicAmount = "\u200f٣١٦٫٠٠\u00a0US$"
	routeCompositionAccess(t, r, ui.RoleCell, arabicAmount)
	routeCompositionAccess(t, r, ui.RoleCell, "ناجح")
	status := routeCompositionAccess(t, r, ui.RoleColumnHeader, "الحالة").Bounds
	selected := routeCompositionAccess(t, r, ui.RoleCheckBox, "تحديد الكل").Bounds
	if selected.X < status.X+status.W {
		t.Fatalf("the Arabic table did not place selection at logical start: %v / %v", selected, status)
	}
	clickRouteComposition(t, r, ui.RoleCheckBox, "تحديد الصف")
	if !r.HasText("1 من 5 صف(وف) محدد.") {
		t.Fatal("the Arabic selection count did not update")
	}
	chooseRouteComposition(t, r, "فتح القائمة", "نسخ معرف الدفع")
	if r.Clipboard() != "m5gr84i9" {
		t.Fatal("the Arabic action menu copied the wrong row")
	}
	popupCompositionSnapshot(t, r, "data-table-arabic")
	chooseRouteComposition(t, r, "Data Table language", "עברית")
	routeCompositionAccess(t, r, ui.RoleColumnHeader, "אימייל")
	routeCompositionAccess(t, r, ui.RoleCell, arabicAmount)
	routeCompositionAccess(t, r, ui.RoleCell, "הצליח")
	if !r.HasText("1 מתוך 5 שורות נבחרו.") || !r.HasText("מזהה התשלום m5gr84i9 הועתק.") {
		t.Fatal("switching to Hebrew lost the existing draft or its localized feedback")
	}

	chooseRouteComposition(t, r, "Data Table language", "English")
	routeCompositionAccess(t, r, ui.RoleCell, "$316.00")
	left := routeCompositionAccess(t, r, ui.RoleCheckBox, "Select all").Bounds
	heading := routeCompositionAccess(t, r, ui.RoleColumnHeader, "Status").Bounds
	if left.X >= heading.X {
		t.Fatalf("English did not restore the LTR table layout: %v / %v", left, heading)
	}
	// Return to the RTL proof at a narrow width and open a real styled menu.
	chooseRouteComposition(t, r, "Data Table language", "עברית")
	r.Resize(360, 850)
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "עמודות")
	if len(backend.surfaces) == 0 {
		t.Fatal("the Hebrew visibility Flyout did not open")
	}
	menu := backend.surfaces[len(backend.surfaces)-1]
	if menu.spec.Placement != mygo.PlacementBottomEnd || menu.spec.SystemPopover {
		t.Fatalf("the logical-start RTL bottom placement was not mirrored: %+v", menu.spec)
	}
	routeCompositionAccess(t, menu.tester, ui.RoleMenuItemCheckBox, "Amount")
	menu.tester.Key(0, ui.KeyEscape)
	r.Frame()
	if !menu.didClose {
		t.Fatal("the translated visibility Flyout did not dismiss")
	}
	popupCompositionSnapshot(t, r, "data-table-hebrew-narrow")

	table := routeCompositionAccess(t, r, ui.RoleTable, "תשלומים אחרונים").Bounds
	r.Scroll(ui.Point{X: 174, Y: table.Y + 52}, -500, 0)
	r.Frame()
	scroll := p.drafts["rtl"].scroll
	if scroll.X() <= 0 || scroll.X() != scroll.MaxX() {
		t.Fatalf("horizontal scroll did not reveal the logical end of the narrow RTL table: X=%g MaxX=%g", scroll.X(), scroll.MaxX())
	}
	action := routeCompositionAccess(t, r, ui.RoleButton, "פתח תפריט")
	if action.Offscreen {
		t.Fatal("the row action remained inaccessible after scrolling to it")
	}
	popupCompositionSnapshot(t, r, "data-table-hebrew-end")
	clickRouteComposition(t, r, ui.RoleButton, "פתח תפריט")
	rowMenu := backend.surfaces[len(backend.surfaces)-1]
	clickRouteComposition(t, rowMenu.tester, ui.RoleMenuItem, "העתק מזהה תשלום")
	r.Frame()
	if r.Clipboard() != "m5gr84i9" || !r.HasText("מזהה התשלום m5gr84i9 הועתק.") {
		t.Fatal("the narrow Hebrew row action was not operable through the styled menu")
	}
}
