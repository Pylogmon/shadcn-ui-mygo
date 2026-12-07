package conversation

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Questionnaire renders the compact wizard with validation for required answers.
func Questionnaire(state *QuestionnaireState, p QuestionnaireProps) ui.Element {
	if state == nil {
		panic("conversation: Questionnaire requires caller-owned state")
	}
	state.init()
	t := theme.TokensOf()
	look := questionnaireStyleOf(t.Style)
	root := ui.Column().Style(s.Padding(20), s.Gap(14), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(t.Border),
		s.Background(t.Card)).Role(ui.RoleForm).Label("Questionnaire").Disabled(p.Disabled)
	return root.Children(func() {
		if n := len(p.Questions); n == 0 {
			ui.Text("No questions").Style(s.TextColor(t.MutedForeground))
			return
		}
		current := func() int { state.track(); return max(0, min(state.Index, len(p.Questions)-1)) }
		look.progress.apply(ui.Text(func() string { return fmt.Sprintf("Question %d of %d", current()+1, len(p.Questions)) })).
			Style(s.TextColor(t.MutedForeground)).Role(ui.RoleStatus)
		ui.DynamicOn(current, func(index int) {
			q := p.Questions[index]
			id := questionID(q, index)
			theme.StyleHeading(look.caption(q.Title, look.title))
			if q.Description != "" {
				look.description.apply(ui.Text(q.Description)).Style(s.TextColor(t.MutedForeground))
			}
			ui.Column().Key(id).Style(s.Gap(look.choicesGap)).Children(func() {
				if q.Multiple {
					for _, choice := range q.Choices {
						read := func() bool { state.track(); return slices.Contains(state.Answers[id].Values, choice.Value) }
						selected := ui.NewSignal(ui.Untrack(read))
						ui.Watch(read, func(on, _ bool) { selected.Set(on) })
						control.Checkbox(selected, choice.Label, control.CheckboxProps{Disabled: choice.Disabled || p.Disabled}).
							Key(choice.Value).OnChange(func() { state.Select(q, index, choice.Value) })
					}
				} else if len(q.Choices) > 0 {
					read := func() string {
						state.track()
						a := state.Answers[id]
						if len(a.Values) > 0 {
							return a.Values[0]
						}
						return ""
					}
					selected := ui.NewSignal(ui.Untrack(read))
					ui.Watch(read, func(v, _ string) { selected.Set(v) })
					control.RadioGroup(selected, control.RadioGroupProps{Label: q.Title, Options: q.Choices, Disabled: p.Disabled}).
						OnChange(func() { state.Select(q, index, selected.Peek()) })
				}
				if q.Freeform {
					label := q.InputLabel
					if label == "" {
						label = "Your answer"
					}
					text := ui.NewSignal(state.Answers[id].Text)
					control.Input(text, control.InputProps{Label: label, Placeholder: q.Placeholder, Disabled: p.Disabled,
						OnChange: func(value string) { state.SetText(q, index, value) }}).
						Invalid(func() bool { state.track(); return state.Errors[id] != "" })
				}
				message := func() string { state.track(); return state.Errors[id] }
				ui.Show(func() bool { return message() != "" }, func() {
					look.errorText.apply(ui.Text(message)).Style(s.TextColor(t.Destructive)).Role(ui.RoleAlert)
				})
			})
			action := func(run func([]Question) bool) func() {
				return func() {
					state.Index = index
					was := state.Submitted
					if run(p.Questions) && state.Submitted && !was && p.OnSubmit != nil {
						p.OnSubmit(state.Result(p.Questions))
					}
				}
			}
			ui.Row().Style(s.Gap(look.actionsGap)).Children(func() {
				control.Button("Previous", control.ButtonProps{Variant: control.Outline, Disabled: p.Disabled || index == 0}).
					OnClick(state.Previous)
				if !q.Required {
					control.Button("Skip", control.ButtonProps{Variant: control.Ghost, Disabled: p.Disabled}).OnClick(action(state.Skip))
				}
				label := "Next"
				if index == len(p.Questions)-1 {
					label = "Submit"
				}
				control.Button(label, control.ButtonProps{Disabled: p.Disabled}).Disabled(func() bool { state.track(); return p.Disabled || state.Submitted }).
					OnClick(action(state.Next))
			})
		})
		ui.Show(func() bool { state.track(); return state.Submitted }, func() {
			ui.Text("Response submitted").Role(ui.RoleStatus).Style(s.TextColor(t.MutedForeground))
		})
	})
}
