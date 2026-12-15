package overlay

import (
	"sync"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type modalHeadingStyle struct {
	titleFont, titleLine, font, line, gap, descriptionTop float32
	weight                                                int
	uppercase                                             bool
}

func (s modalHeadingStyle) title(title string) ui.Element {
	c := ui.Current()
	visible := func() string {
		if s.uppercase {
			return cases.Upper(language.Make(c.Locale())).String(title)
		}
		return title
	}
	font := func() float32 { return theme.ControlFontSizeIn(c, s.titleFont, 0) }
	e := theme.StyleHeading(ui.Text(visible).Label(title).Style(mygostyle.FontSize(font), mygostyle.FontWeight(mygostyle.Weight(s.weight)), mygostyle.LineHeight(s.titleLine)).Role(ui.RoleHeading).Level(2))
	if s.uppercase {
		e.Style(mygostyle.LetterSpacing(func() float32 { return font() * .05 }))
	}
	return e
}

func (s modalHeadingStyle) description(e ui.Element) ui.Element {
	c, tokens := ui.Current(), theme.TokensReader()
	return e.Style(mygostyle.FontSize(func() float32 { return theme.ControlFontSizeIn(c, s.font, 0) }),
		mygostyle.LineHeight(s.line), mygostyle.Margin(s.descriptionTop, 0, 0, 0),
		mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
}

type modalCloseStyle struct {
	inset, size, icon float32
	fill              bool
}

func (s modalCloseStyle) fit(height float32) modalCloseStyle {
	s.inset = min(s.inset, max(0, (height-2-s.size)/2))
	s.size = min(s.size, max(1, height-2-2*s.inset))
	return s
}

type modalStyle struct {
	shade, blur                                 float32
	width, padding, gap, radius, radiusCap      float32
	ring, darkRing                              float32
	shadow                                      int
	footerFill                                  bool
	dialog, alert, sheet                        modalHeadingStyle
	alertWidth, smallAlertWidth, alertGap       float32
	mediaSize, mediaRadius, mediaGap, mediaIcon float32
	sheetPadding, sheetGap                      float32
	dialogClose, sheetClose                     modalCloseStyle
}

func modalStyleOf(t *theme.Tokens) modalStyle {
	dialog := modalHeadingStyle{titleFont: 14, titleLine: 1, font: 14, line: 20.0 / 14, gap: 8, weight: 500}
	alert := modalHeadingStyle{titleFont: 18, titleLine: 28.0 / 18, font: 14, line: 20.0 / 14, gap: 6, weight: 500}
	sheet := modalHeadingStyle{titleFont: 14, titleLine: 20.0 / 14, font: 14, line: 20.0 / 14, gap: 6, weight: 500}
	s := modalStyle{
		shade: .1, blur: 4, width: 448, padding: 24, gap: 24, radius: 1.4, ring: .1, darkRing: .1,
		dialog: dialog, alert: alert, sheet: sheet, alertWidth: 512, smallAlertWidth: 320, alertGap: 24,
		mediaSize: 64, mediaRadius: .8, mediaGap: 24, mediaIcon: 32, sheetPadding: 16, sheetGap: 16,
		dialogClose: modalCloseStyle{inset: 16, size: 32, icon: 16}, sheetClose: modalCloseStyle{inset: 16, size: 32, icon: 16},
	}
	switch style := t.Style.Normalized(); style {
	case theme.StyleNova, theme.StyleLyra, theme.StyleMira:
		s.width, s.padding, s.gap, s.alertWidth, s.alertGap = 384, 16, 16, 384, 16
		s.dialog.titleFont, s.alert.titleFont, s.alert.titleLine = 16, 16, 1.5
		s.mediaSize, s.mediaGap, s.mediaIcon, s.sheet.gap, s.sheetGap = 40, 16, 24, 2, 0
		s.dialogClose.inset, s.sheetClose.inset = 8, 12
		if style == theme.StyleNova {
			s.footerFill = true
			s.sheetGap = 16
		} else {
			s.dialog.titleFont, s.dialog.titleLine, s.dialog.gap = 14, 20.0/14, 4
			s.alert.titleFont, s.alert.titleLine = 14, 20.0/14
			for _, heading := range []*modalHeadingStyle{&s.dialog, &s.alert, &s.sheet} {
				heading.font, heading.line = 12, 1.625
			}
			if style == theme.StyleLyra {
				s.radius, s.mediaRadius = 0, 0
			} else {
				s.shade, s.alertGap, s.smallAlertWidth = .8, 12, 256
				s.mediaSize, s.mediaIcon, s.alert.gap, s.sheet.gap, s.sheetClose.inset = 32, 16, 4, 6, 16
				s.sheetPadding = 24
			}
		}
	case theme.StyleMaia, theme.StyleLuma, theme.StyleRhea:
		s.radius, s.ring, s.alertWidth, s.mediaRadius = 2.6, .05, 448, -1
		s.dialog.titleFont, s.sheet.titleFont, s.sheet.titleLine, s.sheetPadding, s.sheetGap = 16, 16, 1.5, 24, 0
		if style == theme.StyleMaia {
			s.shade, s.darkRing = .8, .05
		} else {
			s.shade, s.blur, s.shadow, s.dialog.gap = .3, 8, 2, 6
			s.dialogClose.fill, s.sheetClose.fill = true, true
			if style == theme.StyleRhea {
				s.radiusCap = 24
			}
		}
	case theme.StyleSera:
		s.shade, s.blur, s.radius, s.shadow, s.alertWidth = .2, 8, 0, 1, 448
		s.alert.gap, s.mediaRadius, s.sheetPadding, s.sheetGap = 8, 0, 32, 0
		s.dialog.titleFont, s.sheet.titleFont, s.sheet.titleLine = 18, 18, 28.0/18
		for _, heading := range []*modalHeadingStyle{&s.dialog, &s.alert, &s.sheet} {
			heading.uppercase, heading.weight, heading.line, heading.descriptionTop = true, 600, 1.625, 2
		}
		s.dialogClose.inset, s.dialogClose.fill, s.sheetClose.fill = 20, true, true
	}
	size, icon := float32(32), float32(16)
	switch t.EffectiveButtonStyle() {
	case theme.StyleNova, theme.StyleLyra, theme.StyleRhea:
		size = 28
	case theme.StyleMira:
		size, icon = 24, 12
	case theme.StyleSera:
		size, icon = 36, 14
	}
	s.dialogClose.size, s.dialogClose.icon = size, icon
	s.sheetClose.size, s.sheetClose.icon = size, icon
	return s
}

func (s modalStyle) corner(t *theme.Tokens) float32 {
	radius := t.Radius * s.radius
	if s.radiusCap > 0 {
		return min(radius, s.radiusCap)
	}
	return radius
}

func (s modalStyle) surface(panel ui.Element, heading modalHeadingStyle) ui.Element {
	tokens := theme.TokensReader()
	c := ui.Current()
	return panel.Style(
		mygostyle.Background(func() mygostyle.Color { return tokens().Popover }),
		mygostyle.TextColor(func() mygostyle.Color { return tokens().PopoverForeground }),
		mygostyle.FontSize(func() float32 { return theme.ControlFontSizeIn(c, heading.font, 0) }),
		mygostyle.LineHeight(heading.line),
	)
}

func (s modalStyle) dialogSurface(panel ui.Element, heading modalHeadingStyle) ui.Element {
	tokens := theme.TokensReader()
	s.surface(panel, heading).Style(mygostyle.BorderWidth(1), mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		appearance := modalStyleOf(t)
		alpha := appearance.ring
		if t.Dark {
			alpha = appearance.darkRing
		}
		return mygostyle.Of(mygostyle.Radius(appearance.corner(t)), mygostyle.BorderColor(t.Foreground.Alpha(alpha)))
	}))
	s.shadowPanel(panel, false)
	return panel
}

