package desktop

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func contentTester(state *MenuState, items []overlay.MenuItem, p MenuContentProps, rtl bool) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		container := ui.Column().Style(s.Padding(12))
		if rtl {
			container.Direction(ui.RightToLeft)
		}
		container.Children(func() { MenuContent(state, items, p) })
	}, 700, 600)
}

func TestMenuContentRoutesBatchedKeysBeforeNextBuild(t *testing.T) {
	check := ui.NewSignal(false)
	items := []overlay.MenuItem{
		{Key: "run", Label: "Run"},
		{Key: "more", Label: "More", Children: []overlay.MenuItem{
			{Key: "leaf", Label: "Leaf"},
			{Key: "toggle", Label: "Toggle", Checked: check},
		}},
	}
	for _, tc := range []struct {
		name      string
		setup     []ui.Key
		batch     []ui.Key
		rtl       bool
		want      []string
		wantCheck bool
		wantOpen  bool
	}{
		{name: "dismiss then enter", batch: []ui.Key{ui.KeyEscape, ui.KeyEnter, ui.KeyEscape}, want: []string{"dismiss"}},
		{name: "tab then enter", batch: []ui.Key{ui.KeyTab, ui.KeyEnter}, want: []string{"dismiss"}},
		{name: "two closing activations", batch: []ui.Key{ui.KeyEnter, ui.KeyEnter}, want: []string{"run"}},
		{name: "open submenu and choose", batch: []ui.Key{ui.KeyEnd, ui.KeyRight, ui.KeyEnter}, want: []string{"leaf"}},
		{name: "open RTL submenu and choose", batch: []ui.Key{ui.KeyEnd, ui.KeyLeft, ui.KeyEnter}, rtl: true, want: []string{"leaf"}},
		{name: "close submenu and choose root", setup: []ui.Key{ui.KeyEnd, ui.KeyRight}, batch: []ui.Key{ui.KeyEscape, ui.KeyDown, ui.KeyEnter}, want: []string{"run"}},
		{name: "check then dismiss", setup: []ui.Key{ui.KeyEnd, ui.KeyRight, ui.KeyEnd}, batch: []ui.Key{ui.KeyEnter, ui.KeyEscape, ui.KeyEscape, ui.KeyEnter}, want: []string{"toggle", "dismiss"}, wantCheck: true},
		{name: "two keep-open activations", setup: []ui.Key{ui.KeyEnd, ui.KeyRight, ui.KeyEnd}, batch: []ui.Key{ui.KeyEnter, ui.KeyEnter}, want: []string{"toggle", "toggle"}, wantOpen: true},
		{name: "switch root then choose", batch: []ui.Key{ui.KeyRight, ui.KeyEnter}, want: []string{"edit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check.Set(false)
			state := MenuState{}
			current, open := items, true
			var got []string
			p := MenuContentProps{
				inputItems: func() ([]overlay.MenuItem, bool) { return current, open },
				OnChoose:   func(key string) { got = append(got, key) },
				onClose: func(selected bool) {
					open = false
					if !selected {
						got = append(got, "dismiss")
					}
				},
				OnSwitch: func(int) {
					current = []overlay.MenuItem{{Key: "edit", Label: "Edit"}}
					state.Reset()
				},
			}
			for _, key := range tc.setup {
				menuInput(&state, items, state.ActiveDepth, p, tc.rtl, ui.KeyEvent{Key: key}, time.Time{})
				state.focus = false // Focus committed by a build between setup keys.
			}
			depth := state.ActiveDepth
			for _, key := range tc.batch {
				if !menuInput(&state, items, depth, p, tc.rtl, ui.KeyEvent{Key: key}, time.Time{}) {
					t.Fatalf("key %v escaped the menu", key)
				}
			}
			if !slices.Equal(got, tc.want) || check.Get() != tc.wantCheck || open != tc.wantOpen {
				t.Fatalf("events=%v checked=%v open=%v, want %v, %v, %v", got, check.Get(), open, tc.want, tc.wantCheck, tc.wantOpen)
			}
		})
	}
}

