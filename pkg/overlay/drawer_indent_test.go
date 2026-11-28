package overlay

import (
	"image/color"
	"math"
	"testing"
	"time"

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
	first, second, mountFirst, mountSecond := false, false, true, true
	draft := "Draft"
	mounts := 0
	secondMounts := 0
	pageColor := color.RGBA{R: 230, G: 220, B: 180, A: 255}
	backColor := color.RGBA{R: 30, G: 60, B: 110, A: 255}
	r := ui.NewTester(view(func(c *ui.Context) {
		ui.Column(c).Size(400, 240).Clip().Children(func() {
			DrawerProvider(c, func() {
				DrawerIndentBackground(c).Background(ui.RGB(backColor.R, backColor.G, backColor.B))
				DrawerIndent(c, DrawerIndentProps{}, func() {
					e := ui.TextInput(c, &draft).Label("Page draft")
					ui.Local(e, "indent-draft", func() int { mounts++; return 0 })
				}).Fill().Padding(24).Role(ui.RoleGroup).Label("Page").Background(ui.RGB(pageColor.R, pageColor.G, pageColor.B))
				if mountFirst {
					Drawer(c.Key("first"), &first, DrawerProps{Title: "First drawer", Size: 205, NonModal: true, PreventOutsideDismiss: true}, func() {
						ui.Local(ui.Box(c), "owned-content", func() int { return 1 })
					})
				}
				if mountSecond {
					Drawer(c.Key("second"), &second, DrawerProps{Title: "Second drawer", Size: 240, NonModal: true, PreventOutsideDismiss: true}, func() {
						ui.Local(ui.Box(c), "owned-content", func() int { secondMounts++; return 2 })
					})
				}
			})
		})
	}), 640, 660)
	page := func() ui.Rect { return drawerIndentBounds(t, r, "Page") }
	initial := page()
	if got := r.Image().RGBAAt(26, 150); got != pageColor {
		t.Fatalf("inactive page should cover the background: %v", got)
	}
	first = true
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
	second, mountFirst = true, false
	r.Frame()
	if secondMounts != 1 {
		t.Fatalf("the replacement drawer should mount its own content once, got %d mounts", secondMounts)
	}
	if got := page(); got != indented {
		t.Fatalf("replacing an open drawer in one frame should keep the page pose: %v to %v", indented, got)
	}
	mountFirst = true
	r.Frame()
	r.Advance(time.Second)
	first = false
	r.Frame()
	r.Advance(time.Second)
	if got := page(); got != indented || !r.Focused("Page draft") || mounts != 1 || draft == "Draft" {
		t.Fatalf("the remaining drawer should keep the page indented and editable: %v draft=%q mounts=%d", got, draft, mounts)
	}
	mountSecond = false
	r.Frame()
	r.Advance(90 * time.Millisecond)
	if during := page().W; during <= 384 || during >= initial.W {
		t.Fatalf("the last drawer's abrupt removal should animate from the current pose: %g", during)
	}
	r.Advance(time.Second)
	if page() != initial || r.Image().RGBAAt(26, 150) != pageColor || r.FramePending() {
		t.Fatal("the page and background should restore and become idle")
	}
}

func TestDrawerIndentScopesAreIndependent(t *testing.T) {
	outer, inner := false, true
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		DrawerProvider(c, func() {
			DrawerIndent(c, DrawerIndentProps{}, nil).Size(360, 100).Role(ui.RoleGroup).Label("Outer page")
			DrawerProvider(c, func() {
				DrawerIndent(c, DrawerIndentProps{}, nil).Size(360, 100).Role(ui.RoleGroup).Label("Inner page")
				Drawer(c, &inner, DrawerProps{Title: "Inner scope drawer", NonModal: true, Size: 200}, nil)
			})
			Drawer(c, &outer, DrawerProps{Title: "Outer scope drawer", NonModal: true, Size: 220}, nil)
		})
		DrawerIndent(c, DrawerIndentProps{}, nil).Size(360, 100).Role(ui.RoleGroup).Label("Outside both pages")
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	check := func(label string, width float32) {
		t.Helper()
		if got := drawerIndentBounds(t, r, label).W; math.Abs(float64(got-width)) > .05 {
			t.Fatalf("%s width=%g, want %g", label, got, width)
		}
	}
	check("Outer page", 360)
	check("Inner page", 345.6)
	check("Outside both pages", 360)
	outer, inner = true, false
	r.Frame()
	check("Outer page", 345.6)
	check("Inner page", 360)
	check("Outside both pages", 360)
	if r.FramePending() {
		t.Fatal("reduced motion should settle both scopes immediately")
	}
}

func TestDrawerIndentFollowsEdgePreviewAndDismissSwipe(t *testing.T) {
	open := false
	zero := float32(0)
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		DrawerProvider(c, func() {
			DrawerIndent(c, DrawerIndentProps{Scale: .9, Lift: &zero}, nil).Size(400, 200).Role(ui.RoleGroup).Label("Swipe page")
			DrawerSwipeArea(c, &open, DrawerSwipeAreaProps{Side: Right})
			Drawer(c, &open, DrawerProps{Title: "Swipe scope drawer", Side: Right, Size: 300, NonModal: true, HandleOnly: true,
				PreventOutsideDismiss: true}, nil)
		})
	}), 640, 660, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	page := func() ui.Rect { return drawerIndentBounds(t, r, "Swipe page") }
	initial := page()
	r.Press(634, 330)
	r.Move(544, 330)
	if got := page(); math.Abs(float64(got.W-388)) > .05 || got.Y != initial.Y || open {
		t.Fatalf("the page should track the uncommitted 30%% opening travel: %v, open=%v", got, open)
	}
	r.CancelPress()
	if page() != initial || r.FramePending() {
		t.Fatal("canceling the preview should restore the page immediately with reduced motion")
	}
	r.Press(634, 330)
	r.Move(444, 330)
	r.Release(444, 330)
	if !open || page().W != 360 {
		t.Fatal("a committed drawer should reach the full page pose")
	}
	h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok {
		t.Fatal("missing closing gesture handle")
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	r.Press(x, y)
	r.Move(x+90, y)
	if got := page(); math.Abs(float64(got.W-372)) > .05 {
		t.Fatalf("the page should expand as the drawer is pulled outward: %v", got)
	}
	r.CancelPress()
	if page().W != 360 || r.FramePending() {
		t.Fatal("canceling dismissal should restore the fully open page pose")
	}
}
