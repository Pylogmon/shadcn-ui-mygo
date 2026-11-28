package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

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
	state         conversation.QuestionnaireState
	item          string
	shortcut      string
	open          bool
	opener        ui.Handle
	animatedItem  string
	animatedStart time.Time
}

type questionnaireSourceDialogMount struct{ open *bool }

func (m *questionnaireSourceDialogMount) Close() error {
	*m.open = false
	return nil
}

func (p *questionnaireCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool, queue *overlay.ToasterState) {
	p.sourceRecipePicker.view(c, host, native, questionnaireSourceKey, "Questionnaire compositions", "Questionnaire source configuration", "", questionnaireSourceOptions, func(child *ui.Context) {
		if p.drafts == nil {
			p.drafts = make(map[string]*questionnaireSourceDraft)
		}
		draft := p.drafts[p.recipe]
		if draft == nil {
			draft = &questionnaireSourceDraft{shortcut: "letters"}
			p.drafts[p.recipe] = draft
		}
		spec := questionnaireSourceRecipes[p.recipe]
		width := float32(448)
		if strings.HasPrefix(p.recipe, "create-") {
			width = 512
		}
		ui.Column(child).FillWidth().MaxWidth(width).MinWidth(0).AlignSelf(ui.Center).Gap(16).Children(func() {
			draft.render(child, p.recipe, spec, queue)
		})
	})
}

func (d *questionnaireSourceDraft) render(c *ui.Context, key string, spec questionnaireSourceRecipe, queue *overlay.ToasterState) {
	switch key {
	case "conditional":
		spec.questions = conditionalRecipeQuestions(d.state.Answers)
	case "validation":
		spec.questions = validationRecipeQuestions()
		spec.questions[1].Required = true
	case "shortcuts":
		control.NativeSelect(c, &d.shortcut, control.SelectProps{Label: "Shortcut style", Options: []control.Option{
			{Value: "none", Label: "No shortcuts"}, {Value: "letters", Label: "Letters"}, {Value: "numbers", Label: "Numbers"},
		}}).AlignSelf(ui.End).MaxWidthPercent(100)
		if d.shortcut != "none" {
			spec.shortcuts = conversation.QuestionnaireShortcutMode(d.shortcut)
		}
	}
	if len(spec.questions) == 0 {
		return
	}
	if d.item == "" {
		d.item = spec.questions[0].ID
	}
	if key == "controlled" {
		label := map[string]string{"scope": "Change scope", "checks": "Verification", "output": "Final output"}[d.item]
		ui.Text(c, "Current checkpoint: "+label).Role(ui.RoleStatus).AlignSelf(ui.End).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
	}
	if spec.trigger == "" {
		d.form(c, key, spec, queue)
		return
	}
	root := ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center)
	ui.Local(root, questionnaireSourceDialogMount{}, func() questionnaireSourceDialogMount {
		return questionnaireSourceDialogMount{open: &d.open}
	})
	root.Children(func() {
		if control.Button(c, spec.trigger, control.ButtonProps{Variant: control.Outline}).Bind(&d.opener).Clicked() {
			d.state = conversation.QuestionnaireState{}
			d.open = true
		}
	})
	question := spec.questions[min(max(0, d.state.Index), len(spec.questions)-1)]
	title, description := question.Title, question.Description
	if key == "create-dialog" {
		title, description = "Plan an agent interface", "Answer three questions to shape the next prototype."
	}
	overlay.Dialog(c, &d.open, overlay.DialogProps{
		Title: title, Description: description, HideHeader: true, ReturnFocus: &d.opener,
	}, func() { d.form(c, key, spec, queue) })
}

func (d *questionnaireSourceDraft) form(c *ui.Context, key string, spec questionnaireSourceRecipe, queue *overlay.ToasterState) {
	props := conversation.QuestionnaireProps{Questions: spec.questions, Shortcuts: spec.shortcuts}
	if key == "controlled" || key == "validation" || key == "navigation-state" {
		props.Item = &d.item
		props.OnItemChange = func(id string) { d.item = id }
	}
	if key == "conditional" {
		props.OnAnswerChange = func(string, conversation.Answer) { c.Invalidate() }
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
			d.open = false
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
			lines = append(lines, "Shortcuts: "+d.shortcut)
		}
		queue.Show(ui.Toast{Title: spec.toast, Description: strings.Join(lines, " · ")}, toastSourceOptions(false))
	}
	draw := func() {
		conversation.QuestionnaireWith(c, &d.state, props, func(parts *conversation.QuestionnaireParts) {
			if !spec.card && key != "dialog" {
				questionnaireSourceProgressView(parts, spec.progress)
			}
			for _, question := range spec.questions {
				parts.Item(question.ID, func(item *conversation.QuestionnaireItemParts) {
					d.question(c, key, spec, parts, item, question)
				})
			}
			d.actions(c, key, spec, parts)
		})
	}
	if spec.card {
		display.Card(c, draw).MinWidth(0)
	} else {
		draw()
	}
}

