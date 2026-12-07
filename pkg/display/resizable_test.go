package display

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableLegacyConstrainsKeyboardAndCapturedDrag(t *testing.T) {
	size := ui.NewSignal(float32(100))
	r := ui.NewTester(func() {
		theme.Apply()
		Resizable(size, ResizableProps{Min: 80, Max: 120}, func() { ui.Text("Sidebar") }, func() { ui.Text("Editor") }).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 400, 200)
	r.Key(0, ui.KeyTab)
	for range 8 {
		r.Key(0, ui.KeyRight)
	}
	if size.Get() > 120 {
		t.Fatalf("keyboard escaped Max: %v", size.Get())
	}
	var handle ui.AccessInfo
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleSplitter {
			handle = a
			break
		}
	}
	if handle.Bounds.H == 0 {
		t.Fatal("splitter is not accessible")
	}
	x, y := handle.Bounds.X+handle.Bounds.W/2, handle.Bounds.Y+handle.Bounds.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x - 200, Y: y})
	if size.Get() < 80 {
		t.Fatalf("captured drag escaped Min before release: %v", size.Get())
	}
	r.Release(ui.Point{X: x - 200, Y: y})
}

func TestResizableLegacyNormalizesNonFiniteControlledSize(t *testing.T) {
	for _, initial := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		size := ui.NewSignal(initial)
		r := ui.NewTester(func() {
			theme.Apply()
			Resizable(size, ResizableProps{Min: 80, Max: 120}, func() {}, func() {}).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, 400, 240)
		if !panelFinite(float64(size.Get())) || size.Get() < 80 || size.Get() > 120 {
			t.Fatalf("nonfinite size was not normalized: %v", size.Get())
		}
		for _, a := range r.AccessAll() {
			if a.Role == ui.RoleSplitter && (!panelFinite(a.Now) || !panelFinite(a.Min) || !panelFinite(a.Max)) {
				t.Fatalf("nonfinite native splitter metadata: %+v", a)
			}
		}
	}
}

func TestResizablePanelGroupCommandsUseIDsAndNativeSizes(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 25, "b": 50, "c": 25})
	var commits []ResizableLayout
	var parts ResizablePanelGroupParts
	r := ui.NewTester(func() {
		parts = ResizablePanelGroupWith(layout, ResizablePanelGroupProps{
			Panels:            []ResizablePanelProps{{ID: "a", Collapsible: true, CollapsedSize: 5, MinSize: 20}, {ID: "b"}, {ID: "c", MaxSize: 50}},
			OnLayoutCommitted: func(value ResizableLayout) { commits = append(commits, value) },
		})
	}, 402, 300)
	r.Frame()
	size, found := parts.Panel("a")
	if !found || size != (ResizablePanelState{Size: ResizablePanelSize{Percentage: 25, DIPs: 100}}) {
		t.Fatalf("initial panel state=%+v", size)
	}
	if parts.Resize("missing", 30) || parts.Resize("a", math.NaN()) || !parts.ResizeDIPs("c", 160) {
		t.Fatal("command acceptance did not validate IDs and sizes")
	}
	r.Frame()
	if !maps.Equal(layout.Get(), ResizableLayout{"a": 25, "b": 35, "c": 40}) || len(commits) != 1 {
		t.Fatalf("last panel did not absorb 160 native DIPs: layout=%v commits=%v", layout.Get(), commits)
	}
	parts.Collapse("a")
	r.Frame()
	size, _ = parts.Panel("a")
	if !size.Collapsed || size.Size != (ResizablePanelSize{Percentage: 5, DIPs: 20}) || len(commits) != 2 {
		t.Fatalf("collapse state=%+v layout=%v commits=%v", size, layout.Get(), commits)
	}
	parts.Expand("a")
	parts.Resize("c", 100)
	parts.Resize("c", 100)
	r.Frame()
	size, _ = parts.Panel("a")
	if size.Collapsed || size.Size.Percentage != 25 || len(commits) != 4 ||
		!maps.Equal(commits[2], ResizableLayout{"a": 25, "b": 35, "c": 40}) ||
		!maps.Equal(commits[3], ResizableLayout{"a": 25, "b": 25, "c": 50}) || !maps.Equal(layout.Get(), commits[3]) {
		t.Fatalf("commands lost their ordering, remembered size or constraints: size=%+v layout=%v commits=%v", size, layout.Get(), commits)
	}
	separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	x, y := separator.X+separator.W/2, separator.Y+separator.H/2
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 40, Y: y})
	if layout.Get()["a"] <= 25 || len(commits) != 4 {
		t.Fatalf("drag did not start before its replacement: layout=%v commits=%v", layout.Get(), commits)
	}
	parts.Resize("a", 30)
	r.Frame()
	r.MoveTo(ui.Point{X: x + 50, Y: y})
	r.Release(ui.Point{X: x + 50, Y: y})
	if layout.Get()["a"] != 30 || len(commits) != 5 || !maps.Equal(layout.Get(), commits[4]) {
		t.Fatalf("stale drag overwrote a panel command: layout=%v commits=%v", layout.Get(), commits)
	}
}

func TestResizablePanelCommandsDropRemovedIDsAndReplacedBindings(t *testing.T) {
	initial, replacement := ResizableLayout{"a": 30, "b": 35, "c": 35}, ResizableLayout{"a": 45, "c": 55}
	layout := testSignalValue(initial)
	panels := []ResizablePanelProps{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	var action func(ResizablePanelGroupParts)
	commits := 0
	r := ui.NewTester(func() {
		parts := ResizablePanelGroupWith(layout, ResizablePanelGroupProps{Panels: panels,
			OnLayoutCommitted: func(ResizableLayout) { commits++ }})
		if action != nil {
			run := action
			action = nil
			run(parts)
		}
	}, 402, 300)
	action = func(parts ResizablePanelGroupParts) {
		parts.Resize("b", 60)
		panels = []ResizablePanelProps{{ID: "a"}, {ID: "c"}}
	}
	r.Frame()
	if commits != 0 || initial["b"] != 35 {
		t.Fatalf("a removed ID received a queued resize: layout=%v commits=%d", initial, commits)
	}
	action = func(parts ResizablePanelGroupParts) {
		parts.Resize("a", 10)
		layout = testSignalValue(replacement)
	}
	r.Frame()
	if commits != 0 || !maps.Equal(replacement, ResizableLayout{"a": 45, "c": 55}) {
		t.Fatalf("a replacement binding received old work: layout=%v commits=%d", replacement, commits)
	}
}

func TestResizableSeparatorDoubleClickRestoresAdjacentDefault(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 45, "b": 25, "c": 30})
			var commits []ResizableLayout
			p := ResizablePanelGroupProps{Vertical: direction == "vertical", Panels: []ResizablePanelProps{
				{ID: "a", DefaultSize: 30}, {ID: "b"}, {ID: "c", DefaultSize: 50},
			}, OnLayoutCommitted: func(value ResizableLayout) { commits = append(commits, value) }}
			r := panelTester(layout, &p, nil, false)
			if direction == "RTL" {
				r.SetDirection(ui.RightToLeft)
			}
			click := func(label string, count int) {
				bounds := panelTestAccess(t, r, ui.RoleSplitter, label).Bounds
				r.PressButton(bounds.Center(), 0, count)
				r.ReleaseButton(bounds.Center(), 0)
			}
			click("Resize a", 1)
			if len(commits) != 0 {
				t.Fatal("one click reset a pane")
			}
			click("Resize a", 2)
			if !maps.Equal(layout.Get(), ResizableLayout{"a": 30, "b": 40, "c": 30}) || len(commits) != 1 {
				t.Fatalf("double-click did not choose the preceding default: %v, commits=%v", layout.Get(), commits)
			}
			r.Advance(time.Second)
			click("Resize b", 1)
			click("Resize b", 2)
			if !maps.Equal(layout.Get(), ResizableLayout{"a": 30, "b": 20, "c": 50}) || len(commits) != 2 {
				t.Fatalf("double-click did not choose the following default: %v, commits=%v", layout.Get(), commits)
			}
		})
	}
}

func panelTestAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, r.AccessAll())
	}
	return a
}

func panelTester(layout *ui.Signal[ResizableLayout], p *ResizablePanelGroupProps, onChange func(), reduce bool) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.Apply()
		ResizablePanelGroup(layout, *p).OnChange(onChange)
	}, 400, 240, ui.TesterOptions{ReduceMotion: reduce})
}

func TestResizablePanelTargetsFollowPrimaryPointerAccuracy(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 50, "b": 50})
			var commits, clicks int
			target := ui.NewSignal(ResizableTargetSize{})
			disabled := ui.NewSignal(false)
			p := ResizablePanelGroupProps{
				Vertical:           direction == "vertical",
				WithHandle:         true,
				ResizeTargetSource: target.Get,
				DisabledSource:     disabled.Get,
				Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b", Content: func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).OnClick(func() { clicks++ })
				}}},
				OnLayoutCommitted: func(ResizableLayout) { commits++ },
			}
			r := ui.NewTester(func() {
				theme.Apply()
				ResizablePanelGroup(layout, p).Style(s.Position(s.Absolute), s.Left(30), s.Top(20), s.Width(240), s.Height(160))
			}, 310, 210)
			if direction == "RTL" {
				r.SetDirection(ui.RightToLeft)
			}
			splitter := func() ui.AccessInfo { return panelTestAccess(t, r, ui.RoleSplitter, "Resize a") }
			point := func(offset float32) (float32, float32) {
				b := splitter().Bounds
				x, y := b.X+b.W/2, b.Y+b.H/2
				switch direction {
				case "RTL":
					return x - offset, y
				case "vertical":
					return x, y + offset
				default:
					return x + offset, y
				}
			}
			check := func(inside, outside float32) {
				t.Helper()
				before, count := layout.Get()["a"], commits
				x, y := point(inside)
				toX, toY := point(inside + 24)
				r.Press(ui.Point{X: x, Y: y}, 0)
				r.MoveTo(ui.Point{X: toX, Y: toY})
				r.Release(ui.Point{X: toX, Y: toY})
				if layout.Get()["a"] <= before || commits != count+1 || !splitter().Focused {
					t.Fatalf("drag from %v DIPs did not resize, focus and commit: layout=%v commits=%d", inside, layout.Get(), commits)
				}
				before, count, previousClicks := layout.Get()["a"], commits, clicks
				outsideX, outsideY := point(outside)
				r.ClickAt(ui.Point{X: outsideX, Y: outsideY})
				if clicks != previousClicks+1 || commits != count || layout.Get()["a"] != before {
					t.Fatalf("at %v DIPs the panel did not receive the click: layout=%v commits=%d clicks=%d", outside, layout.Get(), commits, clicks)
				}
			}
			check(4.75, 5.5)
			r.ClickAt(ui.Point{X: 1, Y: 1})
			r.Key(0, ui.KeyTab)
			if !splitter().Focused {
				t.Fatal("expanded pointer target lost the native keyboard stop")
			}
			before := splitter().Bounds
			idle := r.Image()
			r.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse})
			if splitter().Bounds != before || !slices.Equal(r.Image().Pix, idle.Pix) {
				t.Fatal("changing the pointer preference moved the separator or changed its focus ring")
			}
			r.UsePointer(ui.PointerTouch, .5)
			check(9, 10.5)
			target.Set(ResizableTargetSize{Fine: 2, Coarse: 26})
			layout.Set(ResizableLayout{"a": 50, "b": 50})
			r.Frame()
			check(12.75, 13.5)
			layout.Set(ResizableLayout{"a": 50, "b": 50})
			r.UsePointer(ui.PointerMouse, 0)
			r.SetPreferences(ui.Preferences{})
			check(.75, 1.5)
			disabled.Set(true)
			r.Frame()
			previousClicks := clicks
			x, y := point(8)
			r.ClickAt(ui.Point{X: x, Y: y})
			if clicks != previousClicks+1 || commits != 4 || !splitter().Disabled {
				t.Fatal("disabled separator took the pointer from the neighboring panel")
			}
		})
	}
}

func TestResizablePanelTargetsRespectGroupEdgesAndVisualOrder(t *testing.T) {
	var outsideClicks int
	layout := testSignalValue(ResizableLayout{"a": 0, "b": 100})
	r := ui.NewTesterWith(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Width(20), s.Height(100)).OnClick(func() { outsideClicks++ })
		ResizablePanelGroup(layout, ResizablePanelGroupProps{
			Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
		}).Style(s.Position(s.Absolute), s.Left(40), s.Top(20), s.Width(200), s.Height(100))
	}, 280, 150, ui.TesterOptions{Preferences: ui.Preferences{Pointer: ui.PointerCoarse}})
	r.ClickAt(ui.Point{X: 37, Y: 70})
	if outsideClicks != 1 || layout.Get()["a"] != 0 {
		t.Fatal("expanded target at a collapsed edge took input outside its group")
	}
	r.ClickAt(ui.Point{X: 44, Y: 70})
	if outsideClicks != 1 || !panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Focused {
		t.Fatal("collapsed edge cannot be grabbed inside the group")
	}

	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		layout := testSignalValue(ResizableLayout{"a": 50, "b": 0, "c": 50})
		p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
		r := panelTester(layout, &p, nil, false)
		r.SetDirection(direction)
		a := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		b := panelTestAccess(t, r, ui.RoleSplitter, "Resize b").Bounds
		r.ClickAt(ui.Point{X: (a.X + a.W/2 + b.X + b.W/2) / 2, Y: a.Y + a.H/2})
		want := "Resize b"
		if direction == ui.RightToLeft {
			want = "Resize a"
		}
		if !panelTestAccess(t, r, ui.RoleSplitter, want).Focused {
			t.Fatalf("overlapping separators in %v did not activate the physical right separator", direction)
		}
	}
}

