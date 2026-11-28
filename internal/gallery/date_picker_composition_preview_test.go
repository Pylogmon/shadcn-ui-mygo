package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func datePickerSourceTester(p *datePickerCompositionPreviewState, backend *sourcePopupBackend, native *bool, width int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func(c *ui.Context) {
		palette := theme.Preset("blue", dark)
		host.BeginFrame()
		defer host.EndFrame()
		theme.Scope(c, palette).Fill().Background(palette.Background).TextColor(palette.Foreground).Children(func() {
			ui.Scroll(c).Fill().Children(func() { p.view(c, host, *native) })
		})
	}, width, 730, ui.TesterOptions{Dark: dark, Preferences: ui.Preferences{ReduceMotion: true}})
}

func TestCreatorDatePickerSourceButtonRecipes(t *testing.T) {
	var p datePickerCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := true
	r := datePickerSourceTester(&p, backend, &native, 685, false)
	choose := func(value string) { chooseRouteComposition(t, r, "Date Picker configuration", value) }
	trigger := func(label string) *sourcePopupSurface {
		t.Helper()
		count := len(backend.surfaces)
		clickRouteComposition(t, r, ui.RoleButton, label)
		if len(backend.surfaces) != count+1 {
			t.Fatalf("no detached calendar for %s", label)
		}
		return backend.surfaces[count]
	}
	selectDay := func(s *sourcePopupSurface, locale string, day time.Time) {
		t.Helper()
		clickRouteComposition(t, s.tester, ui.RoleButton, calendarTestLabel(locale, day))
		r.Frame()
	}
	if len(datePickerCompositionRecipes) != 9 {
		t.Fatal("the pinned guide has eight previews and inline usage")
	}
	for _, recipe := range datePickerCompositionRecipes {
		choose(recipe.Label)
		if p.recipe != recipe.Value || p.drafts[recipe.Value] == nil {
			t.Fatalf("%q did not mount its own draft", recipe.Label)
		}
	}
	for _, example := range []struct{ recipe, key, anchor string }{
		{"Date Picker demo (docs)", "demo", "Pick a date"},
		{"Date Picker usage (docs)", "usage", "Pick a date"},
		{"Basic Date Picker (docs)", "basic", "Date"},
	} {
		choose(example.recipe)
		surface := trigger(example.anchor)
		now := surface.tester.Now().In(time.Local)
		choice := time.Date(now.Year(), now.Month(), 10, 0, 0, 0, 0, now.Location())
		caption := choice.Format("January 2th, 2006")
		selectDay(surface, "en-US", choice)
		if surface.didClose || !p.drafts[example.key].date.Equal(choice) || !r.HasText(caption) {
			t.Fatalf("%q did not reflect %q while keeping its popup open: date %v, closed %t, text %v", example.recipe, caption, p.drafts[example.key].date, surface.didClose, r.Texts())
		}
		surface.Close()
		r.Frame()
		if example.key == "basic" {
			caption = example.anchor
		}
		if routeCompositionAccess(t, r, ui.RoleButton, caption).Expanded {
			t.Fatalf("%q did not reconcile native dismissal in the parent", example.recipe)
		}
	}

	choose("Range Date Picker (docs)")
	surface := trigger("Date Picker Range")
	grids := calendarSourceGrids(surface.tester)
	if len(grids) != 2 || grids[0].Bounds.Y != grids[1].Bounds.Y {
		t.Fatalf("wide range picker must show two horizontal months: %+v", grids)
	}
	dates := &p.drafts["range"].dates
	initial := *dates
	from, to := initial.From.AddDate(0, 0, -4), initial.From.AddDate(0, 0, 9)
	selectDay(surface, "en-US", from)
	if surface.didClose || !dates.From.Equal(from) || !dates.To.Equal(initial.To) || !r.HasText(from.Format("Jan 02, 2006")+" – "+initial.To.Format("Jan 02, 2006")) {
		t.Fatalf("range did not move just the first endpoint: %+v", dates)
	}
	selectDay(surface, "en-US", to)
	if surface.didClose || !dates.From.Equal(from) || !dates.To.Equal(to) {
		t.Fatalf("range did not move just the second endpoint: %+v", dates)
	}
	selectDay(surface, "en-US", to)
	if !dates.From.Equal(to) || !dates.To.Equal(to) {
		t.Fatalf("clicking the endpoint should narrow selection to one day: %+v", dates)
	}
	selectDay(surface, "en-US", to)
	if !dates.From.IsZero() || !dates.To.IsZero() || !r.HasText("Pick a date") || surface.didClose {
		t.Fatalf("clicking the only selected day should clear the range: %+v", dates)
	}
	selectDay(surface, "en-US", from)
	selectDay(surface, "en-US", to)
	r.SetSize(252, 730)
	grids = calendarSourceGrids(surface.tester)
	if len(grids) != 2 || grids[0].Bounds.Y == grids[1].Bounds.Y {
		t.Fatalf("narrow range picker kept horizontal months: %+v", grids)
	}
	popupCompositionSnapshot(t, surface.tester, "date-picker-range-vertical")

	choose("Birthday Date Picker (docs)")
	if !surface.didClose {
		t.Fatal("leaving the range recipe retained its detached calendar")
	}
	surface = trigger("Date of birth")
	chooseRouteComposition(t, surface.tester, "Month", "January")
	choice := time.Date(surface.tester.Now().In(time.Local).Year(), time.January, 13, 0, 0, 0, 0, time.Local)
	selectDay(surface, "en-US", choice)
	if !surface.didClose || !r.Focused("Date of birth") || !p.drafts["dob"].date.Equal(choice) {
		t.Fatal("birthday picker did not close and restore focus after choosing a day")
	}

	choose("Date and Time Picker (docs)")
	clickRouteComposition(t, r, ui.RoleTextField, "Time seconds")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("37")
	r.Key(0, ui.KeyEnter)
	surface = trigger("Date")
	now := surface.tester.Now().In(time.Local)
	choice = time.Date(now.Year(), now.Month(), 14, 0, 0, 0, 0, now.Location())
	selectDay(surface, "en-US", choice)
	timed := p.drafts["time"]
	if !surface.didClose || !r.Focused("Date") || !timed.date.Equal(choice) || timed.clock.Hour() != 10 || timed.clock.Minute() != 30 || timed.seconds != 37 {
		t.Fatalf("choosing a day changed the independent time editor: %+v", timed)
	}
	popupCompositionSnapshot(t, r, "date-picker-time-narrow")
}

