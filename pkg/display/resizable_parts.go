package display

import "github.com/egoist/mygo/ui"

// ResizablePanelGroupParts exposes pane measurements and commands while mounted.
type ResizablePanelGroupParts struct {
	Root    ui.Element
	panel   func(string) (ResizablePanelState, bool)
	command func(panelCommand) bool
}

// ResizablePanelState describes a pane's measured size and collapse state.
type ResizablePanelState struct {
	Size      ResizablePanelSize
	Collapsed bool
}

type panelCommandKind uint8

const (
	panelResizeLength panelCommandKind = iota
	panelCollapse
	panelExpand
)

type panelCommand struct {
	id     string
	kind   panelCommandKind
	length panelLength
}

// Panel returns the pane's accepted percentage and last native measurement.
func (p ResizablePanelGroupParts) Panel(id string) (ResizablePanelState, bool) {
	if p.panel == nil {
		return ResizablePanelState{}, false
	}
	return p.panel(id)
}

// Resize requests a percentage of the available length along the resize axis.
func (p ResizablePanelGroupParts) Resize(id string, percentage float64) bool {
	return p.request(panelCommand{id: id, kind: panelResizeLength, length: panelLength{value: percentage, unit: "%"}})
}

// ResizeDIPs requests a native layout length along the resize axis.
func (p ResizablePanelGroupParts) ResizeDIPs(id string, size float32) bool {
	return p.request(panelCommand{id: id, kind: panelResizeLength, length: panelLength{value: float64(size), unit: "dip"}})
}

// ResizeLength requests any of the units supported by ResizablePanelSizes.
func (p ResizablePanelGroupParts) ResizeLength(id string, size ResizableLength) bool {
	length, ok := parsePanelLength(size)
	return ok && p.request(panelCommand{id: id, kind: panelResizeLength, length: length})
}

// Collapse requests the pane's collapsed size if it is collapsible.
func (p ResizablePanelGroupParts) Collapse(id string) bool {
	return p.request(panelCommand{id: id, kind: panelCollapse})
}

// Expand requests the last expanded size, or the minimum for a pane that
// started collapsed.
func (p ResizablePanelGroupParts) Expand(id string) bool {
	return p.request(panelCommand{id: id, kind: panelExpand})
}

func (p ResizablePanelGroupParts) request(command panelCommand) bool {
	return p.command != nil && p.command(command)
}

func panelCommandTarget(command panelCommand, limit panelLimit, current, previous float64, lengths panelLengthMetrics) float64 {
	switch command.kind {
	case panelCollapse:
		if limit.collapsible {
			return limit.collapsed
		}
	case panelExpand:
		if limit.collapsible && current <= limit.collapsed+1e-7 {
			target := max(limit.min, previous)
			if target == 0 {
				target = 1
			}
			return min(limit.max, target)
		}
	case panelResizeLength:
		return lengths.percent(command.length)
	}
	return current
}

func panelResizeTo(values []float64, limits []panelLimit, index int, target float64) []float64 {
	limit := limits[index]
	if limit.collapsible && target < (limit.min+limit.collapsed)/2 {
		target = limit.collapsed
	} else {
		target = min(limit.max, max(limit.min, target))
	}
	delta := target - values[index]
	boundary := index
	if index == len(values)-1 {
		boundary, delta = index-1, -delta
	}
	next := panelResize(values, limits, boundary, delta)
	if next[index] == values[index] {
		return values
	}
	return next
}

func panelDefaultAtSeparator(limits []panelLimit, boundary int) int {
	for i := boundary; i <= boundary+1; i++ {
		if limits[i].hasDefault {
			return i
		}
	}
	return -1
}
