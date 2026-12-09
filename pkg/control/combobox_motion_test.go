package control

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type comboMotionHarness struct {
	r              *ui.Tester
	scope          *ComboboxScope[string]
	chosen, inputs int
	popup          bool
}

func newComboMotionHarness(t *testing.T, popup, multiple, top, rtl bool) *comboMotionHarness {
	t.Helper()
	h := &comboMotionHarness{popup: popup}
	model := NewComboboxState(ComboboxState[string]{})
	h.r = ui.NewTester(func() {
		theme.Apply()
		root := ui.Current().Root().Style(s.Background(s.RGB(255, 255, 255)))
		if rtl {
			root.Direction(ui.RightToLeft)
		}
		y := float32(40)
		if top {
			y = 280
		}
		ui.Column().Style(s.Position(s.Absolute), s.Left(40), s.Top(y), s.Width(240)).Children(func() {
			ComboboxRoot(model, ComboboxRootProps[string]{
				Items: []string{"Go", "Rust"}, Adapter: ComboboxStringAdapter(), Multiple: multiple,
				OnValueChange:  func(ComboboxSelection[string], *ComboboxChange) { h.chosen++ },
				OnValuesChange: func([]string, *ComboboxChange) { h.chosen++ },
				OnQueryChange: func(_ string, e *ComboboxChange) {
					if e.Reason == "input-change" {
						h.inputs++
					}
				},
			}, func(b *ComboboxScope[string]) {
				h.scope = b
				input := ComboboxInputProps{Label: "Motion combo"}
				if popup {
					b.Trigger(ComboboxTriggerProps{Label: input.Label}, nil).Style(s.Width(240))
				} else if multiple {
					b.Chips(ComboboxChipsProps{Label: input.Label}, func() { b.ChipsInput(input) })
				} else {
					b.Input(input)
				}
				b.Content(ComboboxContentProps{}, func() {
					if popup {
						input.HideTrigger = true
						b.Input(input)
					}
					b.List(ComboboxListProps{}, func() {
						b.Collection(func(item string, _ int) {
							b.Item(item, ComboboxItemProps{}, func() {
								ui.Box().Style(s.Width(72), s.Height(20), s.Background(s.RGB(255, 0, 0)))
							})
						})
					})
				})
			})
		})
		Button("After", ButtonProps{}).Style(s.Position(s.Absolute), s.Left(300), s.Top(10))
	}, 420, 340)
	return h
}

func (h *comboMotionHarness) setOpen(open bool) {
	h.scope.model.Update(func(next ComboboxState[string]) ComboboxState[string] {
		next.Open = open
		return next
	})
}
func TestComboboxMotionFirstVisibleNativeFrameUsesObservedSide(t *testing.T) {
	for _, top := range []bool{false, true} {
		t.Run(map[bool]string{false: "bottom", true: "top"}[top], func(t *testing.T) {
			h := newComboMotionHarness(t, false, false, top, false)
			h.setOpen(true)
			h.r.Advance(30 * time.Millisecond)
			middle, _, _ := comboRedMass(h.r)
			h.r.Advance(comboMotionDuration)
			full, _, _ := comboRedMass(h.r)
			panel, trigger := h.scope.panel.LayoutBounds(), h.scope.anchor.LayoutBounds()
			if middle <= 0 || middle >= full {
				t.Fatalf("entry did not interpolate native pixels: %g / %g", middle, full)
			}
			if above := panel.Y+panel.H <= trigger.Y; above != top {
				t.Fatalf("placement panel=%+v trigger=%+v, want above=%v", panel, trigger, top)
			}
		})
	}
}

func TestComboboxPopupSearchUsesVega32DIPGroup(t *testing.T) {
	h := newComboMotionHarness(t, true, false, false, false)
	h.open(t)
	h.r.Advance(comboMotionDuration)
	h.r.Frame()
	input := selectionComboInput(t, h.r, "Motion combo").Bounds
	panel := h.scope.panel.LayoutBounds()
	comboNear(t, "search native editor plus 1DIP group borders", float64(input.H+2), 32, .01)
	comboNear(t, "search group margin top plus borders", float64(input.Y-panel.Y), 6, .01)
	comboNear(t, "search group margin left plus borders", float64(input.X-panel.X), 6, .01)
	comboNear(t, "search group margin right plus borders", float64(panel.X+panel.W-input.X-input.W), 6, .01)
}

