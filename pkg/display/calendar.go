package display

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Calendar retains MyGo's single-date convenience widget, including its fluent
// Browse modifier. Use CalendarWith, CalendarMultiple or CalendarRange when
// supplying date constraints, multiple months or a different selection mode.
func Calendar(c *ui.Context, date *time.Time) ui.Element {
	t := theme.TokensOf(c)
	return ui.Calendar(c, date).Padding(calendarStyleOf(t.Style).padding).Radius(t.Radius).Border(1, t.Border)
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
	CellSize float32
	// NavigationVariant styles both month navigation buttons. Nil uses Ghost.
	NavigationVariant *control.Variant
	// FirstWeekContainsDate sets the January date in Gregorian week 1 (1–7).
	// Zero retains ISO week numbers.
	FirstWeekContainsDate int
	// AlignSelf positions the whole calendar across its parent's axis; zero is Start.
	AlignSelf ui.Align
	// System defaults to Gregorian. Persian uses the fixed Jalali month model,
	// Farsi names, Eastern Arabic-Indic digits and Saturday-first weeks.
	System CalendarSystem
	// Nil inherits the parent direction for Gregorian and uses RTL for Persian.
	Direction *ui.Direction
	// Month is an optional caller-owned displayed month. DefaultMonth is used
	// only when the calendar is first constructed; browsing never selects a day.
	Month                                                       *time.Time
	DefaultMonth, StartMonth, EndMonth                          time.Time
	MinDate, MaxDate                                            time.Time
	Disabled, Hidden                                            DateMatcher
	Location                                                    *time.Location
	WeekStartsOn                                                *time.Weekday
	NumberOfMonths                                              int
	Caption                                                     CalendarCaption
	HideOutsideDays, FixedWeeks, WeekNumbers, DisableNavigation bool
	VerticalMonths, ReverseMonths, PagedNavigation              bool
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
	DayContent       func(*ui.Context, CalendarDay)
	// DayDescription adds an accessible explanation, such as a rate or booking
	// status, while preserving the civil date as the native accessible name.
	DayDescription func(CalendarDay) string
	// CaptionSelect may provide a native or independently hosted month/year
	// picker. It runs in the calendar's own Context, never a parent's frame.
	CaptionSelect func(*ui.Context, *string, control.SelectProps) ui.Element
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

type calendarState struct {
	Month, Cursor                 time.Time
	Signature                     string
	Ready, FocusCursor, AutoFocus bool
	System                        CalendarSystem
	keys                          []calendarKey
	inputGrid                     *ui.Handle
	activeGrid                    ui.Handle
}

type calendarKey struct {
	key   ui.Key
	shift bool
	month time.Time
}

func (s *calendarState) gridInput(grid *ui.Handle, month time.Time, rtl, weekBoundaryKeys bool, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || ev.Mods&^ui.Shift != 0 {
		return false
	}
	key, shift := ev.Key, ev.Mods == ui.Shift
	switch key {
	case ui.KeyLeft, ui.KeyRight:
		if rtl {
			if key == ui.KeyLeft {
				key = ui.KeyRight
			} else {
				key = ui.KeyLeft
			}
		}
	case ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
	case ui.KeyHome, ui.KeyEnd:
		if shift && !weekBoundaryKeys {
			return false
		}
	case ui.KeyEnter, ui.KeySpace:
		if shift {
			return false
		}
		if ev.Repeat && (key == ui.KeyEnter || key == ui.KeySpace) {
			return true
		}
	default:
		return false
	}
	s.keys = append(s.keys, calendarKey{key: key, shift: shift, month: month})
	s.inputGrid = grid
	return true
}

func (s *calendarState) observeGridInput(ev ui.InputEvent) {
	if ev.Kind == ui.InputKeyDown && ev.Mods == 0 && ev.Key == ui.KeyEscape {
		s.keys = append(s.keys, calendarKey{key: ui.KeyEscape})
	}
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

func CalendarWith(c *ui.Context, date *time.Time, p CalendarProps) ui.Element {
	if date == nil {
		panic("display: CalendarWith requires a date pointer")
	}
	loc := calendarLocation(p, *date)
	signature := func() string { return dayKey(dateIn(*date, loc)) }
	return calendarView(c, p, dateIn(*date, loc), signature, func(day time.Time) bool {
		if sameDate(dateIn(*date, loc), day) {
			if p.Required {
				return false
			}
			*date = time.Time{}
			return true
		}
		*date = withCalendarDay(*date, day, loc)
		return true
	}, func(day time.Time) CalendarDay { return CalendarDay{Selected: sameDate(dateIn(*date, loc), day)} }, false, func() bool { return true })
}
func CalendarMultiple(c *ui.Context, dates *[]time.Time, p CalendarProps) ui.Element {
	if dates == nil {
		panic("display: CalendarMultiple requires a dates pointer")
	}
	first := time.Time{}
	if len(*dates) > 0 {
		first = (*dates)[0]
	}
	loc := calendarLocation(p, first)
	signature := func() string {
		keys := make([]string, len(*dates))
		for i, d := range *dates {
			keys[i] = dayKey(dateIn(d, loc))
		}
		return strings.Join(keys, ",")
	}
	return calendarView(c, p, dateIn(first, loc), signature, func(day time.Time) bool {
		at := slices.IndexFunc(*dates, func(d time.Time) bool { return sameDate(dateIn(d, loc), day) })
		if at >= 0 {
			minimum := max(0, p.Min)
			if p.Required {
				minimum = max(1, minimum)
			}
			if len(*dates) <= minimum {
				return false
			}
			*dates = slices.Delete(slices.Clone(*dates), at, at+1)
			return true
		}
		if p.Max > 0 && len(*dates) >= p.Max {
			return false
		}
		*dates = append(slices.Clone(*dates), dayDate(day))
		return true
	}, func(day time.Time) CalendarDay {
		return CalendarDay{Selected: slices.ContainsFunc(*dates, func(d time.Time) bool { return sameDate(dateIn(d, loc), day) })}
	}, true, nil)
}
func CalendarRange(c *ui.Context, date *DateRange, p CalendarProps) ui.Element {
	if date == nil {
		panic("display: CalendarRange requires a range pointer")
	}
	loc := calendarLocation(p, date.From)
	signature := func() string { return dayKey(dateIn(date.From, loc)) + ":" + dayKey(dateIn(date.To, loc)) }
	return calendarView(c, p, dateIn(date.From, loc), signature, func(day time.Time) bool {
		if p.ExtendRange {
			next := calendarExtendRange(*date, dayDate(day), p, loc)
			changed := *date != next
			*date = next
			return changed
		}
		if date.From.IsZero() || !date.To.IsZero() {
			*date = DateRange{From: dayDate(day)}
			return true
		}
		from, to := dayDate(date.From.In(loc)), dayDate(day)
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
					*date = DateRange{From: dayDate(day)}
					return true
				}
			}
		}
		*date = DateRange{From: from, To: to}
		return true
	}, func(day time.Time) CalendarDay {
		from, to := dateIn(date.From, loc), dateIn(date.To, loc)
		start, end := sameDate(from, day), sameDate(to, day)
		middle := !from.IsZero() && !to.IsZero() && compareDay(day, from) > 0 && compareDay(day, to) < 0
		return CalendarDay{Selected: start || end || middle, RangeStart: start, RangeEnd: end, RangeMiddle: middle}
	}, true, func() bool { return !date.From.IsZero() && !date.To.IsZero() })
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

