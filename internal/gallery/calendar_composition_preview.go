package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/fonts"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type calendarCompositionPreviewState struct {
	sourceRecipePicker
	drafts     map[string]*calendarRecipeDraft
	popupMount uint64
}

type calendarRecipeDraft struct {
	date, month *ui.Signal[time.Time]
	rangeValue  *ui.Signal[display.DateRange]
	multiple    *ui.Signal[[]time.Time]
	times       [2]*ui.Signal[time.Time]
	seconds     [2]*ui.Signal[float64]
	bookedMonth time.Time
	open        *ui.Signal[bool]
	popupKey    string
}

var calendarCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Calendar demo (docs)"},
	{Value: "usage", Label: "Calendar usage (docs)"},
	{Value: "persian", Label: "Persian Calendar (docs)"},
	{Value: "timezone", Label: "Calendar with Time Zone (docs)"},
	{Value: "basic", Label: "Basic Calendar (docs)"},
	{Value: "range", Label: "Range Calendar (docs)"},
	{Value: "caption", Label: "Calendar Month and Year (docs)"},
	{Value: "presets", Label: "Calendar Presets (docs)"},
	{Value: "time", Label: "Calendar with Time (docs)"},
	{Value: "booked", Label: "Calendar Booked Dates (docs)"},
	{Value: "rates", Label: "Calendar Custom Cell Size (docs)"},
	{Value: "weeks", Label: "Calendar Week Numbers (docs)"},
	{Value: "rtl", Label: "Translated Calendar"},
	{Value: "create-single", Label: "Create: Single Calendar"},
	{Value: "create-multiple", Label: "Create: Multiple Calendar"},
	{Value: "create-weeks", Label: "Create: Calendar Week Numbers"},
	{Value: "create-booked", Label: "Create: Calendar Booked Dates"},
	{Value: "create-range", Label: "Create: Range Calendar"},
	{Value: "create-range-months", Label: "Create: Three-Month Range Calendar"},
	{Value: "create-time", Label: "Create: Calendar with Time"},
	{Value: "create-presets", Label: "Create: Calendar Presets"},
	{Value: "create-rates", Label: "Create: Calendar Custom Days"},
	{Value: "create-date", Label: "Create: Date Picker Simple"},
	{Value: "create-date-dropdowns", Label: "Create: Date Picker with Dropdowns"},
	{Value: "create-date-range", Label: "Create: Date Picker Range"},
	{Value: "create-card", Label: "Create: Calendar in Card"},
	{Value: "create-popover", Label: "Create: Calendar in Popover"},
}

func (p *calendarCompositionPreviewState) draft() *calendarRecipeDraft {
	c := ui.Current()
	if p.drafts == nil {
		p.drafts = map[string]*calendarRecipeDraft{}
	}
	if draft := p.drafts[signalField(&p.recipe).Get()]; draft != nil {
		return draft
	}
	now := c.Now().In(time.Local)
	draft := &calendarRecipeDraft{}
	date := func(month time.Month, day int) time.Time {
		return time.Date(now.Year(), month, day, 0, 0, 0, 0, now.Location())
	}
	setRange := func(month time.Month, day, distance int) {
		from := date(month, day)
		signalField(&draft.rangeValue).Set(display.DateRange{From: from, To: from.AddDate(0, 0, distance)})
	}
	switch signalField(&p.recipe).Get() {
	case "demo", "usage", "rtl":
		signalField(&draft.date).Set(now)
	case "persian":
		signalField(&draft.date).Set(time.Date(2025, time.June, 12, 0, 0, 0, 0, now.Location()))
	case "range", "create-range":
		setRange(time.January, 12, 30)
	case "create-range-months":
		setRange(time.April, 12, 60)
	case "create-date-range":
		setRange(time.January, 20, 20)
	case "rates", "create-rates":
		setRange(time.December, 8, 10)
	case "presets", "create-presets":
		{
			next0, next1 := date(time.February, 12), date(now.Month(), 1)
			signalField(&draft.date).Set(next0)
			signalField(&draft.month).Set(next1)
		}
	case "time", "create-time", "create-single":
		signalField(&draft.date).Set(date(now.Month(), 12))
		draft.times = [2]*ui.Signal[time.Time]{
			ui.NewSignal(time.Time(time.Date(now.Year(), now.Month(), 12, 10, 30, 0, 0, now.Location()))),
			ui.NewSignal(time.Time(time.Date(now.Year(), now.Month(), 12, 12, 30, 0, 0, now.Location()))),
		}
	case "booked":
		{
			next0, next1 := date(time.January, 6), date(time.January, 1)
			signalField(&draft.date).Set(next0)
			draft.bookedMonth = next1
		}
	case "create-booked":
		{
			next0, next1 := date(time.February, 3), date(time.February, 1)
			signalField(&draft.date).Set(next0)
			draft.bookedMonth = next1
		}
	case "weeks":
		signalField(&draft.date).Set(date(time.January, 12))
	case "create-weeks":
		signalField(&draft.date).Set(date(time.February, 3))
	}
	p.drafts[p.recipe.Get()] = draft
	return draft
}

