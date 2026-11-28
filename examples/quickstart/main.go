package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func main() {
	var saved bool
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "My project", Width: 460, Height: 260,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Padding(24).Gap(12).
					Background(theme.TokensOf(c).Background).Children(func() {
					if control.Button(c, "Save changes", control.ButtonProps{}).Clicked() {
						saved = true
					}
					if saved {
						ui.Text(c, "Changes saved").Role(ui.RoleStatus)
					}
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
