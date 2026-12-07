package gallery

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const questionnaireSourceKey = "source-questionnaire"

var questionnaireSourceOptions = []control.Option{
	{Value: "demo", Label: "Questionnaire demo (docs)"},
	{Value: "usage", Label: "Questionnaire usage (docs)"},
	{Value: "multiple", Label: "Questionnaire Multiple Selection (docs)"},
	{Value: "freeform", Label: "Questionnaire Freeform Answer (docs)"},
	{Value: "skip", Label: "Questionnaire Explicit Skip (docs)"},
	{Value: "shortcuts", Label: "Questionnaire Shortcuts (docs)"},
	{Value: "validation", Label: "Questionnaire Custom Validation (docs)"},
	{Value: "controlled", Label: "Questionnaire Controlled (docs)"},
	{Value: "resume", Label: "Questionnaire Resume (docs)"},
	{Value: "conditional", Label: "Questionnaire Conditional Items (docs)"},
	{Value: "navigation-state", Label: "Questionnaire Navigation State (docs)"},
	{Value: "progress", Label: "Questionnaire Custom Progress (docs)"},
	{Value: "animated", Label: "Questionnaire Animated Items (docs)"},
	{Value: "card", Label: "Questionnaire Card (docs)"},
	{Value: "dialog", Label: "Questionnaire Dialog (docs)"},
	{Value: "create-standalone", Label: "Questionnaire Standalone (Create)"},
	{Value: "create-card", Label: "Questionnaire Card (Create)"},
	{Value: "create-dialog", Label: "Questionnaire Dialog (Create)"},
	{Value: "create-no-description", Label: "Questionnaire No Description (Create)"},
	{Value: "create-disabled", Label: "Questionnaire Disabled Choice (Create)"},
}

type questionnaireSourceProgress uint8

const (
	questionnaireProgressNone questionnaireSourceProgress = iota
	questionnaireProgressStandard
	questionnaireProgressSegments
	questionnaireProgressCompact
	questionnaireProgressDialog
)

type questionnaireToastField struct {
	label, id, empty string
}

type questionnaireSourceRecipe struct {
	questions      []conversation.Question
	submit, toast  string
	fields         []questionnaireToastField
	shortcuts      conversation.QuestionnaireShortcutMode
	progress       questionnaireSourceProgress
	card           bool
	trigger        string
	skip, previous bool
}

var questionnairePlanFields = []questionnaireToastField{
	{label: "Direction", id: "direction"},
	{label: "Progress signals", id: "signals"},
	{label: "Timing", id: "timing"},
}

