package navigation

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type panelBackend struct {
	surfaces                       []*panelSurface
	invalidates                    int
	applicationInactive, holdFocus bool
}
type panelSurface struct {
	spec                         desktop.Spec
	view                         func()
	closed                       func()
	tester                       *ui.Tester
	sizes                        [][2]int
	focuses, closes, invalidates int
	owner                        *panelBackend
	focused                      bool
	contentBounds                ui.Rect
	geometryKnown                bool
}

func (b *panelBackend) Open(spec desktop.Spec, view func(), closed func()) (desktop.Surface, error) {
	s := &panelSurface{spec: spec, view: view, closed: closed, owner: b}
	b.surfaces = append(b.surfaces, s)
	return s, nil
}
func (b *panelBackend) InvalidateParent()   { b.invalidates++ }
func (s *panelSurface) SetAnchor(r ui.Rect) { s.spec.Anchor = r }
func (s *panelSurface) SetSize(w, h int) {
	s.spec.Width, s.spec.Height = w, h
	s.sizes = append(s.sizes, [2]int{w, h})
	if s.tester != nil {
		s.tester.Resize(float32(w), float32(h))
	}
}
func (s *panelSurface) Invalidate() {
	s.invalidates++
	if s.tester != nil {
		s.tester.Frame()
	}
}
func (s *panelSurface) Focus() {
	s.focuses++
	if !s.owner.holdFocus {
		s.focused = true
	}
}
func (s *panelSurface) IsFocused() bool { return s.focused }
func (s *panelSurface) Geometry() (ui.Rect, ui.Rect, bool) {
	return s.spec.Anchor, s.contentBounds, s.geometryKnown
}
func (b *panelBackend) ApplicationActive() bool { return !b.applicationInactive }
func (s *panelSurface) Close()                  { s.closes++; s.closed() }
func (s *panelSurface) child() *ui.Tester {
	if s.tester == nil {
		s.tester = ui.NewTester(s.view, float32(s.spec.Width), float32(s.spec.Height))
		s.tester.Advance(500 * time.Millisecond)
	}
	return s.tester
}
func panelItems() []NavigationMenuItem {
	return []NavigationMenuItem{
		{Key: "start", Label: "Getting started", Width: 320, Height: 180, Links: []NavItem{{Key: "intro", Label: "Introduction", Description: "Reusable native components."}, {Key: "install", Label: "Installation", Description: "Install dependencies and structure your app."}}},
		{Key: "off", Label: "Unavailable", Disabled: true, Links: []NavItem{{Key: "hidden", Label: "Forbidden route"}}},
		{Key: "components", Label: "Components", Width: 520, Height: 260, Columns: 2, Links: []NavItem{{Key: "alert", Label: "Alert Dialog", Description: "Interrupt with an important response."}, {Key: "tabs", Label: "Tabs", Description: "Layered native content."}, {Key: "off", Label: "Disabled link", Disabled: true}}},
		{Key: "docs", Label: "Documentation"},
	}
}
func panelParent(t *testing.T, b *panelBackend, h *desktop.Host, selected *ui.Signal[string], p *NavigationMenuProps, changes *int, visible *bool) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		theme.Apply()

		ui.Column().Style(style.Padding(16), style.Gap(10)).Children(func() {
			if visible == nil || *visible {
				e, err := NavigationMenuWith(h, "nav", selected, *p)
				if err != nil {
					t.Fatal(err)
				}
				e.OnChange(func() {
					*changes++
				})
			}
			ui.Button("After navigation")
		})
	}, 900, 480)
}
func bindNavigationItems(p *NavigationMenuProps) func() {
	items := ui.NewSignalFunc(slices.Clone(p.Items), nil)
	p.ItemsSource = items.Get
	return func() { items.Set(slices.Clone(p.Items)) }
}

func panelMove(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	b, ok := r.Find(label)
	if !ok {
		t.Fatalf("missing %s: %v", label, r.Texts())
	}
	r.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
}

type animatedPanelBackend struct {
	panelBackend
	last *animatedPanelSurface
}
type animatedPanelSurface struct {
	*panelSurface
	dismiss func() bool
}

func (b *animatedPanelBackend) Open(spec desktop.Spec, view func(), closed func()) (desktop.Surface, error) {
	s, err := b.panelBackend.Open(spec, view, closed)
	if err != nil {
		return nil, err
	}
	b.last = &animatedPanelSurface{panelSurface: s.(*panelSurface)}
	return b.last, nil
}
func (s *animatedPanelSurface) SetDismissHandler(handler func() bool) { s.dismiss = handler }

func TestNavigationPanelSurfaceFadesWithoutBackingOrTeardownFlash(t *testing.T) {
	b := &animatedPanelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("intro")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, &b.panelBackend, h, route, &p, &changes, nil)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if len(b.surfaces) != 1 {
		t.Fatalf("opened %d navigation surfaces", len(b.surfaces))
	}
	surface := b.surfaces[0]
	child := ui.NewTester(surface.view, float32(surface.spec.Width), float32(surface.spec.Height))
	alpha := func() uint64 {
		var total uint64
		pixels := child.Image().Pix
		for i := 3; i < len(pixels); i += 4 {
			total += uint64(pixels[i])
		}
		return total
	}
	if got := alpha(); got != 0 {
		t.Fatalf("navigation entry painted a backing before its content: alpha=%d", got)
	}
	child.Advance(500 * time.Millisecond)
	shown := alpha()
	h.Close("nav")
	child.Frame()
	child.Advance(35 * time.Millisecond)
	if leaving := alpha(); leaving == 0 || leaving >= shown || surface.closes != 0 {
		t.Fatalf("navigation surface did not fade: leaving=%d shown=%d closes=%d", leaving, shown, surface.closes)
	}
	child.Advance(150 * time.Millisecond)
	child.Frame()
	if got := alpha(); got != 0 || child.FrameRequested() || surface.closes != 1 {
		t.Fatalf("navigation teardown flashed or kept rendering: alpha=%d closes=%d pending=%v", got, surface.closes, child.FrameRequested())
	}
}

func TestNavigationPanelsIndependentContextChooseOnceAndCurrentRoute(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("intro")
	changes, calls := 0, 0
	p := NavigationMenuProps{Items: panelItems(), OnSelect: func(string) { calls++ }}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if len(b.surfaces) != 1 || !b.surfaces[0].spec.ShowInactive || b.surfaces[0].spec.SystemPopover || b.surfaces[0].focuses != 1 {
		t.Fatalf("independent styled focusable flyout not opened: %+v", b.surfaces)
	}
	child := b.surfaces[0].child()
	if parent.HasText("Reusable native components.") || !child.HasText("Reusable native components.") {
		t.Fatal("panel content context was not independent")
	}
	if !child.Focused("Introduction") {
		t.Fatalf("Down did not enter first native link: %+v", child.AccessAll())
	}
	current, ok := child.AccessByRole(ui.RoleLink, "Introduction")
	if !ok || current.Current != ui.CurrentPage || current.Description != "Reusable native components." {
		t.Fatalf("link metadata=%+v", current)
	}
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if route.Get() != "install" || changes != 1 || calls != 1 || h.IsOpen("nav") {
		t.Fatalf("route=%s changes=%d calls=%d open=%v", route.Get(), changes, calls, h.IsOpen("nav"))
	}
	parent.Frame()
	if changes != 1 || calls != 1 {
		t.Fatal("child action repeated")
	}
	if !parent.Focused("Getting started") {
		t.Fatal("choosing did not restore current parent trigger")
	}
}

