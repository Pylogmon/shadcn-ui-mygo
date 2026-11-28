package display

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestItemStylesMatchFixedCSS(t *testing.T) {
	type sizeMetrics struct {
		X, Y, Gap, ContentGap            float32
		DescriptionFont, DescriptionLine float32
		ImageSize, ImageRadius           float32
	}
	type metrics struct {
		SourceSHA256                  string
		Radius, Font, Line, TitleFont float32
		TitleLine                     float32
		TitleWeight                   int
		TitleUppercase                bool
		Sizes                         [3]sizeMetrics
	}
	data, err := os.ReadFile("testdata/shadcn-item/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("item style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixture[preset]
			style := itemStyleOf(preset)
			got := metrics{SourceSHA256: want.SourceSHA256, Radius: style.radius, Font: style.font, Line: style.line,
				TitleFont: style.titleFont, TitleLine: style.titleLine, TitleWeight: style.titleWeight, TitleUppercase: style.titleUppercase}
			for i, size := range style.sizes {
				got.Sizes[i] = sizeMetrics{X: size.x, Y: size.y, Gap: size.gap, ContentGap: size.contentGap,
					DescriptionFont: size.descriptionFont, DescriptionLine: size.descriptionLine, ImageSize: size.imageSize, ImageRadius: size.imageRadius}
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("item style=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 8
			tokens.Background, tokens.Border = ui.RGB(255, 255, 255), ui.RGB(0, 92, 204)
			for _, size := range []ItemSize{ItemDefaultSize, ItemSmall, ItemExtraSmall} {
				t.Run(fmt.Sprint(size), func(t *testing.T) {
					dimensions := want.Sizes[size]
					r := ui.NewTesterWith(func(c *ui.Context) {
						theme.Scope(c, tokens).Fill().Background(tokens.Background).Padding(12).Children(func() {
							Item(c, ItemProps{
								Label: "Report", Size: size, Variant: ItemOutline,
								Media: &ItemMediaProps{Variant: ItemMediaImage, Image: avatarPicture(), Label: "Cover"},
								Content: func(child *ui.Context) {
									ItemTitle(child, "Overview")
									ItemDescription(child, "Updated this morning")
								},
							})
						})
					}, 460, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					panel := itemAccess(t, r, ui.RoleGroup, "Report").Bounds
					image := itemAccess(t, r, ui.RoleImage, "Cover").Bounds
					title, titleOK := r.Find("Overview")
					desc, descOK := r.Find("Updated this morning")
					if !titleOK || !descOK || image.X-panel.X != dimensions.X+1 || image.Y-panel.Y != dimensions.Y+3 ||
						image.W != dimensions.ImageSize || image.H != dimensions.ImageSize || title.X-image.X-image.W != dimensions.Gap ||
						math.Abs(float64(desc.Y-title.Y-title.H-dimensions.ContentGap)) > 1 {
						t.Fatalf("native item layout changed: item=%v image=%v title=%v description=%v", panel, image, title, desc)
					}
					picture := r.Image()
					panelCorner := picture.RGBAAt(int(panel.X), int(panel.Y))
					imageCorner := picture.RGBAAt(int(image.X), int(image.Y))
					if (panelCorner.R == tokens.Border.R) != (want.Radius == 0) ||
						(imageCorner.G == 0) != (dimensions.ImageRadius == 0) {
						t.Errorf("outer or cover corner differs from CSS: item=%v image=%v", panelCorner, imageCorner)
					}
				})
			}
		})
	}
}

func TestItemRestylePreservesNarrowRTLLinkAndIndependentEditor(t *testing.T) {
	tokens := theme.Light()
	draft := "original note"
	linkActivations, pins := 0, 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(8).Children(func() {
			Item(c, ItemProps{
				Key: "report", Label: "Report", Title: "Quarterly report", Description: "Updated today", Size: ItemExtraSmall,
				Primary: &ItemPrimary{Kind: ItemPrimaryLink, Label: "Read report", OnActivate: func() { linkActivations++ }},
				Actions: func(child *ui.Context) {
					ui.Row(child).Gap(4).Children(func() {
						ui.TextInput(child, &draft).Width(88).Label("Item draft")
						if ui.Button(child, "Pin").Width(42).Clicked() {
							pins++
						}
					})
				},
			})
		})
	}, 220, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetDirection(ui.RightToLeft)
	displayClick(t, r, "Item draft")
	r.Command("selectAll")
	tokens.Style = theme.StyleMaia
	r.Frame()
	panel := itemAccess(t, r, ui.RoleGroup, "Report").Bounds
	link := itemAccess(t, r, ui.RoleLink, "Read report").Bounds
	pin := itemAccess(t, r, ui.RoleButton, "Pin").Bounds
	if !r.Focused("Item draft") || link.X < panel.X || link.X+link.W > panel.X+panel.W ||
		pin.X < panel.X || pin.X+pin.W > panel.X+panel.W || pin.Y <= link.Y {
		t.Fatalf("restyle lost editor focus or let actions escape the narrow item: panel=%v link=%v pin=%v", panel, link, pin)
	}
	r.Type("replacement")
	displayClick(t, r, "Pin")
	if draft != "replacement" || pins != 1 || linkActivations != 0 {
		t.Fatalf("restyle lost selection or action independence: draft=%q pins=%d link=%d", draft, pins, linkActivations)
	}
	displayClick(t, r, "Read report")
	if linkActivations != 1 {
		t.Fatalf("restyled native link did not activate exactly once: %d", linkActivations)
	}
}

func TestItemDisabledPrimaryDoesNotDimAnAlreadyDisabledItemTwice(t *testing.T) {
	primaryDisabled := false
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		Item(c, ItemProps{
			Title: "Disabled report", Disabled: true,
			Primary: &ItemPrimary{Disabled: primaryDisabled},
		})
	}, 320, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	before := r.Image()
	primaryDisabled = true
	r.Frame()
	if !bytes.Equal(before.Pix, r.Image().Pix) {
		t.Fatal("disabling the primary of an already disabled item changed its painted opacity")
	}
}
