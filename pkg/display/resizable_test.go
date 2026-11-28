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

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestResizableLegacyConstrainsKeyboardAndCapturedDrag(t *testing.T) {
	size := float32(100)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Resizable(c, &size, ResizableProps{Min: 80, Max: 120}, func() { ui.Text(c, "Sidebar") }, func() { ui.Text(c, "Editor") }).Fill()
	}, 400, 200)
	r.Key(0, ui.KeyTab)
	for range 8 {
		r.Key(0, ui.KeyRight)
	}
	if size > 120 {
		t.Fatalf("keyboard escaped Max: %v", size)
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
	r.Press(x, y)
	r.Move(x-200, y)
	if size < 80 {
		t.Fatalf("captured drag escaped Min before release: %v", size)
	}
	r.Release(x-200, y)
}

func TestResizableLegacyNormalizesNonFiniteControlledSize(t *testing.T) {
	for _, initial := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		size := initial
		r := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			Resizable(c, &size, ResizableProps{Min: 80, Max: 120}, func() {}, func() {}).Fill()
		}, 400, 240)
		if !panelFinite(float64(size)) || size < 80 || size > 120 {
			t.Fatalf("nonfinite size was not normalized: %v", size)
		}
		for _, a := range r.AccessAll() {
			if a.Role == ui.RoleSplitter && (!panelFinite(a.Now) || !panelFinite(a.Min) || !panelFinite(a.Max)) {
				t.Fatalf("nonfinite native splitter metadata: %+v", a)
			}
		}
	}
}

func TestResizablePanelGroupCommandsUseIDsAndNativeSizes(t *testing.T) {
	layout := ResizableLayout{"a": 25, "b": 50, "c": 25}
	var commits []ResizableLayout
	var action func(*ui.Context, ResizablePanelGroupParts)
	var size ResizablePanelState
	var found bool
	r := ui.NewTester(func(c *ui.Context) {
		parts := ResizablePanelGroupWith(c, &layout, ResizablePanelGroupProps{
			Panels:            []ResizablePanelProps{{ID: "a", Collapsible: true, CollapsedSize: 5, MinSize: 20}, {ID: "b"}, {ID: "c", MaxSize: 50}},
			OnLayoutCommitted: func(value ResizableLayout) { commits = append(commits, value) },
		})
		size, found = parts.Panel("a")
		if action != nil {
			run := action
			action = nil
			run(c, parts)
		}
	}, 402, 300)
	if !found || size != (ResizablePanelState{Size: ResizablePanelSize{Percentage: 25, DIPs: 100}}) {
		t.Fatalf("initial panel state=%+v", size)
	}
	action = func(c *ui.Context, p ResizablePanelGroupParts) {
		if p.Resize(c, "missing", 30) || p.Resize(c, "a", math.NaN()) || !p.ResizeDIPs(c, "c", 160) {
			t.Fatal("command acceptance did not validate IDs and sizes")
		}
	}
	r.Frame()
	if !maps.Equal(layout, ResizableLayout{"a": 25, "b": 35, "c": 40}) || len(commits) != 1 {
		t.Fatalf("last panel did not absorb 160 native DIPs: layout=%v commits=%v", layout, commits)
	}
	action = func(c *ui.Context, p ResizablePanelGroupParts) { p.Collapse(c, "a") }
	r.Frame()
	if !size.Collapsed || size.Size != (ResizablePanelSize{Percentage: 5, DIPs: 20}) || len(commits) != 2 {
		t.Fatalf("collapse state=%+v layout=%v commits=%v", size, layout, commits)
	}
	action = func(c *ui.Context, p ResizablePanelGroupParts) {
		p.Expand(c, "a")
		p.Resize(c, "c", 100)
		p.Resize(c, "c", 100)
	}
	r.Frame()
	if size.Collapsed || size.Size.Percentage != 25 || len(commits) != 4 ||
		!maps.Equal(commits[2], ResizableLayout{"a": 25, "b": 35, "c": 40}) ||
		!maps.Equal(commits[3], ResizableLayout{"a": 25, "b": 25, "c": 50}) || !maps.Equal(layout, commits[3]) {
		t.Fatalf("commands lost their ordering, remembered size or constraints: size=%+v layout=%v commits=%v", size, layout, commits)
	}
	separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
	x, y := separator.X+separator.W/2, separator.Y+separator.H/2
	r.Press(x, y)
	r.Move(x+40, y)
	if layout["a"] <= 25 || len(commits) != 4 {
		t.Fatalf("drag did not start before its replacement: layout=%v commits=%v", layout, commits)
	}
	action = func(c *ui.Context, p ResizablePanelGroupParts) { p.Resize(c, "a", 30) }
	r.Frame()
	r.Move(x+50, y)
	r.Release(x+50, y)
	if layout["a"] != 30 || len(commits) != 5 || !maps.Equal(layout, commits[4]) {
		t.Fatalf("stale drag overwrote a panel command: layout=%v commits=%v", layout, commits)
	}
}

