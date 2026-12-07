package control

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func menuRedArea(im *image.RGBA) int {
	n := 0
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			p := im.RGBAAt(x, y)
			if p.R == 255 && p.G == 0 && p.B == 0 {
				n++
			}
		}
	}
	return n
}
func TestMenuPresetComboboxAndSelectUseForceDarkAndNoPopupAnimation(t *testing.T) {
	value := ui.NewSignal(ComboboxValue{})
	query, selected := ui.NewSignal(""), ui.NewSignal("")
	capturedDark := false
	r := ui.NewTester(func() {
		theme.Apply()
		theme.MenuScope(theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInvertedTranslucent, Accent: theme.MenuBold, InvertedTokens: theme.Preset("blue", true)}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(20)).Children(func() {
			ComboboxWith(value, query, ComboboxWithProps{Label: "Preset combo", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}}, ItemContent: func(_ Option) {
				capturedDark = theme.TokensOf().Dark
				ui.Box().Style(s.Width(16), s.Height(16), s.Background(s.RGB(255, 0, 0)))
			}})
			Select(selected, SelectProps{Label: "Preset select", Options: []Option{{Value: "go", Label: "Go"}}, ItemContent: func(_ Option) {
				capturedDark = theme.TokensOf().Dark
				ui.Box().Style(s.Width(16), s.Height(16), s.Background(s.RGB(255, 0, 0)))
			}})
		})
	}, 400, 320)
	if err := r.Click("Preset combo"); err != nil {
		t.Fatal(err)
	}
	if area := menuRedArea(r.Image()); !capturedDark || area < 224 {
		t.Fatalf("combo not fully shown in force-dark profile at t0: dark%v area%d", capturedDark, area)
	}
	r.Type("Go")
	r.Key(0, ui.KeyEnter)
	if !value.Get().Valid || query.Get() != "Go" {
		t.Fatalf("profile broke native choice %+v/%q", value.Get(), query.Get())
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); ok {
		t.Fatal("translucent combo retained an accessible exit layer")
	}
	capturedDark = false
	if err := r.Click("Preset select"); err != nil {
		t.Fatal(err)
	}
	if area := menuRedArea(r.Image()); !capturedDark || area < 250 {
		t.Fatalf("Select not fully shown in force-dark profile at t0: dark%v area%d", capturedDark, area)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if selected.Get() != "go" {
		t.Fatalf("Select native selection=%q", selected.Get())
	}
}

func TestLegacyComboboxThemeWrappersPreserveTranslucentBackdrop(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		query := ui.NewSignal("")
		selected := testSignalValue([]string{})
		r := ui.NewTester(func() {
			c := ui.Current()
			c.Root().Style(s.Background(s.RGB(0, 70, 220)))
			theme.MenuScope(theme.Preset("neutral", true), theme.MenuOptions{Color: theme.MenuDefaultTranslucent}).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
				if multiple {
					MultiCombobox(selected, query, MultiComboboxProps{Label: "Query", Options: []Option{{Value: "one", Label: "One"}}})
				} else {
					Combobox(query, ComboboxProps{Label: "Query", Options: []Option{{Value: "one", Label: "One"}}})
				}
			})
		}, 400, 240)
		if err := r.Click("Query"); err != nil {
			t.Fatal(err)
		}
		r.Type("o")
		item, ok := r.AccessByRole(ui.RoleListItem, "One")
		if !ok {
			t.Fatal("combobox option missing")
		}
		pixel := r.Image().RGBAAt(int(item.Bounds.X+item.Bounds.W-24), int(item.Bounds.Y+item.Bounds.H/2))
		if int(pixel.B)-int(pixel.R) < 20 {
			t.Errorf("multiple=%v theme wrapper covered the blue backdrop: %v", multiple, pixel)
		}
	}
}
