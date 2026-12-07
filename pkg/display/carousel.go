package display

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type CarouselProps struct {
	Count                      int
	Label                      string
	Vertical, Loop, Disabled   bool
	NoDrag, HideControls, Dots bool
	DisabledSource             func() bool
	// Height fixes the viewport height. Vertical carousels default to 240 DIPs;
	// horizontal carousels otherwise use the tallest slide's content height.
	Height float32
	// Duration defaults to 250ms; negative values disable programmatic motion.
	Duration time.Duration
	// DragThreshold is in DIPs, defaulting to 15% of the viewport (24..96).
	// Native draggable velocity projection also recognizes short, fast swipes.
	DragThreshold float32
	Key           func(int) any
	OnSelect      func(int)
}

// Carousel renders a controlled carousel with one mounted view per slide.
func Carousel(selected *ui.Signal[int], count int, slide func(int)) ui.Element {
	return CarouselWith(selected, CarouselProps{Count: count}, slide)
}

// CarouselWith is a native draggable pager. Inactive slides stay mounted.
func CarouselWith(selected *ui.Signal[int], p CarouselProps, slide func(int)) ui.Element {
	c := ui.Current()
	n := max(0, p.Count)
	if selected == nil {
		selected = ui.NewSignal(0)
	}
	clamp := func(index int) int { return min(max(0, n-1), max(0, index)) }
	index := func() int { return clamp(selected.Get()) }
	tokens := theme.TokensReader()
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	label := p.Label
	if label == "" {
		label = "Carousel"
	}
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).
		Role(ui.RoleRegion).RoleDescription("carousel").Label(label).Focusable().Disabled(disabled)
	active := clamp(selected.Peek())
	virtual := ui.NewSignal(active)
	var nextButton, previousButton ui.Element
	items := make([]ui.Element, n)
	movement, target := 0, 0
	choose := func(raw int) {
		if n <= 1 || disabled() {
			return
		}
		next := clamp(raw)
		if p.Loop {
			next = (raw%n + n) % n
		}
		current := clamp(selected.Peek())
		if current == next {
			return
		}
		movement, target = raw-current, next
		if !p.Loop {
			carouselReturnBoundaryFocus(root, previousButton, next == 0)
			carouselReturnBoundaryFocus(root, nextButton, next == n-1)
		}
		if items[current].FocusWithin() {
			root.Focus(ui.FocusOptions{PreventScroll: true})
		}
		selected.Set(next)
		root.SetChanged()
		if p.OnSelect != nil {
			p.OnSelect(next)
		}
	}
	ui.Watch(selected.Get, func(raw, _ int) {
		next := clamp(raw)
		if next != raw {
			selected.Set(next)
		}
		if next == active {
			return
		}
		if n > 0 && items[active].FocusWithin() {
			root.Focus(ui.FocusOptions{PreventScroll: true})
		}
		delta := next - active
		if p.Loop && movement != 0 && target == next {
			delta = movement
		}
		virtual.Set(virtual.Peek() + delta)
		active, movement = next, 0
	})
	direction := ui.NewSignal(ui.Untrack(c.Direction))
	ui.Watch(c.Direction, func(value, _ ui.Direction) { direction.Set(value) })
	rtl := func() bool { return !p.Vertical && direction.Get() == ui.RightToLeft }
	sign := func() float32 {
		if rtl() {
			return -1
		}
		return 1
	}
	keys := func(e ui.Element) {
		e.OnKey(func(ev ui.KeyEvent) bool {
			if disabled() || ev.Mods != 0 || !e.Focused() {
				return false
			}
			back, forth := ui.KeyLeft, ui.KeyRight
			if p.Vertical {
				back, forth = ui.KeyUp, ui.KeyDown
			} else if rtl() {
				back, forth = forth, back
			}
			switch ev.Key {
			case back:
				choose(index() - 1)
			case forth:
				choose(index() + 1)
			case ui.KeyHome:
				choose(0)
			case ui.KeyEnd:
				choose(n - 1)
			default:
				return false
			}
			return true
		})
	}
	keys(root)
	duration := p.Duration
	if duration == 0 {
		duration = 250 * time.Millisecond
	}
	animation := ui.Animation{Duration: max(time.Nanosecond, duration), Ease: motion.EaseOut}
	height := p.Height
	if !carouselFinite(height) || height < 0 {
		height = 0
	}
	if p.Vertical && height == 0 {
		height = 240
	}
	root.Children(func() {
		viewport := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Overflow(style.Clip)).
			Role(ui.RoleGroup).Label("Slides")
		if height > 0 {
			viewport.Style(style.Height(height))
		}
		size := viewport.Size()
		extent := func() float32 { return panelAxisSize(size.Get(), p.Vertical) }
		offset := ui.NewAnimated(0, animation)
		type pose struct {
			extent, sign float32
			index        int
			instant      bool
		}
		ui.Watch(func() pose {
			return pose{extent(), sign(), virtual.Get(), duration < 0 || motion.ReducedIn(c)}
		}, func(next, prev pose) {
			target := -next.sign * next.extent * float32(next.index)
			if next.instant || prev.extent != next.extent || prev.sign != next.sign {
				offset.Jump(target)
			} else {
				offset.Set(target)
			}
		})
		viewport.Children(func() {
			track := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch))
			axis := style.Horizontal
			coordinate := func(p ui.Point) float32 { return p.X }
			if p.Vertical {
				axis = style.Vertical
				coordinate = func(p ui.Point) float32 { return p.Y }
				track.Style(style.Direction(axis), style.Y(offset.Get), style.Height(height*float32(n)))
			} else {
				track.Style(style.X(offset.Get))
			}
			if height > 0 && !p.Vertical {
				track.Style(style.Height(height))
			}
			shown := ui.NewSignal(ui.Point{})
			if !p.NoDrag && !p.Disabled && n > 1 {
				track.Draggable(ui.NewSignal(ui.Point{}), ui.DraggableOptions{
					Axis: axis, Animation: animation, Shown: shown,
					Snap: func(projected ui.Point) ui.Point {
						if !c.WindowActive().Peek() || disabled() {
							return ui.Point{}
						}
						threshold := p.DragThreshold
						if threshold <= 0 || !carouselFinite(threshold) {
							threshold = max(24, min(96, extent()*.15))
						}
						moved := -sign() * coordinate(projected)
						if moved >= threshold {
							choose(index() + 1)
						} else if moved <= -threshold {
							choose(index() - 1)
						}
						return ui.Point{}
					},
				})
			}
			track.Children(func() {
				for i := range n {
					key := any(i)
					if p.Key != nil {
						key = p.Key(i)
					}
					inactive := func() bool { return index() != i }
					item := ui.Box().Key(key).Style(style.NoShrink(true), style.MinWidth(0)).
						Role(ui.RoleGroup).RoleDescription("slide").Label(fmt.Sprintf("Slide %d of %d", i+1, n)).
						AccessHidden(inactive).IgnoreInput(inactive)
					items[i] = item
					if p.Loop {
						itemOffset := func() float32 {
							size := extent()
							if size <= 0 {
								return 0
							}
							at := -sign() * (offset.Get() + coordinate(shown.Get())) / size
							first := int(math.Floor(float64(at)))
							position := first + ((i-first)%n+n)%n
							return sign() * size * float32(position-i)
						}
						if p.Vertical {
							item.Style(style.Y(itemOffset))
						} else {
							item.Style(style.X(itemOffset))
						}
					}
					item.Style(style.Width(style.Percent(100)))
					if height > 0 {
						item.Style(style.Height(height))
					}
					if slide != nil {
						item.Children(func() { slide(i) })
					}
				}
			})
		})
		status := func() {
			ui.Row().Role(ui.RoleStatus).Key("slide-status").Label(func() string { return fmt.Sprintf("Slide %d of %d", min(index()+1, n), n) }).
				Children(func() {
					ui.Text(func() string { return fmt.Sprintf("%d / %d", min(index()+1, n), n) }).
						Style(style.FontSize(12), style.TextColor(func() style.Color { return tokens().MutedForeground }))
				})
		}
		if !p.HideControls {
			ui.Row().Style(style.Gap(12), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				vertical := func() bool { return p.Vertical }
				previousButton = carouselNavigationButton(control.ButtonProps{Variant: control.Outline, Size: control.IconSmall, Label: "Previous slide"}, nil, vertical, func() bool { return !rtl() }).
					Controls(viewport).Disabled(func() bool { return disabled() || n < 2 || !p.Loop && index() == 0 }).
					OnClick(func() { choose(index() - 1) })
				keys(previousButton)
				status()
				nextButton = carouselNavigationButton(control.ButtonProps{Variant: control.Outline, Size: control.IconSmall, Label: "Next slide"}, nil, vertical, rtl).
					Controls(viewport).Disabled(func() bool { return disabled() || n < 2 || !p.Loop && index() == n-1 }).
					OnClick(func() { choose(index() + 1) })
				keys(nextButton)
			})
		}
		if p.Dots {
			ui.Row().Style(style.Gap(8), style.Justify(style.Center)).Children(func() {
				for i := range n {
					dot := ui.ButtonBase().Key(i).Style(style.Width(12), style.Height(12), style.Radius(999),
						style.Background(func() style.Color {
							if index() == i {
								return tokens().Primary
							}
							return tokens().MutedForeground.Alpha(.4)
						})).
						Label(fmt.Sprintf("Go to slide %d", i+1)).Controls(viewport).Disabled(disabled).OnClick(func() { choose(i) })
					ui.Watch(index, func(at, _ int) {
						current := ui.CurrentNone
						if at == i {
							current = ui.CurrentStep
						}
						dot.Current(current)
					})
				}
			})
		}
		if p.HideControls {
			status()
		}
	})
	return root
}

func carouselReturnBoundaryFocus(root, button ui.Element, unavailable bool) {
	if unavailable && button.Focused() {
		root.Focus(ui.FocusOptions{PreventScroll: true})
	}
}
