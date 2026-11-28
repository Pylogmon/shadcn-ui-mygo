package desktop

import (
	"math"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestPopupPlacementResolvesLogicalSidesAndAlignment(t *testing.T) {
	for _, tc := range []struct {
		name             string
		placement        mygo.Placement
		side             PopupSide
		align            PopupAlign
		wantLTR, wantRTL mygo.Placement
	}{
		{"top start", mygo.PlacementBottom, PopupTop, PopupAlignStart, mygo.PlacementTopStart, mygo.PlacementTopEnd},
		{"bottom end", mygo.PlacementBottom, "", PopupAlignEnd, mygo.PlacementBottomEnd, mygo.PlacementBottomStart},
		{"center", mygo.PlacementTopEnd, "", PopupAlignCenter, mygo.PlacementTop, mygo.PlacementTop},
		{"physical right", mygo.PlacementBottom, PopupRight, PopupAlignStart, mygo.PlacementRightStart, mygo.PlacementRightStart},
		{"physical left", mygo.PlacementBottom, PopupLeft, PopupAlignEnd, mygo.PlacementLeftEnd, mygo.PlacementLeftEnd},
		{"inline start", mygo.PlacementBottom, PopupInlineStart, PopupAlignEnd, mygo.PlacementLeftEnd, mygo.PlacementRightEnd},
		{"inline end", mygo.PlacementBottom, PopupInlineEnd, PopupAlignStart, mygo.PlacementRightStart, mygo.PlacementLeftStart},
		{"physical placement", mygo.PlacementBottomStart, "", "", mygo.PlacementBottomStart, mygo.PlacementBottomStart},
		{"physical alignment retained", mygo.PlacementBottomEnd, PopupTop, "", mygo.PlacementTopEnd, mygo.PlacementTopEnd},
	} {
		t.Run(tc.name, func(t *testing.T) {
			left, err := resolvePopupPlacement(tc.placement, tc.side, tc.align, ui.LeftToRight)
			if err != nil || left != tc.wantLTR {
				t.Fatalf("LTR placement = %q, %v, want %q", left, err, tc.wantLTR)
			}
			right, err := resolvePopupPlacement(tc.placement, tc.side, tc.align, ui.RightToLeft)
			if err != nil || right != tc.wantRTL {
				t.Fatalf("RTL placement = %q, %v, want %q", right, err, tc.wantRTL)
			}
		})
	}
	for _, p := range []PopoverProps{{Placement: "top-"}, {Side: "unknown"}, {Align: "unknown"}, {AlignOffset: float32(math.NaN())}, {AlignOffset: float32(math.Inf(1))}} {
		if _, err := normalize(p, ui.Rect{W: 80, H: 24}, 6, ui.LeftToRight, 1); err == nil {
			t.Fatalf("invalid popup placement options accepted: %+v", p)
		}
	}
}

func TestPopupLogicalPlacementUpdatesThroughPublicComponents(t *testing.T) {
	for _, tc := range []struct {
		name               string
		systemPopover      bool
		wantLTR, wantRTL   mygo.Placement
		shiftLTR, shiftRTL ui.Point
		render             func(*ui.Context, *Host, ui.Element, *bool, float32, func(*ui.Context)) error
	}{
		{"popover", false, mygo.PlacementBottomStart, mygo.PlacementBottomEnd, ui.Point{X: 12}, ui.Point{X: -12}, placementPopover(false)},
		{"native popover", true, mygo.PlacementBottomStart, mygo.PlacementBottomEnd, ui.Point{X: 12}, ui.Point{X: -12}, placementPopover(true)},
		{"hover card", false, mygo.PlacementRightEnd, mygo.PlacementLeftEnd, ui.Point{Y: -12}, ui.Point{Y: -12}, placementHoverCard(false)},
		{"native hover card", false, mygo.PlacementRightEnd, mygo.PlacementLeftEnd, ui.Point{Y: -12}, ui.Point{Y: -12}, placementHoverCard(true)},
		{"tooltip", false, mygo.PlacementTopEnd, mygo.PlacementTopStart, ui.Point{X: -12}, ui.Point{X: 12}, placementTooltip(false)},
		{"native tooltip", false, mygo.PlacementTopEnd, mygo.PlacementTopStart, ui.Point{X: -12}, ui.Point{X: 12}, placementTooltip(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			open := true
			direction := ui.LeftToRight
			var offset float32
			parent := ui.NewTester(func(c *ui.Context) {
				c.SetZoom(1.5)
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Direction(direction).Children(func() {
					anchor := ui.Button(c, "Trigger")
					if err := tc.render(c, h, anchor, &open, offset, func(child *ui.Context) {
						ui.Text(child, child.Direction().String())
					}); err != nil {
						t.Fatal(err)
					}
				})
			}, 480, 240)
			parent.Key(0, ui.KeyTab)
			if len(b.surfaces) != 1 {
				t.Fatalf("initial surfaces = %d, want 1", len(b.surfaces))
			}
			if spec := b.surfaces[0].spec; spec.Placement != tc.wantLTR || spec.SystemPopover != tc.systemPopover {
				t.Fatalf("unexpected initial placement or system style: %+v", spec)
			}
			checkShift := func(surface *fakeSurface, shift ui.Point) {
				t.Helper()
				bounds, _ := parent.AccessByRole(ui.RoleButton, "Trigger")
				want := bounds.Bounds
				want.X, want.Y = want.X+shift.X, want.Y+shift.Y
				if surface.spec.Anchor != want {
					t.Fatalf("native anchor = %+v, want %+v", surface.spec.Anchor, want)
				}
			}
			offset = 8
			parent.Frame()
			if len(b.surfaces) != 1 || b.surfaces[0].moves != 1 {
				t.Fatal("changing only the offset must move the existing window once")
			}
			checkShift(b.surfaces[0], tc.shiftLTR)
			direction = ui.RightToLeft
			parent.Frame()
			if len(b.surfaces) != 2 || b.surfaces[0].closes != 1 {
				t.Fatalf("placement change did not replace one surface exactly once: surfaces=%d", len(b.surfaces))
			}
			if got := b.surfaces[1].spec.Placement; got != tc.wantRTL {
				t.Fatalf("updated placement = %q, want %q", got, tc.wantRTL)
			}
			b.surfaces[0].dismiss()
			current := b.surfaces[1]
			checkShift(current, tc.shiftRTL)
			child := ui.NewTester(current.view, current.spec.Width, current.spec.Height)
			if !h.IsOpen("placement") || !child.HasText("rtl") {
				t.Fatal("new popup lost its content direction or accepted a late native close")
			}
			parent.Frame()
			if len(b.surfaces) != 2 {
				t.Fatal("stable direction reopened the popup")
			}
		})
	}
}

func placementPopover(native bool) func(*ui.Context, *Host, ui.Element, *bool, float32, func(*ui.Context)) error {
	render := Popover
	if native {
		render = NativePopover
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, open *bool, offset float32, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, open, PopoverProps{Align: PopupAlignStart, AlignOffset: offset}, content)
	}
}

func placementHoverCard(native bool) func(*ui.Context, *Host, ui.Element, *bool, float32, func(*ui.Context)) error {
	render := HoverCard
	if native {
		render = NativeHoverCard
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, _ *bool, offset float32, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, HoverCardProps{Side: PopupInlineEnd, Align: PopupAlignEnd, AlignOffset: offset}, content)
	}
}

func placementTooltip(native bool) func(*ui.Context, *Host, ui.Element, *bool, float32, func(*ui.Context)) error {
	render := TooltipWith
	if native {
		render = NativeTooltipWith
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, _ *bool, offset float32, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, TooltipProps{Align: PopupAlignEnd, AlignOffset: offset, Description: "Hint"}, content)
	}
}