func TestResizablePanelGroupCommitsOnlyCompletedUserChanges(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 40, "b": 60})
	var changes, commits []ResizableLayout
	var sequence []string
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "a", MinSize: 20, MaxSize: 70, Collapsible: true}, {ID: "b"},
	}, OnLayout: func(snapshot ResizableLayout) {
		sequence = append(sequence, "change")
		changes = append(changes, maps.Clone(snapshot))
		snapshot["a"] = -1
	}, OnLayoutCommitted: func(snapshot ResizableLayout) {
		sequence = append(sequence, "commit")
		commits = append(commits, maps.Clone(snapshot))
		snapshot["b"] = -1
	}}
	r := panelTester(layout, &p, nil, false)
	if len(sequence) != 0 {
		t.Fatalf("mount notified a user edit: %v", sequence)
	}
	press := func() (float32, float32) {
		handle := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		x, y := handle.X+handle.W/2, handle.Y+handle.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		return x, y
	}
	x, y := press()
	r.MoveTo(ui.Point{X: x + 30, Y: y})
	r.MoveTo(ui.Point{X: x + 60, Y: y})
	if len(changes) != 2 || len(commits) != 0 || layout.Get()["a"] <= 40 || !maps.Equal(layout.Get(), changes[1]) {
		t.Fatalf("dragging published the wrong layouts: layout=%v changes=%v commits=%v", layout.Get(), changes, commits)
	}
	r.Release(ui.Point{X: x + 60, Y: y})
	if len(commits) != 1 || !maps.Equal(commits[0], layout.Get()) || !slices.Equal(sequence, []string{"change", "change", "commit"}) {
		t.Fatalf("release did not commit the already displayed layout once: layout=%v commits=%v sequence=%v", layout.Get(), commits, sequence)
	}
	before := maps.Clone(layout.Get())
	x, y = press()
	r.MoveTo(ui.Point{X: x - 60, Y: y})
	r.CancelPress()
	if len(commits) != 1 || !maps.Equal(layout.Get(), before) || !maps.Equal(changes[len(changes)-1], before) {
		t.Fatalf("cancel did not restore the press layout without a commit: layout=%v changes=%v commits=%v", layout.Get(), changes, commits)
	}
	x, y = press()
	r.MoveTo(ui.Point{X: x + 30, Y: y})
	r.Release(ui.Point{X: x, Y: y})
	if len(commits) != 1 || !maps.Equal(layout.Get(), before) {
		t.Fatalf("returning to the press layout committed: layout=%v commits=%v", layout.Get(), commits)
	}
	for _, edit := range []struct {
		key  ui.Key
		want float64
	}{{ui.KeyEnd, 70}, {ui.KeyEnter, 0}, {ui.KeyEnter, 70}} {
		sequence = nil
		r.Key(0, edit.key)
		if !slices.Equal(sequence, []string{"change", "commit"}) || layout.Get()["a"] != edit.want || !maps.Equal(commits[len(commits)-1], layout.Get()) {
			t.Fatalf("key %v failed to commit %v after reporting the edit: layout=%v commits=%v sequence=%v", edit.key, edit.want, layout.Get(), commits, sequence)
		}
		if edit.want == 0 {
			count := len(commits)
			for _, cancel := range []bool{true, false} {
				x, y := press()
				r.MoveTo(ui.Point{X: x + 150, Y: y})
				if layout.Get()["a"] <= 20 || layout.Get()["a"] >= 70 {
					t.Fatalf("drag never reached a temporary expanded size: %v", layout.Get())
				}
				if cancel {
					r.CancelPress()
				} else {
					r.Release(ui.Point{X: x, Y: y})
				}
				if layout.Get()["a"] != 0 || len(commits) != count {
					t.Fatalf("abandoned expansion changed or committed a layout: %v, %v", layout.Get(), commits)
				}
			}
		}
	}
	sequence = nil
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyF6)
	if len(sequence) != 0 || len(commits) != 4 {
		t.Fatalf("unchanged keyboard layout reported an edit: %v", sequence)
	}
}

func TestResizablePanelOnResizeReportsNativeAxisAndPreviousSize(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 25, "b": 75})
			var events []ResizablePanelResize
			var groupEdits, commits int
			panelA := ResizablePanelProps{ID: "a", Label: "Tools", MinSize: 25, Collapsible: true, OnResize: func(event ResizablePanelResize) {
				events = append(events, event)
			}}
			panels := []ResizablePanelProps{panelA, {ID: "b", Label: "Work area"}}
			r := ui.NewTester(func() {
				ResizablePanelGroup(layout, ResizablePanelGroupProps{Vertical: vertical, Panels: panels,
					OnLayout: func(ResizableLayout) { groupEdits++ }, OnLayoutCommitted: func(ResizableLayout) { commits++ }})
			}, 401, 401)
			assert := func(count int, pct float64, dips float32, previous *ResizablePanelSize) {
				t.Helper()
				if len(events) != count {
					t.Fatalf("got %d size events, want %d: %+v", len(events), count, events)
				}
				last := events[count-1]
				if last.ID != "a" || last.Size != (ResizablePanelSize{Percentage: pct, DIPs: dips}) ||
					(last.Previous == nil) != (previous == nil) || previous != nil && *last.Previous != *previous {
					t.Fatalf("event %+v (previous %v), want %g%%, %g DIPs, previous %v", last, last.Previous, pct, dips, previous)
				}
			}
			initial := &ResizablePanelSize{Percentage: 25, DIPs: 100}
			resized := &ResizablePanelSize{Percentage: 25, DIPs: 150}
			assert(1, 25, 100, nil)
			r.Resize(601, 601)
			assert(2, 25, 150, initial)
			events[1].Previous.DIPs = -1 // The callback owns this copy.
			if vertical {
				r.Resize(701, 601)
			} else {
				r.Resize(601, 701)
			}
			if len(events) != 2 || groupEdits != 0 || commits != 0 {
				t.Fatalf("parent-only resize reported layout edits or repeated notifications: events=%v edits=%d commits=%d", events, groupEdits, commits)
			}
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyEnter)
			assert(3, 0, 0, resized)
			if groupEdits != 1 || commits != 1 || r.FrameRequested() {
				t.Fatalf("collapsed measurement repeated or did not settle: edits=%d commits=%d pending=%t", groupEdits, commits, r.FrameRequested())
			}
			r.Key(0, ui.KeyEnter)
			assert(4, 25, 150, &ResizablePanelSize{})
			separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize Tools").Bounds
			x, y := separator.X+separator.W/2, separator.Y+separator.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			if vertical {
				y += 150
			} else {
				x += 150
			}
			r.MoveTo(ui.Point{X: x, Y: y})
			assert(5, 50, 300, resized)
			if groupEdits != 3 || commits != 2 {
				t.Fatalf("live drag reported resize/commit out of order: edits=%d commits=%d", groupEdits, commits)
			}
			r.Release(ui.Point{X: x, Y: y})
			panels[0], panels[1] = panels[1], panels[0]
			r.Frame()
			assert(5, 50, 300, resized)
			if commits != 3 {
				t.Fatalf("released drag made %d commits, want 3", commits)
			}
		})
	}
}