var questionnaireSourceRecipes = map[string]questionnaireSourceRecipe{
	"demo": {
		questions: questionnaireDemoQuestions, submit: "Save plan", toast: "Agent plan saved", fields: questionnairePlanFields,
		shortcuts: conversation.QuestionnaireLetters, progress: questionnaireProgressStandard, previous: true, skip: true,
	},
	"usage": {
		questions: questionnaireUsageQuestions, progress: questionnaireProgressStandard, previous: true, skip: true,
	},
	"multiple": {
		questions: questionnaireMultipleQuestions, submit: "Share context", toast: "Context selected",
		fields: []questionnaireToastField{{label: "Context", id: "context"}}, shortcuts: conversation.QuestionnaireLetters,
	},
	"freeform": {
		questions: questionnaireFreeformQuestions, submit: "Use this approach", toast: "Approach selected",
		fields: []questionnaireToastField{{label: "Approach", id: "approach"}}, shortcuts: conversation.QuestionnaireLetters,
	},
	"skip": {
		questions: questionnaireSkipQuestions, submit: "Submit brief", toast: "Agent brief submitted",
		fields:   []questionnaireToastField{{label: "Task", id: "task"}, {label: "Constraints", id: "constraints"}, {label: "Review", id: "review"}},
		progress: questionnaireProgressStandard, previous: true, skip: true,
	},
	"shortcuts": {
		questions: questionnaireShortcutQuestions, submit: "Confirm action", toast: "Next action selected",
		fields: []questionnaireToastField{{label: "Action", id: "action"}},
	},
	"validation": {
		submit: "Validate answers", toast: "Agent response configured",
		fields:   []questionnaireToastField{{label: "Detail", id: "detail"}, {label: "Audience", id: "audience"}},
		progress: questionnaireProgressCompact, previous: true, card: true,
	},
	"controlled": {
		questions: questionnaireControlledQuestions, submit: "Save workflow", toast: "Agent workflow configured",
		fields:   []questionnaireToastField{{label: "Scope", id: "scope"}, {label: "Verification", id: "checks"}, {label: "Output", id: "output"}},
		progress: questionnaireProgressStandard, previous: true,
	},
	"resume": {
		questions: resumeRecipeQuestions(), submit: "Update draft", toast: "Draft updated",
		fields:   []questionnaireToastField{{label: "Migration", id: "change"}, {label: "Verification", id: "verification"}, {label: "Notes", id: "notes"}},
		progress: questionnaireProgressStandard, previous: true,
	},
	"conditional": {
		submit: "Save execution plan", toast: "Execution plan saved",
		fields:   []questionnaireToastField{{label: "Runtime", id: "runtime"}, {label: "Environment", id: "environment", empty: "Not applicable"}, {label: "Approval", id: "approval"}},
		progress: questionnaireProgressStandard, previous: true,
	},
	"navigation-state": {
		questions: questionnaireNavigationQuestions, submit: "Save permissions", toast: "Permissions saved",
		fields:   []questionnaireToastField{{label: "Permission", id: "permission"}, {label: "Verification", id: "verification"}},
		progress: questionnaireProgressStandard, previous: true,
	},
	"progress": {
		questions: questionnaireProgressQuestions, submit: "Finish plan", toast: "Pull request plan ready",
		fields:   []questionnaireToastField{{label: "Scope", id: "scope"}, {label: "Commits", id: "strategy"}, {label: "Tests", id: "tests"}, {label: "Delivery", id: "delivery"}},
		progress: questionnaireProgressSegments, previous: true,
	},
	"animated": {
		questions: questionnaireAnimatedQuestions, submit: "Save workflow", toast: "Agent workflow saved",
		fields:   []questionnaireToastField{{label: "Task", id: "task"}, {label: "Review", id: "review"}, {label: "Delivery", id: "delivery"}},
		progress: questionnaireProgressStandard, previous: true,
	},
	"card": {
		questions: questionnaireCardQuestions, submit: "Create task", toast: "Agent task created",
		fields:    []questionnaireToastField{{label: "Task", id: "task"}, {label: "Handoff", id: "output"}},
		shortcuts: conversation.QuestionnaireNumbers, progress: questionnaireProgressStandard, previous: true, card: true,
	},
	"dialog": {
		questions: questionnaireDialogQuestions, submit: "Send answer", toast: "Clarification sent",
		fields:   []questionnaireToastField{{label: "Scope", id: "scope"}, {label: "Verification", id: "tests"}},
		progress: questionnaireProgressStandard, previous: true, trigger: "Open clarification",
	},
	"create-standalone": {
		questions: questionnaireCreateQuestions, submit: "Save answers", toast: "Questionnaire submitted", fields: questionnairePlanFields,
		progress: questionnaireProgressStandard, shortcuts: conversation.QuestionnaireLetters, previous: true, skip: true,
	},
	"create-card": {
		questions: questionnaireCreateQuestions, submit: "Save answers", toast: "Questionnaire submitted", fields: questionnairePlanFields,
		progress: questionnaireProgressStandard, shortcuts: conversation.QuestionnaireNumbers, previous: true, skip: true, card: true,
	},
	"create-dialog": {
		questions: questionnaireCreateQuestions, submit: "Save answers", toast: "Questionnaire submitted", fields: questionnairePlanFields,
		progress: questionnaireProgressDialog, previous: true, skip: true, trigger: "Open questionnaire",
	},
	"create-no-description": {
		questions: questionnaireNoDescriptionQuestions, submit: "Save answers", toast: "Questionnaire submitted", fields: questionnairePlanFields,
		progress: questionnaireProgressStandard, shortcuts: conversation.QuestionnaireLetters, previous: true, skip: true,
	},
	"create-disabled": {
		questions: questionnaireDisabledQuestions, submit: "Save answers", toast: "Questionnaire submitted", fields: questionnairePlanFields,
		previous: true, skip: true,
	},
}

type questionnaireCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*questionnaireSourceDraft
}

type questionnaireSourceDraft struct {
	state        conversation.QuestionnaireState
	item         *ui.Signal[string]
	shortcut     *ui.Signal[string]
	cloud        *ui.Signal[bool]
	open         *ui.Signal[bool]
	opener       ui.Element
	animatedItem string
}

type questionnaireSourceDialogMount struct{ open *ui.Signal[bool] }

func (m *questionnaireSourceDialogMount) Close() error {
	m.open.Set(false)
	return nil
}

func (p *questionnaireCompositionPreviewState) view(host *desktop.Host, native bool, queue *overlay.ToasterState) {
	p.sourceRecipePicker.view(host, native, questionnaireSourceKey, "Questionnaire compositions", "Questionnaire source configuration", "", questionnaireSourceOptions, func() {
		if p.drafts == nil {
			p.drafts = make(map[string]*questionnaireSourceDraft)
		}
		draft := p.drafts[signalField(&p.recipe).Peek()]
		if draft == nil {
			draft = &questionnaireSourceDraft{shortcut: ui.NewSignal("letters")}
			p.drafts[p.recipe.Peek()] = draft
		}
		spec := questionnaireSourceRecipes[signalField(&p.recipe).Peek()]
		width := float32(448)
		if strings.HasPrefix(signalField(&p.recipe).Peek(), "create-") {
			width = 512
		}
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(width), s.MinWidth(0), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
			draft.render(signalField(&p.recipe).Peek(), spec, queue)
		})
	})
}

