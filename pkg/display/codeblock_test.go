package display

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCodeBlockSkipTabPreservesPointerAndExplicitFocus(t *testing.T) {
	for _, compound := range []bool{false, true} {
		t.Run(map[bool]string{false: "block", true: "content"}[compound], func(t *testing.T) {
			const source = "select me\nsecond line"
			var handle ui.Element
			skip := ui.NewSignal(false)
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
					ui.Button("Before")
					if compound {
						CodeBlockContent(source, CodeBlockContentProps{Label: "Source", Height: 84, Handle: &handle, SkipTabSource: skip.Get})
					} else {
						CodeBlock(CodeBlockProps{Label: "Source", Code: source, HideCopy: true, Height: 84, Handle: &handle, SkipTabSource: skip.Get})
					}
					ui.Button("After")
				})
			}, 390, 210)
			if err := r.Click("Before"); err != nil {
				t.Fatal(err)
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("Source") {
				t.Fatal("default code editor lost its Tab stop")
			}
			skip.Set(true)
			r.Frame()
			if !r.Focused("Source") {
				t.Fatal("changing Tab order discarded existing editor focus")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After") {
				t.Fatal("Tab from the code did not reach the next control")
			}
			r.Key(ui.Shift, ui.KeyTab)
			if !r.Focused("Before") {
				t.Fatal("reverse Tab stopped at skipped code")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After") {
				t.Fatal("forward Tab stopped at skipped code")
			}
			field := codeBlockField(t, r, "Source")
			r.ClickAt(ui.Point{X: field.Bounds.X + 24, Y: field.Bounds.Y + 10})
			r.Key(ui.Cmd, ui.KeyA)
			r.Key(ui.Cmd, ui.KeyC)
			if !r.Focused("Source") || r.Clipboard() != source {
				t.Fatal("pointer selection or clipboard stopped working")
			}
			r.Key(0, ui.KeyTab)
			handle.Focus()
			r.Frame()
			if !r.Focused("Source") {
				t.Fatal("the editor no longer accepts explicit focus")
			}
		})
	}
}

func TestCodeBlockCopiesCurrentSourceWithoutLineNumbers(t *testing.T) {
	source := ui.NewSignal("package main\n\nfunc main() {}\n")
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "main.go", Source: source, Language: "go", LineNumbers: true})
	}, 500, 300)
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if r.Clipboard() != source.Peek() {
		t.Fatalf("clipboard = %q", r.Clipboard())
	}
	source.Set("// 新的源代码\n")
	r.Frame()
	if err := r.Click("Copied"); err != nil {
		t.Fatal(err)
	}
	if r.Clipboard() != source.Peek() {
		t.Fatalf("stale clipboard = %q", r.Clipboard())
	}
}

func codeBlockField(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	field, ok := r.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("native editor %q missing", label)
	}
	return field
}

func TestCodeBlockConfirmedCopyFailureRepeatAndAnnouncement(t *testing.T) {
	copies, failures := 0, 0
	source := ui.NewSignal("first")
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "Output", Source: source, Height: 60, OnCopy: func(value string) {
			copies++
			if value != source.Peek() {
				t.Error("stale copied value")
			}
		}, OnCopyError: func(error) { failures++ }})
	}, 400, 180)
	r.FailClipboard(errors.New("clipboard busy"))
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if copies != 0 || failures != 1 {
		t.Fatalf("unconfirmed copy was reported: copies=%d failures=%d", copies, failures)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Copied"); ok || len(r.Announcements()) != 0 {
		t.Fatal("failed clipboard write announced success")
	}
	r.FailClipboard(nil)
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if copies != 1 || r.Clipboard() != "first" || len(r.Announcements()) != 1 {
		t.Fatal("successful copy did not confirm once")
	}
	r.Advance(time.Second)
	source.Set("second")
	r.Frame()
	if err := r.Click("Copied"); err != nil {
		t.Fatal(err)
	}
	if copies != 2 || r.Clipboard() != "second" {
		t.Fatal("repeat copy did not use latest source")
	}
	// React's copied=true effect is not restarted by setting true again.
	r.Advance(1100 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("repeat copy incorrectly extended the upstream timeout")
	}
	if r.FrameRequested() {
		t.Fatal("expired copy feedback kept an idle frame")
	}
}

