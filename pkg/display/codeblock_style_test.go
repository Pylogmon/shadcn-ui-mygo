package display

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCodeBlockProfilesMatchPinnedCSS(t *testing.T) {
	type dimensions struct{ Padding, ActionOffset, Radius, TitleSize float32 }
	type profile struct {
		SourceSHA256           string
		Regular, Small         dimensions
		FocusWidth, FocusAlpha float32
		MutedSurface           bool
	}
	data, err := os.ReadFile("testdata/shadcn-code-block/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]profile
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("code block style inventory differs from the fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			style, want := codeBlockStyleOf(preset), fixture[preset]
			measure := func(d codeBlockDimensions) dimensions {
				return dimensions{d.padding, d.actionOffset, d.radius, d.titleSize}
			}
			if len(want.SourceSHA256) != 64 || measure(style.regular) != want.Regular || measure(style.small) != want.Small ||
				style.focusWidth != want.FocusWidth || style.focusAlpha != want.FocusAlpha || style.mutedSurface != want.MutedSurface {
				t.Fatalf("profile=%+v, fixed CSS=%+v", style, want)
			}
			for _, size := range []CodeBlockSize{CodeBlockDefaultSize, CodeBlockSmall} {
				metrics, headerGap := want.Regular, float32(8)
				if size == CodeBlockSmall {
					metrics, headerGap = want.Small, 6
				}
				border := float32(1)
				if want.MutedSurface {
					border = 0
				}
				tokens := theme.Light()
				tokens.Style = preset
				r := ui.NewTester(func(c *ui.Context) {
					theme.Scope(c, tokens).Padding(20).Children(func() {
						CodeBlockWith(c, CodeBlockProps{Code: "x", Label: "Floating", Size: size, Height: 50}, CodeBlockSlots{})
						CodeBlockWith(c, CodeBlockProps{Code: "x", Title: "File.go", Label: "Compound", HideCopy: true, Size: size, Height: 50}, CodeBlockSlots{
							Footer: func(c *ui.Context) { ui.Text(c, "Footer") },
						})
					})
				}, 400, 300)
				floating, _ := r.AccessByRole(ui.RoleGroup, "Floating")
				box := floating.Bounds
				r.Move(box.X+20, box.Y+box.H-20)
				button, ok := r.AccessByRole(ui.RoleButton, "Copy code")
				if !ok || button.Bounds.Y-box.Y != metrics.ActionOffset+border || box.X+box.W-button.Bounds.X-button.Bounds.W != metrics.ActionOffset+border {
					t.Fatalf("size %v floating button=%+v, block=%+v, offset=%g", size, button.Bounds, box, metrics.ActionOffset+border)
				}
				plain := codeBlockField(t, r, "Floating").Bounds
				if plain.X-box.X != metrics.Padding-8+border || plain.Y-box.Y != metrics.Padding+border {
					t.Fatalf("size %v plain viewport=%+v, block=%+v, padding=%g", size, plain, box, metrics.Padding)
				}
				compound, _ := r.AccessByRole(ui.RoleGroup, "Compound")
				title, _ := r.Find("File.go")
				footer, _ := r.Find("Footer")
				field := codeBlockField(t, r, "Compound").Bounds
				if title.X-compound.Bounds.X != metrics.Padding+border || field.Y-title.Y-title.H != headerGap || footer.Y-field.Y-field.H != 8 {
					t.Fatalf("size %v compound layout: title=%+v viewport=%+v footer=%+v root=%+v", size, title, field, footer, compound.Bounds)
				}
			}
		})
	}
}

func TestCodeBlockMutedSurfaceAndFocusPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		light := theme.Light()
		name, tint := "light", float32(.05)
		if dark {
			light, name, tint = theme.Dark(), "dark", .1
		}
		t.Run(name, func(t *testing.T) {
			tokens := light
			tokens.Style, tokens.Radius = theme.StyleLuma, 10
			tokens.Foreground, tokens.Muted, tokens.Ring, tokens.Destructive = ui.RGB(10, 10, 10), ui.RGB(160, 180, 190), ui.RGB(20, 40, 190), ui.RGB(210, 30, 70)
			parent := ui.RGB(250, 250, 250)
			state := CodeBlockState{}
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Background(parent).Padding(20).Gap(16).Children(func() {
					CodeBlockWith(c, CodeBlockProps{Code: "same\nadded\nremoved", Title: "Diff.go", Label: "Diff", Height: 90, LineNumbers: true, State: &state,
						Lines: []CodeBlockLine{{Index: 1, Variant: CodeLineAdded}, {Index: 2, Variant: CodeLineRemoved}}}, CodeBlockSlots{})
					CodeBlockWith(c, CodeBlockProps{Code: "err", Label: "Danger", Height: 45, HideCopy: true, Variant: CodeBlockDestructive}, CodeBlockSlots{})
				})
			}, 400, 330, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			check := func(name string, x, y int, want ui.Color) {
				t.Helper()
				got := r.Image().RGBAAt(x, y)
				close := func(a, b uint8) bool { return math.Abs(float64(a)-float64(b)) <= 2 }
				if !close(got.R, want.R) || !close(got.G, want.G) || !close(got.B, want.B) || got.A != 255 {
					t.Errorf("%s at (%d,%d) = %v, want %v", name, x, y, got, color.RGBA{R: want.R, G: want.G, B: want.B, A: 255})
				}
			}
			diff, _ := r.AccessByRole(ui.RoleGroup, "Diff")
			danger, _ := r.AccessByRole(ui.RoleGroup, "Danger")
			field := codeBlockField(t, r, "Diff")
			x, y := int(diff.Bounds.X), int(field.Bounds.Y)+5
			check("muted fill", x+5, y, tokens.Muted)
			check("unfocused ring", x-1, y, theme.Composite(tokens.Foreground.Alpha(tint), parent))
			check("rounded corner", x, int(diff.Bounds.Y), parent)
			check("added row", x+5, y+int(state.Editor.LineTop(1)), theme.Composite(tokens.Foreground.Alpha(.05), tokens.Muted))
			check("removed row", x+5, y+int(state.Editor.LineTop(2)), theme.Composite(tokens.Destructive.Alpha(.1), tokens.Muted))
			check("destructive fill", int(danger.Bounds.X)+5, int(danger.Bounds.Y+danger.Bounds.H/2), theme.Composite(tokens.Destructive.Alpha(tint), parent))
			check("destructive ring", int(danger.Bounds.X)-1, int(danger.Bounds.Y+danger.Bounds.H/2), theme.Composite(tokens.Destructive.Alpha(tint+.1), parent))
			copy, _ := r.AccessByRole(ui.RoleButton, "Copy code")
			cx, cy := int(copy.Bounds.X)+2, int(copy.Bounds.Y+copy.Bounds.H/2)
			r.Move(float32(cx), float32(cy))
			check("header action hover", cx, cy, theme.Composite(tokens.Foreground.Alpha(tint), tokens.Muted))
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Diff") {
				t.Fatal("Tab did not reach the native editor")
			}
			check("focused ring", x-3, y, theme.Composite(tokens.Ring.Alpha(.3), parent))
			check("past focused ring", x-4, y, parent)
		})
	}
}
