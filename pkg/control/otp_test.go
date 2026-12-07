package control

import (
	"fmt"
	"image/color"
	"math"

	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestOTPUsesVegaSlotSize(t *testing.T) {
	value := ui.NewSignal("")
	r := tester(func() { InputOTP(value, InputOTPProps{}) })
	field, ok := r.AccessByRole(ui.RoleTextField, "One-time code")
	if !ok || field.Bounds.H != 36 {
		t.Fatalf("Vega slot height should be 36 DIPs: %+v", field)
	}
}

func TestOTPSeraKeepsRTLSelectionAndPaintsBottomBorders(t *testing.T) {
	tokens := theme.Light()
	tokens.Background = s.RGB(255, 255, 255)
	tokens.Ring, tokens.Destructive = s.RGB(20, 80, 150), s.RGB(170, 40, 50)
	value, invalid, visualStyle := ui.NewSignal("123456"), ui.NewSignal(false), ui.NewSignal(theme.StyleVega)
	var input *ui.TextInputElement
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			next := *tokens
			next.Style = visualStyle.Get()
			return &next
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Background(tokens.Background)).Children(func() {
			input = InputOTP(value, InputOTPProps{Groups: []int{3, 3}, InvalidSource: invalid.Get, HideSeparators: true,
				SlotContent: func(slot InputOTPSlotProps) {
					InputOTPSlot(slot).Label(fmt.Sprintf("RTL slot %d", slot.Index))
				},
			})
		})
	}, 350, 100, ui.TesterOptions{ReduceMotion: true})
	r.SetDirection(ui.RightToLeft)
	third, _ := r.Find("RTL slot 2")
	r.ClickAt(ui.Point{X: third.X + 18, Y: third.Y + 18})
	visualStyle.Set(theme.StyleSera)
	r.Frame()
	if a, z := input.TextSelection(); !r.Focused("One-time code") || a != 2 || z != 3 {
		t.Fatalf("restyling changed native focus or selection: %d..%d", a, z)
	}
	third, _ = r.Find("RTL slot 2")
	fourth, _ := r.Find("RTL slot 3")
	if third.W != 40 || third.X-(fourth.X+fourth.W) != 8 {
		t.Fatalf("RTL group spacing with hidden separators: third=%+v fourth=%+v", third, fourth)
	}
	x, top, bottom := int(third.X+20), int(third.Y), int(third.Y+39)
	img := r.Image()
	if got := img.RGBAAt(x, top); got != (color.RGBA{255, 255, 255, 255}) {
		t.Fatalf("Sera painted an inactive edge or outer ring at the top: %v", got)
	}
	if got := img.RGBAAt(x, bottom); got != (color.RGBA{20, 80, 150, 255}) {
		t.Fatalf("Sera did not paint the focused bottom edge: %v", got)
	}
	invalid.Set(true)
	r.Frame()
	if got := r.Image().RGBAAt(x, bottom); got != (color.RGBA{170, 40, 50, 255}) {
		t.Fatalf("Sera did not paint the invalid bottom edge: %v", got)
	}
	r.Type("A")
	if value.Get() != "12A456" {
		t.Fatalf("typing did not use the retained selection: %q", value.Get())
	}
	r.ClickAt(ui.Point{X: fourth.X + 20, Y: fourth.Y + 20})
	if a, z := input.TextSelection(); a != 3 || z != 4 {
		t.Fatalf("clicking a Sera slot selected the wrong RTL range: %d..%d", a, z)
	}
}