func TestResizablePanelCommandsDropRemovedIDsAndReplacedBindings(t *testing.T) {
	initial, replacement := ResizableLayout{"a": 30, "b": 35, "c": 35}, ResizableLayout{"a": 45, "c": 55}
	layout := &initial
	panels := []ResizablePanelProps{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	var action func(*ui.Context, ResizablePanelGroupParts)
	commits := 0
	r := ui.NewTester(func(c *ui.Context) {
		parts := ResizablePanelGroupWith(c, layout, ResizablePanelGroupProps{Panels: panels,
			OnLayoutCommitted: func(ResizableLayout) { commits++ }})
		if action != nil {
			run := action
			action = nil
			run(c, parts)
		}
	}, 402, 300)
	action = func(c *ui.Context, parts ResizablePanelGroupParts) {
		parts.Resize(c, "b", 60)
		panels = []ResizablePanelProps{{ID: "a"}, {ID: "c"}}
	}
	r.Frame()
	if commits != 0 || initial["b"] != 35 {
		t.Fatalf("a removed ID received a queued resize: layout=%v commits=%d", initial, commits)
	}
	action = func(c *ui.Context, parts ResizablePanelGroupParts) {
		parts.Resize(c, "a", 10)
		layout = &replacement
	}
	r.Frame()
	if commits != 0 || !maps.Equal(replacement, ResizableLayout{"a": 45, "c": 55}) {
		t.Fatalf("a replacement binding received old work: layout=%v commits=%d", replacement, commits)
	}
}

func TestResizableSeparatorDoubleClickRestoresAdjacentDefault(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := ResizableLayout{"a": 45, "b": 25, "c": 30}
			var commits []ResizableLayout
			p := ResizablePanelGroupProps{Vertical: direction == "vertical", Panels: []ResizablePanelProps{
				{ID: "a", DefaultSize: 30}, {ID: "b"}, {ID: "c", DefaultSize: 50},
			}, OnLayoutCommitted: func(value ResizableLayout) { commits = append(commits, value) }}
			r := panelTester(&layout, &p, nil, false)
			if direction == "RTL" {
				r.SetDirection(ui.RightToLeft)
			}
			click := func(label string) {
				bounds := panelTestAccess(t, r, ui.RoleSplitter, label).Bounds
				r.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
			}
			click("Resize a")
			if len(commits) != 0 {
				t.Fatal("one click reset a pane")
			}
			click("Resize a")
			if !maps.Equal(layout, ResizableLayout{"a": 30, "b": 40, "c": 30}) || len(commits) != 1 {
				t.Fatalf("double-click did not choose the preceding default: %v, commits=%v", layout, commits)
			}
			r.Advance(time.Second)
			click("Resize b")
			click("Resize b")
			if !maps.Equal(layout, ResizableLayout{"a": 30, "b": 20, "c": 50}) || len(commits) != 2 {
				t.Fatalf("double-click did not choose the following default: %v, commits=%v", layout, commits)
			}
		})
	}
}

func panelTestAccess(t *testing.T, r *ui.Tester, role ui.Role, label string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %+v", role, label, r.AccessAll())
	}
	return a
}

func panelTester(layout *ResizableLayout, p *ResizablePanelGroupProps, onChange func(), reduce bool) *ui.Tester {
	return ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		if ResizablePanelGroup(c, layout, *p).Changed() && onChange != nil {
			onChange()
		}
	}, 400, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduce}})
}

func TestResizablePanelTargetsFollowPrimaryPointerAccuracy(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := ResizableLayout{"a": 50, "b": 50}
			var commits, clicks int
			p := ResizablePanelGroupProps{
				Vertical:   direction == "vertical",
				WithHandle: true,
				Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b", Content: func(c *ui.Context) {
					ui.Box(c).Fill().OnClick(func() { clicks++ })
				}}},
				OnLayoutCommitted: func(ResizableLayout) { commits++ },
			}
			r := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ResizablePanelGroup(c, &layout, p).Absolute().Left(30).Top(20).Size(240, 160)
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
				before, count := layout["a"], commits
				x, y := point(inside)
				toX, toY := point(inside + 24)
				r.Press(x, y)
				r.Move(toX, toY)
				r.Release(toX, toY)
				if layout["a"] <= before || commits != count+1 || !splitter().Focused {
					t.Fatalf("drag from %v DIPs did not resize, focus and commit: layout=%v commits=%d", inside, layout, commits)
				}
				before, count, previousClicks := layout["a"], commits, clicks
				r.ClickAt(point(outside))
				if clicks != previousClicks+1 || commits != count || layout["a"] != before {
					t.Fatalf("at %v DIPs the panel did not receive the click: layout=%v commits=%d clicks=%d", outside, layout, commits, clicks)
				}
			}
			check(4.75, 5.5)
			r.ClickAt(1, 1)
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
			p.ResizeTargetMinimumSize = ResizableTargetSize{Fine: 2, Coarse: 26}
			layout = ResizableLayout{"a": 50, "b": 50}
			r.Frame()
			check(12.75, 13.5)
			layout = ResizableLayout{"a": 50, "b": 50}
			r.UsePointer(ui.PointerMouse, 0)
			r.SetPreferences(ui.Preferences{})
			check(.75, 1.5)
			p.Disabled = true
			r.Frame()
			previousClicks := clicks
			r.ClickAt(point(8))
			if clicks != previousClicks+1 || commits != 4 || !splitter().Disabled {
				t.Fatal("disabled separator took the pointer from the neighboring panel")
			}
		})
	}
}

