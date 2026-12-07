package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"strconv"
)

// Keycaps are inert visuals. Only values and counters survive the current
// build; native editors and tooltip child Contexts are never retained here.
type kbdCompositionPreviewState struct {
	sourceRecipePicker
	action, tooltipError *ui.Signal[string]
	drafts               map[string]*ui.Signal[string]
	changes              map[string]int
	accepted             int
	previewMount         uint64
}

var kbdCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Modifier rows (docs)"},
	{Value: "group", Label: "Inline shortcut group"},
	{Value: "button", Label: "Accept button"},
	{Value: "tooltip", Label: "Save and Print tooltips"},
	{Value: "input-group", Label: "Search input group"},
	{Value: "rtl", Label: "RTL modifier rows"},
	{Value: "usage", Label: "Guide: Control key"},
	{Value: "usage-group", Label: "Guide: Control and B"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-modifiers", Label: "Create: Modifier Keys"},
	{Value: "create-group", Label: "Create: KbdGroup"},
	{Value: "create-arrows", Label: "Create: Arrow Keys"},
	{Value: "create-icons", Label: "Create: With Icons"},
	{Value: "create-icon-text", Label: "Create: With Icons and Text"},
	{Value: "create-input", Label: "Create: InputGroup"},
	{Value: "create-tooltip", Label: "Create: Tooltip"},
	{Value: "create-samp", Label: "Create: With samp"},
}

func (p *kbdCompositionPreviewState) draft(recipe string) *ui.Signal[string] {
	if value := p.drafts[recipe]; value != nil {
		return value
	}
	value := ui.NewSignal("")
	p.drafts[recipe] = value
	return value
}

func (p *kbdCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts, p.changes = map[string]*ui.Signal[string]{}, map[string]int{}
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Kbd compositions")}, display.CardSlots{
		Title: tr("Kbd compositions"), Description: tr("Source keycaps, inert shortcut notation and real button, input and tooltip compositions."),
		Content: func() {
			errorText := signalField(&p.tooltipError)
			p.sourceRecipePicker.content(h, native, "source-kbd", "Kbd configuration", "Kbd language", kbdCompositionRecipes, func() {
				mode := func() bool {
					if p.nativeSource != nil {
						return p.nativeSource()
					}
					return native
				}
				ui.Watch(mode, func(_, _ bool) { errorText.Set("") })
				ui.DynamicOn(mode, func(native bool) {
					p.previewMount++
					p.draw(h, native)
				})
			})
			recipeStatus(signalField(&p.action).Get, ui.RoleStatus, s.FontSize(13))
			ui.Show(func() bool { return signalField(&p.tooltipError).Get() != "" }, func() {
				ui.Text(p.tooltipError).Role(ui.RoleAlert)
			})
		},
	})
}

func kbdSourceGroup(keys ...string) ui.Element {
	return display.KbdGroup(func() {
		for _, key := range keys {
			display.Kbd(key)
		}
	}).Style(s.AlignSelf(s.Center))
}

func (p *kbdCompositionPreviewState) tooltip(h *desktop.Host, native bool, anchor ui.Element, key, text string, keys []string, create bool) {
	description := text
	for _, key := range keys {
		description += " " + key
	}
	key += "-" + strconv.FormatUint(p.previewMount, 10)
	props := desktop.TooltipProps{Description: tr(description), Gap: 4, MaxWidth: 240}
	// Only copied text/keys and presentation values enter the SDK-owned child
	// provider. The child builds using its own current Context.
	content := func() {
		gap := float32(4)
		if create {
			gap = 8
		}
		row := ui.Row().Style(s.Gap(gap), s.Align(s.Center))
		if create && !native {
			row.Style(s.MarginEnd(-6))
		}
		row.Children(func() {
			ui.Text(tr(text)).Style(s.SingleLine(true))
			display.KbdGroup(func() {
				for _, key := range keys {
					display.KbdWith(key, display.KbdProps{InTooltip: !native})
				}
			})
		})
	}
	var err error
	if native {
		err = desktop.NativeTooltipWith(h, key, anchor, props, content)
	} else {
		err = desktop.TooltipWith(h, key, anchor, props, content)
	}
	if err != nil {
		c, mount := ui.Current(), p.previewMount
		c.Post(func() {
			if p.previewMount == mount {
				signalField(&p.tooltipError).Set(err.Error())
			}
		})
	}
}

