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