func calendarView(c *ui.Context, p CalendarProps, selected time.Time, signature func() string, choose func(time.Time) bool, selection func(time.Time) CalendarDay, multiple bool, selectionComplete func() bool) ui.Element {
	locale := p.Locale
	if locale == "" {
		locale = c.Locale()
	}
	labels := calendarLocaleLabels(locale)
	t := theme.TokensOf(c)
	style := calendarStyleOf(t.Style)
	cellSize := p.CellSize
	if cellSize <= 0 || math.IsNaN(float64(cellSize)) || math.IsInf(float64(cellSize), 0) {
		cellSize = style.cell
	}
	gridWidth := 7 * cellSize
	if p.WeekNumbers {
		gridWidth += cellSize
	}
	model := modelFor(p.System)
	firstWeekday := model.firstWeekday(c, p)
	weekdayNames := model.weekdays(locale)
	readableWeekdays := i18n.Weekdays(locale, i18n.Narrow, true)
	weekdayFont := theme.ControlFontSize(c, 12.8, 0)
	for i, name := range weekdayNames {
		if width, _ := c.MeasureText(0, ui.Span{Text: name, Size: weekdayFont, Font: theme.FontsOf(c).Body}); width <= cellSize || p.System == CalendarPersian {
			readableWeekdays[i] = name
		}
	}
	loc := calendarLocation(p, selected)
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
	root := ui.Column(c).AlignSelf(p.AlignSelf).Gap(12).Padding(style.padding).Radius(t.Radius).Border(1, t.Border).Background(t.Background).TextColor(t.Foreground).Role(ui.RoleGroup)
	label := p.Label
	if label == "" {
		label = "Calendar"
	}
	root.Label(label)
	if p.Direction != nil {
		root.Direction(*p.Direction)
	} else if p.System == CalendarPersian {
		root.Direction(ui.RightToLeft)
	}
	if !model.valid(selected) {
		return root.Invalid(true).Description("Date is outside the supported Persian calendar").Children(func() { ui.Text(c, "Unsupported Persian date") })
	}
	st := ui.Local(root, "calendar", func() calendarState { return calendarState{} })
	previousMonth := model.start(st.Cursor)
	gridHadFocus := st.activeGrid.Focused(c)
	autoFocus := p.AutoFocus && !st.AutoFocus
	st.AutoFocus = p.AutoFocus
	if st.Ready && st.System != p.System {
		st.Month = boundView(st.Month)
		st.System = p.System
	}
	if !st.Ready {
		st.System = p.System
		base := selected
		if base.IsZero() {
			base = c.Now().In(loc)
		}
		st.Cursor = dayDate(base)
		st.Month = p.DefaultMonth
		if st.Month.IsZero() {
			st.Month = base
		}
		st.Month = boundView(st.Month)
		if st.Cursor.Before(st.Month) || !st.Cursor.Before(model.add(st.Month, n)) {
			st.Cursor = st.Month
		}
		// Focus a selectable day when an empty/default month is constrained.
		if disabledDay(st.Cursor, p) || p.Hidden != nil && p.Hidden(st.Cursor) {
			for day := st.Month; day.Before(model.add(st.Month, n)); day = day.AddDate(0, 0, 1) {
				if !disabledDay(day, p) && (p.Hidden == nil || !p.Hidden(day)) {
					st.Cursor = day
					break
				}
			}
		}
		st.Signature = signature()
		st.Ready = true
	}
	if st.Signature != signature() {
		st.Signature = signature()
		if !selected.IsZero() {
			st.Cursor = dayDate(selected)
			st.Month = boundView(selected)
		}
	}
	if p.Month != nil {
		if !p.Month.IsZero() {
			st.Month = boundView(*p.Month)
		}
		*p.Month = st.Month
	}
	// Caption buttons and controlled Month changes browse without selecting.
	// Keep the grid's active descendant inside the visible months so keyboard
	// activation cannot select a stale date from the month just left behind.
	relocateCursor := func(start, end time.Time) {
		if !st.Cursor.Before(start) && st.Cursor.Before(end) && !unselectableDate(st.Cursor, p) {
			return
		}
		target := start
		if !st.Cursor.Before(end) {
			target = model.add(end, -1)
		}
		last := model.add(target, 1).AddDate(0, 0, -1)
		year, month, _ := model.parts(target)
		_, _, cursorDay := model.parts(st.Cursor)
		_, _, lastDay := model.parts(last)
		candidate := model.date(year, month, min(max(1, cursorDay), lastDay), loc)
		for day := candidate; day.Before(end); day = day.AddDate(0, 0, 1) {
			if !unselectableDate(day, p) {
				st.Cursor = day
				return
			}
		}
		for day := candidate.AddDate(0, 0, -1); !day.Before(start); day = day.AddDate(0, 0, -1) {
			if !unselectableDate(day, p) {
				st.Cursor = day
				return
			}
		}
		st.Cursor = candidate
	}
	relocateCursor(st.Month, model.add(st.Month, n))
	setMonth := func(month time.Time) {
		next := boundView(month)
		if !sameDate(next, st.Month) {
			st.Month = next
			relocateCursor(next, model.add(next, n))
			if p.Month != nil {
				*p.Month = next
			}
			if p.OnMonthChange != nil {
				p.OnMonthChange(next)
			}
		}
	}
	if p.Month != nil && p.Month.IsZero() {
		*p.Month = st.Month
	}
	commit := func(day time.Time) bool {
		if disabledDay(day, p) || p.Hidden != nil && p.Hidden(day) {
			return false
		}
		changed := choose(day)
		if changed {
			st.Signature = signature()
			root.SetChanged()
		}
		st.Cursor = dayDate(day)
		st.FocusCursor = true
		return changed
	}
	focusDay := func(day time.Time) {
		if day.IsZero() {
			return
		}
		st.Cursor = day
		st.FocusCursor = true
		if model.start(day).Before(st.Month) {
			setMonth(day)
		} else if model.start(day).After(model.add(st.Month, n-1)) {
			setMonth(model.add(day, -n+1))
		}
		if !p.Browse && !multiple && !selection(day).Selected {
			commit(day)
		}
	}
	moveBoundary := func(day time.Time, end bool) {
		first, last := calendarKeyboardBounds(p, st.Month, n, lo, hi)
		if !p.WeekBoundaryKeys {
			monthStart := model.start(day)
			monthEnd := model.add(monthStart, 1).AddDate(0, 0, -1)
			first = calendarClampDay(monthStart, first, last)
			last = calendarClampDay(monthEnd, first, last)
			target, step := first, 1
			if end {
				target, step = last, -1
			}
			focusDay(calendarFindFocus(target, first, last, p, func(current time.Time) time.Time { return current.AddDate(0, 0, step) }))
			return
		}
		target := calendarWeekStart(day, firstWeekday)
		if end {
			target = target.AddDate(0, 0, 6)
		}
		// DayPicker leaves focus in place if the boundary is disabled or
		// hidden. The legacy month boundary can scan within its month.
		focusDay(calendarFindFocus(target, first, last, p, nil))
	}
	if len(st.keys) > 0 {
		keys, grid := st.keys, st.inputGrid
		st.keys, st.inputGrid = nil, nil
		keepFocus := grid != nil && grid.Focused(c)
		var origin time.Time
	keyboard:
		for _, input := range keys {
			if input.key == ui.KeyEscape {
				break
			}
			if !input.month.Equal(origin) {
				origin = input.month
				// A different native grid can receive focus directly from
				// assistive technology. One batch on the old grid follows
				// its own cursor even when navigation crosses months.
				if !origin.Before(st.Month) && origin.Before(model.add(st.Month, n)) {
					relocateCursor(origin, model.add(origin, 1))
				}
			}
			cur := st.Cursor
			switch input.key {
			case ui.KeyEnter, ui.KeySpace:
				if commit(cur) && selectionComplete != nil && selectionComplete() {
					// A picker can close on the completed selection.
					break keyboard
				}
			case ui.KeyHome:
				moveBoundary(cur, false)
			case ui.KeyEnd:
				moveBoundary(cur, true)
			default:
				days, months := input.offset()
				if months != 0 && p.DisableNavigation {
					continue
				}
				advance := func(day time.Time) time.Time {
					if months != 0 {
						return model.move(day, months)
					}
					return day.AddDate(0, 0, days)
				}
				first, last := calendarKeyboardBounds(p, st.Month, n, lo, hi)
				if day := calendarFindFocus(advance(cur), first, last, p, advance); !sameDate(day, cur) {
					focusDay(day)
				}
			}
		}
		if !keepFocus {
			st.FocusCursor = false
		}
	}
	root.Children(func() {

		lo, hi := calendarBounds(p, loc)
		step := 1
		if p.PagedNavigation {
			step = n
		}
		variant := calendarNavVariant(p)
		prevDisabled := p.DisableNavigation || !model.valid(model.add(st.Month, -step)) || !lo.IsZero() && !st.Month.After(lo)
		prev := style.navigationButton(c.Key("previous"), labels.previous, prevDisabled, true, cellSize, variant).Start(style.padding)
		if prev.Clicked() {
			setMonth(model.add(st.Month, -step))
		}
		nextDisabled := p.DisableNavigation || !model.valid(model.add(st.Month, n)) || !hi.IsZero() && !model.add(st.Month, n-1).Before(hi)
		next := style.navigationButton(c.Key("next"), labels.next, nextDisabled, false, cellSize, variant).End(style.padding)
		if next.Clicked() {
			setMonth(model.add(st.Month, step))
		}

		months := ui.Row(c).Gap(16).AlignItems(ui.Start)
		if p.VerticalMonths {
			months.Column()
		}
		// A caption can change the month while its grid is being built. Keep
		// this pass's grid identities and tab stop on the same visible view.
		viewMonth, activeMonth := st.Month, model.start(st.Cursor)
		lastMonth := model.add(viewMonth, n-1)
		months.Children(func() {
			for order := range n {
				index := order
				if p.ReverseMonths {
					index = n - 1 - order
				}
				month := model.add(viewMonth, index)
				ctx := c.Key(month.Format("2006-01"))
				active := activeMonth.Equal(month)
				grid := ui.Column(ctx).Gap(8).Role(ui.RoleGrid).ColumnCount(7).Multiselectable(multiple).TabStop(active).Label(model.label(locale, month, true))
				handle := ui.Local(grid, "calendar-grid-focus", func() ui.Handle { return ui.Handle{} })
				rtl := c.Direction() == ui.RightToLeft
				grid.Bind(handle).ObserveInput(st.observeGridInput).
					HandleInput(func(ev ui.InputEvent) bool { return st.gridInput(handle, month, rtl, p.WeekBoundaryKeys, ev) })
				if active {
					grid.Bind(&st.activeGrid)
					if autoFocus {
						grid.AutoFocus()
					}
					if st.FocusCursor || gridHadFocus && !sameDate(previousMonth, month) {
						grid.Focus()
						st.FocusCursor = false
					}
				}
				grid.Children(func() {
					if p.Caption != CalendarCaptionLabel {
						calendarCaption(ctx, month, index, p, style, loc, locale, labels, gridWidth, cellSize, setMonth)
					} else {
						ui.Row(ctx).Width(gridWidth).MinHeight(cellSize).PaddingX(cellSize).AlignItems(ui.Center).Justify(ui.Center).Margin(0, 0, 8, 0).Children(func() {
							style.captionText(ctx, model.label(locale, month, true), locale).MinWidth(0)
						})
					}
					first := firstWeekday
					ui.Row(ctx).Role(ui.RoleRow).Children(func() {
						if p.WeekNumbers {
							ui.Text(ctx, "#").Width(cellSize).FontSize(weekdayFont).TextColor(t.MutedForeground).TextAlign(ui.Center).Role(ui.RoleColumnHeader).Label(labels.week)
						}
						for i := range 7 {
							index := (int(first) + i) % 7
							ui.Text(ctx, readableWeekdays[index]).Width(cellSize).SingleLine().FontSize(weekdayFont).TextColor(t.MutedForeground).TextAlign(ui.Center).Role(ui.RoleColumnHeader).Label(weekdayNames[index])
						}
					})
					start := calendarWeekStart(month, first)
					weeks := (calendarDaysBetween(start, model.add(month, 1).AddDate(0, 0, -1)) + 7) / 7
					if p.FixedWeeks {
						weeks = 6
					}
					grid.RowCount(weeks + 1)
					if p.WeekNumbers {
						grid.ColumnCount(8)
					}
					for week := range weeks {
						ui.Row(ctx.Key(week)).AlignItems(ui.Center).Role(ui.RoleRow).RowIndex(week + 2).Children(func() {
							if p.WeekNumbers {
								date := start.AddDate(0, 0, week*7)
								num := model.week(date, first)
								if p.System == CalendarGregorian && p.FirstWeekContainsDate >= 1 && p.FirstWeekContainsDate <= 7 {
									num = calendarNumber(locale, calendarLocalWeek(date, first, p.FirstWeekContainsDate))
								}
								ui.Text(ctx, num).Width(cellSize).FontSize(weekdayFont).TextColor(t.MutedForeground).TextAlign(ui.Center).Role(ui.RoleRowHeader)
							}
							for weekday := range 7 {
								day := start.AddDate(0, 0, week*7+weekday)
								d := selection(day)
								d.Date = day
								d.Outside = !model.start(day).Equal(month)
								d.Disabled = disabledDay(day, p)
								d.Today = sameDate(day, c.Now().In(loc))
								// A date already rendered in a neighboring month is decorative here.
								duplicate := d.Outside && !model.start(day).Before(viewMonth) && !model.start(day).After(lastMonth)
								if !model.valid(day) || p.Hidden != nil && p.Hidden(day) || p.HideOutsideDays && d.Outside || duplicate {
									ui.Box(ctx.Key(dayKey(day))).Size(cellSize, cellSize).AccessHidden(true)
									continue
								}
								column := weekday + 1
								if p.WeekNumbers {
									column++
								}
								calendarDayButton(ctx, grid, st, p, style, d, column, locale, cellSize, commit)
							}
						})
					}
				})
			}
		})
		if p.Footer != nil {
			p.Footer()
		}
	})
	return root
}
func calendarMoveMonth(day time.Time, delta int) time.Time {
	last := time.Date(day.Year(), day.Month()+time.Month(delta)+1, 0, 0, 0, 0, 0, day.Location())
	return time.Date(last.Year(), last.Month(), min(day.Day(), last.Day()), 0, 0, 0, 0, day.Location())
}

