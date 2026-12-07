package control

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestChoiceSwitchUsesVegaTrackSize(t *testing.T) {
	on := ui.NewSignal(false)
	r := tester(func() { Switch(on, SwitchProps{Label: ""}) })
	switchInfo, ok := r.AccessByRole(ui.RoleSwitch, "")
	if !ok {
		for _, info := range r.AccessAll() {
			if info.Role == ui.RoleSwitch {
				switchInfo, ok = info, true
				break
			}
		}
	}
	if !ok || switchInfo.Bounds.W != 32 || math.Abs(float64(switchInfo.Bounds.H-18.4)) > .01 {
		t.Fatalf("switch track does not use source32×18.4 sizing: %+v", switchInfo.Bounds)
	}
}

func choiceAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	info, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing native %v %q: %+v", role, name, r.AccessAll())
	}
	return info
}

func choiceActivate(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	if err := r.Click(name); err != nil {
		t.Fatal(err)
	}
}

func TestChoiceCheckboxNativeMixedBooleanAndDisabledSemantics(t *testing.T) {
	state, disabled, calls := ui.NewSignal(ui.CheckMixed), ui.NewSignal(false), 0
	var reported []ui.CheckState
	r := tester(func() {
		CheckboxState(state, "Select all", CheckboxProps{Description: "Select every row", Invalid: true,
			OnStateChange: func(current ui.CheckState) { calls++; reported = append(reported, current) }}).Disabled(disabled)
		ui.Button("Continue")
	})
	info := choiceAccess(t, r, ui.RoleCheckBox, "Select all")
	if !info.Mixed || info.Checked || !info.Invalid || info.Description != "Select every row" {
		t.Fatalf("mixed semantics=%+v", info)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	if state.Get() != ui.CheckOn || calls != 1 || !slices.Equal(reported, []ui.CheckState{ui.CheckOn}) {
		t.Fatalf("mixed click did not choose On once: state=%v calls=%v", state.Get(), reported)
	}
	if after := choiceAccess(t, r, ui.RoleCheckBox, "Select all"); !after.Checked || after.Mixed {
		t.Fatalf("On native state=%+v", after)
	}
	r.Key(0, ui.KeySpace)
	if state.Get() != ui.CheckOff || calls != 2 {
		t.Fatal("On activation did not choose Off")
	}
	disabled.Set(true)
	r.Frame()
	choiceActivate(t, r, "Select all")
	if state.Get() != ui.CheckOff || calls != 2 {
		t.Fatal("disabled checkbox still changed")
	}
	if !choiceAccess(t, r, ui.RoleCheckBox, "Select all").Disabled {
		t.Fatal("disabled mixed checkbox lost native state")
	}
	checked, mixed, boolCalls := ui.NewSignal(false), true, 0
	r = tester(func() {
		Checkbox(checked, "Legacy mixed", CheckboxProps{Indeterminate: mixed, OnCheckedChange: func(on bool) { boolCalls++; mixed = false }})
	})
	choiceActivate(t, r, "Legacy mixed")
	if !checked.Get() || mixed || boolCalls != 1 || choiceAccess(t, r, ui.RoleCheckBox, "Legacy mixed").Mixed {
		t.Fatal("legacy controlled mixed flag could not transition through its callback")
	}
}

func TestChoiceSwitchSizesDirectionColorsAndNoIdle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, size := range []Size{DefaultSize, Small} {
				t.Run(fmt.Sprintf("dark=%v/rtl=%v/size=%d", dark, rtl, size), func(t *testing.T) {
					on, calls := ui.NewSignal(false), 0
					var tokens *theme.Tokens
					appearance := theme.LightMode
					if dark {
						appearance = theme.DarkMode
					}
					controller := theme.Controller{Mode: appearance}
					r := ui.NewTesterWith(func() {
						controller.Apply()
						tokens = theme.TokensOf()
						root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background))
						if rtl {
							root.Direction(ui.RightToLeft)
						}
						root.Children(func() {
							Switch(on, SwitchProps{Size: size, OnCheckedChange: func(bool) { calls++ }}).Label("Power")
						})
					}, 240, 100, ui.TesterOptions{ReduceMotion: true})
					info := choiceAccess(t, r, ui.RoleSwitch, "Power")
					width, height, inset := float32(32), float32(18.4), float32(9)
					if size == Small {
						width, height, inset = 24, 14, 7
					}
					if info.Bounds.W != width || math.Abs(float64(info.Bounds.H-height)) > .01 {
						t.Fatalf("wrong switch size: %+v", info.Bounds)
					}
					knobX := inset
					if rtl {
						knobX = width - inset
					}
					assertColor := func(x float32, expected s.Color) {
						t.Helper()
						p := r.Image().RGBAAt(int(info.Bounds.X+x), int(info.Bounds.Y+height/2))
						if p.R != expected.R || p.G != expected.G || p.B != expected.B {
							t.Fatalf("knob color at%g=%v want%v", x, p, expected)
						}
					}
					knob := tokens.Background
					if dark {
						knob = tokens.Foreground
					}
					assertColor(knobX, knob)
					choiceActivate(t, r, "Power")
					if !on.Get() || calls != 1 || !choiceAccess(t, r, ui.RoleSwitch, "Power").Checked {
						t.Fatal("switch did not update native checked state once")
					}
					if dark {
						knob = tokens.PrimaryForeground
					}
					assertColor(width-knobX, knob)
					assertColor(knobX, tokens.Primary)
					r.Frame()
					if r.FrameRequested() {
						t.Fatal("reduced-motion switch kept invalidating")
					}
				})
			}
		}
	}
}

