package display

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func displayTester(view func()) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() { view() })
	}, 600, 600)
}

func displayClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
}

func clickAccessible(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(time.Second)
	tt.Frame()
}

func TestAccordionSingleAndKeyboard(t *testing.T) {
	first, second := ui.NewSignal(false), ui.NewSignal(false)
	tt := displayTester(func() {
		Accordion(AccordionProps{Single: true, Items: []AccordionItem{
			{Key: "one", Title: "First", Open: first, Content: func() { ui.Text("First panel") }},
			{Key: "two", Title: "Second", Open: second, Content: func() { ui.Text("Second panel") }},
		}})
	})
	displayClick(t, tt, "First")
	if !first.Get() || second.Get() || !tt.HasText("First panel") {
		t.Fatalf("first open state = %v,%v texts=%v", first.Get(), second.Get(), tt.Texts())
	}
	displayClick(t, tt, "Second")
	if first.Get() || !second.Get() || tt.HasText("First panel") || !tt.HasText("Second panel") {
		t.Fatalf("second open state = %v,%v texts=%v", first.Get(), second.Get(), tt.Texts())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.Frame()
	if !first.Get() || second.Get() {
		t.Fatalf("keyboard open state = %v,%v", first.Get(), second.Get())
	}
}

func TestAccordionSingleNormalizesInitialState(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(true)
	displayTester(func() {
		Accordion(AccordionProps{Single: true, Items: []AccordionItem{
			{Key: "one", Title: "First", Open: first}, {Key: "two", Title: "Second", Open: second},
		}})
	})
	if !first.Get() || second.Get() {
		t.Fatalf("single accordion kept conflicting initial state %v,%v", first.Get(), second.Get())
	}
}

func TestCalendarChangesDateAndPreservesClock(t *testing.T) {
	loc := time.FixedZone("local", 8*3600)
	date := ui.NewSignal(time.Date(2026, time.November, 9, 14, 35, 10, 123, loc))
	changed := false
	tt := displayTester(func() {
		Calendar(date).OnChange(func() {
			changed = true
		})
	})
	clickAccessible(t, tt, ui.RoleButton, "November 12, 2026")
	if date.Get().Day() != 12 || date.Get().Hour() != 14 || date.Get().Minute() != 35 || date.Get().Nanosecond() != 123 || date.Get().Location() != loc || !changed {
		t.Fatalf("calendar selection = %v changed=%v", date.Get(), changed)
	}
}

func TestDatePickerBrowsesThenCommitsAndCloses(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.November, 9, 0, 0, 0, 0, time.UTC))
	changed := false
	tt := displayTester(func() {
		DatePicker(date, DatePickerProps{Label: "Release date"}).OnChange(func() {
			changed = true
		})
	})
	displayClick(t, tt, "Nov 9, 2026")
	anchor, _ := tt.AccessByRole(ui.RoleButton, "Release date")
	month, ok := tt.Find("November 2026")
	if !ok {
		t.Fatalf("datepicker did not show November: %v", tt.Texts())
	}
	if month.Y < anchor.Bounds.Y+anchor.Bounds.H {
		t.Fatal("calendar overlaps its trigger")
	}
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	if date.Get().Month() != time.November || changed || !tt.HasText("December 2026") {
		t.Fatalf("browsing committed date=%v changed=%v texts=%v", date.Get(), changed, tt.Texts())
	}
	clickAccessible(t, tt, ui.RoleButton, "December 12, 2026")
	if date.Get().Month() != time.December || date.Get().Day() != 12 || !changed {
		t.Fatalf("picked date=%v changed=%v", date.Get(), changed)
	}
	if tt.HasText("December 2026") {
		t.Fatal("calendar popup stayed open after selection")
	}
}

func TestDatePickerEmptyStartsAtCurrentMonth(t *testing.T) {
	date := ui.NewSignal(time.Time{})
	var now time.Time
	tt := displayTester(func() { c := ui.Current(); now = c.Now(); DatePicker(date, DatePickerProps{}) })
	displayClick(t, tt, "Pick a date")
	if !tt.HasText(now.Format("January 2006")) {
		t.Fatalf("empty picker texts %v, want month %s", tt.Texts(), now.Format("January 2006"))
	}
	if !date.Get().IsZero() {
		t.Fatalf("opening empty picker committed %v", date.Get())
	}
}

