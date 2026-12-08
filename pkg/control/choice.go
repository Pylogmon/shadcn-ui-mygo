package control

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 4 4L19 6"/></svg>`))
var minus = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round"><path d="M5 12h14"/></svg>`))

type choiceSlot uint8

const (
	choiceIndicator choiceSlot = iota
	choiceCaptionSlot
	choiceToggleContent
	choiceToggleIcon
	choiceToggleEndIcon
)

type choiceOptionKey struct {
	value      string
	occurrence int
}

type CheckboxProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf                        s.Alignment
	Disabled, Indeterminate, Invalid bool
	DisabledSource                   func() bool
	Description                      string
	// Content replaces the visual label/description. It is non-interactive;
	// label and Description still name the actual native checkbox.
	Content func()
	// DefaultChecked seeds component-owned state when the binding is nil.
	DefaultChecked bool
	// ReadOnly keeps the checkbox focusable and exposes its current value.
	ReadOnly bool
	// ReadOnlySource and IndeterminateSource bind live values when supplied.
	ReadOnlySource      func() bool
	IndeterminateSource func() bool
	OnCheckedChange     func(bool)
	OnStateChange       func(ui.CheckState)
}

// Checkbox binds a boolean signal and supports an initially mixed state.
func Checkbox(checked *ui.Signal[bool], label string, p CheckboxProps) ui.Element {
	if checked == nil {
		checked = ui.NewSignal(p.DefaultChecked)
	}
	fromBool := func(on bool) ui.CheckState {
		if on {
			return ui.CheckOn
		}
		return ui.CheckOff
	}
	read := func() ui.CheckState {
		on := checked.Get()
		if p.IndeterminateSource != nil && p.IndeterminateSource() {
			return ui.CheckMixed
		}
		return fromBool(on)
	}
	initial := ui.Untrack(read)
	if p.IndeterminateSource == nil && p.Indeterminate {
		initial = ui.CheckMixed
	}
	state := ui.NewSignal(initial)
	first := true
	ui.Watch(read, func(value, _ ui.CheckState) {
		if first {
			first = false
			return
		}
		state.Set(value)
	})
	onChange := p.OnCheckedChange
	p.OnCheckedChange = func(on bool) {
		checked.Set(on)
		if onChange != nil {
			onChange(on)
		}
	}
	return CheckboxState(state, label, p)
}

// CheckboxState binds a native check box that may also be mixed.
func CheckboxState(state *ui.Signal[ui.CheckState], label string, p CheckboxProps) ui.Element {
	if state == nil {
		initial := ui.CheckOff
		if p.DefaultChecked {
			initial = ui.CheckOn
		}
		state = ui.NewSignal(initial)
	}
	p.Invalid = fieldInputInvalid(p.Invalid)
	current := state.Get
	var root ui.Element
	if p.ReadOnly || p.ReadOnlySource != nil {
		root = readOnlyChoice(ui.RoleCheckBox).
			Checked(func() bool { return current() == ui.CheckOn }).
			AccessMixed(func() bool { return current() == ui.CheckMixed })
		if p.ReadOnlySource != nil {
			root.ReadOnly(func() bool { return p.ReadOnly || p.ReadOnlySource() }).OnClick(func() {
				if p.ReadOnly || p.ReadOnlySource() {
					return
				}
				if state.Peek() == ui.CheckOn {
					state.Set(ui.CheckOff)
				} else {
					state.Set(ui.CheckOn)
				}
				root.SetChanged()
			})
		}
	} else {
		root = ui.CheckboxStateBase(state)
	}
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	rich := choiceControl(root, p.AlignSelf, label, p.Description, disabled, p.Invalid, p.Content != nil)
	tokens := theme.TokensReader()
	focus := fieldChoiceFocus(root)
	root.Children(func() {
		visual := ui.Box().Key(choiceIndicator).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := tokens()
				look := choiceStyleOf(t.Style)
				return s.Of(s.Width(look.checkbox.size), s.Height(look.checkbox.size), s.Radius(look.checkboxRadius),
					look.checkbox.attrs(t, current() != ui.CheckOff, focus(), p.Invalid, t.Primary, t.Primary),
					s.TextColor(t.PrimaryForeground))
			})).IgnoreInput(true).AccessHidden(true)
		if rich {
			visual.Style(s.Margin(2, 0, 0, 0))
		}
		motion.ApplyTransition(visual).Children(func() {
			ui.Show(func() bool { return current() != ui.CheckOff }, func() {
				ui.Icon(func() *ui.SVG {
					if current() == ui.CheckMixed {
						return minus
					}
					return check
				}).Style(s.Width(14), s.Height(14))
			})
		})
		choiceCaptionContent(label, p.Description, p.Content)
	})
	return root.OnChange(func() {
		if p.OnCheckedChange != nil {
			p.OnCheckedChange(state.Peek() == ui.CheckOn)
		}
		if p.OnStateChange != nil {
			p.OnStateChange(state.Peek())
		}
	})
}

