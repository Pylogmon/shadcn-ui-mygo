package display

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func panelAxisSize(size ui.Size, vertical bool) float32 {
	if vertical {
		return size.Height
	}
	return size.Width
}

func watchPanelMeasurement(pane ui.Element, props ResizablePanelProps, vertical bool, room func() float64, expected func() (float64, bool)) {
	type reading struct {
		size  ResizablePanelSize
		ready bool
	}
	var last reading
	size := pane.Size()
	ui.Watch(func() reading {
		available := room()
		percent, ready := expected()
		if available <= 0 || !ready {
			return reading{}
		}
		dips := panelAxisSize(size.Get(), vertical)
		target := available * percent / 100
		if dips == 0 && target > 0 && !pane.FocusWithin() {
			// An offscreen native group is measured before its panes are
			// arranged. Their share of the measured axis is already known.
			dips = float32(target)
		}
		if math.Abs(float64(dips)-target) > .25 {
			return reading{}
		}
		return reading{ResizablePanelSize{Percentage: percent, DIPs: dips}, true}
	}, func(next, _ reading) {
		if !next.ready || next == last {
			return
		}
		event := ResizablePanelResize{ID: props.ID, Size: next.size}
		if last.ready {
			previous := last.size
			event.Previous = &previous
		}
		last = next
		props.OnResize(event)
	})
}
