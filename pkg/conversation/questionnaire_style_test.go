package conversation

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestQuestionnaireProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                                               string
		Title                                                                      [3]float32
		Description, Progress, ErrorFont, ChoiceFont                               [2]float32
		RootGap, ItemGap, ChoicesGap, LabelGap                                     float32
		ChoiceX, ChoiceY, ChoiceGap, ChoiceRadius, ChoiceRing, ChoiceRingAlpha     float32
		IndicatorSize, IndicatorRadius, ShortcutSize, ShortcutFont, ShortcutRadius float32
		ErrorTop, ActionsGap, ActionsHeight, InputHeight                           float32
		Uppercase                                                                  bool
	}
	b, err := os.ReadFile("testdata/questionnaire-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("questionnaire style inventory differs from fixed CSS")
	}
	typography := func(p questionnaireTypography) [2]float32 { return [2]float32{p.font, p.line} }
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			s, want := questionnaireStyleOf(preset), fixture[preset]
			got := metrics{
				SourceSHA256: want.SourceSHA256, InputHeight: want.InputHeight,
				Title: [3]float32{s.title.font, s.title.line, float32(s.title.weight)}, Description: typography(s.description),
				Progress: typography(s.progress), ErrorFont: typography(s.errorText), ChoiceFont: typography(s.choice),
				RootGap: s.rootGap, ItemGap: s.itemGap, ChoicesGap: s.choicesGap, LabelGap: s.labelGap,
				ChoiceX: s.choiceX, ChoiceY: s.choiceY, ChoiceGap: s.choiceGap, ChoiceRadius: s.choiceRadius, ChoiceRing: s.choiceRing, ChoiceRingAlpha: s.choiceRingAlpha,
				IndicatorSize: s.indicatorSize, IndicatorRadius: s.indicatorRadius, ShortcutSize: s.shortcutSize, ShortcutFont: s.shortcutFont, ShortcutRadius: s.shortcutRadius,
				ErrorTop: s.errorTop, ActionsGap: s.actionsGap, ActionsHeight: s.actionsHeight, Uppercase: s.uppercase,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v, pinned CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Foreground = preset, ui.RGB(20, 80, 130)
			tokens.PrimaryForeground = ui.RGB(230, 220, 210)
			var state QuestionnaireState
			props := QuestionnaireProps{Shortcuts: QuestionnaireLetters, Questions: []Question{{
				ID: "question", Title: "First question", Description: "Choose an answer", Freeform: true, InputLabel: "Draft",
				Choices: []control.Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}},
			}}}
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Padding(20).Children(func() {
					QuestionnaireWith(c, &state, props, nil)
				})
			}, 900, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			progress := questionnaireAccess(t, r, ui.RoleProgress, "Questionnaire progress").Bounds
			title := questionnaireAccess(t, r, ui.RoleText, "First question").Bounds
			desc := questionnaireAccess(t, r, ui.RoleText, "Choose an answer").Bounds
			one := questionnaireAccess(t, r, ui.RoleRadio, "One").Bounds
			two := questionnaireAccess(t, r, ui.RoleRadio, "Two").Bounds
			input := questionnaireAccess(t, r, ui.RoleTextField, "Draft").Bounds
			near := func(a, b float32) bool { return math.Abs(float64(a-b)) < .1 }
			choiceHeight := max(44, 2*(want.ChoiceY+1)+max(want.ChoiceFont[0]*1.375, want.IndicatorSize, want.ShortcutSize))
			if !near(title.Y-progress.Y-progress.H, want.RootGap) || !near(title.H, want.Title[0]*want.Title[1]) ||
				!near(one.Y-desc.Y-desc.H, want.ItemGap) || !near(one.H, choiceHeight) || !near(two.Y-one.Y-one.H, want.ChoicesGap) ||
				!near(input.H, want.InputHeight) {
				t.Fatalf("native layout: progress=%v title=%v description=%v choices=%v/%v input=%v", progress, title, desc, one, two, input)
			}
			if err := r.Click("One"); err != nil {
				t.Fatal(err)
			}
			dot := r.Image().RGBAAt(int(one.X+want.ChoiceX+1+want.IndicatorSize/2), int(one.Y+want.ChoiceY+2.8+want.IndicatorSize/2))
			ink := color.RGBA{230, 220, 210, 255}
			if preset == theme.StyleSera {
				ink = color.RGBA{20, 80, 130, 255}
			}
			if !questionnaireAccess(t, r, ui.RoleRadio, "One").Checked || dot != ink {
				t.Fatalf("native checked state or indicator pixel differs: dot=%v want=%v", dot, ink)
			}
		})
	}
}

func TestQuestionnaireRestylePreservesRTLChoiceDraftAndNativeSelection(t *testing.T) {
	tokens := theme.Light()
	var state QuestionnaireState
	props := QuestionnaireProps{Questions: []Question{
		{ID: "first", Title: "First question", Required: true, Multiple: true, Freeform: true, InputLabel: "Draft",
			Choices: []control.Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}},
		{ID: "second", Title: "Second question", Required: true, Freeform: true, InputLabel: "Other draft"},
	}}
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).FillWidth().Direction(ui.RightToLeft).Padding(16).Children(func() {
			QuestionnaireWith(c, &state, props, nil)
		})
	}, 900, 540, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("One"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("Old draft")
	r.Key(ui.Cmd, ui.KeyA)
	tokens.Style = theme.StyleMira
	r.Frame()
	if !r.Focused("Draft") || questionnaireAccess(t, r, ui.RoleTextField, "Draft").Bounds.H != 28 ||
		!questionnaireAccess(t, r, ui.RoleCheckBox, "One").Checked {
		t.Fatal("Mira restyle changed editor focus, input height or accepted choice")
	}
	tokens.Style = theme.StyleSera
	r.SetSize(470, 540)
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
