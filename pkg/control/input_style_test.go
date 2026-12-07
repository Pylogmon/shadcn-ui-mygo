package control

import (
	"image/color"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInputStyleSeraKeepsEditorAndPaintsBottomBorder(t *testing.T) {
	value := ui.NewSignal("abcd")
	tokens := theme.Light()
	tokens.Background = s.RGB(255, 255, 255)
	tokens.Input, tokens.Ring = s.RGB(155, 50, 45), s.RGB(20, 80, 150)
	var editor *ui.TextInputElement
	selection := func() [2]int { a, b := editor.TextSelection(); return [2]int{a, b} }
	preset := ui.NewSignal(tokens.Style)
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			current := *tokens
			current.Style = preset.Get()
			return &current
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
			InputGroup(InputGroupProps{Prefix: "/"}, func() ui.Element {
				return Input(value, InputProps{Label: "Draft", Editor: &editor})
			}).Label("Draft group")
		})
	}, 260, 140, ui.TesterOptions{ReduceMotion: true})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnd)
	r.Key(ui.Shift, ui.KeyLeft)
	if !r.Focused("Draft") || selection() != [2]int{3, 4} {
		t.Fatalf("could not select native text: %v", selection())
	}
	preset.Set(theme.StyleSera)
	r.Frame()
	if !r.Focused("Draft") || selection() != [2]int{3, 4} {
		t.Fatalf("style change lost editor or selection: %v", selection())
	}
	group, _ := r.AccessByRole(ui.RoleGroup, "Draft group")
	x := int(group.Bounds.X + group.Bounds.W/2)
	preview := r.Image()
	for _, sample := range []struct {
		y    int
		want color.RGBA
	}{
		{int(group.Bounds.Y), color.RGBA{255, 255, 255, 255}},
		{int(group.Bounds.Y + group.Bounds.H - 1), color.RGBA{20, 80, 150, 255}},
	} {
		if got := preview.RGBAAt(x, sample.y); got != sample.want {
			t.Errorf("Sera group pixel at y=%d: got %v want %v", sample.y, got, sample.want)
		}
	}
	r.Type("z")
	if value.Get() != "abcz" {
		t.Fatalf("restyled editor did not replace its retained selection: %q", value.Get())
	}
}
