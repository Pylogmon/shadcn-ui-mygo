package gallery

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func drawerSourceTester(p *drawerCompositionPreviewState, width, height int, extra func()) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			if extra != nil {
				extra()
			}
			p.view(nil, true)
		})
		overlay.Toaster()
	}, float32(width), float32(height), ui.TesterOptions{ReduceMotion: true})
}

func TestCreatorDrawerSourceDeliveryAndResponsiveForm(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	button := func(label string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleButton, label)
	}
	button("Open Drawer")
	first := routeCompositionAccess(t, r, ui.RoleRadio, "Standard delivery")
	if panel := routeCompositionAccess(t, r, ui.RoleDialog, "Pick a delivery time").Bounds; panel.X != 516 || panel.W != 384 || !first.Checked || !r.HasText("Fastest") {
		t.Fatalf("the wide default delivery drawer did not preserve source placement and choices: panel=%v radio=%+v", panel, first)
	}
	for _, slot := range drawerSourceDeliveries {
		item := routeCompositionAccess(t, r, ui.RoleRadio, slot.label)
		if len(item.DescribedBy) != 1 || item.DescribedBy[0] != slot.detail {
			t.Fatalf("the radio card lost its source details: %+v", item)
		}
	}
	const confirmed = "5:30 PM – 5:45 PM"
	clickRouteComposition(t, r, ui.RoleRadio, confirmed)
	button("Confirm Delivery Time")
	if !r.Focused("Open Drawer") || !r.HasText(confirmed) || !r.HasText("Delivery time confirmed") {
		t.Fatalf("delivery choice did not close, restore focus, or show the notification: selected=%q", p.delivery)
	}
	r.MoveTo(ui.Point{X: 4, Y: 4})
	r.Advance(6 * time.Second)
	r.Resize(450, 680)
	button("Open Drawer")
	panel := routeCompositionAccess(t, r, ui.RoleDialog, "Pick a delivery time").Bounds
	if panel.X != 0 || panel.W != 450 || panel.Y+panel.H != 680 || !routeCompositionAccess(t, r, ui.RoleRadio, confirmed).Checked {
		t.Fatal("narrow delivery drawer did not open at the bottom with the retained radio choice")
	}
	button("Cancel")
	chooseRouteComposition(t, r, "Drawer configuration", "Responsive Drawer and Dialog (docs)")
	button("Edit Profile")
	panel = routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile").Bounds
	if panel.Y+panel.H != 680 || panel.W != 450 {
		t.Fatalf("responsive profile should open as a bottom drawer on narrow screens: %v", panel)
	}
	edit := func(label, text string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleTextField, label)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(text)
	}
	edit("Email", "drawer@example.com")
	r.Resize(768, 680)
	panel = routeCompositionAccess(t, r, ui.RoleDialog, "Edit profile").Bounds
	email := routeCompositionAccess(t, r, ui.RoleTextField, "Email")
	if panel.W != 425 || panel.Y+panel.H >= 680 || email.Value != "drawer@example.com" {
		t.Fatalf("wide responsive form lost the live draft or kept drawer placement: panel=%v field=%+v", panel, email)
	}
	edit("Username", "@retained")
	r.Resize(650, 680)
	if username := routeCompositionAccess(t, r, ui.RoleTextField, "Username"); username.Value != "@retained" {
		t.Fatalf("switching back to the drawer lost the second input: %+v", username)
	}
	button("Save changes")
	if p.savedEmail != "drawer@example.com" || p.savedUsername != "@retained" || !r.Focused("Edit Profile") {
		t.Fatalf("the resized native form did not submit and restore focus: email=%q username=%q opener focused=%t", p.savedEmail, p.savedUsername, r.Focused("Edit Profile"))
	}
}