func (p *kbdCompositionPreviewState) draw(h *desktop.Host, native bool) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(560), s.Align(s.Center), s.Gap(16)).Children(func() {
		recipe := p.recipe.Peek()
		switch recipe {
		case "demo", "rtl":
			kbdSourceGroup("⌘", "⇧", "⌥", "⌃")
			display.KbdGroup(func() { display.Kbd("Ctrl"); ui.Text("+"); display.Kbd("B") }).Style(s.AlignSelf(s.Center))
		case "group":
			ui.Row().Style(s.Wrap(true), s.Gap(4), s.Align(s.Center), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground)).Children(func() {
				ui.Text(tr("Use"))
				kbdSourceGroup("Ctrl + B", "Ctrl + K")
				ui.Text(tr("to open the command palette"))
			})
		case "usage":
			display.Kbd("Ctrl").Style(s.AlignSelf(s.Center))
		case "usage-group":
			kbdSourceGroup("Ctrl", "B")
		case "button":
			button := control.Button("", control.ButtonProps{Label: tr("Accept"), Variant: control.Outline}).Style(s.PaddingEnd(8))
			button.Children(func() { ui.Text(tr("Accept")); display.Kbd("⏎").Style(s.X(2), s.Y(0)) })
			button.OnClick(func() {
				p.accepted++
				signalField(&p.action).Set("Local Kbd action: Accept")
			})
		case "tooltip":
			control.ButtonGroup(func() {
				save := control.Button(tr("Save"), control.ButtonProps{Variant: control.Outline})
				p.tooltip(h, native, save, "source-kbd-save", "Save Changes", []string{"S"}, false)
				print := control.Button(tr("Print"), control.ButtonProps{Variant: control.Outline})
				p.tooltip(h, native, print, "source-kbd-print", "Print Document", []string{"Ctrl", "P"}, false)
			})
		case "input-group", "create-input":
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(320), s.Gap(24)).Children(func() {
				props := control.InputGroupProps{Label: tr("Kbd source input")}
				placeholder := ""
				if recipe == "input-group" {
					placeholder = "Search..."
					props.InlineStart = func() { ui.Icon(outlined.Search()).Style(s.Width(16), s.Height(16)).AccessHidden(true) }
					props.InlineEnd = func() { display.Kbd("⌘"); display.Kbd("K") }
				} else {
					props.InlineStart = func() { display.Kbd("Space") }
				}
				control.InputGroup(props, func() ui.Element {
					return control.Input(p.draft(recipe), control.InputProps{Label: tr("Kbd source input"), Placeholder: tr(placeholder), OnChange: func(string) { p.changes[recipe]++ }})
				})
			})
		case "create-basic":
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				for _, key := range []string{"Ctrl", "⌘K", "Ctrl + B"} {
					display.Kbd(key)
				}
			})
		case "create-modifiers":
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() { display.Kbd("⌘"); display.Kbd("C") })
		case "create-group":
			kbdSourceGroup("Ctrl", "Shift", "P")
		case "create-arrows":
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				for _, key := range []string{"↑", "↓", "←", "→"} {
					display.Kbd(key)
				}
			})
		case "create-icons":
			display.KbdGroup(func() {
				display.KbdWith("", display.KbdProps{Label: tr("Dashed circle"), Icon: outlined.MotionPhotosOn()})
				display.KbdWith("", display.KbdProps{Label: tr("Arrow left"), Icon: outlined.ArrowBack()})
				display.KbdWith("", display.KbdProps{Label: tr("Arrow right"), Icon: outlined.ArrowForward()})
			}).Style(s.AlignSelf(s.Center))
		case "create-icon-text":
			display.KbdGroup(func() {
				display.KbdWith("Left", display.KbdProps{Icon: outlined.ArrowBack()})
				display.KbdWith("Voice Enabled", display.KbdProps{Icon: outlined.MotionPhotosOn()})
			}).Style(s.AlignSelf(s.Center))
		case "create-tooltip":
			button := control.Button("", control.ButtonProps{Label: tr("Save changes"), Variant: control.Outline, Size: control.IconSmall, Icon: outlined.Save()})
			p.tooltip(h, native, button, "source-kbd-create-save", "Save Changes", []string{"S"}, true)
		case "create-samp":
			display.KbdWith("", display.KbdProps{Label: tr("File"), Content: func() { ui.Text(tr("File")).Style(s.Font("monospace"), s.SingleLine(true)) }}).Style(s.AlignSelf(s.Center))
		}
	})
}
