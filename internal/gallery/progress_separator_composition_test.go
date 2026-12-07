package gallery

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorProgressSourceWorkflow(t *testing.T) {
	var preview progressCompositionPreviewState
	palette := theme.Preset("blue", false)
	profile := ui.NewSignal(theme.StyleVega)
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			current := *palette
			current.Style = profile.Get()
			return &current
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			preview.view(nil, true)
		})
	}, 530, 440, ui.TesterOptions{ReduceMotion: true})
	expect := func(name, valueText string, amount float64) ui.AccessInfo {
		t.Helper()
		info := routeCompositionAccess(t, r, ui.RoleProgress, name)
		if info.Min != 0 || info.Max != 100 || info.Now != amount || info.Value != valueText || info.Focusable {
			t.Fatalf("progress state %+v, expected %g / %q", info, amount, valueText)
		}
		return info
	}
	expect("Loading progress", "13%", 13)
	// The construction frame and Advance's final frame each advance the
	// native clock by 16ms.
	r.Advance(467 * time.Millisecond)
	expect("Loading progress", "13%", 13)
	r.Frame()
	expect("Loading progress", "66%", 66)

	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Progress configuration", label)
	}
	for _, recipe := range progressCompositionRecipes {
		choose(recipe.Label)
		if signalField(&preview.recipe).Peek() != recipe.Value {
			t.Fatalf("configuration %q opened %q", recipe.Label, preview.recipe)
		}
	}
	choose("Controlled Progress (docs)")
	expect("Controlled progress", "50%", 50)
	clickRouteComposition(t, r, ui.RoleSlider, "Adjust source progress")
	r.Key(0, ui.KeyRight)
	r.Key(0, ui.KeyRight)
	expect("Controlled progress", "52%", 52)
	choose("Create: Controlled Progress")
	expect("Controlled progress", "50%", 50)
	choose("Controlled Progress (docs)")
	expect("Controlled progress", "52%", 52)
	profile.Set(theme.StyleLuma)
	r.Frame()
	if bar := expect("Controlled progress", "52%", 52); bar.Bounds.H != 12 {
		t.Fatalf("the controlled example did not adopt Luma track thickness: %+v", bar)
	}

	choose("Translated Progress")
	profile.Set(theme.StyleSera)
	r.Frame()
	meta := expect("تقدم الرفع", "٥٦%", 56)
	label, hasLabel := r.Find("تقدم الرفع")
	value, hasValue := r.Find("٥٦%")
	if !hasLabel || !hasValue || label.X <= value.X || meta.Bounds.W > 384 || meta.Bounds.H != 2 {
		t.Fatalf("translated label/value placement: label=%v value=%v track=%v", label, value, meta.Bounds)
	}
	chooseRouteComposition(t, r, "Progress language", "עברית")
	expect("התקדמות העלאה", "56%", 56)

	choose("Create: File Upload List")
	r.Resize(320, 440)
	for _, file := range []struct {
		name, status, percent string
		amount                float64
	}{
		{"document.pdf", "2m 30s", "45%", 45},
		{"presentation.pptx", "45s", "78%", 78},
		{"spreadsheet.xlsx", "5m 12s", "12%", 12},
		{"image.jpg", "Complete", "100%", 100},
	} {
		info := expect(file.name, file.percent, file.amount)
		if info.Description != file.status || info.Bounds.X < 0 || info.Bounds.W <= 0 || info.Bounds.X+info.Bounds.W > 320 {
			t.Fatalf("file status or narrow track invalid: %+v", info)
		}
		name, found := r.Find(file.name)
		if !found || name.W < 96 || info.Bounds.Y < name.Y+name.H {
			t.Fatalf("narrow file name did not keep its space above the track: name=%v track=%v", name, info.Bounds)
		}
	}
	choose("Delayed Progress (docs)")
	expect("Loading progress", "13%", 13)
	r.Advance(500 * time.Millisecond)
	expect("Loading progress", "66%", 66)
}

func TestCreatorSeparatorSourceGeometry(t *testing.T) {
	var preview separatorCompositionPreviewState
	var border color.RGBA
	r := ui.NewTesterWith(func() {
		palette := theme.Preset("blue", false)
		border = color.RGBA{R: palette.Border.R, G: palette.Border.G, B: palette.Border.B, A: palette.Border.A}
		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			preview.view(nil, true)
		})
	}, 520, 320, ui.TesterOptions{ReduceMotion: true})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Separator configuration", label)
	}
	for _, recipe := range separatorCompositionRecipes {
		choose(recipe.Label)
		if signalField(&preview.recipe).Peek() != recipe.Value {
			t.Fatalf("configuration %q opened %q", recipe.Label, preview.recipe)
		}
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleSeparator {
				t.Fatalf("decorative source separator exposed to assistive technology: %+v", info)
			}
		}
	}

	choose("Vertical Separator (docs)")
	blog, blogOK := r.Find("Blog")
	docs, docsOK := r.Find("Docs")
	if !blogOK || !docsOK {
		t.Fatal("vertical source items are missing")
	}
	img := r.Image()
	dips := 0
	for x := int(blog.X + blog.W + 2); x < int(docs.X)-2; x++ {
		y := int(blog.Y + blog.H/2)
		if img.RGBAAt(x, y-8) == border && img.RGBAAt(x, y+8) == border {
			dips++
		}
	}
	if dips != 1 {
		t.Fatalf("vertical line did not stretch to the source row's height at one DIP width, pixels=%d", dips)
	}

	choose("Separator Menu (docs)")
	if r.HasText("Support & docs") || !r.HasText("Profile & security") {
		t.Fatal("source menu did not use its narrow configuration")
	}
	r.Resize(900, 320)
	if !r.HasText("Support & docs") {
		t.Fatal("wide source menu is missing its third column")
	}
	r.Resize(520, 320)
	choose("Create: Vertical Separator Menu")
	if !r.HasText("Support & docs") {
		t.Fatal("Create menu hid its third column at narrow width")
	}

	choose("Separated List (docs)")
	items := 0
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleListItem {
			items++
		}
	}
	if items != 3 || !r.HasText("Value 3") {
		t.Fatal("separated source list lost item semantics")
	}

	choose("Translated Separator")
	if !r.HasText("الأساس لنظام التصميم الخاص بك") {
		t.Fatal("the original Arabic subtitle is missing")
	}
	chooseRouteComposition(t, r, "Separator language", "עברית")
	if !r.HasText("הבסיס למערכת העיצוב שלך") {
		t.Fatal("the original Hebrew subtitle is missing")
	}
}
