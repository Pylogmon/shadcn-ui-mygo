package display

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Calendar retains MyGo's single-date convenience widget, including its fluent
// Browse modifier. Use CalendarWith, CalendarMultiple or CalendarRange when
// supplying date constraints, multiple months or a different selection mode.
func Calendar(date *ui.Signal[time.Time]) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	return ui.Calendar(date).Element.Style(mygostyle.Padding(calendarStyleOf(t.Style).padding), mygostyle.Radius(t.Radius), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border))
}

type DateMatcher func(time.Time) bool
type DateRange struct{ From, To time.Time }
type CalendarCaption int

const (
	CalendarCaptionLabel CalendarCaption = iota
	CalendarCaptionDropdown
	CalendarCaptionDropdownMonths
	CalendarCaptionDropdownYears
)

type CalendarDay struct {
	Date                                                                  time.Time
	Outside, Today, Selected, Disabled, RangeStart, RangeEnd, RangeMiddle bool
}
type CalendarProps struct {
	Label string
	// Locale overrides the surrounding language for this calendar's labels and
	// numbers. For Gregorian calendars it also supplies the default week start.
	Locale string
	// CellSize sets a day square in DIPs. Zero uses the current style's size.
	CellSize       float32
	CellSizeSource func() float32
	// NavigationVariant styles both month navigation buttons. Nil uses Ghost.
	NavigationVariant *control.Variant
	// FirstWeekContainsDate sets the January date in Gregorian week 1 (1–7).
	// Zero retains ISO week numbers.
	FirstWeekContainsDate       int
	FirstWeekContainsDateSource func() int
	// AlignSelf positions the whole calendar across its parent's axis; zero is Start.
	AlignSelf mygostyle.Alignment
	// System defaults to Gregorian. Persian uses the fixed Jalali month model,
	// Farsi names, Eastern Arabic-Indic digits and Saturday-first weeks.
	System CalendarSystem
	// Nil inherits the parent direction for Gregorian and uses RTL for Persian.
	Direction *ui.Direction
	// Month is an optional caller-owned displayed month. DefaultMonth is used
	// only when the calendar is first constructed; browsing never selects a day.
	Month                                                       *ui.Signal[time.Time]
	DefaultMonth, StartMonth, EndMonth                          time.Time
	MinDate, MaxDate                                            time.Time
	Disabled, Hidden                                            DateMatcher
	Location                                                    *time.Location
	WeekStartsOn                                                *time.Weekday
	NumberOfMonths                                              int
	Caption                                                     CalendarCaption
	HideOutsideDays, FixedWeeks, WeekNumbers, DisableNavigation bool
	DisableNavigationSource                                     func() bool
	VerticalMonths, ReverseMonths, PagedNavigation              bool
	VerticalMonthsSource                                        func() bool
	// Min/Max count selected days in multiple mode, nights in range mode.
	// Zero means no limit. Required prevents clearing a single/multiple value.
	Min, Max                  int
	Required, ExcludeDisabled bool
	// ExtendRange adjusts the endpoints of an existing range. With no minimum,
	// clicking a day on an empty calendar creates a one-day range.
	ExtendRange bool
	// Single-date arrow navigation selects by default, matching Calendar.
	// Browse moves the active day only; Enter/Space then commits selection.
	Browse, AutoFocus bool
	// WeekBoundaryKeys makes Home and End move to the first and last day of
	// the displayed week. The default uses the current month's boundaries.
	WeekBoundaryKeys bool
	DayContent       func(CalendarDay)
	// DayDescription adds an accessible explanation, such as a rate or booking
	// status, while preserving the civil date as the native accessible name.
	DayDescription func(CalendarDay) string
	// CaptionSelect may provide a native or independently hosted month/year
	// picker. It runs in the calendar's own Context, never a parent's frame.
	CaptionSelect func(*ui.Signal[string], control.SelectProps) ui.Element
	Footer        func()
	OnMonthChange func(time.Time)
}

type calendarLabels struct{ previous, next, month, year, week string }

var localizedCalendarLabels = map[string]calendarLabels{
	"ar": {"الشهر السابق", "الشهر التالي", "الشهر", "السنة", "رقم الأسبوع"},
	"es": {"Mes anterior", "Mes siguiente", "Mes", "Año", "Número de semana"},
	"fa": {"ماه قبل", "ماه بعد", "ماه", "سال", "شمارهٔ هفته"},
	"he": {"החודש הקודם", "החודש הבא", "חודש", "שנה", "מספר השבוע"},
	"zh": {"上个月", "下个月", "月份", "年份", "周数"},
}

func calendarLocaleLabels(locale string) calendarLabels {
	language, _, _ := strings.Cut(strings.ToLower(locale), "-")
	if labels, ok := localizedCalendarLabels[language]; ok {
		return labels
	}
	return calendarLabels{"Previous month", "Next month", "Month", "Year", "Week number"}
}

func calendarNumber(locale string, number int) string {
	return i18n.FormatNumber(locale, number, i18n.NumberOptions{Integer: true, NoGrouping: true})
}

func calendarWeekStart(date time.Time, first time.Weekday) time.Time {
	days := (int(date.Weekday()) - int(first) + 7) % 7
	return date.AddDate(0, 0, -days)
}

func calendarLocalWeek(date time.Time, first time.Weekday, contains int) int {
	startOfYear := func(year int) time.Time {
		jan := time.Date(year, time.January, contains, 0, 0, 0, 0, date.Location())
		return jan.AddDate(0, 0, -((int(jan.Weekday()) - int(first) + 7) % 7))
	}
	start := startOfYear(date.Year())
	if date.Before(start) {
		start = startOfYear(date.Year() - 1)
	} else if next := startOfYear(date.Year() + 1); !date.Before(next) {
		start = next
	}
	return calendarDaysBetween(start, date)/7 + 1
}

type calendarKey struct {
	key   ui.Key
	shift bool
}

func calendarGridKey(ev ui.KeyEvent, rtl, weekBoundaryKeys bool) (calendarKey, bool) {
	if ev.Mods & ^ui.Shift != 0 {
		return calendarKey{}, false
	}
	input := calendarKey{key: ev.Key, shift: ev.Mods == ui.Shift}
	switch input.key {
	case ui.KeyLeft, ui.KeyRight:
		if rtl {
			if input.key == ui.KeyLeft {
				input.key = ui.KeyRight
			} else {
				input.key = ui.KeyLeft
			}
		}
	case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
	case ui.KeyHome, ui.KeyEnd:
		if input.shift && !weekBoundaryKeys {
			return input, false
		}
	case ui.KeyEnter, ui.KeySpace:
		if input.shift {
			return input, false
		}
	default:
		return input, false
	}
	return input, true
}

