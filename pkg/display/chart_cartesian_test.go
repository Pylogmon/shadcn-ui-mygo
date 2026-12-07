package display

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func cartesianPtr[T any](v T) *T { return &v }

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestChartCartesianSignedInnerMarginsAndScopedTickContent(t *testing.T) {
	selected := ui.NewSignal(-1)
	seenRaw := false
	p := ChartProps{Label: "Inset plot", Height: 260, HideTooltip: true, Selected: selected, Labels: []string{"January", "February"}, Series: []ChartSeries{{Name: "Count", Values: []float64{20, 40}}}, Cartesian: ChartCartesianProps{HideValueAxis: true, HideCategoryAxis: true, HideGrid: true, Margin: &ChartInsets{Top: 12, Right: 20, Bottom: 14, Left: -10}}}
	r, update := mutableChartTester(&p, 600, 400)
	area := horizontalChartAccess(t, r, p.Label).Bounds
	horizontalNear(t, area.X, 10)
	horizontalNear(t, area.Y, 32)
	horizontalNear(t, area.W, 550)
	horizontalNear(t, area.H, 234)
	p.Cartesian.HideValueAxis = false
	p.Cartesian.ValueTickCount = 3
	p.Cartesian.ValueTickMargin = cartesianPtr(float32(17))
	p.Cartesian.TickContent = func(tick ChartAxisTick) {
		if !tick.Category && tick.Value == 40 {
			seenRaw = true
		}
		ui.Text("tick " + tick.Label).Style(s.NoWrap(true))
	}
	update()
	r.Frame()
	if !seenRaw || !r.HasText("tick 40") {
		t.Fatal("current-build tick content did not receive original numeric tick")
	}
	r.Click(p.Label)
	r.Key(0, ui.KeyHome)
	if selected.Get() != 0 || horizontalChartAccess(t, r, p.Label).Value != "January, Count: 20" {
		t.Fatal("inner layout/formatting changed native raw inspection")
	}
}

func TestChartCartesianNativeBarCornersLabelsAndGroupGap(t *testing.T) {
	selected := ui.NewSignal(-1)
	p := ChartProps{Label: "Labeled groups", Height: 260, HideTooltip: true, Selected: selected, Labels: []string{"Jan", "Feb"}, Series: []ChartSeries{{Name: "A", Values: []float64{40, 20}, Color: s.RGB(220, 30, 30), Style: ChartSeriesStyle{BarRadius: &ChartCornerRadii{TopLeft: 14, TopRight: 14}, Labels: []ChartLabelProps{{Offset: cartesianPtr(float32(8)), Formatter: func(d ChartDatum) string { return "raw " + d.Label }}}}}, {Name: "B", Values: []float64{30, 10}, Color: s.RGB(20, 40, 220)}}, Cartesian: ChartCartesianProps{HideValueAxis: true, HideCategoryAxis: true, HideGrid: true, GroupGap: cartesianPtr(float32(6))}}
	r, update := mutableChartTester(&p, 600, 400)
	r.Frame()
	a := horizontalChartMark(t, r, "A Jan: 40")
	b := horizontalChartMark(t, r, "B Jan: 30")
	horizontalNear(t, b.X-(a.X+a.W), 6)
	if color := r.Image().RGBAAt(int(a.X+1), int(a.Y+1)); color.R > 180 && color.G < 100 {
		t.Fatal("top-left corner did not round")
	}
	if color := r.Image().RGBAAt(int(a.X+1), int(a.Y+a.H-2)); color.R < 180 || color.G > 100 {
		t.Fatal("square bottom-left corner was rounded")
	}
	if !r.HasText("raw Jan") || !r.HasText("raw Feb") {
		t.Fatal("public label formatter did not build native text")
	}
	p.Orientation = ChartHorizontal
	p.Series[0].Style.Labels = []ChartLabelProps{{Position: ChartLabelInsideLeft, Offset: cartesianPtr(float32(8)), Formatter: func(d ChartDatum) string { return d.Label }}, {Position: ChartLabelRight, Offset: cartesianPtr(float32(8))}}
	update()
	r.Frame()
	a = horizontalChartMark(t, r, "A Jan: 40")
	b = horizontalChartMark(t, r, "B Jan: 30")
	horizontalNear(t, b.Y-(a.Y+a.H), 6)
	if !r.HasText("40") {
		t.Fatal("horizontal right value label missing")
	}
	selected.Set(0)
	cursorColor := s.RGB(90, 120, 90)
	p.Cartesian.Cursor = &ChartCursorProps{Band: true, Color: &cursorColor}
	update()
	r.Frame()
	area := horizontalChartAccess(t, r, p.Label).Bounds
	if got := r.Image().RGBAAt(int(area.X+area.W*.9), int(a.Y+a.H+3)); got.R != 90 || got.G != 120 || got.B != 90 {
		t.Fatalf("category cursor did not fill behind grouped marks: %v", got)
	}
}

