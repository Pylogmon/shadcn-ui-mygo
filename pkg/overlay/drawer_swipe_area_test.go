package overlay

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDrawerSwipeAreaPreviewsRollsBackAndCommits(t *testing.T) {
	open, opened, closed := ui.NewSignal(false), 0, 0
	draft := ui.NewSignal("Preview state")
	builds := 0
	var opener, field ui.Element
	r := ui.NewTester(view(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0), s.Background(s.RGB(240, 240, 240))).PassThrough(true)
		button := ui.Button("Keyboard opener").Ref(&opener)
		// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		button.OnClick(func() {
			open.Set(true)
		})
		DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: Right})
		Drawer(open, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(80, 130, 180))) }, Title: "From the edge", Side: Right, Size: 300, InitialFocus: &field, ReturnFocus: &opener,
			OnOpenChange: func(value bool) {
				if value {
					opened++
				} else {
					closed++
				}
			}}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
			ui.TextInput(draft).Label("Drawer draft").Ref(&field)
			func() int { builds++; return 0 }()
		})
	}), 640, 660)
	pixel := func() color.RGBA { return r.Image().RGBAAt(615, 340) }
	base := pixel()
	r.Key(0, ui.KeyTab)
	if !r.Focused("Keyboard opener") {
		t.Fatal("the gesture area should not enter keyboard navigation")
	}
	move := func(distance float32) {
		r.Press(ui.Point{X: 634, Y: 330}, 0)
		r.Advance(20 * time.Millisecond)
		r.MoveTo(ui.Point{X: 634 - distance, Y: 330})
	}
	move(100)
	if got := pixel(); got == base || open.Get() || opened != 0 || !r.Focused("Keyboard opener") {
		t.Fatalf("the panel should peek without taking focus or reporting open: pixel=%v open=%v callbacks=%d", got, open.Get(), opened)
	}
	if _, exists := r.AccessByRole(ui.RoleDialog, "From the edge"); exists {
		t.Fatal("the uncommitted preview should stay out of the accessibility tree")
	}
	r.Advance(150 * time.Millisecond)
	started := pixel()
	r.Release(ui.Point{X: 534, Y: 330})
	r.Advance(100 * time.Millisecond)
	if got := pixel(); got == started || got == base || open.Get() {
		t.Fatalf("short slow release should retract through an intermediate pose: pixel=%v open=%v", got, open.Get())
	}
	r.Advance(450 * time.Millisecond)
	if pixel() != base || r.FrameRequested() || opened != 0 || closed != 0 {
		t.Fatal("the abandoned preview should disappear without a callback")
	}
	move(45)
	r.Advance(10 * time.Millisecond)
	beforeCommit := builds
	r.Release(ui.Point{X: 589, Y: 330})
	if !open.Get() || opened != 1 || !r.Focused("Drawer draft") {
		t.Fatalf("quick inward motion should open and focus the real field: open=%v callbacks=%d", open.Get(), opened)
	}
	if d, exists := r.AccessByRole(ui.RoleDialog, "From the edge"); !exists || d.Bounds.X <= 340 || d.Bounds.X >= 595 {
		t.Fatalf("the committed drawer should move from the visible preview: %v", d.Bounds)
	}
	r.Advance(time.Second)
	if builds != beforeCommit || r.FrameRequested() {
		t.Fatalf("the committed drawer should reuse the preview content and become idle: builds=%d before=%d", builds, beforeCommit)
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(time.Second)
	if open.Get() || closed != 1 || !r.Focused("Keyboard opener") {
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
			open := ui.NewSignal(false)
			r := ui.NewTesterWith(view(func() {
				DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: test.side})
				Drawer(open, DrawerProps{Title: "Touch opened", Side: test.side, Size: 240}, nil)
			}), 640, 660, ui.TesterOptions{ReduceMotion: true})
			r.UsePointer(ui.PointerTouch, .5)
			delta := drawerPoint(-120, test.side)
			r.Press(ui.Point{X: test.x, Y: test.y}, 0)
			r.Advance(200 * time.Millisecond)
			r.MoveTo(ui.Point{X: test.x + delta.X, Y: test.y + delta.Y})
			r.Advance(200 * time.Millisecond)
			r.Release(ui.Point{X: test.x + delta.X, Y: test.y + delta.Y})
			if d, ok := r.AccessByRole(ui.RoleDialog, "Touch opened"); !ok || !open.Get() || r.FrameRequested() {
				t.Fatalf("half of the panel extent should commit the touch swipe immediately: open=%v panel=%v", open.Get(), d.Bounds)
			}
		})
	}
}

