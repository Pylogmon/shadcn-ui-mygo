package overlay

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDrawerSwipeAreaPreviewsRollsBackAndCommits(t *testing.T) {
	open, opened, closed := false, 0, 0
	draft := "Preview state"
	builds := 0
	var opener, field ui.Handle
	r := ui.NewTester(view(func(c *ui.Context) {
		ui.Box(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).Background(ui.RGB(240, 240, 240)).PassThrough()
		button := ui.Button(c, "Keyboard opener").Bind(&opener)
		if button.Clicked() {
			open = true
		}
		DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{Side: Right})
		Drawer(c, &open, DrawerProps{Title: "From the edge", Side: Right, Size: 300, InitialFocus: &field, ReturnFocus: &opener,
			OnOpenChange: func(value bool) {
				if value {
					opened++
				} else {
					closed++
				}
			}}, func() {
			e := ui.TextInput(c, &draft).Label("Drawer draft").Bind(&field)
			ui.Local(e, "drawer-opening-draft", func() int { builds++; return 0 })
		}).Background(ui.RGB(80, 130, 180))
	}), 640, 660)
	pixel := func() color.RGBA { return r.Image().RGBAAt(615, 340) }
	base := pixel()
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard opener") {
		t.Fatal("the gesture area should not enter keyboard navigation")
	}
	move := func(distance float32) {
		r.Press(634, 330)
		r.Advance(20 * time.Millisecond)
		r.Move(634-distance, 330)
	}
	move(100)
	if got := pixel(); got == base || open || opened != 0 || !r.Focused("Keyboard opener") {
		t.Fatalf("the panel should peek without taking focus or reporting open: pixel=%v open=%v callbacks=%d", got, open, opened)
	}
	if _, exists := r.AccessByRole(ui.RoleDialog, "From the edge"); exists {
		t.Fatal("the uncommitted preview should stay out of the accessibility tree")
	}
	r.Advance(150 * time.Millisecond)
	started := pixel()
	r.Release(534, 330)
	r.Advance(100 * time.Millisecond)
	if got := pixel(); got == started || got == base || open {
		t.Fatalf("short slow release should retract through an intermediate pose: pixel=%v open=%v", got, open)
	}
	r.Advance(450 * time.Millisecond)
	if pixel() != base || r.FramePending() || opened != 0 || closed != 0 {
		t.Fatal("the abandoned preview should disappear without a callback")
	}
	move(45)
	r.Advance(10 * time.Millisecond)
	beforeCommit := builds
	r.Release(589, 330)
	if !open || opened != 1 || !r.Focused("Drawer draft") {
		t.Fatalf("quick inward motion should open and focus the real field: open=%v callbacks=%d", open, opened)
	}
	if d, exists := r.AccessByRole(ui.RoleDialog, "From the edge"); !exists || d.Bounds.X < 570 || d.Bounds.X > 605 {
		t.Fatalf("the committed drawer should move from the visible preview: %v", d.Bounds)
	}
	r.Advance(time.Second)
	if builds != beforeCommit || r.FramePending() {
		t.Fatalf("the committed drawer should reuse the preview content and become idle: builds=%d before=%d", builds, beforeCommit)
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(time.Second)
	if open || closed != 1 || !r.Focused("Keyboard opener") {
		t.Fatal("closing the swipe-open drawer should return focus to the normal trigger")
	}
}

func TestDrawerSwipeAreaSlowDistanceOnAllEdges(t *testing.T) {
	for _, test := range []struct {
		name string
		side Placement
		x, y float32
	}{
		{"bottom", Bottom, 320, 654},
		{"top", Top, 320, 6},
		{"left", Left, 6, 330},
		{"right", Right, 634, 330},
	} {
		t.Run(test.name, func(t *testing.T) {
			open := false
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{Side: test.side})
				Drawer(c, &open, DrawerProps{Title: "Touch opened", Side: test.side, Size: 240}, nil)
			}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.UsePointer(ui.PointerTouch, .5)
			delta := drawerPoint(-120, test.side)
			r.Press(test.x, test.y)
			r.Advance(200 * time.Millisecond)
			r.Move(test.x+delta.X, test.y+delta.Y)
			r.Advance(200 * time.Millisecond)
			r.Release(test.x+delta.X, test.y+delta.Y)
			if d, ok := r.AccessByRole(ui.RoleDialog, "Touch opened"); !ok || !open || r.FramePending() {
				t.Fatalf("half of the panel extent should commit the touch swipe immediately: open=%v panel=%v", open, d.Bounds)
			}
		})
	}
}

func TestDrawerSwipeAreaNativeTouchSharesAxisWithScroll(t *testing.T) {
	open := false
	opens := 0
	var scroll ui.ScrollState
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		ui.Scroll(c).Fill().TrackScroll(&scroll).Children(func() {
			ui.Box(c).Height(1200).Shrink(0)
			DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{Side: Right})
		})
		Drawer(c, &open, DrawerProps{
			Title: "From the scroll edge", Side: Right, Size: 240,
			OnOpenChange: func(value bool) {
				if value {
					opens++
				}
			},
		}, nil).Background(ui.RGB(80, 130, 180))
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.FingerDown(610, 340)
	r.FingerMove(610, 320)
	r.FingerMove(610, 260)
	r.FingerUp(610, 260)
	if open || scroll.Y != 60 {
		t.Fatalf("vertical touch should scroll the page: open=%v Y=%v", open, scroll.Y)
	}
	drag := func() {
		r.FingerDown(610, 340)
		r.FingerMove(590, 340)
		r.Advance(20 * time.Millisecond)
		r.FingerMove(470, 340)
		r.Advance(200 * time.Millisecond)
	}
	pixel := func() color.RGBA { return r.Image().RGBAAt(570, 340) }
	background := pixel()
	drag()
	if pixel() == background {
		t.Fatal("a long drag should reveal the preview while the finger is held")
	}
	r.FingerCancel()
	if open || opens != 0 || pixel() != background {
		t.Fatalf("canceling a long swipe should retract it: open=%v callbacks=%d", open, opens)
	}
	drag()
	if open || opens != 0 {
		t.Fatal("dragging should preview the drawer until release")
	}
	r.FingerUp(470, 340)
	if !open || opens != 1 || scroll.Y != 60 {
		t.Fatalf("horizontal touch should open the drawer once: open=%v callbacks=%d Y=%v", open, opens, scroll.Y)
	}
}

