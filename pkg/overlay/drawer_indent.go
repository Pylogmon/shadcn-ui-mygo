package overlay

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// DrawerIndentProps customizes the page pose when a drawer is fully open.
// Scale defaults to .96. Lift and Radius are in DIPs, and default to 12
// and the theme's extra-large radius. A pointer to zero disables either.
type DrawerIndentProps struct {
	Scale        float32
	Lift, Radius *float32
}

type drawerIndentScopeKey struct{}

type drawerIndentFrame struct {
	progress         float32
	active, tracking bool
	styles           []func(*drawerIndentFrame)
}

func drawerIndentScope(c *ui.Context) **drawerIndentFrame {
	return ui.Local(c.Root(), drawerIndentScopeKey{}, func() *drawerIndentFrame { return nil })
}

// DrawerProvider coordinates indented page surfaces and Drawers built by
// content. Nested providers control their own surfaces independently.
func DrawerProvider(c *ui.Context, content func()) {
	if content == nil {
		return
	}
	scope := drawerIndentScope(c)
	previous := *scope
	frame := drawerIndentFrame{}
	*scope = &frame
	defer func() { *scope = previous }()
	content()
	for _, style := range frame.styles {
		style(&frame)
	}
}

func (f *drawerIndentFrame) track(progress float32) {
	f.tracking = true
	f.progress = max(f.progress, progress)
}

func (f *drawerIndentFrame) pose(e ui.Element) float32 {
	if f.tracking && !f.active {
		return e.Jump("drawer-indent", f.progress)
	}
	target := float32(0)
	if f.active {
		target = 1
	}
	// A shared target preserves the page pose through drawer replacement.
	return e.AnimateWith("drawer-indent", target, 450*time.Millisecond, motion.EaseOut)
}

// DrawerIndentBackground paints the exposed area beneath DrawerIndent.
// Render it in the same parent as the page. It accepts no pointer or focus.
func DrawerIndentBackground(c *ui.Context) ui.Element {
	e := ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).ZIndex(-1).
		Background(theme.TokensOf(c).Muted).IgnoreInput(true).AccessHidden(true).Opacity(0)
	if frame := *drawerIndentScope(c); frame != nil {
		frame.styles = append(frame.styles, func(f *drawerIndentFrame) { e.Opacity(f.pose(e)) })
	}
	return e
}

// DrawerIndent wraps page content that follows the nearest provider's drawers.
// Its layout and child state stay in place while its painted pose changes.
func DrawerIndent(c *ui.Context, p DrawerIndentProps, content func()) ui.Element {
	t := theme.TokensOf(c)
	e := ui.Column(c).MinWidth(0).Background(t.Background).Clip()
	if frame := *drawerIndentScope(c); frame != nil {
		scale := p.Scale
		if !drawerFinite(scale) || scale <= 0 || scale > 1 {
			scale = .96
		}
		lift, radius := modalSpace(p.Lift, 12), modalSpace(p.Radius, t.RadiusXL())
		frame.styles = append(frame.styles, func(f *drawerIndentFrame) {
			progress := f.pose(e)
			if progress > 0 {
				factor := 1 - (1-scale)*progress
				e.TransformOrigin(.5, 0).Scale(factor, factor).Translate(0, -lift*progress).Radius(radius * progress)
			}
		})
	}
	if content != nil {
		e.Children(content)
	}
	return e
}
