package gallery

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func questionnaireSourceTester(state *questionnaireCompositionPreviewState, host *desktop.Host, native *ui.Signal[bool], queue *overlay.ToasterState, width int, reduced, dark bool) *ui.Tester {
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { ui.DynamicOn(native.Get, func(system bool) { state.view(host, system, queue) }) })
		})
	}, float32(width), 785, ui.TesterOptions{Dark: dark, ReduceMotion: reduced})
}

func chooseQuestionnaireSource(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	chooseRouteComposition(t, r, "Questionnaire source configuration", label)
}

func questionnaireSourceToast(t *testing.T, queue *overlay.ToasterState, title, description string) {
	t.Helper()
	for _, toast := range queue.Toasts() {
		if toast.Title == title && toast.Description == description {
			return
		}
	}
	t.Fatalf("missing toast %q with %q: %+v", title, description, queue.Toasts())
}

func TestCreatorQuestionnaireSourceCatalogueAndProgress(t *testing.T) {
	var state questionnaireCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := questionnaireSourceTester(&state, desktop.NewHostWithBackend(backend), native, nil, 373, true, false)
	prompts := []string{
		"What should the agent build next?", "What should we prototype next?", "What context should the agent inspect?",
		"How should the agent approach this refactor?", "What kind of change is this?", "What should the agent do next?",
		"How much detail should the answer include?", "What may the agent change?", "How should the migration be verified?",
		"Where should the agent run?", "What may the agent modify?", "How large is the change?", "What should the agent do?",
		"What should the agent work on?", "Open clarification", "What should we prototype next?", "What should we prototype next?",
		"Open questionnaire", "What should the agent do next?", "Choose a plan",
	}
	if len(questionnaireSourceOptions) != len(prompts) || len(questionnaireSourceOptions) != len(questionnaireSourceRecipes) {
		t.Fatal("the catalogue must contain 14 previews, inline usage and five Create examples")
	}
	for i, option := range questionnaireSourceOptions {
		chooseQuestionnaireSource(t, r, option.Label)
		if signalField(&state.recipe).Peek() != option.Value || state.popupError != "" || !r.HasText(prompts[i]) {
			t.Fatalf("could not render %q with %q: %q / %q", option.Label, prompts[i], state.recipe, state.popupError)
		}
	}
	enterprise := routeCompositionAccess(t, r, ui.RoleRadio, "Enterprise")
	if !enterprise.Disabled || r.Focused("Enterprise") {
		t.Fatalf("the source's disabled Enterprise choice was operable: %+v", enterprise)
	}
	popupCompositionSnapshot(t, r, "questionnaire-create-disabled")

	chooseQuestionnaireSource(t, r, "Questionnaire Custom Progress (docs)")
	if !r.HasText("Checkpoint 1 of 4") {
		t.Fatal("the segmented progress did not start at its first checkpoint")
	}
	clickRouteComposition(t, r, ui.RoleRadio, "Small patch")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	info := routeCompositionAccess(t, r, ui.RoleProgress, "Questionnaire progress")
	if !strings.Contains(info.Value, "2 of 4") || !r.HasText("Checkpoint 2 of 4") {
		t.Fatalf("the source progress label and native progress diverged: %v", info)
	}
	popupCompositionSnapshot(t, r, "questionnaire-segmented-progress")

	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "问卷示例配置", "问卷卡片（Create）")
	if signalField(&state.recipe).Peek() != "create-card" {
		t.Fatal("the Chinese option did not select the original Card example")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "问卷示例配置")
	if len(backend.surfaces) == 0 || backend.surfaces[len(backend.surfaces)-1].spec.SystemPopover {
		t.Fatal("the styled questionnaire picker did not open")
	}
	popup := backend.surfaces[len(backend.surfaces)-1]
	popup.tester.Key(0, ui.KeyHome)
	popup.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&state.recipe).Peek() != "demo" || !popup.didClose {
		t.Fatal("the styled picker did not return to the first example")
	}
}

