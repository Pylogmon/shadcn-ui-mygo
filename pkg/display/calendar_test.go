package display

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func civil(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func TestCalendarLocalWeekNumberAndCustomDayGeometry(t *testing.T) {
	date := ui.NewSignal(civil(2026, time.January, 12))
	cellSize, firstWeekDate := ui.NewSignal(float32(40)), ui.NewSignal(1)
	p := CalendarProps{Locale: "en-US", CellSizeSource: cellSize.Get, WeekNumbers: true, FirstWeekContainsDateSource: firstWeekDate.Get,
		DayDescription: func(day CalendarDay) string {
			if day.Date.Day() == 12 {
				return "Nightly rate $100"
			}
			return ""
		}}
	r := displayTester(func() { CalendarWith(date, p) })
	firstWeek := func() string {
		t.Helper()
		for _, entry := range r.AccessAll() {
			if entry.Role == ui.RoleRowHeader {
				return entry.Name
			}
		}
		t.Fatal("missing native week number")
		return ""
	}
	if first := firstWeek(); first != "1" {
		t.Fatalf("year-crossing first row = %q, want local week 1", first)
	}
	cell, ok := r.AccessByRole(ui.RoleCell, "January 12, 2026")
	if !ok || cell.Bounds.W != 40 || cell.Bounds.H != 40 || cell.Description != "Nightly rate $100" || !cell.Selected {
		t.Fatalf("custom size/description didn't reach a native date cell: %+v", cell)
	}
	firstWeekDate.Set(0)
	cellSize.Set(float32(math.Inf(1)))
	r.Frame()
	if first := firstWeek(); first != "52" {
		t.Fatalf("legacy ISO first row = %q, want week 52", first)
	}
	if cell, ok := r.AccessByRole(ui.RoleCell, "January 12, 2026"); !ok || cell.Bounds.W != 32 || cell.Bounds.H != 32 {
		t.Fatalf("nonfinite size did not use the default square: %+v", cell)
	}
}

func TestCalendarRangeSelectionConstraintsAndDisabledInterior(t *testing.T) {
	var value *ui.Signal[DateRange] = ui.NewSignal(*new(DateRange))
	p := CalendarProps{DefaultMonth: civil(2026, 11, 1), Min: 2, Max: 5, ExcludeDisabled: true, Disabled: func(d time.Time) bool { return d.Day() == 12 }}
	changed := 0
	tt := displayTester(func() {
		CalendarRange(value, p).OnChange(func() {
			changed++
		})
	})
	clickAccessible(t, tt, ui.RoleButton, "November 9, 2026")
	if !sameDate(value.Get().From, civil(2026, 11, 9)) || !value.Get().To.IsZero() {
		t.Fatal(value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 10, 2026")
	if !value.Get().To.IsZero() || changed != 1 {
		t.Fatalf("minimum nights accepted: %v changes=%d", value.Get(), changed)
	}
	clickAccessible(t, tt, ui.RoleButton, "November 15, 2026")
	if !value.Get().To.IsZero() || changed != 1 {
		t.Fatalf("maximum nights accepted: %v changes=%d", value.Get(), changed)
	}
	clickAccessible(t, tt, ui.RoleButton, "November 13, 2026")
	if !sameDate(value.Get().From, civil(2026, 11, 13)) || !value.Get().To.IsZero() {
		t.Fatalf("disabled interior did not restart: %v", value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 16, 2026")
	if !sameDate(value.Get().From, civil(2026, 11, 13)) || !sameDate(value.Get().To, civil(2026, 11, 16)) {
		t.Fatal(value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 8, 2026")
	clickAccessible(t, tt, ui.RoleButton, "November 5, 2026")
	if !sameDate(value.Get().From, civil(2026, 11, 5)) || !sameDate(value.Get().To, civil(2026, 11, 8)) {
		t.Fatalf("reverse endpoint selection: %v", value.Get())
	}
}

func TestCalendarMultipleNativeSelectionAndLimits(t *testing.T) {
	values := testSignalValue([]time.Time{civil(2026, 11, 9)})
	original := values.Get()
	tt := displayTester(func() { CalendarMultiple(values, CalendarProps{Min: 1, Max: 2}) })
	clickAccessible(t, tt, ui.RoleButton, "November 10, 2026")
	if len(values.Get()) != 2 || len(original) != 1 {
		t.Fatalf("selection=%v original=%v", values.Get(), original)
	}
	clickAccessible(t, tt, ui.RoleButton, "November 11, 2026")
	if len(values.Get()) != 2 {
		t.Fatalf("maximum ignored: %v", values.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 9, 2026")
	if len(values.Get()) != 1 || values.Get()[0].Day() != 10 {
		t.Fatal(values.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 10, 2026")
	if len(values.Get()) != 1 {
		t.Fatalf("minimum ignored: %v", values.Get())
	}
	item, _ := tt.AccessByRole(ui.RoleButton, "November 10, 2026")
	if !item.Checked {
		t.Fatalf("selected day not exposed: %+v", item)
	}
	cell, ok := tt.AccessByRole(ui.RoleCell, "November 10, 2026")
	if !ok || !cell.Selected {
		t.Fatalf("grid selection not exposed on day cell: %+v", cell)
	}
}

func TestCalendarBrowseKeyboardSkipsDisabledAndCommits(t *testing.T) {
	value := ui.NewSignal(civil(2026, 11, 9))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Browse: true, AutoFocus: true, Disabled: func(d time.Time) bool { return d.Day() == 10 }})
	})
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if value.Get().Day() != 9 {
		t.Fatalf("browse selected early: %v", value.Get())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value.Get().Day() != 11 {
		t.Fatalf("keyboard did not skip disabled date: %v", value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 10, 2026")
	if value.Get().Day() != 11 {
		t.Fatalf("disabled pointer selection: %v", value.Get())
	}
}

func TestCalendarMonthBoundaryKeyboardAndControlledMonth(t *testing.T) {
	value := ui.NewSignal(time.Date(2028, 1, 31, 14, 35, 10, 123, time.UTC))
	month := ui.NewSignal(civil(2028, 1, 1))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Month: month, AutoFocus: true, MinDate: civil(2028, 1, 1), MaxDate: civil(2028, 2, 29), Required: true})
	})
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	if value.Get().Month() != time.February || value.Get().Day() != 29 || value.Get().Hour() != 14 || value.Get().Nanosecond() != 123 || month.Get().Month() != time.February {
		t.Fatalf("month move normalized incorrectly: date=%v month=%v", value.Get(), month.Get())
	}
	tt.Key(0, ui.KeyPageDown)
	tt.Frame()
	if value.Get().Month() != time.February {
		t.Fatalf("navigation exceeded bounds: %v", value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	if month.Get().Month() != time.February {
		t.Fatalf("button exceeded bounds: %v", month.Get())
	}
}

func TestCalendarLocationPreservesWallClockAndCivilDSTNights(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	value := ui.NewSignal(time.Date(2026, 3, 6, 23, 35, 10, 123, time.UTC))
	tt := displayTester(func() { CalendarWith(value, CalendarProps{Location: loc, Required: true}) })
	clickAccessible(t, tt, ui.RoleButton, "March 10, 2026")
	if value.Get().Day() != 10 || value.Get().Hour() != 18 || value.Get().Minute() != 35 || value.Get().Location() != loc || value.Get().Nanosecond() != 123 {
		t.Fatalf("timezone/wall clock changed: %v", value.Get())
	}
	if n := calendarDaysBetween(time.Date(2026, 3, 7, 0, 0, 0, 0, loc), time.Date(2026, 3, 9, 0, 0, 0, 0, loc)); n != 2 {
		t.Fatalf("DST nights=%d", n)
	}
}

func TestDateRangePickerWaitsForSecondEndpointAndRestoresFocus(t *testing.T) {
	value := ui.NewSignal(DateRange{})
	changed := 0
	tt := displayTester(func() {
		DateRangePicker(value, DatePickerProps{Label: "Trip dates", Calendar: CalendarProps{DefaultMonth: civil(2026, 11, 1)}}).OnChange(func() {
			changed++
		})
	})
	displayClick(t, tt, "Pick a date range")
	clickAccessible(t, tt, ui.RoleButton, "November 9, 2026")
	if !tt.HasText("November 2026") || value.Get().From.Day() != 9 || !value.Get().To.IsZero() {
		t.Fatalf("first endpoint prematurely closed: %v", value.Get())
	}
	clickAccessible(t, tt, ui.RoleButton, "November 12, 2026")
	if tt.HasText("November 2026") || value.Get().To.Day() != 12 || changed != 2 {
		t.Fatalf("range did not commit/close: %v changes=%d", value.Get(), changed)
	}
	if !tt.Focused("Trip dates") {
		t.Fatal("range picker did not return focus to trigger")
	}
}

func TestCalendarRequiredSingleAndHiddenDates(t *testing.T) {
	value := ui.NewSignal(civil(2026, 11, 9))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Required: true, Hidden: func(d time.Time) bool { return d.Day() == 12 }})
	})
	clickAccessible(t, tt, ui.RoleButton, "November 9, 2026")
	if value.Get().IsZero() {
		t.Fatal("required selection cleared")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "November 12, 2026"); ok {
		t.Fatal("hidden date remains accessible")
	}
}

func TestCalendarMultipleMonthsRespectNavigationBounds(t *testing.T) {
	value := ui.NewSignal(DateRange{})
	month := ui.NewSignal(civil(2026, 12, 1))
	tt := displayTester(func() {
		CalendarRange(value, CalendarProps{Month: month, StartMonth: civil(2026, 11, 1), EndMonth: civil(2026, 12, 1), NumberOfMonths: 2})
	})
	if !tt.HasText("November 2026") || !tt.HasText("December 2026") || tt.HasText("January 2027") {
		t.Fatalf("bounded visible months=%v", tt.Texts())
	}
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	if tt.HasText("January 2027") {
		t.Fatal("last-month navigation escaped range")
	}
	clickAccessible(t, tt, ui.RoleButton, "Previous month")
	if tt.HasText("October 2026") {
		t.Fatal("first-month navigation escaped range")
	}
	if writes := tt.OwnedWrites(); len(writes) != 0 {
		t.Errorf("calendar wrote signals while initializing its cursor: %v", writes)
	}
}

func TestCalendarDropdownCaptionDoesNotSelectDates(t *testing.T) {
	value := ui.NewSignal(civil(2026, 11, 9))
	month := ui.NewSignal(civil(2026, 11, 1))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Month: month, StartMonth: civil(2025, 1, 1), EndMonth: civil(2027, 12, 1), Caption: CalendarCaptionDropdown})
	})
	for _, label := range []string{"Month", "Year"} {
		trigger, ok := tt.AccessByRole(ui.RoleComboBox, label)
		if !ok || trigger.HasPopup != ui.PopupListBox || trigger.AutoComplete != ui.AutoCompleteNone {
			t.Fatalf("caption is not a no-editor combobox/listbox trigger: %q %+v", label, trigger)
		}
	}
	clickAccessible(t, tt, ui.RoleComboBox, "Month")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if month.Get().Month() != time.December || value.Get().Month() != time.November {
		t.Fatalf("month dropdown changed selection/wrong month: date=%v month=%v", value.Get(), month.Get())
	}
	clickAccessible(t, tt, ui.RoleComboBox, "Year")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if month.Get().Year() != 2025 || value.Get().Year() != 2026 {
		t.Fatalf("year dropdown changed selection/wrong year: date=%v month=%v", value.Get(), month.Get())
	}
}

