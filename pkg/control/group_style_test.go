package control

import (
	"image/color"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonGroupOutlineFocusAndInvalidFollowTheNativeEditor(t *testing.T) {
	tokens := buttonGroupTestTokens()
	preset := ui.NewSignal(theme.StyleSera)
	value, invalid := ui.NewSignal("draft"), ui.NewSignal(false)
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			current := *tokens
			current.Style = preset.Get()
			return &current
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ButtonGroup(func() {
				Button("Save", ButtonProps{Variant: Outline})
				Input(value, InputProps{Label: "Draft", InvalidSource: invalid.Get})
			}, ButtonGroupProps{Label: "Joined draft"}).Style(s.Width(s.Fill))
		})
	}, 350, 110, ui.TesterOptions{ReduceMotion: true})
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyLeft)
	if !r.Focused("Draft") {
		t.Fatal("RTL group keyboard navigation did not reach its editor")
	}
	checkBorder := func(want s.Color) {
		info, ok := r.AccessByRole(ui.RoleTextField, "Draft")
		if !ok || !info.Focused || info.Invalid != invalid.Get() {
			t.Fatalf("editor lost its native focus or validation state: %+v", info)
		}
		b := info.Bounds
		assertGroupPixel(t, r, b.X+b.W/2, b.Y, want)
	}
	checkBorder(tokens.Ring)
	r.Key(ui.Cmd, ui.KeyA)
	preset.Set(theme.StyleRhea)
	r.Frame()
	r.Type("replacement")
	if value.Get() != "replacement" {
		t.Fatalf("theme switch lost the native text selection: %q", value.Get())
	}
	checkBorder(tokens.Ring)
	invalid.Set(true)
	r.Frame()
	checkBorder(tokens.Destructive)
}

func TestButtonGroupSelectAndInputGroupUseOnlyTheOuterOutline(t *testing.T) {
	tokens := buttonGroupTestTokens()
	tokens.Style = theme.StyleSera
	value, selected, variant := ui.NewSignal(""), ui.NewSignal("USD"), ui.NewSignal(Secondary)
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ButtonGroup(func() {
				Select(selected, SelectProps{Label: "Currency", Options: []Option{{Value: "USD", Label: "US Dollar"}}}).Style(s.Width(100))
				InputGroup(InputGroupProps{InlineEnd: func() {
					InputGroupButton("Internal", ButtonProps{Variant: Outline})
				}}, func() ui.Element {
					return Input(value, InputProps{Label: "Amount"})
				}).Label("Amount box").Style(s.Width(160))
				Button("Continue", ButtonProps{VariantSource: variant.Get})
			})
		})
	}, 460, 120, ui.TesterOptions{ReduceMotion: true})
	checkSurfaces := func(want s.Color) {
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
	variant.Set(Outline)
	r.Frame()
	checkSurfaces(tokens.Border)
}

func buttonGroupTestTokens() *theme.Tokens {
	t := theme.Light()
	t.Background, t.Muted = s.RGB(246, 237, 227), s.RGB(221, 209, 196)
	t.Input, t.Border, t.Ring = s.RGB(181, 83, 52), s.RGB(66, 97, 131), s.RGB(37, 158, 106)
	return t
}

func groupRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func assertGroupPixel(t *testing.T, r *ui.Tester, x, y float32, want s.Color) {
	t.Helper()
	if got := r.Image().RGBAAt(int(x), int(y)); got != groupRGBA(want) {
		t.Fatalf("group pixel at %.1f,%.1f = %v, want %v", x, y, got, groupRGBA(want))
	}
}