// choiceControl keeps the native control as the only keyboard/AX target. The
// visual children can be rich labels without creating nested native controls.
func choiceControl(root ui.Element, alignSelf s.Alignment, label, description string, disabled func() bool, invalid, custom bool) bool {
	choiceTargets.Store(root, disabled)
	ui.OnCleanup(func() { choiceTargets.Delete(root) })
	root.Style(s.AlignSelf(max(s.Start, alignSelf)), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer), s.FontSize(14), s.LineHeight(1.375)).Label(label).Description(description).Disabled(disabled).DimDisabled(false).Invalid(invalid).
		FocusRing(false)
	rich := description != "" || custom
	if rich {
		root.Style(s.Align(s.Start))
	}
	root.Style(s.Disabled(s.Opacity(.5), s.Cursor(s.CursorNotAllowed)))
	return rich
}
func choiceCaptionContent(label, description string, content func()) {
	choiceCaption(func() string { return label }, func() string { return description }, content)
}

func choiceCaption(label, description func() string, content func()) {
	tokens := theme.TokensReader()
	ui.Show(func() bool { return label() != "" || description() != "" || content != nil }, func() {
		ui.Column().Key(choiceCaptionSlot).Style(s.MinWidth(0), s.Gap(4)).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
			if content != nil {
				content()
				return
			}
			ui.Show(func() bool { return label() != "" }, func() { ui.Text(label) })
			ui.Show(func() bool { return description() != "" }, func() {
				ui.Text(description).Style(s.FontSize(12), s.LineHeight(1.5), s.TextColor(func() s.Color { return tokens().MutedForeground }))
			})
		})
	})
}

type SwitchProps struct {
	Label, Description string
	Disabled, Invalid  bool
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf s.Alignment
	// Small uses the active style's compact track. Other sizes use its default.
	Size    Size
	Content func()
	// DefaultChecked seeds component-owned state when the binding is nil.
	DefaultChecked bool
	// ReadOnly keeps the switch focusable and exposes its current value.
	ReadOnly bool
	// ReadOnlySource binds the live read-only state when supplied.
	ReadOnlySource  func() bool
	OnCheckedChange func(bool)
}

