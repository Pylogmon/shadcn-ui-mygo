package display

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAvatarStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                              string
		Diameters, CountDiameters, CountIconSizes [3]float32
		CountFont, CountLine                      float32
	}
	data, err := os.ReadFile("testdata/shadcn-avatar/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("avatar style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixture[preset]
			font, line := avatarCountFont(preset)
			if len(want.SourceSHA256) != 64 || font != want.CountFont || line != want.CountLine {
				t.Fatalf("count font / line %g / %g differs from fixed CSS %+v", font, line, want)
			}
			tokens := theme.Light()
			tokens.Style = preset
			for _, scale := range []AvatarSize{AvatarDefault, AvatarSmall, AvatarLarge} {
				t.Run(fmt.Sprint(scale), func(t *testing.T) {
					r := ui.NewTesterWith(func(c *ui.Context) {
						theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
							AvatarGroup(c, AvatarGroupProps{
								Scale: scale, Total: 3,
								Items:        []AvatarProps{{Label: "First", Fallback: "A"}, {Label: "Second", Fallback: "B"}},
								CountContent: func(child *ui.Context, _ int) { ui.Text(child, "+1").Label("Count glyphs") },
							})
							ui.Text(c, "+1").Label("Reference").AlignSelf(ui.Start).FontSize(want.CountFont).LineHeight(want.CountLine)
						})
					}, 300, 130, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					first := avatarBounds(t, r, "First")
					second := avatarBounds(t, r, "Second")
					count := avatarBounds(t, r, "1 more people")
					if first.W != want.Diameters[scale] || first.H != first.W || second.X-first.X != first.W-8 ||
						count.W != want.CountDiameters[scale] || count.H != count.W || count.X-second.X != second.W-8 ||
						avatarCountIconSize(count.W) != want.CountIconSizes[scale] {
						t.Fatalf("face/overlap/count geometry differs: first=%+v second=%+v count=%+v", first, second, count)
					}
					glyphs, glyphsOK := r.Find("Count glyphs")
					reference, referenceOK := r.Find("Reference")
					if !glyphsOK || !referenceOK || glyphs.W != reference.W || glyphs.H != reference.H {
						t.Fatalf("custom count did not inherit the source typography: text=%+v reference=%+v", glyphs, reference)
					}
				})
			}
		})
	}
}

func TestAvatarEdgeBlendsWithActualArtworkInLightAndDark(t *testing.T) {
	tokens := theme.Light()
	border := ui.RGB(40, 110, 170)
	tokens.Border = ui.Transparent
	artwork := color.RGBA{R: 210, G: 30, B: 20, A: 255}
	im := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			im.SetRGBA(x, y, artwork)
		}
	}
	bitmap := ui.NewBitmap(im)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Background(ui.RGB(245, 240, 235)).Padding(12).Children(func() {
			Avatar(c, AvatarProps{Label: "Photograph", Image: bitmap})
		})
	}, 150, 100)
	face := avatarBounds(t, r, "Photograph")
	x, y := int(face.X+face.W/2), int(face.Y)
	// The circle has already antialiased the artwork at the painted edge.
	base := r.Image().RGBAAt(x, y)
	tokens.Border = border
	for _, dark := range []bool{false, true} {
		tokens.Dark = dark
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
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() { AvatarGroup(c, p) })
	}, 260, 110)
	if count := avatarBounds(t, r, "1 more people"); count.W != 24 {
		t.Fatalf("mixed-size group did not use its compact count: %+v", count)
	}
	r.Advance(60 * time.Millisecond)
	tokens.Style = theme.StyleLyra
	p.Items[0], p.Items[1] = p.Items[1], p.Items[0]
	r.Frame()
	if r.HasText("LP") {
		t.Fatal("restyle or reorder released the fallback early")
	}
	r.Advance(41 * time.Millisecond)
	if !r.HasText("LP") || !slices.Equal(statuses, []AvatarImageStatus{AvatarImageIdle}) || r.FramePending() {
		t.Fatalf("restyle remounted the avatar or restarted its fallback timer: statuses=%v", statuses)
	}
	p.Items[0], p.Items[1] = p.Items[1], p.Items[0]
	p.Max = 1
	r.Frame()
	if count := avatarBounds(t, r, "2 more people"); count.W != 40 {
		t.Fatalf("a hidden small member changed the visible count size: %+v", count)
	}
	p.Size = 28
	r.Frame()
	if count := avatarBounds(t, r, "2 more people"); count.W != 28 {
		t.Fatalf("explicit group diameter was ignored: %+v", count)
	}
	p.Size, p.Items[0].Size = float32(math.Inf(1)), 34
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
