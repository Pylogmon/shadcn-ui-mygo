package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

const traceChatSubmitDelay = 800 * time.Millisecond

type traceChatApproval uint8

const (
	traceChatWaiting traceChatApproval = iota
	traceChatApproved
	traceChatDenied
)

type traceCreateChatState struct {
	sent  int
	turns [len(traceCreateChatScripts)]traceCreateChatTurn
}

type traceCreateChatTurn struct {
	started, respondedAt time.Time
	reasoning            traceReasoningDisclosure
	decision             traceChatApproval
}

type traceChatTool struct {
	running, done, failed string
	icon                  *ui.SVG
	duration              time.Duration
	input, output, error  string
	file                  string
	links                 []traceRecipeLink
}

type traceChatScript struct {
	question          string
	reasoning, answer traceScriptText
	approved, denied  traceScriptText
	tools             []traceChatTool
	sources           []traceRecipeLink
	approval          bool
}

var traceVoyagerResults = []traceRecipeLink{
	{"Voyager program", "https://en.wikipedia.org/wiki/Voyager_program"},
	{"Voyager 1", "https://en.wikipedia.org/wiki/Voyager_1"},
	{"Voyager 2", "https://en.wikipedia.org/wiki/Voyager_2"},
}

const traceChatReadme = `# Acme Chat

A chat app built with Next.js and the AI SDK.

## Getting started

pnpm install
pnpm dev

## Chat route

app/api/chat/route.ts streams responses through the AI Gateway.
Set AI_GATEWAY_API_KEY in .env.local.`

var traceCreateChatScripts = [...]traceChatScript{
	{
		question:  "What's the weather in Lisbon and Tokyo?",
		reasoning: newTraceScriptText("The user wants the weather in two cities. I'll look both up at once, then compare them in a sentence.", traceScriptTick),
		tools: []traceChatTool{
			{running: "Getting weather for Lisbon", done: "Got weather for Lisbon", icon: outlined.Sunny(),
				duration: 1200 * time.Millisecond, input: `{"city":"Lisbon"}`, output: "Lisbon, Portugal\n18°C, Mainly clear"},
			{running: "Getting weather for Tokyo", done: "Got weather for Tokyo", icon: outlined.Sunny(),
				duration: 600 * time.Millisecond, input: `{"city":"Tokyo"}`, output: "Tokyo, Japan\n26°C, Clear sky"},
		},
		answer: newTraceScriptText("Lisbon is 18°C and mainly clear. Tokyo is warmer at 26°C under a clear sky.", traceScriptTick),
	},
	{
		question:  "Search Wikipedia for the Voyager probes and summarise with sources.",
		reasoning: newTraceScriptText("Start with a Wikipedia search. The Voyager 1 article should say where the probe is now.", traceScriptTick),
		tools: []traceChatTool{
			{running: "Searching Wikipedia for “Voyager probes”", done: "Searched Wikipedia for “Voyager probes”", icon: outlined.MenuBook(),
				duration: time.Second, links: traceVoyagerResults},
			{running: "Fetching en.wikipedia.org/wiki/Voyager_1", done: "Fetched en.wikipedia.org/wiki/Voyager_1", icon: outlined.Public(),
				duration: 900 * time.Millisecond, input: `{"url":"https://en.wikipedia.org/wiki/Voyager_1"}`,
				output: "HTTP 200 · Voyager 1 - Wikipedia\n\nVoyager 1 is a space probe launched by NASA on September 5, 1977. It is the most distant human-made object from Earth."},
		},
		answer:  newTraceScriptText("NASA launched both Voyager probes in 1977 to study the outer planets. Both have since reached interstellar space, and Voyager 1 is the most distant human-made object from Earth.", traceScriptTick),
		sources: traceVoyagerResults[:2],
	},
	{
		question:  "Read the README and the changelog, then check the Node version.",
		reasoning: newTraceScriptText("Read both files first. Running a command needs the user's approval.", traceScriptTick),
		tools: []traceChatTool{
			{running: "Reading README.md", done: "Read README.md", icon: outlined.Description(),
				duration: 700 * time.Millisecond, file: "README.md", output: traceChatReadme},
			{running: "Reading CHANGELOG.md", failed: "Couldn't read CHANGELOG.md", icon: outlined.Description(),
				duration: 500 * time.Millisecond, error: "ENOENT: no such file or directory, open 'CHANGELOG.md'"},
		},
		approval: true,
		approved: newTraceScriptText("The README covers setup and the chat route. There is no changelog. The project runs on Node v24.18.0.", traceScriptTick),
		denied:   newTraceScriptText("The README covers setup and the chat route. There is no changelog. I didn't run the command.", traceScriptTick),
	},
}

