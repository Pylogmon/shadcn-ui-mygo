package overlay

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func drawerIndentBounds(t *testing.T, r *ui.Tester, label string) ui.Rect {
	t.Helper()
	page, ok := r.AccessByRole(ui.RoleGroup, label)
	if !ok {
		t.Fatalf("missing indented page %q", label)
	}
	return page.Bounds
}

func TestDrawerIndentTracksAnyDrawerAndAbruptRemoval(t *testing.T) {
	first, second, mountFirst, mountSecond := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	draft := ui.NewSignal("Draft")
	mounts := 0
	secondMounts := 0
	pageColor := color.RGBA{R: 230, G: 220, B: 180, A: 255}
	backColor := color.RGBA{R: 30, G: 60, B: 110, A: 255}
	r := ui.NewTester(view(func() {
		ui.Column().Style(s.Width(400), s.Height(240), s.Overflow(s.Clip)).Children(func() {
			DrawerProvider(func() {
				DrawerIndentBackground().Style(s.Background(s.RGB(backColor.R, backColor.G, backColor.B)))
				DrawerIndent(DrawerIndentProps{}, func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
					ui.TextInput(draft).Label("Page draft")
					func() int { mounts++; return 0 }()
				}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(s.RGB(pageColor.R, pageColor.G, pageColor.B))).Role(ui.RoleGroup).Label("Page")
				ui.Show(mountFirst, func() {
					// TODO(mygo 1.0): Drawer no longer takes a context: give the key to the element it makes with .Key
					Drawer(first, DrawerProps{Title: "First drawer", Size: 205, NonModal: true, PreventOutsideDismiss: true}, func() {
						ui.Box()
						func() int { return 1 }()
					})
				})
				ui.Show(mountSecond, func() {
					// TODO(mygo 1.0): Drawer no longer takes a context: give the key to the element it makes with .Key
					Drawer(second, DrawerProps{Title: "Second drawer", Size: 240, NonModal: true, PreventOutsideDismiss: true}, func() {
						ui.Box()
						func() int { secondMounts++; return 2 }()
					})
				})
			})
		})
	}), 640, 660)
	page := func() ui.Rect { return drawerIndentBounds(t, r, "Page") }
	initial := page()
	if got := r.Image().RGBAAt(26, 150); got != pageColor {
		t.Fatalf("inactive page should cover the background: %v", got)
	}
	first.Set(true)
	r.Frame()
	r.Advance(100 * time.Millisecond)
	if during := page().W; during <= 384 || during >= initial.W {
		t.Fatalf("the page should interpolate while the drawer opens: %v to %g", initial, during)
	}
	r.Advance(time.Second)
	indented := page()
	if indented.W != 384 || r.Image().RGBAAt(26, 150) != backColor {
		t.Fatalf("the page should expose its own background while indented: %v", indented)
	}
	if err := r.Click("Page draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("x")
	{
		next0 := true
		second.Set(next0)
		mountFirst.Set(false)
	}
	r.Frame()
	if secondMounts != 1 {
		t.Fatalf("the replacement drawer should mount its own content once, got %d mounts", secondMounts)
	}
	if got := page(); got != indented {
		t.Fatalf("replacing an open drawer in one frame should keep the page pose: %v to %v", indented, got)
	}
	mountFirst.Set(true)
	r.Frame()
	r.Advance(time.Second)
	first.Set(false)
	r.Frame()
	r.Advance(time.Second)
	if got := page(); got != indented || !r.Focused("Page draft") || mounts != 1 || draft.Get() == "Draft" {
		t.Fatalf("the remaining drawer should keep the page indented and editable: %v draft=%q mounts=%d", got, draft.Get(), mounts)
	}
	mountSecond.Set(false)
	r.Frame()
	r.Advance(90 * time.Millisecond)
	if during := page().W; during <= 384 || during >= initial.W {
		t.Fatalf("the last drawer's abrupt removal should animate from the current pose: %g", during)
	}
	r.Advance(time.Second)
	if page() != initial || r.Image().RGBAAt(26, 150) != pageColor || r.FrameRequested() {
		t.Fatal("the page and background should restore and become idle")
	}
	if writes := r.OwnedWrites(); len(writes) != 0 {
		t.Errorf("replacing the drawer wrote signals in a read-only scope: %v", writes)
	}
}

