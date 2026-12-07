package desktop

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestThemedMenuUsesIndependentFlyoutAndDeliversChoiceOnce(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	state := MenuState{}
	open := ui.NewSignal(false)
	callback := 0
	var menuErr error
	change := ui.NewSignal(0)
	items := []overlay.MenuItem{{Key: "open", Label: "Open"}, {Key: "more", Label: "More", Children: []overlay.MenuItem{{Key: "archive", Label: "Archive"}}}}
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Actions", control.ButtonProps{})
		err := Menu(h, "actions", anchor, open, &state, MenuProps{Label: "Actions menu", ItemsSource: func() []overlay.MenuItem { change.Get(); return items }, OnError: func(err error) { menuErr = err }, OnChoose: func(key string) {
			if key != "archive" {
				t.Fatalf("unexpected callback %q", key)
			}
			callback++
		}})
		menuErr = err
	}, 320, 160)
	if err := parent.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if menuErr != nil || len(b.surfaces) != 1 || !open.Get() {
		t.Fatalf("menu open surfaces=%d open=%v err=%v", len(b.surfaces), open.Get(), menuErr)
	}
	if parent.HasText("Archive") || b.surfaces[0].spec.SystemPopover || !b.surfaces[0].spec.FitContent {
		t.Fatalf("menu did not use plain independent Flyout: %+v", b.surfaces[0].spec)
	}
	child := ui.NewTester(b.surfaces[0].view, 500, 230)
	child.Key(0, ui.KeyEnd)
	child.Key(0, ui.KeyRight)
	if !child.HasText("Archive") || parent.HasText("Archive") {
		t.Fatal("submenu content did not belong to child UI")
	}
	child.Advance(110 * time.Millisecond)
	defaultPanel, _ := child.AccessByRole(ui.RoleMenu, "More")
	if defaultPanel.Bounds.W != 192 {
		t.Fatalf("unset submenu width changed: %v", defaultPanel.Bounds)
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	parent.Frame()
	if callback != 1 || state.Chosen != "archive" || open.Get() || h.IsOpen("actions") {
		t.Fatalf("callback=%d chosen=%q open=%v", callback, state.Chosen, open.Get())
	}
	if !parent.Focused("Actions") {
		t.Fatal("selection did not restore parent anchor focus")
	}
	items[1].SubmenuWidth = 176
	change.Set(1)
	if err := parent.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	surface := b.surfaces[len(b.surfaces)-1]
	child = ui.NewTester(surface.view, 600, 230)
	child.Key(0, ui.KeyEnd)
	child.Key(0, ui.KeyRight)
	child.Advance(110 * time.Millisecond)
	panel, _ := child.AccessByRole(ui.RoleMenu, "More")
	if panel.Bounds.W != 176 {
		t.Fatalf("explicit owner width=%v", panel.Bounds)
	}
	items[1].SubmenuWidth = 240
	change.Set(2)
	child.Key(0, ui.KeyDown) // independent child event precedes the parent
	panel, _ = child.AccessByRole(ui.RoleMenu, "More")
	if panel.Bounds.W != 240 {
		t.Fatalf("child retained stale owner width: %v", panel.Bounds)
	}
	count := len(b.surfaces)
	parent.Frame()
	if surface.closes != 0 || len(b.surfaces) != count {
		t.Fatal("item width refresh replaced the native surface")
	}
	items[1].SubmenuWidth = -1
	change.Set(3)
	parent.Frame()
	child.Frame()
	panel, _ = child.AccessByRole(ui.RoleMenu, "More")
	if panel.Bounds.W != 192 {
		t.Fatalf("nonpositive owner width lost original shared fallback: %v", panel.Bounds)
	}
	for i, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		items[1].SubmenuWidth = invalid
		change.Set(4 + i)
		parent.Frame()
		if menuErr == nil || open.Get() || surface.closes != 1 || len(b.surfaces) != count {
			t.Fatal("non-finite nested width was accepted or reopened a surface")
		}
	}
}