func TestNavigationPanelHoverIntentGapCancellationAndEscapeSuppression(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	panelMove(t, parent, "Getting started")
	parent.Advance(160 * time.Millisecond)
	if len(b.surfaces) != 0 {
		t.Fatal("hover opened before intent delay")
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	parent.Advance(time.Second)
	if len(b.surfaces) != 0 {
		t.Fatal("cancelled hover opened later")
	}
	panelMove(t, parent, "Getting started")
	parent.Advance(200 * time.Millisecond)
	parent.Frame()
	if len(b.surfaces) != 1 {
		t.Fatalf("surfaces=%d", len(b.surfaces))
	}
	child := b.surfaces[0].child()
	child.SetWindowActive(false)
	if parent.Focused("Getting started") || b.surfaces[0].focuses != 0 {
		t.Fatal("pointer opening stole keyboard focus")
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	parent.Advance(150 * time.Millisecond)
	panelMove(t, child, "Introduction")
	parent.Frame()
	parent.Advance(time.Second)
	if !h.IsOpen("nav") {
		t.Fatal("cross-window pointer gap closed hovered child")
	}
	panelMove(t, parent, "Getting started")
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if h.IsOpen("nav") {
		t.Fatal("Escape did not close hover panel")
	}
	panelMove(t, parent, "Getting started")
	parent.Advance(time.Second)
	if h.IsOpen("nav") {
		t.Fatal("Escape immediately reopened same hovered trigger")
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	panelMove(t, parent, "Getting started")
	parent.Advance(201 * time.Millisecond)
	if !h.IsOpen("nav") {
		t.Fatal("new pointer entry stayed suppressed")
	}
}

func TestNavigationPanelTouchWaitsForAnAcceptedTap(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route := ui.NewSignal("")
	changes := 0
	var reasons []NavigationMenuOpenReason
	props := NavigationMenuProps{Items: panelItems(), Duration: -1, OnOpenChange: func(_ string, event *NavigationMenuOpenChange) {
		reasons = append(reasons, event.Reason)
	}}
	parent := panelParent(t, backend, host, route, &props, &changes, nil)
	point := func(label string) (float32, float32) {
		t.Helper()
		trigger, ok := parent.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing native trigger %q", label)
		}
		return trigger.Bounds.X + trigger.Bounds.W/2, trigger.Bounds.Y + trigger.Bounds.H/2
	}
	x, y := point("Getting started")
	sx, sy := point("Components")
	parent.UsePointer(ui.PointerTouch, .5)
	parent.MoveTo(ui.Point{X: x, Y: y})
	parent.Press(ui.Point{X: x, Y: y}, 0)
	parent.Advance(500 * time.Millisecond)
	if host.IsOpen("nav") || len(reasons) != 0 {
		t.Fatalf("touch hold opened a panel before release: %v", reasons)
	}
	parent.CancelPress()
	parent.Advance(time.Second)
	if host.IsOpen("nav") || len(reasons) != 0 || parent.FrameRequested() {
		t.Fatal("canceling touch opened a panel or left an idle timer")
	}
	parent.Press(ui.Point{X: x, Y: y}, 0)
	parent.Release(ui.Point{X: x, Y: y})
	if !host.IsOpen("nav") || len(backend.surfaces) != 1 {
		t.Fatal("a completed tap should open one independent panel")
	}
	child := backend.surfaces[0].child()
	parent.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
	parent.FingerDown(ui.Point{X: x, Y: y})
	parent.Touch(1, ui.TouchMoved, ui.Point{X: sx, Y: sy})
	parent.FingerMove(ui.Point{X: sx, Y: sy})
	parent.Advance(time.Second)
	if !child.HasText("Introduction") || child.HasText("Alert Dialog") {
		t.Fatal("a touch move over a sibling switched the open panel")
	}
	parent.Touch(1, ui.TouchCanceled, ui.Point{})
	parent.FingerCancel()
	parent.Touch(2, ui.TouchBegan, ui.Point{X: sx, Y: sy})
	parent.FingerDown(ui.Point{X: sx, Y: sy})
	parent.Touch(2, ui.TouchEnded, ui.Point{X: sx, Y: sy})
	parent.FingerUp(ui.Point{X: sx, Y: sy})
	parent.Frame()
	child.Frame()
	if len(backend.surfaces) != 1 || !child.HasText("Alert Dialog") || route.Get() != "" || changes != 0 {
		t.Fatalf("a sibling tap should retarget only the current panel: surfaces=%d reasons=%v texts=%v", len(backend.surfaces), reasons, child.Texts())
	}
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if host.IsOpen("nav") || !parent.Focused("Components") {
		t.Fatal("Escape after touch should close and restore focus")
	}
	parent.UsePointer(ui.PointerMouse, 0)
	parent.MoveTo(ui.Point{X: x, Y: y})
	parent.Advance(200 * time.Millisecond)
	if !host.IsOpen("nav") || !slices.Equal(reasons, []NavigationMenuOpenReason{NavigationMenuTriggerPress, NavigationMenuTriggerPress, NavigationMenuEscapeKey, NavigationMenuTriggerHover}) {
		t.Fatalf("mouse hover should work after touch with distinct reasons: %v", reasons)
	}
}

func TestNavigationPanelBrieflyKeepsHoverOpenedTriggerOnMouseClick(t *testing.T) {
	for _, kind := range []string{"mouse", "touch", "keyboard", "native-dismiss"} {
		t.Run(kind, func(t *testing.T) {
			backend := &animatedPanelBackend{}
			host := desktop.NewHostWithBackend(backend)
			route := ui.NewSignal("")
			changes := 0
			var reasons []NavigationMenuOpenReason
			props := NavigationMenuProps{Items: panelItems(), Duration: -1, OnOpenChange: func(_ string, event *NavigationMenuOpenChange) {
				reasons = append(reasons, event.Reason)
			}}
			parent := panelParent(t, &backend.panelBackend, host, route, &props, &changes, nil)
			panelMove(t, parent, "Getting started")
			parent.Advance(200 * time.Millisecond)
			parent.Frame()
			if !host.IsOpen("nav") {
				t.Fatal("mouse hover did not open the panel")
			}
			closeReason := NavigationMenuTriggerPress
			switch kind {
			case "mouse":
				parent.Advance(430 * time.Millisecond)
				parent.Click("Getting started")
				if !host.IsOpen("nav") || len(backend.surfaces) != 1 || !slices.Equal(reasons, []NavigationMenuOpenReason{NavigationMenuTriggerHover}) {
					t.Fatalf("quick mouse click dismissed or replaced the hovered panel: %v", reasons)
				}
				parent.Advance(time.Millisecond)
				parent.Click("Getting started")
			case "touch":
				parent.UsePointer(ui.PointerTouch, .5)
				parent.Click("Getting started")
			case "keyboard":
				parent.Key(0, ui.KeyTab)
				if !parent.Focused("Getting started") {
					t.Fatal("Tab did not reach the hovered trigger")
				}
				parent.Key(0, ui.KeyEnter)
			case "native-dismiss":
				closeReason = NavigationMenuNativeDismiss
				if !backend.last.dismiss() {
					backend.last.Close()
				}
				parent.Frame()
			}
			if host.IsOpen("nav") || !slices.Equal(reasons, []NavigationMenuOpenReason{NavigationMenuTriggerHover, closeReason}) {
				t.Fatalf("activation should close the panel: %v", reasons)
			}
		})
	}
}

func TestNavigationPanelNativeTouchCancelsPendingMouseHoverInsideScroll(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route := ui.NewSignal("")
	var reasons []NavigationMenuOpenReason
	props := NavigationMenuProps{Items: panelItems(), Duration: -1, OnOpenChange: func(_ string, event *NavigationMenuOpenChange) {
		reasons = append(reasons, event.Reason)
	}}
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		ui.ScrollView().Style(style.Width(620), style.Height(260)).Children(func() {
			if _, err := NavigationMenuWith(host, "nav", route, props); err != nil {
				t.Fatal(err)
			}
			ui.Box().Style(style.Height(600), style.NoShrink(true))
		})
	}, 740, 400, ui.TesterOptions{ReduceMotion: true})
	point := func(label string) (float32, float32) {
		t.Helper()
		trigger, ok := parent.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing native trigger %q", label)
		}
		return trigger.Bounds.X + trigger.Bounds.W/2, trigger.Bounds.Y + trigger.Bounds.H/2
	}
	x, y := point("Getting started")
	sx, sy := point("Components")
	parent.MoveTo(ui.Point{X: x, Y: y})
	parent.Advance(150 * time.Millisecond)
	parent.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
	parent.FingerDown(ui.Point{X: x, Y: y})
	parent.Advance(30 * time.Millisecond)
	if host.IsOpen("nav") || len(reasons) != 0 {
		t.Fatalf("touch contact should cancel pending mouse hover before the native press arrives: %v", reasons)
	}
	parent.Touch(1, ui.TouchMoved, ui.Point{X: sx, Y: sy})
	parent.FingerMove(ui.Point{X: sx, Y: sy})
	parent.Touch(1, ui.TouchEnded, ui.Point{X: sx, Y: sy})
	parent.FingerUp(ui.Point{X: sx, Y: sy})
	parent.Advance(300 * time.Millisecond)
	if host.IsOpen("nav") || len(reasons) != 0 {
		t.Fatalf("sliding across triggers should not activate either panel: %v", reasons)
	}

	parent.Touch(2, ui.TouchBegan, ui.Point{X: sx, Y: sy})
	parent.FingerDown(ui.Point{X: sx, Y: sy})
	parent.Touch(2, ui.TouchEnded, ui.Point{X: sx, Y: sy})
	parent.FingerUp(ui.Point{X: sx, Y: sy})
	if !host.IsOpen("nav") || len(backend.surfaces) != 1 ||
		!slices.Equal(reasons, []NavigationMenuOpenReason{NavigationMenuTriggerPress}) {
		t.Fatalf("a completed tap should open once: %v", reasons)
	}
	child := backend.surfaces[0].child()
	if !child.HasText("Alert Dialog") {
		t.Fatal("the sibling tap did not open its own panel")
	}
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if host.IsOpen("nav") || !parent.Focused("Components") {
		t.Fatal("keyboard dismissal should restore the tapped trigger")
	}
	parent.MoveTo(ui.Point{X: x, Y: y})
	parent.Advance(200 * time.Millisecond)
	if !host.IsOpen("nav") || !slices.Equal(reasons, []NavigationMenuOpenReason{
		NavigationMenuTriggerPress, NavigationMenuEscapeKey, NavigationMenuTriggerHover,
	}) {
		t.Fatalf("mouse hover should work again after the touch gesture: %v", reasons)
	}
}

func TestNavigationPanelKeepOpenLinkCommitsRouteWithoutCloseRequest(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route, openKey := ui.NewSignal(""), ui.NewSignal("")
	changes := 0
	var selected []string
	var requests []NavigationMenuOpenReason
	items := panelItems()
	items[0].Links = []NavItem{{Key: "group", Label: "Guides", Children: items[0].Links}}
	items[0].Links[0].Children[0].KeepOpen = true
	destination := "https://example.test/intro"
	props := NavigationMenuProps{Items: items, OpenKey: openKey, Duration: -1,
		OnSelect: func(key string) { selected = append(selected, key) },
		URL: func(key string) string {
			if key == "intro" {
				return destination
			}
			return ""
		},
		OnOpenChange: func(next string, event *NavigationMenuOpenChange) {
			openKey.Set(next)
			requests = append(requests, event.Reason)
		},
	}
	parent := panelParent(t, backend, host, route, &props, &changes, nil)
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("expected one navigation surface, got %d for open key %q", len(backend.surfaces), openKey.Peek())
	}
	surface := backend.surfaces[0]
	child := surface.child()
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	intro, ok := child.AccessByRole(ui.RoleLink, "Introduction")
	if !ok || intro.Current != ui.CurrentPage || !child.Focused("Introduction") || !host.IsOpen("nav") || openKey.Get() != "start" || len(backend.surfaces) != 1 ||
		route.Get() != "intro" || changes != 1 || !slices.Equal(selected, []string{"intro"}) || !slices.Equal(requests, []NavigationMenuOpenReason{NavigationMenuTriggerPress}) {
		t.Fatalf("kept link did not retain focus and publish once: route=%q open=%q changes=%d selected=%v requests=%v", route.Get(), openKey.Get(), changes, selected, requests)
	}
	if !slices.Equal(parent.OpenedURLs(), []string{destination}) || len(child.OpenedURLs()) != 0 {
		t.Fatal("the retained link's destination must use the parent window")
	}
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if host.IsOpen("nav") || openKey.Get() != "" || route.Get() != "install" || changes != 2 || !parent.Focused("Getting started") ||
		!slices.Equal(selected, []string{"intro", "install"}) || !slices.Equal(requests, []NavigationMenuOpenReason{NavigationMenuTriggerPress, NavigationMenuLinkPress}) {
		t.Fatalf("ordinary link lost close and focus semantics: route=%q open=%q changes=%d selected=%v requests=%v", route.Get(), openKey.Get(), changes, selected, requests)
	}
}

