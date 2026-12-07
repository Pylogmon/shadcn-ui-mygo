package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	tooltipstyle "github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type tooltipCompositionPreviewState struct {
	sourceRecipePicker
	group    desktop.TooltipGroup
	hintOpen *ui.Signal[bool]
}

var tooltipCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Tooltip demo (docs)"},
	{Value: "usage", Label: "Tooltip usage (docs)"},
	{Value: "sides", Label: "Tooltip Sides (docs)"},
	{Value: "keyboard", Label: "Tooltip with Shortcut (docs)"},
	{Value: "disabled", Label: "Disabled Tooltip Trigger (docs)"},
	{Value: "rtl", Label: "Translated Tooltip"},
	{Value: "create-basic", Label: "Create: Basic Tooltip"},
	{Value: "create-sides", Label: "Create: Tooltip Sides"},
	{Value: "create-icon", Label: "Create: Tooltip with Icon"},
	{Value: "create-long", Label: "Create: Tooltip with Long Content"},
	{Value: "create-disabled", Label: "Create: Disabled Tooltip Trigger"},
	{Value: "create-keyboard", Label: "Create: Tooltip with Shortcut"},
	{Value: "create-link", Label: "Create: Tooltip on a Link"},
	{Value: "create-formatted", Label: "Create: Formatted Tooltip"},
	{Value: "cursor", Label: "Tooltip cursor tracking"},
	{Value: "controlled", Label: "Application-controlled tooltip"},
}

const tooltipLongDescription = "To learn more about how this works, check out the docs. If you have any questions, please reach out to us."

var sourceTooltipSides = [...]desktop.TooltipSide{
	desktop.TooltipInlineStart, desktop.TooltipLeft, desktop.TooltipTop,
	desktop.TooltipBottom, desktop.TooltipRight, desktop.TooltipInlineEnd,
}

type sourceTooltipWords struct {
	content string
	labels  [6]string
}

var sourceTooltipTranslations = map[string]sourceTooltipWords{
	"en": {"Add to library", [6]string{"Inline Start", "Left", "Top", "Bottom", "Right", "Inline End"}},
	"ar": {"إضافة إلى المكتبة", [6]string{"بداية السطر", "يسار", "أعلى", "أسفل", "يمين", "نهاية السطر"}},
	"he": {"הוסף לספרייה", [6]string{"תחילת השורה", "שמאל", "למעלה", "למטה", "ימין", "סוף השורה"}},
}

func (p *tooltipCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-tooltip", "Tooltip compositions", "Tooltip configuration", "Tooltip language", tooltipCompositionRecipes,
		func() { p.draw(h) })
}

