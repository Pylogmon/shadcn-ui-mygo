package overlay

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func drawerLayerPixels(frame *image.RGBA, fill color.RGBA) image.Rectangle {
	var rect image.Rectangle
	for y := frame.Rect.Min.Y; y < frame.Rect.Max.Y; y++ {
		for x := frame.Rect.Min.X; x < frame.Rect.Max.X; x++ {
			if drawerLayerColor(frame.RGBAAt(x, y), fill) {
				rect = rect.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return rect
}

func drawerLayerColor(pixel, fill color.RGBA) bool {
	shade := func(got, want uint8) bool { return got <= want && float32(got) >= float32(want)*.95-1 }
	return pixel.A == fill.A && shade(pixel.R, fill.R) && shade(pixel.G, fill.G) && shade(pixel.B, fill.B)
}

func TestDrawerSwipeUnstacksAncestorsAndReturnsOnCancel(t *testing.T) {
	outer, middle, inner := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	closed := 0
	var returnFocus ui.Element
	outerFill := color.RGBA{R: 32, G: 90, B: 192, A: 255}
	middleFill := color.RGBA{R: 32, G: 150, B: 100, A: 255}
	r := ui.NewTester(view(func() {
		Drawer(outer, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(outerFill.R, outerFill.G, outerFill.B))) }, Title: "Outer layer", Size: 410}, func() {
			Drawer(middle, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(middleFill.R, middleFill.G, middleFill.B))) }, Title: "Middle layer", Size: 310, Footer: func() {
				ui.Button("Back to middle").Ref(&returnFocus)
			}}, func() {
				Drawer(inner, DrawerProps{Title: "Top layer", Size: 240, HandleOnly: true, ReturnFocus: &returnFocus,
					OnOpenChange: func(open bool) {
						if !open {
							closed++
						}
					}}, nil)
			})
		})
	}), 640, 660)
	layers := func() (outerWidth, middleWidth int) {
		frame := r.Image()
		return drawerLayerPixels(frame, outerFill).Dx(), drawerLayerPixels(frame, middleFill).Dx()
	}
	press := func() (float32, float32) {
		t.Helper()
		h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
		if !ok {
			t.Fatal("missing top-layer drag handle")
		}
		x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		r.Advance(20 * time.Millisecond)
		return x, y
	}
	r.Advance(time.Second)
	baseOuter, baseMiddle := layers()
	if baseOuter == 0 || baseMiddle == 0 || baseOuter >= baseMiddle || baseMiddle >= 640 {
		t.Fatalf("need two distinct compressed ancestors, got %d and %d pixels", baseOuter, baseMiddle)
	}
	x, y := press()
	r.MoveTo(ui.Point{X: x, Y: y + 90})
	widerOuter, widerMiddle := layers()
	if widerOuter <= baseOuter || widerMiddle <= baseMiddle || r.Focused("Back to middle") {
		t.Fatalf("both ancestors should expand while the top layer retains focus: %d/%d became %d/%d", baseOuter, baseMiddle, widerOuter, widerMiddle)
	}
	r.MoveTo(ui.Point{X: x, Y: y + 45})
	if o, m := layers(); o <= baseOuter || m <= baseMiddle || o >= widerOuter || m >= widerMiddle {
		t.Fatalf("ancestor widths should track movement back toward rest: %d/%d", o, m)
	}
	r.CancelPress()
	r.Advance(time.Second)
	if o, m := layers(); o != baseOuter || m != baseMiddle || !inner.Get() || closed != 0 || r.FrameRequested() {
		t.Fatalf("cancel should restore both layers without closing: %d/%d, open=%v, closes=%d, pending=%v", o, m, inner.Get(), closed, r.FrameRequested())
	}
	dismiss := func() int {
		t.Helper()
		x, y := press()
		r.MoveTo(ui.Point{X: x, Y: y + 110})
		r.Advance(330 * time.Millisecond)
		beforeExit, _ := layers()
		r.Release(ui.Point{X: x, Y: y + 110})
		return beforeExit
	}
	beforeExit := dismiss()
	r.Advance(100 * time.Millisecond)
	if o, _ := layers(); o <= beforeExit || inner.Get() || closed != 1 {
		t.Fatalf("closing swipe should keep expanding the ancestors during exit: %d to %d, open=%v, closes=%d", beforeExit, o, inner.Get(), closed)
	}
	inner.Set(true)
	r.Frame()
	r.Advance(time.Second)
	if o, m := layers(); o != baseOuter || m != baseMiddle || !inner.Get() || closed != 1 || r.Focused("Back to middle") {
		t.Fatalf("reopening should restore the stack and keep focus in the top layer: %d/%d, closes=%d", o, m, closed)
	}
	dismiss()
	r.Advance(time.Second)
	if o, m := layers(); o <= baseOuter || m < 638 || !outer.Get() || !middle.Get() || closed != 2 || !r.Focused("Back to middle") || r.FrameRequested() {
		t.Fatalf("exit should settle one layer and return focus: outer=%d, middle=%d, closes=%d, focus=%v, pending=%v", o, m, closed, r.Focused("Back to middle"), r.FrameRequested())
	}
}