func TestCreatorQuestionnaireSourceAnswersSkipAndShortcuts(t *testing.T) {
	var state questionnaireCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := questionnaireSourceTester(&state, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, &queue, 391, true, false)
	chooseQuestionnaireSource(t, r, "Questionnaire Multiple Selection (docs)")
	clickRouteComposition(t, r, ui.RoleCheckBox, "Architecture documentation")
	clickRouteComposition(t, r, ui.RoleCheckBox, "Relevant source files")
	clickRouteComposition(t, r, ui.RoleButton, "Share context")
	questionnaireSourceToast(t, &queue, "Context selected", "Context: source, docs")
	popupCompositionSnapshot(t, r, "questionnaire-multiple")

	chooseQuestionnaireSource(t, r, "Questionnaire Freeform Answer (docs)")
	clickRouteComposition(t, r, ui.RoleTextField, "Another refactoring approach")
	r.Type("Keep the editor intact")
	clickRouteComposition(t, r, ui.RoleRadio, "Refactor one module at a time")
	clickRouteComposition(t, r, ui.RoleButton, "Use this approach")
	questionnaireSourceToast(t, &queue, "Approach selected", "Approach: module")
	editor := routeCompositionAccess(t, r, ui.RoleTextField, "Another refactoring approach")
	if editor.Value != "Keep the editor intact" {
		t.Fatal("switching to a choice destroyed the freeform draft")
	}
	clickRouteComposition(t, r, ui.RoleTextField, "Another refactoring approach")
	r.Key(0, ui.KeyEnd)
	r.Type(" today")
	clickRouteComposition(t, r, ui.RoleButton, "Use this approach")
	questionnaireSourceToast(t, &queue, "Approach selected", "Approach: Keep the editor intact today")

	chooseQuestionnaireSource(t, r, "Questionnaire Explicit Skip (docs)")
	clickRouteComposition(t, r, ui.RoleRadio, "Bug fix")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	draft := state.drafts["skip"]
	if draft.state.Index != 1 || draft.state.Errors["constraints"] == "" {
		t.Fatal("unanswered optional question advanced without explicit Skip")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Skip")
	clickRouteComposition(t, r, ui.RoleRadio, "Tests and diff review")
	clickRouteComposition(t, r, ui.RoleButton, "Submit brief")
	if !draft.state.Answers["constraints"].Skipped {
		t.Fatal("the optional question was not recorded as skipped")
	}
	questionnaireSourceToast(t, &queue, "Agent brief submitted", "Task: fix · Constraints: Skipped · Review: both")

	chooseQuestionnaireSource(t, r, "Questionnaire Shortcuts (docs)")
	chooseRouteComposition(t, r, "Shortcut style", "Numbers")
	clickRouteComposition(t, r, ui.RoleRadio, "Inspect the implementation")
	r.Key(0, ui.Key2)
	r.Key(0, ui.KeyEnter)
	questionnaireSourceToast(t, &queue, "Next action selected", "Action: tests · Shortcuts: numbers")
	chooseRouteComposition(t, r, "Shortcut style", "No shortcuts")
	clickRouteComposition(t, r, ui.RoleRadio, "Inspect the implementation")
	r.Key(0, ui.Key2)
	choice := routeCompositionAccess(t, r, ui.RoleRadio, "Inspect the implementation")
	if !choice.Checked {
		t.Fatal("number keys still selected answers with shortcuts disabled")
	}
	chooseQuestionnaireSource(t, r, "Questionnaire Freeform Answer (docs)")
	if field := routeCompositionAccess(t, r, ui.RoleTextField, "Another refactoring approach"); field.Value != "Keep the editor intact today" {
		t.Fatal("returning to a source configuration lost its independent draft")
	}
}

func TestCreatorQuestionnaireSourceControlledConditionalAndReset(t *testing.T) {
	var state questionnaireCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := questionnaireSourceTester(&state, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, &queue, 335, true, true)
	chooseQuestionnaireSource(t, r, "Questionnaire Controlled (docs)")
	clickRouteComposition(t, r, ui.RoleRadio, "Only the target component")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	routeCompositionAccess(t, r, ui.RoleStatus, "Current checkpoint: Verification")
	if signalField(&state.drafts["controlled"].item).Peek() != "checks" {
		t.Fatal("navigation did not update the parent's controlled item")
	}

	chooseQuestionnaireSource(t, r, "Questionnaire Navigation State (docs)")
	if next := routeCompositionAccess(t, r, ui.RoleButton, "Next"); !next.Disabled {
		t.Fatal("Next was initially enabled before the required answer")
	}
	clickRouteComposition(t, r, ui.RoleRadio, "Project files")
	if next := routeCompositionAccess(t, r, ui.RoleButton, "Next"); next.Disabled {
		t.Fatal("Next stayed disabled when the status changed to answered")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	if submit := routeCompositionAccess(t, r, ui.RoleButton, "Save permissions"); !submit.Disabled {
		t.Fatal("the second required step allowed early submission")
	}

	chooseQuestionnaireSource(t, r, "Questionnaire Conditional Items (docs)")
	if local := routeCompositionAccess(t, r, ui.RoleRadio, "Local workspace"); !local.Checked {
		t.Fatal("the conditional example lost its default local answer")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	routeCompositionAccess(t, r, ui.RoleGroup, "When should the agent request approval?")
	clickRouteComposition(t, r, ui.RoleButton, "Previous")
	clickRouteComposition(t, r, ui.RoleRadio, "Cloud workspace")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	routeCompositionAccess(t, r, ui.RoleGroup, "Which cloud environment should it use?")
	clickRouteComposition(t, r, ui.RoleRadio, "Staging")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	clickRouteComposition(t, r, ui.RoleRadio, "Before writing files")
	clickRouteComposition(t, r, ui.RoleButton, "Save execution plan")
	questionnaireSourceToast(t, &queue, "Execution plan saved", "Runtime: cloud · Environment: staging · Approval: writes")

	chooseQuestionnaireSource(t, r, "Questionnaire Resume (docs)")
	if tests := routeCompositionAccess(t, r, ui.RoleCheckBox, "Run migration tests"); !tests.Checked {
		t.Fatal("resuming did not restore the saved verification choice")
	}
	clickRouteComposition(t, r, ui.RoleCheckBox, "Perform a manual smoke test")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	editor := routeCompositionAccess(t, r, ui.RoleTextField, "Saved migration note")
	if editor.Value != "Keep the existing public API stable." {
		t.Fatal("the restored note did not retain its saved value")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Reset changes")
	if !r.HasText("How should the migration be verified?") || routeCompositionAccess(t, r, ui.RoleCheckBox, "Perform a manual smoke test").Checked {
		t.Fatal("reset did not restore the original step and selections")
	}
	questionnaireSourceToast(t, &queue, "Saved answers restored", "")
	popupCompositionSnapshot(t, r, "questionnaire-resume-dark")
}

func TestCreatorQuestionnaireSourceValidationDialogAndMotion(t *testing.T) {
	var state questionnaireCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := questionnaireSourceTester(&state, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, &queue, 360, false, false)
	chooseQuestionnaireSource(t, r, "Questionnaire Custom Validation (docs)")
	clickRouteComposition(t, r, ui.RoleRadio, "Concise summary")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	clickRouteComposition(t, r, ui.RoleRadio, "Public audience")
	clickRouteComposition(t, r, ui.RoleButton, "Validate answers")
	message := "Public answers need enough context. Choose a complete answer."
	errorNode := routeCompositionAccess(t, r, ui.RoleAlert, message)
	choice := routeCompositionAccess(t, r, ui.RoleRadio, "Concise summary")
	if !choice.Invalid || !r.Focused("Concise summary") || !slices.Contains(choice.ErrorMessage, errorNode.Name) {
		t.Fatalf("cross-question validation did not return focus and link the error: %+v", choice)
	}
	popupCompositionSnapshot(t, r, "questionnaire-cross-validation")
	clickRouteComposition(t, r, ui.RoleRadio, "Complete answer")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	clickRouteComposition(t, r, ui.RoleButton, "Validate answers")
	questionnaireSourceToast(t, &queue, "Agent response configured", "Detail: complete · Audience: public")

	chooseQuestionnaireSource(t, r, "Questionnaire Dialog (docs)")
	r.Resize(309, 685)
	r.SetDirection(ui.RightToLeft)
	clickRouteComposition(t, r, ui.RoleButton, "Open clarification")
	r.Advance(200 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleDialog, "Which files are in scope?")
	clickRouteComposition(t, r, ui.RoleRadio, "Component only")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	r.Advance(200 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleDialog, "How much verification is needed?")
	clickRouteComposition(t, r, ui.RoleRadio, "Targeted tests")
	cancel := routeCompositionAccess(t, r, ui.RoleButton, "Cancel").Bounds
	send := routeCompositionAccess(t, r, ui.RoleButton, "Send answer").Bounds
	dialog := routeCompositionAccess(t, r, ui.RoleDialog, "How much verification is needed?").Bounds
	if cancel.Y < send.Y+send.H || send.X < dialog.X || send.X+send.W > dialog.X+dialog.W {
		t.Fatalf("narrow RTL dialog overlapped or cut off its actions: cancel=%v send=%v dialog=%v", cancel, send, dialog)
	}
	popupCompositionSnapshot(t, r, "questionnaire-docs-dialog")
	clickRouteComposition(t, r, ui.RoleButton, "Send answer")
	r.Advance(250 * time.Millisecond)
	if signalField(&state.drafts["dialog"].open).Peek() || !r.Focused("Open clarification") {
		t.Fatal("the successful Dialog submit did not close and restore focus")
	}
	questionnaireSourceToast(t, &queue, "Clarification sent", "Scope: component · Verification: targeted")

	r.Resize(360, 785)
	r.SetDirection(ui.LeftToRight)
	chooseQuestionnaireSource(t, r, "Questionnaire Dialog (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Open questionnaire")
	r.Advance(200 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleDialog, "Plan an agent interface")
	clickRouteComposition(t, r, ui.RoleRadio, "Both together")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	clickRouteComposition(t, r, ui.RoleButton, "Skip")
	clickRouteComposition(t, r, ui.RoleRadio, "Next cycle")
	clickRouteComposition(t, r, ui.RoleButton, "Save answers")
	if !signalField(&state.drafts["create-dialog"].open).Peek() {
		t.Fatal("the Create Dialog closed after its non-closing submit")
	}
	questionnaireSourceToast(t, &queue, "Questionnaire submitted", "Direction: both · Progress signals: None · Timing: cycle")
	popupCompositionSnapshot(t, r, "questionnaire-create-dialog")
	r.Key(0, ui.KeyEscape)
	r.Advance(250 * time.Millisecond)
	if !r.Focused("Open questionnaire") {
		t.Fatal("Escape did not return focus to the Create opener")
	}

	chooseQuestionnaireSource(t, r, "Questionnaire Animated Items (docs)")
	r.Advance(400 * time.Millisecond)
	clickRouteComposition(t, r, ui.RoleRadio, "Review the implementation")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	r.Advance(40 * time.Millisecond)
	running, found := r.Find("How should the work be reviewed?")
	r.Advance(330 * time.Millisecond)
	settled, finalFound := r.Find("How should the work be reviewed?")
	if !found || !finalFound || running.Y <= settled.Y+1 || state.drafts["animated"].animatedItem != "review" {
		t.Fatalf("the next question did not enter from below: running=%v settled=%v", running, settled)
	}
	popupCompositionSnapshot(t, r, "questionnaire-animated")
}

func TestCreatorQuestionnaireSourceReducedMotionKeepsActivePromptAtRest(t *testing.T) {
	var state questionnaireCompositionPreviewState
	native := ui.NewSignal(true)
	r := questionnaireSourceTester(&state, desktop.NewHostWithBackend(&sourcePopupBackend{}), native, nil, 365, true, false)
	chooseQuestionnaireSource(t, r, "Questionnaire Animated Items (docs)")
	clickRouteComposition(t, r, ui.RoleRadio, "Review the implementation")
	clickRouteComposition(t, r, ui.RoleButton, "Next")
	before, ok := r.Find("How should the work be reviewed?")
	r.Advance(70 * time.Millisecond)
	after, found := r.Find("How should the work be reviewed?")
	if !ok || !found || before != after || state.drafts["animated"].state.Index != 1 {
		t.Fatalf("reduced motion moved or hid the current item: %v to %v", before, after)
	}
}
