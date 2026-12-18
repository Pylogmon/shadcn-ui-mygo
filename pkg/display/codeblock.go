package display

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type CodeBlockVariant uint8

const (
	CodeBlockDefault CodeBlockVariant = iota
	CodeBlockDestructive
)

type CodeBlockSize uint8

const (
	CodeBlockDefaultSize CodeBlockSize = iota
	CodeBlockSmall
)

type CodeBlockScrollFade uint8

const (
	// CodeBlockScrollFadeAuto reveals the vertical fades when wrapping.
	CodeBlockScrollFadeAuto CodeBlockScrollFade = iota
	// CodeBlockScrollFadeVertical reveals the top and bottom fades according
	// to the native editor's vertical scroll position and remaining content.
	CodeBlockScrollFadeVertical
	// CodeBlockScrollFadeBottom marks a fixed excerpt with more content below.
	CodeBlockScrollFadeBottom
	// CodeBlockScrollFadeNone keeps the entire viewport opaque.
	CodeBlockScrollFadeNone
)

type CodeBlockLineVariant uint8

const (
	CodeLineDefault CodeBlockLineVariant = iota
	CodeLineAdded
	CodeLineRemoved
	CodeLineHighlighted
)

// CodeBlockLine describes a logical native-editor line. Its sign is decorative,
// so selecting/copying the text never adds diff signs or line numbers.
type CodeBlockLine struct {
	Index   int
	Variant CodeBlockLineVariant
}

// CodeBlockState optionally lets the app retain and inspect the actual native
// editor across owner removal. Code is controlled by CodeBlockProps, while the
// native Editor owns selections, scroll position and find state.
type CodeBlockState struct {
	Editor                       editor.State
	source                       string
	ready                        bool
	ansi                         *codeANSIDocument
	highlights                   *CodeBlockHighlights
	baseLanguage, styledLanguage *editor.Language
	usingDecorations             bool
	decoratedBackgrounds         []editor.TextBackground
	callerBackgrounds            []editor.TextBackground
}

type CodeBlockProps struct {
	Title, Language, Code string
	Source                *ui.Signal[string] // Overrides Code while mounted.
	LanguageSource        *ui.Signal[string]
	LineNumbers           bool
	// Height is the native viewport's height. CodeBlock defaults it to 200;
	// CodeBlockWith defaults to content height. FitContent requests auto sizing
	// explicitly, with optional MinHeight/MaxHeight bounds.
	Height, MinHeight, MaxHeight float32
	FitContent, Wrap             bool
	WrapSource                   func() bool
	MaxHeightSource              func() float32
	HideCopy, HideHeader         bool
	Variant                      CodeBlockVariant
	Size                         CodeBlockSize
	SizeSource                   func() CodeBlockSize
	ScrollFade                   CodeBlockScrollFade
	ScrollFadeSource             func() CodeBlockScrollFade
	Label, Description           string
	StartLine                    int
	Lines                        []CodeBlockLine
	LinesSource                  func() []CodeBlockLine
	// SkipTab skips the code editor during Tab and Shift+Tab traversal.
	// It still accepts pointer and explicit focus, and actions keep their order.
	SkipTab       bool
	SkipTabSource func() bool
	// Highlights supplies precomputed token styles for the current Code.
	// ANSI and mismatched source use their ordinary highlighting.
	Highlights      *CodeBlockHighlights
	HighlightSource *ui.Signal[*CodeBlockHighlights]
	State           *CodeBlockState
	Handle          *ui.Element
	OnCopy          func(string)
	OnCopyError     func(error)
}

type CodeBlockSlots struct {
	// Header replaces the title area; Actions replaces the default copy action.
	// Without a header, Actions float at the logical end as in the source.
	Header, Actions, Footer func()
}

type CodeBlockContentProps struct {
	Language, Label, Description string
	Wrap, LineNumbers            bool
	WrapSource                   func() bool
	StartLine                    int
	Height, MinHeight, MaxHeight float32
	MaxHeightSource              func() float32
	ScrollFade                   CodeBlockScrollFade
	ScrollFadeSource             func() CodeBlockScrollFade
	Lines                        []CodeBlockLine
	LinesSource                  func() []CodeBlockLine
	SkipTab                      bool
	SkipTabSource                func() bool
	Highlights                   *CodeBlockHighlights
	HighlightSource              *ui.Signal[*CodeBlockHighlights]
	LanguageSource               *ui.Signal[string]
	State                        *CodeBlockState
	Source                       *ui.Signal[string]
	Handle                       *ui.Element
}

