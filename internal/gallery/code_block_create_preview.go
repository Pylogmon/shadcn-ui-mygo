package gallery

import (
	"time"

	"github.com/egoist/mygo"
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

func (p *codeBlockCompositionPreviewState) drawCreate(c *ui.Context, window *mygo.Window, draft *codeBlockCompositionDraft) {
	route := display.CodeBlockProps{Title: codeCreateRouteTitle, Code: codeSourceStreamRoute, Language: "ts", LineNumbers: true}
	routeHeader := codeRecipeTitle(route.Title, outlined.Code())
	switch p.recipe {
	case "create-plain":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Build output", Code: codeCreateBuild, HideCopy: true})
	case "create-wrap":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Wrapped error", Code: codeCreateError, Wrap: true, HideCopy: true})
	case "create-numbers", "create-highlighted":
		route.Title, route.Label, route.HideHeader, route.HideCopy = "", "Numbered source", true, true
		if p.recipe == "create-highlighted" {
			route.Label, route.Lines = "Highlighted lines", codeHighlightedLines(5, 6, 7, 8)
		}
		codeRecipeBlock(c, route)
	case "create-header":
		display.CodeBlockWith(c, display.CodeBlockProps{Title: "Terminal", Code: codeCreateInstall}, display.CodeBlockSlots{Header: codeRecipeTitle("Terminal", outlined.Terminal())})
	case "create-actions":
		p.actions(c, window, draft, route, "route.ts", nil)
	case "create-destructive":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "Error", Code: codeCreateError, Wrap: true, Variant: display.CodeBlockDestructive})
	case "create-diff":
		code, lines := codeRecipeDiff(codeCreateDiff)
		codeRecipeBlock(c, display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Language: "tsx", LineNumbers: true, Lines: lines, HideCopy: true})
	case "create-height":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "Logs", Code: codeSourceLogs, MaxHeight: 168, ScrollFade: display.CodeBlockScrollFadeVertical})
	case "create-more":
		codeRecipeShowMore(c, draft, codeCreateChat, 0)
	case "create-more-scroll":
		codeRecipeShowMore(c, draft, codeCreateChat, 368)
	case "create-syntax":
		display.CodeBlockWith(c, route, display.CodeBlockSlots{Header: routeHeader})
	case "create-empty":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Empty output", HideCopy: true})
	case "create-small":
		display.CodeBlockWith(c, display.CodeBlockProps{Title: codeCreateAIInstall, Code: codeCreateInstall, Size: display.CodeBlockSmall, Wrap: true}, display.CodeBlockSlots{Header: codeRecipeTitle(codeCreateAIInstall, outlined.Terminal())})
	case "create-small-destructive":
		codeRecipeBlock(c, display.CodeBlockProps{Label: "Error", Code: codeCreateError, Size: display.CodeBlockSmall, Variant: display.CodeBlockDestructive, Wrap: true, HideCopy: true})
	case "create-trace":
		codeRecipeTrace(c, draft, "Ran "+codeCreateAIInstall, codeCreateInstall, codeCreateError)
	case "create-typeset":
		codeCreateTypeset(c, route, routeHeader)
	case "create-wrap-numbers":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "components/chat.tsx", Code: codeCreateChat, Language: "tsx", Wrap: true, LineNumbers: true, HideCopy: true})
	case "create-start":
		codeRecipeBlock(c, display.CodeBlockProps{Title: "app/dashboard/page.tsx", Code: codeSourceStartLine, Language: "tsx", StartLine: 995, LineNumbers: true, HideCopy: true})
	case "create-diff-wrap":
		code, lines := codeRecipeDiff(codeCreateLongDiff)
		codeRecipeBlock(c, display.CodeBlockProps{Title: "app/api/projects/route.ts", Code: code, Language: "ts", StartLine: 12, Wrap: true, LineNumbers: true, Lines: lines, HideCopy: true})
	case "create-header-edges":
		codeCreateHeaderEdges(c)
	case "create-single":
		codeRecipeBlock(c.Key("install"), display.CodeBlockProps{Title: "Install", Code: codeCreateAddBlock, Language: "bash"})
		codeRecipeBlock(c.Key("empty"), display.CodeBlockProps{Title: "output.log", HideCopy: true})
		codeRecipeBlock(c.Key("dev"), display.CodeBlockProps{Label: "Dev command", Code: "pnpm dev", Language: "bash", HideHeader: true, HideCopy: true})
	case "create-small-combinations":
		code, lines := codeRecipeDiff(codeCreateDiff)
		display.CodeBlockWith(c.Key("diff"), display.CodeBlockProps{Title: "components/greeting.tsx", Code: code, Language: "tsx", LineNumbers: true, Lines: lines, Size: display.CodeBlockSmall}, display.CodeBlockSlots{Actions: codeRecipeCopy(route.Code)})
		route.Title, route.Label, route.Size, route.StartLine = "", "Numbered source", display.CodeBlockSmall, 995
		route.HideHeader, route.HideCopy = true, true
		codeRecipeBlock(c.Key("numbered"), route)
	case "create-stream":
		codeRecipeStream(c, draft, codeCreateStreamBlocks)
	case "create-markdown":
		length := codeReplayLength(c, draft, len(codeCreateAnswer), 16*time.Millisecond)
		codeRecipeMarkdown(c, codePrefix(codeCreateAnswer, length))
		codeRecipeReplay(c, draft, length < len(codeCreateAnswer))
	case "create-languages":
		codeCreateLanguages(c)
	case "create-card":
		codeCreateCard(c, draft, route)
	case "create-chat":
		route.LineNumbers = false
		codeRecipeQuestion(c, "How do I stream a response?")
		conversation.MessageWith(c, conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func(child *ui.Context) {
			ui.Text(child, "Create a route handler that returns the stream:").FontSize(14)
			codeRecipeBlock(child, route)
			ui.Text(child, "The client reads it with useChat.").FontSize(14)
		}})
	case "create-tabs":
		codeCreateTabs(c, draft, route)
	case "create-rtl":
		ui.Column(c).FillWidth().MinWidth(0).Gap(12).Direction(ui.RightToLeft).Children(func() {
			ui.Text(c, "أنشئ ملف المسار وأعد البث إلى العميل.").FontSize(14)
			codeRecipeBlock(c, route)
		})
	}
}