func TestResizablePanelTargetsRespectGroupEdgesAndVisualOrder(t *testing.T) {
	var outsideClicks int
	layout := ResizableLayout{"a": 0, "b": 100}
	r := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Absolute().Left(20).Top(20).Size(20, 100).OnClick(func() { outsideClicks++ })
		ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{
			Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
		}).Absolute().Left(40).Top(20).Size(200, 100)
	}, 280, 150, ui.TesterOptions{Preferences: ui.Preferences{Pointer: ui.PointerCoarse}})
	r.ClickAt(37, 70)
	if outsideClicks != 1 || layout["a"] != 0 {
		t.Fatal("expanded target at a collapsed edge took input outside its group")
	}
	r.ClickAt(44, 70)
	if outsideClicks != 1 || !panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Focused {
		t.Fatal("collapsed edge cannot be grabbed inside the group")
	}

	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		layout := ResizableLayout{"a": 50, "b": 0, "c": 50}
		p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
		r := panelTester(&layout, &p, nil, false)
		r.SetDirection(direction)
		a := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		b := panelTestAccess(t, r, ui.RoleSplitter, "Resize b").Bounds
		r.ClickAt((a.X+a.W/2+b.X+b.W/2)/2, a.Y+a.H/2)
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
	layout := ResizableLayout{"a": 40, "b": 60}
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
	r := panelTester(&layout, &p, nil, false)
	if len(sequence) != 0 {
		t.Fatalf("mount notified a user edit: %v", sequence)
	}
	press := func() (float32, float32) {
		handle := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
		x, y := handle.X+handle.W/2, handle.Y+handle.H/2
		r.Press(x, y)
		return x, y
	}
	x, y := press()
	r.Move(x+30, y)
	r.Move(x+60, y)
	if len(changes) != 2 || len(commits) != 0 || layout["a"] <= 40 || !maps.Equal(layout, changes[1]) {
		t.Fatalf("dragging published the wrong layouts: layout=%v changes=%v commits=%v", layout, changes, commits)
	}
	r.Release(x+60, y)
	if len(commits) != 1 || !maps.Equal(commits[0], layout) || !slices.Equal(sequence, []string{"change", "change", "commit"}) {
		t.Fatalf("release did not commit the already displayed layout once: layout=%v commits=%v sequence=%v", layout, commits, sequence)
	}
	before := maps.Clone(layout)
	x, y = press()
	r.Move(x-60, y)
	r.CancelPress()
	if len(commits) != 1 || !maps.Equal(layout, before) || !maps.Equal(changes[len(changes)-1], before) {
		t.Fatalf("cancel did not restore the press layout without a commit: layout=%v changes=%v commits=%v", layout, changes, commits)
	}
	x, y = press()
	r.Move(x+30, y)
	r.Release(x, y)
	if len(commits) != 1 || !maps.Equal(layout, before) {
		t.Fatalf("returning to the press layout committed: layout=%v commits=%v", layout, commits)
	}
	for _, edit := range []struct {
		key  ui.Key
		want float64
	}{{ui.KeyEnd, 70}, {ui.KeyEnter, 0}, {ui.KeyEnter, 70}} {
		sequence = nil
		r.Key(0, edit.key)
		if !slices.Equal(sequence, []string{"change", "commit"}) || layout["a"] != edit.want || !maps.Equal(commits[len(commits)-1], layout) {
			t.Fatalf("key %v failed to commit %v after reporting the edit: layout=%v commits=%v sequence=%v", edit.key, edit.want, layout, commits, sequence)
		}
		if edit.want == 0 {
			count := len(commits)
			for _, cancel := range []bool{true, false} {
				x, y := press()
				r.Move(x+150, y)
				if layout["a"] <= 20 || layout["a"] >= 70 {
					t.Fatalf("drag never reached a temporary expanded size: %v", layout)
				}
				if cancel {
					r.CancelPress()
				} else {
					r.Release(x, y)
				}
				if layout["a"] != 0 || len(commits) != count {
					t.Fatalf("abandoned expansion changed or committed a layout: %v, %v", layout, commits)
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
			layout := ResizableLayout{"a": 25, "b": 75}
			var events []ResizablePanelResize
			var groupEdits, commits int
			panelA := ResizablePanelProps{ID: "a", Label: "Tools", MinSize: 25, Collapsible: true, OnResize: func(event ResizablePanelResize) {
				events = append(events, event)
			}}
			panels := []ResizablePanelProps{panelA, {ID: "b", Label: "Work area"}}
			r := ui.NewTester(func(c *ui.Context) {
				ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{Vertical: vertical, Panels: panels,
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
			r.SetSize(601, 601)
			assert(2, 25, 150, initial)
			events[1].Previous.DIPs = -1 // The callback owns this copy.
			if vertical {
				r.SetSize(701, 601)
			} else {
				r.SetSize(601, 701)
			}
			if len(events) != 2 || groupEdits != 0 || commits != 0 {
				t.Fatalf("parent-only resize reported layout edits or repeated notifications: events=%v edits=%d commits=%d", events, groupEdits, commits)
			}
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyEnter)
			assert(3, 0, 0, resized)
			if groupEdits != 1 || commits != 1 || r.FramePending() {
				t.Fatalf("collapsed measurement repeated or did not settle: edits=%d commits=%d pending=%t", groupEdits, commits, r.FramePending())
			}
			r.Key(0, ui.KeyEnter)
			assert(4, 25, 150, &ResizablePanelSize{})
			separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize Tools").Bounds
			x, y := separator.X+separator.W/2, separator.Y+separator.H/2
			r.Press(x, y)
			if vertical {
				y += 150
			} else {
				x += 150
			}
			r.Move(x, y)
			assert(5, 50, 300, resized)
			if groupEdits != 3 || commits != 2 {
				t.Fatalf("live drag reported resize/commit out of order: edits=%d commits=%d", groupEdits, commits)
			}
			r.Release(x, y)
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
	layout := ResizableLayout{"a": 25, "b": 75}
	var events []ResizablePanelResize
	r := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			ui.Box(c).Height(900).Shrink(0)
			ResizablePanelGroup(c, &layout, ResizablePanelGroupProps{Panels: []ResizablePanelProps{
				{ID: "a", OnResize: func(event ResizablePanelResize) { events = append(events, event) }}, {ID: "b"},
			}}).Height(160).Shrink(0)
		})
	}, 401, 300)
	r.SetSize(601, 300)
	r.Frame()
	if len(events) != 2 || events[0].Size.DIPs != 100 || events[1].Size.DIPs != 150 ||
		events[1].Previous == nil || *events[1].Previous != events[0].Size || r.FramePending() {
		t.Fatalf("clipped pane did not report each native size exactly once: %+v, pending=%t", events, r.FramePending())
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
			binding := &original
			var commits []ResizableLayout
			r := ui.NewTester(func(c *ui.Context) {
				ResizablePanelGroup(c, binding, ResizablePanelGroupProps{
					Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
					OnLayoutCommitted: func(snapshot ResizableLayout) { commits = append(commits, snapshot) },
				})
			}, 400, 200)
			handle := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := handle.X+handle.W/2, handle.Y+handle.H/2
			r.Press(x, y)
			r.Move(x+40, y)
			if original["a"] <= 30 {
				t.Fatal("native press never resized the original binding")
			}
			if tc.replaceBinding {
				replacement := maps.Clone(original)
				binding = &replacement
			} else {
				original = ResizableLayout{"a": 60, "b": 40}
			}
			want := maps.Clone(*binding)
			if tc.refresh {
				r.Frame()
			}
			r.Release(x+80, y)
			if len(commits) != 0 || !maps.Equal(*binding, want) {
				t.Fatalf("stale drag changed or committed an external layout: layout=%v want=%v commits=%v", *binding, want, commits)
			}
			handle = panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y = handle.X+handle.W/2, handle.Y+handle.H/2
			r.Press(x, y)
			r.Release(x-30, y)
			if len(commits) != 1 || !maps.Equal(commits[0], *binding) || maps.Equal(*binding, want) {
				t.Fatalf("release-only movement did not commit to the current layout: layout=%v commits=%v", *binding, commits)
			}
		})
	}
}