func TestMenuContentKeyboardTypeaheadAndDisabledSkipping(t *testing.T) {
	state := MenuState{}
	items := []overlay.MenuItem{{Key: "open", Label: "Open"}, {Key: "separator", Separator: true}, {Key: "blocked", Label: "Unavailable", Disabled: true}, {Key: "save", Label: "Save"}, {Key: "settings", Label: "Settings"}}
	chosen := []string{}
	closed := 0
	tt := contentTester(&state, items, MenuContentProps{OnChoose: func(key string) { chosen = append(chosen, key) }, OnClose: func() { closed++ }}, false)
	tt.Key(0, ui.KeyDown)
	if state.Highlighted[0] != "save" {
		t.Fatalf("disabled/separator skip=%v", state.Highlighted)
	}
	tt.Key(0, ui.KeyEnd)
	if state.Highlighted[0] != "settings" {
		t.Fatal(state.Highlighted)
	}
	tt.Key(0, ui.KeyDown)
	if state.Highlighted[0] != "open" {
		t.Fatal("Down did not wrap")
	}
	tt.Type("sa")
	if state.Highlighted[0] != "save" {
		t.Fatalf("typeahead=%v", state.Highlighted)
	}
	tt.Advance(time.Second)
	tt.Type("s")
	if state.Highlighted[0] != "settings" {
		t.Fatalf("new prefix should cycle after timeout: %v", state.Highlighted)
	}
	tt.Type("s")
	if state.Highlighted[0] != "save" {
		t.Fatalf("repeated character did not cycle: %v", state.Highlighted)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"save"}) || closed != 1 || state.Chosen != "save" {
		t.Fatalf("selection=%v closed=%d state=%+v", chosen, closed, state)
	}
	item, ok := tt.AccessByRole(ui.RoleMenuItem, "Save")
	if !ok || !item.Focused {
		t.Fatalf("highlight not exposed to native accessibility: %+v", item)
	}
	// A solid decorative child isolates inherited disabled paint from glyph
	// antialiasing. Disabled rows still reject pointer activation and skip keys.
	for _, disabled := range []bool{false, true} {
		state := MenuState{}
		selected := 0
		paint := ui.NewTesterWith(func() {
			tokens := theme.Preset("blue", false)
			tokens.Popover, tokens.Border, tokens.Background = s.RGB(0, 0, 0), s.RGB(0, 0, 0), s.RGB(0, 0, 0)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background), s.Padding(20)).Children(func() {
				MenuContent(&state, []overlay.MenuItem{{Key: "row", Label: "Paint row", Disabled: disabled}}, MenuContentProps{ItemContent: func(_ overlay.MenuItem) {
					ui.Box().Style(s.Width(16), s.Height(16), s.Background(s.RGB(255, 255, 255))).AccessHidden(true)
				}, OnChoose: func(string) { selected++ }})
			})
		}, 240, 120, ui.TesterOptions{ReduceMotion: true})
		row, _ := paint.AccessByRole(ui.RoleMenuItem, "Paint row")
		peak := uint8(0)
		image := paint.Image()
		for y := int(row.Bounds.Y) + 3; y < int(row.Bounds.Y+row.Bounds.H)-3; y++ {
			for x := int(row.Bounds.X) + 3; x < int(row.Bounds.X+row.Bounds.W)-3; x++ {
				peak = max(peak, color.NRGBAModel.Convert(image.At(x, y)).(color.NRGBA).R)
			}
		}
		want := uint8(255)
		if disabled {
			want = 128
		}
		if peak != want || row.Disabled != disabled {
			t.Fatalf("disabled=%v decorative white=%d want%d", disabled, peak, want)
		}
		paint.ClickAt(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + 16})
		paint.Key(0, ui.KeyEnter)
		if disabled && selected != 0 {
			t.Fatal("disabled row accepted native pointer or keyboard input")
		}
	}
}

