package desktop

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func menuAimItems() []overlay.MenuItem {
	return []overlay.MenuItem{
		{Key: "export", Label: "Export", Children: []overlay.MenuItem{
			{Key: "png", Label: "PNG"}, {Key: "jpeg", Label: "JPEG"},
			{Key: "svg", Label: "SVG"}, {Key: "pdf", Label: "PDF"},
		}},
		{Key: "share", Label: "Share", Children: []overlay.MenuItem{{Key: "copy", Label: "Copy link"}}},
		{Key: "rename", Label: "Rename"},
	}
}

// Follow the direct line to the near end of PDF, across both a submenu
// trigger (Share) and an ordinary action (Rename).
func menuAimPath(t *testing.T, tt *ui.Tester) (start, share, rename, pdf ui.Point) {
	t.Helper()
	row := func(label string) ui.Rect { return popupStyleBounds(t, tt, ui.RoleMenuItem, label) }
	tt.MoveTo(row("Export").Center())
	tt.Advance(120 * time.Millisecond)
	start = row("Export").Center()
	target := row("PDF")
	pdf = ui.Point{X: target.X + 8, Y: target.Center().Y}
	if target.X < start.X {
		pdf.X = target.X + target.W - 8
	}
	cross := func(label string) ui.Point {
		r := row(label)
		p := r.Center()
		p.X = start.X + (pdf.X-start.X)*(p.Y-start.Y)/(pdf.Y-start.Y)
		if !r.Contains(p) {
			t.Fatalf("path missed %s at %v, bounds %v", label, p, r)
		}
		return p
	}
	return start, cross("Share"), cross("Rename"), pdf
}

func TestDesktopMenuAimReachesSubmenu(t *testing.T) {
	for _, kind := range []string{"dropdown", "context", "menubar"} {
		t.Run(kind, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			state, open := &MenuState{}, ui.NewSignal(true)
			var chosen []string
			p := MenuProps{Items: menuAimItems(), OnChoose: func(key string) { chosen = append(chosen, key) }}
			parent := ui.NewTester(func() {
				theme.Apply()
				var err error
				switch kind {
				case "dropdown":
					p.Width = 192
					err = DropdownMenu(host, "file", ui.Button("File"), open, state, p)
				case "context":
					err = ContextMenu(host, "file", ui.Button("File"), open, state, p)
				case "menubar":
					_, err = Menubar(host, "file", &MenubarState{Open: open, Active: ui.NewSignal("file")}, MenubarProps{
						Items: []overlay.MenubarItem{{Key: "file", Label: "File", Items: p.Items}}, OnChoose: p.OnChoose,
					})
				}
				if err != nil {
					t.Fatal(err)
				}
			}, 500, 260)
			if len(backend.surfaces) != 1 {
				t.Fatalf("got %d surfaces", len(backend.surfaces))
			}
			child := ui.NewTester(backend.surfaces[0].view, 500, 260)
			child.Advance(120 * time.Millisecond)
			_, share, rename, pdf := menuAimPath(t, child)
			for _, point := range []ui.Point{share, rename, pdf} {
				child.MoveTo(point)
				if row, ok := child.AccessByRole(ui.RoleMenuItem, "Export"); !ok || !row.Expanded {
					t.Fatalf("crossing %v closed Export", point)
				}
			}
			child.Advance(400 * time.Millisecond)
			child.ClickAt(pdf)
			parent.Frame()
			if !slices.Equal(chosen, []string{"pdf"}) || open.Peek() {
				t.Fatalf("choice %v, open %v", chosen, open.Peek())
			}
		})
	}
}

