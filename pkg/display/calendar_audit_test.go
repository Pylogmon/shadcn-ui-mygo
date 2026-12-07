package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCalendarAutomaticNavigationDoesNotClearCurrentDate(t *testing.T) {
	value := ui.NewSignal(civil(2026, time.November, 1))
	changes := 0
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{AutoFocus: true}).OnChange(func() {
			changes++
		})
	})
	tt.Key(0, ui.KeyHome)
	if !sameDate(value.Get(), civil(2026, time.November, 1)) || changes != 0 {
		t.Fatalf("no-op Home toggled selection: %v changes=%d", value.Get(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if !value.Get().IsZero() || changes != 1 {
		t.Fatalf("explicit activation must still permit clearing: %v changes=%d", value.Get(), changes)
	}
}

func TestCalendarDisabledNavigationCannotSkipIntoNextMonth(t *testing.T) {
	value := ui.NewSignal(civil(2026, time.November, 29))
	month := ui.NewSignal(civil(2026, time.November, 1))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Month: month, AutoFocus: true, Required: true, DisableNavigation: true, Disabled: func(d time.Time) bool { return d.Day() == 30 }})
	})
	tt.Key(0, ui.KeyRight)
	if value.Get().Month() != time.November || value.Get().Day() != 29 || month.Get().Month() != time.November {
		t.Fatalf("disabled-day skipping escaped view: date=%v month=%v", value.Get(), month.Get())
	}
}

func TestCalendarKeyboardClampsToAvailableDates(t *testing.T) {
	feb := func(day int) time.Time { return civil(2028, time.February, day) }
	for _, tc := range []struct {
		name        string
		start, want time.Time
		key         ui.Key
		mod         ui.Modifiers
		props       CalendarProps
	}{
		{name: "last allowed date", start: feb(24), want: feb(26), key: ui.KeyDown, props: CalendarProps{MaxDate: feb(26)}},
		{name: "disabled upper bound", start: feb(24), want: feb(24), key: ui.KeyDown, props: CalendarProps{MaxDate: feb(26), Disabled: func(d time.Time) bool { return d == feb(26) }}},
		{name: "first allowed date", start: feb(6), want: feb(3), key: ui.KeyPageUp, mod: ui.Shift, props: CalendarProps{MinDate: feb(3)}},
		{name: "last visible date", start: feb(24), want: feb(29), key: ui.KeyDown, props: CalendarProps{DisableNavigation: true}},
		{name: "month jump disabled", start: feb(24), want: feb(24), key: ui.KeyPageDown, props: CalendarProps{DisableNavigation: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.start)
			props := tc.props
			props.Browse, props.AutoFocus, props.Required = true, true, true
			r := displayTester(func() { CalendarWith(value, props) })
			r.Key(tc.mod, tc.key)
			r.Key(0, ui.KeyEnter)
			if value.Get() != tc.want {
				t.Fatalf("committed %v, want %v", value.Get(), tc.want)
			}
		})
	}
}

func TestCalendarCaptionNavigationMovesActiveCursorIntoVisibleMonth(t *testing.T) {
	value := ui.NewSignal(civil(2026, time.November, 9))
	month := ui.NewSignal(civil(2026, time.November, 1))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{Month: month, Browse: true, Required: true})
	})
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("December 2026") {
		t.Fatalf("Tab did not reach visible month grid: %+v", tt.AccessAll())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Get().Month() != time.December {
		t.Fatalf("December grid activated stale month cursor: %v", value.Get())
	}
}

