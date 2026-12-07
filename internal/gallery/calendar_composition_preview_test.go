package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func calendarSourceTester(p *calendarCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		backend.parent = ui.Current()
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.DynamicOn(native.Get, func(mode bool) { p.view(host, mode) })
			})
		})
	}, float32(width), float32(height), ui.TesterOptions{ReduceMotion: true})
}

func calendarSourceGrids(r *ui.Tester) []ui.AccessInfo {
	var grids []ui.AccessInfo
	for _, entry := range r.AccessAll() {
		if entry.Role == ui.RoleGrid {
			grids = append(grids, entry)
		}
	}
	return grids
}

func calendarTestLabel(locale string, date time.Time) string {
	return i18n.FormatDate(locale, date, i18n.DateOptions{Skeleton: "yMMMMd"})
}

func TestCreatorCalendarSourceHomeUsesWeekStart(t *testing.T) {
	var p calendarCompositionPreviewState
	native := ui.NewSignal(true)
	r := calendarSourceTester(&p, &sourcePopupBackend{}, native, 760, 800, false)
	chooseRouteComposition(t, r, "Calendar configuration", "Calendar Week Numbers (docs)")
	draft := p.drafts["weeks"]
	signalField(&draft.date).Set(time.Date(2026, time.December, 3, 0, 0, 0, 0, time.Local))
	signalField(&draft.month).Set(time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local))
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "December 2, 2026")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	want := time.Date(2026, time.November, 29, 0, 0, 0, 0, time.Local)
	if signalField(&draft.date).Peek() != want {
		t.Fatalf("Home selected %v, want the Sunday beginning the visible week %v", draft.date, want)
	}
}

func TestCreatorCalendarSourceConfigurations(t *testing.T) {
	var p calendarCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := ui.NewSignal(true)
	r := calendarSourceTester(&p, backend, native, 820, 1150, false)
	if len(calendarCompositionRecipes) != 27 {
		t.Fatalf("Calendar configurations = %d, want 27", len(calendarCompositionRecipes))
	}
	for _, option := range calendarCompositionRecipes {
		chooseRouteComposition(t, r, "Calendar configuration", option.Label)
		want := 1
		switch option.Value {
		case "create-popover", "create-date", "create-date-range", "create-date-dropdowns":
			want = 0
		case "range", "create-range":
			want = 2
		case "create-range-months":
			want = 3
		}
		if grids := calendarSourceGrids(r); signalField(&p.recipe).Peek() != option.Value || len(grids) != want {
			t.Fatalf("%q rendered %q with %d month grids, want %d", option.Label, p.recipe, len(grids), want)
		}
	}
	if len(backend.surfaces) != 0 {
		t.Fatal("opening a configuration activated a dormant popup")
	}
	chooseRouteComposition(t, r, "Calendar configuration", "Persian Calendar (docs)")
	if !r.HasText("خرداد ۱۴۰۴") {
		t.Fatal("the Persian example did not render its source month")
	}
	popupCompositionSnapshot(t, r, "calendar-persian-light")
	chooseRouteComposition(t, r, "Calendar configuration", "Create: Three-Month Range Calendar")
	grids := calendarSourceGrids(r)
	monday := i18n.Weekdays("es-ES", i18n.Short, true)[time.Monday]
	if grids[0].Bounds.Y != grids[2].Bounds.Y || !r.HasText("abril de") || !r.HasText(monday) {
		t.Fatalf("Spanish month row lost its source layout/locale: %v", grids)
	}
	r.Resize(268, 1100)
	grids = calendarSourceGrids(r)
	for i, grid := range grids {
		b := grid.Bounds
		if b.X < 0 || b.X+b.W > 268 || i > 0 && b.Y <= grids[i-1].Bounds.Y {
			t.Fatalf("stacked narrow month %d is not reachable: bounds=%v previous=%v", i, grid.Bounds, grids[0].Bounds)
		}
	}
	popupCompositionSnapshot(t, r, "calendar-spanish-three-months-narrow")
}

