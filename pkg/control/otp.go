package control

import (
	"math"
	"regexp"
	"strings"
	"time"
	"unicode"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type InputOTPProps struct {
	// AlignSelf positions the outer slot container across its parent's axis;
	// zero is Start. The returned Element and Handle still target the editor.
	AlignSelf       mygostyle.Alignment
	AlignSelfSource func() mygostyle.Alignment
	// Length is the native rune-slot count, default six. Counts above 4096
	// expose Invalid and use a finite single-group fallback.
	Length             int
	Label, Placeholder string
	// The upstream 1.4 default is unrestricted. DigitsOnly/Alphanumeric are
	// optional scrubbing presets; AllowRune replaces either preset.
	DigitsOnly, Alphanumeric bool
	AllowRune                func(rune) bool
	// Nil requests a numeric keyboard and one-time-code autofill, as upstream.
	// A provided value replaces both hints, without changing accepted runes.
	Traits *TextInputTraits
	// Pattern gates the complete candidate after paste transformation,
	// optional scrubbing and truncation. Anchor it to validate the whole code.
	Pattern *regexp.Regexp
	// PasteTransform follows input-otp 1.4.2: after replacing the native
	// selected range, selection moves to the final slot/end of the code.
	PasteTransform                                func(string) string
	Disabled, Invalid, ReadOnly, AutoFocus        bool
	DisabledSource, InvalidSource, ReadOnlySource func() bool
	// Groups splits the slots; when Length is zero it supplies the total.
	// Invalid group sizes fall back to one group and expose Invalid.
	Groups       []int
	GroupsSource func() []int
	// Zero dimensions use the current style's slot size. A nil Gap uses
	// 8 DIPs between adjacent groups and separators.
	SlotWidth, SlotHeight             float32
	SlotWidthSource, SlotHeightSource func() float32
	Gap                               *float32
	// Callbacks paint inert content; native input remains owned by this editor.
	HideSeparators       bool
	Separator            func(int)
	SlotContent          func(InputOTPSlotProps)
	Handle               *ui.Element
	OnChange, OnComplete func(string)
}

type InputOTPSlotProps struct {
	Index                     int
	Char, Placeholder         string
	Active, HasCaret, Invalid bool
	First, Last               bool
	Width, Height             float32
}

type otpSlotKey struct{ index int }
type otpInputKey struct{}
type otpVisualKey struct{}

// Bound native element construction independently of the caller's integer
// range. Invalid counts render a usable single group instead of allocating
// or looping in proportion to an accidental unbounded Length.
const otpSlotLimit = 4096
const otpGroupGap = 8

type otpStyle struct {
	inputStyle
	slotGap, separatorSize, font, lineHeight float32
}

func otpVisualStyle(style theme.Style) otpStyle {
	style = style.Normalized()
	s := otpStyle{inputStyle: inputStyles[style], separatorSize: 16, font: 14, lineHeight: 20.0 / 14}
	switch style {
	case theme.StyleLyra:
		s.font, s.lineHeight = 12, 4.0/3
	case theme.StyleMira:
		s.font, s.lineHeight = 12, 1.625
	case theme.StyleSera:
		s.slotGap, s.separatorSize = 4, 14
	}
	return s
}

func otpErrorRing(t *theme.Tokens) mygostyle.Color {
	if t.Dark {
		return t.Destructive.Alpha(.4)
	}
	return t.Destructive.Alpha(.2)
}

type otpSelection struct{ anchor, caret int }

func otpGroups(p InputOTPProps) (int, []int, bool) {
	n := p.Length
	if n < 0 || n > otpSlotLimit {
		return 6, []int{6}, false
	}
	total, valid := 0, true
	for _, count := range p.Groups {
		if count < 0 || count > otpSlotLimit-total {
			if n == 0 {
				n = 6
			}
			return n, []int{n}, false
		}
		total += count
		if count == 0 {
			valid = false
		}
	}
	if n == 0 {
		n = 6
		if total > 0 {
			n = total
		}
	}
	groups := p.Groups
	if len(groups) == 0 {
		return n, []int{n}, true
	}
	if !valid || total != n {
		return n, []int{n}, false
	}
	return n, groups, true
}

func otpClean(value string, p InputOTPProps, length int) (string, []int) {
	input := []rune(value)
	output := make([]rune, 0, min(length, len(input)))
	positions := make([]int, len(input)+1)
	for i, ch := range input {
		accept := true
		switch {
		case p.AllowRune != nil:
			accept = p.AllowRune(ch)
		case p.DigitsOnly:
			accept = ch >= '0' && ch <= '9'
		case p.Alphanumeric:
			accept = ch >= '0' && ch <= '9' || unicode.IsLetter(ch)
		}
		if accept && len(output) < length {
			output = append(output, ch)
		}
		positions[i+1] = len(output)
	}
	return string(output), positions
}

type otpLayout struct {
	length                            int
	groups                            []int
	valid                             bool
	width, slotWidth, slotHeight, gap float32
	positions                         []float32
}

func measureOTP(p InputOTPProps, look otpStyle) otpLayout {
	if p.GroupsSource != nil {
		p.Groups = p.GroupsSource()
	}
	n, groups, valid := otpGroups(p)
	slotWidth, slotHeight := p.SlotWidth, p.SlotHeight
	if p.SlotWidthSource != nil {
		slotWidth = p.SlotWidthSource()
	}
	if p.SlotHeightSource != nil {
		slotHeight = p.SlotHeightSource()
	}
	for _, d := range []*float32{&slotWidth, &slotHeight} {
		if *d == 0 {
			*d = look.height
		} else if *d < 0 || math.IsNaN(float64(*d)) || math.IsInf(float64(*d), 0) {
			*d, valid = look.height, false
		}
	}
	gap := float32(otpGroupGap)
	if p.Gap != nil {
		if *p.Gap < 0 || math.IsNaN(float64(*p.Gap)) || math.IsInf(float64(*p.Gap), 0) {
			valid = false
		} else {
			gap = *p.Gap
		}
	}
	gapCount, separatorWidth := 1.0, 0.0
	if !p.HideSeparators {
		gapCount, separatorWidth = 2, float64(look.separatorSize)
	}
	innerWidth := float64(n-len(groups)) * float64(look.slotGap)
	measure := func() (width, between float64) {
		between = gapCount*float64(gap) + separatorWidth
		return float64(n)*float64(slotWidth) + innerWidth + float64(len(groups)-1)*between, between
	}
	width, between := measure()
	if between > math.MaxFloat32 || width > math.MaxFloat32 {
		slotWidth, slotHeight, gap, valid = look.height, look.height, otpGroupGap, false
		width, between = measure()
	}
	positions := make([]float32, 0, n)
	x := 0.0
	for gi, count := range groups {
		if gi > 0 {
			x += between
		}
		for local := range count {
			if local > 0 {
				x += float64(look.slotGap)
			}
			positions = append(positions, float32(x))
			x += float64(slotWidth)
		}
	}
	return otpLayout{length: n, groups: groups, valid: valid, width: float32(width), slotWidth: slotWidth, slotHeight: slotHeight, gap: gap, positions: positions}
}

// InputOTP keeps one actual MyGo editor for native text services, selection,
// clipboard and undo, and paints inert slots over it. It returns that editor;
// Handle can also bind it for explicit focus and label association. Use
// InputOTPProps.AlignSelf to align the outer container in its parent layout.
func InputOTP(value *ui.Signal[string], p InputOTPProps) *ui.TextInputElement {
	c := ui.Current()
	if value == nil {
		panic("control.InputOTP: value must not be nil")
	}
	fieldInvalid := fieldInvalidSource()
	tokens := theme.TokensReader()
	look := func() otpStyle { return otpVisualStyle(tokens().Style) }
	layout := ui.NewMemoFunc(func() otpLayout { return measureOTP(p, look()) }, nil)
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	invalid := func() bool {
		return p.Invalid || fieldInvalid() || p.InvalidSource != nil && p.InvalidSource() || !layout.Get().valid
	}
	readOnly := func() bool { return p.ReadOnly || p.ReadOnlySource != nil && p.ReadOnlySource() }
	slotWidth := func() float32 { return layout.Get().slotWidth }
	slotHeight := func() float32 { return layout.Get().slotHeight }
	width := func() float32 { return layout.Get().width }
	root := ui.Box().Style(mygostyle.Width(width), mygostyle.Height(slotHeight), mygostyle.NoShrink(true), mygostyle.AlignSelf(func() mygostyle.Alignment {
		align := p.AlignSelf
		if p.AlignSelfSource != nil {
			align = p.AlignSelfSource()
		}
		return max(mygostyle.Start, align)
	})).Disabled(disabled)
	var firstSlot, lastSlot ui.Element
	rtl := func() bool {
		if firstSlot.Valid() && lastSlot.Valid() {
			first, last := firstSlot.LayoutBounds(), lastSlot.LayoutBounds()
			if first.X != last.X {
				return first.X > last.X
			}
		}
		return c.Direction() == ui.RightToLeft
	}
	nearest := func(x float32) int {
		geometry := layout.Get()
		if rtl() {
			x = geometry.width - x
		}
		index, distance := 0, float32(math.Inf(1))
		for i, position := range geometry.positions {
			if d := float32(math.Abs(float64(x - (position + geometry.slotWidth/2)))); d < distance {
				index, distance = i, d
			}
		}
		return index
	}
	length := func() int { return layout.Get().length }
	initial, _ := otpClean(value.Peek(), p, layout.Peek().length)
	draft := ui.NewSignal(initial)
	selection := ui.NewSignal(otpSelection{})
	chars := ui.NewMemoFunc(func() []rune { return []rune(value.Get()) }, nil)
	var input *ui.TextInputElement
	root.Children(func() {
		input = ui.TextInputBase(draft).ReadOnly(readOnly)
		editor := input.Element.Key(otpInputKey{}).Style(
			mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
			mygostyle.Opacity(0), mygostyle.Padding(0), mygostyle.Font("monospace"),
			mygostyle.FontSize(func() float32 { return look().font }), mygostyle.CaretWidth(0),
		).FocusRing(false).ReadOnly(readOnly).Invalid(invalid)
		traits := TextInputTraits{Keyboard: ui.KeyboardNumber, Autofill: ui.AutofillOneTimeCode}
		if p.Traits != nil {
			traits = *p.Traits
		}
		applyTextInputTraits(input, traits)
		label := p.Label
		if label == "" {
			label = "One-time code"
		}
		editor.Label(label)
		if p.Handle != nil {
			editor.Ref(p.Handle)
		}
		if p.AutoFocus && !ui.Untrack(disabled) {
			editor.AutoFocus()
		}

		placeSelection := func(next otpSelection) {
			endOfText := len([]rune(draft.Peek()))
			next.anchor = min(max(0, next.anchor), endOfText)
			next.caret = min(max(0, next.caret), endOfText)
			input.SetTextSelection(next.anchor, next.caret)
			selection.Set(next)
		}
		syncSelection := func() {
			a, z := input.TextSelection()
			endOfText := len([]rune(draft.Peek()))
			if a == z && endOfText > 0 && !(a == endOfText && endOfText < length()) {
				if a == endOfText {
					a--
				} else {
					z++
				}
			}
			placeSelection(otpSelection{a, z})
		}
		committed, expectedDraft := initial, initial
		appWriting, marked, pendingMarkedEdit := true, false, false
		var markedSelection otpSelection
		writeDraft := func(next string) {
			if draft.Peek() != next {
				expectedDraft, appWriting = next, true
				draft.Set(next)
			}
		}
		readModel := func() string {
			raw := value.Peek()
			clean, _ := otpClean(raw, p, length())
			if clean != raw {
				value.Set(clean)
			}
			return clean
		}
		acceptModel := func(previous string) {
			committed = readModel()
			if len([]rune(previous)) < length() && len([]rune(committed)) == length() && p.OnComplete != nil {
				p.OnComplete(committed)
				committed = readModel()
			}
			writeDraft(committed)
		}
		allowed := func(text string) bool { return text == "" || p.Pattern == nil || p.Pattern.MatchString(text) }
		pasteToEnd, backspace := false, false
		// Undo and redo also update the native binding. App corrections
		// and the temporary deletion made by preedit are not user edits.
		ui.Watch(draft.Get, func(raw, _ string) {
			fromApp := appWriting && raw == expectedDraft
			appWriting = false
			if fromApp || disabled() || readOnly() {
				return
			}
			if marked || input.Composing() {
				pendingMarkedEdit = true
				return
			}
			pendingMarkedEdit = false
			clean, positions := otpClean(raw, p, length())
			a, z := input.TextSelection()
			next := otpSelection{positions[min(a, len(positions)-1)], positions[min(z, len(positions)-1)]}
			validEdit := allowed(clean)
			if !validEdit {
				next = selection.Peek()
				writeDraft(committed)
			} else if clean != committed {
				previous := committed
				value.Set(clean)
				if p.OnChange != nil {
					p.OnChange(clean)
				}
				acceptModel(previous)
			} else {
				writeDraft(committed)
			}
			if pasteToEnd {
				end := len([]rune(committed))
				next = otpSelection{min(end, length()-1), end}
			} else if validEdit && backspace && next.anchor == next.caret && next.anchor > 0 {
				next.anchor--
			}
			pasteToEnd = false
			c.After(0, func() {
				if editor.Valid() && !marked && !input.Composing() {
					placeSelection(next)
					syncSelection()
				}
			})
		})
		if p.PasteTransform != nil {
			input.OnPaste(func(raw string) bool {
				old := []rune(draft.Peek())
				a, z := input.TextSelection()
				a, z = min(a, len(old)), min(z, len(old))
				transformed := strings.Map(func(ch rune) rune {
					if ch == '\n' || ch == '\r' {
						return ' '
					}
					return ch
				}, p.PasteTransform(raw))
				candidate := string(old[:a]) + transformed + string(old[z:])
				clean, _ := otpClean(candidate, p, length())
				if !allowed(clean) {
					return true
				}
				if clean != draft.Peek() {
					pasteToEnd = true
					input.ReplaceText(0, math.MaxInt, clean)
				} else {
					end := len(old)
					placeSelection(otpSelection{min(end, length()-1), end})
				}
				return true
			})
		}
		type modelState struct {
			value  string
			length int
		}
		ui.Watch(func() modelState { return modelState{value.Get(), length()} }, func(_, _ modelState) {
			if next := readModel(); next != committed {
				acceptModel(committed)
				if editor.Focused() {
					c.After(0, func() {
						if editor.Valid() && !marked && !input.Composing() {
							syncSelection()
						}
					})
				}
			}
		})
		editor.OnFocus(func(focused bool) {
			if !focused {
				if marked || pendingMarkedEdit {
					marked, pendingMarkedEdit = false, false
					writeDraft(committed)
				}
				return
			}
			// The base text editor selects all on Tab after calling OnFocus.
			// Start at the append slot instead. Pointer picks run after this.
			c.Post(func() {
				if editor.Valid() && editor.Focused() && !input.Composing() {
					end := len([]rune(draft.Peek()))
					placeSelection(otpSelection{min(end, length()-1), end})
				}
			})
		})
		dragAnchor := -1
		editor.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			var next otpSelection
			switch ev.Kind {
			case ui.PointerPress:
				dragAnchor = nearest(ev.X)
				next = otpSelection{dragAnchor, dragAnchor + 1}
				if ev.Clicks >= 2 {
					dragAnchor = -1
					next = otpSelection{0, length()}
				} else if ev.Mods&ui.Shift != 0 {
					next.anchor = selection.Peek().anchor
				}
			case ui.PointerMove:
				if dragAnchor < 0 {
					return
				}
				index := nearest(ev.X)
				if index < dragAnchor {
					next = otpSelection{dragAnchor + 1, index}
				} else {
					next = otpSelection{dragAnchor, index + 1}
				}
			case ui.PointerRelease, ui.PointerCancel:
				dragAnchor = -1
				return
			default:
				return
			}
			c.After(0, func() {
				if editor.Valid() {
					placeSelection(next)
				}
			})
		})
		input.OnTextKey(func(key ui.TextKey) bool {
			if key.Mods&^ui.Shift != 0 || key.Key != ui.KeyLeft && key.Key != ui.KeyRight {
				return false
			}
			delta := 1
			if key.Key == ui.KeyLeft {
				delta = -1
			}
			if rtl() {
				delta = -delta
			}
			next := selection.Peek()
			endOfText := len([]rune(draft.Peek()))
			if key.Mods&ui.Shift != 0 {
				next.caret = min(max(0, next.caret+delta), endOfText)
			} else {
				position := min(max(0, min(next.anchor, next.caret)+delta), endOfText)
				if position == length() {
					position--
				}
				next = otpSelection{position, min(position+1, endOfText)}
			}
			placeSelection(next)
			return true
		})
		editor.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputCompose:
				if ev.Text != "" {
					if !marked {
						a, z := input.TextSelection()
						markedSelection = otpSelection{a, z}
					}
					marked = true
				} else if marked {
					c.Post(func() {
						if editor.Valid() && marked && !input.Composing() {
							marked, pendingMarkedEdit = false, false
							restore := markedSelection
							writeDraft(committed)
							c.Post(func() {
								if editor.Valid() && !marked && !input.Composing() {
									placeSelection(restore)
								}
							})
						}
					})
				}
			case ui.InputText:
				marked = false
			case ui.InputKeyDown:
				a, z := input.TextSelection()
				backspace = ev.Key == ui.KeyBackspace && a != z && ev.Mods == 0
				if backspace {
					c.Post(func() { backspace = false })
				}
				if ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
					c.After(0, func() {
						if editor.Valid() && !marked && !input.Composing() {
							syncSelection()
						}
					})
				}
			}
		})

		placeholder := []rune(p.Placeholder)
		type segment struct{ start, count int }
		segments := func() []segment {
			groups := layout.Get().groups
			all := make([]segment, 0, len(groups))
			start := 0
			for _, count := range groups {
				all = append(all, segment{start, count})
				start += count
			}
			return all
		}
		ui.Row().Key(otpVisualKey{}).Style(mygostyle.Width(width), mygostyle.Height(slotHeight), mygostyle.Gap(func() float32 { return layout.Get().gap })).
			IgnoreInput(true).AccessHidden(true).Children(func() {
			ui.For(segments, func(group segment) segment { return group }, func(group segment) {
				if group.start > 0 && !p.HideSeparators {
					size := func() float32 { return look().separatorSize }
					ui.Box().Style(mygostyle.Width(size), mygostyle.Height(slotHeight),
						mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
						if p.Separator != nil {
							p.Separator(group.start)
						} else {
							InputOTPSeparator()
						}
					})
				}
				ui.Row().Style(mygostyle.Gap(func() float32 { return look().slotGap }), mygostyle.Dynamic(func() mygostyle.Attr {
					t, style := tokens(), look()
					radius := mygostyle.Radius(t.Radius * style.radius)
					if style.ringWidth > 0 && invalid() {
						return mygostyle.Of(radius, mygostyle.Shadow(mygostyle.BoxShadow{Spread: style.ringWidth, Color: otpErrorRing(t)}))
					}
					return radius
				})).Children(func() {
					for local := range group.count {
						slot := group.start + local
						content := ui.NewMemo(func() InputOTPSlotProps {
							props := InputOTPSlotProps{Index: slot, Invalid: invalid(), First: local == 0, Last: local == group.count-1, Width: slotWidth(), Height: slotHeight()}
							text := chars.Get()
							if slot < len(text) {
								props.Char = string(text[slot])
							} else if len(text) == 0 && slot < len(placeholder) {
								props.Placeholder = string(placeholder[slot])
							}
							chosen := selection.Get()
							start, end := min(chosen.anchor, chosen.caret), max(chosen.anchor, chosen.caret)
							props.Active = editor.Focused() && (slot >= start && slot < end || start == end && slot == start)
							props.HasCaret = props.Active && props.Char == "" && !readOnly() && !input.Composing()
							return props
						})
						frame := ui.Box().Key(otpSlotKey{slot}).Style(mygostyle.Width(slotWidth), mygostyle.Height(slotHeight),
							mygostyle.When(func() bool { return content.Get().Active }, mygostyle.ZIndex(1)))
						if slot == 0 {
							firstSlot = frame
						}
						if slot == layout.Peek().length-1 {
							lastSlot = frame
						}
						frame.Children(func() {
							if p.SlotContent != nil {
								ui.DynamicOn(content.Get, p.SlotContent)
							} else {
								inputOTPSlot(content.Get)
							}
						})
					}
				})
			})
		})
	})

	return input
}