func choiceWhiteKnobCenter(r *ui.Tester, bounds ui.Rect) float32 {
	total, count := float32(0), float32(0)
	for x := 1; x < int(bounds.W)-1; x++ {
		pixel := r.Image().RGBAAt(int(bounds.X)+x, int(bounds.Y+bounds.H/2))
		if pixel.R >= 248 && pixel.G >= 248 && pixel.B >= 248 {
			total, count = total+float32(x), count+1
		}
	}
	return total / max(1, count)
}

func TestChoiceSwitchReversalAndLiveDirectionStayInsideTrack(t *testing.T) {
	on := ui.NewSignal(false)
	r := tester(func() { Switch(on, SwitchProps{}).Label("Power") })
	bounds := choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds
	start := choiceWhiteKnobCenter(r, bounds)
	choiceActivate(t, r, "Power")
	r.Advance(35 * time.Millisecond)
	mid := choiceWhiteKnobCenter(r, bounds)
	if mid <= start+1 || mid >= 23.5 {
		t.Fatalf("switch did not animate to the right: start=%g middle=%g", start, mid)
	}
	choiceActivate(t, r, "Power")
	r.Advance(35 * time.Millisecond)
	reversed := choiceWhiteKnobCenter(r, bounds)
	if reversed >= mid {
		t.Fatalf("switch did not reverse from current position: mid=%g reverse=%g", mid, reversed)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reversed switch never settled")
	}
	on.Set(true)
	r.Frame()
	r.Advance(time.Second)
	r.SetDirection(ui.RightToLeft)
	bounds = choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds
	if center := choiceWhiteKnobCenter(r, bounds); center < 6 || center > 11 {
		t.Fatalf("live direction mirrored layout but not thumb offset: %g", center)
	}
}

