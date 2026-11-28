package overlay

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDialogClosingContentLeavesInputAndAccessibilityImmediately(t *testing.T) {
	open := true
	actions := 0
	r := ui.NewTester(view(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{Title: "Publish"}, func() {
			if ui.Button(c, "Publish now").Clicked() {
				actions++
			}
		})
	}), 600, 420)
	r.Advance(300 * time.Millisecond)
	open = false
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
	outer, inner, actions := false, false, 0
	outerAttempts, innerAttempts := 0, 0
	var first, innerFirst, innerRestore, restore ui.Handle
	r := ui.NewTester(view(func(c *ui.Context) {
		if ui.Button(c, "Open outer").Clicked() {
			outer = true
		}
		if ui.Button(c, "Restore here").Bind(&restore).Clicked() {
			actions++
		}
		Dialog(c, &outer, DialogProps{Title: "Outer", HideClose: true, InitialFocus: &first, ReturnFocus: &restore,
			OnBeforeDismiss: func(ModalDismissReason) bool { outerAttempts++; return true },
			Footer:          func() { ui.Button(c, "Outer footer") }}, func() {
			ui.Button(c, "Outer first").Bind(&first)
			if ui.Button(c, "Open inner").Bind(&innerRestore).Clicked() {
				inner = true
			}
			Dialog(c, &inner, DialogProps{Title: "Inner", HideClose: true, InitialFocus: &innerFirst, ReturnFocus: &innerRestore,
				OnBeforeDismiss: func(ModalDismissReason) bool { innerAttempts++; return false }}, func() {
				ui.Button(c, "Inner first").Bind(&innerFirst)
				if ui.Button(c, "Close inner").Clicked() {
					inner = false
				}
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
	if !outer || !inner || outerAttempts != 0 || innerAttempts != 1 || !r.Focused("Inner first") {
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
	r.ClickAt(30, 82)
	if actions != 0 {
		t.Fatal("underlying window became interactive during modal exit")
	}
	r.Advance(200 * time.Millisecond)
	if !r.Focused("Open inner") || !outer {
		t.Fatalf("nested removal did not restore outer opener: outer=%v focus=%+v", outer, focusedModalControls(r))
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(200 * time.Millisecond)
	if outer || !r.Focused("Restore here") {
		t.Fatal("explicit return focus was lost on native scope removal")
	}
}

func TestNestedDialogFocusTargetsAreResolvedOncePerTransition(t *testing.T) {
	for _, scenario := range []string{"absent", "disabled"} {
		t.Run(scenario, func(t *testing.T) {
			outer, inner := true, false
			initialAvailable, returnAvailable := false, false
			var initial, restore ui.Handle
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				Dialog(c, &outer, DialogProps{Title: "Parent dialog", HideClose: true}, func() {
					ui.Button(c, "Continue in parent")
					if ui.Button(c, "Open child").Clicked() {
						inner = true
					}
					Dialog(c, &inner, DialogProps{Title: "Child dialog", HideClose: true, InitialFocus: &initial, ReturnFocus: &restore}, func() {
						ui.Button(c, "Continue in child")
						if initialAvailable || scenario == "disabled" {
							ui.Button(c, "Initial target").Bind(&initial).Disabled(!initialAvailable)
						}
					})
					if returnAvailable || scenario == "disabled" {
						ui.Button(c, "Return target").Bind(&restore).Disabled(!returnAvailable)
					}
				})
			}), 580, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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
			initialAvailable = true
			r.Frame()
			r.Frame()
			if !r.Focused("Continue in child") {
				t.Fatalf("a stale opening request moved focus: %v", focusedModalControls(r))
			}
			r.Key(0, ui.KeyEscape)
			if inner || !outer {
				t.Fatal("Escape did not close only the child")
			}
			click("Continue in parent")
			returnAvailable = true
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
			if !r.Focused("Return target") || r.FramePending() {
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
	open := true
	r := ui.NewTester(view(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{Title: "Reversible", HideClose: true}, func() { ui.Button(c, "Reversible action") })
	}), 600, 480)
	r.Advance(200 * time.Millisecond)
	open = false
	r.Frame()
	r.Advance(30 * time.Millisecond)
	open = true
	r.Frame()
	r.Advance(200 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleDialog, "Reversible"); !ok {
		t.Fatal("reopening during exit removed the modal")
	}
	if err := r.Click("Reversible action"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Reversible action") || r.FramePending() {
		t.Fatal("reopened content remained inert or animation never settled")
	}
}

func TestModalCompletionFollowsCommittedFocusAndIgnoresReversedExit(t *testing.T) {
	for _, kind := range []string{"dialog", "sheet", "alert", "reduced dialog"} {
		t.Run(kind, func(t *testing.T) {
			reduced := kind == "reduced dialog"
			var open bool
			var opener, initial ui.Handle
			var completed []bool
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				ui.Button(c, "Modal opener").Bind(&opener)
				content := func() { ui.Button(c, "Modal action").Bind(&initial) }
				onComplete := func(next bool) {
					if open != next || next && !initial.Focused(c) || !next && !opener.Focused(c) {
						t.Fatalf("completion %t preceded the committed state or its focus", next)
					}
					completed = append(completed, next)
				}
				switch kind {
				case "sheet":
					Sheet(c, &open, SheetProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete}, content)
				case "alert":
					AlertDialog(c, &open, AlertDialogProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete, Content: content})
				default:
					Dialog(c, &open, DialogProps{Title: "Lifecycle", InitialFocus: &initial, ReturnFocus: &opener, OnOpenChangeComplete: onComplete}, content)
				}
			}), 600, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			if len(completed) != 0 {
				t.Fatal("initially closed modal reported a transition")
			}
			open = true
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
				open = false
				r.Frame()
				r.Advance(25 * time.Millisecond)
				open = true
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
			if !slices.Equal(completed, want) || !r.Focused("Modal opener") || r.FramePending() {
				t.Fatalf("expected an idle closed modal with completion %v, got %v", want, completed)
			}
		})
	}
}

func TestDialogAndSheetDismissGuardPreservesNativeDraft(t *testing.T) {
	for _, sheet := range []bool{false, true} {
		t.Run(map[bool]string{false: "dialog", true: "sheet"}[sheet], func(t *testing.T) {
			open, allow := true, false
			var editor, opener ui.Handle
			var draft string
			var reasons []ModalDismissReason
			var changes int
			guard := func(reason ModalDismissReason) bool {
				if !open {
					t.Fatal("guard observed a committed close")
				}
				reasons = append(reasons, reason)
				return allow
			}
			changed := func(next bool) {
				if next || open {
					t.Fatal("close callback preceded the committed change")
				}
				changes++
			}
			closeLabel := "Close dialog"
			if sheet {
				closeLabel = "Close sheet"
			}
			r := ui.NewTesterWith(view(func(c *ui.Context) {
				if ui.Button(c, "Open draft").Bind(&opener).Clicked() {
					open = true
				}
				content := func() { ui.TextInput(c, &draft).Label("Draft editor").Bind(&editor) }
				if sheet {
					Sheet(c, &open, SheetProps{Title: "Draft", Side: Right, InitialFocus: &editor, ReturnFocus: &opener, OnBeforeDismiss: guard, OnOpenChange: changed}, content)
				} else {
					Dialog(c, &open, DialogProps{Title: "Draft", InitialFocus: &editor, ReturnFocus: &opener, OnBeforeDismiss: guard, OnOpenChange: changed}, content)
				}
			}), 680, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.Type("unsaved")
			r.Key(0, ui.KeyEscape)
			if !r.Focused("Draft editor") {
				t.Fatal("denied Escape lost editor focus")
			}
			r.ClickAt(4, 4)
			if err := r.Click(closeLabel); err != nil {
				t.Fatal(err)
			}
			if !open || draft != "unsaved" || changes != 0 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissEscape, ModalDismissOutsidePress, ModalDismissCloseButton}) {
				t.Fatalf("denied actions changed the modal or draft: open=%t draft=%q reasons=%v commits=%d", open, draft, reasons, changes)
			}
			if _, ok := r.AccessByRole(ui.RoleTextField, "Draft editor"); !ok {
				t.Fatal("denied close removed the editor from accessibility")
			}
			allow = true
			r.Key(0, ui.KeyEscape)
			if open || changes != 1 || len(reasons) != 4 || !r.Focused("Open draft") {
				t.Fatalf("accepted Escape failed to close once and restore focus: open=%t reasons=%v commits=%d", open, reasons, changes)
			}
			open = true
			r.Frame()
			allow, open = false, false
			r.Frame()
			if len(reasons) != 4 || changes != 1 {
				t.Fatal("programmatic close invoked the user dismissal callbacks")
			}
		})
	}
}

func TestAlertDialogGuardRespectsPendingAndDelaysCancelCallback(t *testing.T) {
	open, pending, allow := true, true, false
	var reasons []ModalDismissReason
	cancels := 0
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		AlertDialog(c, &open, AlertDialogProps{Title: "Pending confirmation", Pending: pending,
			OnBeforeDismiss: func(reason ModalDismissReason) bool { reasons = append(reasons, reason); return allow },
			OnCancel:        func() { cancels++ },
		})
	}), 680, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyEscape)
	r.ClickAt(4, 4)
	if !open || len(reasons) != 0 {
		t.Fatal("pending Escape or outside press reached the alert guard")
	}
	pending = false
	r.Frame()
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if !open || cancels != 0 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissCloseButton}) {
		t.Fatal("vetoed Cancel called OnCancel or closed the alert")
	}
	allow = true
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open || cancels != 1 || !slices.Equal(reasons, []ModalDismissReason{ModalDismissCloseButton, ModalDismissCloseButton}) {
		t.Fatal("accepted Cancel did not close and notify once")
	}
}

