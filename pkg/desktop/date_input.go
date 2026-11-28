package desktop

import (
	"errors"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DatePickerInputProps configures the parent editor and its independent popup.
type DatePickerInputProps struct {
	display.DatePickerInputProps
	// Popup styles the independent window. Increment Revision for changes to
	// mutable matcher or renderer callbacks in Calendar.
	Popup PopoverProps
}

type hostedDateInputKey struct{ key string }
type hostedDateInputRevision struct {
	date    time.Time
	options pickerOptions
	version uint64
}

// DatePickerInput keeps the native text editor in the parent and renders its
// Calendar in an independent styled window. Parts.Popup is empty. The latest
// parent build receives OnChange and ValueChanged after a child selection.
func DatePickerInput(c *ui.Context, h *Host, key string, date *time.Time, state *display.DatePickerInputState, p DatePickerInputProps) (display.DatePickerInputParts, error) {
	return hostedDatePickerInput(c, h, key, date, state, p, false)
}

// NativeDatePickerInput keeps the child window's platform theme and uses the
// system menu adapter for the optional month and year captions.
func NativeDatePickerInput(c *ui.Context, h *Host, key string, date *time.Time, state *display.DatePickerInputState, p DatePickerInputProps) (display.DatePickerInputParts, error) {
	return hostedDatePickerInput(c, h, key, date, state, p, true)
}

func hostedDatePickerInput(c *ui.Context, h *Host, key string, date *time.Time, state *display.DatePickerInputState, p DatePickerInputProps, native bool) (display.DatePickerInputParts, error) {
	if c == nil || !c.Valid() || key == "" || date == nil || state == nil || p.Parse == nil {
		return display.DatePickerInputParts{}, errors.New("desktop: editable date picker needs a live context, stable key, date, state and parser")
	}
	if p.Calendar.Footer != nil {
		return display.DatePickerInputParts{}, errors.New("desktop: Calendar.Footer cannot cross window contexts")
	}
	h = resolveHost(c, h)
	props := p.DatePickerInputProps
	if native && props.Calendar.CaptionSelect == nil {
		props.Calendar.CaptionSelect = control.NativeSelect
	}
	var err error
	props.RenderPopup = func(ctx *ui.Context, anchor ui.Element, request display.DatePickerInputPopup) ui.Element {
		if h == nil {
			if *request.Open {
				*request.Open = false
				err = errors.New("desktop: opening an editable date picker requires a parent-bound Host")
			}
			return ui.Element{}
		}
		if request.SideOffset < 0 || math.IsNaN(float64(request.SideOffset)) || math.IsInf(float64(request.SideOffset), 0) || math.IsNaN(float64(request.AlignOffset)) || math.IsInf(float64(request.AlignOffset), 0) {
			*request.Open = false
			err = errors.New("desktop: editable date picker offsets must be finite and its gap nonnegative")
			return ui.Element{}
		}
		calendar := props.Calendar
		calendar.Month = &state.Month
		snapshot := pickerOptionsOf(DatePickerProps{Calendar: calendar})
		revision := ui.Local(anchor, hostedDateInputKey{key}, func() hostedDateInputRevision { return hostedDateInputRevision{} })
		if !pickerEqual(*date, revision.date) || snapshot != revision.options {
			revision.date, revision.options = *date, snapshot
			revision.version++
		}
		popup := p.Popup
		if popup.Label == "" {
			popup.Label = request.Label
		}
		if popup.Placement == "" && popup.Align == "" {
			popup.Align = PopupAlignEnd
		}
		if popup.Width == 0 {
			popup.Width = 260
		}
		if popup.Height == 0 {
			popup.Height = 300
		}
		if popup.ContentPadding == nil {
			zero := float32(0)
			popup.ContentPadding = &zero
		}
		popup.Gap = int(math.Round(float64(request.SideOffset)))
		popup.gapSpecified = true
		popup.anchorOffset.X = request.AlignOffset
		popup.ManualTrigger, popup.FitContent = true, true
		popup.Revision += revision.version
		build := Popover
		content := request.Content
		if native {
			build = NativePopover
			content = func(child *ui.Context) {
				theme.NativeScope(child).Background(ui.Transparent).Children(func() { request.Content(child) })
			}
		}
		err = build(ctx, h, key, anchor, request.Open, popup, content)
		if err != nil {
			*request.Open = false
		}
		return ui.Element{}
	}
	parts := display.DatePickerInput(c.Key(key), date, state, props)
	return parts, err
}