func TestOTPOuterAlignmentPreservesNativeEditor(t *testing.T) {
	value, align, column := ui.NewSignal("1234"), ui.NewSignal(s.Center), ui.NewSignal(false)
	var handle ui.Element
	var editorID, handleID uint64
	var input *ui.TextInputElement
	var submitted string
	changed, changes, completed := false, 0, 0
	r := ui.NewTester(func() {
		theme.Apply()
		parent := ui.Row().Style(s.Width(500), s.Height(200), s.Gap(12), s.Align(s.Center), s.When(column, s.Direction(s.Vertical))).Label("OTP parent")
		parent.Children(func() {
			ui.Text("Verification\ncode instructions\nwith several lines").Style(s.Width(180))
			input = InputOTP(value, InputOTPProps{
				AlignSelfSource: align.Get, Groups: []int{3, 3}, Handle: &handle, Label: "Aligned code",
				OnChange: func(string) { changes++ }, OnComplete: func(string) { completed++ },
				SlotContent: func(p InputOTPSlotProps) {
					InputOTPSlot(p).Label(fmt.Sprintf("Aligned slot %d", p.Index))
				},
			})
			editorID, handleID = input.ID(), (handle).ID()

			input.Element.OnChange(func() { changed = true })
			input.OnSubmit(func() { submitted = value.Get() })
		})
	}, 600, 300)
	checkLayout := func() {
		t.Helper()
		field, ok := r.AccessByRole(ui.RoleTextField, "Aligned code")
		parent, parentOK := r.Find("OTP parent")
		first, firstOK := r.Find("Aligned slot 0")
		last, lastOK := r.Find("Aligned slot 5")
		if !ok || !parentOK || !firstOK || !lastOK {
			t.Fatal("aligned OTP lost its editor or slot layout")
		}
		position, origin, available, size := field.Bounds.Y, parent.Y, parent.H, field.Bounds.H
		if column.Get() {
			position, origin, available, size = field.Bounds.X, parent.X, parent.W, field.Bounds.W
		}
		offset := float32(0)
		if align.Get() == s.Center {
			offset = (available - size) / 2
		} else if align.Get() == s.End {
			offset = available - size
		}
		if math.Abs(float64(position-origin-offset)) > .1 || first.X != field.Bounds.X || first.Y != field.Bounds.Y || last.X+last.W != field.Bounds.X+field.Bounds.W {
			t.Fatalf("editor and visual slots did not move together: editor=%+v first=%+v last=%+v parent=%+v", field.Bounds, first, last, parent)
		}
		if editorID == 0 || editorID != handleID {
			t.Fatalf("return value and Handle must identify the native editor: %d != %d", editorID, handleID)
		}
	}
	checkLayout()
	initialID := editorID
	handle.Focus()
	r.Frame()
	second, _ := r.Find("Aligned slot 1")
	r.ClickAt(ui.Point{X: second.X + second.W/2, Y: second.Y + second.H/2})
	for _, next := range []struct {
		column bool
		align  s.Alignment
	}{{false, s.End}, {false, s.Start}, {true, s.Center}, {true, s.End}} {
		column.Set(next.column)
		align.Set(next.align)
		r.Frame()
		checkLayout()
		anchor, caret := input.TextSelection()
		if !r.Focused("Aligned code") || editorID != initialID || anchor != 1 || caret != 2 {
			t.Fatalf("alignment remounted the editor or lost focus/selection: id=%d focus=%v selection=%d..%d", editorID, r.Focused("Aligned code"), anchor, caret)
		}
	}
	r.Type("X")
	if value.Get() != "1X34" || !changed || changes != 1 || completed != 0 {
		t.Fatalf("aligned editor lost native overwrite/change: value=%q changed=%v changes=%d complete=%d", value.Get(), changed, changes, completed)
	}
	r.Key(0, ui.KeyEnd)
	r.Type("56")
	r.Key(0, ui.KeyEnter)
	if value.Get() != "1X3456" || changes != 2 || completed != 1 || submitted != value.Get() {
		t.Fatalf("aligned editor lost completion or returned-element submit: value=%q changes=%d complete=%d submit=%q", value.Get(), changes, completed, submitted)
	}
}

func TestOTPDefaultAcceptsAlphanumericWithoutAnExplicitPattern(t *testing.T) {
	value := ui.NewSignal("")
	r := tester(func() { InputOTP(value, InputOTPProps{Length: 4}) })
	click(t, r, "One-time code")
	r.Type("a1B2")
	if value.Get() != "a1B2" {
		t.Fatalf("unrestricted source default discarded the code: %q", value.Get())
	}
}

func TestOTPExplicitFiltersAndLegacyUnicodeLetters(t *testing.T) {
	for _, test := range []struct {
		name  string
		props InputOTPProps
		want  string
	}{
		{"digits", InputOTPProps{DigitsOnly: true}, "12"},
		{"legacy letters", InputOTPProps{Alphanumeric: true}, "a1界b2"},
		{"custom overrides preset", InputOTPProps{DigitsOnly: true, AllowRune: func(ch rune) bool { return ch == '界' || ch >= '0' && ch <= '9' }}, "1界2"},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := ui.NewSignal("")
			r := tester(func() { InputOTP(value, test.props) })
			r.Key(0, ui.KeyTab)
			r.Type("a1界-b2")
			if value.Get() != test.want {
				t.Fatalf("filter=%q want=%q", value.Get(), test.want)
			}
		})
	}
}

func TestOTPCompletionOnlyTransitionsFromIncompleteToFull(t *testing.T) {
	value, calls := ui.NewSignal("12"), 0
	r := tester(func() {
		InputOTP(value, InputOTPProps{Length: 4, OnComplete: func(string) { calls++ }})
	})
	value.Set("1234")
	r.Frame()
	if calls != 1 {
		t.Fatalf("incomplete to full notified %d times", calls)
	}
	value.Set("5678")
	r.Frame()
	if calls != 1 {
		t.Fatalf("replacing a full code fired completion again: %d", calls)
	}
}

