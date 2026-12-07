package gallery

func (s *State) conversation() {
	s.conversationPreview.initialize()
	s.heading("A little conversation.", "Review a proposal, try file states and keep your notes together.")
	columns(func() { s.discussionPreview() }, func() { s.workspaceQuestions() })
	columns(func() { s.conversationFilesPreview() }, func() { s.conversationTracePreview() })
	s.componentPreview("trace", func() {
		s.traceCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.traceCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("marker", func() {
		s.markerCompositions.nativeSource = s.nativeMenus
		s.markerCompositions.view(s.Popovers, s.Config.NativeMenus, &s.toastPreview)
	})
	s.componentPreview("attachment", func() {
		s.attachmentCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.attachmentCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("bubble", func() { s.bubbleCompositions.view(s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.componentPreview("message", func() { s.messageCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("message-scroller", func() { s.scrollerCompositions.view(s.Popovers, s.Config.NativeMenus, &s.toastPreview) })
	s.componentPreview("questionnaire", func() {
		s.questionnaireCompositions.nativeSource = s.nativeMenus
		s.questionnaireCompositions.view(s.Popovers, s.Config.NativeMenus, &s.toastPreview)
	})
	s.conversationComposition()
	s.conversationPreviewDialogs()
}
func (s *State) workspaceQuestions() {
	s.workspaceQuestionnaire()
	s.questionnaireRecipes.view()
}
