package selectstyle

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type Profile struct {
	Regular, Small, Font, Line, Icon                     float32
	Start, End, Radius, SmallRadiusMax                   float32
	Fill, DarkFill, Ring, RingAlpha                      float32
	DarkHover, InvisibleBorder, Underline, TriggerShadow bool
	MinimumWidth, PanelRadius, PanelRing, DarkPanelRing  float32
	PanelShadow                                          int
	RowHeight, RowStart, RowEnd, RowY, RowGap, RowRadius float32
	RowWeight                                            int
	GroupPad, CaptionX, CaptionY, SeparatorY             float32
	HalfSeparator, UppercaseCaption                      bool
	Duration                                             time.Duration
}

func Of(style theme.Style) Profile {
	style = style.Normalized()
	p := Profile{
		Regular: 36, Small: 32, Font: 14, Line: 20.0 / 14, Icon: 16,
		Start: 10, End: 8, Radius: .8, DarkFill: .3, DarkHover: true,
		Ring: 3, RingAlpha: .5,
		MinimumWidth: 144, PanelRadius: .8, PanelRing: .1, DarkPanelRing: .1, PanelShadow: 1,
		RowHeight: 32, RowStart: 8, RowEnd: 32, RowY: 6, RowGap: 8, RowRadius: .6, RowWeight: 400,
		GroupPad: 4, CaptionX: 8, CaptionY: 6, SeparatorY: 4,
	}
	switch style {
	case theme.StyleVega:
		p.TriggerShadow = true
	case theme.StyleNova:
		p.Regular, p.Small, p.Radius, p.SmallRadiusMax = 32, 28, 1, 10
		p.PanelRadius = 1
		p.RowHeight, p.RowStart, p.RowY, p.RowGap, p.RowRadius = 28, 6, 4, 6, .8
		p.CaptionX, p.CaptionY, p.SeparatorY = 6, 4, 0
	case theme.StyleLyra:
		p.Regular, p.Small, p.Font, p.Line, p.Radius, p.Ring = 32, 28, 12, 4.0/3, 0, 1
		p.PanelRadius, p.RowY, p.RowRadius, p.GroupPad, p.CaptionY, p.SeparatorY = 0, 8, 0, 0, 8, 0
	case theme.StyleMira:
		p.Regular, p.Small, p.Font, p.Line, p.Icon = 28, 24, 12, 1.625, 14
		p.Start, p.Fill, p.Ring, p.RingAlpha = 8, .2, 2, .3
		p.MinimumWidth, p.PanelRadius = 128, 1
		p.RowHeight, p.RowEnd, p.RowY, p.RowRadius, p.HalfSeparator = 28, 26, 4, .8, true
	case theme.StyleMaia:
		p.Start, p.End, p.Radius, p.Fill = 12, 12, 2.6, .3
		p.PanelRadius, p.PanelRing, p.DarkPanelRing, p.PanelShadow = 1.8, .05, .05, 3
		p.RowHeight, p.RowStart, p.RowY, p.RowGap, p.RowRadius = 36, 12, 8, 10, 1.4
		p.CaptionX, p.CaptionY, p.HalfSeparator = 12, 10, true
	case theme.StyleLuma, theme.StyleRhea:
		p.Start, p.End, p.Fill, p.DarkFill, p.RingAlpha = 12, 12, .5, .5, .3
		p.DarkHover, p.InvisibleBorder, p.PanelRing, p.PanelShadow = false, true, .05, 2
		if style == theme.StyleLuma {
			p.Radius, p.PanelRadius, p.RowRadius, p.RowWeight = 2.2, 2.2, 1.8, 500
			p.RowHeight, p.RowStart, p.RowY, p.RowGap = 36, 12, 8, 10
			p.GroupPad, p.CaptionX, p.CaptionY, p.SeparatorY = 6, 12, 10, 6
		} else {
			p.Regular, p.Small, p.Radius, p.PanelRadius, p.RowRadius = 32, 28, 1.8, 1.8, 1.4
			p.CaptionY, p.Duration = 4, 200*time.Millisecond
		}
	case theme.StyleSera:
		p.Regular, p.Small, p.Icon = 40, 36, 14
		p.Start, p.End, p.Radius, p.DarkFill, p.Ring, p.RingAlpha = 0, 0, 0, 0, 0, 0
		p.DarkHover, p.Underline = false, true
		p.PanelRadius, p.RowHeight, p.RowStart, p.RowY, p.RowGap, p.RowRadius = 0, 36, 12, 8, 10, 0
		p.GroupPad, p.CaptionX, p.CaptionY, p.SeparatorY = 6, 12, 8, 6
		p.HalfSeparator, p.UppercaseCaption = true, true
	}
	return p
}

func (p Profile) ArrowHeight() float32 { return p.Icon + 8 }

