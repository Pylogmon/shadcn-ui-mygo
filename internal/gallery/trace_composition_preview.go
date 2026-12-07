package gallery

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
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
	disclosures map[string]*ui.Signal[bool]
	modals      map[string]*ui.Signal[bool]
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
		open.Set(false)
	}
	return nil
}

func (d *traceCompositionDraft) disclosure(key string, defaultOpen bool) *ui.Signal[bool] {
	if open, ok := d.disclosures[key]; ok {
		return open
	}
	signal := ui.NewSignal(defaultOpen)
	d.disclosures[key] = signal
	return signal
}

func (d *traceCompositionDraft) modal(key string) *ui.Signal[bool] {
	if open, ok := d.modals[key]; ok {
		return open
	}
	open := ui.NewSignal(false)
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

func (p *traceCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, "source-trace", "Trace compositions", "Trace configuration", "", traceRecipes, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*traceCompositionDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			draft = &traceCompositionDraft{disclosures: make(map[string]*ui.Signal[bool]), modals: make(map[string]*ui.Signal[bool]), sent: signalField(&p.recipe).Peek() == "demo"}
			switch signalField(&p.recipe).Peek() {
			case "link", "steps", "turn", "create-rows", "create-task", "create-turn":
				draft.router = newRoutePreviewRouter("/trace-" + signalField(&p.recipe).Get())
			}
			p.drafts[p.recipe.Peek()] = draft
		}
		width := float32(384)
		if strings.HasPrefix(signalField(&p.recipe).Peek(), "create-") {
			width = 448
		}
		root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(16), s.FontSize(14))
		if signalField(&p.recipe).Peek() == "create-chat" {
			root.Style(s.MaxWidth(576), s.MinHeight(384), s.Gap(24))
		}
		owner := new(traceRecipeMount{draft})
		ui.OnCleanup(func() { owner.Close() })
		root.Children(func() {
			if draft.router == nil {
				p.draw(draft)
			} else {
				draft.router.View(func(_ *ui.Route) { p.draw(draft) }).Style(s.Grow(0))
				if draft.reveal {
					root.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Start})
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

func (row traceRecipeRow) content() {
	if row.spin {
		display.Spinner(display.SpinnerProps{Decorative: true}).Style(s.NoShrink(true))
	} else if row.icon != nil {
		conversation.TraceIcon(row.icon)
	}
	conversation.TraceTitle(row.title)
	if row.note != "" {
		note := conversation.TraceDescription(row.note)
		if row.mono {
			note.Style(s.Font("monospace"))
		}
	}
	if row.end != nil {
		conversation.TraceIcon(row.end, conversation.TraceIconProps{Suffix: true})
	}
}

func (row traceRecipeRow) line() {
	conversation.TraceLine(conversation.TraceLineProps{Status: row.status}, row.content)
}

func (row traceRecipeRow) collapse(open *ui.Signal[bool], keep bool, content func()) {
	conversation.TraceCollapsible(open, conversation.TraceCollapsibleProps{
		Label: row.title, Status: row.status, KeepMounted: keep, Trigger: row.content, Content: content,
	})
}

func (row traceRecipeRow) trigger(open *ui.Signal[bool], handle *ui.Element) {
	row.end = outlined.ChevronRight()
	conversation.TraceAction(conversation.TraceLineProps{Label: row.title, Status: row.status}, row.content).Ref(handle).OnClick(func() {
		open.Set(true)
	})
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

func traceRecipeExternalLinks(links []traceRecipeLink) {
	conversation.TraceGroup(func() {

		for _, link := range links {
			row := traceRecipeRow{title: link.title, icon: outlined.Public(), end: outlined.OpenInNew()}
			conversation.TraceLinkWith(link.url, conversation.TraceLineProps{Label: link.title + tr(" (opens in browser)")}, row.content).Key(link.url)
		}
	})
}

func (d *traceCompositionDraft) fragment(label, href string) {
	row := traceRecipeRow{title: label, icon: outlined.Description(), end: outlined.ChevronRight()}
	conversation.TraceLinkWith(href, conversation.TraceLineProps{Label: label}, row.content).OnChange(func() {
		d.reveal = true
	})
}

func traceRecipeOutput(label, output string, failed bool) {
	variant := display.CodeBlockDefault
	if failed {
		variant = display.CodeBlockDestructive
	}
	codeRecipeBlock(display.CodeBlockProps{Label: label, Code: output, Size: display.CodeBlockSmall, Variant: variant,
		Wrap: true, MaxHeight: 232, ScrollFade: display.CodeBlockScrollFadeVertical, HideCopy: true})
}

func (p *traceCompositionPreviewState) draw(draft *traceCompositionDraft) {

	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Peek() {
	case "demo", "thinking", "tool-calls":
		p.script(draft)
	case "usage":
		traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line()
	case "usage-disclosure":
		traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.collapse(draft.disclosure("node", false), false, func() {
			ui.Text("v24.18.0")
		})
	case "static":
		traceRecipeRow{title: "Created branch fix/frozen-lockfile", icon: outlined.AccountTree()}.line()
	case "status":
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Ran pnpm install", icon: outlined.CheckCircle()}.line()
			traceRecipeRow{title: "Failed to run pnpm lint", icon: outlined.Error(), status: conversation.Error}.line()
			traceRecipeRow{title: "Running pnpm build", spin: true, status: conversation.Running}.line()
			traceRecipeRow{title: "Run pnpm test", icon: outlined.RadioButtonUnchecked(), status: conversation.Pending}.line()
		})
	case "description":
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Edited components/settings/notification-preferences-form.tsx", icon: outlined.EditDocument(), note: "+48 −12", mono: true}.line()
			traceRecipeRow{title: "Ran pnpm test", icon: outlined.Terminal(), note: "14s"}.line()
			traceRecipeRow{title: "Searched for useChat", icon: outlined.Search(), note: "8 results"}.line()
		})
	case "collapsible", "open":
		traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.collapse(draft.disclosure("node", signalField(&p.recipe).Get() == "open"), false, func() {
			traceRecipeOutput("Node version output", "$ node --version\nv24.18.0", false)
		})
		if signalField(&p.recipe).Get() == "open" {
			open := draft.disclosure("pnpm", false)
			traceRecipeRow{title: "Ran pnpm --version", icon: outlined.Terminal()}.collapse(open, false, func() {
				traceRecipeOutput("pnpm version output", "$ pnpm --version\n10.33.4", false)
			})
			label := "Show the pnpm output"
			if open.Get() {
				label = "Hide the pnpm output"
			}
			control.Button(tr(label), control.ButtonProps{Size: control.Small, Variant: control.Outline}).Style(s.AlignSelf(s.Start)).OnClick(func() {
				open.Update(func(value bool) bool { return !value })
				// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)

			})
		}
	case "link":
		conversation.TraceGroup(func() {
			draft.fragment("Read apps/v4/lib/docs.ts", "#link")
			link := traceGuideSources[0]
			row := traceRecipeRow{title: link.title, icon: outlined.Public(), end: outlined.OpenInNew()}
			conversation.TraceLinkWith(link.url, conversation.TraceLineProps{Label: link.title + tr(" (opens in browser)")}, row.content)
		})
	case "dialog":
		traceRecipeSearchDialog(draft, func() { traceRecipeExternalLinks(traceGuideResults) })
	case "sheet":
		traceRecipeFilesSheet(draft)
	case "group":
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Searched for minimumReleaseAge", icon: outlined.Search()}.line()
			traceRecipeRow{title: "Read pnpm-workspace.yaml", icon: outlined.Description()}.line()
			traceRecipeRow{title: "Ran pnpm install", icon: outlined.Terminal()}.line()
		})
	case "sources":
		traceRecipeRow{title: "Used 3 sources", icon: outlined.Public()}.collapse(draft.disclosure("sources", true), false, func() {
			traceRecipeExternalLinks(traceGuideSources)
		})
	case "steps":
		traceRecipeSteps(draft)
	case "commit":
		traceRecipeCommit(draft)
	case "turn":
		traceRecipeTurn(draft)
	default:
		p.drawCreate(draft)
	}
}

