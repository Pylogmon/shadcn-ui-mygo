package indicator

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// ChevronDown is the shared decorative select indicator. Both its layout box
// and SVG glyph use 16 DIPs, independently of an ancestor's font or line height.
// The vector inherits the caller's current color.
func ChevronDown() ui.Element {
	return ui.Icon(chevronDown).Style(s.Width(16), s.Height(16), s.FontSize(16), s.NoShrink(true), s.AlignSelf(s.Center)).IgnoreInput(true).AccessHidden(true)
}
