package control

import (
	"image/color"

	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToggleSeraColorTransitionAndNativeName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	tokens.Background, tokens.Muted = ui.RGB(255, 255, 255), ui.RGB(32, 96, 148)
	value, changes := false, 0
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
			Toggle(c, &value, "Save draft", ToggleProps{OnPressedChange: func(bool) { changes++ }})
		})
	}, 220, 90)
	box := choiceAccess(t, r, ui.RoleToggleButton, "Save draft").Bounds
	sample := func() color.RGBA {
		return r.Image().RGBAAt(int(box.X+4), int(box.Y+4))
	}
	white := color.RGBA{255, 255, 255, 255}
	muted := color.RGBA{32, 96, 148, 255}
	if sample() != white {
		t.Fatal("Sera's idle toggle should be transparent")
	}
	if !r.HasText("SAVE DRAFT") {
		t.Fatal("Sera did not display the uppercase caption")
	}
	r.Move(box.X+4, box.Y+4)
	r.Advance(70 * time.Millisecond)
	if got := sample(); got == muted || got == white {
		t.Fatalf("Sera did not animate its hover fill: %v", got)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if got := sample(); got != muted {
		t.Fatalf("enabling reduced motion did not settle Sera's hover: %v", got)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	r.Move(0, 0)
	if a := choiceAccess(t, r, ui.RoleToggleButton, "Save draft"); !a.Checked || !a.Focused || !value || changes != 1 || sample() != muted {
		t.Fatalf("Sera lost native focus or pressed feedback: checked=%t focused=%t changes=%d", a.Checked, a.Focused, changes)
	}
}
