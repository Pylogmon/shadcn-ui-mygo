package control

import (
	"math"
	"slices"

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
	choiceCaption
	choiceToggleContent
	choiceToggleIcon
	choiceToggleEndIcon
	choiceTogglePressed
	choiceToggleValues
	choiceSwitchChecked
	choiceCheckboxState
	choiceRadioValue
)

type choiceOptionKey struct {
	value      string
	occurrence int
}

type switchGeometryKey struct{}

type switchThumbGeometry struct {
	direction                                       ui.Direction
	size                                            switchSizeMetrics
	borderWidth, uncheckedOffset, checkedAdjustment float32
}

type CheckboxProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf                        ui.Align
	Disabled, Indeterminate, Invalid bool
	Description                      string
	// Content replaces the visual label/description. It is non-interactive;
	// label and Description still name the actual native checkbox.
	Content func(*ui.Context)
	// DefaultChecked seeds component-owned state when the binding is nil.
	DefaultChecked bool
	// ReadOnly keeps the checkbox focusable and exposes its current value.
	ReadOnly        bool
	OnCheckedChange func(bool)
	OnStateChange   func(ui.CheckState)
}

// Checkbox preserves the boolean API. Indeterminate is a caller-controlled
// display flag; OnStateChange can clear it after activation. CheckboxState
// supplies a single native three-state value.
func Checkbox(c *ui.Context, checked *bool, label string, p CheckboxProps) ui.Element {
	if checked == nil {
		return checkboxState(c, nil, label, p, p.Indeterminate)
	}
	state := ui.CheckOff
	if *checked {
		state = ui.CheckOn
	}
	if p.Indeterminate {
		state = ui.CheckMixed
	}
	q := p
	q.OnCheckedChange, q.OnStateChange = nil, nil
	root := CheckboxState(c, &state, label, q)
	if root.Changed() {
		*checked = state == ui.CheckOn
		if p.OnCheckedChange != nil {
			p.OnCheckedChange(*checked)
		}
		if p.OnStateChange != nil {
			p.OnStateChange(state)
		}
	}
	return root
}

// CheckboxState is a real native mixed checkbox. Mixed activation chooses On;
// another activation chooses Off. Props.Indeterminate only applies to Checkbox.
func CheckboxState(c *ui.Context, state *ui.CheckState, label string, p CheckboxProps) ui.Element {
	return checkboxState(c, state, label, p, false)
}

func checkboxState(c *ui.Context, state *ui.CheckState, label string, p CheckboxProps, mixed bool) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	var root ui.Element
	var activation ui.CheckState
	switch {
	case p.ReadOnly:
		root = readOnlyChoice(c, ui.RoleCheckBox)
	case state == nil:
		root = ui.CheckboxStateBase(c, &activation)
	default:
		root = ui.CheckboxStateBase(c, state)
	}
	if state == nil {
		state = ui.Local(root, choiceCheckboxState, func() ui.CheckState {
			if p.DefaultChecked {
				return ui.CheckOn
			}
			return ui.CheckOff
		})
		if root.Changed() {
			if *state == ui.CheckOn && !mixed {
				*state = ui.CheckOff
			} else {
				*state = ui.CheckOn
			}
			mixed = false
		}
	}
	current := *state
	if mixed {
		current = ui.CheckMixed
	}
	if current == ui.CheckMixed {
		root.Mixed()
	} else {
		root.Checked(current == ui.CheckOn)
	}
	rich := choiceControl(root, p.AlignSelf, label, p.Description, p.Disabled, p.Invalid, p.Content != nil)
	t := theme.TokensOf(c)
	style := choiceStyleOf(t.Style)
	root.Children(func() {
		size := style.checkbox.size
		visual := ui.Box(c.Key(choiceIndicator)).Size(size, size).Shrink(0).Radius(style.checkboxRadius).
			Center().IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
		if rich {
			visual.Margin(2, 0, 0, 0)
		}
		style.checkbox.paint(c, root, visual, current != ui.CheckOff, p.Invalid, t.Primary, t.Primary)
		visual.TextColor(t.PrimaryForeground).Children(func() {
			if current == ui.CheckOn {
				ui.Icon(c, check).Size(14, 14)
			} else if current == ui.CheckMixed {
				ui.Icon(c, minus).Size(14, 14)
			}
		})
		choiceCaptionContent(c, label, p.Description, p.Content)
	})
	if root.Changed() {
		if p.OnCheckedChange != nil {
			p.OnCheckedChange(*state == ui.CheckOn)
		}
		if p.OnStateChange != nil {
			p.OnStateChange(*state)
		}
	}
	return root
}