func (input calendarKey) offset() (days, months int) {
	step := 1
	switch input.key {
	case ui.KeyLeft, ui.KeyUp, ui.KeyPageUp:
		step = -1
	}
	switch input.key {
	case ui.KeyLeft, ui.KeyRight:
		if input.shift {
			return 0, step
		}
		return step, 0
	case ui.KeyUp, ui.KeyDown:
		if input.shift {
			return 0, 12 * step
		}
		return 7 * step, 0
	default: // PageUp and PageDown.
		if input.shift {
			return 0, 12 * step
		}
		return 0, step
	}
}

func calendarLocation(p CalendarProps, date time.Time) *time.Location {
	if p.Location != nil {
		return p.Location
	}
	if !date.IsZero() {
		return date.Location()
	}
	return time.Local
}
func dateIn(d time.Time, loc *time.Location) time.Time {
	if d.IsZero() {
		return d
	}
	return d.In(loc)
}
func dayDate(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
}
func monthDate(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
}
func dayKey(d time.Time) string {
	if d.IsZero() {
		return ""
	}
	return d.Format("2006-01-02")
}
func sameDate(a, b time.Time) bool { return dayKey(a) == dayKey(b) }
func compareDay(a, b time.Time) int {
	av := []int{a.Year(), int(a.Month()), a.Day()}
	bv := []int{b.Year(), int(b.Month()), b.Day()}
	for i := range av {
		if av[i] < bv[i] {
			return -1
		}
		if av[i] > bv[i] {
			return 1
		}
	}
	return 0
}
func withCalendarDay(original, day time.Time, loc *time.Location) time.Time {
	base := dateIn(original, loc)
	h, m, s := base.Clock()
	return time.Date(day.Year(), day.Month(), day.Day(), h, m, s, base.Nanosecond(), loc)
}
func disabledDay(day time.Time, p CalendarProps) bool {
	loc := day.Location()
	return !p.MinDate.IsZero() && compareDay(day, dateIn(p.MinDate, loc)) < 0 || !p.MaxDate.IsZero() && compareDay(day, dateIn(p.MaxDate, loc)) > 0 || p.Disabled != nil && p.Disabled(day)
}
func unselectableDate(day time.Time, p CalendarProps) bool {
	return day.IsZero() || !modelFor(p.System).valid(day) || disabledDay(day, p) || p.Hidden != nil && p.Hidden(day)
}
func calendarBounds(p CalendarProps, loc *time.Location) (time.Time, time.Time) {
	model := modelFor(p.System)
	lo, hi := dateIn(p.StartMonth, loc), dateIn(p.EndMonth, loc)
	if !p.MinDate.IsZero() && (lo.IsZero() || compareDay(model.start(dateIn(p.MinDate, loc)), model.start(lo)) > 0) {
		lo = p.MinDate.In(loc)
	}
	if !p.MaxDate.IsZero() && (hi.IsZero() || compareDay(model.start(dateIn(p.MaxDate, loc)), model.start(hi)) < 0) {
		hi = p.MaxDate.In(loc)
	}
	if !lo.IsZero() {
		lo = model.start(lo)
	}
	if !hi.IsZero() {
		hi = model.start(hi)
	}
	return lo, hi
}

func calendarKeyboardBounds(p CalendarProps, month time.Time, count int, lo, hi time.Time) (first, last time.Time) {
	model := modelFor(p.System)
	loc := month.Location()
	first = lo
	if !hi.IsZero() {
		last = model.add(hi, 1).AddDate(0, 0, -1)
	}
	if p.DisableNavigation {
		first, last = month, model.add(month, count).AddDate(0, 0, -1)
	} else if p.System == CalendarPersian {
		if first.IsZero() {
			first = persianTime(1, 1, 1, loc)
		}
		if last.IsZero() {
			last = persianTime(maxPersianYear+1, 1, 1, loc).AddDate(0, 0, -1)
		}
	}
	if !p.MinDate.IsZero() {
		if minDate := dayDate(p.MinDate.In(loc)); first.IsZero() || minDate.After(first) {
			first = minDate
		}
	}
	if !p.MaxDate.IsZero() {
		if maxDate := dayDate(p.MaxDate.In(loc)); last.IsZero() || maxDate.Before(last) {
			last = maxDate
		}
	}
	return first, last
}

func calendarClampDay(date, first, last time.Time) time.Time {
	if !first.IsZero() && date.Before(first) {
		return first
	}
	if !last.IsZero() && date.After(last) {
		return last
	}
	return date
}

func calendarFindFocus(candidate, first, last time.Time, p CalendarProps, advance func(time.Time) time.Time) time.Time {
	if !first.IsZero() && !last.IsZero() && last.Before(first) {
		return time.Time{}
	}
	day := calendarClampDay(dayDate(candidate), first, last)
	for range 366 { // DayPicker's initial attempt plus 365 retries.
		if !unselectableDate(day, p) {
			return day
		}
		if advance == nil {
			break
		}
		next := calendarClampDay(advance(day), first, last)
		if sameDate(next, day) {
			break
		}
		day = next
	}
	return time.Time{}
}

func boundedMonth(month time.Time, p CalendarProps, loc *time.Location) time.Time {
	model := modelFor(p.System)
	month = model.start(month.In(loc))
	if p.System == CalendarPersian && !model.valid(month) {
		y, _, _ := model.parts(month)
		if y < 1 {
			month = persianTime(1, 1, 1, loc)
		} else {
			month = persianTime(maxPersianYear, 12, 1, loc)
		}
	}
	lo, hi := calendarBounds(p, loc)
	if !lo.IsZero() && month.Before(lo) {
		month = lo
	}
	if !hi.IsZero() && month.After(hi) {
		month = hi
	}
	return month
}
func calendarDaysBetween(a, b time.Time) int {
	// Civil days, rather than elapsed hours, keep range limits correct across DST.
	aa := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	bb := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int((bb.Unix() - aa.Unix()) / 86400)
}