func Switch(on *ui.Signal[bool], p SwitchProps) ui.Element {
	if on == nil {
		on = ui.NewSignal(p.DefaultChecked)
	}
	c := ui.Current()
	p.Invalid = fieldInputInvalid(p.Invalid)
	tokens := theme.TokensReader()
	var root ui.Element
	if p.ReadOnly || p.ReadOnlySource != nil {
		root = readOnlyChoice(ui.RoleSwitch).Checked(on)
		if p.ReadOnlySource != nil {
			root.ReadOnly(func() bool { return p.ReadOnly || p.ReadOnlySource() }).OnClick(func() {
				if !p.ReadOnly && !p.ReadOnlySource() {
					on.Set(!on.Peek())
					root.SetChanged()
				}
			})
		}
	} else {
		root = ui.SwitchBase(on)
	}
	rich := choiceControl(root, p.AlignSelf, p.Label, p.Description, func() bool { return p.Disabled }, p.Invalid, p.Content != nil)
	type switchLayout struct {
		look switchStyle
		size switchSizeMetrics
	}
	geometry := ui.NewMemo(func() switchLayout {
		look := choiceStyleOf(tokens().Style).switchTrack
		if p.Size == Small {
			return switchLayout{look, look.small}
		}
		return switchLayout{look, look.regular}
	})
	focus := fieldChoiceFocus(root)
	root.Children(func() {
		track := ui.Row().Key(choiceIndicator).Style(s.NoShrink(true), s.Align(s.Center), s.Dynamic(func() s.Attr {
			t := tokens()
			layout := geometry.Get()
			look, size := layout.look, layout.size
			fill, border := t.Input.Alpha(look.background), t.Input.Alpha(look.uncheckedBorderAlpha)
			if t.Dark {
				fill = t.Input.Alpha(look.darkBackground)
			}
			if on.Get() {
				fill = t.Primary
				if look.checkedBorder {
					border = t.Primary
				}
			}
			return s.Of(s.Width(size.width), s.Height(size.height), s.Radius(look.corner.radius(t)), s.Background(fill),
				look.ring.attrs(t, look.borderWidth, border, choiceInvalidBorder(t), focus(), p.Invalid, look.trackShadow))
		})).IgnoreInput(true).AccessHidden(true)
		if rich {
			track.Style(s.Margin(2, 0, 0, 0))
		}
		motion.ApplyTransition(track).Children(func() {
			offset := func(layout switchLayout, checked bool) float32 {
				look, size := layout.look, layout.size
				position := look.uncheckedOffset
				if checked {
					position = size.thumbWidth + look.checkedAdjustment
				}
				return max(0, min(position, size.width-size.thumbWidth-2*look.borderWidth))
			}
			position := ui.NewAnimated(offset(geometry.Peek(), on.Peek()), ui.Animation{Duration: motion.Normal, Ease: motion.EaseOut})
			type thumbState struct {
				layout           switchLayout
				checked, reduced bool
			}
			ui.Watch(func() thumbState { return thumbState{geometry.Get(), on.Get(), motion.ReducedIn(c)} }, func(value, previous thumbState) {
				next := offset(value.layout, value.checked)
				if value.reduced || value.layout != previous.layout {
					position.Jump(next)
				} else {
					position.Set(next)
				}
			})
			motion.ApplyTransition(ui.Box().Style(s.NoShrink(true), s.MarginStart(position.Get), s.Dynamic(func() s.Attr {
				t := tokens()
				layout := geometry.Get()
				look, size := layout.look, layout.size
				color := t.Background
				if t.Dark {
					color = t.Foreground
					if on.Get() {
						color = t.PrimaryForeground
					}
				}
				attrs := []s.Attr{s.Width(size.thumbWidth), s.Height(size.thumbHeight), s.Radius(look.corner.radius(t)), s.Background(color)}
				if look.thumbShadow {
					shadow := s.RGBA(0, 0, 0, .1)
					attrs = append(attrs, s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: shadow}, s.BoxShadow{Y: 1, Blur: 2, Spread: -1, Color: shadow}))
				}
				return s.Of(attrs...)
			})))
		})
		choiceCaptionContent(p.Label, p.Description, p.Content)
	})

	if p.OnCheckedChange != nil {
		root.OnChange(func() { p.OnCheckedChange(on.Peek()) })
	}
	return root
}

// A read-only choice keeps its focus, label and native role. It takes no
// activation, so the same label can focus it without changing its value.
func readOnlyChoice(role ui.AccessRole) ui.Element {
	return ui.Row().Role(role).Focusable().Style(s.NoShrink(true)).ReadOnly(true)
}

// Option is a stable value/label pair used by choice controls.
type Option struct {
	Value, Label, Description string
	Disabled                  bool
	// Group labels adjacent options. Separator inserts a non-selectable rule.
	Group     string
	Separator bool
}

func optionLabel(o Option) string {
	if o.Label == "" {
		return o.Value
	}
	return o.Label
}

type RadioGroupProps struct {
	Label, Description string
	Options            []Option
	// OptionsSource binds the live inventory. Unchanged option keys keep focus.
	OptionsSource        func() []Option
	Horizontal, Disabled bool
	Invalid, NoLoop      bool
	// Zero preserves native radio's four-arrow navigation. An explicit axis
	// constrains arrows and supplies native orientation semantics.
	Orientation ui.Orientation
	// DefaultValue seeds selection when the binding is nil. A nil default
	// starts with no selection, and a pointer to an empty string selects it.
	DefaultValue *string
	// ReadOnly keeps keyboard navigation and the current selection.
	ReadOnly bool
	// ReadOnlySource allows the group to change modes while preserving focus.
	ReadOnlySource func() bool
	// ItemContent receives a live selection reader for bindings in the option.
	ItemContent func(Option, func() bool)
	// OnBeforeValueChange can reject a proposed selection from user input.
	OnBeforeValueChange func(next string) bool
	OnValueChange       func(string)
}

type radioGroupValue struct {
	value   string
	present bool
}