func TestNavigationPanelSiblingSwitchResizesLiveSurfaceAndPreservesContentState(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	created := 0
	p := NavigationMenuProps{Items: panelItems()}
	p.Items[0].Content = func(_ *ui.Context, choose func(string)) {
		root := ui.Column()
		created++
		count := ui.NewSignal(0)
		root.Children(func() {
			ui.Button(func() string { return fmt.Sprintf("Counter %d", count.Get()) }).OnClick(func() {
				count.Update(func(n int) int { return n + 1 })
			})
			ui.Button("Navigate custom").OnClick(func() { choose("custom") })
		})
	}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	surface := b.surfaces[0]
	child := surface.child()
	baseline := created
	if err := child.Click("Counter 0"); err != nil {
		t.Fatal(err)
	}
	parent.Frame()
	panelMove(t, parent, "Components")
	parent.Frame()
	child.Frame()
	parent.Advance(100 * time.Millisecond)
	if len(b.surfaces) != 1 || surface.spec.Width <= 320 || surface.spec.Width >= 520 || surface.spec.Height <= 180 || surface.spec.Height >= 260 {
		t.Fatalf("native viewport did not animate in place: surfaces=%d spec=%+v sizes=%v", len(b.surfaces), surface.spec, surface.sizes)
	}
	parent.Advance(500 * time.Millisecond)
	child.Advance(500 * time.Millisecond)
	if surface.spec.Width != 520 || surface.spec.Height != 260 || len(surface.sizes) == 0 {
		t.Fatalf("viewport dimensions=%+v", surface.spec)
	}
	if _, ok := child.AccessByRole(ui.RoleButton, "Counter 1"); ok {
		t.Fatal("inactive custom control remained accessible")
	}
	panelMove(t, parent, "Getting started")
	parent.Advance(500 * time.Millisecond)
	child.Advance(500 * time.Millisecond)
	if created != baseline || !child.HasText("Counter 1") {
		t.Fatalf("content remounted or lost state created=%d baseline=%d texts=%v", created, baseline, child.Texts())
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	child.MoveTo(ui.Point{X: 10, Y: 10})
	parent.Frame()
	parent.Advance(time.Second)
	child.Advance(time.Second)
	if parent.FrameRequested() || child.FrameRequested() {
		t.Fatal("settled viewport kept scheduling frames")
	}
}

func TestNavigationPanelKeyboardSiblingRTLAndDynamicItems(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%v", rtl), func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes := 0
			p := NavigationMenuProps{Items: panelItems()}
			refresh := bindNavigationItems(&p)
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			if rtl {
				parent.SetDirection(ui.RightToLeft)
			}
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyDown)
			child := b.surfaces[0].child()
			if rtl {
				child.SetDirection(ui.RightToLeft)
			}
			next := ui.KeyRight
			if rtl {
				next = ui.KeyLeft
			}
			child.Key(0, next)
			parent.Frame()
			child.Frame()
			if !child.Focused("Alert Dialog") {
				t.Fatalf("sibling key did not skip disabled trigger: %+v", child.AccessAll())
			}
			disabled, _ := child.AccessByRole(ui.RoleLink, "Disabled link")
			if !disabled.Disabled {
				t.Fatal("disabled route not exposed as disabled")
			}
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if !parent.Focused("Components") {
				t.Fatal("Escape restored obsolete trigger")
			}
			parent.Key(0, ui.KeyDown)
			child = b.surfaces[len(b.surfaces)-1].child()
			p.Items = p.Items[:1]
			refresh()
			parent.Frame()
			if h.IsOpen("nav") {
				t.Fatal("removed active item retained child")
			}
		})
	}
}

func TestNavigationPanelFollowsLayoutWithCustomDrawing(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	offset := ui.NewSignal(float32(10))
	parent := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(style.Height(offset))
		menu, err := NavigationMenuWith(host, "nav", ui.NewSignal(""), NavigationMenuProps{Items: panelItems(), Duration: -1})
		if err != nil {
			t.Fatal(err)
		}
		menu.DrawOver(func(*ui.Painter, ui.Rect) {})
	}, 900, 480)
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	surface := backend.surfaces[0]
	before := surface.spec.Anchor
	offset.Set(50)
	parent.Frame()
	parent.Frame()
	if len(backend.surfaces) != 1 || surface.spec.Anchor.Y != before.Y+40 {
		t.Fatalf("panel did not follow its trigger from %+v to %+v", before, surface.spec.Anchor)
	}
}

func TestNavigationPanelPlacementUsesLogicalAlignmentAndOffsets(t *testing.T) {
	for _, tc := range []struct {
		name      string
		direction ui.Direction
		side      desktop.PopupSide
		align     desktop.PopupAlign
		placement mygo.Placement
		initial   float32
		relation  ui.Point
		offset    *int
		gap       int
	}{
		{name: "default LTR", direction: ui.LeftToRight, placement: mygo.PlacementBottomStart, relation: ui.Point{X: 1}, gap: 8},
		{name: "default RTL", direction: ui.RightToLeft, placement: mygo.PlacementBottomEnd, relation: ui.Point{X: -1}, gap: 8},
		{name: "top centered in RTL", direction: ui.RightToLeft, side: desktop.PopupTop, align: desktop.PopupAlignCenter,
			placement: mygo.PlacementTop, initial: 12, relation: ui.Point{X: -1}, offset: new(0), gap: 0},
		{name: "inline end in RTL", direction: ui.RightToLeft, side: desktop.PopupInlineEnd, align: desktop.PopupAlignEnd,
			placement: mygo.PlacementLeftEnd, initial: -6, relation: ui.Point{Y: -1}, offset: new(-5), gap: -5},
		{name: "right starting edge", direction: ui.LeftToRight, side: desktop.PopupRight, align: desktop.PopupAlignStart,
			placement: mygo.PlacementRightStart, initial: -3, relation: ui.Point{Y: 1}, offset: new(16), gap: 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &panelBackend{}
			host := desktop.NewHostWithBackend(backend)
			route := ui.NewSignal("")
			changes := 0
			props := NavigationMenuProps{Items: panelItems(), Duration: -1, Gap: 8, Side: tc.side,
				Align: tc.align, AlignOffset: tc.initial, SideOffset: tc.offset}
			offset := ui.NewSignal(props.AlignOffset)
			props.AlignOffsetSource = offset.Get
			parent := panelParent(t, backend, host, route, &props, &changes, nil)
			parent.SetDirection(tc.direction)
			if err := parent.Click("Getting started"); err != nil {
				t.Fatal(err)
			}
			surface := backend.surfaces[0]
			child := surface.child()
			check := func() {
				t.Helper()
				trigger, ok := parent.AccessByRole(ui.RoleButton, "Getting started")
				want := trigger.Bounds
				want.X += props.AlignOffset * tc.relation.X
				want.Y += props.AlignOffset * tc.relation.Y
				got := surface.spec.Anchor
				delta := max(math.Abs(float64(got.X-want.X)), math.Abs(float64(got.Y-want.Y)), math.Abs(float64(got.W-want.W)), math.Abs(float64(got.H-want.H)))
				if !ok || delta > .01 || surface.spec.Placement != tc.placement || surface.spec.Gap != tc.gap {
					t.Fatalf("placement=%s anchor=%+v gap=%d, want %s %+v %d",
						surface.spec.Placement, surface.spec.Anchor, surface.spec.Gap, tc.placement, want, tc.gap)
				}
			}
			parent.Frame()
			check()
			props.AlignOffset += 9
			offset.Set(props.AlignOffset)
			parent.Frame()
			check()
			if len(backend.surfaces) != 1 || !child.HasText("Introduction") || route.Get() != "" || changes != 0 {
				t.Fatal("offset update replaced the viewport or changed the selected route")
			}
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if host.IsOpen("nav") || !parent.Focused("Getting started") {
				t.Fatal("closing the positioned panel lost focus return")
			}
		})
	}
}

