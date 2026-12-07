package gallery

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

var codeBlockCreateRecipes = []control.Option{
	{Value: "create-plain", Label: "Code Block Plain (Create)"},
	{Value: "create-wrap", Label: "Code Block Wrap (Create)"},
	{Value: "create-numbers", Label: "Code Block Line Numbers (Create)"},
	{Value: "create-header", Label: "Code Block Header (Create)"},
	{Value: "create-actions", Label: "Code Block Actions (Create)"},
	{Value: "create-destructive", Label: "Destructive Code Block (Create)"},
	{Value: "create-diff", Label: "Code Block Diff (Create)"},
	{Value: "create-highlighted", Label: "Code Block Highlighted Lines (Create)"},
	{Value: "create-height", Label: "Code Block Height (Create)"},
	{Value: "create-more", Label: "Code Block Show More (Create)"},
	{Value: "create-more-scroll", Label: "Code Block Show More with Max Height (Create)"},
	{Value: "create-syntax", Label: "Code Block Syntax Highlighting (Create)"},
	{Value: "create-empty", Label: "Empty Code Block (Create)"},
	{Value: "create-small", Label: "Small Code Block (Create)"},
	{Value: "create-small-destructive", Label: "Small Destructive Code Block (Create)"},
	{Value: "create-trace", Label: "Code Block in Trace (Create)"},
	{Value: "create-typeset", Label: "Code Block in Prose (Create)"},
	{Value: "create-wrap-numbers", Label: "Code Block Wrap and Line Numbers (Create)"},
	{Value: "create-start", Label: "Code Block Start Line (Create)"},
	{Value: "create-diff-wrap", Label: "Code Block Diff, Wrap and Highlighting (Create)"},
	{Value: "create-header-edges", Label: "Code Block Header Edges (Create)"},
	{Value: "create-single", Label: "Code Block Single Line and Empty (Create)"},
	{Value: "create-small-combinations", Label: "Small Code Block Combinations (Create)"},
	{Value: "create-stream", Label: "Streaming Code Block (Create)"},
	{Value: "create-markdown", Label: "Code Block in Markdown (Create)"},
	{Value: "create-languages", Label: "Code Block Languages (Create)"},
	{Value: "create-card", Label: "Code Block in Card and Dialog (Create)"},
	{Value: "create-chat", Label: "Code Block in Chat Answer (Create)"},
	{Value: "create-tabs", Label: "Code Block in Tabs (Create)"},
	{Value: "create-rtl", Label: "RTL Code Block (Create)"},
}

const (
	codeCreateRouteTitle = "app/api/chat/route.ts"
	codeCreateAIInstall  = "pnpm add ai @ai-sdk/react zod"
	codeCreateAddBlock   = "pnpm dlx shadcn@latest add code-block"
)