type CodeBlockCopyProps struct {
	Label, CopiedLabel string
	Disabled           bool
	DisabledSource     func() bool
	OnCopy             func(string)
	OnError            func(error)
}

type codeBlockSlot uint8

const (
	codeHeader codeBlockSlot = iota
	codeTitle
	codeActions
	codeContent
	codeFooter
	codeNativeEditor
	codeGutter
	codeCopy
)

type codeBlockScope struct {
	size                     func() CodeBlockSize
	variant                  CodeBlockVariant
	header, footer, floating bool
}

func (s codeBlockScope) currentSize() CodeBlockSize {
	if s.size == nil {
		return CodeBlockDefaultSize
	}
	return s.size()
}

var codeBlockScopes sync.Map // map[*ui.Context]codeBlockScope

func codeScope() codeBlockScope {
	if scope, ok := codeBlockScopes.Load(ui.Current()); ok {
		return scope.(codeBlockScope)
	}
	return codeBlockScope{}
}

func codeForeground() mygostyle.Color {
	return codeBlockInk(ui.Untrack(theme.TokensOf), codeScope().variant)
}

func codeBlockInk(t *theme.Tokens, variant CodeBlockVariant) mygostyle.Color {
	if variant == CodeBlockDestructive {
		return t.Destructive
	}
	return t.Foreground
}

// CodeBlock retains the original bounded native-editor API. CodeBlockWith is
// the compound/content-sized entry point.
func CodeBlock(p CodeBlockProps) ui.Element {
	if p.Height == 0 && !p.FitContent {
		p.Height = 200
	}
	return CodeBlockWith(p, CodeBlockSlots{})
}