func RadioGroup(selected *ui.Signal[string], p RadioGroupProps) ui.Element {
	direction := ui.Untrack(ui.Current().Direction)
	p.Invalid = fieldInputInvalid(p.Invalid)
	tokens := theme.TokensReader()
	axis := p.Orientation
	if axis == 0 {
		axis = ui.Horizontal | ui.Vertical
	}
	initial := radioGroupValue{}
	if selected != nil {
		initial = radioGroupValue{selected.Peek(), true}
	} else if p.DefaultValue != nil {
		initial = radioGroupValue{*p.DefaultValue, true}
	}
	current := ui.NewSignal(initial)
	if selected != nil {
		ui.Watch(selected.Get, func(value, _ string) { current.Set(radioGroupValue{value, true}) })
	}
	var group ui.Element
	readOnly := func() bool { return p.ReadOnly || p.ReadOnlySource != nil && p.ReadOnlySource() }
	change := func(next radioGroupValue) {
		if readOnly() || current.Peek() == next || p.OnBeforeValueChange != nil && !p.OnBeforeValueChange(next.value) {
			return
		}
		current.Set(next)
		if selected != nil {
			selected.Set(next.value)
		}
		group.SetChanged()
		if p.OnValueChange != nil {
			p.OnValueChange(next.value)
		}
	}
	type choice struct {
		option Option
		key    choiceOptionKey
		index  int
	}
	readOptions := p.OptionsSource
	if readOptions == nil {
		readOptions = func() []Option { return p.Options }
	}
	choices := ui.NewMemoFunc(func() []choice {
		options := readOptions()
		result := make([]choice, 0, len(options))
		occurrences := make(map[string]int)
		for index, option := range options {
			if !option.Separator {
				n := occurrences[option.Value]
				occurrences[option.Value] = n + 1
				result = append(result, choice{option, choiceOptionKey{option.Value, n}, index})
			}
		}
		return result
	}, slices.Equal)
	handles := make(map[choiceOptionKey]ui.Element)
	render := func(row *ui.Store[choice]) {
		item := row.Peek()
		option := item.option
		read := func() Option { return row.Get().option }
		value := radioGroupValue{option.Value, true}
		props := RadioProps{Disabled: p.Disabled, Invalid: p.Invalid, ReadOnly: p.ReadOnly}
		if p.ItemContent != nil {
			props.Content = func() {
				p.ItemContent(option, func() bool { return current.Get() == value })
			}
		}
		radio := radioWith(current, value, optionLabel(option), props, func() { change(value) }, read).Key(item.key)
		handles[item.key] = radio
		ui.OnCleanup(func() {
			if handles[item.key] == radio {
				delete(handles, item.key)
			}
		})
		if p.ReadOnlySource != nil {
			radio.ReadOnly(readOnly)
		}
		if p.Orientation != 0 || p.NoLoop {
			radio.OnKey(func(event ui.KeyEvent) bool {
				if event.Mods != 0 {
					return false
				}
				switch event.Key {
				case ui.KeyLeft, ui.KeyRight:
					if axis&ui.Horizontal == 0 {
						return true
					}
				case ui.KeyUp, ui.KeyDown:
					if axis&ui.Vertical == 0 {
						return true
					}
				}
				if !p.NoLoop {
					return false
				}
				return choiceStopsLoop(event, row.Peek().index, readOptions(), axis, direction)
			})
		}
	}
	build := func() { ui.ForStore(choices, func(item choice) choiceOptionKey { return item.key }, render) }
	if p.ReadOnly || p.ReadOnlySource != nil {
		group = ui.Column().Role(ui.RoleRadioGroup).ReadOnly(readOnly).Children(build)
		if p.ReadOnlySource != nil {
			group.OnKey(func(event ui.KeyEvent) bool {
				if event.Mods != 0 || readOnly() {
					return false
				}
				delta, edge := 0, 0
				switch event.Key {
				case ui.KeyHome:
					edge = -1
				case ui.KeyEnd:
					edge = 1
				case ui.KeyLeft, ui.KeyRight:
					delta = 1
					if (event.Key == ui.KeyLeft) != (direction == ui.RightToLeft) {
						delta = -1
					}
				case ui.KeyUp:
					delta = -1
				case ui.KeyDown:
					delta = 1
				default:
					return false
				}
				options := make([]choice, 0, len(handles))
				for _, option := range choices.Peek() {
					if handle := handles[option.key]; handle.Valid() && !option.option.Disabled {
						options = append(options, option)
					}
				}
				if len(options) == 0 {
					return false
				}
				index := slices.IndexFunc(options, func(option choice) bool { return handles[option.key].Focused() })
				next := index + delta
				if edge < 0 {
					next = 0
				} else if edge > 0 {
					next = len(options) - 1
				}
				next = (next + len(options)) % len(options)
				handles[options[next].key].Focus()
				change(radioGroupValue{options[next].option.Value, true})
				return true
			})
		}
	} else {
		group = ui.RadioGroup(build)
	}
	group.FocusGroup(axis).Label(p.Label).Description(p.Description).Style(s.Gap(func() float32 { return choiceStyleOf(tokens().Style).radioGap })).Disabled(p.Disabled).Invalid(p.Invalid)
	if p.Horizontal || p.Orientation == ui.Horizontal {
		group.Style(s.Direction(s.Horizontal), s.Gap(16))
	}
	if p.Orientation == ui.Horizontal || p.Orientation == ui.Vertical {
		group.Orientation(p.Orientation)
	}
	return group
}

type RadioProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf         s.Alignment
	Description       string
	Disabled, Invalid bool
	// ReadOnly preserves focus and blocks user selection of this radio.
	ReadOnly bool
	Content  func()
}

func Radio(selected *ui.Signal[string], value, label string, disabled bool) ui.Element {
	return RadioWith(selected, value, label, RadioProps{Disabled: disabled})
}
func RadioWith(selected *ui.Signal[string], value, label string, p RadioProps) ui.Element {
	if selected == nil {
		selected = ui.NewSignal("")
	}
	return radioWith(selected, value, label, p, nil)
}

func radioWith[T comparable](selected *ui.Signal[T], value T, label string, p RadioProps, activate func(), options ...func() Option) ui.Element {
	p.Invalid = fieldInputInvalid(p.Invalid)
	tokens := theme.TokensReader()
	checked := func() bool { return selected.Get() == value }
	var root ui.Element
	if p.ReadOnly {
		root = readOnlyChoice(ui.RoleRadio).Checked(checked)
	} else {
		root = ui.RadioBase(selected, value)
		if activate != nil {
			root.OnClick(activate)
		}
	}
	disabled := func() bool { return p.Disabled || len(options) > 0 && options[0]().Disabled }
	choiceControl(root, p.AlignSelf, label, p.Description, disabled, p.Invalid, p.Content != nil)
	readLabel := func() string { return label }
	readDescription := func() string { return p.Description }
	if len(options) > 0 {
		option := options[0]
		readLabel = func() string { return optionLabel(option()) }
		readDescription = func() string { return option().Description }
		root.Label(readLabel).Description(readDescription)
	}
	rich := func() bool { return readDescription() != "" || p.Content != nil }
	root.Style(s.Align(func() s.Alignment {
		if rich() {
			return s.Start
		}
		return s.Center
	}))
	focus := fieldChoiceFocus(root)
	root.Children(func() {
		visual := ui.Box().Key(choiceIndicator).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := tokens()
				style := choiceStyleOf(t.Style)
				fill, border := t.Primary, t.Primary
				if style.radio.transparentBorder {
					border = s.Transparent
				}
				if style.radioForeground {
					fill, border = s.Transparent, t.Foreground
				}
				return s.Of(s.Width(style.radio.size), s.Height(style.radio.size), s.Radius(style.radioCorner.radius(t)),
					style.radio.attrs(t, checked(), focus(), p.Invalid, fill, border))
			})).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
		visual.Style(s.When(rich, s.Margin(2, 0, 0, 0)))
		motion.ApplyTransition(visual).Children(func() {
			ui.Show(checked, func() {
				ui.Box().Style(s.Dynamic(func() s.Attr {
					t := tokens()
					style := choiceStyleOf(t.Style)
					dot, color := style.radioDot, t.PrimaryForeground
					if t.Dark {
						dot = style.darkRadioDot
					}
					if style.radioForeground {
						color = t.Foreground
					}
					return s.Of(s.Width(dot), s.Height(dot), s.Radius(dot/2), s.Background(color))
				}))
			})
		})

		choiceCaption(readLabel, readDescription, p.Content)
	})
	return root
}

type ToggleProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf                     s.Alignment
	Size                          Size
	Outline, Disabled, Invalid    bool
	DisabledSource, InvalidSource func() bool
	Label, Description            string
	Icon, EndIcon                 *ui.SVG
	Content                       func()
	// DefaultPressed seeds component-owned state when the on binding is nil.
	DefaultPressed bool
	// OnBeforePressedChange can reject an activation before committing it.
	OnBeforePressedChange func(next bool) bool
	OnPressedChange       func(bool)
}

func Toggle(on *ui.Signal[bool], label string, p ToggleProps) ui.Element {
	if on == nil {
		on = ui.NewSignal(p.DefaultPressed)
	}
	tokens := theme.TokensReader()
	look := func() toggleStyle { return toggleStyleOf(tokens().Style, p.Size) }
	text := func() string { return label }
	root := toggleButton(on.Get, text, p, tokens, look, func() bool { return look().outlineShadow }, func() bool {
		next := !on.Peek()
		if p.OnBeforePressedChange != nil && !p.OnBeforePressedChange(next) {
			return false
		}
		on.Set(next)
		if p.OnPressedChange != nil {
			p.OnPressedChange(next)
		}
		return true
	})
	buildToggleContent(root, text, p, look)
	return ButtonGroupItem(root)
}

func toggleButton(pressed func() bool, label func() string, p ToggleProps, tokens func() *theme.Tokens, look func() toggleStyle, outlineShadow func() bool, activate func() bool) ui.Element {
	c := ui.Current()
	p.Invalid = fieldInputInvalid(p.Invalid)
	fontSize := theme.ControlFontSizeReader()
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	invalid := func() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }
	root := ui.ButtonBase().Role(ui.RoleToggleButton).Checked(pressed)
	root.OnClick(func() {
		if !disabled() && activate() {
			root.SetChanged()
		}
	})
	name := func() string {
		if p.Label != "" {
			return p.Label
		}
		return label()
	}
	root.Style(s.AlignSelf(max(s.Start, p.AlignSelf)), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Disabled(s.Opacity(.5), s.Cursor(s.CursorNotAllowed)),
		s.Dynamic(func() s.Attr {
			t, style := tokens(), look()
			m := style.size
			font := fontSize(m.font, 0)
			linePadding := min(8, max(0, m.height-m.font*m.lineHeight))
			height := max(m.height, font*m.lineHeight+linePadding)
			fill := s.Transparent
			if pressed() {
				fill = t.Muted
			}
			attrs := []s.Attr{s.MinWidth(height), s.Height(height), s.Padding(0, m.padding, 0, m.padding), s.Gap(m.gap),
				s.Radius(style.radius(t)), s.FontSize(font), s.LineHeight(m.lineHeight), s.FontWeight(500), s.TextColor(t.Foreground),
				s.Background(fill), s.Hover(s.Background(t.Muted)), s.BorderWidth(0), s.BorderColor(s.Transparent)}
			if style.uppercase {
				attrs = append(attrs, s.FontWeight(600), s.LetterSpacing(font*.1))
			}
			if p.Outline {
				attrs = append(attrs, s.BorderWidth(1), s.BorderColor(t.Input))
				if outlineShadow() {
					attrs = append(attrs, toggleOutlineShadow())
				}
			}
			if p.Icon != nil && label() != "" {
				attrs = append(attrs, s.PaddingStart(m.leading))
			}
			if p.EndIcon != nil && label() != "" {
				attrs = append(attrs, s.PaddingEnd(m.leading))
			}
			if invalid() {
				border := t.Destructive
				alpha := float32(.2)
				if t.Dark {
					border, alpha = border.Alpha(.5), .4
				}
				attrs = append(attrs, s.BorderColor(border), s.Shadow(s.BoxShadow{Spread: 3, Color: t.Destructive.Alpha(alpha)}))
			} else if !t.DisableFocusRings {
				attrs = append(attrs, s.FocusVisible(s.BorderColor(t.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: t.Ring.Alpha(style.ringAlpha)})))
			}
			if motion.ReducedIn(c) {
				attrs = append(attrs, ui.Animate(nil))
			} else {
				attrs = append(attrs, ui.Animate(&style.transition))
			}
			return s.Of(attrs...)
		})).Label(name).Description(p.Description).Disabled(disabled).DimDisabled(false).Invalid(invalid).FocusRing(false)
	return root
}