func TestCreatorDrawerSourceSizesAndScroll(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Drawer configuration", label)
	}
	for _, sample := range []struct {
		option, trigger, title string
	}{
		{"Drawer usage (docs)", "Open", "Are you absolutely sure?"},
		{"Left Drawer (docs)", "Open Left Drawer", "Move Goal"},
		{"Swipe Handle (docs)", "Open Drawer", "Drawer"},
		{"Create: Drawer Demo", "Open Drawer", ""},
		{"Create: Drawer Swipe Handle", "Up", "Drawer"},
		{"Create: Drawer Position", "Left", "Move Goal"},
		{"Create: Scrollable Drawer", "Down", "Move Goal"},
	} {
		choose(sample.option)
		clickRouteComposition(t, r, ui.RoleButton, sample.trigger)
		routeCompositionAccess(t, r, ui.RoleDialog, sample.title)
		r.Key(0, ui.KeyEscape)
		if !r.Focused(sample.trigger) {
			t.Fatalf("%s lost its return-focus anchor", sample.option)
		}
	}
	choose("Create: Drawer Sizes")
	for _, sample := range []struct {
		trigger string
		bounds  ui.Rect
	}{
		{"Down", ui.Rect{Y: 424, W: 900, H: 256}},
		{"Up", ui.Rect{W: 900, H: 340}},
		{"Left", ui.Rect{W: 576, H: 680}},
		{"Right", ui.Rect{X: 580, W: 320, H: 680}},
	} {
		clickRouteComposition(t, r, ui.RoleButton, sample.trigger)
		got := routeCompositionAccess(t, r, ui.RoleDialog, sample.trigger+" drawer").Bounds
		if got != sample.bounds {
			t.Fatalf("custom %s drawer=%v want=%v", sample.trigger, got, sample.bounds)
		}
		viewport := routeCompositionAccess(t, r, ui.RoleScroll, "Drawer content").Bounds
		closeButton := routeCompositionAccess(t, r, ui.RoleButton, "Close").Bounds
		before, _ := r.Find(drawerSourceParagraphs[0])
		r.Scroll(ui.Point{X: viewport.X + viewport.W/2, Y: viewport.Y + viewport.H/2}, 0, 140)
		after, _ := r.Find(drawerSourceParagraphs[0])
		if before == after || closeButton != routeCompositionAccess(t, r, ui.RoleButton, "Close").Bounds {
			t.Fatalf("%s body or fixed footer moved incorrectly: body=%v then %v", sample.trigger, before, after)
		}
		clickRouteComposition(t, r, ui.RoleButton, "Close")
	}
	choose("Create: Drawer Demo")
	clickRouteComposition(t, r, ui.RoleButton, "Edge to Edge")
	got := routeCompositionAccess(t, r, ui.RoleDialog, "").Bounds
	if got.H != 321 || got.X != 0 || got.W != 900 {
		t.Fatalf("Create edge-to-edge should fit the 320 DIP body and inward border: %v", got)
	}
	if _, ok := r.AccessByRole(ui.RoleScroll, "Drawer content"); ok {
		t.Fatal("the edge-to-edge graphic gained an unnecessary scrolling surface")
	}
	x, y := float32(450), got.Y+120
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(10 * time.Millisecond)
	r.MoveTo(ui.Point{X: x, Y: y + 140})
	r.Release(ui.Point{X: x, Y: y + 220})
	r.Advance(time.Second)
	if _, ok := r.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("dragging the edge-to-edge content did not reach the native panel gesture")
	}
}

