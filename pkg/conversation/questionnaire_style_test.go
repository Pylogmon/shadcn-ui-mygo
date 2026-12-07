package conversation

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestQuestionnaireRestylePreservesRTLChoiceDraftAndNativeSelection(t *testing.T) {
	tokens := theme.Light()
	preset := ui.NewSignal(theme.StyleVega)
	var state QuestionnaireState
	props := QuestionnaireProps{Questions: []Question{
		{ID: "first", Title: "First question", Required: true, Multiple: true, Freeform: true, InputLabel: "Draft",
			Choices: []control.Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}},
		{ID: "second", Title: "Second question", Required: true, Freeform: true, InputLabel: "Other draft"},
	}}
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			next := *tokens
			next.Style = preset.Get()
			return &next
		}).Style(s.Width(s.Fill), s.Padding(16)).Direction(ui.RightToLeft).Children(func() {
			QuestionnaireWith(&state, props, nil)
		})
	}, 900, 540, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("One"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("Old draft")
	r.Key(ui.Cmd, ui.KeyA)
	preset.Set(theme.StyleMira)
	r.Frame()
	if !r.Focused("Draft") || questionnaireAccess(t, r, ui.RoleTextField, "Draft").Bounds.H != 28 ||
		!questionnaireAccess(t, r, ui.RoleCheckBox, "One").Checked {
		t.Fatal("Mira restyle changed editor focus, input height or accepted choice")
	}
	preset.Set(theme.StyleSera)
	r.Resize(470, 540)
	if !r.Focused("Draft") || questionnaireAccess(t, r, ui.RoleTextField, "Draft").Bounds.H != 44 {
		t.Fatal("narrow Sera restyle lost focus or the mobile touch height")
	}
	r.Type("New draft")
	if err := r.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if !r.HasText("Second question") || state.Index != 1 {
		t.Fatal("the restyled questionnaire did not advance")
	}
	if err := r.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	if answer := state.Answers["first"]; !slices.Equal(answer.Values, []string{"one"}) || answer.Text != "New draft" {
		t.Fatalf("restyle or navigation lost accepted answers and native selection: %+v", answer)
	}
}
