package gallery

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

var traceCreateRecipes = []control.Option{
	{Value: "create-chat", Label: "Trace Chat (Create)"},
	{Value: "create-rows", Label: "Trace Rows (Create)"},
	{Value: "create-tool-calls", Label: "Trace Tool Calls (Create)"},
	{Value: "create-reasoning", Label: "Trace Reasoning (Create)"},
	{Value: "create-steps", Label: "Trace Chain of Thought (Create)"},
	{Value: "create-task", Label: "Trace Task (Create)"},
	{Value: "create-sources", Label: "Trace Sources (Create)"},
	{Value: "create-turn", Label: "Trace Whole Turn (Create)"},
}

// Source sample text from the pinned MIT-licensed shadcn Create example.
const traceCreateReasoning = `The user wants to know why the checkout deploy is slow, so I should start from the build log instead of guessing.

The install and compile steps finish in under a minute. Image optimization takes almost four, and it runs on every deploy because the cache key includes the commit hash.

Keying the cache on the lockfile and the image directory should let most deploys skip that step entirely.`

var traceCreateSources = []traceRecipeLink{
	{"Caching build outputs | example.com", "https://example.com/docs/caching"},
	{"Image optimization reference | example.com", "https://example.com/docs/images"},
	{"Deploy hooks and cache keys | example.com", "https://example.com/docs/deploy-hooks"},
}

func (p *traceCompositionPreviewState) drawCreate(draft *traceCompositionDraft) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "create-chat":
		traceCreateChat(draft)
	case "create-rows":
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Scanning 52 files", icon: outlined.ManageSearch(), status: conversation.Running}.line()
			traceCreateCommand(draft, "Ran node --version", "Node version output", "v24.18.0", conversation.Complete, false)
			draft.fragment("Read apps/v4/lib/docs.ts", "#rows")
			traceRecipeFilesSheet(draft)
			traceRecipeSearchDialog(draft, func() {
				ui.Column().Role(ui.RoleList).Style(s.Gap(8)).Children(func() {
					// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					for _, result := range traceGuideResults {
						ui.Text(result.title).Key(result.title).Role(ui.RoleListItem)
					}
				})
			})
		})
	case "create-tool-calls":
		conversation.TraceGroup(func() {
			traceCreateCommand(draft, "Running npm --version", "npm command", "$ npm --version", conversation.Running, false)
			traceRecipeRow{title: "Searched the web for app getting started installation", icon: outlined.Public()}.collapse(draft.disclosure("web", false), false, func() {
				traceCreateBadges("example.com/docs/install", "example.com/blog/getting-started")
			})
			traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line()
			traceCreateCommand(draft, "Ran node --version", "Node version output", "$ node --version\nv24.18.0", conversation.Complete, true)
			traceCreateCommand(draft, "Failed to run pnpm --version", "pnpm command error", "command not found: pnpm", conversation.Error, false)
		})
	case "create-reasoning":
		traceCreateReasoningPreview(draft)
	case "create-steps":
		traceCreateSteps(draft)
	case "create-task":
		traceRecipeRow{title: "Found the project files"}.collapse(draft.disclosure("task", true), true, func() {
			conversation.TraceGroup(func() {
				traceRecipeRow{title: "Searched for app/page.tsx", icon: outlined.Search()}.line()
				draft.fragment("Read app/page.tsx", "#task")
				traceRecipeRow{title: "Scanned 52 files", icon: outlined.ManageSearch()}.line()
				draft.fragment("Read app/layout.tsx", "#task")
			})
		})
	case "create-sources":
		traceRecipeRow{title: "Used 3 sources"}.collapse(draft.disclosure("sources", true), false, func() {
			traceRecipeExternalLinks(traceCreateSources)
		})
	case "create-turn":
		traceCreateWholeTurn(draft)
	}
}

func traceCreateCommand(draft *traceCompositionDraft, title, label, output string, status conversation.TraceStatus, open bool) {
	traceRecipeRow{title: title, icon: outlined.Terminal(), status: status}.collapse(draft.disclosure(label, open), false, func() {
		traceRecipeOutput(label, output, status == conversation.Error)
	})
}

func traceCreateBadges(sources ...string) {

	ui.Row().Style(s.MinWidth(0), s.Gap(6), s.Wrap(true)).Children(func() {
		for _, source := range sources {
			display.Badge(source, display.BadgeSoft).Key(source)
		}
	})
}

