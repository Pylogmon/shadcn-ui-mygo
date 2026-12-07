package control

import (
	"fmt"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func colorPickerTester(view func(), dark bool, width int) *ui.Tester {
	appearance := theme.Controller{Mode: theme.LightMode}
	if dark {
		appearance.Mode = theme.DarkMode
	}
	return ui.NewTesterWith(func() {
		appearance.Apply()
		t := theme.TokensOf()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(28), s.Background(t.Background)).Children(func() { view() })
	}, float32(width), 600, ui.TesterOptions{ReduceMotion: true})
}

func TestColorPickerPresetSelectionReportsOnceAndRemainsSelected(t *testing.T) {
	value := ui.NewSignal(DefaultColorOptions()[0].Color)
	var callbacks, changes []s.Color
	r := colorPickerTester(func() {
		ColorPicker(value, ColorPickerProps{Label: "Accent", OnValueChange: func(color s.Color) {
			callbacks = append(callbacks, color)
		}}).OnChange(func() {
			changes = append(changes, value.Get())
		})
	}, true, 720)
	choiceActivate(t, r, "Green")
	want := DefaultColorOptions()[5].Color
	if value.Get() != want || !slices.Equal(callbacks, []s.Color{want}) || !slices.Equal(changes, callbacks) {
		t.Fatalf("preset edit: value=%v callbacks=%v changes=%v", value.Get(), callbacks, changes)
	}
	if !choiceAccess(t, r, ui.RoleRadio, "Green").Checked || choiceAccess(t, r, ui.RoleRadio, "Blue").Checked {
		t.Fatal("same-frame native checked states did not follow the model")
	}
	choiceActivate(t, r, "Green")
	r.Frame()
	if value.Get() != want || len(callbacks) != 1 || len(changes) != 1 {
		t.Fatal("reselecting or repainting published another edit")
	}
	value.Set(DefaultColorOptions()[1].Color)
	r.Frame()
	if !choiceAccess(t, r, ui.RoleRadio, "Purple").Checked || len(callbacks) != 1 {
		t.Fatal("external controlled value did not update silently")
	}
}

func TestColorPickerNativeKeyboardDisabledSkipAndStableKeys(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			colors := DefaultColorOptions()[:3]
			colors[1].Disabled = true
			palette := ui.NewSignalFunc(colors, slices.Equal)
			value := ui.NewSignal(colors[0].Color)
			r := colorPickerTester(func() {
				root := ui.Column()
				if rtl {
					root.Direction(ui.RightToLeft)
				}
				root.Children(func() {
					ColorPicker(value, ColorPickerProps{ColorsSource: palette.Get})
					ui.Button("After colors")
				})
			}, false, 720)
			r.Key(0, ui.KeyTab)
			if !r.Focused("Blue") {
				t.Fatal("Tab did not enter at the selected preset")
			}
			next := ui.KeyRight
			if rtl {
				next = ui.KeyLeft
			}
			r.Key(0, next)
			if value.Get() != colors[2].Color || !r.Focused("Magenta") {
				t.Fatal("native arrow navigation did not skip disabled presets")
			}
			colors = slices.Clone(colors)
			slices.Reverse(colors)
			palette.Set(colors)
			r.Frame()
			if !r.Focused("Magenta") {
				t.Fatal("reordering colors lost keyed native focus")
			}
			r.Key(0, ui.KeyEnd)
			if value.Get() != colors[2].Color || !r.Focused("Blue") {
				t.Fatal("End used the previous palette order")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After colors") {
				t.Fatal("presets added multiple Tab stops")
			}
		})
	}
}

