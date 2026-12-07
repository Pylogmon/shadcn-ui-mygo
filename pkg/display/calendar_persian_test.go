package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCalendarPersianNativeModelAndCivilClock(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		t.Fatal(err)
	}
	value := ui.NewSignal(time.Date(2025, 6, 12, 14, 35, 10, 123, loc))
	month := ui.NewSignal(value.Get())
	r := displayTester(func() {
		CalendarWith(value, CalendarProps{System: CalendarPersian, Location: loc, Month: month, AutoFocus: true})
	})
	model := modelFor(CalendarPersian)
	if !r.HasText("خرداد ۱۴۰۴") || !r.HasText("۲۲") {
		t.Fatal("fixed Persian caption/numerals missing")
	}
	selected, ok := r.AccessByRole(ui.RoleButton, "پنج‌شنبه ۲۲-ام خرداد ۱۴۰۴")
	if !ok || !selected.Checked {
		t.Fatalf("fixed source selected day %+v", selected)
	}
	saturday, _ := r.AccessByRole(ui.RoleColumnHeader, "ش")
	friday, _ := r.AccessByRole(ui.RoleColumnHeader, "ج")
	if saturday.Bounds.X <= friday.Bounds.X {
		t.Fatal("Persian did not default to RTL/Saturday-first")
	}
	r.Key(0, ui.KeyLeft)
	r.Frame()
	if p, _ := PersianDateOf(value.Get()); p != (PersianDate{1404, 3, 23}) || value.Get().Hour() != 14 || value.Get().Minute() != 35 || value.Get().Nanosecond() != 123 || value.Get().Location() != loc {
		t.Fatalf("logical day move changed civil clock: %v (%+v)", value.Get(), p)
	}
	value.Set(time.Date(2025, 3, 20, 14, 35, 10, 123, loc))
	month.Set(value.Get())
	r.Frame()
	r.Key(ui.Shift, ui.KeyPageDown)
	r.Frame()
	if p, _ := PersianDateOf(value.Get()); p != (PersianDate{1404, 12, 29}) || value.Get().Hour() != 14 || value.Get().Location() != loc {
		t.Fatalf("source leap-year clamp: %v (%+v)", value.Get(), p)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	if p, _ := PersianDateOf(value.Get()); p.Day != 1 {
		t.Fatalf("Home used Gregorian month %+v", p)
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	if p, _ := PersianDateOf(value.Get()); p.Day != 29 {
		t.Fatalf("End used Gregorian month %+v", p)
	}
	if !r.HasText(model.label("en-US", value.Get(), true)) {
		t.Fatal("native caption did not follow Persian keyboard month")
	}
}

func TestCalendarPersianKeyboardSkipsByPersianMonth(t *testing.T) {
	original, err := (PersianDate{1404, 1, 31}).Time(time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	value := ui.NewSignal(original)
	r := displayTester(func() {
		CalendarWith(value, CalendarProps{
			System: CalendarPersian, Browse: true, AutoFocus: true, Required: true,
			Hidden: func(d time.Time) bool {
				day, err := PersianDateOf(d)
				return err == nil && day == (PersianDate{1404, 2, 31})
			},
		})
	})
	r.Key(0, ui.KeyPageDown)
	if value.Get() != original {
		t.Fatalf("browsing committed %v", value.Get())
	}
	r.Key(0, ui.KeyEnter)
	if got, err := PersianDateOf(value.Get()); err != nil || got != (PersianDate{1404, 3, 31}) {
		t.Fatalf("committed %+v (%v), want Persian 1404-03-31", got, err)
	}
}

func TestCalendarPersianRangeBoundsAndCaptionModel(t *testing.T) {
	date := func(y, m, d int) time.Time {
		v, err := (PersianDate{y, m, d}).Time(time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	value := ui.NewSignal(DateRange{})
	month := ui.NewSignal(date(1403, 12, 1))
	system := ui.NewSignal(CalendarPersian)
	p := CalendarProps{Month: month, Location: time.UTC, NumberOfMonths: 2, Min: 2, Max: 10, MinDate: date(1403, 12, 28), MaxDate: date(1404, 1, 5)}
	r := ui.NewTester(func() {
		ui.DynamicOn(system.Get, func(model CalendarSystem) {
			props := p
			props.System = model
			CalendarRange(value, props)
		})
	}, 600, 360)
	model := modelFor(CalendarPersian)
	if !r.HasText("اسفند ۱۴۰۳") || !r.HasText("فروردین ۱۴۰۴") {
		t.Fatal("multi-month range used Gregorian arithmetic")
	}
	if n, ok := r.AccessByRole(ui.RoleButton, model.label("en-US", date(1403, 12, 27), false)); !ok || !n.Disabled {
		t.Fatal("real date bounds did not disable Persian cell")
	}
	clickAccessible(t, r, ui.RoleButton, model.label("en-US", date(1403, 12, 28), false))
	clickAccessible(t, r, ui.RoleButton, model.label("en-US", date(1404, 1, 2), false))
	if !sameDate(value.Get().From, date(1403, 12, 28)) || !sameDate(value.Get().To, date(1404, 1, 2)) {
		t.Fatalf("cross-new-year range %+v", value.Get())
	}
	before := value.Get()
	system.Set(CalendarGregorian)
	r.Frame()
	if value.Get() != before || !r.HasText("March 2025") {
		t.Fatalf("switching the month model changed real selected dates %+v", value.Get())
	}
	selected := ui.NewSignal(date(1404, 3, 22))
	month = ui.NewSignal(selected.Get())
	r = displayTester(func() {
		CalendarWith(selected, CalendarProps{System: CalendarPersian, Month: month, Caption: CalendarCaptionDropdown, StartMonth: date(1403, 1, 1), EndMonth: date(1405, 12, 1)})
	})
	clickAccessible(t, r, ui.RoleComboBox, "Month")
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if p, _ := PersianDateOf(month.Get()); p.Year != 1404 || p.Month != 12 || !sameDate(selected.Get(), date(1404, 3, 22)) {
		t.Fatalf("caption month was not Jalali: %v selected%v", month.Get(), selected.Get())
	}
	clickAccessible(t, r, ui.RoleComboBox, "Year")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if p, _ := PersianDateOf(month.Get()); p.Year != 1403 || p.Month != 12 || !sameDate(selected.Get(), date(1404, 3, 22)) {
		t.Fatalf("caption year was not Jalali: %v selected%v", month.Get(), selected.Get())
	}
}
