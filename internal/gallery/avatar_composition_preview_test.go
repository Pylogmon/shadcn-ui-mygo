package gallery

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCreatorAvatarSourceConfigurations(t *testing.T) {
	var p avatarCompositionPreviewState
	r := ui.NewTester(func() { theme.Apply(); p.view(nil, true) }, 520, 500)
	for _, recipe := range []struct {
		label  string
		images int
	}{
		{"Avatar demo (docs)", 6}, {"Avatar usage (docs)", 1}, {"Basic Avatar (docs)", 1},
		{"Avatar with Badge (docs)", 1}, {"Avatar with Badge Icon (docs)", 1}, {"Avatar Group (docs)", 3},
		{"Avatar Group with Count (docs)", 4}, {"Avatar Group with Icon (docs)", 4}, {"Avatar Sizes (docs)", 3},
		{"Avatar Dropdown (docs)", 0}, {"Translated Avatar", 6}, {"Create: Avatar Sizes", 6},
		{"Create: Avatar Badge", 6}, {"Create: Avatar Badge with Icon", 6}, {"Create: Avatar Group", 9},
		{"Create: Avatar Group with Count", 12}, {"Create: Avatar Group with Icon", 12}, {"Create: Avatar in Empty", 4},
	} {
		chooseRouteComposition(t, r, "Avatar configuration", recipe.label)
		images := 0
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleImage {
				images++
			}
		}
		if images != recipe.images {
			t.Fatalf("%q exposes %d images, want %d", recipe.label, images, recipe.images)
		}
	}

	chooseRouteComposition(t, r, "Avatar configuration", "Create: Avatar Badge with Icon")
	for _, row := range []struct{ label, status string }{{"@pranathip", "New member"}, {"Initials PP", "Verified"}} {
		var diameters []float32
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleImage && info.Name == row.label && info.Description == row.status {
				diameters = append(diameters, info.Bounds.W)
			}
		}
		if !slices.Equal(diameters, []float32{24, 32, 40}) {
			t.Fatalf("wrong badge variants for %v: %v", row, diameters)
		}
	}
	if !r.HasText("PP") {
		t.Fatal("the Create fallback row lost its initials")
	}
	popupCompositionSnapshot(t, r, "avatar-create-badge-icon")

	chooseRouteComposition(t, r, "Avatar configuration", "Create: Avatar Group with Icon")
	var sizes []float32
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleImage && info.Name == "More people" {
			sizes = append(sizes, info.Bounds.W)
		}
	}
	if !slices.Equal(sizes, []float32{24, 32, 40}) || r.HasText("+1") {
		t.Fatalf("icon-only counts exposed the wrong labels or sizes: %v", sizes)
	}
	popupCompositionSnapshot(t, r, "avatar-create-group-icons")
}

func TestCreatorAvatarSourcePortraitPixelsRTLAndColors(t *testing.T) {
	var p avatarCompositionPreviewState
	dark := ui.NewSignal(false)
	r := ui.NewTester(func() {
		ui.DynamicOn(dark.Get, func(dark bool) {
			palette := theme.Preset("blue", dark)
			theme.Scope(palette).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(palette.Background), s.TextColor(palette.Foreground)).Children(func() { p.view(nil, true) })
		})
	}, 470, 460)
	portrait := routeCompositionAccess(t, r, ui.RoleImage, "@shadcn").Bounds
	gray := r.Image().RGBAAt(int(portrait.X+16), int(portrait.Y+16))
	if gray.R != gray.G || gray.R != gray.B {
		t.Fatalf("the document demo portrait is not grayscale: %v", gray)
	}
	assertBadge := func(shade int, rtl bool) {
		t.Helper()
		avatar := routeCompositionAccess(t, r, ui.RoleImage, "@evilrabbit")
		if avatar.Description != "Online" {
			t.Fatalf("avatar lost its badge name: %+v", avatar)
		}
		x := avatar.Bounds.X + avatar.Bounds.W - 5
		if rtl {
			x = avatar.Bounds.X + 5
		}
		y := avatar.Bounds.Y + avatar.Bounds.H - 5
		c, _ := theme.Palette("green", shade)
		c = c.SRGB()
		want := color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
		if got := r.Image().RGBAAt(int(x), int(y)); got != want {
			t.Fatalf("green badge pixel=%v, want %v at (%g,%g), rtl=%t", got, want, x, y, rtl)
		}
	}
	assertBadge(600, false)
	popupCompositionSnapshot(t, r, "avatar-docs-demo")

	dark.Set(true)
	r.Frame()
	assertBadge(800, false)
	chooseRouteComposition(t, r, "Avatar configuration", "Translated Avatar")
	first := routeCompositionAccess(t, r, ui.RoleImage, "@shadcn").Bounds
	group := routeCompositionAccess(t, r, ui.RoleGroup, "مجموعة الصور الشخصية").Bounds
	count := routeCompositionAccess(t, r, ui.RoleImage, "٣ أشخاص آخرون").Bounds
	if first.X <= group.X || count.X != group.X || !r.HasText("+٣") {
		t.Fatalf("Arabic direction or count: first=%v group=%v count=%v", first, group, count)
	}
	assertBadge(800, true)
	r.Resize(224, 460)
	group = routeCompositionAccess(t, r, ui.RoleGroup, "مجموعة الصور الشخصية").Bounds
	if group.X < 0 || group.X+group.W > 224 {
		t.Fatalf("narrow RTL group exceeds the window: %v", group)
	}
	popupCompositionSnapshot(t, r, "avatar-rtl-arabic-dark")
	chooseRouteComposition(t, r, "Avatar language", "עברית")
	routeCompositionAccess(t, r, ui.RoleImage, "עוד 3 אנשים")
	assertBadge(800, true)
	chooseRouteComposition(t, r, "Avatar language", "English")
	routeCompositionAccess(t, r, ui.RoleImage, "3 more people")
	assertBadge(800, false)
}

