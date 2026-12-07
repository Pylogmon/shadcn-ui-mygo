package gallery

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	wrap, skipTab *ui.Signal[bool]
	expanded      *ui.Signal[bool]
	trace         [2]*ui.Signal[bool]
	tab           *ui.Signal[int]
	started       time.Time
	dialog        *ui.Signal[bool]
	saving        *ui.Signal[bool]
	status        *ui.Signal[string]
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

func (p *codeBlockCompositionPreviewState) view(host *desktop.Host, window *mygo.Window, native bool) {
	p.sourceRecipePicker.view(host, native, "source-code-block", "Code Block compositions", "Code Block configuration", "Code Block language", codeBlockCompositionRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*codeBlockCompositionDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			draft = &codeBlockCompositionDraft{wrap: ui.NewSignal(signalField(&p.recipe).Peek() == "actions"), trace: [2]*ui.Signal[bool]{ui.NewSignal(bool(true)), ui.NewSignal(bool(true))}}
			p.drafts[p.recipe.Peek()] = draft
		}
		width := float32(448)
		switch signalField(&p.recipe).Peek() {
		case "demo":
			width = 512
		case "create-typeset":
			width = 672
		}
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(12)).Children(func() {
			p.draw(window, draft)
			status := signalField(&draft.status)
			ui.Show(func() bool { return status.Get() != "" }, func() {
				ui.Text(status).Role(ui.RoleStatus).Style(s.FontSize(13))
			})
		})
	})
}

func (p *codeBlockCompositionPreviewState) draw(window *mygo.Window, draft *codeBlockCompositionDraft) {

	switch signalField(&p.recipe).Peek() {
	case "demo", "actions":
		props := display.CodeBlockProps{Title: "Terminal", Code: codeSourceActions}
		name, icon := "lint.log", outlined.Terminal()
		if signalField(&p.recipe).Peek() == "demo" {
			name, icon = "route.ts", outlined.Code()
			props.Title, props.Language, props.Code = "app/api/chat/route.ts", "ts", codeSourceDemo
			props.LineNumbers, props.Lines = true, codeHighlightedLines(5, 6, 7, 8, 9)
		}
		p.actions(window, draft, props, name, codeRecipeTitle(props.Title, icon))
	case "usage":
		codeRecipeBlock(display.CodeBlockProps{Title: "Terminal", Code: codeSourceBasic})
	case "basic":
		codeRecipeBlock(display.CodeBlockProps{Label: "Build output", Code: codeSourceBasic, HideCopy: true})
	case "header":
		display.CodeBlockWith(display.CodeBlockProps{Title: "Terminal", Code: codeSourceHeader}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal()), Actions: codeRecipeCopy("pnpm add ai @ai-sdk/react zod")})
	case "floating":
		codeRecipeBlock(display.CodeBlockProps{Label: "Installation output", Code: codeSourceFloating})
	case "numbers":
		codeRecipeBlock(display.CodeBlockProps{Label: "Numbered source", Code: codeSourceLineNumbers, LineNumbers: true, HideCopy: true})
	case "start":
		codeRecipeBlock(display.CodeBlockProps{Title: "app/dashboard/page.tsx", Code: codeSourceStartLine, Language: "tsx", StartLine: 995, LineNumbers: true, HideCopy: true})
	case "wrap":
		codeRecipeBlock(display.CodeBlockProps{Label: "Unwrapped error", Code: codeSourceWrap, HideCopy: true})
		codeRecipeBlock(display.CodeBlockProps{Label: "Wrapped error", Code: codeSourceWrap, Wrap: true, HideCopy: true})
	case "highlighted":
		codeRecipeBlock(display.CodeBlockProps{Label: "Highlighted lines", Code: codeSourceHighlightLines, LineNumbers: true, HideCopy: true, Lines: codeHighlightedLines(2, 3)})
	case "diff":
		code, lines := codeRecipeDiff(codeSourceDiff)
		display.CodeBlockWith(display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Lines: lines}, display.CodeBlockSlots{Actions: codeRecipeCopy(codeSourceDiff)})
	case "height":
		codeRecipeBlock(display.CodeBlockProps{Title: "Logs", Code: codeSourceLogs, MaxHeight: 168, ScrollFade: display.CodeBlockScrollFadeVertical})
	case "more", "more-scroll":
		var maximum float32
		if signalField(&p.recipe).Get() == "more-scroll" {
			maximum = 360
		}
		codeRecipeShowMore(draft, codeSourceShowMore, maximum)
	case "size":
		for _, size := range []display.CodeBlockSize{display.CodeBlockDefaultSize, display.CodeBlockSmall} {
			display.CodeBlockWith(display.CodeBlockProps{Title: "Terminal", Code: codeSourceSize, Wrap: true, Size: size}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())}).Key(size)
		}
	case "destructive":
		codeRecipeBlock(display.CodeBlockProps{Title: "Error", Code: codeSourceDestructive, Wrap: true, Variant: display.CodeBlockDestructive})
	case "trace", "tabs", "chat", "typeset":
		p.composition(draft)
	case "rtl":
		p.rtl()
	case "syntax":
		codeRecipeBlock(display.CodeBlockProps{Title: "getWeather output", Code: codeSourceHighlighting, Language: "json", HideCopy: true,
			Highlights: codeRecipeHighlights("json")})
	case "languages":
		for _, sample := range []struct{ name, language, code string }{
			{"app/globals.css", "css", codeSourceCSS}, {"main.py", "python", codeSourcePython}, {"notes.txt", "text", "A language that is not in the list renders as plain text."},
		} {
			codeRecipeBlock(display.CodeBlockProps{Title: sample.name, Code: sample.code, Language: sample.language, HideCopy: true,
				Highlights: codeRecipeHighlights(sample.language)})
		}
	case "ansi":
		control.Checkbox(signalField(&draft.skipTab), tr("Skip terminal text when tabbing"), control.CheckboxProps{})
		display.CodeBlockWith(display.CodeBlockProps{Title: "Terminal", Label: "Terminal output", Code: codeSourceANSI,
			Language: "ansi", Wrap: true, SkipTabSource: signalField(&draft.skipTab).Get}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())})
	case "stream":
		codeRecipeStream(draft, codeRecipeStreamBlocks)
	case "markdown":
		p.markdown(draft)
	default:
		p.drawCreate(window, draft)
	}
}

