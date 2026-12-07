package gallery

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func resizablePreviewTester(p *resizableCompositionPreviewState, width int, palette *theme.Tokens) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			p.view(nil, true)
		})
	}, float32(width), 420, ui.TesterOptions{ReduceMotion: true})
}

func TestCreatorResizableSourceConfigurations(t *testing.T) {
	var p resizableCompositionPreviewState
	r := resizablePreviewTester(&p, 580, theme.Preset("blue", false))
	for _, fixture := range []struct {
		recipe, pane, splitter string
		now                    float64
		vertical, nested       bool
	}{
		{"Resizable demo (docs)", "One", "Resize One", 50, true, true},
		{"Resizable usage (docs)", "One", "Resize One", 50, true, false},
		{"Vertical Resizable (docs)", "Header", "Resize Header", 25, false, false},
		{"Resizable with Handle (docs)", "Sidebar", "Resize Sidebar", 25, true, false},
		{"Translated Resizable", "واحد", "تغيير حجم واحد", 50, true, true},
		{"Create: Horizontal Resizable", "Sidebar", "Resize Sidebar", 25, true, false},
		{"Create: Vertical Resizable", "Header", "Resize Header", 25, false, false},
		{"Create: Resizable with Handle", "Sidebar", "Resize Sidebar", 25, true, false},
		{"Create: Nested Resizable", "One", "Resize One", 50, true, true},
		{"Create: Controlled Resizable", "Left panel", "Resize Left panel", 30, true, false},
	} {
		chooseRouteComposition(t, r, "Resizable configuration", fixture.recipe)
		handle := routeCompositionAccess(t, r, ui.RoleSplitter, fixture.splitter)
		if handle.Now != fixture.now || handle.Step != 5 || handle.Vertical != fixture.vertical || !handle.Focusable ||
			len(handle.Controls) != 1 || handle.Controls[0] != fixture.pane {
			t.Fatalf("%q splitter: %+v", fixture.recipe, handle)
		}
		count := 0
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleSplitter {
				count++
			}
		}
		if count != 1 && !fixture.nested || count != 2 && fixture.nested {
			t.Fatalf("%q built %d splitters", fixture.recipe, count)
		}
	}

	chooseRouteComposition(t, r, "Resizable configuration", "Resizable demo (docs)")
	group := routeCompositionAccess(t, r, ui.RoleGroup, "Resizable panels").Bounds
	if group.W != 384 || group.H != 200 {
		t.Fatalf("docs panel group size %v", group)
	}
	for _, label := range []string{"One", "Two", "Three"} {
		pane := routeCompositionAccess(t, r, ui.RoleGroup, label).Bounds
		text, ok := r.Find(label)
		if !ok || math.Abs(float64(pane.X+pane.W/2-text.X-text.W/2)) > 1 || math.Abs(float64(pane.Y+pane.H/2-text.Y-text.H/2)) > 1 {
			t.Fatalf("%q not centered in its pane: pane=%v text=%v", label, pane, text)
		}
	}
	popupCompositionSnapshot(t, r, "resizable-docs-nested")
}