func TestCalendarAppliesBatchedNavigationBeforeSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys []ui.InputEvent
		want time.Time
	}{
		{
			name: "page then confirm only once",
			keys: []ui.InputEvent{
				{Key: ui.KeyPageDown}, {Key: ui.KeyEnter}, {Key: ui.KeyEnter},
			},
			want: civil(2028, time.February, 29),
		},
		{
			name: "move across multiple months",
			keys: []ui.InputEvent{
				{Key: ui.KeyPageDown}, {Key: ui.KeyRight}, {Key: ui.KeySpace},
			},
			want: civil(2028, time.March, 1),
		},
		{
			name: "cancel before confirmation",
			keys: []ui.InputEvent{
				{Key: ui.KeyPageDown}, {Key: ui.KeyEscape}, {Key: ui.KeyEnter},
			},
			want: civil(2028, time.January, 31),
		},
		{
			name: "paging keeps the selection until confirmation",
			keys: []ui.InputEvent{{Key: ui.KeyPageDown}},
			want: civil(2028, time.January, 31),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := civil(2028, time.January, 31)
			value, month := ui.NewSignal(initial), ui.NewSignal(initial)
			changes := 0
			tt := displayTester(func() {
				root := CalendarWith(value, CalendarProps{Month: month, Browse: true, AutoFocus: true})
				root.OnChange(func() {
					changes++
				})
			})
			for i, event := range tc.keys {
				tt.KeyPress(event.Mods, event.Key)
				if i+1 == len(tc.keys) || tc.keys[i+1].Key != event.Key {
					tt.KeyRelease(event.Mods, event.Key)
				}
			}
			tt.Frame()
			wantChanges := 1
			if sameDate(tc.want, initial) {
				wantChanges = 0
			}
			if !sameDate(value.Get(), tc.want) || changes != wantChanges {
				t.Fatalf("selected=%v changes=%d, want %v and %d", value.Get(), changes, tc.want, wantChanges)
			}
			wantMonth := max(int(time.February), int(tc.want.Month()))
			if int(month.Get().Month()) != wantMonth {
				t.Fatalf("view should keep the last browsed month, got %v", month.Get())
			}
		})
	}
}

func TestCalendarShiftArrowsNavigateMonthsAndYears(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		value := ui.NewSignal(civil(2028, time.January, 31))
		direction := ui.LeftToRight
		forward := ui.KeyRight
		if rtl {
			direction, forward = ui.RightToLeft, ui.KeyLeft
		}
		tt := displayTester(func() {
			CalendarWith(value, CalendarProps{Direction: &direction, Browse: true, AutoFocus: true})
		})
		tt.Key(ui.Shift, forward)
		tt.Key(0, ui.KeyEnter)
		if !sameDate(value.Get(), civil(2028, time.February, 29)) {
			t.Fatalf("rtl=%t Shift+forward chose %v", rtl, value.Get())
		}
		tt.Key(ui.Shift, ui.KeyDown)
		tt.Key(0, ui.KeySpace)
		if !sameDate(value.Get(), civil(2029, time.February, 28)) {
			t.Fatalf("rtl=%t Shift+Down chose %v", rtl, value.Get())
		}
	}
}

func TestCalendarRangeCanCompleteBothEndpointsInOneInputBatch(t *testing.T) {
	start := civil(2028, time.January, 1)
	month := ui.NewSignal(start)
	var value *ui.Signal[DateRange] = ui.NewSignal(*new(DateRange))
	tt := displayTester(func() {
		CalendarRange(value, CalendarProps{Month: month, DefaultMonth: start, AutoFocus: true})
	})
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyPageDown)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()
	if !sameDate(value.Get().From, start) || !sameDate(value.Get().To, civil(2028, time.February, 1)) {
		t.Fatalf("extra confirmation replaced the complete range: %+v", value.Get())
	}
}

func TestCalendarCaptionCanMoveActiveGridToAnotherVisibleSlot(t *testing.T) {
	value := ui.NewSignal(civil(2026, time.November, 9))
	month := ui.NewSignal(civil(2026, time.November, 1))
	tt := displayTester(func() {
		CalendarWith(value, CalendarProps{
			Month: month, NumberOfMonths: 2, Caption: CalendarCaptionDropdownMonths,
		})
	})
	clickAccessible(t, tt, ui.RoleComboBox, "Month")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if month.Get().Month() != time.October || value.Get().Month() != time.November {
		t.Fatalf("caption changed the wrong month or selected a date: month=%v value=%v", month.Get(), value.Get())
	}
	for _, name := range []string{"October 2026", "November 2026"} {
		if _, ok := tt.AccessByRole(ui.RoleGrid, name); !ok {
			t.Fatalf("calendar lost %s after changing the caption", name)
		}
	}
}