func traceRecipeSearchDialog(draft *traceCompositionDraft, content func()) {
	row := traceRecipeRow{title: "Searched the web for cache keys", icon: outlined.Public()}
	open := draft.modal("search")
	var trigger ui.Element
	row.trigger(open, &trigger)
	overlay.Dialog(open, overlay.DialogProps{Title: row.title, Description: "Three results were used in the response.", ReturnFocus: &trigger}, func() {
		content()
	})
}

func traceRecipeFilesSheet(draft *traceCompositionDraft) {
	row := traceRecipeRow{title: "Explored 4 files", icon: outlined.FolderOpen()}
	open := draft.modal("files")
	var trigger ui.Element
	row.trigger(open, &trigger)
	overlay.Sheet(open, overlay.SheetProps{Title: row.title, Description: "Files read while preparing the response.", Side: overlay.Right, ReturnFocus: &trigger}, func() {
		ui.Column().Role(ui.RoleList).Style(s.Font("monospace"), s.FontSize(12), s.Gap(8)).Children(func() {
			for _, path := range []string{"apps/v4/lib/docs.ts", "apps/v4/lib/components.ts", "apps/v4/next.config.mjs", "apps/v4/package.json"} {
				ui.Text(path).Key(path).Role(ui.RoleListItem)
			}
		})
	})
}