func (s modalStyle) shadowPanel(panel ui.Element, sheet bool) {
	switch s.shadow {
	case 2:
		panel.Style(mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 20, Blur: 25, Spread: -5, Color: mygostyle.RGBA(0, 0, 0, .1)}, mygostyle.BoxShadow{X: 0, Y: 8, Blur: 10, Spread: -6, Color: mygostyle.RGBA(0, 0, 0, .1)}))
	case 1:
		panel.Style(mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: mygostyle.RGBA(0, 0, 0, .1)}, mygostyle.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: mygostyle.RGBA(0, 0, 0, .1)}))
	default:
		if sheet {
			panel.Style(mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: mygostyle.RGBA(0, 0, 0, .1)}, mygostyle.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: mygostyle.RGBA(0, 0, 0, .1)}))
		}
	}
}

var modalBlur = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(`package main
func Fragment(dst vec4, pos vec2) vec4 {
 return backdropAt(pos)
}`)
})

func (s modalStyle) backdrop(back ui.Element, progress float32) {
	c := ui.Current()
	back.Style(mygostyle.Background(mygostyle.RGBA(0, 0, 0, s.shade*progress)))
	if progress > 0 {
		ui.Effect(func() {
			c.Preferences()
			modalBoundsIn(c, false)
			back.Repaint()
		})
		back.Draw(func(p *ui.Painter, box ui.Rect) {
			if !p.Preferences().ReduceTransparency {
				draw := func() {
					modalBlur().Draw(p, box, shader.Options{BackdropBlur: s.blur * progress})
				}
				if r := modalBoundsIn(c, true).Radius; r > 0 {
					p.Clip(box, r, draw)
				} else {
					draw()
				}
			}
		})
	}
}