func TestDatePickerPresetsAndTimeUseNativeControls(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	value := ui.NewSignal(time.Date(2026, 11, 9, 14, 35, 10, 123, loc))
	changed := 0
	tt := displayTester(func() {
		DatePicker(value, DatePickerProps{Label: "Schedule", Format: "2006/01/02", ShowTime: true, Presets: []DatePreset{{Label: "Tomorrow", Date: civil(2026, 11, 10)}}}).OnChange(func() {
			changed++
		})
	})
	displayClick(t, tt, "2026/11/09")
	displayClick(t, tt, "Tomorrow")
	if value.Get().Day() != 10 || value.Get().Hour() != 14 || value.Get().Location() != loc || changed != 1 {
		t.Fatalf("preset value=%v changes=%d", value.Get(), changed)
	}
	clickAccessible(t, tt, ui.RoleStepper, "Time hours")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if value.Get().Day() != 10 || value.Get().Hour() != 15 || value.Get().Minute() != 35 || value.Get().Nanosecond() != 123 || changed != 2 {
		t.Fatalf("time editor changed civil date/clock: %v changes=%d", value.Get(), changed)
	}
}

func TestDateRangePresetRejectsDisabledInterior(t *testing.T) {
	value := ui.NewSignal(DateRange{})
	tt := displayTester(func() {
		DateRangePicker(value, DatePickerProps{Calendar: CalendarProps{DefaultMonth: civil(2026, 11, 1), ExcludeDisabled: true, Disabled: func(d time.Time) bool { return d.Day() == 10 }}, RangePresets: []DateRangePreset{{Label: "Unavailable trip", Range: DateRange{From: civil(2026, 11, 9), To: civil(2026, 11, 12)}}, {Label: "Weekend", Range: DateRange{From: civil(2026, 11, 14), To: civil(2026, 11, 16)}}}})
	})
	displayClick(t, tt, "Pick a date range")
	clickAccessible(t, tt, ui.RoleButton, "Unavailable trip")
	if !value.Get().From.IsZero() {
		t.Fatal(value.Get())
	}
	displayClick(t, tt, "Weekend")
	if value.Get().From.Day() != 14 || value.Get().To.Day() != 16 {
		t.Fatalf("valid range preset=%v", value.Get())
	}
}