func TestCreatorDrawerSourceSnapAndNestedFocus(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Drawer configuration", label)
	}
	button := func(label string) {
		t.Helper()
		clickRouteComposition(t, r, ui.RoleButton, label)
	}
	choose("Drawer Snap Points (docs)")
	button("Open Snap Drawer")
	box := routeCompositionAccess(t, r, ui.RoleDialog, "Snap points").Bounds
	if box.Y != 184 {
		t.Fatalf("the original 31rem compact snap should expose 496 DIPs: %v", box)
	}
	x, y := float32(450), box.Y+128
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(25 * time.Millisecond)
	r.MoveTo(ui.Point{X: x, Y: y - 140})
	r.Advance(100 * time.Millisecond)
	r.Release(ui.Point{X: x, Y: y - 140})
	r.Advance(time.Second)
	slider := routeCompositionAccess(t, r, ui.RoleSlider, "Resize drawer")
	if slider.Now != 1 || routeCompositionAccess(t, r, ui.RoleDialog, "Snap points").Bounds.Y != 16 {
		t.Fatalf("dragging inside the Source body did not expand the drawer: %+v", slider)
	}
	for range 3 {
		if r.Focused("Resize drawer") {
			break
		}
		r.Key(0, ui.KeyTab)
	}
	if !r.Focused("Resize drawer") {
		t.Fatal("the visible snap handle was not reachable with Tab")
	}
	r.Key(0, ui.KeyHome)
	r.Advance(time.Second)
	if got := routeCompositionAccess(t, r, ui.RoleDialog, "Snap points").Bounds.Y; got != 184 {
		t.Fatalf("Home did not restore the compact snap: y=%g", got)
	}
	r.Key(0, ui.KeyEnd)
	r.Advance(time.Second)
	button("Close")
	button("Open Snap Drawer")
	if got := routeCompositionAccess(t, r, ui.RoleDialog, "Snap points").Bounds.Y; got != 184 {
		t.Fatalf("the footer close did not reset the next opening to the compact stop: y=%g", got)
	}
	r.Key(0, ui.KeyEscape)
	choose("Create: Drawer Snap Points")
	r.Resize(380, 500)
	button("Open Snap Drawer")
	slider = routeCompositionAccess(t, r, ui.RoleSlider, "Resize drawer")
	if slider.Disabled || slider.Max != 1 || math.Abs(float64(routeCompositionAccess(t, r, ui.RoleDialog, "Snap points").Bounds.Y-112.8)) > 1 {
		t.Fatalf("short window collapsed the Create snap stops together: %+v", slider)
	}
	r.Key(0, ui.KeyEscape)

	r.Resize(900, 680)
	choose("Nested Drawers (docs)")
	button("Open Drawer")
	for _, sample := range []struct{ open, title string }{
		{"Open Nested Drawer", "Nested Drawer"}, {"Open Third Drawer", "Third Drawer"}, {"Open Fourth Drawer", "Fourth Drawer"},
	} {
		button(sample.open)
		routeCompositionAccess(t, r, ui.RoleDialog, sample.title)
	}
	stack := r.Image()
	if stack.RGBAAt(510, 340) == stack.RGBAAt(360, 340) {
		t.Fatal("the parents did not remain visible in the stack behind identically sized children")
	}
	front := routeCompositionAccess(t, r, ui.RoleDialog, "Fourth Drawer").Bounds
	x, y = front.X+8, front.Y+front.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(25 * time.Millisecond)
	r.MoveTo(ui.Point{X: x + 128, Y: y})
	if moved := routeCompositionAccess(t, r, ui.RoleDialog, "Fourth Drawer").Bounds; moved.X < front.X+127 {
		t.Fatalf("dragging the nested Gallery panel should move the top drawer: %v to %v", front, moved)
	}
	r.CancelPress()
	if restored := routeCompositionAccess(t, r, ui.RoleDialog, "Fourth Drawer").Bounds; restored != front {
		t.Fatalf("cancel did not restore the nested Gallery panel: %v to %v", front, restored)
	}
	for _, trigger := range []string{"Open Fourth Drawer", "Open Third Drawer", "Open Nested Drawer", "Open Drawer"} {
		r.Key(0, ui.KeyEscape)
		r.Frame()
		if !r.Focused(trigger) {
			t.Fatalf("closing a nested drawer did not return focus to %q", trigger)
		}
	}
	choose("Create: Nested Drawers")
	button("Left")
	routeCompositionAccess(t, r, ui.RoleDialog, "Left drawer")
	button("Open nested drawer")
	button("Open third drawer")
	if panel := routeCompositionAccess(t, r, ui.RoleDialog, "Third drawer").Bounds; panel.X != 0 || panel.W != 384 {
		t.Fatalf("Create child did not inherit the left-side placement: %v", panel)
	}
}