func TestOTPGroupGeometrySelectionAndNativeOverwrite(t *testing.T) {
	value := ui.NewSignal("123456")
	slots := map[int]InputOTPSlotProps{}
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Groups: []int{3, 3}, SlotContent: func(p InputOTPSlotProps) {
			slots[p.Index] = p
			InputOTPSlot(p).Label(fmt.Sprintf("Slot %d", p.Index))
		}})

	})
	field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
	if field.Bounds.W != 248 {
		t.Fatalf("grouped width=%g", field.Bounds.W)
	}
	third, _ := r.Find("Slot 2")
	fourth, _ := r.Find("Slot 3")
	if fourth.X-third.X != 68 {
		t.Fatalf("group separator spacing: third=%+v fourth=%+v", third, fourth)
	}
	r.ClickAt(ui.Point{X: third.X + 18, Y: third.Y + 18})
	a, z := input.TextSelection()
	if a != 2 || z != 3 || !slots[2].Active || slots[5].Active {
		t.Fatalf("actual selection=%d..%d slots=%+v", a, z, slots)
	}
	r.Type("9")
	if value.Get() != "129456" {
		t.Fatalf("slot click did not overwrite native selection: %q", value.Get())
	}
	a, z = input.TextSelection()
	if a != 3 || z != 4 {
		t.Fatalf("typing did not advance the native range: %d..%d", a, z)
	}
	r.Key(0, ui.KeyLeft)
	a, z = input.TextSelection()
	if a != 2 || z != 3 {
		t.Fatalf("Left skipped a native slot: %d..%d", a, z)
	}
	r.Key(0, ui.KeyHome)
	r.Key(ui.Shift, ui.KeyRight)
	a, z = input.TextSelection()
	if a != 0 || z != 2 || !slots[0].Active || !slots[1].Active || slots[2].Active {
		t.Fatalf("native range=%d..%d slots=%+v", a, z, slots)
	}
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "12" {
		t.Fatalf("native copy=%q", r.Clipboard())
	}
	r.Type("AB")
	if value.Get() != "AB9456" {
		t.Fatalf("native range replacement=%q", value.Get())
	}
}

func TestOTPPasteTransformFilteringUndoAndRedo(t *testing.T) {
	value := ui.NewSignal("12")
	var changes []string
	completed := 0
	r := tester(func() {
		InputOTP(value, InputOTPProps{Length: 6, DigitsOnly: true, PasteTransform: func(text string) string { return strings.NewReplacer("-", "", " ", "").Replace(text) }, OnChange: func(v string) { changes = append(changes, v) }, OnComplete: func(string) { completed++ }})
	})
	click(t, r, "One-time code")
	r.SetClipboard("3-4 56")
	r.Command("paste")
	if value.Get() != "123456" || completed != 1 || !slices.Equal(changes, []string{"123456"}) {
		t.Fatalf("paste normalization=%q complete=%d changes=%v", value.Get(), completed, changes)
	}
	r.Command("undo")
	if value.Get() != "12" {
		t.Fatalf("normalization destroyed native paste undo: %q", value.Get())
	}
	r.Command("redo")
	if value.Get() != "123456" || completed != 2 {
		t.Fatalf("native redo=%q complete=%d", value.Get(), completed)
	}
}

func TestOTPCustomPatternRejectsWholeCandidateAndPreservesSelection(t *testing.T) {
	value := ui.NewSignal("AB")
	changes := 0
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Length: 4, Pattern: regexp.MustCompile(`^[A-Z0-9]*$`), OnChange: func(string) { changes++ }})

	})
	r.Key(0, ui.KeyTab)
	r.Type("!")
	a, z := input.TextSelection()
	if value.Get() != "AB" || changes != 0 || a != 2 || z != 2 {
		t.Fatalf("pattern rejection changed code/selection: %q count=%d selection=%d..%d", value.Get(), changes, a, z)
	}
	r.Type("12")
	if value.Get() != "AB12" || changes != 1 {
		t.Fatalf("valid pattern change=%q count=%d", value.Get(), changes)
	}
}

func TestOTPCompositionStaysNativeAndOnlyCompletesOnCommit(t *testing.T) {
	value := ui.NewSignal("AB")
	changes, completed := 0, 0
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Length: 4, OnChange: func(string) { changes++ }, OnComplete: func(string) { completed++ }})
	})
	r.Key(0, ui.KeyTab)
	r.Compose("你好", 2)
	if value.Get() != "AB" || !input.Composing() || changes != 0 || completed != 0 {
		t.Fatalf("composition was published as committed code: %q compose=%v", value.Get(), input.Composing())
	}
	if caret, ok := r.TextCaret(); !ok || caret.W <= 0 {
		t.Fatalf("hidden native editor lost input-method geometry: %+v, %v", caret, ok)
	}
	r.Type("你好")
	if value.Get() != "AB你好" || input.Composing() || changes != 1 || completed != 1 {
		t.Fatalf("composition commit=%q compose=%v change=%d complete=%d", value.Get(), input.Composing(), changes, completed)
	}
}