func TestCodeBlockNativeEditorSurvivesWrapThemeSizeAndStreamAppend(t *testing.T) {
	state := CodeBlockState{}
	source := ui.NewSignal("first\nsecond")
	wrap, size := ui.NewSignal(false), ui.NewSignal(CodeBlockDefaultSize)
	tokens := ui.NewSignal(theme.Light())
	r := ui.NewTester(func() {
		theme.ScopeFrom(tokens.Get).Children(func() {
			CodeBlock(CodeBlockProps{Source: source, Title: "Stream", State: &state, WrapSource: wrap.Get, SizeSource: size.Get, Height: 80})
		})
	}, 400, 200)
	buffer := state.Editor.Buffer
	field := codeBlockField(t, r, "Stream")
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	state.Editor.Select(0, 5)
	r.Frame()
	wrap.Set(true)
	size.Set(CodeBlockSmall)
	dark := theme.Dark()
	dark.Style = theme.StyleRhea
	tokens.Set(dark)
	source.Update(func(text string) string { return text + "\nthird" })
	r.Frame()
	r.Key(ui.Cmd, ui.KeyC)
	if state.Editor.Buffer != buffer || r.Clipboard() != "first" || !r.Focused("Stream") {
		t.Fatalf("reconfiguration replaced native state: clipboard=%q", r.Clipboard())
	}
	r.Type("mutate")
	r.Key(0, ui.KeyBackspace)
	r.Key(ui.Cmd, ui.KeyZ)
	if state.Editor.Buffer.String() != source.Peek() || !state.Editor.SoftWrap || state.Editor.Font.Size != 12 {
		t.Fatal("read-only native code changed")
	}
}

func TestCodeBlockScrolledTextStaysAlignedWithLineNumbers(t *testing.T) {
	var state CodeBlockState
	source := "func run() {\n" + strings.Repeat("\twork()\n", 12) + "}"
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Label: "Source", Code: source, Language: "go", State: &state,
			Height: 120, LineNumbers: true, HideCopy: true})
	}, 400, 240)
	state.Editor.SetScrollY(state.Editor.LineTop(2))
	r.Frame()
	view := codeBlockField(t, r, "Source").Bounds
	r.ClickAt(ui.Point{X: view.X + 50, Y: view.Y + 10})
	if line := state.Editor.CursorPos().Line; line != 2 {
		t.Fatalf("click beside line number 3 reached source line %d", line+1)
	}
}

func TestCodeBlockNativeWrapAndBoundedAutoHeight(t *testing.T) {
	state := CodeBlockState{}
	wrap := ui.NewSignal(false)
	source := strings.Repeat("a long native wrapped line ", 20)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(280)).Children(func() {
			CodeBlockWith(CodeBlockProps{Code: source, Label: "Wrapped", State: &state, WrapSource: wrap.Get, MaxHeight: 100, HideCopy: true}, CodeBlockSlots{})
		})
	}, 400, 240)
	plain := codeBlockField(t, r, "Wrapped").Bounds.H
	wrap.Set(true)
	r.Frame()
	r.Frame()
	r.Frame()
	field := codeBlockField(t, r, "Wrapped")
	if plain >= field.Bounds.H || field.Bounds.H != 100 {
		t.Fatalf("native wrapped auto height: plain=%g wrapped=%g", plain, field.Bounds.H)
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	r.Key(ui.Cmd, ui.KeyEnd)
	if state.Editor.ScrollY() <= 0 {
		t.Fatal("bounded wrap did not scroll native caret into view")
	}
	state.Editor.Select(0, state.Editor.Buffer.Len())
	r.Frame()
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != source {
		t.Fatal("wrapped copy inserted visual newlines")
	}
}

func TestCodeBlockWrappedAutoHeightTracksWindowWidth(t *testing.T) {
	var state CodeBlockState
	source := strings.Repeat("one native wrapped line ", 12)
	r := ui.NewTester(func() {
		CodeBlockWith(CodeBlockProps{Code: source, Label: "Resizable code", State: &state, Wrap: true,
			HideHeader: true, HideCopy: true}, CodeBlockSlots{})
	}, 220, 600)
	check := func() float32 {
		t.Helper()
		r.Advance(80 * time.Millisecond)
		pending := r.FrameRequested()
		height := codeBlockField(t, r, "Resizable code").Bounds.H
		content := float32(state.Editor.LineTop(state.Editor.Buffer.LineCount()))
		if math.Abs(float64(height-content)) > .25 || pending {
			t.Fatalf("native editor viewport=%g, wrapped content=%g, frame pending=%t", height, content, pending)
		}
		return height
	}
	narrow := check()
	r.Resize(500, 600)
	if wide := check(); wide >= narrow {
		t.Fatalf("the wider viewport did not reduce wrapped height: narrow=%g wide=%g", narrow, wide)
	}
	r.Resize(220, 600)
	if again := check(); again != narrow {
		t.Fatalf("wrapped height was not restored after shrinking: %g vs %g", again, narrow)
	}
}

