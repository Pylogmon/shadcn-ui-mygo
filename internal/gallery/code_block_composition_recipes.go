package gallery

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

func codeRecipeShowMore(c *ui.Context, draft *codeBlockCompositionDraft, source string, maximum float32) {
	code := source
	fade := display.CodeBlockScrollFadeNone
	if !draft.expanded {
		rows := strings.SplitN(code, "\n", 11)
		if len(rows) > 10 {
			code = strings.Join(rows[:10], "\n")
			fade = display.CodeBlockScrollFadeBottom
		}
		maximum = 0
	} else if maximum > 0 {
		fade = display.CodeBlockScrollFadeVertical
	}
	var editor ui.Handle
	display.CodeBlockWith(c, display.CodeBlockProps{Title: "components/chat.tsx", Code: code, Language: "tsx", LineNumbers: true, MaxHeight: maximum, ScrollFade: fade, Handle: &editor}, display.CodeBlockSlots{
		Actions: codeRecipeCopy(source),
		Footer: func(child *ui.Context) {
			ui.Row(child).FillWidth().Justify(ui.Center).Children(func() {
				label, icon := "Show more", outlined.ExpandMore()
				if draft.expanded {
					label, icon = "Show less", outlined.ExpandLess()
				}
				button := control.Button(child, tr(child, label), control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall, Icon: icon}).Expanded(draft.expanded)
				if target := child.Resolve(editor); target.Valid() {
					button.Controls(target)
				}
				if button.Clicked() {
					draft.expanded = !draft.expanded
					child.Invalidate()
				}
			})
		},
	})
}

func (p *codeBlockCompositionPreviewState) composition(c *ui.Context, draft *codeBlockCompositionDraft) {
	switch p.recipe {
	case "trace":
		codeRecipeTrace(c, draft, "Ran node --version", codeSourceTraceOutput, codeSourceTraceError)
	case "tabs":
		navigation.Tabs(c, &draft.tab, navigation.TabsProps{Label: "Code files", Items: []navigation.TabItem{{Key: "route", Label: "route.ts"}, {Key: "chat", Label: "chat.tsx"}}}, func(index int) {
			samples := []display.CodeBlockProps{
				{Title: "app/api/chat/route.ts", Code: codeSourceTabsRoute, Language: "ts", LineNumbers: true},
				{Title: "components/chat.tsx", Code: codeSourceTabsChat, Language: "tsx", LineNumbers: true},
			}
			codeRecipeBlock(c.Key(index), samples[index])
		})
	case "chat":
		codeRecipeQuestion(c, "How do I stream a response?")
		conversation.MessageWith(c, conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func(child *ui.Context) {
			ui.Text(child, "Create a route handler that returns the stream:").FontSize(14)
			codeRecipeBlock(child, display.CodeBlockProps{Title: "app/api/chat/route.ts", Code: codeSourceChat, Language: "ts"})
			ui.Text(child, "The client reads it with useChat.").FontSize(14)
		}})
	case "typeset":
		display.TypographyProse(c, func(child *ui.Context) {
			display.Typography(child, "Stream a response", display.H3)
			display.TypographyRich(child, display.Paragraph, func(inline *ui.Context) {
				ui.Text(inline, "Create a route handler that calls ")
				display.TypographyCode(inline, "streamText")
				ui.Text(inline, " and returns the stream to the client.")
			})
			ui.Column(child).FillWidth().Margin(24, 0, 0).Children(func() {
				display.CodeBlockWith(child, display.CodeBlockProps{Title: "app/api/chat/route.ts", Code: codeSourceTypeset, Language: "ts", LineNumbers: true}, display.CodeBlockSlots{Header: codeRecipeTitle("app/api/chat/route.ts", outlined.Code())})
			})
			display.TypographyRich(child, display.Paragraph, func(inline *ui.Context) {
				ui.Text(inline, "The ")
				display.TypographyCode(inline, "useChat")
				ui.Text(inline, " hook reads the stream on the client and renders the answer while it is written.")
			})
		})
	}
}

func codeRecipeTrace(c *ui.Context, draft *codeBlockCompositionDraft, title, output, failure string) {
	conversation.TraceGroup(c, func(child *ui.Context) {
		for i, sample := range []struct {
			title, code string
			status      conversation.TraceStatus
			variant     display.CodeBlockVariant
		}{
			{title, output, conversation.Complete, display.CodeBlockDefault},
			{"Failed to run pnpm dev", failure, conversation.Error, display.CodeBlockDestructive},
		} {
			conversation.TraceCollapsible(child.Key(i), &draft.trace[i], conversation.TraceCollapsibleProps{
				Label: sample.title, Status: sample.status,
				Trigger: func(ctx *ui.Context) {
					conversation.TraceIcon(ctx, outlined.Terminal())
					conversation.TraceTitle(ctx, sample.title)
				},
				Content: func(ctx *ui.Context) {
					codeRecipeBlock(ctx, display.CodeBlockProps{Label: sample.title + " output", Code: sample.code, Variant: sample.variant, Size: display.CodeBlockSmall, Wrap: true, MaxHeight: 232, ScrollFade: display.CodeBlockScrollFadeVertical, HideCopy: true})
				},
			})
		}
	})
}

