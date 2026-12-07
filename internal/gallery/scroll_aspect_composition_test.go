package gallery

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorScrollAreaSourceWorkflow(t *testing.T) {
	var p scrollAreaCompositionPreviewState
	r := ui.NewTesterWith(func() {
		palette := theme.Preset("blue", false)
		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			p.view(nil, true)
		})
	}, 520, 650, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Scroll Area configuration", label)
	}
	for _, recipe := range scrollAreaCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source configuration %q opened %q", recipe.Label, p.recipe)
		}
	}
	choose("Release Tags (docs)")
	tags := routeCompositionAccess(t, r, ui.RoleScroll, "Tags")
	if !tags.Focusable || tags.Bounds.W != 190 || tags.Bounds.H != 286 || p.positions["demo"].MaxY() <= 0 {
		t.Fatalf("source tag viewport lost its keyboard target or size: %+v", tags)
	}
	if !r.Focused("Tags") {
		r.Key(0, ui.KeyTab)
	}
	if !r.Focused("Tags") {
		t.Fatal("Tab did not reach the real tag viewport")
	}
	r.Key(0, ui.KeyPageDown)
	if p.positions["demo"].Y() <= 0 {
		t.Fatal("Page Down did not scroll the tag viewport")
	}
	r.Key(0, ui.KeyEnd)
	end := p.positions["demo"].Y()
	finalTag, ok := r.Find("v1.2.0-beta.1")
	if !ok || end != p.positions["demo"].MaxY() || finalTag.Y < tags.Bounds.Y || finalTag.Y+finalTag.H > tags.Bounds.Y+tags.Bounds.H {
		t.Fatalf("End did not reveal the final release tag: tag=%+v pos=%+v", finalTag, *p.positions["demo"])
	}

	choose("Translated Scroll Area")
	arabic := routeCompositionAccess(t, r, ui.RoleHeading, "العلامات")
	if arabic.Level != 4 || p.positions["rtl"].Y() != 0 {
		t.Fatal("translated tags lost their heading level or independent position")
	}
	chooseRouteComposition(t, r, "Scroll Area language", "עברית")
	routeCompositionAccess(t, r, ui.RoleHeading, "תגיות")
	choose("Release Tags (docs)")
	if p.positions["demo"].Y() != end {
		t.Fatal("switching configured viewports lost the original scroll offset")
	}

	choose("Horizontal Scroll Area (docs)")
	view := routeCompositionAccess(t, r, ui.RoleScroll, "Source photography strip").Bounds
	first := routeCompositionAccess(t, r, ui.RoleImage, "Photo by Ornella Binni").Bounds
	state := p.positions["horizontal"]
	if first.W != 300 || first.H != 400 || state.MaxX() <= 0 || state.MaxY() != 0 {
		t.Fatalf("source photography strip lost its images or horizontal axis: first=%v state=%+v", first, *state)
	}
	if !r.Focused("Source photography strip") {
		r.Key(0, ui.KeyTab)
	}
	r.Key(0, ui.KeyEnd)
	if !r.Focused("Source photography strip") || state.X() != state.MaxX() {
		t.Fatalf("End did not reach the last photo: %+v", *state)
	}
	r.Key(0, ui.KeyHome)
	if state.X() != 0 {
		t.Fatalf("Home did not return to the first photo: %+v", *state)
	}
	x, y := view.X+10, view.Y+view.H-6
	r.MoveTo(ui.Point{X: x, Y: y})
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 95, Y: y})
	r.Release(ui.Point{X: x + 95, Y: y})
	if state.X() <= 0 {
		t.Fatal("the real horizontal thumb did not move the photographs")
	}
	r.Scroll(ui.Point{X: view.X + 60, Y: view.Y + 60}, 1200, 0)
	last := routeCompositionAccess(t, r, ui.RoleImage, "Photo by Vladimir Malyavko").Bounds
	if state.X() != state.MaxX() || last.X < view.X || last.X+last.W > view.X+view.W {
		t.Fatalf("the final credited photo was not visible at the end: last=%v state=%+v", last, *state)
	}
	choose("Create: Horizontal Scroll Area")
	if p.positions["create-horizontal"].X() != 0 {
		t.Fatal("Create strip inherited the docs strip's scroll offset")
	}
	routeCompositionAccess(t, r, ui.RoleImage, "Photo by Vladimir Malyav")
	r.SetDirection(ui.RightToLeft)
	view = routeCompositionAccess(t, r, ui.RoleScroll, "Source photography strip").Bounds
	first = routeCompositionAccess(t, r, ui.RoleImage, "Photo by Ornella Binni").Bounds
	if first.X+first.W < view.X+view.W-24 || first.X+first.W > view.X+view.W+1 {
		t.Fatalf("RTL strip did not start with the first photo on the right: first=%v view=%v", first, view)
	}
	r.Scroll(ui.Point{X: view.X + 60, Y: view.Y + 60}, -140, 0)
	if p.positions["create-horizontal"].X() <= 0 {
		t.Fatal("negative physical wheel delta did not advance the RTL strip")
	}
	choose("Scroll Area Edge Fades")
	view = routeCompositionAccess(t, r, ui.RoleScroll, "Source photography strip").Bounds
	fadeState := p.positions["edge-fade"]
	if fadeState.MaxX() <= 0 || fadeState.MaxY() <= 0 || fadeState.X() != 0 || fadeState.Y() != 0 || view.H >= first.H {
		t.Fatalf("fade example should open at the start of a real dual-axis viewport: %+v, %+v", fadeState, view)
	}
	r.Scroll(ui.Point{X: view.X + view.W/2, Y: view.Y + view.H/2}, -1200, 800)
	endPhoto := routeCompositionAccess(t, r, ui.RoleImage, "Photo by Vladimir Malyavko").Bounds
	if fadeState.X() != fadeState.MaxX() || fadeState.Y() != fadeState.MaxY() || endPhoto.X < view.X || endPhoto.X+endPhoto.W > view.X+view.W {
		t.Fatalf("scrolling the fade example did not reach its photo in both axes: %+v, %+v", fadeState, endPhoto)
	}
}

