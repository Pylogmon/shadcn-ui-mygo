package selectstyle

import (
	"time"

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

func (p Profile) Caption(c *ui.Context, title string, font float32, color ui.Color) ui.Element {
	text := title
	if p.UppercaseCaption {
		text = cases.Upper(language.Make(c.Locale())).String(text)
	}
	font *= 12 / p.Font
	e := ui.Text(c, text).Label(title).Padding(p.CaptionY, p.CaptionX).FontSize(font).LineHeight(4.0 / 3).TextColor(color)
	if p.UppercaseCaption {
		e.FontWeight(600).LetterSpacing(font * .05)
	}
	return e
}

// Trigger draws the common native face. Small selects the source variant and
// extraHeight carries a caller-selected Go size beyond the source variants.
func (p Profile) Trigger(c *ui.Context, e ui.Element, small bool, extraHeight, font, padY float32, invalid bool) {
	t := theme.TokensOf(c)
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
	e.MinHeight(max(height, font*p.Line+2*padY+edge)).MinWidth(0).Padding(padY, p.End).
		PaddingStart(p.Start).Gap(6).AlignItems(ui.Center).Radius(radius).FontSize(font).LineHeight(p.Line).TextColor(t.Foreground)
	fill, border := p.Fill, t.Input
	if t.Dark {
		fill = p.DarkFill
		if p.DarkHover && e.Hovered() && !e.IsDisabled() {
			fill = .5
		}
	}
	if p.InvisibleBorder {
		border = ui.Transparent
	}
	e.Background(t.Input.Alpha(fill)).FocusRing(false)
	if p.TriggerShadow {
		e.Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
	}
	if invalid {
		border = t.Destructive
		alpha := float32(.2)
		if t.Dark {
			border, alpha = border.Alpha(.5), .4
		}
		if p.Ring > 0 {
			e.Shadow(0, 0, 0, p.Ring, t.Destructive.Alpha(alpha))
		}
	} else if e.FocusVisible() {
		border = t.Ring
		if p.Ring > 0 {
			e.Shadow(0, 0, 0, p.Ring, t.Ring.Alpha(p.RingAlpha))
		}
	}
	e.Border(1, border)
	if p.Underline {
		e.BorderWidth(0, 0, 1, 0)
	}
	if !motion.Reduced(c) {
		transition := motion.Transition(c)
		if p.Duration > 0 {
			transition.Duration = p.Duration
		}
		e.Transition(transition)
	}
}

func (p Profile) Chevron(c *ui.Context) ui.Element {
	return indicator.ChevronDown(c).Size(p.Icon, p.Icon).FontSize(p.Icon)
}

func (p Profile) Panel(c *ui.Context, e ui.Element, menu theme.MenuSnapshot, shadow bool) {
	t := menu.Tokens
	alpha := p.PanelRing
	if t.Dark {
		alpha = p.DarkPanelRing
	}
	menu.Surface(c, e)
	e.Radius(t.Radius*p.PanelRadius).Border(1, t.Foreground.Alpha(alpha))
	if shadow && !menu.Translucent() {
		switch p.PanelShadow {
		case 2:
			e.Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, .10)).Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, .10))
		case 3:
			e.Shadow(0, 25, 50, -12, ui.RGBA(0, 0, 0, .25))
		default:
			e.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, .10)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, .10))
		}
	}
}
