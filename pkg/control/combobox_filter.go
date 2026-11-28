package control

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/search"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/unicode/rangetable"
)

var (
	comboSearchAssigned = rangetable.Assigned(search.UnicodeVersion)
	comboModernFold     = cases.Fold()
)

// comboLabelFilter preserves Base UI's fixed UTF-16 window before comparison.
// A variable-length substring search would also match expansions such as ß/ss
// and composed/decomposed forms that the source's slice boundaries exclude.
type comboLabelFilter struct {
	width      int
	pattern    *search.Pattern
	zero       *search.Pattern
	emptyQuery bool
}

func newComboLabelFilter(query, locale string) comboLabelFilter {
	matcher := search.New(language.Make(locale), search.Loose)
	text := comboFilterText(query)
	zero := matcher.CompileString("")
	return comboLabelFilter{
		width:      len(utf16.Encode([]rune(query))),
		pattern:    matcher.CompileString(text),
		zero:       zero,
		emptyQuery: comboCollationEmpty(zero, text),
	}
}

func (f comboLabelFilter) contains(label string) bool {
	if f.width == 0 {
		return true
	}
	units := utf16.Encode([]rune(label))
	for start := 0; start+f.width <= len(units); start++ {
		end := start + f.width
		// JavaScript slices may contain an isolated surrogate. It cannot equal
		// a valid Go query; do not turn it into U+FFFD during UTF-16 decoding.
		if units[start] >= 0xDC00 && units[start] <= 0xDFFF || units[end-1] >= 0xD800 && units[end-1] <= 0xDBFF {
			continue
		}
		window := comboFilterText(string(utf16.Decode(units[start:end])))
		if f.emptyQuery {
			if comboCollationEmpty(f.zero, window) {
				return true
			}
			continue
		}
		begin, matchedEnd := f.pattern.IndexString(window, search.Anchor)
		if begin == 0 && matchedEnd == len(window) {
			return true
		}
	}
	return false
}

func comboCollationEmpty(zero *search.Pattern, text string) bool {
	// The search API does not report an empty input as an anchored match.
	// Nonempty inputs may also consist entirely of zero-weight collation
	// elements (for example ZWJ or a combining accent at base sensitivity).
	// Consume only prefixes accepted by the public empty search pattern; a
	// later non-ignorable element must still make the comparison unequal.
	for text != "" {
		begin, end := zero.IndexString(text, search.Anchor)
		if begin != 0 || end <= 0 {
			return false
		}
		text = text[end:]
	}
	return true
}

func comboFilterText(text string) string {
	// Intl ignorePunctuation ignores punctuation and spacing, retaining
	// symbols such as + and $. Normalize only after the UTF-16 window has
	// been cut so expansions do not change which windows Base UI compares.
	text = norm.NFD.String(text)
	var out strings.Builder
	out.Grow(len(text))
	var starter rune
	for _, r := range text {
		if unicode.IsPunct(r) || unicode.IsSpace(r) || comboIgnoredSearchFormat(r) {
			continue
		}
		if r >= '\u0653' && r <= '\u0655' {
			// Madda and the combining hamza marks have no primary weight in
			// the current search profile. Standalone hamza remains significant.
			continue
		}
		if unicode.IsMark(r) {
			if comboCyrillicSearchAccent(starter, r) {
				continue
			}
		} else {
			starter = r
		}
		if r >= 0x80 && comboSearchAssigned != nil && !unicode.Is(comboSearchAssigned, r) {
			// x/text/search still has Unicode 6.2 weights. Fold later case
			// pairs and compatibility characters with the current Unicode data,
			// leaving older locale-tailored letters for the search collator.
			out.WriteString(comboModernSearchRune(r))
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func comboModernSearchRune(r rune) string {
	// These modifier letters have root primary weights, even in languages
	// that give the ordinary letters æ and ø distinct weights.
	switch r {
	case '\U00010783':
		return "ae"
	case '\U000107A2':
		return "o"
	}
	return comboModernFold.String(norm.NFKD.String(string(r)))
}

func comboIgnoredSearchFormat(r rune) bool {
	switch r {
	case '\u061C', '\u180E', '\u180F':
		return true
	}
	// Egyptian Hieroglyph format controls are primary-ignorable in search.
	// The six blank and lost-sign characters in the middle have a weight.
	return r >= '\U00013430' && r <= '\U00013440' || r >= '\U00013447' && r <= '\U00013455'
}

func comboCyrillicSearchAccent(starter, accent rune) bool {
	if !unicode.Is(unicode.Cyrillic, starter) {
		return false
	}
	switch accent {
	case '\u0300', '\u0301', '\u0304', '\u0308', '\u030B', '\u030F':
		return true
	case '\u0306':
		// Short I (й) is a distinct letter, including in decomposed form.
		return starter != 'И' && starter != 'и'
	}
	return false
}

// ECMAScript String.trim includes FEFF but excludes the NEL control U+0085.
// Keep the editor's raw query; use this only for the source filtering policy.
func comboTrimQuery(query string) string {
	return strings.TrimFunc(query, func(r rune) bool {
		switch r {
		case '\t', '\n', '\v', '\f', '\r', '\u2028', '\u2029', '\uFEFF':
			return true
		}
		return unicode.Is(unicode.Zs, r)
	})
}