type traceChatFrame struct {
	elapsed, toolsStart time.Duration
	busy, submitted     bool
	asking              bool
	answer              string
}

func (script traceChatScript) frame(turn *traceCreateChatTurn, now time.Time) traceChatFrame {
	elapsed := max(0, now.Sub(turn.started))
	toolsStart := traceChatSubmitDelay + script.reasoning.duration()
	frame := traceChatFrame{elapsed: elapsed, toolsStart: toolsStart, submitted: elapsed < traceChatSubmitDelay}
	toolsEnd := toolsStart
	for _, tool := range script.tools {
		toolsEnd += tool.duration
	}
	if elapsed < toolsEnd {
		frame.busy = true
		return frame
	}
	answer, delay := script.answer, elapsed-toolsEnd
	if script.approval {
		switch turn.decision {
		case traceChatWaiting:
			frame.asking = true
			return frame
		case traceChatApproved:
			answer = script.approved
		case traceChatDenied:
			answer = script.denied
		}
		delay = max(0, now.Sub(turn.respondedAt))
	}
	frame.busy, frame.answer = delay < answer.duration(), answer.at(delay)
	return frame
}

func traceCreateChat(c *ui.Context, draft *traceCompositionDraft) {
	chat := &draft.chat
	now := c.Now()
	busy := false
	for i := range chat.sent {
		script, turn := traceCreateChatScripts[i], &chat.turns[i]
		frame := script.frame(turn, now)
		busy = busy || frame.busy
		ui.Column(c.Key(i)).FillWidth().MinWidth(0).Gap(24).Children(func() {
			codeRecipeQuestion(c, script.question)
			if frame.submitted {
				traceRecipeRow{title: "Thinking", icon: outlined.Psychology(), status: conversation.Running}.line(c)
				return
			}
			traceCreateChatAnswer(c, draft, turn, script, frame)
		})
	}
	if busy {
		c.After(traceScriptTick)
	}
	label := "Send message"
	if chat.sent == len(chat.turns) {
		label = "Reset"
	}
	ui.Column(c.Key("send")).Grow(1).Justify(ui.End).AlignItems(ui.Start).Children(func() {
		if control.Button(c, tr(c, label), control.ButtonProps{Size: control.Small, Variant: control.Outline, Disabled: busy}).Clicked() {
			if chat.sent == len(chat.turns) {
				*chat = traceCreateChatState{}
				clear(draft.disclosures)
			} else {
				chat.turns[chat.sent].started = now
				chat.sent++
			}
			c.Invalidate()
		}
	})
}

func traceCreateChatAnswer(c *ui.Context, draft *traceCompositionDraft, turn *traceCreateChatTurn, script traceChatScript, frame traceChatFrame) {
	conversation.MessageWith(c, conversation.MessageProps{Key: "answer"}, conversation.MessageSlots{Content: func(child *ui.Context) {
		ui.Column(child).FillWidth().MinWidth(0).Gap(12).Children(func() {
			conversation.TraceGroup(child.Key("activity"), func(inner *ui.Context) {
				running := frame.elapsed < frame.toolsStart
				row := traceRecipeRow{title: "Thought", icon: outlined.Psychology()}
				if running {
					row.title, row.status = "Thinking", conversation.Running
				}
				turn.reasoning.view(inner, row, strings.TrimSpace(script.reasoning.at(frame.elapsed-traceChatSubmitDelay)), running, false)
				start := frame.toolsStart
				for _, tool := range script.tools {
					if frame.elapsed < start {
						break
					}
					traceCreateChatTool(inner, draft, tool, frame.elapsed < start+tool.duration)
					start += tool.duration
				}
				switch turn.decision {
				case traceChatApproved:
					traceCreateCommand(inner, draft, "Ran node --version", "node --version output", "v24.18.0", conversation.Complete, false)
				case traceChatDenied:
					traceRecipeRow{title: "Denied node --version", icon: outlined.Terminal()}.line(inner.Key("denied"))
				}
			})
			if frame.asking {
				traceCreateChatApproval(child.Key("approval"), turn)
			}
			if frame.answer != "" {
				ui.Text(child.Key("text"), frame.answer).LineHeight(1.625)
			}
			if !frame.busy && len(script.sources) > 0 {
				traceRecipeRow{title: "Used 2 sources", icon: outlined.Link()}.collapse(child.Key("sources"), draft.disclosure("voyager-sources", false), false, func(inner *ui.Context) {
					traceRecipeExternalLinks(inner, script.sources)
				})
			}
		})
	}})
}

