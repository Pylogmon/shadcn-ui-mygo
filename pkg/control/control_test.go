package control

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func tester(view func()) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20), style.Gap(12)).Children(func() { view() })
	}, 400, 360)
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
}

func TestFocusRingPreferenceOnlyChangesComponentPainting(t *testing.T) {
	settings := ui.NewSignal(theme.Controller{})
	tt := ui.NewTesterWith(func() {
		theme.BindController(settings)
		ui.Column().Style(style.Padding(16), style.Gap(16)).Children(func() {
			ui.Button("MyGo button")
			Button("Component button", ButtonProps{Variant: Outline})
		})
	}, 220, 140, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{HighContrast: true}})
	unfocused := tt.Image()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("MyGo button") || !slices.Equal(tt.Image().Pix, unfocused.Pix) {
		t.Fatal("MyGo button should take keyboard focus without painting a focus ring")
	}
	tt.Key(0, ui.KeyTab)
	focused := tt.Image()
	if !tt.Focused("Component button") || slices.Equal(focused.Pix, unfocused.Pix) {
		t.Fatal("component focus ring did not paint")
	}
	settings.Set(theme.Controller{DisableFocusRings: true})
	tt.Frame()
	if !tt.Focused("Component button") || !slices.Equal(tt.Image().Pix, unfocused.Pix) {
		t.Fatal("disabling component focus rings should preserve focus and remove the ring")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("MyGo button") || !slices.Equal(tt.Image().Pix, unfocused.Pix) {
		t.Fatal("MyGo ring should stay hidden when component rings are disabled")
	}
	settings.Set(theme.Controller{})
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Component button") || !slices.Equal(tt.Image().Pix, focused.Pix) {
		t.Fatal("enabling component focus rings should restore the original ring")
	}
}

