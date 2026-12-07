package gallery

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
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
	outer, inner  *ui.Signal[display.ResizableLayout]
	inspectorDIPs *ui.Signal[float32]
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

func (p *resizableCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-resizable", "Resizable compositions", "Resizable configuration",
		"Resizable language", resizableCompositionRecipes, p.draw)
}

func (p *resizableCompositionPreviewState) draw() {
	if p.layouts == nil {
		p.layouts = make(map[string]*resizableRecipeLayout)
	}
	layout := p.layouts[signalField(&p.recipe).Get()]
	if layout == nil {
		layout = &resizableRecipeLayout{inspectorDIPs: ui.NewSignal[float32](0)}
		p.layouts[p.recipe.Get()] = layout
	}
	usage := signalField(&p.recipe).Get() == "usage"
	controlled := signalField(&p.recipe).Get() == "create-controlled"
	nativeLengths := signalField(&p.recipe).Get() == "native-lengths"
	vertical := signalField(&p.recipe).Get() == "vertical" || signalField(&p.recipe).Get() == "create-vertical"
	withHandle := signalField(&p.recipe).Get() == "demo" || signalField(&p.recipe).Get() == "handle" || signalField(&p.recipe).Get() == "rtl" || signalField(&p.recipe).Get() == "create-handle" || nativeLengths
	groupLabel, nestedLabel := tr("Resizable panels"), tr("Nested panels")
	one, two, three := tr("One"), tr("Two"), tr("Three")
	resizeFormat := tr("Resize %s")
	if signalField(&p.recipe).Get() == "rtl" {
		switch signalField(&p.language).Get() {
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
			Content: func() {
				if usage {
					ui.Text(label).Style(s.FontSize(14))
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(func() string {
						if controlled {
							return fmt.Sprintf("%d%%", int(math.Round(signalField(&layout.outer).Get()[id])))
						}
						if nativeLengths && id == "inspector" {
							return fmt.Sprintf("%.0f DIP", layout.inspectorDIPs.Get())
						}
						return label
					}).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(600))
				})
			},
		}
	}
	var first, second display.ResizablePanelProps
	switch signalField(&p.recipe).Get() {
	case "usage":
		first, second = pane("one", one, 0, 0), pane("two", two, 0, 0)
	case "demo", "rtl", "create-nested":
		first, second = pane("one", one, 50, 0), pane("nested", nestedLabel, 50, 0)
		second.Content = func() {
			display.ResizablePanelGroup(signalField(&layout.inner), display.ResizablePanelGroupProps{
				Vertical: true, WithHandle: withHandle, Step: 5,
				Panels: []display.ResizablePanelProps{pane("two", two, 25, 0), pane("three", three, 75, 0)},
			})
		}
	case "create-controlled":
		first, second = pane("left", tr("Left panel"), 30, 20), pane("right", tr("Right panel"), 70, 30)
	case "native-lengths":
		first, second = pane("inspector", tr("Inspector"), 0, 0), pane("content", tr("Content"), 0, 0)
		first.Sizes = display.ResizablePanelSizes{Default: "160dip", Min: "96dip", Max: "240dip"}
		first.OnResize = func(event display.ResizablePanelResize) {
			layout.inspectorDIPs.Set(event.Size.DIPs)
		}
	default:
		label := tr("Sidebar")
		if vertical {
			label = tr("Header")
		}
		first, second = pane("primary", label, 25, 0), pane("content", tr("Content"), 75, 0)
	}
	group := display.ResizablePanelGroup(signalField(&layout.outer), display.ResizablePanelGroupProps{
		Label: groupLabel, Vertical: vertical, WithHandle: withHandle, Step: 5,
		Panels: []display.ResizablePanelProps{first, second},
	}).Style(s.Height(200), s.AlignSelf(s.Center))
	if usage {
		group.Style(s.Height(48))
	} else {
		tokens := theme.TokensOf()
		group.Style(s.Radius(tokens.RadiusLG()), s.BorderWidth(1), s.BorderColor(tokens.Border), s.Overflow(s.Clip))
		if !strings.HasPrefix(signalField(&p.recipe).Get(), "create-") {
			group.Style(s.MaxWidth(384))
		}
	}
}