func CalendarWith(date *ui.Signal[time.Time], p CalendarProps) ui.Element {
	if date == nil {
		panic("display: CalendarWith requires a date signal")
	}
	loc := calendarLocation(p, date.Peek())
	p.Location = loc
	read := func() time.Time { return dateIn(date.Get(), loc) }
	return calendarView(p, read, func() string { return dayKey(read()) }, func(day time.Time) bool {
		current := date.Peek()
		if sameDate(dateIn(current, loc), day) {
			if p.Required {
				return false
			}
			date.Set(time.Time{})
		} else {
			date.Set(withCalendarDay(current, day, loc))
		}
		return true
	}, func(day time.Time) CalendarDay { return CalendarDay{Selected: sameDate(read(), day)} }, false)
}

func CalendarMultiple(dates *ui.Signal[[]time.Time], p CalendarProps) ui.Element {
	if dates == nil {
		panic("display: CalendarMultiple requires a dates signal")
	}
	first := func() time.Time {
		if values := dates.Get(); len(values) > 0 {
			return values[0]
		}
		return time.Time{}
	}
	loc := calendarLocation(p, first())
	p.Location = loc
	signature := func() string {
		values := dates.Get()
		keys := make([]string, len(values))
		for i, d := range values {
			keys[i] = dayKey(dateIn(d, loc))
		}
		return strings.Join(keys, ",")
	}
	return calendarView(p, func() time.Time { return dateIn(first(), loc) }, signature, func(day time.Time) bool {
		values := dates.Peek()
		at := slices.IndexFunc(values, func(d time.Time) bool { return sameDate(dateIn(d, loc), day) })
		if at >= 0 {
			minimum := max(0, p.Min)
			if p.Required {
				minimum = max(1, minimum)
			}
			if len(values) <= minimum {
				return false
			}
			dates.Set(slices.Delete(slices.Clone(values), at, at+1))
			return true
		}
		if p.Max > 0 && len(values) >= p.Max {
			return false
		}
		dates.Set(append(slices.Clone(values), dayDate(day)))
		return true
	}, func(day time.Time) CalendarDay {
		return CalendarDay{Selected: slices.ContainsFunc(dates.Get(), func(d time.Time) bool { return sameDate(dateIn(d, loc), day) })}
	}, true)
}

func CalendarRange(date *ui.Signal[DateRange], p CalendarProps) ui.Element {
	if date == nil {
		panic("display: CalendarRange requires a range signal")
	}
	loc := calendarLocation(p, date.Peek().From)
	p.Location = loc
	signature := func() string {
		value := date.Get()
		return dayKey(dateIn(value.From, loc)) + ":" + dayKey(dateIn(value.To, loc))
	}
	return calendarView(p, func() time.Time { return dateIn(date.Get().From, loc) }, signature, func(day time.Time) bool {
		current := date.Peek()
		if p.ExtendRange {
			next := calendarExtendRange(current, dayDate(day), p, loc)
			date.Set(next)
			return next != current
		}
		if current.From.IsZero() || !current.To.IsZero() {
			date.Set(DateRange{From: dayDate(day)})
			return true
		}
		from, to := dayDate(current.From.In(loc)), dayDate(day)
		if from.After(to) {
			from, to = to, from
		}
		nights := calendarDaysBetween(from, to)
		if nights < max(0, p.Min) || p.Max > 0 && nights > p.Max {
			return false
		}
		if p.ExcludeDisabled {
			for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
				if disabledDay(d, p) {
					date.Set(DateRange{From: dayDate(day)})
					return true
				}
			}
		}
		date.Set(DateRange{From: from, To: to})
		return true
	}, func(day time.Time) CalendarDay {
		current := date.Get()
		from, to := dateIn(current.From, loc), dateIn(current.To, loc)
		start, end := sameDate(from, day), sameDate(to, day)
		middle := !from.IsZero() && !to.IsZero() && compareDay(day, from) > 0 && compareDay(day, to) < 0
		return CalendarDay{Selected: start || end || middle, RangeStart: start, RangeEnd: end, RangeMiddle: middle}
	}, true)
}

func calendarExtendRange(current DateRange, day time.Time, p CalendarProps, loc *time.Location) DateRange {
	from, to := dateIn(current.From, loc), dateIn(current.To, loc)
	start := DateRange{From: day}
	if p.Min <= 0 {
		start.To = day
	}
	var next DateRange
	switch {
	case from.IsZero():
		return start
	case sameDate(from, day) && (to.IsZero() || sameDate(to, day)):
		if p.Required {
			return current
		}
		return DateRange{}
	case sameDate(from, day) || sameDate(to, day):
		return start
	case day.Before(from):
		if to.IsZero() {
			to = from
		}
		next = DateRange{From: day, To: dayDate(to)}
	default:
		next = DateRange{From: dayDate(from), To: day}
	}
	nights := calendarDaysBetween(next.From, next.To)
	if nights < max(0, p.Min) || p.Max > 0 && nights > p.Max {
		return DateRange{From: day}
	}
	if p.ExcludeDisabled {
		for d := next.From; !d.After(next.To); d = d.AddDate(0, 0, 1) {
			if disabledDay(d, p) {
				return DateRange{From: day}
			}
		}
	}
	return next
}

