package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCalendarAutomaticNavigationDoesNotClearCurrentDate(t *testing.T) {
	value := civil(2026, time.November, 1)
	changes := 0
	tt := displayTester(func(c *ui.Context) {
		if CalendarWith(c, &value, CalendarProps{AutoFocus: true}).Changed() {
			changes++
		}
	})
	tt.Key(0, ui.KeyHome)
	if !sameDate(value, civil(2026, time.November, 1)) || changes != 0 {
		t.Fatalf("no-op Home toggled selection: %v changes=%d", value, changes)
	}
	tt.Key(0, ui.KeyEnter)
	if !value.IsZero() || changes != 1 {
		t.Fatalf("explicit activation must still permit clearing: %v changes=%d", value, changes)
	}
}

func TestCalendarDisabledNavigationCannotSkipIntoNextMonth(t *testing.T) {
	value := civil(2026, time.November, 29)
	month := civil(2026, time.November, 1)
	tt := displayTester(func(c *ui.Context) {
		CalendarWith(c, &value, CalendarProps{Month: &month, AutoFocus: true, Required: true, DisableNavigation: true, Disabled: func(d time.Time) bool { return d.Day() == 30 }})
	})
	tt.Key(0, ui.KeyRight)
	if value.Month() != time.November || value.Day() != 29 || month.Month() != time.November {
		t.Fatalf("disabled-day skipping escaped view: date=%v month=%v", value, month)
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
			value := tc.start
			props := tc.props
			props.Browse, props.AutoFocus, props.Required = true, true, true
			r := displayTester(func(c *ui.Context) { CalendarWith(c, &value, props) })
			r.Key(tc.mod, tc.key)
			r.Key(0, ui.KeyEnter)
			if value != tc.want {
				t.Fatalf("committed %v, want %v", value, tc.want)
			}
		})
	}
}

func TestCalendarCaptionNavigationMovesActiveCursorIntoVisibleMonth(t *testing.T) {
	value := civil(2026, time.November, 9)
	month := civil(2026, time.November, 1)
	tt := displayTester(func(c *ui.Context) {
		CalendarWith(c, &value, CalendarProps{Month: &month, Browse: true, Required: true})
	})
	clickAccessible(t, tt, ui.RoleButton, "Next month")
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("December 2026") {
		t.Fatalf("Tab did not reach visible month grid: %+v", tt.AccessAll())
	}
	tt.Key(0, ui.KeyEnter)
	if value.Month() != time.December {
		t.Fatalf("December grid activated stale month cursor: %v", value)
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
			name: "held Enter does not select",
			keys: []ui.InputEvent{
				{Key: ui.KeyPageDown}, {Key: ui.KeyEnter, Repeat: true},
			},
			want: civil(2028, time.January, 31),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := civil(2028, time.January, 31)
			value, month := initial, initial
			var state *calendarState
			changes := 0
			tt := displayTester(func(c *ui.Context) {
				root := CalendarWith(c, &value, CalendarProps{Month: &month, Browse: true, AutoFocus: true})
				state = ui.Local(root, "calendar", func() calendarState { return calendarState{} })
				if root.Changed() {
					changes++
				}
			})
			origin := month
			for _, event := range tc.keys {
				event.Kind = ui.InputKeyDown
				state.observeGridInput(event)
				state.gridInput(&state.activeGrid, origin, false, false, event)
			}
			tt.Frame()
			wantChanges := 1
			if sameDate(tc.want, initial) {
				wantChanges = 0
			}
			if !sameDate(value, tc.want) || changes != wantChanges {
				t.Fatalf("selected=%v changes=%d, want %v and %d", value, changes, tc.want, wantChanges)
			}
			wantMonth := max(int(time.February), int(tc.want.Month()))
			if int(month.Month()) != wantMonth {
				t.Fatalf("view should keep the last browsed month, got %v", month)
			}
		})
	}
}

func TestCalendarShiftArrowsNavigateMonthsAndYears(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		value := civil(2028, time.January, 31)
		direction := ui.LeftToRight
		forward := ui.KeyRight
		if rtl {
			direction, forward = ui.RightToLeft, ui.KeyLeft
		}
		tt := displayTester(func(c *ui.Context) {
			CalendarWith(c, &value, CalendarProps{Direction: &direction, Browse: true, AutoFocus: true})
		})
		tt.Key(ui.Shift, forward)
		tt.Key(0, ui.KeyEnter)
		if !sameDate(value, civil(2028, time.February, 29)) {
			t.Fatalf("rtl=%t Shift+forward chose %v", rtl, value)
		}
		tt.Key(ui.Shift, ui.KeyDown)
		tt.Key(0, ui.KeySpace)
		if !sameDate(value, civil(2029, time.February, 28)) {
			t.Fatalf("rtl=%t Shift+Down chose %v", rtl, value)
		}
	}
}

func TestCalendarRangeCanCompleteBothEndpointsInOneInputBatch(t *testing.T) {
	start := civil(2028, time.January, 1)
	month := start
	var value DateRange
	var state *calendarState
	tt := displayTester(func(c *ui.Context) {
		root := CalendarRange(c, &value, CalendarProps{Month: &month, DefaultMonth: start, AutoFocus: true})
		state = ui.Local(root, "calendar", func() calendarState { return calendarState{} })
	})
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyPageDown, ui.KeyEnter, ui.KeyEnter} {
		state.gridInput(&state.activeGrid, start, false, false, ui.InputEvent{Kind: ui.InputKeyDown, Key: key})
	}
	tt.Frame()
	if !sameDate(value.From, start) || !sameDate(value.To, civil(2028, time.February, 1)) {
		t.Fatalf("extra confirmation replaced the complete range: %+v", value)
	}
}