// choiceControl keeps the native control as the only keyboard/AX target. The
// visual children can be rich labels without creating nested native controls.
func choiceControl(root ui.Element, alignSelf ui.Align, label, description string, disabled, invalid, custom bool) bool {
	*ui.Local(root, fieldChoiceTargetKey{}, func() bool { return false }) = true
	root.AlignSelf(alignSelf).MinWidth(0).MaxWidthPercent(100).Gap(8).AlignItems(ui.Center).
		Label(label).Description(description).Disabled(disabled).DimDisabled(false).Invalid(invalid).
		FocusRing(false).Cursor(ui.CursorPointer).FontSize(14).LineHeight(1.375)
	rich := description != "" || custom
	if rich {
		root.AlignItems(ui.Start)
	}
	if root.IsDisabled() {
		root.Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	return rich
}
func choiceCaptionContent(c *ui.Context, label, description string, content func(*ui.Context)) {
	if label == "" && description == "" && content == nil {
		return
	}
	ui.Column(c.Key(choiceCaption)).MinWidth(0).Gap(4).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
		if content != nil {
			content(c)
			return
		}
		if label != "" {
			ui.Text(c, label)
		}
		if description != "" {
			ui.Text(c, description).FontSize(12).LineHeight(1.5).TextColor(theme.TokensOf(c).MutedForeground)
		}
	})
}

type SwitchProps struct {
	Label, Description string
	Disabled, Invalid  bool
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf ui.Align
	// Small uses the active style's compact track. Other sizes use its default.
	Size    Size
	Content func(*ui.Context)
	// DefaultChecked seeds component-owned state when the binding is nil.
	DefaultChecked bool
	// ReadOnly keeps the switch focusable and exposes its current value.
	ReadOnly        bool
	OnCheckedChange func(bool)
}

