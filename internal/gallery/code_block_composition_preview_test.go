package gallery

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCodeBlockExportCommitsExactTextAndCleansFailedAttempt(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "source.ts")
	text := "// 原文\r\nexport {}\r\n"
	if err := writeCodeExport(path, text); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != text {
		t.Fatalf("saved bytes %q, error %v", data, err)
	}
	occupied := filepath.Join(root, "directory.ts")
	if err := os.Mkdir(occupied, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeCodeExport(occupied, text); err == nil {
		t.Fatal("saving over an existing directory should fail")
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 2 {
		t.Fatalf("failed export left extra files: %v / %v", entries, err)
	}
}

func codeSourceTester(p *codeBlockCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	p.nativeSource = native.Get
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { p.view(host, nil, native.Peek()) })
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorCodeBlockShikiPalettesReachNativeGlyphs(t *testing.T) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			var p codeBlockCompositionPreviewState
			native := ui.NewSignal(true)
			r := codeSourceTester(&p, &sourcePopupBackend{}, native, 570, 900, dark)
			assertToken := func(title, source string, light, darkInk color.RGBA) {
				t.Helper()
				info := routeCompositionAccess(t, r, ui.RoleTextField, title)
				if !info.ReadOnly || info.Value != source {
					t.Fatalf("%s source changed during highlighting", title)
				}
				want := light
				if dark {
					want = darkInk
				}
				snapshot := r.Image()
				for y := int(info.Bounds.Y); y < int(info.Bounds.Y+info.Bounds.H); y++ {
					for x := int(info.Bounds.X); x < int(info.Bounds.X+info.Bounds.W); x++ {
						if snapshot.RGBAAt(x, y) == want {
							return
						}
					}
				}
				t.Fatalf("%s missing Shiki glyph color %v", title, want)
			}
			chooseRouteComposition(t, r, "Code Block configuration", "Code Block Syntax Highlighting (docs)")
			assertToken("getWeather output", codeSourceHighlighting, color.RGBA{R: 0, G: 92, B: 197, A: 255}, color.RGBA{R: 121, G: 184, B: 255, A: 255})
			chooseRouteComposition(t, r, "Code Block configuration", "Code Block Languages (docs)")
			keywordLight, keywordDark := color.RGBA{R: 215, G: 58, B: 73, A: 255}, color.RGBA{R: 249, G: 117, B: 131, A: 255}
			assertToken("app/globals.css", codeSourceCSS, keywordLight, keywordDark)
			assertToken("main.py", codeSourcePython, keywordLight, keywordDark)
		})
	}
}

