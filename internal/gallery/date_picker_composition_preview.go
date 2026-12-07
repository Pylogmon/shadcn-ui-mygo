package gallery

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/datedemo"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const datePickerRecipeKey = "source-date-picker"

type datePickerCompositionPreviewState struct {
	sourceRecipePicker
	drafts     map[string]*datePickerRecipeDraft
	popupMount uint64
}

type datePickerRecipeDraft struct {
	date     *ui.Signal[time.Time]
	clock    *ui.Signal[time.Time]
	dates    *ui.Signal[display.DateRange]
	seconds  *ui.Signal[float64]
	input    display.DatePickerInputState
	popupKey string
}

var datePickerCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Date Picker demo (docs)"},
	{Value: "usage", Label: "Date Picker usage (docs)"},
	{Value: "basic", Label: "Basic Date Picker (docs)"},
	{Value: "range", Label: "Range Date Picker (docs)"},
	{Value: "dob", Label: "Birthday Date Picker (docs)"},
	{Value: "input", Label: "Editable Date Picker (docs)"},
	{Value: "time", Label: "Date and Time Picker (docs)"},
	{Value: "natural", Label: "Natural Language Date Picker (docs)"},
	{Value: "rtl", Label: "Translated Date Picker"},
}

func (p *datePickerCompositionPreviewState) draft(now time.Time) *datePickerRecipeDraft {
	if p.drafts == nil {
		p.drafts = make(map[string]*datePickerRecipeDraft)
	}
	if draft := p.drafts[signalField(&p.recipe).Get()]; draft != nil {
		return draft
	}
	draft := &datePickerRecipeDraft{}
	switch signalField(&p.recipe).Get() {
	case "range":
		from := time.Date(now.Year(), time.January, 20, 0, 0, 0, 0, now.Location())
		signalField(&draft.dates).Set(display.DateRange{From: from, To: from.AddDate(0, 0, 20)})
	case "input":
		signalField(&draft.date).Set(time.Date(2025, time.June, 1, 0, 0, 0, 0, now.Location()))
		draft.input = *display.NewDatePickerInputState("June 01, 2025", signalField(&draft.date).Get())
	case "natural":
		const initialText = "In 2 days"
		date, err := datedemo.Relative(initialText, now)
		draft.input = *display.NewDatePickerInputState(initialText, date)
		signalField(&draft.date).Set(date)
		if err != nil {
			draft.input.Error.Set(err.Error())
		}
	case "time":
		signalField(&draft.clock).Set(time.Date(now.Year(), now.Month(), now.Day(), 10, 30, 0, 0, now.Location()))
	}
	p.drafts[p.recipe.Get()] = draft
	return draft
}

func (p *datePickerCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.native != native && host != nil {
		for _, draft := range p.drafts {
			host.Close(draft.popupKey)
		}
	}
	p.sourceRecipePicker.view(host, native, datePickerRecipeKey, "Date Picker compositions", "Date Picker configuration", "Date Picker language", datePickerCompositionRecipes, func() {
		child := ui.Current()
		window := child.Size()
		body := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
		size := body.Size()
		available := func() float32 {
			limit := max(1, window.Get().Width-34)
			if width := size.Get().Width; width > 0 {
				return min(width, limit)
			}
			return limit
		}
		now := child.Now().In(time.Local)
		draft := p.draft(now)
		if host == nil {
			host = desktop.HostOf()
		}
		p.popupMount++
		key := fmt.Sprintf("%s-%s-%d", datePickerRecipeKey, p.recipe.Peek(), p.popupMount)
		draft.popupKey = key
		ui.OnCleanup(func() {
			if draft.popupKey == key {
				draft.popupKey = ""
			}
		})
		body.Children(func() {
			switch p.recipe.Peek() {
			case "input", "natural":
				p.editable(host, draft, now, available)
			case "time":
				ui.Row().Style(s.MaxWidth(320), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(12)).Children(func() {
					p.selectDate(host, draft, available)
					label := tr("Time")
					ui.Column().Style(s.Width(func() float32 { return min(176, available()) }), s.MinWidth(0), s.Gap(7)).Children(func() {
						control.Label(label)
						previewTimeWithSeconds(signalField(&draft.clock), signalField(&draft.seconds), label)
					})
				})
			default:
				p.selectDate(host, draft, available)
			}
		})
	})
}

func datePickerPreviewCalendar(width func() float32, maxCell float32) display.CalendarProps {
	return display.CalendarProps{Label: tr("Source calendar"), Location: time.Local, WeekBoundaryKeys: true,
		CellSizeSource: func() float32 { return min(maxCell, max(8, float32(math.Floor(float64((width()-26)/7))))) }}
}

