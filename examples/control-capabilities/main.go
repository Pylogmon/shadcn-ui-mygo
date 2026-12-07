package main

import (
	"flag"
	"image/png"
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type application struct {
	host             *desktop.Host
	dark             *ui.Signal[bool]
	fontSize         *ui.Signal[float32]
	plan, status     *ui.Signal[string]
	quantity         *ui.Signal[float64]
	minimum, maximum float64
	empty, readOnly  *ui.Signal[bool]
	menuOpen         *ui.Signal[bool]
	menu             desktop.MenuState
}

func newApplication() *application {
	return &application{fontSize: ui.NewSignal(float32(20)), plan: ui.NewSignal("basic"), quantity: ui.NewSignal(float64(2)), maximum: 10, status: ui.NewSignal("Choose a plan or change the quantity."),
		dark: ui.NewSignal(false), empty: ui.NewSignal(false), readOnly: ui.NewSignal(false), menuOpen: ui.NewSignal(false)}
}

func (a *application) view() {
	type appearance struct {
		dark bool
		size float32
	}
	ui.DynamicOn(func() appearance { return appearance{a.dark.Get(), a.fontSize.Get()} }, func(settings appearance) { a.render(settings.dark, settings.size) })
}

func (a *application) render(dark bool, fontSize float32) {
	c := ui.Current()
	tokens := theme.Preset("neutral", dark)
	tokens.FontSize = fontSize
	c.SetTheme(tokens.Theme())
	desktop.BindHost(a.host)
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(20), s.FontSize(theme.ControlFontSize(14, 0))).Children(func() {
			ui.Text("Shared control capabilities").Style(s.FontWeight(600))
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				control.Button("Change theme size", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					a.fontSize.Update(func(size float32) float32 {
						if size >= 32 {
							return 14
						}
						return size + 6
					})
				})
				control.Button("Toggle appearance", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					a.dark.Update(func(on bool) bool { return !on })
				})
				control.Button("Local 18 DIP font", control.ButtonProps{Variant: control.Secondary, FontSize: 18})
			})
			ui.Text("Plan · independent native list")
			_, err := desktop.Select(nil, "plan", a.plan, control.SelectProps{
				Label: "Plan", Options: []control.Option{
					{Value: "basic", Label: "Basic"}, {Value: "team", Label: "Team"},
					{Value: "unavailable", Label: "Unavailable", Disabled: true},
				},
				OnChange: func(value string) {
					// Business identifiers and display conversion belong to the app.
					names := map[string]string{"basic": "Basic subscription", "team": "Team subscription"}
					a.status.Set("Selected: " + names[value])
				},
			})
			if err != nil {
				log.Print(err)
			}
			ui.DynamicOn(a.readOnly.Get, func(readOnly bool) {
				control.Field(control.FieldProps{Label: "Quantity", Description: "Optional, 0–10; buttons and Up/Down use a step of 0.5."}, func() ui.Element {
					return control.NumberInput(a.quantity, control.NumberInputProps{
						Empty: a.empty, Min: &a.minimum, Max: &a.maximum, Step: .5,
						ReadOnly: readOnly, Placeholder: "No quantity",
						Stepper: &control.NumberInputStepperProps{
							Decrement:        control.ButtonProps{Variant: control.Outline, Icon: outlined.Remove(), Label: "Decrease quantity"},
							Increment:        control.ButtonProps{Variant: control.Outline, Icon: outlined.Add(), Label: "Increase quantity"},
							DecrementTooltip: "Subtract 0.5", IncrementTooltip: "Add 0.5",
						},
					})
				})
			})
			control.Checkbox(a.readOnly, "Read only", control.CheckboxProps{})
			ui.Row().Style(s.Gap(8)).Children(func() {
				anchor := control.Button("Actions", control.ButtonProps{Variant: control.Outline})
				if err := desktop.Menu(nil, "actions", anchor, a.menuOpen, &a.menu, desktop.MenuProps{
					Items:    []overlay.MenuItem{{Key: "clear", Label: "Clear quantity"}},
					OnChoose: func(string) { a.empty.Set(true) },
				}); err != nil {
					log.Print(err)
				}
				anchor = control.Button("Help", control.ButtonProps{Variant: control.Ghost})
				if err := desktop.Tooltip(nil, "help", anchor, "Select, Menu and Tooltip share this window's bound Host.", desktop.TooltipProps{}); err != nil {
					log.Print(err)
				}
			})
			ui.Text(a.status)
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "render the example to PNG without opening windows")
	dark := flag.Bool("dark", false, "use the dark theme")
	flag.Parse()
	a := newApplication()
	a.dark.Set(*dark)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		r := ui.NewTester(a.view, 820, 760)
		if err := png.Encode(f, r.Image()); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.OnReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Control capabilities", Width: 820, Height: 760, Hidden: true, Content: ui.View(a.view)})
		a.host = desktop.NewHost(window)
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
