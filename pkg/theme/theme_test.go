package theme

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestColorConversion(t *testing.T) {
	for _, tc := range []struct {
		l, c, h float64
		want    style.Color
	}{
		{0, 0, 0, style.RGB(0, 0, 0)}, {1, 0, 0, style.RGB(255, 255, 255)},
		{.145, 0, 0, style.RGB(10, 10, 10)}, {.922, 0, 0, style.RGB(229, 229, 229)},
		{.62795536, .2576833, 29.233885, style.RGB(255, 0, 0)},
	} {
		got := OKLCH(tc.l, tc.c, tc.h)
		if got != tc.want {
			t.Errorf("OKLCH(%v,%v,%v)=%+v want %+v", tc.l, tc.c, tc.h, got, tc.want)
		}
	}
	if a := OKLCH(1, 0, 0, .1).A; a != 26 {
		t.Fatalf("10%% alpha=%v", a)
	}
	if got := Contrast(style.RGB(0, 0, 0), style.RGB(255, 255, 255)); math.Abs(got-21) > .00001 {
		t.Fatal(got)
	}
	// Transparent red contributes no red to a premultiplied blend.
	if got := Mix(style.RGBA(255, 0, 0, 0), style.RGB(0, 0, 255), .5); got.R != 0 || got.B != 255 || got.A != 128 {
		t.Fatal(got)
	}
}

func TestParseColors(t *testing.T) {
	for value, want := range map[string]style.Color{
		"#fff": style.RGB(255, 255, 255), "#f008": style.RGBA(255, 0, 0, 136.0/255), "#11223344": style.RGBA(17, 34, 51, 68.0/255),
		"oklch(1 0 0 / 10%)": style.RGBA(255, 255, 255, .1), "oklch(100% 0 0)": style.RGB(255, 255, 255),
	} {
		got, err := ParseColor(value)
		if err != nil || got != want {
			t.Errorf("%s: got %+v %v want %+v", value, got, err, want)
		}
	}
	for _, value := range []string{"", "#12", "#ggg", "oklch(1 0)", "oklch(NaN 0 0)", "oklch(1 0 0 .4)", "oklch(1 0 5%)"} {
		if _, err := ParseColor(value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}

func TestIndependentTokensAndContrast(t *testing.T) {
	first := Light()
	first.Primary = style.RGB(255, 0, 0)
	if Light().Primary == first.Primary {
		t.Fatal("Light returns shared mutable state")
	}
	for _, name := range Presets() {
		for _, dark := range []bool{false, true} {
			tk := Preset(name, dark)
			if Contrast(tk.Foreground, tk.Background) < 7 {
				t.Errorf("%s dark=%v poor text contrast", name, dark)
			}
			if Contrast(tk.Primary, tk.PrimaryForeground) < 4.5 {
				t.Errorf("%s dark=%v poor primary contrast: %v", name, dark, Contrast(tk.Primary, tk.PrimaryForeground))
			}
		}
	}
}

func TestScopeKeepsAllSemanticTokens(t *testing.T) {
	custom := Light()
	custom.Card = style.RGB(211, 222, 233)
	custom.Chart3 = style.RGB(3, 4, 5)
	custom.Sidebar = style.RGB(6, 7, 8)
	var root, inside, after Tokens
	ui.NewTester(func() {
		Apply()
		root = *TokensOf()
		Scope(custom).Children(func() { inside = *TokensOf(); ui.Text("Scoped") })
		after = *TokensOf()
	}, 300, 200)
	if inside != *custom {
		t.Fatalf("scope lost semantic tokens: %+v", inside)
	}
	if root != after || root.Card == custom.Card {
		t.Fatal("scope leaked into parent")
	}
}

func TestControllerSwitchesAndFollowsSystem(t *testing.T) {
	configuration := ui.NewSignal(Controller{})
	var got Tokens
	tt := ui.NewTester(func() {
		BindController(configuration)
		c := ui.Current()
		ui.Watch(c.Theme, func(value, _ *ui.Theme) { got = *tokensForTheme(value) })
		ui.Text("Theme")
	}, 120, 80)
	if got.Dark {
		t.Fatal("default should follow light system")
	}
	tt.SetDark(true)
	if !got.Dark {
		t.Fatal("failed to follow dark system")
	}
	configuration.Set(Controller{Mode: LightMode})
	tt.Frame()
	if got.Dark {
		t.Fatal("explicit light failed")
	}
	configuration.Set(Controller{Mode: DarkMode})
	tt.Frame()
	if !got.Dark {
		t.Fatal("explicit dark failed")
	}
	tt.SetDark(false)
	if !got.Dark {
		t.Fatal("explicit appearance changed with system")
	}
	configuration.Set(Controller{Mode: System, Preset: "violet", ReduceMotion: true})
	tt.SetDark(false)
	if got.Dark || got.Primary != Preset("violet", false).Primary {
		t.Fatal("system appearance and preset did not apply")
	}
	var reduced bool
	ui.NewTester(func() { c := ui.Current(); (&Controller{ReduceMotion: true}).Apply(); reduced = ReducesMotion(c) }, 40, 40)
	if !reduced {
		t.Fatal("app reduce motion was not applied")
	}
}

func TestPreferencesRoundTripAndRejectInvalid(t *testing.T) {
	zero := float32(0)
	want := Controller{Mode: DarkMode, Preset: "blue", Radius: 8, RadiusOverride: &zero, ReduceMotion: true}
	path := filepath.Join(t.TempDir(), "settings", "theme.json")
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	var got Controller
	if err := got.Load(path); err != nil {
		t.Fatal(err)
	}
	if got.Mode != want.Mode || got.Preset != want.Preset || got.Radius != 8 || got.RadiusOverride == nil || *got.RadiusOverride != 0 || !got.ReduceMotion {
		t.Fatalf("bad round trip: %+v", got)
	}
	if got.Resolve(false).Radius != 0 {
		t.Fatal("explicit square radius lost")
	}
	for _, bad := range []string{`{"mode":"sepia"}`, `{"preset":"typo"}`, `{"radius":-1}`, `{"unknown":true}`, `{} {}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if err := got.Load(path); err == nil {
			t.Errorf("accepted %s", bad)
		}
		if got.Mode != DarkMode || got.Preset != "blue" {
			t.Fatal("invalid JSON changed state")
		}
	}
}