func TestDrawerSwipeAreaNativeTouchSharesAxisWithScroll(t *testing.T) {
	open := ui.NewSignal(false)
	opens := 0
	var scroll ui.ScrollState = *ui.NewScrollState()
	r := ui.NewTesterWith(view(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(&scroll).Children(func() {
			ui.Box().Style(s.Height(1200), s.NoShrink(true))
			DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: Right})
		})
		Drawer(open, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(80, 130, 180))) },
			Title: "From the scroll edge", Side: Right, Size: 240,
			OnOpenChange: func(value bool) {
				if value {
					opens++
				}
			},
		}, nil)
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	r.FingerDown(ui.Point{X: 610, Y: 340})
	r.FingerMove(ui.Point{X: 610, Y: 320})
	r.FingerMove(ui.Point{X: 610, Y: 260})
	r.Advance(120 * time.Millisecond)
	r.FingerUp(ui.Point{X: 610, Y: 260})
	if open.Get() || scroll.Y() != 60 {
		t.Fatalf("vertical touch should scroll the page: open=%v Y=%v", open.Get(), scroll.Y())
	}
	drag := func() {
		r.FingerDown(ui.Point{X: 610, Y: 340})
		r.FingerMove(ui.Point{X: 590, Y: 340})
		r.Advance(20 * time.Millisecond)
		r.FingerMove(ui.Point{X: 470, Y: 340})
		r.Advance(200 * time.Millisecond)
	}
	pixel := func() color.RGBA { return r.Image().RGBAAt(570, 340) }
	background := pixel()
	drag()
	if pixel() == background {
		t.Fatal("a long drag should reveal the preview while the finger is held")
	}
	r.FingerCancel()
	if open.Get() || opens != 0 || pixel() != background {
		t.Fatalf("canceling a long swipe should retract it: open=%v callbacks=%d", open.Get(), opens)
	}
	drag()
	if open.Get() || opens != 0 {
		t.Fatal("dragging should preview the drawer until release")
	}
	r.FingerUp(ui.Point{X: 470, Y: 340})
	if !open.Get() || opens != 1 || scroll.Y() != 60 {
		t.Fatalf("horizontal touch should open the drawer once: open=%v callbacks=%d Y=%v", open.Get(), opens, scroll.Y())
	}
}

func TestDrawerSwipeAreaRejectsCrossAxisCancelAndReconfiguration(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	pageClicks := 0
	r := ui.NewTesterWith(view(func() {
		// TODO(mygo 1.0): this handler changes pageClicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.ButtonBase().Style(s.Position(s.Absolute), s.Right(0), s.Top(0), s.Width(30), s.Height(80)).Label("Edge page action").OnClick(func() {
			pageClicks++
		})
		DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: Right, LogicalSide: true, DisabledSource: disabled.Get})
		Drawer(open, DrawerProps{Title: "Ignored opening", Side: Right, LogicalSide: true, Size: 300}, nil)
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 630, Y: 390})
	r.MoveTo(ui.Point{X: 414, Y: 395})
	r.Release(ui.Point{X: 414, Y: 395})
	if open.Get() {
		t.Fatal("a cross-axis opening gesture should not be reassigned")
	}
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 434, Y: 330})
	r.CancelPress()
	if open.Get() || r.FrameRequested() {
		t.Fatal("pointer cancel should discard a long preview immediately with reduced motion")
	}
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 434, Y: 330})
	disabled.Set(true)
	r.Frame()
	r.MoveTo(ui.Point{X: 394, Y: 330})
	r.Release(ui.Point{X: 394, Y: 330})
	if open.Get() || r.FrameRequested() {
		t.Fatal("disabling the area should discard its captured gesture")
	}
	r.ClickAt(ui.Point{X: 634, Y: 30})
	if pageClicks != 1 || open.Get() {
		t.Fatalf("a disabled swipe area should pass through to the page: clicks=%d open=%v", pageClicks, open.Get())
	}
	disabled.Set(false)
	r.Frame()
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 434, Y: 330})
	r.Resize(700, 660)
	r.Release(ui.Point{X: 394, Y: 330})
	if open.Get() || r.FrameRequested() {
		t.Fatal("resizing the window should discard coordinates from the old edge")
	}
	r.SetDirection(ui.RightToLeft)
	r.Press(ui.Point{X: 6, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 186, Y: 330})
	r.Release(ui.Point{X: 186, Y: 330})
	if panel, ok := r.AccessByRole(ui.RoleDialog, "Ignored opening"); !ok || !open.Get() || panel.Bounds.X != 0 {
		t.Fatalf("logical end should swipe in from the left in RTL: open=%v panel=%v", open.Get(), panel.Bounds)
	}
}