func TestResizablePanelGroupPointerConstraintsPushAndCancellation(t *testing.T) {
	layout := ResizableLayout{"a": 25, "b": 50, "c": 25}
	callbacks, changes := 0, 0
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "a", Label: "Files", MinSize: 20, MaxSize: 45},
		{ID: "b", Label: "Editor", MinSize: 30, MaxSize: 60},
		{ID: "c", Label: "Inspector", MinSize: 10, MaxSize: 40},
	}, OnLayout: func(got ResizableLayout) { callbacks++; got["a"] = -999 }}
	r := panelTester(&layout, &p, func() { changes++ }, false)
	a := panelTestAccess(t, r, ui.RoleGroup, "Files")
	if math.Abs(float64(a.Bounds.W)-398*.25) > 1 {
		t.Fatalf("initial pane width=%v", a.Bounds.W)
	}
	drag := func(label string, dx float32, cancel bool) {
		h := panelTestAccess(t, r, ui.RoleSplitter, label)
		x, y := h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+h.Bounds.H/2
		r.Press(x, y)
		r.Move(x+dx, y)
		if cancel {
			r.CancelPress()
		} else {
			r.Release(x+dx, y)
		}
		r.Frame()
	}
	drag("Resize Files", 220, false)
	if math.Abs(layout["a"]-45) > 1e-5 || math.Abs(layout["b"]-30) > 1e-5 || math.Abs(layout["c"]-25) > 1e-5 {
		t.Fatalf("constrained drag=%v", layout)
	}
	drag("Resize Editor", 160, false)
	if math.Abs(layout["b"]-45) > 1e-5 || math.Abs(layout["c"]-10) > 1e-5 {
		t.Fatalf("second boundary=%v", layout)
	}
	drag("Resize Files", -160, false)
	if math.Abs(layout["a"]-20) > 1e-5 || math.Abs(layout["b"]-60) > 1e-5 || math.Abs(layout["c"]-20) > 1e-5 {
		t.Fatalf("resize did not push beyond max neighbour=%v", layout)
	}
	before := panelClone(layout)
	drag("Resize Files", 60, true)
	for id, v := range before {
		if math.Abs(layout[id]-v) > 1e-5 {
			t.Fatalf("cancel did not restore press layout: %v -> %v", before, layout)
		}
	}
	if callbacks != changes || callbacks < 4 {
		t.Fatalf("callbacks=%d changes=%d", callbacks, changes)
	}
	r.Advance(time.Second)
	if r.FramePending() {
		t.Fatal("resizable group left idle frames")
	}
}

