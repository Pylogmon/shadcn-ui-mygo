package gallery

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Only application values survive a build. Native thumbs own pointer capture,
// keyboard focus and accessibility; no frame Context or Element is retained.
type sliderCompositionPreviewState struct {
	ready, native    bool
	recipe, language *ui.Signal[string]
	popupError       *ui.Signal[string]
	drafts           map[string]*sliderCompositionDraft
}

type sliderCompositionDraft struct {
	values   *ui.Signal[[]float64]
	vertical [2]*ui.Signal[float64]
	changes  int
}

var sliderCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Basic (docs)"},
	{Value: "range", Label: "Range (docs)"},
	{Value: "multiple", Label: "Multiple thumbs (docs)"},
	{Value: "vertical", Label: "Vertical pair (docs)"},
	{Value: "controlled", Label: "Controlled temperature (docs)"},
	{Value: "disabled", Label: "Disabled (docs)"},
	{Value: "rtl", Label: "RTL slider"},
	{Value: "create-basic", Label: "Create: Basic"},
	{Value: "create-range", Label: "Create: Range"},
	{Value: "create-multiple", Label: "Create: Multiple thumbs"},
	{Value: "create-vertical", Label: "Create: Vertical pair"},
	{Value: "create-controlled", Label: "Create: Controlled temperature"},
	{Value: "create-disabled", Label: "Create: Disabled"},
}

func (p *sliderCompositionPreviewState) initialize(native bool) {
	if p.ready {
		return
	}
	p.ready, p.native = true, native
	p.recipe, p.language = ui.NewSignal("demo"), ui.NewSignal("ar")
	p.popupError = ui.NewSignal("")
	p.drafts = map[string]*sliderCompositionDraft{}
}

func (p *sliderCompositionPreviewState) draft() *sliderCompositionDraft {
	recipe := p.recipe.Peek()
	if draft := p.drafts[recipe]; draft != nil {
		return draft
	}
	values := []float64{75}
	switch strings.TrimPrefix(recipe, "create-") {
	case "basic", "disabled":
		values = []float64{50}
	case "range":
		values = []float64{25, 50}
	case "multiple":
		values = []float64{10, 20, 70}
	case "controlled":
		values = []float64{.3, .7}
	}
	draft := &sliderCompositionDraft{values: newSignalValue(values), vertical: [2]*ui.Signal[float64]{ui.NewSignal(50.0), ui.NewSignal(25.0)}}
	p.drafts[recipe] = draft
	return draft
}

func (p *sliderCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) {
	if native {
		control.NativeSelect(value, props)
	} else if _, err := previewSelect(h, key, value, props); err != nil {
		p.popupError.Set(err.Error())
	}
}

func (p *sliderCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.initialize(native)
	if p.native != native {
		if h != nil {
			h.Close("source-slider-config")
			h.Close("source-slider-language")
		}
		p.native = native
		p.popupError.Set("")
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Slider compositions")}, display.CardSlots{
		Title: tr("Slider compositions"), Description: tr("Source single, range and multiple native thumbs, vertical pairs and controlled temperature values."),
		Content: func() {
			p.choose(h, native, "source-slider-config", p.recipe, control.SelectProps{Label: tr("Slider configuration"), Options: localizedOptions(sliderCompositionRecipes)})
			ui.Show(func() bool { return p.recipe.Get() == "rtl" }, func() {
				p.choose(h, native, "source-slider-language", p.language, control.SelectProps{Label: tr("Slider language"), Options: localizedOptions(statusLanguages())})
			})
			ui.DynamicOn(func() [2]string {
				recipe := p.recipe.Get()
				if recipe == "rtl" {
					return [2]string{recipe, p.language.Get()}
				}
				return [2]string{recipe, ""}
			}, func(current [2]string) {
				preview := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center))
				if current[0] == "rtl" {
					preview.Direction(childDirection(current[1]))
				}
				preview.Children(func() { p.draw(current[0]) })
			})
			ui.Show(func() bool { return p.popupError.Get() != "" }, func() {
				ui.Text(p.popupError).Role(ui.RoleAlert).Style(s.TextColor(theme.TokensOf().Destructive))
			})
		},
	})
}

func (p *sliderCompositionPreviewState) draw(recipe string) {
	draft := p.draft()
	kind := strings.TrimPrefix(recipe, "create-")
	container := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12))
	if !strings.HasPrefix(recipe, "create-") {
		container.Style(s.MaxWidth(320))
	}
	container.Children(func() {
		if kind == "vertical" {
			row := ui.Row().Style(s.Gap(24), s.Align(s.Center), s.AlignSelf(s.Center))
			if recipe == "vertical" {
				row.Style(s.Width(s.Fill), s.Justify(s.Center))
			}
			row.Children(func() {
				for i, label := range []string{"Vertical slider 1", "Vertical slider 2"} {
					control.Slider(signalField(&draft.vertical[i]), control.SliderProps{Label: tr(label), Max: 100, Step: 1, LargeStep: 10, Vertical: true}).Key(i).Style(s.Height(160)).OnChange(func() {
						draft.changes++
					})
				}
			})
			return
		}
		props := control.SliderProps{Label: tr("Slider"), Max: 100, Step: 1, LargeStep: 10, Disabled: kind == "disabled",
			ThumbCollision: control.SliderThumbPush}
		if kind == "controlled" {
			props.Label, props.Max, props.Step = tr("Temperature"), 1, .1
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
				control.Label(props.Label)
				ui.Box().Style(s.Grow(1))
				ui.Text(func() string { return sliderSourceTemperature(draft.values.Get()) }).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
			})
		} else if kind == "range" {
			props.Step = 5
		} else if kind == "multiple" {
			props.Step = 10
		}
		control.SliderValues(draft.values, props).OnChange(func() {
			draft.changes++
		})
	})
}

func sliderSourceTemperature(values []float64) string {
	parts := make([]string, len(values))
	for i, value := range values {
		// Source values are tenths; avoid displaying binary roundoff from the
		// native numeric step calculation as extra decimal digits.
		parts[i] = strconv.FormatFloat(math.Round(value*10)/10, 'f', -1, 64)
	}
	return strings.Join(parts, ", ")
}
