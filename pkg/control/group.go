package control

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type ButtonGroupProps struct {
	Label              string
	Vertical, Disabled bool
	// Gap separates nested or independent groups. Zero joins their borders.
	Gap float32
}
type groupItem struct {
	element                   ui.Element
	kind                      groupItemKind
	outline, focused, invalid bool
}

type groupItemKind uint8

const (
	groupPlain groupItemKind = iota
	groupCaption
	groupInput
	groupInputBox
	groupSelect
	groupComboboxTrigger
	groupSeparator
	groupNested
)

type groupBuild struct {
	props ButtonGroupProps
	items []groupItem
}
type groupStack struct{ active []*groupBuild }

// groupScope is owned by this window's root, never by package-global state.
// The stack is present only while synchronous Children callbacks are building.
func groupScope(c *ui.Context) *groupStack {
	return ui.Local(c.Root(), "shadcn.control.button-groups", func() groupStack { return groupStack{} })
}

func (s *groupStack) current() *groupBuild {
	if len(s.active) == 0 {
		return nil
	}
	return s.active[len(s.active)-1]
}

// ButtonGroup joins its buttons and fields into one shape, preserving native
// focus and activation. Nested groups are separated with an 8-DIP gap. Use
// ButtonGroupItem to join a custom native child to the same shape.
func ButtonGroup(c *ui.Context, content func(), props ...ButtonGroupProps) ui.Element {
	p := ButtonGroupProps{}
	if len(props) > 0 {
		p = props[0]
	}
	root := ui.Row(c).AlignItems(ui.Stretch).Gap(max(0, p.Gap)).Role(ui.RoleGroup).Label(p.Label).Disabled(p.Disabled)
	orientation := ui.Horizontal
	if p.Vertical {
		root.Column()
		orientation = ui.Vertical
	}
	root.FocusGroup(orientation).Orientation(orientation)
	stack := groupScope(c)
	if parent := stack.current(); parent != nil {
		parent.items = append(parent.items, groupItem{element: root, kind: groupNested})
	}
	current := &groupBuild{props: p}
	stack.active = append(stack.active, current)
	defer func() { last := len(stack.active) - 1; stack.active[last] = nil; stack.active = stack.active[:last] }()
	root.Children(content)
	nested, outline := false, false
	for _, item := range current.items {
		nested = nested || item.kind == groupNested
		outline = outline || item.outline
	}
	tokens := theme.TokensOf(c)
	for _, item := range current.items {
		styleGroupItem(item, tokens, outline)
	}
	if p.Gap > 0 || nested {
		if p.Gap == 0 {
			root.Gap(8)
		}
		return root
	}
	radius := tokens.Radius * buttonStyleProfiles[tokens.EffectiveButtonStyle()].groupRadius
	for i, item := range current.items {
		e := item.element
		if item.kind == groupSeparator {
			continue
		}
		r := [4]float32{}
		if p.Vertical {
			if i == 0 {
				r[0], r[1] = radius, radius
			}
			if i == len(current.items)-1 {
				r[2], r[3] = radius, radius
			}
			if i > 0 && current.items[i-1].kind != groupSeparator {
				e.Margin(-1, 0, 0, 0)
			}
		} else {
			first, last := i == 0, i == len(current.items)-1
			if c.Direction() == ui.RightToLeft {
				first, last = last, first
			}
			if first {
				r[0], r[3] = radius, radius
			}
			if last {
				r[1], r[2] = radius, radius
			}
			if i > 0 && current.items[i-1].kind != groupSeparator {
				e.MarginStart(-1)
			}
		}
		e.Radius(r[0], r[1], r[2], r[3])
		if e.FocusWithin() {
			e.ZIndex(1)
		}
	}
	return root
}

// ButtonGroupItem registers a custom group child. Buttons register themselves.
// A repeated registration of the same element is harmless.
func ButtonGroupItem(c *ui.Context, e ui.Element) ui.Element {
	return registerButtonGroupItem(c, e, groupItem{})
}

// ButtonGroupSelectItem joins a styled native Select trigger, including the
// outline shared by a Select and its adjacent buttons in some presets.
func ButtonGroupSelectItem(c *ui.Context, e ui.Element, invalid bool) ui.Element {
	return registerButtonGroupItem(c, e, groupItem{kind: groupSelect, focused: e.FocusVisible(), invalid: invalid})
}