func TestResizablePanelOnResizeMeasuresClippedGroup(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 25, "b": 75})
	var events []ResizablePanelResize
	r := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(900), s.NoShrink(true))
			ResizablePanelGroup(layout, ResizablePanelGroupProps{Panels: []ResizablePanelProps{
				{ID: "a", OnResize: func(event ResizablePanelResize) { events = append(events, event) }}, {ID: "b"},
			}}).Style(s.Height(160), s.NoShrink(true))
		})
	}, 401, 300)
	r.Frame()
	r.Resize(601, 300)
	r.Frame()
	if len(events) != 2 || events[0].Size.DIPs != 100 || events[1].Size.DIPs != 150 ||
		events[1].Previous == nil || *events[1].Previous != events[0].Size || r.FrameRequested() {
		t.Fatalf("clipped pane did not report each native size exactly once: %+v, pending=%t", events, r.FrameRequested())
	}
}

func TestResizablePanelCommitIgnoresStaleDragAndExternalLayouts(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		replaceBinding, refresh bool
	}{
		{name: "updated layout before a frame"},
		{name: "updated layout after a frame", refresh: true},
		{name: "different binding with equal values", replaceBinding: true, refresh: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := ResizableLayout{"a": 30, "b": 70}
			binding := testSignalValue(original)
			current := ui.NewSignal(binding)
			var commits []ResizableLayout
			r := ui.NewTester(func() {
				ui.DynamicOn(current.Get, func(layout *ui.Signal[ResizableLayout]) {
					ResizablePanelGroup(layout, ResizablePanelGroupProps{
						Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
						OnLayoutCommitted: func(snapshot ResizableLayout) { commits = append(commits, snapshot) },
					})
				})
			}, 400, 200)
			handle := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := handle.X+handle.W/2, handle.Y+handle.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x + 40, Y: y})
			if binding.Peek()["a"] <= 30 {
				t.Fatal("native press never resized the original binding")
			}
			if tc.replaceBinding {
				replacement := maps.Clone(binding.Peek())
				binding = testSignalValue(replacement)
				current.Set(binding)
			} else {
				original = ResizableLayout{"a": 60, "b": 40}
				binding.Set(original)
			}
			want := maps.Clone(binding.Peek())
			if tc.refresh {
				r.Frame()
			}
			r.Release(ui.Point{X: x + 80, Y: y})
			if len(commits) != 0 || !maps.Equal(binding.Peek(), want) {
				t.Fatalf("stale drag changed or committed an external layout: layout=%v want=%v commits=%v", binding.Peek(), want, commits)
			}
			handle = panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y = handle.X+handle.W/2, handle.Y+handle.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.Release(ui.Point{X: x - 30, Y: y})
			if len(commits) != 1 || !maps.Equal(commits[0], binding.Peek()) || maps.Equal(binding.Peek(), want) {
				t.Fatalf("release-only movement did not commit to the current layout: layout=%v commits=%v", binding.Peek(), commits)
			}
		})
	}
}

func TestResizablePanelGroupPointerConstraintsPushAndCancellation(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 25, "b": 50, "c": 25})
	callbacks, changes := 0, 0
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "a", Label: "Files", MinSize: 20, MaxSize: 45},
		{ID: "b", Label: "Editor", MinSize: 30, MaxSize: 60},
		{ID: "c", Label: "Inspector", MinSize: 10, MaxSize: 40},
	}, OnLayout: func(got ResizableLayout) { callbacks++; got["a"] = -999 }}
	r := panelTester(layout, &p, func() { changes++ }, false)
	a := panelTestAccess(t, r, ui.RoleGroup, "Files")
	if math.Abs(float64(a.Bounds.W)-398*.25) > 1 {
		t.Fatalf("initial pane width=%v", a.Bounds.W)
	}
	drag := func(label string, dx float32, cancel bool) {
		h := panelTestAccess(t, r, ui.RoleSplitter, label)
		x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
		r.Press(ui.Point{X: x, Y: y}, 0)
		r.MoveTo(ui.Point{X: x + dx, Y: y})
		if cancel {
			r.CancelPress()
		} else {
			r.Release(ui.Point{X: x + dx, Y: y})
		}
		r.Frame()
	}
	drag("Resize Files", 220, false)
	if math.Abs(layout.Get()["a"]-45) > 1e-5 || math.Abs(layout.Get()["b"]-30) > 1e-5 || math.Abs(layout.Get()["c"]-25) > 1e-5 {
		t.Fatalf("constrained drag=%v", layout.Get())
	}
	drag("Resize Editor", 160, false)
	if math.Abs(layout.Get()["b"]-45) > 1e-5 || math.Abs(layout.Get()["c"]-10) > 1e-5 {
		t.Fatalf("second boundary=%v", layout.Get())
	}
	drag("Resize Files", -160, false)
	if math.Abs(layout.Get()["a"]-20) > 1e-5 || math.Abs(layout.Get()["b"]-60) > 1e-5 || math.Abs(layout.Get()["c"]-20) > 1e-5 {
		t.Fatalf("resize did not push beyond max neighbour=%v", layout.Get())
	}
	before := panelClone(layout.Get())
	drag("Resize Files", 60, true)
	for id, v := range before {
		if math.Abs(layout.Get()[id]-v) > 1e-5 {
			t.Fatalf("cancel did not restore press layout: %v -> %v", before, layout.Get())
		}
	}
	if callbacks != changes || callbacks < 4 {
		t.Fatalf("callbacks=%d changes=%d", callbacks, changes)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("resizable group left idle frames")
	}
}