func TestCalendarRTLAndYearKeyboardNavigation(t *testing.T) {
	value := ui.NewSignal(civil(2028, 2, 29))
	tt := displayTester(func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() { CalendarWith(value, CalendarProps{Required: true, AutoFocus: true}) })
	})
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if value.Get().Day() != 28 {
		t.Fatalf("RTL right did not move to previous civil day: %v", value.Get())
	}
	tt.Key(ui.Shift, ui.KeyPageDown)
	tt.Frame()
	if value.Get().Year() != 2029 || value.Get().Month() != time.February || value.Get().Day() != 28 {
		t.Fatalf("year keyboard navigation: %v", value.Get())
	}
}

func TestCalendarPagedAndDisabledNavigation(t *testing.T) {
	value := ui.NewSignal(DateRange{})
	month := ui.NewSignal(civil(2026, 11, 1))
	disabled := ui.NewSignal(false)
	tt := displayTester(func() {
		CalendarRange(value, CalendarProps{Month: month, NumberOfMonths: 2, PagedNavigation: true, DisableNavigationSource: disabled.Get, AutoFocus: true})
	})
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	if month.Get().Year() != 2027 || month.Get().Month() != time.January {
		t.Fatalf("paged navigation advanced wrong number of months: %v", month.Get())
	}
	disabled.Set(true)
	tt.Frame()
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	if month.Get().Month() != time.January {
		t.Fatal("disabled navigation changed month")
	}
}

