package display

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type AlertProps struct {
	Title, Description string
	Destructive        bool
	// Content retains the original callback API. New compositions can use
	// AlertWith's typed child-context slots instead.
	Content func()
	Label   string
	Icon    *ui.SVG
}

type AlertSlots struct {
	// Icon, Title and Description replace their matching props when non-nil.
	// Content follows the description, and Action remains at the logical end.
	Icon, Title, Description, Content, Action func()
}

type alertSlotKey uint8

const (
	alertBodyKey alertSlotKey = iota
	alertTextKey
	alertIconKey
	alertTitleKey
	alertDescriptionKey
	alertContentKey
	alertActionKey
	alertActionContentKey
)

// Alert exposes MyGo's assertive, atomic live-region role without taking
// keyboard focus. Content controls, such as an undo action or a link, keep
// their own native keyboard and accessibility semantics.
func Alert(p AlertProps) ui.Element { return AlertWith(p, AlertSlots{}) }

// AlertWith composes a leading icon, wrapping title/description and an action.
// The action participates in native layout, reserving its actual width rather
// than painting over text when it is wider than the usual upstream undo button.
func AlertWith(p AlertProps, slots AlertSlots) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	look := func() alertStyle { return alertStyleOf(tokens().Style) }
	root := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Start), mygostyle.Wrap(true), mygostyle.Gap(16),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			style := look()
			foreground := t.CardForeground
			if p.Destructive {
				foreground = t.Destructive
			}
			return mygostyle.Of(mygostyle.Padding(style.y, style.x), mygostyle.Radius(t.Radius*style.radius), mygostyle.BorderWidth(1),
				mygostyle.BorderColor(t.Border), mygostyle.Background(t.Card), mygostyle.TextColor(foreground),
				mygostyle.FontSize(theme.ControlFontSizeIn(c, style.font, 0)), mygostyle.LineHeight(style.line))
		}),
	).Role(ui.RoleAlert)
	if p.Label != "" {
		root.Label(p.Label)
	}
	actionSize := ui.NewSignal(ui.Size{})
	hasBody := p.Icon != nil || slots.Icon != nil || p.Title != "" || p.Description != "" || p.Content != nil || slots.Title != nil || slots.Description != nil || slots.Content != nil
	minimumBody := float32(0)
	if hasBody {
		minimumBody = 96
	}
	type stripeStyle struct {
		visible bool
		rtl     bool
		color   mygostyle.Color
	}
	readStripe := func() stripeStyle {
		t := tokens()
		color := t.Foreground
		if p.Destructive {
			color = t.Destructive
		}
		return stripeStyle{look().stripe, c.Direction() == ui.RightToLeft, color}
	}
	root.Draw(func(painter *ui.Painter, bounds ui.Rect) {
		stripe := readStripe()
		if !stripe.visible {
			return
		}
		x := bounds.X
		if stripe.rtl {
			x += bounds.W - 2
		}
		painter.Fill(ui.Rect{X: x, Y: bounds.Y, W: 2, H: bounds.H}, stripe.color, 0)
	})
	ui.Watch(readStripe, func(_, _ stripeStyle) { root.Repaint() })
	root.Children(func() {
		body := ui.Row().Key(alertBodyKey).Style(mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Start), mygostyle.Gap(func() float32 { return look().iconGap }))
		body.Style(mygostyle.Basis(minimumBody), mygostyle.Grow(1))

		body.Children(func() {
			if slots.Icon != nil || p.Icon != nil {
				ui.Box().Key(alertIconKey).Style(mygostyle.NoShrink(true), mygostyle.Dynamic(func() mygostyle.Attr {
					style := look()
					return mygostyle.Of(mygostyle.Width(style.icon), mygostyle.Height(style.icon), mygostyle.Margin(style.iconTop, 0, 0, 0))
				})).IgnoreInput(true).AccessHidden(true).Children(func() {
					if slots.Icon != nil {
						slots.Icon()
					} else {
						ui.Icon(p.Icon).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).AccessHidden(true)
					}
				})
			}
			ui.Column().Key(alertTextKey).Style(mygostyle.Basis(0), mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(func() float32 { return look().gap })).Children(func() {
				if slots.Title != nil || p.Title != "" {
					ui.Column().Key(alertTitleKey).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.FontWeight(func() mygostyle.Weight { return mygostyle.Weight(look().weight) })).Children(func() {
						if slots.Title != nil {
							slots.Title()
						} else {
							AlertTitle(p.Title)
						}
					})
				}
				if slots.Description != nil || p.Description != "" {
					ui.Column().Key(alertDescriptionKey).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(func() float32 { return look().paragraphGap }), mygostyle.LineHeight(func() float32 { return look().descriptionLine }), mygostyle.TextColor(func() mygostyle.Color { return alertDescriptionColor(tokens(), p.Destructive) })).Children(func() {
						if slots.Description != nil {
							slots.Description()
						} else {
							AlertDescription(p.Description, p.Destructive)
						}
					})
				}
				if slots.Content != nil || p.Content != nil {
					ui.Column().Key(alertContentKey).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(12)).Children(func() {
						if slots.Content != nil {
							slots.Content()
						}
						if p.Content != nil {
							p.Content()
						}
					})
				}
			})
		})
		if slots.Action != nil {
			// Keep one stable hierarchy across inline/stacked layouts so an
			// action editor retains its caret and state on a container resize.
			scroll := ui.NewScrollState()
			actions := ui.ScrollView().Scrollbars(false).TrackScroll(scroll).Key(alertActionKey).Label("Alert actions").
				Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.MinWidth(0),
					mygostyle.NoShrink(true), mygostyle.Height(func() float32 { return max(24, actionSize.Get().Height) }),
					mygostyle.Width(func() float32 { return max(44, actionSize.Get().Width) }),
					mygostyle.MaxWidth(mygostyle.Percent(100)),
					mygostyle.Dynamic(func() mygostyle.Attr {
						style := look()
						return mygostyle.Of(mygostyle.Margin(style.actionTop-style.y, 0, -1, 0), mygostyle.MarginEnd(style.actionEnd-style.x))
					}))
			actions.Children(func() {
				e := AlertAction(slots.Action).Style(mygostyle.MinWidth(44), mygostyle.NoShrink(true))
				measure := func() {
					const maximum = 1 << 16
					width, height := e.MeasureWithin(maximum, maximum)
					actionSize.Set(ui.Size{Width: width, Height: height})
				}
				measure()
				size := e.Size()
				ui.Watch(func() [3]float32 {
					current := size.Get()
					return [3]float32{current.Width, current.Height, scroll.MaxX()}
				}, func(_, _ [3]float32) { measure() })
			})
		}
	})
	return root
}