func codeRecipeBlock(props display.CodeBlockProps) ui.Element {
	return display.CodeBlockWith(props, display.CodeBlockSlots{})
}

func codeRecipeTitle(title string, icon *ui.SVG) func() {
	return func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.NoShrink(true)).AccessHidden(true)
			display.CodeBlockTitle(title)
		})
	}
}

func codeRecipeCopy(source string) func() {
	return func() {
		display.CodeBlockCopyButton(source, display.CodeBlockCopyProps{Label: tr("Copy code"), CopiedLabel: tr("Copied")})
	}
}

func (p *codeBlockCompositionPreviewState) actions(window *mygo.Window, draft *codeBlockCompositionDraft, props display.CodeBlockProps, name string, header func()) {
	props.WrapSource = signalField(&draft.wrap).Get
	display.CodeBlockWith(props, display.CodeBlockSlots{
		Header: header,
		Actions: func() {

			wrap := control.Toggle(signalField(&draft.wrap), "", control.ToggleProps{Label: tr("Wrap lines"), Icon: outlined.WrapText(), Size: control.IconExtraSmall})
			display.CodeBlockAction(wrap)
			download := control.Button("", control.ButtonProps{Label: tr("Download"), Icon: outlined.Download(), Size: control.IconExtraSmall,
				Variant: control.Ghost, Disabled: p.save == nil && window == nil, DisabledSource: signalField(&draft.saving).Get})
			display.CodeBlockAction(download).OnClick(func() {
				p.download(window, draft, name, props.Code)
			})
			codeRecipeCopy(props.Code)()
		},
	})
}

func (p *codeBlockCompositionPreviewState) download(window *mygo.Window, draft *codeBlockCompositionDraft, name, code string) {
	saving, status := signalField(&draft.saving), signalField(&draft.status)
	saving.Set(true)
	status.Set("")
	title, failed, saved := tr("Save code"), tr("Could not save the code file."), tr("Saved %s")
	finished := func(path string, err error) {
		saving.Set(false)
		if err != nil {
			status.Set(failed)
		} else if path != "" {
			status.Set(fmt.Sprintf(saved, filepath.Base(path)))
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