func InputOTPSlot(p InputOTPSlotProps) ui.Element {
	return inputOTPSlot(func() InputOTPSlotProps { return p })
}

func inputOTPSlot(source func() InputOTPSlotProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	root := ui.Box().Style(
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t, p := tokens(), source()
			look := otpVisualStyle(t.Style)
			width, height := p.Width, p.Height
			for _, dimension := range []*float32{&width, &height} {
				if *dimension <= 0 || math.IsNaN(float64(*dimension)) || math.IsInf(float64(*dimension), 0) {
					*dimension = look.height
				}
			}
			fill := look.background
			if t.Dark {
				fill = look.darkBackground
			}
			border, ring := t.Input, t.Ring.Alpha(look.ringAlpha)
			if p.Invalid {
				border, ring = t.Destructive, otpErrorRing(t)
				if look.underline && t.Dark {
					border = border.Alpha(.5)
				}
			} else if p.Active && !t.DisableFocusRings {
				border = t.Ring
			}
			attrs := []mygostyle.Attr{
				mygostyle.Width(width), mygostyle.Height(height), mygostyle.BorderColor(border),
				mygostyle.Background(t.Input.Alpha(fill)), mygostyle.TextColor(t.Foreground),
				mygostyle.FontSize(look.font), mygostyle.LineHeight(look.lineHeight),
			}
			rtl := c.Direction() == ui.RightToLeft
			switch {
			case look.underline:
				attrs = append(attrs, mygostyle.BorderWidth(0, 0, 1, 0))
			case p.First || p.Active:
				attrs = append(attrs, mygostyle.BorderWidth(1))
			case rtl:
				attrs = append(attrs, mygostyle.BorderWidth(1, 0, 1, 1))
			default:
				attrs = append(attrs, mygostyle.BorderWidth(1, 1, 1, 0))
			}
			if p.Active {
				attrs = append(attrs, mygostyle.ZIndex(1))
			}
			if p.Active && look.ringWidth > 0 && (p.Invalid || !t.DisableFocusRings) {
				attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Spread: look.ringWidth, Color: ring}))
			} else if look.shadow {
				attrs = append(attrs, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGB(0, 0, 0).Alpha(.05)}))
			}
			radius := t.Radius * look.radius
			left, right := p.First, p.Last
			if rtl {
				left, right = right, left
			}
			switch {
			case left && right:
				attrs = append(attrs, mygostyle.Radius(radius))
			case left:
				attrs = append(attrs, mygostyle.Radius(radius, 0, 0, radius))
			case right:
				attrs = append(attrs, mygostyle.Radius(0, radius, radius, 0))
			}
			if motion.ReducedIn(c) {
				return mygostyle.Of(append(attrs, ui.Animate(nil))...)
			}
			transition := motion.Transition()
			if look.duration > 0 {
				transition.Animation.Duration = look.duration
			}
			return mygostyle.Of(append(attrs, ui.Animate(&transition))...)
		}),
	).AccessHidden(true).IgnoreInput(true)
	root.Children(func() {
		text := func() string {
			p := source()
			if p.Char != "" {
				return p.Char
			}
			return p.Placeholder
		}
		ui.Show(func() bool { return text() != "" }, func() {
			ui.Text(text).Style(mygostyle.TextColor(func() mygostyle.Color {
				t := tokens()
				if source().Char == "" {
					return t.MutedForeground
				}
				return t.Foreground
			}))
		})
		ui.Show(func() bool { return source().HasCaret }, func() {
			visible := ui.NewSignal(true)
			var cancel func()
			var blink func()
			blink = func() {
				cancel = c.After(500*time.Millisecond, func() {
					visible.Set(!visible.Peek())
					blink()
				})
			}
			ui.Watch(func() bool { return motion.ReducedIn(c) }, func(reduced, _ bool) {
				if cancel != nil {
					cancel()
					cancel = nil
				}
				visible.Set(true)
				if !reduced {
					blink()
				}
			})
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
			ui.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Width(mygostyle.Fill),
				mygostyle.Height(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
			).AccessHidden(true).Children(func() {
				ui.Box().Style(mygostyle.Width(1), mygostyle.Height(16), mygostyle.Background(func() mygostyle.Color { return tokens().Foreground }),
					mygostyle.When(func() bool { return !visible.Get() }, mygostyle.Opacity(0)))
			})
		})
	})
	return root
}

func InputOTPSeparator() ui.Element {
	tokens := theme.TokensReader()
	size := func() float32 { return otpVisualStyle(tokens().Style).separatorSize }
	return ui.Box().Style(mygostyle.Width(size), mygostyle.Height(size), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).AccessHidden(true).Children(func() {
		ui.Box().Style(mygostyle.Width(func() float32 { return size() * 10 / 16 }), mygostyle.Height(1),
			mygostyle.Background(func() mygostyle.Color { return tokens().Foreground }))
	})
}
