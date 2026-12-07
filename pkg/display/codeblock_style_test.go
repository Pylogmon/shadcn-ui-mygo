package display

import (
	"image/color"
	"math"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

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
			tokens.Foreground, tokens.Muted, tokens.Ring, tokens.Destructive = s.RGB(10, 10, 10), s.RGB(160, 180, 190), s.RGB(20, 40, 190), s.RGB(210, 30, 70)
			parent := s.RGB(250, 250, 250)
			state := CodeBlockState{}
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(parent), s.Padding(20), s.Gap(16)).Children(func() {
					CodeBlockWith(CodeBlockProps{Code: "same\nadded\nremoved", Title: "Diff.go", Label: "Diff", Height: 90, LineNumbers: true, State: &state,
						Lines: []CodeBlockLine{{Index: 1, Variant: CodeLineAdded}, {Index: 2, Variant: CodeLineRemoved}}}, CodeBlockSlots{})
					CodeBlockWith(CodeBlockProps{Code: "err", Label: "Danger", Height: 45, HideCopy: true, Variant: CodeBlockDestructive}, CodeBlockSlots{})
				})
			}, 400, 330, ui.TesterOptions{ReduceMotion: true})
			check := func(name string, x, y int, want s.Color) {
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
			r.MoveTo(ui.Point{X: float32(cx), Y: float32(cy)})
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