func TestOTPReadonlyDisabledAndSingleAccessibleEditor(t *testing.T) {
	value := ui.NewSignal("1234")
	readOnly, disabled := ui.NewSignal(true), ui.NewSignal(false)
	p := InputOTPProps{Length: 4, ReadOnlySource: readOnly.Get, DisabledSource: disabled.Get}
	r := tester(func() { InputOTP(value, p); ui.Button("Next action") })
	click(t, r, "One-time code")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("5678")
	if value.Get() != "1234" {
		t.Fatal("readonly code changed")
	}
	field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
	if !field.ReadOnly {
		t.Fatal("readonly property missing from native editor")
	}
	editors := 0
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleTextField {
			editors++
		}
	}
	if editors != 1 {
		t.Fatalf("OTP exposed %d native editors", editors)
	}
	readOnly.Set(false)
	disabled.Set(true)
	r.Frame()
	r.Key(0, ui.KeyTab)
	if !r.Focused("Next action") {
		t.Fatal("disabled OTP retained a keyboard stop")
	}
	field, _ = r.AccessByRole(ui.RoleTextField, "One-time code")
	if !field.Disabled {
		t.Fatal("disabled state not exposed")
	}
}

func TestOTPGroupChangeKeepsEditorFocusAndNativeSelection(t *testing.T) {
	value := ui.NewSignal("123456")
	groups := ui.NewSignalFunc([]int{3, 3}, slices.Equal[[]int])
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{GroupsSource: groups.Get})

	})
	click(t, r, "One-time code")
	r.Key(0, ui.KeyHome)
	groups.Set([]int{2, 2, 2})
	r.Frame()
	a, z := input.TextSelection()
	if !r.Focused("One-time code") || a != 0 || z != 1 {
		t.Fatalf("group change remounted native editor: focused=%v selection=%d..%d", r.Focused("One-time code"), a, z)
	}
	r.Type("A")
	if value.Get() != "A23456" {
		t.Fatalf("group change lost native code: %q", value.Get())
	}
}

func TestOTPReducedCaretAndInvalidGroupsDoNotIdle(t *testing.T) {
	value := ui.NewSignal("")
	r := ui.NewTesterWith(func() {
		InputOTP(value, InputOTPProps{Length: 4, Groups: []int{2, 0, 2}, AutoFocus: true})
	}, 400, 120, ui.TesterOptions{ReduceMotion: true})
	field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
	if !field.Invalid || field.Bounds.W != 144 || !r.Focused("One-time code") {
		t.Fatalf("invalid groups did not expose usable fallback: %+v", field)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reduced-motion OTP kept requesting blink frames")
	}
}

func TestOTPEmptyVisualCallbacksDoNotLeakIdentity(t *testing.T) {
	value, text := ui.NewSignal(""), ui.NewSignal("draft")
	show := ui.NewSignal(false)
	r := tester(func() {
		InputOTP(value, InputOTPProps{Groups: []int{2, 2}, Separator: func(_ int) {
			ui.Show(show.Get, func() { ui.Text("–") })
		}, SlotContent: func(p InputOTPSlotProps) {
			ui.Show(show.Get, func() { ui.Text(p.Char) })
		}})
		Input(text, InputProps{Label: "Following editor"})
	})
	click(t, r, "Following editor")
	show.Set(true)
	r.Frame()
	if !r.Focused("Following editor") {
		t.Fatal("empty OTP callback leaked identity into following editor")
	}
}

func TestOTPCallbacksCanFormatRejectAndResetCallerState(t *testing.T) {
	t.Run("format", func(t *testing.T) {
		value, completed := ui.NewSignal(""), ""
		r := tester(func() {
			InputOTP(value, InputOTPProps{Length: 4, OnChange: func(code string) { value.Set(strings.ToUpper(code)) }, OnComplete: func(code string) { completed = code }})
		})
		r.Key(0, ui.KeyTab)
		r.Type("abcd")
		field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
		if value.Get() != "ABCD" || completed != "ABCD" || field.Value != "ABCD" {
			t.Fatalf("caller formatting was overwritten: value=%q complete=%q field=%+v", value.Get(), completed, field)
		}
	})
	t.Run("reject", func(t *testing.T) {
		value, completed := ui.NewSignal(""), 0
		r := tester(func() {
			InputOTP(value, InputOTPProps{Length: 4, OnChange: func(string) { value.Set("") }, OnComplete: func(string) { completed++ }})
		})
		r.Key(0, ui.KeyTab)
		r.Type("abcd")
		if value.Get() != "" || completed != 0 {
			t.Fatalf("caller rejection was overwritten: value=%q complete=%d", value.Get(), completed)
		}
	})
	t.Run("reset after completion", func(t *testing.T) {
		value := ui.NewSignal("")
		var completed []string
		r := tester(func() {
			InputOTP(value, InputOTPProps{Length: 4, OnComplete: func(code string) { completed = append(completed, code); value.Set("") }})
		})
		r.Key(0, ui.KeyTab)
		r.Type("1234")
		r.Type("5678")
		field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
		if value.Get() != "" || field.Value != "" || !slices.Equal(completed, []string{"1234", "5678"}) {
			t.Fatalf("completion reset resurrected a code: value=%q field=%q codes=%v", value.Get(), field.Value, completed)
		}
	})
}