func TestCalendarWeekBoundaryKeysFollowTheVisibleWeek(t *testing.T) {
	dec := func(day int) time.Time { return civil(2026, time.December, day) }
	sunday := time.Sunday
	rtl := ui.RightToLeft
	for _, tc := range []struct {
		name  string
		value time.Time
		key   ui.Key
		mods  ui.Modifiers
		props CalendarProps
		want  time.Time
	}{
		{name: "locale Monday crosses month", value: dec(1), key: ui.KeyHome, props: CalendarProps{Locale: "en-GB"}, want: civil(2026, time.November, 30)},
		{name: "explicit Sunday with RTL", value: dec(1), key: ui.KeyEnd, props: CalendarProps{Locale: "en-GB", Direction: &rtl, WeekStartsOn: &sunday}, want: dec(5)},
		{name: "Persian Saturday", value: civil(2025, time.June, 12), key: ui.KeyHome, props: CalendarProps{System: CalendarPersian}, want: civil(2025, time.June, 7)},
		{name: "Persian Friday with Shift", value: civil(2025, time.June, 12), key: ui.KeyEnd, mods: ui.Shift, props: CalendarProps{System: CalendarPersian}, want: civil(2025, time.June, 13)},
		{name: "disabled week start", value: dec(8), key: ui.KeyHome, props: CalendarProps{Locale: "en-GB", Disabled: func(day time.Time) bool { return day.Day() == 7 }}, want: dec(8)},
		{name: "hidden week end", value: dec(8), key: ui.KeyEnd, props: CalendarProps{Locale: "en-GB", Hidden: func(day time.Time) bool { return day.Day() == 13 }}, want: dec(8)},
		{name: "clamp to first allowed month", value: dec(2), key: ui.KeyHome, props: CalendarProps{Locale: "en-GB", StartMonth: dec(1)}, want: dec(1)},
		{name: "clamp to last allowed month", value: dec(30), key: ui.KeyEnd, props: CalendarProps{Locale: "en-GB", EndMonth: dec(1)}, want: dec(31)},
		{name: "stays inside disabled navigation", value: civil(2026, time.November, 30), key: ui.KeyEnd, props: CalendarProps{Locale: "en-GB", DisableNavigation: true}, want: civil(2026, time.November, 30)},
		{name: "other visible month remains reachable", value: civil(2026, time.November, 30), key: ui.KeyEnd, props: CalendarProps{Locale: "en-GB", DisableNavigation: true, NumberOfMonths: 2}, want: dec(6)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.value)
			props := tc.props
			props.WeekBoundaryKeys, props.Browse, props.AutoFocus, props.Required = true, true, true, true
			tt := displayTester(func() { CalendarWith(value, props) })
			tt.Key(tc.mods, tc.key)
			if value.Get() != tc.value {
				t.Fatalf("browsing changed selected date to %v", value.Get())
			}
			tt.Key(0, ui.KeyEnter)
			if value.Get() != tc.want {
				t.Fatalf("selected %v, want %v", value.Get(), tc.want)
			}
		})
	}
}

func TestDatePickerEmptyTimeCannotChooseForbiddenToday(t *testing.T) {
	var value *ui.Signal[time.Time] = ui.NewSignal(*new(time.Time))
	changes := 0
	tt := displayTester(func() {
		DatePicker(value, DatePickerProps{ShowTime: true, Calendar: CalendarProps{MinDate: civil(2100, time.January, 1)}}).OnChange(func() {
			changes++
		})
	})
	clickAccessible(t, tt, ui.RoleStepper, "Time hours")
	tt.Key(0, ui.KeyUp)
	if !value.Get().IsZero() || changes != 0 {
		t.Fatalf("time editor chose forbidden implicit date: %v changes=%d", value.Get(), changes)
	}
}

