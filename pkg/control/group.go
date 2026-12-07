package control

import (
	"sync"

	mygostyle "github.com/egoist/mygo/style"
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
	element       ui.Element
	kind          groupItemKind
	invalid       bool
	outlineSource func() bool
	invalidSource func() bool
	focused       func() bool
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

var buttonGroups sync.Map // map[*ui.Context]*groupStack

// groupScope reads the stack while a group's children are being built.
func groupScope() *groupStack {
	if stack, ok := buttonGroups.Load(ui.Current()); ok {
		return stack.(*groupStack)
	}
	return &groupStack{}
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
func ButtonGroup(content func(), props ...ButtonGroupProps) ui.Element {
	c := ui.Current()
	p := ButtonGroupProps{}
	if len(props) > 0 {
		p = props[0]
	}
	root := ui.Row().Style(mygostyle.Align(mygostyle.Stretch), mygostyle.Gap(max(0, p.Gap))).Role(ui.RoleGroup).Label(p.Label).Disabled(p.Disabled)
	orientation := ui.Horizontal
	if p.Vertical {
		root.Style(mygostyle.Direction(mygostyle.Vertical))
		orientation = ui.Vertical
	}
	root.FocusGroup(orientation).Orientation(orientation)
	value, nestedScope := buttonGroups.LoadOrStore(c, &groupStack{})
	stack := value.(*groupStack)
	if !nestedScope {
		defer buttonGroups.Delete(c)
	}
	if parent := stack.current(); parent != nil {
		parent.items = append(parent.items, groupItem{element: root, kind: groupNested})
	}
	current := &groupBuild{props: p}
	stack.active = append(stack.active, current)
	defer func() { last := len(stack.active) - 1; stack.active[last] = nil; stack.active = stack.active[:last] }()
	root.Children(content)
	nested := false
	for _, item := range current.items {
		nested = nested || item.kind == groupNested
	}
	outline := func() bool {
		for _, item := range current.items {
			if item.outlineSource != nil && item.outlineSource() {
				return true
			}
		}
		return false
	}
	tokens := theme.TokensReader()
	for _, item := range current.items {
		styleGroupItem(item, tokens, outline)
	}
	if p.Gap > 0 || nested {
		if p.Gap == 0 {
			root.Style(mygostyle.Gap(8))
		}
		return root
	}
	for i, item := range current.items {
		e := item.element
		if item.kind == groupSeparator {
			continue
		}
		first, last := i == 0, i == len(current.items)-1
		if p.Vertical {
			if i > 0 && current.items[i-1].kind != groupSeparator {
				e.Style(mygostyle.Margin(-1, 0, 0, 0))
			}
		} else {
			if i > 0 && current.items[i-1].kind != groupSeparator {
				e.Style(mygostyle.MarginStart(-1))
			}
		}
		e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			radius := t.Radius * buttonStyleProfiles[t.EffectiveButtonStyle()].groupRadius
			r := [4]float32{}
			if p.Vertical {
				if first {
					r[0], r[1] = radius, radius
				}
				if last {
					r[2], r[3] = radius, radius
				}
			} else {
				left, right := first, last
				if c.Direction() == ui.RightToLeft {
					left, right = right, left
				}
				if left {
					r[0], r[3] = radius, radius
				}
				if right {
					r[1], r[2] = radius, radius
				}
			}
			return mygostyle.Radius(r[0], r[1], r[2], r[3])
		}), mygostyle.When(e.FocusWithin, mygostyle.ZIndex(1)))
	}
	return root
}

// ButtonGroupItem registers a custom group child. Buttons register themselves.
// A repeated registration of the same element is harmless.
func ButtonGroupItem(e ui.Element) ui.Element {
	return registerButtonGroupItem(e, groupItem{})
}

// ButtonGroupSelectItem joins a styled native Select trigger, including the
// outline shared by a Select and its adjacent buttons in some presets.
func ButtonGroupSelectItem(e ui.Element, invalid bool) ui.Element {
	return registerButtonGroupItem(e, groupItem{kind: groupSelect, focused: e.FocusVisible, invalid: invalid})
}

func registerButtonGroupItem(e ui.Element, item groupItem) ui.Element {
	g := groupScope().current()
	if g == nil {
		return e
	}
	if item.kind == groupInput && !g.props.Vertical {
		e.Style(mygostyle.Grow(1))
	}
	for i, existing := range g.items {
		if existing.element == e {
			if item.kind == groupPlain {
				if item.outlineSource != nil {
					g.items[i].outlineSource = item.outlineSource
				}
			} else {
				item.element = e
				if item.outlineSource == nil {
					item.outlineSource = existing.outlineSource
				}
				g.items[i] = item
			}
			return e
		}
	}
	item.element = e
	g.items = append(g.items, item)
	return e
}

