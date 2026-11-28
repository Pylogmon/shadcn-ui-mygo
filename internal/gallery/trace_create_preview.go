package gallery

import (
	"time"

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

func (p *traceCompositionPreviewState) drawCreate(c *ui.Context, draft *traceCompositionDraft) {
	switch p.recipe {
	case "create-chat":
		traceCreateChat(c, draft)
	case "create-rows":
		conversation.TraceGroup(c, func(child *ui.Context) {
			traceRecipeRow{title: "Scanning 52 files", icon: outlined.ManageSearch(), status: conversation.Running}.line(child)
			traceCreateCommand(child, draft, "Ran node --version", "Node version output", "v24.18.0", conversation.Complete, false)
			draft.fragment(child, "Read apps/v4/lib/docs.ts", "#rows")
			traceRecipeFilesSheet(child, draft)
			traceRecipeSearchDialog(child, draft, func(detail *ui.Context) {
				ui.Column(detail).Role(ui.RoleList).Gap(8).Children(func() {
					for _, result := range traceGuideResults {
						ui.Text(detail.Key(result.title), result.title).Role(ui.RoleListItem)
					}
				})
			})
		})
	case "create-tool-calls":
		conversation.TraceGroup(c, func(child *ui.Context) {
			traceCreateCommand(child, draft, "Running npm --version", "npm command", "$ npm --version", conversation.Running, false)
			traceRecipeRow{title: "Searched the web for app getting started installation", icon: outlined.Public()}.collapse(child, draft.disclosure("web", false), false, func(detail *ui.Context) {
				traceCreateBadges(detail, "example.com/docs/install", "example.com/blog/getting-started")
			})
			traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line(child)
			traceCreateCommand(child, draft, "Ran node --version", "Node version output", "$ node --version\nv24.18.0", conversation.Complete, true)
			traceCreateCommand(child, draft, "Failed to run pnpm --version", "pnpm command error", "command not found: pnpm", conversation.Error, false)
		})
	case "create-reasoning":
		traceCreateReasoningPreview(c, draft)
	case "create-steps":
		traceCreateSteps(c, draft)
	case "create-task":
		traceRecipeRow{title: "Found the project files"}.collapse(c, draft.disclosure("task", true), true, func(child *ui.Context) {
			conversation.TraceGroup(child, func(inner *ui.Context) {
				traceRecipeRow{title: "Searched for app/page.tsx", icon: outlined.Search()}.line(inner)
				draft.fragment(inner, "Read app/page.tsx", "#task")
				traceRecipeRow{title: "Scanned 52 files", icon: outlined.ManageSearch()}.line(inner)
				draft.fragment(inner, "Read app/layout.tsx", "#task")
			})
		})
	case "create-sources":
		traceRecipeRow{title: "Used 3 sources"}.collapse(c, draft.disclosure("sources", true), false, func(child *ui.Context) {
			traceRecipeExternalLinks(child, traceCreateSources)
		})
	case "create-turn":
		traceCreateWholeTurn(c, draft)
	}
}

func traceCreateCommand(c *ui.Context, draft *traceCompositionDraft, title, label, output string, status conversation.TraceStatus, open bool) {
	traceRecipeRow{title: title, icon: outlined.Terminal(), status: status}.collapse(c.Key(label), draft.disclosure(label, open), false, func(child *ui.Context) {
		traceRecipeOutput(child, label, output, status == conversation.Error)
	})
}

func traceCreateBadges(c *ui.Context, sources ...string) {
	ui.Row(c).MinWidth(0).Gap(6).Wrap().Children(func() {
		for _, source := range sources {
			display.Badge(c.Key(source), source, display.BadgeSoft)
		}
	})
}

func traceCreateSteps(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Looking into the slow deploy", status: conversation.Running}.collapse(c, draft.disclosure("parent", true), true, func(child *ui.Context) {
		conversation.TraceGroup(child, func(inner *ui.Context) {
			traceRecipeRow{title: "Searched for the checkout build log", icon: outlined.Search()}.collapse(inner.Key("build"), draft.disclosure("build", false), false, func(detail *ui.Context) {
				traceCreateBadges(detail, "vercel.com", "github.com", "nextjs.org")
			})
			traceRecipeRow{title: "Read the last twelve deploys", icon: outlined.Description()}.collapse(inner.Key("deploy"), draft.disclosure("deploy", true), false, func(detail *ui.Context) {
				ui.Text(detail, "Image optimization takes almost four minutes on every deploy. The other steps finish in under a minute.")
			})
			traceRecipeRow{title: "Searching for the cache key", icon: outlined.Search(), status: conversation.Running}.collapse(inner.Key("cache"), draft.disclosure("cache", false), false, func(detail *ui.Context) {
				traceRecipeOutput(detail, "Cache key query", "cache key image optimization", false)
			})
		})
	})
}

