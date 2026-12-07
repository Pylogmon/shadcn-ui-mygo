package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
)

func conversationPreviewTester(s *State, part string) *ui.Tester {
	s.selectPreview(s.Page)
	return ui.NewTesterWith(func() {
		s.Theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(20)).Children(func() {
			ui.Button("Page focus anchor")
			ui.DynamicOn(signalField(&s.previewIndex).Get, func(index int) {
				if pages[index].Key != "conversation" {
					ui.Text("Another preview")
					return
				}
				switch part {
				case "discussion":
					s.discussionPreview()
				case "files":
					s.conversationFilesPreview()
				case "trace":
					s.conversationTracePreview()
				default:
					s.conversation()
					return
				}
				s.conversationPreviewDialogs()
			})
		})
	}, 1100, 850, ui.TesterOptions{ReduceMotion: s.Config.ReduceMotion})
}

func TestCreatorConversationReactionReplyAndNotesPersistAcrossPages(t *testing.T) {
	s := New()
	s.Page = "conversation"
	s.Config.ReduceMotion = true
	r := conversationPreviewTester(s, "discussion")
	advancedClick(t, r, "Helpful 3")
	if !signalField(&s.conversationPreview.helpful).Peek() || !advancedAccess(t, r, ui.RoleToggleButton, "Helpful 4").Checked {
		t.Fatal("actual native reaction did not update controlled pressed state")
	}
	advancedClick(t, r, "Conversation reply")
	r.Type("I'll check the keyboard path.")
	if signalField(&s.conversationPreview.reply).Peek() != "I'll check the keyboard path." || !r.HasText("I'll check the keyboard path.") {
		t.Fatal("native reply edit did not update the composed ghost bubble")
	}
	advancedClick(t, r, "Open review notes")
	if !signalField(&s.conversationPreview.notesOpen).Peek() {
		t.Fatal("native bubble content did not open its sheet")
	}
	advancedClick(t, r, "Review notes editor")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Verify labels and focus in dark mode.")
	advancedClick(t, r, "Save review notes")
	r.Advance(300 * time.Millisecond)
	if signalField(&s.conversationPreview.notesOpen).Peek() || signalField(&s.conversationPreview.reviewNote).Peek() != "Verify labels and focus in dark mode." {
		t.Fatal("sheet native edit/save callback failed")
	}
	s.selectPreview("display")
	r.Frame()
	s.selectPreview("conversation")
	r.Frame()
	if !signalField(&s.conversationPreview.helpful).Peek() || !r.HasText("Helpful 4") || signalField(&s.conversationPreview.reply).Peek() == "" || signalField(&s.conversationPreview.reviewNote).Peek() == "" {
		t.Fatal("conversation state was kept in a discarded frame/local")
	}
}
func TestCreatorAttachmentCancelRetryCompleteAreApplicationStateAndOpenRealDialog(t *testing.T) {
	s := New()
	s.Page = "conversation"
	s.Config.ReduceMotion = true
	r := conversationPreviewTester(s, "files")
	advancedClick(t, r, "Cancel audit-report.pdf")
	if signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentError || !r.HasText("Transfer canceled. You can retry the report.") {
		t.Fatal("native cancel did not change the application model")
	}
	advancedClick(t, r, "Retry audit-report.pdf")
	if signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentUploading || signalField(&s.conversationPreview.fileProgress).Peek() != .25 {
		t.Fatal("retry did not restart the application progress model")
	}
	advancedClick(t, r, "Complete transfer")
	if signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentDone || signalField(&s.conversationPreview.fileProgress).Peek() != 1 || !r.HasText("Report transfer complete.") {
		t.Fatal("completion did not follow the current application state")
	}
	advancedClick(t, r, "Preview report")
	advancedAccess(t, r, ui.RoleDialog, "Report preview")
	if !r.HasText("audit-report.json") {
		t.Fatal("attachment callback did not compose the native code preview")
	}
	advancedClick(t, r, "Close report preview")
	r.Advance(300 * time.Millisecond)
	if signalField(&s.conversationPreview.previewOpen).Peek() {
		t.Fatal("dialog close did not update the controlled model")
	}
	s.selectPreview("themes")
	r.Frame()
	s.selectPreview("conversation")
	r.Frame()
	if signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentDone {
		t.Fatal("file transfer state disappeared across preview pages")
	}
}
func TestCreatorAttachmentFiveStatesSizingOrientationAndRemoveRestore(t *testing.T) {
	s := New()
	s.Page = "conversation"
	s.Config.ReduceMotion = true
	r := conversationPreviewTester(s, "files")
	for _, choice := range []struct{ label, state string }{{"Idle", conversation.AttachmentIdle}, {"Uploading", conversation.AttachmentUploading}, {"Processing", conversation.AttachmentProcessing}, {"Failed", conversation.AttachmentError}, {"Done", conversation.AttachmentDone}} {
		advancedClick(t, r, choice.label)
		if signalField(&s.conversationPreview.fileState).Peek() != choice.state {
			t.Fatalf("state %q was only a display value", choice.label)
		}
	}
	advancedClick(t, r, "Vertical files")
	advancedClick(t, r, "Extra small size")
	if s.conversationPreview.orientation() != ui.Vertical || s.conversationPreview.size() != conversation.AttachmentExtraSmall {
		t.Fatal("presentation choices did not reach public attachment props")
	}
	group := advancedAccess(t, r, ui.RoleScroll, "Review attachments")
	if group.Bounds.H != 190 {
		t.Fatalf("vertical strip did not resize actual viewport: %+v", group.Bounds)
	}
	advancedClick(t, r, "Remove audit-report.pdf")
	if !signalField(&s.conversationPreview.reportRemoved).Peek() {
		t.Fatal("remove callback failed")
	}
	advancedClick(t, r, "Restore report")
	if signalField(&s.conversationPreview.reportRemoved).Peek() || signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentIdle {
		t.Fatal("restore did not rebuild caller-owned attachment")
	}
	s.selectPreview("controls")
	r.Frame()
	s.selectPreview("conversation")
	r.Frame()
	if signalField(&s.conversationPreview.fileSize).Peek() != "xs" || signalField(&s.conversationPreview.fileOrientation).Peek() != "vertical" {
		t.Fatal("attachment presentation settings did not persist")
	}
}
func TestCreatorTraceNativeEditingStatusesReferenceAndCrossPageState(t *testing.T) {
	s := New()
	s.Page = "conversation"
	s.Config.ReduceMotion = true
	r := conversationPreviewTester(s, "trace")
	advancedClick(t, r, "Review accessibility")
	advancedClick(t, r, "Review note")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Add a visible focus treatment.")
	if signalField(&s.conversationPreview.reviewNote).Peek() != "Add a visible focus treatment." {
		t.Fatal("Trace detail used a fake editor or lost its application value")
	}
	advancedClick(t, r, "Report a problem")
	if signalField(&s.conversationPreview.traceStatus).Peek() != conversation.Error {
		t.Fatal("error action did not update TraceStatus")
	}
	advancedClick(t, r, "Finish review")
	if signalField(&s.conversationPreview.traceStatus).Peek() != conversation.Complete {
		t.Fatal("done action did not update TraceStatus")
	}
	advancedClick(t, r, "Resume review")
	if signalField(&s.conversationPreview.traceStatus).Peek() != conversation.Running {
		t.Fatal("resume action did not restore running status")
	}
	advancedClick(t, r, "Open shadcn reference")
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != "https://ui.shadcn.com/create" {
		t.Fatalf("Trace URL bypassed native Link: %v", urls)
	}
	s.selectPreview("text-layout")
	r.Frame()
	s.selectPreview("conversation")
	r.Frame()
	if !s.conversationPreview.trace.Expanded["accessibility"].Peek() || advancedAccess(t, r, ui.RoleTextField, "Review note").Value != "Add a visible focus treatment." {
		t.Fatal("Trace disclosure/editor state did not survive preview navigation")
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reduced conversation preview left shader or disclosure animation running")
	}
}

