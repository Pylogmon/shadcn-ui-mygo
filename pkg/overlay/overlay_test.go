package overlay

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func view(fn func()) func() {
	return func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Align(s.Start)).Children(func() { fn() })
	}
}

func TestDropdownKeyboardSkipsDisabledAndRestoresFocus(t *testing.T) {
	open, checked := ui.NewSignal(false), ui.NewSignal(false)
	chosen := ""
	tt := ui.NewTester(view(func() {
		DropdownMenu(open, MenuProps{OnChoose: func(value string) {
			chosen = value
		}, Items: []MenuItem{{Key: "disabled", Label: "Unavailable", Disabled: true}, {Key: "pin", Label: "Pinned", Checked: checked}, {Key: "sort", Label: "Sort", Children: []MenuItem{{Key: "name", Label: "Name"}, {Key: "date", Label: "Date"}}}}}, func(b ui.Element) { button(b, "Actions", false) })
	}), 480, 400)
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !checked.Get() || chosen != "pin" || open.Get() {
		t.Fatalf("checked=%v, chosen=%q, open=%v", checked.Get(), chosen, open.Get())
	}
	if !tt.Focused("Actions") {
		t.Fatal("focus did not return to the trigger")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != "date" || open.Get() {
		t.Fatalf("nested menu chose %q, open=%v", chosen, open.Get())
	}
}

func TestContextMenuSecondaryClick(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(view(func() {
		target := ui.Box().Style(s.Padding(16)).Focusable().Label("Document").Children(func() { ui.Text("Document") })
		ContextMenu(target, MenuProps{Items: []MenuItem{{Key: "rename", Label: "Rename"}}, OnChoose: func(key string) { chosen = key }})
	}), 400, 300)
	if err := tt.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Rename"); err != nil {
		t.Fatal(err)
	}
	if chosen != "rename" {
		t.Fatalf("chose %q", chosen)
	}
}

func TestDialogEscapeAndFocusRestoration(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(view(func() {
		// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Button("Open dialog").OnClick(func() {
			open.Set(true)
		})
		Dialog(open, DialogProps{Title: "Edit profile", Description: "Your public details"}, func() { ui.Button("Save profile") })
	}), 640, 480)
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if info, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok || info.Description != "Your public details" {
		t.Fatalf("dialog accessibility=%+v, found=%v", info, ok)
	}
	if err := tt.Click("Save profile"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Get() {
		t.Fatal("Escape did not close")
	}
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); ok {
		t.Fatal("dialog remained after exit")
	}
	if !tt.Focused("Open dialog") {
		t.Fatal("focus did not return to opening button")
	}
}

func TestAlertDialogRequiresExplicitResponse(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(view(func() {
		AlertDialog(open, AlertDialogProps{Title: "Delete account?", Description: "This cannot be undone", ActionLabel: "Delete"})
	}), 640, 480)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Delete account?"); !ok {
		t.Fatal("missing alert-dialog role")
	}
	tt.ClickAt(ui.Point{X: 3, Y: 3})
	if !open.Get() {
		t.Fatal("backdrop dismissed alert dialog")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if open.Get() {
		t.Fatal("Cancel did not close alert dialog")
	}
}

func TestCommandFiltersKeywordsAndSkipsDisabled(t *testing.T) {
	query, chosen := ui.NewSignal(""), ""
	tt := ui.NewTester(view(func() {
		Command(query, CommandProps{OnSelect: func(item CommandItem) {
			chosen = item.Value
		}, Width: 360, AutoFocus: true, Items: []CommandItem{{Value: "locked", Label: "Print locked", Disabled: true}, {Value: "print", Label: "Print document", Keywords: []string{"paper"}}, {Value: "settings", Label: "Settings"}}})
	}), 480, 400)
	tt.Type("paper")
	if !tt.HasText("Print document") || tt.HasText("Settings") {
		t.Fatalf("wrong filtered results: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "print" {
		t.Fatalf("Enter chose %q", chosen)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("nonsense")
	if !tt.HasText("No results found.") {
		t.Fatal("missing empty state")
	}
}

func TestToastActionAndClose(t *testing.T) {
	undo := false
	tt := ui.NewTester(view(func() {
		ui.Button("Notify").OnClick(func() {
			Toast(ui.Toast{Title: "Deleted", Action: "Undo", OnAction: func() { undo = true }, Timeout: -1})
		})
		Toaster()
	}), 640, 480)
	if err := tt.Click("Notify"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if !undo {
		t.Fatal("toast action did not execute")
	}
	tt.Advance(time.Second)
	if tt.HasText("Deleted") {
		t.Fatal("action did not dismiss toast")
	}
}