func TestMenuContentTypeaheadFollowsPanelFocus(t *testing.T) {
	items := []overlay.MenuItem{
		{Key: "run", Label: "Run"},
		{Key: "more", Label: "More", Children: []overlay.MenuItem{
			{Key: "leaf", Label: "Leaf"},
			{Key: "arabic", Label: "مرحبا بالعالم"},
			{Key: "family", Label: "👩‍💻 Developer"},
		}},
	}
	for name, open := range map[string]ui.Key{"arrow": ui.KeyRight, "activation": ui.KeyEnter, "RTL arrow": ui.KeyLeft} {
		t.Run(name, func(t *testing.T) {
			state := MenuState{}
			tt := contentTester(&state, items, MenuContentProps{}, name == "RTL arrow")
			tt.Type("m")
			tt.Key(0, open)
			tt.Type("مر")
			if !slices.Equal(state.Highlighted, []string{"more", "arabic"}) {
				t.Fatalf("committed Arabic search used the previous panel: %v", state.Highlighted)
			}
			tt.Key(0, ui.KeyHome)
			tt.Type("👩‍💻")
			if state.Highlighted[1] != "family" {
				t.Fatalf("joined Unicode text was split: %v", state.Highlighted)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Type("r")
			if !slices.Equal(state.Highlighted, []string{"run"}) {
				t.Fatalf("search leaked back to the root: %v", state.Highlighted)
			}
		})
	}
}

func TestMenuContentTypeaheadWordsAndRepeatedInitials(t *testing.T) {
	state := MenuState{}
	items := []overlay.MenuItem{
		{Key: "intro", Label: "Introduction"},
		{Key: "about", Label: "About"},
		{Key: "apply", Label: "Apply"},
		{Key: "aaron", Label: "Aaron"},
		{Key: "save", Label: "Save"},
		{Key: "save-as", Label: "Save As"},
		{Key: "save-all", Label: "Save All"},
	}
	var chosen []string
	tt := contentTester(&state, items, MenuContentProps{OnChoose: func(key string) { chosen = append(chosen, key) }}, false)
	tt.Type("z")
	tt.Type("save")
	tt.Key(0, ui.KeySpace)
	tt.Type(" ")
	if len(chosen) != 0 || state.Highlighted[0] != "save-as" {
		t.Fatalf("Space did not continue the search once: chosen=%v highlight=%v", chosen, state.Highlighted)
	}
	tt.Type("all")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"save-all"}) {
		t.Fatalf("multi-word match chose %v", chosen)
	}
	tt.Key(0, ui.KeyHome)
	tt.Type("a")
	tt.Type("a")
	if state.Highlighted[0] != "aaron" {
		t.Fatalf("repeated keys did not spell the double initial: %v", state.Highlighted)
	}
	items[3].Disabled = true
	tt.Key(0, ui.KeyHome)
	tt.Type("a")
	tt.Type("a")
	if state.Highlighted[0] != "apply" {
		t.Fatalf("disabled item prevented cycling: %v", state.Highlighted)
	}
}

func TestMenuContentTypeaheadUsesMenuAndSelectTimeouts(t *testing.T) {
	items := []overlay.MenuItem{
		{Key: "run", Label: "Run"},
		{Key: "save", Label: "Save"},
		{Key: "save-as", Label: "Save As"},
	}
	for _, tc := range []struct {
		name       string
		selectList bool
		timeout    time.Duration
	}{
		{name: "menu", timeout: 500 * time.Millisecond},
		{name: "select", selectList: true, timeout: 750 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Unix(1, 0)
			for _, elapsed := range []time.Duration{tc.timeout - time.Millisecond, tc.timeout} {
				state := MenuState{}
				menuText(&state, items, 0, MenuContentProps{selectList: tc.selectList}, "save", start)
				menuInput(&state, items, 0, MenuContentProps{selectList: tc.selectList}, false, ui.KeyEvent{Key: ui.KeySpace}, start.Add(elapsed))
				if elapsed < tc.timeout && (state.Chosen != "" || state.Highlighted[0] != "save-as") {
					t.Fatalf("space before expiry: chosen=%q highlighted=%v", state.Chosen, state.Highlighted)
				}
				if elapsed == tc.timeout && state.Chosen != "save" {
					t.Fatalf("space at expiry did not activate: chosen=%q", state.Chosen)
				}
			}
		})
	}
}