func TestCreatorAvatarSourceMenuRoutesAndTeamAction(t *testing.T) {
	var p avatarCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	native, visible := ui.NewSignal(true), ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		theme.Apply()

		ui.Show(visible.Get, func() { ui.DynamicOn(native.Get, func(system bool) { p.view(host, system) }) })
	}, 420, 470, ui.TesterOptions{ReduceMotion: true})
	chooseRouteComposition(t, r, "Avatar configuration", "Create: Avatar in Empty")
	clickRouteComposition(t, r, ui.RoleButton, "Invite Members")
	if !r.HasText("Invitation requested in preview") {
		t.Fatal("inviting members did not update the preview")
	}
	popupCompositionSnapshot(t, r, "avatar-create-empty")
	chooseRouteComposition(t, r, "Avatar configuration", "Avatar Dropdown (docs)")
	chooseRouteComposition(t, r, "Open profile actions", "Billing")
	if p.accountAction.Peek() != "billing" || !r.HasText("Selected account action: Billing") || len(backend.surfaces) != 0 {
		t.Fatal("the system menu did not report its selection")
	}
	chooseRouteComposition(t, r, "Avatar configuration", "Create: Avatar in Empty")
	if !r.HasText("Invitation requested in preview") {
		t.Fatal("switching recipes reset the invitation preview")
	}
	chooseRouteComposition(t, r, "Avatar configuration", "Avatar Dropdown (docs)")
	native.Set(false)
	r.Frame()
	clickRouteComposition(t, r, ui.RoleButton, "Open profile actions")
	if len(backend.surfaces) != 1 {
		t.Fatalf("avatar trigger opened %d styled flyouts", len(backend.surfaces))
	}
	flyout := backend.surfaces[0]
	if flyout.spec.Width != 128 || flyout.spec.Placement != mygo.PlacementBottomEnd {
		t.Fatalf("unexpected avatar flyout geometry: %+v", flyout.spec)
	}
	for _, label := range []string{"Profile", "Billing", "Settings", "Log out"} {
		routeCompositionAccess(t, flyout.tester, ui.RoleMenuItem, label)
	}
	popupCompositionSnapshot(t, flyout.tester, "avatar-dropdown-flyout")
	flyout.tester.Key(0, ui.KeyEnd)
	flyout.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if !flyout.didClose || p.accountAction.Peek() != "logout" || !r.HasText("Selected account action: Log out") || !r.Focused("Open profile actions") {
		t.Fatal("choosing Log out did not close the flyout, report it locally and return focus")
	}
	clickRouteComposition(t, r, ui.RoleButton, "Open profile actions")
	if len(backend.surfaces) != 2 {
		t.Fatal("avatar flyout could not reopen after a selection")
	}
	visible.Set(false)
	r.Frame()
	visible.Set(true)
	r.Frame()
	if !backend.surfaces[1].didClose || len(backend.surfaces) != 2 || !r.HasText("Selected account action: Log out") {
		t.Fatal("removing the preview did not clear its flyout while preserving its selection")
	}
}
