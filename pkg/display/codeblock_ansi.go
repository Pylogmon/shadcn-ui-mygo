package display

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

type ansiColor struct {
	index uint16 // One-based. Zero uses the current text or surface color.
	rgb   style.Color
}

type ansiPaint struct {
	foreground, background        ansiColor
	bold, faint, italic, inverted bool
}

type ansiBackground struct {
	start, end int
	paint      ansiPaint
}

type codeANSIDocument struct {
	source, text string
	language     editor.Language
	paints       []ansiPaint
	backgrounds  []ansiBackground
}

func codeANSILanguage(name string) bool { return strings.EqualFold(strings.TrimSpace(name), "ansi") }

// CodeBlockANSIText returns the visible text of terminal output for use with
// a custom CodeBlockCopyButton. Terminal control sequences are discarded.
func CodeBlockANSIText(source string) string { return parseCodeANSI(source, false).text }

func (s *CodeBlockState) ansiDocument(source string) *codeANSIDocument {
	if s.ansi == nil || s.ansi.source != source {
		s.ansi = parseCodeANSI(source, true)
	}
	return s.ansi
}

func parseCodeANSI(source string, styled bool) *codeANSIDocument {
	document := &codeANSIDocument{source: source}
	var text strings.Builder
	text.Grow(len(source))
	var paint ansiPaint
	var lines [][]editor.Token
	var tokens []editor.Token
	styleKinds := map[ansiPaint]editor.TokenKind{}
	document.paints = append(document.paints, ansiPaint{})
	lineStart := 0
	for i := 0; i < len(source); {
		start := i
		ch := source[i]
		i++
		switch {
		case ch == '\x1b':
			var codes string
			i, codes = ansiSequence(source, i)
			if styled && codes != "\x00" {
				paint.apply(codes)
			}
			continue
		case ch == '\n':
			text.WriteByte(ch)
			if styled {
				lines = append(lines, tokens)
				tokens = nil
				lineStart = text.Len()
				// Completed log lines have independent styles, as in Shiki.
				paint = ansiPaint{}
			}
			continue
		case ch == '\t' || ch >= ' ' && ch != '\x7f':
			for i < len(source) && source[i] >= ' ' && source[i] != '\x7f' {
				i++
			}
		default:
			continue
		}
		begin := text.Len()
		text.WriteString(source[start:i])
		if !styled {
			continue
		}
		if paint.background != (ansiColor{}) || paint.inverted {
			document.backgrounds = append(document.backgrounds, ansiBackground{begin, text.Len(), paint})
		}
		ink := paint
		if !paint.inverted {
			ink.background = ansiColor{}
		}
		kind := editor.TokenText
		if ink != (ansiPaint{}) {
			kind = styleKinds[ink]
			if kind == editor.TokenText && len(document.paints) <= int(editor.TokenInvalid) {
				kind = editor.TokenKind(len(document.paints))
				styleKinds[ink] = kind
				document.paints = append(document.paints, ink)
			}
		}
		end := text.Len() - lineStart
		if n := len(tokens); n > 0 && tokens[n-1].Kind == kind {
			tokens[n-1].End = end
		} else {
			tokens = append(tokens, editor.Token{End: end, Kind: kind})
		}
	}
	document.text = text.String()
	if styled {
		lines = append(lines, tokens)
		document.language = editor.Language{Name: "ANSI", Tokenizer: editor.HighlighterFunc(snapshotCodeHighlighter(document.text, lines))}
	}
	return document
}

// The sentinel distinguishes a non-SGR sequence from ESC[m, which resets it.
func ansiSequence(source string, start int) (int, string) {
	const other = "\x00"
	if start >= len(source) {
		return start, other
	}
	switch source[start] {
	case '[':
		for i := start + 1; i < len(source); i++ {
			b := source[i]
			if b >= '@' && b <= '~' {
				if b == 'm' {
					return i + 1, source[start+1 : i]
				}
				return i + 1, other
			}
			if b < ' ' || b > '?' {
				return i, other
			}
		}
		return len(source), other
	case ']', 'P', '^', '_', 'X':
		for i := start + 1; i < len(source); i++ {
			if source[i] == '\n' {
				return i, other
			}
			if source[i] == '\a' && source[start] == ']' {
				return i + 1, other
			}
			if source[i] == '\x1b' && i+1 < len(source) && source[i+1] == '\\' {
				return i + 2, other
			}
		}
		return len(source), other
	default:
		i := start
		for i < len(source) && source[i] >= ' ' && source[i] <= '/' {
			i++
		}
		if i < len(source) && source[i] >= '0' && source[i] <= '~' {
			i++
		}
		return i, other
	}
}