func TestMenuContentScopedSubmenusChecksAndFocus(t *testing.T) {
	left, right := ui.NewSignal(false), ui.NewSignal(false)
	state := MenuState{}
	items := []overlay.MenuItem{{Key: "left", Label: "Left", Children: []overlay.MenuItem{{Key: "pin", Label: "Pin left", Checked: left}}}, {Key: "right", Label: "Right", Children: []overlay.MenuItem{{Key: "pin", Label: "Pin right", Checked: right}}}}
	closed := 0
	var menu ui.Element
	itemsVersion := ui.NewSignal(0)
	itemsSource := func() []overlay.MenuItem { itemsVersion.Get(); return items }
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(12), s.Align(s.Start)).Children(func() {
			MenuContent(&state, items, MenuContentProps{ItemsSource: itemsSource, OnClose: func() { closed++ }}).Ref(&menu)
		})
	}, 700, 600)
	tt.Key(0, ui.KeyRight)
	if state.ActiveDepth != 1 || !slices.Equal(state.Path, []string{"left"}) {
		t.Fatalf("submenu not opened: %+v", state)
	}
	// Inspect the settled adjacent layout after the source 100ms entrance.
	tt.Advance(110 * time.Millisecond)
	root, _ := tt.AccessByRole(ui.RoleMenu, "Menu")
	child, _ := tt.AccessByRole(ui.RoleMenu, "Left")
	if child.Bounds.X < root.Bounds.X+root.Bounds.W {
		t.Fatalf("submenu is not measured adjacent content: root=%v child=%v", root.Bounds, child.Bounds)
	}
	tt.Key(0, ui.KeyEscape)
	if state.ActiveDepth != 0 || len(state.Path) != 0 || closed != 0 || !tt.Focused("Menu") {
		t.Fatalf("submenu close/focus=%+v", state)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if left.Get() || !right.Get() || closed != 0 || !slices.Equal(state.ChosenPath, []string{"right", "pin"}) {
		t.Fatalf("duplicate leaf crossed branches: left=%v right=%v state=%+v", left.Get(), right.Get(), state)
	}
	node, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Pin right")
	if !ok || !node.Checked {
		t.Fatalf("checked menu state missing: %+v", node)
	}
	// Widths belong to each owner, including grandchildren. Unset descendants
	// inherit the shared192 fallback rather than their parent's explicit176.
	items[0].SubmenuWidth = 240
	items[1].SubmenuWidth = 176
	items[1].Children = append(items[1].Children, overlay.MenuItem{Key: "nested", Label: "Nested", Children: []overlay.MenuItem{{Key: "leaf", Label: "Leaf"}}})
	state.Path, state.Highlighted, state.ActiveDepth = []string{"left"}, []string{"left", "pin"}, 1
	itemsVersion.Set(1)
	state.signal().Update(func(n uint64) uint64 { return n + 1 })
	tt.Frame()
	tt.Advance(110 * time.Millisecond)
	state.Path, state.Highlighted, state.ActiveDepth = []string{"right", "nested"}, []string{"right", "nested", "leaf"}, 2
	state.signal().Update(func(n uint64) uint64 { return n + 1 })
	tt.Frame()
	// The old240-DIP sibling is still leaving. Advance into its overlap with
	// the narrower live path, then settle and verify exact native panel geometry.
	tt.Advance(20 * time.Millisecond)
	measured := menu.LayoutBounds()
	if len(state.Path) != 2 || !tt.HasText("Leaf") || measured.W != 192+4+240+4+192 {
		t.Fatalf("retiring sibling did not retain its max envelope: bounds=%v path=%v", measured, state.Path)
	}
	items[0].SubmenuWidth = 128
	itemsVersion.Set(2)
	tt.Frame()
	tt.Frame()
	measured = menu.LayoutBounds()
	if measured.W != 192+4+240+4+192 {
		t.Fatalf("retiring owner resize collapsed its in-flight envelope: %v", measured)
	}
	tt.Advance(60 * time.Millisecond)
	root, _ = tt.AccessByRole(ui.RoleMenu, "Menu")
	rightPanel, _ := tt.AccessByRole(ui.RoleMenu, "Right")
	nested, _ := tt.AccessByRole(ui.RoleMenu, "Nested")
	if root.Bounds.W != 192 || rightPanel.Bounds.W != 176 || nested.Bounds.W != 192 || rightPanel.Bounds.X-root.Bounds.X-root.Bounds.W != 4 || nested.Bounds.X-rightPanel.Bounds.X-rightPanel.Bounds.W != 4 {
		t.Fatalf("per-owner width/shared fallback/gap: root=%v right=%v nested=%v", root.Bounds, rightPanel.Bounds, nested.Bounds)
	}
	items[1].Children[1].SubmenuWidth = 144
	itemsVersion.Set(3)
	tt.Frame()
	nested, _ = tt.AccessByRole(ui.RoleMenu, "Nested")
	if nested.Bounds.W != 144 {
		t.Fatalf("current owner width did not refresh: %v", nested.Bounds)
	}
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("direct MenuContent accepted a non-finite nested width")
				}
			}()
			items[1].Children[1].SubmenuWidth = invalid
			_ = contentTester(&MenuState{}, items, MenuContentProps{}, false)
		}()
	}
}