func TestCreatorCodeBlockDocumentRecipesAndNativeActions(t *testing.T) {
	var p codeBlockCompositionPreviewState
	native := ui.NewSignal(true)
	var savedName, savedValue string
	p.save = func(name, content string, finish func(string, error)) {
		savedName, savedValue = name, content
		finish("/tmp/"+name, nil)
	}
	r := codeSourceTester(&p, &sourcePopupBackend{}, native, 570, 1150, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Code Block configuration", label) }
	if len(codeBlockGuideRecipes) != 26 {
		t.Fatal("expected 25 guide examples and the inline usage configuration")
	}
	for _, recipe := range codeBlockGuideRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("configuration %q failed to mount: %q / %q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Code Block demo (docs)")
	demo := routeCompositionAccess(t, r, ui.RoleTextField, "app/api/chat/route.ts")
	if !demo.ReadOnly || demo.Value != codeSourceDemo || signalField(&p.drafts["demo"].wrap).Peek() {
		t.Fatal("demo did not build the original read-only source with wrap initially off")
	}
	clickRouteComposition(t, r, ui.RoleToggleButton, "Wrap lines")
	clickRouteComposition(t, r, ui.RoleButton, "Download")
	if !signalField(&p.drafts["demo"].wrap).Peek() || savedName != "route.ts" || savedValue != codeSourceDemo || !r.HasText("Saved route.ts") {
		t.Fatal("folding lines altered the source sent to the save flow")
	}
	popupCompositionSnapshot(t, r, "code-block-demo-light")
	choose("Code Block Header (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Copy code")
	if r.Clipboard() != "pnpm add ai @ai-sdk/react zod" {
		t.Fatalf("header copied its output instead of the install command: %q", r.Clipboard())
	}
	choose("Code Block Actions (docs)")
	if !signalField(&p.drafts["actions"].wrap).Peek() {
		t.Fatal("lint actions started with wrap disabled")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Download")
	if savedName != "lint.log" || savedValue != codeSourceActions {
		t.Fatal("lint output did not go through the same real save entry point")
	}
	choose("Code Block Diff (docs)")
	patch := routeCompositionAccess(t, r, ui.RoleTextField, "components/greeting.tsx")
	plain, _ := codeRecipeDiff(codeSourceDiff)
	if patch.Value != plain {
		t.Fatal("diff display included its decorative markers in the editable text tree")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Copy code")
	if r.Clipboard() != codeSourceDiff {
		t.Fatal("the source patch button lost the original diff markers")
	}
	popupCompositionSnapshot(t, r, "code-block-diff-light")
	choose("Code Block Show More with Scrolling (docs)")
	preview := routeCompositionAccess(t, r, ui.RoleTextField, "components/chat.tsx")
	if len(preview.Value) >= len(codeSourceShowMore) || !strings.HasPrefix(codeSourceShowMore, preview.Value) {
		t.Fatal("collapsed excerpt did not show a prefix of the source")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Copy code")
	if r.Clipboard() != codeSourceShowMore {
		t.Fatal("the collapsed excerpt limited the toolbar clipboard data")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Show more")
	expanded := routeCompositionAccess(t, r, ui.RoleTextField, "components/chat.tsx")
	toggle := routeCompositionAccess(t, r, ui.RoleButton, "Show less")
	if expanded.Value != codeSourceShowMore || expanded.Bounds.H != 360 || !toggle.Expanded || len(toggle.Controls) != 1 {
		t.Fatalf("expanded source or control relationship was incorrect: editor=%v / toggle=%+v", expanded.Bounds, toggle)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Show less")
	if !r.Focused("Show more") || routeCompositionAccess(t, r, ui.RoleTextField, "components/chat.tsx").Value != preview.Value {
		t.Fatal("collapsing lost the original excerpt or the native toggle focus")
	}
	choose("Code Block in Tabs (docs)")
	clickRouteComposition(t, r, ui.RoleTab, "chat.tsx")
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "components/chat.tsx"); field.Value != codeSourceTabsChat {
		t.Fatal("native tab did not switch to the other source file")
	}
	choose("Code Block in Trace (docs)")
	if !routeCompositionAccess(t, r, ui.RoleTextField, "Failed to run pnpm dev output").ReadOnly {
		t.Fatal("trace output lost its native viewer")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Failed to run pnpm dev")
	if _, visible := r.AccessByRole(ui.RoleTextField, "Failed to run pnpm dev output"); visible {
		t.Fatal("trace collapse kept its child viewer accessible")
	}
}

func TestCreatorCodeBlockTerminalStreamingMarkdownAndRTL(t *testing.T) {
	var p codeBlockCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := codeSourceTester(&p, backend, native, 500, 1200, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Code Block configuration", label) }
	choose("Code Block Terminal Output (docs)")
	terminal := routeCompositionAccess(t, r, ui.RoleTextField, "Terminal output")
	if terminal.Value != display.CodeBlockANSIText(codeSourceANSI) || !strings.Contains(terminal.Value, "1 failed | 13 passed") {
		t.Fatal("terminal output did not expose its original clean text")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Copy code")
	if r.Clipboard() != terminal.Value {
		t.Fatal("terminal copy retained ANSI controls")
	}
	popupCompositionSnapshot(t, r, "code-block-terminal-dark")
	r.Key(0, ui.KeyTab)
	if !r.Focused("Terminal output") {
		t.Fatal("default terminal text was not reachable from Copy code")
	}
	clickRouteComposition(t, r, ui.RoleCheckBox, "Skip terminal text when tabbing")
	if !routeCompositionAccess(t, r, ui.RoleCheckBox, "Skip terminal text when tabbing").Checked {
		t.Fatal("the Tab order option was not applied")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Copied") {
		t.Fatal("excluding terminal text changed access to the copy action")
	}
	r.Key(0, ui.KeyTab)
	if r.Focused("Terminal output") {
		t.Fatal("terminal text stayed in the Tab order")
	}
	clickRouteComposition(t, r, ui.RoleTextField, "Terminal output")
	if !r.Focused("Terminal output") {
		t.Fatal("terminal text lost pointer focus")
	}
	choose("Streaming Code Block (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Replay")
	r.Advance(8 * 16 * time.Millisecond)
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "hooks/use-debounce.ts"); !strings.HasPrefix(codeSourceStreamHook, field.Value) || len(field.Value) >= len(codeSourceStreamHook) {
		t.Fatal("stream did not show a progressively completed first code block")
	}
	if !routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Disabled {
		t.Fatal("copy was enabled before the streamed block completed")
	}
	r.Advance(12 * time.Second)
	if field := routeCompositionAccess(t, r, ui.RoleTextField, ".env.local"); field.Value != "AI_GATEWAY_API_KEY=your-api-key" || routeCompositionAccess(t, r, ui.RoleButton, "Replay").Disabled {
		t.Fatal("the replay did not finish every original block")
	}
	choose("Code Block in Markdown (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Replay")
	length := strings.Index(codeSourceMarkdown, "```tsx") + 28
	r.Advance(time.Duration((length+2)/3) * 30 * time.Millisecond)
	if !routeCompositionAccess(t, r, ui.RoleTextField, "tsx").ReadOnly || !routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Disabled {
		t.Fatal("open Markdown fence lost the read-only block or allowed incomplete copy")
	}
	r.Advance(10 * time.Second)
	clickRouteComposition(t, r, ui.RoleButton, "Copy code")
	if !strings.HasPrefix(r.Clipboard(), "export function useDebounce") || strings.Contains(r.Clipboard(), "```") || !r.HasText("Pass the debounced value to your fetch instead of the raw input.") {
		t.Fatalf("closed Markdown fence did not copy just its code or render its prose: %q", r.Clipboard())
	}
	popupCompositionSnapshot(t, r, "code-block-markdown-dark")
	r.Resize(320, 610)
	choose("Translated Code Block")
	for _, example := range []struct{ option, title string }{{"العربية", "الطرفية"}, {"עברית", "מסוף"}, {"English", "Terminal"}} {
		chooseRouteComposition(t, r, "Code Block language", example.option)
		field := routeCompositionAccess(t, r, ui.RoleTextField, example.title)
		copy := routeCompositionAccess(t, r, ui.RoleButton, "Copy code")
		if field.Value != codeSourceRTL || (copy.Bounds.X < field.Bounds.X+field.Bounds.W/2) != (example.option != "English") {
			t.Fatalf("%s did not mirror the header while keeping code bytes: copy=%v field=%v", example.option, copy.Bounds, field.Bounds)
		}
		if example.option == "العربية" {
			popupCompositionSnapshot(t, r, "code-block-arabic-dark-narrow")
		}
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "Code Block configuration")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("the configuration picker did not follow the styled window route")
	}
	clickRouteComposition(t, backend.surfaces[0].tester, ui.RoleListItem, "Code Block demo (docs)")
	r.Frame()
	if !backend.surfaces[0].didClose || signalField(&p.recipe).Peek() != "demo" {
		t.Fatal("styled configuration did not publish its selection")
	}
}
