package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCreatorTraceCreateRecipesAndNativeRows(t *testing.T) {
	var p traceCompositionPreviewState
	native := ui.NewSignal(true)
	r := traceSourceTester(&p, &sourcePopupBackend{}, native, 350, 850, false)
	choose := func(label string) { chooseRouteComposition(t, r, "Trace configuration", label) }
	field := func(label string) ui.AccessInfo { return routeCompositionAccess(t, r, ui.RoleTextField, label) }
	if len(traceCreateRecipes) != 8 || len(traceRecipes) != 26 {
		t.Fatal("expected all eight Create sections together with the guide configurations")
	}
	for _, recipe := range traceCreateRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value || p.drafts[recipe.Value] == nil || p.popupError != "" {
			t.Fatalf("could not mount %q: recipe=%q popup=%q", recipe.Label, p.recipe, p.popupError)
		}
	}
	choose("Trace Rows (Create)")
	if !r.HasText("Scanning 52 files") {
		t.Fatal("the source running row was absent")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Ran node --version")
	if info := field("Node version output"); !info.ReadOnly || info.Value != "v24.18.0" {
		t.Fatal("the source command detail is not the original native output")
	}
	clickRouteComposition(t, r, ui.RoleLink, "Read apps/v4/lib/docs.ts")
	if len(r.OpenedURLs()) != 0 {
		t.Fatal("the fragment opened outside the Gallery")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Explored 4 files")
	routeCompositionAccess(t, r, ui.RoleDialog, "Explored 4 files")
	routeCompositionAccess(t, r, ui.RoleListItem, "apps/v4/next.config.mjs")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Explored 4 files") {
		t.Fatal("the file list sheet did not restore focus")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Searched the web for cache keys")
	for _, result := range traceGuideResults {
		routeCompositionAccess(t, r, ui.RoleListItem, result.title)
	}
	popupCompositionSnapshot(t, r, "trace-create-rows-dialog")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Searched the web for cache keys") {
		t.Fatal("the Create results dialog did not restore its trigger focus")
	}
	choose("Trace Tool Calls (Create)")
	if field("Node version output").Value != "$ node --version\nv24.18.0" {
		t.Fatal("the Create tool calls lost their default expanded output")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Running npm --version")
	if field("npm command").Value != "$ npm --version" {
		t.Fatal("the running command should expand to its exact input")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Searched the web for app getting started installation")
	if !r.HasText("example.com/blog/getting-started") {
		t.Fatal("the source search badges were lost")
	}
	choose("Trace Chain of Thought (Create)")
	if !routeCompositionAccess(t, r, ui.RoleButton, "Read the last twelve deploys").Expanded {
		t.Fatal("Create deploy detail should start open")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Searched for the checkout build log")
	if !r.HasText("nextjs.org") {
		t.Fatal("Create deploy search lost its third source")
	}
	popupCompositionSnapshot(t, r, "trace-create-steps")
	choose("Trace Task (Create)")
	clickRouteComposition(t, r, ui.RoleLink, "Read app/layout.tsx")
	if len(r.OpenedURLs()) != 0 || !routeCompositionAccess(t, r, ui.RoleButton, "Found the project files").Expanded {
		t.Fatal("the task link left the Gallery or reset its disclosure")
	}
	choose("Trace Sources (Create)")
	link := traceCreateSources[1]
	clickRouteComposition(t, r, ui.RoleLink, link.title+" (opens in browser)")
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != link.url {
		t.Fatalf("Create sources opened %v", urls)
	}
	choose("Trace Whole Turn (Create)")
	if !r.HasText("Ran mkdir -p dist") || !routeCompositionAccess(t, r, ui.RoleButton, "Ran 3 commands, 1 failed").Expanded {
		t.Fatal("the whole turn lost the third command or its expanded summary")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Ran node --version")
	clickRouteComposition(t, r, ui.RoleButton, "Failed to run pnpm --version")
	if field("Node version output").Value != "v24.18.0" || field("pnpm command error").Value != "command not found: pnpm" {
		t.Fatal("the nested outputs did not preserve their source bytes")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Worked for 2m 4s, 1 command failed")
	if _, ok := r.AccessByRole(ui.RoleTextField, "Node version output"); ok {
		t.Fatal("a collapsed outer turn left the nested viewer exposed")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Worked for 2m 4s, 1 command failed")
	field("Node version output")
	popupCompositionSnapshot(t, r, "trace-create-whole-turn")
}

func TestCreatorTraceCreateReasoningSurvivesManualToggle(t *testing.T) {
	var p traceCompositionPreviewState
	native := ui.NewSignal(true)
	r := traceSourceTester(&p, &sourcePopupBackend{}, native, 520, 990, true)
	chooseRouteComposition(t, r, "Trace configuration", "Trace Reasoning (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Thought for 12 seconds")
	if !r.HasText(traceCreateReasoning) {
		t.Fatal("the complete reasoning example lost its original paragraph breaks")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Send message")
	if thinking := routeCompositionAccess(t, r, ui.RoleButton, "Thinking"); thinking.Expanded {
		t.Fatal("the running Create row should start closed before the first delta")
	}
	r.Advance(200 * time.Millisecond)
	if !routeCompositionAccess(t, r, ui.RoleButton, "Thinking").Expanded {
		t.Fatal("the Create reasoning did not open when text began arriving")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Thinking")
	r.Advance(300 * time.Millisecond)
	if routeCompositionAccess(t, r, ui.RoleButton, "Thinking").Expanded {
		t.Fatal("subsequent reasoning deltas overrode the manual close")
	}
	r.Advance(8 * time.Second)
	if routeCompositionAccess(t, r, ui.RoleButton, "Thought").Expanded ||
		!r.HasText(traceCreateReasoningAnswer.at(traceCreateReasoningAnswer.duration())) {
		t.Fatal("the final reply did not retain the Create stream state")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Reset")
	if !routeCompositionAccess(t, r, ui.RoleButton, "Thought for 12 seconds").Expanded || r.HasText("Why is the checkout deploy so slow?") {
		t.Fatal("reset should clear the streamed conversation and keep the separate example")
	}
	popupCompositionSnapshot(t, r, "trace-create-reasoning")
}

func TestCreatorTraceCreateChatApprovalAndDenial(t *testing.T) {
	var p traceCompositionPreviewState
	native := ui.NewSignal(true)
	r := traceSourceTester(&p, &sourcePopupBackend{}, native, 336, 1550, true)
	chooseRouteComposition(t, r, "Trace configuration", "Trace Chat (Create)")
	button := func(label string) { clickRouteComposition(t, r, ui.RoleButton, label) }
	field := func(label string) ui.AccessInfo { return routeCompositionAccess(t, r, ui.RoleTextField, label) }
	for _, action := range []string{"Approve", "Deny"} {
		button("Send message")
		if !routeCompositionAccess(t, r, ui.RoleButton, "Send message").Disabled || !r.HasText("Thinking") {
			t.Fatal("submitted chat should show its busy state and disable another send")
		}
		r.Advance(time.Second)
		if !routeCompositionAccess(t, r, ui.RoleButton, "Thinking").Expanded {
			t.Fatal("chat did not expand with the first reasoning delta")
		}
		r.Advance(5 * time.Second)
		if action == "Approve" {
			button("Got weather for Lisbon")
			if info := field("Got weather for Lisbon input"); info.Value != `{"city":"Lisbon"}` || !info.ReadOnly || field("Got weather for Lisbon output").Value != "Lisbon, Portugal\n18°C, Mainly clear" {
				t.Fatal("the weather tool did not expose its original input and output")
			}
			button("Got weather for Lisbon")
		}
		button("Send message")
		r.Advance(6 * time.Second)
		if action == "Approve" {
			button("Searched Wikipedia for “Voyager probes”")
			clickRouteComposition(t, r, ui.RoleLink, "Voyager 2 (opens in browser)")
			if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != traceVoyagerResults[2].url {
				t.Fatalf("the tool result opened the wrong link: %v", urls)
			}
			button("Searched Wikipedia for “Voyager probes”")
			button("Used 2 sources")
			routeCompositionAccess(t, r, ui.RoleLink, "Voyager 1 (opens in browser)")
			button("Used 2 sources")
		}
		button("Send message")
		r.Advance(5 * time.Second)
		draft := p.drafts["create-chat"]
		if draft.chat.sent != 3 || draft.chat.turns[2].decision != traceChatWaiting || !r.HasText("Run node --version?") {
			t.Fatal("the third assistant reply did not wait on the approval card")
		}
		if _, ok := r.AccessByRole(ui.RoleButton, "Ran node --version"); ok {
			t.Fatal("the command showed output before a decision")
		}
		prompt := routeCompositionAccess(t, r, ui.RoleText, "Run node --version?")
		for _, label := range []string{"Approve", "Deny"} {
			if b := routeCompositionAccess(t, r, ui.RoleButton, label); b.Disabled || b.Bounds.X < 0 || b.Bounds.X+b.Bounds.W > 336 ||
				b.Bounds.Y < prompt.Bounds.Y+prompt.Bounds.H {
				t.Fatalf("the narrow approval action %q is not reachable: %+v", label, b)
			}
		}
		if action == "Approve" {
			button("Read README.md")
			dialog := routeCompositionAccess(t, r, ui.RoleDialog, "README.md")
			if contents := field("README.md contents"); dialog.Description != "13 lines" || contents.Value != traceChatReadme || !contents.ReadOnly {
				t.Fatal("the README viewer did not preserve the scripted file and line count")
			}
			popupCompositionSnapshot(t, r, "trace-create-chat-readme")
			r.Key(0, ui.KeyEscape)
			if !r.Focused("Read README.md") {
				t.Fatal("closing the README sheet did not restore the trace row focus")
			}
			button("Couldn't read CHANGELOG.md")
			if !strings.Contains(field("Couldn't read CHANGELOG.md output").Value, "ENOENT:") {
				t.Fatal("the missing file did not show its native error output")
			}
			button("Couldn't read CHANGELOG.md")
			popupCompositionSnapshot(t, r, "trace-create-chat-approval")
		}
		button(action)
		r.Advance(2 * time.Second)
		if _, visible := r.AccessByRole(ui.RoleButton, action); visible {
			t.Fatal("the approval remained after a response")
		}
		if action == "Approve" {
			button("Ran node --version")
			if field("node --version output").Value != "v24.18.0" || draft.chat.turns[2].decision != traceChatApproved ||
				!r.HasText("The README covers setup and the chat route. There is no changelog. The project runs on Node v24.18.0.") {
				t.Fatal("approval did not continue with the sample command output and reply")
			}
		} else if !r.HasText("Denied node --version") || draft.chat.turns[2].decision != traceChatDenied ||
			!r.HasText("The README covers setup and the chat route. There is no changelog. I didn't run the command.") {
			t.Fatal("denial did not continue with the original alternate reply")
		}
		button("Reset")
		if draft.chat.sent != 0 || r.HasText("Run node --version?") {
			t.Fatal("reset left the prior approval state in the chat")
		}
	}
}