func TestCreatorCalendarBookingRatesMultipleAndPresets(t *testing.T) {
	var p calendarCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := calendarSourceTester(&p, backend, native, 590, 610, false)
	choose := func(label string) { t.Helper(); chooseRouteComposition(t, r, "Calendar configuration", label) }
	choose("Calendar Booked Dates (docs)")
	booked := p.drafts["booked"]
	disabled := calendarTestLabel("en-US", booked.bookedMonth.AddDate(0, 0, 11))
	day := routeCompositionAccess(t, r, ui.RoleButton, disabled)
	if !day.Disabled || day.Description != "Booked" {
		t.Fatalf("booked day lost disabled semantics or explanation: %+v", day)
	}
	clickRouteComposition(t, r, ui.RoleButton, disabled)
	if signalField(&booked.date).Peek().Day() != 6 {
		t.Fatal("a disabled booked day could be committed")
	}
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("en-US", booked.bookedMonth.AddDate(0, 0, 6)))
	if signalField(&booked.date).Peek().Day() != 7 {
		t.Fatal("the available day was not selected")
	}
	r.Key(0, ui.KeyDown)
	if signalField(&booked.date).Peek().Day() != 7 {
		t.Fatal("browsing selected a date before confirmation")
	}
	r.Key(0, ui.KeyEnter)
	if want := booked.bookedMonth.AddDate(0, 0, 27); signalField(&booked.date).Peek() != want {
		t.Fatalf("Down and Enter selected %v, want %v on the same weekday", booked.date, want)
	}
	choose("Calendar Custom Cell Size (docs)")
	d := signalField(&p.drafts["rates"].rangeValue).Peek().From
	dateLabel := calendarTestLabel("en-US", d)
	day = routeCompositionAccess(t, r, ui.RoleButton, dateLabel)
	if day.Bounds.W != 40 || day.Description != "Nightly rate "+calendarSourceRate(d) || !r.HasText("$100") || !r.HasText("$120") {
		t.Fatalf("custom cells lost their source dimensions/price: %+v", day)
	}
	r.Resize(830, 610)
	if b := routeCompositionAccess(t, r, ui.RoleButton, dateLabel).Bounds; b.W != 48 || b.H != 48 {
		t.Fatalf("wide custom days do not use 48 DIP squares: %v", b)
	}
	popupCompositionSnapshot(t, r, "calendar-custom-rates-wide")

	choose("Create: Multiple Calendar")
	multiple := p.drafts["create-multiple"]
	first := signalField(&multiple.month).Peek().AddDate(0, 0, 4)
	second := first.AddDate(0, 0, 3)
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("en-US", first))
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("en-US", second))
	if len(signalField(&multiple.multiple).Peek()) != 2 {
		t.Fatal("multiple selection lost a nonadjacent day")
	}
	choose("Calendar Presets (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "In 2 weeks")
	preset := p.drafts["presets"]
	if want := backend.parent.Now().In(time.Local).AddDate(0, 0, 14); signalField(&preset.date).Peek().Format(time.DateOnly) != want.Format(time.DateOnly) || signalField(&preset.month).Peek().Month() != want.Month() {
		t.Fatalf("preset failed to atomically select and reveal %v: %+v", want, preset)
	}
	choose("Create: Multiple Calendar")
	if len(signalField(&multiple.multiple).Peek()) != 2 {
		t.Fatal("presets overwrote the multi-date draft")
	}
}

