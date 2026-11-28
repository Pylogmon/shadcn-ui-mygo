package desktop

import (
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
	for _, p := range []PopoverProps{{Placement: "top-"}, {Side: "unknown"}, {Align: "unknown"}} {
		if _, err := normalize(p, ui.Rect{W: 80, H: 24}, 6, ui.LeftToRight); err == nil {
			t.Fatalf("invalid popup placement options accepted: %+v", p)
		}
	}
}

func TestPopupLogicalPlacementUpdatesThroughPublicComponents(t *testing.T) {
	for _, tc := range []struct {
		name             string
		systemPopover    bool
		wantLTR, wantRTL mygo.Placement
		render           func(*ui.Context, *Host, ui.Element, *bool, func(*ui.Context)) error
	}{
		{"popover", false, mygo.PlacementBottomStart, mygo.PlacementBottomEnd, placementPopover(false)},
		{"native popover", true, mygo.PlacementBottomStart, mygo.PlacementBottomEnd, placementPopover(true)},
		{"hover card", false, mygo.PlacementRightEnd, mygo.PlacementLeftEnd, placementHoverCard(false)},
		{"native hover card", false, mygo.PlacementRightEnd, mygo.PlacementLeftEnd, placementHoverCard(true)},
		{"tooltip", false, mygo.PlacementTopEnd, mygo.PlacementTopStart, placementTooltip(false)},
		{"native tooltip", false, mygo.PlacementTopEnd, mygo.PlacementTopStart, placementTooltip(true)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			open := true
			direction := ui.LeftToRight
			parent := ui.NewTester(func(c *ui.Context) {
				h.BeginFrame()
				defer h.EndFrame()
				ui.Column(c).Direction(direction).Children(func() {
					anchor := ui.Button(c, "Trigger")
					if err := tc.render(c, h, anchor, &open, func(child *ui.Context) {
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

func placementPopover(native bool) func(*ui.Context, *Host, ui.Element, *bool, func(*ui.Context)) error {
	render := Popover
	if native {
		render = NativePopover
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, open *bool, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, open, PopoverProps{Align: PopupAlignStart}, content)
	}
}

func placementHoverCard(native bool) func(*ui.Context, *Host, ui.Element, *bool, func(*ui.Context)) error {
	render := HoverCard
	if native {
		render = NativeHoverCard
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, _ *bool, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, HoverCardProps{Side: PopupInlineEnd, Align: PopupAlignEnd}, content)
	}
}

func placementTooltip(native bool) func(*ui.Context, *Host, ui.Element, *bool, func(*ui.Context)) error {
	render := TooltipWith
	if native {
		render = NativeTooltipWith
	}
	return func(c *ui.Context, h *Host, anchor ui.Element, _ *bool, content func(*ui.Context)) error {
		return render(c, h, "placement", anchor, TooltipProps{Align: PopupAlignEnd, Description: "Hint"}, content)
	}
}