func TestCreatorAspectRatioSourceWorkflow(t *testing.T) {
	var p aspectRatioCompositionPreviewState
	dark := ui.NewSignal(false)
	r := ui.NewTesterWith(func() {
		palette := func() *theme.Tokens { return theme.Preset("blue", dark.Get()) }
		theme.ScopeFrom(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(func() s.Color { return palette().Background }),
			s.TextColor(func() s.Color { return palette().Foreground })).Children(func() {
			p.view(nil, true)
		})
	}, 520, 960, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Aspect Ratio configuration", label)
	}
	geometry := func(wantWidth, wantRatio float32) ui.Rect {
		t.Helper()
		frame := routeCompositionAccess(t, r, ui.RoleGroup, "Source image frame").Bounds
		photo := routeCompositionAccess(t, r, ui.RoleImage, "Photo").Bounds
		if frame.W != wantWidth || math.Abs(float64(frame.W/frame.H-wantRatio)) > .016 || frame != photo {
			t.Fatalf("source ratio=%g frame=%v image=%v expected width=%g", wantRatio, frame, photo, wantWidth)
		}
		return frame
	}
	for _, tc := range []struct {
		label        string
		width, ratio float32
	}{
		{"Wide Image (docs)", 384, 16.0 / 9},
		{"Aspect Ratio usage (docs)", 384, 16.0 / 9},
		{"Square Image (docs)", 192, 1},
		{"Portrait Image (docs)", 160, 9.0 / 16},
		{"Translated Image Caption", 384, 16.0 / 9},
		{"Create: 16:9", 432, 16.0 / 9},
		{"Create: 21:9", 432, 21.0 / 9},
		{"Create: 1:1", 432, 1},
		{"Create: 9:16", 432, 9.0 / 16},
	} {
		choose(tc.label)
		geometry(tc.width, tc.ratio)
	}
	choose("Translated Image Caption")
	if !r.HasText("منظر طبيعي جميل") {
		t.Fatal("Arabic image caption is missing")
	}
	chooseRouteComposition(t, r, "Aspect Ratio language", "עברית")
	if !r.HasText("נוף יפה") {
		t.Fatal("Hebrew image caption is missing")
	}
	choose("Create: 21:9")
	frame := geometry(432, 21.0/9)
	sample := func() uint8 {
		t.Helper()
		pixel := r.Image().RGBAAt(int(frame.X+frame.W/2), int(frame.Y+frame.H/2))
		if pixel.R != pixel.G || pixel.R != pixel.B || pixel.A != 255 {
			t.Fatalf("the source image is not grayscale: %v", pixel)
		}
		return pixel.R
	}
	light := sample()
	dark.Set(true)
	r.Frame()
	if dim := sample(); light < 20 || math.Abs(float64(dim)-float64(light)*.2) > 1.5 {
		t.Fatalf("source dark brightness expected 20%%, light=%d dark=%d", light, dim)
	}
	r.Resize(280, 960)
	frame = routeCompositionAccess(t, r, ui.RoleGroup, "Source image frame").Bounds
	if frame.W >= 280 || frame.W <= 0 {
		t.Fatalf("the source image overflowed its narrow window: %v", frame)
	}
	geometry(frame.W, 21.0/9)
}