func (p *codeBlockCompositionPreviewState) drawCreate(window *mygo.Window, draft *codeBlockCompositionDraft) {

	route := display.CodeBlockProps{Title: codeCreateRouteTitle, Code: codeSourceStreamRoute, Language: "ts", LineNumbers: true}
	routeHeader := codeRecipeTitle(route.Title, outlined.Code())
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "create-plain":
		codeRecipeBlock(display.CodeBlockProps{Label: "Build output", Code: codeCreateBuild, HideCopy: true})
	case "create-wrap":
		codeRecipeBlock(display.CodeBlockProps{Label: "Wrapped error", Code: codeCreateError, Wrap: true, HideCopy: true})
	case "create-numbers", "create-highlighted":
		route.Title, route.Label, route.HideHeader, route.HideCopy = "", "Numbered source", true, true
		if signalField(&p.recipe).Get() == "create-highlighted" {
			route.Label, route.Lines = "Highlighted lines", codeHighlightedLines(5, 6, 7, 8)
		}
		codeRecipeBlock(route)
	case "create-header":
		display.CodeBlockWith(display.CodeBlockProps{Title: "Terminal", Code: codeCreateInstall}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())})
	case "create-actions":
		p.actions(window, draft, route, "route.ts", nil)
	case "create-destructive":
		codeRecipeBlock(display.CodeBlockProps{Title: "Error", Code: codeCreateError, Wrap: true, Variant: display.CodeBlockDestructive})
	case "create-diff":
		code, lines := codeRecipeDiff(codeCreateDiff)
		codeRecipeBlock(display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Language: "tsx", LineNumbers: true, Lines: lines, HideCopy: true})
	case "create-height":
		codeRecipeBlock(display.CodeBlockProps{Title: "Logs", Code: codeSourceLogs, MaxHeight: 168, ScrollFade: display.CodeBlockScrollFadeVertical})
	case "create-more":
		codeRecipeShowMore(draft, codeCreateChat, 0)
	case "create-more-scroll":
		codeRecipeShowMore(draft, codeCreateChat, 368)
	case "create-syntax":
		display.CodeBlockWith(route, display.CodeBlockSlots{Header: routeHeader})
	case "create-empty":
		codeRecipeBlock(display.CodeBlockProps{Label: "Empty output", HideCopy: true})
	case "create-small":
		display.CodeBlockWith(display.CodeBlockProps{Title: codeCreateAIInstall, Code: codeCreateInstall, Size: display.CodeBlockSmall, Wrap: true}, display.CodeBlockSlots{Header: codeRecipeTitle(codeCreateAIInstall, outlined.Terminal())})
	case "create-small-destructive":
		codeRecipeBlock(display.CodeBlockProps{Label: "Error", Code: codeCreateError, Size: display.CodeBlockSmall, Variant: display.CodeBlockDestructive, Wrap: true, HideCopy: true})
	case "create-trace":
		codeRecipeTrace(draft, "Ran "+codeCreateAIInstall, codeCreateInstall, codeCreateError)
	case "create-typeset":
		codeCreateTypeset(route, routeHeader)
	case "create-wrap-numbers":
		codeRecipeBlock(display.CodeBlockProps{Title: "components/chat.tsx", Code: codeCreateChat, Language: "tsx", Wrap: true, LineNumbers: true, HideCopy: true})
	case "create-start":
		codeRecipeBlock(display.CodeBlockProps{Title: "app/dashboard/page.tsx", Code: codeSourceStartLine, Language: "tsx", StartLine: 995, LineNumbers: true, HideCopy: true})
	case "create-diff-wrap":
		code, lines := codeRecipeDiff(codeCreateLongDiff)
		codeRecipeBlock(display.CodeBlockProps{Title: "app/api/projects/route.ts", Code: code, Language: "ts", StartLine: 12, Wrap: true, LineNumbers: true, Lines: lines, HideCopy: true})
	case "create-header-edges":
		codeCreateHeaderEdges()
	case "create-single":
		codeRecipeBlock(display.CodeBlockProps{Title: "Install", Code: codeCreateAddBlock, Language: "bash"})
		codeRecipeBlock(display.CodeBlockProps{Title: "output.log", HideCopy: true})
		codeRecipeBlock(display.CodeBlockProps{Label: "Dev command", Code: "pnpm dev", Language: "bash", HideHeader: true, HideCopy: true})
	case "create-small-combinations":
		code, lines := codeRecipeDiff(codeCreateDiff)
		display.CodeBlockWith(display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Language: "tsx", LineNumbers: true, Lines: lines, Size: display.CodeBlockSmall}, display.CodeBlockSlots{Actions: codeRecipeCopy(route.Code)}).Key("diff")
		route.Title, route.Label, route.Size, route.StartLine = "", "Numbered source", display.CodeBlockSmall, 995
		route.HideHeader, route.HideCopy = true, true
		codeRecipeBlock(route)
	case "create-stream":
		codeRecipeStream(draft, codeCreateStreamBlocks)
	case "create-markdown":
		length, replay := codeReplay(draft, len(codeCreateAnswer), 16*time.Millisecond)
		codeRecipeMarkdown(codeCreateAnswer, length.Get)
		codeRecipeReplay(func() bool { return length.Get() < len(codeCreateAnswer) }, replay)
	case "create-languages":
		codeCreateLanguages()
	case "create-card":
		codeCreateCard(draft, route)
	case "create-chat":
		route.LineNumbers = false
		codeRecipeQuestion("How do I stream a response?")
		conversation.MessageWith(conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func() {
			ui.Text("Create a route handler that returns the stream:").Style(s.FontSize(14))
			codeRecipeBlock(route)
			ui.Text("The client reads it with useChat.").Style(s.FontSize(14))
		}})
	case "create-tabs":
		codeCreateTabs(draft, route)
	case "create-rtl":
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12)).Direction(ui.RightToLeft).Children(func() {
			ui.Text("أنشئ ملف المسار وأعد البث إلى العميل.").Style(s.FontSize(14))
			codeRecipeBlock(route)
		})
	}
}

