package display

import (
	"image/color"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAlertSeraStripePaintsAtLogicalStart(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	tokens.Foreground, tokens.Destructive, tokens.Border = ui.RGB(20, 130, 40), ui.RGB(220, 25, 70), ui.RGB(32, 60, 143)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Gap(12).Children(func() {
			Alert(c, AlertProps{Label: "Success", Title: "All set"}).Width(200)
			Alert(c, AlertProps{Label: "Error", Title: "Try again", Destructive: true}).Width(200)
		})
	}, 270, 170)
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		r.SetDirection(direction)
		for label, stripe := range map[string]ui.Color{"Success": tokens.Foreground, "Error": tokens.Destructive} {
			bounds := surfaceAccess(t, r, ui.RoleAlert, label).Bounds
			x, y := int(bounds.X), int(bounds.Y+bounds.H/2)
			step := 1
			if direction == ui.RightToLeft {
				x, step = int(bounds.X+bounds.W)-1, -1
			}
			img := r.Image()
			want := color.RGBA{R: stripe.R, G: stripe.G, B: stripe.B, A: stripe.A}
			if img.RGBAAt(x, y) != want || img.RGBAAt(x+step, y) != want || img.RGBAAt(x+2*step, y) == want {
				t.Errorf("%s %s did not paint a two-DIP stripe at the logical start", direction, label)
			}
		}
	}
}
