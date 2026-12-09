// Package tooltip shares tooltip routing between compound controls, desktop
// hosts and overlay.
package tooltip

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

var renderers sync.Map // map[*ui.Context]func(ui.Element, string) error

// Bind supplies the native tooltip renderer for the lifetime of this view.
func Bind(show func(ui.Element, string) error) {
	c := ui.Current()
	if show == nil {
		renderers.Delete(c)
		return
	}
	renderers.Store(c, show)
	ui.OnCleanup(func() { renderers.Delete(c) })
}

func Show(anchor ui.Element, text string) {
	if text == "" {
		return
	}
	if show, ok := renderers.Load(ui.Current()); ok {
		if err := show.(func(ui.Element, string) error)(anchor, text); err != nil {
			anchor.Description(err.Error())
		}
		return
	}
	InWindow(anchor, text, nil, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6}, nil)
}

// Hover tracks pointer hover independently from focus and touch contacts.
func Hover(anchor ui.Element) func() bool {
	c := ui.Current()
	over, touch := ui.NewSignal(false), ui.NewSignal(false)
	anchor.OnHover(func(in bool) {
		over.Set(in)
		if !in {
			touch.Set(false)
		}
	}).OnTouch(func(contact ui.Touch) {
		if contact.Phase == ui.TouchBegan {
			touch.Set(true)
		}
	}).OnPointer(func(event ui.PointerEvent) {
		if event.Kind == ui.PointerPress {
			touch.Set(event.Pointer == ui.PointerTouch)
		}
	})
	return func() bool {
		return c.Preferences().AnyHover() && over.Get() && !touch.Get()
	}
}

type tip struct {
	open *ui.Signal[bool]
}

type tipGroup struct {
	hover, focus, active *tip
	timer                func()
	count                int
}

var groups sync.Map // map[*ui.Context]*tipGroup

func (g *tipGroup) update(c *ui.Context) {
	next := g.hover
	if next == nil {
		next = g.focus
	}
	if g.active == next {
		return
	}
	delay := c.Theme().TooltipDelay
	if delay == 0 {
		delay = 700 * time.Millisecond
	}
	if g.active != nil {
		if g.active.open.Peek() {
			delay = 0
		}
		g.active.open.Set(false)
	}
	if g.timer != nil {
		g.timer()
		g.timer = nil
	}
	g.active = next
	if next != nil {
		if delay <= 0 {
			next.open.Set(true)
		} else {
			g.timer = c.After(delay, func() {
				g.timer = nil
				next.open.Set(true)
			})
		}
	}
}

func (g *tipGroup) dismiss(t *tip) {
	if g.active != t {
		return
	}
	if g.timer != nil {
		g.timer()
		g.timer = nil
	}
	t.open.Set(false)
}

// InWindow describes the anchor and builds the bubble only while it is open.
func InWindow(anchor ui.Element, text string, hoverOnly func() bool, place ui.Placement, configure func(ui.Element)) {
	if text == "" {
		return
	}
	InWindowSource(anchor, func() string { return text }, hoverOnly, place, configure)
}

// InWindowSource keeps the tooltip text and accessible description in sync.
func InWindowSource(anchor ui.Element, text func() string, hoverOnly func() bool, place ui.Placement, configure func(ui.Element)) {
	c := ui.Current()
	anchor.Description(text)
	hovered := Hover(anchor)
	value, _ := groups.LoadOrStore(c, &tipGroup{})
	group := value.(*tipGroup)
	group.count++
	t := &tip{open: ui.NewSignal(false)}
	ui.Watch(func() bool { return hovered() && text() != "" }, func(over, _ bool) {
		if over {
			group.hover = t
		} else if group.hover == t {
			group.hover = nil
		}
		group.update(c)
	})
	ui.Watch(func() bool { return (hoverOnly == nil || !hoverOnly()) && anchor.FocusVisible() && text() != "" }, func(focused, _ bool) {
		if focused {
			group.focus = t
		} else if group.focus == t {
			group.focus = nil
		}
		group.update(c)
	})
	anchor.OnPointer(func(event ui.PointerEvent) {
		if event.Kind == ui.PointerPress {
			group.dismiss(t)
		}
	})
	ui.OnCleanup(func() {
		if group.hover == t {
			group.hover = nil
		}
		if group.focus == t {
			group.focus = nil
		}
		if group.active == t {
			if group.timer != nil {
				group.timer()
				group.timer = nil
			}
			group.active = nil
		}
		group.count--
		if group.count == 0 {
			groups.Delete(c)
		}
	})
	ui.Show(t.open, func() {
		// An attached layer owns pointer hits in its entire layout box,
		// even with IgnoreInput. A passive window layer lets a tooltip
		// appear over another target without taking away that target's hover.
		direction := c.Direction()
		anchor.Children(func() { direction = c.Direction() })
		anchorRect := ui.NewSignal(anchor.Bounds())
		ui.Overlay(func() {
			panel := ui.Column().IgnoreInput(true).PassThrough(true).
				Style(s.Position(s.Absolute), s.MaxWidth(func() float32 { return max(1, min(320, c.Size().Get().Width-16)) }), motion.Popup()).
				OverlayShortcut(0, ui.KeyEscape, func() { group.dismiss(t) })
			size := panel.Size()
			position := ui.NewMemo(func() ui.Point {
				return tooltipPosition(anchorRect.Get(), size.Get(), c.Size().Get(), place, direction)
			})
			panel.Style(s.Left(func() float32 { return position.Get().X }), s.Top(func() float32 { return position.Get().Y })).Draw(func(_ *ui.Painter, _ ui.Rect) {
				if current := anchor.Bounds(); anchorRect.Peek() != current {
					anchorRect.Set(current)
				}
			})
			if configure != nil {
				configure(panel)
			}
			Bubble(panel, func() { ui.Text(text) })
		})
	})
}

func tooltipPosition(a ui.Rect, size, window ui.Size, place ui.Placement, direction ui.Direction) ui.Point {
	const margin = 8
	align := func(start, extent, length float32, mirror bool) float32 {
		if place.Align == s.Center {
			return start + (extent-length)/2
		}
		if (place.Align == s.End) != mirror {
			return start + extent - length
		}
		return start
	}
	edge := func(start, end, length, available float32, after bool) float32 {
		before, beyond := start-margin, available-end-margin
		if after && length+place.Offset > beyond && before > beyond {
			after = false
		} else if !after && length+place.Offset > before && beyond > before {
			after = true
		}
		if after {
			return end + place.Offset
		}
		return start - length - place.Offset
	}
	var x, y float32
	if place.Side == ui.SideLeft || place.Side == ui.SideRight {
		x = edge(a.X, a.X+a.W, size.Width, window.Width, place.Side == ui.SideRight)
		y = align(a.Y, a.H, size.Height, false)
	} else {
		x = align(a.X, a.W, size.Width, direction == ui.RightToLeft)
		y = edge(a.Y, a.Y+a.H, size.Height, window.Height, place.Side != ui.SideTop)
	}
	return ui.Point{X: min(max(margin, x), max(margin, window.Width-size.Width-margin)),
		Y: min(max(margin, y), max(margin, window.Height-size.Height-margin))}
}
