package gallery

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

const directionPreviewKey = "source-direction"

var directionPreviewOptions = []control.Option{
	{Value: "demo", Label: "Direction Login (docs)"},
	{Value: "usage", Label: "Direction Usage (docs)"},
}

type directionCompositionPreviewState struct {
	sourceRecipePicker
	login cardCompositionPreviewState
	open  bool
}

func (p *directionCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.native != native {
		p.open = false
	}
	p.sourceRecipePicker.view(c, host, native, directionPreviewKey, "Direction", "Direction configuration", "", directionPreviewOptions, func(child *ui.Context) {
		p.choose(child, host, directionPreviewKey+"-language", &p.language, "Direction language", statusLanguages())
		if p.recipe == "usage" {
			p.usage(child, host)
			return
		}
		p.login.initialize(native)
		p.login.recipe, p.login.language = "rtl", p.language
		p.login.card(child.Key("source-direction-card"))
		if p.login.action != "" {
			ui.Text(child, tr(child, p.login.action)).FontSize(13).Role(ui.RoleStatus)
		}
	}, "-preview")
}

func currentDirectionLabel(c *ui.Context) string {
	return fmt.Sprintf(tr(c, "Current direction: %s"), c.Direction())
}

func (p *directionCompositionPreviewState) usage(c *ui.Context, host *desktop.Host) {
	if host == nil {
		host = desktop.HostOf(c)
	}
	display.Direction(c, childDirection(p.language), func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, currentDirectionLabel(c)).Role(ui.RoleStatus)
			anchor := control.Button(c, tr(c, "Open direction preview"), control.ButtonProps{Variant: control.Outline, Disabled: host == nil})
			if host == nil {
				return
			}
			key := directionPreviewKey + "-preview"
			props := desktop.PopoverProps{
				Label: tr(c, "Direction preview"), Placement: mygo.PlacementBottomEnd, Width: 248, Height: 128,
			}
			content := func(child *ui.Context) {
				ui.Column(child).FillWidth().Gap(12).Children(func() {
					ui.Text(child, currentDirectionLabel(child)).FontSize(14).AlignSelf(ui.Start).Role(ui.RoleStatus)
					ui.Row(child).FillWidth().Justify(ui.End).Children(func() {
						if control.Button(child, tr(child, "Close"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Clicked() {
							host.Close(key)
						}
					})
				})
			}
			show := desktop.Popover
			if p.native {
				show = desktop.NativePopover
			}
			if err := show(c, host, key, anchor, &p.open, props, content); err != nil {
				p.popupError = err.Error()
			}
		})
	}).FillWidth().MinWidth(0)
}