func (p *ansiPaint) apply(codes string) {
	fields := strings.Split(codes, ";")
	for i := 0; i < len(fields); i++ {
		code, err := strconv.Atoi(fields[i])
		if err != nil && fields[i] != "" {
			continue
		}
		switch {
		case code == 0:
			*p = ansiPaint{}
		case code == 1:
			p.bold = true
		case code == 2:
			p.faint = true
		case code == 3 || code == 23:
			p.italic = code == 3
		case code == 7 || code == 27:
			p.inverted = code == 7
		case code == 22:
			p.bold, p.faint = false, false
		case code >= 30 && code <= 37:
			p.foreground = ansiColor{index: uint16(code - 29)}
		case code >= 40 && code <= 47:
			p.background = ansiColor{index: uint16(code - 39)}
		case code >= 90 && code <= 97:
			p.foreground = ansiColor{index: uint16(code - 81)}
		case code >= 100 && code <= 107:
			p.background = ansiColor{index: uint16(code - 91)}
		case code == 39:
			p.foreground = ansiColor{}
		case code == 49:
			p.background = ansiColor{}
		case (code == 38 || code == 48 || code == 58) && i+1 < len(fields):
			color, used := ansiExtendedColor(fields[i+1:])
			i += used
			if color != (ansiColor{}) {
				if code == 38 {
					p.foreground = color
				} else if code == 48 {
					p.background = color
				}
			}
		}
	}
}

func ansiExtendedColor(fields []string) (ansiColor, int) {
	n := 1
	switch fields[0] {
	case "5":
		n = 2
	case "2":
		n = 4
	default:
		return ansiColor{}, n
	}
	if len(fields) < n {
		return ansiColor{}, len(fields)
	}
	var rgb [3]uint8
	for j := 1; j < n; j++ {
		v, err := strconv.ParseUint(fields[j], 10, 8)
		if err != nil {
			return ansiColor{}, n
		}
		rgb[j-1] = uint8(v)
	}
	if n == 2 {
		return ansiColor{index: uint16(rgb[0]) + 1}, n
	}
	return ansiColor{rgb: style.RGB(rgb[0], rgb[1], rgb[2])}, n
}

// The basic and bright colors come from the pinned Shiki GitHub palettes.
var ansiPaletteLight = [...]uint32{
	0x24292e, 0xd73a49, 0x28a745, 0xdbab09, 0x0366d6, 0x5a32a3, 0x1b7c83, 0x6a737d,
	0x959da5, 0xcb2431, 0x22863a, 0xb08800, 0x005cc5, 0x5a32a3, 0x3192aa, 0xd1d5da,
}
var ansiPaletteDark = [...]uint32{
	0x586069, 0xea4a5a, 0x34d058, 0xffea7f, 0x2188ff, 0xb392f0, 0x39c5cf, 0xd1d5da,
	0x959da5, 0xf97583, 0x85e89d, 0xffea7f, 0x79b8ff, 0xb392f0, 0x56d4dd, 0xfafbfc,
}

func (c ansiColor) resolve(fallback style.Color, dark bool) style.Color {
	if c.rgb.A != 0 {
		return c.rgb
	}
	if c.index == 0 {
		return fallback
	}
	n := int(c.index) - 1
	if n < 16 {
		packed := ansiPaletteLight[n]
		if dark {
			packed = ansiPaletteDark[n]
		}
		return style.RGB(uint8(packed>>16), uint8(packed>>8), uint8(packed))
	}
	if n >= 232 {
		value := uint8(8 + 10*(n-232))
		return style.RGB(value, value, value)
	}
	x := n - 16
	levels := [...]uint8{0, 95, 135, 175, 215, 255}
	return style.RGB(levels[x/36], levels[x/6%6], levels[x%6])
}

func (a ansiPaint) colors(text, surface style.Color, dark bool) (fg, bg style.Color) {
	fg, bg = a.foreground.resolve(text, dark), a.background.resolve(surface, dark)
	if a.inverted {
		fg, bg = bg, fg
	}
	if a.faint {
		fg = fg.Alpha(.5)
	}
	return fg, bg
}

func (s *CodeBlockState) applyANSI(document *codeANSIDocument, ct *editor.Theme, surface style.Color, dark bool) {
	for i, paint := range document.paints {
		fg, _ := paint.colors(ct.Text, surface, dark)
		ct.Tokens[i] = editor.TokenStyle{Color: fg, Bold: paint.bold, Italic: paint.italic}
	}
	s.prepareCodeBackgrounds()
	for _, run := range document.backgrounds {
		_, bg := run.paint.colors(ct.Text, surface, dark)
		s.decoratedBackgrounds = append(s.decoratedBackgrounds, editor.TextBackground{Start: run.start, End: run.end, Color: bg})
	}
	s.Editor.TextBackgrounds = s.decoratedBackgrounds
}