func TestChoiceRadioGroupOrientationNoLoopRichLabelsAndChanges(t *testing.T) {
	for _, orientation := range []ui.Orientation{ui.Horizontal, ui.Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			selected, changes := ui.NewSignal("one"), 0
			var callback []string
			r := tester(func() {
				group := RadioGroup(selected, RadioGroupProps{Label: "Storage", Orientation: orientation, NoLoop: true, Options: []Option{
					{Value: "one", Label: "One", Description: "First plan"}, {Value: "disabled", Label: "Disabled", Disabled: true}, {Value: "two", Label: "Two", Description: "Second plan"},
				}, OnValueChange: func(value string) { callback = append(callback, value) }})
				group.OnChange(func() {
					changes++
				})
				ui.Button("After radios")
			})
			g := choiceAccess(t, r, ui.RoleRadioGroup, "Storage")
			if g.Vertical != (orientation == ui.Vertical) || g.Horizontal != (orientation == ui.Horizontal) {
				t.Fatalf("group orientation=%+v", g)
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("One") {
				t.Fatal("radio group did not enter at its selected option")
			}
			next, previous, orthogonal := ui.KeyRight, ui.KeyLeft, ui.KeyDown
			if orientation == ui.Vertical {
				next, previous, orthogonal = ui.KeyDown, ui.KeyUp, ui.KeyRight
			}
			r.Key(0, orthogonal)
			if selected.Get() != "one" {
				t.Fatal("orthogonal key changed the explicit axis")
			}
			r.Key(0, previous)
			if selected.Get() != "one" || !r.Focused("One") {
				t.Fatal("NoLoop wrapped before the first enabled option")
			}
			r.Key(0, next)
			if selected.Get() != "two" || !r.Focused("Two") || changes != 1 || !slices.Equal(callback, []string{"two"}) {
				t.Fatalf("native disabled skip/change=%q changes=%d calls=%v", selected.Get(), changes, callback)
			}
			r.Key(0, next)
			if selected.Get() != "two" || changes != 1 {
				t.Fatal("NoLoop wrapped after the last option")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After radios") {
				t.Fatal("radio group added extra Tab stops")
			}
			if choiceAccess(t, r, ui.RoleRadio, "Two").Description != "Second plan" {
				t.Fatal("rich option lost native description")
			}
		})
	}
}

func TestChoiceToggleGroupVerticalRTLLoopAndImmediateMultiple(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("vertical=%v/rtl=%v", vertical, rtl), func(t *testing.T) {
				selected := testSignalValue([]string{})
				var calls [][]string
				options := []Option{{Value: "one", Label: "One"}, {Value: "off", Label: "Off", Disabled: true}, {Value: "two", Label: "Two"}}
				r := tester(func() {
					wrapper := ui.Column()
					if rtl {
						wrapper.Direction(ui.RightToLeft)
					}
					wrapper.Children(func() {
						ToggleGroup(selected, ToggleGroupProps{Items: options, Label: "Formatting", Multiple: true, Vertical: vertical, NoLoop: true,
							OnValueChange: func(value []string) { calls = append(calls, value) }})
					})
					ui.Button("After toggles")
				})
				r.Key(0, ui.KeyTab)
				next, previous := ui.KeyRight, ui.KeyLeft
				if rtl {
					next, previous = previous, next
				}
				if vertical {
					next, previous = ui.KeyDown, ui.KeyUp
				}
				r.Key(0, previous)
				if !r.Focused("One") {
					t.Fatal("NoLoop wrapped to the last toggle")
				}
				r.Key(0, ui.KeySpace)
				r.Key(0, next)
				if !r.Focused("Two") || !slices.Equal(selected.Get(), []string{"one"}) {
					t.Fatal("focus arrows selected a toggle or did not skip disabled")
				}
				r.Key(0, ui.KeySpace)
				if !slices.Equal(selected.Get(), []string{"one", "two"}) || len(calls) != 2 || !slices.Equal(calls[1], selected.Get()) {
					t.Fatalf("multiple updates=%v callback=%v", selected.Get(), calls)
				}
				r.Key(0, next)
				if !r.Focused("Two") {
					t.Fatal("NoLoop wrapped to the first toggle")
				}
				r.Key(0, ui.KeyTab)
				if !r.Focused("After toggles") {
					t.Fatal("toggle group did not remain one Tab stop")
				}
			})
		}
	}
}