func TestDateRangeTimeControlsAndDateChangesPreserveEndpointClocks(t *testing.T) {
	value := ui.NewSignal(DateRange{From: time.Date(2026, 11, 9, 14, 35, 10, 123, time.UTC), To: time.Date(2026, 11, 12, 18, 50, 20, 456, time.UTC)})
	tt := displayTester(func() { DateRangePicker(value, DatePickerProps{Label: "Travel", ShowTime: true}) })
	clickAccessible(t, tt, ui.RoleStepper, "End time minutes")
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if value.Get().To.Day() != 12 || value.Get().To.Minute() != 51 {
		t.Fatalf("end time edit=%v", value.Get().To)
	}
	displayClick(t, tt, "Nov 9, 2026 – Nov 12, 2026")
	clickAccessible(t, tt, ui.RoleButton, "November 15, 2026")
	clickAccessible(t, tt, ui.RoleButton, "November 20, 2026")
	if value.Get().From.Day() != 15 || value.Get().From.Hour() != 14 || value.Get().From.Minute() != 35 || value.Get().From.Nanosecond() != 123 || value.Get().To.Day() != 20 || value.Get().To.Hour() != 18 || value.Get().To.Minute() != 51 || value.Get().To.Nanosecond() != 456 {
		t.Fatalf("endpoint clocks lost on date change: %v %v", value.Get().From, value.Get().To)
	}
}
