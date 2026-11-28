package display

import (
	"bytes"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestScrollAreaFadeTracksBothNativeAxesAndDirection(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			state := &ui.ScrollState{}
			fade := ScrollAreaFade{Edges: ScrollAreaFadeBoth}
			contentWidth, contentHeight := float32(560), float32(480)
			background, fill := ui.RGB(232, 35, 48), ui.RGB(32, 95, 183)
			r := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Direction(direction).Children(func() {
					ScrollAreaWith(c, ScrollAreaProps{Orientation: ui.Horizontal | ui.Vertical, Label: "Canvas", State: state,
						Scrollbars: ScrollbarsHidden, Fade: fade}, func(child *ui.Context) {
						ui.Box(child).Size(contentWidth, contentHeight).Shrink(0).Background(fill)
					}).Root.Size(200, 160).Background(background)
				})
			}, 240, 200)
			r.Frame()
			view := scrollAccess(t, r, ui.RoleScroll, "Canvas").Bounds
			x, y, w, h := int(view.X), int(view.Y), int(view.W), int(view.H)
			start, end, delta := x+3, x+w-4, float32(125)
			if direction == ui.RightToLeft {
				start, end, delta = end, start, -delta
			}
			sample := func() (inlineStart, inlineEnd, top, bottom, corner, center color.RGBA) {
				im := r.Image()
				return im.RGBAAt(start, y+h/2), im.RGBAAt(end, y+h/2), im.RGBAAt(x+w/2, y+3),
					im.RGBAAt(x+w/2, y+h-4), im.RGBAAt(end, y+h-4), im.RGBAAt(x+w/2, y+h/2)
			}
			first, last, top, bottom, corner, center := sample()
			if first != center || top != center || last.R <= center.R || bottom.R <= center.R || corner.R <= max(last.R, bottom.R) {
				t.Fatalf("start must fade only the two far edges and their corner: %v %v %v %v %v %v", first, last, top, bottom, corner, center)
			}
			r.Scroll(view.X+view.W/2, view.Y+view.H/2, delta, 110)
			r.Frame()
			first, last, top, bottom, _, after := sample()
			if state.X != 125 || state.Y != 110 || first.R <= center.R || last.R <= center.R || top.R <= center.R || bottom.R <= center.R || after != center {
				t.Fatalf("real diagonal scrolling did not reveal all four edges: position=%+v samples %v %v %v %v %v", state, first, last, top, bottom, after)
			}
			state.X, state.Y = math.MaxFloat32, math.MaxFloat32
			r.Frame()
			r.Frame()
			first, last, top, bottom, _, after = sample()
			if state.X != state.MaxX || state.Y != state.MaxY || first.R <= center.R || last != center || top.R <= center.R || bottom != center || after != center {
				t.Fatalf("the logical end should be fully visible: position=%+v samples %v %v %v %v %v", state, first, last, top, bottom, after)
			}
			state = &ui.ScrollState{X: state.X, Y: state.Y}
			r.Frame()
			r.Frame()
			first, _, top, _, _, _ = sample()
			if first.R <= center.R || top.R <= center.R {
				t.Fatal("an equivalent state replacement lost its fades")
			}
			contentWidth, contentHeight = 110, 90
			r.Frame()
			r.Frame()
			masked := r.Image()
			fade = ScrollAreaFade{}
			r.Frame()
			if state.MaxX != 0 || state.MaxY != 0 || !bytes.Equal(masked.Pix, r.Image().Pix) {
				t.Fatal("shortened content left a fade on the non-overflowing viewport")
			}
			r.Advance(time.Second)
			if r.FramePending() || scrollAccess(t, r, ui.RoleScroll, "Canvas").Bounds != view {
				t.Fatal("the fade changed viewport geometry or requested idle frames")
			}
		})
	}
}

func TestScrollAreaFadeSupportsOnePhysicalEdgeAndCustomDepth(t *testing.T) {
	state := ui.ScrollState{}
	fade := ScrollAreaFade{Edges: ScrollAreaFadeLeft, RevealDistance: 64, Depth: ScrollAreaFadeDepth{DIPs: 16},
		InlineEnd: ScrollAreaFadeDepth{Percent: 30}}
	r := ui.NewTester(func(c *ui.Context) {
		ScrollAreaWith(c, ScrollAreaProps{Orientation: ui.Horizontal, Label: "Strip", State: &state, Fade: fade,
			Scrollbars: ScrollbarsHidden}, func(c *ui.Context) {
			ui.Box(c).Size(500, 100).Shrink(0).Background(ui.RGB(32, 95, 183))
		}).Root.Size(200, 100).Background(ui.RGB(232, 35, 48))
	}, 240, 130)
	r.SetDirection(ui.RightToLeft)
	r.Frame()
	view := scrollAccess(t, r, ui.RoleScroll, "Strip").Bounds
	state.X = state.MaxX - 32
	r.Frame()
	r.Frame()
	sample := func(fromLeft int) color.RGBA {
		return r.Image().RGBAAt(int(view.X)+fromLeft, int(view.Y+view.H/2))
	}
	center := sample(100)
	if sample(20).R <= center.R || sample(36) != center || sample(196) != center {
		t.Fatal("the physical left edge should ease halfway into its 30% depth and leave the right edge clear")
	}
	fade.Edges = ScrollAreaFadeInlineStart
	r.Frame()
	if sample(3) != center || sample(196).R <= center.R || sample(178) != center {
		t.Fatal("the logical start should use the shared 16-DIP depth on the RTL right edge")
	}
	fade.Edges = 0
	r.Frame()
	if sample(196) != center {
		t.Fatal("clearing the edges did not remove the fade while still overflowing")
	}
}