func (p *calendarCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.native != native && host != nil {
		for _, draft := range p.drafts {
			if signalField(&draft.open).Get() {
				host.Close(draft.popupKey)
				signalField(&draft.open).Set(false)
			}
		}
	}
	p.sourceRecipePicker.view(host, native, "source-calendar", "Calendar compositions", "Calendar configuration", "Calendar language", calendarCompositionRecipes,
		func() {
			window := ui.Current().Size()
			body := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
			size := body.Size()
			available := func() float32 {
				limit := max(1, window.Get().Width-34)
				if width := size.Get().Width; width > 0 {
					return min(width, limit)
				}
				return limit
			}
			body.Children(func() { p.draw(host, p.draft(), available) })
		})
}

func calendarSourceRate(date time.Time) string {
	if date.Weekday() == time.Sunday || date.Weekday() == time.Saturday {
		return "$120"
	}
	return "$100"
}

func (p *calendarCompositionPreviewState) calendarProps(d *calendarRecipeDraft, width func() float32) display.CalendarProps {
	c := ui.Current()
	props := display.CalendarProps{Label: tr("Source calendar"), Location: time.Local, Month: signalField(&d.month), Browse: true, AlignSelf: s.Center, WeekBoundaryKeys: true}
	if p.native {
		props.CaptionSelect = func(choice *ui.Signal[string], options control.SelectProps) ui.Element {
			return control.NativeSelect(choice, options)
		}
	}
	size, columns := display.CalendarCellSize(), float32(7)
	recipe := p.recipe.Peek()
	switch recipe {
	case "caption", "create-single", "create-date-dropdowns":
		props.Caption = display.CalendarCaptionDropdown
	case "rtl":
		props.Locale = map[string]string{"ar": "ar-SA", "he": "he-IL", "en": "en-US"}[signalField(&p.language).Get()]
		props.Caption, size = display.CalendarCaptionDropdown, 36
	case "persian":
		props.System, props.Locale = display.CalendarPersian, "fa-IR"
	case "range", "create-range", "create-date-range":
		props.NumberOfMonths = 2
		if recipe == "create-range" {
			now := c.Now().In(time.Local)
			first := time.Date(1900, 1, 1, 0, 0, 0, 0, time.Local)
			props.Disabled = func(day time.Time) bool { return day.Before(first) || day.After(now) }
		}
	case "create-range-months":
		props.Locale, props.NumberOfMonths, props.FixedWeeks = "es-ES", 3, true
	case "presets", "create-presets":
		props.FixedWeeks, size = true, 38
	case "weeks", "create-weeks":
		props.Locale, props.WeekNumbers, props.FirstWeekContainsDate, columns = "en-US", true, 1, 8
	case "booked", "create-booked":
		props.Disabled = func(day time.Time) bool {
			return day.Year() == d.bookedMonth.Year() && day.Month() == d.bookedMonth.Month() && day.Day() >= 12 && day.Day() <= 26
		}
		booked := tr("Booked")
		props.DayDescription = func(day display.CalendarDay) string {
			if day.Disabled {
				return booked
			}
			return ""
		}
		props.DayContent = func(day display.CalendarDay) {
			child := ui.Current()
			text := ui.Text(i18n.FormatNumber(child.Locale(), day.Date.Day(), i18n.NumberOptions{Integer: true}))
			if day.Disabled {
				text.Style(s.Strikethrough(true))
			}
		}
	case "rates", "create-rates":
		props.Caption, size = display.CalendarCaptionDropdown, 40
		rateLabel := tr("Nightly rate %s")
		props.DayDescription = func(day display.CalendarDay) string {
			if day.Outside {
				return ""
			}
			return fmt.Sprintf(rateLabel, calendarSourceRate(day.Date))
		}
		props.DayContent = func(day display.CalendarDay) {
			child := ui.Current()
			ui.Column().Style(s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(i18n.FormatNumber(child.Locale(), day.Date.Day(), i18n.NumberOptions{Integer: true})).Style(s.FontSize(13))
				if !day.Outside {
					ui.Text(calendarSourceRate(day.Date)).Style(s.FontSize(9), s.Opacity(.8), s.SingleLine(true))
				}
			})
		}
	}
	window := c.Size()
	props.CellSizeSource = func() float32 {
		preferred := size
		if (recipe == "rates" || recipe == "create-rates") && window.Get().Width >= 768 {
			preferred = 48
		}
		return min(preferred, max(8, float32(math.Floor(float64((width()-26)/columns)))))
	}
	if n := props.NumberOfMonths; n > 1 {
		props.VerticalMonthsSource = func() bool { return width() < 26+float32(n)*7*props.CellSizeSource()+float32(n-1)*16 }
	}
	return props
}

