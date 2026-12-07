package overlay

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDialogClosingContentLeavesInputAndAccessibilityImmediately(t *testing.T) {
	open := ui.NewSignal(true)
	actions := 0
	r := ui.NewTester(view(func() {
		Dialog(open, DialogProps{Title: "Publish"}, func() {
			// TODO(mygo 1.0): this handler changes actions, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Publish now").OnClick(func() {
				actions++
			})
		})
	}), 600, 420)
	r.Advance(300 * time.Millisecond)
	open.Set(false)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleButton, "Publish now"); ok {
		t.Fatal("closing dialog still exposes an actionable button")
	}
	r.Key(0, ui.KeyEnter)
	if actions != 0 {
		t.Fatal("closing dialog accepted an action")
	}
}

func TestDialogNestedFocusInitialRestoreAndClosingTrap(t *testing.T) {
	outer, inner, actions := ui.NewSignal(false), ui.NewSignal(false), 0
	outerAttempts, innerAttempts := 0, 0
	var first, innerFirst, innerRestore, restore ui.Element
	r := ui.NewTester(view(func() {
		// TODO(mygo 1.0): this handler changes outer, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Open outer").OnClick(func() {
			outer.Set(true)
		})
		// TODO(mygo 1.0): this handler changes actions, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Restore here").Ref(&restore).OnClick(func() {
			actions++
		})
		Dialog(outer, DialogProps{Title: "Outer", HideClose: true, InitialFocus: &first, ReturnFocus: &restore,
			OnBeforeDismiss: func(ModalDismissReason) bool { outerAttempts++; return true },
			Footer:          func() { ui.Button("Outer footer") }}, func() {
			ui.Button("Outer first").Ref(&first)
			// TODO(mygo 1.0): this handler changes inner, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Open inner").Ref(&innerRestore).OnClick(func() {
				inner.Set(true)
			})
			Dialog(inner, DialogProps{Title: "Inner", HideClose: true, InitialFocus: &innerFirst, ReturnFocus: &innerRestore,
				OnBeforeDismiss: func(ModalDismissReason) bool { innerAttempts++; return false }}, func() {
				ui.Button("Inner first").Ref(&innerFirst)
				ui.Button("Close inner").OnClick(func() {
					inner.Set(false)
				})
			})
		})
	}), 600, 480)
	if err := r.Click("Open outer"); err != nil {
		t.Fatal(err)
	}
	r.Advance(200 * time.Millisecond)
	if !r.Focused("Outer first") {
		t.Fatal("initial focus did not use bound control")
	}
	if err := r.Click("Open inner"); err != nil {
		t.Fatal(err)
	}
	r.Advance(200 * time.Millisecond)
	if !r.Focused("Inner first") {
		t.Fatal("nested initial focus did not use bound control")
	}
	r.Key(0, ui.KeyEscape)
	if !outer.Get() || !inner.Get() || outerAttempts != 0 || innerAttempts != 1 || !r.Focused("Inner first") {
		t.Fatal("vetoed inner Escape escaped its native scope")
	}
	for i := 0; i < 6; i++ {
		r.Key(0, ui.KeyTab)
		if !r.Focused("Inner first") && !r.Focused("Close inner") {
			t.Fatal("Tab escaped nested native modal")
		}
	}
	if err := r.Click("Close inner"); err != nil {
		t.Fatal(err)
	}
	// Pointer input over the covered window must remain blocked during exit.
	r.ClickAt(ui.Point{X: 30, Y: 82})
	if actions != 0 {
		t.Fatal("underlying window became interactive during modal exit")
	}
	r.Advance(200 * time.Millisecond)
	if !r.Focused("Open inner") || !outer.Get() {
		t.Fatalf("nested removal did not restore outer opener: outer=%v focus=%+v", outer.Get(), focusedModalControls(r))
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(200 * time.Millisecond)
	if outer.Get() || !r.Focused("Restore here") {
		t.Fatal("explicit return focus was lost on native scope removal")
	}
}

