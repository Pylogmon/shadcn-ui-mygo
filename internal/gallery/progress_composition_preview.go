package gallery

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type progressCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*float64
}

var progressCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Delayed Progress (docs)"},
	{Value: "usage", Label: "Progress usage (docs)"},
	{Value: "label", Label: "Labeled Progress (docs)"},
	{Value: "controlled", Label: "Controlled Progress (docs)"},
	{Value: "rtl", Label: "Translated Progress"},
	{Value: "create-bar", Label: "Create: Progress Bar"},
	{Value: "create-label", Label: "Create: Labeled Progress"},
	{Value: "create-controlled", Label: "Create: Controlled Progress"},
	{Value: "create-upload", Label: "Create: File Upload List"},
}

func (p *progressCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, h, native, "source-progress", "Progress compositions", "Progress configuration",
		"Progress language", progressCompositionRecipes, p.draw)
}

type progressDemoTimer struct{}

func (p *progressCompositionPreviewState) draw(c *ui.Context) {
	switch p.recipe {
	case "demo":
		frame := ui.Column(c).WidthPercent(60).MinWidth(0).AlignSelf(ui.Center)
		deadline := ui.Local(frame, progressDemoTimer{}, func() time.Time { return c.Now().Add(500 * time.Millisecond) })
		value := 66.0
		if remaining := deadline.Sub(c.Now()); remaining > 0 {
			value = 13
			c.After(remaining)
		}
		frame.Children(func() { sourceProgress(c, value, tr(c, "Loading progress")) })
	case "usage":
		sourceProgress(c, 33, tr(c, "Progress")).Root.MaxWidth(384).AlignSelf(ui.Center)
	case "label", "create-label", "rtl":
		label, value := "Upload progress", "56%"
		if p.recipe == "rtl" {
			switch p.language {
			case "ar":
				label, value = "تقدم الرفع", "٥٦%"
			case "he":
				label = "התקדמות העלאה"
			}
		}
		display.ProgressWith(c, 56, display.ProgressProps{Label: label, ValueText: value, Range: &display.ProgressRange{Max: 100}}, display.ProgressSlots{
			Label: display.ProgressLabel, Value: display.ProgressValue,
		}).Root.MaxWidth(384).AlignSelf(ui.Center)
	case "controlled", "create-controlled":
		p.controlled(c)
	case "create-bar":
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(16).Children(func() {
			for _, value := range []int{0, 25, 50, 75, 100} {
				sourceProgress(c.Key(value), float64(value), tr(c, "Progress")+" "+strconv.Itoa(value)+"%")
			}
		})
	case "create-upload":
		progressUploadList(c)
	}
}

func sourceProgress(c *ui.Context, value float64, label string) display.ProgressParts {
	return display.ProgressWith(c, value, display.ProgressProps{Label: label, Range: &display.ProgressRange{Max: 100}}, display.ProgressSlots{})
}

func (p *progressCompositionPreviewState) controlled(c *ui.Context) {
	if p.values == nil {
		p.values = make(map[string]*float64)
	}
	value := p.values[p.recipe]
	if value == nil {
		initial := 50.0
		value = &initial
		p.values[p.recipe] = value
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(384).AlignSelf(ui.Center).Gap(16).Children(func() {
		sourceProgress(c.Key("bar"), *value, tr(c, "Controlled progress"))
		slider := control.Slider(c.Key("slider"), value, control.SliderProps{Min: 0, Max: 100, Step: 1, Label: tr(c, "Adjust source progress")})
		if slider.Changed() {
			c.Invalidate()
		}
	})
}

func progressUploadList(c *ui.Context) {
	files := []struct {
		name, remaining string
		amount          float64
	}{
		{"document.pdf", "2m 30s", 45},
		{"presentation.pptx", "45s", 78},
		{"spreadsheet.xlsx", "5m 12s", 12},
		{"image.jpg", "Complete", 100},
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(560).AlignSelf(ui.Center).Gap(8).Role(ui.RoleList).Label(tr(c, "File Upload List")).Children(func() {
		for _, file := range files {
			display.Item(c, display.ItemProps{
				Key: file.name, Size: display.ItemExtraSmall,
				Media: &display.ItemMediaProps{Icon: outlined.Description(), IconSize: 20},
				Content: func(current *ui.Context) {
					ui.Row(current).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
						display.ItemTitle(current, file.name).Grow(1).MinWidth(96).MaxWidthPercent(100)
						parts := sourceProgress(current, file.amount, file.name)
						parts.Root.Width(128).MaxWidthPercent(100).Shrink(0)
						parts.Track.Description(file.remaining)
					})
				},
				Actions: func(current *ui.Context) {
					ui.Text(current, file.remaining).Width(64).SingleLine().TextAlign(ui.End).FontSize(14).TextColor(theme.TokensOf(current).MutedForeground)
				},
			}).PaddingX(0).Role(ui.RoleListItem)
		}
	})
}