func TestMenuArrowOpeningAndMissingHostError(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			state := MenuState{}
			open := ui.NewSignal(false)
			parent := ui.NewTester(func() {
				theme.Apply()

				anchor := control.Button("Menu", control.ButtonProps{}).AutoFocus()
				err := Menu(h, "arrows", anchor, open, &state, MenuProps{Items: []overlay.MenuItem{{Key: "one", Label: "One"}, {Key: "two", Label: "Two"}, {Key: "blocked", Label: "Unavailable", Disabled: true}}})
				if err != nil {
					t.Fatal(err)
				}
			}, 300, 150)
			parent.Key(0, key)
			if len(b.surfaces) != 1 || !open.Get() {
				t.Fatal("arrow did not open Flyout")
			}
			_ = ui.NewTester(b.surfaces[0].view, 250, 180)
			want := "one"
			if key == ui.KeyUp {
				want = "two"
			}
			if len(state.Highlighted) != 1 || state.Highlighted[0] != want {
				t.Fatalf("initial arrow highlight=%v want=%s", state.Highlighted, want)
			}
		})
	}
	state := MenuState{}
	open := ui.NewSignal(false)
	sawError := false
	parent := ui.NewTester(func() {
		theme.Apply()
		anchor := control.Button("Missing host", control.ButtonProps{})
		err := Menu(nil, "missing", anchor, open, &state, MenuProps{OnError: func(error) { sawError = true }})
		if err != nil {
			sawError = true
		}
	}, 300, 150)
	if sawError {
		t.Fatal("closed menu unnecessarily requires native Host")
	}
	if err := parent.Click("Missing host"); err != nil {
		t.Fatal(err)
	}
	if !sawError || open.Get() {
		t.Fatal("missing Host did not return an opening error/reset state")
	}
}