func Switch(c *ui.Context, on *bool, p SwitchProps) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	t := theme.TokensOf(c)
	var root ui.Element
	var activation bool
	switch {
	case p.ReadOnly:
		root = readOnlyChoice(c, ui.RoleSwitch)
	case on == nil:
		root = ui.SwitchBase(c, &activation)
	default:
		root = ui.SwitchBase(c, on)
	}
	if on == nil {
		// Keep the native input and label activation. Its Changed event flips
		// the value stored on the mounted element, independent of the default.
		on = ui.Local(root, choiceSwitchChecked, func() bool { return p.DefaultChecked })
		if root.Changed() {
			*on = !*on
		}
	}
	root.Checked(*on)
	rich := choiceControl(root, p.AlignSelf, p.Label, p.Description, p.Disabled, p.Invalid, p.Content != nil)
	style := choiceStyleOf(t.Style).switchTrack
	size := style.regular
	if p.Size == Small {
		size = style.small
	}
	background, knob := t.Input.Alpha(style.background), t.Background
	border := t.Input.Alpha(style.uncheckedBorderAlpha)
	if t.Dark {
		background, knob = t.Input.Alpha(style.darkBackground), t.Foreground
	}
	x := style.uncheckedOffset
	if *on {
		background = t.Primary
		if style.checkedBorder {
			border = t.Primary
		}
		if t.Dark {
			knob = t.PrimaryForeground
		}
		x = size.thumbWidth + style.checkedAdjustment
	}
	direction := c.Direction()
	if direction == ui.RightToLeft {
		x = -x
	}
	radius := style.corner.radius(t)
	root.Children(func() {
		track := ui.Row(c.Key(choiceIndicator)).Size(size.width, size.height).Shrink(0).Radius(radius).AlignItems(ui.Center).
			Background(background).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
		if rich {
			track.Margin(2, 0, 0, 0)
		}
		style.ring.paint(c, track, style.borderWidth, border, choiceInvalidBorder(t), fieldChoiceFocus(c, root), p.Invalid, style.trackShadow)
		track.Children(func() {
			thumb := ui.Box(c).Size(size.thumbWidth, size.thumbHeight).Shrink(0).Radius(radius).Background(knob)
			if style.thumbShadow {
				shadow := ui.RGB(0, 0, 0).Alpha(.1)
				thumb.Shadow(0, 1, 3, 0, shadow).Shadow(0, 1, 2, -1, shadow)
			}
			geometry := switchThumbGeometry{direction, size, style.borderWidth, style.uncheckedOffset, style.checkedAdjustment}
			previous := ui.Local(thumb, switchGeometryKey{}, func() switchThumbGeometry { return geometry })
			var position float32
			if *previous != geometry || motion.Reduced(c) {
				// A new track or direction places the thumb in its new
				// coordinate system immediately, including during an animation.
				position = thumb.Jump("thumb", x)
			} else {
				position = thumb.AnimateTo("thumb", x, motion.Thumb(c))
			}
			*previous = geometry
			thumb.Translate(position, 0)
		})
		choiceCaptionContent(c, p.Label, p.Description, p.Content)
	})
	if root.Changed() && p.OnCheckedChange != nil {
		p.OnCheckedChange(*on)
	}
	return root
}

// A read-only choice keeps its focus, label and native role. It takes no
// activation, so the same label can focus it without changing its value.
func readOnlyChoice(c *ui.Context, role ui.Role) ui.Element {
	return ui.Row(c).Role(role).Focusable().Shrink(0).ReadOnly(true)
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
	Label, Description   string
	Options              []Option
	Horizontal, Disabled bool
	Invalid, NoLoop      bool
	// Zero preserves native radio's four-arrow navigation. An explicit axis
	// constrains arrows and supplies native orientation semantics.
	Orientation ui.Orientation
	// DefaultValue seeds selection when the binding is nil. A nil default
	// starts with no selection, and a pointer to an empty string selects it.
	DefaultValue *string
	// ReadOnly keeps keyboard navigation and the current selection.
	ReadOnly    bool
	ItemContent func(*ui.Context, Option, bool)
	// OnBeforeValueChange can reject a proposed selection from user input.
	OnBeforeValueChange func(next string) bool
	OnValueChange       func(string)
}

type radioGroupValue struct {
	value   string
	present bool
}

