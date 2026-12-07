package desktop

import (
	"bytes"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type fakeBackend struct {
	surfaces           []*fakeSurface
	invalidates        int
	onParentInvalidate func()
	err                error
	closeDuringOpen    bool
}
type fakeSurface struct {
	spec                       Spec
	view                       func()
	dismiss                    func()
	closes, invalidates, moves int
}

func (b *fakeBackend) Open(s Spec, view func(), closed func()) (Surface, error) {
	if b.err != nil {
		return nil, b.err
	}
	f := &fakeSurface{spec: s, view: view, dismiss: closed}
	b.surfaces = append(b.surfaces, f)
	if b.closeDuringOpen {
		closed()
	}
	return f, nil
}
func (b *fakeBackend) InvalidateParent() {
	b.invalidates++
	if b.onParentInvalidate != nil {
		b.onParentInvalidate()
	}
}
func (f *fakeSurface) SetAnchor(r ui.Rect) { f.moves++; f.spec.Anchor = r }
func (f *fakeSurface) Invalidate()         { f.invalidates++ }
func (f *fakeSurface) Close()              { f.closes++ }

func TestPopoverReanchorsInNativeDIPsWhenParentZoomChanges(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	open, zoom, shift := ui.NewSignal(true), ui.NewSignal(float32(1.5)), ui.NewSignal(float32(10))
	parent := ui.NewTester(func() {
		c := ui.Current()
		ui.Watch(zoom.Get, func(value, _ float32) { c.SetZoom(value) })
		anchor := ui.Box().Style(style.Position(style.Absolute), style.Left(20), style.Top(30), style.Width(80), style.Height(32)).Style(style.X(shift), style.Y(6))
		if err := host.Popover("zoomed", anchor, open, PopoverProps{Plain: true}, func() {
			ui.Text("Content")
		}); err != nil {
			t.Fatal(err)
		}
	}, 500, 300)
	if len(backend.surfaces) != 1 {
		t.Fatalf("expected one native surface, got %d", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	if want := (ui.Rect{X: 45, Y: 54, W: 120, H: 48}); surface.spec.Anchor != want {
		t.Fatalf("initial native anchor %+v, want %+v", surface.spec.Anchor, want)
	}
	zoom.Set(.75)
	shift.Set(16)
	parent.Frame()
	parent.Frame()
	if want := (ui.Rect{X: 27, Y: 27, W: 60, H: 24}); surface.spec.Anchor != want || len(backend.surfaces) != 1 {
		t.Fatalf("zoom change used the wrong anchor or replaced the window: anchor=%+v surfaces=%d", surface.spec.Anchor, len(backend.surfaces))
	}
	moves := surface.moves
	parent.Frame()
	if surface.moves != moves {
		t.Fatal("stable zoom repeatedly reanchored the window")
	}
}

func TestPopoverPositionSourcesStayLiveWhileOpen(t *testing.T) {
	for _, liveSide := range []bool{false, true} {
		name := "fixed side callback"
		if liveSide {
			name = "live side callback"
		}
		t.Run(name, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			open, side, offset := ui.NewSignal(false), ui.NewSignal(PopupBottom), ui.NewSignal(float32(0))
			readSide := func() PopupSide { return PopupBottom }
			if liveSide {
				readSide = side.Get
			}
			parent := ui.NewTester(func() {
				anchor := ui.Box().Style(style.Position(style.Absolute), style.Left(20), style.Top(30), style.Width(80), style.Height(32))
				if err := host.Popover("position-sources", anchor, open, PopoverProps{
					Plain: true, Align: PopupAlignStart, SideSource: readSide, AlignOffsetSource: offset.Get,
				}, func() { ui.Text("Content") }); err != nil {
					t.Fatal(err)
				}
			}, 500, 300)
			if reads, watches := parent.Untracked(), parent.StaticEffects(); len(reads) != 0 || len(watches) != 0 {
				t.Fatalf("position sources emitted reactive diagnostics: reads=%v watches=%v", reads, watches)
			}
			open.Set(true)
			parent.Frame()
			if len(backend.surfaces) != 1 || backend.surfaces[0].spec.Placement != mygo.PlacementBottomStart {
				t.Fatalf("popover did not open on the requested bottom side: %v", backend.surfaces)
			}
			surface := backend.surfaces[0]
			initial := surface.spec.Anchor
			offset.Set(10)
			parent.Frame()
			if current := surface.spec.Anchor; len(backend.surfaces) != 1 || current.X != initial.X+10 || current.Y != initial.Y {
				t.Fatalf("align offset did not move the open surface: initial=%v current=%v", initial, current)
			}
			if liveSide {
				side.Set(PopupTop)
				parent.Frame()
				current := backend.surfaces[len(backend.surfaces)-1].spec
				if current.Placement != mygo.PlacementTopStart || !open.Peek() || current.Anchor.X != initial.X+10 {
					t.Fatalf("side change lost the open placement or alignment: %+v", current)
				}
			}
		})
	}
}

func TestPopoverIndependentContextThemeAndAnchorRefresh(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	left := ui.NewSignal(float32(20))
	shift := ui.NewSignal(float32(0))
	tokens := *theme.Preset("violet", true)
	tokens.Chart4 = style.RGB(12, 34, 56)
	tokens.Popover = style.RGB(31, 28, 40)
	palette := ui.NewSignal(tokens)
	var parentContext *ui.Context
	var popupErr error
	var childTokens theme.Tokens
	var childReduced bool
	parent := ui.NewTester(func() {
		c := ui.Current()
		parentContext = c
		theme.ScopeFrom(func() *theme.Tokens { value := palette.Get(); return &value }).Style(style.Padding(left)).Children(func() {
			anchor := control.Button("Open settings", control.ButtonProps{})
			anchor.Style(style.X(shift))
			popupErr = h.Popover("settings", anchor, open, PopoverProps{Label: "Settings", Plain: true, Placement: mygo.PlacementRightStart, Width: 320}, func() {
				if ui.Current() == parentContext {
					t.Fatal("parent context was reused in child")
				}
				reader := theme.TokensReader()
				ui.Watch(func() theme.Tokens { return *reader() }, func(value, _ theme.Tokens) { childTokens = value })
				ui.Watch(motion.Reduced, func(value, _ bool) { childReduced = value })
				control.Input(ui.NewSignal(""), control.InputProps{Label: "Setting"})
			})
		})
	}, 500, 300)
	if popupErr != nil {
		t.Fatal(popupErr)
	}
	if len(b.surfaces) != 1 || !h.IsOpen("settings") {
		t.Fatalf("surfaces=%d open=%v", len(b.surfaces), h.IsOpen("settings"))
	}
	surface := b.surfaces[0]
	if surface.spec.SystemPopover || !surface.spec.Focusable || surface.spec.Anchor.W <= 0 {
		t.Fatalf("spec=%+v", surface.spec)
	}
	child := ui.NewTester(surface.view, 320, 200)
	if childTokens != tokens {
		t.Fatalf("semantic tokens were lost: got %+v want %+v", childTokens, tokens)
	}
	if parentContext == nil {
		t.Fatal("absent parent")
	}
	if _, ok := child.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatal("native content lacks dialog metadata")
	}
	// Settle first-frame instant preferences, then prove stable parent builds
	// do not request more child frames or native moves.
	parent.Frame()
	parent.Frame()
	surface.invalidates, surface.moves = 0, 0
	parent.Frame()
	if surface.invalidates != 0 || surface.moves != 0 {
		t.Fatalf("idle refresh: %d redraws, %d moves", surface.invalidates, surface.moves)
	}
	left.Set(40)
	parent.Frame()
	if surface.moves != 1 {
		t.Fatalf("anchor moves=%d", surface.moves)
	}
	shift.Set(30)
	parent.Frame()
	if surface.moves != 2 {
		t.Fatalf("transformed anchor moves=%d", surface.moves)
	}
	tokens.Popover = style.RGB(6, 9, 12)
	palette.Set(tokens)
	parent.Frame()
	if len(b.surfaces) != 1 || !child.FrameRequested() {
		t.Fatalf("theme update replaced the child or failed to wake its renderer: surfaces=%d requested=%t", len(b.surfaces), child.FrameRequested())
	}
	child.Frame()
	if childTokens.Popover != tokens.Popover {
		t.Fatal("open child retained stale theme")
	}
	parent.SetPreferences(ui.Preferences{ReduceMotion: true})
	parent.Frame()
	child.Frame()
	if !childReduced {
		t.Fatal("child did not inherit reduced motion")
	}
	if parent.FrameRequested() {
		t.Fatal("steady host scheduled an idle render loop")
	}
}

func TestPopoverNativeDismissalAndDisappearingAnchor(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open, visible := ui.NewSignal(true), ui.NewSignal(true)
	dismissed := 0
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Show(visible, func() {
			anchor := control.Button("Open popup", control.ButtonProps{})
			if err := h.Popover("popup", anchor, open, PopoverProps{OnDismiss: func() { dismissed++ }}, func() { ui.Text("Content") }); err != nil {
				t.Fatal(err)
			}
		})
	}, 400, 200)
	first := b.surfaces[0]
	first.dismiss()
	first.dismiss()
	if open.Get() || h.IsOpen("popup") || dismissed != 1 {
		t.Fatalf("native dismissal open=%v count=%d", open.Get(), dismissed)
	}
	parent.Frame()
	if !parent.Focused("Open popup") {
		t.Fatal("native dismissal did not restore anchor focus")
	}
	open.Set(true)
	parent.Frame()
	if len(b.surfaces) != 2 {
		t.Fatal("popup did not reopen")
	}
	second := b.surfaces[1]
	visible.Set(false)
	parent.Frame()
	if open.Get() || second.closes != 1 || h.IsOpen("popup") {
		t.Fatalf("disappearing anchor open=%v closes=%d", open.Get(), second.closes)
	}
	second.dismiss()
	if dismissed != 1 {
		t.Fatal("programmatic cleanup called native OnDismiss")
	}

	h.CloseAll()
	if second.closes != 1 {
		t.Fatal("surface closed more than once")
	}
}