func (p *tooltipCompositionPreviewState) draw(h *desktop.Host) {
	tip := func(anchor ui.Element, description string, content func()) {
		p.tooltip(h, anchor, "", description, content)
	}
	button := func(label string) ui.Element {
		return control.Button(tr(label), control.ButtonProps{Variant: control.Outline}).Style(s.AlignSelf(s.Start))
	}
	switch signalField(&p.recipe).Get() {
	case "demo":
		tip(button("Hover"), tr("Add to library"), nil)
	case "usage":
		tip(ui.Button(tr("Hover")).Style(s.AlignSelf(s.Start)), tr("Add to library"), nil)
	case "create-basic":
		tip(button("Show Tooltip"), tr("Add to library"), nil)
	case "sides", "create-sides":
		words := sourceTooltipTranslations["en"]
		words.content = tr(words.content)
		for i, label := range words.labels {
			words.labels[i] = tr(label)
		}
		if signalField(&p.recipe).Get() == "sides" {
			p.sideRow(h, words, s.Start, 1, 2, 3, 4)
		} else {
			p.sideRow(h, words, s.Start, 0, 1, 2, 3, 4, 5)
		}
	case "rtl":
		words := sourceTooltipTranslations[signalField(&p.language).Get()]
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			p.sideRow(h, words, s.Center, 1, 2, 3, 4)
			p.sideRow(h, words, s.Center, 0, 5)
		})
	case "disabled", "create-disabled":
		description := tr("This feature is currently unavailable")
		anchor := ui.Box().Style(s.AlignSelf(s.Start))
		anchor.Children(func() {
			control.Button(tr("Disabled"), control.ButtonProps{Variant: control.Outline, Disabled: true}).Description(description)
		})
		tip(anchor, description, nil)
	case "keyboard", "create-keyboard":
		anchor := control.Button("", control.ButtonProps{Variant: control.Outline, Icon: outlined.Save(), Size: control.IconSmall,
			Label: tr("Save changes")}).Style(s.AlignSelf(s.Start))
		native := p.native
		tip(anchor, tr("Save changes with S"), func() {
			ui.Text(tr("Save Changes"))
			if native {
				ui.Text("[S]")
			} else {
				display.Kbd("S")
			}
		})
	case "create-icon":
		anchor := control.Button("", control.ButtonProps{Variant: control.Ghost, Icon: outlined.Info(), Size: control.Icon,
			Label: tr("Info")}).Style(s.AlignSelf(s.Start))
		tip(anchor, tr("Additional information"), nil)
	case "create-long":
		tip(button("Show Tooltip"), tr(tooltipLongDescription), nil)
	case "create-link":
		owner := ui.Box().Style(s.AlignSelf(s.Start))
		router := ui.NewRouter("/tooltip-examples")
		owner.Children(func() {
			router.View(func(_ *ui.Route) {
				link := ui.Link(tr("Learn more"), "#").Style(s.FontSize(14))
				tip(link, tr("Click to read the documentation"), nil)
			}).Style(s.Grow(0), s.AlignSelf(s.Start))
		})
	case "create-formatted":
		tip(button("Status"), tr("Active. Last updated 2 hours ago."), func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text(tr("Active")).Style(s.FontWeight(600))
				ui.Text(tr("Last updated 2 hours ago")).Style(s.FontSize(12), s.Opacity(.8))
			})
		})
	case "cursor":
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
			for _, sample := range []struct {
				key, label string
				axis       desktop.TooltipCursorAxis
			}{
				{"x", "Track horizontally", desktop.TooltipCursorX},
				{"y", "Track vertically", desktop.TooltipCursorY},
				{"both", "Track both axes", desktop.TooltipCursorBoth},
			} {
				p.showTooltip(h, "source-tooltip-cursor-"+sample.key, button(sample.label), desktop.TooltipProps{
					Description: tr("Tooltip follows the pointer"), TrackCursorAxis: sample.axis, Group: &p.group,
				}, nil)
			}
		})
	case "controlled":
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
			open := signalField(&p.hintOpen)
			show, hide := tr("Show hint"), tr("Hide hint")
			label := func() string {
				if open.Get() {
					return hide
				}
				return show
			}
			control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Outline}).Label(label).Expanded(open).
				Children(func() { ui.Text(label) }).OnClick(func() { open.Set(!open.Peek()) })
			p.showTooltip(h, "source-tooltip-controlled", button("Hint target"), desktop.TooltipProps{
				Open: signalField(&p.hintOpen), Description: tr("This hint can be opened from the application."), Group: &p.group,
			}, nil)
		})
	}
}

func (p *tooltipCompositionPreviewState) sideRow(h *desktop.Host, words sourceTooltipWords, align s.Alignment, indexes ...int) {

	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Justify(align)).Children(func() {
		for _, i := range indexes {
			side := sourceTooltipSides[i]
			anchor := control.Button(words.labels[i], control.ButtonProps{Variant: control.Outline}).Key(side)
			p.tooltip(h, anchor, side, words.content, nil)
		}
	})
}

func (p *tooltipCompositionPreviewState) tooltip(h *desktop.Host, anchor ui.Element, side desktop.TooltipSide, description string, content func()) {
	key := "source-tooltip-" + signalField(&p.recipe).Get()
	if p.recipe.Peek() == "rtl" {
		key += "-" + p.language.Peek()
	}
	if side != "" {
		key += "-" + string(side)
	}
	props := desktop.TooltipProps{Description: description, Side: side, Group: &p.group}
	p.showTooltip(h, key, anchor, props, content)
}

func (p *tooltipCompositionPreviewState) showTooltip(h *desktop.Host, key string, anchor ui.Element, props desktop.TooltipProps, content func()) {
	if h == nil {
		h = desktop.HostOf()
	}
	if h == nil {
		if props.Open != nil {
			anchor.Description(props.Description)
			ui.Show(props.Open, func() {
				ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, Offset: 6}, func(panel ui.Element) {
					panel.IgnoreInput(true).Role(ui.RoleTooltip).Label(props.Description).
						OverlayShortcut(0, ui.KeyEscape, func() { props.Open.Set(false) })
					tooltipstyle.Bubble(panel, func() { ui.Text(props.Description) })
				})
			})
			ui.OnCleanup(func() { props.Open.Set(false) })
			return
		}
		placement := overlay.Top
		switch props.Side {
		case desktop.TooltipBottom:
			placement = overlay.Bottom
		case desktop.TooltipLeft:
			placement = overlay.Left
		case desktop.TooltipRight:
			placement = overlay.Right
		case desktop.TooltipInlineStart:
			placement = overlay.InlineStart
		case desktop.TooltipInlineEnd:
			placement = overlay.InlineEnd
		}
		overlay.InWindowTooltip(anchor, props.Description, overlay.TooltipProps{Placement: placement})
		return
	}
	build := desktop.TooltipWith
	if p.native {
		build = desktop.NativeTooltipWith
	}
	if err := build(h, key, anchor, props, content); err != nil {
		p.popupError = err.Error()
	}
}