func TestDropdownMenuRTLDefaultAlignsRootAndHonorsPhysicalOverride(t *testing.T) {
	const rootWidth, submenuWidth, gap = 192, 176, 4
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	var state MenuState
	var open *ui.Signal[bool] = ui.NewSignal(false)
	placement := ui.NewSignal(mygo.Placement(""))
	items := []overlay.MenuItem{{
		Key: "more", Label: "More", SubmenuWidth: 176,
		Children: []overlay.MenuItem{{Key: "archive", Label: "Archive"}},
	}}
	parent := ui.NewTester(func() {

		ui.Column().Style(s.Padding(40)).Children(func() {
			anchor := control.Button("Actions", control.ButtonProps{})
			err := DropdownMenu(h, "actions", anchor, open, &state, MenuProps{
				Label: "Actions menu", Items: items, Width: rootWidth, PlacementSource: placement.Get,
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 600, 240)
	parent.SetDirection(ui.RightToLeft)
	if err := parent.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if len(b.surfaces) != 1 || b.surfaces[0].spec.Placement != mygo.PlacementBottomEnd {
		t.Fatal("RTL dropdown did not align the Flyout's right edge to its trigger")
	}
	child := ui.NewTester(b.surfaces[0].view, rootWidth, 180)
	child.Key(0, ui.KeyHome)
	child.Key(0, ui.KeyLeft)
	child.Resize(float32(rootWidth+submenuWidth+gap), 180)
	child.Advance(200 * time.Millisecond)
	root, rootOK := child.AccessByRole(ui.RoleMenu, "Actions menu")
	sub, subOK := child.AccessByRole(ui.RoleMenu, "More")
	if !rootOK || !subOK || root.Bounds.X != submenuWidth+gap || sub.Bounds.X != 0 {
		t.Fatalf("submenu did not expand left of the right-aligned root: root=%+v sub=%+v", root.Bounds, sub.Bounds)
	}
	parent.SetDirection(ui.LeftToRight)
	parent.Frame()
	if !open.Get() || len(b.surfaces) != 2 || b.surfaces[1].spec.Placement != mygo.PlacementBottomStart || b.surfaces[0].closes != 1 {
		t.Fatal("open dropdown did not move to the new direction's edge")
	}
	b.surfaces[0].dismiss()
	child = ui.NewTester(b.surfaces[1].view, rootWidth+submenuWidth+gap, 180)
	child.Advance(200 * time.Millisecond)
	if !open.Get() || !child.HasText("Archive") || state.ActiveDepth != 1 {
		t.Fatal("direction change lost the active submenu or acknowledged a stale close")
	}
	child.Key(0, ui.KeyLeft)
	if state.ActiveDepth != 0 {
		t.Fatal("the active submenu did not use the new direction's close arrow")
	}
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if open.Get() || !parent.Focused("Actions") {
		t.Fatal("logical close arrows and Escape did not return focus to the trigger")
	}
	parent.SetDirection(ui.RightToLeft)
	placement.Set(mygo.PlacementTopStart)
	if err := parent.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if len(b.surfaces) != 3 || b.surfaces[2].spec.Placement != mygo.PlacementTopStart {
		t.Fatal("explicit physical placement was changed by RTL")
	}
}

func TestContextMenuSecondaryControlAndKeyboardAnchoring(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		direction ui.Direction
	}{
		{"secondary", ui.LeftToRight}, {"secondary", ui.RightToLeft},
		{"control", ui.LeftToRight}, {"control", ui.RightToLeft},
		{"key", ui.LeftToRight}, {"key", ui.RightToLeft},
		{"shift-f10", ui.LeftToRight}, {"shift-f10", ui.RightToLeft},
	} {
		t.Run(tc.mode+"/"+tc.direction.String(), func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			state := MenuState{}
			open := ui.NewSignal(false)
			dismissed := 0
			parent := ui.NewTester(func() {
				theme.Apply()

				ui.Column().Style(s.Padding(30)).Direction(tc.direction).Children(func() {
					target := control.Button("Context target", control.ButtonProps{}).AutoFocus()
					if err := ContextMenu(h, "context", target, open, &state, MenuProps{Items: []overlay.MenuItem{{Key: "open", Label: "Open"}}, OnDismiss: func() { dismissed++ }}); err != nil {
						t.Fatal(err)
					}
				})
			}, 400, 240)
			target, _ := parent.AccessByRole(ui.RoleButton, "Context target")
			switch tc.mode {
			case "secondary":
				if err := parent.RightClick("Context target"); err != nil {
					t.Fatal(err)
				}
			case "control":
				parent.HoldModifiers(ui.Ctrl)
				if err := parent.Click("Context target"); err != nil {
					t.Fatal(err)
				}
				parent.HoldModifiers(0)
			case "key":
				parent.Key(0, ui.KeyContextMenu)
			case "shift-f10":
				parent.Key(ui.Shift, ui.KeyF10)
			}
			if len(b.surfaces) != 1 || !open.Get() {
				t.Fatalf("context did not open: %d open=%v", len(b.surfaces), open.Get())
			}
			spec := b.surfaces[0].spec
			r := spec.Anchor
			if tc.mode == "secondary" || tc.mode == "control" {
				if r.W != 0 || r.H != 0 || r.X < target.Bounds.X || r.X > target.Bounds.X+target.Bounds.W || r.Y < target.Bounds.Y || r.Y > target.Bounds.Y+target.Bounds.H {
					t.Fatalf("pointer anchor=%v target=%v", r, target.Bounds)
				}
			} else {
				edge, wantEdge := r.X, target.Bounds.X
				if tc.direction == ui.RightToLeft {
					edge, wantEdge = r.X+r.W, target.Bounds.X+target.Bounds.W
				}
				if edge != wantEdge || r.Y != target.Bounds.Y+target.Bounds.H {
					t.Fatalf("keyboard anchor=%v target=%v", r, target.Bounds)
				}
			}
			wantPlacement := mygo.PlacementBottomStart
			if tc.direction == ui.RightToLeft {
				wantPlacement = mygo.PlacementBottomEnd
			}
			wantGap := 4
			if tc.mode == "secondary" || tc.mode == "control" {
				wantPlacement, wantGap = mygo.PlacementRightStart, 0
			}
			if spec.Placement != wantPlacement || spec.Gap != wantGap {
				t.Fatalf("context placement = %q with gap %d, want %q with gap %d", spec.Placement, spec.Gap, wantPlacement, wantGap)
			}
			child := ui.NewTester(b.surfaces[0].view, 240, 160)
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if open.Get() || dismissed != 1 || !parent.Focused("Context target") {
				t.Fatalf("context dismiss open=%v count=%d focus=%v", open.Get(), dismissed, parent.Focused("Context target"))
			}
		})
	}
}

func TestContextMenuTracksKeyboardTargetAndKeepsPointerPoint(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keyboard bool
	}{{"keyboard", true}, {"pointer", false}} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			var state MenuState
			var open *ui.Signal[bool] = ui.NewSignal(false)
			x, y, shift, zoom := ui.NewSignal(float32(60)), ui.NewSignal(float32(40)), ui.NewSignal(float32(0)), ui.NewSignal(float32(1))
			scale := float32(1)
			if !tc.keyboard {
				scale = 2
			}
			var handle ui.Element
			parent := ui.NewTester(func() {
				c := ui.Current()
				ui.Watch(zoom.Get, func(value, _ float32) { c.SetZoom(value) })

				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					target := ui.ButtonBase().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(100), s.Height(36)).
						Style(s.Scale(scale), s.X(shift)).Label("Context target").AutoFocus().Ref(&handle)
					err := ContextMenu(h, "tracked-context", target, open, &state, MenuProps{
						Items: []overlay.MenuItem{{Key: "open", Label: "Open"}},
					})
					if err != nil {
						t.Fatal(err)
					}
				})
			}, 640, 360)
			if tc.keyboard {
				parent.Key(ui.Shift, ui.KeyF10)
			} else {
				parent.RightClickAt(ui.Point{X: 95, Y: 50})
			}
			if !open.Get() || len(b.surfaces) != 1 {
				t.Fatalf("context menu did not open: surfaces=%d open=%t", len(b.surfaces), open.Get())
			}
			surface := b.surfaces[0]
			want := ui.Rect{X: 95, Y: 54}
			if tc.keyboard {
				want = ui.Rect{X: 60, Y: 76, W: 1, H: 1}
			}
			if got := surface.spec.Anchor; got != want {
				t.Fatalf("initial point=%+v, want %+v", got, want)
			}
			x.Set(110)
			y.Set(80)
			shift.Set(14)
			parent.Frame()
			parent.Frame()
			if tc.keyboard {
				want.X, want.Y = 124, 116
			}
			if got := surface.spec.Anchor; got != want || len(b.surfaces) != 1 {
				t.Fatalf("target move produced point=%+v, want %+v, surfaces=%d, layout=%v visible=%v", got, want, len(b.surfaces), handle.LayoutBounds(), handle.Bounds())
			}
			parent.SetDirection(ui.RightToLeft)
			wantCount, wantPlacement := 1, mygo.PlacementRightStart
			if tc.keyboard {
				zoom.Set(1.5)
				want = ui.Rect{X: 334.5, Y: 174, W: 1.5, H: 1.5}
				wantCount, wantPlacement = 2, mygo.PlacementBottomEnd
			}
			parent.Frame()
			if !open.Get() || len(b.surfaces) != wantCount {
				t.Fatalf("direction change lost open menu: surfaces=%d open=%t", len(b.surfaces), open.Get())
			}
			surface = b.surfaces[wantCount-1]
			if got := surface.spec.Anchor; got != want || surface.spec.Placement != wantPlacement {
				t.Fatalf("RTL point=%+v, want %+v, placement=%q", got, want, surface.spec.Placement)
			}
			parent.Frame()
			moves := surface.moves
			parent.Frame()
			if surface.moves != moves {
				t.Fatal("stable geometry reanchored the menu again")
			}
			child := ui.NewTester(surface.view, 240, 160)
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if open.Get() || !parent.Focused("Context target") {
				t.Fatal("dismissing the context menu did not restore the target's focus")
			}
		})
	}
}