func styleGroupItem(item groupItem, tokens func() *theme.Tokens, hasOutline func() bool) {
	switch item.kind {
	case groupPlain, groupNested, groupSeparator:
		return
	}
	item.element.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		t := tokens()
		style, outline := t.Style.Normalized(), hasOutline()
		var attrs []mygostyle.Attr
		if item.kind == groupCaption && outline && t.EffectiveButtonStyle() == theme.ButtonSera {
			attrs = append(attrs, mygostyle.Padding(0, 10), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border))
		}
		if style == theme.StyleSera {
			switch item.kind {
			case groupInput:
				attrs = append(attrs, mygostyle.Padding(0, 16, 0, 16))
			case groupSelect, groupComboboxTrigger, groupInputBox:
				if outline {
					attrs = append(attrs, mygostyle.Padding(0, 10))
				}
			}
		}
		if outline && (style == theme.StyleLuma || style == theme.StyleRhea || style == theme.StyleSera) {
			switch item.kind {
			case groupInput, groupInputBox, groupSelect:
				border := t.Border
				if item.invalid || item.invalidSource != nil && item.invalidSource() {
					border = t.Destructive
				} else if !t.DisableFocusRings && item.focused != nil && item.focused() {
					border = t.Ring
				}
				attrs = append(attrs, mygostyle.BorderWidth(1), mygostyle.BorderColor(border))
			}
		}
		return mygostyle.Of(attrs...)
	}))
}

func ButtonGroupSeparator() ui.Element {
	g := groupScope().current()
	tokens := theme.TokensReader()
	e := ui.Box().Style(mygostyle.Background(func() mygostyle.Color { return tokens().Input }), mygostyle.NoShrink(true), mygostyle.AlignSelf(mygostyle.Stretch)).AccessHidden(true)
	if g != nil && g.props.Vertical {
		e.Style(mygostyle.Height(1), mygostyle.Margin(0, 1))
	} else {
		e.Style(mygostyle.Width(1), mygostyle.Margin(1, 0))
	}
	if g != nil {
		g.items = append(g.items, groupItem{element: e, kind: groupSeparator})
	}
	return e
}

// ButtonGroupText adds a styled text segment such as a label or a unit.
func ButtonGroupText(text string) ui.Element {
	return ButtonGroupTextWith(ButtonGroupTextProps{Text: text})
}

type ButtonGroupTextProps struct {
	Text, Label string
	Icon        *ui.SVG
}

// ButtonGroupTextWith adds a text or icon-and-text segment to a joined group.
// Label names the segment for accessibility and relations such as LabelledBy.
func ButtonGroupTextWith(p ButtonGroupTextProps) ui.Element {
	c := ui.Current()
	tokens := theme.TokensReader()
	fontSize := theme.ControlFontSizeReader()
	label := p.Label
	if label == "" {
		label = p.Text
	}
	e := ui.Row().Role(ui.RoleText).Label(label).Style(mygostyle.NoShrink(true), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center),
		mygostyle.Dynamic(func() mygostyle.Attr {
			t := tokens()
			selected := t.EffectiveButtonStyle()
			profile := buttonStyleProfiles[selected]
			size := profile.sizes[DefaultSize]
			look := mygostyle.Of(mygostyle.Radius(t.Radius*profile.groupRadius), mygostyle.TextColor(t.Foreground),
				mygostyle.FontSize(fontSize(size.font, 0)), mygostyle.LineHeight(size.lineHeight))
			if selected == theme.ButtonSera {
				return mygostyle.Of(look, mygostyle.FontWeight(600), mygostyle.Padding(1, 11, 0, 11),
					mygostyle.BorderColor(t.Input), mygostyle.Background(mygostyle.Transparent), mygostyle.BorderWidth(0, 0, 1, 0))
			}
			look = mygostyle.Of(look, mygostyle.FontWeight(500), mygostyle.Padding(0, 10),
				mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Background(t.Muted))
			if selected == theme.ButtonVega {
				look = mygostyle.Of(look, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 2, Color: mygostyle.RGB(0, 0, 0).Alpha(.05)}))
			}
			return look
		}))
	e.Children(func() {
		isSera := func() bool { return tokens().EffectiveButtonStyle() == theme.ButtonSera }
		if p.Icon != nil {
			size := func() float32 {
				if isSera() {
					return 14
				}
				return 16
			}
			ui.Icon(p.Icon).Style(mygostyle.Width(size), mygostyle.Height(size)).IgnoreInput(true).AccessHidden(true)
		}
		if p.Text != "" {
			ui.Text(func() string {
				if isSera() {
					return cases.Upper(language.Make(c.Locale())).String(p.Text)
				}
				return p.Text
			}).Style(mygostyle.SingleLine(true)).AccessHidden(true)
		}
	})
	return registerButtonGroupItem(e, groupItem{kind: groupCaption})
}
