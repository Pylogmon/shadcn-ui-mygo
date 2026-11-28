package gallery

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

type codeBlockCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*codeBlockCompositionDraft
	save   func(string, string, func(string, error))
}

type codeBlockCompositionDraft struct {
	wrap, expanded, skipTab bool
	trace                   [2]bool
	tab                     int
	started                 time.Time
	dialog                  bool
	saving                  bool
	status                  string
}

var codeBlockGuideRecipes = []control.Option{
	{Value: "demo", Label: "Code Block demo (docs)"},
	{Value: "usage", Label: "Code Block usage (docs)"},
	{Value: "basic", Label: "Basic Code Block (docs)"},
	{Value: "header", Label: "Code Block Header (docs)"},
	{Value: "actions", Label: "Code Block Actions (docs)"},
	{Value: "floating", Label: "Code Block Floating Actions (docs)"},
	{Value: "numbers", Label: "Code Block Line Numbers (docs)"},
	{Value: "start", Label: "Code Block Start Line (docs)"},
	{Value: "wrap", Label: "Code Block Wrap (docs)"},
	{Value: "highlighted", Label: "Code Block Highlighted Lines (docs)"},
	{Value: "diff", Label: "Code Block Diff (docs)"},
	{Value: "height", Label: "Code Block Height (docs)"},
	{Value: "more", Label: "Code Block Show More (docs)"},
	{Value: "more-scroll", Label: "Code Block Show More with Scrolling (docs)"},
	{Value: "size", Label: "Code Block Sizes (docs)"},
	{Value: "destructive", Label: "Destructive Code Block (docs)"},
	{Value: "trace", Label: "Code Block in Trace (docs)"},
	{Value: "tabs", Label: "Code Block in Tabs (docs)"},
	{Value: "chat", Label: "Code Block in Message (docs)"},
	{Value: "typeset", Label: "Code Block in Prose (docs)"},
	{Value: "rtl", Label: "Translated Code Block"},
	{Value: "syntax", Label: "Code Block Syntax Highlighting (docs)"},
	{Value: "languages", Label: "Code Block Languages (docs)"},
	{Value: "ansi", Label: "Code Block Terminal Output (docs)"},
	{Value: "stream", Label: "Streaming Code Block (docs)"},
	{Value: "markdown", Label: "Code Block in Markdown (docs)"},
}

var codeBlockCompositionRecipes = append(codeBlockGuideRecipes, codeBlockCreateRecipes...)

func (p *codeBlockCompositionPreviewState) view(c *ui.Context, host *desktop.Host, window *mygo.Window, native bool) {
	p.sourceRecipePicker.view(c, host, native, "source-code-block", "Code Block compositions", "Code Block configuration", "Code Block language", codeBlockCompositionRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*codeBlockCompositionDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &codeBlockCompositionDraft{wrap: p.recipe == "actions", trace: [2]bool{true, true}}
			p.drafts[p.recipe] = draft
		}
		width := float32(448)
		switch p.recipe {
		case "demo":
			width = 512
		case "create-typeset":
			width = 672
		}
		ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(12).Children(func() {
			p.draw(child, window, draft)
			if draft.status != "" {
				ui.Text(child, draft.status).Role(ui.RoleStatus).FontSize(13)
			}
		})
	})
}

