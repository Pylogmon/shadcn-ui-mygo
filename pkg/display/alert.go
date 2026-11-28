package display

import (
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
	Icon, Title, Description, Content, Action func(*ui.Context)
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

type alertLayout struct{ width, actionWidth, actionHeight float32 }

// Alert exposes MyGo's assertive, atomic live-region role without taking
// keyboard focus. Content controls, such as an undo action or a link, keep
// their own native keyboard and accessibility semantics.
func Alert(c *ui.Context, p AlertProps) ui.Element { return AlertWith(c, p, AlertSlots{}) }

// AlertWith composes a leading icon, wrapping title/description and an action.
// The action participates in native layout, reserving its actual width rather
// than painting over text when it is wider than the usual upstream undo button.
func AlertWith(c *ui.Context, p AlertProps, slots AlertSlots) ui.Element {
	t := theme.TokensOf(c)
	style := alertStyleOf(t.Style)
	font := theme.ControlFontSize(c, style.font, 0)
	foreground := t.CardForeground
	if p.Destructive {
		foreground = t.Destructive
	}
	root := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(16).Padding(style.y, style.x).
		Radius(t.Radius*style.radius).Border(1, t.Border).Background(t.Card).TextColor(foreground).
		FontSize(font).LineHeight(style.line).Role(ui.RoleAlert)
	if p.Label != "" {
		root.Label(p.Label)
	}
	s := ui.Local(root, "alert-layout", func() alertLayout { return alertLayout{} })
	hasBody := p.Icon != nil || slots.Icon != nil || p.Title != "" || p.Description != "" || p.Content != nil || slots.Title != nil || slots.Description != nil || slots.Content != nil
	minimumBody := float32(0)
	if hasBody {
		minimumBody = 96
	}
	stacked := slots.Action != nil && s.width > 0 && s.width-2*(style.x+1) < s.actionWidth+16+minimumBody
	if stacked {
		root.Column().Gap(12)
	}
	if slots.Action != nil || style.stripe {
		rtl := c.Direction() == ui.RightToLeft
		stripe := t.Foreground
		if p.Destructive {
			stripe = t.Destructive
		}
		root.Draw(func(painter *ui.Painter, bounds ui.Rect) {
			if slots.Action != nil && s.width != bounds.W {
				s.width = bounds.W
				c.Invalidate()
			}
			if style.stripe {
				x := bounds.X
				if rtl {
					x += bounds.W - 2
				}
				painter.Fill(ui.Rect{X: x, Y: bounds.Y, W: 2, H: bounds.H}, stripe, 0)
			}
		})
	}
	root.Children(func() {
		body := ui.Row(c.Key(alertBodyKey)).MinWidth(0).AlignItems(ui.Start).Gap(style.iconGap)
		if stacked {
			body.FillWidth().Shrink(0)
		} else {
			body.Basis(0).Grow(1)
		}
		body.Children(func() {
			if slots.Icon != nil || p.Icon != nil {
				ui.Box(c.Key(alertIconKey)).Size(style.icon, style.icon).Shrink(0).Margin(style.iconTop, 0, 0, 0).IgnoreInput(true).AccessHidden(true).Children(func() {
					if slots.Icon != nil {
						slots.Icon(c)
					} else {
						ui.Icon(c, p.Icon).Size(style.icon, style.icon).AccessHidden(true)
					}
				})
			}
			ui.Column(c.Key(alertTextKey)).Basis(0).Grow(1).MinWidth(0).Gap(style.gap).Children(func() {
				if slots.Title != nil || p.Title != "" {
					ui.Column(c.Key(alertTitleKey)).FillWidth().MinWidth(0).FontWeight(style.weight).Children(func() {
						if slots.Title != nil {
							slots.Title(c)
						} else {
							AlertTitle(c, p.Title)
						}
					})
				}
				if slots.Description != nil || p.Description != "" {
					ui.Column(c.Key(alertDescriptionKey)).FillWidth().MinWidth(0).Gap(style.paragraphGap).LineHeight(style.descriptionLine).
						TextColor(alertDescriptionColor(c, p.Destructive)).Children(func() {
						if slots.Description != nil {
							slots.Description(c)
						} else {
							AlertDescription(c, p.Description, p.Destructive)
						}
					})
				}
				if slots.Content != nil || p.Content != nil {
					ui.Column(c.Key(alertContentKey)).FillWidth().MinWidth(0).Gap(12).Children(func() {
						if slots.Content != nil {
							slots.Content(c)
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
			actions := ui.ScrollHorizontal(c.Key(alertActionKey)).MinWidth(0).Shrink(0).Height(max(24, s.actionHeight)).Label("Alert actions")
			if stacked {
				actions.FillWidth()
			} else {
				actions.Width(max(44, s.actionWidth)).Margin(style.actionTop-style.y, 0, -1, 0).MarginEnd(style.actionEnd - style.x)
			}
			actions.Children(func() {
				AlertAction(c.Key(alertActionContentKey), slots.Action).MinWidth(44).Draw(func(_ *ui.Painter, bounds ui.Rect) {
					if s.actionWidth != bounds.W || s.actionHeight != bounds.H {
						s.actionWidth, s.actionHeight = bounds.W, bounds.H
						c.Invalidate()
					}
				})
			})
		}
	})
	return root
}

func AlertTitle(c *ui.Context, title string) ui.Element {
	s := alertStyleOf(theme.TokensOf(c).Style)
	return ui.Text(c, title).FontSize(theme.ControlFontSize(c, s.font, 0)).FontWeight(s.weight).LineHeight(s.line)
}

func alertDescriptionColor(c *ui.Context, destructive bool) ui.Color {
	t := theme.TokensOf(c)
	if destructive {
		return t.Destructive.Alpha(.9)
	}
	return t.MutedForeground
}

func AlertDescription(c *ui.Context, description string, destructive ...bool) ui.Element {
	red := len(destructive) > 0 && destructive[0]
	s := alertStyleOf(theme.TokensOf(c).Style)
	return ui.Text(c, description).FontSize(theme.ControlFontSize(c, s.font, 0)).LineHeight(s.descriptionLine).TextColor(alertDescriptionColor(c, red))
}

func AlertAction(c *ui.Context, content func(*ui.Context)) ui.Element {
	return ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).AlignSelf(ui.Start).Children(func() {
		if content != nil {
			content(c)
		}
	})
}