func TestNavigationPanelPlacementIndicatorFollowsReportedFlip(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route := ui.NewSignal("")
	changes := 0
	props := NavigationMenuProps{Items: panelItems(), Duration: -1}
	parent := panelParent(t, backend, host, route, &props, &changes, nil)
	parent.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	surface := backend.surfaces[0]
	child := surface.child()
	parent.Frame()
	trigger, ok := parent.AccessByRole(ui.RoleButton, "Getting started")
	if !ok {
		t.Fatal("missing navigation trigger")
	}
	below := parent.Image()
	anchor := surface.spec.Anchor
	surface.contentBounds = ui.Rect{X: anchor.X, Y: anchor.Y - 190, W: 320, H: 180}
	surface.geometryKnown = true
	host.Refresh("nav")
	child.Frame()
	parent.Frame()
	if side := host.ObservedSide("nav"); side != desktop.PopupTop {
		t.Fatalf("reported popup side = %q, want top", side)
	}
	above := parent.Image()
	center := int(trigger.Bounds.X + trigger.Bounds.W/2)
	top, bottom := int(trigger.Bounds.Y), int(trigger.Bounds.Y+trigger.Bounds.H)
	changedAtEdge := func(edge int) bool {
		for y := edge - 5; y <= edge+5; y++ {
			for x := center - 12; x <= center+12; x++ {
				if above.RGBAAt(x, y) != below.RGBAAt(x, y) {
					return true
				}
			}
		}
		return false
	}
	if !changedAtEdge(top) || !changedAtEdge(bottom) {
		t.Fatalf("indicator pixels around trigger %+v changed at top=%v, bottom=%v", trigger.Bounds, changedAtEdge(top), changedAtEdge(bottom))
	}
	surface.geometryKnown = false
	host.Refresh("nav")
	child.Frame()
	parent.Frame()
	fallback := parent.Image()
	if host.ObservedSide("nav") != "" || !bytes.Equal(fallback.Pix, below.Pix) {
		differences := 0
		for i, v := range fallback.Pix {
			if below.Pix[i] != v {
				differences++
			}
		}
		t.Fatalf("unknown geometry did not restore the requested placement indicator: side=%q differing channels=%d", host.ObservedSide("nav"), differences)
	}
}

func TestNavigationPanelVerticalKeyboardKeepsTriggerAndContentAxes(t *testing.T) {
	for _, tc := range []struct {
		direction ui.Direction
		open      ui.Key
		other     ui.Key
		placement mygo.Placement
		override  mygo.Placement
	}{
		{ui.LeftToRight, ui.KeyRight, ui.KeyLeft, mygo.PlacementRightStart, mygo.PlacementTopStart},
		{ui.RightToLeft, ui.KeyLeft, ui.KeyRight, mygo.PlacementLeftStart, mygo.PlacementTopEnd},
	} {
		t.Run(tc.direction.String(), func(t *testing.T) {
			backend := &panelBackend{}
			host := desktop.NewHostWithBackend(backend)
			route := ui.NewSignal("")
			changes := 0
			props := NavigationMenuProps{Items: panelItems(), Vertical: true, NoLoop: true, Duration: -1}
			panelSide, vertical := ui.NewSignal(desktop.PopupSide("")), ui.NewSignal(true)
			props.SideSource, props.VerticalSource = panelSide.Get, vertical.Get
			parent := panelParent(t, backend, host, route, &props, &changes, nil)
			parent.SetDirection(tc.direction)
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyUp)
			if !parent.Focused("Getting started") {
				t.Fatal("Up at the first vertical trigger wrapped despite NoLoop")
			}
			parent.Key(0, ui.KeyDown)
			if !parent.Focused("Components") || host.IsOpen("nav") {
				t.Fatal("Down did not skip the disabled trigger without opening a panel")
			}
			parent.Key(0, ui.KeyEnd)
			parent.Key(0, ui.KeyDown)
			if !parent.Focused("Documentation") {
				t.Fatal("Down at the last trigger wrapped or End did not reach it")
			}
			parent.Key(0, ui.KeyHome)
			parent.Key(0, tc.other)
			if host.IsOpen("nav") || !parent.Focused("Getting started") {
				t.Fatal("the logical start arrow opened the trigger or moved focus")
			}
			parent.Key(0, tc.open)
			parent.Frame()
			trigger, triggerOK := parent.AccessByRole(ui.RoleButton, "Getting started")
			sibling, siblingOK := parent.AccessByRole(ui.RoleButton, "Components")
			if !triggerOK || !siblingOK || trigger.Bounds.X != sibling.Bounds.X || trigger.Bounds.W != sibling.Bounds.W || trigger.Bounds.Y >= sibling.Bounds.Y || len(backend.surfaces) != 1 {
				t.Fatalf("vertical triggers did not stack on a shared edge: first=%+v sibling=%+v", trigger.Bounds, sibling.Bounds)
			}
			surface := backend.surfaces[0]
			if surface.spec.Placement != tc.placement || surface.spec.Anchor != trigger.Bounds {
				t.Fatalf("native placement=%s anchor=%+v, want %s %+v", surface.spec.Placement, surface.spec.Anchor, tc.placement, trigger.Bounds)
			}
			child := surface.child()
			if !child.Focused("Introduction") {
				t.Fatal("logical end arrow did not enter the first link")
			}
			child.Key(0, ui.KeyDown)
			if !child.Focused("Installation") {
				t.Fatal("Down did not navigate within the opened panel")
			}
			child.Key(0, ui.KeyUp)
			if !child.Focused("Introduction") || child.HasText("Alert Dialog") || len(backend.surfaces) != 1 {
				t.Fatal("Up should return to the first link in the same panel")
			}
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if host.IsOpen("nav") || !parent.Focused("Getting started") || route.Get() != "" || changes != 0 {
				t.Fatal("Escape did not close and return focus without selecting a route")
			}
			panelSide.Set(desktop.PopupTop)
			parent.Frame()
			parent.Key(0, tc.open)
			if len(backend.surfaces) != 2 || backend.surfaces[1].spec.Placement != tc.override {
				t.Fatal("an explicit side should override the vertical placement without changing keyboard entry")
			}
			child = backend.surfaces[1].child()
			vertical.Set(false)
			parent.Frame()
			child.Key(0, tc.open)
			if len(backend.surfaces) != 2 || !child.Focused("Alert Dialog") {
				t.Fatal("changing the axis with a fixed side did not update the existing child's keyboard behavior")
			}
		})
	}
}

func TestNavigationPanelVerticalMotionUsesHeightAndKeepsOneViewport(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			backend := &panelBackend{}
			host := desktop.NewHostWithBackend(backend)
			route := ui.NewSignal("")
			changes := 0
			props := NavigationMenuProps{Vertical: true, Duration: 400 * time.Millisecond, Items: []NavigationMenuItem{
				{Key: "first", Label: "First panel", Width: 300, Height: 180, Content: func(_ *ui.Context, _ func(string)) {
					ui.Box().Style(style.Width(style.Fill), style.Height(150), style.Background(style.RGB(230, 15, 15)))
				}},
				{Key: "second", Label: "Second panel", Width: 300, Height: 180, Content: func(_ *ui.Context, _ func(string)) {
					ui.Box().Style(style.Width(style.Fill), style.Height(150), style.Background(style.RGB(15, 230, 15)))
				}},
			}}
			parent := panelParent(t, backend, host, route, &props, &changes, nil)
			parent.SetDirection(direction)
			panelMove(t, parent, "First panel")
			parent.Advance(time.Second)
			parent.Frame()
			surface := backend.surfaces[0]
			child := surface.child()
			first := surface.spec.Anchor
			second, ok := parent.AccessByRole(ui.RoleButton, "Second panel")
			if !ok {
				t.Fatal("missing second trigger")
			}
			panelMove(t, parent, "Second panel")
			parent.Advance(100 * time.Millisecond)
			child.Advance(100 * time.Millisecond)
			parent.Frame()
			mid := surface.spec.Anchor
			im := child.Image()
			top, left, right := im.RGBAAt(25, 28), im.RGBAAt(25, 122), im.RGBAAt(270, 122)
			if mid.X != first.X || !(first.Y < mid.Y && mid.Y < second.Bounds.Y) || left != right || left.G <= top.G {
				t.Fatalf("motion should move down the column with no horizontal slide: first=%+v middle=%+v final=%+v pixels=%v/%v/%v", first, mid, second.Bounds, top, left, right)
			}
			parent.Advance(400 * time.Millisecond)
			child.Advance(400 * time.Millisecond)
			parent.Frame()
			if len(backend.surfaces) != 1 || surface.spec.Anchor != second.Bounds || child.Image().RGBAAt(25, 28).G != 230 {
				t.Fatal("vertical retarget failed to settle at the second trigger in the same surface")
			}
		})
	}
}

func TestNavigationPanelControlledOpenKeepsDraftOnRejectedDismissal(t *testing.T) {
	backend := &animatedPanelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route, openKey, draft := ui.NewSignal("intro"), ui.NewSignal(""), ui.NewSignal("")
	changes, tabs := 0, 0
	items := panelItems()
	items[0].Content = func(_ *ui.Context, _ func(string)) {
		ui.TextInput(draft).Label("Navigation draft")
	}
	var events []NavigationMenuOpenReason
	accept, cancelNative := false, true
	props := NavigationMenuProps{Items: items, OpenKey: openKey, Duration: -1,
		OnOpenChange: func(next string, event *NavigationMenuOpenChange) {
			events = append(events, event.Reason)
			if event.Reason == NavigationMenuNativeDismiss && cancelNative {
				event.Cancel()
			}
			if accept && !event.Canceled() {
				openKey.Set(next)
			}
		}, OnTab: func(bool) { tabs++ },
	}
	parent := panelParent(t, &backend.panelBackend, host, route, &props, &changes, nil)
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	if host.IsOpen("nav") || len(backend.surfaces) != 0 || !slices.Equal(events, []NavigationMenuOpenReason{NavigationMenuTriggerPress}) {
		t.Fatalf("the application declined opening: key=%q, surfaces=%d, requests=%v", openKey.Get(), len(backend.surfaces), events)
	}
	openKey.Set("start")
	parent.Frame()
	parent.Frame()
	surface := backend.last
	if surface == nil || !host.IsOpen("nav") || len(events) != 1 {
		t.Fatalf("programmatic open did not show the panel silently: key=%q, requests=%v", openKey.Get(), events)
	}
	child := surface.child()
	input, ok := child.AccessByRole(ui.RoleTextField, "Navigation draft")
	if !ok {
		t.Fatal("missing native draft input")
	}
	surface.Focus()
	child.ClickAt(ui.Point{X: input.Bounds.X + input.Bounds.W/2, Y: input.Bounds.Y + input.Bounds.H/2})
	child.Type("draft")
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if !surface.dismiss() {
		t.Fatal("native surface was allowed to dismiss after cancellation")
	}
	parent.Frame()
	child.Type("!")
	if draft.Get() != "draft!" || openKey.Get() != "start" || surface != backend.last || !host.IsOpen("nav") || tabs != 0 || route.Get() != "intro" || changes != 0 {
		t.Fatalf("declined dismissal lost editing state: draft=%q open=%q route=%q changes=%d", draft.Get(), openKey.Get(), route.Get(), changes)
	}
	accept, cancelNative = true, false
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if openKey.Get() != "" || host.IsOpen("nav") || !parent.Focused("Getting started") {
		t.Fatalf("accepted Escape failed to close and restore focus: open=%q focused=%v", openKey.Get(), parent.Focused("Getting started"))
	}
	openKey.Set("start")
	parent.Frame()
	surface = backend.last
	child = surface.child()
	if !surface.dismiss() {
		surface.Close()
	}
	child.Advance(time.Second)
	parent.Frame()
	if host.IsOpen("nav") || openKey.Get() != "" {
		t.Fatal("accepted native dismissal left the navigation panel open")
	}
	if want := []NavigationMenuOpenReason{NavigationMenuTriggerPress, NavigationMenuEscapeKey, NavigationMenuNativeDismiss, NavigationMenuEscapeKey, NavigationMenuNativeDismiss}; !slices.Equal(events, want) {
		t.Fatalf("requests=%v, want %v", events, want)
	}
}

