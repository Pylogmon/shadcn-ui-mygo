package display

import "github.com/egoist/mygo/ui"

type panelMeasurementKey struct{}
type panelMeasurementOverlayKey uint64

type panelSizeReading struct {
	id       string
	size     ResizablePanelSize
	measured bool
}

type panelMeasurement struct {
	pane   ui.Element
	id     string
	last   *panelSizeReading
	notify func(ResizablePanelResize)
}

func observePanelSize(pane ui.Element, props ResizablePanelProps) panelMeasurement {
	last := ui.Local(pane, panelMeasurementKey{}, func() panelSizeReading { return panelSizeReading{} })
	if last.measured && last.id != props.ID {
		*last = panelSizeReading{}
	}
	return panelMeasurement{pane: pane, id: props.ID, last: last, notify: props.OnResize}
}

func panelAxisLength(bounds ui.Rect, vertical bool) float32 {
	if vertical {
		return bounds.H
	}
	return bounds.W
}

func panelGroupRoom(bounds ui.Rect, separators int, vertical bool) float64 {
	return max(0, float64(panelAxisLength(bounds, vertical))-float64(separators))
}

func watchPanelMeasurements(c *ui.Context, group ui.Element, measurements []panelMeasurement, separators int, vertical bool, syncRoom func(float64) bool) {
	if len(measurements) == 0 && syncRoom == nil {
		return
	}
	services := c.Services()
	// At paint time the layout boxes are available, including for groups
	// clipped out of a scrolling container. The overlay carries no visuals or input.
	ui.Overlay(c, func() {
		ui.Box(c.Key(panelMeasurementOverlayKey(group.ID()))).Absolute().Left(0).Top(0).Size(1, 1).
			Role(ui.RoleNone).AccessHidden(true).IgnoreInput(true).PassThrough().Draw(func(_ *ui.Painter, _ ui.Rect) {
			room := panelGroupRoom(group.LayoutBounds(), separators, vertical)
			if syncRoom != nil && syncRoom(room) {
				services.Invalidate()
				return
			}
			if reportPanelMeasurements(measurements, room, vertical) {
				services.Invalidate()
			}
		})
	})
}

func reportPanelMeasurements(measurements []panelMeasurement, room float64, vertical bool) bool {
	changed := false
	for _, measurement := range measurements {
		size := ResizablePanelSize{DIPs: panelAxisLength(measurement.pane.LayoutBounds(), vertical)}
		if room > 0 {
			size.Percentage = min(100, max(0, 100*float64(size.DIPs)/room))
		}
		if measurement.last.measured && measurement.last.size == size {
			continue
		}
		event := ResizablePanelResize{ID: measurement.id, Size: size}
		if measurement.last.measured {
			previous := measurement.last.size
			event.Previous = &previous
		}
		*measurement.last = panelSizeReading{id: measurement.id, size: size, measured: true}
		measurement.notify(event)
		changed = true
	}
	return changed
}