type traceChatToolKey struct {
	tool    string
	running bool
}

func traceCreateChatTool(c *ui.Context, draft *traceCompositionDraft, tool traceChatTool, running bool) {
	ctx := c.Key(traceChatToolKey{tool.running, running})
	row := traceRecipeRow{title: tool.done, icon: tool.icon}
	switch {
	case running:
		row.title, row.status = tool.running, conversation.Running
		row.line(ctx)
	case tool.file != "":
		ui.Column(ctx).FillWidth().MinWidth(0).Children(func() {
			traceCreateChatFile(c, draft, row, tool.file, tool.output)
		})
	case tool.error != "":
		row.title, row.status = tool.failed, conversation.Error
		row.collapse(ctx, draft.disclosure(tool.running, false), false, func(inner *ui.Context) {
			traceRecipeOutput(inner, row.title+" output", tool.error, true)
		})
	case len(tool.links) > 0:
		row.collapse(ctx, draft.disclosure(tool.running, false), false, func(inner *ui.Context) {
			traceRecipeExternalLinks(inner, tool.links)
		})
	default:
		row.collapse(ctx, draft.disclosure(tool.running, false), false, func(inner *ui.Context) {
			ui.Column(inner).FillWidth().MinWidth(0).Gap(8).Children(func() {
				codeRecipeBlock(inner, display.CodeBlockProps{Title: "Input", Label: row.title + " input", Code: tool.input, Wrap: true, MaxHeight: 232,
					ScrollFade: display.CodeBlockScrollFadeVertical, Size: display.CodeBlockSmall, HideCopy: true})
				codeRecipeBlock(inner, display.CodeBlockProps{Title: "Output", Label: row.title + " output", Code: tool.output, Wrap: true, MaxHeight: 232,
					ScrollFade: display.CodeBlockScrollFadeVertical, Size: display.CodeBlockSmall, HideCopy: true})
			})
		})
	}
}

func traceCreateChatApproval(c *ui.Context, turn *traceCreateChatTurn) {
	title := "Run node --version?"
	description := tr(c, "Use the sample result for this command.")
	display.Item(c, display.ItemProps{
		Label: title, Description: description,
		Variant: display.ItemOutline, Size: display.ItemSmall,
		Media: &display.ItemMediaProps{Variant: display.ItemMediaIcon, Icon: outlined.Terminal(), Decorative: true},
		Content: func(child *ui.Context) {
			ui.Row(child).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
				ui.Column(child).Basis(176).Grow(1).MinWidth(0).Gap(4).Children(func() {
					display.ItemTitle(child, title).MaxLines(0)
					display.ItemDescription(child, description).MaxLines(0)
				})
				display.ItemActions(child, func(actions *ui.Context) {
					if control.Button(actions.Key("deny"), tr(actions, "Deny"), control.ButtonProps{Size: control.Small, Variant: control.Outline}).Clicked() {
						turn.decision, turn.respondedAt = traceChatDenied, actions.Now()
						actions.Invalidate()
					}
					if control.Button(actions.Key("approve"), tr(actions, "Approve"), control.ButtonProps{Size: control.Small}).Clicked() {
						turn.decision, turn.respondedAt = traceChatApproved, actions.Now()
						actions.Invalidate()
					}
				})
			})
		},
	})
}

func traceCreateChatFile(c *ui.Context, draft *traceCompositionDraft, row traceRecipeRow, name, source string) {
	open := draft.modal(name)
	var trigger ui.Handle
	row.trigger(c, open, &trigger)
	overlay.Sheet(c, open, overlay.SheetProps{Title: name, Description: fmt.Sprintf("%d lines", strings.Count(source, "\n")+1),
		Side: overlay.Right, ReturnFocus: &trigger}, func() {
		codeRecipeBlock(c, display.CodeBlockProps{Label: name + " contents", Code: source, Wrap: true, HideCopy: true})
	})
}
