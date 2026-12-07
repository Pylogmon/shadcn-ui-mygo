package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

type toggleCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*ui.Signal[bool]
}

var toggleCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Bookmark (docs)"},
	{Value: "usage", Label: "Toggle usage (docs)"},
	{Value: "outline", Label: "Outline (docs)"},
	{Value: "text", Label: "With text (docs)"},
	{Value: "sizes", Label: "Sizes (docs)"},
	{Value: "disabled", Label: "Disabled (docs)"},
	{Value: "rtl", Label: "Translated Bookmark"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-outline", Label: "Create: Outline"},
	{Value: "create-sizes", Label: "Create: Sizes"},
	{Value: "create-button-text", Label: "Create: With Button Text"},
	{Value: "create-button-icon", Label: "Create: With Button Icon"},
	{Value: "create-button-icon-text", Label: "Create: With Button Icon + Text"},
	{Value: "create-disabled", Label: "Create: Disabled"},
	{Value: "create-icon", Label: "Create: With Icon"},
}

func (p *toggleCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-toggle", "Toggle compositions", "Toggle configuration", "Toggle language", toggleCompositionRecipes, p.draw)
}

func (p *toggleCompositionPreviewState) value(name string, initial bool) *ui.Signal[bool] {
	if p.values == nil {
		p.values = make(map[string]*ui.Signal[bool])
	}
	key := signalField(&p.recipe).Get() + ":" + name
	if p.values[key] == nil {
		p.values[key] = ui.NewSignal(initial)
	}
	return p.values[key]
}

func (p *toggleCompositionPreviewState) toggle(name, text string, initial bool, props control.ToggleProps) {

	props.Label = name
	control.Toggle(p.value(name, initial), text, props).Key(name)
}

func (p *toggleCompositionPreviewState) bookmark(name, text string, size control.Size, outline, initial bool) {

	value := p.value(name, initial)
	button := control.Toggle(value, text, control.ToggleProps{
		Label: name, Size: size, Outline: outline,
		Content: func() {
			ui.Icon(func() *ui.SVG { return outlined.Bookmark(toggleIconFill(value.Get())) }).Style(s.Width(16), s.Height(16))
			if text != "" {
				ui.Text(text).Style(s.SingleLine(true))
			}
		},
	}).Key(name)
	if text != "" {
		padding := float32(8)
		if size == control.Small {
			padding = 6
		}
		button.Style(s.PaddingStart(padding))
	}
}

func toggleIconFill(pressed bool) material.Fill {
	if pressed {
		return material.Filled
	}
	return material.Unfilled
}

func (p *toggleCompositionPreviewState) draw() {
	icons := []*ui.SVG{outlined.FormatBold(), outlined.FormatItalic(), outlined.FormatUnderlined()}
	sizes := []control.Size{control.Small, control.DefaultSize, control.Large}
	if signalField(&p.recipe).Get() == "create-button-text" || signalField(&p.recipe).Get() == "create-button-icon" || signalField(&p.recipe).Get() == "create-button-icon-text" {
		p.buttonPairs(sizes, icons)
		return
	}
	ui.Row().Style(s.Gap(8), s.AlignSelf(s.Center), s.Align(s.Center), s.Wrap(true)).Children(func() {
		switch signalField(&p.recipe).Get() {
		case "demo", "rtl":
			text := "Bookmark"
			if signalField(&p.recipe).Get() == "rtl" {
				switch signalField(&p.language).Get() {
				case "ar":
					text = "إشارة مرجعية"
				case "he":
					text = "סימנייה"
				}
			}
			p.bookmark("Toggle bookmark", text, control.Small, true, false)
		case "usage":
			p.toggle("Toggle", "Toggle", false, control.ToggleProps{})
		case "outline", "create-outline":
			p.toggle("Toggle italic", "Italic", false, control.ToggleProps{Icon: icons[1], Outline: true})
			p.toggle("Toggle bold", "Bold", false, control.ToggleProps{Icon: icons[0], Outline: true})
		case "text":
			p.toggle("Toggle italic", "Italic", false, control.ToggleProps{Icon: icons[1]})
		case "sizes", "create-sizes":
			for i, label := range []string{"Small", "Default", "Large"} {
				p.toggle([]string{"Toggle small", "Toggle default", "Toggle large"}[i], label, false, control.ToggleProps{Size: sizes[i], Outline: true})
			}
		case "disabled", "create-disabled":
			p.toggle("Toggle disabled", "Disabled", false, control.ToggleProps{Disabled: true})
			p.toggle("Toggle disabled outline", "Disabled", false, control.ToggleProps{Disabled: true, Outline: true})
		case "create-basic":
			for i, name := range []string{"Toggle bold", "Toggle italic", "Toggle underline"} {
				p.toggle(name, "", i == 0, control.ToggleProps{Icon: icons[i]})
			}
		case "create-icon":
			p.bookmark("Toggle bookmark", "", control.DefaultSize, false, true)
			p.bookmark("Toggle bookmark outline", "Bookmark", control.DefaultSize, true, false)
		}
	})
}

func (p *toggleCompositionPreviewState) buttonPairs(sizes []control.Size, icons []*ui.SVG) {
	ui.Column().Style(s.Gap(16), s.AlignSelf(s.Center)).Children(func() {
		iconOnly := signalField(&p.recipe).Get() == "create-button-icon"
		for i, size := range sizes {
			name := []string{"Toggle sm", "Toggle default", "Toggle lg"}[i]
			buttonText, toggleText := "Button", "Toggle"
			button := control.ButtonProps{Size: size, Variant: control.Outline}
			toggle := control.ToggleProps{Size: size, Outline: true}
			if signalField(&p.recipe).Get() != "create-button-text" {
				name += " icon"
				button.Icon, toggle.Icon = icons[i], icons[i]
				if iconOnly {
					buttonText, toggleText = "", ""
					button.Size = []control.Size{control.IconSmall, control.Icon, control.IconLarge}[i]
					button.Label = []string{"Bold button", "Italic button", "Underline button"}[i]
				} else {
					name += " text"
				}
			}
			ui.Row().Key(size).Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				control.Button(buttonText, button)
				p.toggle(name, toggleText, false, toggle)
			})
		}
	})
}