func calendarView(p CalendarProps, selected func() time.Time, signature func() string, choose func(time.Time) bool, selection func(time.Time) CalendarDay, multiple bool) ui.Element {
	c := ui.Current()
	locale := p.Locale
	if locale == "" {
		locale = c.Locale()
	}
	labels := calendarLocaleLabels(locale)
	tokens := theme.TokensReader()
	appearance := func() calendarStyle { return calendarStyleOf(tokens().Style) }
	padding := func() float32 { return appearance().padding }
	cellSize := func() float32 {
		size := p.CellSize
		if p.CellSizeSource != nil {
			size = p.CellSizeSource()
		}
		if size <= 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
			return calendarStyleOf(tokens().Style).cell
		}
		return size
	}
	columns := float32(7)
	if p.WeekNumbers {
		columns++
	}
	gridWidth := func() float32 { return columns * cellSize() }
	navigationDisabled := func() bool {
		return p.DisableNavigation || p.DisableNavigationSource != nil && p.DisableNavigationSource()
	}
	model := modelFor(p.System)
	firstWeekday := model.firstWeekday(p)
	weekdayNames := model.weekdays(locale)
	readableWeekdays := i18n.Weekdays(locale, i18n.Narrow, true)
	weekdayFont := ui.Untrack(func() float32 { return theme.ControlFontSize(12.8, 0) })
	var weekdayWidths [7]float32
	for i, name := range weekdayNames {
		font := mygostyle.Of(mygostyle.FontSize(weekdayFont), mygostyle.Font(ui.Untrack(theme.FontsOf).Body))
		weekdayWidths[i] = ui.ShapeText(name, font, 0).Width
	}
	loc := p.Location
	n := max(1, p.NumberOfMonths)
	lo, hi := calendarBounds(p, loc)
	if !lo.IsZero() && !hi.IsZero() && !hi.Before(lo) {
		n = min(n, model.difference(hi, lo)+1)
	}
	boundView := func(month time.Time) time.Time {
		month = boundedMonth(month, p, loc)
		if !hi.IsZero() {
			latest := model.add(hi, -n+1)
			if !lo.IsZero() && latest.Before(lo) {
				latest = lo
			}
			if month.After(latest) {
				month = latest
			}
		}
		return month
	}
	label := p.Label
	if label == "" {
		label = "Calendar"
	}
	root := ui.Column().Style(mygostyle.AlignSelf(max(mygostyle.Start, p.AlignSelf)), mygostyle.Gap(12), mygostyle.Padding(padding),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			return mygostyle.Of(mygostyle.Radius(t.Radius), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border),
				mygostyle.Background(t.Background), mygostyle.TextColor(t.Foreground))
		})).
		Role(ui.RoleGroup).Label(label)
	rtl := ui.Untrack(c.Direction) == ui.RightToLeft
	if p.Direction != nil {
		root.Direction(*p.Direction)
		rtl = *p.Direction == ui.RightToLeft
	} else if p.System == CalendarPersian {
		root.Direction(ui.RightToLeft)
		rtl = true
	}
	valid := func() bool { return model.valid(selected()) }
	root.Invalid(func() bool { return !valid() }).Description(func() string {
		if !valid() {
			return "Date is outside the supported Persian calendar"
		}
		return ""
	})
	base := ui.Untrack(selected)
	if base.IsZero() || !model.valid(base) {
		base = c.Now().In(loc)
	}
	start := p.DefaultMonth
	if p.Month != nil && !p.Month.Peek().IsZero() {
		start = p.Month.Peek()
	}
	if start.IsZero() {
		start = base
	}
	start = boundView(start)
	month := ui.NewSignal(start)
	relocatedCursor := func(current, start, end time.Time) time.Time {
		if !current.Before(start) && current.Before(end) && !unselectableDate(current, p) {
			return current
		}
		target := start
		if !current.Before(end) {
			target = model.add(end, -1)
		}
		last := model.add(target, 1).AddDate(0, 0, -1)
		year, number, _ := model.parts(target)
		_, _, currentDay := model.parts(current)
		_, _, lastDay := model.parts(last)
		candidate := model.date(year, number, min(max(1, currentDay), lastDay), loc)
		for day := candidate; day.Before(end); day = day.AddDate(0, 0, 1) {
			if !unselectableDate(day, p) {
				return day
			}
		}
		for day := candidate.AddDate(0, 0, -1); !day.Before(start); day = day.AddDate(0, 0, -1) {
			if !unselectableDate(day, p) {
				return day
			}
		}
		return candidate
	}
	initialCursor, end := dayDate(base), model.add(start, n)
	if initialCursor.Before(start) || !initialCursor.Before(end) {
		initialCursor = start
	}
	cursor := ui.NewSignal(relocatedCursor(initialCursor, start, end))
	grids := make(map[time.Time]ui.Element, n)
	focusCursor := func() {
		grid := grids[model.start(cursor.Peek())]
		if grid.Valid() {
			grid.Focus()
			return
		}
		c.Post(func() {
			if root.Valid() {
				grids[model.start(cursor.Peek())].Focus()
			}
		})
	}
	setMonth := func(value time.Time, notify bool) {
		next := boundView(value)
		if !sameDate(next, month.Peek()) {
			focused := grids[model.start(cursor.Peek())].FocusWithin()
			month.Set(next)
			cursor.Set(relocatedCursor(cursor.Peek(), next, model.add(next, n)))
			if focused {
				focusCursor()
			}
			if notify && p.OnMonthChange != nil {
				p.OnMonthChange(next)
			}
		}
		if p.Month != nil && !sameDate(p.Month.Peek(), next) {
			p.Month.Set(next)
		}
	}
	if p.Month != nil {
		ui.Watch(p.Month.Get, func(value, _ time.Time) {
			if value.IsZero() {
				value = month.Peek()
			}
			setMonth(value, false)
		})
	}
	lastSelection := ui.Untrack(signature)
	ui.Watch(signature, func(value, _ string) {
		if value == lastSelection {
			return
		}
		lastSelection = value
		day := selected()
		if !day.IsZero() && model.valid(day) {
			cursor.Set(dayDate(day))
			if p.Month == nil {
				setMonth(day, false)
			} else {
				start := month.Peek()
				cursor.Set(relocatedCursor(cursor.Peek(), start, model.add(start, n)))
			}
		}
	})

	commit := func(day time.Time) {
		if unselectableDate(day, p) {
			return
		}
		cursor.Set(dayDate(day))
		start := month.Peek()
		if day.Before(start) {
			setMonth(day, true)
		} else if !day.Before(model.add(start, n)) {
			setMonth(model.add(day, -n+1), true)
		}
		focusCursor()
		if choose(day) {
			lastSelection = signature()
			root.SetChanged()
		}
	}
	focusDay := func(day time.Time) {
		if day.IsZero() {
			return
		}
		cursor.Set(day)
		start := month.Peek()
		if model.start(day).Before(start) {
			setMonth(day, true)
		} else if model.start(day).After(model.add(start, n-1)) {
			setMonth(model.add(day, -n+1), true)
		}
		if !p.Browse && !multiple && !selection(day).Selected {
			commit(day)
			return
		}
		focusCursor()
	}
	moveBoundary := func(day time.Time, end bool) {
		first, last := calendarKeyboardBounds(p, month.Peek(), n, lo, hi)
		if !p.WeekBoundaryKeys {
			monthStart := model.start(day)
			monthEnd := model.add(monthStart, 1).AddDate(0, 0, -1)
			first = calendarClampDay(monthStart, first, last)
			last = calendarClampDay(monthEnd, first, last)
			target, step := first, 1
			if end {
				target, step = last, -1
			}
			focusDay(calendarFindFocus(target, first, last, p, func(current time.Time) time.Time {
				return current.AddDate(0, 0, step)
			}))
			return
		}
		target := calendarWeekStart(day, firstWeekday)
		if end {
			target = target.AddDate(0, 0, 6)
		}
		focusDay(calendarFindFocus(target, first, last, p, nil))
	}
	activationHeld := ui.KeyUnknown
	root.OnFocusLeave(func() { activationHeld = ui.KeyUnknown })
	handleKey := func(origin time.Time, ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEscape && ev.Mods == 0 {
			activationHeld = ui.KeyUnknown
			root.Focus(ui.FocusOptions{PreventScroll: true})
			return false
		}
		input, ok := calendarGridKey(ev, rtl, p.WeekBoundaryKeys)
		if !ok {
			return false
		}
		current := relocatedCursor(cursor.Peek(), origin, model.add(origin, 1))
		cursor.Set(current)
		switch input.key {
		case ui.KeyEnter, ui.KeySpace:
			if !ev.Repeat && activationHeld != input.key {
				activationHeld = input.key
				commit(current)
			}
		case ui.KeyHome:
			moveBoundary(current, false)
		case ui.KeyEnd:
			moveBoundary(current, true)
		default:
			days, months := input.offset()
			if months != 0 && navigationDisabled() {
				return true
			}
			advance := func(day time.Time) time.Time {
				if months != 0 {
					return model.move(day, months)
				}
				return day.AddDate(0, 0, days)
			}
			first, last := calendarKeyboardBounds(p, month.Peek(), n, lo, hi)
			if day := calendarFindFocus(advance(current), first, last, p, advance); !sameDate(day, current) {
				focusDay(day)
			}
		}
		return true
	}

	root.Children(func() {
		ui.Show(valid, func() {
			step := 1
			if p.PagedNavigation {
				step = n
			}
			variant := calendarNavVariant(p)
			previous := calendarNavigationButton(labels.previous, func() bool {
				start := month.Get()
				return navigationDisabled() || !model.valid(model.add(start, -step)) || !lo.IsZero() && !start.After(lo)
			}, true, cellSize, padding, variant)
			previous.Style(mygostyle.InsetStart(padding)).OnClick(func() { setMonth(model.add(month.Peek(), -step), true) })
			next := calendarNavigationButton(labels.next, func() bool {
				start := month.Get()
				return navigationDisabled() || !model.valid(model.add(start, n)) || !hi.IsZero() && !model.add(start, n-1).Before(hi)
			}, false, cellSize, padding, variant)
			next.Style(mygostyle.InsetEnd(padding)).OnClick(func() { setMonth(model.add(month.Peek(), step), true) })

			months := ui.Row().Style(mygostyle.Gap(16), mygostyle.Align(mygostyle.Start))
			months.Style(mygostyle.When(func() bool { return p.VerticalMonths || p.VerticalMonthsSource != nil && p.VerticalMonthsSource() }, mygostyle.Direction(mygostyle.Vertical)))
			autoFocus := p.AutoFocus
			months.Children(func() {
				ui.For(func() []time.Time {
					start := month.Get()
					values := make([]time.Time, n)
					for i := range values {
						offset := i
						if p.ReverseMonths {
							offset = n - 1 - i
						}
						values[i] = model.add(start, offset)
					}
					return values
				}, func(displayed time.Time) time.Time { return displayed }, func(displayed time.Time) {
					active := func() bool { return model.start(cursor.Get()).Equal(displayed) }
					grid := ui.Column().Style(mygostyle.Gap(8)).Role(ui.RoleGrid).ColumnCount(7).
						Multiselectable(multiple).Focusable().Label(model.label(locale, displayed, true)).
						OnKey(func(ev ui.KeyEvent) bool { return handleKey(displayed, ev) }).OnKeyUp(func(ev ui.KeyEvent) bool {
						if activationHeld == ev.Key {
							activationHeld = ui.KeyUnknown
							return true
						}
						return false
					})
					grids[displayed] = grid
					ui.OnCleanup(func() {
						if grids[displayed] == grid {
							delete(grids, displayed)
						}
					})
					ui.Watch(active, func(on, _ bool) { grid.TabStop(on) })
					if autoFocus && model.start(cursor.Peek()).Equal(displayed) {
						grid.AutoFocus()
						autoFocus = false
					}
					grid.Children(func() {
						if p.Caption != CalendarCaptionLabel {
							calendarCaption(displayed, p, appearance, loc, locale, labels, gridWidth, cellSize, func(value time.Time) {
								index := model.difference(displayed, month.Peek())
								setMonth(model.add(value, -index), true)
							})
						} else {
							ui.Row().Style(mygostyle.Width(gridWidth), mygostyle.MinHeight(cellSize), mygostyle.PaddingStart(cellSize), mygostyle.PaddingEnd(cellSize),
								mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Margin(0, 0, 8, 0)).Children(func() {
								calendarCaptionText(appearance, model.label(locale, displayed, true), locale).Style(mygostyle.MinWidth(0))
							})
						}
						first := firstWeekday
						headerStyle := mygostyle.Of(mygostyle.Width(cellSize), mygostyle.FontSize(weekdayFont), mygostyle.TextAlign(mygostyle.Center),
							mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
						ui.Row().Role(ui.RoleRow).Children(func() {
							if p.WeekNumbers {
								ui.Text("#").Style(headerStyle).Role(ui.RoleColumnHeader).Label(labels.week)
							}
							for i := range 7 {
								index := (int(first) + i) % 7
								ui.Text(func() string {
									if weekdayWidths[index] <= cellSize() || p.System == CalendarPersian {
										return weekdayNames[index]
									}
									return readableWeekdays[index]
								}).Style(headerStyle, mygostyle.SingleLine(true)).Role(ui.RoleColumnHeader).Label(weekdayNames[index])
							}
						})
						start := calendarWeekStart(displayed, first)
						weeks := (calendarDaysBetween(start, model.add(displayed, 1).AddDate(0, 0, -1)) + 7) / 7
						if p.FixedWeeks {
							weeks = 6
						}
						grid.RowCount(weeks + 1)
						if p.WeekNumbers {
							grid.ColumnCount(8)
						}
						for week := range weeks {
							ui.Row().Key(week).Style(mygostyle.Align(mygostyle.Center)).Role(ui.RoleRow).RowIndex(week + 2).Children(func() {
								if p.WeekNumbers {
									date := start.AddDate(0, 0, week*7)
									ui.Text(func() string {
										days := p.FirstWeekContainsDate
										if p.FirstWeekContainsDateSource != nil {
											days = p.FirstWeekContainsDateSource()
										}
										if p.System == CalendarGregorian && days >= 1 && days <= 7 {
											return calendarNumber(locale, calendarLocalWeek(date, first, days))
										}
										return model.week(date, first)
									}).Style(headerStyle).Role(ui.RoleRowHeader)
								}
								for weekday := range 7 {
									day := start.AddDate(0, 0, week*7+weekday)
									dayMonth := model.start(day)
									outside := !dayMonth.Equal(displayed)
									empty := func() {
										ui.Box().Key(dayKey(day)).Style(mygostyle.Width(cellSize), mygostyle.Height(cellSize)).AccessHidden(true)
									}
									if !model.valid(day) || p.Hidden != nil && p.Hidden(day) || p.HideOutsideDays && outside {
										empty()
										continue
									}
									column := weekday + 1
									if p.WeekNumbers {
										column++
									}
									cell := func() {
										read := func() CalendarDay {
											d := selection(day)
											d.Date, d.Outside = day, outside
											d.Disabled = disabledDay(day, p)
											d.Today = sameDate(day, c.Now().In(loc))
											return d
										}
										calendarDayButton(grid, cursor, p, appearance, read, column, locale, cellSize, rtl, commit)
									}
									if outside && n > 1 {
										ui.Show(func() bool {
											first := month.Get()
											return dayMonth.Before(first) || !dayMonth.Before(model.add(first, n))
										}, cell, empty)
									} else {
										cell()
									}
								}
							})
						}
					})
				})
			})
			if p.Footer != nil {
				p.Footer()
			}
		}, func() { ui.Text("Unsupported Persian date") })
	})
	return root
}