func (h *comboMotionHarness) open(t *testing.T) {
	t.Helper()
	if h.popup {
		n, ok := h.r.AccessByRole(ui.RoleComboBox, "Motion combo")
		if !ok {
			t.Fatal("missing popup trigger")
		}
		if n.HasPopup != ui.PopupDialog {
			t.Fatal("popup trigger is not a dialog combobox")
		}
		h.r.ClickAt(ui.Point{X: n.Bounds.X + 12, Y: n.Bounds.Y + n.Bounds.H/2})
	} else {
		openSelectionCombo(t, h.r, "Motion combo")
	}
	h.r.Frame() // Resolve the first layout's observed side at the same instant.
	if !h.scope.model.Peek().Open {
		t.Fatal("combobox did not open")
	}
}

func comboRedMass(r *ui.Tester) (mass, x, y float64) {
	im := r.Image()
	for py := im.Bounds().Min.Y; py < im.Bounds().Max.Y; py++ {
		for px := im.Bounds().Min.X; px < im.Bounds().Max.X; px++ {
			p := im.RGBAAt(px, py)
			w := float64(int(p.R)-max(int(p.G), int(p.B))) / 255
			if w > 0 {
				mass += w
				x += (float64(px) + .5) * w
				y += (float64(py) + .5) * w
			}
		}
	}
	if mass > 0 {
		x /= mass
		y /= mass
	}
	return
}

func comboNear(t *testing.T, name string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("%s = %.6f, want %.6f ± %.6f", name, got, want, tolerance)
	}
}

func TestComboboxSourceMotionNativePixelsAndObservedPlacement(t *testing.T) {
	for _, popup := range []bool{false, true} {
		for _, top := range []bool{false, true} {
			for _, rtl := range []bool{false, true} {
				name := map[bool]string{false: "inline", true: "popup"}[popup] + map[bool]string{false: "/bottom", true: "/top"}[top] + map[bool]string{false: "/ltr", true: "/rtl"}[rtl]
				t.Run(name, func(t *testing.T) {
					h := newComboMotionHarness(t, popup, false, top, rtl)
					// Give the small swatches enough device pixels to measure their scaled area.
					const pixelScale = 4
					h.r.SetScale(pixelScale)
					redMass := func() (mass, x, y float64) {
						mass, x, y = comboRedMass(h.r)
						return mass, x / pixelScale, y / pixelScale
					}
					h.open(t)
					h.r.Advance(comboMotionDuration)
					full, _, _ := redMass()
					panel, trigger := h.scope.panel.LayoutBounds(), h.scope.anchor.LayoutBounds()
					if full < 500 || (panel.Y+panel.H <= trigger.Y) != top {
						t.Fatalf("expected native contents with above=%v: pixels=%g panel=%+v trigger=%+v", top, full, panel, trigger)
					}
					h.setOpen(false)
					h.r.Frame()
					if _, ok := h.r.AccessByRole(ui.RoleListItem, "Go"); ok {
						t.Fatal("closing option remained in accessibility tree")
					}
					h.r.Advance(30 * time.Millisecond)
					middle, _, _ := redMass()
					if middle <= 0 || middle >= full {
						t.Fatalf("exit did not interpolate native pixels: %g / %g", middle, full)
					}
					h.r.Advance(comboMotionDuration)
					if h.r.HasText("Go") || h.r.HasText("Rust") {
						t.Fatal("source exit remained mounted beyond 100ms")
					}
				})
			}
		}
	}
}

func TestComboboxMotionRapidReversalKeepsPoseAndNativeEditor(t *testing.T) {
	h := newComboMotionHarness(t, true, false, false, false)
	h.open(t)
	h.r.Advance(100 * time.Millisecond)
	h.r.Frame()
	h.r.Type("Go")
	h.r.Key(0, ui.KeyHome)
	h.r.Key(0, ui.KeyRight)
	h.r.Key(ui.Shift, ui.KeyRight)
	h.r.Frame()
	if start, end := h.scope.editor.TextSelection(); start != 1 || end != 2 {
		t.Fatalf("native selection before close %d:%d", start, end)
	}
	h.setOpen(false)
	h.r.Frame()
	h.r.Advance(30 * time.Millisecond)
	h.r.Frame()
	before, _, _ := comboRedMass(h.r)
	if h.scope.model.Peek().Query != "Go" {
		t.Fatalf("closing popup editor flickered query: %q", h.scope.model.Peek().Query)
	}
	h.setOpen(true)
	h.r.Frame()
	after, _, _ := comboRedMass(h.r)
	comboNear(t, "reversal t0", after, before, .5)
	if start, end := h.scope.editor.TextSelection(); start != 1 || end != 2 {
		t.Fatalf("retained native selection %d:%d", start, end)
	}
	h.r.Frame()
	h.r.Type("X")
	if h.scope.model.Peek().Query != "GX" {
		t.Fatalf("native buffer/selection lost across reversal: %q", h.scope.model.Peek().Query)
	}
	h.r.Advance(100 * time.Millisecond)
	h.r.Frame()
	if h.chosen != 0 {
		t.Fatalf("native editing chose %d options", h.chosen)
	}
}

