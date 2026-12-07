package display

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type SpinnerProps struct {
	// Zero Size uses the source's 16 DIPs. Fluent Size/Width/Height still apply.
	Size               float32
	Label, Description string
	// Icon replaces the default Loader2 glyph and shares its size and motion.
	Icon *ui.SVG
	// Static keeps the loading cue without rotation. Reduced motion and instant
	// frames always render this same stable cue, including unrelated rebuilds.
	Static, Decorative bool
	StaticSource       func() bool
}

func Spinner(props ...SpinnerProps) ui.Element {
	p := SpinnerProps{}
	if len(props) > 0 {
		p = props[0]
	}
	return indicator.Spinner(indicator.Props{Size: p.Size, Label: p.Label, Description: p.Description, Icon: p.Icon, Static: p.Static, StaticSource: p.StaticSource, Decorative: p.Decorative})
}

type SkeletonProps struct {
	Width, Height  float32
	Circle, Static bool
	StaticSource   func() bool
}

var skeletonPulseCurve = ui.Bounce(ui.CubicBezier(.4, 0, .6, 1))

func Skeleton(p SkeletonProps) ui.Element {
	tokens := theme.TokensReader()
	h, w := p.Height, p.Width
	invalid := false
	if h == 0 {
		h = 16
	} else if h < 0 || math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) {
		h, invalid = 16, true
	}
	if w < 0 || math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
		w, invalid = 0, true
	}
	e := ui.Box().Style(s.Height(h), s.Background(func() s.Color { return tokens().Muted })).Invalid(invalid)
	if w > 0 {
		e.Style(s.Width(w))
	} else {
		e.Style(s.Width(s.Fill))
	}
	if p.Circle {
		e.Style(s.Width(h), s.Radius(h/2), s.NoShrink(true))
	} else {
		e.Style(s.Dynamic(func() s.Attr {
			t := tokens()
			switch t.Style.Normalized() {
			case theme.StyleLyra, theme.StyleSera:
				return s.Radius(0)
			case theme.StyleMaia:
				return s.Radius(t.RadiusXL())
			case theme.StyleLuma, theme.StyleRhea:
				return s.Radius(t.Radius * 1.8)
			default:
				return s.Radius(t.RadiusMD())
			}
		}))
	}
	if !p.Static || p.StaticSource != nil {
		reduced := motion.ReducedSource()
		phase := indicator.Phase(2*time.Second, skeletonPulseCurve, func() bool {
			still := p.Static
			if p.StaticSource != nil {
				still = p.StaticSource()
			}
			return still || reduced()
		})
		e.Style(s.Opacity(func() float32 { return 1 - .5*phase.Get() }))
	}
	return e
}
