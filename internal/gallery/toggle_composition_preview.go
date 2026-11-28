package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

type toggleCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*bool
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

func (p *toggleCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-toggle", "Toggle compositions", "Toggle configuration", "Toggle language", toggleCompositionRecipes, p.draw)
}

func (p *toggleCompositionPreviewState) value(name string, initial bool) *bool {
	if p.values == nil {
		p.values = make(map[string]*bool)
	}
	key := p.recipe + ":" + name
	if p.values[key] == nil {
		p.values[key] = new(bool)
		*p.values[key] = initial
	}
	return p.values[key]
}

func (p *toggleCompositionPreviewState) toggle(c *ui.Context, name, text string, initial bool, props control.ToggleProps) {
	props.Label = name
	control.Toggle(c.Key(name), p.value(name, initial), text, props)
}

func (p *toggleCompositionPreviewState) bookmark(c *ui.Context, name, text string, size control.Size, outline, initial bool) {
	value := p.value(name, initial)
	button := control.Toggle(c.Key(name), value, text, control.ToggleProps{
		Label: name, Size: size, Outline: outline,
		Content: func(child *ui.Context) {
			ui.Icon(child, outlined.Bookmark(toggleIconFill(*value))).Size(16, 16)
			if text != "" {
				ui.Text(child, text).SingleLine()
			}
		},
	})
	if text != "" {
		padding := float32(8)
		if size == control.Small {
			padding = 6
		}
		button.PaddingStart(padding)
	}
}

func toggleIconFill(pressed bool) material.Fill {
	if pressed {
		return material.Filled
	}
	return material.Unfilled
}

func (p *toggleCompositionPreviewState) draw(c *ui.Context) {
	icons := []*ui.SVG{outlined.FormatBold(), outlined.FormatItalic(), outlined.FormatUnderlined()}
	sizes := []control.Size{control.Small, control.DefaultSize, control.Large}
	if p.recipe == "create-button-text" || p.recipe == "create-button-icon" || p.recipe == "create-button-icon-text" {
		p.buttonPairs(c, sizes, icons)
		return
	}
	ui.Row(c).Gap(8).AlignSelf(ui.Center).AlignItems(ui.Center).Wrap().Children(func() {
		switch p.recipe {
		case "demo", "rtl":
			text := "Bookmark"
			if p.recipe == "rtl" {
				switch p.language {
				case "ar":
					text = "إشارة مرجعية"
				case "he":
					text = "סימנייה"
				}
			}
			p.bookmark(c, "Toggle bookmark", text, control.Small, true, false)
		case "usage":
			p.toggle(c, "Toggle", "Toggle", false, control.ToggleProps{})
		case "outline", "create-outline":
			p.toggle(c, "Toggle italic", "Italic", false, control.ToggleProps{Icon: icons[1], Outline: true})
			p.toggle(c, "Toggle bold", "Bold", false, control.ToggleProps{Icon: icons[0], Outline: true})
		case "text":
			p.toggle(c, "Toggle italic", "Italic", false, control.ToggleProps{Icon: icons[1]})
		case "sizes", "create-sizes":
			for i, label := range []string{"Small", "Default", "Large"} {
				p.toggle(c, []string{"Toggle small", "Toggle default", "Toggle large"}[i], label, false, control.ToggleProps{Size: sizes[i], Outline: true})
			}
		case "disabled", "create-disabled":
			p.toggle(c, "Toggle disabled", "Disabled", false, control.ToggleProps{Disabled: true})
			p.toggle(c, "Toggle disabled outline", "Disabled", false, control.ToggleProps{Disabled: true, Outline: true})
		case "create-basic":
			for i, name := range []string{"Toggle bold", "Toggle italic", "Toggle underline"} {
				p.toggle(c, name, "", i == 0, control.ToggleProps{Icon: icons[i]})
			}
		case "create-icon":
			p.bookmark(c, "Toggle bookmark", "", control.DefaultSize, false, true)
			p.bookmark(c, "Toggle bookmark outline", "Bookmark", control.DefaultSize, true, false)
		}
	})
}

func (p *toggleCompositionPreviewState) buttonPairs(c *ui.Context, sizes []control.Size, icons []*ui.SVG) {
	ui.Column(c).Gap(16).AlignSelf(ui.Center).Children(func() {
		iconOnly := p.recipe == "create-button-icon"
		for i, size := range sizes {
			name := []string{"Toggle sm", "Toggle default", "Toggle lg"}[i]
			buttonText, toggleText := "Button", "Toggle"
			button := control.ButtonProps{Size: size, Variant: control.Outline}
			toggle := control.ToggleProps{Size: size, Outline: true}
			if p.recipe != "create-button-text" {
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
			ui.Row(c.Key(size)).Gap(8).AlignItems(ui.Center).Children(func() {
				control.Button(c, buttonText, button)
				p.toggle(c, name, toggleText, false, toggle)
			})
		}
	})
}