func TestChoiceFieldInvalidVisualScopeAndNativeState(t *testing.T) {
	on, other := ui.NewSignal(false), ui.NewSignal(false)
	r := tester(func() {
		Field(FieldProps{Label: "Required acceptance", Error: "Accept to continue"}, func() ui.Element { return Checkbox(on, "", CheckboxProps{}) })
		Checkbox(other, "Outside field", CheckboxProps{})
	})
	field := choiceAccess(t, r, ui.RoleCheckBox, "Required acceptance")
	outside := choiceAccess(t, r, ui.RoleCheckBox, "Outside field")
	if !field.Invalid || outside.Invalid {
		t.Fatal("choice invalid state did not honor the enclosing field scope")
	}
	pixel := r.Image().RGBAAt(int(field.Bounds.X+8), int(field.Bounds.Y-2))
	if pixel.R <= pixel.G+15 {
		t.Fatalf("field metadata changed after construction but its choice ring did not: %v", pixel)
	}
}

func TestChoiceEmptyCallbacksAndStaticVisualsPreserveSiblingIdentity(t *testing.T) {
	for _, which := range []string{"checkbox", "radio", "switch", "toggle", "radio-group", "toggle-group"} {
		t.Run(which, func(t *testing.T) {
			show, on, selected, text := false, ui.NewSignal(false), ui.NewSignal("one"), ui.NewSignal("Draft")
			values := testSignalValue([]string{})
			r := tester(func() {
				content := func() {
					if show {
						ui.Button("Visual only button")
					}
				}
				switch which {
				case "checkbox":
					Checkbox(on, "Choice", CheckboxProps{Content: content})
				case "radio":
					RadioWith(selected, "one", "Choice", RadioProps{Content: content})
				case "switch":
					Switch(on, SwitchProps{Label: "Choice", Content: content})
				case "toggle":
					Toggle(on, "Choice", ToggleProps{Content: content})
				case "radio-group":
					RadioGroup(selected, RadioGroupProps{Options: []Option{{Value: "one", Label: "Choice"}}, ItemContent: func(_ Option, _ func() bool) { content() }})
				case "toggle-group":
					ToggleGroup(values, ToggleGroupProps{Items: []Option{{Value: "one", Label: "Choice"}}, ItemContent: func(_ Option, _ func() bool) { content() }})
				}
				ui.TextInput(text).Label("Following editor")
				ui.Button("Following action")
			})
			choiceActivate(t, r, "Following editor")
			show = true
			r.Frame()
			if !r.Focused("Following editor") {
				t.Fatal("empty callback leaked its key into the following editor")
			}
			if _, visible := r.AccessByRole(ui.RoleButton, "Visual only button"); visible {
				t.Fatal("visual label created a nested accessible button")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("Following action") {
				t.Fatal("visual label created a hidden keyboard stop")
			}
		})
	}
}

func TestChoiceJoinedToggleGeometryAndSelectedPixels(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprint(vertical), func(t *testing.T) {
			selected := testSignalValue([]string{"one"})
			zero := float32(0)
			var muted s.Color
			r := tester(func() {
				muted = theme.TokensOf().Muted
				ToggleGroup(selected, ToggleGroupProps{Label: "Joined", Vertical: vertical, Outline: true, Spacing: &zero, Items: []Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}})
			})
			a, b := choiceAccess(t, r, ui.RoleToggleButton, "One"), choiceAccess(t, r, ui.RoleToggleButton, "Two")
			if vertical && math.Abs(float64(a.Bounds.Y+a.Bounds.H-b.Bounds.Y)) > .01 || !vertical && math.Abs(float64(a.Bounds.X+a.Bounds.W-b.Bounds.X)) > .01 {
				t.Fatalf("joined gap remained: a=%+v b=%+v", a.Bounds, b.Bounds)
			}
			p := r.Image().RGBAAt(int(a.Bounds.X+4), int(a.Bounds.Y+a.Bounds.H/2))
			if p != (color.RGBA{R: muted.R, G: muted.G, B: muted.B, A: muted.A}) {
				t.Fatalf("pressed toggle does not use muted: %v want %v", p, muted)
			}
		})
	}
}