func (p *codeBlockCompositionPreviewState) draw(c *ui.Context, window *mygo.Window, draft *codeBlockCompositionDraft) {
	switch p.recipe {
	case "demo", "actions":
		props := display.CodeBlockProps{Title: "Terminal", Code: codeSourceActions}
		name, icon := "lint.log", outlined.Terminal()
		if p.recipe == "demo" {
			name, icon = "route.ts", outlined.Code()
			props.Title, props.Language, props.Code = "app/api/chat/route.ts", "ts", codeSourceDemo
			props.LineNumbers, props.Lines = true, codeHighlightedLines(5, 6, 7, 8, 9)
		}
		p.actions(c, window, draft, props, name, codeRecipeTitle(props.Title, icon))
	case "usage":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "Terminal", Code: codeSourceBasic})
	case "basic":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Build output", Code: codeSourceBasic, HideCopy: true})
	case "header":
		display.CodeBlockWith(c, display.CodeBlockProps{Title: "Terminal", Code: codeSourceHeader}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal()), Actions: codeRecipeCopy("pnpm add ai @ai-sdk/react zod")})
	case "floating":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Installation output", Code: codeSourceFloating})
	case "numbers":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Numbered source", Code: codeSourceLineNumbers, LineNumbers: true, HideCopy: true})
	case "start":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "app/dashboard/page.tsx", Code: codeSourceStartLine, Language: "tsx", StartLine: 995, LineNumbers: true, HideCopy: true})
	case "wrap":
		codeRecipeBlock(c.Key("unwrapped"), display.CodeBlockProps{Label: "Unwrapped error", Code: codeSourceWrap, HideCopy: true})
		codeRecipeBlock(c.Key("wrapped"), display.CodeBlockProps{Label: "Wrapped error", Code: codeSourceWrap, Wrap: true, HideCopy: true})
	case "highlighted":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Highlighted lines", Code: codeSourceHighlightLines, LineNumbers: true, HideCopy: true, Lines: codeHighlightedLines(2, 3)})
	case "diff":
		code, lines := codeRecipeDiff(codeSourceDiff)
		display.CodeBlockWith(c, display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Lines: lines}, display.CodeBlockSlots{Actions: codeRecipeCopy(codeSourceDiff)})
	case "height":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "Logs", Code: codeSourceLogs, MaxHeight: 168, ScrollFade: display.CodeBlockScrollFadeVertical})
	case "more", "more-scroll":
		var maximum float32
		if p.recipe == "more-scroll" {
			maximum = 360
		}
		codeRecipeShowMore(c, draft, codeSourceShowMore, maximum)
	case "size":
		for _, size := range []display.CodeBlockSize{display.CodeBlockDefaultSize, display.CodeBlockSmall} {
			display.CodeBlockWith(c.Key(size), display.CodeBlockProps{Title: "Terminal", Code: codeSourceSize, Wrap: true, Size: size}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())})
		}
	case "destructive":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "Error", Code: codeSourceDestructive, Wrap: true, Variant: display.CodeBlockDestructive})
	case "trace", "tabs", "chat", "typeset":
		p.composition(c, draft)
	case "rtl":
		p.rtl(c)
	case "syntax":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "getWeather output", Code: codeSourceHighlighting, Language: "json", HideCopy: true,
			Highlights: codeRecipeHighlights(c, "json")})
	case "languages":
		for _, sample := range []struct{ name, language, code string }{
			{"app/globals.css", "css", codeSourceCSS}, {"main.py", "python", codeSourcePython}, {"notes.txt", "text", "A language that is not in the list renders as plain text."},
		} {
			codeRecipeBlock(c.Key(sample.language), display.CodeBlockProps{Title: sample.name, Code: sample.code, Language: sample.language, HideCopy: true,
				Highlights: codeRecipeHighlights(c, sample.language)})
		}
	case "ansi":
		control.Checkbox(c, &draft.skipTab, tr(c, "Skip terminal text when tabbing"), control.CheckboxProps{})
		display.CodeBlockWith(c, display.CodeBlockProps{Title: "Terminal", Label: "Terminal output", Code: codeSourceANSI,
			Language: "ansi", Wrap: true, SkipTab: draft.skipTab}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())})
	case "stream":
		codeRecipeStream(c, draft, codeRecipeStreamBlocks)
	case "markdown":
		p.markdown(c, draft)
	default:
		p.drawCreate(c, window, draft)
	}
}

