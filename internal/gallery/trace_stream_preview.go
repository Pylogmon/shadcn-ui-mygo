package gallery

import (
	"regexp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

const traceScriptTick = 20 * time.Millisecond

var traceScriptDelta = regexp.MustCompile(`\S+\s*`)

type traceScriptText struct {
	deltas []string
	delay  time.Duration
}

func newTraceScriptText(text string, delay time.Duration) traceScriptText {
	deltas := traceScriptDelta.FindAllString(text, -1)
	if len(deltas) == 0 && text != "" {
		deltas = []string{text}
	}
	return traceScriptText{deltas: deltas, delay: delay}
}

func (t traceScriptText) duration() time.Duration {
	return time.Duration(len(t.deltas)) * t.delay
}

func (t traceScriptText) at(elapsed time.Duration) string {
	if len(t.deltas) == 0 || elapsed < t.delay {
		return ""
	}
	return strings.Join(t.deltas[:min(len(t.deltas), int(elapsed/t.delay))], "")
}

type traceScriptCommand struct {
	command, output string
	duration        time.Duration
	failed          bool
}

type traceGuideScript struct {
	question, thoughtTitle string
	reasoning, answer      traceScriptText
	commands               []traceScriptCommand
	sources                []traceRecipeLink
	beforeAnswer           time.Duration
	replay, useStatusIcons bool
}

var traceGuideScripts = map[string]traceGuideScript{
	"demo": {
		question: "Why does pnpm install fail in CI?", thoughtTitle: "Thought for 5s",
		reasoning: newTraceScriptText("CI installs with a frozen lockfile, so the install stops when package.json and pnpm-lock.yaml disagree. I should check what the last commit changed, then reproduce the install.", 40*time.Millisecond),
		commands: []traceScriptCommand{
			{"pnpm --version", "10.18.0", 700 * time.Millisecond, false},
			{"git diff --stat HEAD~1 -- package.json pnpm-lock.yaml", " package.json | 2 +-\n 1 file changed, 1 insertion(+), 1 deletion(-)", 900 * time.Millisecond, false},
			{"pnpm install --frozen-lockfile", `ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with "frozen-lockfile" because pnpm-lock.yaml is not up to date with package.json`, 1200 * time.Millisecond, true},
		},
		sources: []traceRecipeLink{
			{"pnpm install | pnpm.io", "https://pnpm.io/cli/install#--frozen-lockfile"},
			{"Continuous Integration | pnpm.io", "https://pnpm.io/continuous-integration"},
		},
		beforeAnswer: time.Second, replay: true, useStatusIcons: true,
		answer: newTraceScriptText("The last commit bumped a version in package.json without updating pnpm-lock.yaml, so the frozen install fails. Run pnpm install locally and commit the lockfile.", traceScriptTick),
	},
	"thinking": {
		question: "Why is the checkout deploy so slow?", thoughtTitle: "Thought",
		reasoning:    newTraceScriptText("The build log shows install and compile finish in under a minute. Image optimization takes almost four, and it reruns on every deploy because the cache key includes the commit hash.", 60*time.Millisecond),
		beforeAnswer: 400 * time.Millisecond,
		answer:       newTraceScriptText("Image optimization is the bottleneck. Key its cache on the lockfile and the image directory instead of the commit hash.", traceScriptTick),
	},
	"tool-calls": {
		question: "Which package managers are installed?",
		commands: []traceScriptCommand{
			{"node --version", "v24.18.0", 900 * time.Millisecond, false},
			{"npm --version", "11.6.2", 900 * time.Millisecond, false},
			{"pnpm --version", "command not found: pnpm", 900 * time.Millisecond, true},
		},
		answer: newTraceScriptText("Node 24 and npm 11 are installed. pnpm is not.", traceScriptTick),
	},
}

func (p *traceCompositionPreviewState) script(draft *traceCompositionDraft) {
	timedPreview(func(schedule func(time.Duration)) {
		c := ui.Current()
		script := traceGuideScripts[signalField(&p.recipe).Peek()]
		toolsStart := script.reasoning.duration()
		sourcesStart := toolsStart
		for _, command := range script.commands {
			sourcesStart += command.duration
		}
		answerStart := sourcesStart + script.beforeAnswer
		end := answerStart + script.answer.duration()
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
			codeRecipeQuestion(script.question)
			conversation.MessageWith(conversation.MessageProps{Key: "trace-answer"}, conversation.MessageSlots{Content: func() {
				conversation.TraceGroup(func() {
					if len(script.reasoning.deltas) > 0 {
						traceScriptReasoning(draft, script, elapsed)
					}
					start := toolsStart
					for i, command := range script.commands {
						if elapsed < start {
							break
						}
						traceScriptTool(draft, script, i, command, elapsed < start+command.duration)
						start += command.duration
					}
					if len(script.sources) > 0 && elapsed >= sourcesStart {
						row := traceRecipeRow{title: "Used 2 sources", icon: outlined.Public()}
						if elapsed < answerStart+traceScriptTick {
							row.title, row.status, row.spin = "Using 2 sources", conversation.Running, true
						}
						row.collapse(draft.disclosure("sources", false), false, func() {
							traceRecipeExternalLinks(script.sources)
						})
					}
				})
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if text := script.answer.at(elapsed - answerStart); text != "" {
					ui.Text(text)
				}
			}})
		}
		if busy {
			return
		}
		button := "Send message"
		if script.replay {
			button = "Replay"
		} else if draft.sent {
			button = "Reset"
		}
		control.Button(tr(button), control.ButtonProps{Size: control.Small, Variant: control.Outline}).Style(s.AlignSelf(s.Start)).OnClick(func() {
			clear(draft.disclosures)
			draft.reasoning = traceReasoningDisclosure{}
			if button == "Reset" {
				draft.sent = false
			} else {
				draft.sent, draft.started = true, c.Now()
			}
			schedule(0)
		})
	})
}

