package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type application struct {
	host       *desktop.Host
	group      desktop.TooltipGroup
	appearance theme.Controller
	native     *ui.Signal[bool]
	updated    *ui.Signal[bool]
	dark       *ui.Signal[bool]
}

func newApplication() *application {
	return &application{native: ui.NewSignal(false), dark: ui.NewSignal(false), updated: ui.NewSignal(false)}
}

func (a *application) tip(key string, anchor ui.Element, description string, side desktop.TooltipSide, content func()) {
	a.showTip(key, anchor, desktop.TooltipProps{Description: description, Side: side}, content)
}

func (a *application) showTip(key string, anchor ui.Element, props desktop.TooltipProps, content func()) {
	build := desktop.TooltipWith
	if a.native.Peek() {
		build = desktop.NativeTooltipWith
	}
	props.Group = &a.group
	if err := build(a.host, key, anchor, props, content); err != nil {
		log.Print(err)
	}
}

func (a *application) view() {
	type mode struct{ dark, native bool }
	ui.DynamicOn(func() mode { return mode{a.dark.Get(), a.native.Get()} }, func(settings mode) { a.render(settings.dark) })
}

func (a *application) render(dark bool) {
	a.appearance.Mode = theme.LightMode
	if dark {
		a.appearance.Mode = theme.DarkMode
	}
	a.appearance.Apply()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(16), s.Background(s.Palette.Background)).Children(func() {
			display.Typography("Tooltips", display.H2)
			ui.Text("Hover or focus a trigger. Escape dismisses the hint without moving focus.")
			ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
				control.Switch(a.native, control.SwitchProps{Label: "Platform theme"})
				control.Button("Toggle appearance", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					a.dark.Update(func(on bool) bool { return !on })
				})
				control.Button("Update status", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					a.updated.Update(func(on bool) bool { return !on })
				})
			})
			card := func(title string, build func()) {
				display.Card(func() { ui.Text(title).Style(s.FontWeight(600)); build() })
			}
			card("Basic", func() {
				anchor := control.Button("Show tooltip", control.ButtonProps{Variant: control.Outline})
				a.tip("basic", anchor, "Add to library", "", func() { ui.Text("Add to library") })
			})
			card("Sides", func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					for _, side := range []desktop.TooltipSide{desktop.TooltipInlineStart, desktop.TooltipLeft, desktop.TooltipTop, desktop.TooltipBottom, desktop.TooltipRight, desktop.TooltipInlineEnd} {
						anchor := control.Button(string(side), control.ButtonProps{Variant: control.Outline}).Key(side)
						a.tip("side-"+string(side), anchor, "Add to library", side, func() { ui.Text("Add to library") })
					}
				})
			})
			card("With icon", func() {
				anchor := control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall}).Label("Information")
				anchor.Children(func() { ui.Icon(outlined.Info()).Style(s.Width(16), s.Height(16)) })
				a.tip("icon", anchor, "Additional information", "", func() { ui.Text("Additional information") })
			})
			card("Long content", func() {
				anchor := control.Button("Learn how it works", control.ButtonProps{Variant: control.Outline})
				description := "To learn more about how this works, check out the docs. If you have any questions, please reach out to us."
				a.tip("long", anchor, description, "", func() { ui.Text(description).Style(s.MaxWidth(296)) })
			})
			card("Disabled trigger", func() {
				wrapper := ui.Box().Style(s.AlignSelf(s.Start))
				wrapper.Children(func() {
					control.Button("Unavailable", control.ButtonProps{Variant: control.Outline, Disabled: true})
				})
				a.tip("disabled", wrapper, "This feature is currently unavailable", "", func() { ui.Text("This feature is currently unavailable") })
			})
			card("With keyboard shortcut", func() {
				anchor := control.Button("Save changes", control.ButtonProps{Variant: control.Outline})
				a.tip("keyboard", anchor, "Save changes with S", "", func() {
					ui.Text("Save Changes")
					if a.native.Peek() {
						ui.Text("[S]")
					} else {
						display.Kbd("S")
					}
				})
			})
			card("On link", func() {
				anchor := ui.Link("Tooltip documentation", "https://ui.shadcn.com/docs/components/tooltip")
				a.tip("link", anchor, "Click to read the documentation", "", func() { ui.Text("Click to read the documentation") })
			})
			card("Formatted content", func() {
				anchor := control.Button("Status", control.ButtonProps{Variant: control.Outline})
				status := func() string {
					if a.updated.Get() {
						return "Updated just now"
					}
					return "Last updated 2 hours ago"
				}
				a.showTip("formatted", anchor, desktop.TooltipProps{DescriptionSource: func() string { return "Active. " + status() + "." }}, func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text("Active").Style(s.FontWeight(600))
						ui.Text(status).Style(s.FontSize(12), s.Opacity(.8))
					})
				})
			})
		})
	})
}

func main() {
	a := newApplication()
	mygo.App.OnReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Shadcn Tooltips", Width: 760, Height: 720, Hidden: true, Content: ui.View(a.view)})
		a.host = desktop.NewHost(window)
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