func (p *calendarCompositionPreviewState) draw(h *desktop.Host, d *calendarRecipeDraft, width func() float32) {
	props := p.calendarProps(d, width)
	switch signalField(&p.recipe).Get() {
	case "range", "create-range", "create-range-months", "rates", "create-rates":
		display.CalendarRange(signalField(&d.rangeValue), props)
	case "create-multiple":
		display.CalendarMultiple(signalField(&d.multiple), props)
	case "presets", "create-presets":
		p.presets(d, width)
	case "time", "create-time":
		p.timeInputs(d, width)
	case "create-date", "create-date-dropdowns", "create-date-range", "create-popover":
		p.popup(h, d, width)
	case "create-card":
		display.CardWith(display.CardProps{Label: tr("Calendar in Card"), Size: display.CardSmall}, display.CardSlots{Content: func() {
			display.CalendarWith(signalField(&d.date), p.calendarProps(d, func() float32 { return width() - 34 })).Style(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent))
		}})
	case "persian":
		font := fonts.Vazirmatn()
		roles := theme.FontsOf()
		if err := font.Register(); err == nil {
			roles.Body = font.Family()
		}
		theme.FontScope(roles).Style(s.Direction(s.Vertical)).Children(func() { display.CalendarWith(signalField(&d.date), props) })
	default:
		display.CalendarWith(signalField(&d.date), props)
	}
}

func (p *calendarCompositionPreviewState) presets(d *calendarRecipeDraft, width func() float32) {
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Calendar presets")}, display.CardSlots{
		Content: func() {
			display.CalendarWith(signalField(&d.date), p.calendarProps(d, func() float32 { return min(width(), 320) - 34 })).Style(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent))
		}, Footer: func() {
			child := ui.Current()
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
				for _, preset := range []struct {
					label string
					days  int
				}{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}, {"In a week", 7}, {"In 2 weeks", 14}} {
					control.Button(tr(preset.label), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Key(preset.days).Style(s.Grow(1)).OnClick(func() {
						signalField(&d.date).Set(child.Now().In(time.Local).AddDate(0, 0, preset.days))
						signalField(&d.month).Set(time.Date(signalField(&d.date).Get().Year(), signalField(&d.date).Get().Month(), 1, 0, 0, 0, 0, signalField(&d.date).Get().Location()))
					})
				}
			})
		},
	}).Style(s.MinWidth(0), s.MaxWidth(func() float32 { return min(width(), 320) }))
}

func (p *calendarCompositionPreviewState) timeInputs(d *calendarRecipeDraft, width func() float32) {
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Calendar with time")}, display.CardSlots{
		Content: func() {
			display.CalendarWith(signalField(&d.date), p.calendarProps(d, func() float32 { return min(width(), 320) - 34 })).Style(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent))
		}, Footer: func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Children(func() {
				for i, heading := range []string{"Start Time", "End Time"} {
					label := tr(heading)
					control.Label(label)
					previewTimeWithSeconds(signalField(&d.times[i]), signalField(&d.seconds[i]), label)
				}
			})
		},
	}).Style(s.MinWidth(0), s.MaxWidth(func() float32 { return min(width(), 320) }))
}

func previewTimeWithSeconds(clock *ui.Signal[time.Time], seconds *ui.Signal[float64], label string) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
		control.TimeInput(clock, control.TimeInputProps{Label: label}).Style(s.Grow(1), s.MinWidth(0))
		lo, hi := float64(0), float64(59)
		control.InputGroup(control.InputGroupProps{Suffix: "s"}, func() ui.Element {
			return control.NumberInput(seconds, control.NumberInputProps{Label: trf("%s seconds", label), Min: &lo, Max: &hi,
				OnChange: func(value float64) { seconds.Set(math.Trunc(value)) }})
		}).Style(s.Width(76))
	})
}

