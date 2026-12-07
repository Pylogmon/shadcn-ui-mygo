package display

import (
	"image"
	"image/color"
	"math"

	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAvatarEdgeBlendsWithActualArtworkInLightAndDark(t *testing.T) {
	tokens := theme.Light()
	border := style.RGB(40, 110, 170)
	tokens.Border = style.Transparent
	palette := ui.NewSignal(*tokens)
	artwork := color.RGBA{R: 210, G: 30, B: 20, A: 255}
	im := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			im.SetRGBA(x, y, artwork)
		}
	}
	bitmap := ui.NewBitmap(im)
	r := ui.NewTester(func() {
		theme.ScopeFrom(func() *theme.Tokens { value := palette.Get(); return &value }).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(245, 240, 235)), style.Padding(12)).Children(func() {
			Avatar(AvatarProps{Label: "Photograph", Image: bitmap})
		})
	}, 150, 100)
	face := avatarBounds(t, r, "Photograph")
	x, y := int(face.X+face.W/2), int(face.Y)
	// The circle has already antialiased the artwork at the painted edge.
	base := r.Image().RGBAAt(x, y)
	tokens.Border = border
	for _, dark := range []bool{false, true} {
		tokens.Dark = dark
		palette.Set(*tokens)
		r.Frame()
		blend := func(a, b uint8) uint8 {
			if dark {
				return max(a, b)
			}
			return min(a, b)
		}
		want := color.RGBA{R: blend(base.R, border.R), G: blend(base.G, border.G), B: blend(base.B, border.B), A: 255}
		rendered := r.Image()
		if center, edge := rendered.RGBAAt(x, y+16), rendered.RGBAAt(x, y); center != artwork || edge != want {
			t.Fatalf("dark=%v edge blend=%v, want %v, center=%v", dark, edge, want, center)
		}
	}
}

func TestAvatarGroupMixedSizesTrackVisibleMembersAndRestyleKeepsDelay(t *testing.T) {
	tokens := theme.Light()
	var statuses []AvatarImageStatus
	p := AvatarGroupProps{Total: 3, Items: []AvatarProps{
		{Key: "large", Label: "Large", Fallback: "LP", Scale: AvatarLarge, FallbackDelay: 100 * time.Millisecond, OnLoadingStatusChange: func(s AvatarImageStatus) { statuses = append(statuses, s) }},
		{Key: "small", Label: "Small", Fallback: "S", Scale: AvatarSmall},
	}}
	appearance := ui.NewSignal(tokens.Style)
	props := ui.NewSignalFunc(p, nil)
	r := ui.NewTester(func() {
		theme.ScopeFrom(func() *theme.Tokens { copy := *tokens; copy.Style = appearance.Get(); return &copy }).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(12)).Children(func() { AvatarGroupFrom(props.Get) })
	}, 260, 110)
	if count := avatarBounds(t, r, "1 more people"); count.W != 24 {
		t.Fatalf("mixed-size group did not use its compact count: %+v", count)
	}
	r.Advance(30 * time.Millisecond)
	appearance.Set(theme.StyleLyra)
	p.Items = slices.Clone(p.Items)
	p.Items[0], p.Items[1] = p.Items[1], p.Items[0]
	props.Set(p)
	r.Frame()
	if r.HasText("LP") {
		t.Fatal("restyle or reorder released the fallback early")
	}
	r.Advance(60 * time.Millisecond)
	if !r.HasText("LP") || !slices.Equal(statuses, []AvatarImageStatus{AvatarImageIdle}) || r.FrameRequested() {
		t.Fatalf("restyle remounted the avatar or restarted its fallback timer: statuses=%v", statuses)
	}
	p.Items = slices.Clone(p.Items)
	p.Items[0], p.Items[1] = p.Items[1], p.Items[0]
	p.Max = 1
	props.Set(p)
	r.Frame()
	if count := avatarBounds(t, r, "2 more people"); count.W != 40 {
		t.Fatalf("a hidden small member changed the visible count size: %+v", count)
	}
	p.Size = 28
	props.Set(p)
	r.Frame()
	if count := avatarBounds(t, r, "2 more people"); count.W != 28 {
		t.Fatalf("explicit group diameter was ignored: %+v", count)
	}
	p.Items = slices.Clone(p.Items)
	p.Size, p.Items[0].Size = float32(math.Inf(1)), 34
	props.Set(p)
	r.Frame()
	if large := avatarBounds(t, r, "Large"); large.W != 34 {
		t.Fatalf("invalid group diameter erased a valid member diameter: %+v", large)
	}
}

func avatarBounds(t *testing.T, r *ui.Tester, label string) ui.Rect {
	t.Helper()
	item, found := r.AccessByRole(ui.RoleImage, label)
	if !found {
		t.Fatalf("missing avatar %q", label)
	}
	return item.Bounds
}