func registerButtonGroupItem(c *ui.Context, e ui.Element, item groupItem) ui.Element {
	g := groupScope(c).current()
	if g == nil {
		return e
	}
	if item.kind == groupInput && !g.props.Vertical {
		e.Grow(1)
	}
	for i, existing := range g.items {
		if existing.element == e {
			if item.kind == groupPlain {
				g.items[i].outline = existing.outline || item.outline
			} else {
				item.element, item.outline = e, existing.outline || item.outline
				g.items[i] = item
			}
			return e
		}
	}
	item.element = e
	g.items = append(g.items, item)
	return e
}

func styleGroupItem(item groupItem, tokens *theme.Tokens, outline bool) {
	style, e := tokens.Style.Normalized(), item.element
	if item.kind == groupCaption && outline && tokens.EffectiveButtonStyle() == theme.ButtonSera {
		e.Padding(0, 10).Border(1, tokens.Border)
	}
	if style == theme.StyleSera {
		switch item.kind {
		case groupInput:
			e.PaddingX(16)
		case groupSelect, groupComboboxTrigger, groupInputBox:
			if outline {
				e.PaddingX(10)
			}
		}
	}
	if !outline || (style != theme.StyleLuma && style != theme.StyleRhea && style != theme.StyleSera) {
		return
	}
	switch item.kind {
	case groupInput, groupInputBox, groupSelect:
		e.BorderWidth(1)
		if item.invalid {
			return
		}
		border := tokens.Border
		if item.focused {
			border = tokens.Ring
		}
		e.BorderColor(border)
	}
}

func ButtonGroupSeparator(c *ui.Context) ui.Element {
	g := groupScope(c).current()
	e := ui.Box(c).Background(theme.TokensOf(c).Input).Shrink(0).AlignSelf(ui.Stretch).AccessHidden(true)
	if g != nil && g.props.Vertical {
		e.Height(1).Margin(0, 1)
	} else {
		e.Width(1).Margin(1, 0)
	}
	if g != nil {
		g.items = append(g.items, groupItem{element: e, kind: groupSeparator})
	}
	return e
}

// ButtonGroupText adds a styled text segment such as a label or a unit.
func ButtonGroupText(c *ui.Context, text string) ui.Element {
	return ButtonGroupTextWith(c, ButtonGroupTextProps{Text: text})
}

type ButtonGroupTextProps struct {
	Text, Label string
	Icon        *ui.SVG
}

// ButtonGroupTextWith adds a text or icon-and-text segment to a joined group.
// Label names the segment for accessibility and relations such as LabelledBy.
func ButtonGroupTextWith(c *ui.Context, p ButtonGroupTextProps) ui.Element {
	t := theme.TokensOf(c)
	style := t.EffectiveButtonStyle()
	profile := buttonStyleProfiles[style]
	font, line := profile.sizes[DefaultSize].font, profile.sizes[DefaultSize].lineHeight
	weight, iconSize := 500, float32(16)
	text, label := p.Text, p.Label
	e := ui.Row(c).Shrink(0).PaddingX(10).Gap(8).AlignItems(ui.Center).Radius(t.Radius*profile.groupRadius).
		Border(1, t.Border).Background(t.Muted).TextColor(t.Foreground)
	if style == theme.ButtonVega {
		e.Shadow(0, 1, 2, 0, ui.RGB(0, 0, 0).Alpha(.05))
	}
	if style == theme.ButtonSera {
		text = cases.Upper(language.Make(c.Locale())).String(text)
		if label == "" {
			label = p.Text
		}
		weight, iconSize = 600, 14
		e.Padding(1, 11, 0, 11).BorderWidth(0, 0, 1, 0).BorderColor(t.Input).Background(ui.Transparent)
	}
	if label != "" {
		e.Role(ui.RoleText).Label(label)
	}
	e.FontSize(theme.ControlFontSize(c, font, 0)).LineHeight(line).FontWeight(weight).Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(iconSize, iconSize).IgnoreInput(true).AccessHidden(true)
		}
		if text != "" {
			ui.Text(c, text).SingleLine().AccessHidden(label != "")
		}
	})
	return registerButtonGroupItem(c, e, groupItem{kind: groupCaption})
}