func (d *questionnaireSourceDraft) render(key string, spec questionnaireSourceRecipe, queue *overlay.ToasterState) {
	switch key {
	case "conditional":
		spec.questions = conditionalRecipeQuestions(signalField(&d.cloud))
	case "validation":
		spec.questions = validationRecipeQuestions()
		spec.questions[1].Required = true
	case "shortcuts":
		control.NativeSelect(signalField(&d.shortcut), control.SelectProps{Label: "Shortcut style", Options: []control.Option{
			{Value: "none", Label: "No shortcuts"}, {Value: "letters", Label: "Letters"}, {Value: "numbers", Label: "Numbers"},
		}}).Style(s.AlignSelf(s.End), s.MaxWidth(s.Percent(100)))
	}
	if len(spec.questions) == 0 {
		return
	}
	if d.item == nil {
		d.item = ui.NewSignal(spec.questions[0].ID)
	}
	if key == "controlled" {
		labels := map[string]string{"scope": "Change scope", "checks": "Verification", "output": "Final output"}
		label := func() string { return "Current checkpoint: " + labels[d.item.Get()] }
		ui.Text(label).Role(ui.RoleStatus).Label(label).Style(s.AlignSelf(s.End), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
	}
	if spec.trigger == "" {
		d.form(key, spec, queue)
		return
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
	owner := new(func() questionnaireSourceDialogMount {
		return questionnaireSourceDialogMount{open: signalField(&d.open)}
	}())
	ui.OnCleanup(func() { owner.Close() })
	root.Children(func() {
		control.Button(spec.trigger, control.ButtonProps{Variant: control.Outline}).Ref(&d.opener).OnClick(func() {
			d.state = conversation.QuestionnaireState{}
			d.item.Set(spec.questions[0].ID)
			signalField(&d.open).Set(true)
		})
	})
	question := spec.questions[min(max(0, d.state.Index), len(spec.questions)-1)]
	title, description := question.Title, question.Description
	if key == "create-dialog" {
		title, description = "Plan an agent interface", "Answer three questions to shape the next prototype."
	}
	overlay.Dialog(signalField(&d.open), overlay.DialogProps{
		Title: title, Description: description, HideHeader: true, ReturnFocus: &d.opener,
		ConfigurePanel: func(panel ui.Element) {
			if key == "dialog" {
				panel.Label(func() string {
					for _, question := range spec.questions {
						if question.ID == d.item.Get() {
							return question.Title
						}
					}
					return title
				})
			}
		},
	}, func() { d.form(key, spec, queue) })
}

func (d *questionnaireSourceDraft) form(key string, spec questionnaireSourceRecipe, queue *overlay.ToasterState) {

	props := conversation.QuestionnaireProps{Questions: spec.questions, Shortcuts: spec.shortcuts}
	if key == "controlled" || key == "validation" || key == "navigation-state" || key == "dialog" {
		props.Item = signalField(&d.item)
		props.OnItemChange = func(id string) { signalField(&d.item).Set(id) }
	}
	if key == "conditional" {
		props.OnAnswerChange = func(id string, answer conversation.Answer) {
			if id == "runtime" {
				d.cloud.Set(slices.Contains(answer.Values, "cloud"))
			}
		}
	}
	if key == "shortcuts" {
		props.ShortcutsSource = func() conversation.QuestionnaireShortcutMode {
			return conversation.QuestionnaireShortcutMode(d.shortcut.Get())
		}
	}
	if key == "resume" {
		props.DefaultItem = "verification"
		props.OnReset = func(*conversation.QuestionnaireResetEvent) {
			if queue != nil {
				queue.Show(ui.Toast{Title: "Saved answers restored"}, toastSourceOptions(false))
			}
		}
	}
	if key == "validation" {
		props.ValidateAll = func(result map[string]conversation.Answer) map[string]string {
			if slices.Contains(result["detail"].Values, "summary") && slices.Contains(result["audience"].Values, "public") {
				return map[string]string{"detail": "Public answers need enough context. Choose a complete answer."}
			}
			return nil
		}
	}
	props.OnSubmit = func(result map[string]conversation.Answer) {
		if key == "dialog" {
			signalField(&d.open).Set(false)
		}
		if queue == nil || spec.toast == "" {
			return
		}
		answers := d.state.FormValues(spec.questions)
		lines := make([]string, 0, len(spec.fields)+1)
		for _, field := range spec.fields {
			value := strings.Join(answers[field.id], ", ")
			if key == "skip" && field.id == "constraints" && result[field.id].Skipped {
				value = "Skipped"
			}
			if value == "" {
				value = field.empty
				if value == "" {
					value = "None"
				}
			}
			lines = append(lines, field.label+": "+value)
		}
		if key == "shortcuts" {
			lines = append(lines, "Shortcuts: "+signalField(&d.shortcut).Get())
		}
		queue.Show(ui.Toast{Title: spec.toast, Description: strings.Join(lines, " · ")}, toastSourceOptions(false))
	}
	draw := func() {
		conversation.QuestionnaireWith(&d.state, props, func(parts *conversation.QuestionnaireParts) {
			if !spec.card && key != "dialog" {
				questionnaireSourceProgressView(parts, spec.progress)
			}
			for _, question := range spec.questions {
				parts.Item(question.ID, func(item *conversation.QuestionnaireItemParts) {
					d.question(key, spec, parts, item, question)
				})
			}
			d.actions(key, spec, parts)
		})
	}
	if spec.card {
		display.Card(draw).Style(s.MinWidth(0))
	} else {
		draw()
	}
}

func (d *questionnaireSourceDraft) question(key string, spec questionnaireSourceRecipe, p *conversation.QuestionnaireParts, item *conversation.QuestionnaireItemParts, question conversation.Question) {
	if spec.card {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Start)).Children(func() {
			item.Header(func() { questionnaireSourcePrompt(item, question, false) }).Style(s.Basis(0), s.Grow(1))
			questionnaireSourceProgressView(p, spec.progress)
		})
	} else {
		if key == "dialog" {
			questionnaireSourceProgressView(p, spec.progress)
		}
		item.Header(func() { questionnaireSourcePrompt(item, question, key == "dialog") })
	}
	item.Choices(func() {
		for _, choice := range question.Choices {
			item.Choice(choice.Value)
		}
		if question.Freeform {
			item.Input()
		}
	})
	if key != "skip" || question.ID != "constraints" {
		item.Error()
	}
	if key == "animated" {
		d.animate(item)
	}
}

