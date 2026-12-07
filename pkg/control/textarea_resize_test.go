package control

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/layouttest"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func textareaResizeAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	e, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q", role, label)
	}
	return e
}

func textareaResizeTester(value *ui.Signal[string], p *TextareaProps, resize *TextareaResizeProps, rtl bool, changed *int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		root := ui.Column().Style(s.Width(360), s.Padding(20), s.Gap(12))
		if rtl {
			root.Direction(ui.RightToLeft)
		}
		root.Children(func() {
			parts := TextareaWith(value, *p, *resize)
			if changed != nil {
				parts.Root.OnChange(func() { *changed++ })
			}
		})
	}, 500, 500)
}

func TestTextareaResizeAutoDragCaptureAndCancelRestore(t *testing.T) {
	value := ui.NewSignal(strings.Repeat("A native line\n", 6) + "Last line")
	state := ui.NewSignal(TextareaResizeState{})
	p := TextareaProps{Label: "Notes"}
	var heights []float32
	resize := TextareaResizeProps{State: state, MaxHeight: 360, OnResize: func(height float32) { heights = append(heights, height) }}
	changed := 0
	r := textareaResizeTester(value, &p, &resize, false, &changed)
	initial := textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	if state.Get().Height != 0 || initial.H <= 64 || h.Now != float64(initial.H) {
		t.Fatalf("auto sizing/AX state=%g field=%+v splitter=%+v", state.Get().Height, initial, h)
	}
	x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 100, Y: y + 50})
	if math.Abs(float64(state.Get().Height-initial.H-50)) > .25 {
		t.Fatalf("captured resize=%g start=%g", state.Get().Height, initial.H)
	}
	r.CancelPress()
	if state.Get().Height != 0 || textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != initial.H {
		t.Fatalf("cancel did not restore auto: %g", state.Get().Height)
	}
	if len(heights) != 2 || heights[0] != initial.H+50 || heights[1] != 0 || changed != 2 {
		t.Fatalf("resize/cancel callbacks=%v Changed=%d", heights, changed)
	}
	h = textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	x, y = h.Bounds.X+8, h.Bounds.Y+8
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 200, Y: y + 1000})
	r.Release(ui.Point{X: x + 200, Y: y + 1000})
	if state.Get().Height != 360 || textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 360 {
		t.Fatalf("capture/max=%g", state.Get().Height)
	}
	n := len(heights)
	r.MoveTo(ui.Point{X: x, Y: y - 100})
	r.Frame()
	if state.Get().Height != 360 || len(heights) != n {
		t.Fatal("release retained active capture")
	}
}

func TestTextareaResizeNativeFingerOwnsVerticalDragInsideScroll(t *testing.T) {
	var state *ui.Signal[TextareaResizeState] = ui.NewSignal(*new(TextareaResizeState))
	var scroll ui.ScrollState = *ui.NewScrollState()
	var input layouttest.BoundsProbe
	value := ui.NewSignal("Saved notes")
	var heights []float32
	r := ui.NewTester(func() {
		theme.Apply()
		ui.ScrollView().Style(s.Width(380), s.Height(270)).TrackScroll(&scroll).Children(func() {
			parts := TextareaWith(value, TextareaProps{Label: "Notes"}, TextareaResizeProps{
				State: state, MaxHeight: 300, OnResize: func(height float32) { heights = append(heights, height) },
			})
			input.Bind(parts.Input)
			ui.Box().Style(s.Height(600), s.NoShrink(true))
		})
	}, 500, 500)
	scroll.ScrollTo(scroll.X(), 20)
	r.Frame()
	initial := input.Bounds().H
	drag := func() (x, y float32) {
		t.Helper()
		grip := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes").Bounds
		x, y = grip.X+grip.W/2, grip.Y+grip.H/2
		r.FingerDown(ui.Point{X: x, Y: y})
		r.FingerMove(ui.Point{X: x, Y: y + 20})
		r.FingerMove(ui.Point{X: x, Y: y + 60})
		if state.Get().Height != initial+60 || scroll.Y() != 20 {
			t.Fatalf("vertical drag should resize the editor without scrolling its parent: height=%v Y=%v", state.Get().Height, scroll.Y())
		}
		return x, y + 60
	}
	drag()
	r.FingerCancel()
	if state.Get().Height != 0 || input.Bounds().H != initial ||
		len(heights) < 2 || heights[len(heights)-1] != 0 {
		t.Fatalf("native finger cancellation did not restore automatic sizing: height=%v callbacks=%v", state.Get().Height, heights)
	}
	x, y := drag()
	r.FingerUp(ui.Point{X: x, Y: y})
	if state.Get().Height != initial+60 || input.Bounds().H != state.Get().Height || value.Get() != "Saved notes" {
		t.Fatalf("normal release lost the accepted height or draft: height=%v value=%q", state.Get().Height, value.Get())
	}
}