func TestDatePickerPresetsRespectHiddenDates(t *testing.T) {
	value := ui.NewSignal(civil(2026, time.November, 9))
	tt := displayTester(func() {
		DatePicker(value, DatePickerProps{Calendar: CalendarProps{Hidden: func(d time.Time) bool { return d.Day() == 12 }}, Presets: []DatePreset{{Label: "Hidden date", Date: civil(2026, time.November, 12)}}})
	})
	displayClick(t, tt, "Nov 9, 2026")
	clickAccessible(t, tt, ui.RoleButton, "Hidden date")
	if !sameDate(value.Get(), civil(2026, time.November, 9)) {
		t.Fatalf("preset bypassed hidden-day selection rule: %v", value.Get())
	}
}

func TestDateRangePresetsRespectHiddenEndpoints(t *testing.T) {
	var value *ui.Signal[DateRange] = ui.NewSignal(*new(DateRange))
	tt := displayTester(func() {
		DateRangePicker(value, DatePickerProps{Calendar: CalendarProps{DefaultMonth: civil(2026, time.November, 1), Hidden: func(d time.Time) bool { return d.Day() == 12 }}, RangePresets: []DateRangePreset{{Label: "Hidden endpoint", Range: DateRange{From: civil(2026, time.November, 9), To: civil(2026, time.November, 12)}}}})
	})
	displayClick(t, tt, "Pick a date range")
	clickAccessible(t, tt, ui.RoleButton, "Hidden endpoint")
	if !value.Get().From.IsZero() {
		t.Fatalf("range preset bypassed hidden endpoint: %v", value.Get())
	}
}

func TestDatePickerTimeChangesRespectMatchers(t *testing.T) {
	value := ui.NewSignal(time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC))
	changes := 0
	tt := displayTester(func() {
		DatePicker(value, DatePickerProps{ShowTime: true, Calendar: CalendarProps{Disabled: func(d time.Time) bool { return d.Hour() == 15 }}}).OnChange(func() {
			changes++
		})
	})
	clickAccessible(t, tt, ui.RoleStepper, "Time hours")
	tt.Key(0, ui.KeyUp)
	if value.Get().Hour() != 14 || changes != 0 {
		t.Fatalf("time change bypassed matcher: %v changes=%d", value.Get(), changes)
	}
}

func TestDateTimeControlsCannotCommitInvalidEndpoint(t *testing.T) {
	for _, kind := range []string{"min", "max", "hidden"} {
		t.Run(kind, func(t *testing.T) {
			value := ui.NewSignal(time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC))
			props := CalendarProps{}
			switch kind {
			case "min":
				props.MinDate = civil(2026, time.November, 10)
			case "max":
				props.MaxDate = civil(2026, time.November, 8)
			case "hidden":
				props.Hidden = func(d time.Time) bool { return d.Day() == 9 }
			}
			changes := 0
			tt := displayTester(func() {
				DatePicker(value, DatePickerProps{ShowTime: true, Calendar: props}).OnChange(func() {
					changes++
				})
			})
			clickAccessible(t, tt, ui.RoleStepper, "Time hours")
			tt.Key(0, ui.KeyUp)
			if value.Get().Hour() != 14 || changes != 0 {
				t.Fatalf("invalid %s endpoint committed: %v", kind, value.Get())
			}
		})
	}
	value := ui.NewSignal(DateRange{From: time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC), To: time.Date(2026, time.November, 9, 14, 30, 0, 0, time.UTC)})
	tt := displayTester(func() { DateRangePicker(value, DatePickerProps{ShowTime: true}) })
	clickAccessible(t, tt, ui.RoleStepper, "End time hours")
	tt.Key(0, ui.KeyDown)
	if value.Get().To.Before(value.Get().From) || value.Get().To.Hour() != 14 {
		t.Fatalf("time editor reversed range: %v to %v", value.Get().From, value.Get().To)
	}
}
