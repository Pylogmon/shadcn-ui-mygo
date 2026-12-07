// Run with go run ./examples/native-popups. The small parent window makes
// the difference between a native Flyout and a parent-bounded overlay visible.
package main

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func main() {
	var host *desktop.Host
	var appearance theme.Controller
	menuOpen, popoverOpen, nativePopoverOpen := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var state desktop.MenuState
	name := ui.NewSignal("Sofia Davis")
	date := ui.NewSignal(time.Date(2026, time.November, 9, 0, 0, 0, 0, time.Local))
	dates := ui.NewSignal(display.DateRange{})
	items := []overlay.MenuItem{
		{Key: "profile", Label: "Profile"},
		{Key: "export", Label: "Export", Children: []overlay.MenuItem{{Key: "go", Label: "Go source"}, {Key: "json", Label: "Preset JSON"}}},
		{Separator: true},
		{Key: "remove", Label: "Remove", Destructive: true},
	}
	view := func() {
		appearance.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16), s.Background(s.Palette.Background)).Children(func() {
			display.Typography("One design. Two menu styles.", display.H3)
			display.Typography("Menu uses a shadcn Flyout. NativeMenu uses the operating system.", display.Muted)
			control.NativeSelect(name, control.SelectProps{Label: "NativeSelect", Options: []control.Option{{Value: "Sofia Davis", Label: "Sofia Davis"}, {Value: "Jackson Lee", Label: "Jackson Lee"}}})
			ui.Row().Style(s.Gap(8), s.Width(s.Fill), s.Wrap(true)).Children(func() {
				if host == nil {
					return
				}
				props := desktop.DatePickerProps{Label: "DatePicker", Calendar: display.CalendarProps{DefaultMonth: date.Peek(), Browse: true}}
				_, err := desktop.DatePicker(host, "date", date, props)
				report(err)
				props.Label = "NativeDatePicker"
				_, err = desktop.NativeDatePicker(host, "native-date", date, props)
				report(err)
				rangeProps := desktop.DatePickerProps{Label: "DateRangePicker", Calendar: display.CalendarProps{DefaultMonth: date.Peek(), NumberOfMonths: 2, Browse: true}}
				_, err = desktop.DateRangePicker(host, "dates", dates, rangeProps)
				report(err)
				rangeProps.Label = "NativeDateRangePicker"
				_, err = desktop.NativeDateRangePicker(host, "native-dates", dates, rangeProps)
				report(err)
			})
			ui.Row().Style(s.Gap(8), s.Width(s.Fill), s.Wrap(true)).Children(func() {
				tip := control.Button("Tooltip", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					report(desktop.Tooltip(host, "tip", tip, "Shadcn tooltip outside the parent.", desktop.TooltipProps{}))
				}
				tip = control.Button("NativeTooltip", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					report(desktop.NativeTooltip(host, "native-tip", tip, "Platform-themed tooltip.", desktop.TooltipProps{}))
				}
				card := control.Button("HoverCard", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					report(desktop.HoverCard(host, "hover", card, desktop.HoverCardProps{Label: "Author", Width: 280}, func() {
						ui.Text(name).Style(s.FontSize(18), s.FontWeight(600))
						control.Input(name, control.InputProps{Label: "Name"})
					}))
				}
				card = control.Button("NativeHoverCard", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					report(desktop.NativeHoverCard(host, "native-hover", card, desktop.HoverCardProps{Label: "Native author", Width: 280}, func() {
						ui.Text(name).Style(s.FontWeight(600))
						ui.TextInput(name).Label("Name")
					}))
				}
			})
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Justify(s.End)).Children(func() {
				anchor := control.Button("Menu", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					err := desktop.Menu(host, "menu", anchor, menuOpen, &state, desktop.MenuProps{Items: items, Width: 240, Label: "Project actions"})
					if err != nil {
						log.Print(err)
					}
				}
				desktop.NativeMenu(overlay.MenuProps{Items: items}, func(b ui.Element) {
					control.StyleButton(b, "NativeMenu", control.ButtonProps{Variant: control.Outline})
				})
				anchor = control.Button("Popover", control.ButtonProps{})
				if host != nil {
					err := desktop.Popover(host, "popover", anchor, popoverOpen, desktop.PopoverProps{Width: 320, Height: 220, Label: "Shadcn popover"}, func() {
						ui.Text("Shadcn popover").Style(s.FontSize(18), s.FontWeight(600))
						control.Input(name, control.InputProps{Label: "Name"})
						control.Button("Done", control.ButtonProps{}).OnClick(func() { popoverOpen.Set(false) })
					})
					if err != nil {
						log.Print(err)
					}
				}
				anchor = control.Button("NativePopover", control.ButtonProps{Variant: control.Outline})
				if host != nil {
					err := desktop.NativePopover(host, "native-popover", anchor, nativePopoverOpen, desktop.PopoverProps{Width: 300, Height: 200, Label: "Native popover"}, func() {
						ui.Text("Native popover").Style(s.FontWeight(600))
						ui.TextInput(name).Label("Name")
						ui.Button("Done").OnClick(func() {
							nativePopoverOpen.Set(false)
						})
					})
					if err != nil {
						log.Print(err)
					}
				}
			})
		})
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Shadcn popup styles", Width: 640, Height: 460, Hidden: true, Content: ui.View(view)})
		host = desktop.NewHost(window)
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func report(err error) {
	if err != nil {
		log.Print(err)
	}
}