func TestTextareaResizeKeyboardNativeAXAndJSONPersistence(t *testing.T) {
	value := ui.NewSignal("draft")
	state := ui.NewSignal(TextareaResizeState{Height: 100})
	p := TextareaProps{Label: "Notes"}
	callbacks := 0
	resize := TextareaResizeProps{State: state, MinHeight: 64, MaxHeight: 300, Step: 4, OnResize: func(float32) { callbacks++ }}
	r := textareaResizeTester(value, &p, &resize, false, nil)
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	if !h.Horizontal || h.Vertical || h.Min != 64 || h.Max != 300 || h.Now != 100 || h.Step != 4 || len(h.Controls) != 1 {
		t.Fatalf("splitter AX=%+v", h)
	}
	r.ClickAt(ui.Point{X: h.Bounds.X + 8, Y: h.Bounds.Y + 8})
	r.Key(0, ui.KeyDown)
	r.Key(ui.Shift, ui.KeyDown)
	r.Key(0, ui.KeyUp)
	if state.Get().Height != 140 || !r.Focused("Resize Notes") {
		t.Fatalf("keys height=%g", state.Get().Height)
	}
	r.Key(0, ui.KeyHome)
	if state.Get().Height != 64 {
		t.Fatalf("Home=%g", state.Get().Height)
	}
	r.Key(0, ui.KeyEnd)
	if state.Get().Height != 300 {
		t.Fatalf("End=%g", state.Get().Height)
	}
	h = textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	// The pinned native AccessDecrement bridge synthesizes Left for an LTR splitter.
	r.Key(0, ui.KeyLeft)
	if state.Get().Height != 296 {
		t.Fatalf("native AX decrement=%g", state.Get().Height)
	}
	data, err := json.Marshal(state.Get())
	if err != nil {
		t.Fatal(err)
	}
	var restored TextareaResizeState
	if err = json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	before := callbacks
	state.Set(restored)
	r.Frame()
	if !r.Focused("Resize Notes") || callbacks != before || textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 296 {
		t.Fatal("JSON load lost focus/height or reported user change")
	}
}

