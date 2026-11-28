package display

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type ansiColor struct {
	index uint16 // One-based. Zero uses the current text or surface color.
	rgb   ui.Color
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
		if !paint.inverted && !paint.faint {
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
		document.language = editor.Language{Name: "ANSI", Tokenizer: editor.TokenizerFunc(func(_ string, line uint64, dst []editor.Token) ([]editor.Token, uint64) {
			if line < uint64(len(lines)) {
				dst = append(dst, lines[line]...)
			}
			return dst, line + 1
		})}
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
	return ansiColor{rgb: ui.RGB(rgb[0], rgb[1], rgb[2])}, n
}

var ansiPaletteLight = [...]uint32{0x20242c, 0xa40e26, 0x0b6b28, 0x795300, 0x164fb2, 0x7a3299, 0x086777, 0x565d68, 0x68717e, 0xb50934, 0x087341, 0x826100, 0x125ccd, 0x9846a9, 0x007381, 0x717a87}
var ansiPaletteDark = [...]uint32{0x9299a3, 0xff7b72, 0x7ee787, 0xe3b341, 0x79c0ff, 0xd2a8ff, 0x56d4dd, 0xc9d1d9, 0x8b949e, 0xffa198, 0xaff5b4, 0xf8e3a1, 0xa5d6ff, 0xe2c5ff, 0x8ae5e7, 0xf0f6fc}

func (c ansiColor) resolve(fallback ui.Color, dark bool) ui.Color {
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
		return ui.RGB(uint8(packed>>16), uint8(packed>>8), uint8(packed))
	}
	if n >= 232 {
		value := uint8(8 + 10*(n-232))
		return ui.RGB(value, value, value)
	}
	x := n - 16
	levels := [...]uint8{0, 95, 135, 175, 215, 255}
	return ui.RGB(levels[x/36], levels[x/6%6], levels[x%6])
}

func (a ansiPaint) colors(text, surface ui.Color, dark bool) (fg, bg ui.Color) {
	fg, bg = a.foreground.resolve(text, dark), a.background.resolve(surface, dark)
	if a.inverted {
		fg, bg = bg, fg
	}
	if a.faint {
		fg = theme.Mix(fg, bg, .42)
	}
	return fg, bg
}

func (s *CodeBlockState) applyANSI(document *codeANSIDocument, ct *editor.Theme, surface ui.Color, dark bool) {
	for i, paint := range document.paints {
		fg, _ := paint.colors(ct.Text, surface, dark)
		ct.Tokens[i] = editor.TokenStyle{Color: fg, Bold: paint.bold, Italic: paint.italic}
	}
	if !s.ansiActive {
		s.callerBackgrounds, s.ansiActive = s.Editor.TextBackgrounds, true
	}
	s.ansiBackgrounds = append(s.ansiBackgrounds[:0], s.callerBackgrounds...)
	for _, run := range document.backgrounds {
		_, bg := run.paint.colors(ct.Text, surface, dark)
		s.ansiBackgrounds = append(s.ansiBackgrounds, editor.TextBackground{Start: run.start, End: run.end, Color: bg})
	}
	s.Editor.TextBackgrounds = s.ansiBackgrounds
}
