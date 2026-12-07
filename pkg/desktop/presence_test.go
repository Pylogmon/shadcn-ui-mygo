package desktop

import (
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type presenceBackend struct {
	surfaces    []*presenceSurface
	invalidates int
}
type presenceSurface struct {
	spec                Spec
	view                func()
	onClosed            func()
	onDismiss           func() bool
	closes, invalidates int
	deferClosed         bool
}

func (b *presenceBackend) Open(s Spec, view func(), closed func()) (Surface, error) {
	f := &presenceSurface{spec: s, view: view, onClosed: closed}
	b.surfaces = append(b.surfaces, f)
	return f, nil
}
func (b *presenceBackend) InvalidateParent()                     { b.invalidates++ }
func (f *presenceSurface) SetAnchor(r ui.Rect)                   { f.spec.Anchor = r }
func (f *presenceSurface) Invalidate()                           { f.invalidates++ }
func (f *presenceSurface) SetDismissHandler(handler func() bool) { f.onDismiss = handler }
func (f *presenceSurface) Close() {
	f.closes++
	if !f.deferClosed {
		f.onClosed()
	}
}
func (f *presenceSurface) dismiss() {
	if f.onDismiss == nil || !f.onDismiss() {
		f.Close()
	}
}

func presenceParent(h *Host, open, visible *ui.Signal[bool], dismissed *int, reduced bool) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.Apply()

		ui.Show(visible, func() {
			anchor := control.Button("Open presence", control.ButtonProps{})
			if err := Popover(h, "presence", anchor, open, PopoverProps{OnDismiss: func() { *dismissed++ }}, func() { control.Button("Popup action", control.ButtonProps{}) }); err != nil {
				panic(err)
			}
		})
	}, 400, 240, ui.TesterOptions{ReduceMotion: reduced})
}

func TestPlainFlyoutRetainsSurfaceForExitThenClosesOnce(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open, visible := ui.NewSignal(true), ui.NewSignal(true)
	dismissed := 0
	parent := presenceParent(h, open, visible, &dismissed, false)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	child.Advance(300 * time.Millisecond)
	button, ok := child.Find("Popup action")
	if !ok {
		t.Fatal("action missing before close")
	}
	px, py := int(button.X+8), int(button.Y+button.H/2)
	before := child.Image().RGBAAt(px, py)
	open.Set(false)
	parent.Frame()
	if f.closes != 0 || h.IsOpen("presence") || !h.IsPresent("presence") {
		t.Fatalf("exit did not retain logical closed surface: closes=%d open=%v present=%v", f.closes, h.IsOpen("presence"), h.IsPresent("presence"))
	}
	child.Frame()
	if !child.FrameRequested() {
		t.Fatal("exit scheduled no animation frames")
	}
	if _, ok := child.AccessByRole(ui.RoleButton, "Popup action"); ok {
		t.Fatal("leaving flyout still exposed interactive content")
	}
	child.Advance(50 * time.Millisecond)
	if f.closes != 0 {
		t.Fatal("native surface closed before exit completed")
	}
	middle := child.Image().RGBAAt(px, py)
	if middle == before {
		t.Fatalf("exit scheduled frames but painted unchanged pixels: before=%v middle=%v", before, middle)
	}
	child.Advance(100 * time.Millisecond)
	if f.closes != 1 || h.IsPresent("presence") || dismissed != 0 {
		t.Fatalf("close once/policy violated: closes=%d present=%v dismiss=%d", f.closes, h.IsPresent("presence"), dismissed)
	}
	parent.Frame()
	child.Advance(500 * time.Millisecond)
	if f.closes != 1 || child.FrameRequested() {
		t.Fatal("exit repeated or kept an idle animation loop")
	}
	if !parent.Focused("Open presence") {
		t.Fatal("exit completion did not restore anchor focus")
	}
}

func TestPlainFlyoutExplicitCloseCanReverseAndLaterRemoveEntry(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open, visible := ui.NewSignal(true), ui.NewSignal(true)
	dismissed := 0
	parent := presenceParent(h, open, visible, &dismissed, false)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	child.Advance(300 * time.Millisecond)
	h.Close("presence")
	child.Frame()
	child.Advance(30 * time.Millisecond)
	open.Set(true)
	parent.Frame()
	child.Frame()
	child.Advance(200 * time.Millisecond)
	if f.closes != 0 || len(b.surfaces) != 1 || !h.IsOpen("presence") {
		t.Fatal("explicit close could not reverse in retained native window")
	}
	h.Close("presence")
	child.Frame()
	child.Advance(150 * time.Millisecond)
	if f.closes != 1 || h.IsPresent("presence") || dismissed != 0 {
		t.Fatal("completed explicit close retained surface or delivered native dismissal")
	}
	open.Set(true)
	parent.Frame()
	if len(b.surfaces) != 2 {
		t.Fatal("menu key could not reopen after completed close")
	}
	f.onClosed()
	if !open.Get() || !h.IsOpen("presence") {
		t.Fatal("old closed callback affected new window")
	}
}