func calendarDayButton(c *ui.Context, grid ui.Element, st *calendarState, p CalendarProps, style calendarStyle, d CalendarDay, column int, locale string, size float32, commit func(time.Time) bool) {
	t := theme.TokensOf(c)
	radius := t.Radius * style.radius
	model := modelFor(p.System)
	label := model.label(locale, d.Date, false)
	description := ""
	if p.DayDescription != nil {
		description = p.DayDescription(d)
	}
	slot := ui.Box(c.Key(dayKey(d.Date))).Size(size, size).Role(ui.RoleCell).Label(label).Description(description).AccessSelected(d.Selected).AccessDisabled(d.Disabled).ColumnIndex(column)
	if d.RangeStart || d.RangeEnd || d.RangeMiddle {
		slot.Background(t.Muted).Clip()
		firstColumn, lastColumn := 1, 7
		if p.WeekNumbers {
			firstColumn++
			lastColumn++
		}
		left, right := d.RangeStart || d.RangeMiddle && column == firstColumn, d.RangeEnd || d.RangeMiddle && column == lastColumn
		if c.Direction() == ui.RightToLeft {
			left, right = right, left
		}
		if left && !right {
			slot.Radius(radius, 0, 0, radius)
		} else if right && !left {
			slot.Radius(0, radius, radius, 0)
		} else if left && right {
			slot.Radius(radius)
		}
	}
	slot.Children(func() {
		cell := motion.ApplyTransition(c, ui.ButtonBase(c.Key("button")).Size(size, size).Radius(radius).
			FontSize(theme.ControlFontSize(c, 14, 0)).LineHeight(1).FontWeight(400).
			TabStop(false).FocusRing(false).Label(label).Description(description).Disabled(d.Disabled).Checked(d.Selected))
		switch {
		case d.RangeMiddle:
			cell.Radius(0).Background(t.Muted).TextColor(t.Foreground)
		case d.Selected:
			cell.Background(t.Primary).TextColor(t.PrimaryForeground)
		case d.Today || cell.Hovered() && !cell.IsDisabled():
			cell.Background(t.Muted).TextColor(t.Foreground)
		}
		if (d.Outside || d.Disabled) && !d.Selected {
			cell.TextColor(t.MutedForeground)
		}
		if d.Disabled {
			cell.DimDisabled(false).Opacity(.5).Cursor(ui.CursorNotAllowed)
		}
		if d.Today {
			cell.Current(ui.CurrentDate)
		}
		if sameDate(d.Date, st.Cursor) {
			grid.ActiveDescendant(slot)
			if grid.FocusVisible() {
				cell.Shadow(0, 0, 0, 3, t.Ring.Alpha(.5)).
					DrawOver(func(p *ui.Painter, bounds ui.Rect) { p.Stroke(bounds, t.Ring, radius, 1) })
			}
		}
		cell.Children(func() {
			if p.DayContent != nil {
				p.DayContent(c, d)
			} else {
				text := model.dayNumber(d.Date)
				if p.System == CalendarGregorian && p.Locale != "" {
					text = calendarNumber(locale, d.Date.Day())
				}
				ui.Text(c, text).FontFeatures("tnum")
			}
		})
		if cell.Clicked() {
			commit(d.Date)
			grid.Focus()
		}
	})
}