func TestResizablePanelGroupKeyboardRTLVerticalAndAccess(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"one": 40, "two": 60})
			disabled := ui.NewSignal(false)
			p := ResizablePanelGroupProps{DisabledSource: disabled.Get, Vertical: vertical, Step: 5, Panels: []ResizablePanelProps{{ID: "one", Label: "First", MinSize: 20, MaxSize: 70}, {ID: "two", Label: "Second", MinSize: 30, MaxSize: 80}}}
			r := panelTester(layout, &p, nil, false)
			r.SetDirection(ui.RightToLeft)
			h := panelTestAccess(t, r, ui.RoleSplitter, "Resize First")
			if h.Min != 20 || h.Max != 70 || math.Abs(h.Now-40) > 1e-5 || h.Step != 5 || h.Vertical == vertical {
				t.Fatalf("splitter AX=%+v", h)
			}
			r.Key(0, ui.KeyTab)
			key := ui.KeyRight
			if vertical {
				key = ui.KeyDown
			}
			r.Key(0, key)
			want := 35.0
			if vertical {
				want = 45
			}
			if math.Abs(layout.Get()["one"]-want) > 1e-5 {
				t.Fatalf("direction key=%v", layout.Get())
			}
			r.Key(0, ui.KeyEnd)
			if math.Abs(layout.Get()["one"]-70) > 1e-5 {
				t.Fatalf("End=%v", layout.Get())
			}
			r.Key(0, ui.KeyHome)
			if math.Abs(layout.Get()["one"]-20) > 1e-5 {
				t.Fatalf("Home=%v", layout.Get())
			}
			disabled.Set(true)
			r.Frame()
			r.Key(0, ui.KeyEnd)
			if math.Abs(layout.Get()["one"]-20) > 1e-5 {
				t.Fatal("disabled splitter moved")
			}
		})
	}
}

func TestResizableSeparatorReportsItsPaneAndReachableKeyboardLimits(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 45, "b": 30, "c": 25})
			p := ResizablePanelGroupProps{Vertical: direction == "vertical", Panels: []ResizablePanelProps{
				{ID: "a", Label: "First", MinSize: 20},
				{ID: "b", Label: "Second", Collapsible: true, MinSize: 20, MaxSize: 60, CollapsedSize: 10},
				{ID: "c", Label: "Third", MinSize: 20, MaxSize: 28},
			}}
			r := panelTester(layout, &p, nil, false)
			if direction == "RTL" {
				r.SetDirection(ui.RightToLeft)
			}
			check := func(now, minimum, maximum float64, value string) {
				t.Helper()
				sep := panelTestAccess(t, r, ui.RoleSplitter, "Resize Second")
				if sep.Now != now || sep.Min != minimum || sep.Max != maximum || sep.Value != value ||
					!slices.Equal(sep.Controls, []string{"Second"}) || sep.Vertical == p.Vertical {
					t.Fatalf("splitter metadata %+v, expected Second %v (%v–%v)", sep, now, minimum, maximum)
				}
			}
			check(30, 27, 35, "30.0%")
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyF6)
			r.Key(0, ui.KeyHome)
			check(27, 27, 35, "27.0%")
			if !maps.Equal(layout.Get(), ResizableLayout{"a": 45, "b": 27, "c": 28}) {
				t.Fatalf("Home did not reach the spoken minimum: %v", layout.Get())
			}
			r.Key(0, ui.KeyEnd)
			check(35, 27, 35, "35.0%")
			if !maps.Equal(layout.Get(), ResizableLayout{"a": 45, "b": 35, "c": 20}) {
				t.Fatalf("End did not reach the spoken maximum: %v", layout.Get())
			}
			layout.Set(ResizableLayout{"a": 42, "b": 30, "c": 28})
			r.Frame()
			check(30, 30, 38, "30.0%")
		})
	}
}

func TestResizableSeparatorEnterTogglesOnlyItsControlledPane(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 40, "b": 30, "c": 30})
	var committed []ResizableLayout
	p := ResizablePanelGroupProps{
		Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b", Collapsible: true, MinSize: 20, DefaultSize: 45}, {ID: "c"}},
		OnLayoutCommitted: func(edit ResizableLayout) { committed = append(committed, edit) },
	}
	r := panelTester(layout, &p, nil, false)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout.Get(), ResizableLayout{"a": 40, "b": 30, "c": 30}) || len(committed) != 0 {
		t.Fatalf("Enter on A changed its secondary pane: %v, commits=%v", layout.Get(), committed)
	}
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout.Get(), ResizableLayout{"a": 40, "b": 0, "c": 60}) || len(committed) != 1 {
		t.Fatalf("Enter on B failed to collapse it into the following pane: %v, commits=%v", layout.Get(), committed)
	}
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout.Get(), ResizableLayout{"a": 40, "b": 30, "c": 30}) || len(committed) != 2 {
		t.Fatalf("Enter on B failed to restore its previous size: %v, commits=%v", layout.Get(), committed)
	}
	layout.Set(ResizableLayout{"a": 40, "b": 0, "c": 60})
	r = panelTester(layout, &p, nil, false)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout.Get(), ResizableLayout{"a": 40, "b": 20, "c": 40}) || len(committed) != 3 {
		t.Fatalf("initially collapsed pane did not reopen at its minimum: %v, commits=%v", layout.Get(), committed)
	}
}

func TestResizableEnterRestoresSizeBeforeExternalCollapse(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"tools": 42, "work": 58})
	draft := ui.NewSignal("draft")
	var changes, commits int
	p := ResizablePanelGroupProps{
		Panels: []ResizablePanelProps{
			{ID: "tools", MinSize: 20, CollapsedSize: 10, Collapsible: true, Content: func() {
				ui.TextInput(draft).Label("Tools editor")
			}},
			{ID: "work"},
		},
		OnLayout:          func(ResizableLayout) { changes++ },
		OnLayoutCommitted: func(ResizableLayout) { commits++ },
	}
	r := panelTester(layout, &p, nil, true)
	for i, size := range []float64{42, 55} {
		t.Run(fmt.Sprintf("previous size %.0f", size), func(t *testing.T) {
			layout.Set(ResizableLayout{"tools": size, "work": 100 - size})
			r.Frame()
			if err := r.Click("Tools editor"); err != nil {
				t.Fatal(err)
			}
			layout.Set(ResizableLayout{"tools": 10, "work": 90})
			r.Frame()
			separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize tools")
			if !separator.Focused || separator.Now != 10 || changes != i || commits != i {
				t.Fatalf("external collapse: splitter=%+v changes=%d commits=%d", separator, changes, commits)
			}
			r.Key(0, ui.KeyEnter)
			if !maps.Equal(layout.Get(), ResizableLayout{"tools": size, "work": 100 - size}) || changes != i+1 || commits != i+1 {
				t.Fatalf("restore: layout=%v want tools=%v changes=%d commits=%d", layout.Get(), size, changes, commits)
			}
		})
	}
}

