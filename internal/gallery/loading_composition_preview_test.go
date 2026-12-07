package gallery

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func loadingAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	item, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing role %v named %q", role, label)
	}
	return item
}

func clickLoadingAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	bounds := loadingAccess(t, r, role, label).Bounds
	r.ClickAt(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
	r.Frame()
}

func chooseLoadingMenu(t *testing.T, r *ui.Tester, label, value string) {
	t.Helper()
	clickLoadingAccess(t, r, ui.RoleMenuButton, label)
	if err := r.ChooseMenuItem(value); err != nil {
		t.Fatal(err)
	}
	r.Frame()
}

func TestCreatorSpinnerSourceWorkflow(t *testing.T) {
	var p spinnerCompositionPreviewState
	static := ui.NewSignal(false)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() { p.view(nil, true, static) })
	}, 500, 650)
	choose := func(label string) {
		t.Helper()
		chooseLoadingMenu(t, r, "Spinner configuration", label)
	}
	payment := loadingAccess(t, r, ui.RoleProgress, "Processing payment...")
	if payment.Focusable || payment.Now >= payment.Min || !r.HasText("$100.00") {
		t.Fatalf("payment source lost its amount or unknown progress: %+v", payment)
	}
	clickLoadingAccess(t, r, ui.RoleSwitch, "Pause source spinner animations")
	r.Advance(2 * time.Second)
	if !static.Get() || r.FrameRequested() {
		t.Fatal("pause did not stop the running spinner")
	}
	for _, recipe := range spinnerCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source config %q produced %q", recipe.Label, p.recipe)
		}
	}

	choose("Sizes (docs)")
	var widths []float32
	for _, access := range r.AccessAll() {
		if access.Role == ui.RoleProgress {
			widths = append(widths, access.Bounds.W)
		}
	}
	if !slices.Equal(widths, []float32{12, 16, 24, 32}) {
		t.Fatalf("spinner size recipe uses %v", widths)
	}

	choose("Create: In Buttons")
	submit := loadingAccess(t, r, ui.RoleButton, "Submit")
	if submit.Disabled || !submit.Busy {
		t.Fatalf("source Submit must remain enabled with its loading cue: %+v", submit)
	}
	clickLoadingAccess(t, r, ui.RoleButton, "Submit")
	if !r.HasText("Submit requested") {
		t.Fatal("enabled spinner button did not accept a native click")
	}
	clickLoadingAccess(t, r, ui.RoleButton, "Loading...")
	icon := loadingAccess(t, r, ui.RoleButton, "Loading...")
	if !icon.Disabled || !icon.Busy || icon.Bounds.W != icon.Bounds.H || p.actions[signalField(&p.recipe).Peek()] != "Submit requested" {
		t.Fatalf("disabled icon-only button lost its source behavior: %+v", icon)
	}
	choose("In Buttons (docs)")
	for _, name := range []string{"Loading...", "Please wait", "Processing"} {
		a := loadingAccess(t, r, ui.RoleButton, name)
		if !a.Disabled || !a.Busy || a.Bounds.H != 32 {
			t.Fatalf("docs button %q lost disabled/busy state or source size: %+v", name, a)
		}
	}

	choose("In Input Group (docs)")
	for _, label := range []string{"Loading message", "Validating message"} {
		if a := loadingAccess(t, r, ui.RoleTextField, label); !a.Disabled || a.Focusable {
			t.Fatalf("source editor lost disabled state: %+v", a)
		}
		clickLoadingAccess(t, r, ui.RoleTextField, label)
		r.Type("Disabled input")
	}
	if signalField(&p.disabledMessage).Peek() != "" || signalField(&p.disabledNote).Peek() != "" {
		t.Fatal("a disabled source editor accepted text")
	}
	clickLoadingAccess(t, r, ui.RoleButton, "Send")
	if p.actions[signalField(&p.recipe).Peek()] != "Send requested" {
		t.Fatal("disabling the editor disabled the separate Send action")
	}
	choose("Create: In Input Group")
	clickLoadingAccess(t, r, ui.RoleTextField, "Input Group")
	r.Type("Draft message")
	r.Frame()
	choose("In Empty State (docs)")
	clickLoadingAccess(t, r, ui.RoleButton, "Cancel")
	if !r.HasText("Cancel requested") {
		t.Fatal("Cancel action did not reach the source preview")
	}
	choose("Create: In Empty State")
	clickLoadingAccess(t, r, ui.RoleLink, "Create project")
	clickLoadingAccess(t, r, ui.RoleLink, "Learn more")
	if !r.HasText("Learn more requested") || len(r.OpenedURLs()) > 0 {
		t.Fatal("the hash link did not interact locally with the preview")
	}
	choose("Translated Payment Spinner")
	arabic := loadingAccess(t, r, ui.RoleProgress, "جاري معالجة الدفع...")
	amount, ok := r.Find("١٠٠.٠٠ دولار")
	if !ok || arabic.Bounds.X <= amount.X {
		t.Fatalf("RTL payment did not mirror icon and amount: %v %v", arabic.Bounds, amount)
	}
	chooseLoadingMenu(t, r, "Spinner language", "עברית")
	loadingAccess(t, r, ui.RoleProgress, "מעבד תשלום...")
	choose("Create: In Input Group")
	if r := loadingAccess(t, r, ui.RoleTextField, "Input Group"); r.Value != "Draft message" || !static.Get() {
		t.Fatal("loading configurations lost the input draft or shared animation state")
	}
}

