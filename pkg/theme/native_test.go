package theme

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNativeScopePreservesPlatformThemeAndRestoresParent(t *testing.T) {
	native := *ui.DarkTheme()
	native.Accent = s.RGB(12, 86, 171)
	native.Surface = s.RGB(31, 47, 63)
	native.SurfaceHover = s.RGB(50, 66, 80)
	native.Font = "monospace"
	native.FontSize = 17
	native.FocusRingWidth = 5
	native.FocusRingOffset = -1
	native.TooltipDelay = 123 * time.Millisecond
	var captured ui.Theme
	var tokens Tokens
	var parent *ui.Theme
	settings := ui.NewSignal(&native)
	r := ui.NewTester(func() {
		c := ui.Current()
		ui.DynamicOn(settings.Get, func(native *ui.Theme) {
			c.SetTheme(native)
			NativeScope().Children(func() { captured = *c.Theme(); tokens = *TokensOf(); ui.Button("Native control") })
			parent = c.Theme()
		})
	}, 260, 120)
	expected := native
	expected.Focus = s.Transparent
	if captured != expected {
		t.Fatalf("native properties were reconstructed: got %+v want %+v", captured, native)
	}
	if parent != &native {
		t.Fatal("native scope leaked to parent")
	}
	if tokens.Primary != native.Accent || tokens.Popover != native.Surface || tokens.Accent != native.SurfaceHover || tokens.Ring != native.Focus {
		t.Fatalf("semantic aliases lost platform colors %+v", tokens)
	}
	if _, ok := r.Find("Native control"); !ok {
		t.Fatal("native content not built")
	}
	next := native
	next.Accent = s.RGB(200, 100, 30)
	settings.Set(&next)
	r.Frame()
	expected.Accent = next.Accent
	if tokens.Primary != next.Accent || captured != expected {
		t.Fatal("platform theme changes did not reach new scope")
	}
}
