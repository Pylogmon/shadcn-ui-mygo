//go:build !js

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type sitePage struct {
	page
	Root, Category, Source, Repository, Module string
	Home, Index                                bool
	Guides, Catalog                            []page
}

func main() {
	out := flag.String("out", "build/docs", "directory containing the static site and compiled WASM")
	serve := flag.String("serve", "", "serve the built site at a local address")
	banner := flag.String("banner", "", "render the README cover to this PNG path")
	flag.Parse()
	var err error
	switch {
	case *serve != "":
		listener, listenErr := net.Listen("tcp", *serve)
		if listenErr != nil {
			log.Fatal(listenErr)
		}
		log.Printf("Docs at http://%s", listener.Addr())
		mux := http.NewServeMux()
		mux.HandleFunc("/assets/preview.wasm", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/wasm")
			http.ServeFile(w, r, filepath.Join(*out, "assets", "preview.wasm"))
		})
		mux.Handle("/", http.FileServer(http.Dir(*out)))
		err = http.Serve(listener, mux)
	case *banner != "":
		err = renderBanner(*banner)
	default:
		err = buildSite(*out)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func buildSite(out string) error {
	quickstart, err := os.ReadFile("examples/quickstart/main.go")
	if err != nil {
		return err
	}
	previewsSource, err := os.ReadFile("docs/previews.go")
	if err != nil {
		return err
	}
	guides[0].Sections[1].Code = strings.TrimSpace(string(quickstart))
	pages := []sitePage{
		{page: home, Root: "./", Home: true},
		{page: page{Slug: "components", Title: "组件", Description: "按用途浏览组件。每个分类提供可操作的 MyGo 预览和 Go 用法。"}, Root: "../", Index: true},
	}
	for _, guide := range guides {
		pages = append(pages, sitePage{page: guide, Root: "../", Category: "指南"})
	}
	for _, item := range componentPages {
		item.Slug = "components/" + item.Slug
		pages = append(pages, sitePage{page: item, Root: "../../", Category: "组件"})
	}
	for i := range pages {
		entry := &pages[i]
		entry.Guides, entry.Catalog = guides, componentPages
		entry.Repository, entry.Module = repository, module
		if entry.Demo != "" {
			if previews[entry.Demo] == nil {
				return fmt.Errorf("%s: missing preview %q", entry.Slug, entry.Demo)
			}
			entry.Source = entry.Root + "assets/previews.go.txt"
		}
	}
	if err := writeFile(filepath.Join(out, "..", "docs-pages.json"), func(w io.Writer) error {
		return json.NewEncoder(w).Encode(pages)
	}); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(out, "assets", "previews.go.txt"), func(w io.Writer) error {
		_, err := w.Write(previewsSource)
		return err
	}); err != nil {
		return err
	}
	return fs.WalkDir(os.DirFS("docs/static"), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.Open(filepath.Join("docs", "static", name))
		if err != nil {
			return err
		}
		defer f.Close()
		return writeFile(filepath.Join(out, "assets", name), func(w io.Writer) error {
			_, err := io.Copy(w, f)
			return err
		})
	})
}

func writeFile(name string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	return errors.Join(write(f), f.Close())
}

func renderBanner(name string) error {
	s := newPreview()
	s.static = true
	view := func(c *ui.Context) {
		appearance := theme.Controller{Mode: theme.DarkMode, Preset: "blue"}
		appearance.Apply(c)
		t := theme.TokensOf(c)
		ui.Row(c).Fill().Padding(54).Gap(42).AlignItems(ui.Center).Background(t.Background).Children(func() {
			ui.Column(c).Width(432).Gap(18).Children(func() {
				display.Badge(c, "BUILT WITH MYGO", display.BadgeSoft)
				ui.Text(c, "shadcn/ui").FontSize(82).FontWeight(700).TextColor(t.Foreground)
				ui.Text(c, "for MyGo").FontSize(82).FontWeight(700).TextColor(t.Chart1)
				ui.Text(c, "Native UI components for Go.").FontSize(24).TextColor(t.MutedForeground)
				ui.Row(c).Gap(8).Children(func() {
					control.Button(c, "Get started", control.ButtonProps{})
					control.Button(c, "Browse components", control.ButtonProps{Variant: control.Outline})
				})
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(14).Children(func() { s.showcase(c) })
		})
	}
	return writeFile(name, func(w io.Writer) error { return png.Encode(w, ui.Render(view, 1080, 560, 1.5)) })
}