func codeRecipeQuestion(c *ui.Context, question string) {
	conversation.MessageWith(c, conversation.MessageProps{Key: "question", Align: conversation.End}, conversation.MessageSlots{Content: func(child *ui.Context) {
		conversation.Bubble(child, conversation.BubbleProps{Variant: conversation.Muted, Align: conversation.End}, func() { ui.Text(child, question).FontSize(14) })
	}})
}

func (p *codeBlockCompositionPreviewState) rtl(c *ui.Context) {
	local := map[string][2]string{
		"en": {"Install the packages, then start the dev server.", "Terminal"},
		"ar": {"ثبّت الحزم، ثم شغّل خادم التطوير.", "الطرفية"},
		"he": {"התקן את החבילות, ואז הפעל את שרת הפיתוח.", "מסוף"},
	}[p.language]
	ui.Text(c, local[0]).FontSize(14)
	display.CodeBlockWith(c, display.CodeBlockProps{Title: local[1], Code: codeSourceRTL, Language: "bash", LineNumbers: true}, display.CodeBlockSlots{Header: codeRecipeTitle(local[1], outlined.Terminal()), Actions: codeRecipeCopy(codeSourceRTL)})
}

type codeRecipeStreamBlock struct {
	title, language, source string
	numbers, diff           bool
	highlight               []int
}

var codeRecipeStreamBlocks = []codeRecipeStreamBlock{
	{title: "hooks/use-debounce.ts", language: "ts", source: codeSourceStreamHook, numbers: true},
	{language: "bash", source: "pnpm dlx shadcn@latest add code-block"},
	{title: "components/search.tsx", language: "tsx", source: codeSourceStreamDiff, numbers: true, diff: true},
	{title: "app/api/chat/route.ts", language: "ts", source: codeSourceStreamRoute, numbers: true, highlight: []int{5, 6, 7, 8}},
	{title: ".env.local", language: "bash", source: "AI_GATEWAY_API_KEY=your-api-key"},
}

func codeRecipeStream(c *ui.Context, draft *codeBlockCompositionDraft, blocks []codeRecipeStreamBlock) {
	total := 0
	for _, block := range blocks {
		total += len(block.source)
	}
	length := codeReplayLength(c, draft, total, 16*time.Millisecond)
	remaining := length
	for i, block := range blocks {
		if remaining <= 0 {
			break
		}
		part := min(len(block.source), remaining)
		code := codePrefix(block.source, part)
		lines := codeHighlightedLines(block.highlight...)
		if block.diff {
			code, lines = codeRecipeDiff(code)
		}
		props := display.CodeBlockProps{Title: block.title, Label: block.title, Code: code, Language: block.language, HideHeader: block.title == "", LineNumbers: block.numbers, Lines: lines, HideCopy: true}
		slots := display.CodeBlockSlots{}
		if block.title != "" {
			slots.Actions = func(child *ui.Context) {
				display.CodeBlockCopyButton(child, code, display.CodeBlockCopyProps{Label: tr(child, "Copy code"), CopiedLabel: tr(child, "Copied"), Disabled: part < len(block.source)})
			}
		}
		display.CodeBlockWith(c.Key(i), props, slots)
		remaining -= part
	}
	codeRecipeReplay(c, draft, length < total)
}

func (p *codeBlockCompositionPreviewState) markdown(c *ui.Context, draft *codeBlockCompositionDraft) {
	length := codeReplayLength(c, draft, len(codeSourceMarkdown), 30*time.Millisecond)
	codeRecipeQuestion(c, "How do I debounce a search input in React?")
	if length > 0 {
		conversation.MessageWith(c, conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func(child *ui.Context) {
			codeRecipeMarkdown(child, codePrefix(codeSourceMarkdown, length))
		}})
	}
	if length == len(codeSourceMarkdown) {
		codeRecipeReplay(c, draft, false)
	}
}

func codeRecipeMarkdown(c *ui.Context, source string) {
	markdown.View(c, source, &markdown.Options{CodeBlock: func(ctx *ui.Context, block *markdown.CodeBlockView) {
		code := strings.TrimSuffix(block.Code(), "\n")
		title := block.Language
		if title == "" {
			title = "text"
		}
		display.CodeBlockWith(ctx, display.CodeBlockProps{Title: title, Code: code, Language: block.Language}, display.CodeBlockSlots{Actions: func(inline *ui.Context) {
			display.CodeBlockCopyButton(inline, code, display.CodeBlockCopyProps{Label: tr(inline, "Copy code"), CopiedLabel: tr(inline, "Copied"), Disabled: block.Open})
		}})
	}})
}

func codeRecipeReplay(c *ui.Context, draft *codeBlockCompositionDraft, busy bool) {
	if control.Button(c, tr(c, "Replay"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Icon: outlined.Replay(), Disabled: busy}).AlignSelf(ui.Start).Clicked() {
		draft.started = c.Now()
		c.Invalidate()
	}
}

func codeReplayLength(c *ui.Context, draft *codeBlockCompositionDraft, total int, tick time.Duration) int {
	if draft.started.IsZero() {
		return total
	}
	elapsed := max(0, c.Now().Sub(draft.started))
	length := int(elapsed/tick) * 3
	if length >= total {
		draft.started = time.Time{}
		return total
	}
	c.After(tick - elapsed%tick)
	return length
}

func codePrefix(text string, length int) string {
	for length > 0 && length < len(text) && !utf8.RuneStart(text[length]) {
		length--
	}
	return text[:length]
}