func codeCreateHeaderEdges() {

	codeRecipeBlock(display.CodeBlockProps{Title: "Title only", Code: `console.log("title, no actions")`, HideCopy: true})
	codeRecipeBlock(display.CodeBlockProps{Label: "Installation output", Code: codeCreateInstall})
	title := "apps/web/app/(dashboard)/settings/organizations/[organizationId]/members/invitations/page.tsx"
	display.CodeBlockWith(display.CodeBlockProps{Title: title, Code: "export default function Page() {}"}, display.CodeBlockSlots{
		Header: codeRecipeTitle(title, outlined.Code()), Actions: codeRecipeCopy(codeSourceStreamRoute),
	}).Key("long")
}

func codeCreateTypeset(route display.CodeBlockProps, header func()) {
	display.TypographyProse(func() {
		display.Typography("Stream a response", display.H3)
		display.TypographyRich(display.Paragraph, func() {
			ui.Text("Create a route handler that calls ")
			display.TypographyCode("streamText")
			ui.Text(" and returns the stream to the client. The ")
			display.TypographyCode("useChat")
			ui.Text(" hook reads it on the other side.")
		})
		display.CodeBlockWith(route, display.CodeBlockSlots{Header: header}).Style(s.Margin(24, 0, 0))
		display.Typography("Then install the packages the route uses.", display.Paragraph)
		codeRecipeBlock(display.CodeBlockProps{Label: "Install command", Code: codeCreateAIInstall, Language: "bash", HideHeader: true, HideCopy: true}).Style(s.Margin(24, 0, 0))
		display.Typography("The model streams text parts as they arrive, so the answer renders while it is written.", display.Paragraph)
	})
}

var codeCreateStreamBlocks = []codeRecipeStreamBlock{
	{title: codeCreateRouteTitle, language: "ts", source: codeSourceStreamRoute, numbers: true, highlight: []int{5, 6, 7, 8}},
	{language: "bash", source: codeCreateAddBlock},
	{title: "components/search.tsx", language: "tsx", source: codeCreateStreamDiff, numbers: true, diff: true},
}

func codeCreateLanguages() {
	for _, sample := range []display.CodeBlockProps{
		{Title: "package.json", Language: "json", Code: codeCreatePackage, HideCopy: true},
		{Title: "app/globals.css", Language: "css", Code: codeSourceCSS, HideCopy: true, Highlights: codeRecipeHighlights("css")},
		{Title: "main.py", Language: "python", Code: codeSourcePython, HideCopy: true, Highlights: codeRecipeHighlights("python")},
		{Title: "notes.txt", Language: "text", Code: "An unknown language renders as plain lines.", HideCopy: true},
		{Title: "ANSI", Language: "ansi", Code: codeCreateANSI, Wrap: true, HideCopy: true},
	} {
		codeRecipeBlock(sample)
	}
}

func codeCreateCard(draft *codeBlockCompositionDraft, route display.CodeBlockProps) {
	display.CardWith(display.CardProps{}, display.CardSlots{
		Title: "Install the AI SDK", Description: "Add the packages to your project.",
		Content: func() {
			codeRecipeBlock(display.CodeBlockProps{Title: "Terminal", Code: codeCreateAIInstall, Language: "bash"})
		},
	})
	var trigger ui.Element
	control.Button(tr("View route"), control.ButtonProps{Variant: control.Outline}).Style(s.AlignSelf(s.Start)).Ref(&trigger).OnClick(func() {
		signalField(&draft.dialog).Set(true)
	})
	overlay.Dialog(signalField(&draft.dialog), overlay.DialogProps{Title: route.Title, Description: "The route that streams the answer.", Width: 576, ReturnFocus: &trigger}, func() {
		route.HideHeader, route.HideCopy = true, true
		codeRecipeBlock(route)
	})
}

func codeCreateTabs(draft *codeBlockCompositionDraft, route display.CodeBlockProps) {
	items := []navigation.TabItem{{Key: "route", Label: "route.ts"}, {Key: "chat", Label: "chat.tsx"}, {Key: "env", Label: ".env.local"}}
	files := []display.CodeBlockProps{
		route,
		{Title: "components/chat.tsx", Code: codeCreateChat, Language: "tsx", LineNumbers: true},
		{Title: ".env.local", Code: "AI_GATEWAY_API_KEY=your-api-key", Language: "bash", LineNumbers: true},
	}
	navigation.Tabs(signalField(&draft.tab), navigation.TabsProps{Label: "Code files", Items: items}, func(index int) {
		codeRecipeBlock(files[index])
	})
}
