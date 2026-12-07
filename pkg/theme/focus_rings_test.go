package theme

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDisableFocusRingsFollowsThemeIntoMenusAndScopes(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		controller := Controller{
			MenuColor:         MenuInverted,
			DisableFocusRings: disabled,
		}
		preferences := ui.Preferences{HighContrast: true}
		native := controller.nativeTheme(false, FontRoles{}, preferences)
		root := tokensForTheme(native)
		want := root.Foreground
		if disabled {
			want = style.Transparent
		}
		if native.Focus != style.Transparent || root.FocusRingColor() != want || root.Ring != root.Foreground || root.DisableFocusRings != disabled {
			t.Fatalf("native theme lost its focus policy or palette, disabled=%t", disabled)
		}

		_, menu := menuSnapshotFrom(root, MenuSnapshot{}, []MenuOptions{
			{Color: MenuInverted, InvertedTokens: Dark()},
		})
		if !menu.Tokens.Dark || menu.Tokens.DisableFocusRings != disabled ||
			menu.ForNativeWindow().Theme().Focus != style.Transparent {
			t.Fatalf("inverted menu lost the focus policy, disabled=%t", disabled)
		}

		child, childMenu := menuSnapshotFrom(Light(), menu, []MenuOptions{{Color: MenuDefault}})
		if child.DisableFocusRings != disabled || childMenu.Tokens.DisableFocusRings != disabled {
			t.Fatalf("nested theme lost the focus policy, disabled=%t", disabled)
		}
	}
}