func TestPopoverFocusTargetsRespectWindowAndDismissal(t *testing.T) {
	for _, tc := range []struct {
		name            string
		native, reduced bool
	}{
		{name: "styled"},
		{name: "styled reduced", reduced: true},
		{name: "platform", native: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			build := Popover
			if tc.native {
				build = NativePopover
			}
			var initial, restored ui.Element
			var (
				first  *ui.Signal[string] = ui.NewSignal("")
				second *ui.Signal[string] = ui.NewSignal("")
			)
			open, visible, suppressReturn := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
			dismissals := 0
			options := ui.TesterOptions{ReduceMotion: tc.reduced}
			parent := ui.NewTesterWith(func() {

				ui.Button("Parent action")
				ui.Show(visible, func() {
					anchor := ui.Button("Popover opener")
					err := build(host, "focus", anchor, open, PopoverProps{
						InitialFocus: &initial, ReturnFocus: &restored, NoFocusRestoreSource: suppressReturn.Get,
						OnDismiss: func() { dismissals++ },
					}, func() {
						ui.TextInput(first).Label("First field")
						ui.TextInput(second).Label("Second field").Ref(&initial)
					})
					if err != nil {
						t.Fatal(err)
					}
				})
				ui.Button("Restore here").Ref(&restored)
			}, 400, 240, options)
			click := func(tester *ui.Tester, label string) {
				t.Helper()
				if err := tester.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			surface := backend.surfaces[0]
			child := ui.NewTesterWith(surface.view, 288, 200, options)
			if !child.Focused("Second field") || parent.Focused("Parent action") {
				t.Fatal("initial focus did not target the child binding")
			}
			child.Type("second")
			click(child, "First field")
			parent.Frame()
			child.Advance(150 * time.Millisecond)
			child.Type("first")
			if first.Get() != "first" || second.Get() != "second" {
				t.Fatalf("initial focus repeated or selected the wrong editor: %q, %q", first.Get(), second.Get())
			}

			click(parent, "Parent action")
			surface.dismiss()
			if !tc.native && !tc.reduced {
				child.Frame()
				child.Advance(30 * time.Millisecond)
				parent.Frame()
				if !parent.Focused("Parent action") || dismissals != 0 || surface.closes != 0 {
					t.Fatal("return focus ran before the styled exit")
				}
				open.Set(true)
				parent.Frame()
				child.Frame()
				child.Advance(150 * time.Millisecond)
				if !child.Focused("Second field") || !parent.Focused("Parent action") || dismissals != 0 {
					t.Fatalf("reversed exit: child focused=%t, parent focused=%t, dismissals=%d, open=%t, closes=%d", child.Focused("Second field"), parent.Focused("Parent action"), dismissals, open.Peek(), surface.closes)
				}
				surface.dismiss()
				child.Frame()
				child.Advance(150 * time.Millisecond)
			}
			parent.Frame()
			if open.Get() || !parent.Focused("Restore here") || dismissals != 1 || surface.closes != 1 {
				t.Fatal("completed dismissal failed to restore the parent binding once")
			}

			open.Set(true)
			parent.Frame()
			next := backend.surfaces[1]
			child = ui.NewTesterWith(next.view, 288, 200, options)
			if !child.Focused("Second field") {
				t.Fatal("a fresh child surface did not receive initial focus")
			}
			click(parent, "Parent action")
			open.Set(false)
			parent.Frame()
			child.Frame()
			child.Advance(150 * time.Millisecond)
			parent.Frame()
			if !parent.Focused("Restore here") || next.closes != 1 || dismissals != 1 {
				t.Fatal("a controlled close did not restore focus to the current parent control")
			}

			{
				next0 := true
				open.Set(next0)
				suppressReturn.Set(true)
			}
			parent.Frame()
			suppressed := backend.surfaces[2]
			child = ui.NewTesterWith(suppressed.view, 288, 200, options)
			click(parent, "Parent action")
			host.Close("focus")
			child.Frame()
			child.Advance(150 * time.Millisecond)
			parent.Frame()
			if open.Get() || !parent.Focused("Parent action") || suppressed.closes != 1 || dismissals != 1 {
				t.Fatal("explicit close failed to honor NoFocusRestore")
			}

			{
				next0 := true
				open.Set(next0)
				suppressReturn.Set(false)
			}
			parent.Frame()
			removed := backend.surfaces[3]
			visible.Set(false)
			parent.Frame()
			removed.onClosed()
			parent.Frame()
			if open.Get() || !parent.Focused("Parent action") || removed.closes != 1 || dismissals != 1 {
				t.Fatal("unmount or an obsolete native notification stole focus or closed again")
			}
		})
	}
}