func TestCreatorConversationUnmountClosesTransientModalsWithoutReplayingOldFocus(t *testing.T) {
	for _, part := range []string{"discussion", "files"} {
		t.Run(part, func(t *testing.T) {
			s := New()
			s.Page = "conversation"
			s.Config.ReduceMotion = true
			r := conversationPreviewTester(s, part)
			opener := "Open review notes"
			if part == "files" {
				opener = "Preview report"
				signalField(&s.conversationPreview.fileState).Set(conversation.AttachmentDone)
				r.Frame()
			}
			advancedClick(t, r, opener)
			s.selectPreview("display")
			r.Frame()
			if signalField(&s.conversationPreview.notesOpen).Peek() || signalField(&s.conversationPreview.previewOpen).Peek() || s.conversationPreview.notesReturn.Valid() {
				t.Fatal("page teardown retained a transient modal or its unmounted return target")
			}
			advancedClick(t, r, "Page focus anchor")
			r.Advance(300 * time.Millisecond)
			s.selectPreview("conversation")
			r.Frame()
			r.Advance(300 * time.Millisecond)
			if !r.Focused("Page focus anchor") {
				t.Fatal("rebinding a previous page opener replayed a stale modal focus request")
			}
			if _, ok := r.AccessByRole(ui.RoleDialog, "Review notes"); ok {
				t.Fatal("leaving and returning reopened the notes sheet")
			}
			if _, ok := r.AccessByRole(ui.RoleDialog, "Report preview"); ok {
				t.Fatal("leaving and returning reopened the report dialog")
			}
		})
	}
}

