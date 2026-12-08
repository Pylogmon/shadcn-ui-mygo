package gallery

import (
	_ "embed"
	"strconv"

	s "github.com/egoist/mygo/style"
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

func (p *scrollAreaCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-scroll-area", "Scroll Area compositions", "Scroll Area configuration",
		"Scroll Area language", scrollAreaCompositionRecipes, p.draw)
}

func (p *scrollAreaCompositionPreviewState) position() *ui.ScrollState {
	if p.positions == nil {
		p.positions = make(map[string]*ui.ScrollState)
	}
	recipe := p.recipe.Peek()
	if p.positions[recipe] == nil {
		p.positions[recipe] = ui.NewScrollState()
	}
	return p.positions[recipe]
}

func (p *scrollAreaCompositionPreviewState) draw() {
	state := p.position()
	recipe := p.recipe.Peek()
	switch recipe {
	case "usage":
		props := display.ScrollAreaProps{State: state, Label: tr("Source scrollable content")}
		sourceScrollArea(props, 350, 200, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(16)).Children(func() {
				ui.Text("Your scrollable content here.")
			})
		})
	case "horizontal", "create-horizontal", "edge-fade":
		scrollAreaPhotos(state, recipe)
	default:
		heading := "Tags"
		if recipe == "rtl" {
			switch p.language.Peek() {
			case "ar":
				heading = "العلامات"
			case "he":
				heading = "תגיות"
			}
		}
		scrollAreaTags(state, heading)
	}
}

func sourceScrollArea(props display.ScrollAreaProps, width, height float32, content func()) {
	tokens := ui.Untrack(theme.TokensOf)
	parts := display.ScrollAreaWith(props, content)
	parts.Root.Style(s.Width(width), s.MaxWidth(s.Percent(100)), s.Height(height), s.NoShrink(true), s.AlignSelf(s.Center), s.BorderWidth(1), s.BorderColor(tokens.Border), s.Radius(tokens.RadiusMD()))
}

func scrollAreaTags(state *ui.ScrollState, heading string) {
	props := display.ScrollAreaProps{State: state, Label: heading}
	sourceScrollArea(props, 192, 288, func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(16), s.NoShrink(true)).Children(func() {
			ui.Text(heading).Style(s.FontSize(14), s.LineHeight(1), s.FontWeight(500), s.Margin(0, 0, 16, 0)).Role(ui.RoleHeading).Level(4)
			for tag := 50; tag > 0; tag-- {
				ui.Text("v1.2.0-beta." + strconv.Itoa(tag)).Key(tag).Style(s.FontSize(14))
				display.Separator(false).Style(s.Margin(8, 0, 8, 0))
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

func scrollAreaPhotos(state *ui.ScrollState, recipe string) {
	tokens := theme.TokensOf()
	props := display.ScrollAreaProps{State: state, Label: tr("Source photography strip"), Orientation: ui.Horizontal}
	height := float32(458)
	if recipe == "edge-fade" {
		props.Orientation |= ui.Vertical
		props.Fade.Edges = display.ScrollAreaFadeBoth
		height = 320
	}
	sourceScrollArea(props, 384, height, func() {
		ui.Row().Style(s.Gap(16), s.Padding(16), s.NoShrink(true)).Children(func() {
			for i, image := range scrollAreaArt {
				artist := image.artist
				if recipe == "create-horizontal" && i == 2 {
					artist = "Vladimir Malyav"
				}
				ui.Column().Key(image.artist).Style(s.Width(300), s.NoShrink(true), s.Gap(8)).Children(func() {
					display.AspectRatioWith(display.AspectRatioProps{Ratio: 3.0 / 4, Clip: true}, func() {
						ui.Image(image.image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Photo by " + artist)
					}).Style(s.Radius(tokens.RadiusMD()))
					ui.RichText(func() {
						ui.Text("Photo by ").Style(s.TextColor(tokens.MutedForeground))
						ui.Text(artist).Style(s.TextColor(tokens.Foreground), s.FontWeight(600))
					}).Style(s.FontSize(12), s.SingleLine(true))
				})
			}
		})
	})
}
