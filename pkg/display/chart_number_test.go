package display

import (
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

func TestChartNumberFormattingUsesRegionAndPreservesFormatterPrecedence(t *testing.T) {
	const measuredValue = 12345.6789
	selected := ui.NewSignal(0)
	var payload ChartTooltipData
	props := ChartProps{
		Label: "Regional chart", Orientation: ChartHorizontal, Selected: selected,
		Labels: []string{"First"}, Series: []ChartSeries{{Name: "Total", Values: []float64{measuredValue}}},
	}
	props.TooltipContent = func(data ChartTooltipData) {
		payload = data
		ChartTooltip(data)
	}
	settings := ui.NewSignalFunc(props, nil)
	r := ui.NewTesterWith(func() {
		ChartFrom(settings.Get)
	}, 560, 300, ui.TesterOptions{ReduceMotion: true})
	r.SetLocale("en-US")
	if !r.HasText("12,345.679") || !r.HasText("10,000") {
		t.Fatalf("English grouping and decimal precision did not reach the tooltip and axis: %q", r.Texts())
	}
	r.SetRegion(i18n.Region{Locale: "de-DE"})
	if !r.HasText("12.345,679") || !r.HasText("10.000") || horizontalChartAccess(t, r, props.Label).Value != "First, Total: 12.345,679" {
		t.Fatalf("format-region change missed visible or accessible values: %q", r.Texts())
	}
	if payload.Index != 0 || len(payload.Items) != 1 || len(payload.Payload) != 1 || payload.Items[0].Value != measuredValue || payload.Payload[0].Value != measuredValue {
		t.Fatalf("formatting changed the raw tooltip payload: %+v", payload)
	}
	r.SetRegion(i18n.Region{Locale: "fa-IR"})
	if !r.HasText("۱۲٬۳۴۵٫۶۷۹") || !r.HasText("۱۰٬۰۰۰") {
		t.Fatalf("native numbering system did not reach the chart: %q", r.Texts())
	}
	r.SetRegion(i18n.Region{Locale: "fa-IR-u-nu-latn"})
	if !r.HasText("12,345.679") {
		t.Fatalf("explicit numbering-system preference did not reach the tooltip: %q", r.Texts())
	}
	props.FormatValue = func(float64) string { return "custom measurement" }
	settings.Set(props)
	r.Frame()
	if !r.HasText("custom measurement") || horizontalChartAccess(t, r, props.Label).Value != "First, Total: custom measurement" || r.HasText("10,000") {
		t.Fatalf("top-level override did not win over regional defaults: %q", r.Texts())
	}
	props.Cartesian.FormatValue = func(float64) string { return "axis override" }
	settings.Set(props)
	r.Frame()
	if !r.HasText("axis override") || !r.HasText("custom measurement") {
		t.Fatalf("axis override changed the tooltip or was ignored: %q", r.Texts())
	}
}

func TestChartRegionalLabelsRetainNativePrecision(t *testing.T) {
	for _, test := range []struct{ raw, want string }{
		{"0.050", "0,050"}, {"-12345.00", "-12.345,00"}, {"1.25e-09", "1,25e-09"},
		{"-1.5e+200 × 3e-07", "-1,5e+200 × 3e-07"},
	} {
		if got := chartNumberLabel("de-DE", test.raw); got != test.want {
			t.Errorf("displaying %q got %q, want %q", test.raw, got, test.want)
		}
	}
}

func TestChartPolarAxisLocalizesItsDefaultAndAllowsAnOverride(t *testing.T) {
	p := ChartProps{
		Kind: RadarChart, Height: 250, MaxValue: 50000, HideTooltip: true,
		Labels: []string{"A", "B", "C"}, Series: []ChartSeries{{Values: []float64{5000, 12000, 40000}}},
		Polar: &ChartPolarProps{RadiusAxis: &ChartPolarRadiusAxisProps{}},
	}
	settings := ui.NewSignalFunc(p, nil)
	r := ui.NewTesterWith(func() { ChartFrom(settings.Get) }, 500, 300,
		ui.TesterOptions{ReduceMotion: true})
	r.SetLocale("de-DE")
	if !r.HasText("12.500") || !r.HasText("50.000") {
		t.Fatalf("polar ticks did not follow the display locale: %q", r.Texts())
	}
	p.Polar = &ChartPolarProps{RadiusAxis: &ChartPolarRadiusAxisProps{Formatter: func(float64) string { return "radius override" }}}
	settings.Set(p)
	r.Frame()
	if !r.HasText("radius override") || r.HasText("12.500") {
		t.Fatalf("custom polar tick formatter did not take precedence: %q", r.Texts())
	}
}