func TestContextMenuSideAlignmentAndOffsetOverrides(t *testing.T) {
	zero, negative := float32(0), float32(-3)
	for _, tc := range []struct {
		name   string
		props  MenuProps
		side   mygo.Placement
		offset ui.Point
		gap    int
	}{
		{"logical inline start", MenuProps{Side: PopupInlineStart}, mygo.PlacementRightStart, ui.Point{Y: 4}, 0},
		{"RTL horizontal start", MenuProps{Side: PopupTop}, mygo.PlacementTopEnd, ui.Point{X: -4}, 0},
		{"RTL horizontal center", MenuProps{Side: PopupBottom, Align: PopupAlignCenter}, mygo.PlacementBottom, ui.Point{X: -4}, 0},
		{"explicit physical placement", MenuProps{Placement: mygo.PlacementTopStart, Gap: 8}, mygo.PlacementTopStart, ui.Point{X: 4}, 8},
		{"signed end offset", MenuProps{Side: PopupLeft, Align: PopupAlignEnd, AlignOffset: &negative}, mygo.PlacementLeftEnd, ui.Point{Y: 3}, 0},
		{"explicit zero offset", MenuProps{Side: PopupBottom, AlignOffset: &zero}, mygo.PlacementBottomEnd, ui.Point{}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			var state MenuState
			var open *ui.Signal[bool] = ui.NewSignal(false)
			parent := ui.NewTester(func() {

				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Direction(ui.RightToLeft).Children(func() {
					target := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Region")
					if err := ContextMenu(host, "overrides", target, open, &state, tc.props); err != nil {
						t.Fatal(err)
					}
				})
			}, 360, 240)
			parent.RightClickAt(ui.Point{X: 100, Y: 80})
			if len(backend.surfaces) != 1 || !open.Get() {
				t.Fatalf("context menu did not open: count=%d open=%v", len(backend.surfaces), open.Get())
			}
			spec := backend.surfaces[0].spec
			wantPoint := ui.Point{X: 100 + tc.offset.X, Y: 80 + tc.offset.Y}
			if spec.Placement != tc.side || spec.Gap != tc.gap || spec.Anchor.X != wantPoint.X || spec.Anchor.Y != wantPoint.Y {
				t.Fatalf("got side=%q gap=%d anchor=%+v, want %q gap=%d point=%+v", spec.Placement, spec.Gap, spec.Anchor, tc.side, tc.gap, wantPoint)
			}
		})
	}
}