func (p *datePickerCompositionPreviewState) selectDate(host *desktop.Host, draft *datePickerRecipeDraft, width func() float32) {
	c := ui.Current()
	recipe := p.recipe.Peek()
	label, placeholder, locale := "", tr("Pick a date"), c.Locale()
	triggerWidth, popupWidth, popupHeight := float32(212), 260, 300
	calendar := datePickerPreviewCalendar(width, display.CalendarCellSize())
	var leading, trailing *ui.SVG
	keepOpen, rangeMode := true, recipe == "range"
	var rangeWidth float32
	if rangeMode {
		label, triggerWidth, leading = tr("Date Picker Range"), 240, outlined.CalendarToday()
		calendar.NumberOfMonths = 2
		calendar.ExtendRange = true
		rangeWidth = 58 + 14*display.CalendarCellSize()
		calendar.VerticalMonthsSource = func() bool { return width() < rangeWidth }
	}
	formatOptions := i18n.DateOptions{Skeleton: "yMMMMd"}
	switch recipe {
	case "demo":
		trailing = outlined.ExpandMore()
	case "usage":
		leading, triggerWidth = outlined.CalendarToday(), 192
	case "basic":
		label, triggerWidth = tr("Date"), 176
	case "range":
		formatOptions.Skeleton = "yMMMd"
	case "dob":
		label, triggerWidth, keepOpen = tr("Date of birth"), 176, false
		placeholder, calendar.Caption = tr("Select date"), display.CalendarCaptionDropdown
		formatOptions.Skeleton = "yMd"
	case "time":
		label, triggerWidth, keepOpen = tr("Date"), 128, false
		placeholder, calendar.Caption, trailing = tr("Select date"), display.CalendarCaptionDropdown, outlined.ExpandMore()
	case "rtl":
		trailing = outlined.ExpandMore()
		locale = map[string]string{"ar": "ar-SA", "he": "he-IL", "en": "en-US"}[signalField(&p.language).Get()]
		placeholder = map[string]string{"ar": "اختر تاريخًا", "he": "בחר תאריך", "en": "Pick a date"}[signalField(&p.language).Get()]
		calendar = datePickerPreviewCalendar(width, 36)
		calendar.Locale = locale
		sunday := time.Sunday
		calendar.WeekStartsOn = &sunday
		popupWidth = 284
	}
	pl := mygo.PlacementBottomStart
	if c.Direction() == ui.RightToLeft {
		pl = mygo.PlacementBottomEnd
	}
	zero := float32(0)
	popupSize := func() (int, int) {
		available := int(width())
		if rangeMode {
			if calendar.VerticalMonthsSource() {
				return min(popupWidth, available), 560
			}
			return int(rangeWidth), popupHeight
		}
		return min(popupWidth, available), popupHeight
	}
	if host == nil {
		props := display.DatePickerProps{Label: label, Placeholder: placeholder, Calendar: calendar}
		if rangeMode {
			display.DateRangePicker(signalField(&draft.dates), props)
		} else {
			display.DatePicker(signalField(&draft.date), props)
		}
		return
	}
	pixelWidth, pixelHeight := popupSize()
	props := desktop.DatePickerProps{Placeholder: placeholder, Label: label, Calendar: calendar,
		FormatDate:       func(value time.Time) string { return datePickerTriggerDate(locale, value, formatOptions) },
		KeepOpenOnSelect: keepOpen, LiveRange: rangeMode,
		Popup: desktop.PopoverProps{Label: calendar.Label, Placement: pl, Width: pixelWidth, Height: pixelHeight, Size: popupSize, ContentPadding: &zero},
	}
	actualWidth := func() float32 { return min(width(), triggerWidth) }
	root := ui.Column().Style(s.Width(actualWidth), s.MinWidth(0), s.Gap(7))
	root.Children(func() {
		var heading ui.Element
		if label != "" {
			heading = control.Label(label)
		}
		props.BuildTrigger = func(text func() string) ui.Element {
			button := control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Outline}).Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.FontWeight(400))
			if heading.Valid() {
				button.LabelledBy(heading)
			}
			fontSize := theme.ControlFontSize(14, 0)
			textWidth := func() float32 { return ui.ShapeText(text(), s.Of(s.FontSize(fontSize), s.FontWeight(400)), 0).Width }
			captionInset := float32(20)
			if leading != nil || trailing != nil {
				captionInset += 22
			}
			wrap := func() bool { return textWidth() > actualWidth()-captionInset }
			button.Style(s.When(wrap, s.Height(max(48, fontSize*(40.0/14)+8))))
			return button.Children(func() {
				if leading != nil {
					ui.Icon(leading).Style(s.Width(16), s.Height(16), s.NoShrink(true)).AccessHidden(true)
				}
				caption := ui.Text(text).Style(s.MinWidth(0), s.When(wrap, s.MaxLines(2)), s.SingleLine(func() bool { return !wrap() }))
				if recipe == "demo" || recipe == "usage" || recipe == "rtl" {
					date := signalField(&draft.date)
					caption.Style(s.When(func() bool { return date.Get().IsZero() }, s.TextColor(theme.TokensOf().MutedForeground)))
				}
				if trailing != nil {
					caption.Style(s.Grow(1))
					ui.Icon(trailing).Style(s.Width(16), s.Height(16), s.NoShrink(true)).AccessHidden(true)
				}
			})
		}
		key := draft.popupKey
		var err error
		if rangeMode {
			build := desktop.DateRangePicker
			if p.native {
				build = desktop.NativeDateRangePicker
			}
			_, err = build(host, key, signalField(&draft.dates), props)
		} else {
			build := desktop.DatePicker
			if p.native {
				build = desktop.NativeDatePicker
			}
			_, err = build(host, key, signalField(&draft.date), props)
		}
		if err != nil {
			p.popupError = err.Error()
		}
	})
}