func traceScriptReasoning(draft *traceCompositionDraft, script traceGuideScript, elapsed time.Duration) {
	running := elapsed < script.reasoning.duration()
	row := traceRecipeRow{title: script.thoughtTitle, icon: outlined.Psychology()}
	if script.useStatusIcons {
		row.icon, row.spin = outlined.CheckCircle(), running
	}
	if running {
		row.title, row.status = "Thinking", conversation.Running
	}
	draft.reasoning.view(row, script.reasoning.at(elapsed), running, false)
}

type traceReasoningDisclosure struct {
	overridden, open bool
}

func (d *traceReasoningDisclosure) view(row traceRecipeRow, text string, running, alwaysCollapsible bool) {

	if text == "" && !alwaysCollapsible {
		row.line()
		return
	}
	initiallyOpen := running && text != ""
	if d.overridden {
		initiallyOpen = d.open
	}
	open := ui.NewSignal(initiallyOpen)
	conversation.TraceCollapsible(open, conversation.TraceCollapsibleProps{
		Label: row.title, Status: row.status, Trigger: row.content,
		Content:      func() { ui.Text(text) },
		OnOpenChange: func(on bool) { d.open, d.overridden = on, true },
	}).Key("detail")
}

type traceScriptToolKey struct {
	command string
	running bool
}

func traceScriptTool(draft *traceCompositionDraft, script traceGuideScript, index int, command traceScriptCommand, running bool) {
	row := traceRecipeRow{icon: outlined.Terminal(), title: "Running " + command.command}

	if running {
		row.status, row.spin = conversation.Running, script.useStatusIcons
		row.line()
		return
	}
	if command.failed {
		row.status, row.title = conversation.Error, "Failed to run "+command.command
	} else {
		row.title = "Ran " + command.command
	}
	if script.useStatusIcons {
		row.icon = outlined.CheckCircle()
		if command.failed {
			row.icon = outlined.Error()
		}
	}
	row.collapse(draft.disclosure(command.command, script.replay && index == 1), false, func() {
		traceRecipeOutput(command.command+" output", command.output, script.useStatusIcons && command.failed)
	})
}