func TestOTPWindowBlurHidesActiveCaretAndStopsBlink(t *testing.T) {
	value := ui.NewSignal("")
	active := false
	r := tester(func() {
		InputOTP(value, InputOTPProps{Length: 4, SlotContent: func(p InputOTPSlotProps) {
			if p.Index == 0 {
				active = p.Active
			}
			InputOTPSlot(p)
		}})
	})
	r.Key(0, ui.KeyTab)
	if !active {
		t.Fatal("focused OTP did not activate its append slot")
	}
	r.SetFocused(false)
	r.Advance(time.Second)
	if active || r.FrameRequested() {
		t.Fatal("blurred OTP kept a fake caret or timer alive")
	}
}

func TestOTPRTLPhysicalArrowsAndCapturedRangeAcrossGroups(t *testing.T) {
	value := ui.NewSignal("123456")
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Groups: []int{3, 3}, SlotContent: func(p InputOTPSlotProps) {
			InputOTPSlot(p).Label(fmt.Sprintf("RTL slot %d", p.Index))
		}})

	})
	r.SetDirection(ui.RightToLeft)
	first, _ := r.Find("RTL slot 0")
	last, _ := r.Find("RTL slot 5")
	if first.X <= last.X {
		t.Fatalf("RTL did not mirror visual slots: first=%+v last=%+v", first, last)
	}
	r.ClickAt(ui.Point{X: first.X + 18, Y: first.Y + 18})
	r.Key(0, ui.KeyLeft)
	a, z := input.TextSelection()
	if a != 1 || z != 2 {
		t.Fatalf("RTL Left did not move to physical left slot: %d..%d", a, z)
	}
	r.Key(0, ui.KeyRight)
	a, z = input.TextSelection()
	if a != 0 || z != 1 {
		t.Fatalf("RTL Right did not return to first logical slot: %d..%d", a, z)
	}
	second, _ := r.Find("RTL slot 1")
	fifth, _ := r.Find("RTL slot 4")
	r.Press(ui.Point{X: second.X + 18, Y: second.Y + 18}, 0)
	r.MoveTo(ui.Point{X: fifth.X + 18, Y: fifth.Y + 18})
	r.Release(ui.Point{X: fifth.X + 18, Y: fifth.Y + 18})
	a, z = input.TextSelection()
	if a != 1 || z != 5 {
		t.Fatalf("captured group drag did not select logical range: %d..%d", a, z)
	}
	r.Type("AB")
	if value.Get() != "1AB6" {
		t.Fatalf("RTL captured range did not use native replacement: %q", value.Get())
	}
}

func TestOTPCustomSlotGeometryKeepsNativeHitTestingAndFocus(t *testing.T) {
	value := ui.NewSignal("1234")
	size, gap := ui.NewSignal(float32(48)), float32(12)
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Groups: []int{2, 2}, SlotWidthSource: size.Get, SlotHeightSource: size.Get, Gap: &gap,
			SlotContent: func(p InputOTPSlotProps) {
				InputOTPSlot(p).Label(fmt.Sprintf("Large slot %d", p.Index))
			}})

	})
	field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
	second, _ := r.Find("Large slot 1")
	third, _ := r.Find("Large slot 2")
	if field.Bounds.W != 232 || field.Bounds.H != 48 || second.W != 48 || third.X-second.X != 88 {
		t.Fatalf("custom geometry field=%+v second=%+v third=%+v", field.Bounds, second, third)
	}
	r.ClickAt(ui.Point{X: second.X + 24, Y: second.Y + 24})
	a, z := input.TextSelection()
	if a != 1 || z != 2 {
		t.Fatalf("custom-width native hit testing selected %d..%d", a, z)
	}
	size.Set(32)
	r.Frame()
	a, z = input.TextSelection()
	if !r.Focused("One-time code") || a != 1 || z != 2 {
		t.Fatalf("resizing remounted editor or lost selection: %d..%d", a, z)
	}
	r.Type("A")
	if value.Get() != "1A34" {
		t.Fatalf("custom-width overwrite=%q", value.Get())
	}
}

