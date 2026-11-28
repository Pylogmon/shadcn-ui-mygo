package gallery

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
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
	drafts map[string]*datePickerRecipeDraft
}

type datePickerRecipeDraft struct {
	date, clock time.Time
	dates       display.DateRange
	seconds     float64
	input       display.DatePickerInputState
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
	if draft := p.drafts[p.recipe]; draft != nil {
		return draft
	}
	draft := &datePickerRecipeDraft{}
	switch p.recipe {
	case "range":
		from := time.Date(now.Year(), time.January, 20, 0, 0, 0, 0, now.Location())
		draft.dates = display.DateRange{From: from, To: from.AddDate(0, 0, 20)}
	case "input":
		draft.date = time.Date(2025, time.June, 1, 0, 0, 0, 0, now.Location())
		draft.input = display.DatePickerInputState{Text: "June 01, 2025", Month: draft.date}
	case "natural":
		draft.input.Text = "In 2 days"
		date, err := datedemo.Relative(draft.input.Text, now)
		if err != nil {
			draft.input.Error = err.Error()
		}
		draft.date, draft.input.Month = date, date
	case "time":
		draft.clock = time.Date(now.Year(), now.Month(), now.Day(), 10, 30, 0, 0, now.Location())
	}
	p.drafts[p.recipe] = draft
	return draft
}

func (p *datePickerCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.native != native && host != nil {
		for recipe := range p.drafts {
			host.Close(datePickerRecipeKey + "-" + recipe)
		}
	}
	p.sourceRecipePicker.view(c, host, native, datePickerRecipeKey, "Date Picker compositions", "Date Picker configuration", "Date Picker language", datePickerCompositionRecipes, func(child *ui.Context) {
		body := ui.Column(child).FillWidth().MinWidth(0).AlignItems(ui.Center)
		width := ui.Local(body, "date-picker-width", func() float32 { return 0 })
		body.Draw(func(_ *ui.Painter, bounds ui.Rect) {
			if *width != bounds.W {
				*width = bounds.W
				child.Invalidate()
			}
		})
		available := *width
		if available <= 0 {
			window, _ := child.Size()
			available = max(1, window-34)
		}
		now := child.Now().In(time.Local)
		draft := p.draft(now)
		body.Children(func() {
			switch p.recipe {
			case "input", "natural":
				p.editable(child, host, draft, now, available)
			case "time":
				ui.Row(child).MaxWidth(320).FillWidth().MinWidth(0).Wrap().Gap(12).Children(func() {
					p.selectDate(child, host, draft, available)
					label := tr(child, "Time")
					ui.Column(child).Width(min(176, available)).MinWidth(0).Gap(7).Children(func() {
						control.Label(child, label)
						previewTimeWithSeconds(child, &draft.clock, &draft.seconds, label)
					})
				})
			default:
				p.selectDate(child, host, draft, available)
			}
		})
	})
}

func datePickerPreviewCalendar(c *ui.Context, width, maxCell float32) display.CalendarProps {
	return display.CalendarProps{Label: tr(c, "Source calendar"), Location: time.Local, WeekBoundaryKeys: true,
		CellSize: min(maxCell, max(8, float32(math.Floor(float64((width-26)/7)))))}
}

