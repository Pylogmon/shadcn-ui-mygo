package overlay

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNativeDropdownSubmenuCheckedAndDisabled(t *testing.T) {
	checked := ui.NewSignal(false)
	chosen := ""
	items := []MenuItem{{Key: "locked", Label: "Locked", Disabled: true}, {Key: "pin", Label: "Pinned", Checked: checked}, {Key: "export", Label: "Export", Children: []MenuItem{{Key: "pdf", Label: "PDF"}}}, {Separator: true}, {Key: "remove", Label: "Remove", Destructive: true}}
	r := ui.NewTester(view(func() {
		NativeDropdownMenu(MenuProps{Items: items, OnChoose: func(v string) { chosen = v }}, func(b ui.Element) { button(b, "Native actions", false) })
	}), 220, 120)
	if err := r.Click("Native actions"); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.Menu(), "Export") {
		t.Fatalf("native menu %v", r.Menu())
	}
	if r.HasText("Pinned") {
		t.Fatal("system menu was rendered into the parent's UI tree")
	}
	if err := r.ChooseMenuItem("Locked"); err == nil {
		t.Fatal("disabled native action accepted")
	}
	if err := r.ChooseMenuItem("Pinned"); err != nil {
		t.Fatal(err)
	}
	if !checked.Get() || chosen != "pin" {
		t.Fatalf("checked=%v chosen=%q", checked.Get(), chosen)
	}
	if err := r.Click("Native actions"); err != nil {
		t.Fatal(err)
	}
	if err := r.ChooseMenuItem("Export", "PDF"); err != nil {
		t.Fatal(err)
	}
	if chosen != "pdf" {
		t.Fatal(chosen)
	}
}
func TestNativeContextAndMenubar(t *testing.T) {
	chosen := ""
	r := ui.NewTester(view(func() {
		b := ui.Box().Style(s.Width(120), s.Height(32)).Focusable().Label("Document")
		NativeContextMenu(b, MenuProps{OnChoose: func(v string) {
			chosen = v
		}, Items: []MenuItem{{Key: "rename", Label: "Rename"}}})
		NativeMenubar([]MenubarItem{{Label: "File", Items: []MenuItem{{Key: "new", Label: "New document"}}}}, func(v string) { chosen = v })
	}), 360, 200)
	if err := r.RightClick("Document"); err != nil {
		t.Fatal(err)
	}
	if err := r.ChooseMenuItem("Rename"); err != nil {
		t.Fatal(err)
	}
	if chosen != "rename" {
		t.Fatal(chosen)
	}
	if err := r.Click("File"); err != nil {
		t.Fatal(err)
	}
	if err := r.ChooseMenuItem("New document"); err != nil {
		t.Fatal(err)
	}
	if chosen != "new" {
		t.Fatal(chosen)
	}
}

func TestNativeMenuKeysAreScopedToTheirSubmenu(t *testing.T) {
	first, second := ui.NewSignal(false), ui.NewSignal(false)
	r := ui.NewTester(view(func() {
		NativeDropdownMenu(MenuProps{Items: []MenuItem{
			{Key: "first", Label: "First group", Children: []MenuItem{{Key: "pin", Label: "Pinned", Checked: first}}},
			{Key: "second", Label: "Second group", Children: []MenuItem{{Key: "pin", Label: "Pinned", Checked: second}}},
		}}, func(b ui.Element) { button(b, "Actions", false) })
	}), 300, 150)
	if err := r.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := r.ChooseMenuItem("Second group", "Pinned"); err != nil {
		t.Fatal(err)
	}
	if first.Get() || !second.Get() {
		t.Fatalf("submenu key collision mutated wrong state: first=%v second=%v", first.Get(), second.Get())
	}
}
