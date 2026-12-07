package gallery

import (
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

func codeRecipeShowMore(draft *codeBlockCompositionDraft, source string, maximum float32) {
	expanded := signalField(&draft.expanded)
	short := source
	rows := strings.SplitN(source, "\n", 11)
	if len(rows) > 10 {
		short = strings.Join(rows[:10], "\n")
	}
	code := ui.NewSignal(short)
	ui.Watch(expanded.Get, func(open, _ bool) {
		if open {
			code.Set(source)
		} else {
			code.Set(short)
		}
	})
	maxHeight := func() float32 {
		if expanded.Get() {
			return maximum
		}
		return 0
	}
	fade := func() display.CodeBlockScrollFade {
		if maxHeight() > 0 {
			return display.CodeBlockScrollFadeVertical
		}
		if !expanded.Get() && short != source {
			return display.CodeBlockScrollFadeBottom
		}
		return display.CodeBlockScrollFadeNone
	}
	var editor ui.Element
	display.CodeBlockWith(display.CodeBlockProps{Title: "components/chat.tsx", Source: code, Language: "tsx", LineNumbers: true,
		MaxHeightSource: maxHeight, ScrollFadeSource: fade, Handle: &editor}, display.CodeBlockSlots{
		Actions: codeRecipeCopy(source),
		Footer: func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				more, less := tr("Show more"), tr("Show less")
				label := func() string {
					if expanded.Get() {
						return less
					}
					return more
				}
				icon := func() *ui.SVG {
					if expanded.Get() {
						return outlined.ExpandLess()
					}
					return outlined.ExpandMore()
				}
				button := control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall, IconSource: icon}).
					Label(label).Children(func() { ui.Text(label) }).Expanded(expanded)
				if editor.Valid() {
					button.Controls(editor)
				}
				button.OnClick(func() { expanded.Update(func(open bool) bool { return !open }) })
			})
		},
	})
}

func (p *codeBlockCompositionPreviewState) composition(draft *codeBlockCompositionDraft) {
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch signalField(&p.recipe).Get() {
	case "trace":
		codeRecipeTrace(draft, "Ran node --version", codeSourceTraceOutput, codeSourceTraceError)
	case "tabs":
		navigation.Tabs(signalField(&draft.tab), navigation.TabsProps{Label: "Code files", Items: []navigation.TabItem{{Key: "route", Label: "route.ts"}, {Key: "chat", Label: "chat.tsx"}}}, func(index int) {
			samples := []display.CodeBlockProps{
				{Title: "app/api/chat/route.ts", Code: codeSourceTabsRoute, Language: "ts", LineNumbers: true},
				{Title: "components/chat.tsx", Code: codeSourceTabsChat, Language: "tsx", LineNumbers: true},
			}
			codeRecipeBlock(samples[index])
		})
	case "chat":
		codeRecipeQuestion("How do I stream a response?")
		conversation.MessageWith(conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func() {
			ui.Text("Create a route handler that returns the stream:").Style(s.FontSize(14))
			codeRecipeBlock(display.CodeBlockProps{Title: "app/api/chat/route.ts", Code: codeSourceChat, Language: "ts"})
			ui.Text("The client reads it with useChat.").Style(s.FontSize(14))
		}})
	case "typeset":
		display.TypographyProse(func() {
			display.Typography("Stream a response", display.H3)
			display.TypographyRich(display.Paragraph, func() {
				ui.Text("Create a route handler that calls ")
				display.TypographyCode("streamText")
				ui.Text(" and returns the stream to the client.")
			})
			ui.Column().Style(s.Width(s.Fill)).Style(s.Margin(24, 0, 0)).Children(func() {
				display.CodeBlockWith(display.CodeBlockProps{Title: "app/api/chat/route.ts", Code: codeSourceTypeset, Language: "ts", LineNumbers: true}, display.CodeBlockSlots{Header: codeRecipeTitle("app/api/chat/route.ts", outlined.Code())})
			})
			display.TypographyRich(display.Paragraph, func() {
				ui.Text("The ")
				display.TypographyCode("useChat")
				ui.Text(" hook reads the stream on the client and renders the answer while it is written.")
			})
		})
	}
}

func codeRecipeTrace(draft *codeBlockCompositionDraft, title, output, failure string) {
	conversation.TraceGroup(func() {

		for i, sample := range []struct {
			title, code string
			status      conversation.TraceStatus
			variant     display.CodeBlockVariant
		}{
			{title, output, conversation.Complete, display.CodeBlockDefault},
			{"Failed to run pnpm dev", failure, conversation.Error, display.CodeBlockDestructive},
		} {
			conversation.TraceCollapsible(signalField(&draft.trace[i]), conversation.TraceCollapsibleProps{
				Label: sample.title, Status: sample.status,
				Trigger: func() {
					conversation.TraceIcon(outlined.Terminal())
					conversation.TraceTitle(sample.title)
				},
				Content: func() {
					codeRecipeBlock(display.CodeBlockProps{Label: sample.title + " output", Code: sample.code, Variant: sample.variant, Size: display.CodeBlockSmall, Wrap: true, MaxHeight: 232, HideCopy: true})
				},
			}).Key(i)
		}
	})
}

