package overlay

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverPlacementAndOffsets(t *testing.T) {
	gap := float32(7)
	zero := float32(0)
	invalid := float32(math.Inf(1))
	for _, tc := range []struct {
		name            string
		side            Placement
		align           PopoverAlign
		direction       ui.Direction
		gap             *float32
		offset, anchorY float32
		check           func(a, p ui.Rect) bool
	}{
		{name: "below logical start", side: Bottom, align: PopoverAlignStart, gap: &gap, offset: 9, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X == a.X+9 && p.Y == a.Y+a.H+7 }},
		{name: "below end with no gap", side: Bottom, align: PopoverAlignEnd, gap: &zero, offset: 9, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X+p.W == a.X+a.W-9 && p.Y == a.Y+a.H }},
		{name: "rtl anchor overrides parent direction", side: Bottom, align: PopoverAlignStart, direction: ui.RightToLeft, gap: &gap, offset: 9, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X+p.W == a.X+a.W-9 && p.Y == a.Y+a.H+7 }},
		{name: "center above with negative offset", side: Top, align: PopoverAlignCenter, gap: &gap, offset: -10, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X+p.W/2 == a.X+a.W/2-10 && p.Y+p.H == a.Y-7 }},
		{name: "inline start in rtl", side: InlineStart, align: PopoverAlignEnd, direction: ui.RightToLeft, gap: &gap, offset: 8, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X == a.X+a.W+7 && p.Y+p.H == a.Y+a.H-8 }},
		{name: "inline end in rtl", side: InlineEnd, align: PopoverAlignStart, direction: ui.RightToLeft, gap: &gap, offset: 8, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X+p.W == a.X-7 && p.Y == a.Y+8 }},
		{name: "native edge flip retains gap", side: Top, align: PopoverAlignCenter, gap: &gap, anchorY: 8,
			check: func(a, p ui.Rect) bool { return p.X+p.W/2 == a.X+a.W/2 && p.Y == a.Y+a.H+7 }},
		{name: "default and non-finite offsets", side: Bottom, gap: &invalid, offset: invalid, anchorY: 130,
			check: func(a, p ui.Rect) bool { return p.X == a.X && p.Y == a.Y+a.H+4 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				anchor := ui.Button(c, "Trigger").Direction(tc.direction).Absolute().Left(200).Top(tc.anchorY).Size(80, 34)
				InWindowPopover(c, anchor, &open, PopoverProps{
					Placement: tc.side, Align: tc.align, Width: 140, SideOffset: tc.gap, AlignOffset: tc.offset,
				}, func() {
					ui.Box(c).Size(30, 24)
				}).Role(ui.RoleGroup).Label("Panel")
			}), 520, 380, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			a := dialogBounds(t, r, ui.RoleButton, "Trigger")
			p := dialogBounds(t, r, ui.RoleGroup, "Panel")
			if !tc.check(a, p) {
				t.Fatalf("native placement: anchor=%+v panel=%+v", a, p)
			}
		})
	}
}