func TestPlainFlyoutExitReversesWithoutReplacingNativeWindow(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open, visible := ui.NewSignal(true), ui.NewSignal(true)
	dismissed := 0
	parent := presenceParent(h, open, visible, &dismissed, false)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	child.Advance(300 * time.Millisecond)
	f.dismiss()
	parent.Frame()
	child.Frame()
	child.Advance(35 * time.Millisecond)
	if open.Get() || f.closes != 0 || dismissed != 0 {
		t.Fatal("native dismissal was not retained")
	}
	open.Set(true)
	parent.Frame()
	child.Frame()
	child.Advance(250 * time.Millisecond)
	if len(b.surfaces) != 1 || f.closes != 0 || !h.IsOpen("presence") || dismissed != 0 {
		t.Fatal("reverse replaced or closed surface / delivered cancelled dismissal")
	}
	if !child.HasText("Popup action") {
		t.Fatal("reopened content was not accessible")
	}
	if child.FrameRequested() {
		t.Fatal("reverse animation did not settle")
	}
}

func TestPlainFlyoutNativeDismissalIsPreventedAndNotifiedAfterExit(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open, visible := ui.NewSignal(true), ui.NewSignal(true)
	dismissed := 0
	parent := presenceParent(h, open, visible, &dismissed, false)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	child.Advance(300 * time.Millisecond)
	f.dismiss()
	f.dismiss()
	if open.Get() || f.closes != 0 || dismissed != 0 {
		t.Fatal("native close was not prevented until presence finishes")
	}
	parent.Frame()
	child.Frame()
	child.Advance(160 * time.Millisecond)
	parent.Frame()
	if f.closes != 1 || dismissed != 1 || h.IsPresent("presence") {
		t.Fatalf("closes=%d dismissed=%d present=%v", f.closes, dismissed, h.IsPresent("presence"))
	}
	f.onClosed()
	parent.Frame()
	if dismissed != 1 {
		t.Fatal("late native callback delivered OnDismiss twice")
	}
	if !parent.Focused("Open presence") {
		t.Fatal("native dismiss completion lost focus restoration")
	}
}

func TestLeavingPlainFlyoutDoesNotActivateItsOldControls(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	actions := 0
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Owner", control.ButtonProps{})
		_ = Popover(h, "inert", anchor, open, PopoverProps{}, func() {
			control.Button("Delete", control.ButtonProps{}).OnClick(func() {
				actions++
			})
		})
	}, 400, 240)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	child.Advance(300 * time.Millisecond)
	button, ok := child.Find("Delete")
	if !ok {
		t.Fatal("button absent")
	}
	open.Set(false)
	parent.Frame()
	child.Frame()
	child.ClickAt(ui.Point{X: button.X + button.W/2, Y: button.Y + button.H/2})
	child.Key(0, ui.KeyEnter)
	if actions != 0 {
		t.Fatal("an exiting native flyout still activated old content")
	}
	child.Advance(150 * time.Millisecond)
	if f.closes != 1 {
		t.Fatal("inert exit did not finish")
	}
}

func TestPlainFlyoutReducedMotionAndOwningUITeardownAreImmediate(t *testing.T) {
	for _, mode := range []string{"reduced", "missing-anchor", "owner-closed"} {
		t.Run(mode, func(t *testing.T) {
			b := &presenceBackend{}
			h := NewHostWithBackend(b)
			open, visible := ui.NewSignal(true), ui.NewSignal(true)
			dismissed := 0
			parent := presenceParent(h, open, visible, &dismissed, mode == "reduced")
			f := b.surfaces[0]
			child := ui.NewTester(f.view, 288, 200)
			child.Advance(300 * time.Millisecond)
			switch mode {
			case "reduced":
				open.Set(false)
				parent.Frame()
			case "missing-anchor":
				visible.Set(false)
				parent.Frame()
			case "owner-closed":
				h.CloseAll()
			}
			if f.closes != 1 || open.Get() || h.IsPresent("presence") {
				t.Fatalf("immediate teardown failed: closes=%d open=%v present=%v", f.closes, open.Get(), h.IsPresent("presence"))
			}
			child.Advance(300 * time.Millisecond)
			if f.closes != 1 || dismissed != 0 {
				t.Fatal("teardown repeated close or emitted user-dismiss callback")
			}
		})
	}
}