func calendarMoveMonth(day time.Time, delta int) time.Time {
	last := time.Date(day.Year(), day.Month()+time.Month(delta)+1, 0, 0, 0, 0, 0, day.Location())
	return time.Date(last.Year(), last.Month(), min(day.Day(), last.Day()), 0, 0, 0, 0, day.Location())
}

func calendarDayButton(grid ui.Element, cursor *ui.Signal[time.Time], p CalendarProps, appearance func() calendarStyle, read func() CalendarDay, column int, locale string, size func() float32, rtl bool, commit func(time.Time)) {
	tokens := theme.TokensReader()
	radius := func() float32 { return tokens().Radius * appearance().radius }
	model := modelFor(p.System)
	d := ui.NewMemo(read)
	initial := d.Peek()
	day := initial.Date
	label := model.label(locale, day, false)
	description := func() string {
		if p.DayDescription == nil {
			return ""
		}
		return p.DayDescription(d.Get())
	}
	slot := ui.Box().Key(dayKey(day)).
		Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.Overflow(mygostyle.Clip)).
		Role(ui.RoleCell).Label(label).Description(description).
		AccessSelected(func() bool { return d.Get().Selected }).AccessDisabled(func() bool { return d.Get().Disabled }).ColumnIndex(column)
	firstColumn, lastColumn := 1, 7
	if p.WeekNumbers {
		firstColumn++
		lastColumn++
	}
	slot.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		value := d.Get()
		if !value.RangeStart && !value.RangeEnd && !value.RangeMiddle {
			return mygostyle.Background(mygostyle.Transparent)
		}
		left, right := value.RangeStart || value.RangeMiddle && column == firstColumn, value.RangeEnd || value.RangeMiddle && column == lastColumn
		if rtl {
			left, right = right, left
		}
		var leftRadius, rightRadius float32
		if left {
			leftRadius = radius()
		}
		if right {
			rightRadius = radius()
		}
		return mygostyle.Of(mygostyle.Background(tokens().Muted), mygostyle.Radius(leftRadius, rightRadius, rightRadius, leftRadius))
	}))
	active := func() bool { return sameDate(day, cursor.Get()) && !initial.Outside }
	ui.Watch(active, func(on, _ bool) {
		if on {
			grid.ActiveDescendant(slot)
		}
	})
	slot.Children(func() {
		cell := motion.ApplyTransition(ui.ButtonBase().Key("button").
			Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.Radius(radius),
				mygostyle.FontSize(ui.Untrack(func() float32 { return theme.ControlFontSize(14, 0) })), mygostyle.LineHeight(1), mygostyle.FontWeight(400)).
			TabStop(false).FocusRing(false).Label(label).Description(description).
			Disabled(func() bool { return d.Get().Disabled }).DimDisabled(false).Checked(func() bool { return d.Get().Selected }))
		cell.Style(
			mygostyle.Dynamic(func() mygostyle.Attr {
				value := d.Get()
				if value.Selected || value.Disabled {
					return mygostyle.Attr{}
				}
				t := tokens()
				return mygostyle.Hover(mygostyle.Background(t.Muted), mygostyle.TextColor(t.Foreground))
			}),
			mygostyle.Dynamic(func() mygostyle.Attr {
				value := d.Get()
				t := tokens()
				switch {
				case value.RangeMiddle:
					return mygostyle.Of(mygostyle.Radius(0), mygostyle.Background(t.Muted), mygostyle.TextColor(t.Foreground))
				case value.Selected:
					return mygostyle.Of(mygostyle.Background(t.Primary), mygostyle.TextColor(t.PrimaryForeground))
				case value.Outside || value.Disabled:
					return mygostyle.TextColor(t.MutedForeground)
				case value.Today:
					return mygostyle.Of(mygostyle.Background(t.Muted), mygostyle.TextColor(t.Foreground))
				default:
					return mygostyle.Of()
				}
			}),
		)
		cell.Style(mygostyle.When(func() bool { return d.Get().Disabled }, mygostyle.Opacity(.5), mygostyle.Cursor(mygostyle.CursorNotAllowed)))
		if initial.Today {
			cell.Current(ui.CurrentDate)
		}
		cell.DrawOver(func(painter *ui.Painter, bounds ui.Rect) {
			if active() && grid.FocusVisible() {
				painter.Border(bounds, tokens().FocusRingColor(), 2, radius())
			}
		})
		cell.Children(func() {
			if p.DayContent != nil {
				ui.DynamicOn(d.Get, p.DayContent)
			} else {
				text := model.dayNumber(day)
				if p.System == CalendarGregorian && p.Locale != "" {
					text = calendarNumber(locale, day.Day())
				}
				ui.Text(text).Style(mygostyle.FontFeatures("tnum"))
			}
		}).OnClick(func() { commit(day) })
	})
}

