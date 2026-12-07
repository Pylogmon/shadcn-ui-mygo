package desktop_test

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestContextMenuMeasuresNativeRowsAndSubmenus(t *testing.T) {
	backend := &itemHeightBackend{}
	host := desktop.NewHostWithBackend(backend)
	state, open := desktop.MenuState{}, ui.NewSignal(false)
	label := "Open"
	caption := "Settings for the current workspace and its shared projects"
	props := desktop.MenuProps{Label: "Workspace menu", Items: []overlay.MenuItem{
		{Key: "open", Label: label},
		{Key: "tools", Label: "Tools", Children: []overlay.MenuItem{
			{Key: "settings", Label: "Settings", Group: caption, GroupInset: true},
			{Key: "more", Label: "More", Children: []overlay.MenuItem{{Label: "Help"}}},
		}},
	}}
	items := ui.NewSignalFunc(props.Items, nil)
	width := ui.NewSignal(float32(0))
	props.ItemsSource, props.WidthSource = items.Get, width.Get
	expected := func(scale float32) (float32, float32) {
		w := ui.ShapeText(label, s.FontSize(14*scale), 0).Width
		group := ui.ShapeText(caption, s.Of(s.FontSize(12*scale), s.FontWeight(500)), 0).Width
		return max(144, float32(math.Ceil(float64(w+24)))), max(128, float32(math.Ceil(float64(group+48))))
	}
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		target := ui.ButtonBase().Style(s.Width(360), s.Height(40)).Label("Workspace")

		if err := desktop.ContextMenu(host, "work", target, open, &state, props); err != nil {
			t.Fatal(err)
		}
	}, 640, 320, ui.TesterOptions{ReduceMotion: true})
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
	wantRoot, wantSubmenu := expected(1)
	checkRoot(wantRoot)
	label = "Open the shared project configuration for editing"
	props.Items[0].Label = label
	items.Set(props.Items)
	parent.Frame()
	surface.tester.Frame()
	wantRoot, wantSubmenu = expected(1)
	checkRoot(wantRoot)
	parent.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1.25})
	surface.tester.Frame()
	wantRoot, wantSubmenu = expected(1.25)
	checkRoot(wantRoot)
	if err := surface.tester.Click("Tools"); err != nil {
		t.Fatal(err)
	}
	// This injected backend has SizeSurface but no native FitContent fitter.
	surface.tester.Resize(float32(int(wantRoot+wantSubmenu+128+8)), 220)
	checkPanel("Tools", wantSubmenu)
	surface.tester.Key(0, ui.KeyHome)
	surface.tester.Key(0, ui.KeyDown)
	surface.tester.Key(0, ui.KeyRight)
	checkPanel("More", 128)
	width.Set(184)
	props.Items[1].SubmenuWidth = 176
	items.Set(props.Items)
	parent.Frame()
	surface.tester.Frame()
	checkRoot(184)
	surface.tester.Resize(float32(184+176+128+8), 220)
	checkPanel("Tools", 176)
	checkPanel("More", 128)
}