func TestAlertDialogPendingDisablesRepeatedActionAndEscape(t *testing.T) {
	open, pending, allowCancel, accepted, canceled := true, false, false, 0, 0
	r := ui.NewTester(view(func(c *ui.Context) {
		if AlertDialog(c, &open, AlertDialogProps{Title: "Publish changes", ActionLabel: "Publish", Pending: pending,
			AllowCancelWhilePending: allowCancel, OnCancel: func() { canceled++ }}) {
			accepted++
			pending = true
			c.Invalidate()
		}
	}), 600, 480)
	r.Advance(200 * time.Millisecond)
	if err := r.Click("Publish"); err != nil {
		t.Fatal(err)
	}
	a, _ := r.AccessByRole(ui.RoleButton, "Publish")
	cancel, _ := r.AccessByRole(ui.RoleButton, "Cancel")
	d, _ := r.AccessByRole(ui.RoleAlertDialog, "Publish changes")
	if accepted != 1 || !a.Disabled || !a.Busy || !cancel.Disabled || !d.Busy || !open {
		t.Fatalf("pending state incorrect: accepted=%d action=%+v cancel=%+v dialog=%+v", accepted, a, cancel, d)
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyEscape)
	r.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	if accepted != 1 || !open || canceled != 0 {
		t.Fatal("pending alert accepted another action or dismissal")
	}
	allowCancel = true
	r.Frame()
	if err := r.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open || canceled != 1 {
		t.Fatal("explicit cancellation during pending did not work")
	}
}

