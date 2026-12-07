package desktop

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDropdownMenuStyleChangeKeepsLiveSurfaceAndSelection(t *testing.T) {
	backend := &sizeBackend{}
	host := NewHostWithBackend(backend)
	stylePreset := ui.NewSignal(theme.StyleVega)
	tokens := func() *theme.Tokens {
		t := theme.Light()
		t.Style = stylePreset.Get()
		return t
	}
	open, checked := ui.NewSignal(true), ui.NewSignal(true)
	state := &MenuState{}
	items := []overlay.MenuItem{
		{Key: "edit", Label: "Edit", Group: "Actions"},
		{Key: "line", Separator: true},
		{Key: "pin", Label: "Pin item", Checked: checked, Inset: true},
		{Key: "more", Label: "More", Children: []overlay.MenuItem{{Key: "child", Label: "Child"}}},
	}
	chosen := ""
	options := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.ScopeFrom(tokens).Direction(ui.RightToLeft).Children(func() {

			anchor := ui.ButtonBase().Style(s.Width(112), s.Height(32)).Label("Open")
			err := DropdownMenu(host, "styles", anchor, open, state, MenuProps{
				Label: "Actions menu", Items: items, OnChoose: func(key string) { chosen = key },
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 520, 260, options)
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d Flyouts, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	child := ui.NewTesterWith(surface.view, float32(surface.spec.Width), float32(surface.spec.Height), options)
	checkGeometry := func(width, panelHeight, rowHeight, separator float32) {
		t.Helper()
		panel, present := child.AccessByRole(ui.RoleMenu, "Actions menu")
		item, presentItem := child.AccessByRole(ui.RoleMenuItemCheckBox, "Pin item")
		edit, presentEdit := child.AccessByRole(ui.RoleMenuItem, "Edit")
		if !present || !presentItem || !presentEdit || !item.Checked ||
			panel.Bounds.W != width || panel.Bounds.H != panelHeight ||
			item.Bounds.H != rowHeight || item.Bounds.Y-edit.Bounds.Y-edit.Bounds.H != separator {
			t.Fatalf("panel=%+v item=%+v first=%+v, want panel %vx%v, row height %v and separator space %v", panel.Bounds, item.Bounds, edit.Bounds, width, panelHeight, rowHeight, separator)
		}
	}
	checkGeometry(128, 143, 32, 9)
	child.Key(0, ui.KeyDown)
	if len(state.Highlighted) != 1 || state.Highlighted[0] != "pin" {
		t.Fatal("keyboard highlight did not reach the checkbox")
	}
	stylePreset.Set(theme.StyleLuma)
	parent.Frame()
	child.Resize(float32(surface.spec.Width), float32(surface.spec.Height))
	checkGeometry(192, 171, 36, 13)
	if len(backend.surfaces) != 1 || surface.closes != 0 || len(state.Highlighted) != 1 || state.Highlighted[0] != "pin" {
		t.Fatal("style change reopened the Flyout or lost the highlighted checkbox")
	}
	child.Key(0, ui.KeyEnter)
	if !open.Get() || checked.Get() || chosen != "pin" {
		t.Fatal("keyboard activation did not toggle the same checkbox and keep the Flyout open")
	}
}
