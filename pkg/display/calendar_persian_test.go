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
	value := time.Date(2025, 6, 12, 14, 35, 10, 123, loc)
	month := value
	r := displayTester(func(c *ui.Context) {
		CalendarWith(c, &value, CalendarProps{System: CalendarPersian, Location: loc, Month: &month, AutoFocus: true})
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
	if p, _ := PersianDateOf(value); p != (PersianDate{1404, 3, 23}) || value.Hour() != 14 || value.Minute() != 35 || value.Nanosecond() != 123 || value.Location() != loc {
		t.Fatalf("logical day move changed civil clock: %v (%+v)", value, p)
	}
	value = time.Date(2025, 3, 20, 14, 35, 10, 123, loc)
	month = value
	r.Frame()
	r.Key(ui.Shift, ui.KeyPageDown)
	r.Frame()
	if p, _ := PersianDateOf(value); p != (PersianDate{1404, 12, 29}) || value.Hour() != 14 || value.Location() != loc {
		t.Fatalf("source leap-year clamp: %v (%+v)", value, p)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	if p, _ := PersianDateOf(value); p.Day != 1 {
		t.Fatalf("Home used Gregorian month %+v", p)
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	if p, _ := PersianDateOf(value); p.Day != 29 {
		t.Fatalf("End used Gregorian month %+v", p)
	}
	if !r.HasText(model.label("en-US", value, true)) {
		t.Fatal("native caption did not follow Persian keyboard month")
	}
}

func TestCalendarPersianKeyboardSkipsByPersianMonth(t *testing.T) {
	original, err := (PersianDate{1404, 1, 31}).Time(time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	value := original
	r := displayTester(func(c *ui.Context) {
		CalendarWith(c, &value, CalendarProps{
			System: CalendarPersian, Browse: true, AutoFocus: true, Required: true,
			Hidden: func(d time.Time) bool {
				day, err := PersianDateOf(d)
				return err == nil && day == (PersianDate{1404, 2, 31})
			},
		})
	})
	r.Key(0, ui.KeyPageDown)
	if value != original {
		t.Fatalf("browsing committed %v", value)
	}
	r.Key(0, ui.KeyEnter)
	if got, err := PersianDateOf(value); err != nil || got != (PersianDate{1404, 3, 31}) {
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
	value := DateRange{}
	month := date(1403, 12, 1)
	system := CalendarPersian
	p := CalendarProps{System: system, Month: &month, Location: time.UTC, NumberOfMonths: 2, Min: 2, Max: 10, MinDate: date(1403, 12, 28), MaxDate: date(1404, 1, 5)}
	r := ui.NewTester(func(c *ui.Context) { p.System = system; CalendarRange(c, &value, p) }, 600, 360)
	model := modelFor(CalendarPersian)
	if !r.HasText("اسفند ۱۴۰۳") || !r.HasText("فروردین ۱۴۰۴") {
		t.Fatal("multi-month range used Gregorian arithmetic")
	}
	if n, ok := r.AccessByRole(ui.RoleButton, model.label("en-US", date(1403, 12, 27), false)); !ok || !n.Disabled {
		t.Fatal("real date bounds did not disable Persian cell")
	}
	clickAccessible(t, r, ui.RoleButton, model.label("en-US", date(1403, 12, 28), false))
	clickAccessible(t, r, ui.RoleButton, model.label("en-US", date(1404, 1, 2), false))
	if !sameDate(value.From, date(1403, 12, 28)) || !sameDate(value.To, date(1404, 1, 2)) {
		t.Fatalf("cross-new-year range %+v", value)
	}
	before := value
	system = CalendarGregorian
	r.Frame()
	if value != before || !r.HasText("March 2025") {
		t.Fatalf("switching the month model changed real selected dates %+v", value)
	}
	selected := date(1404, 3, 22)
	month = selected
	r = displayTester(func(c *ui.Context) {
		CalendarWith(c, &selected, CalendarProps{System: CalendarPersian, Month: &month, Caption: CalendarCaptionDropdown, StartMonth: date(1403, 1, 1), EndMonth: date(1405, 12, 1)})
	})
	clickAccessible(t, r, ui.RoleComboBox, "Month")
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if p, _ := PersianDateOf(month); p.Year != 1404 || p.Month != 12 || !sameDate(selected, date(1404, 3, 22)) {
		t.Fatalf("caption month was not Jalali: %v selected%v", month, selected)
	}
	clickAccessible(t, r, ui.RoleComboBox, "Year")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if p, _ := PersianDateOf(month); p.Year != 1403 || p.Month != 12 || !sameDate(selected, date(1404, 3, 22)) {
		t.Fatalf("caption year was not Jalali: %v selected%v", month, selected)
	}
}
