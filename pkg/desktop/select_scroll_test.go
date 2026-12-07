package desktop

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestFlyoutSelectPreservesScrollBeforeChoosingFont(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	defer host.CloseAll()
	options := []control.Option{{Value: "", Label: "System default"}}
	for i := range 100 {
		options = append(options, control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Font %02d", i)})
	}
	selected, changes := ui.NewSignal(""), 0
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		if _, err := Select(host, "font", selected, control.SelectProps{Label: "Application font", Options: options, OnChange: func(string) { changes++ }}); err != nil {
			t.Fatal(err)
		}
	}, 340, 180, ui.TesterOptions{ReduceMotion: true})
	if err := parent.Click("Application font"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("font selector opened %d surfaces", len(backend.surfaces))
	}
	child := ui.NewTesterWith(backend.surfaces[0].view, 260, 480, ui.TesterOptions{ReduceMotion: true})
	access := func(role ui.AccessRole, label string) ui.AccessInfo {
		t.Helper()
		a, ok := child.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q with role %v", label, role)
		}
		return a
	}
	child.Key(0, ui.KeyEnd)
	panel := access(ui.RoleList, "Application font").Bounds
	x, y := panel.X+panel.W/2, panel.Y+panel.H/2
	child.MoveTo(ui.Point{X: x, Y: y})
	child.Scroll(ui.Point{X: x, Y: y}, 0, -640)
	before := access(ui.RoleListItem, "System default").Bounds.Y
	child.MoveTo(ui.Point{X: x + 1, Y: y})
	// Rebuilding options in the parent must also keep this child and position.
	parent.Frame()
	child.Frame()
	if after := access(ui.RoleListItem, "System default").Bounds.Y; math.Abs(float64(after-before)) > .1 {
		t.Fatalf("font list jumped after scrolling and hovering: first row y=%v, want %v", after, before)
	}
	if selected.Get() != "" || changes != 0 || !host.IsOpen("font") || len(backend.surfaces) != 1 {
		t.Fatal("browsing the font list changed the value or replaced the popup")
	}
	var target ui.AccessInfo
	for _, node := range child.AccessAll() {
		if node.Role == ui.RoleListItem && !node.Offscreen && node.Bounds.Y <= y && node.Bounds.Y+node.Bounds.H > y {
			target = node
			break
		}
	}
	if target.Name == "" || target.Name == "System default" {
		t.Fatal("no font under the pointer after scrolling")
	}
	want := ""
	for _, option := range options {
		if option.Label == target.Name {
			want = option.Value
			break
		}
	}
	child.ClickAt(ui.Point{X: x + 1, Y: y})
	parent.Frame()
	if changes != 1 || host.IsOpen("font") || selected.Get() != want {
		t.Fatalf("scrolled font was not committed once: target=%q selected=%q changes=%d", target.Name, selected.Get(), changes)
	}
}
