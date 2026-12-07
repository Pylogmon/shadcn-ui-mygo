package gallery

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func traceSourceTester(p *traceCompositionPreviewState, backend *sourcePopupBackend, native *ui.Signal[bool], width, height int, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	p.nativeSource = native.Get
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { p.view(host, native.Peek()) })
		})
	}, float32(width), float32(height), ui.TesterOptions{Dark: dark, ReduceMotion: true})
}

func TestCreatorTraceGuideRecipesAndNativeOverlays(t *testing.T) {
	var p traceCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := traceSourceTester(&p, backend, native, 500, 800, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Trace configuration", label) }
	if len(traceGuideRecipes) != 18 {
		t.Fatal("expected 16 examples and both inline guide usages")
	}
	for _, recipe := range traceGuideRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("could not mount recipe %q: %q / %q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Trace Status (docs)")
	for _, title := range []string{"Ran pnpm install", "Failed to run pnpm lint", "Running pnpm build", "Run pnpm test"} {
		if _, ok := r.AccessByRole(ui.RoleButton, title); ok || !r.HasText(title) {
			t.Fatalf("the status row %q did not render as plain text", title)
		}
	}
	popupCompositionSnapshot(t, r, "trace-guide-status")
	choose("Trace Open State (docs)")
	if !routeCompositionAccess(t, r, ui.RoleButton, "Ran node --version").Expanded || routeCompositionAccess(t, r, ui.RoleButton, "Ran pnpm --version").Expanded {
		t.Fatal("the two open-state rows lost their independent defaults")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Show the pnpm output")
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "pnpm version output"); !field.ReadOnly || field.Value != "$ pnpm --version\n10.33.4" {
		t.Fatal("controlled opener did not show the original native output")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Ran pnpm --version")
	routeCompositionAccess(t, r, ui.RoleButton, "Show the pnpm output")
	choose("Trace Link (docs)")
	clickRouteComposition(t, r, ui.RoleLink, "Read apps/v4/lib/docs.ts")
	if len(r.OpenedURLs()) != 0 {
		t.Fatal("the fragment link left the Gallery")
	}
	label := traceGuideSources[0].title + " (opens in browser)"
	clickRouteComposition(t, r, ui.RoleLink, label)
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != traceGuideSources[0].url {
		t.Fatalf("the compound source link opened the wrong URL: %v", urls)
	}
	r.Resize(360, 700)
	choose("Trace Dialog (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Searched the web for cache keys")
	routeCompositionAccess(t, r, ui.RoleDialog, "Searched the web for cache keys")
	for _, result := range traceGuideResults {
		routeCompositionAccess(t, r, ui.RoleLink, result.title+" (opens in browser)")
	}
	popupCompositionSnapshot(t, r, "trace-guide-dialog")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Searched the web for cache keys") {
		t.Fatal("the dialog did not return focus to the actual trace row")
	}
	choose("Trace Sheet (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Explored 4 files")
	routeCompositionAccess(t, r, ui.RoleDialog, "Explored 4 files")
	routeCompositionAccess(t, r, ui.RoleListItem, "apps/v4/package.json")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Explored 4 files") {
		t.Fatal("the sheet did not return focus to the trace")
	}
	choose("Trace Commit (docs)")
	for _, file := range traceGuideCommitFiles {
		verb := "Edited "
		if file.added {
			verb = "Added "
		}
		clickRouteComposition(t, r, ui.RoleButton, verb+file.path)
		routeCompositionAccess(t, r, ui.RoleDialog, file.path)
		text, _ := codeRecipeDiff(file.diff)
		if field := routeCompositionAccess(t, r, ui.RoleTextField, file.path+" diff"); !field.ReadOnly || field.Value != text {
			t.Fatal("the file sheet did not show its original patch with decorated rows")
		}
		popupCompositionSnapshot(t, r, "trace-guide-commit-"+strings.TrimSuffix(file.path[strings.LastIndex(file.path, "/")+1:], ".tsx"))
		r.Key(0, ui.KeyEscape)
		if !r.Focused(verb + file.path) {
			t.Fatalf("file sheet failed to restore %q", verb+file.path)
		}
	}
	choose("Trace Whole Turn (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Failed to run pnpm --version")
	routeCompositionAccess(t, r, ui.RoleTextField, "pnpm command error")
	clickRouteComposition(t, r, ui.RoleButton, "Worked for 2m 4s, 1 command failed")
	if _, ok := r.AccessByRole(ui.RoleTextField, "pnpm command error"); ok {
		t.Fatal("closing the turn left the third-level editor accessible")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Worked for 2m 4s, 1 command failed")
	routeCompositionAccess(t, r, ui.RoleTextField, "pnpm command error")
	popupCompositionSnapshot(t, r, "trace-guide-whole-turn")
	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "过程追踪配置", "追踪展开状态（文档）")
	if signalField(&p.recipe).Peek() != "open" {
		t.Fatal("Chinese configuration did not select the source recipe")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "过程追踪配置")
	if len(backend.surfaces) != 1 || backend.surfaces[0].spec.SystemPopover {
		t.Fatal("Trace did not follow the independent styled picker setting")
	}
	picker := backend.surfaces[0]
	picker.tester.Key(0, ui.KeyEnd)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.recipe).Peek() != "create-turn" || !picker.didClose {
		t.Fatal("the last localized section was unreachable in the styled picker")
	}
}

