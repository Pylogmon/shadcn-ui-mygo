// Package indicator contains the shared, non-interactive loading visual used
// by display primitives, busy buttons and notifications.
package indicator

import (
	_ "embed"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

//go:embed loader-circle.svg
var loaderCircleSource []byte

var loaderCircle = ui.MustParseSVG(loaderCircleSource)

//go:embed loader.svg
var loaderSpokesSource []byte

var loaderSpokes = ui.MustParseSVG(loaderSpokesSource)

// LoaderSpokes is the Lucide Loader silhouette used by the custom example.
func LoaderSpokes() *ui.SVG { return loaderSpokes }

type Props struct {
	Size               float32
	Label, Description string
	Icon               *ui.SVG
	Static, Decorative bool
	StaticSource       func() bool
}

type spinnerIconKey struct{}

// Spinner retains native unknown-progress semantics and lets the SVG inherit
// the actual current text color, including parent controls and fluent styles.
func Spinner(p Props) ui.Element {
	size, invalid := p.Size, false
	if size == 0 {
		size = 16
	} else if size < 0 || math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
		size, invalid = 16, true
	}
	label := p.Label
	if label == "" {
		label = "Loading"
	}
	root := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Role(ui.RoleProgress).Range(0, 1, -1).
		Label(label).Description(p.Description).Invalid(invalid).AccessHidden(p.Decorative)
	icon := p.Icon
	if icon == nil {
		icon = loaderCircle
	}
	return root.Children(func() {
		glyph := ui.Icon(icon).Key(spinnerIconKey{}).Style(
			s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill),
		).IgnoreInput(true).AccessHidden(true)
		if !p.Static || p.StaticSource != nil {
			reduced := motion.ReducedSource()
			phase := Phase(time.Second, ui.Linear, func() bool {
				static := p.Static
				if p.StaticSource != nil {
					static = p.StaticSource()
				}
				return static || reduced()
			})
			glyph.Style(s.Rotate(func() float64 { return 360 * float64(phase.Get()) }))
		}
	})
}

// Phase runs a repeating animation that returns to its first pose when paused.
// Start it in the rendering window's next event loop so its first paint shows
// the initial pose, even when the component was built before the first frame.
func Phase(period time.Duration, ease ui.Easing, paused func() bool) *ui.Animated {
	c := ui.Current()
	phase := ui.NewAnimated(0, ui.Animation{Duration: period, Ease: ease})
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.Watch(paused, func(still, _ bool) {
		stop()
		if still {
			phase.Jump(0)
			return
		}
		cancel = c.After(0, func() {
			cancel = nil
			phase.Play([]ui.Keyframe{{Value: 0}, {At: period, Value: 1, Ease: ease}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		})
	})
	ui.OnCleanup(stop)
	return phase
}