func codeRecipeQuestion(question string) {
	conversation.MessageWith(conversation.MessageProps{Key: "question", Align: conversation.End}, conversation.MessageSlots{Content: func() {
		conversation.Bubble(conversation.BubbleProps{Variant: conversation.Muted, Align: conversation.End}, func() { ui.Text(question).Style(s.FontSize(14)) })
	}})
}

func (p *codeBlockCompositionPreviewState) rtl() {
	local := map[string][2]string{
		"en": {"Install the packages, then start the dev server.", "Terminal"},
		"ar": {"ثبّت الحزم، ثم شغّل خادم التطوير.", "الطرفية"},
		"he": {"התקן את החבילות, ואז הפעל את שרת הפיתוח.", "מסוף"},
	}[signalField(&p.language).Get()]
	ui.Text(local[0]).Style(s.FontSize(14))
	display.CodeBlockWith(display.CodeBlockProps{Title: local[1], Code: codeSourceRTL, Language: "bash", LineNumbers: true}, display.CodeBlockSlots{Header: codeRecipeTitle(local[1], outlined.Terminal()), Actions: codeRecipeCopy(codeSourceRTL)})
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

func codeRecipeStream(draft *codeBlockCompositionDraft, blocks []codeRecipeStreamBlock) {
	total := 0
	for _, block := range blocks {
		total += len(block.source)
	}
	length, replay := codeReplay(draft, total, 16*time.Millisecond)
	offset := 0
	for i, block := range blocks {
		start := offset
		offset += len(block.source)
		part := func() int { return min(len(block.source), max(0, length.Get()-start)) }
		ui.Show(func() bool { return part() > 0 }, func() {
			lines := codeHighlightedLines(block.highlight...)
			if block.diff {
				_, lines = codeRecipeDiff(block.source)
			}
			read := func() string {
				value := codePrefix(block.source, part())
				if block.diff {
					value, _ = codeRecipeDiff(value)
				}
				return value
			}
			source := ui.NewSignal(read())
			ui.Watch(read, func(code, _ string) { source.Set(code) })
			props := display.CodeBlockProps{Title: block.title, Label: block.title, Source: source, Language: block.language,
				HideHeader: block.title == "", LineNumbers: block.numbers, Lines: lines, HideCopy: true}
			slots := display.CodeBlockSlots{}
			if block.title != "" {
				slots.Actions = func() {
					display.CodeBlockCopyButtonFrom(source.Peek, display.CodeBlockCopyProps{Label: tr("Copy code"), CopiedLabel: tr("Copied"),
						DisabledSource: func() bool { return part() < len(block.source) }})
				}
			}
			display.CodeBlockWith(props, slots).Key(i)
		})
	}
	codeRecipeReplay(func() bool { return length.Get() < total }, replay)
}

func (p *codeBlockCompositionPreviewState) markdown(draft *codeBlockCompositionDraft) {
	length, replay := codeReplay(draft, len(codeSourceMarkdown), 30*time.Millisecond)
	codeRecipeQuestion("How do I debounce a search input in React?")
	conversation.MessageWith(conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func() {
		codeRecipeMarkdown(codeSourceMarkdown, length.Get)
	}})
	codeRecipeReplay(func() bool { return length.Get() < len(codeSourceMarkdown) }, replay)
}

func codeRecipeMarkdown(source string, length func() int) {
	markdown.Stream(func() string { return codePrefix(source, length()) }, func() bool { return length() == len(source) }, &markdown.Options{
		Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1},
		CodeBlock: func(block *markdown.CodeBlockView) {
			read := func() string { return strings.TrimSuffix(block.Code(), "\n") }
			value := ui.NewSignal(read())
			ui.Watch(read, func(code, _ string) { value.Set(code) })
			title := block.Language
			if title == "" {
				title = "text"
			}
			display.CodeBlockWith(display.CodeBlockProps{Title: title, Source: value, Language: block.Language}, display.CodeBlockSlots{Actions: func() {
				display.CodeBlockCopyButtonFrom(value.Peek, display.CodeBlockCopyProps{Label: tr("Copy code"), CopiedLabel: tr("Copied"), DisabledSource: block.Open})
			}})
		},
	})
}

func codeRecipeReplay(busy func() bool, replay func()) {
	control.Button(tr("Replay"), control.ButtonProps{Variant: control.Outline, Size: control.Small,
		Icon: outlined.Replay(), DisabledSource: busy}).Style(s.AlignSelf(s.Start)).OnClick(replay)
}

func codeReplay(draft *codeBlockCompositionDraft, total int, tick time.Duration) (*ui.Signal[int], func()) {
	c := ui.Current()
	length := ui.NewSignal(total)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	var update func()
	update = func() {
		cancel = nil
		elapsed := max(0, c.Now().Sub(draft.started))
		next := min(total, int(elapsed/tick)*3)
		length.Set(next)
		if next == total {
			draft.started = time.Time{}
		} else {
			cancel = c.After(tick-elapsed%tick, update)
		}
	}
	if !draft.started.IsZero() {
		update()
	}
	return length, func() {
		if cancel != nil {
			cancel()
		}
		draft.started = c.Now()
		update()
	}
}

func codePrefix(text string, length int) string {
	for length > 0 && length < len(text) && !utf8.RuneStart(text[length]) {
		length--
	}
	return text[:length]
}