func TestDrawerIndentScopesAreIndependent(t *testing.T) {
	outer, inner := ui.NewSignal(false), ui.NewSignal(true)
	r := ui.NewTesterWith(view(func() {
		DrawerProvider(func() {
			DrawerIndent(DrawerIndentProps{}, nil).Style(s.Width(360), s.Height(100)).Role(ui.RoleGroup).Label("Outer page")
			DrawerProvider(func() {
				DrawerIndent(DrawerIndentProps{}, nil).Style(s.Width(360), s.Height(100)).Role(ui.RoleGroup).Label("Inner page")
				Drawer(inner, DrawerProps{Title: "Inner scope drawer", NonModal: true, Size: 200}, nil)
			})
			Drawer(outer, DrawerProps{Title: "Outer scope drawer", NonModal: true, Size: 220}, nil)
		})
		DrawerIndent(DrawerIndentProps{}, nil).Style(s.Width(360), s.Height(100)).Role(ui.RoleGroup).Label("Outside both pages")
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	check := func(label string, width float32) {
		t.Helper()
		if got := drawerIndentBounds(t, r, label).W; math.Abs(float64(got-width)) > .05 {
			t.Fatalf("%s width=%g, want %g", label, got, width)
		}
	}
	check("Outer page", 360)
	check("Inner page", 345.6)
	check("Outside both pages", 360)
	{
		next0, next1 := true, false
		outer.Set(next0)
		inner.Set(next1)
	}
	r.Frame()
	check("Outer page", 345.6)
	check("Inner page", 360)
	check("Outside both pages", 360)
	if r.FrameRequested() {
		t.Fatal("reduced motion should settle both scopes immediately")
	}
}

func TestDrawerIndentFollowsEdgePreviewAndDismissSwipe(t *testing.T) {
	open := ui.NewSignal(false)
	zero := float32(0)
	r := ui.NewTesterWith(view(func() {
		DrawerProvider(func() {
			DrawerIndent(DrawerIndentProps{Scale: .9, Lift: &zero}, nil).Style(s.Width(400), s.Height(200)).Role(ui.RoleGroup).Label("Swipe page")
			DrawerSwipeArea(open, DrawerSwipeAreaProps{Side: Right})
			Drawer(open, DrawerProps{Title: "Swipe scope drawer", Side: Right, Size: 300, NonModal: true, HandleOnly: true,
				PreventOutsideDismiss: true}, nil)
		})
	}), 640, 660, ui.TesterOptions{ReduceMotion: true})
	page := func() ui.Rect { return drawerIndentBounds(t, r, "Swipe page") }
	initial := page()
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 544, Y: 330})
	if got := page(); math.Abs(float64(got.W-388)) > .05 || got.Y != initial.Y || open.Get() {
		t.Fatalf("the page should track the uncommitted 30%% opening travel: %v, open=%v", got, open.Get())
	}
	r.CancelPress()
	if page() != initial || r.FrameRequested() {
		t.Fatal("canceling the preview should restore the page immediately with reduced motion")
	}
	r.Press(ui.Point{X: 634, Y: 330}, 0)
	r.MoveTo(ui.Point{X: 444, Y: 330})
	r.Release(ui.Point{X: 444, Y: 330})
	if !open.Get() || page().W != 360 {
		t.Fatal("a committed drawer should reach the full page pose")
	}
	h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok {
		t.Fatal("missing closing gesture handle")
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 90, Y: y})
	if got := page(); math.Abs(float64(got.W-372)) > .05 {
		t.Fatalf("the page should expand as the drawer is pulled outward: %v", got)
	}
	r.CancelPress()
	if page().W != 360 || r.FrameRequested() {
		t.Fatal("canceling dismissal should restore the fully open page pose")
	}
}
