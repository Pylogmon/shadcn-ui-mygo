package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type aspectRatioCompositionPreviewState struct{ sourceRecipePicker }

var aspectRatioCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Wide Image (docs)"},
	{Value: "usage", Label: "Aspect Ratio usage (docs)"},
	{Value: "square", Label: "Square Image (docs)"},
	{Value: "portrait", Label: "Portrait Image (docs)"},
	{Value: "rtl", Label: "Translated Image Caption"},
	{Value: "create-wide", Label: "Create: 16:9"},
	{Value: "create-ultrawide", Label: "Create: 21:9"},
	{Value: "create-square", Label: "Create: 1:1"},
	{Value: "create-portrait", Label: "Create: 9:16"},
}

// The pinned Card and Aspect Ratio recipes use the same source avatar.
var aspectRatioLightImage = cardFilteredImage(cardEventImage, 1, nil)
var aspectRatioDarkImage = cardFilteredImage(cardEventImage, .2, nil)

func (p *aspectRatioCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-aspect-ratio", "Aspect Ratio compositions", "Aspect Ratio configuration",
		"Aspect Ratio language", aspectRatioCompositionRecipes, p.draw)
}

func (p *aspectRatioCompositionPreviewState) draw(c *ui.Context) {
	ratio, width := float32(16.0/9), float32(384)
	switch p.recipe {
	case "square":
		ratio, width = 1, 192
	case "portrait":
		ratio, width = 9.0/16, 160
	case "create-wide":
		width = 432
	case "create-ultrawide":
		ratio, width = 21.0/9, 432
	case "create-square":
		ratio, width = 1, 432
	case "create-portrait":
		ratio, width = 9.0/16, 432
	}
	tokens := theme.TokensOf(c)
	image := aspectRatioLightImage
	if tokens.Dark {
		image = aspectRatioDarkImage
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(width).AlignSelf(ui.Center).Gap(8).Children(func() {
		display.AspectRatioWith(c, display.AspectRatioProps{Ratio: ratio, Clip: true, Label: tr(c, "Source image frame")}, func(child *ui.Context) {
			ui.Image(child, image).Fill().Fit(ui.Cover).Label(tr(child, "Photo"))
		}).Radius(tokens.RadiusLG()).Background(tokens.Muted)
		if p.recipe == "rtl" {
			caption := "Beautiful landscape"
			switch p.language {
			case "ar":
				caption = "منظر طبيعي جميل"
			case "he":
				caption = "נוף יפה"
			}
			ui.Text(c, caption).FillWidth().MinWidth(0).TextAlign(ui.Center).FontSize(14).TextColor(tokens.MutedForeground)
		}
	})
}