func RadioGroup(c *ui.Context, selected *string, p RadioGroupProps) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	style := choiceStyleOf(theme.TokensOf(c).Style)
	direction := c.Direction()
	axis := p.Orientation
	if axis == 0 {
		axis = ui.Horizontal | ui.Vertical
	}
	var g ui.Element
	if p.ReadOnly {
		// MyGo's auto-selecting RadioGroup owns its accessibility state.
		// Use its focus navigation with an explicit read-only group role.
		g = ui.Column(c).Role(ui.RoleRadioGroup).ReadOnly(true)
	} else {
		g = ui.RadioGroup(c, func() {})
	}
	var local *radioGroupValue
	if selected == nil {
		local = ui.Local(g, choiceRadioValue, func() radioGroupValue {
			if p.DefaultValue != nil {
				return radioGroupValue{value: *p.DefaultValue, present: true}
			}
			return radioGroupValue{}
		})
	}
	current := func() radioGroupValue {
		if local != nil {
			return *local
		}
		return radioGroupValue{value: *selected, present: true}
	}
	before := current()
	accepted := false
	var resolveSelection func(radioGroupValue) radioGroupValue
	if p.OnBeforeValueChange != nil && !p.ReadOnly {
		resolveSelection = func(next radioGroupValue) radioGroupValue {
			if p.OnBeforeValueChange(next.value) {
				if local != nil {
					*local = next
				} else {
					*selected = next.value
				}
				accepted = true
			}
			return current()
		}
	}
	occurrences := map[string]int{}
	g.Children(func() {
		for i, option := range p.Options {
			if option.Separator {
				continue
			}
			key := choiceOptionKey{option.Value, occurrences[option.Value]}
			occurrences[option.Value]++
			choice := radioGroupValue{value: option.Value, present: true}
			props := RadioProps{Disabled: option.Disabled || p.Disabled, Invalid: p.Invalid, Description: option.Description, ReadOnly: p.ReadOnly}
			if p.ItemContent != nil {
				props.Content = func(child *ui.Context) { p.ItemContent(child, option, current() == choice) }
			}
			var radio ui.Element
			switch {
			case resolveSelection != nil:
				// Native input writes its proposal before the constructor returns.
				// Keep the actual group value bound until the proposal is accepted.
				proposal := current()
				radio = radioWith(c.Key(key), &proposal, choice, optionLabel(option), props, resolveSelection)
			case local != nil:
				radio = radioWith(c.Key(key), local, choice, optionLabel(option), props, nil)
			default:
				radio = RadioWith(c.Key(key), selected, option.Value, optionLabel(option), props)
			}
			if p.NoLoop {
				radio.HandleInput(func(event ui.InputEvent) bool { return choiceStopsLoop(event, i, p.Options, axis, direction) })
			}
		}
	}).Label(p.Label).Description(p.Description).Gap(style.radioGap).Disabled(p.Disabled).Invalid(p.Invalid).FocusGroup(axis)
	if p.Horizontal || p.Orientation == ui.Horizontal {
		g.Row().Gap(16)
	}
	if p.Orientation == ui.Horizontal || p.Orientation == ui.Vertical {
		g.Orientation(p.Orientation)
	}
	if value := current(); before != value && (resolveSelection == nil || accepted) {
		g.SetChanged()
		if p.OnValueChange != nil {
			p.OnValueChange(value.value)
		}
	}
	return g
}

type RadioProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf         ui.Align
	Description       string
	Disabled, Invalid bool
	// ReadOnly preserves focus and blocks user selection of this radio.
	ReadOnly bool
	Content  func(*ui.Context)
}

func Radio(c *ui.Context, selected *string, value, label string, disabled bool) ui.Element {
	return RadioWith(c, selected, value, label, RadioProps{Disabled: disabled})
}
func RadioWith(c *ui.Context, selected *string, value, label string, p RadioProps) ui.Element {
	return radioWith(c, selected, value, label, p, nil)
}

func radioWith[T comparable](c *ui.Context, selected *T, value T, label string, p RadioProps, resolveSelection func(T) T) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	t := theme.TokensOf(c)
	style := choiceStyleOf(t.Style)
	before := *selected
	var root ui.Element
	if p.ReadOnly {
		root = readOnlyChoice(c, ui.RoleRadio).Checked(*selected == value)
	} else {
		root = ui.RadioBase(c, selected, value)
	}
	rich := choiceControl(root, p.AlignSelf, label, p.Description, p.Disabled, p.Invalid, p.Content != nil)
	if resolveSelection != nil && root.Changed() {
		if root.IsDisabled() {
			*selected = before
		} else {
			*selected = resolveSelection(*selected)
		}
		root.Checked(*selected == value)
	}
	root.Children(func() {
		size := style.radio.size
		radius := style.radioCorner.radius(t)
		visual := ui.Box(c.Key(choiceIndicator)).Size(size, size).Shrink(0).Radius(radius).
			Center().IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false)
		if rich {
			visual.Margin(2, 0, 0, 0)
		}
		fill, border, dot := t.Primary, t.Primary, t.PrimaryForeground
		if style.radio.transparentBorder {
			border = ui.Transparent
		}
		if style.radioForeground {
			fill, border, dot = ui.Transparent, t.Foreground, t.Foreground
		}
		dotSize := style.radioDot
		if t.Dark {
			dotSize = style.darkRadioDot
		}
		checked := *selected == value
		style.radio.paint(c, root, visual, checked, p.Invalid, fill, border)
		visual.Children(func() {
			if checked {
				ui.Box(c).Size(dotSize, dotSize).Radius(dotSize / 2).Background(dot)
			}
		})
		choiceCaptionContent(c, label, p.Description, p.Content)
	})
	return root
}