func questionnaireSourcePrompt(item *conversation.QuestionnaireItemParts, question conversation.Question, dialog bool) {
	title := item.Title(question.Title)
	if dialog {
		title.Role(ui.RoleHeading).Level(2).Style(s.PaddingEnd(20))
	}
	if question.Description != "" {
		item.Description(question.Description)
	}
}

func questionnaireSourceProgressView(p *conversation.QuestionnaireParts, mode questionnaireSourceProgress) {
	switch mode {
	case questionnaireProgressStandard:
		p.Progress()
	case questionnaireProgressDialog, questionnaireProgressCompact:
		p.Progress(conversation.QuestionnaireProgressProps{Content: func(state conversation.QuestionnaireSnapshot) {
			if mode == questionnaireProgressCompact {
				ui.Textf("%d / %d", state.Current, state.Total).Style(s.SingleLine(true))
				return
			}
			ui.Textf("QUESTION %d OF %d", state.Current, state.Total).Style(s.FontWeight(600), s.TextColor(theme.TokensOf().Foreground))
		}}).Style(s.MinWidth(0))
	case questionnaireProgressSegments:
		p.Progress(conversation.QuestionnaireProgressProps{Content: func(state conversation.QuestionnaireSnapshot) {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
				t := theme.TokensOf()
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).AccessHidden(true).Children(func() {
					for index := range state.Total {
						color := t.Muted
						if index < state.Current {
							color = t.Primary
						}
						ui.Box().Key(index).Style(s.Basis(0), s.Grow(1), s.Height(6), s.Radius(999), s.Background(color))
					}
				})
				ui.Textf("Checkpoint %d of %d", state.Current, state.Total)
			})
		}}).Style(s.Width(s.Fill))
	}
}

func (d *questionnaireSourceDraft) actions(key string, spec questionnaireSourceRecipe, p *conversation.QuestionnaireParts) {
	size := ui.Current().Size()
	stacked := func() bool {
		width := size.Get().Width
		return key == "dialog" && width < 640 || key == "resume" && (width < 330 || width < 360 && p.State().Last)
	}
	p.Actions(func() {
		var side ui.Element
		if key == "dialog" {
			side = control.Button("Cancel", control.ButtonProps{Variant: control.Outline}).Style(s.JustifySelf(s.Start))
			side.OnClick(func() {
				signalField(&d.open).Set(false)
			})
		} else if key == "resume" {
			side = p.Reset(conversation.QuestionnaireActionProps{Label: "Reset changes"})
		}
		if side.Valid() {
			side.Style(s.ColumnStart(1), s.RowStart(1), s.When(stacked, s.ColumnSpan(3), s.RowStart(2), s.Width(s.Fill)))
			if key == "dialog" {
				side.Style(s.When(stacked, s.MinHeight(44)))
			}
		}
		if spec.previous {
			previous := p.Previous()
			if side.Valid() {
				previous.Style(s.When(func() bool { return !stacked() }, s.ColumnStart(2)))
			}
		}
		if spec.skip {
			p.Skip()
		}
		next := conversation.QuestionnaireActionProps{}
		submit := conversation.QuestionnaireActionProps{Label: spec.submit}
		if key == "navigation-state" {
			secondary := control.Secondary
			next.Variant = &secondary
			next.DisabledSource = func() bool { return p.State().Status == conversation.QuestionnaireUnanswered }
			submit.DisabledSource = next.DisabledSource
		}
		p.Next(next)
		p.Submit(submit)
	})
}

var questionnaireEntranceEase = ui.CubicBezier(.25, .1, .25, 1)

func (d *questionnaireSourceDraft) animate(item *conversation.QuestionnaireItemParts) {
	if motion.Reduced() {
		return
	}
	progress := ui.NewAnimated(0, ui.Animation{Duration: 300 * time.Millisecond, Ease: questionnaireEntranceEase})
	item.Root.Style(s.Opacity(progress.Get), s.Y(func() float32 { return 8 * (1 - progress.Get()) }))
	ui.Watch(item.Active, func(active, _ bool) {
		if active {
			d.animatedItem = item.Question.ID
			progress.Jump(0)
			progress.Set(1)
		}
	})
}