func TestDrawerHorizontalNestedSwipeKeepsTouchResponsiveWithReducedMotion(t *testing.T) {
	parent, child := ui.NewSignal(true), ui.NewSignal(true)
	snap := ui.NewSignal(1)
	fill := color.RGBA{R: 32, G: 90, B: 192, A: 255}
	r := ui.NewTesterWith(view(func() {
		Drawer(parent, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(fill.R, fill.G, fill.B))) }, Title: "Horizontal parent", Side: Right, Size: 400}, func() {
			Drawer(child, DrawerProps{Title: "Horizontal child", Side: Right, Size: 320, HandleOnly: true,
				ActiveSnap: snap, SnapPoints: []DrawerSnapPoint{{Size: 160}, {Size: 320}}, SnapToSequentialPoints: true,
				PreventSwipeDismiss: true}, nil)
		})
	}), 680, 600, ui.TesterOptions{ReduceMotion: true})
	r.UsePointer(ui.PointerTouch, .5)
	height := func() int { return drawerLayerPixels(r.Image(), fill).Dy() }
	base := height()
	handle, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
	if !ok || base == 0 {
		t.Fatal("missing horizontal drawer stack")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 80, Y: y})
	if got := height(); got <= base || got >= 600 {
		t.Fatalf("touch should immediately expose part of the horizontal parent: %d to %d", base, got)
	}
	r.CancelPress()
	if got := height(); got != base || !child.Get() || snap.Get() != 1 || r.FrameRequested() {
		t.Fatalf("reduced motion should restore the parent immediately: %d to %d, open=%v, snap=%d, pending=%v", base, got, child.Get(), snap.Get(), r.FrameRequested())
	}
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 96, Y: y})
	r.Advance(330 * time.Millisecond)
	r.Release(ui.Point{X: x + 96, Y: y})
	if got := height(); got != base || !child.Get() || snap.Get() != 0 || r.FrameRequested() {
		t.Fatalf("switching stops should restore the stack immediately with reduced motion: height=%d, open=%v, snap=%d, pending=%v", got, child.Get(), snap.Get(), r.FrameRequested())
	}
}

func TestDrawerVerticalStackFollowsFrontmostHeight(t *testing.T) {
	for _, test := range []struct {
		name    string
		side    Placement
		reduced bool
	}{
		{"bottom", Bottom, true},
		{"top", Top, true},
		{"animated bottom", Bottom, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			outer, middle, child := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
			childHeight := ui.NewSignal(float32(190))
			outerFill := color.RGBA{R: 32, G: 90, B: 192, A: 255}
			middleFill := color.RGBA{R: 32, G: 150, B: 100, A: 255}
			r := ui.NewTesterWith(view(func() {
				Drawer(outer, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(outerFill.R, outerFill.G, outerFill.B))) }, Title: "Outer size", Side: test.side, Size: 270, MaxSize: 380}, func() {
					Drawer(middle, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(middleFill.R, middleFill.G, middleFill.B))) }, Title: "Middle size", Side: test.side, Size: 310}, func() {
						Drawer(child, DrawerProps{Title: "Front size", Side: test.side, SizeSource: childHeight.Get}, nil)
					})
				})
			}), 640, 660, ui.TesterOptions{ReduceMotion: test.reduced})
			edge := func(rect image.Rectangle) int {
				if test.side == Top {
					return rect.Max.Y
				}
				return 660 - rect.Min.Y
			}
			check := func(fill color.RGBA, height, peek int) {
				t.Helper()
				rect := drawerLayerPixels(r.Image(), fill)
				want, got := height+peek, edge(rect)
				if rect.Empty() || got < want-2 || got > want+2 {
					t.Fatalf("expected visible edge at %d from the window edge, got %d (%v)", want, got, rect)
				}
			}
			settle := func() {
				if !test.reduced {
					r.Advance(time.Second)
				}
			}
			settle()
			check(outerFill, 190, 32)
			check(middleFill, 190, 16)
			childHeight.Set(390)
			r.Frame()
			settle()
			check(outerFill, 380, 32)
			check(middleFill, 390, 16)
			child.Set(false)
			r.Frame()
			if !test.reduced {
				r.Advance(90 * time.Millisecond)
				between := drawerLayerPixels(r.Image(), outerFill)
				if at := edge(between); between.Empty() || at <= 326 || at >= 412 {
					t.Fatalf("rear edge should interpolate while the front drawer closes, got %d (%v)", at, between)
				}
			}
			settle()
			check(outerFill, 310, 16)
			middle.Set(false)
			r.Frame()
			settle()
			if d, ok := r.AccessByRole(ui.RoleDialog, "Outer size"); !ok || d.Bounds.H != 270 || r.FrameRequested() {
				t.Fatalf("the outer drawer should recover its own size: %v, pending=%v", d.Bounds, r.FrameRequested())
			}
		})
	}
}