func TestCodeBlockWrappedFadeDetectsOverflowWhenWindowNarrows(t *testing.T) {
	var state CodeBlockState
	fade := ui.NewSignal(CodeBlockScrollFadeAuto)
	source := strings.Repeat("one native wrapped line ", 12)
	r := ui.NewTester(func() {
		tokens := theme.Light()
		tokens.Muted = s.RGB(35, 80, 165)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			CodeBlockWith(CodeBlockProps{Code: source, Label: "Wrapped", State: &state, Wrap: true, Height: 160,
				HideHeader: true, HideCopy: true, ScrollFadeSource: fade.Get,
				Lines: []CodeBlockLine{{Index: 0, Variant: CodeLineHighlighted}}}, CodeBlockSlots{})
		})
	}, 550, 260)
	if content := state.Editor.LineTop(1); content >= 160 {
		t.Fatalf("the wide fixture must fit all the code, content=%g", content)
	}
	r.Resize(220, 260)
	r.Advance(80 * time.Millisecond)
	pending := r.FrameRequested()
	view := codeBlockField(t, r, "Wrapped").Bounds
	if content := state.Editor.LineTop(1); content <= float64(view.H) || state.Editor.ScrollY() != 0 || pending {
		t.Fatalf("the narrow fixture did not settle at the top with overflow: content=%g view=%v", content, view)
	}
	sample := func() color.RGBA {
		return r.Image().RGBAAt(int(view.X-8), int(view.Y+view.H-3))
	}
	masked := sample()
	fade.Set(CodeBlockScrollFadeNone)
	r.Frame()
	if plain := sample(); plain == masked {
		t.Fatalf("the bottom fade did not appear after narrowing: pixel=%v", plain)
	}
}

func TestCodeBlockVerticalScrollFadeFollowsNativeViewport(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			var state CodeBlockState
			fade := ui.NewSignal(CodeBlockScrollFadeAuto)
			wrap := ui.NewSignal(false)
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			tokens.Muted = s.RGB(35, 80, 165)
			source := strings.Repeat("row\n", 49) + "row"
			lines := make([]CodeBlockLine, 50)
			for i := range lines {
				lines[i] = CodeBlockLine{Index: i, Variant: CodeLineHighlighted}
			}
			r := ui.NewTester(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					CodeBlockWith(CodeBlockProps{Title: "Logs", Code: source, Height: 200, State: &state, WrapSource: wrap.Get,
						LineNumbers: true, Lines: lines, HideCopy: true, ScrollFadeSource: fade.Get}, CodeBlockSlots{})
				})
			}, 400, 300)
			view := codeBlockField(t, r, "Logs").Bounds
			sample := func() [3]color.RGBA {
				image, x, y := r.Image(), int(view.X+90), int(view.Y)
				return [3]color.RGBA{image.RGBAAt(x, y+2), image.RGBAAt(x, y+100), image.RGBAAt(x, y+197)}
			}
			plain := sample()
			fade.Set(CodeBlockScrollFadeVertical)
			r.Frame()
			r.Frame()
			if pixels := sample(); pixels[0] != plain[0] || pixels[1] != plain[1] || pixels[2] == plain[2] {
				t.Fatalf("top offset should leave the top and center intact and fade the bottom: plain=%v faded=%v", plain, pixels)
			}
			r.Scroll(ui.Point{X: view.X + 90, Y: view.Y + 90}, 0, 250)
			r.Frame()
			if pixels := sample(); state.Editor.ScrollY() < 96 || pixels[0] == plain[0] || pixels[1] != plain[1] || pixels[2] == plain[2] {
				t.Fatalf("native scrolling should fade both edges and leave the center intact: offset=%g plain=%v faded=%v", state.Editor.ScrollY(), plain, pixels)
			}
			state.Editor.SetScrollY(5000)
			r.Frame()
			r.Frame()
			if pixels := sample(); pixels[0] == plain[0] || pixels[1] != plain[1] || pixels[2] != plain[2] {
				t.Fatalf("bottom offset should fully reveal the bottom: scroll=%g height=%g viewport=%g plain=%v faded=%v",
					state.Editor.ScrollY(), state.Editor.LineTop(state.Editor.Buffer.LineCount()), state.Editor.ViewportHeight(), plain, pixels)
			}
			fade.Set(CodeBlockScrollFadeBottom)
			r.Frame()
			if pixels := sample(); pixels[0] != plain[0] || pixels[1] != plain[1] || pixels[2] == plain[2] {
				t.Fatalf("fixed excerpt should fade only at the bottom: plain=%v faded=%v", plain, pixels)
			}
			state.Editor.SetScrollY(0)
			wrap.Set(true)
			fade.Set(CodeBlockScrollFadeNone)
			r.Frame()
			r.Frame()
			wrappedPlain := sample()
			fade.Set(CodeBlockScrollFadeAuto)
			r.Frame()
			if pixels := sample(); pixels[0] != wrappedPlain[0] || pixels[1] != wrappedPlain[1] || pixels[2] == wrappedPlain[2] {
				t.Fatalf("wrapping should enable bottom fade by default: none=%v auto=%v", wrappedPlain, pixels)
			}
			wrap.Set(false)
			r.Frame()
			if pixels := sample(); pixels != plain {
				t.Fatalf("unwrapping should remove automatic vertical fade: plain=%v auto=%v", plain, pixels)
			}
			if info := codeBlockField(t, r, "Logs"); !info.ReadOnly || info.Value != source || info.Bounds != view {
				t.Fatal("the painter mask changed the native editor's geometry or accessible value")
			}
			r.Advance(2 * time.Second)
			if r.FrameRequested() {
				t.Fatal("a settled scroll fade requested an idle frame")
			}
		})
	}
}