func TestNavigationPanelControlledRetargetAndLinkRequestBeforeParentFrame(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route, openKey := ui.NewSignal(""), ui.NewSignal("")
	changes := 0
	var keys []string
	allowSwitch := false
	props := NavigationMenuProps{Items: panelItems(), OpenKey: openKey, Duration: -1,
		OnOpenChange: func(next string, event *NavigationMenuOpenChange) {
			keys = append(keys, next)
			if next == "components" && !allowSwitch {
				event.Cancel()
				return
			}
			openKey.Set(next)
		},
	}
	parent := panelParent(t, backend, host, route, &props, &changes, nil)
	if err := parent.Click("Getting started"); err != nil {
		t.Fatal(err)
	}
	child := backend.surfaces[0].child()
	child.Key(0, ui.KeyRight)
	if !child.Focused("Introduction") || openKey.Get() != "start" {
		t.Fatal("declined sibling switch moved focus away from the current content")
	}
	allowSwitch = true
	child.Key(0, ui.KeyRight)
	if !child.Focused("Alert Dialog") || openKey.Get() != "components" || len(backend.surfaces) != 1 {
		t.Fatal("accepted sibling switch did not move focus in the same child")
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if !slices.Equal(keys, []string{"start", "components", "components", ""}) || route.Get() != "alert" || openKey.Get() != "" || changes != 1 || host.IsOpen("nav") {
		t.Fatalf("requests=%q route=%q open=%q changes=%d", keys, route.Get(), openKey.Get(), changes)
	}
}

func TestNavigationPanelDefaultOpenAndControlledInvalidItems(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route := ui.NewSignal("intro")
	changes, requests := 0, 0
	props := NavigationMenuProps{Items: panelItems(), DefaultOpenKey: "components", Duration: -1,
		OnOpenChange: func(string, *NavigationMenuOpenChange) { requests++ },
	}
	openKey := ui.NewSignal("components")
	controlled := ui.NewSignal(false)
	refresh := bindNavigationItems(&props)
	parent := ui.NewTesterWith(func() {
		theme.Apply()
		ui.DynamicOn(controlled.Get, func(isControlled bool) {
			current, key := props, "nav-default"
			if isControlled {
				current.OpenKey, key = openKey, "nav"
			}
			element, err := NavigationMenuWith(host, key, route, current)
			if err != nil {
				t.Fatal(err)
			}
			element.OnChange(func() { changes++ })
		})
	}, 900, 480, ui.TesterOptions{ReduceMotion: true})
	parent.Advance(time.Second)
	if len(backend.surfaces) != 1 || !backend.surfaces[0].child().HasText("Alert Dialog") || requests != 0 {
		t.Fatal("default key did not open the panel or was treated as an interaction")
	}
	props.DefaultOpenKey = "start"
	backend.surfaces[0].child().Key(0, ui.KeyEscape)
	parent.Frame()
	if host.IsOpen("nav") || requests != 1 {
		t.Fatal("a later change to the default reopened the panel")
	}
	props.Items[2].Disabled = true
	refresh()
	controlled.Set(true)
	parent.Frame()
	if host.IsOpen("nav") || requests != 1 || openKey.Get() != "components" {
		t.Fatal("a disabled panel was shown or the application key was overwritten")
	}
	props.Items[2].Disabled = false
	refresh()
	parent.Frame()
	if !host.IsOpen("nav") || requests != 1 {
		t.Fatal("the requested panel did not open when it became available")
	}
	child := backend.surfaces[1].child()
	oldLink, ok := child.AccessByRole(ui.RoleLink, "Alert Dialog")
	if !ok {
		t.Fatal("missing the current child's link before retargeting")
	}
	openKey.Set("start")
	child.ClickAt(ui.Point{X: oldLink.Bounds.X + oldLink.Bounds.W/2, Y: oldLink.Bounds.Y + oldLink.Bounds.H/2})
	parent.Frame()
	if len(backend.surfaces) != 2 || !backend.surfaces[1].child().HasText("Introduction") || route.Get() != "intro" || changes != 0 || requests != 1 {
		t.Fatal("external retarget replaced the window, fired a request, or changed the route")
	}
}

func TestNavigationPanelCanceledHoverRetriesOnlyOnNewEntry(t *testing.T) {
	backend := &panelBackend{}
	host := desktop.NewHostWithBackend(backend)
	route := ui.NewSignal("")
	changes := 0
	var keys []string
	veto := true
	props := NavigationMenuProps{Items: panelItems(), Duration: -1,
		OnOpenChange: func(next string, event *NavigationMenuOpenChange) {
			if event.Reason != NavigationMenuTriggerHover {
				t.Fatalf("hover produced reason %q", event.Reason)
			}
			keys = append(keys, next)
			if veto {
				event.Cancel()
			}
		},
	}
	parent := panelParent(t, backend, host, route, &props, &changes, nil)
	panelMove(t, parent, "Getting started")
	parent.Advance(time.Second)
	parent.Frame()
	parent.Advance(time.Second)
	if !slices.Equal(keys, []string{"start"}) || host.IsOpen("nav") || parent.FrameRequested() {
		t.Fatalf("canceling hover repeated the request or opened: keys=%q pending=%v", keys, parent.FrameRequested())
	}
	veto = false
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	panelMove(t, parent, "Getting started")
	parent.Advance(time.Second)
	if !host.IsOpen("nav") || !slices.Equal(keys, []string{"start", "start"}) {
		t.Fatalf("new pointer entry did not submit a fresh request: keys=%q", keys)
	}
	veto = true
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	parent.Advance(time.Second)
	parent.Frame()
	parent.Advance(time.Second)
	if !host.IsOpen("nav") || !slices.Equal(keys, []string{"start", "start", ""}) || parent.FrameRequested() {
		t.Fatalf("canceling hover exit closed or repeated the request: keys=%q pending=%v", keys, parent.FrameRequested())
	}
}

func TestNavigationPanelRapidKeysUseCurrentSiblingWithoutParentFrame(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes := 0
			items := panelItems()
			p := NavigationMenuProps{Duration: -1, Items: append(items[:3:3], NavigationMenuItem{
				Key: "examples", Label: "Examples", Links: []NavItem{{Key: "calendar", Label: "Calendar example"}},
			}, items[3])}
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			parent.SetDirection(direction)
			parent.Key(0, ui.KeyTab)
			forward := ui.KeyRight
			if direction == ui.RightToLeft {
				forward = ui.KeyLeft
			}
			openFirst := func() *ui.Tester {
				t.Helper()
				parent.Key(0, ui.KeyHome)
				parent.Key(0, ui.KeyDown)
				if !h.IsOpen("nav") {
					t.Fatal("starting panel did not open")
				}
				return b.surfaces[len(b.surfaces)-1].child()
			}
			child := openFirst()
			child.Key(0, forward)
			if !child.Focused("Alert Dialog") {
				t.Fatal("first arrow did not enter the next enabled panel before the parent rendered")
			}
			child.Key(0, forward)
			if !child.Focused("Calendar example") {
				t.Fatal("second arrow did not reach the following panel")
			}
			if _, ok := child.AccessByRole(ui.RoleNavigation, "Examples links"); !ok {
				t.Fatal("child navigation retained the previous panel's accessible name")
			}
			child.Key(0, ui.KeyEnter)
			if route.Get() != "calendar" {
				t.Fatalf("Enter activated the wrong child's route: %q", route.Get())
			}
			parent.Frame()
			if h.IsOpen("nav") || !parent.Focused("Examples") || changes != 1 || len(b.surfaces) != 1 {
				t.Fatal("selection did not close the original surface, publish once, and restore the current trigger")
			}

			child = openFirst()
			child.Key(0, forward)
			child.Key(0, ui.KeyEscape)
			parent.Frame()
			if h.IsOpen("nav") || !parent.Focused("Components") || changes != 1 {
				t.Fatal("Escape restored an obsolete trigger or left the panel open")
			}

			child = openFirst()
			child.Key(0, forward)
			child.Key(0, forward)
			child.Key(0, forward)
			parent.Frame()
			if h.IsOpen("nav") || !parent.Focused("Documentation") || route.Get() != "calendar" || changes != 1 {
				t.Fatal("arrow to a standalone link did not close the panel and focus the link")
			}
			parent.Key(0, ui.KeyEnter)
			if route.Get() != "docs" || changes != 2 {
				t.Fatal("the focused standalone link could not be activated")
			}
		})
	}
}

