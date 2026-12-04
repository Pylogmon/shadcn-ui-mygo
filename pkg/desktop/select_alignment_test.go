package desktop

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/layouttest"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

type alignedSelectBackend struct {
	surface      *alignedSelectSurface
	parent, work ui.Rect
	ignoreOrigin bool
}

type alignedSelectSurface struct {
	*fakeSurface
	backend *alignedSelectBackend
	content ui.Rect
	origins int
}

func (b *alignedSelectBackend) Open(spec Spec, view func(*ui.Context), closed func()) (Surface, error) {
	s := &alignedSelectSurface{fakeSurface: &fakeSurface{spec: spec, view: view, dismiss: closed}, backend: b}
	s.content.W, s.content.H = float32(spec.Width), float32(spec.Height)
	s.placeBesideAnchor()
	b.surface = s
	return s, nil
}

func (*alignedSelectBackend) InvalidateParent() {}

func (s *alignedSelectSurface) Geometry() (ui.Rect, ui.Rect, bool) {
	anchor := s.spec.Anchor
	// Mirror the native parent's DIP origin and nativeRect's integer anchor.
	anchor = ui.Rect{X: float32(nativeRect(anchor).X) + s.backend.parent.X, Y: float32(nativeRect(anchor).Y) + s.backend.parent.Y, W: anchor.W, H: anchor.H}
	return anchor, s.content, true
}

func (s *alignedSelectSurface) WorkArea() (ui.Rect, bool) {
	return s.backend.work, s.backend.work.W > 0
}

func (s *alignedSelectSurface) SetContentOrigin(x, y int) {
	if !s.backend.ignoreOrigin {
		s.content.X, s.content.Y = float32(x), float32(y)
	}
	s.origins++
}

func TestSelectAlignedPlacementBoundsOriginAndDoesNotRepeatRejectedMoves(t *testing.T) {
	backend := &alignedSelectBackend{ignoreOrigin: true}
	opened, _ := backend.Open(Spec{Anchor: ui.Rect{X: 200, Y: 130, W: 50, H: 30}, Width: 150, Height: 120}, nil, nil)
	e := &entry{surface: opened, generation: 1}
	a := selectAlignment{valueOffset: ui.Point{X: 10, Y: 15}, hasValue: true}
	layout := control.SelectListGeometry{
		Value: ui.Rect{X: 8, Y: 35, W: 120, H: 20}, Row: ui.Rect{Y: 29, H: 32}, Viewport: ui.Rect{H: 120}, ScrollY: 30, MaxScrollY: 100,
	}
	if y := a.position(e, layout, 1, false); y != 30 || backend.surface.origins != 0 {
		t.Fatal("unknown work area modified ordinary placement")
	}
	backend.work = ui.Rect{W: 300, H: 200}
	if y := a.position(e, layout, 1, false); y != 5 || a.attempt.x != 145 || a.attempt.y != 75 {
		t.Fatalf("screen-edge placement did not bound the window and reveal the item: scroll=%v attempt=%+v", y, a.attempt)
	}
	layout.ScrollY = 5
	if y := a.position(e, layout, 1, false); y != 5 || backend.surface.origins != 1 {
		t.Fatal("an unchanged compositor rejection repeatedly moved the window")
	}
}

func (s *alignedSelectSurface) SetAnchor(r ui.Rect) {
	s.fakeSurface.SetAnchor(r)
	s.placeBesideAnchor()
}

func (s *alignedSelectSurface) SetSize(width, height int) {
	s.spec.Width, s.spec.Height = width, height
	s.content.W, s.content.H = float32(width), float32(height)
	s.placeBesideAnchor()
}

func (s *alignedSelectSurface) placeBesideAnchor() {
	anchor, _, _ := s.Geometry()
	s.content.X, s.content.Y = anchor.X, anchor.Y+anchor.H+4
}

func TestSelectWithAlignsActualValueAcrossZoomedWindows(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		direction ui.Direction
	}{{"LTR", ui.LeftToRight}, {"RTL", ui.RightToLeft}} {
		t.Run(scenario.name, func(t *testing.T) { testSelectAlignmentAcrossWindows(t, scenario.direction) })
	}
}

func TestSelectWithTouchOpensBesideTriggerAndKeepsNativeScroll(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		hasOrigin bool
	}{{"captured mouse available", true}, {"completed click fallback", false}} {
		t.Run(scenario.name, func(t *testing.T) { testSelectWithTouchOpening(t, scenario.hasOrigin) })
	}
}

