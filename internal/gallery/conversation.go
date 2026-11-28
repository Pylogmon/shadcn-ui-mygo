package gallery

import (
	"github.com/egoist/mygo/ui"
)

func (s *State) conversation(c *ui.Context) {
	s.conversationPreview.initialize()
	s.heading(c, "A little conversation.", "Review a proposal, try file states and keep your notes together.")
	columns(c, func() { s.discussionPreview(c) }, func() { s.workspaceQuestions(c) })
	columns(c, func() { s.conversationFilesPreview(c) }, func() { s.conversationTracePreview(c) })
	s.componentPreview(c, "trace", func() { s.traceCompositions.view(c, s.Popovers, s.Config.NativeMenus) })
	s.componentPreview(c, "marker", func() { s.markerCompositions.view(c, s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.componentPreview(c, "attachment", func() { s.attachmentCompositions.view(c, s.Popovers, s.Config.NativeMenus) })
	s.componentPreview(c, "bubble", func() { s.bubbleCompositions.view(c, s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.componentPreview(c, "message", func() { s.messageCompositions.view(c, s.Popovers, s.Config.NativeMenus) })
	s.componentPreview(c, "message-scroller", func() { s.scrollerCompositions.view(c, s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.componentPreview(c, "questionnaire", func() { s.questionnaireCompositions.view(c, s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.conversationComposition(c)
	s.conversationPreviewDialogs(c)
}
func (s *State) workspaceQuestions(c *ui.Context) {
	s.workspaceQuestionnaire(c)
	s.questionnaireRecipes.view(c)
}