func TestResizablePanelGroupKeyboardRTLVerticalAndAccess(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			layout := ResizableLayout{"one": 40, "two": 60}
			p := ResizablePanelGroupProps{Vertical: vertical, Step: 5, Panels: []ResizablePanelProps{{ID: "one", Label: "First", MinSize: 20, MaxSize: 70}, {ID: "two", Label: "Second", MinSize: 30, MaxSize: 80}}}
			r := panelTester(&layout, &p, nil, false)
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
			if math.Abs(layout["one"]-want) > 1e-5 {
				t.Fatalf("direction key=%v", layout)
			}
			r.Key(0, ui.KeyEnd)
			if math.Abs(layout["one"]-70) > 1e-5 {
				t.Fatalf("End=%v", layout)
			}
			r.Key(0, ui.KeyHome)
			if math.Abs(layout["one"]-20) > 1e-5 {
				t.Fatalf("Home=%v", layout)
			}
			p.Disabled = true
			r.Frame()
			r.Key(0, ui.KeyEnd)
			if math.Abs(layout["one"]-20) > 1e-5 {
				t.Fatal("disabled splitter moved")
			}
		})
	}
}

func TestResizableSeparatorReportsItsPaneAndReachableKeyboardLimits(t *testing.T) {
	for _, direction := range []string{"LTR", "RTL", "vertical"} {
		t.Run(direction, func(t *testing.T) {
			layout := ResizableLayout{"a": 45, "b": 30, "c": 25}
			p := ResizablePanelGroupProps{Vertical: direction == "vertical", Panels: []ResizablePanelProps{
				{ID: "a", Label: "First", MinSize: 20},
				{ID: "b", Label: "Second", Collapsible: true, MinSize: 20, MaxSize: 60, CollapsedSize: 10},
				{ID: "c", Label: "Third", MinSize: 20, MaxSize: 28},
			}}
			r := panelTester(&layout, &p, nil, false)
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
			if !maps.Equal(layout, ResizableLayout{"a": 45, "b": 27, "c": 28}) {
				t.Fatalf("Home did not reach the spoken minimum: %v", layout)
			}
			r.Key(0, ui.KeyEnd)
			check(35, 27, 35, "35.0%")
			if !maps.Equal(layout, ResizableLayout{"a": 45, "b": 35, "c": 20}) {
				t.Fatalf("End did not reach the spoken maximum: %v", layout)
			}
			layout = ResizableLayout{"a": 42, "b": 30, "c": 28}
			r.Frame()
			check(30, 30, 38, "30.0%")
		})
	}
}

func TestResizableSeparatorEnterTogglesOnlyItsControlledPane(t *testing.T) {
	layout := ResizableLayout{"a": 40, "b": 30, "c": 30}
	var committed []ResizableLayout
	p := ResizablePanelGroupProps{
		Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b", Collapsible: true, MinSize: 20, DefaultSize: 45}, {ID: "c"}},
		OnLayoutCommitted: func(edit ResizableLayout) { committed = append(committed, edit) },
	}
	r := panelTester(&layout, &p, nil, false)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout, ResizableLayout{"a": 40, "b": 30, "c": 30}) || len(committed) != 0 {
		t.Fatalf("Enter on A changed its secondary pane: %v, commits=%v", layout, committed)
	}
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout, ResizableLayout{"a": 40, "b": 0, "c": 60}) || len(committed) != 1 {
		t.Fatalf("Enter on B failed to collapse it into the following pane: %v, commits=%v", layout, committed)
	}
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout, ResizableLayout{"a": 40, "b": 30, "c": 30}) || len(committed) != 2 {
		t.Fatalf("Enter on B failed to restore its previous size: %v, commits=%v", layout, committed)
	}
	layout = ResizableLayout{"a": 40, "b": 0, "c": 60}
	r = panelTester(&layout, &p, nil, false)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyF6)
	r.Key(0, ui.KeyEnter)
	if !maps.Equal(layout, ResizableLayout{"a": 40, "b": 20, "c": 40}) || len(committed) != 3 {
		t.Fatalf("initially collapsed pane did not reopen at its minimum: %v, commits=%v", layout, committed)
	}
}

