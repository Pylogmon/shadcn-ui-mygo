package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
)

type tooltipCompositionPreviewState struct {
	sourceRecipePicker
	group    desktop.TooltipGroup
	hintOpen bool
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

func (p *tooltipCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-tooltip", "Tooltip compositions", "Tooltip configuration", "Tooltip language", tooltipCompositionRecipes,
		func(child *ui.Context) { p.draw(child, h) })
}

func (p *tooltipCompositionPreviewState) draw(c *ui.Context, h *desktop.Host) {
	tip := func(anchor ui.Element, description string, content func(*ui.Context)) {
		p.tooltip(c, h, anchor, "", description, content)
	}
	button := func(label string) ui.Element {
		return control.Button(c, tr(c, label), control.ButtonProps{Variant: control.Outline}).AlignSelf(ui.Start)
	}
	switch p.recipe {
	case "demo":
		tip(button("Hover"), tr(c, "Add to library"), nil)
	case "usage":
		tip(ui.Button(c, tr(c, "Hover")).AlignSelf(ui.Start), tr(c, "Add to library"), nil)
	case "create-basic":
		tip(button("Show Tooltip"), tr(c, "Add to library"), nil)
	case "sides", "create-sides":
		words := sourceTooltipTranslations["en"]
		words.content = tr(c, words.content)
		for i, label := range words.labels {
			words.labels[i] = tr(c, label)
		}
		if p.recipe == "sides" {
			p.sideRow(c, h, words, ui.Start, 1, 2, 3, 4)
		} else {
			p.sideRow(c, h, words, ui.Start, 0, 1, 2, 3, 4, 5)
		}
	case "rtl":
		words := sourceTooltipTranslations[p.language]
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			p.sideRow(c, h, words, ui.Center, 1, 2, 3, 4)
			p.sideRow(c, h, words, ui.Center, 0, 5)
		})
	case "disabled", "create-disabled":
		description := tr(c, "This feature is currently unavailable")
		anchor := ui.Box(c).AlignSelf(ui.Start)
		anchor.Children(func() {
			control.Button(c, tr(c, "Disabled"), control.ButtonProps{Variant: control.Outline, Disabled: true}).Description(description)
		})
		tip(anchor, description, nil)
	case "keyboard", "create-keyboard":
		anchor := control.Button(c, "", control.ButtonProps{Variant: control.Outline, Icon: outlined.Save(), Size: control.IconSmall,
			Label: tr(c, "Save changes")}).AlignSelf(ui.Start)
		native := p.native
		tip(anchor, tr(c, "Save changes with S"), func(child *ui.Context) {
			ui.Text(child, tr(child, "Save Changes"))
			if native {
				ui.Text(child, "[S]")
			} else {
				display.KbdWith(child, "S", display.KbdProps{InTooltip: true})
			}
		})
	case "create-icon":
		anchor := control.Button(c, "", control.ButtonProps{Variant: control.Ghost, Icon: outlined.Info(), Size: control.Icon,
			Label: tr(c, "Info")}).AlignSelf(ui.Start)
		tip(anchor, tr(c, "Additional information"), nil)
	case "create-long":
		tip(button("Show Tooltip"), tr(c, tooltipLongDescription), nil)
	case "create-link":
		owner := ui.Box(c).AlignSelf(ui.Start)
		router := ui.Local(owner, "tooltip-hash-router", func() *ui.Router { return ui.NewRouter("/tooltip-examples") })
		owner.Children(func() {
			(*router).View(c, func(_ *ui.Route) {
				link := ui.Link(c, tr(c, "Learn more"), "#").FontSize(14)
				tip(link, tr(c, "Click to read the documentation"), nil)
			}).Grow(0).AlignSelf(ui.Start)
		})
	case "create-formatted":
		tip(button("Status"), tr(c, "Active. Last updated 2 hours ago."), func(child *ui.Context) {
			ui.Column(child).Gap(4).Children(func() {
				ui.Text(child, tr(child, "Active")).FontWeight(600)
				ui.Text(child, tr(child, "Last updated 2 hours ago")).FontSize(12).Opacity(.8)
			})
		})
	case "cursor":
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			for _, sample := range []struct {
				key, label string
				axis       desktop.TooltipCursorAxis
			}{
				{"x", "Track horizontally", desktop.TooltipCursorX},
				{"y", "Track vertically", desktop.TooltipCursorY},
				{"both", "Track both axes", desktop.TooltipCursorBoth},
			} {
				p.showTooltip(c, h, "source-tooltip-cursor-"+sample.key, button(sample.label), desktop.TooltipProps{
					Description: tr(c, "Tooltip follows the pointer"), TrackCursorAxis: sample.axis, Group: &p.group,
				}, nil)
			}
		})
	case "controlled":
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			label := "Show hint"
			if p.hintOpen {
				label = "Hide hint"
			}
			if button(label).Clicked() {
				p.hintOpen = !p.hintOpen
			}
			p.showTooltip(c, h, "source-tooltip-controlled", button("Hint target"), desktop.TooltipProps{
				Open: &p.hintOpen, Description: tr(c, "This hint can be opened from the application."), Group: &p.group,
			}, nil)
		})
	}
}

func (p *tooltipCompositionPreviewState) sideRow(c *ui.Context, h *desktop.Host, words sourceTooltipWords, align ui.Align, indexes ...int) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).Justify(align).Children(func() {
		for _, i := range indexes {
			side := sourceTooltipSides[i]
			anchor := control.Button(c.Key(side), words.labels[i], control.ButtonProps{Variant: control.Outline})
			p.tooltip(c, h, anchor, side, words.content, nil)
		}
	})
}

func (p *tooltipCompositionPreviewState) tooltip(c *ui.Context, h *desktop.Host, anchor ui.Element, side desktop.TooltipSide, description string, content func(*ui.Context)) {
	key := "source-tooltip-" + p.recipe
	if side != "" {
		key += "-" + string(side)
	}
	props := desktop.TooltipProps{Description: description, Side: side, Group: &p.group}
	p.showTooltip(c, h, key, anchor, props, content)
}

func (p *tooltipCompositionPreviewState) showTooltip(c *ui.Context, h *desktop.Host, key string, anchor ui.Element, props desktop.TooltipProps, content func(*ui.Context)) {
	build := desktop.TooltipWith
	if p.native {
		build = desktop.NativeTooltipWith
	}
	if err := build(c, h, key, anchor, props, content); err != nil {
		p.popupError = err.Error()
	}
}
