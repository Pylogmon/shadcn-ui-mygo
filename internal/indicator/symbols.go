package indicator

import (
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed check.svg
var checkSource []byte

//go:embed x.svg
var closeSource []byte

var checkIcon = ui.MustParseSVG(checkSource)
var closeIcon = ui.MustParseSVG(closeSource)

// Check is the fixed-size decorative selection indicator.
func Check() ui.Element { return symbol(checkIcon) }

// Close is the fixed-size decorative clear/remove indicator.
func Close() ui.Element { return symbol(closeIcon) }

func symbol(icon *ui.SVG) ui.Element {
	return ui.Icon(icon).Style(s.Width(16), s.Height(16), s.FontSize(16), s.NoShrink(true), s.AlignSelf(s.Center)).
		IgnoreInput(true).AccessHidden(true)
}
