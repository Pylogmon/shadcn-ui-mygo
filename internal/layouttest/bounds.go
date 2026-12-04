package layouttest

import "github.com/egoist/mygo/ui"

// BoundsProbe reads committed layout in tests that need to measure elements
// outside a clip or viewport. Tester.Access reports only their visible area.
type BoundsProbe struct {
	context *ui.Context
	handle  ui.Handle
}

func (p *BoundsProbe) Bind(c *ui.Context, element ui.Element) {
	p.context = c
	element.Bind(&p.handle)
}

func (p *BoundsProbe) Bounds() ui.Rect {
	return p.handle.Bounds(p.context)
}