func TestCodeBlockVariantSizePixelsAndEmptyContentGeometry(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, small := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/small=%v", dark, small), func(t *testing.T) {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				parent := s.RGB(50, 90, 150)
				r := ui.NewTester(func() {
					theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(parent)).Children(func() {
						p := CodeBlockProps{Code: "", Label: "Empty code", HideCopy: true}
						if small {
							p.Size = CodeBlockSmall
						}
						ui.Column().Style(s.Width(300), s.Padding(20)).Children(func() { CodeBlockWith(p, CodeBlockSlots{}) })
					})
				}, 400, 200)
				field := codeBlockField(t, r, "Empty code")
				wantHeight := float32(14 * 1.625)
				if small {
					wantHeight = 12 * 1.625
				}
				if math.Abs(float64(field.Bounds.H-wantHeight)) >= 1 {
					t.Fatalf("empty native line height=%g want=%g", field.Bounds.H, wantHeight)
				}
				pixel := r.Image().RGBAAt(int(field.Bounds.X+field.Bounds.W-20), int(field.Bounds.Y+5))
				want := color.RGBA{R: parent.R, G: parent.G, B: parent.B, A: 255}
				if dark {
					bg := tokens.Input.Alpha(.3)
					alpha := float32(bg.A) / 255
					want.R = uint8(float32(bg.R)*alpha + float32(parent.R)*(1-alpha) + .5)
					want.G = uint8(float32(bg.G)*alpha + float32(parent.G)*(1-alpha) + .5)
					want.B = uint8(float32(bg.B)*alpha + float32(parent.B)*(1-alpha) + .5)
				}
				if math.Abs(float64(pixel.R)-float64(want.R)) > 2 || math.Abs(float64(pixel.G)-float64(want.G)) > 2 || math.Abs(float64(pixel.B)-float64(want.B)) > 2 {
					t.Fatalf("native editor painted opaque background: got=%v want=%v", pixel, want)
				}
			})
		}
	}
}

func TestCodeBlockLanguageChangePreservesNativeSelection(t *testing.T) {
	language := "text"
	source := "alpha\nbeta\n"
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "sample.txt", Code: source, Language: language})
	}, 500, 300)
	field, ok := r.AccessByRole(ui.RoleTextField, "sample.txt")
	if !ok {
		t.Fatal("native editor missing")
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + 20})
	r.Key(ui.Cmd, ui.KeyA)
	if !r.Focused("sample.txt") {
		t.Fatal("native editor did not focus before language change")
	}
	language = "go"
	r.Frame()
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != source || !r.Focused("sample.txt") {
		t.Fatalf("language change lost native selection/focus: copied=%q focus=%v", r.Clipboard(), r.Focused("sample.txt"))
	}
}

