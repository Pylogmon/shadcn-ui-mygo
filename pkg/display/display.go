// Package display provides shadcn's surfaces, typography and status components.
package display

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func Card(content func()) ui.Element {
	tokens := theme.TokensReader()
	return cardSurface(tokens).Style(s.Dynamic(func() s.Attr {
		spacing := cardStyleOf(tokens().Style).spacing
		return s.Of(s.Gap(spacing), s.Padding(spacing))
	})).Children(func() { theme.WithSurfaceFrom(func() s.Color { return tokens().Card }, content) })
}
func CardHeader(title, description string) ui.Element {
	tokens := theme.TokensReader()
	return ui.Column().Style(s.Gap(func() float32 { return cardStyleOf(tokens().Style).headerGap })).Children(func() {
		CardTitle(title)
		if description != "" {
			CardDescription(description)
		}
	})
}
func CardContent(content func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(content)
}
func CardFooter(content func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(content)
}

type SeparatorProps struct {
	// Semantic exposes a named/oriented separator to assistive technology.
	// The default is decorative, as in shadcn's separator primitive.
	Semantic bool
	Label    string
}

func Separator(vertical bool, props ...SeparatorProps) ui.Element {
	tokens := theme.TokensReader()
	e := ui.Box().Style(s.Background(func() s.Color { return tokens().Border }), s.NoShrink(true))
	p := SeparatorProps{}
	if len(props) > 0 {
		p = props[0]
	}
	if p.Semantic {
		e.Role(ui.RoleSeparator).Label(p.Label)
		if vertical {
			e.Orientation(ui.Vertical)
		} else {
			e.Orientation(ui.Horizontal)
		}
	} else {
		e.AccessHidden(true)
	}
	if vertical {
		return e.Style(s.Width(1), s.AlignSelf(s.Stretch))
	}
	return e.Style(s.Height(1), s.Width(s.Fill))
}

// Initials uses Unicode words and runes so names need not be Latin text.
func Initials(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(parts[0])
	result := string(first)
	if len(parts) > 1 {
		last, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
		result += string(last)
	}
	return strings.ToUpper(result)
}