func TestMenuContentLinksLiveSubmenusAndRestoresFocus(t *testing.T) {
	state := MenuState{}
	items := []overlay.MenuItem{
		{Key: "run", Label: "Run"},
		{Key: "more", Label: "More", Children: []overlay.MenuItem{
			{Key: "leaf", Label: "Leaf"},
			{Key: "nested", Label: "Nested", Children: []overlay.MenuItem{{Key: "deep", Label: "Deep leaf"}}},
		}},
		{Key: "other", Label: "Other", Children: []overlay.MenuItem{{Key: "leaf", Label: "Other leaf"}}},
	}
	source := ui.NewSignalFunc(items, nil)
	tt := contentTester(&state, items, MenuContentProps{ItemsSource: source.Get}, false)
	assertOwner := func(label string, open bool) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleMenuItem, label)
		if !ok || row.HasPopup != ui.PopupMenu || row.Expanded != open {
			t.Fatalf("%s state = %+v, want expanded=%t and a menu popup", label, row, open)
		}
		var targets []string
		if open {
			targets = []string{label}
			if _, exists := tt.AccessByRole(ui.RoleMenu, label); !exists {
				t.Fatalf("%s submenu missing from accessibility tree", label)
			}
		}
		if !slices.Equal(row.Controls, targets) {
			t.Fatalf("%s controls %v, want %v", label, row.Controls, targets)
		}
	}
	assertFocus := func(label string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleMenuItem, label)
		if !ok || !row.Focused {
			t.Fatalf("focused menu item should be %s, got %+v", label, row)
		}
	}
	assertOwner("More", false)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(110 * time.Millisecond)
	assertOwner("More", true)
	assertFocus("Leaf")
	if err := tt.Click("Nested"); err != nil {
		t.Fatal(err)
	}
	assertOwner("More", true)
	assertOwner("Nested", true)
	assertFocus("Deep leaf")

	tt.Key(0, ui.KeyEscape)
	assertOwner("Nested", false)
	assertFocus("Nested")
	tt.Key(0, ui.KeyEscape)
	assertOwner("More", false)
	assertFocus("More")
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Nested"); ok {
		t.Fatal("retiring submenu remained accessible")
	}

	tt.Key(0, ui.KeyRight)
	items[1].Disabled = true
	source.Set(items)
	tt.Frame()
	assertOwner("More", false)
	assertFocus("Run")
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	assertOwner("Other", true)
	assertFocus("Other leaf")
}

