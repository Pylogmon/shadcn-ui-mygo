package gallery

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// The host retains this application state across pages. It owns three separate
// drafts; selecting a configuration does not reset the others or the existing
// workspace questionnaire. No build Context, Parts or Element is retained.
type questionnaireRecipesState struct {
	ready                           bool
	recipe                          *ui.Signal[string]
	conditional, resume, validation questionnaireRecipeDraft
}
type questionnaireRecipeDraft struct {
	state   conversation.QuestionnaireState
	item    *ui.Signal[string]
	result  map[string]conversation.Answer
	message *ui.Signal[string]
	cloud   *ui.Signal[bool]
}

func (p *questionnaireRecipesState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	signalField(&p.recipe).Set("conditional")
	signalField(&p.conditional.item).Set("runtime")
	signalField(&p.resume.item).Set("verification")
	signalField(&p.validation.item).Set("detail")
}
func (p *questionnaireRecipesState) view() {
	p.initialize()
	display.Card(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(20)).Children(func() {
			display.Typography(tr("Questionnaire workflows"), display.H3)
			ui.Text(tr("Try a conditional plan, restore a saved migration, or validate a response policy.")).Style(s.TextColor(theme.TokensOf().MutedForeground))
			control.Select(signalField(&p.recipe), control.SelectProps{Label: tr("Questionnaire configuration"), Options: localizedOptions([]control.Option{{Value: "conditional", Label: "Conditional execution plan"}, {Value: "resume", Label: "Resume saved migration"}, {Value: "validation", Label: "Validate response policy"}})}).Style(s.MaxWidth(360))
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(448), s.MinWidth(0)).Children(func() {
				ui.DynamicOn(p.recipe.Get, func(recipe string) {
					switch recipe {
					case "resume":
						p.resume.render("resume", resumeRecipeQuestions())
					case "validation":
						p.validation.render("validation", validationRecipeQuestions())
					default:
						p.conditional.render("conditional", conditionalRecipeQuestions(signalField(&p.conditional.cloud)))
					}
				})
			})
		})
	}).Role(ui.RoleGroup).Label(tr("Questionnaire workflow examples"))
}
func conditionalRecipeQuestions(cloud *ui.Signal[bool]) []conversation.Question {
	return []conversation.Question{
		{ID: "runtime", Title: "Where should the agent run?", Description: "Cloud runs add an environment question to this flow.", Required: true, DefaultAnswer: conversation.Answer{Values: []string{"local"}}, Choices: []control.Option{{Value: "local", Label: "Local workspace"}, {Value: "cloud", Label: "Cloud workspace"}}},
		{ID: "environment", Title: "Which cloud environment should it use?", DisabledSource: func() bool { return !cloud.Get() }, Required: true, Choices: []control.Option{{Value: "preview", Label: "Preview"}, {Value: "staging", Label: "Staging"}, {Value: "isolated", Label: "Isolated sandbox"}}},
		{ID: "approval", Title: "When should the agent request approval?", Required: true, Choices: []control.Option{{Value: "writes", Label: "Before writing files"}, {Value: "commands", Label: "Before running commands"}, {Value: "sensitive", Label: "Only for sensitive actions"}}},
	}
}
func resumeRecipeQuestions() []conversation.Question {
	return []conversation.Question{
		{ID: "change", Title: "What kind of migration is this?", Description: "This answer was saved during the previous session.", Required: true, DefaultAnswer: conversation.Answer{Values: []string{"incremental"}}, Choices: []control.Option{{Value: "incremental", Label: "Incremental migration"}, {Value: "cutover", Label: "Single cutover"}}},
		{ID: "verification", Title: "How should the migration be verified?", Description: "These checks were selected during the previous session.", Required: true, Multiple: true, DefaultAnswer: conversation.Answer{Values: []string{"tests", "typecheck"}}, Choices: []control.Option{{Value: "tests", Label: "Run migration tests"}, {Value: "typecheck", Label: "Run the typecheck"}, {Value: "manual", Label: "Perform a manual smoke test"}}},
		{ID: "notes", Title: "Anything else the agent should remember?", Description: "This note was saved with the draft.", Freeform: true, InputLabel: "Saved migration note", DefaultAnswer: conversation.Answer{Text: "Keep the existing public API stable."}},
	}
}
func validationRecipeQuestions() []conversation.Question {
	return []conversation.Question{
		{ID: "detail", Title: "How much detail should the answer include?", Description: "Choose the response depth.", Required: true, Choices: []control.Option{{Value: "summary", Label: "Concise summary"}, {Value: "complete", Label: "Complete answer"}}},
		{ID: "audience", Title: "Who will read the answer?", Description: "Public answers require complete context.", Required: true, Choices: []control.Option{{Value: "team", Label: "My team"}, {Value: "public", Label: "Public audience"}}},
	}
}
func (m *questionnaireRecipeDraft) render(recipe string, questions []conversation.Question) {
	message := signalField(&m.message)
	questions = localizedQuestions(questions)
	initial, progress, submit := "runtime", "Execution plan progress", "Save execution plan"
	switch recipe {
	case "resume":
		initial, progress, submit = "verification", "Saved migration progress", "Update draft"
	case "validation":
		initial, progress, submit = "detail", "Response policy progress", "Validate answers"
	}
	props := conversation.QuestionnaireProps{
		Questions: questions, DefaultItem: initial, Item: signalField(&m.item),
		OnItemChange: func(item string) { signalField(&m.item).Set(item) },
		OnAnswerChange: func(id string, answer conversation.Answer) {
			if recipe == "conditional" && id == "runtime" {
				m.cloud.Set(slices.Contains(answer.Values, "cloud"))
			}
			// Keep the accepted snapshot, but stop presenting its success as
			// feedback for an edited draft. A same-frame submit already holds
			// the new answer, so its current success message remains visible.
			if m.result != nil {
				saved, present := m.result[id]
				if !present || !slices.Equal(saved.Values, answer.Values) || saved.Text != answer.Text || saved.Skipped != answer.Skipped {
					message.Set("")
				}
			}
		},
		OnReset: func(*conversation.QuestionnaireResetEvent) { m.result = nil; message.Set("Saved answers restored") },
		OnSubmit: func(result map[string]conversation.Answer) {
			m.result = result
			var title string
			switch recipe {
			case "resume":
				title = "Draft updated"
			case "validation":
				title = "Agent response configured"
			default:
				title = "Execution plan saved"
			}
			message.Set(tr(title) + " · " + questionnaireRecipeResult(recipe, result, questions))
		},
	}
	if recipe == "validation" {
		props.ValidateAll = func(answers map[string]conversation.Answer) map[string]string {
			if slices.Contains(answers["audience"].Values, "public") && slices.Contains(answers["detail"].Values, "summary") {
				return map[string]string{"detail": "Public answers need enough context. Choose a complete answer."}
			}
			return nil
		}
	}
	conversation.QuestionnaireWith(&m.state, props, func(parts *conversation.QuestionnaireParts) {
		parts.Root.Label(tr("Questionnaire ") + recipe)
		localizedQuestionnaireProgress(parts, progress)
		for _, question := range questions {
			parts.Item(question.ID, func(item *conversation.QuestionnaireItemParts) {
				item.Header(func() {
					item.Title(tr(question.Title))
					if question.Description != "" {
						item.Description(tr(question.Description))
					}
				})
				item.Choices(func() {
					for _, choice := range question.Choices {
						item.Choice(choice.Value)
					}
					if question.Freeform {
						item.Input(conversation.QuestionnaireInputProps{Label: tr(question.InputLabel)})
					}
				})
				item.Error()
			})
		}
		actions := parts.Actions(func() {
			if recipe == "resume" {
				parts.Reset(conversation.QuestionnaireActionProps{Label: tr("Reset changes")})
			}
			parts.Previous(conversation.QuestionnaireActionProps{Label: tr("Previous")})
			parts.Next(conversation.QuestionnaireActionProps{Label: tr("Next")})
			parts.Submit(conversation.QuestionnaireActionProps{Label: tr(submit)})
		})
		if recipe == "resume" {
			actions.Style(s.Columns(s.Tracks(s.Fr(1), s.FitContent(), s.FitContent(), s.FitContent())))
		}
	})
	ui.Show(func() bool { return message.Get() != "" }, func() {
		ui.Text(message.Get).Role(ui.RoleStatus).Style(s.FontSize(12), s.LineHeight(1.5))
	})
}
func questionnaireRecipeResult(recipe string, result map[string]conversation.Answer, questions []conversation.Question) string {
	labels := func(id string) string {
		answer := result[id]
		if answer.Skipped {
			return "Skipped"
		}
		var out []string
		for _, q := range questions {
			if q.ID == id {
				for _, option := range q.Choices {
					if slices.Contains(answer.Values, option.Value) {
						out = append(out, option.Label)
					}
				}
			}
		}
		if answer.Text != "" {
			out = append(out, answer.Text)
		}
		if len(out) == 0 {
			return "Not applicable"
		}
		return strings.Join(out, ", ")
	}
	switch recipe {
	case "resume":
		return fmt.Sprintf("Migration: %s · Verification: %s · Notes: %s", labels("change"), labels("verification"), labels("notes"))
	case "validation":
		return fmt.Sprintf("Detail: %s · Audience: %s", labels("detail"), labels("audience"))
	default:
		return fmt.Sprintf("Runtime: %s · Environment: %s · Approval: %s", labels("runtime"), labels("environment"), labels("approval"))
	}
}
