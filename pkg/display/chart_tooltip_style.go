package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func chartTooltipSurface(t *theme.Tokens) ui.Element {
	root := ui.Column().Style(s.Gap(6), s.MinWidth(128), s.Padding(6, 10), s.FontSize(12), s.LineHeight(4.0/3))
	shadow := s.RGBA(0, 0, 0, .1)
	preset := t.Style.Normalized()
	switch preset {
	case theme.StyleLuma, theme.StyleRhea, theme.StyleSera:
		root.Style(s.Background(t.Popover), s.TextColor(t.PopoverForeground))
		if preset == theme.StyleSera {
			return root.Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: shadow}, s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: -1, Color: shadow}, s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: t.Foreground.Alpha(.1)}))
		}
		alpha := float32(.05)
		if t.Dark {
			alpha = .1
		}
		return root.Style(s.Radius(t.RadiusXL()), s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: shadow}, s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: shadow}, s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: t.Foreground.Alpha(alpha)}))
	case theme.StyleLyra:
		root.Style(s.Radius(0))
	case theme.StyleMira:
		root.Style(s.Radius(t.RadiusLG()), s.LineHeight(1.625))
	default:
		root.Style(s.Radius(t.RadiusLG()))
	}
	return root.Style(s.Background(t.Background), s.BorderWidth(1), s.BorderColor(t.Border.Alpha(.5)), s.Shadow(s.BoxShadow{X: 0, Y: 20, Blur: 25, Spread: -5, Color: shadow}, s.BoxShadow{X: 0, Y: 8, Blur: 10, Spread: -6, Color: shadow}))
}