func TestOTPSelectedCompositionBackspaceAndTransformedPaste(t *testing.T) {
	value, changes := ui.NewSignal("1234"), 0
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Length: 4, PasteTransform: strings.ToUpper, OnChange: func(string) { changes++ }})

	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyHome)
	r.Compose("你", 1)
	if value.Get() != "1234" || changes != 0 {
		t.Fatalf("preedit removed caller's selected digit: value=%q changes=%d", value.Get(), changes)
	}
	r.Type("你")
	a, z := input.TextSelection()
	if value.Get() != "你234" || changes != 1 || a != 1 || z != 2 {
		t.Fatalf("native selected composition commit=%q changes=%d range=%d..%d", value.Get(), changes, a, z)
	}
	r.Key(0, ui.KeyBackspace)
	a, z = input.TextSelection()
	if value.Get() != "你34" || a != 0 || z != 1 {
		t.Fatalf("native Backspace removal/previous range=%q %d..%d", value.Get(), a, z)
	}
	r.Key(0, ui.KeyHome)
	r.Key(ui.Shift, ui.KeyRight)
	r.SetClipboard("ab")
	r.Command("paste")
	a, z = input.TextSelection()
	if value.Get() != "AB4" || a != 3 || z != 3 {
		t.Fatalf("transformed paste did not replace native range: value=%q range=%d..%d", value.Get(), a, z)
	}
}

func TestOTPVisibleCaretFocusAndInvalidPixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprintf("dark=%v", dark), func(t *testing.T) {
			tokens := theme.Light()
			if dark {
				tokens = theme.Dark()
			}
			value, invalid := ui.NewSignal(""), ui.NewSignal(false)
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					ui.Column().Style(s.Padding(20)).Children(func() { InputOTP(value, InputOTPProps{Length: 4, InvalidSource: invalid.Get}) })
				})
			}, 220, 100, ui.TesterOptions{ReduceMotion: true})
			field, _ := r.AccessByRole(ui.RoleTextField, "One-time code")
			before := r.Image().RGBAAt(int(field.Bounds.X+18), int(field.Bounds.Y+18))
			r.Key(0, ui.KeyTab)
			caret := r.Image().RGBAAt(int(field.Bounds.X+18), int(field.Bounds.Y+18))
			if caret == before {
				t.Fatalf("focused empty slot lacks visible native-selection caret: before=%v caret=%v foreground=%v", before, caret, tokens.Foreground)
			}
			focusRing := r.Image().RGBAAt(int(field.Bounds.X-2), int(field.Bounds.Y+18))
			invalid.Set(true)
			r.Frame()
			invalidRing := r.Image().RGBAAt(int(field.Bounds.X-2), int(field.Bounds.Y+18))
			border := r.Image().RGBAAt(int(field.Bounds.X), int(field.Bounds.Y+18))
			if invalidRing == focusRing || border.R != tokens.Destructive.R || border.G != tokens.Destructive.G || border.B != tokens.Destructive.B {
				t.Fatalf("invalid pixels did not replace focus treatment: focus=%v invalid=%v border=%v destructive=%v", focusRing, invalidRing, border, tokens.Destructive)
			}
			r.SetFocused(false)
			if pixel := r.Image().RGBAAt(int(field.Bounds.X+18), int(field.Bounds.Y+18)); pixel == caret {
				t.Fatalf("blur left the painted caret visible: %v", pixel)
			}
		})
	}
}

func TestOTPUnmountDropsNativeCompositionAndCallbacks(t *testing.T) {
	value, visible := ui.NewSignal("AB"), ui.NewSignal(true)
	changes, completed := 0, 0
	var input *ui.TextInputElement
	r := tester(func() {
		ui.Show(visible.Get, func() {
			input = InputOTP(value, InputOTPProps{Length: 4, AutoFocus: true, OnChange: func(string) { changes++ }, OnComplete: func(string) { completed++ }})
		})
	})
	r.Compose("你好", 2)
	if !input.Composing() || value.Get() != "AB" {
		t.Fatalf("preedit=%q composing=%v", value.Get(), input.Composing())
	}
	visible.Set(false)
	r.Frame()
	r.Type("界")
	if active, _ := r.TextInputActive(); active {
		t.Fatal("unmounted native editor retained text services")
	}
	if value.Get() != "AB" || changes != 0 || completed != 0 {
		t.Fatalf("unmounted composition dispatched: %q changes=%d complete=%d", value.Get(), changes, completed)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("unmounted editor retained caret timers")
	}
	visible.Set(true)
	r.Frame()
	if input.Composing() {
		t.Fatal("remounted editor inherited old marked text")
	}
	r.Type("12")
	if value.Get() != "AB12" || changes != 1 || completed != 1 {
		t.Fatalf("remount=%q changes=%d complete=%d", value.Get(), changes, completed)
	}
	visible.Set(false)
	r.Frame()
	visible.Set(true)
	r.Frame()
	if changes != 1 || completed != 1 {
		t.Fatal("initial full code fired on remount")
	}
}

