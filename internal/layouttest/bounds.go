package layouttest

import "github.com/egoist/mygo/ui"

// BoundsProbe reads committed layout in tests that need to measure elements
// outside a clip or viewport. AccessInfo.Bounds reports only their visible area.
type BoundsProbe struct {
	element ui.Element
}

func (p *BoundsProbe) Bind(element ui.Element) {
	p.element = element
}

func (p *BoundsProbe) Bounds() ui.Rect {
	return p.element.Bounds()
}
