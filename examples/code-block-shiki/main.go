package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/egoist/mygo"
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

	source, language               string
	requestSource, requestLanguage string
	palettes                       shiki.Highlights
	status                         string
	appearance                     theme.Controller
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

func (a *application) view(c *ui.Context) {
	a.appearance.Apply(c)
	tokens := theme.TokensOf(c)
	ui.Column(c).Fill().Padding(20).Gap(12).Background(tokens.Background).Children(func() {
		ui.Row(c).Gap(12).Children(func() {
			control.NativeSelect(c, &a.language, control.SelectProps{Label: "Language", Options: languages}).Width(180)
			if control.Button(c, "Toggle appearance", control.ButtonProps{Variant: control.Outline}).Clicked() {
				a.appearance.Toggle(tokens.Dark)
				c.Invalidate()
			}
		})
		control.Textarea(c, &a.source, control.TextareaProps{Label: "Source to highlight", Rows: 6})
		a.updateHighlights()
		palette := a.palettes.Light
		if tokens.Dark {
			palette = a.palettes.Dark
		}
		display.CodeBlock(c, display.CodeBlockProps{
			Title: "Highlighted source", Code: a.source, Language: a.language,
			LineNumbers: true, Height: 220, Highlights: palette,
		})
		if a.status != "" {
			ui.Text(c, a.status).Role(ui.RoleStatus)
		}
	})
}

func (a *application) updateHighlights() {
	if a.window == nil || a.source == a.requestSource && a.language == a.requestLanguage {
		return
	}
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	source, language := a.source, a.language
	a.requestSource, a.requestLanguage = source, language
	a.palettes, a.status = shiki.Highlights{}, "Highlighting…"
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(120 * time.Millisecond):
		}
		result, err := a.client.Highlight(ctx, source, language)
		a.window.Update(func() {
			if ctx.Err() != nil || a.source != source || a.language != language {
				return
			}
			a.palettes, a.status = result, ""
			if err != nil {
				a.status = err.Error()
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
	a := &application{ctx: ctx, client: client, language: "tsx",
		source: "export function Greeting({ name }: { name: string }) {\n  return <strong>Hello, {name}!</strong>\n}"}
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
