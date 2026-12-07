package navigation

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type tabsStyle struct {
	listHeight, listPad, listRadius       float32
	verticalListPad, verticalListRadius   float32
	x, y, verticalX, verticalY, iconStart float32
	radius, verticalRadius, gap, icon     float32
	font, line, panelFont, panelLine      float32
	weight                                int
	uppercase, shadow, transparentBorder  bool
}

func tabsStyleOf(style theme.Style) tabsStyle {
	s := tabsStyle{
		listHeight: 36, listPad: 3, listRadius: 1, verticalListPad: 3, verticalListRadius: 1,
		x: 8, y: 4, verticalX: 8, verticalY: 4, iconStart: 6,
		radius: .8, verticalRadius: .8, gap: 6, icon: 16,
		font: 14, line: 20.0 / 14, panelFont: 14, panelLine: 20.0 / 14, weight: 500,
	}
	switch style.Normalized() {
	case theme.StyleVega, theme.StyleNova:
		s.shadow = true
		if style == theme.StyleNova {
			s.listHeight, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 32, 6, 2, 6, 2, 4
		}
	case theme.StyleLyra, theme.StyleMira:
		s.listHeight, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 32, 6, 2, 6, 5, 4
		s.font, s.line, s.panelFont, s.panelLine = 12, 4.0/3, 12, 1.625
		if style == theme.StyleLyra {
			s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 0, 0, 0, 0
		} else {
			s.icon = 14
		}
	case theme.StyleMaia:
		s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 2.6, 1.8, 1.4, 1.4
		s.verticalX, s.verticalY = 10, 6
	case theme.StyleLuma:
		s.listPad, s.verticalListPad, s.listRadius, s.verticalListRadius = 4, 4, -1, 1.8
		s.radius, s.verticalRadius, s.x, s.verticalX, s.verticalY, s.iconStart, s.gap = -1, 1.8, 12, 12, 6, 8, 8
		s.transparentBorder = true
	case theme.StyleRhea:
		s.listHeight, s.verticalListPad, s.listRadius, s.verticalListRadius = 32, 4, 1.8, 1.8
		s.radius, s.verticalRadius, s.x, s.y, s.verticalX, s.verticalY, s.iconStart = 1.8, 1.8, 6, 2, 12, 2, 0
		s.transparentBorder = true
	case theme.StyleSera:
		s.listHeight, s.listPad, s.verticalListPad = 40, 4, 4
		s.listRadius, s.verticalListRadius, s.radius, s.verticalRadius = 0, 0, 0, 0
		s.x, s.y, s.verticalX, s.verticalY, s.iconStart, s.icon, s.gap = 16, 6, 16, 8, 10, 14, 8
		s.font, s.line, s.weight, s.uppercase = 12, 4.0/3, 600, true
	}
	return s
}

type tabsAppearance struct {
	tokens       func() *theme.Tokens
	fontSize     func(float32, float32) float32
	vertical     bool
	variant      TabsVariant
	listDisabled *ui.Signal[bool]
}

func tabsAppearanceOf(vertical bool, variant TabsVariant) tabsAppearance {
	return tabsAppearance{tokens: theme.TokensReader(), fontSize: theme.ControlFontSizeReader(), vertical: vertical,
		variant: variant, listDisabled: ui.NewSignal(false)}
}

func tabsCorner(radius, scale float32) float32 {
	if scale < 0 {
		return 999
	}
	return radius * scale
}

func (a tabsAppearance) list(label string, align mygostyle.Alignment) ui.Element {
	return a.styleList(ui.Row(), label, align)
}

func (a tabsAppearance) styleList(list ui.Element, label string, align mygostyle.Alignment) ui.Element {
	c := ui.Current()
	lastDisabled := false
	list.Draw(func(p *ui.Painter, _ ui.Rect) {
		disabled := p.Disabled()
		if disabled != lastDisabled {
			lastDisabled = disabled
			c.Post(func() {
				if list.Valid() {
					a.listDisabled.Set(disabled)
				}
			})
		}
	})
	orientation := ui.Horizontal
	if a.vertical {
		orientation = ui.Vertical
		list.Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.Align(mygostyle.Stretch))
	} else {
		list.Style(mygostyle.Align(mygostyle.Center))
	}
	return list.Style(mygostyle.NoShrink(true), mygostyle.AlignSelf(max(mygostyle.Start, align)),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := a.tokens()
			look := tabsStyleOf(t.Style)
			pad, radius := look.listPad, tabsCorner(t.Radius, look.listRadius)
			if a.vertical {
				pad, radius = look.verticalListPad, tabsCorner(t.Radius, look.verticalListRadius)
			}
			bg, gap := t.Muted, float32(0)
			if a.variant == TabsLine {
				bg, gap, radius = mygostyle.Transparent, 4, 0
			}
			common := mygostyle.Of(mygostyle.Padding(pad), mygostyle.Radius(radius), mygostyle.Gap(gap),
				mygostyle.Background(bg), mygostyle.TextColor(t.MutedForeground))
			if a.vertical {
				return common
			}
			return mygostyle.Of(common, mygostyle.Height(look.listHeight+a.textExtraHeight(look)))
		})).Role(ui.RoleTabList).Label(label).Orientation(orientation).FocusGroup(orientation)
}