func TestChartCartesianGradientAndCustomMarkSnapshots(t *testing.T) {
	{
		// Compare public Chart paint to direct native paint on the same
		// background. An existing alpha is multiplied only by FillOpacity.
		color := s.RGBA(200, 20, 40, .5)
		style := ChartSeriesStyle{}
		reference := func() { ui.Box().Style(s.Width(400), s.Height(100), s.Background(color)) }
		pixels := ui.NewTester(func() {
			c := ui.Current()
			theme.Apply()
			c.DisableAnimations()
			c.Root().Style(s.Background(s.RGB(255, 255, 255)))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				Chart(ChartProps{Height: 100, Labels: []string{"One"}, Series: []ChartSeries{{Name: "Value", Values: []float64{10}, Color: color, Style: style}}, Cartesian: ChartCartesianProps{HideCategoryAxis: true, HideValueAxis: true, HideGrid: true}})
				reference()
			})
		}, 400, 220)
		img := pixels.Image()
		if got, want := img.RGBAAt(200, 80), img.RGBAAt(200, 180); got != want {
			t.Errorf("default translucent bar differs from same native color: got%v reference%v", got, want)
		}
		style = ChartSeriesStyle{FillOpacity: cartesianPtr(float32(.4)), Gradient: &ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: s.RGBA(200, 20, 40, .8), At: .05}, {Color: s.RGBA(200, 20, 40, .1), At: .95}}}}
		reference = func() {
			ui.Box().Style(s.Width(400), s.Height(100), ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{{Color: s.RGBA(200, 20, 40, .32), At: .05}, {Color: s.RGBA(200, 20, 40, .04), At: .95}}}))
		}
		pixels.Frame()
		img = pixels.Image()
		for _, y := range []int{10, 90} {
			if got, want := img.RGBAAt(200, y), img.RGBAAt(200, y+100); got != want {
				t.Errorf("gradient stop alpha times fill opacity differs at y%d: got%v reference%v", y, got, want)
			}
		}
	}
	col := s.RGB(220, 20, 20)
	blue := s.RGB(20, 20, 220)
	selected := ui.NewSignal(1)
	bars, dots := 0, 0
	p := ChartProps{Kind: AreaChart, Label: "Paint snapshot", Height: 240, Selected: selected, HideTooltip: true, Labels: []string{"A", "B", "C"}, Series: []ChartSeries{{Name: "Value", Values: []float64{100, 100, 100}, Color: col, Style: ChartSeriesStyle{FillOpacity: cartesianPtr(float32(1)), StrokeWidth: cartesianPtr(float32(0)), Gradient: &ui.LinearGradient{Angle: 180, From: col, To: blue}}}}, Cartesian: ChartCartesianProps{PointScale: true, HideValueAxis: true, HideCategoryAxis: true, HideGrid: true, HideCursor: true}}
	r, update := mutableChartTester(&p, 600, 400)
	area := horizontalChartAccess(t, r, p.Label).Bounds
	top := r.Image().RGBAAt(int(area.X+area.W/2), int(area.Y+30))
	bottom := r.Image().RGBAAt(int(area.X+area.W/2), int(area.Y+area.H-30))
	if top.R < top.B || bottom.B < bottom.R {
		t.Fatalf("actual area gradient not vertical: %v %v", top, bottom)
	}
	paint := chartCartesianStyle(p, 0, col)
	p.Series[0].Style.Gradient.From = s.RGB(0, 200, 0)
	if paint.gradient.From != col {
		t.Fatal("retained paint borrowed mutable app gradient")
	}
	p.Kind = BarChart
	p.Series[0].Style.BarContent = func(d ChartDatum, e ui.Element) {
		bars++
		if d.Value != 100 {
			t.Fatal("custom bar got animation-scaled value")
		}
		e.Style(s.BorderWidth(3), s.BorderColor(blue))
	}
	update()
	r.Frame()
	if bars < 3 {
		t.Fatal("native bar customization not connected")
	}
	p.Kind = LineChart
	p.Cartesian.Curve = ChartCurveNatural
	p.Series[0].Style.Dots = &ChartDotProps{Radius: 10, Content: func(d ChartDatum, e ui.Element) { dots++; e.Style(s.Background(blue)).Label("dot " + d.Label) }}
	p.Series[0].Style.ActiveDot = &ChartDotProps{Disabled: true}
	update()
	r.Frame()
	dot := horizontalChartMark(t, r, "dot B")
	horizontalNear(t, dot.W, 21)
	if dots < 3 {
		t.Fatal("custom idle dots did not build")
	}
}

