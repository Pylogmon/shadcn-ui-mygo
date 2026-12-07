package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/linkevent"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// This model holds application values only. Native targets, visual elements and
// router view callbacks are built with the current Context, never retained here.
type buttonCompositionPreviewState struct {
	sourceRecipePicker
	actions map[string]*ui.Signal[string]
	counts  map[string]int
}

var buttonCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Demo"},
	{Value: "size", Label: "Sizes"},
	{Value: "default", Label: "Default"},
	{Value: "outline", Label: "Outline"},
	{Value: "secondary", Label: "Secondary"},
	{Value: "ghost", Label: "Ghost"},
	{Value: "destructive", Label: "Destructive"},
	{Value: "link", Label: "Link variant"},
	{Value: "with-icon", Label: "With Icon"},
	{Value: "icon", Label: "Icon"},
	{Value: "rounded", Label: "Rounded"},
	{Value: "spinner", Label: "Loading"},
	{Value: "render", Label: "Render as Link"},
	{Value: "rtl", Label: "Translated buttons"},
	{Value: "create-variants", Label: "Create: Variants & Sizes"},
	{Value: "create-icon-right", Label: "Create: Icon Right"},
	{Value: "create-icon-left", Label: "Create: Icon Left"},
	{Value: "create-icon-only", Label: "Create: Icon Only"},
	{Value: "create-invalid", Label: "Create: Invalid States"},
	{Value: "create-examples", Label: "Create: Examples"},
}

type buttonCompositionSpec struct {
	text, label                                       string
	variant                                           control.Variant
	color                                             *style.Color
	size                                              control.Size
	icon                                              *ui.SVG
	end, spin, disabled, invalid, round, mirror, link bool
	// DOM order and data-icon need not agree in the original examples.
	inlineStart, unmarked, underlined bool
}

func (p *buttonCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.actions == nil {
		p.actions, p.counts = make(map[string]*ui.Signal[string]), make(map[string]int)
		for _, recipe := range buttonCompositionRecipes {
			p.actions[recipe.Value] = ui.NewSignal("")
		}
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Button compositions")}, display.CardSlots{
		Title: tr("Button compositions"), Description: tr("Source variants, sizes, icon positions and native button or link targets."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "button-source", "Button configuration", "Button language", buttonCompositionRecipes, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(p.draw)
			})
			window := ui.Current()
			label := func() string { return messages.Format(window.Locale(), p.action(), nil) }
			ui.Show(func() bool { return p.action() != "" }, func() {
				ui.Text(label).Role(ui.RoleStatus).Label(label).Style(style.FontSize(13))
			})
		},
	})
}

func buttonCompositionContent(s buttonCompositionSpec) {
	c := ui.Current()
	drawIcon := func() {
		if s.spin {
			indicator.Spinner(indicator.Props{Decorative: true})
			return
		}
		if s.icon == nil {
			return
		}
		size := float32(16)
		if s.size == control.ExtraSmall || s.size == control.IconExtraSmall {
			size = 12
		}
		e := ui.Icon(s.icon).Style(style.Width(size), style.Height(size), style.NoShrink(true)).IgnoreInput(true).AccessHidden(true)
		if s.mirror && c.Direction() == ui.RightToLeft {
			e.Style(style.Rotate(180))
		}
	}
	if !s.end {
		drawIcon()
	}
	if s.text != "" {
		text := ui.Text(tr(s.text)).Style(style.SingleLine(true)).AccessHidden(true)
		if s.underlined {
			text.Style(style.GroupHover(style.Underline(true), style.UnderlineOffset(4)))
		}
	}
	if s.end {
		drawIcon()
	}
}

func (p *buttonCompositionPreviewState) activate(label string, link bool) {
	kind := "action"
	if link {
		kind = "link"
	}
	recipe := p.recipe.Peek()
	p.actions[recipe].Set("Local button " + kind + ": " + label)
	p.counts[recipe]++
}

func (p *buttonCompositionPreviewState) action() string {
	if action := p.actions[p.recipe.Get()]; action != nil {
		return action.Get()
	}
	return ""
}