func TestOTPUnrestrictedInputAndCallbackOrder(t *testing.T) {
	value := ui.NewSignal("")
	var events []string
	r := tester(func() {
		InputOTP(value, InputOTPProps{Length: 4, OnChange: func(code string) {
			events = append(events, fmt.Sprintf("change:%s:%s", code, value.Get()))
			value.Set(strings.ToUpper(code))
		}, OnComplete: func(code string) { events = append(events, fmt.Sprintf("complete:%s:%s", code, value.Get())) }})
	})
	r.Key(0, ui.KeyTab)
	r.Type("a!界?")
	if value.Get() != "A!界?" || !slices.Equal(events, []string{"change:a!界?:a!界?", "complete:A!界?:A!界?"}) {
		t.Fatalf("value=%q callbacks=%v", value.Get(), events)
	}
	events = nil
	value.Set("AB")
	r.Frame()
	value.Set("C#你！")
	r.Frame()
	if !slices.Equal(events, []string{"complete:C#你！:C#你！"}) {
		t.Fatalf("external update callbacks=%v", events)
	}
}

func TestOTPCompositionCancelRestoresSelectedText(t *testing.T) {
	value, changes := ui.NewSignal("1234"), 0
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Length: 4, OnChange: func(string) { changes++ }})

	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyHome)
	r.Compose("你", 1)
	r.Compose("", 0)
	a, z := input.TextSelection()
	if value.Get() != "1234" || changes != 0 || a != 0 || z != 1 {
		t.Fatalf("cancel=%q change=%d selection=%d..%d", value.Get(), changes, a, z)
	}
	r.Type("A")
	if value.Get() != "A234" || changes != 1 {
		t.Fatalf("cancel left invalid native selection: %q changes=%d", value.Get(), changes)
	}
}

func TestOTPClearedPreeditKeepsRangeForFollowingCommitAndUndo(t *testing.T) {
	for _, index := range []int{0, 3} {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			value, changes := ui.NewSignal("1234"), 0
			var input *ui.TextInputElement
			r := tester(func() {
				input = InputOTP(value, InputOTPProps{Length: 4, OnChange: func(string) { changes++ }, SlotContent: func(p InputOTPSlotProps) {
					InputOTPSlot(p).Label(fmt.Sprintf("Composition slot %d", p.Index))
				}})

			})
			bounds, _ := r.Find(fmt.Sprintf("Composition slot %d", index))
			r.ClickAt(ui.Point{X: bounds.X + 18, Y: bounds.Y + 18})
			r.Compose("你", 1)
			r.Compose("", 0)
			a, z := input.TextSelection()
			if value.Get() != "1234" || changes != 0 || a != index || z != index+1 {
				t.Fatalf("cleared mark published deletion/lost range: %q changes=%d range=%d..%d", value.Get(), changes, a, z)
			}
			r.Type("你")
			want := []rune("1234")
			want[index] = '你'
			if value.Get() != string(want) || changes != 1 {
				t.Fatalf("commit=%q want=%q changes=%d", value.Get(), string(want), changes)
			}
			r.Command("undo")
			if value.Get() != "1234" {
				t.Fatalf("native composition undo=%q", value.Get())
			}
		})
	}
}

func TestOTPRejectsOverflowingAndUnboundedSlotGroups(t *testing.T) {
	for _, props := range []InputOTPProps{
		{Length: math.MaxInt},
		{Groups: []int{math.MaxInt, math.MaxInt, 3}},
		{Groups: []int{2, -1, 2}},
	} {
		n, groups, valid := otpGroups(props)
		if valid || n <= 0 || n > 4096 || len(groups) != 1 || groups[0] != n {
			t.Fatalf("unsafe slot budget accepted: props=%+v n=%d groups=%v valid=%v", props, n, groups, valid)
		}
	}
}

func TestOTPDerivedGeometryStaysFiniteAndInvalid(t *testing.T) {
	maxGap := float32(math.MaxFloat32)
	for _, props := range []InputOTPProps{
		{Groups: []int{3, 3}, Gap: &maxGap},
		{Length: 4, SlotWidth: math.MaxFloat32},
	} {
		value := ui.NewSignal("")
		r := tester(func() { InputOTP(value, props) })
		field, ok := r.AccessByRole(ui.RoleTextField, "One-time code")
		if !ok || !field.Invalid || math.IsInf(float64(field.Bounds.W), 0) || math.IsNaN(float64(field.Bounds.W)) || field.Bounds.W > 4096*36+4095*32 {
			t.Fatalf("unsafe derived native bounds: %+v", field)
		}
	}
}