func CodeBlockWith(p CodeBlockProps, slots CodeBlockSlots) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	size := p.SizeSource
	if size == nil {
		size = func() CodeBlockSize { return p.Size }
	}
	header := !p.HideHeader && (slots.Header != nil || p.Title != "" || p.Language != "")
	previous, nested := codeBlockScopes.Swap(c, codeBlockScope{size: size, variant: p.Variant, header: header, footer: slots.Footer != nil, floating: !header})
	defer func() {
		if nested {
			codeBlockScopes.Store(c, previous)
		} else {
			codeBlockScopes.Delete(c)
		}
	}()
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip))
	if p.State == nil {
		p.State = &CodeBlockState{}
	}
	copyValue := func() string {
		value := p.Code
		if p.Source != nil {
			value = p.Source.Peek()
		}
		language := p.Language
		if p.LanguageSource != nil {
			language = p.LanguageSource.Peek()
		}
		if codeANSILanguage(language) {
			return p.State.ansiDocument(value).text
		}
		return value
	}
	root.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		if size() == CodeBlockSmall {
			return mygostyle.Of(mygostyle.FontSize(12), mygostyle.LineHeight(16.0/12.0))
		}
		return mygostyle.Of(mygostyle.FontSize(14), mygostyle.LineHeight(20.0/14.0))
	}))
	if p.Label != "" {
		root.Role(ui.RoleGroup).Label(p.Label).Description(p.Description)
	}
	var target ui.Element
	invalid := ui.NewSignal(false)
	root.Invalid(func() bool { return invalid.Get() || !codeFinite(p.Height) || p.Height < 0 }).Group()
	actions := func() {
		if slots.Actions != nil {
			slots.Actions()
		} else if !p.HideCopy {
			codeBlockCopyButton(copyValue, CodeBlockCopyProps{Label: "Copy code", OnCopy: p.OnCopy, OnError: p.OnCopyError})
		}
	}
	root.Children(func() {
		if header {
			CodeBlockHeader(func() {
				ui.Row().Key(codeTitle).Style(mygostyle.Basis(0), mygostyle.Grow(1), mygostyle.MinWidth(0)).Children(func() {
					if slots.Header != nil {
						slots.Header()
					} else {
						title := p.Title
						if title == "" {
							title = p.Language
						}
						CodeBlockTitle(title)
					}
				})
				if slots.Actions != nil || !p.HideCopy {
					CodeBlockActions(actions)
				}
			})
		}
		height := p.Height
		if p.FitContent {
			height = 0
		}
		label := p.Label
		if label == "" {
			label = p.Title
		}
		codeBlockContent(p.Code, CodeBlockContentProps{Language: p.Language, Label: label, Description: p.Description,
			Wrap: p.Wrap, WrapSource: p.WrapSource, LineNumbers: p.LineNumbers, StartLine: p.StartLine,
			Height: height, MinHeight: p.MinHeight, MaxHeight: p.MaxHeight, MaxHeightSource: p.MaxHeightSource,
			ScrollFade: p.ScrollFade, ScrollFadeSource: p.ScrollFadeSource, Lines: p.Lines, LinesSource: p.LinesSource, SkipTab: p.SkipTab, SkipTabSource: p.SkipTabSource,
			Highlights: p.Highlights, HighlightSource: p.HighlightSource, LanguageSource: p.LanguageSource, State: p.State, Source: p.Source, Handle: p.Handle}, &target, invalid)
		if slots.Footer != nil {
			CodeBlockFooter(slots.Footer)
		}
		if !header && (slots.Actions != nil || !p.HideCopy) {
			offset := func() float32 { return codeBlockStyleOf(tokens().Style).dimensions(size()).actionOffset }
			a := CodeBlockActions(actions).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Top(offset), mygostyle.ZIndex(1), mygostyle.Margin(0))
			a.Style(mygostyle.InsetEnd(offset),
				mygostyle.Opacity(func() float32 {
					prefs := c.Preferences()
					if prefs.Pointer == ui.PointerCoarse || prefs.NoHover {
						return 1
					}
					return 0
				}), mygostyle.GroupHover(mygostyle.Opacity(1)), mygostyle.GroupFocusWithin(mygostyle.Opacity(1)))
			if !motion.Reduced() {
				a.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: motion.Normal, Ease: motion.EaseOut}, Position: true, Size: true, Colors: true, Shadow: true}))
			}
		}
	})
	root.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		profile := codeBlockStyleOf(t.Style)
		bg, edge := profile.surface(t, p.Variant)
		dimensions := profile.dimensions(size())
		border := float32(1)
		var shadows []mygostyle.BoxShadow
		if profile.mutedSurface {
			border = 0
			shadows = append(shadows, mygostyle.BoxShadow{Spread: 1, Color: edge})
		}
		if !t.DisableFocusRings && target.FocusVisible() {
			shadows = append(shadows, mygostyle.BoxShadow{Spread: profile.focusWidth, Color: t.Ring.Alpha(profile.focusAlpha)})
			if !profile.mutedSurface && p.Variant != CodeBlockDestructive {
				edge = t.Ring
			}
		}
		return mygostyle.Of(mygostyle.Radius(t.Radius*dimensions.radius), mygostyle.Background(bg), mygostyle.TextColor(codeBlockInk(t, p.Variant)),
			mygostyle.BorderWidth(border), mygostyle.BorderColor(edge), mygostyle.Shadow(shadows))
	}))
	return root
}

func CodeBlockHeader(content func()) ui.Element {
	tokens, scope := theme.TokensReader(), codeScope()
	return ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).
		Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			pad := codeBlockStyleOf(t.Style).dimensions(scope.currentSize()).padding
			color := t.MutedForeground
			if scope.variant == CodeBlockDestructive {
				color = t.Destructive
			}
			return mygostyle.Of(mygostyle.Padding(pad, pad, 0, pad), mygostyle.TextColor(color))
		})).Children(func() {
		if content != nil {
			content()
		}
	})
}

func CodeBlockTitle(title string) ui.Element {
	c := ui.Current()
	tokens, scope := theme.TokensReader(), codeScope()
	family := func() string {
		if font := c.Theme().Font; font != "" {
			return font
		}
		return "system-ui"
	}
	return ui.Text(title).Style(mygostyle.MinWidth(0), mygostyle.Font(family), mygostyle.FontWeight(500), mygostyle.SingleLine(true),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			font := codeBlockStyleOf(t.Style).dimensions(scope.currentSize()).titleSize
			leading := float32(20.0 / 14.0)
			if font == 12 {
				leading = 16.0 / 12.0
			}
			return mygostyle.Of(mygostyle.FontSize(font), mygostyle.LineHeight(leading), mygostyle.TextColor(codeBlockInk(t, scope.variant)))
		}))
}