func TestNativeMenuUsesWindowSystemMenus(t *testing.T) {
	choice := ""
	parent := ui.NewTester(func() {
		ui.Current().SetMenuPresentation(ui.SystemMenus)
		theme.Apply()
		NativeMenu(overlay.MenuProps{Items: []overlay.MenuItem{{Key: "open", Label: "Open native", SubmenuWidth: float32(math.NaN())}},
			OnChoose: func(value string) { choice = value }}, func(anchor ui.Element) { control.StyleButton(anchor, "Native menu", control.ButtonProps{}) })
	}, 320, 160)
	if err := parent.Click("Native menu"); err != nil {
		t.Fatal(err)
	}
	if len(parent.Menu()) != 1 || parent.HasText("Open native") {
		t.Fatalf("native menu missing: %v", parent.Menu())
	}
	if err := parent.ChooseMenuItem("Open native"); err != nil {
		t.Fatal(err)
	}
	if choice != "open" {
		t.Fatalf("native menu choice=%q", choice)
	}
	// The legacy in-window adapter retains its original default sizing, but a
	// positive per-owner override is exact. Its disabled native rows dim once.
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0h16v16H0z"/></svg>`))
	for _, disabled := range []bool{false, true} {
		legacyOpen := ui.NewSignal(true)
		r := ui.NewTesterWith(func() {
			tokens := theme.Preset("blue", false)
			tokens.Popover, tokens.Border, tokens.Background, tokens.PopoverForeground = s.RGB(0, 0, 0), s.RGB(0, 0, 0), s.RGB(0, 0, 0), s.RGB(255, 255, 255)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background), s.Padding(20)).Children(func() {
				overlay.InWindowDropdownMenu(legacyOpen, overlay.MenuProps{Items: []overlay.MenuItem{{Key: "row", Label: "Legacy row", Icon: icon, Disabled: disabled}}}, nil)
			})
		}, 320, 180, ui.TesterOptions{ReduceMotion: true})
		row, ok := r.AccessByRole(ui.RoleMenuItem, "Legacy row")
		if !ok {
			t.Fatal("legacy menu did not expose its actual native row")
		}
		image, peak := r.Image(), uint8(0)
		for y := int(row.Bounds.Y) + 3; y < int(row.Bounds.Y+row.Bounds.H)-3; y++ {
			for x := int(row.Bounds.X) + 3; x < int(row.Bounds.X+row.Bounds.W)-3; x++ {
				peak = max(peak, color.NRGBAModel.Convert(image.At(x, y)).(color.NRGBA).R)
			}
		}
		want := uint8(255)
		if disabled {
			want = 128
		}
		if peak != want {
			t.Fatalf("legacy disabled=%v white=%d want%d", disabled, peak, want)
		}
	}
	legacyOpen := ui.NewSignal(true)
	legacyItems := []overlay.MenuItem{{Key: "more", Label: "Legacy more", SubmenuWidth: 176, Children: []overlay.MenuItem{{Key: "nested", Label: "Legacy nested", Children: []overlay.MenuItem{{Key: "leaf", Label: "Legacy leaf"}}}}}}
	legacy := ui.NewTesterWith(func() {
		theme.Apply()
		overlay.InWindowDropdownMenu(legacyOpen, overlay.MenuProps{Width: 208, Items: legacyItems}, nil)
	}, 800, 300, ui.TesterOptions{ReduceMotion: true})
	if err := legacy.Click("Legacy more"); err != nil {
		t.Fatal(err)
	}
	legacyPanel, _ := legacy.AccessByRole(ui.RoleMenu, "Legacy more")
	if legacyPanel.Bounds.W != 176 {
		t.Fatalf("legacy explicit submenu width=%v", legacyPanel.Bounds)
	}
	if err := legacy.Click("Legacy nested"); err != nil {
		t.Fatal(err)
	}
	legacyNested, _ := legacy.AccessByRole(ui.RoleMenu, "Legacy nested")
	if legacyNested.Bounds.W != 208 {
		t.Fatalf("legacy grandchild lost shared208 fallback: %v", legacyNested.Bounds)
	}
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("legacy menu accepted a non-finite nested width")
				}
			}()
			legacyItems[0].SubmenuWidth = invalid
			ui.NewTesterWith(func() {
				theme.Apply()
				overlay.InWindowDropdownMenu(ui.NewSignal(true), overlay.MenuProps{Width: 208, Items: legacyItems}, nil)
			}, 800, 300, ui.TesterOptions{ReduceMotion: true})
		}()
	}
}