func (a tabsAppearance) textExtraHeight(look tabsStyle) float32 {
	return max(0, (a.fontSize(look.font, 0)-look.font)*look.line)
}

func (a tabsAppearance) trigger(label string, selected, disabled func() bool, leadingIcon bool) ui.Element {
	return a.styleTrigger(ui.ButtonBase(), label, selected, disabled, leadingIcon)
}

func (a tabsAppearance) styleTrigger(tab ui.Element, label string, selected, disabled func() bool, leadingIcon bool) ui.Element {
	tab = motion.ApplyTransition(tab.Role(ui.RoleTab).Label(label).Checked(selected).AccessSelected(selected).
		Disabled(disabled).DimDisabled(false).Style(mygostyle.Cursor(mygostyle.CursorPointer), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Transparent),
		mygostyle.When(disabled, mygostyle.Cursor(mygostyle.CursorNotAllowed)),
		mygostyle.When(func() bool { return disabled() && !a.listDisabled.Get() }, mygostyle.Opacity(.5)),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := a.tokens()
			look := tabsStyleOf(t.Style)
			font, x, y, radius := a.fontSize(look.font, 0), look.x, look.y, look.radius
			if a.vertical {
				x, y, radius = look.verticalX, look.verticalY, look.verticalRadius
			}
			fg := t.Foreground.Alpha(.6)
			if selected() {
				fg = t.Foreground
			} else if t.Dark {
				fg = t.MutedForeground
			}
			attrs := []mygostyle.Attr{mygostyle.Padding(y, x), mygostyle.Gap(look.gap), mygostyle.Radius(tabsCorner(t.Radius, radius)),
				mygostyle.FontSize(font), mygostyle.LineHeight(look.line), mygostyle.FontWeight(mygostyle.Weight(look.weight)), mygostyle.TextColor(fg),
				mygostyle.Hover(mygostyle.TextColor(t.Foreground)), mygostyle.Pressed(mygostyle.TextColor(t.Foreground))}
			if !t.DisableFocusRings {
				focus := mygostyle.Shadow(mygostyle.BoxShadow{Spread: 3, Color: t.Ring.Alpha(.5)})
				if !look.transparentBorder {
					focus = mygostyle.Of(focus, mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Ring))
				}
				attrs = append(attrs, mygostyle.FocusVisible(focus))
			}
			if a.vertical {
				attrs = append(attrs, mygostyle.Justify(mygostyle.Start))
			} else {
				attrs = append(attrs, mygostyle.Height(look.listHeight-2*look.listPad-1+a.textExtraHeight(look)))
			}
			if leadingIcon && look.iconStart > 0 {
				attrs = append(attrs, mygostyle.PaddingStart(look.iconStart))
			}
			if look.uppercase {
				attrs = append(attrs, mygostyle.LetterSpacing(font*.05))
			}
			return mygostyle.Of(attrs...)
		})).FocusRing(false))
	return tab
}

func (a tabsAppearance) indicator(match any) {
	indicator := ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.ZIndex(-1)).IgnoreInput(true).AccessHidden(true)
	tr := motion.Transition()
	tr.Match = match
	indicator.Style(motion.Feedback(tr))
	if a.variant == TabsLine {
		if a.vertical {
			indicator.Style(mygostyle.InsetEnd(mygostyle.Offset(-4)), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(2))
		} else {
			indicator.Style(mygostyle.Left(0), mygostyle.Right(0), mygostyle.Bottom(mygostyle.Offset(-5)), mygostyle.Height(2))
		}
		indicator.Style(mygostyle.Background(func() mygostyle.Color { return a.tokens().Foreground }))
		return
	}
	indicator.Style(mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := a.tokens()
			look := tabsStyleOf(t.Style)
			radius := look.radius
			if a.vertical {
				radius = look.verticalRadius
			}
			bg := t.Background
			var attrs []mygostyle.Attr
			if t.Dark {
				bg = t.Input.Alpha(.3)
				if !look.transparentBorder {
					attrs = append(attrs, mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Input))
				}
			}
			if look.shadow {
				attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGBA(0, 0, 0, .06)}))
			}
			return mygostyle.Of(append(attrs, mygostyle.Radius(tabsCorner(t.Radius, radius)), mygostyle.Background(bg))...)
		}))
}

func (a tabsAppearance) caption(label string, icon *ui.SVG, hide bool) {
	c := ui.Current()
	if icon != nil {
		size := func() float32 { return tabsStyleOf(a.tokens().Style).icon }
		ui.Icon(icon).Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.FontSize(size), mygostyle.NoShrink(true)).AccessHidden(true)
	}
	if !hide {
		ui.Text(func() string {
			if tabsStyleOf(a.tokens().Style).uppercase {
				return cases.Upper(language.Make(c.Locale())).String(label)
			}
			return label
		}).Style(mygostyle.SingleLine(true))
	}
}

func tabsPanel(label string) ui.Element {
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	return ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0),
		mygostyle.FontSize(func() float32 { return fontSize(tabsStyleOf(tokens().Style).panelFont, 0) }),
		mygostyle.LineHeight(func() float32 { return tabsStyleOf(tokens().Style).panelLine })).
		Role(ui.RoleTabPanel).Label(label).Focusable()
}
