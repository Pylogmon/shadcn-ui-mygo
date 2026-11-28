package display

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ResizableLength is a panel length. A bare number or % is a share of the
// group. px and dip are native DIPs, em is the scoped theme's font size, rem
// is 16 DIPs, and vw and vh use the window's content size. em and rem follow
// the system text scale.
type ResizableLength string

// ResizablePanelSizes overrides the corresponding percentage fields when set.
// An empty length uses the existing percentage field. Use "0%" for an
// explicit zero.
type ResizablePanelSizes struct {
	Default, Min, Max, Collapsed ResizableLength
}

type panelLength struct {
	value float64
	unit  string
}

func parsePanelLength(length ResizableLength) (panelLength, bool) {
	raw := strings.TrimSpace(string(length))
	unit := "%"
	number := raw
	for _, suffix := range []string{"%", "px", "dip", "rem", "em", "vw", "vh"} {
		if strings.HasSuffix(raw, suffix) {
			number, unit = strings.TrimSuffix(raw, suffix), suffix
			break
		}
	}
	value, err := strconv.ParseFloat(number, 64)
	return panelLength{value: value, unit: unit}, err == nil && panelFinite(value) && value >= 0
}

type panelLengthMetrics struct {
	room, em, rem, vw, vh float64
}

type panelRoomKey struct {
	width, height float32
	separators    int
	vertical      bool
}

func measurePanelLengths(c *ui.Context, room float64, key panelRoomKey) panelLengthMetrics {
	scale, font := float64(c.Preferences().TextScale), float64(14)
	if native := c.Theme(); native != nil && panelFinite(float64(native.FontSize)) && native.FontSize > 0 {
		font = float64(native.FontSize)
	}
	if !panelFinite(scale) || scale <= 0 {
		scale = 1
	}
	return panelLengthMetrics{
		room: room, em: font * scale, rem: 16 * scale,
		vw: float64(key.width) / 100, vh: float64(key.height) / 100,
	}
}

func panelStartingSizes(panels []ResizablePanelProps, limits []panelLimit, layout *ResizableLayout, collapsed map[string]float64) []float64 {
	values := make([]float64, len(panels))
	useRemaining, missing := false, 0
	total := float64(0)
	for i, pane := range panels {
		useRemaining = useRemaining || pane.Sizes.Default != ""
		var value float64
		var exists bool
		if layout != nil {
			value, exists = (*layout)[pane.ID]
		}
		if !exists || !panelFinite(value) {
			if !limits[i].hasDefault {
				values[i] = math.NaN()
				missing++
				continue
			}
			value = limits[i].defaultSize
		} else if previous, matched := collapsed[pane.ID]; matched && previous == value && limits[i].collapsible {
			value = limits[i].collapsed
		}
		values[i] = max(0, min(100, value))
		total += values[i]
	}
	if missing > 0 {
		share := 100 / float64(len(panels))
		if useRemaining {
			share = max(0, 100-total) / float64(missing)
		}
		for i, value := range values {
			if math.IsNaN(value) {
				values[i] = share
			}
		}
	}
	return values
}

func (m panelLengthMetrics) percent(length panelLength) float64 {
	factor := float64(1)
	switch length.unit {
	case "%":
		return length.value
	case "em":
		factor = m.em
	case "rem":
		factor = m.rem
	case "vw":
		factor = m.vw
	case "vh":
		factor = m.vh
	}
	if m.room <= 0 {
		return 0
	}
	return (factor / m.room) * length.value * 100
}