func TestNavigationPanelArbitraryChildContextAndRevisionRefresh(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	external := "alpha"
	revision := ui.NewSignal(uint64(0))
	var parentContext *ui.Context
	p := NavigationMenuProps{RevisionSource: revision.Get, Items: []NavigationMenuItem{{Key: "custom", Label: "Custom", Content: func(_ *ui.Context, choose func(string)) {
		child := ui.Current()
		if child == parentContext {
			t.Fatal("parent Context reused")
		}
		ui.Text(external)
		ui.Button("Choose custom").OnClick(func() {
			choose("made-by-app")
		})
	}}}}
	parent := ui.NewTester(func() {
		c := ui.Current()
		parentContext = c
		theme.Apply()

		e, err := NavigationMenuWith(h, "custom", route, p)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 900, 400)
	parent.Click("Custom")
	child := b.surfaces[0].child()
	if !child.HasText("alpha") {
		t.Fatal("custom content absent")
	}
	external = "beta"
	revision.Update(func(n uint64) uint64 { return n + 1 })
	parent.Frame()
	if !child.HasText("beta") {
		t.Fatal("external content revision did not refresh child")
	}
	child.Click("Choose custom")
	parent.Frame()
	if route.Get() != "made-by-app" || changes != 1 {
		t.Fatal("custom choose did not publish once")
	}
}

func TestNativeNavigationMenuNoLoopUsesLogicalEnds(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			var route *ui.Signal[string] = ui.NewSignal("")
			loop := ui.NewSignal(true)
			p := NavigationMenuProps{NoLoopSource: loop.Get, Items: []NavigationMenuItem{
				{Key: "start", Label: "Getting started", Links: []NavItem{{Key: "intro", Label: "Introduction"}}},
				{Key: "unavailable", Label: "Unavailable", Disabled: true},
				{Key: "docs", Label: "Documentation"},
			}}
			parent := ui.NewTester(func() {
				ui.Column().Direction(direction).Children(func() {
					NativeNavigationMenuWith(route, p)
					ui.Button("After navigation")
				})
			}, 640, 240)
			back, forward := ui.KeyLeft, ui.KeyRight
			if direction == ui.RightToLeft {
				back, forward = forward, back
			}
			parent.Key(0, ui.KeyTab)
			parent.Key(0, back)
			if !parent.Focused("Getting started") {
				t.Fatal("NoLoop wrapped before the first enabled trigger")
			}
			parent.Key(0, forward)
			parent.Key(0, forward)
			if !parent.Focused("Documentation") {
				t.Fatal("NoLoop wrapped past the last enabled trigger or focused a disabled item")
			}
			parent.Key(0, ui.KeyTab)
			if !parent.Focused("After navigation") {
				t.Fatal("the native navigation row no longer uses a single Tab stop")
			}
			parent.Key(ui.Shift, ui.KeyTab)
			loop.Set(false)
			parent.Frame()
			parent.Key(0, forward)
			if !parent.Focused("Getting started") {
				t.Fatal("default native focus wrap did not resume")
			}
			parent.Key(0, ui.KeyDown)
			if err := parent.ChooseMenuItem("Introduction"); err != nil {
				t.Fatal(err)
			}
			if route.Get() != "intro" {
				t.Fatal("keyboard could not activate a system menu entry")
			}
		})
	}
}

func TestNativeNavigationMenuUsesSystemMenus(t *testing.T) {
	route := ui.NewSignal("intro")
	changes := 0
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.SetMenuPresentation(ui.SystemMenus)
		NativeNavigationMenu(route, []NavItem{{Key: "start", Label: "Get started", Children: []NavItem{{Key: "intro", Label: "Introduction"}, {Key: "install", Label: "Install"}}}, {Key: "docs", Label: "Documentation"}}).OnChange(func() {
			changes++
		})
	}, 600, 200)
	parent.Click("Get started")
	if strings.Join(parent.Menu(), ",") != "Introduction,Install" || parent.HasText("Install") {
		t.Fatalf("not a native system menu: menu=%v texts=%v", parent.Menu(), parent.Texts())
	}
	if err := parent.ChooseMenuItem("Install"); err != nil {
		t.Fatal(err)
	}
	if route.Get() != "install" || changes != 1 {
		t.Fatalf("route=%s changes=%d", route.Get(), changes)
	}
	parent.Click("Documentation")
	if route.Get() != "docs" || changes != 2 {
		t.Fatal("direct route did not choose")
	}
}

func TestNativeNavigationMenuVerticalKeepsSystemActivation(t *testing.T) {
	var route *ui.Signal[string] = ui.NewSignal("")
	p := NavigationMenuProps{Items: panelItems(), Vertical: true, NoLoop: true}
	parent := ui.NewTester(func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			NativeNavigationMenuWith(route, p)
			ui.Button("After navigation")
		})
	}, 640, 340)
	first, firstOK := parent.AccessByRole(ui.RoleMenuButton, "Getting started")
	second, secondOK := parent.AccessByRole(ui.RoleMenuButton, "Components")
	if !firstOK || !secondOK || first.Bounds.X != second.Bounds.X || first.Bounds.Y >= second.Bounds.Y {
		t.Fatalf("native menu triggers did not stack: %+v, %+v", first.Bounds, second.Bounds)
	}
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyUp)
	if !parent.Focused("Getting started") {
		t.Fatal("NoLoop did not stop at the first native trigger")
	}
	parent.Key(0, ui.KeyDown)
	if !parent.Focused("Components") {
		t.Fatal("Down opened the first system menu or focused a disabled trigger")
	}
	parent.Key(0, ui.KeyEnter)
	if err := parent.ChooseMenuItem("Tabs"); err != nil {
		t.Fatal(err)
	}
	if route.Get() != "tabs" {
		t.Fatal("Enter did not activate a native menu item")
	}
	parent.Key(0, ui.KeyEnd)
	parent.Key(0, ui.KeyDown)
	if !parent.Focused("Documentation") {
		t.Fatal("NoLoop did not stop at the final native trigger")
	}
	parent.Key(0, ui.KeyTab)
	if !parent.Focused("After navigation") {
		t.Fatal("the vertical native triggers should have one Tab stop")
	}
}

func TestNavigationPanelTabExitUsesRealParentFocusTarget(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	var before, after ui.Element
	p := NavigationMenuProps{Items: panelItems(), OnTab: func(backward bool) {
		if backward {
			before.Focus()
		} else {
			after.Focus()
		}
	}}
	parent := ui.NewTester(func() {
		theme.Apply()

		ui.Column().Children(func() {
			ui.Button("Before").Ref(&before)
			if _, err := NavigationMenuWith(h, "nav", route, p); err != nil {
				t.Fatal(err)
			}
			ui.Button("After").Ref(&after)
		})
	}, 900, 400)
	for _, backward := range []bool{false, true} {
		parent.Click("Getting started")
		parent.Frame()
		child := b.surfaces[len(b.surfaces)-1].child()
		mods := ui.Modifiers(0)
		if backward {
			mods = ui.Shift
		}
		child.Key(mods, ui.KeyTab)
		parent.Frame()
		want := "After"
		if backward {
			want = "Before"
		}
		if h.IsOpen("nav") || !parent.Focused(want) {
			t.Fatalf("Tab exit backward=%v did not focus %s: open=%v parent=%+v child=%+v", backward, want, h.IsOpen("nav"), parent.AccessAll(), child.AccessAll())
		}
	}
}