func TestPopoverReplacedSurfaceRejectsLateNativeCloseAndRetainsOpenState(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open, width := ui.NewSignal(true), ui.NewSignal(280)
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Open", control.ButtonProps{})
		if err := h.Popover("same", anchor, open, PopoverProps{Size: func() (int, int) { return width.Get(), 200 }}, func() { ui.Text("Popup") }); err != nil {
			t.Fatal(err)
		}
	}, 400, 200)
	first := b.surfaces[0]
	width.Set(360)
	parent.Frame()
	if len(b.surfaces) != 2 || first.closes != 1 {
		t.Fatal("window configuration was not replaced")
	}
	first.dismiss()
	if !open.Peek() || !h.IsOpen("same") {
		t.Fatal("stale native close dismissed replacement")
	}
	h.Close("same")
	if open.Peek() || b.surfaces[1].closes != 1 {
		t.Fatal("explicit close did not close latest model")
	}
}

func TestPopoverChildMutationInvalidatesParentAfterBuildingContent(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	mutated := false
	notifiedAfterMutation := false
	b.onParentInvalidate = func() {
		if mutated && !open.Get() {
			notifiedAfterMutation = true
		}
	}
	parent := ui.NewTester(func() {
		theme.Apply()

		anchor := control.Button("Open editor", control.ButtonProps{})
		if err := h.Popover("edit", anchor, open, PopoverProps{}, func() {
			control.Button("Done", control.ButtonProps{}).OnClick(func() {
				mutated = true
				open.Set(false)
			})
		}); err != nil {
			t.Fatal(err)
		}
	}, 400, 200)
	surface := b.surfaces[0]
	child := ui.NewTester(surface.view, 288, 200)
	if err := child.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if !mutated || open.Get() || !notifiedAfterMutation {
		t.Fatalf("mutation/close ordering mutated=%v open=%v notified=%v", mutated, open.Get(), notifiedAfterMutation)
	}
	if surface.closes != 0 {
		t.Fatal("surface destroyed during its own view build")
	}
	parent.Frame()
	if surface.closes != 1 || h.IsOpen("edit") {
		t.Fatal("parent did not reconcile child-requested close")
	}
}

