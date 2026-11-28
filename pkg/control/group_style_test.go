package control

import (
	"image/color"

	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonGroupOutlineFocusAndInvalidFollowTheNativeEditor(t *testing.T) {
	tokens := buttonGroupTestTokens()
	tokens.Style = theme.StyleSera
	value, invalid := "draft", false
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			ButtonGroup(c, func() {
				Button(c, "Save", ButtonProps{Variant: Outline})
				Input(c, &value, InputProps{Label: "Draft", Invalid: invalid})
			}, ButtonGroupProps{Label: "Joined draft"}).FillWidth()
		})
	}, 350, 110, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyLeft)
	if !r.Focused("Draft") {
		t.Fatal("RTL group keyboard navigation did not reach its editor")
	}
	checkBorder := func(want ui.Color) {
		info, ok := r.AccessByRole(ui.RoleTextField, "Draft")
		if !ok || !info.Focused || info.Invalid != invalid {
			t.Fatalf("editor lost its native focus or validation state: %+v", info)
		}
		b := info.Bounds
		assertGroupPixel(t, r, b.X+b.W/2, b.Y, want)
	}
	checkBorder(tokens.Ring)
	r.Key(ui.Cmd, ui.KeyA)
	tokens.Style = theme.StyleRhea
	r.Frame()
	r.Type("replacement")
	if value != "replacement" {
		t.Fatalf("theme switch lost the native text selection: %q", value)
	}
	checkBorder(tokens.Ring)
	invalid = true
	r.Frame()
	checkBorder(tokens.Destructive)
}

func TestButtonGroupSelectAndInputGroupUseOnlyTheOuterOutline(t *testing.T) {
	tokens := buttonGroupTestTokens()
	tokens.Style = theme.StyleSera
	value, selected, variant := "", "USD", Secondary
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			ButtonGroup(c, func() {
				Select(c, &selected, SelectProps{Label: "Currency", Options: []Option{{Value: "USD", Label: "US Dollar"}}}).Width(100)
				InputGroup(c, InputGroupProps{InlineEnd: func() {
					InputGroupButton(c, "Internal", ButtonProps{Variant: Outline})
				}}, func() ui.Element {
					return Input(c, &value, InputProps{Label: "Amount"})
				}).Label("Amount box").Width(160)
				Button(c, "Continue", ButtonProps{Variant: variant})
			})
		})
	}, 460, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	checkSurfaces := func(want ui.Color) {
		t.Helper()
		selectInfo, foundSelect := r.AccessByRole(ui.RoleComboBox, "Currency")
		inputInfo, foundInput := r.AccessByRole(ui.RoleGroup, "Amount box")
		if !foundSelect || !foundInput || selectInfo.Value != "US Dollar" {
			t.Fatalf("group changed the controls' semantics: Select=%+v InputGroup=%+v", selectInfo, inputInfo)
		}
		for _, b := range []ui.Rect{selectInfo.Bounds, inputInfo.Bounds} {
			assertGroupPixel(t, r, b.X+b.W/2, b.Y, want)
		}
	}
	checkSurfaces(tokens.Background)
	variant = Outline
	r.Frame()
	checkSurfaces(tokens.Border)
}

func buttonGroupTestTokens() *theme.Tokens {
	t := theme.Light()
	t.Background, t.Muted = ui.RGB(246, 237, 227), ui.RGB(221, 209, 196)
	t.Input, t.Border, t.Ring = ui.RGB(181, 83, 52), ui.RGB(66, 97, 131), ui.RGB(37, 158, 106)
	return t
}

func groupRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func assertGroupPixel(t *testing.T, r *ui.Tester, x, y float32, want ui.Color) {
	t.Helper()
	if got := r.Image().RGBAAt(int(x), int(y)); got != groupRGBA(want) {
		t.Fatalf("group pixel at %.1f,%.1f = %v, want %v", x, y, got, groupRGBA(want))
	}
}
