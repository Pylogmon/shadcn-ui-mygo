package display

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCodeBlockPrecomputedHighlightsMapNormalizedUTF8Spans(t *testing.T) {
	source := "u測\r\n\r\nxyz"
	foreground := s.RGB(2, 113, 225)
	highlights, err := NewCodeBlockHighlights(source, []CodeBlockHighlightSpan{
		{Start: 1, End: 7, Foreground: foreground, Italic: true},
		{Start: 8, End: 9, Foreground: foreground, Italic: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]editor.Token{
		{{End: 1, Kind: editor.TokenText}, {End: 4, Kind: 1}},
		nil,
		{{End: 1, Kind: 1}, {End: 2, Kind: editor.TokenText}, {End: 3, Kind: 1}},
	}
	if len(highlights.lines) != len(want) {
		t.Fatalf("lines=%v", highlights.lines)
	}
	for i := range want {
		if !slices.Equal(highlights.lines[i], want[i]) {
			t.Fatalf("line %d: %v, want %v", i, highlights.lines[i], want[i])
		}
	}
	for _, invalid := range [][]CodeBlockHighlightSpan{
		{{Start: -1, End: 1}},
		{{Start: 0, End: 2}},
		{{Start: 2, End: 4}},
		{{Start: 0, End: 10}},
		{{Start: 0, End: 4}, {Start: 1, End: 4}},
	} {
		if _, err := NewCodeBlockHighlights(source, invalid); err == nil {
			t.Fatalf("invalid byte ranges accepted: %v", invalid)
		}
	}
}

func TestCodeBlockPrecomputedHighlightsPreserveNativeTextState(t *testing.T) {
	const original = "START 測試\n\nSECOND"
	source, language := ui.NewSignal(original), ui.NewSignal("text")
	state := CodeBlockState{}
	existing := editor.TextBackground{Start: 6, End: 9, Color: s.RGB(160, 128, 120)}
	state.Editor.TextBackgrounds = []editor.TextBackground{existing}
	highlightSource := ui.NewSignal((*CodeBlockHighlights)(nil))
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "Source", Source: source, LanguageSource: language,
			State: &state, HighlightSource: highlightSource, LineNumbers: true, Height: 96})
	}, 400, 200)
	field := codeBlockField(t, r, "Source")
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 8})
	r.Key(ui.Cmd, ui.KeyA)
	buffer := state.Editor.Buffer
	selection := state.Editor.Selection()

	red, green := s.RGB(251, 2, 97), s.RGB(3, 190, 91)
	highlights, err := NewCodeBlockHighlights(source.Peek(), []CodeBlockHighlightSpan{
		{Start: 0, End: 5, Foreground: red, Bold: true},
		{Start: len(source.Peek()) - 6, End: len(source.Peek()), Background: green, Italic: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	highlightSource.Set(highlights)
	r.Frame()
	if buffer != state.Editor.Buffer || selection != state.Editor.Selection() || r.Clipboard() != "" {
		t.Fatal("delayed highlighting disturbed buffer, selection or clipboard")
	}
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != original {
		t.Fatalf("native selection copied %q", r.Clipboard())
	}
	r.Key(0, ui.KeyLeft)
	field = codeBlockField(t, r, "Source")
	if !field.ReadOnly || field.Value != original || !r.Focused("Source") {
		t.Fatal("precomputed colors changed focus or accessible content")
	}
	assertPaint := func(want color.RGBA, expected bool) {
		t.Helper()
		image := r.Image()
		for y := int(field.Bounds.Y); y < int(field.Bounds.Y+field.Bounds.H); y++ {
			for x := int(field.Bounds.X); x < int(field.Bounds.X+field.Bounds.W); x++ {
				if image.RGBAAt(x, y) == want {
					if !expected {
						t.Fatalf("stale native pixel %v", want)
					}
					return
				}
			}
		}
		if expected {
			t.Fatalf("missing native pixel %v", want)
		}
	}
	redPixel, greenPixel := color.RGBA{251, 2, 97, 255}, color.RGBA{3, 190, 91, 255}
	assertPaint(redPixel, true)
	assertPaint(greenPixel, true)
	if !state.Editor.Theme.Tokens[1].Bold || !state.Editor.Theme.Tokens[2].Italic {
		t.Fatal("token typography did not reach the editor")
	}
	source.Set(source.Peek() + "\nnew text")
	r.Frame()
	assertPaint(redPixel, false)
	assertPaint(greenPixel, false)
	if buffer != state.Editor.Buffer || state.Editor.Buffer.String() != source.Peek() || !slices.Equal(state.Editor.TextBackgrounds, []editor.TextBackground{existing}) {
		t.Fatal("obsolete highlighting leaked into the edited source")
	}
	source.Set("\x1b[31mSTART\x1b[m")
	language.Set("ansi")
	r.Frame()
	if got := buffer.String(); got != "START" || buffer != state.Editor.Buffer {
		t.Fatalf("ANSI did not retain its original formatting pipeline: %q", got)
	}
}

func TestCodeBlockPrecomputedHighlightsKeepBackgroundsBeyondStyleBudget(t *testing.T) {
	var spans []CodeBlockHighlightSpan
	for i := range 25 {
		spans = append(spans, CodeBlockHighlightSpan{
			Start: i, End: i + 1, Foreground: s.RGB(uint8(i+1), 2, 3), Background: s.RGB(18, 28, 38),
		})
	}
	highlights, err := NewCodeBlockHighlights(strings.Repeat("x", len(spans)), spans)
	if err != nil || len(highlights.styles) != 25 || len(highlights.lines[0]) != 24 || len(highlights.backgrounds) != len(spans) {
		t.Fatalf("style limit fell back incorrectly: %+v, %v", highlights, err)
	}
}