func TestCreatorSkeletonSourceShapes(t *testing.T) {
	var p skeletonCompositionPreviewState
	static := ui.NewSignal(true)
	var muted color.RGBA
	r := ui.NewTester(func() {
		palette := theme.Preset("blue", false)
		muted = color.RGBA{R: palette.Muted.R, G: palette.Muted.G, B: palette.Muted.B, A: palette.Muted.A}
		theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() {
			p.view(nil, true, static)
		})
	}, 500, 640)
	choose := func(label string) {
		t.Helper()
		chooseLoadingMenu(t, r, "Skeleton configuration", label)
	}
	group := func(label string) ui.Rect {
		t.Helper()
		info := loadingAccess(t, r, ui.RoleGroup, label)
		if !info.Busy || info.Focusable {
			t.Fatalf("placeholder group semantics: %+v", info)
		}
		return info.Bounds
	}
	verticalRuns := func(b ui.Rect, x int) [][2]int {
		var runs [][2]int
		pixels := r.Image()
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			if pixels.RGBAAt(x, y) != muted {
				continue
			}
			if len(runs) == 0 || runs[len(runs)-1][1] != y {
				runs = append(runs, [2]int{y, y + 1})
			} else {
				runs[len(runs)-1][1]++
			}
		}
		return runs
	}
	for _, recipe := range skeletonCompositionRecipes {
		choose(recipe.Label)
		if signalField(&p.recipe).Peek() != recipe.Value {
			t.Fatalf("source config %q produced %q", recipe.Label, p.recipe)
		}
	}
	for _, spec := range []struct {
		label, group string
		heights      []int
	}{
		{"Form (docs)", "Form loading preview", []int{16, 32, 16, 32, 32}},
		{"Create: Form Skeleton", "Form loading preview", []int{16, 40, 16, 40, 36}},
		{"Table (docs)", "Table loading preview", []int{16, 16, 16, 16, 16}},
		{"Create: Table Skeleton", "Table loading preview", []int{16, 16, 16}},
	} {
		choose(spec.label)
		b := group(spec.group)
		var heights []int
		for _, span := range verticalRuns(b, int(b.X)+13) {
			heights = append(heights, span[1]-span[0])
		}
		if !slices.Equal(heights, spec.heights) {
			t.Fatalf("%s painted %v, want %v", spec.label, heights, spec.heights)
		}
	}
	for _, spec := range []struct {
		label string
		ratio float64
	}{
		{"Card (docs)", 16.0 / 9}, {"Create: Card Skeleton", 1},
	} {
		choose(spec.label)
		b := group("Loading placeholders")
		runs := verticalRuns(b, int(b.X+b.W*.5))
		if len(runs) < 2 {
			t.Fatalf("%s has no visible media placeholder: %v", spec.label, runs)
		}
		media := runs[len(runs)-1]
		h := media[1] - media[0]
		w := 0
		pixels := r.Image()
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if pixels.RGBAAt(x, media[0]+h/2) == muted {
				w++
			}
		}
		if math.Abs(float64(w)/float64(h)-spec.ratio) > .025 {
			t.Fatalf("%s media %dx%d does not have ratio %.3f", spec.label, w, h, spec.ratio)
		}
	}

	choose("RTL Skeleton")
	b := group("Loading placeholders")
	pixels := r.Image()
	left, right := int(b.X)+23, int(b.X+b.W)-23
	y := int(b.Y + b.H/2)
	if pixels.RGBAAt(right, y) != muted || pixels.RGBAAt(left, y) == muted {
		t.Fatal("Arabic profile skeleton did not put its circle on the right")
	}
	chooseLoadingMenu(t, r, "Skeleton direction", "English")
	pixels = r.Image()
	if pixels.RGBAAt(left, y) != muted || pixels.RGBAAt(right, y) == muted {
		t.Fatal("English profile skeleton did not put its circle on the left")
	}
}
