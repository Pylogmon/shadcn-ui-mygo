package desktop_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestMenubarMeasuresUnspecifiedPanelWidth(t *testing.T) {
	b := &itemHeightBackend{}
	host := desktop.NewHostWithBackend(b)
	state := desktop.MenubarState{}
	longLabel := "Open the current project configuration"
	shortcut := "⌘⇧P"
	group := "Additional tools for the current workspace"
	checked := ui.NewSignal(true)
	items := []overlay.MenubarItem{
		{Key: "file", Label: "File", Items: []overlay.MenuItem{
			{Key: "settings", Label: longLabel, Shortcut: shortcut, Icon: outlined.Settings(), Inset: true, Checked: checked},
		}},
		{Key: "view", Label: "View", Items: []overlay.MenuItem{
			{Key: "find", Label: "Find"},
			{Key: "more", Label: "More", Children: []overlay.MenuItem{{Key: "open", Label: "Open", Group: group, GroupInset: true}}},
		}},
	}
	itemsSource := ui.NewSignalFunc(items, nil)
	label := ui.NewSignal(longLabel)
	var expected, expectedSubmenu float32
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		type measurements struct {
			label string
			font  float32
		}
		ui.Watch(func() measurements { return measurements{label.Get(), theme.ControlFontSize(14, 0)} }, func(state, _ measurements) {
			labelWidth := ui.ShapeText(state.label, s.FontSize(state.font), 0).Width
			shortcutSize := state.font * 12 / 14
			shortcutWidth := ui.ShapeText(shortcut, s.Of(s.FontSize(shortcutSize), s.LetterSpacing(shortcutSize*.1)), 0).Width
			expected = float32(math.Ceil(float64(labelWidth + shortcutWidth + 8 + 32 + 32 + 16 + 16)))
			groupWidth := ui.ShapeText(group, s.Of(s.FontSize(state.font), s.FontWeight(500)), 0).Width
			expectedSubmenu = float32(math.Ceil(float64(groupWidth + 8 + 32 + 8)))
		})
		if _, err := desktop.Menubar(host, "intrinsic", &state, desktop.MenubarProps{ItemsSource: itemsSource.Get}); err != nil {
			t.Fatal(err)
		}
	}, 540, 240, ui.TesterOptions{ReduceMotion: true})
	if err := parent.Click("File"); err != nil {
		t.Fatal(err)
	}
	surface := b.surfaces[0]
	checkWidth := func(label string, want float32) {
		t.Helper()
		node, ok := surface.tester.AccessByRole(ui.RoleMenu, label)
		if !ok || node.Bounds.W != want || surface.spec.Width != int(want) || len(b.surfaces) != 1 {
			t.Fatalf("%s did not keep the expected width on the same surface: bounds=%+v native=%d want=%v",
				label, node.Bounds, surface.spec.Width, want)
		}
	}
	checkWidth("File", expected)
	surface.tester.Key(0, ui.KeyRight)
	parent.Frame()
	checkWidth("View", 144)
	surface.tester.Key(0, ui.KeyDown)
	surface.tester.Key(0, ui.KeyRight)
	surface.tester.Resize(float32(int(144+expectedSubmenu+4)), 200)
	if sub, ok := surface.tester.AccessByRole(ui.RoleMenu, "More"); !ok || sub.Bounds.W != expectedSubmenu {
		t.Fatalf("the submenu group caption did not drive its width: %+v want %v", sub, expectedSubmenu)
	}
	surface.tester.Key(0, ui.KeyLeft)
	longLabel = "Open the current project configuration and restore its defaults"
	items[0].Items[0].Label = longLabel
	itemsSource.Set(items)
	label.Set(longLabel)
	surface.tester.Key(0, ui.KeyLeft)
	parent.Frame()
	checkWidth("File", expected)
	parent.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1.2})
	parent.Frame()
	surface.tester.Frame()
	checkWidth("File", expected)
}