type ToggleProps struct {
	// AlignSelf positions the control across its parent's axis; zero is Start.
	AlignSelf                  ui.Align
	Size                       Size
	Outline, Disabled, Invalid bool
	Label, Description         string
	Icon, EndIcon              *ui.SVG
	Content                    func(*ui.Context)
	// DefaultPressed seeds component-owned state when the on binding is nil.
	DefaultPressed bool
	// OnBeforePressedChange can reject an activation before committing it.
	OnBeforePressedChange func(next bool) bool
	OnPressedChange       func(bool)
}

func Toggle(c *ui.Context, on *bool, label string, p ToggleProps) ui.Element {
	t := theme.TokensOf(c)
	style := toggleStyleOf(t.Style, p.Size)
	root, pressed := toggleButton(c, on, label, p, t, style, style.outlineShadow)
	styleTogglePressed(root, t.Muted, pressed)
	buildToggleContent(c, root, label, p, style)
	if root.Changed() && p.OnPressedChange != nil {
		p.OnPressedChange(pressed)
	}
	return ButtonGroupItem(c, root)
}

func toggleButton(c *ui.Context, on *bool, label string, p ToggleProps, t *theme.Tokens, style toggleStyle, outlineShadow bool) (ui.Element, bool) {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	var root ui.Element
	manual := on == nil || p.OnBeforePressedChange != nil
	if manual {
		// The native ToggleBase commits and marks Changed before returning.
		// Handle the native button press here when it needs approval first.
		root = ui.ButtonBase(c).Role(ui.RoleToggleButton)
		if on == nil {
			on = ui.Local(root, choiceTogglePressed, func() bool { return p.DefaultPressed })
		}
	} else {
		root = ui.ToggleBase(c, on)
	}
	m := style.size
	font := theme.ControlFontSize(c, m.font, 0)
	linePadding := min(8, max(0, m.height-m.font*m.lineHeight))
	height := max(m.height, font*m.lineHeight+linePadding)
	name := label
	if p.Label != "" {
		name = p.Label
	}
	root.AlignSelf(p.AlignSelf).MinWidth(height).Height(height).PaddingX(m.padding).Gap(m.gap).Radius(style.radius(t)).AlignItems(ui.Center).Justify(ui.Center).
		FontSize(font).LineHeight(m.lineHeight).FontWeight(500).Label(name).Description(p.Description).TextColor(t.Foreground).Background(ui.Transparent).Border(0, ui.Transparent).
		Disabled(p.Disabled).DimDisabled(false).Invalid(p.Invalid).FocusRing(false).Cursor(ui.CursorPointer)
	if style.uppercase {
		root.FontWeight(600).LetterSpacing(font * .1)
	}
	if manual {
		next := !*on
		if !root.IsDisabled() && root.Clicked() && (p.OnBeforePressedChange == nil || p.OnBeforePressedChange(next)) {
			*on = next
			root.SetChanged()
		}
	}
	if p.Outline {
		root.Border(1, t.Input)
		if outlineShadow {
			toggleOutlineShadow(root)
		}
	}
	if p.Icon != nil && label != "" {
		root.PaddingStart(m.leading)
	}
	if p.EndIcon != nil && label != "" {
		root.PaddingEnd(m.leading)
	}
	if p.Invalid {
		border := t.Destructive
		alpha := float32(.2)
		if t.Dark {
			border = border.Alpha(.5)
			alpha = .4
		}
		root.BorderColor(border).Shadow(0, 0, 0, 3, t.Destructive.Alpha(alpha))
	} else if root.FocusVisible() {
		root.BorderColor(t.Ring).Shadow(0, 0, 0, 3, t.Ring.Alpha(style.ringAlpha))
	}
	if !motion.Reduced(c) {
		root.Transition(style.transition)
	}
	if root.IsDisabled() {
		root.Opacity(.5).Cursor(ui.CursorNotAllowed)
	}
	return root, *on
}

