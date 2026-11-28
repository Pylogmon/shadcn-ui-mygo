package theme

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestButtonStyleSurvivesControllerAndInvertedScope(t *testing.T) {
	s := Controller{Mode: LightMode, ButtonStyle: ButtonMaia, MenuColor: MenuInverted}
	path := filepath.Join(t.TempDir(), "theme.json")
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	var saved Controller
	if err := saved.Load(path); err != nil || saved.ButtonStyle != ButtonMaia {
		t.Fatalf("restored button style %q: %v", saved.ButtonStyle, err)
	}
	var root, inverted, nested Tokens
	ui.NewTester(func(c *ui.Context) {
		saved.Apply(c)
		root = *TokensOf(c)
		inverted = MenuOf(c).ForNativeWindow().Tokens
		local := Light()
		local.ButtonStyle = ButtonLyra
		MenuScope(c, local, MenuOptions{Color: MenuInverted}).Children(func() {
			nested = MenuOf(c).Tokens
		})
	}, 100, 100)
	if root.Dark || root.ButtonStyle != ButtonMaia || !inverted.Dark || inverted.ButtonStyle != ButtonMaia || !nested.Dark || nested.ButtonStyle != ButtonLyra {
		t.Fatal("button style did not follow its scope into the dark menu snapshot")
	}
}