func TestMenuAimSwitching(t *testing.T) {
	for _, test := range []string{"down", "outside", "reverse", "turn down", "pause", "click", "keyboard", "leave", "disable"} {
		t.Run(test, func(t *testing.T) {
			state, items := &MenuState{}, menuAimItems()
			source := ui.NewSignalFunc(items, nil)
			tt := contentTester(state, items, MenuContentProps{ItemsSource: source.Get}, false)
			start, share, _, _ := menuAimPath(t, tt)
			check := func(key string) {
				t.Helper()
				if !slices.Equal(state.Path, []string{key}) || state.Highlighted[0] != key {
					t.Fatalf("want %s, path %v, highlights %v", key, state.Path, state.Highlighted)
				}
			}
			if test == "down" || test == "outside" {
				if test == "outside" {
					start.X += 4
				}
				tt.MoveTo(ui.Point{X: start.X, Y: share.Y})
				check("share")
				return
			}
			tt.MoveTo(share)
			check("export")
			switch test {
			case "reverse":
				tt.MoveTo(ui.Point{X: share.X - 4, Y: share.Y})
				check("share")
			case "turn down":
				tt.MoveTo(ui.Point{X: share.X, Y: share.Y + 6})
				check("share")
			case "pause":
				tt.Advance(200 * time.Millisecond)
				share.X += 8
				tt.MoveTo(share)
				tt.Advance(250 * time.Millisecond)
				check("export")
				tt.Advance(60 * time.Millisecond)
				check("share")
			case "click":
				tt.ClickAt(share)
				check("share")
				tt.Advance(400 * time.Millisecond)
				if state.ActiveDepth != 1 {
					t.Fatal("delayed hover took focus back from the clicked submenu")
				}
			case "keyboard":
				tt.Key(0, ui.KeyRight)
				tt.Advance(400 * time.Millisecond)
				check("export")
				if state.ActiveDepth != 1 {
					t.Fatal("delayed hover overrode keyboard navigation")
				}
			case "leave":
				tt.MoveTo(ui.Point{X: 500, Y: 300})
				tt.Advance(400 * time.Millisecond)
				check("export")
			case "disable":
				items[1].Disabled = true
				source.Set(items)
				tt.Frame()
				tt.Advance(400 * time.Millisecond)
				check("export")
			}
		})
	}
}

func TestMenuAimRoundedPointerPath(t *testing.T) {
	state := &MenuState{}
	tt := ui.NewTesterWith(func() {
		theme.Apply()
		MenuContent(state, menuAimItems(), MenuContentProps{Width: 144})
	}, 500, 260, ui.TesterOptions{ReduceMotion: true})
	start, _, _, pdf := menuAimPath(t, tt)
	// Integer pointer coordinates can make a diagonal look vertical for
	// one sample. The trip also takes longer than a single grace period.
	for i := 1; i <= 100; i++ {
		step := func(from, to float32) float32 {
			return float32(math.Round(float64(from + (to-from)*float32(i)/100)))
		}
		at := ui.Point{X: step(start.X, pdf.X), Y: step(start.Y, pdf.Y)}
		tt.MoveTo(at)
		if !slices.Equal(state.Path, []string{"export"}) {
			t.Fatalf("lost Export at step %d (%v)", i, at)
		}
	}
	if !slices.Equal(state.Highlighted, []string{"export", "pdf"}) {
		t.Fatalf("highlighted %v", state.Highlighted)
	}
}

func TestMenuAimDismissalCancelsPendingHover(t *testing.T) {
	state, items := &MenuState{}, menuAimItems()
	open := ui.NewSignal(true)
	tt := contentTester(state, items, MenuContentProps{
		inputItems: func() ([]overlay.MenuItem, bool) { return items, open.Get() },
	}, false)
	_, share, _, _ := menuAimPath(t, tt)
	tt.MoveTo(share)
	if tt.Timers() == 0 {
		t.Fatal("crossing Share did not schedule a hover")
	}
	open.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("hover timer left running after dismissal")
	}
	open.Set(true)
	tt.Advance(400 * time.Millisecond)
	if !slices.Equal(state.Path, []string{"export"}) {
		t.Fatalf("stale hover after reopening changed path to %v", state.Path)
	}
}

func TestMenuAimNestedRTL(t *testing.T) {
	items := []overlay.MenuItem{{Key: "file", Label: "File", Children: menuAimItems()}}
	state := &MenuState{}
	tt := contentTester(state, items, MenuContentProps{}, true)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(120 * time.Millisecond)
	start, share, rename, pdf := menuAimPath(t, tt)
	if pdf.X >= start.X {
		t.Fatal("expected a left-opening submenu")
	}
	// A FitContent flyout grows to the left. The same screen positions
	// now have larger X coordinates inside the window.
	tt.Resize(896, 600)
	shift := popupStyleBounds(t, tt, ui.RoleMenuItem, "Export").Center().X - start.X
	if shift <= 0 {
		t.Fatalf("parent panel did not shift on resize: %v", shift)
	}
	share.X += shift
	rename.X += shift
	pdf.X += shift
	tt.MoveTo(share)
	tt.MoveTo(rename)
	tt.MoveTo(pdf)
	tt.Advance(400 * time.Millisecond)
	if !slices.Equal(state.Highlighted, []string{"file", "export", "pdf"}) || state.ActiveDepth != 2 {
		t.Fatalf("nested hover ended at %v, depth %d", state.Highlighted, state.ActiveDepth)
	}
}
