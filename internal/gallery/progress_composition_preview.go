package gallery

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type progressCompositionPreviewState struct {
	sourceRecipePicker
	values map[string]*ui.Signal[float64]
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

func (p *progressCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-progress", "Progress compositions", "Progress configuration",
		"Progress language", progressCompositionRecipes, p.draw)
}

func (p *progressCompositionPreviewState) draw() {
	c := ui.Current()
	switch signalField(&p.recipe).Peek() {
	case "demo":
		frame := ui.Column().Style(s.Width(s.Percent(60)), s.MinWidth(0), s.AlignSelf(s.Center))
		value := ui.NewSignal(float64(13))
		cancel := c.After(500*time.Millisecond, func() { value.Set(66) })
		ui.OnCleanup(cancel)
		frame.Children(func() {
			display.Progress(value, display.ProgressProps{Label: tr("Loading progress"), Range: &display.ProgressRange{Max: 100}})
		})
	case "usage":
		sourceProgress(33, tr("Progress")).Root.Style(s.MaxWidth(384), s.AlignSelf(s.Center))
	case "label", "create-label", "rtl":
		label, value := "Upload progress", "56%"
		if signalField(&p.recipe).Peek() == "rtl" {
			switch signalField(&p.language).Peek() {
			case "ar":
				label, value = "تقدم الرفع", "٥٦%"
			case "he":
				label = "התקדמות העלאה"
			}
		}
		display.ProgressWith(56, display.ProgressProps{Label: label, ValueText: value, Range: &display.ProgressRange{Max: 100}}, display.ProgressSlots{
			Label: display.ProgressLabel, Value: display.ProgressValue,
		}).Root.Style(s.MaxWidth(384), s.AlignSelf(s.Center))
	case "controlled", "create-controlled":
		p.controlled()
	case "create-bar":
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
			for _, value := range []int{0, 25, 50, 75, 100} {
				sourceProgress(float64(value), tr("Progress")+" "+strconv.Itoa(value)+"%")
			}
		})
	case "create-upload":
		progressUploadList()
	}
}

func sourceProgress(value float64, label string) display.ProgressParts {
	return display.ProgressWith(value, display.ProgressProps{Label: label, Range: &display.ProgressRange{Max: 100}}, display.ProgressSlots{})
}

func (p *progressCompositionPreviewState) controlled() {

	if p.values == nil {
		p.values = make(map[string]*ui.Signal[float64])
	}
	value := p.values[signalField(&p.recipe).Peek()]
	if value == nil {
		value = ui.NewSignal(float64(50))
		p.values[p.recipe.Peek()] = value
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(384), s.AlignSelf(s.Center), s.Gap(16)).Children(func() {
		display.ProgressWith(value.Get, display.ProgressProps{Label: tr("Controlled progress"), Range: &display.ProgressRange{Max: 100}}, display.ProgressSlots{})
		control.Slider(value, control.SliderProps{Min: 0, Max: 100, Step: 1, Label: tr("Adjust source progress")}).Key("slider")
	})
}

func progressUploadList() {
	files := []struct {
		name, remaining string
		amount          float64
	}{
		{"document.pdf", "2m 30s", 45},
		{"presentation.pptx", "45s", 78},
		{"spreadsheet.xlsx", "5m 12s", 12},
		{"image.jpg", "Complete", 100},
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(560), s.AlignSelf(s.Center), s.Gap(8)).Role(ui.RoleList).Label(tr("File Upload List")).Children(func() {
		for _, file := range files {
			display.Item(display.ItemProps{
				Key: file.name, Size: display.ItemExtraSmall,
				Media: &display.ItemMediaProps{Icon: outlined.Description(), IconSize: 20},
				Content: func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
						display.ItemTitle(file.name).Style(s.Grow(1), s.MinWidth(96), s.MaxWidth(s.Percent(100)))
						parts := sourceProgress(file.amount, file.name)
						parts.Root.Style(s.Width(128), s.MaxWidth(s.Percent(100)), s.NoShrink(true))
						parts.Track.Description(file.remaining)
					})
				},
				Actions: func() {
					ui.Text(file.remaining).Style(s.Width(64), s.SingleLine(true), s.TextAlign(s.End), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
				},
			}).Style(s.Padding(0, 0, 0, 0)).Role(ui.RoleListItem)
		}
	})
}