func TestCodeBlockCopyFeedbackExpiresWithoutRepeatingClipboardAction(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Code: "copy me", Height: 80})
	}, 500, 200)
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Copied"); !ok {
		t.Fatal("copy action did not expose the source's copied feedback")
	}
	r.SetClipboard("outside clipboard")
	r.Advance(2100 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleButton, "Copy code"); !ok || r.Clipboard() != "outside clipboard" {
		t.Fatal("copy feedback did not expire or replayed clipboard write")
	}
}

func TestCodeBlockRejectsNonFiniteHeight(t *testing.T) {
	for _, height := range []float32{float32(math.Inf(1)), float32(math.NaN())} {
		r := ui.NewTester(func() {
			theme.Apply()
			CodeBlock(CodeBlockProps{Title: "Finite code", Code: "ok", Height: height})
		}, 500, 300)
		field, ok := r.AccessByRole(ui.RoleTextField, "Finite code")
		if !ok || math.IsInf(float64(field.Bounds.H), 0) || math.IsNaN(float64(field.Bounds.H)) || field.Bounds.H <= 0 {
			t.Fatalf("nonfinite code height escaped to native bounds: %+v", field)
		}
	}
}

func TestCodeBlockDiffLinesAreFullWidthAndNeverEnterNativeCopy(t *testing.T) {
	state := CodeBlockState{}
	source := "same\nremoved\nadded\nhighlighted"
	var tokens *theme.Tokens
	r := ui.NewTester(func() {
		theme.Apply()
		tokens = theme.TokensOf()
		ui.Column().Style(s.Padding(20), s.Width(380)).Children(func() {
			CodeBlockWith(CodeBlockProps{Code: source, Label: "Diff", HideCopy: true, LineNumbers: true, StartLine: 995, State: &state,
				Lines: []CodeBlockLine{{Index: 1, Variant: CodeLineRemoved}, {Index: 2, Variant: CodeLineAdded}, {Index: 3, Variant: CodeLineHighlighted}}}, CodeBlockSlots{})
		})
	}, 500, 260)
	field := codeBlockField(t, r, "Diff")
	if !field.ReadOnly || !field.Multiline {
		t.Fatalf("native readonly text semantics missing: %+v", field)
	}
	// The source line background bleeds across padding and its decorative gutter.
	x := 22
	y := int(field.Bounds.Y + float32(state.Editor.LineTop(2)) + 5)
	got := r.Image().RGBAAt(x, y)
	want := color.RGBA{R: tokens.Muted.R, G: tokens.Muted.G, B: tokens.Muted.B, A: 255}
	if got != want {
		t.Fatalf("added row did not cover the full code surface: pixel=%v want=%v", got, want)
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != source {
		t.Fatalf("gutter numbers or signs entered native selection: %q", r.Clipboard())
	}
	for _, node := range r.AccessAll() {
		if node.Name == "995" || node.Name == "+" || node.Name == "−" {
			t.Fatal("decorative gutter leaked into accessibility")
		}
	}
}

func TestCodeBlockLanguageAliasesAndUnknownFallbackPaintActualTokens(t *testing.T) {
	state := CodeBlockState{}
	language := ui.NewSignal("text")
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "Language", Code: "func main() { println(42) }", LanguageSource: language, State: &state, HideCopy: true, Height: 60})
	}, 440, 150)
	field := codeBlockField(t, r, "Language")
	colored := func() int {
		count := 0
		im := r.Image()
		for y := int(field.Bounds.Y); y < int(field.Bounds.Y+30); y++ {
			for x := int(field.Bounds.X); x < int(field.Bounds.X+field.Bounds.W); x++ {
				p := im.RGBAAt(x, y)
				if int(p.R)-int(p.G) > 30 || int(p.B)-int(p.G) > 30 {
					count++
				}
			}
		}
		return count
	}
	plain := colored()
	buffer := state.Editor.Buffer
	language.Set("golang")
	r.Frame()
	if colored() <= plain+10 || state.Editor.Buffer != buffer {
		t.Fatal("language alias did not color the original native buffer")
	}
	language.Set("not-a-supported-language")
	r.Frame()
	if colored() != plain || state.Editor.Buffer.Language() != nil {
		t.Fatal("unknown language did not return to plain native text")
	}
}