func styleTogglePressed(button ui.Element, muted ui.Color, pressed bool) {
	button.Checked(pressed)
	if pressed || button.Hovered() && !button.IsDisabled() {
		button.Background(muted)
	}
}

func buildToggleContent(c *ui.Context, root ui.Element, label string, p ToggleProps, style toggleStyle) {
	root.Children(func() {
		ui.Row(c.Key(choiceToggleContent)).Gap(style.size.gap).AlignItems(ui.Center).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() {
			if p.Content != nil {
				p.Content(c)
				return
			}
			if p.Icon != nil {
				ui.Icon(c.Key(choiceToggleIcon), p.Icon).Size(style.size.icon, style.size.icon).Shrink(0)
			}
			if label != "" {
				caption := label
				if style.uppercase {
					caption = cases.Upper(language.Make(c.Locale())).String(label)
				}
				ui.Text(c, caption).SingleLine()
			}
			if p.EndIcon != nil {
				ui.Icon(c.Key(choiceToggleEndIcon), p.EndIcon).Size(style.size.icon, style.size.icon).Shrink(0)
			}
		})
	})
}

func toggleOutlineShadow(element ui.Element) {
	element.Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
}

type ToggleGroupProps struct {
	// AlignSelf positions the group across its parent's axis; zero is Start.
	AlignSelf                   ui.Align
	Label                       string
	Items                       []Option
	Multiple, Outline, Disabled bool
	Size                        Size
	Vertical, NoLoop, Invalid   bool
	// Spacing is in DIPs. Nil uses the source's 2×4-DIP gap; zero joins items.
	Spacing     *float32
	ItemContent func(*ui.Context, Option, bool)
	// ItemStyle can style the current native button after group spacing and
	// selection are applied. The button is valid for this build only.
	ItemStyle func(ui.Element, Option, bool)
	// DefaultValues seeds component-owned selection when selected is nil.
	DefaultValues []string
	// OnBeforeValueChange can reject the complete proposed selection.
	OnBeforeValueChange func(next []string) bool
	OnValueChange       func([]string)
}

type toggleGroupStyleKey struct{}

type toggleGroupLayout struct {
	style theme.Style
	size  Size
}