func (p *buttonCompositionPreviewState) button(key string, s buttonCompositionSpec) ui.Element {
	label := s.label
	if label == "" {
		label = s.text
	}
	props := control.ButtonProps{Variant: s.variant, Color: s.color, Size: s.size, Label: tr(label), Disabled: s.disabled, Invalid: s.invalid}
	if s.link {
		return p.link(s, props)
	}
	b := control.StyleButton(ui.ButtonBase().Key(key), "", props).Busy(s.spin)
	iconOnly := s.size == control.Icon || s.size == control.IconExtraSmall || s.size == control.IconSmall || s.size == control.IconLarge
	if (s.icon != nil || s.spin) && !iconOnly && !s.unmarked {
		padding := float32(8)
		if s.size == control.ExtraSmall || s.size == control.Small {
			padding = 6
		}
		if s.end && !s.inlineStart {
			b.Style(style.PaddingEnd(padding))
		} else {
			b.Style(style.PaddingStart(padding))
		}
	}
	s.underlined = s.variant == control.Link && !s.disabled
	b.Group()
	if s.round {
		b.Style(style.Radius(999))
	}
	if s.spin {
		b.Style(style.Cursor(style.CursorWait))
	}
	b.Children(func() { buttonCompositionContent(s) })
	b.OnClick(func() {
		p.activate(label, false)
	})
	return b
}

// MyGo Link is text-only. An actual native Link draws the styled target under
// an inert button face. A retained Router consumes the
// original href="#" as a same-page route, without opening an external browser.
func (p *buttonCompositionPreviewState) link(s buttonCompositionSpec, props control.ButtonProps) ui.Element {

	owner := ui.Box().Style(style.NoShrink(true))
	router := ui.NewRouter("/button-examples")
	owner.Children(func() {
		router.View(func(_ *ui.Route) {
			ui.Box().Style(style.AlignSelf(style.Start)).Children(func() {
				target := control.StyleButton(ui.Link("", "#").Key("target"), "", props).Key("target").Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).Label(tr(s.text))
				control.StyleButton(ui.Row().Key("face"), "", props).Key("face").Style(style.Background(style.Transparent), style.BorderWidth(0), style.BorderColor(style.Transparent), style.ZIndex(1)).IgnoreInput(true).AccessHidden(true).Disabled(true).DimDisabled(false).Children(func() { buttonCompositionContent(s) })
				linkevent.Observe(target, func() {
					p.activate(s.text, true)
				})
			})
		}).Style(style.Grow(0), style.AlignSelf(style.Start))
	})
	return owner
}

func (p *buttonCompositionPreviewState) row(key string, items ...buttonCompositionSpec) {
	ui.Row().Key(key).Style(style.Gap(8), style.Wrap(true), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
		for i, s := range items {
			p.button(key+":"+string(rune('a'+i)), s)
		}
	})
}

var buttonSourceSizes = []struct {
	size, icon control.Size
	label      string
}{
	{control.ExtraSmall, control.IconExtraSmall, "extra small"}, {control.Small, control.IconSmall, "small"},
	{control.DefaultSize, control.Icon, "default"}, {control.Large, control.IconLarge, "large"},
}
var buttonSourceVariants = []string{"Default", "Secondary", "Outline", "Ghost", "Destructive", "Link"}

func (p *buttonCompositionPreviewState) matrix(kind string) {
	for i, size := range buttonSourceSizes {
		var items []buttonCompositionSpec
		for v, text := range buttonSourceVariants {
			s := buttonCompositionSpec{text: text, label: text + " (" + size.label + ")", variant: control.Variant(v), size: size.size}
			if s.variant == control.Soft {
				s.color = &theme.TokensOf().Destructive
			}
			switch kind {
			case "create-icon-right":
				s.icon, s.end = outlined.ArrowForward(), true
				// This one source ArrowRight has no data-icon marker.
				s.unmarked = i == 1 && v == int(control.Outline)
			case "create-icon-left":
				s.icon = outlined.ArrowCircleLeft()
			case "create-icon-only":
				s.text, s.icon, s.size, s.label = "", outlined.ArrowForward(), size.icon, text+" arrow button ("+size.label+")"
			case "create-invalid":
				s.invalid = true
			}
			items = append(items, s)
		}
		p.row("matrix-"+string(rune('a'+i)), items...)
	}
}

