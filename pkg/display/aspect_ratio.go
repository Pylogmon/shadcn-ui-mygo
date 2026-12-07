package display

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type AspectRatioProps struct {
	Ratio       float32
	RatioSource func() float32
	// Zero Width fills the available width. Other zero bounds are unset.
	Width, MaxWidth, MaxHeight float32
	WidthSource                func() float32
	// Clip is opt-in, matching the source primitive's visible overflow.
	Clip               bool
	Label, Description string
}

func aspectFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

// AspectRatio retains the original clipped container contract.
func AspectRatio(ratio float32, content func()) ui.Element {
	return AspectRatioWith(AspectRatioProps{Ratio: ratio, Clip: true}, func() {
		if content != nil {
			content()
		}
	})
}

// AspectRatioWith keeps content in a stable native container. A ratio that is
// nonpositive, nonfinite or cannot represent a height at the requested/window
// width uses a square and exposes Invalid instead of passing infinity to layout.
func AspectRatioWith(p AspectRatioProps, content func()) ui.Element {
	window := ui.Current().Size()
	type metrics struct {
		width, maxWidth, maxHeight, ratio float32
		valid                             bool
	}
	size := ui.NewMemo(func() metrics {
		width, ratio := p.Width, p.Ratio
		if p.WidthSource != nil {
			width = p.WidthSource()
		}
		if p.RatioSource != nil {
			ratio = p.RatioSource()
		}
		m := metrics{width, p.MaxWidth, p.MaxHeight, ratio, true}
		for _, dimension := range []*float32{&m.width, &m.maxWidth, &m.maxHeight} {
			if !aspectFinite(*dimension) || *dimension < 0 {
				*dimension, m.valid = 0, false
			}
		}
		available := m.width
		if available == 0 {
			available = window.Get().Width
		}
		if m.maxWidth > 0 {
			available = min(available, m.maxWidth)
		}
		if !aspectFinite(ratio) || ratio <= 0 || float64(max(1, available))/float64(ratio) > math.MaxFloat32 {
			m.ratio, m.valid = 1, false
		}
		return m
	})
	root := ui.Box().Style(s.MinWidth(0), s.Dynamic(func() s.Attr {
		m := size.Get()
		width := s.Width(s.Fill)
		if m.width > 0 {
			width = s.Width(m.width)
		}
		maxHeight := m.maxHeight
		if maxHeight == 0 {
			maxHeight = math.MaxFloat32
		}
		if m.maxWidth > 0 {
			return s.Of(width, s.AspectRatio(m.ratio), s.MaxHeight(maxHeight), s.MaxWidth(m.maxWidth))
		}
		return s.Of(width, s.AspectRatio(m.ratio), s.MaxHeight(maxHeight))
	})).Invalid(func() bool { return !size.Get().valid })
	if p.Clip {
		root.Style(s.Overflow(s.Clip))
	}
	if p.Label != "" || p.Description != "" {
		root.Role(ui.RoleGroup).Label(p.Label).Description(p.Description)
	}
	return root.Children(func() {
		if content != nil {
			content()
		}
	})
}