func TestCreatorTraceGuideReplayAndManualReasoningOverride(t *testing.T) {
	var p traceCompositionPreviewState
	native := ui.NewSignal(true)
	r := traceSourceTester(&p, &sourcePopupBackend{}, native, 550, 940, true)
	choose := func(label string) { chooseRouteComposition(t, r, "Trace configuration", label) }
	field := func(label string) ui.AccessInfo { return routeCompositionAccess(t, r, ui.RoleTextField, label) }
	diff := traceGuideScripts["demo"].commands[1]
	if field(diff.command+" output").Value != diff.output {
		t.Fatal("the guide demo starts with its original second command expanded")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Replay")
	if !r.HasText("Thinking") {
		t.Fatal("replay should replace the complete guide transcript with a running trace")
	}
	r.Advance(120 * time.Millisecond)
	if !routeCompositionAccess(t, r, ui.RoleButton, "Thinking").Expanded {
		t.Fatal("the guide reasoning did not automatically expand with the first output")
	}
	r.Advance(10 * time.Second)
	routeCompositionAccess(t, r, ui.RoleButton, "Replay")
	clickRouteComposition(t, r, ui.RoleButton, "Used 2 sources")
	routeCompositionAccess(t, r, ui.RoleLink, "pnpm install | pnpm.io (opens in browser)")
	popupCompositionSnapshot(t, r, "trace-guide-replay")
	choose("Trace Reasoning (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Send message")
	r.Advance(140 * time.Millisecond)
	clickRouteComposition(t, r, ui.RoleButton, "Thinking")
	r.Advance(300 * time.Millisecond)
	if routeCompositionAccess(t, r, ui.RoleButton, "Thinking").Expanded {
		t.Fatal("the stream overrode a manual close")
	}
	r.Advance(5 * time.Second)
	if routeCompositionAccess(t, r, ui.RoleButton, "Thought").Expanded || !r.HasText("Image optimization is the bottleneck. Key its cache on the lockfile and the image directory instead of the commit hash.") {
		t.Fatal("reasoning replay lost its final answer or manual close")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Reset")
	if _, ok := r.AccessByRole(ui.RoleButton, "Thought"); ok {
		t.Fatal("reset did not remove the old thread")
	}
	choose("Trace Tool Calls (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Send message")
	r.Advance(120 * time.Millisecond)
	if !r.HasText("Running node --version") {
		t.Fatal("the first tool must appear as an active plain row")
	}
	r.Advance(time.Second)
	clickRouteComposition(t, r, ui.RoleButton, "Ran node --version")
	if field("node --version output").Value != "v24.18.0" {
		t.Fatal("tool completion lost its expandable version output")
	}
	r.Advance(4 * time.Second)
	clickRouteComposition(t, r, ui.RoleButton, "Failed to run pnpm --version")
	if field("pnpm --version output").Value != "command not found: pnpm" {
		t.Fatal("tool error lost its actual expandable command output")
	}
	routeCompositionAccess(t, r, ui.RoleButton, "Reset")
	popupCompositionSnapshot(t, r, "trace-guide-tool-calls")
}