func TestTextareaResizeKeepsNativeEditorUndoCaretAndFieldTarget(t *testing.T) {
	value := ui.NewSignal("initial")
	state := ui.NewSignal(TextareaResizeState{Height: 100})
	calls := 0
	created := 0
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(320), s.Padding(20)).Children(func() {
			Field(FieldProps{Label: "Message", Error: "Required"}, func() ui.Element {
				parts := TextareaWith(value, TextareaProps{OnChange: func(string) { calls++ }}, TextareaResizeProps{State: state, MaxHeight: 240})
				func() bool { created++; return true }()
				return parts.Root
			})
		})
	}, 500, 500)
	field := textareaResizeAccess(t, r, ui.RoleTextField, "Message")
	if !field.Multiline || !field.Invalid || len(field.ErrorMessage) != 1 {
		t.Fatalf("compound field target=%+v", field)
	}
	if created != 1 {
		t.Fatal("native editor was constructed more than once")
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 20})
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("typed text")
	if value.Get() != "typed text" || calls != 1 {
		t.Fatalf("native edit=%q callbacks=%d", value.Get(), calls)
	}
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize textarea")
	r.ClickAt(ui.Point{X: h.Bounds.X + 8, Y: h.Bounds.Y + 8})
	r.Key(0, ui.KeyDown)
	field = textareaResizeAccess(t, r, ui.RoleTextField, "Message")
	if created != 1 {
		t.Fatal("resizing replaced native editor")
	}
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 20})
	r.Key(ui.Cmd, ui.KeyZ)
	if value.Get() != "initial" || calls != 2 {
		t.Fatalf("resize lost native undo=%q callbacks=%d", value.Get(), calls)
	}
	value.Set(strings.Repeat("A native line\n", 40) + "Last")
	r.Frame()
	moveToTextareaEnd(r)
	caret, active := r.TextCaret()
	if !active || caret.Y < field.Bounds.Y || caret.Y+caret.H > field.Bounds.Y+field.Bounds.H {
		t.Fatalf("fixed native caret not scrolled into resized editor: caret=%+v field=%+v", caret, field.Bounds)
	}
}

func TestTextareaResizeReconfigurationCancelsOldGesture(t *testing.T) {
	for _, change := range []string{"external", "limits", "state", "disabled", "direction"} {
		t.Run(change, func(t *testing.T) {
			value := ui.NewSignal("draft")
			state := ui.NewSignal(TextareaResizeState{Height: 100})
			replacement := ui.NewSignal(TextareaResizeState{Height: 150})
			p := TextareaProps{Label: "Notes"}
			active := ui.NewSignal(state)
			maximum := ui.NewSignal(float32(300))
			disabled := ui.NewSignal(false)
			callbacks := 0
			resize := TextareaResizeProps{StateSource: active.Get, DisabledSource: disabled.Get, LimitsSource: func() (float32, float32, float32) {
				return 0, maximum.Get(), 0
			}, OnResize: func(float32) { callbacks++ }}
			r := ui.NewTester(func() {
				theme.Apply()
				root := ui.Column().Style(s.Width(320), s.Padding(20))
				root.Children(func() { TextareaWith(value, p, resize) })
			}, 500, 500)
			h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
			x, y := h.Bounds.X+8, h.Bounds.Y+8
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x, Y: y + 20})
			if state.Get().Height != 120 {
				t.Fatalf("drag=%g", state.Get().Height)
			}
			switch change {
			case "external":
				state.Set(TextareaResizeState{Height: 180})
			case "limits":
				maximum.Set(160)
			case "state":
				active.Set(replacement)
			case "disabled":
				disabled.Set(true)
			case "direction":
				r.SetDirection(ui.RightToLeft)
			}
			r.Frame()
			before := active.Peek().Peek().Height
			beforeCallbacks := callbacks
			r.MoveTo(ui.Point{X: x, Y: y + 100})
			r.CancelPress()
			if active.Peek().Peek().Height != before || callbacks != beforeCallbacks {
				t.Fatalf("old gesture overwrote %s reconfiguration: height=%g want=%g callbacks=%d want=%d", change, active.Peek().Peek().Height, before, callbacks, beforeCallbacks)
			}
		})
	}
}