func TestCreatorCalendarLocaleTimeAndPopupCommit(t *testing.T) {
	var p calendarCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := ui.NewSignal(true)
	r := calendarSourceTester(&p, backend, native, 490, 720, true)
	choose := func(label string) { t.Helper(); chooseRouteComposition(t, r, "Calendar configuration", label) }
	choose("Translated Calendar")
	previous := routeCompositionAccess(t, r, ui.RoleButton, "الشهر السابق")
	next := routeCompositionAccess(t, r, ui.RoleButton, "الشهر التالي")
	if previous.Bounds.X <= next.Bounds.X {
		t.Fatalf("RTL navigation was not mirrored: previous=%v next=%v", previous.Bounds, next.Bounds)
	}
	draft := p.drafts["rtl"]
	chosen := signalField(&draft.month).Peek().AddDate(0, 0, 10)
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("ar-SA", chosen))
	if signalField(&draft.date).Peek().Day() != 11 {
		t.Fatal("selecting an Arabic calendar cell did not bind its date")
	}
	chooseRouteComposition(t, r, "Calendar language", "עברית")
	if a := routeCompositionAccess(t, r, ui.RoleButton, calendarTestLabel("he-IL", chosen)); !a.Checked {
		t.Fatal("switching to Hebrew lost the same civil selection")
	}
	chooseRouteComposition(t, r, "Calendar language", "English")
	first := routeCompositionAccess(t, r, ui.RoleButton, "Previous month")
	last := routeCompositionAccess(t, r, ui.RoleButton, "Next month")
	if first.Bounds.X >= last.Bounds.X || !routeCompositionAccess(t, r, ui.RoleButton, calendarTestLabel("en-US", chosen)).Checked {
		t.Fatal("switching back to English did not restore direction or selection")
	}

	choose("Calendar with Time (docs)")
	clock := p.drafts["time"]
	clickRouteComposition(t, r, ui.RoleTextField, "End Time seconds")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("35")
	r.Key(0, ui.KeyEnter)
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("en-US", signalField(&clock.month).Peek().AddDate(0, 0, 8)))
	if ([2]float64{signalField(&clock.seconds[0]).Peek(), signalField(&clock.seconds[1]).Peek()}) != [2]float64{0, 35} || signalField(&clock.times[0]).Peek().Hour() != 10 || signalField(&clock.times[1]).Peek().Hour() != 12 || signalField(&clock.date).Peek().Day() != 9 {
		t.Fatalf("calendar selection changed independent clocks: %+v", clock)
	}
	popupCompositionSnapshot(t, r, "calendar-with-time-dark")

	choose("Create: Date Picker with Dropdowns")
	clickRouteComposition(t, r, ui.RoleButton, "Date")
	if len(backend.surfaces) != 1 {
		t.Fatal("the date-picker trigger did not open its independent window")
	}
	child := backend.surfaces[0]
	before := p.drafts["create-date-dropdowns"].month
	chooseRouteComposition(t, child.tester, "Month", "January")
	if now := p.drafts["create-date-dropdowns"].month; now.Peek().Month() != time.January || now.Peek().Year() != before.Peek().Year() {
		t.Fatalf("changing the popup month did not browse its calendar: %v", now)
	}
	selected := signalField(&p.drafts["create-date-dropdowns"].month).Peek().AddDate(0, 0, 12)
	clickRouteComposition(t, child.tester, ui.RoleButton, calendarTestLabel("en-US", selected))
	if child.didClose || signalField(&p.drafts["create-date-dropdowns"].date).Peek().Day() != 13 {
		t.Fatal("selection failed or closed a calendar with an explicit Done action")
	}
	clickRouteComposition(t, child.tester, ui.RoleButton, "Done")
	r.Frame()
	if !child.didClose || !r.Focused("Date") || !r.HasText(calendarTestLabel("en-US", selected)) {
		t.Fatal("Done did not close, restore focus and reflect the selected date")
	}

	choose("Create: Date Picker Simple")
	clickRouteComposition(t, r, ui.RoleButton, "Date")
	child = backend.surfaces[len(backend.surfaces)-1]
	simple := p.drafts["create-date"]
	clickRouteComposition(t, child.tester, ui.RoleButton, calendarTestLabel("en-US", signalField(&simple.month).Peek().AddDate(0, 0, 7)))
	if child.didClose || signalField(&simple.date).Peek().Day() != 8 {
		t.Fatal("simple date picker did not commit within its open popover")
	}
	r.Resize(690, 720)
	choose("Create: Date Picker Range")
	if !child.didClose {
		t.Fatal("changing configuration left the simple popup mounted")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Date Picker Range")
	child = backend.surfaces[len(backend.surfaces)-1]
	rangeDraft := p.drafts["create-date-range"]
	from := signalField(&rangeDraft.month).Peek().AddDate(0, 0, 24)
	to := from.AddDate(0, 0, 11)
	clickRouteComposition(t, child.tester, ui.RoleButton, calendarTestLabel("en-US", from))
	clickRouteComposition(t, child.tester, ui.RoleButton, calendarTestLabel("en-US", to))
	if child.didClose || !signalField(&rangeDraft.rangeValue).Peek().From.Equal(from) || !signalField(&rangeDraft.rangeValue).Peek().To.Equal(to) || len(calendarSourceGrids(child.tester)) != 2 {
		t.Fatalf("two-month picker did not retain the selected range: %+v", rangeDraft.rangeValue)
	}
	choose("Create: Calendar in Popover")
	clickRouteComposition(t, r, ui.RoleButton, "Open Calendar")
	child = backend.surfaces[len(backend.surfaces)-1]
	if len(calendarSourceGrids(child.tester)) != 1 || child.didClose {
		t.Fatal("the standalone calendar trigger did not mount one open calendar")
	}
	native.Set(false)
	r.Frame()
	if !child.didClose {
		t.Fatal("switching popup themes retained the old calendar window")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Open Calendar")
	styled := backend.surfaces[len(backend.surfaces)-1]
	if styled == child || len(calendarSourceGrids(styled.tester)) != 1 {
		t.Fatal("the calendar could not reopen in the styled route")
	}
}