func calendarCaption(c *ui.Context, month time.Time, index int, p CalendarProps, style calendarStyle, loc *time.Location, locale string, labels calendarLabels, width, cellSize float32, setMonth func(time.Time)) {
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
	monthValue := strconv.Itoa(monthIndex)
	yearValue := strconv.Itoa(year)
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
	ui.Row(c).Width(width).MinWidth(0).MinHeight(cellSize).Gap(6).PaddingX(cellSize).
		AlignItems(ui.Center).Justify(ui.Center).Margin(0, 0, 8, 0).Children(func() {
		options := make([]control.Option, 12)
		for i := range options {
			candidate := model.date(year, i+1, 1, loc)
			options[i] = control.Option{Value: strconv.Itoa(i + 1), Label: months[i], Disabled: !lo.IsZero() && candidate.Before(lo) || !hi.IsZero() && candidate.After(hi)}
		}
		if p.Caption != CalendarCaptionDropdownYears {
			trigger := selectCaption(c.Key("month"), &monthValue, control.SelectProps{Label: labels.month, Options: options, Disabled: p.DisableNavigation,
				TriggerContent: func(child *ui.Context, option control.Option) {
					m, _ := strconv.Atoi(option.Value)
					title := option.Label
					if m >= 1 && m <= len(shortMonths) {
						title = shortMonths[m-1]
					}
					style.captionText(child, title, locale)
				},
			})
			if style.captionSelect(c, trigger).MinWidth(0).Shrink(1).Changed() {
				m, _ := strconv.Atoi(monthValue)
				setMonth(model.date(year, m-index, 1, loc))
			}
		} else {
			style.captionText(c, shortMonths[monthIndex-1], locale)
		}
		options = make([]control.Option, 0, max(0, lastYear-firstYear+1))
		for year := firstYear; year <= lastYear; year++ {
			options = append(options, control.Option{Value: strconv.Itoa(year), Label: yearLabel(year)})
		}
		if p.Caption != CalendarCaptionDropdownMonths {
			trigger := selectCaption(c.Key("year"), &yearValue, control.SelectProps{Label: labels.year, Options: options, Disabled: p.DisableNavigation,
				TriggerContent: func(child *ui.Context, option control.Option) { style.captionText(child, option.Label, locale) },
			})
			if style.captionSelect(c, trigger).MinWidth(0).Shrink(1).Changed() {
				year, _ := strconv.Atoi(yearValue)
				setMonth(model.date(year, monthIndex-index, 1, loc))
			}
		} else {
			style.captionText(c, yearLabel(year), locale)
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
type datePickerState struct {
	Open    bool
	Working time.Time
	Range   DateRange
	Clocks  DateRange
}

func DatePicker(c *ui.Context, date *time.Time, p DatePickerProps) ui.Element {
	if date == nil {
		panic("display: DatePicker requires a date pointer")
	}
	t := theme.TokensOf(c)
	root := ui.Column(c).Gap(8)
	state := ui.Local(root, "date-picker", func() datePickerState { return datePickerState{} })
	root.Children(func() {
		text := p.Placeholder
		if text == "" {
			text = "Pick a date"
		}
		format := p.Format
		if format == "" {
			format = "Jan 2, 2006"
		}
		loc := calendarLocation(p.Calendar, *date)
		if !date.IsZero() {
			text = date.In(loc).Format(format)
		}
		label := p.Label
		if label == "" {
			label = text
		}
		anchor := ui.ButtonBase(c).Padding(8, 12).Height(36).Radius(t.RadiusMD()).Border(1, t.Input).Disabled(p.Disabled).Label(label).Children(func() { ui.Text(c, text) })
		if anchor.Clicked() {
			state.Open = !state.Open
			if state.Open {
				state.Working = *date
			}
		}
		if p.Disabled {
			state.Open = false
			anchor.Opacity(.5)
		}
		anchor.Expanded(state.Open)
		panel := ui.PopoverBase(c, anchor, &state.Open, func(panel ui.Element) {
			panel.Background(t.Popover).TextColor(t.PopoverForeground).Padding(4).Margin(4, 0, 0, 0).Border(1, t.Border).Radius(t.Radius).Transition(motion.Popup(c)).Children(func() {
				if len(p.Presets) > 0 {
					ui.Row(c).Gap(4).Padding(8).Children(func() {
						for _, preset := range p.Presets {
							day := dateIn(preset.Date, loc)
							candidate := withCalendarDay(*date, day, loc)
							if ui.ButtonBase(c.Key(preset.Label)).Padding(6, 8).Radius(t.RadiusSM()).Disabled(preset.Disabled || day.IsZero() || unselectableDate(candidate, p.Calendar)).Children(func() { ui.Text(c, preset.Label) }).Clicked() {
								*date = candidate
								state.Open = false
								root.SetChanged()
								anchor.Focus()
							}
						}
					})
				}
				props := p.Calendar
				props.Browse = true
				props.AutoFocus = true
				if CalendarWith(c, &state.Working, props).Changed() {
					if !state.Working.IsZero() && unselectableDate(state.Working, p.Calendar) {
						state.Working = *date
						return
					}
					*date = state.Working
					state.Open = false
					root.SetChanged()
					anchor.Focus()
				}
			})
		})
		if panel.Dismissed() {
			anchor.Focus()
		}
		if p.ShowTime {
			label := p.TimeLabel
			if label == "" {
				label = "Time"
			}
			control.Label(c, label)
			working := date.In(loc)
			if date.IsZero() {
				working = c.Now().In(loc)
			}
			if ui.TimeInput(c, &working).Label(label).Disabled(p.Disabled || date.IsZero()).Invalid(!date.IsZero() && unselectableDate(working, p.Calendar)).Changed() && !unselectableDate(working, p.Calendar) {
				*date = working
				root.SetChanged()
			}
		}
	})
	return root
}

func DateRangePicker(c *ui.Context, date *DateRange, p DatePickerProps) ui.Element {
	if date == nil {
		panic("display: DateRangePicker requires a range pointer")
	}
	t := theme.TokensOf(c)
	root := ui.Column(c)
	state := ui.Local(root, "date-range-picker", func() datePickerState { return datePickerState{} })
	root.Children(func() {
		text := p.Placeholder
		if text == "" {
			text = "Pick a date range"
		}
		format := p.Format
		if format == "" {
			format = "Jan 2, 2006"
		}
		loc := calendarLocation(p.Calendar, date.From)
		if !date.From.IsZero() {
			text = date.From.In(loc).Format(format)
			if !date.To.IsZero() {
				text += " – " + date.To.In(loc).Format(format)
			}
		}
		label := p.Label
		if label == "" {
			label = text
		}
		anchor := ui.ButtonBase(c).Padding(8, 12).Height(36).Radius(t.RadiusMD()).Border(1, t.Input).Disabled(p.Disabled).Label(label).Children(func() { ui.Text(c, text) })
		if anchor.Clicked() {
			state.Open = !state.Open
			if state.Open {
				state.Range = *date
				state.Clocks = *date
			}
		}
		if p.Disabled {
			state.Open = false
			anchor.Opacity(.5)
		}
		anchor.Expanded(state.Open)
		panel := ui.PopoverBase(c, anchor, &state.Open, func(panel ui.Element) {
			panel.Background(t.Popover).TextColor(t.PopoverForeground).Padding(4).Margin(4, 0, 0, 0).Border(1, t.Border).Radius(t.Radius).Transition(motion.Popup(c)).Children(func() {
				if len(p.RangePresets) > 0 {
					ui.Row(c).Gap(4).Padding(8).Children(func() {
						for _, preset := range p.RangePresets {
							r := DateRange{From: dateIn(preset.Range.From, loc), To: dateIn(preset.Range.To, loc)}
							invalid := r.To.Before(r.From) || unselectableDate(r.From, p.Calendar) || unselectableDate(r.To, p.Calendar)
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
							if ui.ButtonBase(c.Key(preset.Label)).Padding(6, 8).Radius(t.RadiusSM()).Disabled(preset.Disabled || invalid).Children(func() { ui.Text(c, preset.Label) }).Clicked() {
								*date = r
								state.Range = r
								state.Open = false
								root.SetChanged()
								anchor.Focus()
							}
						}
					})
				}
				props := p.Calendar
				props.Browse = true
				props.AutoFocus = true
				if props.NumberOfMonths <= 0 {
					props.NumberOfMonths = 2
				}
				if CalendarRange(c, &state.Range, props).Changed() {
					next := state.Range
					if p.ShowTime {
						if !next.From.IsZero() {
							next.From = withCalendarDay(state.Clocks.From, next.From, loc)
						}
						if !next.To.IsZero() {
							next.To = withCalendarDay(state.Clocks.To, next.To, loc)
						}
					}
					*date = next
					state.Range = next
					root.SetChanged()
					if !date.From.IsZero() && !date.To.IsZero() {
						state.Open = false
						anchor.Focus()
					}
				}
			})
		})
		if panel.Dismissed() {
			anchor.Focus()
		}
		if p.ShowTime {
			ui.Row(c).Gap(12).Children(func() {
				for index, label := range []string{"Start time", "End time"} {
					value := &date.From
					if index == 1 {
						value = &date.To
					}
					working := dateIn(*value, loc)
					ui.Column(c.Key(index)).Gap(4).Children(func() {
						control.Label(c, label)
						if ui.TimeInput(c, &working).Label(label).Disabled(p.Disabled || value.IsZero()).Invalid(!value.IsZero() && unselectableDate(working, p.Calendar)).Changed() && !unselectableDate(working, p.Calendar) {
							candidate := *date
							if index == 0 {
								candidate.From = working
							} else {
								candidate.To = working
							}
							if !candidate.From.IsZero() && !candidate.To.IsZero() && candidate.To.Before(candidate.From) {
								return
							}
							*value = working
							state.Range = *date
							root.SetChanged()
						}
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