func codeCreateHeaderEdges(c *ui.Context) {
	codeRecipeBlock(c.Key("title"), display.CodeBlockProps{Title: "Title only", Code: `console.log("title, no actions")`, HideCopy: true})
	codeRecipeBlock(c.Key("floating"), display.CodeBlockProps{Label: "Installation output", Code: codeCreateInstall})
	title := "apps/web/app/(dashboard)/settings/organizations/[organizationId]/members/invitations/page.tsx"
	display.CodeBlockWith(c.Key("long"), display.CodeBlockProps{Title: title, Code: "export default function Page() {}"}, display.CodeBlockSlots{
		Header: codeRecipeTitle(title, outlined.Code()), Actions: codeRecipeCopy(codeSourceStreamRoute),
	})
}

func codeCreateTypeset(c *ui.Context, route display.CodeBlockProps, header func(*ui.Context)) {
	display.TypographyProse(c, func(child *ui.Context) {
		display.Typography(child, "Stream a response", display.H3)
		display.TypographyRich(child, display.Paragraph, func(inline *ui.Context) {
			ui.Text(inline, "Create a route handler that calls ")
			display.TypographyCode(inline, "streamText")
			ui.Text(inline, " and returns the stream to the client. The ")
			display.TypographyCode(inline, "useChat")
			ui.Text(inline, " hook reads it on the other side.")
		})
		display.CodeBlockWith(child, route, display.CodeBlockSlots{Header: header}).Margin(24, 0, 0)
		display.Typography(child, "Then install the packages the route uses.", display.Paragraph)
		codeRecipeBlock(child, display.CodeBlockProps{Label: "Install command", Code: codeCreateAIInstall, Language: "bash", HideHeader: true, HideCopy: true}).Margin(24, 0, 0)
		display.Typography(child, "The model streams text parts as they arrive, so the answer renders while it is written.", display.Paragraph)
	})
}

var codeCreateStreamBlocks = []codeRecipeStreamBlock{
	{title: codeCreateRouteTitle, language: "ts", source: codeSourceStreamRoute, numbers: true, highlight: []int{5, 6, 7, 8}},
	{language: "bash", source: codeCreateAddBlock},
	{title: "components/search.tsx", language: "tsx", source: codeCreateStreamDiff, numbers: true, diff: true},
}

func codeCreateLanguages(c *ui.Context) {
	for _, sample := range []display.CodeBlockProps{
		{Title: "package.json", Language: "json", Code: codeCreatePackage, HideCopy: true},
		{Title: "app/globals.css", Language: "css", Code: codeSourceCSS, HideCopy: true, Highlights: codeRecipeHighlights(c, "css")},
		{Title: "main.py", Language: "python", Code: codeSourcePython, HideCopy: true, Highlights: codeRecipeHighlights(c, "python")},
		{Title: "notes.txt", Language: "text", Code: "An unknown language renders as plain lines.", HideCopy: true},
		{Title: "ANSI", Language: "ansi", Code: codeCreateANSI, Wrap: true, HideCopy: true},
	} {
		codeRecipeBlock(c.Key(sample.Language), sample)
	}
}

func codeCreateCard(c *ui.Context, draft *codeBlockCompositionDraft, route display.CodeBlockProps) {
	display.CardWith(c, display.CardProps{}, display.CardSlots{
		Title: "Install the AI SDK", Description: "Add the packages to your project.",
		Content: func(child *ui.Context) {
			codeRecipeBlock(child, display.CodeBlockProps{Title: "Terminal", Code: codeCreateAIInstall, Language: "bash"})
		},
	})
	var trigger ui.Handle
	if control.Button(c, tr(c, "View route"), control.ButtonProps{Variant: control.Outline}).AlignSelf(ui.Start).Bind(&trigger).Clicked() {
		draft.dialog = true
	}
	overlay.Dialog(c, &draft.dialog, overlay.DialogProps{Title: route.Title, Description: "The route that streams the answer.", Width: 576, ReturnFocus: &trigger}, func() {
		route.HideHeader, route.HideCopy = true, true
		codeRecipeBlock(c, route)
	})
}

func codeCreateTabs(c *ui.Context, draft *codeBlockCompositionDraft, route display.CodeBlockProps) {
	items := []navigation.TabItem{{Key: "route", Label: "route.ts"}, {Key: "chat", Label: "chat.tsx"}, {Key: "env", Label: ".env.local"}}
	files := []display.CodeBlockProps{
		route,
		{Title: "components/chat.tsx", Code: codeCreateChat, Language: "tsx", LineNumbers: true},
		{Title: ".env.local", Code: "AI_GATEWAY_API_KEY=your-api-key", Language: "bash", LineNumbers: true},
	}
	navigation.Tabs(c, &draft.tab, navigation.TabsProps{Label: "Code files", Items: items}, func(index int) {
		codeRecipeBlock(c.Key(items[index].Key), files[index])
	})
}
