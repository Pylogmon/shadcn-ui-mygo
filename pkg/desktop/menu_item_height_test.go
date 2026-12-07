package desktop_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type itemHeightBackend struct {
	surfaces       []*itemHeightSurface
	sizes          int
	separateFrames bool
}

type itemHeightSurface struct {
	backend     *itemHeightBackend
	spec        desktop.Spec
	tester      *ui.Tester
	view        func()
	closed      func()
	closes      int
	invalidates int
}

func (b *itemHeightBackend) Open(spec desktop.Spec, view func(), closed func()) (desktop.Surface, error) {
	s := &itemHeightSurface{backend: b, spec: spec, closed: closed, view: view}
	b.surfaces = append(b.surfaces, s)
	if !b.separateFrames {
		s.mount()
	}
	return s, nil
}
func (s *itemHeightSurface) mount() {
	if s.tester == nil {
		s.tester = ui.NewTesterWith(s.view, float32(s.spec.Width), float32(s.spec.Height), ui.TesterOptions{ReduceMotion: true})
	}
}

func (b *itemHeightBackend) InvalidateParent()   {}
func (s *itemHeightSurface) SetAnchor(r ui.Rect) { s.spec.Anchor = r }
func (s *itemHeightSurface) Invalidate() {
	s.invalidates++
	if !s.backend.separateFrames {
		s.tester.Frame()
	}
}
func (s *itemHeightSurface) SetSize(w, h int) {
	s.backend.sizes++
	s.spec.Width, s.spec.Height = w, h
	if !s.backend.separateFrames {
		s.tester.Resize(float32(w), float32(h))
	}
}
func (s *itemHeightSurface) Close() {
	if s.closes == 0 {
		s.closes++
		s.closed()
	}
}