func TestResizableEnterRestoresSizeBeforeExternalCollapse(t *testing.T) {
	layout := ResizableLayout{"tools": 42, "work": 58}
	draft := "draft"
	var changes, commits int
	p := ResizablePanelGroupProps{
		Panels: []ResizablePanelProps{
			{ID: "tools", MinSize: 20, CollapsedSize: 10, Collapsible: true, Content: func(c *ui.Context) {
				ui.TextInput(c, &draft).Label("Tools editor")
			}},
			{ID: "work"},
		},
		OnLayout:          func(ResizableLayout) { changes++ },
		OnLayoutCommitted: func(ResizableLayout) { commits++ },
	}
	r := panelTester(&layout, &p, nil, true)
	for i, size := range []float64{42, 55} {
		t.Run(fmt.Sprintf("previous size %.0f", size), func(t *testing.T) {
			layout = ResizableLayout{"tools": size, "work": 100 - size}
			r.Frame()
			if err := r.Click("Tools editor"); err != nil {
				t.Fatal(err)
			}
			layout = ResizableLayout{"tools": 10, "work": 90}
			r.Frame()
			separator := panelTestAccess(t, r, ui.RoleSplitter, "Resize tools")
			if !separator.Focused || separator.Now != 10 || changes != i || commits != i {
				t.Fatalf("external collapse: splitter=%+v changes=%d commits=%d", separator, changes, commits)
			}
			r.Key(0, ui.KeyEnter)
			if !maps.Equal(layout, ResizableLayout{"tools": size, "work": 100 - size}) || changes != i+1 || commits != i+1 {
				t.Fatalf("restore: layout=%v want tools=%v changes=%d commits=%d", layout, size, changes, commits)
			}
		})
	}
}

