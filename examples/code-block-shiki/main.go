package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display/shiki"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type application struct {
	window *mygo.Window
	ctx    context.Context
	client *shiki.Client
	cancel context.CancelFunc

	source, language *ui.Signal[string]
	palettes         *ui.Signal[shiki.Highlights]
	status           *ui.Signal[string]
	dark             *ui.Signal[bool]
}

var languages = []control.Option{
	{Value: "tsx", Label: "TSX"}, {Value: "ts", Label: "TypeScript"},
	{Value: "js", Label: "JavaScript"}, {Value: "jsx", Label: "JSX"},
	{Value: "json", Label: "JSON"}, {Value: "css", Label: "CSS"}, {Value: "html", Label: "HTML"},
	{Value: "python", Label: "Python"}, {Value: "bash", Label: "Shell"},
	{Value: "sql", Label: "SQL"}, {Value: "yaml", Label: "YAML"},
	{Value: "markdown", Label: "Markdown"}, {Value: "diff", Label: "Diff"},
	{Value: "text", Label: "Plain text"},
}

func (a *application) view() {
	c := ui.Current()
	type request struct{ source, language string }
	ui.Watch(func() request { return request{a.source.Get(), a.language.Get()} }, func(next, _ request) {
		a.updateHighlights(c, next.source, next.language)
	})
	ui.OnCleanup(func() {
		if a.cancel != nil {
			a.cancel()
		}
	})
	ui.DynamicOn(a.dark.Get, func(dark bool) {
		appearance := theme.Controller{Mode: theme.LightMode}
		if dark {
			appearance.Mode = theme.DarkMode
		}
		appearance.Apply()
		tokens := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background)).Children(func() {
			ui.Row().Style(s.Gap(12)).Children(func() {
				control.NativeSelect(a.language, control.SelectProps{Label: "Language", Options: languages}).Style(s.Width(180))
				control.Button("Toggle appearance", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
					a.dark.Update(func(on bool) bool { return !on })
				})
			})
			control.Textarea(a.source, control.TextareaProps{Label: "Source to highlight", Rows: 6})
			palette := ui.NewSignal[*display.CodeBlockHighlights](nil)
			ui.Watch(a.palettes.Get, func(result, _ shiki.Highlights) {
				if dark {
					palette.Set(result.Dark)
				} else {
					palette.Set(result.Light)
				}
			})
			display.CodeBlock(display.CodeBlockProps{
				Title: "Highlighted source", Source: a.source, LanguageSource: a.language,
				LineNumbers: true, Height: 220, HighlightSource: palette,
			})
			ui.Show(func() bool { return a.status.Get() != "" }, func() { ui.Text(a.status).Role(ui.RoleStatus) })
		})
	})
}

func (a *application) updateHighlights(c *ui.Context, source, language string) {
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.palettes.Set(shiki.Highlights{})
	a.status.Set("Highlighting…")
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(120 * time.Millisecond):
		}
		result, err := a.client.Highlight(ctx, source, language)
		c.Post(func() {
			if ctx.Err() != nil || a.source.Peek() != source || a.language.Peek() != language {
				return
			}
			a.palettes.Set(result)
			if err != nil {
				a.status.Set(err.Error())
			} else {
				a.status.Set("")
			}
		})
	}()
}

func main() {
	project := flag.String("shiki-project", "", "local Node project with the pinned Shiki installation")
	flag.Parse()
	if *project == "" {
		log.Fatal("set -shiki-project to the local Shiki project")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startup := time.AfterFunc(10*time.Second, cancel)
	client, err := shiki.Open(ctx, shiki.Options{ProjectDir: *project})
	startup.Stop()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	a := &application{ctx: ctx, client: client, language: ui.NewSignal("tsx"), status: ui.NewSignal(""), dark: ui.NewSignal(false),
		palettes: ui.NewSignal(shiki.Highlights{}), source: ui.NewSignal("export function Greeting({ name }: { name: string }) {\n  return <strong>Hello, {name}!</strong>\n}")}
	mygo.App.OnReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{Title: "Code Block with Shiki", Width: 670, Height: 530,
			Hidden: true, Content: ui.View(a.view)})
		a.window.OnClosed(cancel)
		a.window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
	}
}
