package gallery

import (
	s "github.com/egoist/mygo/style"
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

func (p *aspectRatioCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-aspect-ratio", "Aspect Ratio compositions", "Aspect Ratio configuration",
		"Aspect Ratio language", aspectRatioCompositionRecipes, p.draw)
}

func (p *aspectRatioCompositionPreviewState) draw() {
	ratio, width := float32(16.0/9), float32(384)
	switch signalField(&p.recipe).Peek() {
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
	tokens := theme.TokensReader()
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Gap(8)).Children(func() {
		display.AspectRatioWith(display.AspectRatioProps{Ratio: ratio, Clip: true, Label: tr("Source image frame")}, func() {
			ui.Image(func() ui.ImageSource {
				if tokens().Dark {
					return aspectRatioDarkImage
				}
				return aspectRatioLightImage
			}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Label(tr("Photo"))
		}).Style(s.Radius(func() float32 { return tokens().RadiusLG() }), s.Background(func() s.Color { return tokens().Muted }))
		if signalField(&p.recipe).Peek() == "rtl" {
			caption := "Beautiful landscape"
			switch signalField(&p.language).Get() {
			case "ar":
				caption = "منظر طبيعي جميل"
			case "he":
				caption = "נוף יפה"
			}
			ui.Text(caption).Style(s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.FontSize(14), s.TextColor(func() s.Color { return tokens().MutedForeground }))
		}
	})
}