func TestResizablePanelGroupCyclesSplitterFocusWithF6(t *testing.T) {
	var layout ResizableLayout
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "a", Label: "First", SeparatorLabel: "Resize navigation pane"},
		{ID: "b", Label: "Second"},
		{ID: "c", Label: "Third"},
		{ID: "d", Label: "Fourth"},
	}}
	r := panelTester(&layout, &p, nil, false)
	expectFocus := func(want string) {
		t.Helper()
		if !panelTestAccess(t, r, ui.RoleSplitter, want).Focused {
			t.Fatalf("expected splitter focus on %q", want)
		}
		for _, size := range layout {
			if size != 25 {
				t.Fatalf("focus navigation resized panes: %v", layout)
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
	layout := ResizableLayout{"nav": 30, "body": 70}
	created := 0
	text := "kept"
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{
		{ID: "nav", Label: "Navigation", MinSize: 20, MaxSize: 60, DefaultSize: 30, Collapsible: true, Content: func(c *ui.Context) {
			e := ui.Box(c)
			ui.Local(e, "created", func() bool { created++; return true })
			e.Children(func() { ui.TextInput(c, &text).Label("Navigation filter") })
		}},
		{ID: "body", Label: "Body", MinSize: 40, MaxSize: 100},
	}}
	r := panelTester(&layout, &p, nil, false)
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	r.ClickAt(h.Bounds.X+4, h.Bounds.Y+50)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if layout["nav"] != 0 || layout["body"] != 100 {
		t.Fatalf("Enter collapse=%v", layout)
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Navigation filter"); ok {
		t.Fatal("collapsed content remained accessible")
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if math.Abs(layout["nav"]-30) > 1e-5 || created != 1 {
		t.Fatalf("restore lost layout/content state: %v created=%d", layout, created)
	}
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	x, y := h.Bounds.X+4, h.Bounds.Y+50
	r.Press(x, y)
	r.Move(5, y)
	r.Release(5, y)
	r.Frame()
	if layout["nav"] != 0 {
		t.Fatalf("drag did not snap collapse: %v", layout)
	}
	h = panelTestAccess(t, r, ui.RoleSplitter, "Resize Navigation")
	x = h.Bounds.X + 4
	r.Press(x, y)
	r.Move(x+70, y)
	r.Release(x+70, y)
	r.Frame()
	if layout["nav"] < 20 || layout["nav"] > 60 {
		t.Fatalf("drag did not reopen above minimum: %v", layout)
	}
	if created != 1 || text != "kept" {
		t.Fatal("collapse remounted or cleared panel content")
	}
}

func TestResizablePanelDefaultsPersistenceDynamicIdentityAndExternalLoad(t *testing.T) {
	var layout ResizableLayout
	changes, callbacks := 0, 0
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a", Label: "A", DefaultSize: 25}, {ID: "b", Label: "B", DefaultSize: 50}, {ID: "c", Label: "C", DefaultSize: 25}}, OnLayout: func(ResizableLayout) { callbacks++ }}
	r := panelTester(&layout, &p, func() { changes++ }, true)
	if math.Abs(layout["b"]-50) > 1e-5 || callbacks != 0 || changes != 0 {
		t.Fatalf("initial defaults published a user event: %v %d/%d", layout, callbacks, changes)
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize B")
	r.ClickAt(h.Bounds.X+4, h.Bounds.Y+30)
	r.Key(0, ui.KeyLeft)
	data, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	var loaded ResizableLayout
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	layout = loaded
	r.Frame()
	if !panelTestAccess(t, r, ui.RoleSplitter, "Resize B").Focused {
		t.Fatal("loading layout replaced the stable splitter")
	}
	beforeCallbacks := callbacks
	layout = ResizableLayout{"a": 10, "b": 30, "c": 60}
	r.Frame()
	if callbacks != beforeCallbacks || changes != callbacks {
		t.Fatal("external load reported a user change")
	}
	if math.Abs(float64(panelTestAccess(t, r, ui.RoleGroup, "C").Bounds.W)-398*.6) > 1 {
		t.Fatal("loaded percentages not used for layout")
	}
	p.Panels = []ResizablePanelProps{p.Panels[1], p.Panels[0], p.Panels[2]}
	r.Frame()
	if !panelTestAccess(t, r, ui.RoleSplitter, "Resize B").Focused {
		t.Fatal("reordering lost keyed boundary focus")
	}
	r.Advance(time.Second)
	if r.FramePending() {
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
		layout := ResizableLayout{"a": 30, "b": 70}
		before := panelClone(layout)
		p := ResizablePanelGroupProps{Label: "Invalid group", Panels: panels}
		r := panelTester(&layout, &p, nil, false)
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
			if layout[key] != v {
				t.Fatalf("invalid layout overwritten: %v", layout)
			}
		}
	}
	layout := ResizableLayout{"a": math.NaN(), "b": math.Inf(1)}
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a"}, {ID: "b"}}}
	panelTester(&layout, &p, nil, false)
	if !panelFinite(layout["a"]) || !panelFinite(layout["b"]) || math.Abs(layout["a"]+layout["b"]-100) > 1e-5 {
		t.Fatalf("nonfinite external values=%v", layout)
	}
}

func TestResizableNestedGroupsHaveIndependentLayoutsAndDisabledKeepsContentUsable(t *testing.T) {
	outer := ResizableLayout{"left": 50, "right": 50}
	inner := ResizableLayout{"top": 25, "bottom": 75}
	value := false
	ip := ResizablePanelGroupProps{Vertical: true, Panels: []ResizablePanelProps{{ID: "top", Label: "Top"}, {ID: "bottom", Label: "Bottom"}}}
	op := ResizablePanelGroupProps{Disabled: true, Panels: []ResizablePanelProps{{ID: "left", Label: "Left", Content: func(c *ui.Context) { ui.Checkbox(c, &value, "Keep editing") }}, {ID: "right", Label: "Right", Content: func(c *ui.Context) { ResizablePanelGroup(c, &inner, ip) }}}}
	r := panelTester(&outer, &op, nil, false)
	if err := r.Click("Keep editing"); err != nil {
		t.Fatal(err)
	}
	if !value {
		t.Fatal("disabling resize disabled panel content")
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize Top")
	r.ClickAt(h.Bounds.X+h.Bounds.W/2, h.Bounds.Y+4)
	r.Key(0, ui.KeyDown)
	r.Frame()
	if inner["top"] <= 25 || !slices.Equal([]float64{outer["left"], outer["right"]}, []float64{50, 50}) {
		t.Fatalf("nested layouts coupled: outer=%v inner=%v", outer, inner)
	}
}

func TestResizableNativeAccessibilityKeyBridgeAndControlledFocusRecovery(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			layout := ResizableLayout{"a": 40, "b": 60}
			text := "value"
			p := ResizablePanelGroupProps{Vertical: vertical, Panels: []ResizablePanelProps{{ID: "a", Label: "Editable", MinSize: 20, Collapsible: true, Content: func(c *ui.Context) { ui.TextInput(c, &text).Label("Edit pane") }}, {ID: "b", Label: "Other"}}}
			r := panelTester(&layout, &p, nil, false)
			r.SetDirection(ui.RightToLeft)
			if err := r.Click("Edit pane"); err != nil {
				t.Fatal(err)
			}
			layout = ResizableLayout{"a": 0, "b": 100}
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
			if layout["a"] < 20 {
				t.Fatalf("native increment alias did not reopen pane: %v", layout)
			}
		})
	}
}