func traceCreateSteps(draft *traceCompositionDraft) {
	traceRecipeRow{title: "Looking into the slow deploy", status: conversation.Running}.collapse(draft.disclosure("parent", true), true, func() {
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Searched for the checkout build log", icon: outlined.Search()}.collapse(draft.disclosure("build", false), false, func() {
				traceCreateBadges("vercel.com", "github.com", "nextjs.org")
			})
			traceRecipeRow{title: "Read the last twelve deploys", icon: outlined.Description()}.collapse(draft.disclosure("deploy", true), false, func() {
				ui.Text("Image optimization takes almost four minutes on every deploy. The other steps finish in under a minute.")
			})
			traceRecipeRow{title: "Searching for the cache key", icon: outlined.Search(), status: conversation.Running}.collapse(draft.disclosure("cache", false), false, func() {
				traceRecipeOutput("Cache key query", "cache key image optimization", false)
			})
		})
	})
}

func traceCreateWholeTurn(draft *traceCompositionDraft) {
	traceRecipeRow{title: "Worked for 2m 4s, 1 command failed", status: conversation.Error}.collapse(draft.disclosure("turn", true), true, func() {

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			conversation.TraceGroup(func() {
				traceRecipeRow{title: "Thought for 12 seconds", icon: outlined.Psychology()}.collapse(draft.disclosure("thought", false), false, func() {
					ui.Text(traceCreateReasoning)
				})
				traceRecipeRow{title: "Ran 3 commands, 1 failed", icon: outlined.Terminal(), status: conversation.Error}.collapse(draft.disclosure("summary", true), true, func() {
					conversation.TraceGroup(func() {
						traceCreateCommand(draft, "Ran node --version", "Node version output", "v24.18.0", conversation.Complete, false)
						traceRecipeRow{title: "Ran mkdir -p dist", icon: outlined.Terminal()}.line()
						traceCreateCommand(draft, "Failed to run pnpm --version", "pnpm command error", "command not found: pnpm", conversation.Error, false)
					})
				})
			}).Key("commands")
			ui.Text("Node is installed and pnpm is not. Reading the docs config.")
			conversation.TraceGroup(func() { draft.fragment("Read apps/v4/lib/docs.ts", "#whole-turn") }).Key("files")
		})
	})
}

var traceCreateReasoningText = newTraceScriptText(traceCreateReasoning, 60*time.Millisecond)
var traceCreateReasoningAnswer = newTraceScriptText("Image optimization is the bottleneck. It reruns on every deploy because the cache key includes the commit hash. Key it on the lockfile and the image directory instead.", traceScriptTick)

func traceCreateReasoningPreview(draft *traceCompositionDraft) {
	timedPreview(func(schedule func(time.Duration)) {
		c := ui.Current()
		traceRecipeRow{title: "Thought for 12 seconds"}.collapse(draft.disclosure("example", false), false, func() {
			ui.Text(traceCreateReasoning)
		})
		display.Separator(false).Key("separator").Style(s.Margin(8, 0, 8, 0))
		ui.Column().Key("conversation").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(320), s.Gap(16)).Children(func() {
			textEnd := traceCreateReasoningText.duration()
			answerStart := textEnd + 400*time.Millisecond
			end := answerStart + traceCreateReasoningAnswer.duration()
			elapsed := end
			if !draft.started.IsZero() {
				elapsed = max(0, c.Now().Sub(draft.started))
			}
			busy := elapsed < end
			if busy {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				schedule(min(traceScriptTick-elapsed%traceScriptTick, end-elapsed))
			} else {
				draft.started = time.Time{}
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if draft.sent {
				ui.Text("Why is the checkout deploy so slow?").Key("question").Style(s.FontWeight(500))
				row := traceRecipeRow{title: "Thought"}
				running := elapsed < textEnd
				if running {
					row.title, row.status = "Thinking", conversation.Running
				}
				conversation.TraceGroup(func() {
					draft.reasoning.view(row, traceCreateReasoningText.at(elapsed), running, true)
				}).Key("reasoning")
				if answer := traceCreateReasoningAnswer.at(elapsed - answerStart); answer != "" {
					ui.Text(answer).Key("answer").Style(s.LineHeight(1.625))
				}
			}
			label := "Send message"
			if draft.sent {
				label = "Reset"
			}
			ui.Column().Key("replay").Style(s.Grow(1), s.Justify(s.End), s.Align(s.Start)).Children(func() {
				control.Button(tr(label), control.ButtonProps{Size: control.Small, Variant: control.Outline, Disabled: busy}).OnClick(func() {
					draft.sent = !draft.sent
					draft.reasoning = traceReasoningDisclosure{}
					if draft.sent {
						draft.started = c.Now()
					}
					schedule(0)
				})
			})
		})
	})
}
