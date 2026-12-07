// A small application using only the kit's public packages. Copy this file to
// your own module, require the kit, and run go mod tidy followed by go run .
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
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	appearance  *ui.Signal[theme.Controller]
	host        *desktop.Host
	name        *ui.Signal[string]
	framework   *ui.Signal[string]
	nativeMenu  *ui.Signal[bool]
	status      *ui.Signal[string]
	preferences string
}

func (s *appState) view() {
	c := ui.Current()
	theme.BindController(s.appearance)
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(16), style.Background(style.Palette.Background)).Children(func() {
		display.Typography("A native Go application", display.H2)
		control.Input(s.name, control.InputProps{Label: "Project name", Placeholder: "My application"})
		control.Switch(s.nativeMenu, control.SwitchProps{Label: "Use system menu"})
		props := control.SelectProps{Label: "Framework", Options: []control.Option{
			{Value: "mygo", Label: "MyGo"}, {Value: "go", Label: "Go"},
		}}
		ui.Show(func() bool { return s.nativeMenu.Get() || s.host == nil }, func() {
			desktop.NativeSelect(s.framework, props)
		}, func() {
			if _, err := desktop.Select(s.host, "framework", s.framework, props); err != nil {
				s.status.Set(err.Error())
			}
		})
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			control.Button("Toggle appearance", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				s.appearance.Update(func(value theme.Controller) theme.Controller {
					value.Toggle(c.Theme().Dark)
					return value
				})
			})
			control.Button("Save theme", control.ButtonProps{Disabled: s.preferences == ""}).OnClick(func() {
				settings := s.appearance.Peek()
				if err := settings.Save(s.preferences); err != nil {
					s.status.Set(err.Error())
				} else {
					s.status.Set("Theme saved")
				}
			})
		})
		ui.DynamicOn(func() bool { return c.Theme().Dark }, func(dark bool) {
			theme.Scope(theme.Preset("rose", dark)).Style(style.Width(style.Fill)).Children(func() {
				display.Card(func() {
					display.Typography("A scoped theme", display.H3)
					control.Button("Rose action", control.ButtonProps{})
				})
			})
		})
		ui.Show(func() bool { return s.status.Get() != "" }, func() { ui.Text(s.status).Role(ui.RoleStatus) })
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "render a PNG instead of opening a window")
	preferences := flag.String("preferences", "", "optional application-owned theme settings file")
	verify := flag.Bool("verify-theme", false, "verify persistence before rendering the snapshot")
	flag.Parse()
	appearance := theme.Controller{Mode: theme.System, Preset: "blue"}
	s := &appState{name: ui.NewSignal("Native consumer"), framework: ui.NewSignal("mygo"), nativeMenu: ui.NewSignal(false), status: ui.NewSignal(""), preferences: *preferences}
	if *preferences != "" {
		if err := appearance.Load(*preferences); err != nil && !os.IsNotExist(err) {
			log.Fatal(err)
		}
	}
	if *verify {
		if *preferences == "" || *snapshot == "" {
			log.Fatal("verify-theme requires snapshot and preferences paths")
		}
		appearance.Mode = theme.DarkMode
		appearance.Radius = 12
		if err := appearance.Save(*preferences); err != nil {
			log.Fatal(err)
		}
		var restored theme.Controller
		if err := restored.Load(*preferences); err != nil {
			log.Fatal(err)
		}
		if restored.Mode != theme.DarkMode || restored.Preset != "blue" || restored.Radius != 12 || !restored.Resolve(false).Dark {
			log.Fatal("theme persistence did not survive a fresh controller")
		}
		appearance = restored
		s.status.Set("Theme persistence verified")
	}
	s.appearance = ui.NewSignal(appearance)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err := png.Encode(f, ui.Render(s.view, 560, 520, 1)); err != nil {
			f.Close()
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Consumer snapshot rendered")
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Native consumer", Width: 560, Height: 520, Hidden: true, Content: ui.View(s.view)})
		s.host = desktop.NewHost(w)
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
