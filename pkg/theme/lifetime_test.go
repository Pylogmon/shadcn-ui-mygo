package theme

import (
	"runtime"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
)

func TestLiveThemeLifetime(t *testing.T) {
	// Window readers can reach the installed theme through their context.
	// Model that cycle directly, without relying on a platform window.
	ref := func() weak.Pointer[ui.Theme] {
		var native *ui.Theme
		tokens := func() *Tokens {
			if native != nil && native.Dark {
				return Dark()
			}
			return Light()
		}
		native = ThemeWithMenusFrom(tokens, func() MenuSnapshot {
			return MenuSnapshot{Tokens: *tokens()}
		})
		runtime.GC()
		native.Dark = true
		view := ui.NewTester(func() {
			ui.Current().SetTheme(native)
			read, menus, fonts := TokensSource(), MenuSource(), fontRolesSource()
			if read == nil || menus == nil || fonts == nil || !read().Dark || !menus().Tokens.Dark {
				t.Error("live theme lost its readers")
			}
		}, 100, 100)
		view.Close()
		return weak.Make(native)
	}()
	runtime.GC()
	if ref.Value() != nil {
		t.Fatal("theme registry retained a theme through its readers")
	}
}
