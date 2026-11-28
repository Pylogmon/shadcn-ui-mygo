package shiki

import (
	"context"
	"errors"
	"image/color"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTokenPaletteValidatesColorsAndPreservesUTF8(t *testing.T) {
	const source = "測試\r\ntext"
	reply := response{Tokens: []token{{Start: 0, End: 6, Light: ink{Foreground: "#02fe02"}, Dark: ink{Background: "#ff00ff80"}}}}
	result, err := reply.highlights(source)
	if err != nil || result.Light == nil || result.Dark == nil {
		t.Fatalf("palettes: %+v, %v", result, err)
	}
	reply.Tokens[0].Dark.Foreground = "bad color"
	if _, err := reply.highlights(source); err == nil {
		t.Fatal("malformed color passed validation")
	}
	reply.Tokens[0].Dark.Foreground = ""
	reply.Tokens[0].End = 2
	if _, err := reply.highlights(source); err == nil {
		t.Fatal("palette split a UTF-8 code point")
	}
}

func TestWorkerWithPinnedShiki(t *testing.T) {
	project := os.Getenv("SHADCN_SHIKI_TEST_PROJECT")
	if project == "" {
		t.Skip("SHADCN_SHIKI_TEST_PROJECT is needed for the JavaScript integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	client, err := Open(ctx, Options{ProjectDir: project})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	for _, sample := range []struct{ language, source string }{
		{"sh", "echo '測試'"},
		{"css", ".test { color: red; }"},
		{"diff", "-before\n+after"},
		{"html", "<em>🦊</em>"},
		{"js", "const message = '測試'"},
		{"json", "{\r\n  \"🦊\":42\r\n}"},
		{"jsx", "const element = <b>Hi</b>"},
		{"md", "# Highlighter\n\n**Text**"},
		{"py", "def greet():\n    return \"hi\""},
		{"sql", "select language from demo"},
		{"tsx", "const element: React.ReactNode = <b>Hi</b>"},
		{"ts", "const greeting: string = 'Hi'"},
		{"yml", "greeting: hello"},
	} {
		t.Run(sample.language, func(t *testing.T) {
			t.Parallel()
			result, err := client.Highlight(ctx, sample.source, sample.language)
			if err != nil || result.Light == nil || result.Dark == nil {
				t.Fatalf("highlight %s: %+v, %v", sample.language, result, err)
			}
		})
	}
	t.Run("optional fallback", func(t *testing.T) {
		for _, name := range []string{"text", "", "ansi", "../../other-module"} {
			result, err := client.Highlight(ctx, "\x1b[32mOK", name)
			if err != nil || result != (Highlights{}) {
				t.Fatalf("fallback for %q: %+v, %v", name, result, err)
			}
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := client.Highlight(canceled, "{}", "json"); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled request: %v", err)
		}
	})
	t.Run("native pixels", func(t *testing.T) {
		const source = "{\n  \"weather\": 42\n}"
		palettes, err := client.Highlight(ctx, source, "json")
		if err != nil {
			t.Fatal(err)
		}
		r := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			display.CodeBlock(c, display.CodeBlockProps{
				Label: "Source", Code: source, Highlights: palettes.Light, HideCopy: true, Height: 100,
			})
		}, 340, 180)
		field, ok := r.AccessByRole(ui.RoleTextField, "Source")
		if !ok || field.Value != source || !field.ReadOnly {
			t.Fatalf("source accessibility: %+v", field)
		}
		snapshot := r.Image()
		want := color.RGBA{R: 0, G: 92, B: 197, A: 255}
		for y := int(field.Bounds.Y); y < int(field.Bounds.Y+field.Bounds.H); y++ {
			for x := int(field.Bounds.X); x < int(field.Bounds.X+field.Bounds.W); x++ {
				if snapshot.RGBAAt(x, y) == want {
					return
				}
			}
		}
		t.Fatalf("missing Shiki color %v in the native editor", want)
	})
	t.Run("stream and edit", func(t *testing.T) {
		const prefix = "/* 測試\ninside"
		const complete = prefix + "\n*/\nconst x = `🦊\n${value}`"
		const edited = "// replacement\nconst x = true"
		for _, source := range []string{"/* 測試", prefix} {
			if _, err := client.Highlight(ctx, source, "ts"); err != nil {
				t.Fatal(err)
			}
		}
		streamed, err := client.Highlight(ctx, complete, "typescript")
		if err != nil {
			t.Fatal(err)
		}
		afterEdit, err := client.Highlight(ctx, edited, "ts")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := client.Highlight(ctx, "{}", "json"); err != nil {
			t.Fatal(err)
		}
		restarted, err := client.Highlight(ctx, complete, "ts")
		if err != nil || !reflect.DeepEqual(streamed, restarted) {
			t.Fatalf("streamed colors differ from a fresh document: %v", err)
		}
		if _, err := client.Highlight(ctx, "{}", "json"); err != nil {
			t.Fatal(err)
		}
		freshEdit, err := client.Highlight(ctx, edited, "ts")
		if err != nil || !reflect.DeepEqual(afterEdit, freshEdit) {
			t.Fatalf("editing a completed prefix reused old grammar state: %v", err)
		}
	})
}

func TestWorkerRejectsMissingProjectAndCloses(t *testing.T) {
	project := os.Getenv("SHADCN_SHIKI_TEST_PROJECT")
	if project == "" {
		t.Skip("SHADCN_SHIKI_TEST_PROJECT is needed for the JavaScript integration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if unavailable, err := Open(ctx, Options{ProjectDir: t.TempDir()}); err == nil {
		unavailable.Close()
		t.Fatal("opened without the required local dependencies")
	}
	client, err := Open(ctx, Options{ProjectDir: project})
	if err != nil {
		t.Fatal(err)
	}
	client.Close()
	client.Close()
	if _, err := client.Highlight(ctx, "{}", "json"); !errors.Is(err, context.Canceled) {
		t.Fatalf("request after Close: %v", err)
	}
}