func calendarCaption(month time.Time, p CalendarProps, appearance func() calendarStyle, loc *time.Location, locale string, labels calendarLabels, width, cellSize func() float32, setMonth func(time.Time)) {
	model := modelFor(p.System)
	year, monthIndex, _ := model.parts(month)
	selectCaption := p.CaptionSelect
	if selectCaption == nil {
		selectCaption = control.Select
	}
	months := model.months(locale)
	shortMonths := months
	if p.System == CalendarGregorian {
		short := i18n.Months(locale, i18n.Abbreviated, true)
		shortMonths = short[:]
	}
	yearLabel := model.yearNumber
	if p.System == CalendarGregorian && p.Locale != "" {
		yearLabel = func(year int) string { return calendarNumber(locale, year) }
	}
	monthValue := ui.NewSignal(strconv.Itoa(monthIndex))
	yearValue := ui.NewSignal(strconv.Itoa(year))
	lo, hi := calendarBounds(p, loc)
	firstYear, lastYear := year-100, year+100
	if !lo.IsZero() {
		firstYear, _, _ = model.parts(lo)
	}
	if !hi.IsZero() {
		lastYear, _, _ = model.parts(hi)
	}
	if p.System == CalendarPersian {
		firstYear = max(1, firstYear)
		lastYear = min(maxPersianYear, lastYear)
	}
	ui.Row().Style(mygostyle.Width(width), mygostyle.MinWidth(0), mygostyle.MinHeight(cellSize), mygostyle.Gap(6), mygostyle.PaddingStart(cellSize), mygostyle.PaddingEnd(cellSize), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Margin(0, 0, 8, 0)).Children(func() {
		options := make([]control.Option, 12)
		for i := range options {
			candidate := model.date(year, i+1, 1, loc)
			options[i] = control.Option{Value: strconv.Itoa(i + 1), Label: months[i], Disabled: !lo.IsZero() && candidate.Before(lo) || !hi.IsZero() && candidate.After(hi)}
		}
		if p.Caption != CalendarCaptionDropdownYears {
			trigger := selectCaption(monthValue, control.SelectProps{Label: labels.month, Options: options, Disabled: p.DisableNavigation, DisabledSource: p.DisableNavigationSource,
				TriggerContent: func(option control.Option) {
					m, _ := strconv.Atoi(option.Value)
					title := option.Label
					if m >= 1 && m <= len(shortMonths) {
						title = shortMonths[m-1]
					}
					calendarCaptionText(appearance, title, locale)
				},
			})
			calendarCaptionSelect(appearance, trigger.Key("month")).Style(mygostyle.MinWidth(0), mygostyle.Shrink(1)).OnChange(func() {
				m, _ := strconv.Atoi(monthValue.Peek())
				setMonth(model.date(year, m, 1, loc))
			})
		} else {
			calendarCaptionText(appearance, shortMonths[monthIndex-1], locale)
		}
		options = make([]control.Option, 0, max(0, lastYear-firstYear+1))
		for year := firstYear; year <= lastYear; year++ {
			options = append(options, control.Option{Value: strconv.Itoa(year), Label: yearLabel(year)})
		}
		if p.Caption != CalendarCaptionDropdownMonths {
			trigger := selectCaption(yearValue, control.SelectProps{Label: labels.year, Options: options, Disabled: p.DisableNavigation, DisabledSource: p.DisableNavigationSource,
				TriggerContent: func(option control.Option) { calendarCaptionText(appearance, option.Label, locale) },
			})
			calendarCaptionSelect(appearance, trigger.Key("year")).Style(mygostyle.MinWidth(0), mygostyle.Shrink(1)).OnChange(func() {
				year, _ := strconv.Atoi(yearValue.Peek())
				setMonth(model.date(year, monthIndex, 1, loc))
			})
		} else {
			calendarCaptionText(appearance, yearLabel(year), locale)
		}
	})
}