func (p Profile) OptionHeight(font float32) float32 { return max(p.RowHeight, font*p.Line+2*p.RowY) }

func (p Profile) CaptionHeight(font float32) float32 { return font*16/p.Font + 2*p.CaptionY }

func (p Profile) Caption(title func() string, font func() float32, color s.Color) ui.Element {
	c := ui.Current()
	text := title
	if p.UppercaseCaption {
		text = func() string { return cases.Upper(language.Make(c.Locale())).String(title()) }
	}
	size := func() float32 { return font() * 12 / p.Font }
	e := ui.Text(text).Label(title).Style(s.Padding(p.CaptionY, p.CaptionX), s.FontSize(size), s.LineHeight(4.0/3), s.TextColor(color))
	if p.UppercaseCaption {
		e.Style(s.FontWeight(600), s.LetterSpacing(func() float32 { return size() * .05 }))
	}
	return e
}

// Trigger draws the common native face. Small selects the source variant and
// extraHeight carries a caller-selected Go size beyond the source variants.
func (p Profile) Trigger(e ui.Element, small bool, extraHeight, font, padY float32, invalid bool) {
	e.Style(p.TriggerAttrs(theme.TokensOf(), small, extraHeight, font, padY, invalid), motion.Feedback(p.Transition())).FocusRing(false)
}

func (p Profile) TriggerAttrs(t *theme.Tokens, small bool, extraHeight, font, padY float32, invalid bool) s.Attr {
	height, radius := p.Regular, t.Radius*p.Radius
	if small {
		height = p.Small
		if p.SmallRadiusMax > 0 {
			radius = min(t.RadiusMD(), p.SmallRadiusMax)
		}
	}
	if extraHeight > 0 {
		height = extraHeight
	}
	edge := float32(2)
	if p.Underline {
		edge = 1
	}
	padY = min(padY, max(0, (height-p.Font*p.Line-edge)/2))
	attrs := []s.Attr{s.MinHeight(max(height, font*p.Line+2*padY+edge)), s.MinWidth(0), s.Padding(padY, p.End), s.PaddingStart(p.Start), s.Gap(6), s.Align(s.Center), s.Radius(radius), s.FontSize(font), s.LineHeight(p.Line), s.TextColor(t.Foreground)}
	fill, border := p.Fill, t.Input
	if t.Dark {
		fill = p.DarkFill
		if p.DarkHover {
			attrs = append(attrs, s.Hover(s.Background(t.Input.Alpha(.5))))
		}
	}
	if p.InvisibleBorder {
		border = s.Transparent
	}
	attrs = append(attrs, s.Background(t.Input.Alpha(fill)))
	if p.TriggerShadow {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, .05)}))
	}
	ring := func(color s.Color) s.Attr {
		if p.Ring <= 0 {
			return s.Attr{}
		}
		return s.Shadow(s.BoxShadow{Spread: p.Ring, Color: color})
	}
	if invalid {
		border = t.Destructive
		alpha := float32(.2)
		if t.Dark {
			border, alpha = border.Alpha(.5), .4
		}
		attrs = append(attrs, ring(t.Destructive.Alpha(alpha)))
	} else if !t.DisableFocusRings {
		attrs = append(attrs, s.FocusVisible(s.BorderColor(t.Ring), ring(t.Ring.Alpha(p.RingAlpha))))
	}
	if p.Underline {
		attrs = append(attrs, s.BorderWidth(0, 0, 1, 0), s.BorderColor(border))
	} else {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(border))
	}
	return s.Of(attrs...)
}

func (p Profile) Transition() ui.Transition {
	transition := motion.Transition()
	if p.Duration > 0 {
		transition.Animation.Duration = p.Duration
	}
	return transition
}

func (p Profile) Chevron() ui.Element {
	return indicator.ChevronDown().Style(s.Width(p.Icon), s.Height(p.Icon), s.FontSize(p.Icon))
}

func (p Profile) Panel(e ui.Element, menu theme.MenuSnapshot, shadow bool) {
	t := menu.Tokens
	alpha := p.PanelRing
	if t.Dark {
		alpha = p.DarkPanelRing
	}
	menu.Surface(e)
	e.Style(s.Radius(t.Radius*p.PanelRadius), s.BorderWidth(1), s.BorderColor(t.Foreground.Alpha(alpha)))
	if shadow && !menu.Translucent() {
		switch p.PanelShadow {
		case 2:
			e.Style(s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, .10)}, s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, .10)}))
		case 3:
			e.Style(s.Shadow(s.BoxShadow{X: 0, Y: 25, Blur: 50, Spread: -12, Color: s.RGBA(0, 0, 0, .25)}))
		default:
			e.Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, .10)}, s.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, .10)}))
		}
	}
}