func TestDrawerNestedFitHeightRestoresChangedParentContent(t *testing.T) {
	parent, child := ui.NewSignal(true), ui.NewSignal(false)
	parentBody, childBody := ui.NewSignal(float32(90)), ui.NewSignal(float32(220))
	draft := ui.NewSignal("Saved")
	initializations := 0
	fill := color.RGBA{R: 32, G: 90, B: 192, A: 255}
	var opener ui.Element
	r := ui.NewTester(view(func() {
		Drawer(parent, DrawerProps{ConfigurePanel: func(panel ui.Element) { panel.Style(s.Background(s.RGB(fill.R, fill.G, fill.B))) }, Title: "Parent fit", FitContent: true, NoScroll: true}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
			ui.TextInput(draft).Label("Parent draft")
			func() int { initializations++; return 0 }()
			ui.Box().Style(s.Height(parentBody))
			ui.Button("Open taller drawer").Ref(&opener)
			Drawer(child, DrawerProps{Title: "Child fit", FitContent: true, NoScroll: true, ReturnFocus: &opener}, func() {
				ui.Box().Style(s.Height(childBody))
			})
		})
	}), 640, 660)
	panel := func(name string) ui.Rect {
		t.Helper()
		d, ok := r.AccessByRole(ui.RoleDialog, name)
		if !ok {
			t.Fatalf("missing %q drawer", name)
		}
		return d.Bounds
	}
	checkAligned := func() {
		t.Helper()
		front := panel("Child fit")
		back := drawerLayerPixels(r.Image(), fill)
		distance := int(front.Y) - back.Min.Y
		if back.Empty() || distance < 14 || distance > 18 {
			t.Fatalf("parent should peek 16 DIPs above the fitted child: parent=%v child=%v", back, front)
		}
	}
	r.Advance(time.Second)
	initial := panel("Parent fit")
	if err := r.Click("Parent draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("x")
	child.Set(true)
	r.Frame()
	r.Advance(time.Second)
	checkAligned()
	parentBody.Update(func(height float32) float32 { return height + 40 })
	childBody.Update(func(height float32) float32 { return height + 90 })
	r.Frame()
	r.Advance(time.Second)
	checkAligned()
	r.Key(0, ui.KeyEscape)
	r.Advance(time.Second)
	if restored := panel("Parent fit"); restored.H != initial.H+40 || restored.Y+restored.H != 660 || !r.Focused("Open taller drawer") || draft.Get() == "Saved" || initializations != 1 || r.FrameRequested() {
		t.Fatalf("fitted parent should restore its new natural size and retained draft: before=%v after=%v draft=%q mounts=%d pending=%v", initial, restored, draft.Get(), initializations, r.FrameRequested())
	}
}

