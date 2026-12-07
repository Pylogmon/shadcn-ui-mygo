package desktop

import (
	"errors"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type DatePickerInputProps struct {
	display.DatePickerInputProps
	Popup PopoverProps
}

// DatePickerInput keeps the editor in the parent and opens a separate calendar.
func DatePickerInput(h *Host, key string, date *ui.Signal[time.Time], state *display.DatePickerInputState, p DatePickerInputProps) (display.DatePickerInputParts, error) {
	return hostedDatePickerInput(h, key, date, state, p, false)
}

func NativeDatePickerInput(h *Host, key string, date *ui.Signal[time.Time], state *display.DatePickerInputState, p DatePickerInputProps) (display.DatePickerInputParts, error) {
	return hostedDatePickerInput(h, key, date, state, p, true)
}

func hostedDatePickerInput(host *Host, key string, date *ui.Signal[time.Time], state *display.DatePickerInputState, p DatePickerInputProps, native bool) (display.DatePickerInputParts, error) {
	host = resolveHost(host)
	if host == nil || host.backend == nil || key == "" || date == nil || state == nil || p.Parse == nil {
		return display.DatePickerInputParts{}, errors.New("desktop: editable date picker needs a Host, key, date signal, state and parser")
	}
	if p.Calendar.Footer != nil {
		return display.DatePickerInputParts{}, errors.New("desktop: Calendar.Footer cannot cross window contexts")
	}
	props := p.DatePickerInputProps
	if native && props.Calendar.CaptionSelect == nil {
		props.Calendar.CaptionSelect = control.NativeSelect
	}
	var setupErr error
	props.RenderPopup = func(anchor ui.Element, request display.DatePickerInputPopup) {
		if request.SideOffset < 0 || math.IsNaN(float64(request.SideOffset)) || math.IsInf(float64(request.SideOffset), 0) ||
			math.IsNaN(float64(request.AlignOffset)) || math.IsInf(float64(request.AlignOffset), 0) {
			setupErr = errors.New("desktop: editable date picker offsets must be finite and its gap nonnegative")
			return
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
		if native {
			setupErr = NativePopover(host, key, anchor, request.Open, popup, func() {
				theme.NativeScope().Style(s.Background(s.Transparent)).Children(request.Content)
			})
		} else {
			setupErr = Popover(host, key, anchor, request.Open, popup, request.Content)
		}
	}
	return display.DatePickerInput(date, state, props), setupErr
}
