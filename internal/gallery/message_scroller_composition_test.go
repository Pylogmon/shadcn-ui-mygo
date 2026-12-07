package gallery

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func scrollerSourceTester(state *scrollerCompositionPreviewState, native *ui.Signal[bool], backend *sourcePopupBackend, queue *overlay.ToasterState, width int, reduced, dark bool) *ui.Tester {
	host := desktop.NewHostWithBackend(backend)
	return ui.NewTesterWith(func() {
		palette := theme.Preset("blue", dark)

		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { ui.DynamicOn(native.Get, func(system bool) { state.view(host, system, queue) }) })
		})
	}, float32(width), 850, ui.TesterOptions{Dark: dark, ReduceMotion: reduced})
}

func chooseScrollerSource(t *testing.T, r *ui.Tester, configuration string) {
	t.Helper()
	chooseRouteComposition(t, r, "Message Scroller configuration", configuration)
	r.Advance(160 * time.Millisecond)
}

func TestCreatorMessageScrollerCatalogueAndOpeningPosition(t *testing.T) {
	var state scrollerCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := scrollerSourceTester(&state, native, backend, nil, 338, true, false)
	titles := []string{
		"New Chat", "Anchoring Turns", "Group Chat", "Keeping Context Visible", "Streaming Messages", "Opening Position",
		"Load History", "Animation", "Commands", "Transcript Outline", "Scroll Status", "Scroll State", "How can I help you today?",
	}
	if len(scrollerRecipes) != len(titles) {
		t.Fatalf("got %d configurations, want twelve fixed examples and one Create example", len(scrollerRecipes))
	}
	for i, option := range scrollerRecipes {
		chooseScrollerSource(t, r, option.Label)
		if signalField(&state.recipe).Peek() != option.Value || state.popupError != "" || !r.HasText(titles[i]) {
			t.Fatalf("could not show %q with its source title %q: recipe=%q error=%q", option.Label, titles[i], state.recipe, state.popupError)
		}
	}
	chooseScrollerSource(t, r, "Opening Saved Threads (docs)")
	draft := state.drafts["opening-position"]
	initial := draft.scroll.Scroll.Y()
	if draft.scroll.Pending() || initial <= 0 || initial >= draft.scroll.Scroll.MaxY() {
		t.Fatalf("the saved anchor did not settle inside the document: offset=%g max=%g pending=%t", initial, draft.scroll.Scroll.MaxY(), draft.scroll.Pending())
	}
	popupCompositionSnapshot(t, r, "message-scroller-opening")
	clickRouteComposition(t, r, ui.RoleTab, "start")
	r.Advance(160 * time.Millisecond)
	if signalField(&draft.opening).Peek() != "start" || draft.scroll.Pending() || draft.scroll.Scroll.Y() > 1 {
		t.Fatalf("start tab did not restore the start: %s %g", draft.opening, draft.scroll.Scroll.Y())
	}
	clickRouteComposition(t, r, ui.RoleTab, "end")
	r.Advance(160 * time.Millisecond)
	if signalField(&draft.opening).Peek() != "end" || draft.scroll.Pending() || draft.scroll.Scroll.Y() < draft.scroll.Scroll.MaxY()-1 {
		t.Fatalf("end tab did not restore the live edge: %s %g / %g", draft.opening, draft.scroll.Scroll.Y(), draft.scroll.Scroll.MaxY())
	}
	r.Key(0, ui.KeyRight)
	r.Advance(160 * time.Millisecond)
	if signalField(&draft.opening).Peek() != "last-anchor" || math.Abs(float64(draft.scroll.Scroll.Y()-initial)) > 1 {
		t.Fatalf("keyboard selection did not restore the same anchor: %s %g / %g", draft.opening, draft.scroll.Scroll.Y(), initial)
	}

	r.SetLocale(LocaleChinese)
	chooseRouteComposition(t, r, "消息滚动配置", "查看滚动状态（文档）")
	if signalField(&state.recipe).Peek() != "scrollable" {
		t.Fatal("the Chinese picker did not select the scroll status")
	}
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleComboBox, "消息滚动配置")
	if len(backend.surfaces) == 0 || backend.surfaces[len(backend.surfaces)-1].spec.SystemPopover {
		t.Fatal("the styled configuration menu did not open")
	}
	picker := backend.surfaces[len(backend.surfaces)-1]
	picker.tester.Key(0, ui.KeyEnd)
	picker.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&state.recipe).Peek() != "create-chat" || !picker.didClose {
		t.Fatal("the Create configuration could not be selected in the styled picker")
	}
}