// One independent-window workflow exercises rich rows, a live height change,
// long-list reveal and one accepted selection. The native OS menu path is not
// involved: its row metrics remain owned by the operating system.
func TestMenuCustomItemHeightIndependentWindowWorkflow(t *testing.T) {
	b := &itemHeightBackend{}
	h := desktop.NewHostWithBackend(b)
	state, open := desktop.MenuState{}, ui.NewSignal(false)
	itemHeight := ui.NewSignal(float32(48))
	items := []overlay.MenuItem{{Key: "one", Label: "Person one"}, {Key: "two", Label: "Person two"}, {Key: "three", Label: "Person three"}}
	itemsSource := ui.NewSignalFunc(items, nil)
	chosen, returns, mounted := "", 0, 0
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		anchor := ui.Button("People menu")
		err := desktop.Menu(h, "people", anchor, open, &state, desktop.MenuProps{
			Label: "People", Width: 260, MaxHeight: 224, ItemHeightSource: itemHeight.Get, ItemsSource: itemsSource.Get,
			ItemContent: func(item overlay.MenuItem) {
				mounted++
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(6, 0), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(26), style.Height(26), style.NoShrink(true), style.Background(style.RGB(80, 100, 140))).AccessHidden(true)
					ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						ui.Text(item.Label).Style(style.FontSize(14))
						ui.Text(item.Key + "@example.invalid").Style(style.FontSize(12))
					})
				})
			},
			OnChoose: func(key string) { chosen = key; returns++ },
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 340, 180, ui.TesterOptions{ReduceMotion: true})
	if err := parent.Click("People menu"); err != nil {
		t.Fatal(err)
	}
	if len(b.surfaces) != 1 || !open.Peek() || parent.HasText("Person one") {
		t.Fatal("custom menu was not built in an independent child")
	}
	surface := b.surfaces[0]
	child := surface.tester
	access := func(role ui.AccessRole, label string) ui.AccessInfo {
		t.Helper()
		a, ok := child.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q with role %v", label, role)
		}
		return a
	}
	checkRows := func(height float32) {
		t.Helper()
		var previous ui.Rect
		for _, item := range items {
			if item.Separator {
				continue
			}
			row := access(ui.RoleMenuItem, item.Label).Bounds
			if math.Abs(float64(row.H-height)) > .1 || previous.H > 0 && row.Y < previous.Y+previous.H-.1 {
				t.Fatalf("rich rows overlap or ignore height %.1f: previous=%v row=%v", height, previous, row)
			}
			caption, found := child.Find(item.Key + "@example.invalid")
			if !found || caption.Y < row.Y || caption.Y+caption.H > row.Y+row.H+.1 {
				t.Fatalf("rich caption overflows its row: %v in %v", caption, row)
			}
			previous = row
		}
	}
	checkRows(48)
	if surface.spec.Height != 154 || mounted != 3 {
		t.Fatalf("custom root budget or initial child identity wrong: height=%d mounts=%d", surface.spec.Height, mounted)
	}
	itemHeight.Set(64)
	parent.Frame()
	child.Frame()
	checkRows(64)
	if len(b.surfaces) != 1 || b.sizes != 1 || surface.spec.Height != 202 || mounted != 3 {
		t.Fatalf("live row height recreated or failed to resize its child: surfaces=%d sizes=%d height=%d mounts=%d", len(b.surfaces), b.sizes, surface.spec.Height, mounted)
	}
	parent.Frame()
	if b.sizes != 1 {
		t.Fatal("stable row height scheduled another resize")
	}
	items = make([]overlay.MenuItem, 14)
	for i := range items {
		items[i] = overlay.MenuItem{Key: fmt.Sprintf("person-%02d", i), Label: fmt.Sprintf("Person %02d", i)}
	}
	items[0].Group = "Members"
	items[4] = overlay.MenuItem{Key: "divider", Separator: true}
	itemsSource.Set(items)
	parent.Frame()
	panel := access(ui.RoleMenu, "People").Bounds
	if panel.H > 224.1 || surface.spec.Height > 224 {
		t.Fatalf("long custom menu exceeds its outer height budget: panel=%v spec=%+v", panel, surface.spec)
	}
	child.Key(0, ui.KeyEnd)
	last := access(ui.RoleMenuItem, "Person 13")
	panel = access(ui.RoleMenu, "People").Bounds
	if state.Highlighted[0] != "person-13" || last.Offscreen || last.Bounds.H != 64 || last.Bounds.Y+last.Bounds.H > panel.Y+panel.H+.1 {
		t.Fatalf("End failed to reveal the actual 64DIP last row: %v in %v, highlight=%v", last, panel, state.Highlighted)
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	parent.Frame()
	if chosen != "person-13" || returns != 1 || open.Peek() || h.IsOpen("people") || !parent.Focused("People menu") {
		t.Fatalf("custom row choice did not close/return once: chosen=%q returns=%d open=%v", chosen, returns, open.Peek())
	}
	// Invalid optional dimensions preserve the existing menu's default metrics.
	itemHeight.Set(float32(math.NaN()))
	items = []overlay.MenuItem{{Key: "fallback", Label: "Default row"}}
	itemsSource.Set(items)
	if err := parent.Click("People menu"); err != nil {
		t.Fatal(err)
	}
	child = b.surfaces[len(b.surfaces)-1].tester
	if row := access(ui.RoleMenuItem, "Default row"); row.Bounds.H != 32 {
		t.Fatalf("non-finite optional height did not keep default metrics: %v", row)
	}
	// Namespaces belong to the explicit menu key, even when two menu owners
	// share one anchor. Different row sizes must not fight over one revision.
	sharedBackend := &itemHeightBackend{}
	sharedHost := desktop.NewHostWithBackend(sharedBackend)
	firstOpen, secondOpen := ui.NewSignal(true), ui.NewSignal(true)
	firstState, secondState := desktop.MenuState{}, desktop.MenuState{}
	shared := ui.NewTesterWith(func() {
		theme.Apply()

		anchor := ui.Button("Shared anchor")
		for _, owner := range []struct {
			key    string
			height float32
			open   *ui.Signal[bool]
			state  *desktop.MenuState
		}{{"first", 48, firstOpen, &firstState}, {"second", 64, secondOpen, &secondState}} {
			if err := desktop.Menu(sharedHost, owner.key, anchor, owner.open, owner.state, desktop.MenuProps{
				Label: owner.key, Items: []overlay.MenuItem{{Key: "one", Label: "Shared choice"}}, ItemHeight: owner.height,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}, 340, 180, ui.TesterOptions{ReduceMotion: true})
	shared.Frame()
	if len(sharedBackend.surfaces) != 2 {
		t.Fatal("shared-anchor owners did not open independently")
	}
	before := []int{sharedBackend.surfaces[0].invalidates, sharedBackend.surfaces[1].invalidates}
	shared.Frame()
	shared.Frame()
	if sharedBackend.surfaces[0].invalidates != before[0] || sharedBackend.surfaces[1].invalidates != before[1] {
		t.Fatal("different menu keys on one anchor continuously refreshed each other's item height")
	}
}
