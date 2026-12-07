package display

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCodeBlockANSIStylesStayOnTheirLogicalLine(t *testing.T) {
	const source = "\x1b[1;31;44mFirst\r\nSecond\n\x1b]8;;unfinished\nThird\n\x1b[2;92m✓"
	const visible = "First\nSecond\n\nThird\n✓"
	document := parseCodeANSI(source, true)
	if document.text != visible || CodeBlockANSIText(source) != visible {
		t.Fatalf("ANSI text or clipboard split lines incorrectly: %q", document.text)
	}
	buffer := editor.NewBuffer(visible)
	tokenizer := document.language.Tokenizer.(editor.HighlighterFunc)(buffer.Snapshot(), func() {})
	// Read distant rows first, as the editor can after a scroll or find.
	for _, example := range []struct {
		line int
		want []editor.Token
	}{
		{4, []editor.Token{{End: len("✓"), Kind: 2}}},
		{2, nil},
		{3, []editor.Token{{End: len("Third"), Kind: editor.TokenText}}},
		{1, []editor.Token{{End: len("Second"), Kind: editor.TokenText}}},
		{0, []editor.Token{{End: len("First"), Kind: 1}}},
	} {
		got, _ := tokenizer.Tokens(example.line, buffer.Snapshot().Line(example.line), nil)
		if !slices.Equal(got, example.want) {
			t.Fatalf("line %d tokens: %v, want %v", example.line, got, example.want)
		}
	}
	if len(document.backgrounds) != 1 || document.backgrounds[0].end != len("First") || !document.paints[1].bold {
		t.Fatalf("line styles: %+v / %+v", document.backgrounds, document.paints)
	}
	for _, example := range []struct {
		dark           bool
		regular, faint s.Color
	}{
		{false, s.Hex("#d73a49"), s.Hex("#22863a80")},
		{true, s.Hex("#ea4a5a"), s.Hex("#85e89d80")},
	} {
		firstFG, _ := document.paints[1].colors(s.Transparent, s.Transparent, example.dark)
		faintFG, _ := document.paints[2].colors(s.Transparent, s.Transparent, example.dark)
		if firstFG != example.regular || faintFG != example.faint {
			t.Fatalf("theme %v ANSI colors: %v, %v", example.dark, firstFG, faintFG)
		}
	}
}

func TestCodeBlockANSITextStripsControlsWithoutChangingUTF8(t *testing.T) {
	source := "start\x1b[32m✓\x1b[m\t测\r\n\x1b]8;;https://example.com\x1b\\link\x1b]8;;\a\x1b[2J\x1bPcontrol text\x1b\\\a\x7fend\x1b[38;2;255"
	if got, want := CodeBlockANSIText(source), "start✓\t测\nlinkend"; got != want {
		t.Fatalf("visible output %q, want %q", got, want)
	}
}

func TestCodeBlockANSIPaintsNativeTextAndKeepsCopyPlain(t *testing.T) {
	const source = "\x1b[1;31mFAIL\x1b[0m \x1b[38;2;16;142;201m測試\x1b[0m\n\x1b[48;5;196mResult\x1b[0m"
	const visible = "FAIL 測試\nResult"
	state := CodeBlockState{}
	existing := editor.TextBackground{Start: 1, End: 2, Color: s.RGB(160, 128, 120)}
	state.Editor.TextBackgrounds = []editor.TextBackground{existing}
	code, language := ui.NewSignal(source), ui.NewSignal("ANSI")
	r := ui.NewTesterWith(func() {
		(&theme.Controller{Mode: theme.DarkMode}).Apply()
		CodeBlockWith(CodeBlockProps{Title: "Terminal", Label: "Terminal output", Source: code, LanguageSource: language, State: &state, LineNumbers: true}, CodeBlockSlots{})
	}, 440, 220, ui.TesterOptions{Dark: true})
	field := codeBlockField(t, r, "Terminal output")
	if !field.ReadOnly || field.Value != visible || state.Editor.Buffer.String() != visible {
		t.Fatalf("terminal escape bytes entered the native accessible text: %q / %q", field.Value, state.Editor.Buffer.String())
	}
	image := r.Image()
	observed := make(map[color.RGBA]bool)
	for y := int(field.Bounds.Y); y < int(field.Bounds.Y+field.Bounds.H); y++ {
		for x := int(field.Bounds.X); x < int(field.Bounds.X+field.Bounds.W); x++ {
			observed[image.RGBAAt(x, y)] = true
		}
	}
	for _, color := range []color.RGBA{{R: 234, G: 74, B: 90, A: 255}, {R: 16, G: 142, B: 201, A: 255}, {R: 255, A: 255}} {
		if !observed[color] {
			t.Fatalf("terminal color %v was never drawn in the native editor", color)
		}
	}
	if err := r.Click("Copy code"); err != nil || r.Clipboard() != visible {
		t.Fatalf("default copy included escape sequences or numbers: %v, %q", err, r.Clipboard())
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + 18, Y: field.Bounds.Y + 8})
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != visible {
		t.Fatalf("editor selection did not copy the same plain text: %q", r.Clipboard())
	}
	buffer := state.Editor.Buffer
	code.Set("\x1b[32mPASS\x1b[0m " + source)
	r.Frame()
	if buffer != state.Editor.Buffer || buffer.String() != "PASS "+visible {
		t.Fatal("terminal updates must patch the existing editor buffer")
	}
	code.Set("package main")
	language.Set("go")
	r.Frame()
	if buffer != state.Editor.Buffer || state.Editor.Buffer.Language() != editor.LanguageNamed("go") || len(state.Editor.TextBackgrounds) != 1 || state.Editor.TextBackgrounds[0] != existing {
		t.Fatal("leaving terminal mode lost the caller's normal editor state")
	}
}