func TestColorPickerCustomPanelHexAlphaDismissAndReopen(t *testing.T) {
	value := ui.NewSignal(DefaultColorOptions()[0].Color)
	var callbacks, changes []s.Color
	r := colorPickerTester(func() {
		ColorPicker(value, ColorPickerProps{Custom: true, OnValueChange: func(color s.Color) {
			callbacks = append(callbacks, color)
		}}).OnChange(func() {
			changes = append(changes, value.Get())
		})
		ui.Button("Outside colors")
	}, true, 760)
	well := choiceAccess(t, r, ui.RoleColorWell, "Custom color")
	blue := choiceAccess(t, r, ui.RoleRadio, "Blue")
	if well.Bounds.W != blue.Bounds.W || well.Bounds.H != blue.Bounds.H || well.Bounds.X >= blue.Bounds.X {
		t.Fatalf("custom well differs from preset size or order: %+v / %+v", well.Bounds, blue.Bounds)
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Hex"); ok {
		t.Fatal("custom panel opened without activation")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnter)
	choiceAccess(t, r, ui.RoleSlider, "Hue")
	choiceAccess(t, r, ui.RoleSlider, "Opacity")
	choiceActivate(t, r, "Hex")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("#12345680")
	want := s.Hex("#12345680")
	if value.Get() != want || len(callbacks) != 1 || !slices.Equal(changes, callbacks) || callbacks[0] != want {
		t.Fatalf("native RGBA edit was not published once: %v %v %v", value.Get(), callbacks, changes)
	}
	if choiceAccess(t, r, ui.RoleColorWell, "Custom color").Value != "#12345680" || choiceAccess(t, r, ui.RoleRadio, "Blue").Checked {
		t.Fatal("custom edit did not update the well and clear preset selection")
	}
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTextField, "Hex"); ok {
		t.Fatal("Escape did not dismiss the panel")
	}
	if value.Get() != want || len(callbacks) != 1 {
		t.Fatal("dismissal changed the accepted live color")
	}
	choiceActivate(t, r, "Custom color")
	if choiceAccess(t, r, ui.RoleTextField, "Hex").Value != "#12345680" {
		t.Fatal("reopening the panel lost its controlled color")
	}
	choiceActivate(t, r, "Outside colors")
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTextField, "Hex"); ok {
		t.Fatal("outside press did not dismiss the panel")
	}
	choiceActivate(t, r, "Teal")
	if value.Get() != DefaultColorOptions()[6].Color || len(callbacks) != 2 {
		t.Fatal("preset selection failed after closing the custom panel")
	}
}

func TestColorPickerDisabledAncestorAndOptionalWell(t *testing.T) {
	value := ui.NewSignal(DefaultColorOptions()[0].Color)
	disabled, custom, calls := ui.NewSignal(true), ui.NewSignal(true), 0
	r := colorPickerTester(func() {
		ui.Column().Disabled(disabled).Children(func() {
			ColorPicker(value, ColorPickerProps{CustomSource: custom.Get, OnValueChange: func(s.Color) { calls++ }})
		})
	}, false, 760)
	choiceActivate(t, r, "Custom color")
	choiceActivate(t, r, "Green")
	if calls != 0 || value.Get() != DefaultColorOptions()[0].Color {
		t.Fatal("disabled ancestor allowed a color edit")
	}
	if !choiceAccess(t, r, ui.RoleRadio, "Green").Disabled || !choiceAccess(t, r, ui.RoleColorWell, "Custom color").Disabled {
		t.Fatal("native controls lost inherited disabled state")
	}
	disabled.Set(false)
	r.Frame()
	choiceActivate(t, r, "Custom color")
	choiceAccess(t, r, ui.RoleTextField, "Hex")
	disabled.Set(true)
	r.Frame()
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTextField, "Hex"); ok {
		t.Fatal("disabling an open picker left the panel editable")
	}
	disabled.Set(false)
	custom.Set(false)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleColorWell, "Custom color"); ok {
		t.Fatal("optional custom well remained mounted")
	}
	choiceActivate(t, r, "Green")
	if calls != 1 {
		t.Fatal("re-enabling presets did not restore input")
	}
}