func TestDrawerSwipeAreaUsesMeasuredFitContentThreshold(t *testing.T) {
	open := ui.NewSignal(false)
	r := ui.NewTesterWith(view(func() {
		DrawerSwipeArea(open, DrawerSwipeAreaProps{})
		Drawer(open, DrawerProps{Title: "Fitted edge", FitContent: true, HideHeader: true, HideClose: true, NoScroll: true}, func() {
			ui.Box().Style(s.Height(100))
		})
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	slowSwipe := func(distance float32) {
		r.Press(ui.Point{X: 320, Y: 654}, 0)
		r.Advance(180 * time.Millisecond)
		r.MoveTo(ui.Point{X: 320, Y: 654 - distance})
		r.Advance(180 * time.Millisecond)
		r.Release(ui.Point{X: 320, Y: 654 - distance})
	}
	slowSwipe(60)
	if open.Get() || r.FrameRequested() {
		t.Fatal("the slow swipe should measure the popup before choosing its cutoff")
	}
	slowSwipe(75)
	if d, ok := r.AccessByRole(ui.RoleDialog, "Fitted edge"); !ok || !open.Get() || d.Bounds.H != 133 || d.Bounds.Y+d.Bounds.H != 660 {
		t.Fatalf("the fitted drawer should open at its natural size: open=%v bounds=%v", open.Get(), d.Bounds)
	}
}

func TestDrawerSwipeAreaUnmountClearsCapturedPreview(t *testing.T) {
	open, showArea, showDrawer := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	r := ui.NewTester(view(func() {
		ui.Show(showArea, func() {
			// TODO(mygo 1.0): DrawerSwipeArea no longer takes a context: give the key to the element it makes with .Key
			DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: Right})
		})
		ui.Show(showDrawer, func() {
			// TODO(mygo 1.0): Drawer no longer takes a context: give the key to the element it makes with .Key
			Drawer(open, DrawerProps{ConfigurePanel: func(panel ui.Element) {
				panel.
					Style(s.Background(s.RGB(80, 130, 180)))
			}, Title: "Unmounted edge", Side: Right, Size: 250}, nil)
		})
	}), 640, 660)
	pixel := func() color.RGBA { return r.Image().RGBAAt(617, 330) }
	base := pixel()
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 520, Y: 330})
	if pixel() == base {
		t.Fatal("missing preview before the gesture area was removed")
	}
	showArea.Set(false)
	r.Frame()
	r.Advance(time.Second)
	r.Release(ui.Point{X: 487, Y: 330})
	if open.Get() || pixel() != base || r.FrameRequested() {
		t.Fatal("removing the gesture area should clear its preview and capture")
	}
	showArea.Set(true)
	r.Frame()
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.Advance(20 * time.Millisecond)
	r.MoveTo(ui.Point{X: 469, Y: 330})
	r.Release(ui.Point{X: 469, Y: 330})
	if !open.Get() {
		t.Fatal("the replacement area should be able to start a new gesture")
	}
	showArea.Set(false)
	showDrawer.Set(false)
	r.Frame()
	if r.HasText("Unmounted edge") || r.FrameRequested() {
		t.Fatal("the window should release the state shared by the removed area and drawer")
	}
}