func testSelectWithTouchOpening(t *testing.T, hasOrigin bool) {
	t.Helper()
	backend := &selectDragBackend{
		alignedSelectBackend: alignedSelectBackend{work: ui.Rect{W: 650, H: 420}},
		loseOrigin:           !hasOrigin,
	}
	host := NewHostWithBackend(backend)
	state := control.SelectState{Value: control.SelectSelection{Value: "0", Valid: true}}
	var options []control.Option
	for i := range 12 {
		options = append(options, control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)})
	}
	var firstOption layouttest.BoundsProbe
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		host.BeginFrame()
		defer host.EndFrame()
		ui.Column(c).Padding(90, 110).Children(func() {
			trigger, err := SelectWith(c, host, "touch", &state, SelectWithProps{
				AlignItemWithTrigger: true, Popup: PopoverProps{Width: 200, Height: 135, MaxHeight: 135},
			}, func(*ui.Context) SelectViewProps {
				return SelectViewProps{
					Root: control.SelectRootProps{Options: options}, Trigger: control.SelectTriggerProps{Label: "Touch choice"},
					ItemContent: func(c *ui.Context, option control.Option) {
						label := ui.Text(c, option.Label).SingleLine().MinWidth(0)
						if option.Value == "0" {
							firstOption.Bind(c, label)
						}
					},
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			trigger.Width(153)
		})
	}, 480, 330)
	trigger := comboFlowAccess(t, parent, ui.RoleComboBox, "Touch choice").Bounds
	x, y := trigger.X+23, trigger.Y+trigger.H/2
	parent.FingerDown(x, y)
	if state.Open {
		t.Fatal("touch must wait for a completed tap")
	}
	parent.FingerUp(x, y)
	if !state.Open || backend.surface == nil || backend.surface.spec.ShowInactive {
		t.Fatalf("touch tap did not open a normal flyout: open=%t surface=%v", state.Open, backend.surface)
	}
	touchSurface := backend.surface
	child := ui.NewTester(touchSurface.view, 200, 135)
	anchor, content, _ := touchSurface.Geometry()
	if touchSurface.origins != 0 || content.Y < anchor.Y+anchor.H {
		t.Fatalf("touch flyout used item alignment: anchor=%+v content=%+v origin updates=%d", anchor, content, touchSurface.origins)
	}
	list := comboFlowAccess(t, child, ui.RoleListBox, "Touch choice").Bounds
	firstY := func() float32 {
		return firstOption.Bounds().Y
	}
	initialY := firstY()
	child.Move(list.X+list.W/2, list.Y+list.H-3)
	child.Advance(180 * time.Millisecond)
	if firstY() != initialY {
		t.Fatalf("hover scrolled a touch-opened list: first option Y %v -> %v", initialY, firstY())
	}
	swipeX, swipeY := list.X+list.W/2, list.Y+list.H/2
	child.FingerDown(swipeX, swipeY)
	child.FingerMove(swipeX, swipeY-20)
	child.FingerMove(swipeX, swipeY-60)
	child.FingerUp(swipeX, swipeY-60)
	if firstY() >= initialY {
		t.Fatal("native scrolling did not move the touch list")
	}

	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if state.Open {
		t.Fatal("Escape did not close the touch opening")
	}
	parent.Key(0, ui.KeyEnter)
	if !state.Open || backend.surface == touchSurface {
		t.Fatal("the keyboard did not open a new flyout")
	}
	ui.NewTester(backend.surface.view, 200, 135)
	if backend.surface.origins == 0 {
		t.Fatal("the earlier touch opening disabled alignment for the next keyboard opening")
	}
}