func buildToggleContent(root ui.Element, label func() string, p ToggleProps, look func() toggleStyle) {
	c := ui.Current()
	iconSize := func() float32 { return look().size.icon }
	root.Children(func() {
		ui.Row().Key(choiceToggleContent).Style(s.Gap(func() float32 { return look().size.gap }), s.Align(s.Center)).
			IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
			if p.Content != nil {
				p.Content()
				return
			}
			if p.Icon != nil {
				ui.Icon(p.Icon).Key(choiceToggleIcon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
			}
			ui.Show(func() bool { return label() != "" }, func() {
				ui.Text(func() string {
					caption := label()
					if look().uppercase {
						caption = cases.Upper(language.Make(c.Locale())).String(caption)
					}
					return caption
				}).Style(s.SingleLine(true))
			})
			if p.EndIcon != nil {
				ui.Icon(p.EndIcon).Key(choiceToggleEndIcon).Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
			}
		})
	})
}

func toggleOutlineShadow() s.Attr {
	return s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGB(0, 0, 0).Alpha(.05)})
}

type ToggleGroupProps struct {
	// AlignSelf positions the group across its parent's axis; zero is Start.
	AlignSelf s.Alignment
	Label     string
	Items     []Option
	// ItemsSource supplies a live ordered inventory.
	ItemsSource                 func() []Option
	Multiple, Outline, Disabled bool
	Size                        Size
	Vertical, NoLoop, Invalid   bool
	// Spacing is in DIPs. Nil uses the source's 2×4-DIP gap; zero joins items.
	Spacing       *float32
	SpacingSource func() float32
	InvalidSource func() bool
	// ItemContent receives a live pressed-state reader for bindings in the button.
	ItemContent func(Option, func() bool)
	// ItemStyle can style the current native button after group spacing and
	// selection are applied. The button is valid for this build only.
	ItemStyle func(ui.Element, Option, func() bool)
	// DefaultValues seeds component-owned selection when selected is nil.
	DefaultValues []string
	// OnBeforeValueChange can reject the complete proposed selection.
	OnBeforeValueChange func(next []string) bool
	OnValueChange       func([]string)
}

func ToggleGroup(selected *ui.Signal[[]string], p ToggleGroupProps) ui.Element {
	c := ui.Current()
	p.Invalid = fieldInputInvalid(p.Invalid)
	axis := ui.Horizontal
	if p.Vertical {
		axis = ui.Vertical
	}
	gap := func() float32 {
		value := float32(8)
		if p.SpacingSource != nil {
			value = p.SpacingSource()
		} else if p.Spacing != nil {
			value = *p.Spacing
		}
		if value < 0 || math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return 8
		}
		return value
	}
	tokens := theme.TokensReader()
	look := func() toggleStyle { return toggleStyleOf(tokens().Style, p.Size) }
	invalid := func() bool { return p.Invalid || p.InvalidSource != nil && p.InvalidSource() }
	root := ui.Row().Style(s.Gap(gap), s.AlignSelf(max(s.Start, p.AlignSelf)), s.Dynamic(func() s.Attr {
		t, style := tokens(), look()
		joined := gap() == 0 && p.Outline
		var attrs []s.Attr
		if !style.joinedGroupOnly || joined {
			radius := t.Radius * style.groupRadius
			if style.groupRadiusMax > 0 {
				radius = min(radius, style.groupRadiusMax)
			}
			attrs = append(attrs, s.Radius(radius))
		}
		if joined && style.outlineShadow {
			attrs = append(attrs, toggleOutlineShadow())
		}
		return s.Of(attrs...)
	})).FocusGroup(axis).Orientation(axis).Role(ui.RoleGroup).Label(p.Label).Disabled(p.Disabled).DimDisabled(false).Invalid(invalid)
	if selected == nil {
		selected = ui.NewSignalFunc(slices.Clone(p.DefaultValues), slices.Equal)
	}
	if p.Vertical {
		root.Style(s.Direction(s.Vertical), s.Align(s.Stretch))
	}
	direction := ui.Untrack(c.Direction)
	type item struct {
		option          Option
		key             choiceOptionKey
		index, position int
	}
	options := p.ItemsSource
	if options == nil {
		options = func() []Option { return p.Items }
	}
	choices := ui.NewMemoFunc(func() []item {
		list := options()
		result := make([]item, 0, len(list))
		occurrences := make(map[string]int)
		for i, option := range list {
			if !option.Separator {
				key := choiceOptionKey{option.Value, occurrences[option.Value]}
				occurrences[option.Value]++
				result = append(result, item{option, key, i, len(result)})
			}
		}
		return result
	}, slices.Equal)
	return root.Children(func() {
		ui.ForStore(choices, func(item item) choiceOptionKey { return item.key }, func(row *ui.Store[item]) {
			key := row.Peek().key
			pressed := func() bool { return slices.Contains(selected.Get(), key.value) }
			label := func() string { return optionLabel(row.Get().option) }
			props := ToggleProps{Size: p.Size, Outline: p.Outline, DisabledSource: func() bool { return row.Get().option.Disabled }, InvalidSource: invalid}
			button := toggleButton(pressed, label, props, tokens, look, func() bool { return gap() != 0 && look().outlineShadow }, func() bool {
				before := selected.Peek()
				next := toggleGroupSelection(before, key.value, !slices.Contains(before, key.value), p.Multiple)
				if p.OnBeforeValueChange != nil && !p.OnBeforeValueChange(slices.Clone(next)) {
					return false
				}
				selected.Set(next)
				root.SetChanged()
				if p.OnValueChange != nil {
					value := slices.Clone(next)
					c.Post(func() {
						if root.Valid() {
							p.OnValueChange(value)
						}
					})
				}
				return true
			}).Style(s.NoShrink(true), s.Focused(s.ZIndex(1)), s.Dynamic(func() s.Attr {
				if gap() != 0 {
					return s.Attr{}
				}
				i := row.Get().position
				style := look()
				return joinedToggleStyle(i, len(choices.Get()), p.Vertical, p.Outline, direction,
					tokens().Radius*style.joinedRadius, style.joinedPadding)
			})).Description(func() string { return row.Get().option.Description })
			if p.NoLoop {
				button.OnKey(func(event ui.KeyEvent) bool {
					return choiceStopsLoop(event, row.Peek().index, options(), axis, direction)
				})
			}
			if p.Vertical {
				button.Style(s.AlignSelf(s.Stretch))
			}
			if p.ItemContent != nil {
				props.Content = func() {
					p.ItemContent(row.Peek().option, pressed)
				}
			}
			buildToggleContent(button, label, props, look)
			ButtonGroupItem(button)
			if p.ItemStyle != nil {
				p.ItemStyle(button, row.Peek().option, pressed)
			}
		})
	})
}

