package conversation

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type messageStyle struct {
	font, line, rowGap, contentGap, groupGap, scrollGap float32
	metadataFont, metadataLine, metadataX, tracking     float32
	uppercase                                           bool
}

func messageStyleOf(preset theme.Style) messageStyle {
	style := messageStyle{
		font: 14, line: 20.0 / 14, rowGap: 8, contentGap: 10, groupGap: 8, scrollGap: 32,
		metadataFont: 12, metadataLine: 4.0 / 3, metadataX: 12,
	}
	switch preset.Normalized() {
	case theme.StyleNova:
		style.scrollGap = 24
	case theme.StyleMaia, theme.StyleLuma:
		style.metadataX = 14
	case theme.StyleLyra, theme.StyleMira:
		style.font, style.line, style.rowGap, style.contentGap, style.groupGap, style.scrollGap = 12, 4.0/3, 6, 8, 6, 24
		style.metadataX = 10
		if preset == theme.StyleMira {
			style.line, style.metadataFont, style.metadataLine = 1.625, 10, 1.625
		}
	case theme.StyleSera:
		style.metadataX, style.tracking, style.uppercase = 16, .025, true
	}
	return style
}

// MessageMetadataText renders text in a header or footer. The Sera style
// uppercases the display according to the locale and retains the original name.
func MessageMetadataText(text string) ui.Element {
	c := ui.Current()
	initial := ui.Untrack(theme.TokensOf).Style
	tokens := theme.TokensSource()
	return ui.Text(func() string {
		style := initial
		if tokens != nil {
			style = tokens().Style
		}
		if messageStyleOf(style).uppercase {
			return cases.Upper(language.Make(c.Locale())).String(text)
		}
		return text
	}).Label(text)
}