func traceRecipeSteps(draft *traceCompositionDraft) {
	traceRecipeRow{title: "Looking into the slow deploy", status: conversation.Running}.collapse(draft.disclosure("parent", true), true, func() {
		conversation.TraceGroup(func() {
			traceRecipeRow{title: "Searched for the checkout build log", icon: outlined.Search()}.collapse(draft.disclosure("build", false), false, func() {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					display.Badge("vercel.com", display.BadgeSoft)
					display.Badge("github.com", display.BadgeSoft)
				})
			})
			draft.fragment("Read the last twelve deploys", "#steps")
			traceRecipeRow{title: "Searching for the cache key", icon: outlined.Search(), status: conversation.Running}.collapse(draft.disclosure("cache", false), false, func() {
				traceRecipeOutput("Cache key query", "cache key image optimization", false)
			})
		})
	})
}

func traceRecipeCommit(draft *traceCompositionDraft) {
	traceRecipeRow{title: "Committed a1b2c3: Fix the login redirect", icon: outlined.Commit()}.collapse(draft.disclosure("commit", true), false, func() {
		conversation.TraceGroup(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, file := range traceGuideCommitFiles {
				ui.Column().Key(file.path).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					row := traceRecipeRow{title: "Edited " + file.path, icon: outlined.EditDocument(), note: fmt.Sprintf("+%d −%d", file.additions, file.deletions), mono: true}
					if file.added {
						row.title, row.icon = "Added "+file.path, outlined.NoteAdd()
					}
					open := draft.modal(file.path)
					var trigger ui.Element
					row.trigger(open, &trigger)
					overlay.Sheet(open, overlay.SheetProps{Title: file.path, Description: fmt.Sprintf("%d additions, %d deletions", file.additions, file.deletions), Side: overlay.Right, ReturnFocus: &trigger}, func() {
						code, lines := codeRecipeDiff(file.diff)
						codeRecipeBlock(display.CodeBlockProps{Label: file.path + " diff", Code: code, Lines: lines, HideCopy: true})
					})
				})
			}
		})
	})
}

func traceRecipeTurn(draft *traceCompositionDraft) {
	traceRecipeRow{title: "Worked for 2m 4s, 1 command failed", status: conversation.Error}.collapse(draft.disclosure("turn", true), true, func() {

		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
			conversation.TraceGroup(func() {
				traceRecipeRow{title: "Thought", note: "12s", icon: outlined.Psychology()}.collapse(draft.disclosure("thought", false), false, func() {
					ui.Text("I should check which package managers are installed before I scaffold anything.")
				})
				traceRecipeRow{title: "Ran 2 commands, 1 failed", icon: outlined.Terminal(), status: conversation.Error}.collapse(draft.disclosure("commands", true), true, func() {
					conversation.TraceGroup(func() {
						traceRecipeRow{title: "Ran node --version", icon: outlined.Terminal()}.line()
						traceRecipeRow{title: "Failed to run pnpm --version", icon: outlined.Terminal(), status: conversation.Error}.collapse(draft.disclosure("failure", false), false, func() {
							traceRecipeOutput("pnpm command error", "command not found: pnpm", true)
						})
					})
				})
			}).Key("actions")
			ui.Text("Node is installed and pnpm is not. Reading the docs config.")
			conversation.TraceGroup(func() { draft.fragment("Read apps/v4/lib/docs.ts", "#turn") }).Key("files")
		})
	})
}
