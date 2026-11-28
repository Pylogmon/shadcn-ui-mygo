package overlay

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDrawerStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                     string
		Inset, Radius, RadiusCap, GripLength, GripWidth  float32
		Gap, WideGap, BodyFont, BodyLine                 float32
		TitleFont, TitleLine                             float32
		DescriptionFont, DescriptionLine, DescriptionTop float32
		Shade, Blur                                      float32
		Weight                                           int
		SquareGrip, Shadow, Uppercase                    bool
	}
	data, err := os.ReadFile("testdata/shadcn-modals/drawer-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("drawer style inventory differs from fixed CSS")
	}
	for _, style := range theme.Styles() {
		t.Run(string(style), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Style, tokens.Muted = style, ui.RGB(0, 200, 0)
			want, s, modal := fixture[style], drawerStyleOf(tokens), modalStyleOf(tokens)
			got := metrics{
				SourceSHA256: want.SourceSHA256, Inset: s.inset, Radius: s.radius, RadiusCap: s.radiusCap,
				GripLength: s.gripLength, GripWidth: s.gripWidth, SquareGrip: s.squareGrip, Shadow: s.shadow,
				Gap: s.heading.gap, WideGap: s.wideGap, BodyFont: s.heading.font, BodyLine: s.bodyLine,
				TitleFont: s.heading.titleFont, TitleLine: s.heading.titleLine, Weight: s.heading.weight, Uppercase: s.heading.uppercase,
				DescriptionFont: s.heading.font, DescriptionLine: s.heading.line, DescriptionTop: s.heading.descriptionTop,
				Shade: modal.shade, Blur: modal.blur,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}

			const width, height, size = 480, 300, 160
			i := want.Inset
			bounds := map[Placement]ui.Rect{
				Bottom: {X: i, Y: height - i - size, W: width - 2*i, H: size},
				Top:    {X: i, Y: i, W: width - 2*i, H: size},
				Left:   {X: i, Y: i, W: size, H: height - 2*i},
				Right:  {X: width - i - size, Y: i, W: size, H: height - 2*i},
			}
			open := true
			for _, side := range []Placement{Bottom, Top, Left, Right} {
				r := ui.NewTesterWith(func(c *ui.Context) {
					theme.Scope(c, tokens).Fill().Children(func() {
						ui.Box(c).Fill().Background(ui.RGB(240, 240, 240))
						Drawer(c, &open, DrawerProps{Title: "Styled drawer", Side: side, Size: size, HandleOnly: true, HideHeader: true, HideClose: true}, nil)
					})
				}, width, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
				panel := dialogBounds(t, r, ui.RoleDialog, "Styled drawer")
				if panel != bounds[side] {
					t.Fatalf("side %d: panel=%v want %v", side, panel, bounds[side])
				}
				handle := dialogBounds(t, r, ui.RoleSlider, "Resize drawer")
				img := r.Image()
				horizontal := side == Bottom || side == Top
				var cross int
				start, end := int(handle.Y), int(handle.Y+handle.H)
				if horizontal {
					start, end = int(handle.X), int(handle.X+handle.W)
				}
				// Sample the middle of the visible grip across its long axis.
				switch side {
				case Bottom:
					cross = int(handle.Y + handle.H - want.GripWidth/2)
				case Top:
					cross = int(handle.Y + want.GripWidth/2)
				case Left:
					cross = int(handle.X + want.GripWidth/2)
				case Right:
					cross = int(handle.X + handle.W - want.GripWidth/2)
				}
				length := 0
				for along := start; along < end; along++ {
					x, y := cross, along
					if horizontal {
						x, y = along, cross
					}
					pixel := img.RGBAAt(x, y)
					if pixel.R < 20 && pixel.G >= 190 && pixel.B < 20 {
						length++
					}
				}
				minimum := int(want.GripLength)
				if !want.SquareGrip {
					minimum -= 2 // The rounded endpoints can be partially covered.
				}
				if length < minimum || length > int(want.GripLength) {
					t.Errorf("side %d: grip length=%d want %.0f (handle %v)", side, length, want.GripLength, handle)
				}
				if side == Bottom {
					requireDrawerBackdropShade(t, r, int(240*(1-want.Shade)))
				}
			}
		})
	}
}

func TestDrawerRestyleKeepsVisibleSnapAndNativeSelection(t *testing.T) {
	tokens := theme.Light()
	open, index, changes, draft := true, 0, 0, "original draft"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			Drawer(c, &open, DrawerProps{
				Title: "Settings", Size: 360, HandleOnly: true, ActiveSnap: &index,
				SnapPoints: []DrawerSnapPoint{{Size: 180}, {Size: 360}}, OnSnapChange: func(int) { changes++ },
			}, func() {
				ui.TextInput(c, &draft).Label("Draft")
			})
		})
	}, 600, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Command("selectAll")
	tokens.Style = theme.StyleMaia
	r.Frame()
	panel := dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 320 || panel.X != 8 || !r.Focused("Draft") || changes != 0 {
		t.Fatalf("restyle changed the compact extent, focus, or snap callback: panel=%v changes=%d", panel, changes)
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyle lost the editor selection: %q", draft)
	}
	if err := r.Click("Resize drawer"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEnd)
	panel = dialogBounds(t, r, ui.RoleDialog, "Settings")
	if panel.Y != 132 || panel.H != 360 || index != 1 || changes != 1 {
		t.Fatalf("keyboard did not reach the fully inset snap once: panel=%v index=%d changes=%d", panel, index, changes)
	}
}
