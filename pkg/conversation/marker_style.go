package conversation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type markerStyle struct {
	font, line, icon, tracking float32
}

func markerStyleOf(preset theme.Style) markerStyle {
	s := markerStyle{font: 14, line: 20.0 / 14, icon: 16}
	switch preset.Normalized() {
	case theme.StyleLyra:
		s.font, s.line, s.icon = 12, 4.0/3, 14
	case theme.StyleMira:
		s.font, s.line, s.icon = 12, 1.625, 14
	case theme.StyleSera:
		s.font, s.line, s.tracking = 12, 4.0/3, .025
	}
	return s
}

func markerDisplayText(c *ui.Context, text string, uppercase bool) string {
	if uppercase {
		return cases.Upper(language.Make(c.Locale())).String(text)
	}
	return text
}