func TestChoiceDefaultToggleIconSizeAndActualHoverFill(t *testing.T) {
	on := ui.NewSignal(false)
	var muted s.Color
	r := ui.NewTesterWith(func() {
		theme.Apply()
		muted = theme.TokensOf().Muted
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.RGB(180, 200, 220))).Children(func() {
			Toggle(on, "", ToggleProps{Label: "Format", Icon: check})
		})
	}, 160, 100, ui.TesterOptions{ReduceMotion: true})
	info := choiceAccess(t, r, ui.RoleToggleButton, "Format")
	if info.Bounds.W != 36 || info.Bounds.H != 36 {
		t.Fatalf("default icon toggle has an unsolicited border affecting source36DIP geometry: %+v", info.Bounds)
	}
	r.MoveTo(ui.Point{X: info.Bounds.X + 4, Y: info.Bounds.Y + 18})
	color := r.Image().RGBAAt(int(info.Bounds.X+4), int(info.Bounds.Y+18))
	if color.R != muted.R || color.G != muted.G || color.B != muted.B {
		t.Fatalf("default toggle hover did not actually paint muted: %v want%v", color, muted)
	}
}

func TestToggleVegaFillAndFeedbackMotion(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			var selected *ui.Signal[[]string] = testSignalValue(*new([]string))
			pressed, invalid := ui.NewSignal(false), ui.NewSignal(false)
			white := color.RGBA{255, 255, 255, 255}
			muted := color.RGBA{0, 128, 0, 255}
			r := ui.NewTester(func() {
				tokens := theme.Preset("blue", false)
				tokens.Muted = s.RGB(muted.R, muted.G, muted.B)
				tokens.Ring, tokens.Destructive = s.RGB(255, 0, 0), s.RGB(0, 0, 255)
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Background(s.RGB(255, 255, 255))).Children(func() {
					if grouped {
						ToggleGroup(selected, ToggleGroupProps{InvalidSource: invalid.Get, Items: []Option{{Value: "tool", Label: "Tool"}},
							ItemContent: func(Option, func() bool) {}})
					} else {
						Toggle(pressed, "Tool", ToggleProps{InvalidSource: invalid.Get, Content: func() {}})
					}
				})
			}, 160, 90)
			bounds := choiceAccess(t, r, ui.RoleToggleButton, "Tool").Bounds
			x, y := int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2)
			fill := func() color.RGBA { return r.Image().RGBAAt(x, y) }
			ring := func() color.RGBA { return r.Image().RGBAAt(x, int(bounds.Y)-1) }
			r.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
			if got := fill(); got != muted {
				t.Errorf("first hover frame = %v, want %v", got, muted)
			}
			r.MoveTo(ui.Point{X: 5, Y: 5})
			{
				next1 := []string{"tool"}
				selected.Set(next1)
				pressed.Set(true)
			}
			r.Frame()
			if got := fill(); got != muted || !choiceAccess(t, r, ui.RoleToggleButton, "Tool").Checked {
				t.Errorf("first pressed frame = %v, want %v with native pressed state", got, muted)
			}
			{
				next0 := false
				pressed.Set(next0)
				selected.Set(nil)
			}
			r.Frame()
			if got := fill(); got != white {
				t.Errorf("first released frame = %v, want %v", got, white)
			}
			r.Key(0, ui.KeyTab)
			r.Advance(70 * time.Millisecond)
			middle := ring()
			r.Advance(160 * time.Millisecond)
			focus := ring()
			if middle.R != 255 || middle.G <= focus.G || middle.G >= 255 || focus.G >= 200 {
				t.Errorf("focus ring has no intermediate frame: middle=%v end=%v", middle, focus)
			}
			invalid.Set(true)
			r.Frame()
			r.Advance(70 * time.Millisecond)
			invalidMiddle := ring()
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			invalidEnd := ring()
			if invalidMiddle == focus || invalidMiddle == invalidEnd || invalidEnd.B != 255 || invalidEnd.R != invalidEnd.G || invalidEnd.R >= 255 {
				t.Errorf("invalid ring did not replace focus or settle: focus=%v middle=%v end=%v", focus, invalidMiddle, invalidEnd)
			}
			r.ClickAt(ui.Point{X: 5, Y: 5})
			if got := ring(); got != invalidEnd || r.FrameRequested() {
				t.Errorf("blur changed the invalid ring or kept redrawing: before=%v after=%v pending=%t", invalidEnd, got, r.FrameRequested())
			}
		})
	}
}

