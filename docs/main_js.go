package main

import (
	"log"
	"syscall/js"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	page := js.Global().Get("window")
	name := js.Global().Get("URLSearchParams").New(page.Get("location").Get("search")).Call("get", "demo").String()
	if previews[name] == nil {
		name = "home"
	}
	s := newPreview()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "MyGo 组件预览", Content: ui.View(func(c *ui.Context) {
			s.view(c, name)
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
