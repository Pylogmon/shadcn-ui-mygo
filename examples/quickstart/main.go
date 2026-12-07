package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "My project", Width: 460, Height: 260,
			Content: ui.View(func() {
				theme.Apply()
				saved := ui.NewSignal(false)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(s.Palette.Background)).Children(func() {
					control.Button("Save changes", control.ButtonProps{}).OnClick(func() { saved.Set(true) })
					ui.Show(saved, func() { ui.Text("Changes saved").Role(ui.RoleStatus) })
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