func TestTextareaResizeDisabledReadOnlyRTLAndLocalState(t *testing.T) {
	value := ui.NewSignal("copy me")
	readOnly, disabled, gripDisabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	p := TextareaProps{Label: "Notes", ReadOnlySource: readOnly.Get, DisabledSource: disabled.Get}
	resize := TextareaResizeProps{MaxHeight: 200, DisabledSource: gripDisabled.Get}
	r := textareaResizeTester(value, &p, &resize, true, nil)
	field := textareaResizeAccess(t, r, ui.RoleTextField, "Notes")
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	if h.Bounds.X != field.Bounds.X+1 {
		t.Fatalf("RTL grip is not logical end: field=%+v grip=%+v", field.Bounds, h.Bounds)
	}
	r.ClickAt(ui.Point{X: h.Bounds.X + 8, Y: h.Bounds.Y + 8})
	r.Key(0, ui.KeyDown)
	if textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 72 {
		t.Fatal("read-only editor did not resize/local state did not persist")
	}
	gripDisabled.Set(true)
	r.Frame()
	field = textareaResizeAccess(t, r, ui.RoleTextField, "Notes")
	h = textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	if !h.Disabled || field.Disabled {
		t.Fatal("resize disabled affected editor")
	}
	readOnly.Set(false)
	r.Frame()
	r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 20})
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("edited")
	if value.Peek() != "edited" {
		t.Fatal("resize-disabled editor stopped native input")
	}
	gripDisabled.Set(false)
	disabled.Set(true)
	r.Frame()
	if !textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Disabled || !textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes").Disabled {
		t.Fatal("textarea disabled did not cover both targets")
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("settled resize control scheduled idle work")
	}
}

func TestTextareaResizeInvalidBoundsStayFiniteAndDoNotDisableEditing(t *testing.T) {
	for _, resize := range []TextareaResizeProps{{MinHeight: 200, MaxHeight: 100}, {MinHeight: float32(math.NaN())}, {MaxHeight: float32(math.Inf(1))}, {Step: -1}, {State: ui.NewSignal(TextareaResizeState{Height: float32(math.NaN())})}} {
		value := ui.NewSignal("")
		p := TextareaProps{Label: "Notes"}
		r := textareaResizeTester(value, &p, &resize, false, nil)
		field := textareaResizeAccess(t, r, ui.RoleTextField, "Notes")
		h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
		if !h.Disabled || !h.Invalid || math.IsNaN(h.Min) || math.IsInf(h.Max, 0) || math.IsNaN(h.Now) || math.IsInf(float64(field.Bounds.H), 0) {
			t.Fatalf("invalid config leaked nonfinite layout/AX: field=%+v splitter=%+v", field, h)
		}
		r.ClickAt(ui.Point{X: field.Bounds.X + 20, Y: field.Bounds.Y + 20})
		r.Type("a")
		if value.Peek() != "a" {
			t.Fatal("invalid resize constraints disabled native editor")
		}
	}
}

func TestTextareaResizeDefaultWindowBoundAndScaledNativeCaret(t *testing.T) {
	value := ui.NewSignal(strings.Repeat("Line in the native editor\n", 50) + "Last line")
	state := ui.NewSignal(TextareaResizeState{})
	p := TextareaProps{Label: "Notes", AutoFocus: true}
	callbacks := 0
	minimum, maximum := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	resize := TextareaResizeProps{State: state, LimitsSource: func() (float32, float32, float32) { return minimum.Get(), maximum.Get(), 0 }, OnResize: func(float32) { callbacks++ }}
	r := textareaResizeTester(value, &p, &resize, false, nil)
	field := textareaResizeAccess(t, r, ui.RoleTextField, "Notes")
	if state.Get().Height != 0 || field.Bounds.H != 468 || textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes").Max != 468 {
		t.Fatalf("default native auto cap=%+v state=%g", field.Bounds, state.Get().Height)
	}
	r.Resize(500, 250)
	if state.Get().Height != 0 || textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 218 || callbacks != 0 || !r.Focused("Notes") {
		t.Fatal("window bound replaced focus or published auto changes")
	}
	state.Set(TextareaResizeState{Height: 1000})
	r.Frame()
	if state.Get().Height != 218 || callbacks != 0 {
		t.Fatal("external fixed height was not silently normalized")
	}
	state.Set(TextareaResizeState{Height: 64})
	minimum.Set(32)
	r.SetPreferences(ui.Preferences{TextScale: 2})
	field = textareaResizeAccess(t, r, ui.RoleTextField, "Notes")
	moveToTextareaEnd(r)
	caret, active := r.TextCaret()
	if field.Bounds.H < 66 || !active || caret.Y < field.Bounds.Y+1 || caret.Y+caret.H > field.Bounds.Y+field.Bounds.H-1 {
		t.Fatalf("scaled caret clipped in resized textarea: field=%+v caret=%+v", field.Bounds, caret)
	}
	maximum.Set(800)
	state.Set(TextareaResizeState{Height: 600})
	r.Frame()
	if state.Get().Height != 600 || callbacks != 0 {
		t.Fatal("explicit max was capped to the window or reported as a native resize")
	}
	r.Resize(500, 650)
	if textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 600 {
		t.Fatal("editor did not render at the accepted height once the viewport could show it")
	}
}