func TestCreatorResizableSourceDragAndControlledValues(t *testing.T) {
	var p resizableCompositionPreviewState
	r := resizablePreviewTester(&p, 560, theme.Preset("blue", false))
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Resizable configuration", label)
	}
	splitter := func(label string) ui.AccessInfo {
		t.Helper()
		return routeCompositionAccess(t, r, ui.RoleSplitter, label)
	}
	drag := func(label string, dx, dy float32) {
		t.Helper()
		b := splitter(label).Bounds
		x, y := b.X+b.W/2, b.Y+b.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		r.MoveTo(ui.Point{X: x + dx, Y: y + dy})
		r.Release(ui.Point{X: x + dx, Y: y + dy})
		r.Frame()
	}
	choose("Create: Nested Resizable")
	outer, inner := splitter("Resize One"), splitter("Resize Two")
	drag("Resize Two", 0, 40)
	if moved := splitter("Resize Two"); moved.Bounds.Y <= inner.Bounds.Y+38 || moved.Now <= 43 || splitter("Resize One").Now != 50 {
		t.Fatalf("inner drag did not resize independently: before=%+v after=%+v", inner, moved)
	}
	retainedInner := splitter("Resize Two").Now
	drag("Resize One", 40, 0)
	if moved := splitter("Resize One"); moved.Bounds.X <= outer.Bounds.X+38 || splitter("Resize Two").Now != retainedInner {
		t.Fatalf("outer drag changed inner ratio: before=%+v after=%+v inner=%+v", outer, moved, splitter("Resize Two"))
	}
	retainedOuter := splitter("Resize One").Now
	choose("Resizable demo (docs)")
	if demoOuter, demoInner := splitter("Resize One").Now, splitter("Resize Two").Now; demoOuter != 50 || demoInner != 25 {
		t.Fatalf("Create nesting changed the docs demo: configuration=%q outer=%g inner=%g", p.recipe, demoOuter, demoInner)
	}
	choose("Create: Nested Resizable")
	if splitter("Resize One").Now != retainedOuter || splitter("Resize Two").Now != retainedInner {
		t.Fatal("nested configuration lost its two independent sizes")
	}

	choose("Create: Controlled Resizable")
	h := splitter("Resize Left panel")
	if h.Now != 30 || h.Min != 20 || h.Max != 70 || !r.HasText("30%") || !r.HasText("70%") {
		t.Fatalf("controlled default values or range: %+v", h)
	}
	clickRouteComposition(t, r, ui.RoleSplitter, "Resize Left panel")
	r.Key(0, ui.KeyRight)
	if h = splitter("Resize Left panel"); h.Now != 35 || !h.Focused || !r.HasText("35%") || !r.HasText("65%") {
		t.Fatalf("controlled keyboard edit: %+v", h)
	}
	r.Key(0, ui.KeyHome)
	if h = splitter("Resize Left panel"); h.Now != 20 || !r.HasText("20%") || !r.HasText("80%") {
		t.Fatalf("controlled minimum: %+v", h)
	}
	drag("Resize Left panel", 450, 0)
	if h = splitter("Resize Left panel"); h.Now != 70 || !r.HasText("70%") || !r.HasText("30%") {
		t.Fatalf("controlled captured drag and maximum: %+v", h)
	}
	choose("Vertical Resizable (docs)")
	h = splitter("Resize Header")
	clickRouteComposition(t, r, ui.RoleSplitter, "Resize Header")
	r.Key(0, ui.KeyDown)
	if moved := splitter("Resize Header"); moved.Now != 30 || moved.Bounds.Y <= h.Bounds.Y {
		t.Fatalf("vertical key did not move the horizontal splitter: %+v", moved)
	}
	choose("Create: Controlled Resizable")
	if h = splitter("Resize Left panel"); h.Now != 70 || !r.HasText("70%") || !r.HasText("30%") {
		t.Fatalf("controlled configuration lost state on return: %+v", h)
	}
	popupCompositionSnapshot(t, r, "resizable-create-controlled")
}

func TestCreatorResizableNativeLengthConstraints(t *testing.T) {
	var p resizableCompositionPreviewState
	r := resizablePreviewTester(&p, 560, theme.Light())
	chooseRouteComposition(t, r, "Resizable configuration", "Native length constraints")
	width := func() float32 {
		return routeCompositionAccess(t, r, ui.RoleGroup, "Inspector").Bounds.W
	}
	if w := width(); w != 160 || !r.HasText("160 DIP") {
		t.Fatalf("native default width=%g", w)
	}
	h := routeCompositionAccess(t, r, ui.RoleSplitter, "Resize Inspector").Bounds
	x, y := h.X+h.W/2, h.Y+h.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 350, Y: y})
	r.Release(ui.Point{X: x + 350, Y: y})
	if w := width(); w != 240 || !r.HasText("240 DIP") {
		t.Fatalf("native maximum width=%g", w)
	}
	r.Key(0, ui.KeyHome)
	if w := width(); w != 96 || !r.HasText("96 DIP") {
		t.Fatalf("native minimum width=%g", w)
	}
}

