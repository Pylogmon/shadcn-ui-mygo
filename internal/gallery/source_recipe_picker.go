package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

type sourceRecipePicker struct {
	recipe, language, popupError string
	native                       bool
}

func (p *sourceRecipePicker) view(c *ui.Context, h *desktop.Host, native bool, key, title, configuration, language string, recipes []control.Option, draw func(*ui.Context), extraMenus ...string) {
	if p.recipe == "" {
		p.recipe, p.language = "demo", "ar"
	}
	if p.native != native {
		if h != nil {
			h.Close(key + "-config")
			h.Close(key + "-language")
			for _, suffix := range extraMenus {
				h.Close(key + suffix)
			}
		}
		p.native, p.popupError = native, ""
	}
	display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, title)}, display.CardSlots{
		Title: tr(c, title),
		Content: func(child *ui.Context) {
			p.choose(child, h, key+"-config", &p.recipe, configuration, recipes)
			direction := child.Direction()
			if p.recipe == "rtl" {
				p.choose(child, h, key+"-language", &p.language, language, statusLanguages())
				direction = childDirection(p.language)
			}
			ui.Column(child.Key(p.recipe)).FillWidth().MinWidth(0).Direction(direction).Children(func() { draw(child) })
			if p.popupError != "" {
				ui.Text(child, p.popupError).Role(ui.RoleAlert)
			}
		},
	})
}

func (p *sourceRecipePicker) choose(c *ui.Context, h *desktop.Host, key string, value *string, label string, options []control.Option) ui.Element {
	props := control.SelectProps{Label: tr(c, label), Options: localizedOptions(c, options)}
	if p.native {
		return control.NativeSelect(c, value, props)
	}
	element, err := desktop.Select(c, h, key, value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return element
}