// One independent-window flow verifies per-menu sizing, child events before a
// parent reanchor, and the same native editor surviving a width-only change.
// The injected backend exposes SetSize; it does not simulate an OS fitter.
func TestMenubarPerMenuWidthIndependentWindowWorkflow(t *testing.T) {
	b := &itemHeightBackend{}
	h := desktop.NewHostWithBackend(b)
	state := desktop.MenubarState{}
	native := ui.NewSignal(false)
	note, chosen := ui.NewSignal(""), ""
	mounted := 0
	var editor *ui.TextInputElement
	var editorBounds ui.Rect
	var menuErr error
	p := desktop.MenubarProps{Width: 224, Placement: mygo.PlacementBottomStart, KeepOpenOnSelect: true, Items: []overlay.MenubarItem{
		{Key: "file", Label: "File", Width: 260, Items: []overlay.MenuItem{{Key: "open", Label: "Open file"}}},
		{Key: "view", Label: "View", Width: 176, Items: []overlay.MenuItem{{Key: "note", Label: "Note"}, {Key: "nested", Label: "Nested tools", SubmenuWidth: 176, Children: []overlay.MenuItem{{Key: "nested-action", Label: "Nested action"}}}}},
		{Key: "tools", Label: "Tools", Items: []overlay.MenuItem{{Key: "find", Label: "Find"}}},
	}}
	items := ui.NewSignalFunc(p.Items, nil)
	width := ui.NewSignal(p.Width)
	p.ItemsSource, p.WidthSource = items.Get, width.Get
	p.OnError = func(err error) { menuErr = err }
	p.ItemContent = func(item overlay.MenuItem) {
		if item.Key == "note" {
			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep note in a *ui.Signal and pass it
			editor = ui.TextInputBase(note)
			editor.Label("Menu note").Style(s.Width(s.Fill), s.Height(24), s.Basis(24), s.Grow(0))
			func() bool { mounted++; return true }()
			editorBounds = editor.LayoutBounds()
		} else {
			ui.Text(item.Label).Style(s.SingleLine(true))
		}
	}
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.Show(native.Get, func() {
				menuErr = nil
				ui.Current().SetMenuPresentation(ui.SystemMenus)
				desktop.NativeMenubar(items.Peek(), func(key string) { chosen = key })
			}, func() {
				p.OnChoose = func(key string) { chosen = key }
				_, menuErr = desktop.Menubar(h, "width-bar", &state, p)
			})
		})
	}, 500, 240, ui.TesterOptions{ReduceMotion: true})
	if err := parent.Click("File"); err != nil {
		t.Fatal(err)
	}
	if menuErr != nil || len(b.surfaces) != 1 || !state.Open.Peek() {
		t.Fatalf("independent menu did not open: %v", menuErr)
	}
	surface := b.surfaces[0]
	child := surface.tester
	panelWidth := func(label string, want float32) {
		t.Helper()
		a, ok := child.AccessByRole(ui.RoleMenu, label)
		if !ok || math.Abs(float64(a.Bounds.W-want)) > .1 {
			t.Fatalf("%s panel width=%v want%.1f", label, a.Bounds, want)
		}
	}
	panelWidth("File", 260)
	if surface.spec.Width != 260 {
		t.Fatalf("initial native width=%d want260", surface.spec.Width)
	}
	child.Key(0, ui.KeyRight)
	panelWidth("View", 176)
	if state.Active.Peek() != "view" || surface.spec.Width != 260 {
		t.Fatal("child sibling event required or fabricated a parent resize frame")
	}
	parent.Frame()
	if len(b.surfaces) != 1 || surface.closes != 0 || surface.spec.Width != 176 {
		t.Fatal("sibling reanchor replaced the surface or ignored its width")
	}
	child.Advance(150 * time.Millisecond)
	viewMounts := mounted
	field, ok := child.Find("Menu note")
	if !ok {
		t.Fatalf("custom content did not construct its actual editor: mounted=%d bounds=%v", mounted, editorBounds)
	}
	child.ClickAt(ui.Point{X: field.X + field.W/2, Y: field.Y + field.H/2})
	child.Type("native-width")
	child.Key(ui.Cmd, ui.KeyA)
	child.Frame()
	p.Items[1].Width = 192
	items.Set(p.Items)
	parent.Frame()
	start, end := editor.TextSelection()
	if surface.spec.Width != 192 || len(b.surfaces) != 1 || surface.closes != 0 || mounted != viewMounts || note.Peek() != "native-width" || !child.Focused("Menu note") || start != 0 || end != len(note.Peek()) {
		t.Fatalf("width refresh lost editor identity or selection: spec=%d mounts=%d note=%q selection=%d..%d", surface.spec.Width, mounted, note.Peek(), start, end)
	}
	panelWidth("View", 192)
	// Nested widths refresh on the existing surface, even when a child event
	// precedes its parent's item-data fingerprint/invalidating frame.
	if err := child.Click("Nested tools"); err != nil {
		t.Fatal(err)
	}
	child.Resize(500, 240)
	child.Frame()
	panelWidth("Nested tools", 176)
	p.Items[1].Items[1].SubmenuWidth = 240
	items.Set(p.Items)
	child.Key(0, ui.KeyDown)
	panelWidth("Nested tools", 240)
	parent.Frame()
	if len(b.surfaces) != 1 || surface.closes != 0 || surface.spec.Width != 192 {
		t.Fatal("nested width change ignored fingerprint or replaced its surface")
	}
	panelWidth("Nested tools", 240)
	child.Key(0, ui.KeyEscape)
	// Leave the editor using the menu's public focus target, then switch to an
	// unspecified menu whose width comes from the bar's existing fallback.
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if err := parent.Click("Tools"); err != nil {
		t.Fatal(err)
	}
	surface = b.surfaces[len(b.surfaces)-1]
	child = surface.tester
	panelWidth("Tools", 224)
	width.Set(0)
	parent.Frame()
	panelWidth("Tools", 144)
	if surface.spec.Width != 144 {
		t.Fatal("the old default144 width was not retained")
	}
	p.Items[2].Width = -1
	items.Set(p.Items)
	width.Set(208)
	parent.Frame()
	panelWidth("Tools", 208)
	// A fixed physical placement keeps the surface when direction changes.
	// The child mirrors navigation and builds View before the parent resizes it.
	parent.SetDirection(ui.RightToLeft)
	child.Key(0, ui.KeyRight)
	panelWidth("View", 192)
	parent.Frame()
	if surface.spec.Width != 192 || state.Active.Peek() != "view" {
		t.Fatal("RTL sibling sizing or parent resize ignored the current menu")
	}
	// Every candidate must be finite, including an inactive sibling. Rejecting
	// invalid dimensions closes the existing surface safely, without a new one.
	count := len(b.surfaces)
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		p.Items[0].Items[0].SubmenuWidth = 0
		p.Items[0].Width = invalid
		items.Set(p.Items)
		parent.Frame()
		if menuErr == nil || state.Open.Peek() || surface.closes != 1 || len(b.surfaces) != count {
			t.Fatal("non-finite top-level candidate width was accepted or reopened a surface")
		}
		p.Items[0].Width = 260
		p.Items[0].Items[0].SubmenuWidth = invalid
		items.Set(p.Items)
		parent.Frame()
		if menuErr == nil || state.Open.Peek() || surface.closes != 1 || len(b.surfaces) != count {
			t.Fatal("non-finite nested candidate width was accepted or reopened a surface")
		}
	}
	p.Items[0].Items[0].SubmenuWidth = 0
	p.Items[0].Width = 260
	items.Set(p.Items)
	width.Set(float32(math.NaN()))
	parent.Frame()
	if menuErr == nil {
		t.Fatal("an item override hid an invalid bar fallback")
	}
	// Native menu tracking ignores styled dimensions, even non-finite visual
	// overrides; it still delivers the platform menu's actual selected action.
	native.Set(true)
	p.Items[0].Width = float32(math.NaN())
	p.Items[0].Items[0].SubmenuWidth = float32(math.NaN())
	items.Set(p.Items)
	parent.Frame()
	if menuErr != nil {
		t.Fatal(menuErr)
	}
	if err := parent.Click("File"); err != nil {
		t.Fatal(err)
	}
	if err := parent.ChooseMenuItem("Open file"); err != nil {
		t.Fatal(err)
	}
	parent.Frame()
	if chosen != "open" || len(b.surfaces) != count {
		t.Fatal("native menu did not retain system tracking and action delivery")
	}
}
