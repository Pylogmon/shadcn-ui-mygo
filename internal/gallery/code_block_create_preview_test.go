package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

func TestCreatorCodeBlockCreateRecipesAndActions(t *testing.T) {
	var p codeBlockCompositionPreviewState
	var savedName, savedText string
	p.save = func(name, text string, finish func(string, error)) {
		savedName, savedText = name, text
		finish("/tmp/"+name, nil)
	}
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := codeSourceTester(&p, backend, native, 530, 1340, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Code Block configuration", label) }
	field := func(label string) ui.AccessInfo { return routeCompositionAccess(t, r, ui.RoleTextField, label) }
	copyValue := func(want string) {
		clickRouteComposition(t, r, ui.RoleButton, "Copy code")
		if r.Clipboard() != want {
			t.Fatalf("copied %q, want %q", r.Clipboard(), want)
		}
	}
	if len(codeBlockCreateRecipes) != 30 || len(codeBlockCompositionRecipes) != 56 {
		t.Fatal("configuration picker must contain all 30 Create sections and 26 guide configurations")
	}
	for _, recipe := range codeBlockCreateRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("configuration %q failed to mount: %q / %q", recipe.Label, p.recipe, p.popupError)
		}
		found := false
		for _, node := range r.AccessAll() {
			found = found || node.Role == ui.RoleTextField && node.ReadOnly
		}
		if !found {
			t.Fatalf("configuration %q did not render a native read-only viewer", recipe.Label)
		}
	}
	choose("Code Block Plain (Create)")
	if field("Build output").Value != codeCreateBuild || !strings.Contains(codeCreateBuild, "Next.js 16.0.0") {
		t.Fatal("Create build output differs from its source")
	}
	choose("Code Block Header (Create)")
	copyValue(codeCreateInstall)
	choose("Code Block Actions (Create)")
	if signalField(&p.drafts["create-actions"].wrap).Peek() || field(codeCreateRouteTitle).Value != codeSourceStreamRoute {
		t.Fatal("Create Actions lost its original route or default wrap state")
	}
	clickRouteComposition(t, r, ui.RoleToggleButton, "Wrap lines")
	clickRouteComposition(t, r, ui.RoleButton, "Download")
	if !signalField(&p.drafts["create-actions"].wrap).Peek() || savedName != "route.ts" || savedText != codeSourceStreamRoute || !r.HasText("Saved route.ts") {
		t.Fatal("Create Actions did not save the visible route with its original bytes")
	}
	copyValue(codeSourceStreamRoute)
	choose("Code Block Single Line and Empty (Create)")
	if field("Install").Value != codeCreateAddBlock || field("output.log").Value != "" || field("Dev command").Value != "pnpm dev" {
		t.Fatal("the three single-line and empty combinations were lost")
	}
	copyValue(codeCreateAddBlock)
	choose("Code Block Show More with Max Height (Create)")
	preview := field("components/chat.tsx")
	if !strings.HasPrefix(codeCreateChat, preview.Value) || preview.Value == codeCreateChat {
		t.Fatal("Create Show More did not collapse to an excerpt")
	}
	copyValue(codeCreateChat)
	clickRouteComposition(t, r, ui.RoleButton, "Show more")
	expanded := field("components/chat.tsx")
	toggle := routeCompositionAccess(t, r, ui.RoleButton, "Show less")
	if expanded.Value != codeCreateChat || expanded.Bounds.H != 368 || !toggle.Expanded || len(toggle.Controls) != 1 {
		t.Fatalf("expanded Create source has incorrect geometry or control relationship: %v / %+v", expanded.Bounds, toggle)
	}
	popupCompositionSnapshot(t, r, "code-block-create-show-more")
	choose("Code Block Show More (Create)")
	if signalField(&p.drafts["create-more"].expanded).Peek() {
		t.Fatal("Create Show More variants unexpectedly share a disclosure")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Show more")
	if field("components/chat.tsx").Bounds.H <= expanded.Bounds.H {
		t.Fatal("unbounded disclosure did not show the full document height")
	}
	choose("Code Block Header Edges (Create)")
	if field("Title only").Value != `console.log("title, no actions")` {
		t.Fatal("title-only example lost its code")
	}
	floating := field("Installation output").Bounds
	r.MoveTo(ui.Point{X: floating.X + 40, Y: floating.Y + 10})
	r.Frame()
	var copyButtons []ui.AccessInfo
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Copy code" {
			copyButtons = append(copyButtons, node)
		}
	}
	if len(copyButtons) != 2 {
		t.Fatalf("header edge cases have %d copy buttons", len(copyButtons))
	}
	for i, want := range []string{codeCreateInstall, codeSourceStreamRoute} {
		b := copyButtons[i].Bounds
		r.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		r.Frame()
		if r.Clipboard() != want {
			t.Fatalf("edge case %d copied %q, want %q", i, r.Clipboard(), want)
		}
	}
	popupCompositionSnapshot(t, r, "code-block-create-header-edges")
	choose("Small Code Block Combinations (Create)")
	copyValue(codeSourceStreamRoute)
	choose("Code Block in Tabs (Create)")
	clickRouteComposition(t, r, ui.RoleTab, ".env.local")
	if field(".env.local").Value != "AI_GATEWAY_API_KEY=your-api-key" {
		t.Fatal("the third Create tab lost its environment file")
	}
	copyValue("AI_GATEWAY_API_KEY=your-api-key")
	choose("Code Block Actions (Create)")
	if !signalField(&p.drafts["create-actions"].wrap).Peek() {
		t.Fatal("returning to the Create Actions recipe lost its independent wrap setting")
	}
	choose("Code Block in Tabs (Create)")
	if field(".env.local").Value == "" {
		t.Fatal("returning to the tabs lost the native selection")
	}
	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "代码块配置", "代码块操作（Create）")
	if signalField(&p.recipe).Peek() != "create-actions" || !signalField(&p.drafts[signalField(&p.recipe).Peek()].wrap).Peek() {
		t.Fatal("the localized native menu lost the selected recipe's state")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "代码块配置")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("configuration did not open the independent styled picker")
	}
	chooser := backend.surfaces[0]
	chooser.tester.Key(0, ui.KeyEnd)
	chooser.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.recipe).Peek() != "create-rtl" || !chooser.didClose || field(codeCreateRouteTitle).Value != codeSourceStreamRoute {
		t.Fatal("the last configuration was unreachable in the styled picker")
	}
}

