package control

import (
	"image/color"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInputStyleSeraKeepsEditorAndPaintsBottomBorder(t *testing.T) {
	value := "abcd"
	tokens := theme.Light()
	tokens.Background = ui.RGB(255, 255, 255)
	tokens.Input, tokens.Ring = ui.RGB(155, 50, 45), ui.RGB(20, 80, 150)
	var selection [2]int
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
			InputGroup(c, InputGroupProps{Prefix: "/"}, func() ui.Element {
				editor := Input(c, &value, InputProps{Label: "Draft"})
				selection[0], selection[1] = editor.TextSelection()
				return editor
			}).Label("Draft group")
		})
	}, 260, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnd)
	r.Key(ui.Shift, ui.KeyLeft)
	if !r.Focused("Draft") || selection != [2]int{3, 4} {
		t.Fatalf("could not select native text: %v", selection)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Draft") || selection != [2]int{3, 4} {
		t.Fatalf("style change lost editor or selection: %v", selection)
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
	if value != "abcz" {
		t.Fatalf("restyled editor did not replace its retained selection: %q", value)
	}
}