func TestCreatorConversationIsReachableByComponentSearch(t *testing.T) {
	for _, query := range []string{"Bubble", "Attachment", "Trace", "Message", "Questionnaire"} {
		t.Run(query, func(t *testing.T) {
			s := New()
			s.Config.ReduceMotion = true
			r := ui.NewTester(s.View, 1280, 900)
			advancedClick(t, r, "Search components")
			r.Advance(200 * time.Millisecond)
			r.Type(query)
			r.Key(0, ui.KeyEnter)
			r.Advance(200 * time.Millisecond)
			if s.Page != "conversation" || signalField(&s.Command).Peek() || !r.HasText("Project discussion") {
				t.Fatalf("%s search did not reach the real conversation Gallery", query)
			}
		})
	}
}

func TestCreatorConversationNormalModalCloseRestoresMountedOpener(t *testing.T) {
	for _, path := range []string{"bubble sheet", "trace sheet", "horizontal report", "vertical report"} {
		t.Run(path, func(t *testing.T) {
			s := New()
			s.Page, s.Config.ReduceMotion = "conversation", true
			part, opener, closer := "discussion", "Open review notes", "Save review notes"
			if path == "trace sheet" {
				part, opener = "trace", "Open notes sheet"
			} else if path == "horizontal report" || path == "vertical report" {
				part, opener, closer = "files", "Preview report", "Close report preview"
			}
			r := conversationPreviewTester(s, part)
			if path == "trace sheet" {
				advancedClick(t, r, "Review accessibility")
			} else if part == "files" {
				advancedClick(t, r, "Complete transfer")
				if path == "vertical report" {
					advancedClick(t, r, "Vertical files")
				}
			}
			advancedClick(t, r, opener)
			advancedClick(t, r, closer)
			r.Advance(300 * time.Millisecond)
			if !r.Focused(opener) {
				t.Fatalf("normal modal close lost still-mounted native opener %q", opener)
			}
		})
	}
}

func TestCreatorConversationTransientOwnerDuringExitDoesNotReopenOrStealFocus(t *testing.T) {
	for _, part := range []string{"discussion", "trace", "files"} {
		t.Run(part, func(t *testing.T) {
			s := New()
			s.Page = "conversation"
			r := conversationPreviewTester(s, part)
			opener, closer := "Open review notes", "Save review notes"
			if part == "trace" {
				advancedClick(t, r, "Review accessibility")
				r.Advance(250 * time.Millisecond)
				opener = "Open notes sheet"
			} else if part == "files" {
				advancedClick(t, r, "Complete transfer")
				opener, closer = "Preview report", "Close report preview"
			}
			advancedClick(t, r, opener)
			r.Advance(250 * time.Millisecond)
			advancedClick(t, r, closer)
			r.Advance(25 * time.Millisecond)
			s.selectPreview("controls")
			r.Frame()
			advancedClick(t, r, "Page focus anchor")
			r.Advance(400 * time.Millisecond)
			s.selectPreview("conversation")
			r.Frame()
			r.Advance(400 * time.Millisecond)
			if !r.Focused("Page focus anchor") || signalField(&s.conversationPreview.notesOpen).Peek() || signalField(&s.conversationPreview.previewOpen).Peek() {
				t.Fatal("leaving during real exit replayed a modal or pending opener focus")
			}
		})
	}
}