func TestCarouselClampsAndStopsAtBoundaries(t *testing.T) {
	selected, count := ui.NewSignal(9), ui.NewSignal(3)
	tt := displayTester(func() {
		ui.DynamicOn(count.Get, func(count int) {
			Carousel(selected, count, func(i int) { ui.Textf("Slide %d", i) })
		})
	})
	if selected.Get() != 2 || !tt.HasText("Slide 2") {
		t.Fatalf("initial carousel=%d texts=%v", selected.Get(), tt.Texts())
	}
	clickAccessible(t, tt, ui.RoleButton, "Next slide")
	if selected.Get() != 2 {
		t.Fatalf("last slide advanced to %d", selected.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "Previous slide")
	if selected.Get() != 1 || !tt.HasText("Slide 1") {
		t.Fatalf("previous carousel=%d texts=%v", selected.Get(), tt.Texts())
	}
	count.Set(0)
	tt.Frame()
	if selected.Get() != 0 || tt.HasText("Slide 1") || !tt.HasText("0 / 0") {
		t.Fatalf("empty carousel=%d texts=%v", selected.Get(), tt.Texts())
	}
}

type testRecord struct {
	ID   int
	Name string
	Size int
}

func records() DataTableProps[testRecord] {
	return DataTableProps[testRecord]{Rows: []testRecord{
		{1, "Bee", 2}, {2, "Ant", 1}, {3, "Bee", 3}, {4, "Cat", 4},
	}, Columns: []DataColumn[testRecord]{
		{ID: "name", Title: "Name", Value: func(r testRecord) string { return r.Name }},
		{ID: "size", Title: "Size", Value: func(r testRecord) string { return fmt.Sprint(r.Size) }, Compare: func(a, b testRecord) int {
			if a.Size < b.Size {
				return math.MinInt
			}
			if a.Size > b.Size {
				return math.MaxInt
			}
			return 0
		}},
	}, Key: func(r testRecord) any { return r.ID }}
}

func TestDataRowsFilterSortPagingAndInputImmutability(t *testing.T) {
	p := records()
	state := DataTableState{Sort: ui.NewSignal[ui.SortOrder](ui.SortOrder{Column: "name"}), PageSize: 2}
	rows, total := DataRows(&state, p)
	if total != 4 || rows[0].ID != 2 || rows[1].ID != 1 {
		t.Fatalf("ascending rows=%v total=%d", rows, total)
	}
	state.Page = 1
	rows, total = DataRows(&state, p)
	if rows[0].ID != 3 || rows[1].ID != 4 {
		t.Fatalf("stable second page=%v", rows)
	}
	state.Query.Set(" BEE ")
	rows, total = DataRows(&state, p)
	if total != 2 || state.Page != 0 || rows[0].ID != 1 || rows[1].ID != 3 {
		t.Fatalf("filtered page=%v total=%d page=%d", rows, total, state.Page)
	}
	state.Query.Set("")
	state.Sort.Set(ui.SortOrder{Column: "size", Descending: true})
	state.PageSize = 10
	rows, _ = DataRows(&state, p)
	if !slices.EqualFunc(rows, []testRecord{{4, "Cat", 4}, {3, "Bee", 3}, {1, "Bee", 2}, {2, "Ant", 1}}, func(a, b testRecord) bool { return a == b }) {
		t.Fatalf("descending arbitrary comparator = %v", rows)
	}
	if !slices.EqualFunc(p.Rows, records().Rows, func(a, b testRecord) bool { return a == b }) {
		t.Fatal("DataRows mutated caller's records")
	}
	state.Query.Set("no match")
	state.Page = math.MaxInt
	rows, total = DataRows(&state, p)
	if total != 0 || len(rows) != 0 || state.Page != 0 {
		t.Fatalf("empty page=%v total=%d page=%d", rows, total, state.Page)
	}
}

func TestChartMissingValuesBreakLines(t *testing.T) {
	segments := finiteSegments([]float64{1, 2, math.NaN(), 3, math.Inf(-1), 4, 5},
		chart.NewBand("A", "B", "C", "D", "E", "F", "G"), chart.NewLinear(0, 5))
	if len(segments) != 3 || len(segments[0].X) != 2 || len(segments[1].X) != 1 || len(segments[2].X) != 2 {
		t.Fatalf("non-finite observations did not break lines: %+v", segments)
	}
}

func TestDataTableNativeSortingPagingAndKeyRemoval(t *testing.T) {
	p := records()
	state := DataTableState{PageSize: 2}
	tt := displayTester(func() { DataTable(&state, p) })
	if !tt.HasText("Bee") || !tt.HasText("Ant") || tt.HasText("Cat") {
		t.Fatalf("first page texts=%v", tt.Texts())
	}
	displayClick(t, tt, "Name")
	if state.Sort.Peek().Column != "name" {
		t.Fatalf("native header did not set sort: %+v", state.Sort)
	}
	displayClick(t, tt, "Next")
	if state.Page != 1 || !tt.HasText("Cat") || tt.HasText("Ant") {
		t.Fatalf("second page=%d texts=%v", state.Page, tt.Texts())
	}
	p.Key = nil
	tt.Frame()
	if state.List.Key != nil {
		t.Fatal("DataTable kept a stale row key function after it was removed")
	}
	state.Query.Set("no match")
	tt.Frame()
	if state.Page != 0 || !tt.HasText("No results.") {
		t.Fatalf("filtered table page=%d texts=%v", state.Page, tt.Texts())
	}
}

func TestChartIgnoresNonFiniteData(t *testing.T) {
	for _, kind := range []ChartKind{BarChart, LineChart, AreaChart} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			tt := displayTester(func() {
				Chart(ChartProps{Kind: kind, Label: "Measurements", Labels: []string{"A", "B", "C", "D"}, Series: []ChartSeries{
					{Name: "Series", Values: []float64{-3, math.NaN(), math.Inf(1), 7}},
				}})
			})
			for _, info := range tt.AccessAll() {
				for _, v := range []float32{info.Bounds.X, info.Bounds.Y, info.Bounds.W, info.Bounds.H} {
					if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
						t.Fatalf("chart produced non-finite accessibility bounds: %+v", info)
					}
				}
			}
		})
	}
}