func ToggleGroup(c *ui.Context, selected *[]string, p ToggleGroupProps) ui.Element {
	p.Invalid = fieldInputInvalid(c, p.Invalid)
	axis := ui.Horizontal
	if p.Vertical {
		axis = ui.Vertical
	}
	gap := float32(8)
	if p.Spacing != nil && *p.Spacing >= 0 && !math.IsNaN(float64(*p.Spacing)) && !math.IsInf(float64(*p.Spacing), 0) {
		gap = *p.Spacing
	}
	root := ui.Row(c).Gap(gap).AlignSelf(p.AlignSelf).FocusGroup(axis).Orientation(axis).Role(ui.RoleGroup).Label(p.Label).Disabled(p.Disabled).Invalid(p.Invalid)
	tokens := theme.TokensOf(c)
	style := toggleStyleOf(tokens.Style, p.Size)
	currentLayout := toggleGroupLayout{tokens.Style.Normalized(), p.Size}
	previousLayout := ui.Local(root, toggleGroupStyleKey{}, func() toggleGroupLayout { return currentLayout })
	restyled := *previousLayout != currentLayout
	*previousLayout = currentLayout
	if !style.joinedGroupOnly || gap == 0 && p.Outline {
		radius := tokens.Radius * style.groupRadius
		if style.groupRadiusMax > 0 {
			radius = min(radius, style.groupRadiusMax)
		}
		root.Radius(radius)
	}
	if gap == 0 && p.Outline {
		root.DimDisabled(false)
		if style.outlineShadow {
			toggleOutlineShadow(root)
		}
	}
	if selected == nil {
		selected = ui.Local(root, choiceToggleValues, func() []string { return slices.Clone(p.DefaultValues) })
	}
	if p.Vertical {
		root.Column().AlignItems(ui.Stretch)
	}
	direction := c.Direction()
	var controls []ui.Element
	var items []Option
	changed := false
	occurrences := map[string]int{}
	root.Children(func() {
		for i, item := range p.Items {
			if item.Separator {
				continue
			}
			on := slices.Contains(*selected, item.Value)
			key := choiceOptionKey{item.Value, occurrences[item.Value]}
			occurrences[item.Value]++
			props := ToggleProps{Size: p.Size, Outline: p.Outline, Disabled: p.Disabled || item.Disabled, Invalid: p.Invalid, Description: item.Description}
			var next []string
			if p.OnBeforeValueChange != nil {
				props.OnBeforePressedChange = func(pressed bool) bool {
					next = toggleGroupSelection(*selected, item.Value, pressed, p.Multiple)
					return p.OnBeforeValueChange(slices.Clone(next))
				}
			}
			button, pressed := toggleButton(c.Key(key), &on, optionLabel(item), props, tokens, style, gap != 0 && style.outlineShadow)
			button.Shrink(0)
			if button.Focused() {
				button.ZIndex(1)
				if restyled {
					button.ScrollIntoView()
				}
			}
			if p.NoLoop {
				button.HandleInput(func(event ui.InputEvent) bool { return choiceStopsLoop(event, i, p.Items, axis, direction) })
			}
			if p.Vertical {
				button.AlignSelf(ui.Stretch)
			}
			if button.Changed() {
				if p.OnBeforeValueChange == nil {
					next = toggleGroupSelection(*selected, item.Value, pressed, p.Multiple)
				}
				*selected = next
				changed = true
			}
			controls, items = append(controls, button), append(items, item)
		}
	})
	if gap == 0 {
		joinToggleButtons(controls, p.Vertical, p.Outline, direction, tokens.Radius*style.joinedRadius, style.joinedPadding)
	}
	// Use one accepted selection for every item, including items built
	// before the native activation was handled.
	selection := slices.Clone(*selected)
	for i, button := range controls {
		item := items[i]
		pressed := slices.Contains(selection, item.Value)
		styleTogglePressed(button, tokens.Muted, pressed)
		var props ToggleProps
		if p.ItemContent != nil {
			props.Content = func(child *ui.Context) { p.ItemContent(child, item, pressed) }
		}
		buildToggleContent(c, button, optionLabel(item), props, style)
		ButtonGroupItem(c, button)
		if p.ItemStyle != nil {
			p.ItemStyle(button, item, pressed)
		}
	}
	if changed {
		root.SetChanged()
		c.Invalidate()
		if p.OnValueChange != nil {
			p.OnValueChange(selection)
		}
	}
	return root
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
func choiceStopsLoop(event ui.InputEvent, index int, items []Option, axis ui.Orientation, direction ui.Direction) bool {
	if event.Kind != ui.InputKeyDown || event.Mods != 0 {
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
func joinToggleButtons(buttons []ui.Element, vertical, outline bool, direction ui.Direction, radius, padding float32) {
	for i, button := range buttons {
		first, last := i == 0, i == len(buttons)-1
		corners := [4]float32{}
		if vertical {
			if first {
				corners[0], corners[1] = radius, radius
			}
			if last {
				corners[2], corners[3] = radius, radius
			}
			if outline && !first {
				button.BorderWidth(0, 1, 1, 1)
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
			if outline && i > 0 {
				if direction == ui.RightToLeft {
					button.BorderWidth(1, 0, 1, 1)
				} else {
					button.BorderWidth(1, 1, 1, 0)
				}
			}
		}
		button.Radius(corners[0], corners[1], corners[2], corners[3]).PaddingX(padding)
	}
}
