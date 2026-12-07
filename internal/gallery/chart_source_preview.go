package gallery

// The source directory complements the existing interactive explorers. Its
// state belongs to this Gallery draft; menu/theme scopes remain outside it.
func (s *State) chartSourcePreview() {
	s.chartCatalogue.Initialize()
	s.chartCatalogue.Translate = tr
	s.componentPreview("chart", func() { s.chartCatalogue.View() })
}