func CodeBlockActions(content func()) ui.Element {
	return ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true), mygostyle.Gap(4), mygostyle.Margin(-4, 0), mygostyle.MarginEnd(-6)).Children(func() {
		if content != nil {
			content()
		}
	})
}

// CodeBlockAction applies the code block's action surface to a native button.
func CodeBlockAction(button ui.Element) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	if codeScope().floating {
		button.Style(mygostyle.Background(t.Background), mygostyle.When(func() bool { return t.DisableFocusRings || !button.FocusVisible() },
			mygostyle.Shadow(mygostyle.BoxShadow{Spread: 1, Color: t.Foreground.Alpha(.1)})))
	} else if codeBlockStyleOf(t.Style).mutedSurface {
		button.Style(mygostyle.Hover(mygostyle.Background(t.Foreground.Alpha(codeBlockTintAlpha(t)))))
	}
	return button
}

func CodeBlockFooter(content func()) ui.Element {
	tokens, scope := theme.TokensReader(), codeScope()
	return ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).
		Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			pad := codeBlockStyleOf(t.Style).dimensions(scope.currentSize()).padding
			return mygostyle.Of(mygostyle.Padding(0, pad, pad, pad), mygostyle.TextColor(t.MutedForeground))
		})).Children(func() {
		if content != nil {
			content()
		}
	})
}

// CodeBlockCopyButton confirms the clipboard write before showing feedback.
func CodeBlockCopyButton(value string, options ...CodeBlockCopyProps) ui.Element {
	return codeBlockCopyButton(func() string { return value }, options...)
}

// CodeBlockCopyButtonFrom copies the current source when the button is pressed.
func CodeBlockCopyButtonFrom(value func() string, options ...CodeBlockCopyProps) ui.Element {
	return codeBlockCopyButton(value, options...)
}

func codeBlockCopyButton(read func() string, options ...CodeBlockCopyProps) ui.Element {
	c := ui.Current()
	p := CodeBlockCopyProps{}
	if len(options) > 0 {
		p = options[0]
	}
	label, copiedLabel := p.Label, p.CopiedLabel
	if label == "" {
		label = "Copy"
	}
	if copiedLabel == "" {
		copiedLabel = "Copied"
	}
	copied := ui.NewSignal(false)
	var sequence uint64
	var cancel func()
	mounted := true
	ui.OnCleanup(func() {
		mounted = false
		if cancel != nil {
			cancel()
		}
	})
	button := ui.ButtonBase().Key(codeCopy).Label(func() string {
		if copied.Get() {
			return copiedLabel
		}
		return label
	})
	_, iconSize, _ := control.StyleButtonSurface(button, button, control.ButtonProps{
		Variant: control.Ghost, Size: control.IconExtraSmall, Disabled: p.Disabled, DisabledSource: p.DisabledSource,
	})
	CodeBlockAction(button.Style(mygostyle.TextColor(codeForeground())))
	button.Children(func() {
		ui.Show(copied, func() {
			ui.Icon(codeCopiedIcon).Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize)).AccessHidden(true)
		}, func() {
			ui.Icon(codeCopyIcon).Style(mygostyle.Width(iconSize), mygostyle.Height(iconSize)).AccessHidden(true)
		})
	})
	button.OnClick(func() {
		sequence++
		at, value := sequence, read()
		c.WriteClipboardThen(value, func(err error) {
			if !mounted || sequence != at {
				return
			}
			if err != nil {
				if p.OnError != nil {
					p.OnError(err)
				}
				return
			}
			if !copied.Peek() {
				copied.Set(true)
				cancel = c.After(2*time.Second, func() { copied.Set(false) })
			}
			c.Announce(copiedLabel)
			button.SetChanged()
			if p.OnCopy != nil {
				p.OnCopy(value)
			}
		})
	})
	return button
}

