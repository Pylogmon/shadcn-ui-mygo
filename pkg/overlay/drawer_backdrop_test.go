package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func requireDrawerBackdropShade(t *testing.T, r *ui.Tester, want int) {
	t.Helper()
	if got := int(r.Image().RGBAAt(16, 16).R); got < want-2 || got > want+2 {
		t.Fatalf("backdrop red channel=%d, want %d", got, want)
	}
}

func TestDrawerBackdropFollowsDragAndReturnsOnCancel(t *testing.T) {
	open := true
	r := ui.NewTester(view(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Background(ui.RGB(240, 240, 240))
		Drawer(c, &open, DrawerProps{Title: "Shade drawer", Size: 300, HideClose: true}, nil)
	}), 640, 660)
	shade := func() uint8 { return r.Image().RGBAAt(16, 16).R }
	press := func() float32 {
		t.Helper()
		panel, ok := r.AccessByRole(ui.RoleDialog, "Shade drawer")
		if !ok {
			t.Fatal("missing drawer panel")
		}
		y := panel.Bounds.Y + 24
		r.Press(320, y)
		r.Advance(20 * time.Millisecond)
		return y
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 216)
	y := press()
	r.Move(320, y+75)
	requireDrawerBackdropShade(t, r, 222)
	r.Move(320, y+30)
	requireDrawerBackdropShade(t, r, 218)
	r.Move(320, y+120)
	dragged := shade()
	r.CancelPress()
	r.Advance(70 * time.Millisecond)
	if got := shade(); got <= 216 || got >= dragged {
		t.Fatalf("backdrop should follow the drawer back to rest, got %d from %d", got, dragged)
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 216)
	if !open || r.FramePending() {
		t.Fatal("cancel should keep the drawer open and finish animating")
	}
	y = press()
	r.Move(320, y+120)
	requireDrawerBackdropShade(t, r, 226)
	r.Advance(330 * time.Millisecond)
	r.Release(320, y+120)
	if open || shade() < 224 {
		t.Fatalf("release should close from the current shade: open=%v shade=%d", open, shade())
	}
	r.Advance(100 * time.Millisecond)
	if got := shade(); got <= 226 || got >= 240 {
		t.Fatalf("backdrop should still be fading during exit, got %d", got)
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 240)
}

func TestDrawerBackdropSnapFloorAndReducedMotion(t *testing.T) {
	open, snap := true, 2
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Background(ui.RGB(240, 240, 240))
		Drawer(c, &open, DrawerProps{Title: "Snap shade", Side: Right, Size: 350, HandleOnly: true, HideClose: true,
			SnapPoints: []DrawerSnapPoint{{Size: 140}, {Size: 250}, {Size: 350}}, ActiveSnap: &snap,
			PreventSwipeDismiss: true}, nil)
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.UsePointer(ui.PointerTouch, .5)
	requireDrawerBackdropShade(t, r, 216)
	handle, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok {
		t.Fatal("missing native drag handle")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(x, y)
	r.Move(x+25, y)
	requireDrawerBackdropShade(t, r, 222)
	r.Move(x+150, y)
	requireDrawerBackdropShade(t, r, 228)
	r.CancelPress()
	requireDrawerBackdropShade(t, r, 216)
	snap = 0
	r.Frame()
	requireDrawerBackdropShade(t, r, 228)
	snap = 2
	r.Frame()
	requireDrawerBackdropShade(t, r, 216)
}

func TestDrawerNestedBackdropPaintsOneLayer(t *testing.T) {
	parent, child := true, false
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Background(ui.RGB(240, 240, 240))
		Drawer(c, &parent, DrawerProps{Title: "Parent shade", Size: 320}, func() {
			Drawer(c, &child, DrawerProps{Title: "Child shade", Size: 220}, nil)
		})
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	before := r.Image().RGBAAt(16, 16)
	child = true
	r.Frame()
	if after := r.Image().RGBAAt(16, 16); before != after {
		t.Fatalf("opening the nested drawer compounded the backdrop: before=%v after=%v", before, after)
	}
	panel, ok := r.AccessByRole(ui.RoleDialog, "Child shade")
	if !ok {
		t.Fatal("missing nested drawer")
	}
	x, y := panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+24
	r.Press(x, y)
	r.Move(x, y+60)
	moved, _ := r.AccessByRole(ui.RoleDialog, "Child shade")
	if moved.Bounds.Y <= panel.Bounds.Y || r.Image().RGBAAt(16, 16) != before {
		t.Fatal("the nested drawer's own swipe should leave the parent backdrop steady")
	}
	r.CancelPress()
	r.ClickAt(16, 16)
	if !parent || child || r.Image().RGBAAt(16, 16) != before {
		t.Fatal("the nested overlay should still dismiss the child alone and keep the parent shade")
	}
}