func conversationReveal(t *testing.T, r *ui.Tester, label string) ui.Rect {
	t.Helper()
	for attempt := 0; attempt < 4; attempt++ {
		target, ok := r.Find(label)
		if !ok {
			t.Fatalf("missing real Gallery label %q", label)
		}
		panel, ok := r.AccessByRole(ui.RoleRegion, "Messages & questions")
		if !ok {
			t.Fatal("missing actual Gallery scroll panel")
		}
		if target.H == 0 {
			r.Frame()
			continue
		}
		if target.Y >= panel.Bounds.Y && target.Y+target.H <= panel.Bounds.Y+panel.Bounds.H {
			return target
		}
		delta := target.Y + target.H/2 - panel.Bounds.Y - panel.Bounds.H/2
		r.Scroll(ui.Point{X: panel.Bounds.X + panel.Bounds.W - 12, Y: panel.Bounds.Y + panel.Bounds.H/2}, 0, delta)
	}
	target, _ := r.Find(label)
	t.Fatalf("native Gallery viewport could not reveal %q at%v", label, target)
	return ui.Rect{}
}

func TestCreatorConversationWholePageNarrowCardsKeepActionsInside(t *testing.T) {
	for _, width := range []int{500, 1100, 1450} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			s := New()
			s.Page, s.Config.ReduceMotion = "conversation", true
			r := ui.NewTester(s.View, float32(width), 900)
			conversationReveal(t, r, "Vertical files")
			advancedClick(t, r, "Vertical files")
			conversationReveal(t, r, "Remove audit-report.pdf")
			card, ok := r.AccessByRole(ui.RoleGroup, "audit-report.pdf")
			if !ok || card.Bounds.W != 120 {
				t.Fatalf("source vertical card was not120: %+v", card)
			}
			for _, label := range []string{"Cancel audit-report.pdf", "Remove audit-report.pdf"} {
				button, ok := r.AccessByRole(ui.RoleButton, label)
				if !ok || button.Bounds.X < card.Bounds.X || button.Bounds.X+button.Bounds.W > card.Bounds.X+card.Bounds.W || button.Bounds.Y < card.Bounds.Y || button.Bounds.Y+button.Bounds.H > card.Bounds.Y+card.Bounds.H {
					t.Fatalf("real vertical action escaped120 card: %q card=%v button=%v", label, card.Bounds, button.Bounds)
				}
			}
			advancedClick(t, r, "Cancel audit-report.pdf")
			conversationReveal(t, r, "Retry audit-report.pdf")
			advancedClick(t, r, "Retry audit-report.pdf")
			conversationReveal(t, r, "Preview report")
			advancedClick(t, r, "Preview report")
			advancedAccess(t, r, ui.RoleDialog, "Report preview")
			advancedClick(t, r, "Close report preview")
			if !r.Focused("Preview report") {
				t.Fatal("whole-page vertical preview did not restore external native opener")
			}
		})
	}
}

func TestCreatorConversationActualPageTraceIMEAndStateSurviveNavigation(t *testing.T) {
	s := New()
	s.Page, s.Config.ReduceMotion = "conversation", true
	r := ui.NewTester(s.View, 1100, 900)
	conversationReveal(t, r, "Review accessibility")
	advancedClick(t, r, "Review accessibility")
	conversationReveal(t, r, "Review note")
	// The outer scrolling viewport admits the revealed field on its next layout.
	r.Frame()
	advancedClick(t, r, "Review note")
	r.Key(ui.Cmd, ui.KeyA)
	r.Compose("文", 1)
	r.Compose("文档", 2)
	r.Type("文档")
	if signalField(&s.conversationPreview.reviewNote).Peek() != "文档" {
		t.Fatalf("actual full-page native composition failed: %q", s.conversationPreview.reviewNote)
	}
	s.selectPreview("themes")
	r.Frame()
	s.selectPreview("conversation")
	r.Frame()
	conversationReveal(t, r, "Review note")
	if advancedAccess(t, r, ui.RoleTextField, "Review note").Value != "文档" || !s.conversationPreview.trace.Expanded["accessibility"].Peek() || signalField(&s.conversationPreview.fileState).Peek() != conversation.AttachmentUploading {
		t.Fatal("actual page navigation discarded source widget model state")
	}
	r.Advance(300 * time.Millisecond)
	if r.FrameRequested() {
		t.Fatal("reduced whole-page widgets did not become idle")
	}
}
