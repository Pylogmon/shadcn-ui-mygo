package display

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// CodeBlockHighlightSpan styles a half-open UTF-8 byte range in the code
// after CRLF newlines are normalized to LF. Zero colors use the code text
// color and leave the existing background visible, respectively.
type CodeBlockHighlightSpan struct {
	Start, End             int
	Foreground, Background mygostyle.Color
	Bold, Italic           bool
}

// CodeBlockHighlights holds precomputed highlighting for one source string.
// It can be reused across CodeBlocks and frames.
type CodeBlockHighlights struct {
	source      string
	lines       [][]editor.Token
	styles      []editor.TokenStyle
	backgrounds []editor.TextBackground
}

// NewCodeBlockHighlights accepts ordered, nonoverlapping spans whose
// endpoints are rune boundaries. Source gaps use the default text style.
// After the editor's 24 extra foreground styles are used, further foreground
// styles use the default text style. Backgrounds have no such limit.
func NewCodeBlockHighlights(source string, spans []CodeBlockHighlightSpan) (*CodeBlockHighlights, error) {
	source = strings.ReplaceAll(source, "\r\n", "\n")
	if !utf8.ValidString(source) {
		return nil, fmt.Errorf("display: code highlight source must be valid UTF-8")
	}
	result := &CodeBlockHighlights{source: source, styles: []editor.TokenStyle{{}}}
	kinds := make([]editor.TokenKind, len(spans))
	styleKinds := make(map[editor.TokenStyle]editor.TokenKind)
	previousEnd := 0
	for i, span := range spans {
		if span.Start < previousEnd || span.End <= span.Start || span.End > len(source) ||
			!utf8.RuneStart(source[span.Start]) || span.End < len(source) && !utf8.RuneStart(source[span.End]) {
			return nil, fmt.Errorf("display: invalid code highlight span %d", i)
		}
		previousEnd = span.End
		style := editor.TokenStyle{Color: span.Foreground, Bold: span.Bold, Italic: span.Italic}
		if style != (editor.TokenStyle{}) {
			kind, exists := styleKinds[style]
			if !exists && len(result.styles) <= int(editor.TokenInvalid) {
				kind = editor.TokenKind(len(result.styles))
				styleKinds[style] = kind
				result.styles = append(result.styles, style)
			}
			kinds[i] = kind
		}
		if span.Background.A > 0 {
			result.backgrounds = append(result.backgrounds, editor.TextBackground{Start: span.Start, End: span.End, Color: span.Background})
		}
	}
	result.lines = make([][]editor.Token, 0, strings.Count(source, "\n")+1)
	offset, i := 0, 0
	for line := range strings.SplitSeq(source, "\n") {
		end := offset + len(line)
		var tokens []editor.Token
		cursor := offset
		for i < len(spans) && spans[i].Start < end {
			span := spans[i]
			stop := min(span.End, end)
			if stop > cursor && kinds[i] != editor.TokenText {
				if span.Start > cursor {
					tokens = append(tokens, editor.Token{End: span.Start - offset, Kind: editor.TokenText})
				}
				tokens = append(tokens, editor.Token{End: stop - offset, Kind: kinds[i]})
				cursor = stop
			}
			if span.End > end {
				break
			}
			i++
		}
		result.lines = append(result.lines, tokens)
		offset = end + 1
	}
	return result, nil
}

type codeHighlightLines struct {
	lines [][]editor.Token
}

func (h *codeHighlightLines) Edit(_, _ editor.Snapshot, _ []editor.Change) {
	// This snapshot still describes the original code. Wait for a new set.
	h.lines = nil
}

func (*codeHighlightLines) Highlight(_ int, _ time.Duration) bool { return true }

func (h *codeHighlightLines) Tokens(line int, _ string, dst []editor.Token) ([]editor.Token, bool) {
	if line >= 0 && line < len(h.lines) {
		dst = append(dst, h.lines[line]...)
	}
	return dst, true
}

func snapshotCodeHighlighter(source string, lines [][]editor.Token) func(editor.Snapshot, func()) editor.Highlighter {
	return func(text editor.Snapshot, _ func()) editor.Highlighter {
		highlighter := &codeHighlightLines{}
		if text.Len() == len(source) && text.String() == source {
			highlighter.lines = lines
		}
		return highlighter
	}
}

func (s *CodeBlockState) highlightLanguage(base *editor.Language, highlights *CodeBlockHighlights) *editor.Language {
	if highlights == nil {
		s.highlights, s.baseLanguage, s.styledLanguage = nil, nil, nil
		return base
	}
	if s.highlights != highlights || s.baseLanguage != base {
		language := editor.Language{Name: "Precomputed highlights"}
		if base != nil {
			language = *base
		}
		language.Tokenizer = editor.HighlighterFunc(snapshotCodeHighlighter(highlights.source, highlights.lines))
		s.highlights, s.baseLanguage, s.styledLanguage = highlights, base, &language
	}
	return s.styledLanguage
}

func (s *CodeBlockState) applyHighlights(highlights *CodeBlockHighlights, ct *editor.Theme) {
	for i, style := range highlights.styles {
		if style.Color == (mygostyle.Color{}) {
			style.Color = ct.Text
		}
		ct.Tokens[i] = style
	}
	s.prepareCodeBackgrounds()
	s.decoratedBackgrounds = append(s.decoratedBackgrounds, highlights.backgrounds...)
	s.Editor.TextBackgrounds = s.decoratedBackgrounds
}