func TestNestedDialogFocusTargetsAreResolvedOncePerTransition(t *testing.T) {
	for _, scenario := range []string{"absent", "disabled"} {
		t.Run(scenario, func(t *testing.T) {
			outer, inner := ui.NewSignal(true), ui.NewSignal(false)
			initialAvailable, returnAvailable := ui.NewSignal(false), ui.NewSignal(false)
			var initial, restore ui.Element
			r := ui.NewTesterWith(view(func() {
				Dialog(outer, DialogProps{Title: "Parent dialog", HideClose: true}, func() {
					ui.Button("Continue in parent")
					// TODO(mygo 1.0): this handler changes inner, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					ui.Button("Open child").OnClick(func() {
						inner.Set(true)
					})
					Dialog(inner, DialogProps{Title: "Child dialog", HideClose: true, InitialFocus: &initial, ReturnFocus: &restore}, func() {
						ui.Button("Continue in child")
						ui.Show(func() bool { return initialAvailable.Get() || scenario == "disabled" }, func() {
							ui.Button("Initial target").Ref(&initial).Disabled(func() bool { return !initialAvailable.Get() })
						})
					})
					ui.Show(func() bool { return returnAvailable.Get() || scenario == "disabled" }, func() {
						ui.Button("Return target").Ref(&restore).Disabled(func() bool { return !returnAvailable.Get() })
					})
				})
			}), 580, 420, ui.TesterOptions{ReduceMotion: true})
			click := func(label string) {
				t.Helper()
				if err := r.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			click("Open child")
			if !r.Focused("Continue in child") {
				t.Fatal("no native focus fallback when the initial target was unavailable")
			}
			initialAvailable.Set(true)
			r.Frame()
			r.Frame()
			if !r.Focused("Continue in child") {
				t.Fatalf("a stale opening request moved focus: %v", focusedModalControls(r))
			}
			r.Key(0, ui.KeyEscape)
			if inner.Get() || !outer.Get() {
				t.Fatal("Escape did not close only the child")
			}
			click("Continue in parent")
			returnAvailable.Set(true)
			r.Frame()
			r.Frame()
			if !r.Focused("Continue in parent") {
				t.Fatalf("a stale closing request moved focus: %v", focusedModalControls(r))
			}
			click("Open child")
			if !r.Focused("Initial target") {
				t.Fatal("next opening ignored an available initial target")
			}
			r.Key(0, ui.KeyEscape)
			if !r.Focused("Return target") || r.FrameRequested() {
				t.Fatalf("return target declared after dialog did not get focus: %v", focusedModalControls(r))
			}
		})
	}
}

func focusedModalControls(r *ui.Tester) []string {
	var names []string
	for _, a := range r.AccessAll() {
		if a.Focused {
			names = append(names, a.Name)
		}
	}
	return names
}

func TestDialogExitCanReverseWithoutReplacingNativeModal(t *testing.T) {
	open := ui.NewSignal(true)
	r := ui.NewTester(view(func() {
		Dialog(open, DialogProps{Title: "Reversible", HideClose: true}, func() { ui.Button("Reversible action") })
	}), 600, 480)
	r.Advance(200 * time.Millisecond)
	open.Set(false)
	r.Frame()
	r.Advance(30 * time.Millisecond)
	open.Set(true)
	r.Frame()
	r.Advance(200 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleDialog, "Reversible"); !ok {
		t.Fatal("reopening during exit removed the modal")
	}
	if err := r.Click("Reversible action"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Reversible action") || r.FrameRequested() {
		t.Fatal("reopened content remained inert or animation never settled")
	}
}