func TestCreatorCodeBlockCreateCompositionsAndReplay(t *testing.T) {
	var p codeBlockCompositionPreviewState
	native := ui.NewSignal(true)
	r := codeSourceTester(&p, &sourcePopupBackend{}, native, 520, 1450, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Code Block configuration", label) }
	field := func(label string) ui.AccessInfo { return routeCompositionAccess(t, r, ui.RoleTextField, label) }
	choose("Code Block Languages (Create)")
	if field("package.json").Value != codeCreatePackage || field("ANSI").Value != display.CodeBlockANSIText(codeCreateANSI) ||
		!strings.Contains(field("ANSI").Value, "1 failed | 6 passed") {
		t.Fatal("the Create language samples lost package.json or their clean ANSI text")
	}
	popupCompositionSnapshot(t, r, "code-block-create-languages")
	choose("Code Block in Trace (Create)")
	title := "Ran " + codeCreateAIInstall
	if field(title+" output").Value != codeCreateInstall || field("Failed to run pnpm dev output").Value != codeCreateError {
		t.Fatal("Create Trace lost the actual install and error output")
	}
	clickRouteComposition(t, r, ui.RoleButton, title)
	if _, ok := r.AccessByRole(ui.RoleTextField, title+" output"); ok {
		t.Fatal("the collapsed trace left its native editor accessible")
	}
	choose("Streaming Code Block (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Replay")
	r.Advance(8 * 16 * time.Millisecond)
	if got := field(codeCreateRouteTitle).Value; !strings.HasPrefix(codeSourceStreamRoute, got) || len(got) >= len(codeSourceStreamRoute) {
		t.Fatalf("first file was not partially rendered after replay: %q", got)
	}
	if !routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Disabled {
		t.Fatal("Create stream allowed copy of an unfinished file")
	}
	r.Advance(8 * time.Second)
	diff, _ := codeRecipeDiff(codeCreateStreamDiff)
	if field("components/search.tsx").Value != diff || field("Code").Value != codeCreateAddBlock || routeCompositionAccess(t, r, ui.RoleButton, "Replay").Disabled {
		t.Fatal("Create stream did not produce the second command and final diff")
	}
	choose("Code Block in Markdown (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Replay")
	length := strings.Index(codeCreateAnswer, "```tsx") + 28
	r.Advance(time.Duration((length+2)/3) * 16 * time.Millisecond)
	if !field("tsx").ReadOnly || !routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Disabled {
		t.Fatal("the incomplete Markdown fence allowed copying")
	}
	r.Advance(8 * time.Second)
	if field("bash").Value != "pnpm dlx shadcn@latest add use-debounce" || !r.HasText("Then install it:") || routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Disabled {
		t.Fatal("Markdown replay did not finish both of the source's code fences")
	}
	popupCompositionSnapshot(t, r, "code-block-create-markdown")
	r.Resize(340, 700)
	choose("Code Block in Card and Dialog (Create)")
	if field("Terminal").Value != codeCreateAIInstall {
		t.Fatal("the card lost its terminal command")
	}
	clickRouteComposition(t, r, ui.RoleButton, "View route")
	dialog := routeCompositionAccess(t, r, ui.RoleDialog, codeCreateRouteTitle)
	if dialog.Description != "The route that streams the answer." || field(codeCreateRouteTitle).Value != codeSourceStreamRoute {
		t.Fatal("the native dialog did not render its read-only route")
	}
	popupCompositionSnapshot(t, r, "code-block-create-dialog")
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if signalField(&p.drafts["create-card"].dialog).Peek() || !r.Focused("View route") {
		t.Fatal("closing the Create dialog did not restore focus to its trigger")
	}
	choose("RTL Code Block (Create)")
	b := field(codeCreateRouteTitle).Bounds
	copy := routeCompositionAccess(t, r, ui.RoleButton, "Copy code").Bounds
	if copy.X+copy.W/2 >= b.X+b.W/2 || field(codeCreateRouteTitle).Value != codeSourceStreamRoute || !r.HasText("أنشئ ملف المسار وأعد البث إلى العميل.") {
		t.Fatal("the fixed Arabic sample did not mirror its header while retaining the code")
	}
	popupCompositionSnapshot(t, r, "code-block-create-rtl")
}