func toggleGroupSelection(selected []string, value string, pressed, multiple bool) []string {
	if !multiple {
		if pressed {
			return []string{value}
		}
		return nil
	}
	next := slices.Clone(selected)
	if pressed {
		return append(next, value)
	}
	return slices.DeleteFunc(next, func(current string) bool { return current == value })
}

// The real native FocusGroup handles ordinary navigation, disabled skipping,
// Home/End and Tab. Intercept only an attempted endpoint wrap when requested.
func choiceStopsLoop(event ui.KeyEvent, index int, items []Option, axis ui.Orientation, direction ui.Direction) bool {
	if event.Mods != 0 {
		return false
	}
	first, last := -1, -1
	for i, item := range items {
		if !item.Disabled && !item.Separator {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	back, forth := ui.KeyLeft, ui.KeyRight
	if direction == ui.RightToLeft {
		back, forth = forth, back
	}
	previous := event.Key == back && axis&ui.Horizontal != 0 || event.Key == ui.KeyUp && axis&ui.Vertical != 0
	next := event.Key == forth && axis&ui.Horizontal != 0 || event.Key == ui.KeyDown && axis&ui.Vertical != 0
	return previous && index == first || next && index == last
}
func joinedToggleStyle(index, count int, vertical, outline bool, direction ui.Direction, radius, padding float32) s.Attr {
	first, last := index == 0, index == count-1
	corners := [4]float32{}
	var border s.Attr
	if vertical {
		if first {
			corners[0], corners[1] = radius, radius
		}
		if last {
			corners[2], corners[3] = radius, radius
		}
		if outline && !first {
			border = s.BorderWidth(0, 1, 1, 1)
		}
	} else {
		if direction == ui.RightToLeft {
			first, last = last, first
		}
		if first {
			corners[0], corners[3] = radius, radius
		}
		if last {
			corners[1], corners[2] = radius, radius
		}
		if outline && index > 0 {
			if direction == ui.RightToLeft {
				border = s.BorderWidth(1, 0, 1, 1)
			} else {
				border = s.BorderWidth(1, 1, 1, 0)
			}
		}
	}
	return s.Of(s.Padding(0, padding, 0, padding), s.Radius(corners[0], corners[1], corners[2], corners[3]), border)
}