func TestModalCompletionFollowsCommittedFocusAndIgnoresReversedExit(t *testing.T) {
	for _, kind := range []string{"dialog", "sheet", "alert", "reduced dialog"} {
		t.Run(kind, func(t *testing.T) {
			reduced := kind == "reduced dialog"
			var open *ui.Signal[bool] = ui.NewSignal(false)
			var opener, initial ui.Element
			var completed []bool
			r := ui.NewTesterWith(view(func() {
				ui.Button("Modal opener").Ref(&opener)
				content := func() { ui.Button("Modal action").Ref(&initial) }
				onComplete := func(next bool) {
					if open.Get() != next || next && !initial.Focused() || !next && !opener.Focused() {
						t.Fatalf("completion %t preceded the committed state or its focus", next)
					}
					completed = append(completed, next)
				}
				switch kind {
				case "sheet":
					Sheet(open, SheetProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete}, content)
				case "alert":
					AlertDialog(open, AlertDialogProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete, Content: content})
				default:
					Dialog(open, DialogProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete}, content)
				}
			}), 600, 420, ui.TesterOptions{ReduceMotion: reduced})
			if len(completed) != 0 {
				t.Fatal("initially closed modal reported a transition")
			}
			open.Set(true)
			r.Frame()
			if !reduced {
				r.Advance(25 * time.Millisecond)
				if len(completed) != 0 {
					t.Fatal("entrance completed while it was visibly animating")
				}
				r.Advance(300 * time.Millisecond)
			}
			if !slices.Equal(completed, []bool{true}) {
				t.Fatalf("completed entrance reports = %v", completed)
			}
			if !reduced {
				open.Set(false)
				r.Frame()
				r.Advance(25 * time.Millisecond)
				open.Set(true)
				r.Frame()
				r.Advance(300 * time.Millisecond)
				if !slices.Equal(completed, []bool{true, true}) {
					t.Fatalf("reversal reported stale close or missed new entrance: %v", completed)
				}
			}
			r.Key(0, ui.KeyEscape)
			if !reduced {
				if completed[len(completed)-1] == false {
					t.Fatal("exit completed before the animation finished")
				}
				r.Advance(300 * time.Millisecond)
			}
			r.Frame()
			want := []bool{true, true, false}
			if reduced {
				want = []bool{true, false}
			}
			if !slices.Equal(completed, want) || !r.Focused("Modal opener") || r.FrameRequested() {
				t.Fatalf("expected an idle closed modal with completion %v, got %v", want, completed)
			}
		})
	}
}

func TestDialogAndSheetDismissGuardPreservesNativeDraft(t *testing.T) {
	for _, sheet := range []bool{false, true} {
		t.Run(map[bool]string{false: "dialog", true: "sheet"}[sheet], func(t *testing.T) {
			open, allow := ui.NewSignal(true), false
			var editor, opener ui.Element
			var draft *ui.Signal[string] = ui.NewSignal("")
			var reasons []ModalDismissReason
			var changes int
			guard := func(reason ModalDismissReason) bool {
				if !open.Get() {
					t.Fatal("guard observed a committed close")
				}
				reasons = append(reasons, reason)
				return allow
			}
			changed := func(next bool) {
				if next || open.Get() {
					t.Fatal("close callback preceded the committed change")
				}
				changes++
			}
			closeLabel := "Close dialog"
			if sheet {
				closeLabel = "Close sheet"
			}
			r := ui.NewTesterWith(view(func() {
				// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Open draft").Ref(&opener).OnClick(func() {
					open.Set(true)
				})
				content := func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
					ui.TextInput(draft).Label("Draft editor").Ref(&editor)
				}
				if sheet {
					Sheet(open, SheetProps{Title: "Draft", Side: Right, InitialFocus: &editor, ReturnFocus: &opener, OnBeforeDismiss: guard, OnOpenChange: changed}, content)
				} else {
					Dialog(open, DialogProps{Title: "Draft", InitialFocus: &editor, ReturnFocus: &opener, OnBeforeDismiss: guard, OnOpenChange: changed}, content)
				}
			}), 680, 420, ui.TesterOptions{ReduceMotion: true})
			r.Type("unsaved")
			r.Key(0, ui.KeyEscape)
			if !r.Focused("Draft editor") {
				t.Fatal("denied Escape lost editor focus")
			}
			r.ClickAt(ui.Point{X: 4, Y: 4})
			if err := r.Click(closeLabel); err != nil {
				t.Fatal(err)
			}
			if !open.Get() || draft.Get() != "unsaved" || changes != 0 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissEscape, ModalDismissOutsidePress, ModalDismissCloseButton}) {
				t.Fatalf("denied actions changed the modal or draft: open=%t draft=%q reasons=%v commits=%d", open.Get(), draft.Get(), reasons, changes)
			}
			if _, ok := r.AccessByRole(ui.RoleTextField, "Draft editor"); !ok {
				t.Fatal("denied close removed the editor from accessibility")
			}
			allow = true
			r.Key(0, ui.KeyEscape)
			if open.Get() || changes != 1 || len(reasons) != 4 || !r.Focused("Open draft") {
				t.Fatalf("accepted Escape failed to close once and restore focus: open=%t reasons=%v commits=%d", open.Get(), reasons, changes)
			}
			open.Set(true)
			r.Frame()
			{
				next1 := false
				open.Set(next1)
				allow = false
			}
			r.Frame()
			if len(reasons) != 4 || changes != 1 {
				t.Fatal("programmatic close invoked the user dismissal callbacks")
			}
		})
	}
}