func (p *calendarCompositionPreviewState) popup(h *desktop.Host, d *calendarRecipeDraft, width func() float32) {
	window := ui.Current()
	recipe := p.recipe.Peek()
	p.popupMount++
	key := fmt.Sprintf("source-calendar-%s-%d", recipe, p.popupMount)
	d.popupKey = key
	date, selectedRange := signalField(&d.date), signalField(&d.rangeValue)
	open := signalField(&d.open)
	ui.OnCleanup(func() {
		if d.popupKey == key {
			d.popupKey = ""
			open.Set(false)
		}
	})
	placeholder, label, icon := tr("Pick a date"), tr("Date"), outlined.CalendarToday()
	if recipe == "create-popover" {
		placeholder, label = tr("Open Calendar"), tr("Open Calendar")
	} else if recipe == "create-date-dropdowns" {
		icon = outlined.ExpandMore()
	} else if recipe == "create-date-range" {
		label = tr("Date Picker Range")
	}
	caption := func() string {
		locale := window.Locale()
		switch recipe {
		case "create-date-range":
			current := selectedRange.Get()
			if !current.To.IsZero() {
				return i18n.FormatDateRange(locale, current.From, current.To, i18n.DateOptions{Skeleton: "yMMMd"})
			}
			if !current.From.IsZero() {
				return i18n.FormatDate(locale, current.From, i18n.DateOptions{Skeleton: "yMMMd"})
			}
		case "create-popover":
		default:
			if value := date.Get(); !value.IsZero() {
				return i18n.FormatDate(locale, value, i18n.DateOptions{Skeleton: "yMMMMd"})
			}
		}
		return placeholder
	}
	trailing := recipe == "create-date-dropdowns"
	button := control.ButtonProps{Label: label, Variant: control.Outline, Icon: icon}
	if trailing {
		button.Icon = nil
	}
	makeAnchor := func() ui.Element {
		anchor := control.StyleButton(ui.ButtonBase(), "", button)
		return anchor.Children(func() {
			ui.Text(caption).Style(s.SingleLine(true), s.MinWidth(0)).AccessHidden(true)
			if trailing {
				ui.Box().Style(s.Grow(1))
				ui.Icon(icon).Style(s.Width(16), s.Height(16)).AccessHidden(true)
			}
		})
	}
	var anchor ui.Element
	if recipe == "create-popover" {
		anchor = makeAnchor().Style(s.MaxWidth(width))
	} else {
		ui.Column().Style(s.Width(func() float32 { return min(width(), 288) }), s.MinWidth(0), s.Gap(6)).Children(func() {
			heading := control.Label(label)
			anchor = makeAnchor().Style(s.Width(s.Fill), s.Justify(s.Start)).LabelledBy(heading)
		})
	}
	settings := p.calendarProps(d, width)
	popupSize := func() (int, int) {
		cell := settings.CellSizeSource()
		popupWidth, popupHeight := 36+int(7*cell), 344
		if recipe == "create-date-dropdowns" {
			popupHeight += 56
		}
		if settings.NumberOfMonths > 1 {
			if settings.VerticalMonthsSource() {
				popupHeight = 680
			} else {
				popupWidth = 58 + int(14*cell)
			}
		}
		return popupWidth, popupHeight
	}
	if h == nil {
		h = desktop.HostOf()
	}
	content := func() {
		clear := s.Of(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Background(s.Transparent))
		if recipe == "create-date-range" {
			display.CalendarRange(selectedRange, settings).Style(clear)
			return
		}
		display.CalendarWith(date, settings).Style(clear)
		if recipe == "create-date-dropdowns" {
			ui.Row().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
				control.Button(tr("Done"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Style(s.Width(s.Fill)).OnClick(func() {
					if h != nil {
						h.Close(key)
					} else {
						open.Set(false)
						anchor.Focus()
					}
				})
			})
		}
	}
	popupWidth, popupHeight := popupSize()
	if h == nil {
		overlay.InWindowPopover(anchor, open, overlay.PopoverProps{Width: float32(popupWidth)}, content)
		return
	}
	build := desktop.Popover
	if p.native {
		build = desktop.NativePopover
	}
	zero := float32(0)
	if err := build(h, key, anchor, open, desktop.PopoverProps{Label: label, Width: popupWidth, Height: popupHeight, Size: popupSize,
		FitContent: true, Placement: mygo.PlacementBottomStart, ContentPadding: &zero}, content); err != nil {
		p.popupError = err.Error()
	}
}
