package gallery

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/fonts"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type calendarCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*calendarRecipeDraft
}

type calendarRecipeDraft struct {
	date, month time.Time
	rangeValue  display.DateRange
	multiple    []time.Time
	times       [2]time.Time
	seconds     [2]float64
	bookedMonth time.Time
	open        bool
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

func (p *calendarCompositionPreviewState) draft(c *ui.Context) *calendarRecipeDraft {
	if p.drafts == nil {
		p.drafts = map[string]*calendarRecipeDraft{}
	}
	if draft := p.drafts[p.recipe]; draft != nil {
		return draft
	}
	now := c.Now().In(time.Local)
	draft := &calendarRecipeDraft{}
	date := func(month time.Month, day int) time.Time {
		return time.Date(now.Year(), month, day, 0, 0, 0, 0, now.Location())
	}
	setRange := func(month time.Month, day, distance int) {
		from := date(month, day)
		draft.rangeValue = display.DateRange{From: from, To: from.AddDate(0, 0, distance)}
	}
	switch p.recipe {
	case "demo", "usage", "rtl":
		draft.date = now
	case "persian":
		draft.date = time.Date(2025, time.June, 12, 0, 0, 0, 0, now.Location())
	case "range", "create-range":
		setRange(time.January, 12, 30)
	case "create-range-months":
		setRange(time.April, 12, 60)
	case "create-date-range":
		setRange(time.January, 20, 20)
	case "rates", "create-rates":
		setRange(time.December, 8, 10)
	case "presets", "create-presets":
		draft.date, draft.month = date(time.February, 12), date(now.Month(), 1)
	case "time", "create-time", "create-single":
		draft.date = date(now.Month(), 12)
		draft.times = [2]time.Time{
			time.Date(now.Year(), now.Month(), 12, 10, 30, 0, 0, now.Location()),
			time.Date(now.Year(), now.Month(), 12, 12, 30, 0, 0, now.Location()),
		}
	case "booked":
		draft.date, draft.bookedMonth = date(time.January, 6), date(time.January, 1)
	case "create-booked":
		draft.date, draft.bookedMonth = date(time.February, 3), date(time.February, 1)
	case "weeks":
		draft.date = date(time.January, 12)
	case "create-weeks":
		draft.date = date(time.February, 3)
	}
	p.drafts[p.recipe] = draft
	return draft
}

func (p *calendarCompositionPreviewState) view(c *ui.Context, host *desktop.Host, parent *mygo.Window, native bool) {
	if p.native != native && host != nil {
		for key, draft := range p.drafts {
			if draft.open {
				host.Close("source-calendar-" + key)
				draft.open = false
			}
		}
	}
	p.sourceRecipePicker.view(c, host, native, "source-calendar", "Calendar compositions", "Calendar configuration", "Calendar language", calendarCompositionRecipes,
		func(child *ui.Context) {
			body := ui.Column(child).FillWidth().MinWidth(0).AlignItems(ui.Center)
			width := ui.Local(body, "source-calendar-width", func() float32 { return 0 })
			body.Draw(func(_ *ui.Painter, r ui.Rect) {
				if *width != r.W {
					*width = r.W
					child.Invalidate()
				}
			})
			available := *width
			if available <= 0 {
				window, _ := child.Size()
				available = max(1, window-34)
			}
			body.Children(func() { p.draw(child, host, parent, p.draft(child), available) })
		})
}

func calendarSourceRate(date time.Time) string {
	if date.Weekday() == time.Sunday || date.Weekday() == time.Saturday {
		return "$120"
	}
	return "$100"
}

func (p *calendarCompositionPreviewState) calendarProps(c *ui.Context, d *calendarRecipeDraft, width float32) display.CalendarProps {
	props := display.CalendarProps{Label: tr(c, "Source calendar"), Location: time.Local, Month: &d.month, Browse: true, AlignSelf: ui.Center, WeekBoundaryKeys: true}
	if p.native {
		props.CaptionSelect = func(ctx *ui.Context, choice *string, options control.SelectProps) ui.Element {
			return control.NativeSelect(ctx, choice, options)
		}
	}
	size, columns := display.CalendarCellSize(c), float32(7)
	switch p.recipe {
	case "caption", "create-single", "create-date-dropdowns":
		props.Caption = display.CalendarCaptionDropdown
	case "rtl":
		props.Locale = map[string]string{"ar": "ar-SA", "he": "he-IL", "en": "en-US"}[p.language]
		props.Caption, size = display.CalendarCaptionDropdown, 36
	case "persian":
		props.System, props.Locale = display.CalendarPersian, "fa-IR"
	case "range", "create-range", "create-date-range":
		props.NumberOfMonths = 2
		if p.recipe == "create-range" {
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
		booked := tr(c, "Booked")
		props.DayDescription = func(day display.CalendarDay) string {
			if day.Disabled {
				return booked
			}
			return ""
		}
		props.DayContent = func(child *ui.Context, day display.CalendarDay) {
			text := ui.Text(child, i18n.FormatNumber(child.Locale(), day.Date.Day(), i18n.NumberOptions{Integer: true}))
			if day.Disabled {
				text.Strikethrough()
			}
		}
	case "rates", "create-rates":
		props.Caption, size = display.CalendarCaptionDropdown, 40
		if windowWidth, _ := c.Size(); windowWidth >= 768 {
			size = 48
		}
		rateLabel := tr(c, "Nightly rate %s")
		props.DayDescription = func(day display.CalendarDay) string {
			if day.Outside {
				return ""
			}
			return fmt.Sprintf(rateLabel, calendarSourceRate(day.Date))
		}
		props.DayContent = func(child *ui.Context, day display.CalendarDay) {
			ui.Column(child).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(child, i18n.FormatNumber(child.Locale(), day.Date.Day(), i18n.NumberOptions{Integer: true})).FontSize(13)
				if !day.Outside {
					ui.Text(child, calendarSourceRate(day.Date)).FontSize(9).Opacity(.8).SingleLine()
				}
			})
		}
	}
	props.CellSize = min(size, max(8, float32(math.Floor(float64((width-26)/columns)))))
	if n := props.NumberOfMonths; n > 1 {
		props.VerticalMonths = width < 26+float32(n)*7*props.CellSize+float32(n-1)*16
	}
	return props
}

