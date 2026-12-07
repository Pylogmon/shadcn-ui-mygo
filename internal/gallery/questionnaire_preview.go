package gallery

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type questionnairePreviewState struct {
	ready     bool
	item      *ui.Signal[string]
	reviewing *ui.Signal[bool]
	result    *ui.Signal[map[string]conversation.Answer]
	focus     *ui.Signal[string]
}

func workspaceQuestionnaireQuestions() []conversation.Question {
	return []conversation.Question{
		{ID: "role", Title: "What are you building?", Description: "Choose the kind of project you want to make.", Required: true, Choices: []control.Option{{Value: "desktop", Label: "Desktop application"}, {Value: "tool", Label: "Developer tool"}, {Value: "creative", Label: "Creative project"}}},
		{ID: "priorities", Title: "What matters most?", Description: "Choose all that apply, or skip this question.", Multiple: true, Choices: []control.Option{{Value: "keyboard", Label: "Keyboard navigation"}, {Value: "themes", Label: "Flexible themes"}, {Value: "motion", Label: "Smooth animation"}}},
		{ID: "notes", Title: "Anything else?", Description: "Add a short note, or skip this question. Up to 280 characters.", Freeform: true, InputLabel: "Workspace notes", Placeholder: "Tell us more…"},
	}
}

func (s *State) workspaceQuestionnaire() {
	p := &s.QuestionnairePreview
	questions := localizedQuestions(workspaceQuestionnaireQuestions())
	if !p.ready {
		p.ready = true
		index := max(0, min(s.Questionnaire.Index, len(questions)-1))
		p.item = ui.NewSignal(questions[index].ID)
	}
	reviewing, result, focus := signalField(&p.reviewing), signalField(&p.result), signalField(&p.focus)
	_ = display.Card(func() {
		ui.DynamicOn(reviewing.Get, func(isReview bool) {
			if isReview {
				s.questionnaireResult(questions)
				return
			}
			display.CardTitle(tr("Set up your workspace"))
			ui.DynamicOn(func() bool { return result.Get() != nil }, func(saved bool) {
				description := "Choose a few preferences to make this workspace your own."
				if saved {
					description = "Update a choice, then save your preferences."
				}
				display.CardDescription(tr(description))
			})
			conversation.QuestionnaireWith(&s.Questionnaire, conversation.QuestionnaireProps{
				Questions: questions, DefaultItem: "role", Item: signalField(&p.item), Shortcuts: conversation.QuestionnaireLetters,
				OnItemChange: func(id string) { signalField(&p.item).Set(id) },
				OnReset: func(*conversation.QuestionnaireResetEvent) {
					result.Set(nil)
					focus.Set("role")
				},
				OnSubmit: func(answers map[string]conversation.Answer) {
					result.Set(answers)
					focus.Set("result")
					reviewing.Set(true)
				},
			}, func(parts *conversation.QuestionnaireParts) {
				localizedQuestionnaireProgress(parts, "Questionnaire progress")
				for _, question := range questions {
					parts.Item(question.ID, func(item *conversation.QuestionnaireItemParts) {
						item.Header(func() { item.Title(tr(question.Title)); item.Description(tr(question.Description)) })
						item.Choices(func() {
							for _, choice := range question.Choices {
								item.Choice(choice.Value)
							}
							if question.Freeform {
								item.Input(conversation.QuestionnaireInputProps{
									Label: tr(question.InputLabel), Placeholder: tr(question.Placeholder),
									Validate: func(value string) string {
										if utf8.RuneCountInString(value) > 280 {
											return "Keep your note to 280 characters."
										}
										return ""
									},
									Editor: func(value *ui.Signal[string]) ui.Element {
										return control.Textarea(value, control.TextareaProps{Label: tr(question.InputLabel), Placeholder: tr(question.Placeholder), Rows: 3, InvalidSource: item.Invalid})
									},
								}).Style(style.MinHeight(104))
							}
						})
						item.Error()
						ui.Watch(func() bool { return item.Active() && focus.Get() == question.ID }, func(requested, _ bool) {
							if requested {
								item.Root.Focus()
								focus.Set("")
							}
						})
					})
				}
				parts.Actions(func() {
					parts.Previous(conversation.QuestionnaireActionProps{Label: tr("Back")})
					parts.Skip(conversation.QuestionnaireActionProps{Label: tr("Skip")})
					parts.Next(conversation.QuestionnaireActionProps{Label: tr("Next")})
					parts.Submit(conversation.QuestionnaireActionProps{LabelSource: func() string {
						if result.Get() != nil {
							return tr("Save changes")
						}
						return tr("Save preferences")
					}})
				})
				ghost := control.Ghost
				parts.Reset(conversation.QuestionnaireActionProps{Label: tr("Reset preferences"), Size: control.Small, Variant: &ghost}).Style(style.AlignSelf(style.Start))
			})
		})
	})
	ui.OnCleanup(func() { focus.Set("") })
}

func (s *State) questionnaireResult(questions []conversation.Question) {

	p := &s.QuestionnairePreview
	title := display.CardTitle(tr("Your workspace preferences")).Role(ui.RoleHeading).Level(3).Focusable().TabStop(false)
	ui.Watch(p.focus.Get, func(target, _ string) {
		if target == "result" {
			title.Focus()
			p.focus.Set("")
		}
	})
	display.CardDescription(tr("Your choices are ready. Change an answer or start again."))
	for _, question := range questions {
		ui.Column().Key(question.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(tr(question.Title)).Style(style.FontSize(14), style.FontWeight(600))
			answer := p.result.Peek()[question.ID]
			text := "Skipped"
			if !answer.Skipped {
				labels := []string{}
				for _, choice := range question.Choices {
					if slices.Contains(answer.Values, choice.Value) {
						labels = append(labels, choice.Label)
					}
				}
				if answer.Text != "" {
					labels = append(labels, answer.Text)
				}
				text = strings.Join(labels, ", ")
			}
			ui.Text(tr(text)).Style(style.FontSize(14), style.LineHeight(1.5), style.TextColor(theme.TokensOf().MutedForeground))
			control.Button(tr(workspaceQuestionnaireEditLabel(question.ID)), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
				p.item.Set(question.ID)
				p.focus.Set(question.ID)
				p.reviewing.Set(false)

			})
		})
	}
	control.Button(tr("Reset preferences"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
		s.Questionnaire.Reset(questions)
		signalField(&p.item).Set("role")
		p.result.Set(nil)
		p.focus.Set("role")
		p.reviewing.Set(false)

	})
}

func workspaceQuestionnaireEditLabel(id string) string {
	switch id {
	case "role":
		return "Edit project"
	case "priorities":
		return "Edit priorities"
	default:
		return "Edit notes"
	}
}