type codeContentGeometry struct {
	height, scroll, viewport float32
}

func codeFinite(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}

func (s *CodeBlockState) prepareCodeBackgrounds() {
	if !s.usingDecorations {
		s.callerBackgrounds, s.usingDecorations = s.Editor.TextBackgrounds, true
	}
	s.decoratedBackgrounds = append(s.decoratedBackgrounds[:0], s.callerBackgrounds...)
}

func codeSync(s *CodeBlockState, code string) string {
	normalized := strings.ReplaceAll(code, "\r\n", "\n")
	if s.Editor.Buffer == nil {
		s.Editor.Buffer = editor.NewBuffer(code)
	} else if !s.ready || s.source != code {
		old := s.Editor.Buffer.String()
		prefix := 0
		for prefix < len(old) && prefix < len(normalized) && old[prefix] == normalized[prefix] {
			prefix++
		}
		for prefix > 0 && prefix < len(normalized) && !utf8.RuneStart(normalized[prefix]) {
			prefix--
		}
		suffix := 0
		for suffix < len(old)-prefix && suffix < len(normalized)-prefix && old[len(old)-suffix-1] == normalized[len(normalized)-suffix-1] {
			suffix++
		}
		for suffix > 0 && !utf8.RuneStart(normalized[len(normalized)-suffix]) {
			suffix--
		}
		if prefix != len(old) || prefix != len(normalized) {
			s.Editor.Buffer.Edit(editor.Edit{Start: prefix, End: len(old) - suffix, Text: normalized[prefix : len(normalized)-suffix]})
		}
	}
	s.source, s.ready = code, true
	return normalized
}

var codeAppearanceBindings = func() []editor.Binding {
	var bindings []editor.Binding
	for _, binding := range editor.DefaultBindings() {
		if binding.Command == editor.ToggleSoftWrap || binding.Command == editor.ToggleLineNumbers {
			binding.Command = editor.NoCommand
			bindings = append(bindings, binding)
		}
	}
	return bindings
}()

func codeViewerBindings(previous []editor.Binding) []editor.Binding {
	bindings := append(make([]editor.Binding, 0, len(previous)+len(codeAppearanceBindings)), codeAppearanceBindings...)
	for _, binding := range previous {
		reserved := false
		for _, appearance := range codeAppearanceBindings {
			if binding.Mods == appearance.Mods && binding.Key == appearance.Key && binding.ThenMods == appearance.ThenMods && binding.ThenKey == appearance.ThenKey {
				reserved = true
				break
			}
		}
		if !reserved {
			bindings = append(bindings, binding)
		}
	}
	return bindings
}

func CodeBlockContent(code string, p CodeBlockContentProps) ui.Element {
	return codeBlockContent(code, p, new(ui.Element), ui.NewSignal(false))
}