func TestNavigationPanelMeasuredHeightReducedMotionAndNativeGeometry(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	p.Items[0].Height = 0
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.SetPreferences(ui.Preferences{ReduceMotion: true})
	parent.Click("Getting started")
	parent.Frame()
	surface := b.surfaces[0]
	child := surface.child()
	parent.Frame()
	child.Frame()
	parent.Frame()
	if surface.spec.Height == 180 || surface.spec.Height < 120 {
		t.Fatalf("content height not measured: %+v", surface.spec)
	}
	oldAnchor := surface.spec.Anchor
	panelMove(t, parent, "Components")
	parent.Frame()
	child.Frame()
	if len(b.surfaces) != 1 || surface.spec.Width != 520 || surface.spec.Height != 260 || surface.spec.Anchor.X <= oldAnchor.X {
		t.Fatalf("reduced motion did not apply native geometry immediately: %+v", surface.spec)
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	parent.Frame()
	child.Frame()
	parent.Frame()
	if parent.FrameRequested() || child.FrameRequested() {
		t.Fatal("reduced navigation viewport requested animation frames")
	}
}

func TestNavigationPanelDrawnActiveWithoutPointerOrFocusStillCloses(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	panelMove(t, parent, "Getting started")
	parent.Advance(201 * time.Millisecond)
	parent.Frame()
	child := b.surfaces[0].child()
	// Native Flyouts can inherit active appearance while shown inactive. A
	// drawn-active window is not evidence of keyboard focus in its content.
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	child.MoveTo(ui.Point{X: 890, Y: 470})
	parent.Frame()
	parent.Advance(301 * time.Millisecond)
	if h.IsOpen("nav") {
		t.Fatal("active appearance kept an abandoned pointer panel open")
	}
	parent.Advance(time.Second)
	child.Advance(time.Second)
	parent.Frame()
	if parent.FrameRequested() || child.FrameRequested() {
		t.Fatal("closed hover timer left idle frames")
	}
}

func TestNavigationPanelCustomEditorsKeepTabAndCaretKeys(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	first, second := ui.NewSignal("alpha"), ui.NewSignal("beta")
	p := NavigationMenuProps{Items: []NavigationMenuItem{{Key: "form", Label: "Form", Content: func(_ *ui.Context, choose func(string)) {
		ui.TextInput(first).Label("First name")
		ui.TextInput(second).Label("Last name")
	}}, panelItems()[2]}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("Form")
	parent.Frame()
	child := b.surfaces[0].child()
	child.Key(0, ui.KeyTab)
	if !child.Focused("First name") {
		t.Fatal("Tab did not enter custom editor")
	}
	child.Key(0, ui.KeyRight)
	child.Type("X")
	if !strings.Contains(first.Get(), "X") || !h.IsOpen("nav") {
		t.Fatal("sibling navigation stole editor caret key")
	}
	child.Key(0, ui.KeyTab)
	if !child.Focused("Last name") {
		t.Fatal("custom native Tab traversal was replaced by route-group exit")
	}
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if h.IsOpen("nav") || !parent.Focused("Form") {
		t.Fatal("custom form Escape did not return to trigger")
	}
}

func TestNavigationPanelUpEntersLastLinkAndNoHostDoesNotFakePopup(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyUp)
	child := b.surfaces[0].child()
	if !child.Focused("Installation") {
		t.Fatal("Up did not enter last enabled route")
	}
	var openError error
	p.OnError = func(err error) { openError = err }
	standalone := ui.NewTester(func() {
		theme.Apply()
		_, err := NavigationMenuWith(nil, "standalone", route, p)
		if err != nil {
			openError = err
		}
	}, 900, 300)
	if openError != nil {
		t.Fatal("closed trigger required Host")
	}
	standalone.Click("Getting started")
	if openError == nil || standalone.HasText("Reusable native components.") {
		t.Fatal("missing Host silently drew parent-window content")
	}
}

func TestNavigationPanelPaintsDirectionalContentAndViewportTransition(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%v", reduce), func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes := 0
			p := NavigationMenuProps{Items: []NavigationMenuItem{{Key: "red", Label: "Red panel", Width: 320, Height: 180, Content: func(_ *ui.Context, _ func(string)) {
				ui.Box().Style(style.Width(style.Fill), style.Height(150), style.Background(style.RGB(220, 0, 0)))
			}}, {Key: "blue", Label: "Blue panel", Width: 520, Height: 260, Content: func(_ *ui.Context, _ func(string)) {
				ui.Box().Style(style.Width(style.Fill), style.Height(230), style.Background(style.RGB(0, 0, 220)))
			}}}}
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			if reduce {
				parent.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
			panelMove(t, parent, "Red panel")
			parent.Advance(201 * time.Millisecond)
			parent.Frame()
			surface := b.surfaces[0]
			child := surface.child()
			parent.Frame()
			oldAnchor := surface.spec.Anchor
			panelMove(t, parent, "Blue panel")
			parent.Frame()
			child.Frame()
			if !reduce {
				parent.Advance(75 * time.Millisecond)
				child.Advance(75 * time.Millisecond)
				if surface.spec.Width <= 320 || surface.spec.Width >= 520 || surface.spec.Anchor.X <= oldAnchor.X {
					t.Fatal("native size/position did not interpolate")
				}
				red, blue := 0, 0
				im := child.Image()
				for y := 15; y < 150; y++ {
					for x := 0; x < im.Bounds().Dx(); x++ {
						pixel := im.RGBAAt(x, y)
						if pixel.R > pixel.B+30 {
							red++
						}
						if pixel.B > pixel.R+30 {
							blue++
						}
					}
				}
				if red < 100 || blue < 100 {
					t.Fatalf("content transition did not paint both panels: red=%d blue=%d", red, blue)
				}
			} else if surface.spec.Width != 520 || surface.spec.Height != 260 {
				t.Fatal("reduced geometry did not apply immediately")
			}
			parent.Advance(500 * time.Millisecond)
			child.Advance(500 * time.Millisecond)
			parent.Frame()
			child.Frame()
			if surface.spec.Width != 520 || surface.spec.Height != 260 || parent.FrameRequested() || child.FrameRequested() {
				t.Fatal("viewport transition did not settle")
			}
			blue := child.Image().RGBAAt(30, 30)
			if blue.B < 180 || blue.R > 20 {
				t.Fatalf("destination panel did not settle on its pixels: %v", blue)
			}
		})
	}
}

func TestNavigationPanelDisabledNestedGroupCannotChooseOrReceiveFocus(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: []NavigationMenuItem{{Key: "grouped", Label: "Grouped", Links: []NavItem{{Key: "unavailable", Label: "Unavailable group", Disabled: true, Children: []NavItem{{Key: "forbidden", Label: "Forbidden"}}}, {Key: "okay", Label: "Available"}}}}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("Grouped")
	parent.Frame()
	child := b.surfaces[0].child()
	forbidden, ok := child.AccessByRole(ui.RoleLink, "Forbidden")
	if !ok || !forbidden.Disabled || forbidden.Focusable {
		t.Fatalf("disabled ancestor not propagated: %+v", forbidden)
	}
	if !child.Focused("Available") {
		t.Fatal("keyboard entry tried to focus disabled descendant")
	}
	child.Click("Forbidden")
	parent.Frame()
	if route.Get() != "" || !h.IsOpen("nav") {
		t.Fatal("disabled descendant navigated")
	}
	child.Click("Available")
	parent.Frame()
	if route.Get() != "okay" || changes != 1 {
		t.Fatal("available descendant did not navigate")
	}
}

func TestNavigationPanelCustomTabBoundariesTraverseRealControls(t *testing.T) {
	for _, backward := range []bool{false, true} {
		t.Run(fmt.Sprintf("backward=%v", backward), func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes, calls := 0, 0
			gotBackward := false
			p := NavigationMenuProps{OnTab: func(back bool) { calls++; gotBackward = back }, Items: []NavigationMenuItem{{Key: "custom", Label: "Custom", Content: func(_ *ui.Context, _ func(string)) { ui.Button("First"); ui.Button("Last") }}}}
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			parent.Click("Custom")
			parent.Frame()
			child := b.surfaces[0].child()
			child.Key(0, ui.KeyTab)
			if !child.Focused("First") || calls != 0 {
				t.Fatal("first internal Tab left custom controls")
			}
			if !backward {
				child.Key(0, ui.KeyTab)
				if !child.Focused("Last") || calls != 0 {
					t.Fatal("last internal Tab left custom controls")
				}
			}
			mods := ui.Modifiers(0)
			if backward {
				mods = ui.Shift
			}
			child.Key(mods, ui.KeyTab)
			parent.Frame()
			if h.IsOpen("nav") || calls != 1 || gotBackward != backward || !parent.Focused("Custom") {
				t.Fatalf("custom boundary did not leave once: backward=%v calls=%d reported=%v", backward, calls, gotBackward)
			}
		})
	}
}

func TestNavigationPanelEmptyCustomRegionAndInitialBackwardTabLeave(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty=%v", empty), func(t *testing.T) {
			b := &panelBackend{}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes, calls := 0, 0
			p := NavigationMenuProps{OnTab: func(bool) { calls++ }, Items: []NavigationMenuItem{{Key: "custom", Label: "Custom", Content: func(_ *ui.Context, _ func(string)) {
				if !empty {
					ui.Button("Real content action")
				}
			}}}}
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			parent.Click("Custom")
			parent.Frame()
			child := b.surfaces[0].child()
			child.Key(ui.Shift, ui.KeyTab)
			parent.Frame()
			if h.IsOpen("nav") || calls != 1 {
				t.Fatal("initial backward Tab did not leave real panel region")
			}
		})
	}
}

func TestNavigationPanelCustomControlMayConsumeTab(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes, tabs := 0, 0
	p := NavigationMenuProps{Items: []NavigationMenuItem{{Key: "custom", Label: "Custom", Content: func(_ *ui.Context, _ func(string)) {
		ui.Box().Style(style.Width(100), style.Height(40)).Role(ui.RoleTextField).Label("Code editor").Focusable().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyTab {
				tabs++
				return true
			}
			return false
		})
	}}}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("Custom")
	parent.Frame()
	child := b.surfaces[0].child()
	child.Key(0, ui.KeyTab)
	child.Key(0, ui.KeyTab)
	parent.Frame()
	if tabs != 1 || !h.IsOpen("nav") || !child.Focused("Code editor") {
		t.Fatal("navigation overrode a custom editor's native Tab handler")
	}
}

func TestNavigationPanelMissingHostDoesNotSpinWhileTriggerRemainsHovered(t *testing.T) {
	route := ui.NewSignal("")
	errors := 0
	p := NavigationMenuProps{Items: panelItems(), OnError: func(error) { errors++ }}
	parent := ui.NewTester(func() {
		theme.Apply()
		if _, err := NavigationMenuWith(nil, "absent", route, p); err != nil {
			errors++
		}
	}, 900, 300)
	panelMove(t, parent, "Getting started")
	parent.Advance(201 * time.Millisecond)
	parent.Frame()
	parent.Advance(2 * time.Second)
	if errors != 1 || parent.FrameRequested() {
		t.Fatalf("missing Host retried while idle: errors=%d pending=%v", errors, parent.FrameRequested())
	}
}