func TestColorPickerShapesAndSelectionPaintInBothThemes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, shape := range []ColorSwatchShape{ColorSwatchRounded, ColorSwatchSquare, ColorSwatchCircle} {
			t.Run(fmt.Sprintf("dark=%v/shape=%v", dark, shape), func(t *testing.T) {
				value := ui.NewSignal(DefaultColorOptions()[0].Color)
				r := colorPickerTester(func() {
					ColorPicker(value, ColorPickerProps{Custom: true, Shape: shape})
				}, dark, 760)
				a, b := choiceAccess(t, r, ui.RoleRadio, "Blue"), choiceAccess(t, r, ui.RoleRadio, "Purple")
				if a.Bounds.W != 48 || a.Bounds.H != 48 || b.Bounds.X-a.Bounds.X != 72 {
					t.Fatalf("reference size or spacing changed: %+v / %+v", a.Bounds, b.Bounds)
				}
				im := r.Image()
				pixel := func(x, y float32) s.Color {
					v := im.RGBAAt(int(x), int(y))
					return s.RGB(v.R, v.G, v.B)
				}
				if pixel(a.Bounds.X-5, a.Bounds.Y+24) != value.Get() {
					t.Fatal("selected swatch did not paint its separated colored ring")
				}
				checkPixels := 0
				for y := float32(12); y < 36; y++ {
					for x := float32(12); x < 36; x++ {
						if pixel(a.Bounds.X+x, a.Bounds.Y+y) == s.RGB(255, 255, 255) {
							checkPixels++
						}
					}
				}
				if checkPixels < 12 {
					t.Fatal("selected swatch did not paint the contrast check")
				}
				corner := pixel(b.Bounds.X+1, b.Bounds.Y+1)
				if (corner == DefaultColorOptions()[1].Color) != (shape == ColorSwatchSquare) {
					t.Fatal("square and rounded swatch corners did not follow Shape")
				}
				inset := pixel(b.Bounds.X+4, b.Bounds.Y+10)
				if (inset == DefaultColorOptions()[1].Color) == (shape == ColorSwatchCircle) {
					t.Fatal("circle and rounded-square geometry did not differ")
				}
			})
		}
	}
}

func TestColorPickerCustomPaletteEmptyAndDimensions(t *testing.T) {
	value := ui.NewSignal(s.Hex("#ff003380"))
	colors := ui.NewSignalFunc([]ColorOption{{Color: value.Get()}, {Color: s.Hex("#336699"), Label: "Ocean"}}, func(a, b []ColorOption) bool {
		return (a == nil) == (b == nil) && slices.Equal(a, b)
	})
	size, gap := ui.NewSignal(float32(32)), ui.NewSignal(float32(0))
	r := colorPickerTester(func() {
		ColorPicker(value, ColorPickerProps{ColorsSource: colors.Get, SwatchSizeSource: size.Get, SpacingSource: gap.Get})
	}, false, 320)
	a, b := choiceAccess(t, r, ui.RoleRadio, "#ff003380"), choiceAccess(t, r, ui.RoleRadio, "Ocean")
	if a.Bounds.W != size.Peek() || b.Bounds.X != a.Bounds.X+size.Peek() {
		t.Fatal("explicit size or zero spacing was ignored")
	}
	colors.Set([]ColorOption{})
	r.Frame()
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleRadio {
			t.Fatal("empty palette unexpectedly rendered default colors")
		}
	}
	colors.Set(nil)
	size.Set(float32(math.NaN()))
	gap.Set(-1)
	r.Frame()
	a, b = choiceAccess(t, r, ui.RoleRadio, "Blue"), choiceAccess(t, r, ui.RoleRadio, "Purple")
	if a.Bounds.W != 48 || b.Bounds.X-a.Bounds.X != 72 {
		t.Fatal("invalid dimensions did not fall back to the defaults")
	}
}