func TestCreatorMessageScrollerHistoryAndScrollStatus(t *testing.T) {
	var state scrollerCompositionPreviewState
	var queue overlay.ToasterState
	native := ui.NewSignal(true)
	r := scrollerSourceTester(&state, native, &sourcePopupBackend{}, &queue, 360, true, false)
	chooseScrollerSource(t, r, "Loading Earlier Messages (docs)")
	draft := state.drafts["load-history"]
	scroll := draft.scroll
	if !scroll.ScrollToMessage("load-history-7", conversation.MessageScrollerScrollOptions{Align: conversation.MessageScrollerAlignStart}) {
		t.Fatal("the initial history window did not contain the expected message ID")
	}
	r.Advance(160 * time.Millisecond)
	text := scrollerHistoryRows[6].text
	before, found := r.Find(text)
	start := scroll.Scroll.Y()
	if !found {
		t.Fatal("could not read the message before prepending")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Load History")
	r.Advance(160 * time.Millisecond)
	after, found := r.Find(text)
	if !draft.history.Peek() || !found || math.Abs(float64(after.Y-before.Y)) > 1 || scroll.Scroll.Y() <= start {
		t.Fatalf("prepending changed the reader's position: %v to %v, offset %g to %g", before, after, start, scroll.Scroll.Y())
	}
	if len(queue.Toasts()) != 1 || queue.Toasts()[0].Title != "History loaded" {
		t.Fatal("the history control did not issue the source notification")
	}
	history := routeCompositionAccess(t, r, ui.RoleButton, "History Loaded")
	if !history.Disabled {
		t.Fatal("the completed history action remained active")
	}
	popupCompositionSnapshot(t, r, "message-scroller-history")
	clickRouteComposition(t, r, ui.RoleButton, "Reset loaded messages")
	r.Advance(160 * time.Millisecond)
	if draft.history.Peek() || draft.scroll == scroll || r.HasText(scrollerHistoryRows[0].text) {
		t.Fatal("resetting did not restore the five-message transcript")
	}

	chooseScrollerSource(t, r, "Reading Scroll State (docs)")
	viewport := routeCompositionAccess(t, r, ui.RoleRegion, "Messages").Bounds
	routeCompositionAccess(t, r, ui.RoleStatus, "You are at the top. You can only scroll down.")
	r.Scroll(ui.Point{X: viewport.X + 30, Y: viewport.Y + viewport.H/2}, 0, 220)
	r.Advance(200 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleStatus, "You can scroll both ways.")
	popupCompositionSnapshot(t, r, "message-scroller-scroll-state")
	clickRouteComposition(t, r, ui.RoleButton, "Jump to latest")
	r.Advance(160 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleStatus, "You are at the bottom. You can only scroll up.")
	if _, visible := r.AccessByRole(ui.RoleButton, "Jump to latest"); visible {
		t.Fatal("the inactive jump button remained in the native accessibility tree")
	}
}

func TestCreatorMessageScrollerCommandsOutlineAndGroup(t *testing.T) {
	var state scrollerCompositionPreviewState
	native := ui.NewSignal(true)
	backend := &sourcePopupBackend{}
	r := scrollerSourceTester(&state, native, backend, nil, 440, true, true)
	chooseScrollerSource(t, r, "Jumping to Messages (docs)")
	scroll := state.drafts["commands"].scroll
	chooseRouteComposition(t, r, "Jump to...", scrollerQuestionLabel(scrollerCommandRows[0].text))
	r.Advance(350 * time.Millisecond)
	if scroll.Visibility().CurrentAnchorID != "command-activation" || scroll.Scroll.Y() > 26 {
		t.Fatalf("native menu did not jump to the requested turn: %v @ %g", scroll.Visibility(), scroll.Scroll.Y())
	}

	chooseScrollerSource(t, r, "Tracking the Reader's Position (docs)")
	outline := routeCompositionAccess(t, r, ui.RoleButton, "Open transcript outline")
	popupCompositionSnapshot(t, r, "message-scroller-outline")
	r.MoveTo(ui.Point{X: outline.Bounds.X + outline.Bounds.W/2, Y: outline.Bounds.Y + outline.Bounds.H/2})
	r.Frame()
	r.Advance(900 * time.Millisecond)
	if len(backend.surfaces) == 0 {
		t.Fatalf("the transcript outline did not open at %v: %s", outline.Bounds, state.popupError)
	}
	surface := backend.surfaces[len(backend.surfaces)-1]
	popupCompositionSnapshot(t, surface.tester, "message-scroller-outline-surface")
	label := scrollerQuestionLabel(scrollerOutlineRows[2].text)
	clickRouteComposition(t, surface.tester, ui.RoleButton, label)
	r.Advance(350 * time.Millisecond)
	if anchor := state.drafts["visibility"].scroll.Visibility().CurrentAnchorID; anchor != "vis-impact" {
		t.Fatalf("choosing an outline entry did not jump the parent transcript: %q", anchor)
	}
	if !surface.didClose && routeCompositionAccess(t, surface.tester, ui.RoleButton, label).Current != ui.CurrentLocation {
		t.Fatal("the outline's current turn did not update from the scroll geometry")
	}
	popupCompositionSnapshot(t, r, "message-scroller-outline")
	chooseScrollerSource(t, r, "Message Scroller Group Chat (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Add Rocky")
	r.Advance(200 * time.Millisecond)
	draft := state.drafts["group-chat"]
	markerLabel := scrollerGroupRows[3].text
	marker, found := r.Find(markerLabel)
	viewport := routeCompositionAccess(t, r, ui.RoleRegion, "Messages").Bounds
	delta := marker.Y - viewport.Y
	if !found || draft.scroll.Mode() != conversation.MessageScrollerAnchored || delta < 85 || delta > 114 {
		t.Fatalf("the join marker did not become the next anchor: marker=%v viewport=%v mode=%s", marker, viewport, draft.scroll.Mode())
	}
	clickRouteComposition(t, r, ui.RoleButton, "Send Message as Rocky")
	r.Advance(200 * time.Millisecond)
	updated, found := r.Find(markerLabel)
	if draft.groupStage.Peek() != 2 || !found || math.Abs(float64(updated.Y-marker.Y)) > 1 || !r.HasText(scrollerGroupRows[4].text) {
		t.Fatal("the participant's reply broke the marker anchor")
	}
	popupCompositionSnapshot(t, r, "message-scroller-group-chat")

	chooseScrollerSource(t, r, "Anchoring Turns (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Send Message")
	anchoring := state.drafts["anchoring"]
	if anchoring.playback.shown != 1 {
		t.Fatal("sending from the anchor example did not append one row")
	}
	clickRouteComposition(t, r, ui.RoleToggleButton, "Anchor assistant messages")
	if anchoring.playback.shown != 0 || anchoring.playback.role != "assistant" || !r.HasText("No anchored messages yet") {
		t.Fatal("changing the selected anchor role did not clear and restart the transcript")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Send Message")
	clickRouteComposition(t, r, ui.RoleButton, "Send Message")
	r.Advance(160 * time.Millisecond)
	if anchoring.playback.shown != 2 || anchoring.scroll.Mode() != conversation.MessageScrollerAnchored {
		t.Fatal("the assistant turn did not anchor when selected")
	}
}

func TestCreatorMessageScrollerStreamingPeekAnimationAndStop(t *testing.T) {
	var state scrollerCompositionPreviewState
	native := ui.NewSignal(true)
	r := scrollerSourceTester(&state, native, &sourcePopupBackend{}, nil, 365, false, false)
	chooseScrollerSource(t, r, "Following the Live Edge (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Send")
	r.Advance(1300 * time.Millisecond)
	draft := state.drafts["streaming"]
	if draft.playback.partial == "" || draft.playback.shown != 1 || draft.playback.started.IsZero() {
		t.Fatal("the first reply did not build incrementally")
	}
	r.Advance(4 * time.Second)
	clickRouteComposition(t, r, ui.RoleButton, "Send")
	r.Advance(1250 * time.Millisecond)
	view := routeCompositionAccess(t, r, ui.RoleRegion, "Messages").Bounds
	r.Scroll(ui.Point{X: view.X + 20, Y: view.Y + view.H/2}, 0, -300)
	r.Advance(60 * time.Millisecond)
	readingOffset := draft.scroll.Scroll.Y()
	r.Advance(1500 * time.Millisecond)
	if draft.scroll.Mode() != conversation.MessageScrollerFree || math.Abs(float64(draft.scroll.Scroll.Y()-readingOffset)) > 1 {
		t.Fatalf("the incoming reply moved a reader who scrolled back: mode=%s %g / %g", draft.scroll.Mode(), draft.scroll.Scroll.Y(), readingOffset)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Jump to latest")
	r.Advance(time.Second)
	if draft.scroll.Mode() != conversation.MessageScrollerFollowing {
		t.Fatalf("the native jump did not rejoin the live edge: %s", draft.scroll.Mode())
	}
	popupCompositionSnapshot(t, r, "message-scroller-streaming")

	chooseScrollerSource(t, r, "Keeping Context Visible (docs)")
	slider := routeCompositionAccess(t, r, ui.RoleSlider, "Previous context peek").Bounds
	r.ClickAt(ui.Point{X: slider.X + slider.W/2, Y: slider.Y + slider.H/2})
	r.Key(0, ui.KeyEnd)
	peek := state.drafts["previous-context"]
	if signalField(&peek.playback.peek).Peek() != 128 {
		t.Fatalf("the native slider did not reach the source maximum: %g", peek.playback.peek)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Send")
	r.Advance(450 * time.Millisecond)
	if peek.scroll.Mode() != conversation.MessageScrollerAnchored || peek.scroll.Scroll.Y() <= 0 {
		t.Fatalf("the context example did not anchor the newly sent turn: %s / %g", peek.scroll.Mode(), peek.scroll.Scroll.Y())
	}
	r.Advance(900 * time.Millisecond)
	viewport := routeCompositionAccess(t, r, ui.RoleRegion, "Messages").Bounds
	nextTurn, found := r.Find(scrollerDemoRows[2].text)
	if offset := nextTurn.Y - viewport.Y; !found || offset < 165 || offset > 210 || peek.playback.partial == "" {
		t.Fatalf("the new turn did not keep the selected previous context visible: row=%v view=%v", nextTurn, viewport)
	}
	popupCompositionSnapshot(t, r, "message-scroller-previous-context")
	r.Advance(6 * time.Second)

	chooseScrollerSource(t, r, "Animating New Messages (docs)")
	chooseRouteComposition(t, r, "Animation preset", "Blur Fade")
	clickRouteComposition(t, r, ui.RoleButton, "Send Message")
	animation := state.drafts["animation"]
	if animation.playback.enterPreset != "blur-fade" || animation.playback.entered.IsZero() {
		t.Fatal("the newly sent user row did not use the chosen entrance")
	}
	r.Advance(70 * time.Millisecond)
	start := r.Image()
	offset := animation.scroll.Scroll.Y()
	r.Advance(250 * time.Millisecond)
	end := r.Image()
	bounds := routeCompositionAccess(t, r, ui.RoleRegion, "Messages").Bounds
	different := 0
	for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
		for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
			if start.At(x, y) != end.At(x, y) {
				different++
			}
		}
	}
	if different < 100 {
		t.Fatalf("the selected entrance did not change the transcript's pixels: %d", different)
	}
	popupCompositionSnapshot(t, r, "message-scroller-animation")
	if math.Abs(float64(animation.scroll.Scroll.Y()-offset)) > 1 {
		t.Fatal("the entrance changed measured scroll geometry")
	}

	chooseScrollerSource(t, r, "Message Scroller Chat (Create)")
	clickRouteComposition(t, r, ui.RoleButton, "Send")
	r.Advance(250 * time.Millisecond)
	routeCompositionAccess(t, r, ui.RoleStatus, "Thinking...")
	create := state.drafts["create-chat"]
	for frames := 0; create.playback.partial == "" && frames < 150; frames++ {
		r.Frame()
	}
	if create.playback.partial == "" {
		t.Fatal("the scripted reply did not begin streaming")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Stop")
	r.Advance(time.Second)
	if create.playback.shown != 2 || create.playback.cut[1] == "" || r.HasText(scrollerCreateRows[1].text) || !r.HasText("Status: ready") {
		t.Fatalf("Create stop did not keep only the partial reply: %+v", create.playback.cut)
	}
	popupCompositionSnapshot(t, r, "message-scroller-create-stop")
}