func TestCalendarCaptionCanMoveActiveGridToAnotherVisibleSlot(t *testing.T) {
	value := civil(2026, time.November, 9)
	month := civil(2026, time.November, 1)
	tt := displayTester(func(c *ui.Context) {
		CalendarWith(c, &value, CalendarProps{
			Month: &month, NumberOfMonths: 2, Caption: CalendarCaptionDropdownMonths,
		})
	})
	clickAccessible(t, tt, ui.RoleComboBox, "Month")
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if month.Month() != time.October || value.Month() != time.November {
		t.Fatalf("caption changed the wrong month or selected a date: month=%v value=%v", month, value)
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
			value := tc.value
			props := tc.props
			props.WeekBoundaryKeys, props.Browse, props.AutoFocus, props.Required = true, true, true, true
			tt := displayTester(func(c *ui.Context) { CalendarWith(c, &value, props) })
			tt.Key(tc.mods, tc.key)
			if value != tc.value {
				t.Fatalf("browsing changed selected date to %v", value)
			}
			tt.Key(0, ui.KeyEnter)
			if value != tc.want {
				t.Fatalf("selected %v, want %v", value, tc.want)
			}
		})
	}
}

func TestDatePickerEmptyTimeCannotChooseForbiddenToday(t *testing.T) {
	var value time.Time
	changes := 0
	tt := displayTester(func(c *ui.Context) {
		if DatePicker(c, &value, DatePickerProps{ShowTime: true, Calendar: CalendarProps{MinDate: civil(2100, time.January, 1)}}).Changed() {
			changes++
		}
	})
	clickAccessible(t, tt, ui.RoleStepper, "Time hours")
	tt.Key(0, ui.KeyUp)
	if !value.IsZero() || changes != 0 {
		t.Fatalf("time editor chose forbidden implicit date: %v changes=%d", value, changes)
	}
}

func TestDatePickerPresetsRespectHiddenDates(t *testing.T) {
	value := civil(2026, time.November, 9)
	tt := displayTester(func(c *ui.Context) {
		DatePicker(c, &value, DatePickerProps{Calendar: CalendarProps{Hidden: func(d time.Time) bool { return d.Day() == 12 }}, Presets: []DatePreset{{Label: "Hidden date", Date: civil(2026, time.November, 12)}}})
	})
	displayClick(t, tt, "Nov 9, 2026")
	clickAccessible(t, tt, ui.RoleButton, "Hidden date")
	if !sameDate(value, civil(2026, time.November, 9)) {
		t.Fatalf("preset bypassed hidden-day selection rule: %v", value)
	}
}

func TestDateRangePresetsRespectHiddenEndpoints(t *testing.T) {
	var value DateRange
	tt := displayTester(func(c *ui.Context) {
		DateRangePicker(c, &value, DatePickerProps{Calendar: CalendarProps{DefaultMonth: civil(2026, time.November, 1), Hidden: func(d time.Time) bool { return d.Day() == 12 }}, RangePresets: []DateRangePreset{{Label: "Hidden endpoint", Range: DateRange{From: civil(2026, time.November, 9), To: civil(2026, time.November, 12)}}}})
	})
	displayClick(t, tt, "Pick a date range")
	clickAccessible(t, tt, ui.RoleButton, "Hidden endpoint")
	if !value.From.IsZero() {
		t.Fatalf("range preset bypassed hidden endpoint: %v", value)
	}
}

func TestDatePickerTimeChangesRespectMatchers(t *testing.T) {
	value := time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC)
	changes := 0
	tt := displayTester(func(c *ui.Context) {
		if DatePicker(c, &value, DatePickerProps{ShowTime: true, Calendar: CalendarProps{Disabled: func(d time.Time) bool { return d.Hour() == 15 }}}).Changed() {
			changes++
		}
	})
	clickAccessible(t, tt, ui.RoleStepper, "Time hours")
	tt.Key(0, ui.KeyUp)
	if value.Hour() != 14 || changes != 0 {
		t.Fatalf("time change bypassed matcher: %v changes=%d", value, changes)
	}
}

func TestDateTimeControlsCannotCommitInvalidEndpoint(t *testing.T) {
	for _, kind := range []string{"min", "max", "hidden"} {
		t.Run(kind, func(t *testing.T) {
			value := time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC)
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
			tt := displayTester(func(c *ui.Context) {
				if DatePicker(c, &value, DatePickerProps{ShowTime: true, Calendar: props}).Changed() {
					changes++
				}
			})
			clickAccessible(t, tt, ui.RoleStepper, "Time hours")
			tt.Key(0, ui.KeyUp)
			if value.Hour() != 14 || changes != 0 {
				t.Fatalf("invalid %s endpoint committed: %v", kind, value)
			}
		})
	}
	value := DateRange{From: time.Date(2026, time.November, 9, 14, 0, 0, 0, time.UTC), To: time.Date(2026, time.November, 9, 14, 30, 0, 0, time.UTC)}
	tt := displayTester(func(c *ui.Context) { DateRangePicker(c, &value, DatePickerProps{ShowTime: true}) })
	clickAccessible(t, tt, ui.RoleStepper, "End time hours")
	tt.Key(0, ui.KeyDown)
	if value.To.Before(value.From) || value.To.Hour() != 14 {
		t.Fatalf("time editor reversed range: %v to %v", value.From, value.To)
	}
}