func TestToggleVegaInvalidOutlineUsesDarkBorderAlpha(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%t", dark), func(t *testing.T) {
			var pressed *ui.Signal[bool] = ui.NewSignal(false)
			var selected *ui.Signal[[]string] = testSignalValue(*new([]string))
			white, red := s.RGB(255, 255, 255), s.RGB(255, 0, 0)
			alpha := float32(1)
			if dark {
				alpha = .5
			}
			r := ui.NewTesterWith(func() {
				tokens := theme.Preset("blue", dark)
				tokens.Destructive = red
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Background(white)).Children(func() {
					Toggle(pressed, "Standalone", ToggleProps{Outline: true, Invalid: true, Content: func() {}})
					ToggleGroup(selected, ToggleGroupProps{Outline: true, Invalid: true, Items: []Option{{Value: "grouped", Label: "Grouped"}},
						ItemContent: func(Option, func() bool) {}})
					ui.Box().Style(s.Width(36), s.Height(36), s.BorderWidth(1), s.BorderColor(red.Alpha(alpha)), s.Radius(tokens.RadiusMD())).Role(ui.RoleGroup).Label("Reference")
				})
			}, 160, 190, ui.TesterOptions{ReduceMotion: true})
			pixel := func(a ui.AccessInfo) color.RGBA {
				return r.Image().RGBAAt(int(a.Bounds.X+a.Bounds.W/2), int(a.Bounds.Y))
			}
			want := pixel(choiceAccess(t, r, ui.RoleGroup, "Reference"))
			for _, label := range []string{"Standalone", "Grouped"} {
				if got := pixel(choiceAccess(t, r, ui.RoleToggleButton, label)); got != want {
					t.Errorf("%s invalid border = %v, want %v", label, got, want)
				}
			}
		})
	}
}

func TestJoinedOutlineToggleGroupPaintsOneShadowAndKeepsFocusRing(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			var selected *ui.Signal[[]string] = testSignalValue(*new([]string))
			spacing := ui.NewSignal(float32(0))
			white := s.RGB(255, 255, 255)
			r := ui.NewTesterWith(func() {
				tokens := theme.Preset("blue", false)
				tokens.Background, tokens.Input, tokens.Ring = white, white, s.RGB(255, 0, 0)
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(25), s.Background(white)).Children(func() {
					ToggleGroup(selected, ToggleGroupProps{
						Label: "Tools", Vertical: direction == "vertical", Outline: true, SpacingSource: spacing.Get,
						Items:       []Option{{Value: "a", Label: "Tool A"}, {Value: "b", Label: "Tool B"}},
						ItemContent: func(Option, func() bool) {},
					})
				})
			}, 160, 160, ui.TesterOptions{ReduceMotion: true})
			if direction == "RTL" {
				r.SetDirection(ui.RightToLeft)
			}
			group := choiceAccess(t, r, ui.RoleGroup, "Tools").Bounds
			x, y := int(group.X+group.W/2), int(group.Y+group.H/2)
			image := r.Image()
			for offset := -2; offset <= 2; offset++ {
				px, py := x+offset, y
				if direction == "vertical" {
					px, py = x, y+offset
				}
				if pixel := image.RGBAAt(px, py); pixel != (color.RGBA{255, 255, 255, 255}) {
					t.Fatalf("joined seam at %d,%d contains an item shadow: %v", px, py, pixel)
				}
			}
			if pixel := image.RGBAAt(x, int(group.Y+group.H)); pixel.R >= 255 || pixel.R != pixel.G || pixel.R != pixel.B {
				t.Fatalf("group outer shadow is missing or tinted: %v", pixel)
			}
			r.Key(0, ui.KeyTab)
			first := choiceAccess(t, r, ui.RoleToggleButton, "Tool A")
			pixel := r.Image().RGBAAt(int(first.Bounds.X+first.Bounds.W/2), int(first.Bounds.Y)-1)
			if !first.Focused || pixel.R < 245 || pixel.G >= 240 || pixel.B >= 240 {
				t.Fatalf("joined button lost its own focus ring: focus=%t pixel=%v", first.Focused, pixel)
			}
			r.ClickAt(ui.Point{X: 10, Y: 10})
			spacing.Set(8)
			r.Frame()
			group = choiceAccess(t, r, ui.RoleGroup, "Tools").Bounds
			first = choiceAccess(t, r, ui.RoleToggleButton, "Tool A")
			x, y = int(group.X+group.W/2), int(group.Y+group.H/2)
			if direction != "vertical" {
				y = int(group.Y + group.H)
			}
			image = r.Image()
			if gap := image.RGBAAt(x, y); gap != (color.RGBA{255, 255, 255, 255}) {
				t.Fatalf("separate items retained a group shadow in their gap: %v", gap)
			}
			if outside := image.RGBAAt(int(first.Bounds.X+first.Bounds.W/2), int(first.Bounds.Y+first.Bounds.H)); outside.R >= 255 {
				t.Fatal("separate outline button lost its own shadow")
			}
		})
	}
}