func (p *calendarCompositionPreviewState) draw(c *ui.Context, h *desktop.Host, parent *mygo.Window, d *calendarRecipeDraft, width float32) {
	props := p.calendarProps(c, d, width)
	switch p.recipe {
	case "range", "create-range", "create-range-months", "rates", "create-rates":
		display.CalendarRange(c, &d.rangeValue, props)
	case "create-multiple":
		display.CalendarMultiple(c, &d.multiple, props)
	case "presets", "create-presets":
		p.presets(c, d, width)
	case "time", "create-time":
		p.timeInputs(c, d, width)
	case "create-date", "create-date-dropdowns", "create-date-range", "create-popover":
		p.popup(c, h, parent, d, width)
	case "create-card":
		display.CardWith(c, display.CardProps{Label: tr(c, "Calendar in Card"), Size: display.CardSmall}, display.CardSlots{Content: func(child *ui.Context) {
			display.CalendarWith(child, &d.date, p.calendarProps(child, d, width-34)).Border(0, ui.Transparent).Background(ui.Transparent)
		}})
	case "persian":
		font := fonts.Vazirmatn()
		roles := theme.FontsOf(c)
		if err := font.Register(); err == nil {
			roles.Body = font.Family()
		}
		theme.FontScope(c, roles).Column().Children(func() { display.CalendarWith(c, &d.date, props) })
	default:
		display.CalendarWith(c, &d.date, props)
	}
}

func (p *calendarCompositionPreviewState) presets(c *ui.Context, d *calendarRecipeDraft, width float32) {
	display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, "Calendar presets")}, display.CardSlots{
		Content: func(child *ui.Context) {
			display.CalendarWith(child, &d.date, p.calendarProps(child, d, min(width, 320)-34)).Border(0, ui.Transparent).Background(ui.Transparent)
		}, Footer: func(child *ui.Context) {
			ui.Row(child).FillWidth().Wrap().Gap(8).Children(func() {
				for _, preset := range []struct {
					label string
					days  int
				}{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}, {"In a week", 7}, {"In 2 weeks", 14}} {
					if control.Button(child.Key(preset.days), tr(child, preset.label), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Grow(1).Clicked() {
						d.date = child.Now().In(time.Local).AddDate(0, 0, preset.days)
						d.month = time.Date(d.date.Year(), d.date.Month(), 1, 0, 0, 0, 0, d.date.Location())
					}
				}
			})
		},
	}).MinWidth(0).MaxWidth(min(width, 320))
}

func (p *calendarCompositionPreviewState) timeInputs(c *ui.Context, d *calendarRecipeDraft, width float32) {
	display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, "Calendar with time")}, display.CardSlots{
		Content: func(child *ui.Context) {
			display.CalendarWith(child, &d.date, p.calendarProps(child, d, width-34)).Border(0, ui.Transparent).Background(ui.Transparent)
		}, Footer: func(child *ui.Context) {
			ui.Column(child).FillWidth().MinWidth(0).Gap(12).Children(func() {
				for i, heading := range []string{"Start Time", "End Time"} {
					label := tr(child, heading)
					control.Label(child, label)
					previewTimeWithSeconds(child.Key(i), &d.times[i], &d.seconds[i], label)
				}
			})
		},
	}).MinWidth(0).MaxWidth(min(width, 320))
}