func TestPopoverImmediateDismissDuringOpenAndBackendErrors(t *testing.T) {
	for _, immediate := range []bool{false, true} {
		t.Run(map[bool]string{false: "backend-error", true: "immediate-dismiss"}[immediate], func(t *testing.T) {
			b := &fakeBackend{closeDuringOpen: immediate}
			if !immediate {
				b.err = errors.New("test backend unavailable")
			}
			h := NewHostWithBackend(b)
			open := ui.NewSignal(true)
			var got error
			dismissed, completed := 0, 0
			ui.NewTester(func() {
				theme.Apply()
				anchor := control.Button("Open", control.ButtonProps{})
				if err := h.Popover("error", anchor, open, PopoverProps{
					OnError: func(err error) { got = err }, OnDismiss: func() { dismissed++ }, OnOpenChangeComplete: func(bool) { completed++ },
				}, nil); err != nil {
					got = err
				}
			}, 400, 200)
			if open.Get() || h.IsOpen("error") || completed != 0 {
				t.Fatal("failed/immediately dismissed open retained live model")
			}
			if immediate {
				if len(b.surfaces) != 1 || b.surfaces[0].closes != 1 || dismissed != 1 {
					t.Fatal("immediate native dismissal leaked a surface")
				}
			} else if got == nil {
				t.Fatal("backend error was hidden")
			}
		})
	}
}