func codeRecipeBlock(c *ui.Context, props display.CodeBlockProps) ui.Element {
	return display.CodeBlockWith(c, props, display.CodeBlockSlots{})
}

func codeRecipeTitle(title string, icon *ui.SVG) func(*ui.Context) {
	return func(c *ui.Context) {
		ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icon).Size(16, 16).Shrink(0).AccessHidden(true)
			display.CodeBlockTitle(c, title)
		})
	}
}

func codeRecipeCopy(source string) func(*ui.Context) {
	return func(c *ui.Context) {
		display.CodeBlockCopyButton(c, source, display.CodeBlockCopyProps{Label: tr(c, "Copy code"), CopiedLabel: tr(c, "Copied")})
	}
}

func (p *codeBlockCompositionPreviewState) actions(c *ui.Context, window *mygo.Window, draft *codeBlockCompositionDraft, props display.CodeBlockProps, name string, header func(*ui.Context)) {
	props.Wrap = draft.wrap
	display.CodeBlockWith(c, props, display.CodeBlockSlots{
		Header: header,
		Actions: func(child *ui.Context) {
			wrap := control.Toggle(child, &draft.wrap, "", control.ToggleProps{Label: tr(child, "Wrap lines"), Icon: outlined.WrapText(), Size: control.IconExtraSmall})
			if display.CodeBlockAction(child, wrap).Changed() {
				child.Invalidate()
			}
			download := control.Button(child, "", control.ButtonProps{Label: tr(child, "Download"), Icon: outlined.Download(), Size: control.IconExtraSmall, Variant: control.Ghost, Disabled: draft.saving || p.save == nil && window == nil})
			if display.CodeBlockAction(child, download).Clicked() {
				p.download(child, window, draft, name, props.Code)
			}
			codeRecipeCopy(props.Code)(child)
		},
	})
}

func (p *codeBlockCompositionPreviewState) download(c *ui.Context, window *mygo.Window, draft *codeBlockCompositionDraft, name, code string) {
	draft.saving, draft.status = true, ""
	title, failed, saved := tr(c, "Save code"), tr(c, "Could not save the code file."), tr(c, "Saved %s")
	finished := func(path string, err error) {
		draft.saving = false
		if err != nil {
			draft.status = failed
		} else if path != "" {
			draft.status = fmt.Sprintf(saved, filepath.Base(path))
		}
	}
	if p.save != nil {
		p.save(name, code, finished)
		return
	}
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: title, Parent: window, DefaultPath: name})
		if err == nil && path != "" {
			err = writeCodeExport(path, code)
		}
		window.Update(func() { finished(path, err) })
	}()
}

func writeCodeExport(path, text string) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".shadcn-code-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.WriteString(text)
	closeErr := temporary.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temporary.Name(), path)
}

func codeHighlightedLines(indices ...int) []display.CodeBlockLine {
	lines := make([]display.CodeBlockLine, len(indices))
	for i, line := range indices {
		lines[i] = display.CodeBlockLine{Index: line, Variant: display.CodeLineHighlighted}
	}
	return lines
}

func codeRecipeDiff(source string) (string, []display.CodeBlockLine) {
	raw := strings.Split(source, "\n")
	var decoration []display.CodeBlockLine
	for i, line := range raw {
		if line == "" {
			continue
		}
		switch line[0] {
		case '+':
			decoration = append(decoration, display.CodeBlockLine{Index: i, Variant: display.CodeLineAdded})
		case '-':
			decoration = append(decoration, display.CodeBlockLine{Index: i, Variant: display.CodeLineRemoved})
		case ' ':
		default:
			continue
		}
		raw[i] = line[1:]
	}
	return strings.Join(raw, "\n"), decoration
}

var codeSourceLogs = func() string {
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = fmt.Sprintf("[%02d] GET /api/chat 200 in %dms", i+1, 12+(i*7)%40)
	}
	return strings.Join(lines, "\n")
}()