func TestSheetPhysicalAndLogicalSidesRTL(t *testing.T) {
	for _, logical := range []bool{false, true} {
		for _, side := range []Placement{Top, Bottom, Left, Right} {
			t.Run(fmt.Sprintf("%d/logical=%t", side, logical), func(t *testing.T) {
				open := false
				r := ui.NewTester(view(func(c *ui.Context) {
					Sheet(c, &open, SheetProps{Title: "Edge", Side: side, Size: 200, LogicalSide: logical}, func() { ui.Button(c, "Sheet action") })
				}), 600, 500)
				r.SetDirection(ui.RightToLeft)
				open = true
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
			open := true
			r := ui.NewTester(view(func(c *ui.Context) {
				AlertDialog(c, &open, AlertDialogProps{Title: "Delete workspace?", Description: "All projects are included.", Small: variant.small,
					Media: func() { ui.Box(c).Fill().Label("Warning media").Role(ui.RoleImage) },
					Content: func() {
						for i := 0; i < 25; i++ {
							ui.Text(c, fmt.Sprintf("Affected project %d", i)).Height(24)
						}
					},
				})
			}), variant.width, 500)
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
			if err := r.Click("Cancel"); err != nil {
				t.Fatal(err)
			}
			if open {
				t.Fatal("pinned cancel action was not reachable")
			}
		})
	}
}

func TestDialogLongContentCanScrollToLastActionWithinWindow(t *testing.T) {
	open, selected := true, false
	r := ui.NewTester(view(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{Title: "Long settings"}, func() {
			for i := 0; i < 30; i++ {
				ui.Text(c, fmt.Sprintf("Setting row %d", i)).Height(28)
			}
			if ui.Button(c, "Last setting").Clicked() {
				selected = true
			}
		})
	}), 600, 420)
	r.Advance(300 * time.Millisecond)
	panel, ok := r.AccessByRole(ui.RoleDialog, "Long settings")
	if !ok {
		t.Fatal("missing modal")
	}
	r.Scroll(panel.Bounds.X+panel.Bounds.W/2, panel.Bounds.Y+panel.Bounds.H/2, 0, 2000)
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