func TestNavigationPanelCustomChooseIgnoresDuplicateAndInactiveCallbacks(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes, calls := 0, 0
	var firstChoose func(string)
	p := NavigationMenuProps{OnSelect: func(string) { calls++ }, Items: []NavigationMenuItem{{Key: "first", Label: "First panel", Content: func(_ *ui.Context, choose func(string)) { firstChoose = choose; ui.Text("First custom") }}, panelItems()[2]}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("First panel")
	parent.Frame()
	child := b.surfaces[0].child()
	panelMove(t, parent, "Components")
	parent.Frame()
	firstChoose("stale")
	parent.Frame()
	if route.Get() != "" || calls != 0 {
		t.Fatal("inactive custom callback navigated")
	}
	panelMove(t, parent, "First panel")
	parent.Frame()
	child.Frame()
	firstChoose("one")
	firstChoose("two")
	parent.Frame()
	if route.Get() != "one" || calls != 1 || changes != 1 {
		t.Fatalf("duplicate custom callback navigated again: route=%s calls=%d changes=%d", route.Get(), calls, changes)
	}
}

func TestNavigationPanelRapidRetargetKeepsCurrentPaintPosition(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Duration: 600 * time.Millisecond, Items: []NavigationMenuItem{{Key: "first", Label: "First panel", Width: 400, Height: 200, Content: func(_ *ui.Context, _ func(string)) {
		ui.Box().Style(style.Width(style.Fill), style.Height(176), style.Background(style.RGB(220, 0, 0)))
	}}, {Key: "second", Label: "Second panel", Width: 400, Height: 200, Content: func(_ *ui.Context, _ func(string)) {
		ui.Box().Style(style.Width(style.Fill), style.Height(176), style.Background(style.RGB(0, 220, 0)))
	}}, {Key: "third", Label: "Third panel", Width: 400, Height: 200, Content: func(_ *ui.Context, _ func(string)) {
		ui.Box().Style(style.Width(style.Fill), style.Height(176), style.Background(style.RGB(0, 0, 220)))
	}}}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	panelMove(t, parent, "First panel")
	parent.Advance(201 * time.Millisecond)
	parent.Frame()
	child := b.surfaces[0].child()
	parent.Frame()
	panelMove(t, parent, "Second panel")
	parent.Frame()
	child.Frame()
	parent.Advance(100 * time.Millisecond)
	child.Advance(100 * time.Millisecond)
	child.Frame()
	before := append([]byte(nil), child.Image().Pix...)
	panelMove(t, parent, "Third panel")
	parent.Frame()
	child.Frame()
	after := child.Image()
	// Tester.Frame advances the native animation clock. The next frame can
	// move, but retargeting must keep the color change within one motion step.
	total, channels := 0, 0
	for y := 20; y < 160; y++ {
		for x := 20; x < 380; x++ {
			at := after.PixOffset(x, y)
			for channel := range 3 {
				delta := int(after.Pix[at+channel]) - int(before[at+channel])
				total += max(delta, -delta)
				channels++
			}
		}
	}
	if mean := float64(total) / float64(channels); mean > 45 {
		t.Fatalf("retarget jumped the painted content by %.1f color levels per channel", mean)
	}
	parent.Advance(time.Second)
	child.Advance(time.Second)
	parent.Frame()
	child.Frame()
	center := child.Image().RGBAAt(200, 100)
	if center.B < 205 || center.G > 18 || center.R > 18 {
		t.Fatalf("retarget did not settle on the final panel: color=%v", center)
	}
	if len(b.surfaces) != 1 || parent.FrameRequested() || child.FrameRequested() {
		t.Fatal("rapid content retarget recreated or failed to settle")
	}
}

func TestNavigationPanelConfirmedKeyboardFocusDoesNotKeepAbandonedWindowOpen(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	surface := b.surfaces[0]
	child := surface.child()
	parent.Frame()
	if !child.Focused("Introduction") {
		t.Fatal("child keyboard entry never completed")
	}
	surface.focused = false
	child.SetFocused(false)
	child.MoveTo(ui.Point{X: 890, Y: 470})
	parent.Click("After navigation")
	parent.Frame()
	parent.Advance(301 * time.Millisecond)
	if h.IsOpen("nav") || !parent.Focused("After navigation") {
		t.Fatal("completed app-active handoff kept abandoned panel or stole new parent focus")
	}
}

func TestNavigationPanelKeyboardPendingBridgesOnlyUntilActualFocusOrAppDeactivation(t *testing.T) {
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprintf("completed=%v", completed), func(t *testing.T) {
			b := &panelBackend{holdFocus: true}
			h := desktop.NewHostWithBackend(b)
			route := ui.NewSignal("")
			changes := 0
			p := NavigationMenuProps{Items: panelItems()}
			parent := panelParent(t, b, h, route, &p, &changes, nil)
			parent.Key(0, ui.KeyTab)
			parent.Key(0, ui.KeyDown)
			surface := b.surfaces[0]
			child := surface.child()
			child.SetFocused(false)
			parent.SetFocused(false)
			parent.SetWindowActive(false)
			parent.MoveTo(ui.Point{X: 890, Y: 470})
			child.MoveTo(ui.Point{X: 890, Y: 470})
			parent.Frame()
			parent.Advance(time.Second)
			if !h.IsOpen("nav") || parent.FrameRequested() {
				t.Fatal("known app-active pending handoff closed or spun")
			}
			if completed {
				surface.focused = true
				child.SetFocused(true)
				child.Frame()
				parent.Frame()
				surface.focused = false
				child.SetFocused(false)
				parent.Frame()
				if h.IsOpen("nav") {
					t.Fatal("confirmed handoff continued bridging real focus loss")
				}
			}
			if !completed {
				b.applicationInactive = true
				h.Refresh("nav")
				parent.Frame()
				if h.IsOpen("nav") {
					t.Fatal("application deactivation kept pending keyboard handoff")
				}
			}
		})
	}
}

func TestNavigationPanelDoesNotMountUnvisitedAutofocusContent(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes, mounted := 0, 0
	text := ui.NewSignal("one")
	p := NavigationMenuProps{Items: []NavigationMenuItem{{Key: "form", Label: "Form", Content: func(_ *ui.Context, _ func(string)) {
		ui.TextInput(text).Label("Existing editor")
	}}, panelItems()[2]}}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("Form")
	parent.Frame()
	child := b.surfaces[0].child()
	child.Key(0, ui.KeyTab)
	p.Items = append(p.Items, NavigationMenuItem{Key: "later", Label: "Later", Content: func(_ *ui.Context, _ func(string)) { mounted++; ui.Button("New autofocus").AutoFocus() }})
	parent.Frame()
	child.Frame()
	if mounted != 0 || !child.Focused("Existing editor") {
		t.Fatal("unvisited inactive content ran autofocus")
	}
	child.Type("X")
	if !strings.Contains(text.Get(), "X") {
		t.Fatal("inserting inactive content stole editor input")
	}
}

func TestNavigationPanelKeyboardSiblingWinsOverStationaryPointer(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	route := ui.NewSignal("")
	changes := 0
	p := NavigationMenuProps{Items: panelItems()}
	parent := panelParent(t, b, h, route, &p, &changes, nil)
	parent.Click("Getting started")
	parent.Frame()
	child := b.surfaces[0].child()
	child.Key(0, ui.KeyRight)
	parent.Frame()
	child.Frame()
	if _, ok := child.AccessByRole(ui.RoleLink, "Alert Dialog"); !ok {
		t.Fatal("stationary pointer over old trigger reversed keyboard sibling switch")
	}
	child.Key(0, ui.KeyRight)
	parent.Frame()
	if h.IsOpen("nav") || !parent.Focused("Documentation") {
		t.Fatal("stationary pointer reopened old panel while moving to direct route")
	}
	parent.MoveTo(ui.Point{X: 850, Y: 450})
	panelMove(t, parent, "Getting started")
	parent.Advance(201 * time.Millisecond)
	parent.Frame()
	if !h.IsOpen("nav") {
		t.Fatal("real pointer motion did not resume hover intent")
	}
}

func TestNavigationPanelLinkUsesCurrentParentRouterAndResolver(t *testing.T) {
	b := &panelBackend{}
	h := desktop.NewHostWithBackend(b)
	router := ui.NewRouter("/guide/index")
	router.Transition = ui.PageNone
	var selected *ui.Signal[string] = ui.NewSignal("")
	var callbacks []string
	destination := "old"
	onSelect := func(key string) { callbacks = append(callbacks, "old:"+key) }
	disabled := ui.NewSignal(false)
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		ui.Column().Disabled(disabled).Children(func() {
			_, err := NavigationMenuWith(h, "route-menu", selected, NavigationMenuProps{
				Items: panelItems(), Router: router, DisabledSource: disabled.Get, OnSelect: func(key string) { onSelect(key) },
				URL: func(key string) string {
					if key == "docs" {
						return "https://example.com/manual"
					}
					return destination
				},
			})
			if err != nil {
				t.Fatal(err)
			}
		})
		router.View(func(route *ui.Route) { ui.Text(route.Path()) })
	}, 900, 480, ui.TesterOptions{ReduceMotion: true})

	routeClick(t, parent, "Getting started")
	if len(b.surfaces) != 1 {
		t.Fatalf("opening navigation created %d surfaces", len(b.surfaces))
	}
	surface := b.surfaces[0]
	child := surface.child()
	if !child.Focused("Introduction") {
		t.Fatal("opening the panel did not focus its first native link")
	}
	child.Key(0, ui.KeySpace)
	if selected.Get() != "" || len(callbacks) != 0 {
		t.Fatal("Space activated a link")
	}
	destination = "setup"
	onSelect = func(key string) { callbacks = append(callbacks, "new:"+key) }
	parent.Frame()
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if router.Path() != "/guide/setup" || selected.Get() != "intro" || fmt.Sprint(callbacks) != "[new:intro]" || len(parent.OpenedURLs()) != 0 || len(child.OpenedURLs()) != 0 {
		t.Fatalf("child route = %q selected=%q callbacks=%v parent URLs=%v child URLs=%v", router.Path(), selected.Get(), callbacks, parent.OpenedURLs(), child.OpenedURLs())
	}

	routeClick(t, parent, "Documentation")
	if selected.Get() != "docs" || len(callbacks) != 2 || fmt.Sprint(parent.OpenedURLs()) != "[https://example.com/manual]" {
		t.Fatalf("direct link did not open through the parent: selected=%q callbacks=%v URLs=%v", selected.Get(), callbacks, parent.OpenedURLs())
	}

	routeClick(t, parent, "Getting started")
	surface = b.surfaces[len(b.surfaces)-1]
	child = surface.child()
	disabled.Set(true)
	parent.Frame()
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if surface.closes == 0 || router.Path() != "/guide/setup" || selected.Get() != "docs" || len(callbacks) != 2 {
		t.Fatalf("a disabled owner's panel kept accepting input: closes=%d route=%q selection=%q callbacks=%v", surface.closes, router.Path(), selected.Get(), callbacks)
	}
}