func TestDrawerCoveredContentFadesAndRetainsDraft(t *testing.T) {
	open, nested := ui.NewSignal(true), ui.NewSignal(false)
	draft := ui.NewSignal("Draft")
	initializations := 0
	var opener ui.Element
	zero := float32(0)
	fill := color.RGBA{R: 215, G: 30, B: 135, A: 255}
	r := ui.NewTester(view(func() {
		Drawer(open, DrawerProps{Title: "Editable parent", Size: 360, ContentPadding: &zero, ContentGap: &zero,
			Header: func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(60), s.Background(s.RGB(fill.R, fill.G, fill.B)))
			}}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
			ui.TextInput(draft).Label("Retained draft")
			func() int { initializations++; return 0 }()
			// TODO(mygo 1.0): this handler changes nested, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Open detail").Ref(&opener).OnClick(func() {
				nested.Set(true)
			})
			Drawer(nested, DrawerProps{Title: "Detail", Size: 360, HandleOnly: true, ReturnFocus: &opener}, nil)
		})
	}), 640, 660)
	visible := func() bool { return !drawerLayerPixels(r.Image(), fill).Empty() }
	click := func(label string) {
		t.Helper()
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	drag := func() {
		t.Helper()
		h, ok := r.AccessByRole(ui.RoleSlider, "Resize drawer")
		if !ok {
			t.Fatal("missing top drawer handle")
		}
		x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		r.MoveTo(ui.Point{X: x, Y: y + 110})
	}
	r.Advance(time.Second)
	click("Retained draft")
	r.Type("x")
	click("Open detail")
	r.Advance(time.Second)
	if !nested.Get() || visible() {
		t.Fatal("a resting modal child should hide the parent's painted contents")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Retained draft"); ok {
		t.Fatal("the covered editor should stay out of the top modal's accessibility tree")
	}
	drag()
	start := r.Image().RGBAAt(320, 322)
	r.Advance(80 * time.Millisecond)
	if middle := r.Image().RGBAAt(320, 322); middle == start || drawerLayerColor(middle, fill) {
		t.Fatalf("revealing the parent should pass through an intermediate opacity: start=%v middle=%v", start, middle)
	}
	r.Advance(240 * time.Millisecond)
	if !visible() || r.Focused("Retained draft") {
		t.Fatal("swiping should reveal the rear content while the modal retains focus")
	}
	r.CancelPress()
	r.Advance(time.Second)
	if visible() || !nested.Get() || r.FrameRequested() {
		t.Fatal("cancel should hide the rear content again and finish animating")
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(time.Second)
	if !visible() || nested.Get() || !r.Focused("Open detail") || initializations != 1 || draft.Get() == "Draft" {
		t.Fatalf("closing should restore content, opener and draft: open=%v mounts=%d draft=%q", nested.Get(), initializations, draft.Get())
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	click("Open detail")
	if visible() || r.FrameRequested() {
		t.Fatal("reduced motion should hide the rear content without a transition")
	}
	drag()
	if !visible() {
		t.Fatal("reduced motion should reveal the rear content as soon as the child moves")
	}
	r.CancelPress()
	if visible() || r.FrameRequested() {
		t.Fatal("reduced motion should hide the rear content immediately on cancel")
	}
}

func TestDrawerNestedNonModalKeepsParentContentInteractive(t *testing.T) {
	parent, child, clicks := ui.NewSignal(true), ui.NewSignal(true), 0
	fill := color.RGBA{R: 215, G: 30, B: 135, A: 255}
	r := ui.NewTesterWith(view(func() {
		Drawer(parent, DrawerProps{Title: "Parent action drawer", Size: 270, HideHeader: true, NonModal: true, NoScroll: true}, func() {
			b := ui.ButtonBase().Label("Parent action").Style(s.Width(170), s.Height(100), s.Background(s.RGB(fill.R, fill.G, fill.B)))
			b.OnClick(func() {
				clicks++
			})
			Drawer(child, DrawerProps{Title: "Right drawer", Side: Right, Size: 190,
				NonModal: true, PreventOutsideDismiss: true}, nil)
		})
	}), 640, 700, ui.TesterOptions{ReduceMotion: true})
	if box := drawerLayerPixels(r.Image(), fill); !image.Pt(65, 475).In(box) {
		t.Fatalf("a reachable background action should remain visible: %v", box)
	}
	r.ClickAt(ui.Point{X: 65, Y: 475})
	if clicks != 1 || !parent.Get() || !child.Get() {
		t.Fatalf("background pointer should keep working: clicks=%d parent=%v child=%v", clicks, parent.Get(), child.Get())
	}
}