func TestCheckboxSwitchAndDisabled(t *testing.T) {
	var (
		checked  *ui.Signal[bool] = ui.NewSignal(false)
		disabled *ui.Signal[bool] = ui.NewSignal(false)
		on       *ui.Signal[bool] = ui.NewSignal(false)
	)
	tt := tester(func() {
		Checkbox(checked, "Accept terms", CheckboxProps{})
		Checkbox(disabled, "Unavailable", CheckboxProps{Disabled: true})
		Switch(on, SwitchProps{Label: "Airplane mode"})
	})
	click(t, tt, "Accept terms")
	if !checked.Get() {
		t.Fatal("checkbox label did not change controlled state")
	}
	box, ok := tt.AccessByRole(ui.RoleCheckBox, "Accept terms")
	if !ok || !box.Checked {
		t.Fatal("checkbox did not report checked accessibility state")
	}
	click(t, tt, "Unavailable")
	if disabled.Get() {
		t.Fatal("disabled checkbox changed")
	}
	if !tt.HasText("Airplane mode") {
		t.Fatal("switch label is not visible")
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "Airplane mode")
	if !ok {
		t.Fatal("switch missing accessible label")
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	tt.Frame()
	if !on.Get() {
		t.Fatal("switch did not toggle")
	}
}

func TestTextInputTypingAndReadOnly(t *testing.T) {
	value := ui.NewSignal("")
	readOnly := ui.NewSignal("Locked")
	tt := tester(func() {
		Input(value, InputProps{Label: "Name", Placeholder: "Your name"}).Style(style.Width(240))
		Input(readOnly, InputProps{Label: "Read only", ReadOnly: true}).Style(style.Width(240))
	})
	field, ok := tt.AccessByRole(ui.RoleTextField, "Name")
	if !ok {
		t.Fatal("missing text field")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 8, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("Ada")
	if value.Get() != "Ada" {
		t.Fatalf("typed value = %q", value.Get())
	}
	fixed, _ := tt.AccessByRole(ui.RoleTextField, "Read only")
	tt.ClickAt(ui.Point{X: fixed.Bounds.X + 8, Y: fixed.Bounds.Y + fixed.Bounds.H/2})
	tt.Type(" changed")
	if readOnly.Get() != "Locked" {
		t.Fatalf("read-only field changed: %q", readOnly.Get())
	}
}

func TestSelectKeyboardSkipsDisabled(t *testing.T) {
	value := ui.NewSignal("")
	tt := tester(func() {
		Select(value, SelectProps{Placeholder: "Pick framework", Options: []Option{
			{Value: "go", Label: "Go"}, {Value: "off", Label: "Unavailable", Disabled: true}, {Value: "rust", Label: "Rust"},
		}}).Style(style.Width(240))
	})
	click(t, tt, "Pick framework")
	if !tt.HasText("Rust") {
		t.Fatal("select popup missing options")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	tt.Frame()
	if value.Get() != "rust" {
		t.Fatalf("keyboard selected %q, want rust (skip disabled)", value.Get())
	}
	if tt.HasText("Go") {
		t.Fatal("select popup did not close")
	}
}

func TestRadioAndSliderKeyboard(t *testing.T) {
	selected := ui.NewSignal("go")
	value := ui.NewSignal(20.0)
	tt := tester(func() {
		RadioGroup(selected, RadioGroupProps{Label: "Language", Options: []Option{
			{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"},
		}})
		Slider(value, SliderProps{Min: 0, Max: 100, Step: 10, Label: "Volume"}).Style(style.Width(240))
	})
	click(t, tt, "Go")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if selected.Get() != "rust" {
		t.Fatalf("radio arrows selected %q", selected.Get())
	}
	slider, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatal("missing slider")
	}
	tt.ClickAt(ui.Point{X: slider.Bounds.X + slider.Bounds.W/2, Y: slider.Bounds.Y + slider.Bounds.H/2})
	tt.Key(0, ui.KeyEnd)
	if value.Get() != 100 {
		t.Fatalf("slider End value = %v", value.Get())
	}
	tt.Key(0, ui.KeyLeft)
	if value.Get() != 90 {
		t.Fatalf("slider Left step value = %v", value.Get())
	}
}

func TestToggleGroupControlledSelection(t *testing.T) {
	selected := testSignalValue([]string{})
	tt := tester(func() {
		ToggleGroup(selected, ToggleGroupProps{Items: []Option{
			{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"},
		}})
	})
	click(t, tt, "Bold")
	if !slices.Equal(selected.Get(), []string{"bold"}) {
		t.Fatalf("first selection %v", selected.Get())
	}
	click(t, tt, "Italic")
	if !slices.Equal(selected.Get(), []string{"italic"}) {
		t.Fatalf("single selection %v", selected.Get())
	}
	click(t, tt, "Italic")
	if len(selected.Get()) != 0 {
		t.Fatalf("toggle off selection %v", selected.Get())
	}
}

func TestOTPFiltersAndCompletesOnce(t *testing.T) {
	value, completed := ui.NewSignal(""), ""
	calls := 0
	tt := tester(func() {
		InputOTP(value, InputOTPProps{Length: 4, DigitsOnly: true, OnComplete: func(s string) { completed = s; calls++ }})
	})
	field, ok := tt.AccessByRole(ui.RoleTextField, "One-time code")
	if !ok {
		t.Fatal("OTP missing native text editor")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 8, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Type("1a2")
	tt.Frame()
	if value.Get() != "12" {
		t.Fatalf("OTP filtered to %q", value.Get())
	}
	tt.Type("34")
	tt.Frame()
	tt.Frame()
	if completed != "1234" || calls != 1 {
		t.Fatalf("OTP complete = %q (%d calls)", completed, calls)
	}
	// A pasted code may include separators; filter before applying the length limit.
	value.Set("")
	tt.Frame()
	tt.Type("12-34 56")
	tt.Frame()
	if value.Get() != "1234" {
		t.Fatalf("OTP with separators filtered to %q, want 1234", value.Get())
	}
}
