package gallery

import (
	_ "embed"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type scrollAreaCompositionPreviewState struct {
	sourceRecipePicker
	positions map[string]*ui.ScrollState
}

var scrollAreaCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Release Tags (docs)"},
	{Value: "usage", Label: "Scroll Area usage (docs)"},
	{Value: "horizontal", Label: "Horizontal Scroll Area (docs)"},
	{Value: "rtl", Label: "Translated Scroll Area"},
	{Value: "create-vertical", Label: "Create: Vertical Scroll Area"},
	{Value: "create-horizontal", Label: "Create: Horizontal Scroll Area"},
	{Value: "edge-fade", Label: "Scroll Area Edge Fades"},
}

func (p *scrollAreaCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-scroll-area", "Scroll Area compositions", "Scroll Area configuration",
		"Scroll Area language", scrollAreaCompositionRecipes, p.draw)
}

func (p *scrollAreaCompositionPreviewState) position() *ui.ScrollState {
	if p.positions == nil {
		p.positions = make(map[string]*ui.ScrollState)
	}
	if p.positions[p.recipe] == nil {
		p.positions[p.recipe] = &ui.ScrollState{}
	}
	return p.positions[p.recipe]
}

func (p *scrollAreaCompositionPreviewState) draw(c *ui.Context) {
	state := p.position()
	switch p.recipe {
	case "usage":
		props := display.ScrollAreaProps{State: state, Label: tr(c, "Source scrollable content")}
		sourceScrollArea(c, props, 350, 200, func(child *ui.Context) {
			ui.Column(child).FillWidth().MinWidth(0).Padding(16).Children(func() {
				ui.Text(child, "Your scrollable content here.")
			})
		})
	case "horizontal", "create-horizontal", "edge-fade":
		scrollAreaPhotos(c, state, p.recipe)
	default:
		heading := "Tags"
		if p.recipe == "rtl" {
			switch p.language {
			case "ar":
				heading = "العلامات"
			case "he":
				heading = "תגיות"
			}
		}
		scrollAreaTags(c, state, heading)
	}
}

func sourceScrollArea(c *ui.Context, props display.ScrollAreaProps, width, height float32, content func(*ui.Context)) {
	tokens := theme.TokensOf(c)
	parts := display.ScrollAreaWith(c, props, content)
	parts.Root.Width(width).MaxWidthPercent(100).Height(height).Shrink(0).AlignSelf(ui.Center).Border(1, tokens.Border).Radius(tokens.RadiusMD())
}

func scrollAreaTags(c *ui.Context, state *ui.ScrollState, heading string) {
	props := display.ScrollAreaProps{State: state, Label: heading}
	sourceScrollArea(c, props, 192, 288, func(child *ui.Context) {
		ui.Column(child).FillWidth().MinWidth(0).Padding(16).Shrink(0).Children(func() {
			ui.Text(child, heading).FontSize(14).LineHeight(1).FontWeight(500).Role(ui.RoleHeading).Level(4).Margin(0, 0, 16, 0)
			for tag := 50; tag > 0; tag-- {
				ui.Text(child.Key(tag), "v1.2.0-beta."+strconv.Itoa(tag)).FontSize(14)
				display.Separator(child, false).MarginY(8)
			}
		})
	})
}

//go:embed scroll-area-assets/ornella-binni.jpg
var scrollBinniJPEG []byte

//go:embed scroll-area-assets/tom-byrom.jpg
var scrollByromJPEG []byte

//go:embed scroll-area-assets/vladimir-malyavko.jpg
var scrollMalyavkoJPEG []byte

var scrollAreaArt = []struct {
	artist string
	image  *ui.Bitmap
}{
	{"Ornella Binni", cardDecodeBitmap(scrollBinniJPEG)},
	{"Tom Byrom", cardDecodeBitmap(scrollByromJPEG)},
	{"Vladimir Malyavko", cardDecodeBitmap(scrollMalyavkoJPEG)},
}

func scrollAreaPhotos(c *ui.Context, state *ui.ScrollState, recipe string) {
	tokens := theme.TokensOf(c)
	props := display.ScrollAreaProps{State: state, Label: tr(c, "Source photography strip"), Orientation: ui.Horizontal}
	height := float32(458)
	if recipe == "edge-fade" {
		props.Orientation |= ui.Vertical
		props.Fade.Edges = display.ScrollAreaFadeBoth
		height = 320
	}
	sourceScrollArea(c, props, 384, height, func(child *ui.Context) {
		ui.Row(child).Gap(16).Padding(16).Shrink(0).Children(func() {
			for i, image := range scrollAreaArt {
				artist := image.artist
				if recipe == "create-horizontal" && i == 2 {
					artist = "Vladimir Malyav"
				}
				ui.Column(child.Key(image.artist)).Width(300).Shrink(0).Gap(8).Children(func() {
					display.AspectRatioWith(child, display.AspectRatioProps{Ratio: 3.0 / 4, Clip: true}, func(current *ui.Context) {
						ui.Image(current, image.image).Fill().Fit(ui.Cover).Label("Photo by " + artist)
					}).Radius(tokens.RadiusMD())
					ui.RichText(child, ui.Span{Text: "Photo by ", Color: tokens.MutedForeground},
						ui.Span{Text: artist, Color: tokens.Foreground, Weight: 600}).FontSize(12).SingleLine()
				})
			}
		})
	})
}