func TestMenuContentRTLSubmenuArrows(t *testing.T) {
	state := MenuState{}
	items := []overlay.MenuItem{{Key: "more", Label: "More", SubmenuWidth: 176, Children: []overlay.MenuItem{{Key: "one", Label: "One", SubmenuWidth: 144, Children: []overlay.MenuItem{{Key: "leaf", Label: "Leaf"}}}}}, {Key: "wide", Label: "Wide", SubmenuWidth: 240, Children: []overlay.MenuItem{{Key: "old", Label: "Old"}}}}
	markers := map[string]ui.Element{}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(12)).Direction(ui.RightToLeft).Children(func() {
			MenuContent(&state, items, MenuContentProps{ItemContent: func(item overlay.MenuItem) {
				markers[item.Label] = ui.Box().Style(s.Width(s.Fill), s.Height(16))
			}})
		})
	}, 700, 600)
	tt.Key(0, ui.KeyLeft)
	if state.ActiveDepth != 1 || len(state.Path) != 1 {
		t.Fatalf("RTL Left did not open: %+v", state)
	}
	// The initial 8-DIP slide can cross the final 4-DIP gap temporarily.
	tt.Advance(110 * time.Millisecond)
	root, _ := tt.AccessByRole(ui.RoleMenu, "Menu")
	child, _ := tt.AccessByRole(ui.RoleMenu, "More")
	if child.Bounds.W != 176 || root.Bounds.X-child.Bounds.X-child.Bounds.W != 4 {
		t.Fatalf("RTL submenu not on leading side: root=%v child=%v", root.Bounds, child.Bounds)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Advance(110 * time.Millisecond)
	nested, _ := tt.AccessByRole(ui.RoleMenu, "One")
	if nested.Bounds.W != 144 || child.Bounds.X-nested.Bounds.X-nested.Bounds.W != 4 {
		t.Fatalf("RTL grandchild lost actual owner gap: parent=%v nested=%v", child.Bounds, nested.Bounds)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if state.ActiveDepth != 0 || len(state.Path) != 0 {
		t.Fatal("RTL Right did not close submenu")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(110 * time.Millisecond)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	// Scalar LayoutBounds omit entry transforms. A retiring240-DIP column must
	// not leave64 extra DIPs between the current176 parent and144 grandchild.
	one, leaf := markers["One"].LayoutBounds(), markers["Leaf"].LayoutBounds()
	if math.Abs(float64((one.X+one.W)-(leaf.X+leaf.W)-(176+4))) > .1 {
		t.Fatalf("RTL retained wide branch left a gap before the live grandchild: one=%v leaf=%v", one, leaf)
	}
}

func TestMenuContentHoverAndRadioSemantics(t *testing.T) {
	state := MenuState{}
	items := []overlay.MenuItem{{Key: "themes", Label: "Themes", Children: []overlay.MenuItem{{Key: "light", Label: "Light", Radio: true, Selected: true}, {Key: "dark", Label: "Dark", Radio: true}}}, {Key: "blocked", Label: "Unavailable", Disabled: true}}
	tt := contentTester(&state, items, MenuContentProps{KeepOpenOnSelect: true}, false)
	row, _ := tt.AccessByRole(ui.RoleMenuItem, "Themes")
	tt.MoveTo(ui.Point{X: row.Bounds.X + 8, Y: row.Bounds.Y + 16})
	if !slices.Equal(state.Path, []string{"themes"}) {
		t.Fatalf("hover did not open submenu: %+v", state)
	}
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	dark, _ := tt.AccessByRole(ui.RoleMenuItemRadio, "Dark")
	light, _ := tt.AccessByRole(ui.RoleMenuItemRadio, "Light")
	if !dark.Checked || light.Checked || items[0].Children[0].Selected || !items[0].Children[1].Selected {
		t.Fatalf("radio state light=%+v dark=%+v", light, dark)
	}
}

func TestMenuContentKeyboardRevealsLongListAndHonorsReducedMotion(t *testing.T) {
	state := MenuState{}
	items := make([]overlay.MenuItem, 40)
	for i := range items {
		items[i] = overlay.MenuItem{Key: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)}
	}
	var reduced bool
	tt := ui.NewTesterWith(func() {
		theme.Apply()
		reduced = motion.Reduced()
		MenuContent(&state, items, MenuContentProps{MaxHeight: 120})
	}, 260, 200, ui.TesterOptions{ReduceMotion: true})
	tt.Key(0, ui.KeyEnd)
	item, _ := tt.AccessByRole(ui.RoleMenuItem, "Option 39")
	panel, _ := tt.AccessByRole(ui.RoleMenu, "Menu")
	if state.Highlighted[0] != "39" || item.Offscreen || item.Bounds.H <= 0 || item.Bounds.Y+item.Bounds.H > panel.Bounds.Y+panel.Bounds.H+1 {
		t.Fatalf("End did not reveal last row: item=%+v panel=%v state=%+v", item, panel.Bounds, state)
	}
	tt.Frame()
	if !reduced || tt.FrameRequested() {
		t.Fatal("reduced motion menu scheduled idle animation")
	}
}