func TestComboboxClosingFilterQueryAndSelectionTiming(t *testing.T) {
	for _, popup := range []bool{false, true} {
		for _, multiple := range []bool{false, true} {
			t.Run(map[bool]string{false: "inline", true: "popup"}[popup]+map[bool]string{false: "/single", true: "/multiple"}[multiple], func(t *testing.T) {
				h := newComboMotionHarness(t, popup, multiple, false, false)
				h.open(t)
				h.r.Advance(comboMotionDuration)
				h.r.Frame()
				h.r.Type("Go")
				h.r.Key(0, ui.KeyEscape)
				h.r.Frame()
				want := "Go"
				if multiple && !popup {
					want = ""
				}
				if h.scope.model.Peek().Query != want {
					t.Fatalf("dismissal query=%q want %q", h.scope.model.Peek().Query, want)
				}
				if len(h.scope.items.Peek()) != 1 || h.scope.items.Peek()[0].option.Value != "Go" {
					t.Fatalf("exit filter changed: %+v", h.scope.items.Peek())
				}
				h.r.Advance(38 * time.Millisecond)
				if h.scope.model.Peek().Query != want {
					t.Fatalf("query reset before exit completed: %q", h.scope.model.Peek().Query)
				}
				h.r.Advance(20 * time.Millisecond)
				h.r.Frame()
				if h.scope.model.Peek().Query != "" || h.scope.panel.Valid() {
					t.Fatalf("completed dismissal: query=%q closing=%v", h.scope.model.Peek().Query, h.scope.panel.Valid())
				}
				if h.chosen != 0 || h.inputs != 1 {
					t.Fatalf("dismissal published value/input callbacks %d/%d", h.chosen, h.inputs)
				}
			})
		}
	}
}

func TestComboboxClosingPanelImmediatelyLetsInputThrough(t *testing.T) {
	h := newComboMotionHarness(t, false, false, false, false)
	h.open(t)
	h.r.Advance(100 * time.Millisecond)
	h.r.Frame()
	option, ok := h.r.AccessByRole(ui.RoleListItem, "Go")
	if !ok {
		t.Fatal("missing option")
	}
	h.setOpen(false)
	h.r.Frame()
	h.r.Key(0, ui.KeyTab)
	h.r.Frame()
	if !h.r.Focused("After") {
		t.Fatalf("closing panel intercepted native Tab: %v", h.r.AccessAll())
	}
	h.r.ClickAt(ui.Point{X: option.Bounds.X + 12, Y: option.Bounds.Y + option.Bounds.H/2})
	h.r.Frame()
	if h.scope.model.Peek().Value.Valid || h.chosen != 0 {
		t.Fatal("closing option accepted pointer input")
	}
}

func TestComboboxMotionReducedAndHiddenSettleWithoutFrames(t *testing.T) {
	for _, mode := range []string{"reduced", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			h := newComboMotionHarness(t, true, false, false, false)
			h.open(t)
			h.r.Advance(20 * time.Millisecond)
			h.r.Frame()
			if mode == "reduced" {
				h.r.SetPreferences(ui.Preferences{ReduceMotion: true})
			} else {
				h.r.SetWindowHidden(true)
			}
			h.setOpen(false)
			h.r.Frame()
			h.r.Frame()
			if h.scope.panel.Valid() {
				t.Fatal("reduced/hidden left an active exit")
			}
			if h.r.HasText("Go") {
				t.Fatal("reduced/hidden retained closing content")
			}
			if h.r.FrameRequested() {
				t.Fatal("settled reduced/hidden combobox requests animation frames")
			}
		})
	}
}

func TestComboboxMotionReflowFitsTheWindow(t *testing.T) {
	h := newComboMotionHarness(t, true, false, false, false)
	h.open(t)
	h.r.Resize(300, 230)
	h.r.Advance(comboMotionDuration)
	bounds := h.scope.panel.LayoutBounds()
	if bounds.W <= 0 || bounds.H <= 0 || bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > 300 || bounds.Y+bounds.H > 230 {
		t.Fatalf("panel did not fit after a window resize: %+v", bounds)
	}
}
