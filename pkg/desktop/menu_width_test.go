package desktop_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestContextMenuMeasuresNativeRowsAndSubmenus(t *testing.T) {
	backend := &itemHeightBackend{}
	host := desktop.NewHostWithBackend(backend)
	state, open := desktop.MenuState{}, false
	label := "Open"
	caption := "Settings for the current workspace and its shared projects"
	props := desktop.MenuProps{Label: "Workspace menu", Items: []overlay.MenuItem{
		{Key: "open", Label: label},
		{Key: "tools", Label: "Tools", Children: []overlay.MenuItem{
			{Key: "settings", Label: "Settings", Group: caption, GroupInset: true},
			{Key: "more", Label: "More", Children: []overlay.MenuItem{{Label: "Help"}}},
		}},
	}}
	var wantRoot, wantSubmenu float32
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		host.BeginFrame()
		defer host.EndFrame()
		target := ui.ButtonBase(c).Size(360, 40).Label("Workspace")
		size := theme.ControlFontSize(c, 14, 0)
		width, _ := c.MeasureText(0, ui.Span{Text: label, Size: size})
		wantRoot = max(144, float32(math.Ceil(float64(width+24))))
		width, _ = c.MeasureText(0, ui.Span{Text: caption, Size: size * 12 / 14, Weight: 500})
		wantSubmenu = max(128, float32(math.Ceil(float64(width+48))))
		if _, err := desktop.ContextMenu(c, host, "work", target, &open, &state, props); err != nil {
			t.Fatal(err)
		}
	}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if err := parent.RightClick("Workspace"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d context surfaces, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	checkPanel := func(label string, want float32) {
		t.Helper()
		panel, ok := surface.tester.AccessByRole(ui.RoleMenu, label)
		if !ok || panel.Bounds.W != want {
			t.Fatalf("%s panel width=%v want=%v (present=%v)", label, panel.Bounds.W, want, ok)
		}
	}
	checkRoot := func(want float32) {
		t.Helper()
		checkPanel("Workspace menu", want)
		if len(backend.surfaces) != 1 || surface.closes != 0 || float32(surface.spec.Width) != want {
			t.Fatalf("root sizing did not keep its surface: count=%d closes=%d nativeWidth=%d want=%v", len(backend.surfaces), surface.closes, surface.spec.Width, want)
		}
	}
	checkRoot(wantRoot)
	label = "Open the shared project configuration for editing"
	props.Items[0].Label = label
	parent.Frame()
	checkRoot(wantRoot)
	parent.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1.25})
	checkRoot(wantRoot)
	if err := surface.tester.Click("Tools"); err != nil {
		t.Fatal(err)
	}
	// This injected backend has SizeSurface but no native FitContent fitter.
	surface.tester.SetSize(int(wantRoot+wantSubmenu+128+8), 220)
	checkPanel("Tools", wantSubmenu)
	if err := surface.tester.Click("More"); err != nil {
		t.Fatal(err)
	}
	checkPanel("More", 128)
	props.Width, props.Items[1].SubmenuWidth = 184, 176
	parent.Frame()
	checkRoot(184)
	surface.tester.SetSize(184+176+128+8, 220)
	checkPanel("Tools", 176)
	checkPanel("More", 128)
}

func TestDropdownMenuUsesLiveNativeTriggerWidth(t *testing.T) {
	backend := &itemHeightBackend{}
	host := desktop.NewHostWithBackend(backend)
	state, open := desktop.MenuState{}, true
	triggerWidth, zoom := float32(92), float32(1)
	props := desktop.MenuProps{Label: "Project actions", Items: []overlay.MenuItem{
		{Key: "more", Label: "More", Children: []overlay.MenuItem{{Key: "save", Label: "Save"}}},
	}}
	parent := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		c.SetZoom(zoom)
		host.BeginFrame()
		defer host.EndFrame()
		anchor := ui.ButtonBase(c).Size(triggerWidth, 40).Label("Actions")
		if _, err := desktop.DropdownMenu(c, host, "actions", anchor, &open, &state, props); err != nil {
			t.Fatal(err)
		}
	}, 640, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d dropdown surfaces, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	checkWidth := func(want int) {
		t.Helper()
		panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "Project actions")
		if !ok || panel.Bounds.W != float32(want) || surface.spec.Width != want || len(backend.surfaces) != 1 || surface.closes != 0 {
			t.Fatalf("dropdown width did not follow its trigger in place: panel=%v surface=%d want=%d count=%d closes=%d", panel.Bounds, surface.spec.Width, want, len(backend.surfaces), surface.closes)
		}
	}
	checkWidth(128)
	triggerWidth = 206
	parent.Frame()
	checkWidth(206)
	zoom = 1.25
	parent.Frame()
	checkWidth(258)
	if surface.spec.Anchor.W != triggerWidth*zoom {
		t.Fatalf("native trigger width=%v want=%v", surface.spec.Anchor.W, triggerWidth*zoom)
	}
	props.MinWidth = 280
	parent.Frame()
	checkWidth(280)
	triggerWidth = 240
	parent.Frame()
	checkWidth(300)
	props.Width = 164
	parent.Frame()
	checkWidth(164)
	if err := surface.tester.Click("More"); err != nil {
		t.Fatal(err)
	}
	surface.tester.SetSize(164+96+4, 180)
	if panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "More"); !ok || panel.Bounds.W != 96 {
		t.Fatalf("dropdown submenu did not use its own 96-DIP minimum: %+v", panel)
	}
	props.Width, props.MinWidth = 0, 0
	props.ItemContent = func(c *ui.Context, item overlay.MenuItem) { ui.Text(c, item.Label) }
	props.Revision++
	parent.Frame()
	checkWidth(192)
	surface.tester.SetSize(192+192+4, 180)
	if panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "More"); !ok || panel.Bounds.W != 192 {
		t.Fatalf("custom dropdown submenu did not retain the shared fallback: %+v", panel)
	}
}