func TestAlertDialogGuardRespectsPendingAndDelaysCancelCallback(t *testing.T) {
	open, pending, allow := ui.NewSignal(true), ui.NewSignal(true), false
	var reasons []ModalDismissReason
	cancels := 0
	r := ui.NewTesterWith(view(func() {
		AlertDialog(open, AlertDialogProps{Title: "Pending confirmation", PendingState: pending,
			OnBeforeDismiss: func(reason ModalDismissReason) bool { reasons = append(reasons, reason); return allow },
			OnCancel:        func() { cancels++ },
		})
	}), 680, 420, ui.TesterOptions{ReduceMotion: true})
	r.Key(0, ui.KeyEscape)
	r.ClickAt(ui.Point{X: 4, Y: 4})
	if !open.Get() || len(reasons) != 0 {
		t.Fatal("pending Escape or outside press reached the alert guard")
	}
	pending.Set(false)
	r.Frame()
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || cancels != 0 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissCloseButton}) {
		t.Fatal("vetoed Cancel called OnCancel or closed the alert")
	}
	allow = true
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || cancels != 1 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissCloseButton, ModalDismissCloseButton}) {
		t.Fatal("accepted Cancel did not close and notify once")
	}
}

func TestAlertDialogPendingDisablesRepeatedActionAndEscape(t *testing.T) {
	open, pending, allowCancel := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	accepted, canceled := 0, 0
	r := ui.NewTester(view(func() {
		ui.DynamicOn(allowCancel.Get, func(allow bool) {
			AlertDialog(open, AlertDialogProps{Title: "Publish changes", ActionLabel: "Publish", PendingState: pending,
				AllowCancelWhilePending: allow, OnCancel: func() { canceled++ }, OnAction: func() {
					accepted++
					pending.Set(true)
				},
			})
		})
	}), 600, 480)
	r.Advance(200 * time.Millisecond)
	if err := r.Click("Publish"); err != nil {
		t.Fatal(err)
	}
	a, _ := r.AccessByRole(ui.RoleButton, "Publish")
	cancel, _ := r.AccessByRole(ui.RoleButton, "Cancel")
	d, _ := r.AccessByRole(ui.RoleAlertDialog, "Publish changes")
	if accepted != 1 || !a.Disabled || !a.Busy || !cancel.Disabled || !d.Busy || !open.Get() {
		t.Fatalf("pending state incorrect: accepted=%d action=%+v cancel=%+v dialog=%+v", accepted, a, cancel, d)
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyEscape)
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	if accepted != 1 || !open.Get() || canceled != 0 {
		t.Fatal("pending alert accepted another action or dismissal")
	}
	allowCancel.Set(true)
	r.Frame()
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || canceled != 1 {
		t.Fatal("explicit cancellation during pending did not work")
	}
}

func TestSheetPhysicalAndLogicalSidesRTL(t *testing.T) {
	for _, logical := range []bool{false, true} {
		for _, side := range []Placement{Top, Bottom, Left, Right} {
			t.Run(fmt.Sprintf("%d/logical=%t", side, logical), func(t *testing.T) {
				open := ui.NewSignal(false)
				r := ui.NewTester(view(func() {
					Sheet(open, SheetProps{Title: "Edge", Side: side, Size: 200, LogicalSide: logical}, func() { ui.Button("Sheet action") })
				}), 600, 500)
				r.SetDirection(ui.RightToLeft)
				open.Set(true)
				r.Frame()
				r.Advance(300 * time.Millisecond)
				d, ok := r.AccessByRole(ui.RoleDialog, "Edge")
				physical := logicalSide(side, logical, ui.RightToLeft)
				x, y, w, h := float32(0), float32(0), float32(600), float32(200)
				if physical == Bottom {
					y = 300
				} else if physical == Left || physical == Right {
					w, h = 200, 500
					if physical == Right {
						x = 400
					}
				}
				if !ok || math.Abs(float64(d.Bounds.X-x))+math.Abs(float64(d.Bounds.Y-y))+math.Abs(float64(d.Bounds.W-w))+math.Abs(float64(d.Bounds.H-h)) > 1 {
					t.Fatalf("wrong side or size: %+v", d.Bounds)
				}
			})
		}
	}
}