func TestCreatorDatePickerSourceEditableAndRTL(t *testing.T) {
	var p datePickerCompositionPreviewState
	backend := &sourcePopupBackend{}
	native := true
	r := datePickerSourceTester(&p, backend, &native, 430, true)
	choose := func(value string) { chooseRouteComposition(t, r, "Date Picker configuration", value) }
	edit := func(label, text string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleTextField, label)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(text)
		r.Frame()
	}
	choose("Editable Date Picker (docs)")
	initial := p.drafts["input"]
	if initial.input.Text != "June 01, 2025" {
		t.Fatalf("fixed editable date started at %q", initial.input.Text)
	}
	edit("Subscription Date", "2025-09-21")
	edit("Subscription Date", "an unfinished date")
	if !routeCompositionAccess(t, r, ui.RoleTextField, "Subscription Date").Invalid || initial.date.Day() != 21 || initial.date.Month() != time.September {
		t.Fatal("invalid raw draft overwrote the last good date or missed native invalid semantics")
	}
	r.Key(0, ui.KeyDown)
	r.Frame()
	surface := backend.surfaces[0]
	if surface.spec.Gap != 10 || surface.spec.Placement != mygo.PlacementBottomEnd || !routeCompositionAccess(t, surface.tester, ui.RoleButton, "September 21, 2025").Checked {
		t.Fatal("keyboard did not open the independently positioned September calendar")
	}
	surface.tester.Key(0, ui.KeyEnd)
	if !routeCompositionAccess(t, surface.tester, ui.RoleCell, "September 27, 2025").Focused {
		t.Fatal("End did not focus the last day of the week in the editable date example")
	}
	clickRouteComposition(t, surface.tester, ui.RoleButton, "September 25, 2025")
	r.Frame()
	if initial.input.Text != "September 25, 2025" || initial.input.Error != "" || !surface.didClose || !r.Focused("Select date") {
		t.Fatalf("selection did not rewrite and close the editable draft: %+v", initial.input)
	}

	choose("Natural Language Date Picker (docs)")
	calendar := p.drafts["natural"]
	if calendar.input.Text != "In 2 days" {
		t.Fatalf("relative draft initialized as %q", calendar.input.Text)
	}
	edit("Schedule Date", "next week")
	future := r.Now().In(time.Local).AddDate(0, 0, 7)
	if calendar.date.YearDay() != future.YearDay() || calendar.date.Year() != future.Year() || !r.HasText("Your post will be published on "+future.Format("January 02, 2006")+".") {
		t.Fatalf("relative date status did not use the parent clock: %v / %v", calendar.date, future)
	}
	phrase := "Publish on July 16, 2028 at 6:45pm UTC"
	edit("Schedule Date", phrase)
	future = time.Date(2028, time.July, 16, 18, 45, 0, 0, time.UTC).In(time.Local)
	if !calendar.date.Equal(future) || calendar.input.Error != "" || !r.HasText("Your post will be published on "+future.Format("January 02, 2006")+".") {
		t.Fatalf("date and explicit time zone did not reach the native preview: %v / %v", calendar.date, calendar.input.Error)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Select date")
	surface = backend.surfaces[len(backend.surfaces)-1]
	if surface.spec.Gap != 8 || !routeCompositionAccess(t, surface.tester, ui.RoleButton, calendarTestLabel("en-US", future)).Checked {
		t.Fatal("natural-language picker did not open on the parsed date with the source offset")
	}
	popupCompositionSnapshot(t, r, "date-picker-natural-dark")
	surface.Close()
	r.Frame()
	if calendar.input.Open || calendar.input.Text != phrase || !r.Focused("Select date") || initial.input.Text != "September 25, 2025" {
		t.Fatal("native dismissal or switching recipes changed an independent date draft")
	}

	choose("Translated Date Picker")
	clickRouteComposition(t, r, ui.RoleButton, "اختر تاريخًا")
	surface = backend.surfaces[len(backend.surfaces)-1]
	prev := routeCompositionAccess(t, surface.tester, ui.RoleButton, "الشهر السابق")
	next := routeCompositionAccess(t, surface.tester, ui.RoleButton, "الشهر التالي")
	if prev.Bounds.X <= next.Bounds.X || surface.spec.Placement != mygo.PlacementBottomEnd || !surface.spec.SystemPopover {
		t.Fatal("Arabic calendar navigation or its physical anchoring did not mirror")
	}
	now := surface.tester.Now().In(time.Local)
	choice := time.Date(now.Year(), now.Month(), 17, 0, 0, 0, 0, now.Location())
	clickRouteComposition(t, surface.tester, ui.RoleButton, calendarTestLabel("ar-SA", choice))
	r.Frame()
	if !p.drafts["rtl"].date.Equal(choice) || !r.HasText(calendarTestLabel("ar-SA", choice)) {
		t.Fatal("Arabic date selection was not reflected on the trigger")
	}
	popupCompositionSnapshot(t, surface.tester, "date-picker-arabic")
	chooseRouteComposition(t, r, "Date Picker language", "עברית")
	if !r.HasText(calendarTestLabel("he-IL", choice)) {
		t.Fatal("Hebrew switch lost selected date")
	}
	native = false
	r.Frame()
	if !surface.didClose {
		t.Fatal("switching popup style retained the native window")
	}
	clickRouteComposition(t, r, ui.RoleButton, calendarTestLabel("he-IL", choice))
	surface = backend.surfaces[len(backend.surfaces)-1]
	if surface.spec.SystemPopover || !routeCompositionAccess(t, surface.tester, ui.RoleButton, calendarTestLabel("he-IL", choice)).Checked {
		t.Fatal("styled popup did not retain the same translated civil date")
	}
}
