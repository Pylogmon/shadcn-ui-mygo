package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type resizableCompositionPreviewState struct {
	sourceRecipePicker
	layouts map[string]*resizableRecipeLayout
}

type resizableRecipeLayout struct {
	outer, inner  display.ResizableLayout
	inspectorDIPs float32
}

var resizableCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Resizable demo (docs)"},
	{Value: "usage", Label: "Resizable usage (docs)"},
	{Value: "vertical", Label: "Vertical Resizable (docs)"},
	{Value: "handle", Label: "Resizable with Handle (docs)"},
	{Value: "rtl", Label: "Translated Resizable"},
	{Value: "create-horizontal", Label: "Create: Horizontal Resizable"},
	{Value: "create-vertical", Label: "Create: Vertical Resizable"},
	{Value: "create-handle", Label: "Create: Resizable with Handle"},
	{Value: "create-nested", Label: "Create: Nested Resizable"},
	{Value: "create-controlled", Label: "Create: Controlled Resizable"},
	{Value: "native-lengths", Label: "Native length constraints"},
}

func (p *resizableCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-resizable", "Resizable compositions", "Resizable configuration",
		"Resizable language", resizableCompositionRecipes, p.draw)
}

func (p *resizableCompositionPreviewState) draw(c *ui.Context) {
	if p.layouts == nil {
		p.layouts = make(map[string]*resizableRecipeLayout)
	}
	layout := p.layouts[p.recipe]
	if layout == nil {
		layout = &resizableRecipeLayout{}
		p.layouts[p.recipe] = layout
	}
	usage := p.recipe == "usage"
	controlled := p.recipe == "create-controlled"
	nativeLengths := p.recipe == "native-lengths"
	vertical := p.recipe == "vertical" || p.recipe == "create-vertical"
	withHandle := p.recipe == "demo" || p.recipe == "handle" || p.recipe == "rtl" || p.recipe == "create-handle" || nativeLengths
	groupLabel, nestedLabel := tr(c, "Resizable panels"), tr(c, "Nested panels")
	one, two, three := tr(c, "One"), tr(c, "Two"), tr(c, "Three")
	resizeFormat := tr(c, "Resize %s")
	if p.recipe == "rtl" {
		switch p.language {
		case "ar":
			one, two, three = "واحد", "اثنان", "ثلاثة"
			groupLabel, nestedLabel, resizeFormat = "لوحات قابلة لتغيير الحجم", "لوحات متداخلة", "تغيير حجم %s"
		case "he":
			one, two, three = "אחד", "שניים", "שלושה"
			groupLabel, nestedLabel, resizeFormat = "חלוניות ניתנות לשינוי גודל", "חלוניות מקוננות", "שינוי גודל %s"
		case "en":
			one, two, three = "One", "Two", "Three"
			groupLabel, nestedLabel, resizeFormat = "Resizable panels", "Nested panels", "Resize %s"
		}
	}
	pane := func(id, label string, initial, minimum float64) display.ResizablePanelProps {
		return display.ResizablePanelProps{
			ID: id, Label: label, SeparatorLabel: fmt.Sprintf(resizeFormat, label), DefaultSize: initial, MinSize: minimum,
			Content: func(child *ui.Context) {
				if usage {
					ui.Text(child, label).FontSize(14)
					return
				}
				ui.Column(child).Fill().MinWidth(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					text := label
					if controlled {
						text = fmt.Sprintf("%d%%", int(math.Round(layout.outer[id])))
					}
					if nativeLengths && id == "inspector" {
						text = fmt.Sprintf("%.0f DIP", layout.inspectorDIPs)
					}
					ui.Text(child, text).SingleLine().FontSize(14).FontWeight(600)
				})
			},
		}
	}
	var first, second display.ResizablePanelProps
	switch p.recipe {
	case "usage":
		first, second = pane("one", one, 0, 0), pane("two", two, 0, 0)
	case "demo", "rtl", "create-nested":
		first, second = pane("one", one, 50, 0), pane("nested", nestedLabel, 50, 0)
		second.Content = func(child *ui.Context) {
			display.ResizablePanelGroup(child, &layout.inner, display.ResizablePanelGroupProps{
				Vertical: true, WithHandle: withHandle, Step: 5,
				Panels: []display.ResizablePanelProps{pane("two", two, 25, 0), pane("three", three, 75, 0)},
			})
		}
	case "create-controlled":
		first, second = pane("left", tr(c, "Left panel"), 30, 20), pane("right", tr(c, "Right panel"), 70, 30)
	case "native-lengths":
		first, second = pane("inspector", tr(c, "Inspector"), 0, 0), pane("content", tr(c, "Content"), 0, 0)
		first.Sizes = display.ResizablePanelSizes{Default: "160dip", Min: "96dip", Max: "240dip"}
		first.OnResize = func(event display.ResizablePanelResize) {
			layout.inspectorDIPs = event.Size.DIPs
		}
	default:
		label := tr(c, "Sidebar")
		if vertical {
			label = tr(c, "Header")
		}
		first, second = pane("primary", label, 25, 0), pane("content", tr(c, "Content"), 75, 0)
	}
	group := display.ResizablePanelGroup(c, &layout.outer, display.ResizablePanelGroupProps{
		Label: groupLabel, Vertical: vertical, WithHandle: withHandle, Step: 5,
		Panels: []display.ResizablePanelProps{first, second},
	}).Height(200).AlignSelf(ui.Center)
	if usage {
		group.Height(48)
	} else {
		tokens := theme.TokensOf(c)
		group.Radius(tokens.RadiusLG()).Border(1, tokens.Border).Clip()
		if !strings.HasPrefix(p.recipe, "create-") {
			group.MaxWidth(384)
		}
	}
}