func TestAlertDialogResponsiveMediaSmallFooterAndPinnedActions(t *testing.T) {
	for _, variant := range []struct {
		width     int
		small     bool
		wantWidth float32
	}{{500, false, 320}, {800, false, 512}, {500, true, 320}} {
		t.Run(fmt.Sprintf("%d/small=%v", variant.width, variant.small), func(t *testing.T) {
			open := ui.NewSignal(true)
			r := ui.NewTester(view(func() {
				AlertDialog(open, AlertDialogProps{Title: "Delete workspace?", Description: "All projects are included.", Small: variant.small,
					Media: func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Warning media").Role(ui.RoleImage)
					},
					Content: func() {
						for i := 0; i < 25; i++ {
							ui.Textf("Affected project %d", i).Style(s.Height(24))
						}
					},
				})
			}), float32(variant.width), 500)
			r.Advance(200 * time.Millisecond)
			d, _ := r.AccessByRole(ui.RoleAlertDialog, "Delete workspace?")
			media, _ := r.AccessByRole(ui.RoleImage, "Warning media")
			cancel, _ := r.AccessByRole(ui.RoleButton, "Cancel")
			action, _ := r.AccessByRole(ui.RoleButton, "Continue")
			if math.Abs(float64(d.Bounds.W-variant.wantWidth)) > 1 || d.Bounds.H > 468 {
				t.Fatalf("responsive alert bounds are wrong: %+v", d.Bounds)
			}
			if math.Abs(float64(media.Bounds.W-64))+math.Abs(float64(media.Bounds.H-64)) > 1 {
				t.Fatalf("media did not receive its source 64-DIP surface: %+v", media.Bounds)
			}
			if action.Bounds.Y+action.Bounds.H > d.Bounds.Y+d.Bounds.H-20 || cancel.Bounds.Y < d.Bounds.Y {
				t.Fatal("actions scrolled outside long alert")
			}
			if variant.small && (math.Abs(float64(action.Bounds.Y-cancel.Bounds.Y))+math.Abs(float64(action.Bounds.W-cancel.Bounds.W)) > 1) {
				t.Fatalf("small alert footer did not use two equal columns: cancel=%+v action=%+v", cancel.Bounds, action.Bounds)
			}
			if variant.width == 800 && !variant.small {
				r.Resize(500, 500)
				d, _ = r.AccessByRole(ui.RoleAlertDialog, "Delete workspace?")
				cancel, _ = r.AccessByRole(ui.RoleButton, "Cancel")
				action, _ = r.AccessByRole(ui.RoleButton, "Continue")
				if math.Abs(float64(d.Bounds.W-320)) > 1 || cancel.Bounds.Y <= action.Bounds.Y {
					t.Fatalf("open alert did not reflow after resize: panel=%+v cancel=%+v action=%+v", d.Bounds, cancel.Bounds, action.Bounds)
				}
			}
			if err := r.Click("Cancel"); err != nil {
				t.Fatal(err)
			}
			if open.Get() {
				t.Fatal("pinned cancel action was not reachable")
			}
		})
	}
}

func TestDialogLongContentCanScrollToLastActionWithinWindow(t *testing.T) {
	open, selected := ui.NewSignal(true), false
	r := ui.NewTester(view(func() {
		Dialog(open, DialogProps{Title: "Long settings"}, func() {
			for i := 0; i < 30; i++ {
				ui.Textf("Setting row %d", i).Style(s.Height(28))
			}
			// TODO(mygo 1.0): this handler changes selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Last setting").OnClick(func() {
				selected = true
			})
		})
	}), 600, 420)
	r.Advance(300 * time.Millisecond)
	panel, ok := r.AccessByRole(ui.RoleDialog, "Long settings")
	if !ok {
		t.Fatal("missing modal")
	}
	r.Scroll(ui.Point{X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.Y + panel.Bounds.H/2}, 0, 2000)
	r.Advance(300 * time.Millisecond)
	button, ok := r.AccessByRole(ui.RoleButton, "Last setting")
	if !ok || button.Bounds.Y < panel.Bounds.Y || button.Bounds.Y+button.Bounds.H > panel.Bounds.Y+panel.Bounds.H+1 {
		t.Fatalf("last setting remains outside constrained modal: panel=%+v button=%+v", panel.Bounds, button.Bounds)
	}
	if err := r.Click("Last setting"); err != nil {
		t.Fatal(err)
	}
	if !selected {
		t.Fatal("last setting action inaccessible")
	}
}