func testSelectAlignmentAcrossWindows(t *testing.T, direction ui.Direction) {
	t.Helper()
	backend := &alignedSelectBackend{parent: ui.Rect{X: -320, Y: -60}, work: ui.Rect{X: -600, Y: -200, W: 1000, H: 720}}
	host := NewHostWithBackend(backend)
	state := control.SelectState{Open: true, Value: control.SelectSelection{Value: "23", Valid: true}}
	options := make([]control.Option, 40)
	for i := range options {
		options[i] = control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)}
	}
	var triggerText, optionText ui.Rect
	var firstOption layouttest.BoundsProbe
	measuredOption := "23"
	width := 224
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		c.SetZoom(1.25)
		ui.Column(c).Direction(direction).Padding(90, 80).Children(func() {
			trigger, err := SelectWith(c, host, "aligned", &state, SelectWithProps{
				AlignItemWithTrigger: true, Popup: PopoverProps{Width: width, Height: 160, MaxHeight: 160},
			}, func(*ui.Context) SelectViewProps {
				return SelectViewProps{
					Root:    control.SelectRootProps{Options: options},
					Trigger: control.SelectTriggerProps{Label: "Align choice"},
					ValueContent: func(c *ui.Context, _ control.SelectValueView) {
						ui.Text(c, "Option 23").DrawOver(func(_ *ui.Painter, rect ui.Rect) { triggerText = nativeAnchorDIPs(rect, 1.25) })
					},
					ItemContent: func(c *ui.Context, option control.Option) {
						label := ui.Text(c, option.Label)
						if option.Value == "0" {
							firstOption.Bind(c, label)
						}
						if option.Value == measuredOption {
							label.DrawOver(func(_ *ui.Painter, rect ui.Rect) { optionText = rect })
						}
					},
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			trigger.Width(160)
		})
	}, 450, 320)
	surface := backend.surface
	child := ui.NewTester(surface.view, 224, 160)
	horizontalError := func() float32 {
		rtl := direction == ui.RightToLeft
		return surface.content.X + inlineStart(optionText, rtl) - backend.parent.X - inlineStart(triggerText, rtl)
	}
	assertAligned := func() {
		t.Helper()
		dx := horizontalError()
		dy := surface.content.Y + optionText.Y + optionText.H/2 - backend.parent.Y - triggerText.Y - triggerText.H/2
		if optionText.H <= 0 || math.Abs(float64(dx)) > 1 || math.Abs(float64(dy)) > 1 {
			t.Fatalf("observed item and trigger values did not align: dx=%.2f dy=%.2f popup=%+v option=%+v trigger=%+v", dx, dy, surface.content, optionText, triggerText)
		}
	}
	assertAligned()
	if !comboFlowAccess(t, child, ui.RoleOption, "Option 23").Focused || surface.origins != 1 {
		t.Fatalf("opening did not keep selected focus or issued redundant moves: moves=%d", surface.origins)
	}
	backend.parent.X += 54
	backend.parent.Y += 32
	surface.placeBesideAnchor() // MyGo repositions by its original anchor on parent moves.
	parent.Frame()
	child.Frame()
	assertAligned()
	if backend.surface != surface || surface.origins != 2 {
		t.Fatal("parent movement replaced the flyout or reissued settled moves")
	}
	oldY := surface.content.Y
	width = 280
	parent.Frame()
	child.SetSize(width, 160)
	if dx := horizontalError(); math.Abs(float64(dx)) > 1 || surface.content.Y != oldY || backend.surface != surface {
		t.Fatalf("content reflow lost horizontal alignment or moved the vertical origin: dx=%.2f origin=%+v", dx, surface.content)
	}
	beforeScroll := surface.origins
	first := firstOption.Bounds().Y
	// Scroll from the list padding to isolate scrolling from row hover.
	scrollX := comboFlowAccess(t, child, ui.RoleListBox, "Align choice").Bounds.X + 2
	child.Scroll(scrollX, 80, 0, -160)
	after := firstOption.Bounds().Y
	child.Frame()
	if after == first || firstOption.Bounds().Y != after || surface.origins != beforeScroll {
		t.Fatalf("manual scroll was reclaimed: before=%v after=%v moves=%d", first, after, surface.origins)
	}
	if direction == ui.LeftToRight {
		direction = ui.RightToLeft
	} else {
		direction = ui.LeftToRight
	}
	parent.Frame()
	child.Frame()
	if surface.content.Y != oldY || firstOption.Bounds().Y != after || backend.surface != surface {
		t.Fatalf("direction change did not preserve manual scroll and vertical origin: origin=%+v oldY=%v", surface.content, oldY)
	}
	child.Scroll(scrollX, 80, 0, 160)
	if dx := horizontalError(); math.Abs(float64(dx)) > 1 {
		t.Fatalf("the opening option and trigger start did not align after the direction change: dx=%.2f", dx)
	}
	measuredOption = "24"
	optionText = ui.Rect{}
	options = slices.Delete(options, 23, 24)
	parent.Frame()
	child.Frame()
	if dx := horizontalError(); optionText.H <= 0 || math.Abs(float64(dx)) > 1 || surface.content.Y != oldY || !comboFlowAccess(t, child, ui.RoleOption, "Option 24").Focused {
		t.Fatalf("removing the opening row did not align its replacement: dx=%.2f origin=%+v", dx, surface.content)
	}
}

func TestSelectWithAlignmentKeepsLogicalFallbackWithoutWorkArea(t *testing.T) {
	backend := &alignedSelectBackend{}
	host := NewHostWithBackend(backend)
	state := control.SelectState{Open: true}
	direction := ui.LeftToRight
	parent := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Direction(direction).Children(func() {
			_, err := SelectWith(c, host, "fallback", &state, SelectWithProps{AlignItemWithTrigger: true}, func(*ui.Context) SelectViewProps {
				return SelectViewProps{Root: control.SelectRootProps{Options: []control.Option{{Value: "One"}}}, Trigger: control.SelectTriggerProps{Label: "Choose"}}
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 450, 320)
	first := backend.surface
	ui.NewTester(first.view, first.spec.Width, first.spec.Height)
	if first.spec.Placement != mygo.PlacementBottomStart || first.origins != 0 {
		t.Fatal("unavailable geometry changed initial native placement")
	}
	direction = ui.RightToLeft
	parent.Frame()
	if current := backend.surface; current == first || current.spec.Placement != mygo.PlacementBottomEnd || !state.Open {
		t.Fatal("unavailable geometry did not follow the native RTL fallback")
	}
}