func TestColorPickerSmallSwatchesScaleTheirOutlines(t *testing.T) {
	for _, size := range []float32{16, 24, 32, 48} {
		for _, state := range []struct {
			name                     string
			shape                    ColorSwatchShape
			custom, focused, invalid bool
		}{
			{name: "rounded", shape: ColorSwatchRounded},
			{name: "square", shape: ColorSwatchSquare},
			{name: "circle", shape: ColorSwatchCircle},
			{name: "custom", custom: true},
			{name: "focused", focused: true},
			{name: "invalid", invalid: true},
		} {
			t.Run(fmt.Sprintf("size=%g/%s", size, state.name), func(t *testing.T) {
				value := ui.NewSignal(DefaultColorOptions()[0].Color)
				if state.custom {
					value.Set(s.Hex("#e11d48"))
				}
				r := colorPickerTester(func() {
					ColorPicker(value, ColorPickerProps{SwatchSize: size, Shape: state.shape, Custom: state.custom, Invalid: state.invalid})
				}, true, 760)
				role, name := ui.RoleRadio, "Blue"
				if state.custom {
					role, name = ui.RoleColorWell, "Custom color"
				}
				if state.focused {
					r.Key(0, ui.KeyTab)
					if !r.Focused(name) {
						t.Fatal("native keyboard focus did not reach the swatch")
					}
				}
				a := choiceAccess(t, r, role, name)
				im := r.Image()
				background := im.RGBAAt(0, 0)
				outermost, painted := 0, 0
				// Measure the actual rasterized outline along its straight middle
				// edge, including antialiasing and a visible keyboard focus ring.
				for distance := 1; distance < 24; distance++ {
					if im.RGBAAt(int(a.Bounds.X)-distance, int(a.Bounds.Y+a.Bounds.H/2)) != background {
						outermost = distance
						painted++
					}
				}
				outset := float32(7)
				if state.focused {
					outset = 11
				}
				limit := int(math.Ceil(float64(size * outset / 48)))
				if outermost == 0 || outermost > limit {
					t.Fatalf("outline extends %d pixels beyond a %g-DIP swatch; want at most %d", outermost, size, limit)
				}
				if !state.focused && painted > int(math.Ceil(float64(size*4/48)))+1 {
					t.Fatalf("outline remains too thick on a %g-DIP swatch: %d painted pixels", size, painted)
				}
			})
		}
	}
}

func TestColorPickerOutlineStaysCenteredAtDisplayScales(t *testing.T) {
	option := DefaultColorOptions()[1]
	value := ui.NewSignal(option.Color)
	r := colorPickerTester(func() {
		ui.Column().Style(s.Padding(.25)).Children(func() {
			ColorPicker(value, ColorPickerProps{Colors: []ColorOption{option}, SwatchSize: 24})
		})
	}, true, 200)
	for _, scale := range []float32{1, 1.25, 1.5, 1.75, 2} {
		t.Run(fmt.Sprintf("scale=%g", scale), func(t *testing.T) {
			r.SetScale(scale)
			b := choiceAccess(t, r, ui.RoleRadio, option.Label).Bounds
			pixels := r.Image()
			background := pixels.RGBAAt(0, 0)
			px := func(dip float32) int { return int(math.Round(float64(dip * scale))) }
			left, right := px(b.X), px(b.X+b.W)
			top, bottom := px(b.Y), px(b.Y+b.H)
			cx, cy := (left+right)/2, (top+bottom)/2
			paintedHorizontal, paintedVertical := false, false
			for distance := 1; distance <= px(6); distance++ {
				leftInk, rightInk := pixels.RGBAAt(left-distance, cy), pixels.RGBAAt(right+distance-1, cy)
				topInk, bottomInk := pixels.RGBAAt(cx, top-distance), pixels.RGBAAt(cx, bottom+distance-1)
				if leftInk != rightInk || topInk != bottomInk {
					t.Fatalf("outline is asymmetric %d pixels from the swatch: left/right %v/%v, top/bottom %v/%v", distance, leftInk, rightInk, topInk, bottomInk)
				}
				paintedHorizontal = paintedHorizontal || leftInk != background
				paintedVertical = paintedVertical || topInk != background
			}
			if !paintedHorizontal || !paintedVertical {
				t.Fatal("selected swatch outline is missing")
			}
		})
	}
}

func TestColorPickerCheckRemainsReadableOnWhiteAndTransparentPresets(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, color := range []s.Color{s.RGB(255, 255, 255), s.Transparent} {
			value := ui.NewSignal(color)
			r := colorPickerTester(func() {
				ColorPicker(value, ColorPickerProps{Colors: []ColorOption{{Color: color, Label: "Pale color"}}})
			}, dark, 320)
			a := choiceAccess(t, r, ui.RoleRadio, "Pale color")
			im, darkPixels := r.Image(), 0
			for y := 12; y < 36; y++ {
				for x := 12; x < 36; x++ {
					p := im.RGBAAt(int(a.Bounds.X)+x, int(a.Bounds.Y)+y)
					if p.R < 50 && p.G < 50 && p.B < 50 {
						darkPixels++
					}
				}
			}
			if darkPixels < 12 {
				t.Fatalf("check lacks contrast: dark=%v color=%v", dark, color)
			}
		}
	}
}