func TestCodeBlockLargeFileNativeScrollAndHorizontalReveal(t *testing.T) {
	state := CodeBlockState{}
	source := strings.Repeat("native line\n", 100_000) + strings.Repeat("a", 300) + "_THE_END"
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(300)).Children(func() {
			CodeBlock(CodeBlockProps{Code: source, Title: "Large file", State: &state, Height: 90, HideCopy: true, LineNumbers: true})
		})
	}, 400, 220)
	buffer := state.Editor.Buffer
	state.Editor.GoTo(editor.Pos{Line: 100_000})
	r.Frame()
	if state.Editor.ScrollY() < 1_000_000 || state.Editor.Buffer != buffer {
		t.Fatal("large native file did not preserve buffer and reveal distant lines")
	}
	field := codeBlockField(t, r, "Large file")
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	state.Editor.GoTo(editor.Pos{Line: 100_000})
	r.Frame()
	before := append([]byte(nil), r.Image().Pix...)
	r.Key(ui.Cmd, ui.KeyEnd)
	if state.Editor.Cursor() != state.Editor.Buffer.Len() {
		t.Fatal("native end key did not reach distant source end")
	}
	different := 0
	after := r.Image()
	for y := int(field.Bounds.Y); y < int(field.Bounds.Y+30); y++ {
		for x := int(field.Bounds.X + 30); x < int(field.Bounds.X+field.Bounds.W-30); x++ {
			i := after.PixOffset(x, y)
			if !bytes.Equal(before[i:i+4], after.Pix[i:i+4]) {
				different++
			}
		}
	}
	if different < 20 {
		t.Fatal("native horizontal reveal did not actually change visible text pixels")
	}
}

func TestCodeBlockEmptyCompoundSlotsPreserveEditorAndFollowingInput(t *testing.T) {
	for _, slot := range []string{"header", "actions", "footer"} {
		t.Run(slot, func(t *testing.T) {
			show := false
			value := ui.NewSignal("draft")
			state := CodeBlockState{}
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					content := func() {
						if show {
							ui.Text("Appeared")
						}
					}
					slots := CodeBlockSlots{}
					switch slot {
					case "header":
						slots.Header = content
					case "actions":
						slots.Actions = content
					case "footer":
						slots.Footer = content
					}
					CodeBlockWith(CodeBlockProps{Code: "sample", Label: "Stable code", HideCopy: true, State: &state}, slots)
					ui.TextInput(value).Label("Following")
				})
			}, 500, 260)
			if err := r.Click("Following"); err != nil {
				t.Fatal(err)
			}
			buffer := state.Editor.Buffer
			show = true
			r.Frame()
			if !r.Focused("Following") || state.Editor.Buffer != buffer {
				t.Fatal("empty compound callback changed native identity")
			}
		})
	}
}

func TestCodeBlockRTLHeaderMirrorsButNativeCodeRemainsLTR(t *testing.T) {
	state := CodeBlockState{}
	var block ui.Element
	r := ui.NewTester(func() {
		theme.Apply()
		root := ui.Column().Style(s.Width(360), s.Padding(20))
		root.Children(func() {
			CodeBlock(CodeBlockProps{Title: "file.go", Code: "package main", LineNumbers: true, State: &state, Height: 60}).Ref(&block)
		})
	}, 420, 180)
	left := codeBlockField(t, r, "file.go").Bounds
	left.X -= block.Bounds().X
	copyLTR, ok := r.AccessByRole(ui.RoleButton, "Copy code")
	if !ok {
		t.Fatal("copy button missing")
	}
	r.SetDirection(ui.RightToLeft)
	right := codeBlockField(t, r, "file.go").Bounds
	right.X -= block.Bounds().X
	copyRTL, _ := r.AccessByRole(ui.RoleButton, "Copy code")
	if left.X != right.X || copyRTL.Bounds.X >= copyLTR.Bounds.X {
		t.Fatalf("RTL code/header geometry: editor=%+v/%+v copy=%+v/%+v", left, right, copyLTR.Bounds, copyRTL.Bounds)
	}
	if state.Editor.Buffer.String() != "package main" {
		t.Fatal("RTL changed source order")
	}
}

func TestCodeBlockCopyUnmountCancelsFeedbackAndRemountDoesNotReplay(t *testing.T) {
	show := ui.NewSignal(true)
	calls := 0
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Show(show, func() {
			CodeBlock(CodeBlockProps{Title: "Unmount", Code: "original", Height: 60, OnCopy: func(string) { calls++ }})
		})
	}, 400, 180)
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	show.Set(false)
	r.Frame()
	if r.FrameRequested() {
		t.Fatal("unmounted copy left its expiry timer alive")
	}
	r.SetClipboard("external")
	r.Advance(3 * time.Second)
	show.Set(true)
	r.Frame()
	if calls != 1 || r.Clipboard() != "external" {
		t.Fatal("remounted copy replayed an old external action")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("remounted copy kept stale copied feedback")
	}
}

