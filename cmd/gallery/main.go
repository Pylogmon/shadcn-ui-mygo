package main

import (
	"flag"
	"image"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/datedemo"
	"github.com/pylogmon/shadcn-ui-mygo/internal/gallery"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
)

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG and exit")
	dark := flag.Bool("dark", false, "start in dark mode")
	page := flag.String("page", "overview", "overview, controls, display, content, text-layout, overlays, conversation, navigation or themes")
	preset := flag.String("preset", "", "load a creator preset JSON file")
	lang := flag.String("lang", "", "interface language: en or zh-Hans (default: saved or system language)")
	verifyWindow := flag.Bool("verify-window", false, "check native window startup and resize, then exit")
	flag.Parse()
	if *verifyWindow && *snapshot != "" {
		log.Fatal("-verify-window requires a native window and cannot be combined with -snapshot")
	}
	locale := *lang
	switch locale {
	case "", gallery.LocaleEnglish, gallery.LocaleChinese:
	case "zh", "zh-CN":
		locale = gallery.LocaleChinese
	default:
		log.Fatalf("unsupported Gallery language %q; use en or zh-Hans", locale)
	}
	state, err := newGalleryState(*preset, *dark, *snapshot != "" || *verifyWindow)
	if err != nil {
		log.Fatal(err)
	}
	state.Page = *page
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err = png.Encode(f, renderSnapshot(state, locale)); err != nil {
			log.Fatal(err)
		}
		return
	}
	go func() {
		if err := datedemo.Warm(); err != nil {
			log.Printf("Natural-language date picker: %v", err)
		}
	}()
	result := make(chan error, 1)
	if *verifyWindow {
		watchdog := time.AfterFunc(time.Minute, func() {
			log.Fatal("Gallery native verification timed out waiting for the application")
		})
		defer watchdog.Stop()
	}
	mygo.App.WhenReady(func() {
		if locale != "" {
			mygo.App.SetLocale(locale)
		}
		window := mygo.NewWindow(mygo.WindowOptions{Title: "shadcn/ui — Native Go", Width: 1280, Height: 900, Hidden: true, Content: ui.View(state.View)})
		state.Window = window
		state.Popovers = desktop.NewHost(window)
		window.Show()
		if *verifyWindow {
			go func() {
				result <- checkNativeWindow(window)
				mygo.App.Quit()
			}()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if *verifyWindow {
		select {
		case err := <-result:
			if err != nil {
				log.Fatal(err)
			}
		default:
			log.Fatal("Gallery closed before native verification finished")
		}
	}
}

func renderSnapshot(state *gallery.State, locale ...string) *image.RGBA {
	view := func() {
		c := ui.Current()
		c.DisableAnimations()
		state.View()
	}
	if len(locale) > 0 && locale[0] != "" {
		r := ui.NewTester(view, 1280, 900)
		r.SetLocale(locale[0])
		return r.Image()
	}
	return ui.Render(view, 1280, 900, 1)
}
