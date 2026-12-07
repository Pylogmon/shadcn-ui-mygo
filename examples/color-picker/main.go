package main

import (
	"flag"
	"fmt"

	"image/png"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	appearance       *ui.Signal[theme.Controller]
	colors           [3]*ui.Signal[style.Color]
	custom, disabled *ui.Signal[bool]
}

func newState(dark bool) *appState {
	mode := theme.LightMode
	if dark {
		mode = theme.DarkMode
	}
	s := &appState{
		custom:     ui.NewSignal(true),
		disabled:   ui.NewSignal(false),
		appearance: ui.NewSignal(theme.Controller{Mode: mode}),
	}
	for i := range s.colors {
		s.colors[i] = ui.NewSignal(control.DefaultColorOptions()[0].Color)
	}
	return s
}

func (s *appState) view() {
	theme.BindController(s.appearance)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(28), style.Gap(20), style.Background(style.Palette.Background), style.TextColor(style.Palette.Text)).Children(func() {
		ui.Text("Color Picker").Style(style.FontSize(28), style.FontWeight(600))
		ui.Text("Eight presets, three shapes, and any color you can imagine.").Style(style.TextColor(style.Palette.TextMuted))
		ui.Row().Style(style.Wrap(true), style.Gap(24)).Children(func() {
			control.Switch(s.custom, control.SwitchProps{Label: "Custom color well"})
			control.Switch(s.disabled, control.SwitchProps{Label: "Disabled"})
			dark := ui.NewSignal(s.appearance.Peek().Mode == theme.DarkMode)
			control.Switch(dark, control.SwitchProps{Label: "Dark appearance"}).OnChange(func() {
				s.appearance.Update(func(appearance theme.Controller) theme.Controller {
					appearance.Mode = theme.LightMode
					if dark.Peek() {
						appearance.Mode = theme.DarkMode
					}
					return appearance
				})
			})
		})
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(28)).Children(func() {
				for i, item := range []struct {
					name  string
					shape control.ColorSwatchShape
				}{{"Rounded square", control.ColorSwatchRounded}, {"Square", control.ColorSwatchSquare}, {"Circle", control.ColorSwatchCircle}} {
					ui.Column().Key(item.name).Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12)).Children(func() {
							ui.Text(item.name).Style(style.FontSize(14), style.FontWeight(500))
							ui.Text(func() string {
								color := s.colors[i].Get()
								return fmt.Sprintf("#%02x%02x%02x · alpha %d%%", color.R, color.G, color.B, int(color.A)*100/255)
							}).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
						})
						ui.Column().Style(style.Width(style.Fill), style.Padding(12)).Children(func() {
							ui.Dynamic(func() {
								_ = s.appearance.Get()
								control.ColorPicker(s.colors[i], control.ColorPickerProps{Label: item.name + " colors",
									CustomLabel: item.name + " custom color", Custom: s.custom.Get(), Disabled: s.disabled.Get(), Shape: item.shape})
							})
						})
						ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border))
					})
				}
			})
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG and exit")
	dark := flag.Bool("dark", false, "dark appearance")
	flag.Parse()
	s := newState(*dark)
	if *snapshot != "" {
		file, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(file, ui.Render(s.view, 760, 620, 1)); err != nil {
			log.Fatal(err)
		}
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Color Picker", Width: 760, Height: 620, Content: ui.View(s.view)})
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