func (d *questionnaireSourceDraft) question(c *ui.Context, key string, spec questionnaireSourceRecipe, p *conversation.QuestionnaireParts, item *conversation.QuestionnaireItemParts, question conversation.Question) {
	if spec.card {
		ui.Row(c).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Start).Children(func() {
			item.Header(func(child *ui.Context) { questionnaireSourcePrompt(item, question, false) }).Basis(0).Grow(1)
			questionnaireSourceProgressView(p, spec.progress)
		})
	} else {
		if key == "dialog" {
			questionnaireSourceProgressView(p, spec.progress)
		}
		item.Header(func(child *ui.Context) { questionnaireSourcePrompt(item, question, key == "dialog") })
	}
	item.Choices(func(*ui.Context) {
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
	if key == "animated" && item.Active {
		d.animate(c, item)
	}
}

func questionnaireSourcePrompt(item *conversation.QuestionnaireItemParts, question conversation.Question, dialog bool) {
	title := item.Title(question.Title)
	if dialog {
		title.Role(ui.RoleHeading).Level(2).PaddingEnd(20)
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
		p.Progress(conversation.QuestionnaireProgressProps{Content: func(c *ui.Context, state conversation.QuestionnaireSnapshot) {
			if mode == questionnaireProgressCompact {
				ui.Text(c, fmt.Sprintf("%d / %d", state.Current, state.Total)).SingleLine()
				return
			}
			ui.Text(c, fmt.Sprintf("QUESTION %d OF %d", state.Current, state.Total)).FontWeight(600).TextColor(theme.TokensOf(c).Foreground)
		}}).MinWidth(0)
	case questionnaireProgressSegments:
		p.Progress(conversation.QuestionnaireProgressProps{Content: func(c *ui.Context, state conversation.QuestionnaireSnapshot) {
			ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
				t := theme.TokensOf(c)
				ui.Row(c).FillWidth().Gap(6).AccessHidden(true).Children(func() {
					for index := range state.Total {
						color := t.Muted
						if index < state.Current {
							color = t.Primary
						}
						ui.Box(c.Key(index)).Basis(0).Grow(1).Height(6).Radius(999).Background(color)
					}
				})
				ui.Text(c, fmt.Sprintf("Checkpoint %d of %d", state.Current, state.Total))
			})
		}}).FillWidth()
	}
}

func (d *questionnaireSourceDraft) actions(c *ui.Context, key string, spec questionnaireSourceRecipe, p *conversation.QuestionnaireParts) {
	width, _ := c.Size()
	p.Actions(func(child *ui.Context) {
		var side ui.Element
		stacked := false
		if key == "dialog" {
			stacked = width < 640
			side = control.Button(child, "Cancel", control.ButtonProps{Variant: control.Outline}).JustifySelf(ui.Start)
			if side.Clicked() {
				d.open = false
				c.Invalidate()
			}
		} else if key == "resume" {
			stacked = width < 330 || p.State.Last && width < 360
			side = p.Reset(conversation.QuestionnaireActionProps{Label: "Reset changes"})
		}
		if side.Valid() {
			side.ColumnStart(1).RowStart(1)
			if stacked {
				side.ColumnSpan(3).RowStart(2).FillWidth()
				if key == "dialog" {
					side.MinHeight(44)
				}
			}
		}
		if spec.previous {
			previous := p.Previous()
			if side.Valid() && !stacked {
				previous.ColumnStart(2)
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
			next.Disabled = p.State.Status == conversation.QuestionnaireUnanswered
			submit.Disabled = next.Disabled
		}
		p.Next(next)
		p.Submit(submit)
	})
}

var questionnaireEntranceEase = ui.CubicBezier(.25, .1, .25, 1)

func (d *questionnaireSourceDraft) animate(c *ui.Context, item *conversation.QuestionnaireItemParts) {
	if item.Question.ID != d.animatedItem {
		d.animatedItem = item.Question.ID
		d.animatedStart = c.Now()
	}
	const duration = 300 * time.Millisecond
	elapsed := c.Now().Sub(d.animatedStart)
	if motion.Reduced(c) || elapsed >= duration {
		return
	}
	progress := questionnaireEntranceEase(float32(elapsed) / float32(duration))
	item.Root.Opacity(progress).Translate(0, 8*(1-progress))
	c.After(min(16*time.Millisecond, duration-elapsed))
}
