package overlay

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInWindowPopoverCancelableOpenChanges(t *testing.T) {
	type request struct {
		open   bool
		reason PopoverChangeReason
	}
	var requests []request
	var (
		open  *ui.Signal[bool] = ui.NewSignal(false)
		allow bool
	)
	var draft *ui.Signal[string] = ui.NewSignal("")
	var outsidePresses int
	r := ui.NewTesterWith(view(func() {
		trigger := ui.Button("Edit settings")
		// TODO(mygo 1.0): this handler changes outsidePresses, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Outside").Style(s.Position(s.Absolute), s.Left(24), s.Top(260)).OnClick(func() {
			outsidePresses++
		})
		InWindowPopover(trigger, open, PopoverProps{OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
			if open.Get() == next {
				t.Fatal("open changed before its callback")
			}
			requests = append(requests, request{next, reason})
			return allow
		}}, func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
			ui.TextInput(draft).Label("Setting")
		})
	}), 440, 360, ui.TesterOptions{ReduceMotion: true})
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
		if !ok || open.Get() != wantOpen || trigger.Expanded != wantOpen || editorVisible != wantOpen || !slices.Equal(requests, want) {
			t.Fatalf("open=%v expanded=%v editor=%v requests=%v, want open=%v requests=%v",
				open.Get(), trigger.Expanded, editorVisible, requests, wantOpen, want)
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
	if !r.Focused("Setting") || draft.Get() != "draft" {
		t.Fatalf("veto lost editor focus or draft: focus=%t draft=%q", r.Focused("Setting"), draft.Get())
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
	var (
		open     *ui.Signal[bool] = ui.NewSignal(false)
		activate bool
	)
	var changes []PopoverChangeReason
	r := ui.NewTesterWith(view(func() {
		trigger := ui.Button("Edit settings")
		trigger.OnClick(func() {
			if activate {
				open.Set(true)
			}
		})
		InWindowPopover(trigger, open, PopoverProps{
			ManualTrigger: true,
			OnOpenChange: func(_ bool, reason PopoverChangeReason) bool {
				changes = append(changes, reason)
				return true
			},
		}, func() { ui.Button("Done") })
	}), 440, 360, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Edit settings"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || r.HasText("Done") {
		t.Fatal("manual trigger toggled the popover")
	}
	activate = true
	r.Key(0, ui.KeyEnter)
	if !open.Get() || !r.HasText("Done") || len(changes) != 0 {
		t.Fatalf("caller opening: open=%t visible=%t requests=%v", open.Get(), r.HasText("Done"), changes)
	}
	open.Set(false)
	r.Frame()
	if r.HasText("Done") || len(changes) != 0 {
		t.Fatalf("caller closing: visible=%t requests=%v", r.HasText("Done"), changes)
	}
	open.Set(true)
	r.Frame()
	r.Key(0, ui.KeyEscape)
	if open.Get() || r.HasText("Done") || !slices.Equal(changes, []PopoverChangeReason{PopoverEscape}) {
		t.Fatalf("Escape: open=%t visible=%t requests=%v", open.Get(), r.HasText("Done"), changes)
	}
}

func TestInWindowPopoverFocusTargetsAndCloseButton(t *testing.T) {
	var (
		open       *ui.Signal[bool] = ui.NewSignal(false)
		blockClose bool
	)
	showReturn := ui.NewSignal(true)
	var editor, destination ui.Element
	var closeReasons []PopoverChangeReason
	var draft *ui.Signal[string] = ui.NewSignal("")
	r := ui.NewTesterWith(view(func() {
		trigger := ui.Button("Open editor")
		InWindowPopover(trigger, open, PopoverProps{
			InitialFocus: &editor,
			ReturnFocus:  &destination,
			OnOpenChange: func(next bool, reason PopoverChangeReason) bool {
				if !next {
					closeReasons = append(closeReasons, reason)
				}
				return next || !blockClose
			},
		}, func() {
			ui.Button("Preview")
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep draft in a *ui.Signal and pass it
			ui.TextInput(draft).Label("Edit value").Ref(&editor)
			InWindowPopoverClose(ui.Button("Done"))
		})
		ui.Button("Outside").Style(s.Position(s.Absolute), s.Left(24), s.Top(260))
		ui.Show(func() bool { return !open.Get() && showReturn.Get() }, func() {
			ui.Button("Reset value").Style(s.Position(s.Absolute), s.Left(120), s.Top(260)).Ref(&destination)
		})
	}), 480, 360, ui.TesterOptions{ReduceMotion: true})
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
	if !open.Get() || !r.Focused("Done") || draft.Get() != "draft" || !slices.Equal(closeReasons, []PopoverChangeReason{PopoverClosePress}) {
		t.Fatalf("vetoed close: open=%t focused=%t draft=%q reasons=%v", open.Get(), r.Focused("Done"), draft.Get(), closeReasons)
	}
	blockClose = false
	r.Key(0, ui.KeyEnter)
	if open.Get() || !r.Focused("Reset value") || !slices.Equal(closeReasons, []PopoverChangeReason{PopoverClosePress, PopoverClosePress}) {
		t.Fatalf("keyboard close: open=%t focused=%t reasons=%v", open.Get(), r.Focused("Reset value"), closeReasons)
	}
	open.Set(true)
	r.Frame()
	if !r.Focused("Edit value") {
		t.Fatal("programmatic opening did not focus the editor")
	}
	click("Outside")
	if open.Get() || !r.Focused("Outside") {
		t.Fatal("return target stole focus from the outside button")
	}
	showReturn.Set(false)
	click("Open editor")
	r.Key(0, ui.KeyEscape)
	if open.Get() || !r.Focused("Open editor") {
		t.Fatal("missing destination prevented native focus restoration")
	}
	showReturn.Set(true)
	r.Frame()
	if r.Focused("Reset value") {
		t.Fatal("missing destination received stale focus on a later mount")
	}
}
