package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type traceCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*traceCompositionDraft
}

type traceCompositionDraft struct {
	disclosures map[string]*bool
	modals      map[string]*bool
	router      *ui.Router
	reveal      bool
	sent        bool
	started     time.Time
	reasoning   traceReasoningDisclosure
	chat        traceCreateChatState
}

type traceRecipeMount struct{ draft *traceCompositionDraft }

func (m *traceRecipeMount) Close() error {
	for _, open := range m.draft.modals {
		*open = false
	}
	return nil
}

func (d *traceCompositionDraft) disclosure(key string, defaultOpen bool) *bool {
	if open, ok := d.disclosures[key]; ok {
		return open
	}
	d.disclosures[key] = &defaultOpen
	return &defaultOpen
}

func (d *traceCompositionDraft) modal(key string) *bool {
	if open, ok := d.modals[key]; ok {
		return open
	}
	open := new(bool)
	d.modals[key] = open
	return open
}

var traceGuideRecipes = []control.Option{
	{Value: "demo", Label: "Trace demo (docs)"},
	{Value: "usage", Label: "Trace line usage (docs)"},
	{Value: "usage-disclosure", Label: "Trace disclosure usage (docs)"},
	{Value: "static", Label: "Trace Line (docs)"},
	{Value: "status", Label: "Trace Status (docs)"},
	{Value: "description", Label: "Trace Description (docs)"},
	{Value: "collapsible", Label: "Trace Collapsible (docs)"},
	{Value: "open", Label: "Trace Open State (docs)"},
	{Value: "link", Label: "Trace Link (docs)"},
	{Value: "dialog", Label: "Trace Dialog (docs)"},
	{Value: "sheet", Label: "Trace Sheet (docs)"},
	{Value: "group", Label: "Trace Group (docs)"},
	{Value: "sources", Label: "Trace Sources (docs)"},
	{Value: "steps", Label: "Trace Chain of Thought (docs)"},
	{Value: "commit", Label: "Trace Commit (docs)"},
	{Value: "turn", Label: "Trace Whole Turn (docs)"},
	{Value: "thinking", Label: "Trace Reasoning (docs)"},
	{Value: "tool-calls", Label: "Trace Tool Calls (docs)"},
}

var traceRecipes = append(traceGuideRecipes, traceCreateRecipes...)

func (p *traceCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, host, native, "source-trace", "Trace compositions", "Trace configuration", "", traceRecipes, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*traceCompositionDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &traceCompositionDraft{disclosures: make(map[string]*bool), modals: make(map[string]*bool), sent: p.recipe == "demo"}
			switch p.recipe {
			case "link", "steps", "turn", "create-rows", "create-task", "create-turn":
				draft.router = newRoutePreviewRouter("/trace-" + p.recipe)
			}
			p.drafts[p.recipe] = draft
		}
		width := float32(384)
		if strings.HasPrefix(p.recipe, "create-") {
			width = 448
		}
		root := ui.Column(child).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(16).FontSize(14)
		if p.recipe == "create-chat" {
			root.MaxWidth(576).MinHeight(384).Gap(24)
		}
		ui.Local(root, traceRecipeMount{}, func() traceRecipeMount { return traceRecipeMount{draft} })
		root.Children(func() {
			if draft.router == nil {
				p.draw(child, draft)
			} else {
				draft.router.View(child, func(_ *ui.Route) { p.draw(child, draft) }).Grow(0)
				if draft.reveal {
					root.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
					draft.reveal = false
				}
			}
		})
	})
}

type traceRecipeRow struct {
	title, note string
	icon, end   *ui.SVG
	status      conversation.TraceStatus
	spin, mono  bool
}

func (row traceRecipeRow) content(c *ui.Context) {
	if row.spin {
		display.Spinner(c, display.SpinnerProps{Decorative: true}).Shrink(0)
	} else if row.icon != nil {
		conversation.TraceIcon(c, row.icon)
	}
	conversation.TraceTitle(c, row.title)
	if row.note != "" {
		note := conversation.TraceDescription(c, row.note)
		if row.mono {
			note.Font("monospace")
		}
	}
	if row.end != nil {
		conversation.TraceIcon(c, row.end, conversation.TraceIconProps{Suffix: true})
	}
}

