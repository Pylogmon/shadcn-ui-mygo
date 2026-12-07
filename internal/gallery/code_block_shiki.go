package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type codeSourceHighlightSpan struct {
	start, end  int
	light, dark string
}

func compileCodeSourceHighlights(source string, tokens []codeSourceHighlightSpan) [2]*display.CodeBlockHighlights {
	var result [2]*display.CodeBlockHighlights
	spans := make([]display.CodeBlockHighlightSpan, len(tokens))
	for i := range result {
		for j, token := range tokens {
			color := token.light
			if i == 1 {
				color = token.dark
			}
			spans[j] = display.CodeBlockHighlightSpan{Start: token.start, End: token.end, Foreground: s.Hex(color)}
		}
		var err error
		result[i], err = display.NewCodeBlockHighlights(source, spans)
		if err != nil {
			panic(err)
		}
	}
	return result
}

func codeRecipeHighlights(language string) *display.CodeBlockHighlights {
	palette := codeSourceHighlights[language]
	if theme.TokensOf().Dark {
		return palette[1]
	}
	return palette[0]
}