func TestPopoverValidationAndNativeRectRounding(t *testing.T) {
	if _, err := normalize(PopoverProps{Placement: "invalid"}, ui.Rect{W: 10, H: 10}, 10, ui.LeftToRight, 1); err == nil {
		t.Fatal("invalid native placement accepted")
	}
	if _, err := normalize(PopoverProps{MinWidth: 400, MaxWidth: 100}, ui.Rect{W: 10, H: 10}, 10, ui.LeftToRight, 1); err == nil {
		t.Fatal("invalid native bounds accepted")
	}
	if err := (*Host)(nil).Popover("", ui.Element{}, nil, PopoverProps{}, nil); err == nil {
		t.Fatal("nil host accepted")
	}
	r := nativeRect(ui.Rect{X: 10.5, Y: 20.25, W: 40.25, H: 10.5})
	if r != (mygo.Rectangle{X: 10, Y: 20, Width: 41, Height: 11}) {
		t.Fatalf("outward anchor rounding=%+v", r)
	}
}

func TestPairedPopoverStylesAndIndependentSystemAppearance(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	themedOpen, nativeOpen := ui.NewSignal(true), ui.NewSignal(true)
	parentTokens := theme.Preset("violet", true)
	var themedTokens, nativeTokens theme.Tokens
	var paintedNativeTheme ui.Theme
	ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(parentTokens.Theme())
		c.SetMenuPresentation(ui.PopoverMenus)

		ui.Column().Children(func() {
			anchor := control.Button("Themed", control.ButtonProps{})
			if err := Popover(h, "themed", anchor, themedOpen, PopoverProps{Plain: false, SystemStyle: true}, func() {
				themedTokens = *theme.TokensOf()
				ui.MenuButton("Themed content", func(m *ui.Menu) { m.Item("Themed item") })
			}); err != nil {
				t.Fatal(err)
			}
			anchor = control.Button("Native", control.ButtonProps{})
			if err := NativePopover(h, "native", anchor, nativeOpen, PopoverProps{Plain: true}, func() {
				context := ui.Current()
				nativeTokens = *theme.TokensOf()
				ui.Watch(func() bool { return context.Theme().Dark }, func(bool, bool) { nativeTokens = *theme.TokensOf() })
				ui.MenuButton("System content", func(m *ui.Menu) { m.Item("System item") }).Draw(func(p *ui.Painter, _ ui.Rect) {
					paintedNativeTheme = *p.Theme()
				})
			}); err != nil {
				t.Fatal(err)
			}
		})
	}, 500, 300)
	if len(b.surfaces) != 2 {
		t.Fatalf("surfaces=%d", len(b.surfaces))
	}
	if b.surfaces[0].spec.SystemPopover || !b.surfaces[1].spec.SystemPopover {
		t.Fatal("paired API did not force intended window presentation")
	}
	themed := ui.NewTester(b.surfaces[0].view, 288, 200)
	native := ui.NewTester(b.surfaces[1].view, 288, 200)
	if themedTokens != *parentTokens {
		t.Fatal("themed popover did not use parent semantic tokens")
	}
	if nativeTokens.Dark || nativeTokens.Primary == parentTokens.Primary {
		t.Fatal("native popover inherited parent shadcn appearance")
	}
	if paintedNativeTheme.Focus != style.Transparent {
		t.Fatal("native popover enabled MyGo focus rings")
	}
	if err := themed.Click("Themed content"); err != nil {
		t.Fatal(err)
	}
	if err := native.Click("System content"); err != nil {
		t.Fatal(err)
	}
	if themed.SystemMenu() != nil || native.SystemMenu() == nil {
		t.Fatal("child windows did not install their expected menu presentations")
	}
	native.SetDark(true)
	if !nativeTokens.Dark || !paintedNativeTheme.Dark || paintedNativeTheme.Focus != style.Transparent {
		t.Fatal("native popover did not follow its own system appearance")
	}
	themed.SetDark(false)
	if !themedTokens.Dark || themedTokens.Primary != parentTokens.Primary {
		t.Fatal("themed popover lost parent appearance when platform source changed")
	}
}

func TestStyledPopoverEntranceAndReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "animated", true: "reduced"}[reduced], func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			open := ui.NewSignal(true)
			ui.NewTesterWith(func() {
				theme.Apply()
				anchor := control.Button("Open", control.ButtonProps{})
				if err := Popover(h, "motion", anchor, open, PopoverProps{}, func() { ui.Text("Content") }); err != nil {
					t.Fatal(err)
				}
			}, 400, 200, ui.TesterOptions{ReduceMotion: reduced})
			child := ui.NewTester(b.surfaces[0].view, 288, 200)
			if child.FrameRequested() == reduced {
				t.Fatalf("entrance scheduling reduced=%v snapshot=%v pending=%v", reduced, h.entries["motion"].reduced, child.FrameRequested())
			}
			child.Advance(300 * time.Millisecond)
			if child.FrameRequested() {
				t.Fatal("native content entrance never settled")
			}
		})
	}
}

func TestStyledPopoverMotionFollowsObservedAttachment(t *testing.T) {
	for _, tc := range []struct {
		name   string
		window ui.Rect
		dx, dy float64
		known  bool
	}{
		{"bottom", ui.Rect{X: 120, Y: 148, W: 160, H: 100}, 0, -2.12, true},
		{"flipped top", ui.Rect{X: 120, Y: 16, W: 160, H: 100}, 0, 2.12, true},
		{"left", ui.Rect{X: 16, Y: 82, W: 160, H: 100}, 2.41, 0, true},
		{"right", ui.Rect{X: 224, Y: 82, W: 160, H: 100}, -2.41, 0, true},
		{"unknown", ui.Rect{}, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &motionNativeGeometryBackend{anchor: ui.Rect{X: 180, Y: 120, W: 40, H: 24}, content: tc.window}
			h := NewHostWithBackend(b)
			open, dismissed := ui.NewSignal(true), 0
			parent := ui.NewTester(func() {
				anchor := ui.Button("Open")
				err := Popover(h, "motion", anchor, open, PopoverProps{Side: PopupBottom, OnDismiss: func() { dismissed++ }}, func() {
					ui.Box().Style(style.Position(style.Absolute), style.Left(70), style.Top(40), style.Width(20), style.Height(20), style.Background(style.RGB(255, 0, 0))).Role(ui.RoleGroup).Label("Marker")
				})
				if err != nil {
					t.Fatal(err)
				}
			}, 400, 250)
			b.last.unknown = !tc.known
			child := ui.NewTester(b.last.view, 160, 100)
			child.Advance(34 * time.Millisecond)
			r, ok := child.AccessByRole(ui.RoleGroup, "Marker")
			if !ok || math.Abs(float64(r.Bounds.X+r.Bounds.W/2)-80-tc.dx) > .6 ||
				math.Abs(float64(r.Bounds.Y+r.Bounds.H/2)-50-tc.dy) > .6 {
				t.Errorf("midpoint marker at %+v, want offset (%.2f,%.2f)", r.Bounds, tc.dx, tc.dy)
			}
			if _, _, pixel := motionNativeRed(t, child); pixel.A < 201 || pixel.A > 208 {
				t.Errorf("50ms entry alpha %d, want about 205", pixel.A)
			}
			child.Advance(50 * time.Millisecond)
			settled := bytes.Clone(child.Image().Pix)
			child.Advance(60 * time.Millisecond)
			if !bytes.Equal(settled, child.Image().Pix) || child.FrameRequested() {
				t.Error("entry did not settle at 100ms")
			}
			b.last.dismiss()
			parent.Frame()
			child.Frame()
			if _, ok := child.AccessByRole(ui.RoleGroup, "Marker"); ok {
				t.Error("exit retained accessible content")
			}
			child.Advance(18 * time.Millisecond)
			if _, _, pixel := motionNativeRed(t, child); pixel.A < 47 || pixel.A > 54 || dismissed != 0 {
				t.Errorf("50ms exit alpha %d, want about 50; dismissed %d times", pixel.A, dismissed)
			}
			child.Advance(50 * time.Millisecond)
			child.Frame()
			if h.IsPresent("motion") || dismissed != 1 {
				t.Errorf("exit did not close once at 100ms; dismissed %d times", dismissed)
			}
		})
	}
}