func TestToggleGroupItemsKeepTheirIntrinsicWidthUnderConstraint(t *testing.T) {
	var selected *ui.Signal[[]string] = testSignalValue(*new([]string))
	constrained := false
	r := tester(func() {
		group := ToggleGroup(selected, ToggleGroupProps{
			Items: []Option{{Value: "left", Label: "Align left with the page"}, {Value: "right", Label: "Align right with the page"}},
		})
		if constrained {
			group.Style(s.Width(130))
		}
	})
	widths := func() [2]float32 {
		return [2]float32{
			choiceAccess(t, r, ui.RoleToggleButton, "Align left with the page").Bounds.W,
			choiceAccess(t, r, ui.RoleToggleButton, "Align right with the page").Bounds.W,
		}
	}
	natural := widths()
	constrained = true
	r.Frame()
	if got := widths(); natural[0]+natural[1] <= 130 || got != natural {
		t.Fatalf("width constraint shrank the buttons: natural=%v constrained=%v", natural, got)
	}
}

func TestChoiceStableOptionIdentityKeepsNativeFocusAcrossReorder(t *testing.T) {
	for _, toggles := range []bool{false, true} {
		t.Run(fmt.Sprint(toggles), func(t *testing.T) {
			value, selected := ui.NewSignal("two"), testSignalValue([]string{"two"})
			items := testSignalValue([]Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}, {Value: "three", Label: "Three"}})
			r := tester(func() {
				if toggles {
					ToggleGroup(selected, ToggleGroupProps{ItemsSource: items.Get})
				} else {
					RadioGroup(value, RadioGroupProps{OptionsSource: items.Get, Orientation: ui.Horizontal})
				}
			})
			choiceActivate(t, r, "Two")
			list := items.Peek()
			items.Set([]Option{list[2], list[1], list[0]})
			r.Frame()
			if !r.Focused("Two") {
				t.Fatal("reordering option values lost native focus")
			}
			r.Key(0, ui.KeyRight)
			if !r.Focused("One") || !toggles && value.Get() != "one" {
				t.Fatalf("reordered native focus group used stale index: radio=%q", value.Get())
			}
		})
	}
}