func (row traceRecipeRow) line(c *ui.Context) {
	conversation.TraceLine(c, conversation.TraceLineProps{Status: row.status}, row.content)
}

func (row traceRecipeRow) collapse(c *ui.Context, open *bool, keep bool, content func(*ui.Context)) {
	conversation.TraceCollapsible(c, open, conversation.TraceCollapsibleProps{
		Label: row.title, Status: row.status, KeepMounted: keep, Trigger: row.content, Content: content,
	})
}

func (row traceRecipeRow) trigger(c *ui.Context, open *bool, handle *ui.Handle) {
	row.end = outlined.ChevronRight()
	if conversation.TraceAction(c, conversation.TraceLineProps{Label: row.title, Status: row.status}, row.content).Bind(handle).Clicked() {
		*open = true
	}
}

type traceRecipeLink struct{ title, url string }

var traceGuideSources = []traceRecipeLink{
	{"Install Astro | docs.astro.build", "https://docs.astro.build/en/install-and-setup/"},
	{"create-astro | npmjs.com", "https://www.npmjs.com/package/create-astro"},
	{"Settings: minimumReleaseAge | pnpm.io", "https://pnpm.io/settings#minimumreleaseage"},
}

var traceGuideResults = []traceRecipeLink{
	{"Caching build outputs", "https://nextjs.org/docs/app/guides/caching"},
	{"Image optimization reference", "https://nextjs.org/docs/app/api-reference/components/image"},
	{"Deploy hooks and cache keys", "https://vercel.com/docs/deploy-hooks"},
}

func traceRecipeExternalLinks(c *ui.Context, links []traceRecipeLink) {
	conversation.TraceGroup(c, func(child *ui.Context) {
		for _, link := range links {
			row := traceRecipeRow{title: link.title, icon: outlined.Public(), end: outlined.OpenInNew()}
			conversation.TraceLinkWith(child.Key(link.url), link.url, conversation.TraceLineProps{Label: link.title + tr(child, " (opens in browser)")}, row.content)
		}
	})
}

func (d *traceCompositionDraft) fragment(c *ui.Context, label, href string) {
	row := traceRecipeRow{title: label, icon: outlined.Description(), end: outlined.ChevronRight()}
	if conversation.TraceLinkWith(c, href, conversation.TraceLineProps{Label: label}, row.content).Changed() {
		d.reveal = true
	}
}

func traceRecipeOutput(c *ui.Context, label, output string, failed bool) {
	variant := display.CodeBlockDefault
	if failed {
		variant = display.CodeBlockDestructive
	}
	codeRecipeBlock(c, display.CodeBlockProps{Label: label, Code: output, Size: display.CodeBlockSmall, Variant: variant,
		Wrap: true, MaxHeight: 232, ScrollFade: display.CodeBlockScrollFadeVertical, HideCopy: true})
}