func previewTimeWithSeconds(c *ui.Context, clock *time.Time, seconds *float64, label string) {
	ui.Row(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		control.TimeInput(c, clock, control.TimeInputProps{Label: label}).Grow(1).MinWidth(0)
		lo, hi := float64(0), float64(59)
		control.InputGroup(c, control.InputGroupProps{Suffix: "s"}, func() ui.Element {
			return control.NumberInput(c, seconds, control.NumberInputProps{Label: trf(c, "%s seconds", label), Min: &lo, Max: &hi,
				OnChange: func(value float64) { *seconds = math.Trunc(value) }})
		}).Width(76)
	})
}

func (p *calendarCompositionPreviewState) popup(c *ui.Context, h *desktop.Host, parent *mygo.Window, d *calendarRecipeDraft, width float32) {
	key := "source-calendar-" + p.recipe
	caption, label, icon := tr(c, "Pick a date"), tr(c, "Date"), outlined.CalendarToday()
	if !d.date.IsZero() {
		caption = i18n.FormatDate(c.Locale(), d.date, i18n.DateOptions{Skeleton: "yMMMMd"})
	}
	if p.recipe == "create-popover" {
		caption, label = tr(c, "Open Calendar"), tr(c, "Open Calendar")
	} else if p.recipe == "create-date-dropdowns" {
		icon = outlined.ExpandMore()
	} else if p.recipe == "create-date-range" {
		label = tr(c, "Date Picker Range")
		r := d.rangeValue
		if !r.To.IsZero() {
			caption = i18n.FormatDateRange(c.Locale(), r.From, r.To, i18n.DateOptions{Skeleton: "yMMMd"})
		} else if !r.From.IsZero() {
			caption = i18n.FormatDate(c.Locale(), r.From, i18n.DateOptions{Skeleton: "yMMMd"})
		}
	}
	button := control.ButtonProps{Label: label, Variant: control.Outline, Icon: icon}
	var anchor ui.Element
	if p.recipe == "create-popover" {
		anchor = control.Button(c, caption, button).MaxWidth(width)
	} else {
		ui.Column(c).Width(min(width, 288)).MinWidth(0).Gap(6).Children(func() {
			heading := control.Label(c, label)
			trailing := p.recipe == "create-date-dropdowns"
			if trailing {
				button.Icon = nil
			}
			anchor = control.Button(c, caption, button).FillWidth().Justify(ui.Start).LabelledBy(heading)
			if trailing {
				anchor.Children(func() {
					ui.Box(c).Grow(1)
					ui.Icon(c, icon).Size(16, 16).AccessHidden(true)
				})
			}
		})
	}
	if h == nil && !anchor.Clicked() {
		return
	}
	build := desktop.Popover
	if p.native {
		build = desktop.NativePopover
	}
	recipe := p.recipe
	settings := p.calendarProps(c, d, width)
	popupWidth, popupHeight := 36+int(7*settings.CellSize), 344
	if recipe == "create-date-dropdowns" {
		popupHeight += 56
	}
	if settings.NumberOfMonths > 1 {
		if settings.VerticalMonths {
			popupHeight = 680
		} else {
			popupWidth = 58 + int(14*settings.CellSize)
		}
	}
	zero := float32(0)
	if err := build(c, h, key, anchor, &d.open, desktop.PopoverProps{Label: label, Width: popupWidth, Height: popupHeight, FitContent: true,
		Placement: mygo.PlacementBottomStart, ContentPadding: &zero, Revision: uint64(popupWidth)}, func(child *ui.Context) {
		if recipe == "create-date-range" {
			calendar := display.CalendarRange(child, &d.rangeValue, settings).Border(0, ui.Transparent).Background(ui.Transparent)
			if calendar.Changed() && parent != nil {
				parent.Invalidate()
			}
			return
		}
		calendar := display.CalendarWith(child, &d.date, settings).Border(0, ui.Transparent).Background(ui.Transparent)
		if calendar.Changed() && parent != nil {
			parent.Invalidate()
		}
		if recipe == "create-date-dropdowns" {
			ui.Row(child).FillWidth().Padding(8).Children(func() {
				if control.Button(child, tr(child, "Done"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).FillWidth().Clicked() {
					d.open = false
					h.Close(key)
				}
			})
		}
	}); err != nil {
		p.popupError = err.Error()
	}
}