func TestChoiceDisabledAncestorSuppressesNativeEventsAndCallbacks(t *testing.T) {
	disabled, on, checked, radio := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("one")
	selected, calls := testSignalValue([]string{}), 0
	r := tester(func() {
		ui.Column().Disabled(disabled).Children(func() {
			Checkbox(checked, "Acceptance", CheckboxProps{OnCheckedChange: func(bool) { calls++ }})
			Switch(on, SwitchProps{Label: "Power", OnCheckedChange: func(bool) { calls++ }})
			RadioGroup(radio, RadioGroupProps{Options: []Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}, OnValueChange: func(string) { calls++ }})
			ToggleGroup(selected, ToggleGroupProps{Items: []Option{{Value: "bold", Label: "Bold"}}, OnValueChange: func([]string) { calls++ }})
		})
	})
	for _, name := range []string{"Acceptance", "Power", "Two", "Bold"} {
		choiceActivate(t, r, name)
	}
	if checked.Get() || on.Get() || radio.Get() != "one" || len(selected.Get()) != 0 || calls != 0 {
		t.Fatal("choice child ignored its disabled ancestor")
	}
	disabled.Set(false)
	r.Frame()
	for _, name := range []string{"Acceptance", "Power", "Two", "Bold"} {
		choiceActivate(t, r, name)
	}
	if !checked.Get() || !on.Get() || radio.Get() != "two" || !slices.Equal(selected.Get(), []string{"bold"}) || calls != 4 {
		t.Fatalf("re-enabled controls did not deliver one event each: checked=%v on=%v radio=%q values=%v calls=%d", checked.Get(), on.Get(), radio.Get(), selected.Get(), calls)
	}
}

func TestChoiceSwitchCancelAndDynamicReducedMotionSettle(t *testing.T) {
	on, calls := ui.NewSignal(false), 0
	r := tester(func() {
		Switch(on, SwitchProps{OnCheckedChange: func(bool) { calls++ }}).Label("Power")
	})
	bounds := choiceAccess(t, r, ui.RoleSwitch, "Power").Bounds
	r.Press(ui.Point{X: bounds.X + 16, Y: bounds.Y + 9}, 0)
	r.CancelPress()
	if on.Get() || calls != 0 {
		t.Fatal("cancelled native pointer press toggled the switch")
	}
	choiceActivate(t, r, "Power")
	r.Advance(35 * time.Millisecond)
	if !r.FrameRequested() {
		t.Fatal("normal switch feedback did not animate")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Frame()
	if !on.Get() || calls != 1 || r.FrameRequested() {
		t.Fatalf("enabling reduced motion did not settle an active switch: on=%v calls=%d pending=%v center=%g", on.Get(), calls, r.FrameRequested(), choiceWhiteKnobCenter(r, bounds))
	}
	if center := choiceWhiteKnobCenter(r, bounds); center < 21 || center > 25 {
		t.Fatalf("reduced-motion switch stopped before its target: %g", center)
	}
}

func TestChoiceRadioUsesFilledSelectedIndicator(t *testing.T) {
	selected := ui.NewSignal("go")
	var foreground s.Color
	r := tester(func() {
		foreground = theme.TokensOf().PrimaryForeground
		Radio(selected, "go", "Go", false)
	})
	radio, ok := r.AccessByRole(ui.RoleRadio, "Go")
	if !ok {
		t.Fatal("missing native radio")
	}
	pixel := r.Image().RGBAAt(int(radio.Bounds.X+8), int(radio.Bounds.Y+radio.Bounds.H/2))
	if pixel.R != foreground.R || pixel.G != foreground.G || pixel.B != foreground.B {
		t.Fatalf("selected radio center does not use primaryforeground: %v want %v", pixel, foreground)
	}
}

func TestChoiceToggleGroupReportsSameEventChange(t *testing.T) {
	selected := testSignalValue([]string{})
	var events [][]string
	r := tester(func() {
		group := ToggleGroup(selected, ToggleGroupProps{Items: []Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}}})
		group.OnChange(func() {
			events = append(events, slices.Clone(selected.Get()))
		})
	})
	if err := r.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || !slices.Equal(events[0], []string{"bold"}) {
		t.Fatalf("group did not publish current caller state in event frame: events=%v selected=%v", events, selected.Get())
	}
	r.Frame()
	if len(events) != 1 {
		t.Fatal("repaint repeated a toggle change")
	}
}