func datePickerTriggerDate(locale string, date time.Time, options i18n.DateOptions) string {
	language, _, _ := strings.Cut(strings.ToLower(locale), "-")
	if language == "" || language == "en" {
		switch options.Skeleton {
		case "yMMMd":
			return date.Format("Jan 02, 2006")
		case "yMMMMd":
			day := date.Day()
			suffix := "th"
			if day < 11 || day > 13 {
				switch day % 10 {
				case 1:
					suffix = "st"
				case 2:
					suffix = "nd"
				case 3:
					suffix = "rd"
				}
			}
			return fmt.Sprintf("%s %d%s, %d", date.Month(), day, suffix, date.Year())
		}
	}
	return i18n.FormatDate(locale, date, options)
}

func (p *datePickerCompositionPreviewState) editable(host *desktop.Host, draft *datePickerRecipeDraft, now time.Time, width func() float32) {
	natural := signalField(&p.recipe).Get() == "natural"
	label, placeholder := tr("Subscription Date"), "June 01, 2025"
	fieldWidth := float32(192)
	calendar := datePickerPreviewCalendar(width, display.CalendarCellSize())
	parse := func(text string) (time.Time, error) { return datedemo.Exact(text, now.Location()) }
	parseError := tr("Enter a date like June 01, 2025 or 2025-06-01.")
	props := display.DatePickerInputProps{TriggerLabel: tr("Select date")}
	if natural {
		label, placeholder, fieldWidth = tr("Schedule Date"), tr("Tomorrow or next week"), 320
		parse = func(text string) (time.Time, error) { return datedemo.Relative(text, now) }
		parseError = tr("Enter a date or a phrase like tomorrow or next week.")
		gap, offset := float32(8), float32(0)
		props.SideOffset, props.AlignOffset = &gap, &offset
		calendar.Caption = display.CalendarCaptionDropdown
	}
	props.Input = control.InputProps{Label: label, Placeholder: placeholder}
	props.Calendar = calendar
	props.Parse = func(text string) (time.Time, error) {
		value, err := parse(text)
		if err != nil {
			return time.Time{}, errors.New(parseError)
		}
		return value, nil
	}
	ui.Column().Style(s.Width(func() float32 { return min(width(), fieldWidth) }), s.MinWidth(0), s.Gap(8)).Children(func() {
		control.Field(control.FieldProps{Label: label}, func() ui.Element {
			if host == nil {
				return display.DatePickerInput(signalField(&draft.date), &draft.input, props).Root
			}
			build := desktop.DatePickerInput
			if p.native {
				build = desktop.NativeDatePickerInput
			}
			parts, err := build(host, draft.popupKey, signalField(&draft.date), &draft.input, desktop.DatePickerInputProps{
				DatePickerInputProps: props, Popup: desktop.PopoverProps{Width: min(260, int(width()))},
			})
			if err != nil {
				p.popupError = err.Error()
			}
			return parts.Root
		})
		ui.Show(func() bool { return draft.input.Error.Get() != "" }, func() {
			ui.Text(draft.input.Error).Role(ui.RoleAlert).Style(s.FontSize(14), s.TextColor(theme.TokensOf().Destructive))
		})
		if natural {
			date := signalField(&draft.date)
			format := tr("Your post will be published on %s.")
			ui.Show(func() bool { return !date.Get().IsZero() }, func() {
				ui.Text(func() string { return fmt.Sprintf(format, date.Get().Format("January 02, 2006")) }).
					Role(ui.RoleStatus).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
			})
		}
	})
}