func TestSystemPopoverDoesNotInterceptOSOwnedDismissal(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	dismissed := 0
	ui.NewTester(func() {
		theme.Apply()
		anchor := control.Button("Native", control.ButtonProps{})
		_ = NativePopover(h, "native", anchor, open, PopoverProps{OnDismiss: func() { dismissed++ }}, func() { ui.Text("System") })
	}, 400, 240)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	if f.onDismiss != nil {
		t.Fatal("system popover installed custom close interception")
	}
	f.dismiss()
	if open.Get() || f.closes != 1 || dismissed != 1 || h.IsPresent("native") {
		t.Fatal("system-native dismissal was not immediate / OS owned")
	}
	child.Frame()
	if child.FrameRequested() {
		t.Fatal("system popover scheduled custom presence")
	}
}

func TestNonFocusableStyleSwitchUpdatesSurfaceAndDismissalCapability(t *testing.T) {
	b := &presenceBackend{}
	h := NewHostWithBackend(b)
	open, native := ui.NewSignal(true), ui.NewSignal(true)
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Hover", control.ButtonProps{})
		p := PopoverProps{NonFocusable: true, ShowInactive: true, IgnoreMouseEvents: true, SystemStyleSource: native.Get}
		content := func() { ui.Text("Hover content") }
		_ = Popover(h, "hover", anchor, open, p, content)
	}, 400, 240)
	f := b.surfaces[0]
	child := ui.NewTester(f.view, 288, 200)
	if f.onDismiss != nil || !f.spec.ShowInactive || !f.spec.IgnoreMouseEvents {
		t.Fatal("native-style passive surface configuration wrong")
	}
	native.Set(false)
	parent.Frame()
	child.Frame()
	if runtime.GOOS == "windows" {
		// Shadow selects the Win32 window class and rounded outline at creation.
		// Switching to styled content must replace that decorated window.
		if len(b.surfaces) != 2 || f.closes != 1 || f.onDismiss != nil || paintedAlpha(child.Image()) != 0 {
			t.Fatal("style switch retained a decorated window or its obsolete content")
		}
		f = b.surfaces[1]
		child = ui.NewTester(f.view, 288, 200)
	} else if len(b.surfaces) != 1 {
		t.Fatal("style switch recreated equal native configuration")
	}
	child.Advance(250 * time.Millisecond)
	if f.onDismiss == nil {
		t.Fatal("style switch failed to install dismissal interception")
	}
	f.dismiss()
	child.Frame()
	child.Advance(150 * time.Millisecond)
	if f.closes != 1 {
		t.Fatal("styled passive exit failed")
	}
}

func TestInactiveHoverDismissalDoesNotFocusAndReopenAnchor(t *testing.T) {
	for _, mode := range []string{"controlled", "native-styled", "native-system"} {
		t.Run(mode, func(t *testing.T) {
			b := &presenceBackend{}
			h := NewHostWithBackend(b)
			open := ui.NewSignal(true)
			value := ui.NewSignal("")
			parent := ui.NewTester(func() {
				theme.Apply()

				ui.Column().Children(func() {
					control.Input(value, control.InputProps{Label: "Existing focus"}).AutoFocus()
					anchor := control.Button("Hover anchor", control.ButtonProps{})
					p := PopoverProps{ShowInactive: true, NoFocusRestore: true}
					content := func() { ui.Text("Hover details") }
					if mode == "native-system" {
						_ = NativePopover(h, "hover", anchor, open, p, content)
					} else {
						_ = Popover(h, "hover", anchor, open, p, content)
					}
				})
			}, 400, 240)
			f := b.surfaces[0]
			child := ui.NewTester(f.view, 288, 200)
			child.Advance(300 * time.Millisecond)
			if mode == "controlled" {
				open.Set(false)
				parent.Frame()
			} else {
				f.dismiss()
			}
			child.Frame()
			child.Advance(150 * time.Millisecond)
			parent.Frame()
			if !parent.Focused("Existing focus") || parent.Focused("Hover anchor") {
				t.Fatal("inactive dismissal moved focus to its hover anchor")
			}
			if f.closes != 1 || open.Get() || h.IsPresent("hover") {
				t.Fatal("inactive hover failed to close once")
			}
		})
	}
}