func AlertTitle(title string) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	return ui.Text(title).Style(mygostyle.Dynamic(func() mygostyle.Attr {
		style := alertStyleOf(tokens().Style)
		return mygostyle.Of(mygostyle.FontSize(theme.ControlFontSizeIn(c, style.font, 0)),
			mygostyle.FontWeight(mygostyle.Weight(style.weight)), mygostyle.LineHeight(style.line))
	}))
}

func alertDescriptionColor(tokens *theme.Tokens, destructive bool) mygostyle.Color {
	if destructive {
		return tokens.Destructive.Alpha(.9)
	}
	return tokens.MutedForeground
}

func AlertDescription(description string, destructive ...bool) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	red := len(destructive) > 0 && destructive[0]
	return ui.Text(description).Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		style := alertStyleOf(t.Style)
		return mygostyle.Of(mygostyle.FontSize(theme.ControlFontSizeIn(c, style.font, 0)),
			mygostyle.LineHeight(style.descriptionLine), mygostyle.TextColor(alertDescriptionColor(t, red)))
	}))
}

func AlertAction(content func()) ui.Element {
	return ui.Row().Style(mygostyle.NoShrink(true), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.AlignSelf(mygostyle.Start)).Children(func() {
		if content != nil {
			content()
		}
	})
}
