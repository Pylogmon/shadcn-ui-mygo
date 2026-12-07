package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func requireDrawerBackdropShade(t *testing.T, r *ui.Tester, want int) {
	t.Helper()
	if got := int(r.Image().RGBAAt(16, 16).R); got < want-2 || got > want+2 {
		t.Fatalf("backdrop red channel=%d, want %d", got, want)
	}
}

func TestDrawerBackdropFollowsDragAndReturnsOnCancel(t *testing.T) {
	open := ui.NewSignal(true)
	r := ui.NewTester(view(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGB(240, 240, 240)))
		Drawer(open, DrawerProps{Title: "Shade drawer", Size: 300, HideClose: true}, nil)
	}), 640, 660)
	shade := func() uint8 { return r.Image().RGBAAt(16, 16).R }
	press := func() float32 {
		t.Helper()
		panel, ok := r.AccessByRole(ui.RoleDialog, "Shade drawer")
		if !ok {
			t.Fatal("missing drawer panel")
		}
		y := panel.Bounds.Y + 24
		r.Press(ui.Point{X: 320, Y: y}, 0)
		r.Advance(20 * time.Millisecond)
		return y
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 216)
	y := press()
	r.MoveTo(ui.Point{X: 320, Y: y + 75})
	requireDrawerBackdropShade(t, r, 222)
	r.MoveTo(ui.Point{X: 320, Y: y + 30})
	requireDrawerBackdropShade(t, r, 218)
	r.MoveTo(ui.Point{X: 320, Y: y + 120})
	dragged := shade()
	r.CancelPress()
	r.Advance(70 * time.Millisecond)
	if got := shade(); got <= 216 || got >= dragged {
		t.Fatalf("backdrop should follow the drawer back to rest, got %d from %d", got, dragged)
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 216)
	if !open.Get() || r.FrameRequested() {
		t.Fatal("cancel should keep the drawer open and finish animating")
	}
	y = press()
	r.MoveTo(ui.Point{X: 320, Y: y + 120})
	requireDrawerBackdropShade(t, r, 226)
	r.Advance(330 * time.Millisecond)
	r.Release(ui.Point{X: 320, Y: y + 120})
	if open.Get() || shade() < 224 {
		t.Fatalf("release should close from the current shade: open=%v shade=%d", open.Get(), shade())
	}
	r.Advance(100 * time.Millisecond)
	if got := shade(); got <= 226 || got >= 240 {
		t.Fatalf("backdrop should still be fading during exit, got %d", got)
	}
	r.Advance(time.Second)
	requireDrawerBackdropShade(t, r, 240)
}

func TestDrawerBackdropSnapFloorAndReducedMotion(t *testing.T) {
	open, snap := ui.NewSignal(true), ui.NewSignal(2)
	r := ui.NewTesterWith(view(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGB(240, 240, 240)))
		Drawer(open, DrawerProps{Title: "Snap shade", Side: Right, Size: 350, HandleOnly: true, HideClose: true,
			SnapPoints: []DrawerSnapPoint{{Size: 140}, {Size: 250}, {Size: 350}}, ActiveSnap: snap,
			PreventSwipeDismiss: true}, nil)
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	r.UsePointer(ui.PointerTouch, .5)
	requireDrawerBackdropShade(t, r, 216)
	handle, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok {
		t.Fatal("missing native drag handle")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 25, Y: y})
	requireDrawerBackdropShade(t, r, 222)
	r.MoveTo(ui.Point{X: x + 150, Y: y})
	requireDrawerBackdropShade(t, r, 228)
	r.CancelPress()
	requireDrawerBackdropShade(t, r, 216)
	snap.Set(0)
	r.Frame()
	requireDrawerBackdropShade(t, r, 228)
	snap.Set(2)
	r.Frame()
	requireDrawerBackdropShade(t, r, 216)
}

func TestDrawerNestedBackdropPaintsOneLayer(t *testing.T) {
	parent, child := ui.NewSignal(true), ui.NewSignal(false)
	r := ui.NewTesterWith(view(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGB(240, 240, 240)))
		Drawer(parent, DrawerProps{Title: "Parent shade", Size: 320}, func() {
			Drawer(child, DrawerProps{Title: "Child shade", Size: 220}, nil)
		})
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	before := r.Image().RGBAAt(16, 16)
	child.Set(true)
	r.Frame()
	if after := r.Image().RGBAAt(16, 16); before != after {
		t.Fatalf("opening the nested drawer compounded the backdrop: before=%v after=%v", before, after)
	}
	panel, ok := r.AccessByRole(ui.RoleDialog, "Child shade")
	if !ok {
		t.Fatal("missing nested drawer")
	}
	x, y := panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+24
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x, Y: y + 60})
	moved, _ := r.AccessByRole(ui.RoleDialog, "Child shade")
	if moved.Bounds.Y <= panel.Bounds.Y || r.Image().RGBAAt(16, 16) != before {
		t.Fatal("the nested drawer's own swipe should leave the parent backdrop steady")
	}
	r.CancelPress()
	r.ClickAt(ui.Point{X: 16, Y: 16})
	if !parent.Get() || child.Get() || r.Image().RGBAAt(16, 16) != before {
		t.Fatal("the nested overlay should still dismiss the child alone and keep the parent shade")
	}
}