func TestCreatorResizableSourceRTLAndHandlePixels(t *testing.T) {
	var p resizableCompositionPreviewState
	palette := theme.Preset("blue", true)
	r := resizablePreviewTester(&p, 490, palette)
	paint := theme.Composite(palette.Border, palette.Card)
	border := color.RGBA{R: paint.R, G: paint.G, B: paint.B, A: paint.A}
	for _, fixture := range []struct {
		recipe, splitter  string
		present, vertical bool
	}{
		{"Create: Horizontal Resizable", "Resize Sidebar", false, true},
		{"Create: Resizable with Handle", "Resize Sidebar", true, true},
		{"Create: Nested Resizable", "Resize Two", false, false},
		{"Resizable demo (docs)", "Resize Two", true, false},
	} {
		chooseRouteComposition(t, r, "Resizable configuration", fixture.recipe)
		b := routeCompositionAccess(t, r, ui.RoleSplitter, fixture.splitter).Bounds
		x, y := int(b.X+b.W/2), int(b.Y+b.H/2)
		img := r.Image()
		xInside, yInside, xOutside, yOutside := x+8, y+1, x+16, y+1
		if fixture.vertical {
			xInside, yInside, xOutside, yOutside = x+1, y+8, x+1, y+16
		}
		if inside, outside := img.RGBAAt(xInside, yInside), img.RGBAAt(xOutside, yOutside); (inside == border) != fixture.present || outside == border {
			t.Fatalf("%q handle with bounds %v: inside=%v outside=%v wantBorder=%t border=%v", fixture.recipe, b, inside, outside, fixture.present, border)
		}
	}

	r.Resize(240, 420)
	chooseRouteComposition(t, r, "Resizable configuration", "Translated Resizable")
	first := routeCompositionAccess(t, r, ui.RoleGroup, "واحد").Bounds
	inner := routeCompositionAccess(t, r, ui.RoleGroup, "اثنان").Bounds
	h := routeCompositionAccess(t, r, ui.RoleSplitter, "تغيير حجم واحد")
	if first.X <= inner.X || first.X+first.W > 240 || inner.X < 0 || !r.HasText("ثلاثة") {
		t.Fatalf("narrow Arabic panes: first=%v nested=%v", first, inner)
	}
	clickRouteComposition(t, r, ui.RoleSplitter, "تغيير حجم واحد")
	palette.Style = theme.StyleSera
	r.Frame()
	styled := routeCompositionAccess(t, r, ui.RoleSplitter, "تغيير حجم واحد")
	if !styled.Focused || styled.Now != h.Now || styled.Bounds.X != h.Bounds.X || styled.Bounds.W != h.Bounds.W || styled.Bounds.H != h.Bounds.H {
		t.Fatalf("restyling the narrow RTL splitter changed its focus or layout: before=%+v after=%+v", h, styled)
	}
	r.Key(0, ui.KeyLeft)
	h2 := routeCompositionAccess(t, r, ui.RoleSplitter, "تغيير حجم واحد")
	if h2.Now != 55 || h2.Bounds.X >= h.Bounds.X {
		t.Fatalf("RTL Left did not grow the right pane: before=%+v after=%+v", h, h2)
	}
	popupCompositionSnapshot(t, r, "resizable-rtl-arabic-dark-narrow")
	chooseRouteComposition(t, r, "Resizable language", "עברית")
	if h = routeCompositionAccess(t, r, ui.RoleSplitter, "שינוי גודל אחד"); h.Now != 55 || h.Bounds.X != h2.Bounds.X || !r.HasText("שלושה") {
		t.Fatalf("Hebrew lost retained RTL layout or content: %+v", h)
	}
	popupCompositionSnapshot(t, r, "resizable-rtl-hebrew-dark-narrow")
	chooseRouteComposition(t, r, "Resizable language", "English")
	first = routeCompositionAccess(t, r, ui.RoleGroup, "One").Bounds
	inner = routeCompositionAccess(t, r, ui.RoleGroup, "Two").Bounds
	if h = routeCompositionAccess(t, r, ui.RoleSplitter, "Resize One"); h.Now != 55 || first.X >= inner.X || !r.HasText("Three") {
		t.Fatalf("switching to English did not retain or mirror the layout: first=%v inner=%v splitter=%+v", first, inner, h)
	}
}