func TestTextareaResizeCallbackOverrideCancelsRemainingCapture(t *testing.T) {
	value := ui.NewSignal("draft")
	state := ui.NewSignal(TextareaResizeState{})
	calls := 0
	p := TextareaProps{Label: "Notes"}
	resize := TextareaResizeProps{State: state, MaxHeight: 300, OnResize: func(float32) { calls++; state.Set(TextareaResizeState{Height: 0}); value.Set("caller replacement") }}
	r := textareaResizeTester(value, &p, &resize, false, nil)
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
	x, y := h.Bounds.X+8, h.Bounds.Y+8
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x, Y: y + 30})
	if state.Get().Height != 0 || value.Peek() != "caller replacement" || calls != 1 {
		t.Fatal("resize callback override was overwritten or repeated")
	}
	r.MoveTo(ui.Point{X: x, Y: y + 100})
	r.CancelPress()
	if state.Get().Height != 0 || calls != 1 {
		t.Fatal("capture continued after callback replaced controlled height")
	}
	r.Frame()
	if calls != 1 {
		t.Fatal("callback repeated on idle frame")
	}
}

func TestTextareaResizeNativeCancelBlurAndRemovalRestoreExactState(t *testing.T) {
	for _, cause := range []string{"blur", "remove"} {
		t.Run(cause, func(t *testing.T) {
			value := ui.NewSignal("draft")
			state := ui.NewSignal(TextareaResizeState{Height: 100})
			visible := ui.NewSignal(true)
			calls := 0
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(300), s.Padding(20)).Children(func() {
					ui.Show(visible.Get, func() {
						TextareaWith(value, TextareaProps{Label: "Notes"}, TextareaResizeProps{State: state, MaxHeight: 300, OnResize: func(float32) { calls++ }})
					})
				})
			}, 500, 500)
			h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes")
			x, y := h.Bounds.X+8, h.Bounds.Y+8
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x, Y: y + 30})
			if state.Get().Height != 130 || calls != 1 {
				t.Fatal("drag did not begin")
			}
			if cause == "blur" {
				r.SetFocused(false)
			} else {
				visible.Set(false)
				r.Frame()
			}
			if state.Get().Height != 100 {
				t.Fatalf("native %s cancellation did not restore exact state: %g", cause, state.Get().Height)
			}
			if cause == "blur" {
				if calls != 2 {
					t.Fatalf("blur restoration callbacks=%d", calls)
				}
				r.SetFocused(true)
			} else {
				if calls != 1 {
					t.Fatal("removed editor invoked a retained view callback")
				}
				visible.Set(true)
				r.Frame()
			}
			r.MoveTo(ui.Point{X: x, Y: y + 100})
			r.Release(ui.Point{X: x, Y: y + 100})
			if state.Get().Height != 100 || value.Get() != "draft" {
				t.Fatal("canceled old capture reached the editor after remount/refocus")
			}
			r.Advance(time.Second)
			if r.FrameRequested() {
				t.Fatal("canceled editor scheduled idle frames")
			}
		})
	}
}