func TestResizablePanelGroupCyclesSplitterFocusWithF6(t *testing.T) {
	var layout *ui.Signal[ResizableLayout] = testSignalValue(*new(ResizableLayout))
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "a", Label: "First", SeparatorLabel: "Resize navigation pane"},
		{ID: "b", Label: "Second"},
		{ID: "c", Label: "Third"},
		{ID: "d", Label: "Fourth"},
	}}
	r := panelTester(layout, &p, nil, false)
	expectFocus := func(want string) {
		t.Helper()
		if !panelTestAccess(t, r, ui.RoleSplitter, want).Focused {
			t.Fatalf("expected splitter focus on %q", want)
		}
		for _, size := range layout.Get() {
			if size != 25 {
				t.Fatalf("focus navigation resized panes: %v", layout.Get())
			}
		}
	}
	r.Key(0, ui.KeyTab)
	expectFocus("Resize navigation pane")
	r.Key(0, ui.KeyF6)
	expectFocus("Resize Second")
	r.Key(0, ui.KeyF6)
	expectFocus("Resize Third")
	r.Key(0, ui.KeyF6)
	expectFocus("Resize navigation pane")
	r.Key(ui.Shift, ui.KeyF6)
	expectFocus("Resize Third")
}

func TestResizablePanelCollapsePreservesContentAndRestoresWithKeyboardAndDrag(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"nav": 30, "body": 70})
	created := 0
	text := ui.NewSignal("kept")
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "nav", Label: "Navigation", MinSize: 20, MaxSize: 60, DefaultSize: 30, Collapsible: true, Content: func() {
			e := ui.Box()
			func() bool { created++; return true }()
			e.Children(func() {
				ui.TextInput(text).Label("Navigation filter")
			})
		}},
		{ID: "body", Label: "Body", MinSize: 40, MaxSize: 100},
	}}
	r := panelTester(layout, &p, nil, false)
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	r.ClickAt(ui.Point{X: h.Bounds.X + 4, Y: h.Bounds.Y + 50})
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if layout.Get()["nav"] != 0 || layout.Get()["body"] != 100 {
		t.Fatalf("Enter collapse=%v", layout.Get())
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Navigation filter"); ok {
		t.Fatal("collapsed content remained accessible")
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if math.Abs(layout.Get()["nav"]-30) > 1e-5 || created != 1 {
		t.Fatalf("restore lost layout/content state: %v created=%d", layout.Get(), created)
	}
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	x, y := h.Bounds.X+4, h.Bounds.Y+50
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: 5, Y: y})
	r.Release(ui.Point{X: 5, Y: y})
	r.Frame()
	if layout.Get()["nav"] != 0 {
		t.Fatalf("drag did not snap collapse: %v", layout.Get())
	}
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	x = h.Bounds.X + 4
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 70, Y: y})
	r.Release(ui.Point{X: x + 70, Y: y})
	r.Frame()
	if layout.Get()["nav"] < 20 || layout.Get()["nav"] > 60 {
		t.Fatalf("drag did not reopen above minimum: %v", layout.Get())
	}
	if created != 1 || text.Get() != "kept" {
		t.Fatal("collapse remounted or cleared panel content")
	}
}

func TestResizablePanelDefaultsPersistenceDynamicIdentityAndExternalLoad(t *testing.T) {
	var layout *ui.Signal[ResizableLayout] = testSignalValue(*new(ResizableLayout))
	changes, callbacks := 0, 0
	panels := []ResizablePanelProps{{ID: "a", Label: "A", DefaultSize: 25}, {ID: "b", Label: "B", DefaultSize: 50}, {ID: "c", Label: "C", DefaultSize: 25}}
	ordered := testSignalValue(panels)
	p := ResizablePanelGroupProps{PanelsSource: ordered.Get, OnLayout: func(ResizableLayout) { callbacks++ }}
	r := panelTester(layout, &p, func() { changes++ }, true)
	if math.Abs(layout.Get()["b"]-50) > 1e-5 || callbacks != 0 || changes != 0 {
		t.Fatalf("initial defaults published a user event: %v %d/%d", layout.Get(), callbacks, changes)
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize B")
	r.ClickAt(ui.Point{X: h.Bounds.X + 4, Y: h.Bounds.Y + 30})
	r.Key(0, ui.KeyLeft)
	data, err := json.Marshal(layout.Get())
	if err != nil {
		t.Fatal(err)
	}
	var loaded ResizableLayout
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	layout.Set(loaded)
	r.Frame()
	if !panelTestAccess(t, r, ui.RoleSplitter, "Resize B").Focused {
		t.Fatal("loading layout replaced the stable splitter")
	}
	beforeCallbacks := callbacks
	layout.Set(ResizableLayout{"a": 10, "b": 30, "c": 60})
	r.Frame()
	if callbacks != beforeCallbacks || changes != callbacks {
		t.Fatal("external load reported a user change")
	}
	if math.Abs(float64(panelTestAccess(t, r, ui.RoleGroup, "C").Bounds.W)-398*.6) > 1 {
		t.Fatal("loaded percentages not used for layout")
	}
	ordered.Set([]ResizablePanelProps{panels[1], panels[0], panels[2]})
	r.Frame()
	a := panelTestAccess(t, r, ui.RoleGroup, "A")
	b := panelTestAccess(t, r, ui.RoleSplitter, "Resize B")
	if !b.Focused || b.Bounds.X >= a.Bounds.X {
		t.Fatalf("reordering did not move the focused keyed boundary: splitter=%+v pane=%+v", b, a)
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("reduced-motion layout left pending frames")
	}
}

func TestResizablePanelInvalidConstraintsStayFiniteAndDoNotOverwriteLayout(t *testing.T) {
	for _, panels := range [][]ResizablePanelProps{
		{{ID: "a", MinSize: 60}, {ID: "b", MinSize: 60}},
		{{ID: "a", MaxSize: 20}, {ID: "b", MaxSize: 30}},
		{{ID: "a"}, {ID: "a"}},
		{{ID: ""}, {ID: "b"}},
		{{ID: "a", MinSize: math.NaN()}, {ID: "b"}},
	} {
		layout := testSignalValue(ResizableLayout{"a": 30, "b": 70})
		before := panelClone(layout.Get())
		p := ResizablePanelGroupProps{Label: "Invalid group", Panels: panels}
		r := panelTester(layout, &p, nil, false)
		if !panelTestAccess(t, r, ui.RoleGroup, "Invalid group").Invalid {
			t.Fatal("impossible constraints not exposed as invalid")
		}
		for _, a := range r.AccessAll() {
			if a.Role == ui.RoleSplitter && (!a.Disabled || !panelFinite(a.Min) || !panelFinite(a.Max) || !panelFinite(a.Now)) {
				t.Fatalf("invalid splitter metadata: %+v", a)
			}
		}
		r.Key(0, ui.KeyTab)
		r.Key(0, ui.KeyRight)
		for key, v := range before {
			if layout.Get()[key] != v {
				t.Fatalf("invalid layout overwritten: %v", layout.Get())
			}
		}
	}
	layout := testSignalValue(ResizableLayout{"a": math.NaN(), "b": math.Inf(1)})
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}}}
	panelTester(layout, &p, nil, false)
	if !panelFinite(layout.Get()["a"]) || !panelFinite(layout.Get()["b"]) || math.Abs(layout.Get()["a"]+layout.Get()["b"]-100) > 1e-5 {
		t.Fatalf("nonfinite external values=%v", layout.Get())
	}
}