func TestCompactRoleOptionsComparePaddingValues(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	open := ui.NewSignal(true)
	padding := ui.NewSignal(float32(0))
	parent := ui.NewTester(func() {
		theme.Apply()
		anchor := control.Button("Open", control.ButtonProps{})
		if err := Popover(h, "compact", anchor, open, PopoverProps{ContentRole: ui.RoleGroup, ContentRoleSet: true, ContentPaddingSource: padding.Get, Label: "Menu host"}, func() { ui.Box().Style(style.Width(80), style.Height(20)).Role(ui.RoleMenu).Label("Menu") }); err != nil {
			t.Fatal(err)
		}
	}, 400, 200)
	surface := b.surfaces[0]
	child := ui.NewTester(surface.view, 200, 100)
	child.Advance(300 * time.Millisecond)
	group, ok := child.AccessByRole(ui.RoleGroup, "Menu host")
	if !ok {
		t.Fatal("compact wrapper retained dialog semantics")
	}
	menu, ok := child.AccessByRole(ui.RoleMenu, "Menu")
	if !ok || menu.Bounds.X != group.Bounds.X || menu.Bounds.Y != group.Bounds.Y {
		t.Fatalf("zero padding did not give content ownership: %+v %+v", group.Bounds, menu.Bounds)
	}
	parent.Frame()
	surface.invalidates = 0
	parent.Frame()
	if surface.invalidates != 0 {
		t.Fatal("equal padding in new pointer invalidated native content")
	}
	padding.Set(8)
	parent.Frame()
	if surface.invalidates != 1 {
		t.Fatal("changed padding did not invalidate native content")
	}
}
