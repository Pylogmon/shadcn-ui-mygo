package control

import (
	"image/color"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToggleSeraColorTransitionAndNativeName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	tokens.Background, tokens.Muted = s.RGB(255, 255, 255), s.RGB(32, 96, 148)
	value, changes := ui.NewSignal(false), 0
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
			Toggle(value, "Save draft", ToggleProps{OnPressedChange: func(bool) { changes++ }})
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
	r.MoveTo(ui.Point{X: box.X + 4, Y: box.Y + 4})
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
	r.MoveTo(ui.Point{X: 0, Y: 0})
	if a := choiceAccess(t, r, ui.RoleToggleButton, "Save draft"); !a.Checked || !a.Focused || !value.Get() || changes != 1 || sample() != muted {
		t.Fatalf("Sera lost native focus or pressed feedback: checked=%t focused=%t changes=%d", a.Checked, a.Focused, changes)
	}
}