func TestTextareaResizeInstancesLocalStateAndAncestorDisableRemainIndependent(t *testing.T) {
	first, second := ui.NewSignal("first"), ui.NewSignal("second")
	disabled := ui.NewSignal(false)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(300), s.Padding(20), s.Gap(20)).Children(func() {
			TextareaWith(first, TextareaProps{Label: "First"})
			ui.Column().Disabled(disabled).Children(func() { TextareaWith(second, TextareaProps{Label: "Second"}) })
		})
	}, 500, 500)
	h := textareaResizeAccess(t, r, ui.RoleSplitter, "Resize First")
	r.ClickAt(ui.Point{X: h.Bounds.X + 8, Y: h.Bounds.Y + 8})
	r.Key(0, ui.KeyDown)
	if textareaResizeAccess(t, r, ui.RoleTextField, "First").Bounds.H != 72 || textareaResizeAccess(t, r, ui.RoleTextField, "Second").Bounds.H != 64 {
		t.Fatal("nil-state instances shared height")
	}
	disabled.Set(true)
	r.Frame()
	if !textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Second").Disabled || !textareaResizeAccess(t, r, ui.RoleTextField, "Second").Disabled || textareaResizeAccess(t, r, ui.RoleSplitter, "Resize First").Disabled {
		t.Fatal("ancestor disabled did not scope to its own compound editor")
	}
	r.Key(0, ui.KeyDown)
	if textareaResizeAccess(t, r, ui.RoleTextField, "First").Bounds.H != 80 {
		t.Fatal("sibling reconfiguration replaced local state or lost grip focus")
	}
}

func TestTextareaResizeNativeKeysAccumulate(t *testing.T) {
	// Exercise default auto height and native accessibility arrow aliases.
	for _, initial := range []float32{0, 100} {
		state := ui.NewSignal(TextareaResizeState{Height: initial})
		var grip ui.Element
		r := ui.NewTester(func() {
			theme.Apply()
			grip = TextareaWith(ui.NewSignal(""), TextareaProps{Label: "Notes"}, TextareaResizeProps{State: state, MinHeight: 100, MaxHeight: 300}).Handle
		}, 500, 500)
		grip.Focus()
		r.Frame()
		r.Key(0, ui.KeyDown)
		r.Key(0, ui.KeyDown)
		if state.Peek().Height != 116 {
			t.Fatalf("two Down events from %g = %g", initial, state.Peek().Height)
		}
		r.Key(0, ui.KeyLeft)
		if state.Peek().Height != 108 {
			t.Fatalf("accessibility decrement = %g", state.Peek().Height)
		}
		r.Key(0, ui.KeyLeft)
		if state.Peek().Height != 100 {
			t.Fatalf("keys did not return to the original height: %g", state.Peek().Height)
		}
	}
}

func TestTextareaResizeInvalidConfigurationPreservesCallerHeight(t *testing.T) {
	value := ui.NewSignal("draft")
	state := ui.NewSignal(TextareaResizeState{Height: 100})
	p := TextareaProps{Label: "Notes"}
	calls := 0
	minimum, maximum := ui.NewSignal(float32(200)), ui.NewSignal(float32(100))
	resize := TextareaResizeProps{State: state, LimitsSource: func() (float32, float32, float32) { return minimum.Get(), maximum.Get(), 0 }, OnResize: func(float32) { calls++ }}
	r := textareaResizeTester(value, &p, &resize, false, nil)
	if state.Get().Height != 100 || calls != 0 || !textareaResizeAccess(t, r, ui.RoleSplitter, "Resize Notes").Invalid {
		t.Fatal("invalid constraints overwrote caller-owned height")
	}
	minimum.Set(64)
	maximum.Set(300)
	r.Frame()
	if state.Get().Height != 100 || textareaResizeAccess(t, r, ui.RoleTextField, "Notes").Bounds.H != 100 || calls != 0 {
		t.Fatal("correcting constraints did not restore the caller height silently")
	}
}