func TestCreatorDrawerSourceNonModalLetsBackgroundAct(t *testing.T) {
	var p drawerCompositionPreviewState
	clicks := 0
	r := drawerSourceTester(&p, 900, 680, func() {
		// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Background action").OnClick(func() {
			clicks++
		})
	})
	for i, option := range []string{"Non Modal Drawer (docs)", "Create: Non Modal Drawer"} {
		chooseRouteComposition(t, r, "Drawer configuration", option)
		clickRouteComposition(t, r, ui.RoleButton, "Non Modal")
		clickRouteComposition(t, r, ui.RoleButton, "Background action")
		if clicks != i+1 {
			t.Fatal("the active non-modal drawer blocked an outside action")
		}
		routeCompositionAccess(t, r, ui.RoleDialog, "Non Modal Drawer")
		clickRouteComposition(t, r, ui.RoleButton, "Close")
		if !r.Focused("Non Modal") {
			t.Fatal("non-modal close did not restore focus")
		}
	}
}

func TestCreatorDrawerNarrowNestedRestoresContentHeight(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 450, 680, nil)
	chooseRouteComposition(t, r, "Drawer configuration", "Nested Drawers (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Open Drawer")
	base := routeCompositionAccess(t, r, ui.RoleDialog, "Drawer").Bounds
	for _, child := range []string{"Nested Drawer", "Third Drawer", "Fourth Drawer"} {
		clickRouteComposition(t, r, ui.RoleButton, "Open "+child)
	}
	front := routeCompositionAccess(t, r, ui.RoleDialog, "Fourth Drawer").Bounds
	if front.Y+front.H != 680 || front.H >= base.H {
		t.Fatalf("expected the shorter final drawer at the same bottom edge: parent=%v child=%v", base, front)
	}
	for _, opener := range []string{"Open Fourth Drawer", "Open Third Drawer", "Open Nested Drawer"} {
		r.Key(0, ui.KeyEscape)
		r.Frame()
		if !r.Focused(opener) {
			t.Fatalf("closing the nested drawer did not return focus to %q", opener)
		}
	}
	if got := routeCompositionAccess(t, r, ui.RoleDialog, "Drawer").Bounds; got != base || r.FrameRequested() {
		t.Fatalf("the Gallery parent did not restore its fitted height: %v to %v", base, got)
	}
}

func TestCreatorDrawerFocusTrapKeepsDraftAndTab(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	chooseRouteComposition(t, r, "Drawer configuration", "Drawer Focus Trap")
	clickRouteComposition(t, r, ui.RoleButton, "Open focus-trap drawer")
	if !r.Focused("Drawer note") {
		t.Fatal("focus did not enter the drawer's native editor")
	}
	r.Type("Keep notes")
	r.Key(0, ui.KeyTab)
	if !r.Focused("Close") {
		t.Fatal("Tab did not reach the drawer's footer")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Drawer note") {
		t.Fatal("Tab did not wrap within the drawer")
	}
	if draft := signalField(&p.trapDraft).Peek(); draft != "Keep notes" {
		t.Fatalf("cycling focus changed the drawer draft: %q", draft)
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Open focus-trap drawer") {
		t.Fatal("Escape did not restore the preview trigger")
	}
}

func TestCreatorDrawerSequentialSnapPreviewTogglesMomentumProjection(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	chooseRouteComposition(t, r, "Drawer configuration", "Drawer Sequential Snaps")
	clickRouteComposition(t, r, ui.RoleButton, "Open sequential drawer")
	handle := func() ui.AccessInfo {
		return routeCompositionAccess(t, r, ui.RoleSlider, "Resize drawer")
	}
	flick := func(distance float32) {
		b := handle().Bounds
		x, y := b.X+b.W/2, b.Y+b.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		r.Advance(10 * time.Millisecond)
		r.MoveTo(ui.Point{X: x, Y: y + distance})
		r.Advance(10 * time.Millisecond)
		r.Release(ui.Point{X: x, Y: y + distance})
	}
	if got := handle().Value; got != "Snap 1 of 3" {
		t.Fatalf("preview opens at %q", got)
	}
	flick(-32)
	if got := handle().Value; got != "Snap 2 of 3" {
		t.Fatalf("short inward flick reached %q", got)
	}
	clickRouteComposition(t, r, ui.RoleSwitch, "Block compact stop")
	flick(32)
	if got := handle().Value; got != "Snap 2 of 3" {
		t.Fatalf("the disabled compact stop changed the preview to %q", got)
	}
	clickRouteComposition(t, r, ui.RoleSwitch, "Block compact stop")
	clickRouteComposition(t, r, ui.RoleSwitch, "Momentum projection")
	if sw := routeCompositionAccess(t, r, ui.RoleSwitch, "Momentum projection"); !sw.Checked {
		t.Fatal("preview did not enable momentum projection")
	}
	if got := handle().Value; got != "Snap 2 of 3" {
		t.Fatalf("toggling projection moved the drawer to %q", got)
	}
	flick(32)
	if _, open := r.AccessByRole(ui.RoleDialog, "Sequential snaps"); open || !r.Focused("Open sequential drawer") {
		t.Fatal("projected outward flick did not close the drawer and restore focus")
	}
}