type DatePickerProps struct {
	Placeholder, Label string
	Disabled           bool
	Format             string
	Calendar           CalendarProps
	// ShowTime composes MyGo's native segmented time editor. Choosing a day
	// keeps the current time; changing time preserves the selected civil date.
	ShowTime     bool
	TimeLabel    string
	Presets      []DatePreset
	RangePresets []DateRangePreset
}
type DatePreset struct {
	Label    string
	Date     time.Time
	Disabled bool
}
type DateRangePreset struct {
	Label    string
	Range    DateRange
	Disabled bool
}

func datePickerAnchor(open *ui.Signal[bool], label string, text func() string, disabled bool) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	readLabel := func() string {
		if label != "" {
			return label
		}
		return text()
	}
	return ui.ButtonBase().Style(mygostyle.Padding(8, 12), mygostyle.Height(36), mygostyle.Radius(t.RadiusMD()),
		mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Input)).Disabled(disabled).Label(readLabel).
		HasPopup(ui.PopupDialog).Expanded(open).
		Children(func() { ui.Text(text) }).OnClick(func() { open.Update(func(value bool) bool { return !value }) })
}

func datePickerPanel(anchor ui.Element, open *ui.Signal[bool], label string, place ui.Placement, offset float32, dismissOnBlur bool, content func()) {
	t := ui.Untrack(theme.TokensOf)
	ui.Show(open, func() {
		ui.AttachTo(anchor, place, func(panel ui.Element) {
			panel.Role(ui.RoleDialog).Label(label).
				Style(mygostyle.Background(t.Popover), mygostyle.TextColor(t.PopoverForeground), mygostyle.Padding(4),
					mygostyle.X(offset), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border),
					mygostyle.Radius(t.Radius)).Style(motion.Popup()).
				OverlayShortcut(0, ui.KeyEscape, func() {
					open.Set(false)
					anchor.Focus()
				}).OnPressOutside(func() { open.Set(false) })
			if dismissOnBlur {
				panel.OnFocusLeave(func() {
					if !anchor.FocusWithin() {
						open.Set(false)
					}
				})
			}
			anchor.Controls(panel)
			ui.OnCleanup(func() { anchor.Controls(ui.Element{}) })
			theme.WithSurface(t.Popover, func() { panel.Children(content) })
		})
	})
}

func pickerClock(read func() time.Time, fallback time.Time, label string, disabled bool, p CalendarProps, apply func(time.Time)) {
	clock := ui.NewSignal(read())
	ui.Watch(read, func(value, _ time.Time) {
		if value.IsZero() {
			value = fallback
		}
		clock.Set(value)
	})
	control.Label(label)
	ui.TimeInput(clock).Label(label).Disabled(func() bool { return disabled || read().IsZero() }).
		Invalid(func() bool { return !read().IsZero() && unselectableDate(clock.Get(), p) }).
		OnChange(func() { apply(clock.Peek()) })
}