func (p *traceCompositionPreviewState) draw(c *ui.Context, draft *traceCompositionDraft) {
	switch p.recipe {
	case "demo", "thinking", "tool-calls":
		p.script(c, draft)
	case "usage":
		traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line(c)
	case "usage-disclosure":
		traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.collapse(c, draft.disclosure("node", false), false, func(child *ui.Context) {
			ui.Text(child, "v24.18.0")
		})
	case "static":
		traceRecipeRow{title: "Created branch fix/frozen-lockfile", icon: outlined.AccountTree()}.line(c)
	case "status":
		conversation.TraceGroup(c, func(child *ui.Context) {
			traceRecipeRow{title: "Ran pnpm install", icon: outlined.CheckCircle()}.line(child)
			traceRecipeRow{title: "Failed to run pnpm lint", icon: outlined.Error(), status: conversation.Error}.line(child)
			traceRecipeRow{title: "Running pnpm build", spin: true, status: conversation.Running}.line(child)
			traceRecipeRow{title: "Run pnpm test", icon: outlined.RadioButtonUnchecked(), status: conversation.Pending}.line(child)
		})
	case "description":
		conversation.TraceGroup(c, func(child *ui.Context) {
			traceRecipeRow{title: "Edited components/settings/notification-preferences-form.tsx", icon: outlined.EditDocument(), note: "+48 −12", mono: true}.line(child)
			traceRecipeRow{title: "Ran pnpm test", icon: outlined.Terminal(), note: "14s"}.line(child)
			traceRecipeRow{title: "Searched for useChat", icon: outlined.Search(), note: "8 results"}.line(child)
		})
	case "collapsible", "open":
		traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.collapse(c.Key("node"), draft.disclosure("node", p.recipe == "open"), false, func(child *ui.Context) {
			traceRecipeOutput(child, "Node version output", "$ node --version\nv24.18.0", false)
		})
		if p.recipe == "open" {
			open := draft.disclosure("pnpm", false)
			traceRecipeRow{title: "Ran pnpm --version", icon: outlined.Terminal()}.collapse(c.Key("pnpm"), open, false, func(child *ui.Context) {
				traceRecipeOutput(child, "pnpm version output", "$ pnpm --version\n10.33.4", false)
			})
			label := "Show the pnpm output"
			if *open {
				label = "Hide the pnpm output"
			}
			if control.Button(c, tr(c, label), control.ButtonProps{Size: control.Small, Variant: control.Outline}).AlignSelf(ui.Start).Clicked() {
				*open = !*open
				c.Invalidate()
			}
		}
	case "link":
		conversation.TraceGroup(c, func(child *ui.Context) {
			draft.fragment(child, "Read apps/v4/lib/docs.ts", "#link")
			link := traceGuideSources[0]
			row := traceRecipeRow{title: link.title, icon: outlined.Public(), end: outlined.OpenInNew()}
			conversation.TraceLinkWith(child, link.url, conversation.TraceLineProps{Label: link.title + tr(child, " (opens in browser)")}, row.content)
		})
	case "dialog":
		traceRecipeSearchDialog(c, draft, func(child *ui.Context) { traceRecipeExternalLinks(child, traceGuideResults) })
	case "sheet":
		traceRecipeFilesSheet(c, draft)
	case "group":
		conversation.TraceGroup(c, func(child *ui.Context) {
			traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line(child)
			traceRecipeRow{title: "Read pnpm-workspace.yaml", icon: outlined.Description()}.line(child)
			traceRecipeRow{title: "Ran pnpm install", icon: outlined.Terminal()}.line(child)
		})
	case "sources":
		traceRecipeRow{title: "Used 3 sources", icon: outlined.Public()}.collapse(c, draft.disclosure("sources", true), false, func(child *ui.Context) {
			traceRecipeExternalLinks(child, traceGuideSources)
		})
	case "steps":
		traceRecipeSteps(c, draft)
	case "commit":
		traceRecipeCommit(c, draft)
	case "turn":
		traceRecipeTurn(c, draft)
	default:
		p.drawCreate(c, draft)
	}
}

func traceRecipeSearchDialog(c *ui.Context, draft *traceCompositionDraft, content func(*ui.Context)) {
	row := traceRecipeRow{title: "Searched the web for cache keys", icon: outlined.Public()}
	open := draft.modal("search")
	var trigger ui.Handle
	row.trigger(c, open, &trigger)
	overlay.Dialog(c, open, overlay.DialogProps{Title: row.title, Description: "Three results were used in the response.", ReturnFocus: &trigger}, func() {
		content(c)
	})
}

func traceRecipeFilesSheet(c *ui.Context, draft *traceCompositionDraft) {
	row := traceRecipeRow{title: "Explored 4 files", icon: outlined.FolderOpen()}
	open := draft.modal("files")
	var trigger ui.Handle
	row.trigger(c, open, &trigger)
	overlay.Sheet(c, open, overlay.SheetProps{Title: row.title, Description: "Files read while preparing the response.", Side: overlay.Right, ReturnFocus: &trigger}, func() {
		ui.Column(c).Role(ui.RoleList).Font("monospace").FontSize(12).Gap(8).Children(func() {
			for _, path := range []string{"apps/v4/lib/docs.ts", "apps/v4/lib/components.ts", "apps/v4/next.config.mjs", "apps/v4/package.json"} {
				ui.Text(c.Key(path), path).Role(ui.RoleListItem)
			}
		})
	})
}