func traceCreateWholeTurn(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Worked for 2m 4s, 1 command failed", status: conversation.Error}.collapse(c, draft.disclosure("turn", true), true, func(child *ui.Context) {
		ui.Column(child).FillWidth().MinWidth(0).Gap(8).Children(func() {
			conversation.TraceGroup(child.Key("commands"), func(inner *ui.Context) {
				traceRecipeRow{title: "Thought for 12 seconds", icon: outlined.Psychology()}.collapse(inner.Key("thought"), draft.disclosure("thought", false), false, func(detail *ui.Context) {
					ui.Text(detail, traceCreateReasoning)
				})
				traceRecipeRow{title: "Ran 3 commands, 1 failed", icon: outlined.Terminal(), status: conversation.Error}.collapse(inner.Key("summary"), draft.disclosure("summary", true), true, func(detail *ui.Context) {
					conversation.TraceGroup(detail, func(nested *ui.Context) {
						traceCreateCommand(nested, draft, "Ran node --version", "Node version output", "v24.18.0", conversation.Complete, false)
						traceRecipeRow{title: "Ran mkdir -p dist", icon: outlined.Terminal()}.line(nested)
						traceCreateCommand(nested, draft, "Failed to run pnpm --version", "pnpm command error", "command not found: pnpm", conversation.Error, false)
					})
				})
			})
			ui.Text(child, "Node is installed and pnpm is not. Reading the docs config.")
			conversation.TraceGroup(child.Key("files"), func(inner *ui.Context) { draft.fragment(inner, "Read apps/v4/lib/docs.ts", "#whole-turn") })
		})
	})
}

var traceCreateReasoningText = newTraceScriptText(traceCreateReasoning, 60*time.Millisecond)
var traceCreateReasoningAnswer = newTraceScriptText("Image optimization is the bottleneck. It reruns on every deploy because the cache key includes the commit hash. Key it on the lockfile and the image directory instead.", traceScriptTick)

func traceCreateReasoningPreview(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Thought for 12 seconds"}.collapse(c.Key("example"), draft.disclosure("example", false), false, func(child *ui.Context) {
		ui.Text(child, traceCreateReasoning)
	})
	display.Separator(c.Key("separator"), false).MarginY(8)
	ui.Column(c.Key("conversation")).FillWidth().MinWidth(0).MinHeight(320).Gap(16).Children(func() {
		textEnd := traceCreateReasoningText.duration()
		answerStart := textEnd + 400*time.Millisecond
		end := answerStart + traceCreateReasoningAnswer.duration()
		elapsed := end
		if !draft.started.IsZero() {
			elapsed = max(0, c.Now().Sub(draft.started))
		}
		busy := elapsed < end
		if busy {
			c.After(min(traceScriptTick-elapsed%traceScriptTick, end-elapsed))
		} else {
			draft.started = time.Time{}
		}
		if draft.sent {
			ui.Text(c.Key("question"), "Why is the checkout deploy so slow?").FontWeight(500)
			row := traceRecipeRow{title: "Thought"}
			running := elapsed < textEnd
			if running {
				row.title, row.status = "Thinking", conversation.Running
			}
			conversation.TraceGroup(c.Key("reasoning"), func(child *ui.Context) {
				draft.reasoning.view(child, row, traceCreateReasoningText.at(elapsed), running, true)
			})
			if answer := traceCreateReasoningAnswer.at(elapsed - answerStart); answer != "" {
				ui.Text(c.Key("answer"), answer).LineHeight(1.625)
			}
		}
		label := "Send message"
		if draft.sent {
			label = "Reset"
		}
		ui.Column(c.Key("replay")).Grow(1).Justify(ui.End).AlignItems(ui.Start).Children(func() {
			if control.Button(c, tr(c, label), control.ButtonProps{Size: control.Small, Variant: control.Outline, Disabled: busy}).Clicked() {
				draft.sent = !draft.sent
				draft.reasoning = traceReasoningDisclosure{}
				if draft.sent {
					draft.started = c.Now()
				}
				c.Invalidate()
			}
		})
	})
}
