package gallery

import (
	"runtime"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

func (s *State) previewDatePicker() {
	if s.Popovers == nil && desktop.HostOf() == nil {
		display.DatePicker(signalField(&s.Date), display.DatePickerProps{Label: tr("Project date"), Calendar: display.CalendarProps{Browse: true}})
		return
	}
	p := desktop.DatePickerProps{Label: tr("Project date"), Calendar: display.CalendarProps{Browse: true}}
	var err error
	if s.Config.NativeMenus {
		_, err = desktop.NativeDatePicker(s.Popovers, "preview-project-date", signalField(&s.Date), p)
	} else {
		_, err = desktop.DatePicker(s.Popovers, "preview-project-date", signalField(&s.Date), p)
	}
	if err != nil {
		s.popupError(err)
	}
}

func (s *State) previewDateRangePicker() {
	if s.Popovers == nil && desktop.HostOf() == nil {
		display.DateRangePicker(signalField(&s.DateRange), display.DatePickerProps{Label: tr("Booking dates"), Calendar: display.CalendarProps{NumberOfMonths: 2, Min: 1, Browse: true}})
		return
	}
	p := desktop.DatePickerProps{Label: tr("Booking dates"), Calendar: display.CalendarProps{NumberOfMonths: 2, Min: 1, Browse: true}}
	var err error
	if s.Config.NativeMenus {
		_, err = desktop.NativeDateRangePicker(s.Popovers, "preview-booking-dates", signalField(&s.DateRange), p)
	} else {
		_, err = desktop.DateRangePicker(s.Popovers, "preview-booking-dates", signalField(&s.DateRange), p)
	}
	if err != nil {
		s.popupError(err)
	}
}

func (s *State) previewTooltip(anchor ui.Element) {
	modifier, shortcut := "Ctrl", "Control+K"
	if runtime.GOOS == "darwin" {
		modifier, shortcut = "⌘", "Command+K"
	}
	description := trf("Small details make a difference. Search components with %s.", shortcut)
	if s.Popovers == nil && desktop.HostOf() == nil {
		overlay.InWindowTooltip(anchor, description, overlay.TooltipProps{})
		return
	}
	err := desktop.TooltipWith(s.Popovers, "preview-tooltip", anchor, desktop.TooltipProps{
		Description: description, SystemStyleSource: s.nativeMenus,
	}, func() {
		ui.Column().Style(style.Gap(6)).Children(func() {
			ui.Text(tr("Small details make a difference."))
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				ui.Text(tr("Search components"))
				if ui.Untrack(s.nativeMenus) {
					ui.Text(modifier + " K")
				} else {
					display.KbdGroup(func() {
						display.Kbd(modifier)
						display.Kbd("K")
					})
				}
			})
		})
	})
	if err != nil {
		s.popupError(err)
	}
}

func (s *State) previewHoverCard(anchor ui.Element) {
	native := s.nativeMenus
	content := func() {
		if ui.Untrack(native) {
			ui.Text("Sofia Davis").Style(style.FontSize(18), style.FontWeight(600))
			ui.Text(tr("Building native experiences with Go."))
			ui.Checkbox(signalField(&s.Marketing), tr("Follow project updates"))
		} else {
			display.Avatar(display.AvatarProps{Fallback: "SD", Size: 40})
			s.cardHeader("Sofia Davis", "Building native experiences with Go.")
			control.Checkbox(signalField(&s.Marketing), tr("Follow project updates"), control.CheckboxProps{})
		}
	}
	if s.Popovers == nil && desktop.HostOf() == nil {
		overlay.InWindowHoverCard(anchor, overlay.HoverCardProps{Width: 320}, content)
		return
	}
	p := desktop.HoverCardProps{Label: tr("Author preview"), Description: tr("About Sofia Davis"), Width: 320, SystemStyleSource: native}
	err := desktop.HoverCard(s.Popovers, "preview-author", anchor, p, content)
	if err != nil {
		s.popupError(err)
	}
}