func TestDrawerSwipeAreaRejectsCrossAxisCancelAndReconfiguration(t *testing.T) {
	open, disabled := false, false
	pageClicks := 0
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		if ui.ButtonBase(c).Absolute().Right(0).Top(0).Size(30, 80).Label("Edge page action").Clicked() {
			pageClicks++
		}
		DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{Side: Right, LogicalSide: true, Disabled: disabled})
		Drawer(c, &open, DrawerProps{Title: "Ignored opening", Side: Right, LogicalSide: true, Size: 300}, nil)
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Press(634, 330)
	r.Move(630, 390)
	r.Move(414, 395)
	r.Release(414, 395)
	if open {
		t.Fatal("a cross-axis opening gesture should not be reassigned")
	}
	r.Press(634, 330)
	r.Move(434, 330)
	r.CancelPress()
	if open || r.FramePending() {
		t.Fatal("pointer cancel should discard a long preview immediately with reduced motion")
	}
	r.Press(634, 330)
	r.Move(434, 330)
	disabled = true
	r.Frame()
	r.Move(394, 330)
	r.Release(394, 330)
	if open || r.FramePending() {
		t.Fatal("disabling the area should discard its captured gesture")
	}
	r.ClickAt(634, 30)
	if pageClicks != 1 || open {
		t.Fatalf("a disabled swipe area should pass through to the page: clicks=%d open=%v", pageClicks, open)
	}
	disabled = false
	r.Frame()
	r.Press(634, 330)
	r.Move(434, 330)
	r.SetSize(700, 660)
	r.Release(394, 330)
	if open || r.FramePending() {
		t.Fatal("resizing the window should discard coordinates from the old edge")
	}
	r.SetDirection(ui.RightToLeft)
	r.Press(6, 330)
	r.Move(186, 330)
	r.Release(186, 330)
	if panel, ok := r.AccessByRole(ui.RoleDialog, "Ignored opening"); !ok || !open || panel.Bounds.X != 0 {
		t.Fatalf("logical end should swipe in from the left in RTL: open=%v panel=%v", open, panel.Bounds)
	}
}

func TestDrawerSwipeAreaUsesMeasuredFitContentThreshold(t *testing.T) {
	open := false
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{})
		Drawer(c, &open, DrawerProps{Title: "Fitted edge", FitContent: true, HideHeader: true, HideClose: true, NoScroll: true}, func() {
			ui.Box(c).Height(100)
		})
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	slowSwipe := func(distance float32) {
		r.Press(320, 654)
		r.Advance(180 * time.Millisecond)
		r.Move(320, 654-distance)
		r.Advance(180 * time.Millisecond)
		r.Release(320, 654-distance)
	}
	slowSwipe(60)
	if open || r.FramePending() {
		t.Fatal("the slow swipe should measure the popup before choosing its cutoff")
	}
	slowSwipe(75)
	if d, ok := r.AccessByRole(ui.RoleDialog, "Fitted edge"); !ok || !open || d.Bounds.H != 133 || d.Bounds.Y+d.Bounds.H != 660 {
		t.Fatalf("the fitted drawer should open at its natural size: open=%v bounds=%v", open, d.Bounds)
	}
}

func TestDrawerSwipeAreaUnmountClearsCapturedPreview(t *testing.T) {
	open, showArea, showDrawer := false, true, true
	var registry drawerSwipeRegistry
	r := ui.NewTester(view(func(c *ui.Context) {
		registry = drawerSwipeRegistryFor(c)
		if showArea {
			DrawerSwipeArea(c.Key("edge-area"), &open, DrawerSwipeAreaProps{Side: Right})
		}
		if showDrawer {
			Drawer(c.Key("edge-panel"), &open, DrawerProps{Title: "Unmounted edge", Side: Right, Size: 250}, nil).
				Background(ui.RGB(80, 130, 180))
		}
	}), 640, 660)
	pixel := func() color.RGBA { return r.Image().RGBAAt(617, 330) }
	base := pixel()
	r.Press(634, 330)
	r.Move(520, 330)
	if pixel() == base {
		t.Fatal("missing preview before the gesture area was removed")
	}
	showArea = false
	r.Frame()
	r.Advance(time.Second)
	r.Release(487, 330)
	if open || pixel() != base || r.FramePending() {
		t.Fatal("removing the gesture area should clear its preview and capture")
	}
	showArea = true
	r.Frame()
	r.Press(634, 330)
	r.Advance(20 * time.Millisecond)
	r.Move(469, 330)
	r.Release(469, 330)
	if !open {
		t.Fatal("the replacement area should be able to start a new gesture")
	}
	showArea, showDrawer = false, false
	r.Frame()
	if len(registry) != 0 {
		t.Fatal("the window should release the state shared by the removed area and drawer")
	}
}