func (p *datePickerCompositionPreviewState) selectDate(c *ui.Context, host *desktop.Host, draft *datePickerRecipeDraft, width float32) {
	label, placeholder, locale := "", tr(c, "Pick a date"), c.Locale()
	triggerWidth, popupWidth, popupHeight := float32(212), 260, 300
	calendar := datePickerPreviewCalendar(c, width, display.CalendarCellSize(c))
	var leading, trailing *ui.SVG
	keepOpen, rangeMode := true, p.recipe == "range"
	if rangeMode {
		label, triggerWidth, leading = tr(c, "Date Picker Range"), 240, outlined.CalendarToday()
		calendar.NumberOfMonths = 2
		calendar.ExtendRange = true
		rangeWidth := 58 + 14*display.CalendarCellSize(c)
		calendar.VerticalMonths = width < rangeWidth
		if calendar.VerticalMonths {
			popupHeight = 560
		} else {
			popupWidth = int(rangeWidth)
		}
	}
	formatOptions := i18n.DateOptions{Skeleton: "yMMMMd"}
	switch p.recipe {
	case "demo":
		trailing = outlined.ExpandMore()
	case "usage":
		leading, triggerWidth = outlined.CalendarToday(), 192
	case "basic":
		label, triggerWidth = tr(c, "Date"), 176
	case "range":
		formatOptions.Skeleton = "yMMMd"
	case "dob":
		label, triggerWidth, keepOpen = tr(c, "Date of birth"), 176, false
		placeholder, calendar.Caption = tr(c, "Select date"), display.CalendarCaptionDropdown
		formatOptions.Skeleton = "yMd"
	case "time":
		label, triggerWidth, keepOpen = tr(c, "Date"), 128, false
		placeholder, calendar.Caption, trailing = tr(c, "Select date"), display.CalendarCaptionDropdown, outlined.ExpandMore()
	case "rtl":
		trailing = outlined.ExpandMore()
		locale = map[string]string{"ar": "ar-SA", "he": "he-IL", "en": "en-US"}[p.language]
		placeholder = map[string]string{"ar": "اختر تاريخًا", "he": "בחר תאריך", "en": "Pick a date"}[p.language]
		calendar = datePickerPreviewCalendar(c, width, 36)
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
	props := desktop.DatePickerProps{Placeholder: placeholder, Label: label, Calendar: calendar,
		FormatDate:       func(value time.Time) string { return datePickerTriggerDate(locale, value, formatOptions) },
		KeepOpenOnSelect: keepOpen, LiveRange: rangeMode,
		Popup: desktop.PopoverProps{Label: calendar.Label, Placement: pl, Width: min(popupWidth, int(width)), Height: popupHeight, ContentPadding: &zero},
	}
	triggerWidth = min(width, triggerWidth)
	root := ui.Column(c).Width(triggerWidth).MinWidth(0).Gap(7)
	root.Children(func() {
		var heading ui.Element
		if label != "" {
			heading = control.Label(c, label)
		}
		props.BuildTrigger = func(parent *ui.Context, text string) ui.Element {
			button := control.StyleButton(parent, ui.ButtonBase(parent), "", control.ButtonProps{Variant: control.Outline}).FillWidth().MinWidth(0).Justify(ui.Start).FontWeight(400)
			if heading.Valid() {
				button.LabelledBy(heading)
			}
			fontSize := theme.ControlFontSize(parent, 14, 0)
			textWidth, _ := parent.MeasureText(0, ui.Span{Text: text, Size: fontSize, Weight: 400})
			captionSpace := triggerWidth - 20
			if leading != nil || trailing != nil {
				captionSpace -= 22
			}
			wrap := textWidth > captionSpace
			if wrap {
				button.Height(max(48, fontSize*(40.0/14)+8))
			}
			return button.Children(func() {
				if leading != nil {
					ui.Icon(parent, leading).Size(16, 16).Shrink(0).AccessHidden(true)
				}
				caption := ui.Text(parent, text).MinWidth(0)
				if wrap {
					caption.MaxLines(2)
				} else {
					caption.SingleLine()
				}
				if (p.recipe == "demo" || p.recipe == "usage" || p.recipe == "rtl") && draft.date.IsZero() {
					caption.TextColor(theme.TokensOf(parent).MutedForeground)
				}
				if trailing != nil {
					caption.Grow(1)
					ui.Icon(parent, trailing).Size(16, 16).Shrink(0).AccessHidden(true)
				}
			})
		}
		key := datePickerRecipeKey + "-" + p.recipe
		var err error
		if rangeMode {
			build := desktop.DateRangePicker
			if p.native {
				build = desktop.NativeDateRangePicker
			}
			_, err = build(c, host, key, &draft.dates, props)
		} else {
			build := desktop.DatePicker
			if p.native {
				build = desktop.NativeDatePicker
			}
			_, err = build(c, host, key, &draft.date, props)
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

func (p *datePickerCompositionPreviewState) editable(c *ui.Context, host *desktop.Host, draft *datePickerRecipeDraft, now time.Time, width float32) {
	natural := p.recipe == "natural"
	label, placeholder := tr(c, "Subscription Date"), "June 01, 2025"
	fieldWidth := float32(192)
	calendar := datePickerPreviewCalendar(c, width, display.CalendarCellSize(c))
	parse := func(text string) (time.Time, error) { return datedemo.Exact(text, now.Location()) }
	parseError := tr(c, "Enter a date like June 01, 2025 or 2025-06-01.")
	props := display.DatePickerInputProps{TriggerLabel: tr(c, "Select date")}
	if natural {
		label, placeholder, fieldWidth = tr(c, "Schedule Date"), tr(c, "Tomorrow or next week"), 320
		parse = func(text string) (time.Time, error) { return datedemo.Relative(text, now) }
		parseError = tr(c, "Enter a date or a phrase like tomorrow or next week.")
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
	ui.Column(c).Width(min(width, fieldWidth)).MinWidth(0).Gap(8).Children(func() {
		control.Field(c, control.FieldProps{Label: label, Error: draft.input.Error}, func() ui.Element {
			build := desktop.DatePickerInput
			if p.native {
				build = desktop.NativeDatePickerInput
			}
			parts, err := build(c, host, datePickerRecipeKey+"-"+p.recipe, &draft.date, &draft.input, desktop.DatePickerInputProps{
				DatePickerInputProps: props, Popup: desktop.PopoverProps{Width: min(260, int(width))},
			})
			if err != nil {
				p.popupError = err.Error()
			}
			return parts.Root
		})
		if natural && !draft.date.IsZero() {
			ui.Text(c, trf(c, "Your post will be published on %s.", draft.date.Format("January 02, 2006"))).Role(ui.RoleStatus).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
		}
	})
}