func TestCreatorDrawerSwipeToOpenPreview(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	chooseRouteComposition(t, r, "Drawer configuration", "Drawer Swipe to Open")
	strip, ok := r.Find("Swipe here")
	if !ok {
		t.Fatal("missing visual swipe area")
	}
	x, y := strip.X+strip.W/2, strip.Y+strip.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: x - 144, Y: y})
	if _, exposed := r.AccessByRole(ui.RoleDialog, "Edge drawer"); exposed {
		t.Fatal("the preview should stay out of the accessibility tree until release")
	}
	r.Advance(180 * time.Millisecond)
	r.Release(ui.Point{X: x - 144, Y: y})
	drawer := routeCompositionAccess(t, r, ui.RoleDialog, "Edge drawer").Bounds
	if drawer.X != 650 || drawer.W != 250 {
		t.Fatalf("swiping the marked strip should open the right drawer: %v", drawer)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Close")
	if !r.Focused("Open edge drawer") {
		t.Fatal("closing should return to the accessible fallback button")
	}
	r.Key(0, ui.KeyEnter)
	routeCompositionAccess(t, r, ui.RoleDialog, "Edge drawer")
}

func TestCreatorDrawerIndentEffectPreviewRestoresPage(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	chooseRouteComposition(t, r, "Drawer configuration", "Drawer Indent Effect")
	page := func() ui.Rect { return routeCompositionAccess(t, r, ui.RoleGroup, "Drawer preview page").Bounds }
	before := page()
	x, y := int(before.X+2), int(before.Y+before.H/2)
	beforePixel := r.Image().RGBAAt(x, y)
	clickRouteComposition(t, r, ui.RoleButton, "Open notifications drawer")
	routeCompositionAccess(t, r, ui.RoleDialog, "Notifications")
	if shrunk := page(); shrunk.W >= before.W || r.Image().RGBAAt(x, y) == beforePixel {
		t.Fatalf("opening the drawer should reveal the backing surface: %v to %v", before, shrunk)
	}
	clickRouteComposition(t, r, ui.RoleButton, "Close")
	if restored := page(); restored != before || !r.Focused("Open notifications drawer") || r.Image().RGBAAt(x, y) != beforePixel {
		t.Fatalf("closing should restore the page, pixel and trigger focus: %v to %v", before, restored)
	}
}

func TestCreatorDrawerNewRecipesLocalizeClose(t *testing.T) {
	var p drawerCompositionPreviewState
	r := drawerSourceTester(&p, 900, 680, nil)
	r.SetLocale(LocaleChinese)
	for _, recipe := range []struct{ label, opener, title string }{
		{"抽屉背景缩进", "打开通知抽屉", "通知"},
		{"滑动打开抽屉", "打开边缘抽屉", "边缘抽屉"},
	} {
		chooseRouteComposition(t, r, "抽屉配置", recipe.label)
		clickRouteComposition(t, r, ui.RoleButton, recipe.opener)
		routeCompositionAccess(t, r, ui.RoleDialog, recipe.title)
		clickRouteComposition(t, r, ui.RoleButton, "关闭")
		if !r.Focused(recipe.opener) {
			t.Fatalf("closing %q should restore the trigger", recipe.label)
		}
	}
}