func TestCodeBlockNumberOverflowAndNativeDisabledAncestry(t *testing.T) {
	value := "first\nsecond"
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Disabled(true).Children(func() {
			CodeBlock(CodeBlockProps{Code: value, Title: "Guarded", LineNumbers: true, StartLine: math.MaxInt, Height: 60})
		})
	}, 500, 200)
	field := codeBlockField(t, r, "Guarded")
	if !field.Invalid || !field.Disabled || !codeFinite(field.Bounds.W) {
		t.Fatalf("invalid numbering or disabled ancestor lost native state: %+v", field)
	}
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if r.Clipboard() != "" {
		t.Fatal("disabled copy wrote clipboard")
	}
}

func TestCodeBlockFloatingCopySurfaceAndDestructiveFooterPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path fill="currentColor" d="M0 0h10v10H0z"/></svg>`))
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(50, 90, 150))).Children(func() {
					ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
						CodeBlockWith(CodeBlockProps{Code: "floating", Label: "Floating", Height: 60}, CodeBlockSlots{})
						CodeBlockWith(CodeBlockProps{Code: "", Variant: CodeBlockDestructive, HideCopy: true}, CodeBlockSlots{Footer: func() { ui.Icon(glyph).Style(s.Width(12), s.Height(12)).Label("Footer glyph") }})
					})
				})
			}, 450, 260, ui.TesterOptions{ReduceMotion: true})
			block, _ := r.Find("Floating")
			r.MoveTo(ui.Point{X: block.X + 20, Y: block.Y + block.H - 20})
			button, ok := r.AccessByRole(ui.RoleButton, "Copy code")
			if !ok {
				t.Fatal("floating copy missing")
			}
			face := r.Image().RGBAAt(int(button.Bounds.X+2), int(button.Bounds.Y+button.Bounds.H/2))
			if face.R != tokens.Background.R || face.G != tokens.Background.G || face.B != tokens.Background.B {
				t.Fatalf("floating action is transparent: %v", face)
			}
			bounds, _ := r.Find("Footer glyph")
			pixel := r.Image().RGBAAt(int(bounds.X+6), int(bounds.Y+6))
			if pixel.R != tokens.MutedForeground.R || pixel.G != tokens.MutedForeground.G || pixel.B != tokens.MutedForeground.B {
				t.Fatalf("destructive footer lost source muted color: %v", pixel)
			}
		})
	}
}

func TestCodeBlockFloatingCopyVisibleWithCoarsePointer(t *testing.T) {
	prefs := ui.Preferences{Pointer: ui.PointerFine, ReduceMotion: true}
	tokens := theme.Light()
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(s.RGB(50, 90, 150))).Children(func() {
			CodeBlockWith(CodeBlockProps{Code: "example", Height: 64}, CodeBlockSlots{})
		})
	}, 400, 200, ui.TesterOptions{Preferences: prefs})
	prefs.Pointer = ui.PointerCoarse
	r.SetPreferences(prefs)
	button, ok := r.AccessByRole(ui.RoleButton, "Copy code")
	if !ok {
		t.Fatal("floating copy was absent before interacting on a coarse-pointer device")
	}
	x, y := int(button.Bounds.X+3), int(button.Bounds.Y+button.Bounds.H/2)
	visible := r.Image().RGBAAt(x, y)
	prefs.Pointer = ui.PointerFine
	r.SetPreferences(prefs)
	if visible == r.Image().RGBAAt(x, y) {
		t.Fatalf("idle action looks the same with fine and coarse pointers: pixel=%v", visible)
	}
	prefs.Pointer = ui.PointerCoarse
	r.SetPreferences(prefs)
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if r.Clipboard() != "example" {
		t.Fatal("the visible floating action did not use the native clipboard")
	}
}

func TestCodeBlockTitleResetsInheritedMonospaceToNativeBodyFont(t *testing.T) {
	text := "MMMMiiii"
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Font("monospace")).Children(func() {
			CodeBlock(CodeBlockProps{Title: text, Label: "Code region", Code: "x", HideCopy: true, Height: 50})
		})
	}, 400, 180)
	reference := ui.NewTester(func() {
		c := ui.Current()
		theme.Apply()
		ui.Text(text).Style(s.Font(c.Theme().Font), s.FontSize(14), s.FontWeight(500), s.AlignSelf(s.Start))
	}, 400, 80)
	actual, ok := r.Find(text)
	want, exists := reference.Find(text)
	if !ok || !exists || math.Abs(float64(actual.W-want.W)) > .1 {
		t.Fatalf("title retained mono ancestor: actual=%+v body=%+v", actual, want)
	}
}

func TestCodeBlockReentrantConfirmedCopyUpdatesControlledCodeImmediately(t *testing.T) {
	state := CodeBlockState{}
	source := ui.NewSignal("original")
	calls := 0
	r := ui.NewTesterWith(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "Reentrant", Source: source, State: &state, Height: 60, OnCopy: func(string) { calls++; source.Set("replacement") }})
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || state.Editor.Buffer.String() != "replacement" {
		t.Fatalf("confirmed callback app update was not rendered immediately: calls=%d native=%q", calls, state.Editor.Buffer.String())
	}
}

func TestCodeBlockUTF8PrefixEditsPreserveNativeSelectedWord(t *testing.T) {
	state := CodeBlockState{}
	source := ui.NewSignal("界 alpha\nbeta target\nlast")
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Source: source, Title: "UTF8", State: &state, Height: 70, HideCopy: true})
	}, 420, 190)
	field := codeBlockField(t, r, "UTF8")
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	start := strings.Index(source.Peek(), "beta")
	state.Editor.Select(start, start+4)
	r.Frame()
	source.Set("新的前缀\n" + source.Peek())
	r.Frame()
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "beta" {
		t.Fatalf("prefix insertion shifted native selection: %q", r.Clipboard())
	}
	source.Set("新" + strings.TrimPrefix(source.Peek(), "新的"))
	r.Frame()
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "beta" {
		t.Fatalf("UTF8 prefix replacement split native selection: %q", r.Clipboard())
	}
}

func TestCodeBlockNativeAppearanceShortcutsDoNotOverrideControlledWrapAndNumbers(t *testing.T) {
	for _, binding := range editor.DefaultBindings() {
		if binding.Command != editor.ToggleSoftWrap && binding.Command != editor.ToggleLineNumbers {
			continue
		}
		t.Run(fmt.Sprint(binding.Command), func(t *testing.T) {
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(260)).Children(func() {
					CodeBlock(CodeBlockProps{Title: "Controlled", Code: strings.Repeat("long code ", 20), LineNumbers: true, Height: 75, HideCopy: true})
				})
			}, 320, 170)
			field := codeBlockField(t, r, "Controlled")
			r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
			before := append([]byte(nil), r.Image().Pix...)
			r.Key(binding.Mods, binding.Key)
			if binding.ThenKey != 0 {
				r.Key(binding.ThenMods, binding.ThenKey)
			}
			if !bytes.Equal(before, r.Image().Pix) {
				t.Fatal("native editor shortcut overrode the controlled code presentation")
			}
		})
	}
}

func TestCodeBlockFailedCopyReentrantStatusRendersBeforeOwnerContent(t *testing.T) {
	message := ui.NewSignal("Ready")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Children(func() {
			ui.Text(message)
			CodeBlock(CodeBlockProps{Title: "Copy error", Code: "source", Height: 60, OnCopyError: func(error) { message.Set("Clipboard failed") }})
		})
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	r.FailClipboard(errors.New("busy"))
	if err := r.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if !r.HasText("Clipboard failed") {
		t.Fatalf("failed copy callback only updated data, stale rendered status=%q", message.Peek())
	}
}

func TestCodeBlockViewerBindingsPreserveCustomNativeCommandsWithoutGrowth(t *testing.T) {
	state := CodeBlockState{}
	state.Editor.Bindings = []editor.Binding{{Mods: ui.Cmd | ui.Shift, Key: ui.Key8, Command: editor.SelectAll}}
	r := ui.NewTester(func() {
		theme.Apply()
		CodeBlock(CodeBlockProps{Title: "Bindings", Code: "select native text", State: &state, Height: 60, HideCopy: true})
	}, 400, 180)
	count := len(state.Editor.Bindings)
	for range 30 {
		r.Frame()
	}
	if len(state.Editor.Bindings) != count {
		t.Fatal("controlled-view bindings accumulated each frame")
	}
	field := codeBlockField(t, r, "Bindings")
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 10})
	r.Key(ui.Cmd|ui.Shift, ui.Key8)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "select native text" {
		t.Fatal("viewer guard replaced an unrelated native app binding")
	}
}
