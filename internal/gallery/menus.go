package gallery

import (
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

var errNoDesktopWindow = errors.New("this preview has no desktop window")

type creatorMenu struct {
	Open *ui.Signal[bool]
	Menu desktop.MenuState
}

func (s *State) previewMenu(key, label string, p overlay.MenuProps) {
	label = tr(label)
	p.Items = localizedMenuItems(p.Items)
	onChoose := p.OnChoose
	p.OnChoose = func(key string) {
		if onChoose != nil {
			onChoose(key)
		}
		s.showMenuAction(key)
	}
	trigger := func(b ui.Element) {
		control.StyleButton(b, label, control.ButtonProps{Variant: control.Outline, Size: control.Small})
	}
	ui.DynamicOn(s.nativeMenus, func(native bool) {
		if native {
			desktop.NativeMenu(p, trigger)
			return
		}
		if s.Popovers == nil {
			overlay.InWindowDropdownMenu(ui.NewSignal(false), p, trigger)
			return
		}
		anchor := ui.ButtonBase()
		trigger(anchor)
		state := &creatorMenu{Open: ui.NewSignal(false)}
		err := desktop.Menu(s.Popovers, key, anchor, state.Open, &state.Menu, desktop.MenuProps{Items: p.Items, Width: p.Width, Label: label, OnChoose: p.OnChoose})
		if err != nil {
			s.popupError(err)
		}
	})
}

func (s *State) previewPopover(anchor ui.Element) {
	if s.Popovers == nil {
		anchor.OnClick(func() {
			s.popupError(errNoDesktopWindow)
		})
		return
	}
	native := s.nativeMenus
	p := desktop.PopoverProps{Label: tr("Dimensions"), Placement: mygo.PlacementBottomStart, Width: 320, Height: 220, FitContent: true, SystemStyleSource: native}
	err := desktop.Popover(s.Popovers, "preview-popover", anchor, signalField(&s.Popover), p, func() {
		if ui.Untrack(native) {
			ui.Column().Style(style.Gap(10)).Children(func() {
				ui.Text(tr("Dimensions")).Style(style.FontSize(16), style.FontWeight(600))
				ui.Text(tr("Set the dimensions for the layer."))
				ui.TextInput(signalField(&s.Name)).Label(tr("Layer name"))
			})
		} else {
			ui.Column().Style(style.Gap(12)).Children(func() {
				s.cardHeader("Dimensions", "Set the dimensions for the layer.")
				control.Input(signalField(&s.Name), control.InputProps{Label: tr("Layer name")})
			})
		}
	})
	if err != nil {
		s.popupError(err)
	}
}