func TestDropdownMenuUsesLiveNativeTriggerWidth(t *testing.T) {
	backend := &itemHeightBackend{separateFrames: true}
	host := desktop.NewHostWithBackend(backend)
	state, open := desktop.MenuState{}, ui.NewSignal(true)
	triggerWidth, zoom := ui.NewSignal(float32(92)), ui.NewSignal(float32(1))
	width, minimum := ui.NewSignal(float32(0)), ui.NewSignal(float32(0))
	props := desktop.MenuProps{WidthSource: width.Get, MinWidthSource: minimum.Get, Label: "Project actions", Items: []overlay.MenuItem{
		{Key: "more", Label: "More", Children: []overlay.MenuItem{{Key: "save", Label: "Save"}}},
	}}
	parent := ui.NewTesterWith(func() {
		theme.Apply()
		c := ui.Current()
		ui.Watch(zoom.Get, func(z, _ float32) { c.SetZoom(z) })

		anchor := ui.ButtonBase().Style(s.Width(triggerWidth), s.Height(40)).Label("Actions")
		if err := desktop.DropdownMenu(host, "actions", anchor, open, &state, props); err != nil {
			t.Fatal(err)
		}
	}, 640, 320, ui.TesterOptions{ReduceMotion: true})
	if len(backend.surfaces) != 1 {
		t.Fatalf("opened %d dropdown surfaces, want 1", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	// The compositor mounts and resizes the child outside the parent's handlers.
	surface.mount()
	checkWidth := func(want int) {
		t.Helper()
		parent.Frame()
		// Deliver the compositor's resize outside the parent's event batch.
		surface.tester.Resize(float32(surface.spec.Width), float32(surface.spec.Height))
		surface.tester.Frame()
		panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "Project actions")
		if !ok || panel.Bounds.W != float32(want) || surface.spec.Width != want || len(backend.surfaces) != 1 || surface.closes != 0 {
			group, _ := surface.tester.AccessByRole(ui.RoleGroup, "Project actions")
			t.Fatalf("dropdown width did not follow its trigger in place: panel=%v group=%v canvas=%v surface=%d want=%d count=%d closes=%d", panel.Bounds, group.Bounds, surface.tester.Image().Bounds(), surface.spec.Width, want, len(backend.surfaces), surface.closes)
		}
	}
	checkWidth(128)
	triggerWidth.Set(206)
	parent.Frame()
	checkWidth(206)
	zoom.Set(1.25)
	parent.Frame()
	checkWidth(258)
	if surface.spec.Anchor.W != triggerWidth.Peek()*zoom.Peek() {
		t.Fatalf("native trigger width=%v want=%v", surface.spec.Anchor.W, triggerWidth.Peek()*zoom.Peek())
	}
	minimum.Set(280)
	parent.Frame()
	checkWidth(280)
	triggerWidth.Set(240)
	parent.Frame()
	checkWidth(300)
	width.Set(164)
	parent.Frame()
	checkWidth(164)
	if err := surface.tester.Click("More"); err != nil {
		t.Fatal(err)
	}
	surface.tester.Resize(float32(164+96+4), 180)
	if panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "More"); !ok || panel.Bounds.W != 96 {
		t.Fatalf("dropdown submenu did not use its own 96-DIP minimum: %+v", panel)
	}
}

func TestDropdownMenuCustomItemsUseIndependentWidth(t *testing.T) {
	backend := &itemHeightBackend{}
	host := desktop.NewHostWithBackend(backend)
	state, open := desktop.MenuState{}, ui.NewSignal(true)
	ui.NewTesterWith(func() {
		theme.Apply()
		anchor := ui.ButtonBase().Style(s.Width(240), s.Height(40)).Label("Actions")
		err := desktop.DropdownMenu(host, "custom-width", anchor, open, &state, desktop.MenuProps{Label: "Custom items",
			Items:       []overlay.MenuItem{{Key: "more", Label: "More", Children: []overlay.MenuItem{{Label: "Save"}}}},
			ItemContent: func(item overlay.MenuItem) { ui.Text(item.Label) }})
		if err != nil {
			t.Fatal(err)
		}
	}, 640, 320, ui.TesterOptions{ReduceMotion: true})
	surface := backend.surfaces[0]
	if panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "Custom items"); !ok || panel.Bounds.W != 192 || surface.spec.Width != 192 {
		t.Fatalf("custom menu took the trigger width: native=%d panel=%+v", surface.spec.Width, panel)
	}
	if err := surface.tester.Click("More"); err != nil {
		t.Fatal(err)
	}
	surface.tester.Resize(388, 180)
	if panel, ok := surface.tester.AccessByRole(ui.RoleMenu, "More"); !ok || panel.Bounds.W != 192 {
		t.Fatalf("custom dropdown submenu did not retain the shared fallback: %+v", panel)
	}
}