func TestResizablePanelGroupResizesProportionallyAndCancelsStaleDrag(t *testing.T) {
	layout := ResizableLayout{"a": 30, "b": 70}
	p := ResizablePanelGroupProps{Panels: []ResizablePanelProps{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}}
	r := panelTester(&layout, &p, nil, false)
	r.SetSize(800, 240)
	if math.Abs(float64(panelTestAccess(t, r, ui.RoleGroup, "A").Bounds.W)-799*.3) > 1 {
		t.Fatal("window resize lost percentage layout")
	}
	h := panelTestAccess(t, r, ui.RoleSplitter, "Resize A")
	x, y := h.Bounds.X+4, h.Bounds.Y+30
	r.Press(x, y)
	r.Move(x+60, y)
	layout = ResizableLayout{"a": 60, "b": 40}
	r.Frame()
	r.Release(x+100, y)
	if math.Abs(layout["a"]-60) > 1e-5 {
		t.Fatalf("stale drag overwrote an external layout: %v", layout)
	}
	layout = ResizableLayout{"a": 1e308, "b": 1e308}
	r.Frame()
	if math.Abs(layout["a"]+layout["b"]-100) > 1e-5 {
		t.Fatalf("huge finite values escaped normalization: %v", layout)
	}
}

func TestResizablePanelReconfigurationRollsBackAnUncommittedDrag(t *testing.T) {
	for _, mode := range []string{"disabled", "new limit", "reordered", "external layout"} {
		t.Run(mode, func(t *testing.T) {
			layout := ResizableLayout{"a": 40, "b": 60}
			var changes, commits []ResizableLayout
			props := ResizablePanelGroupProps{
				Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				OnLayout:          func(l ResizableLayout) { changes = append(changes, l) },
				OnLayoutCommitted: func(l ResizableLayout) { commits = append(commits, l) },
			}
			r := panelTester(&layout, &props, nil, true)
			splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := splitter.X+splitter.W/2, splitter.Y+splitter.H/2
			r.FingerDown(x, y)
			r.FingerMove(x+60, y)
			if layout["a"] <= 45 || len(changes) != 1 || len(commits) != 0 {
				t.Fatalf("native drag did not preview a resize: layout=%v changes=%v commits=%v", layout, changes, commits)
			}
			want := ResizableLayout{"a": 40, "b": 60}
			wantChanges := 2
			switch mode {
			case "disabled":
				props.Disabled = true
			case "new limit":
				props.Panels[0].MaxSize = 45
			case "reordered":
				props.Panels[0], props.Panels[1] = props.Panels[1], props.Panels[0]
			case "external layout":
				layout = ResizableLayout{"a": 65, "b": 35}
				props.Disabled = true
				want = ResizableLayout{"a": 65, "b": 35}
				wantChanges = 1
			}
			r.Frame()
			if !maps.Equal(layout, want) || len(changes) != wantChanges {
				t.Errorf("reconfiguration left a preview in the layout: got %v, want %v, changes=%v", layout, want, changes)
			}
			if wantChanges == 2 && !maps.Equal(changes[len(changes)-1], want) {
				t.Errorf("layout callback did not receive the restored size: %v", changes)
			}
			r.FingerMove(x+80, y)
			r.FingerUp(x+80, y)
			if !maps.Equal(layout, want) || len(changes) != wantChanges || len(commits) != 0 {
				t.Errorf("stale release changed or committed the layout: got %v, want %v, changes=%v, commits=%v", layout, want, changes, commits)
			}
		})
	}
}

func TestResizablePanelUnmountRestoresOnlyItsOwnDragPreview(t *testing.T) {
	for _, mode := range []string{"unmount", "unmount and reorder", "replace with shared layout", "external layout"} {
		t.Run(mode, func(t *testing.T) {
			layout := ResizableLayout{"a": 40, "b": 60}
			visible, group := true, 0
			changes, commits := 0, 0
			props := ResizablePanelGroupProps{
				Panels:            []ResizablePanelProps{{ID: "a"}, {ID: "b"}},
				OnLayout:          func(ResizableLayout) { changes++ },
				OnLayoutCommitted: func(ResizableLayout) { commits++ },
			}
			r := ui.NewTester(func(c *ui.Context) {
				if visible {
					ResizablePanelGroup(c.Key(group), &layout, props)
				}
			}, 401, 240)
			splitter := panelTestAccess(t, r, ui.RoleSplitter, "Resize a").Bounds
			x, y := splitter.X+splitter.W/2, splitter.Y+splitter.H/2
			r.Press(x, y)
			r.Move(x+60, y)
			if layout["a"] != 55 || changes != 1 || commits != 0 {
				t.Fatalf("native drag did not preview a resize: layout=%v changes=%d commits=%d", layout, changes, commits)
			}
			want := ResizableLayout{"a": 40, "b": 60}
			visible = false
			switch mode {
			case "unmount and reorder":
				props.Panels[0], props.Panels[1] = props.Panels[1], props.Panels[0]
			case "replace with shared layout":
				visible, group = true, 1
			case "external layout":
				want = ResizableLayout{"a": 65, "b": 35}
				layout = maps.Clone(want)
			}
			r.Frame()
			if !maps.Equal(layout, want) {
				t.Errorf("unmount left a stale preview before release: layout=%v want=%v", layout, want)
			}
			r.Move(x+80, y)
			r.Release(x+80, y)
			if !maps.Equal(layout, want) || changes != 1 || commits != 0 {
				t.Fatalf("unmount left a stale preview or notified the removed view: layout=%v want=%v changes=%d commits=%d", layout, want, changes, commits)
			}
			if visible {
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