func traceRecipeSteps(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Looking into the slow deploy", status: conversation.Running}.collapse(c, draft.disclosure("parent", true), true, func(child *ui.Context) {
		conversation.TraceGroup(child, func(inner *ui.Context) {
			traceRecipeRow{title: "Searched for the checkout build log", icon: outlined.Search()}.collapse(inner.Key("build"), draft.disclosure("build", false), false, func(detail *ui.Context) {
				ui.Row(detail).Gap(6).Wrap().Children(func() {
					display.Badge(detail, "vercel.com", display.BadgeSoft)
					display.Badge(detail, "github.com", display.BadgeSoft)
				})
			})
			draft.fragment(inner, "Read the last twelve deploys", "#steps")
			traceRecipeRow{title: "Searching for the cache key", icon: outlined.Search(), status: conversation.Running}.collapse(inner.Key("cache"), draft.disclosure("cache", false), false, func(detail *ui.Context) {
				traceRecipeOutput(detail, "Cache key query", "cache key image optimization", false)
			})
		})
	})
}

func traceRecipeCommit(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Committed a1b2c3: Fix the login redirect", icon: outlined.Commit()}.collapse(c, draft.disclosure("commit", true), false, func(child *ui.Context) {
		conversation.TraceGroup(child, func(inner *ui.Context) {
			for _, file := range traceGuideCommitFiles {
				ui.Column(inner.Key(file.path)).FillWidth().MinWidth(0).Children(func() {
					row := traceRecipeRow{title: "Edited " + file.path, icon: outlined.EditDocument(), note: fmt.Sprintf("+%d −%d", file.additions, file.deletions), mono: true}
					if file.added {
						row.title, row.icon = "Added "+file.path, outlined.NoteAdd()
					}
					open := draft.modal(file.path)
					var trigger ui.Handle
					row.trigger(inner, open, &trigger)
					overlay.Sheet(inner, open, overlay.SheetProps{Title: file.path, Description: fmt.Sprintf("%d additions, %d deletions", file.additions, file.deletions), Side: overlay.Right, ReturnFocus: &trigger}, func() {
						code, lines := codeRecipeDiff(file.diff)
						codeRecipeBlock(inner, display.CodeBlockProps{Label: file.path + " diff", Code: code, Lines: lines, HideCopy: true})
					})
				})
			}
		})
	})
}

func traceRecipeTurn(c *ui.Context, draft *traceCompositionDraft) {
	traceRecipeRow{title: "Worked for 2m 4s, 1 command failed", status: conversation.Error}.collapse(c, draft.disclosure("turn", true), true, func(child *ui.Context) {
		ui.Column(child).FillWidth().MinWidth(0).Gap(8).Children(func() {
			conversation.TraceGroup(child.Key("actions"), func(inner *ui.Context) {
				traceRecipeRow{title: "Thought", note: "12s", icon: outlined.Psychology()}.collapse(inner.Key("thought"), draft.disclosure("thought", false), false, func(detail *ui.Context) {
					ui.Text(detail, "I should check which package managers are installed before I scaffold anything.")
				})
				traceRecipeRow{title: "Ran 2 commands, 1 failed", icon: outlined.Terminal(), status: conversation.Error}.collapse(inner.Key("commands"), draft.disclosure("commands", true), true, func(detail *ui.Context) {
					conversation.TraceGroup(detail, func(nested *ui.Context) {
						traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.line(nested)
						traceRecipeRow{title: "Failed to run pnpm --version", icon: outlined.Terminal(), status: conversation.Error}.collapse(nested, draft.disclosure("failure", false), false, func(output *ui.Context) {
							traceRecipeOutput(output, "pnpm command error", "command not found: pnpm", true)
						})
					})
				})
			})
			ui.Text(child, "Node is installed and pnpm is not. Reading the docs config.")
			conversation.TraceGroup(child.Key("files"), func(inner *ui.Context) { draft.fragment(inner, "Read apps/v4/lib/docs.ts", "#turn") })
		})
	})
}