func TestOTPPasteTransformNotifiesWhenNativeTextWasUnchanged(t *testing.T) {
	for _, raw := range []string{"a", ""} {
		t.Run(fmt.Sprintf("raw=%q", raw), func(t *testing.T) {
			value, changes, changed := ui.NewSignal("abcd"), 0, false
			r := tester(func() {
				input := InputOTP(value, InputOTPProps{Length: 4, PasteTransform: func(text string) string {
					if text == "" {
						return "X"
					}
					return strings.ToUpper(text)
				}, OnChange: func(string) { changes++ }})
				input.Element.OnChange(func() { changed = true })
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyHome)
			r.SetClipboard(raw)
			r.Command("paste")
			want := "Abcd"
			if raw == "" {
				want = "Xbcd"
			}
			if value.Get() != want || changes != 1 || !changed {
				t.Fatalf("transform=%q want=%q changes=%d changed=%v", value.Get(), want, changes, changed)
			}
			field, ok := r.AccessByRole(ui.RoleTextField, "One-time code")
			if !ok || field.Value != want {
				t.Fatalf("transform did not reach native editor: %+v", field)
			}
			r.Command("undo")
			if value.Get() != "abcd" || changes != 2 {
				t.Fatalf("native undo=%q changes=%d", value.Get(), changes)
			}
			r.Command("redo")
			if value.Get() != want || changes != 3 {
				t.Fatalf("native redo=%q want=%q changes=%d", value.Get(), want, changes)
			}
			r.Advance(time.Second)
			if r.FrameRequested() || changes != 3 {
				t.Fatal("transformed paste retained frames or repeated its callback")
			}
		})
	}
}

func TestOTPTransformedMiddlePasteSelectsEndAsUpstream142(t *testing.T) {
	value, changes := ui.NewSignal("ABCD"), 0
	var input *ui.TextInputElement
	r := tester(func() {
		input = InputOTP(value, InputOTPProps{Length: 4, PasteTransform: strings.ToUpper, OnChange: func(string) { changes++ }, SlotContent: func(p InputOTPSlotProps) {
			InputOTPSlot(p).Label(fmt.Sprintf("Paste slot %d", p.Index))
		}})

	})
	second, _ := r.Find("Paste slot 1")
	r.ClickAt(ui.Point{X: second.X + 18, Y: second.Y + 18})
	r.SetClipboard("x")
	r.Command("paste")
	// The pinned source input.tsx:341–346 selects min(length,maxLength-1)
	// through length after transformed paste, regardless of replaced slot.
	a, z := input.TextSelection()
	if value.Get() != "AXCD" || changes != 1 || a != 3 || z != 4 {
		t.Fatalf("upstream transformed paste contract=%q changes=%d range=%d..%d", value.Get(), changes, a, z)
	}
	r.Command("undo")
	if value.Get() != "ABCD" {
		t.Fatalf("native transformed-paste undo=%q", value.Get())
	}
}

func TestOTPEmptyClipboardTransformValidatesBeforeRecordingUndo(t *testing.T) {
	value, replacement, completed := ui.NewSignal(""), "X", 0
	pattern := regexp.MustCompile(`^[0-9]+$`)
	var changes []string
	r := tester(func() {
		InputOTP(value, InputOTPProps{
			Length: 3, Pattern: pattern, PasteTransform: func(string) string { return replacement },
			OnChange: func(v string) { changes = append(changes, v) }, OnComplete: func(string) { completed++ },
		})
	})
	r.Key(0, ui.KeyTab)
	r.Type("12")
	r.SetClipboard("")
	r.Command("paste")
	if value.Get() != "12" || !slices.Equal(changes, []string{"12"}) || completed != 0 {
		t.Fatalf("invalid empty-clipboard transform changed the code: value=%q edits=%v completed=%d", value.Get(), changes, completed)
	}
	replacement = "3"
	r.Command("paste")
	if value.Get() != "123" || completed != 1 {
		t.Fatalf("valid transform did not complete the code: value=%q completed=%d", value.Get(), completed)
	}
	r.Command("undo")
	if value.Get() != "12" {
		t.Fatalf("first undo=%q, want the text before the accepted paste", value.Get())
	}
	r.Command("undo")
	if value.Get() != "" || !slices.Equal(changes, []string{"12", "123", "12", ""}) {
		t.Fatalf("rejected paste entered native history: value=%q edits=%v", value.Get(), changes)
	}
}

func TestOTPFieldInvalidStylesSlotsWithoutLeakingToFollowingEditor(t *testing.T) {
	value, outside := ui.NewSignal(""), ui.NewSignal("")
	r := tester(func() {
		Field(FieldProps{Label: "Required code", Error: "Enter the code"}, func() ui.Element {
			return InputOTP(value, InputOTPProps{Length: 4}).Element
		})
		InputOTP(outside, InputOTPProps{Length: 4, Label: "Outside code"})
	})
	field, ok := r.AccessByRole(ui.RoleTextField, "Required code")
	clean, otherOK := r.AccessByRole(ui.RoleTextField, "Outside code")
	if !ok || !otherOK || !field.Invalid || clean.Invalid {
		t.Fatalf("field invalid scope=%+v outside=%+v", field, clean)
	}
	pixel := r.Image().RGBAAt(int(field.Bounds.X+18), int(field.Bounds.Y-2))
	if pixel.R <= pixel.G+15 {
		t.Fatalf("Field error did not style OTP slots: %v", pixel)
	}
}
