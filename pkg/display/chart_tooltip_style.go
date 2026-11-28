package display

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func chartTooltipSurface(c *ui.Context, t *theme.Tokens) ui.Element {
	root := ui.Column(c).Gap(6).MinWidth(128).Padding(6, 10).FontSize(12).LineHeight(4.0 / 3)
	shadow := ui.RGBA(0, 0, 0, .1)
	preset := t.Style.Normalized()
	switch preset {
	case theme.StyleLuma, theme.StyleRhea, theme.StyleSera:
		root.Background(t.Popover).TextColor(t.PopoverForeground)
		if preset == theme.StyleSera {
			return root.Shadow(0, 1, 3, 0, shadow).Shadow(0, 1, 2, -1, shadow).
				Shadow(0, 0, 0, 1, t.Foreground.Alpha(.1))
		}
		alpha := float32(.05)
		if t.Dark {
			alpha = .1
		}
		return root.Radius(t.RadiusXL()).Shadow(0, 10, 15, -3, shadow).Shadow(0, 4, 6, -4, shadow).
			Shadow(0, 0, 0, 1, t.Foreground.Alpha(alpha))
	case theme.StyleLyra:
		root.Radius(0)
	case theme.StyleMira:
		root.Radius(t.RadiusLG()).LineHeight(1.625)
	default:
		root.Radius(t.RadiusLG())
	}
	return root.Background(t.Background).Border(1, t.Border.Alpha(.5)).
		Shadow(0, 20, 25, -5, shadow).Shadow(0, 8, 10, -6, shadow)
}
