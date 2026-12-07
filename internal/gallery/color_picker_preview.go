package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type colorPickerPreviewState struct {
	ready            bool
	value            *ui.Signal[s.Color]
	shape            *ui.Signal[string]
	custom, disabled *ui.Signal[bool]
}

func (p *colorPickerPreviewState) view() {
	if !p.ready {
		p.ready = true
		p.custom, p.disabled = ui.NewSignal(true), ui.NewSignal(false)
		p.shape = ui.NewSignal("rounded")
		p.value = ui.NewSignal(control.DefaultColorOptions()[0].Color)
	}
	tokens := theme.TokensReader()
	display.CardWith(display.CardProps{Label: tr("Color picker example")}, display.CardSlots{
		Title: tr("Color Picker"), Description: tr("Choose a preset or open the rainbow well to pick any color."),
		Content: func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
				control.RadioGroup(signalField(&p.shape), control.RadioGroupProps{
					Label: tr("Swatch shape"), Horizontal: true, Orientation: ui.Horizontal,
					Options: localizedOptions([]control.Option{{Value: "rounded", Label: "Rounded square"}, {Value: "square", Label: "Square"}, {Value: "circle", Label: "Circle"}}),
				}).Style(s.Wrap(true))
				ui.Row().Style(s.Wrap(true), s.Gap(20)).Children(func() {
					control.Switch(signalField(&p.custom), control.SwitchProps{Label: tr("Custom color well")})
					control.Switch(signalField(&p.disabled), control.SwitchProps{Label: tr("Disable color picker")})
				})
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					control.ColorPicker(p.value, control.ColorPickerProps{
						Label: tr("Accent color"), CustomSource: p.custom.Get, DisabledSource: p.disabled.Get,
						ShapeSource: func() control.ColorSwatchShape {
							switch p.shape.Get() {
							case "square":
								return control.ColorSwatchSquare
							case "circle":
								return control.ColorSwatchCircle
							default:
								return control.ColorSwatchRounded
							}
						},
					})
				})
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(18), s.Height(18), s.Radius(4), s.Background(p.value.Get), s.BorderWidth(1), s.BorderColor(func() s.Color { return tokens().Border })).AccessHidden(true)
					format := tr("Selected: #%02x%02x%02x · alpha %d%%")
					ui.Text(func() string {
						color := p.value.Get()
						return fmt.Sprintf(format, color.R, color.G, color.B, int(color.A)*100/255)
					}).
						Style(s.FontSize(14), s.TextColor(func() s.Color { return tokens().MutedForeground })).Role(ui.RoleStatus)
				})
			})
		},
	})
}