func TestResizableNestedGroupsHaveIndependentLayoutsAndDisabledKeepsContentUsable(t *testing.T) {
	outer := testSignalValue(ResizableLayout{"left": 50, "right": 50})
	inner := testSignalValue(ResizableLayout{"top": 25, "bottom": 75})
	value := ui.NewSignal(false)
	ip := ResizablePanelGroupProps{Vertical: true, Panels: []ResizablePanelProps{{ID: "top", Label: "Top"}, {ID: "bottom", Label: "Bottom"}}}
	op := ResizablePanelGroupProps{Disabled: true, Panels: []ResizablePanelProps{{ID: "left", Label: "Left", Content: func() {
		ui.Checkbox(value, "Keep editing")
	}}, {ID: "right", Label: "Right", Content: func() { ResizablePanelGroup(inner, ip) }}}}
	r := panelTester(outer, &op, nil, false)
	if err := r.Click("Keep editing"); err != nil {
		t.Fatal(err)
	}
	if !value.Get() {
		t.Fatal("disabling resize disabled panel content")
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize Top")
	r.ClickAt(ui.Point{X: h.Bounds.X + h.Bounds.W/2, Y: h.Bounds.Y + 4})
	r.Key(0, ui.KeyDown)
	r.Frame()
	if inner.Get()["top"] <= 25 || !slices.Equal([]float64{outer.Get()["left"], outer.Get()["right"]}, []float64{50, 50}) {
		t.Fatalf("nested layouts coupled: outer=%v inner=%v", outer.Get(), inner.Get())
	}
}

func TestResizableNativeAccessibilityKeyBridgeAndControlledFocusRecovery(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 40, "b": 60})
			text := ui.NewSignal("value")
			p := ResizablePanelGroupProps{Vertical: vertical, Panels: []ResizablePanelProps{{ID: "a", Label: "Editable", MinSize: 20, Collapsible: true, Content: func() {
				ui.TextInput(text).Label("Edit pane")
			}}, {ID: "b", Label: "Other"}}}
			r := panelTester(layout, &p, nil, false)
			r.SetDirection(ui.RightToLeft)
			if err := r.Click("Edit pane"); err != nil {
				t.Fatal(err)
			}
			layout.Set(ResizableLayout{"a": 0, "b": 100})
			r.Frame()
			if !panelTestAccess(t, r, ui.RoleSplitter, "Resize Editable").Focused {
				t.Fatal("controlled collapse stranded focus in hidden content")
			}
			// Pinned MyGo AccessIncrement synthesizes Up for RTL; the vertical
			// separator explicitly uses LTR and therefore receives Right.
			increment := ui.KeyUp
			if vertical {
				increment = ui.KeyRight
			}
			for range 6 {
				r.Key(0, increment)
			}
			if layout.Get()["a"] < 20 {
				t.Fatalf("native increment alias did not reopen pane: %v", layout.Get())
			}
		})
	}
}

func TestResizablePanelGroupResizesProportionallyAndCancelsStaleDrag(t *testing.T) {
	layout := testSignalValue(ResizableLayout{"a": 30, "b": 70})
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}}
	r := panelTester(layout, &p, nil, false)
	r.Resize(800, 240)
	if math.Abs(float64(panelTestAccess(t, r, ui.RoleGroup, "A").Bounds.W)-799*.3) > 1 {
		t.Fatal("window resize lost percentage layout")
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize A")
	x, y := h.Bounds.X+4, h.Bounds.Y+30
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.MoveTo(ui.Point{X: x + 60, Y: y})
	layout.Set(ResizableLayout{"a": 60, "b": 40})
	r.Frame()
	r.Release(ui.Point{X: x + 100, Y: y})
	if math.Abs(layout.Get()["a"]-60) > 1e-5 {
		t.Fatalf("stale drag overwrote an external layout: %v", layout.Get())
	}
	layout.Set(ResizableLayout{"a": 1e308, "b": 1e308})
	r.Frame()
	if math.Abs(layout.Get()["a"]+layout.Get()["b"]-100) > 1e-5 {
		t.Fatalf("huge finite values escaped normalization: %v", layout.Get())
	}
}

func TestResizablePanelReconfigurationRollsBackAnUncommittedDrag(t *testing.T) {
	for _, mode := range []string{"disabled", "new limit", "reordered", "external layout"} {
		t.Run(mode, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 40, "b": 60})
			disabled := ui.NewSignal(false)
			sizes := ui.NewSignal(ResizablePanelSizes{})
			panels := []ResizablePanelProps{{ID: "a", SizesSource: sizes.Get}, {ID: "b"}}
			ordered := testSignalValue(panels)
			var changes, commits []ResizableLayout
			props := ResizablePanelGroupProps{
				PanelsSource:      ordered.Get,
				DisabledSource:    disabled.Get,
				OnLayout:          func(l ResizableLayout) { changes = append(changes, l) },
				OnLayoutCommitted: func(l ResizableLayout) { commits = append(commits, l) },
			}
			r := panelTester(layout, &props, nil, true)
			splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := splitter.X+splitter.W/2, splitter.Y+splitter.H/2
			r.FingerDown(ui.Point{X: x, Y: y})
			r.FingerMove(ui.Point{X: x + 60, Y: y})
			if layout.Get()["a"] <= 45 || len(changes) != 1 || len(commits) != 0 {
				t.Fatalf("native drag did not preview a resize: layout=%v changes=%v commits=%v", layout.Get(), changes, commits)
			}
			want := ResizableLayout{"a": 40, "b": 60}
			wantChanges := 2
			switch mode {
			case "disabled":
				disabled.Set(true)
			case "new limit":
				sizes.Set(ResizablePanelSizes{Max: "45%"})
			case "reordered":
				ordered.Set([]ResizablePanelProps{panels[1], panels[0]})
			case "external layout":
				layout.Set(ResizableLayout{"a": 65, "b": 35})
				disabled.Set(true)
				want = ResizableLayout{"a": 65, "b": 35}
				wantChanges = 1
			}
			r.Frame()
			if !maps.Equal(layout.Get(), want) || len(changes) != wantChanges {
				t.Errorf("reconfiguration left a preview in the layout: got %v, want %v, changes=%v", layout.Get(), want, changes)
			}
			if wantChanges == 2 && !maps.Equal(changes[len(changes)-1], want) {
				t.Errorf("layout callback did not receive the restored size: %v", changes)
			}
			r.FingerMove(ui.Point{X: x + 80, Y: y})
			r.FingerUp(ui.Point{X: x + 80, Y: y})
			if !maps.Equal(layout.Get(), want) || len(changes) != wantChanges || len(commits) != 0 {
				t.Errorf("stale release changed or committed the layout: got %v, want %v, changes=%v, commits=%v", layout.Get(), want, changes, commits)
			}
		})
	}
}