func DatePicker(date *ui.Signal[time.Time], p DatePickerProps) ui.Element {
	if date == nil {
		panic("display: DatePicker requires a date signal")
	}
	c := ui.Current()
	root := ui.Column().Style(mygostyle.Gap(8))
	open := ui.NewSignal(false)
	placeholder, format := p.Placeholder, p.Format
	if placeholder == "" {
		placeholder = "Pick a date"
	}
	if format == "" {
		format = "Jan 2, 2006"
	}
	loc := calendarLocation(p.Calendar, date.Peek())
	root.Children(func() {
		anchor := datePickerAnchor(open, p.Label, func() string {
			if value := date.Get(); !value.IsZero() {
				return value.In(loc).Format(format)
			}
			return placeholder
		}, p.Disabled)
		save := func(value time.Time) {
			date.Set(value)
			open.Set(false)
			anchor.Focus()
			root.SetChanged()
		}
		datePickerPanel(anchor, open, p.Label, ui.Placement{Side: ui.SideBottom, Offset: 4}, 0, false, func() {
			if len(p.Presets) > 0 {
				ui.Row().Style(mygostyle.Gap(4), mygostyle.Padding(8)).Children(func() {
					for _, preset := range p.Presets {
						day := dateIn(preset.Date, loc)
						ui.ButtonBase().Key(preset.Label).Style(mygostyle.Padding(6, 8), mygostyle.Radius(theme.TokensOf().RadiusSM())).
							Disabled(preset.Disabled || day.IsZero() || unselectableDate(day, p.Calendar)).
							Children(func() { ui.Text(preset.Label) }).
							OnClick(func() { save(withCalendarDay(date.Peek(), day, loc)) })
					}
				})
			}
			working := ui.NewSignal(date.Peek())
			props := p.Calendar
			props.Browse, props.AutoFocus = true, true
			CalendarWith(working, props).OnChange(func() {
				value := working.Peek()
				if !value.IsZero() && unselectableDate(value, p.Calendar) {
					working.Set(date.Peek())
					return
				}
				save(value)
			})
		})
		if p.ShowTime {
			label := p.TimeLabel
			if label == "" {
				label = "Time"
			}
			pickerClock(func() time.Time { return dateIn(date.Get(), loc) }, c.Now().In(loc), label, p.Disabled, p.Calendar, func(next time.Time) {
				if !unselectableDate(next, p.Calendar) {
					date.Set(next)
					root.SetChanged()
				}
			})
		}
	})
	return root
}

func DateRangePicker(date *ui.Signal[DateRange], p DatePickerProps) ui.Element {
	if date == nil {
		panic("display: DateRangePicker requires a range signal")
	}
	root := ui.Column()
	open := ui.NewSignal(false)
	placeholder, format := p.Placeholder, p.Format
	if placeholder == "" {
		placeholder = "Pick a date range"
	}
	if format == "" {
		format = "Jan 2, 2006"
	}
	loc := calendarLocation(p.Calendar, date.Peek().From)
	root.Children(func() {
		anchor := datePickerAnchor(open, p.Label, func() string {
			value := date.Get()
			if value.From.IsZero() {
				return placeholder
			}
			text := value.From.In(loc).Format(format)
			if !value.To.IsZero() {
				text += " – " + value.To.In(loc).Format(format)
			}
			return text
		}, p.Disabled)
		save := func(value DateRange, close bool) {
			date.Set(value)
			if close {
				open.Set(false)
				anchor.Focus()
			}
			root.SetChanged()
		}
		datePickerPanel(anchor, open, p.Label, ui.Placement{Side: ui.SideBottom, Offset: 4}, 0, false, func() {
			if len(p.RangePresets) > 0 {
				ui.Row().Style(mygostyle.Gap(4), mygostyle.Padding(8)).Children(func() {
					for _, preset := range p.RangePresets {
						r := DateRange{From: dateIn(preset.Range.From, loc), To: dateIn(preset.Range.To, loc)}
						invalid := r.From.IsZero() || r.To.Before(r.From) || unselectableDate(r.From, p.Calendar) || unselectableDate(r.To, p.Calendar)
						nights := calendarDaysBetween(r.From, r.To)
						invalid = invalid || nights < max(0, p.Calendar.Min) || p.Calendar.Max > 0 && nights > p.Calendar.Max
						if !invalid && p.Calendar.ExcludeDisabled {
							for day := r.From; !day.After(r.To); day = day.AddDate(0, 0, 1) {
								if disabledDay(day, p.Calendar) {
									invalid = true
									break
								}
							}
						}
						ui.ButtonBase().Key(preset.Label).Style(mygostyle.Padding(6, 8), mygostyle.Radius(theme.TokensOf().RadiusSM())).
							Disabled(preset.Disabled || invalid).Children(func() { ui.Text(preset.Label) }).OnClick(func() { save(r, true) })
					}
				})
			}
			clocks := date.Peek()
			working := ui.NewSignal(clocks)
			props := p.Calendar
			props.Browse, props.AutoFocus = true, true
			if props.NumberOfMonths <= 0 {
				props.NumberOfMonths = 2
			}
			CalendarRange(working, props).OnChange(func() {
				next := working.Peek()
				if p.ShowTime {
					if !next.From.IsZero() {
						next.From = withCalendarDay(clocks.From, next.From, loc)
					}
					if !next.To.IsZero() {
						next.To = withCalendarDay(clocks.To, next.To, loc)
					}
				}
				save(next, !next.From.IsZero() && !next.To.IsZero())
			})
		})
		if p.ShowTime {
			ui.Row().Style(mygostyle.Gap(12)).Children(func() {
				for index, label := range []string{"Start time", "End time"} {
					read := func() time.Time {
						value := date.Get()
						if index == 0 {
							return dateIn(value.From, loc)
						}
						return dateIn(value.To, loc)
					}
					ui.Column().Key(index).Style(mygostyle.Gap(4)).Children(func() {
						pickerClock(read, time.Time{}, label, p.Disabled, p.Calendar, func(next time.Time) {
							if unselectableDate(next, p.Calendar) {
								return
							}
							candidate := date.Peek()
							if index == 0 {
								candidate.From = next
							} else {
								candidate.To = next
							}
							if !candidate.From.IsZero() && !candidate.To.IsZero() && candidate.To.Before(candidate.From) {
								return
							}
							save(candidate, false)
						})
					})
				}
			})
		}
	})
	return root
}

// String uses a stable date-only representation for logging and form summaries.
func (r DateRange) String() string {
	if r.From.IsZero() {
		return ""
	}
	if r.To.IsZero() {
		return dayKey(r.From)
	}
	return fmt.Sprintf("%s – %s", dayKey(r.From), dayKey(r.To))
}
