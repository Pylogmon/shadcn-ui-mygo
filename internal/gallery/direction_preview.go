package gallery

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	login     cardCompositionPreviewState
	open      *ui.Signal[bool]
	menuMount menuPreviewMount
}

func (p *directionCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.native != native {
		p.open = ui.NewSignal(false)
	}
	p.sourceRecipePicker.view(host, native, directionPreviewKey, "Direction", "Direction configuration", "", directionPreviewOptions, func() {
		recipe := p.recipe.Peek()
		p.choose(host, directionPreviewKey+"-language-"+recipe, p.language, "Direction language", statusLanguages())
		if recipe == "usage" {
			p.usage(host)
			return
		}
		p.login.initialize()
		if p.login.recipe.Peek() != "rtl" {
			p.login.recipe = ui.NewSignal("rtl")
		}
		p.login.language = p.language
		ui.DynamicOn(p.language.Get, func(language string) {
			display.Direction(childDirection(language), p.login.card)
		})
		p.login.status()
	}, "-preview")
}

func directionPreviewScope(direction func() ui.Direction, content func()) ui.Element {
	root := ui.Column()
	ui.Watch(direction, func(value, _ ui.Direction) { root.Direction(value) })
	return root.Children(content)
}

func (p *directionCompositionPreviewState) usage(host *desktop.Host) {
	if host == nil {
		host = desktop.HostOf()
	}
	direction := func() ui.Direction { return childDirection(p.language.Get()) }
	format := tr("Current direction: %s")
	label := func() string { return fmt.Sprintf(format, direction()) }
	directionPreviewScope(direction, func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(label).Label(label).Role(ui.RoleStatus)
			anchor := control.Button(tr("Open direction preview"), control.ButtonProps{Variant: control.Outline, Disabled: host == nil})
			if host == nil {
				return
			}
			key := p.menuMount.next(directionPreviewKey + "-preview")
			props := desktop.PopoverProps{
				Label: tr("Direction preview"), Placement: mygo.PlacementBottomEnd, Width: 248, Height: 128,
			}
			content := func() {
				directionPreviewScope(direction, func() {
					ui.Text(label).Label(label).Style(s.FontSize(14), s.AlignSelf(s.Start)).Role(ui.RoleStatus)
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						control.Button(tr("Close"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
							host.Close(key)
						})
					})
				}).Style(s.Width(s.Fill), s.Gap(12))
			}
			show := desktop.Popover
			if p.native {
				show = desktop.NativePopover
			}
			if err := show(host, key, anchor, signalField(&p.open), props, content); err != nil {
				p.popupError = err.Error()
			}
		})
	}).Style(s.Width(s.Fill), s.MinWidth(0))
}