func codeBlockContent(code string, p CodeBlockContentProps, target *ui.Element, invalid *ui.Signal[bool]) ui.Element {
	c := ui.Current()
	scope := codeScope()
	tokens := theme.TokensReader()
	padding := func() float32 { return codeBlockStyleOf(tokens().Style).dimensions(scope.currentSize()).padding }
	root := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Direction(ui.LeftToRight).Invalid(invalid)
	s := p.State
	if s == nil {
		s = &CodeBlockState{}
	}
	geometry := ui.NewSignal(codeContentGeometry{})
	type metrics struct {
		size, lineHeight, minimum float32
		valid                     bool
	}
	valid := codeFinite(p.Height) && codeFinite(p.MinHeight) && p.Height >= 0 && p.MinHeight >= 0
	measure := ui.NewMemo(func() metrics {
		font := float32(14)
		if scope.currentSize() == CodeBlockSmall {
			font = 12
		}
		scale := c.Preferences().TextScale
		if !codeFinite(scale) || scale <= 0 {
			scale = 1
		}
		size := font * scale
		sizeValid := codeFinite(size) && codeFinite(size*1.625)
		if !sizeValid {
			size = font
		}
		lineHeight := size * 1.625
		minimum := lineHeight
		if valid {
			minimum = max(minimum, p.MinHeight)
		}
		return metrics{size, lineHeight, minimum, sizeValid}
	})
	readMaximum := func() float32 {
		if p.MaxHeightSource != nil {
			return p.MaxHeightSource()
		}
		return p.MaxHeight
	}
	validMaximum := func(maximum float32) bool {
		return codeFinite(maximum) && (maximum == 0 || maximum >= measure.Get().minimum)
	}
	initialHeight := p.Height
	if !valid || !ui.Untrack(func() bool { return validMaximum(readMaximum()) }) {
		initialHeight = 200
	}
	auto := initialHeight == 0
	height := func() float32 {
		h := initialHeight
		if auto {
			h = geometry.Get().height
		}
		minimum := measure.Get().minimum
		h = max(minimum, h)
		maximum := readMaximum()
		if codeFinite(maximum) && maximum > 0 {
			h = min(h, max(minimum, maximum))
		}
		return h
	}
	st := &s.Editor
	st.LineHeight = 1.625
	st.ReadOnly, st.NoActiveLine, st.NoFolding, st.NoIndentGuides, st.NoScrollPastEnd = true, true, true, true, true
	// Pinned scope headers would cover the lines beside our scrolling gutter.
	st.NoStickyScroll = true
	st.Whitespace = editor.WhitespaceNone
	readWrap := func() bool {
		if p.WrapSource != nil {
			return p.WrapSource()
		}
		return p.Wrap
	}
	st.SoftWrap, st.FitContent = ui.Untrack(readWrap), false
	st.LineNumbers = editor.LineNumbersOff
	st.Bindings = codeViewerBindings(st.Bindings)
	st.Label = p.Label
	if st.Label == "" {
		st.Label = "Code"
	}
	parentSurface := ui.Untrack(theme.SurfaceOf)
	type document struct{ start, count int }
	meta := ui.NewSignal(document{start: 1, count: 1})
	var revision uint64
	load := func(value, name string, prepared *CodeBlockHighlights, t *theme.Tokens, metrics metrics, maximum float32) {
		st.Font = editor.Font{Family: "monospace", Size: metrics.size}
		language := editor.LanguageNamed(name)
		var ansi *codeANSIDocument
		var highlights *CodeBlockHighlights
		if codeANSILanguage(name) {
			ansi = s.ansiDocument(value)
			value, language = ansi.text, &ansi.language
		} else {
			s.ansi = nil
		}
		normalized := codeSync(s, value)
		if ansi == nil && prepared != nil && prepared.source == normalized {
			highlights = prepared
		}
		st.Buffer.SetLanguage(s.highlightLanguage(language, highlights))
		ct := editor.DefaultTheme(c.Theme())
		ct.Background = mygostyle.RGB(1, 1, 1).Alpha(0)
		ct.Text, ct.LineNumber, ct.ActiveLineNumber = codeBlockInk(t, scope.variant), t.MutedForeground, t.MutedForeground
		if ansi != nil {
			fill, _ := codeBlockStyleOf(t.Style).surface(t, scope.variant)
			s.applyANSI(ansi, ct, theme.Composite(fill, parentSurface), t.Dark)
		} else if highlights != nil {
			s.applyHighlights(highlights, ct)
		} else if s.usingDecorations {
			st.TextBackgrounds, s.callerBackgrounds, s.usingDecorations = s.callerBackgrounds, nil, false
		}
		st.Theme = ct
		st.LineBackgrounds = st.LineBackgrounds[:0]
		count := st.Buffer.LineCount()
		if auto && !st.SoftWrap {
			current := geometry.Peek()
			current.height = float32(count) * metrics.lineHeight
			geometry.Set(current)
		}
		start := max(1, p.StartLine)
		overflow := start > math.MaxInt-count+1
		if overflow {
			start = 1
		}
		meta.Set(document{start, count})
		invalid.Set(!metrics.valid || !valid || !validMaximum(maximum) || overflow)
		revision++
		if target.Valid() {
			st.Refresh()
			root.Repaint()
		}
	}
	type source struct {
		text, language string
		highlights     *CodeBlockHighlights
		maximum        float32
		wrap           bool
		tokens         *theme.Tokens
		theme          *ui.Theme
		metrics        metrics
	}
	ui.Watch(func() source {
		doc := source{code, p.Language, p.Highlights, readMaximum(), readWrap(), tokens(), c.Theme(), measure.Get()}
		if p.Source != nil {
			doc.text = p.Source.Get()
		}
		if p.LanguageSource != nil {
			doc.language = p.LanguageSource.Get()
		}
		if p.HighlightSource != nil {
			doc.highlights = p.HighlightSource.Get()
		}
		return doc
	}, func(doc, _ source) {
		st.SoftWrap = doc.wrap
		load(doc.text, doc.language, doc.highlights, doc.tokens, doc.metrics, doc.maximum)
	})
	fontStyle := func() mygostyle.Attr {
		return mygostyle.Of(mygostyle.Font("monospace"), mygostyle.FontSize(measure.Get().size))
	}
	lines := ui.NewMemoFunc(func() []CodeBlockLine {
		if p.LinesSource != nil {
			return p.LinesSource()
		}
		return p.Lines
	}, slices.Equal)
	markers := len(p.Lines) > 0 || p.LinesSource != nil
	gutterWidth := func() float32 {
		if p.LineNumbers {
			d := meta.Get()
			n := strconv.Itoa(d.start + d.count - 1)
			return max(24, ui.ShapeText(n, fontStyle(), 0).Width) + 12
		}
		if len(lines.Get()) > 0 {
			return 16
		}
		return 0
	}
	topPadding := func() float32 {
		if !scope.header {
			return padding()
		}
		if scope.currentSize() == CodeBlockSmall {
			return 6
		}
		return 8
	}
	bottomPadding := func() float32 {
		if scope.footer {
			return 8
		}
		return padding()
	}
	root.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		pad := padding() - 8
		return mygostyle.Padding(topPadding(), pad, bottomPadding(), pad)
	}))
	readFade := func() CodeBlockScrollFade {
		fade := p.ScrollFade
		if p.ScrollFadeSource != nil {
			fade = p.ScrollFadeSource()
		}
		if fade == CodeBlockScrollFadeAuto && readWrap() {
			return CodeBlockScrollFadeVertical
		}
		return fade
	}
	if p.ScrollFade == CodeBlockScrollFadeBottom || p.ScrollFade == CodeBlockScrollFadeVertical ||
		p.ScrollFade == CodeBlockScrollFadeAuto || p.ScrollFadeSource != nil {
		type edges struct{ top, bottom float32 }
		ui.Watch(func() edges {
			fade := readFade()
			limit := min(.12, 40/(topPadding()+height()+bottomPadding()))
			if fade == CodeBlockScrollFadeBottom {
				return edges{bottom: limit}
			}
			if fade != CodeBlockScrollFadeVertical {
				return edges{}
			}
			g := geometry.Get()
			return edges{
				limit * scrollFadeReveal(g.scroll, scrollFadeDefaultReveal),
				limit * scrollFadeReveal(g.height-g.scroll-g.viewport, scrollFadeDefaultReveal),
			}
		}, func(value, _ edges) { root.Mask(appendScrollFade(nil, 180, value.top, value.bottom)...) })
	}
	var gutter ui.Element
	var firstPoint int
	var linePoints []float32
	var nativeLineHeight float32
	lineTop := func(index int) float32 {
		if i := index - firstPoint; st.SoftWrap && i >= 0 && i < len(linePoints) {
			return linePoints[i]
		}
		if !st.SoftWrap && nativeLineHeight > 0 {
			return float32(index) * nativeLineHeight
		}
		return float32(index) * measure.Peek().lineHeight
	}
	root.Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Direction(ui.LeftToRight).Children(func() {
			if p.LineNumbers || markers {
				gutter = ui.Box().Key(codeGutter).Style(mygostyle.Width(gutterWidth), mygostyle.Height(height), mygostyle.NoShrink(true)).
					AccessHidden(true).IgnoreInput(true).Draw(func(painter *ui.Painter, bounds ui.Rect) {
					t, pad := tokens(), padding()
					fontStyle, lineHeight := fontStyle(), measure.Peek().lineHeight
					clip := bounds
					clip.X -= pad - 8
					clip.W += pad - 8
					painter.Clip(clip, 0, func() {
						d := meta.Peek()
						yScroll := float32(st.ScrollY())
						first, last := st.VisibleLines()
						for index := max(0, first-1); index < min(last+1, d.count); index++ {
							y := bounds.Y + lineTop(index) - yScroll
							if y >= bounds.Y+bounds.H {
								break
							}
							if p.LineNumbers {
								text := ui.ShapeText(strconv.Itoa(d.start+index), fontStyle, 0)
								painter.Text(text, bounds.X+bounds.W-4-text.Width, y+(lineHeight-text.Height)/2, t.MutedForeground)
							}
							for _, line := range lines.Peek() {
								if line.Index != index {
									continue
								}
								text, color := "", t.MutedForeground
								if line.Variant == CodeLineAdded {
									text = "+"
								}
								if line.Variant == CodeLineRemoved {
									text, color = "−", t.Destructive
								}
								if text != "" {
									painter.Text(ui.ShapeText(text, fontStyle, 0), bounds.X+4-(pad-8), y, color)
								}
							}
						}
					})
				})
			}
			e := editor.View(st).Key(codeNativeEditor).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Height(height)).
				TabStop(!p.SkipTab).Ref(target).Description(p.Description).Invalid(invalid)
			if p.SkipTabSource != nil {
				ui.Watch(p.SkipTabSource, func(skip, _ bool) { e.TabStop(!skip) })
			}
			if p.Handle != nil {
				e.Ref(p.Handle)
			}
			if auto || p.ScrollFade != CodeBlockScrollFadeNone || p.ScrollFadeSource != nil || gutter.Valid() {
				type sampleKey struct {
					width, scroll, viewport float32
					revision                uint64
				}
				var sampled sampleKey
				e.DrawOver(func(_ *ui.Painter, bounds ui.Rect) {
					key := sampleKey{bounds.W, float32(st.ScrollY()), float32(st.ViewportHeight()), revision}
					if key == sampled {
						return
					}
					sampled = key
					count := st.Buffer.LineCount()
					contentHeight := float32(st.LineTop(count))
					if st.SoftWrap {
						if gutter.Valid() {
							first, last := st.VisibleLines()
							firstPoint = max(0, first-1)
							linePoints = linePoints[:0]
							for index := firstPoint; index <= min(count, last+2); index++ {
								linePoints = append(linePoints, float32(st.LineTop(index)))
							}
						}
					} else if count > 0 {
						nativeLineHeight = contentHeight / float32(count)
					}
					next := codeContentGeometry{height: contentHeight, scroll: key.scroll, viewport: key.viewport}
					if !codeFinite(next.height) {
						return
					}
					c.Post(func() {
						if !e.Valid() {
							return
						}
						geometry.Set(next)
						if gutter.Valid() {
							gutter.Repaint()
						}
						root.Repaint()
					})
				})
			}
		})
	})
	if markers {
		ui.WatchFunc(lines.Get, func(_, _ []CodeBlockLine) {
			gutter.Repaint()
			root.Repaint()
		}, slices.Equal)
		root.Draw(func(painter *ui.Painter, bounds ui.Rect) {
			t, top := tokens(), topPadding()
			markedLine := t.Muted
			if codeBlockStyleOf(t.Style).mutedSurface {
				markedLine = t.Foreground.Alpha(.05)
			}
			painter.Clip(ui.Rect{X: bounds.X, Y: bounds.Y + top, W: bounds.W, H: height()}, 0, func() {
				for _, line := range lines.Peek() {
					if line.Index < 0 || line.Index >= st.Buffer.LineCount() {
						continue
					}
					color := mygostyle.Transparent
					switch line.Variant {
					case CodeLineAdded, CodeLineHighlighted:
						color = markedLine
					case CodeLineRemoved:
						color = t.Destructive.Alpha(.1)
					}
					if color.A != 0 {
						if st.SoftWrap && len(linePoints) > 0 && (line.Index < firstPoint || line.Index+1 >= firstPoint+len(linePoints)) {
							continue
						}
						y := bounds.Y + top + lineTop(line.Index) - float32(st.ScrollY())
						h := lineTop(line.Index+1) - lineTop(line.Index)
						painter.Fill(ui.Rect{X: bounds.X, Y: y, W: bounds.W, H: h}, color, 0)
					}
				}
			})
		})
	}
	return root
}