func TestChartCartesianNewCurvesAnimateAndExposeLatestRawData(t *testing.T) {
	selected := ui.NewSignal(1)
	labels := 0
	p := ChartProps{Kind: LineChart, Label: "Animated natural", Height: 240, Selected: selected, Labels: []string{"A", "B", "C"}, Series: []ChartSeries{{Name: "Value", Values: []float64{10, 30, 20}, Style: ChartSeriesStyle{Dots: &ChartDotProps{Radius: 5}, Labels: []ChartLabelProps{{Content: func(d ChartDatum) { labels++; ui.Text("done " + d.Label) }}}}}}, Cartesian: ChartCartesianProps{Curve: ChartCurveNatural, PointScale: true, HideValueAxis: true, HideCategoryAxis: true, HideGrid: true}}
	props := ui.NewSignalFunc(p, nil)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() { ChartFrom(props.Get) })
	}, 600, 380)
	if labels != 0 || r.HasText("done A") {
		t.Fatal("data labels appeared during path entrance")
	}
	r.Advance(750 * time.Millisecond)
	before := append([]uint8(nil), r.Image().Pix...)
	p.Series[0].Values = []float64{40, 60, 15}
	props.Set(p)
	r.Frame()
	if horizontalChartAccess(t, r, p.Label).Value != "B, Value: 60" || !r.HasText("60") {
		t.Fatal("animation exposed interpolated data to tooltip/AX")
	}
	r.Advance(2 * time.Second)
	if labels < 3 || !r.HasText("done A") {
		t.Fatal("labels did not appear after data animation")
	}
	if slices.Equal(before, r.Image().Pix) {
		t.Fatal("actual curve pixels did not update")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	p.Cartesian.Curve = ChartCurveStep
	p.Series[0].Values = []float64{20, 40, 10}
	props.Set(p)
	r.Frame()
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reduced-motion curve did not settle")
	}
}

func TestChartCartesianMissingNaturalRunsAndNativeDateTickBudget(t *testing.T) {
	points := []chartGeometryDatum{{valid: true, v: [4]float64{0, 0}}, {valid: true, v: [4]float64{.2, .5}}, {}, {valid: true, v: [4]float64{.8, .5}}, {valid: true, v: [4]float64{1, 0}}}
	want := 2 * math.Hypot(100, 150)
	if math.Abs(chartCurveLengthFor(ui.Rect{W: 500, H: 300}, points, ChartCurveNatural)-want) > .001 {
		t.Fatal("missing natural observations were connected")
	}
	p := ChartProps{Kind: LineChart, Label: "Date budget", Labels: make([]string, 90), Series: []ChartSeries{{Values: make([]float64, 90)}}, Cartesian: ChartCartesianProps{PointScale: true, HideValueAxis: true, CategoryMinTickGap: cartesianPtr(float32(32))}}
	for i := range p.Labels {
		p.Labels[i] = time.Date(2024, 4, 1+i, 0, 0, 0, 0, time.UTC).Format("Jan 2")
		p.Series[0].Values[i] = float64(i)
	}
	r := horizontalChartTester(&p)
	count := 0
	last := ""
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleText && a.Name != "" {
			count++
			last = a.Name
		}
	}
	if count < 3 || count > 15 || !r.HasText(p.Labels[89]) {
		t.Fatalf("date ticks not thinned with preserved end: n%d last%s", count, last)
	}
}