func TestResizablePanelUnmountRestoresOnlyItsOwnDragPreview(t *testing.T) {
	for _, mode := range []string{"unmount", "unmount and reorder", "replace with shared layout", "external layout"} {
		t.Run(mode, func(t *testing.T) {
			layout := testSignalValue(ResizableLayout{"a": 40, "b": 60})
			mounted := ui.NewSignal(0)
			changes, commits := 0, 0
			props := ResizablePanelGroupProps{
				Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				OnLayout:          func(ResizableLayout) { changes++ },
				OnLayoutCommitted: func(ResizableLayout) { commits++ },
			}
			r := ui.NewTester(func() {
				ui.DynamicOn(mounted.Get, func(generation int) {
					if generation >= 0 {
						ResizablePanelGroup(layout, props)
					}
				})
			}, 401, 240)
			splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := splitter.X+splitter.W/2, splitter.Y+splitter.H/2
			r.Press(ui.Point{X: x, Y: y}, 0)
			r.MoveTo(ui.Point{X: x + 60, Y: y})
			if layout.Get()["a"] != 55 || changes != 1 || commits != 0 {
				t.Fatalf("native drag did not preview a resize: layout=%v changes=%d commits=%d", layout.Get(), changes, commits)
			}
			want := ResizableLayout{"a": 40, "b": 60}
			next := -1
			switch mode {
			case "unmount and reorder":
				props.Panels[0], props.Panels[1] = props.Panels[1], props.Panels[0]
			case "replace with shared layout":
				next = 1
			case "external layout":
				want = ResizableLayout{"a": 65, "b": 35}
				layout.Set(maps.Clone(want))
			}
			mounted.Set(next)
			r.Frame()
			if !maps.Equal(layout.Get(), want) {
				t.Errorf("unmount left a stale preview before release: layout=%v want=%v", layout.Get(), want)
			}
			r.MoveTo(ui.Point{X: x + 80, Y: y})
			r.Release(ui.Point{X: x + 80, Y: y})
			if !maps.Equal(layout.Get(), want) || changes != 1 || commits != 0 {
				t.Fatalf("unmount left a stale preview or notified the removed view: layout=%v want=%v changes=%d commits=%d", layout.Get(), want, changes, commits)
			}
			if next >= 0 {
				pane := panelTestAccess(t, r, ui.RoleGroup, "a")
				if pane.Bounds.W != 160 {
					t.Errorf("the replacement pane did not adopt the restored layout: width=%g", pane.Bounds.W)
				}
			}
		})
	}
}

func TestResizablePanelRedistributionKeepsTotalAndEveryConstraint(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for n := 2; n <= 6; n++ {
		panels := make([]ResizablePanelProps, n)
		values := make([]float64, n)
		for i := range panels {
			panels[i] = ResizablePanelProps{ID: fmt.Sprint(i), MinSize: float64(5 + (i%3)*5), MaxSize: 80, Collapsible: i%2 == 0, CollapsedSize: 1}
			values[i] = 100 / float64(n)
		}
		limits, _, valid, _ := panelLimits(panels, panelLengthMetrics{})
		if !valid {
			t.Fatal("invalid test constraints")
		}
		for step := 0; step < 300; step++ {
			before := slices.Clone(values)
			boundary, delta := rng.Intn(n-1), rng.Float64()*400-200
			values = panelResize(values, limits, boundary, delta)
			if math.Abs(panelSum(values)-100) > 1e-6 {
				t.Fatalf("n=%d move=%d boundary=%d delta=%v total changed: %v -> %v", n, step, boundary, delta, before, values)
			}
			for i, v := range values {
				l := limits[i]
				if !panelFinite(v) || v > l.max+1e-6 || v < l.min-1e-6 && (!l.collapsible || math.Abs(v-l.collapsed) > 1e-6) {
					t.Fatalf("n=%d move=%d constraint broken: %v limits=%+v", n, step, values, limits)
				}
			}
		}
	}
}

func TestResizableCollapsedModesNormalizeToAFeasibleCombination(t *testing.T) {
	for _, test := range []struct {
		sizes  []float64
		limits []panelLimit
	}{
		{[]float64{0, 0, 0}, []panelLimit{{min: 20, max: 100, collapsible: true}, {min: 20, max: 100, collapsible: true}, {min: 20, max: 100, collapsible: true}}},
		{[]float64{33, 33, 34}, []panelLimit{{min: 40, max: 100, collapsible: true}, {min: 40, max: 100, collapsible: true}, {min: 40, max: 100, collapsible: true}}},
		{[]float64{33, 33, 34}, []panelLimit{{min: 70, max: 90, collapsible: true}, {min: 40, max: 60, collapsible: true}, {min: 10, max: 20, collapsible: true}}},
	} {
		got, valid := panelNormalize(test.sizes, test.limits)
		if !valid || math.Abs(panelSum(got)-100) > 1e-6 {
			t.Fatalf("satisfiable collapsed modes became invalid: %v -> %v", test.sizes, got)
		}
		for i, v := range got {
			l := test.limits[i]
			if v > l.max+1e-6 || v < l.min-1e-6 && math.Abs(v-l.collapsed) > 1e-6 {
				t.Fatalf("normalized value outside allowed modes: %v", got)
			}
		}
	}
	if _, valid := panelNormalize([]float64{50, 50}, []panelLimit{{min: 60, max: 70, collapsible: true}, {min: 60, max: 70, collapsible: true}}); valid {
		t.Fatal("discrete collapsed constraints with no possible total were accepted")
	}
}
