package overlay

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

func toastCornerRadius(t *theme.Tokens) float32 {
	switch t.Style.Normalized() {
	case theme.StyleLyra, theme.StyleSera:
		return 0
	case theme.StyleMira:
		return t.RadiusMD()
	default:
		return t.Radius * 1.8
	}
}