func (p *buttonCompositionPreviewState) draw() {
	c := ui.Current()
	if strings.HasPrefix(signalField(&p.recipe).Get(), "create-") && signalField(&p.recipe).Get() != "create-examples" {
		p.matrix(signalField(&p.recipe).Get())
		return
	}
	switch signalField(&p.recipe).Get() {
	case "demo":
		p.row("demo", buttonCompositionSpec{text: "Button", variant: control.Outline}, buttonCompositionSpec{label: "Submit", variant: control.Outline, size: control.Icon, icon: outlined.ArrowUpward()})
	case "size":
		group := ui.Row().Style(style.Gap(32), style.Align(style.Start))
		if w := c.Size().Get().Width; w < 640 {
			group.Style(style.Direction(style.Vertical))
		}
		group.Children(func() {
			for i, size := range buttonSourceSizes {
				label := []string{"Extra Small", "Small", "Default", "Large"}[i]
				p.row("size-"+size.label, buttonCompositionSpec{text: label, variant: control.Outline, size: size.size}, buttonCompositionSpec{label: "Submit (" + size.label + ")", variant: control.Outline, size: size.icon, icon: outlined.ArrowOutward()})
			}
		})
	case "default":
		p.row("default", buttonCompositionSpec{text: "Button"})
	case "outline":
		p.row("outline", buttonCompositionSpec{text: "Outline", variant: control.Outline})
	case "secondary":
		p.row("secondary", buttonCompositionSpec{text: "Secondary", variant: control.Secondary})
	case "ghost":
		p.row("ghost", buttonCompositionSpec{text: "Ghost", variant: control.Ghost})
	case "destructive":
		p.row("destructive", buttonCompositionSpec{text: "Destructive", variant: control.Soft, color: &theme.TokensOf().Destructive})
	case "link":
		p.row("link", buttonCompositionSpec{text: "Link", variant: control.Link})
	case "with-icon":
		p.row("with-icon", buttonCompositionSpec{text: "New Branch", variant: control.Outline, icon: outlined.AccountTree()}, buttonCompositionSpec{text: "Fork", variant: control.Outline, icon: outlined.ForkRight(), end: true})
	case "icon":
		p.row("icon", buttonCompositionSpec{label: "Upload", variant: control.Outline, size: control.Icon, icon: outlined.ArrowCircleUp()})
	case "rounded":
		p.row("rounded", buttonCompositionSpec{text: "Get Started", round: true}, buttonCompositionSpec{label: "Submit rounded", variant: control.Outline, size: control.Icon, icon: outlined.ArrowUpward(), round: true})
	case "spinner":
		p.row("spinner", buttonCompositionSpec{text: "Generating", variant: control.Outline, spin: true, disabled: true}, buttonCompositionSpec{text: "Downloading", variant: control.Secondary, spin: true, end: true, inlineStart: true, disabled: true})
	case "render":
		p.row("render", buttonCompositionSpec{text: "Login", variant: control.Secondary, size: control.Small, link: true})
	case "rtl":
		button, submit, delete, loading := buttonCompositionWords(signalField(&p.language).Get())
		p.row("rtl", buttonCompositionSpec{text: button, variant: control.Outline}, buttonCompositionSpec{text: delete, variant: control.Soft, color: &theme.TokensOf().Destructive}, buttonCompositionSpec{text: submit, variant: control.Outline, icon: outlined.ArrowForward(), end: true, mirror: true}, buttonCompositionSpec{label: "Add", variant: control.Outline, size: control.Icon, icon: outlined.Add()}, buttonCompositionSpec{text: loading, variant: control.Secondary, spin: true, disabled: true})
	case "create-examples":
		ui.Row().Style(style.Gap(16), style.Wrap(true), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
			p.row("examples-save", buttonCompositionSpec{text: "Cancel", variant: control.Outline}, buttonCompositionSpec{text: "Submit", icon: outlined.ArrowForward(), end: true})
			p.row("examples-delete", buttonCompositionSpec{text: "Delete", variant: control.Soft, color: &theme.TokensOf().Destructive}, buttonCompositionSpec{label: "Continue", size: control.Icon, icon: outlined.ArrowForward()})
			p.button("examples-link", buttonCompositionSpec{text: "Link", link: true})
		})
	}
}

func buttonCompositionWords(language string) (button, submit, delete, loading string) {
	switch language {
	case "ar":
		return "زر", "إرسال", "حذف", "جاري التحميل"
	case "he":
		return "כפתור", "שלח", "מחק", "טוען"
	default:
		return "Button", "Submit", "Delete", "Loading"
	}
}
