package overlay

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverCancelableOpenChanges(t *testing.T) {
	type request struct {
		open   bool
		reason PopoverChangeReason
	}
	var requests []request
	var open, allow bool
	var draft string
	var outsidePresses int
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		trigger := ui.Button(c, "Edit settings")
		if ui.Button(c, "Outside").Absolute().Left(24).Top(260).Clicked() {
			outsidePresses++
		}
		InWindowPopover(c, trigger, &open, PopoverProps{OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
			if open == next {
				t.Fatal("open changed before its callback")
			}
			requests = append(requests, request{next, reason})
			return allow
		}}, func() { ui.TextInput(c, &draft).Label("Setting") })
	}), 440, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	click := func(label string) {
		t.Helper()
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	check := func(wantOpen bool, want ...request) {
		t.Helper()
		trigger, ok := r.AccessByRole(ui.RoleButton, "Edit settings")
		_, editorVisible := r.AccessByRole(ui.RoleTextField, "Setting")
		if !ok || open != wantOpen || trigger.Expanded != wantOpen || editorVisible != wantOpen || !slices.Equal(requests, want) {
			t.Fatalf("open=%v expanded=%v editor=%v requests=%v, want open=%v requests=%v",
				open, trigger.Expanded, editorVisible, requests, wantOpen, want)
		}
		requests = nil
	}
	click("Edit settings")
	check(false, request{true, PopoverTriggerPress})
	allow = true
	r.Key(0, ui.KeyEnter)
	check(true, request{true, PopoverTriggerPress})
	click("Setting")
	r.Type("draft")
	allow = false
	r.Key(0, ui.KeyEscape)
	check(true, request{false, PopoverEscape})
	if !r.Focused("Setting") || draft != "draft" {
		t.Fatalf("veto lost editor focus or draft: focus=%t draft=%q", r.Focused("Setting"), draft)
	}
	click("Outside")
	check(true, request{false, PopoverOutsidePress})
	click("Edit settings")
	check(true, request{false, PopoverTriggerPress})
	allow = true
	click("Edit settings")
	check(false, request{false, PopoverTriggerPress})
	click("Edit settings")
	check(true, request{true, PopoverTriggerPress})
	click("Setting")
	r.Key(0, ui.KeyEscape)
	check(false, request{false, PopoverEscape})
	if !r.Focused("Edit settings") {
		t.Fatal("Escape did not return focus to the trigger")
	}
	click("Edit settings")
	check(true, request{true, PopoverTriggerPress})
	click("Outside")
	check(false, request{false, PopoverOutsidePress})
	if outsidePresses != 2 || !r.Focused("Outside") {
		t.Fatalf("outside button lost click or focus: clicks=%d focus=%t", outsidePresses, r.Focused("Outside"))
	}
}

func TestInWindowPopoverManualTriggerAndProgrammaticState(t *testing.T) {
	var open, activate bool
	var changes []PopoverChangeReason
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		trigger := ui.Button(c, "Edit settings")
		if trigger.Clicked() && activate {
			open = true
		}
		InWindowPopover(c, trigger, &open, PopoverProps{
			ManualTrigger: true,
			OnOpenChange: func(_ bool, reason PopoverChangeReason) bool {
				changes = append(changes, reason)
				return true
			},
		}, func() { ui.Button(c, "Done") })
	}), 440, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := r.Click("Edit settings"); err != nil {
		t.Fatal(err)
	}
	if open || r.HasText("Done") {
		t.Fatal("manual trigger toggled the popover")
	}
	activate = true
	r.Key(0, ui.KeyEnter)
	if !open || !r.HasText("Done") || len(changes) != 0 {
		t.Fatalf("caller opening: open=%t visible=%t requests=%v", open, r.HasText("Done"), changes)
	}
	open = false
	r.Frame()
	if r.HasText("Done") || len(changes) != 0 {
		t.Fatalf("caller closing: visible=%t requests=%v", r.HasText("Done"), changes)
	}
	open = true
	r.Frame()
	r.Key(0, ui.KeyEscape)
	if open || r.HasText("Done") || !slices.Equal(changes, []PopoverChangeReason{PopoverEscape}) {
		t.Fatalf("Escape: open=%t visible=%t requests=%v", open, r.HasText("Done"), changes)
	}
}

func TestInWindowPopoverFocusTargetsAndCloseButton(t *testing.T) {
	var open, blockClose bool
	showReturn := true
	var editor, destination ui.Handle
	var closeReasons []PopoverChangeReason
	var draft string
	r := ui.NewTesterWith(view(func(c *ui.Context) {
		trigger := ui.Button(c, "Open editor")
		InWindowPopover(c, trigger, &open, PopoverProps{
			InitialFocus: &editor,
			ReturnFocus:  &destination,
			OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
				if !next {
					closeReasons = append(closeReasons, reason)
				}
				return next || !blockClose
			},
		}, func() {
			ui.Button(c, "Preview")
			ui.TextInput(c, &draft).Label("Edit value").Bind(&editor)
			InWindowPopoverClose(c, ui.Button(c, "Done"))
		})
		ui.Button(c, "Outside").Absolute().Left(24).Top(260)
		if !open && showReturn {
			ui.Button(c, "Reset value").Absolute().Left(120).Top(260).Bind(&destination)
		}
	}), 480, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	click := func(label string) {
		t.Helper()
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Open editor")
	if !r.Focused("Edit value") {
		t.Fatal("opening did not focus the specified editor")
	}
	r.Type("draft")
	click("Preview")
	r.Frame()
	if !r.Focused("Preview") {
		t.Fatal("rebuilding moved focus back to the editor")
	}
	blockClose = true
	click("Done")
	if !open || !r.Focused("Done") || draft != "draft" || !slices.Equal(closeReasons, []PopoverChangeReason{PopoverClosePress}) {
		t.Fatalf("vetoed close: open=%t focused=%t draft=%q reasons=%v", open, r.Focused("Done"), draft, closeReasons)
	}
	blockClose = false
	r.Key(0, ui.KeyEnter)
	if open || !r.Focused("Reset value") || !slices.Equal(closeReasons, []PopoverChangeReason{PopoverClosePress, PopoverClosePress}) {
		t.Fatalf("keyboard close: open=%t focused=%t reasons=%v", open, r.Focused("Reset value"), closeReasons)
	}
	open = true
	r.Frame()
	if !r.Focused("Edit value") {
		t.Fatal("programmatic opening did not focus the editor")
	}
	click("Outside")
	if open || !r.Focused("Outside") {
		t.Fatal("return target stole focus from the outside button")
	}
	showReturn = false
	click("Open editor")
	r.Key(0, ui.KeyEscape)
	if open || !r.Focused("Open editor") {
		t.Fatal("missing destination prevented native focus restoration")
	}
	showReturn = true
	r.Frame()
	if r.Focused("Reset value") {
		t.Fatal("missing destination received stale focus on a later mount")
	}
}
