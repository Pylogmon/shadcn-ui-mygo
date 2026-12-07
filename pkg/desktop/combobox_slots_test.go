package desktop

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

func TestHostedComboboxDefaultGroupedGrid(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := testSignalValue(control.ComboboxState[string]{})
	columns := ui.NewSignal(2)
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			_, err := Combobox(host, "grid", state, ComboboxProps{Label: "Framework"}, func() control.ComboboxRootProps[string] {
				adapter := control.ComboboxStringAdapter()
				adapter.Disabled = func(value string) bool { return value == "Kotlin" }
				return control.ComboboxRootProps[string]{Grid: true, GridColumns: columns.Get(), Adapter: adapter, Groups: []control.ComboboxGroupData[string]{
					{Key: "web", Label: "Web", Items: []string{"Astro", "React", "Vue"}},
					{Key: "desktop", Label: "Desktop", Items: []string{"Go", "Kotlin", "Swift"}},
				}}
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}, 340, 130)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if len(backend.surfaces) != 1 {
		t.Fatalf("wanted one independent grid window, got %d", len(backend.surfaces))
	}
	surface := backend.surfaces[0]
	child := ui.NewTester(surface.view, 340, 265)
	if _, got := parent.AccessByRole(ui.RoleGrid, "Framework options"); got {
		t.Fatal("the grid appeared in the parent window")
	}
	grid := comboFlowAccess(t, child, ui.RoleGrid, "Framework options")
	astro, react := comboFlowAccess(t, child, ui.RoleCell, "Astro"), comboFlowAccess(t, child, ui.RoleCell, "React")
	if grid.RowCount != 4 || grid.ColumnCount != 2 || astro.Bounds.X <= react.Bounds.X || astro.Bounds.W != react.Bounds.W || astro.Bounds.Y != react.Bounds.Y {
		t.Fatalf("RTL cells or group row counts were wrong: grid=%+v astro=%+v react=%+v", grid, astro, react)
	}
	if node := comboFlowAccess(t, child, ui.RoleComboBox, "Framework search"); node.HasPopup != ui.PopupGrid {
		t.Fatalf("editor did not describe the grid popup: %+v", node)
	}
	if !astro.Focused {
		t.Fatal("Down from the closed trigger did not enter the first grid cell")
	}
	child.Key(0, ui.KeyLeft)
	if node := comboFlowAccess(t, child, ui.RoleCell, "React"); !node.Focused {
		t.Fatal("RTL arrow did not enter the second logical column")
	}
	child.Key(0, ui.KeyDown)
	if node := comboFlowAccess(t, child, ui.RoleCell, "Vue"); !node.Focused || node.RowIndex != 2 || node.ColumnIndex != 1 {
		t.Fatalf("ragged row navigation lost the closest cell: %+v", node)
	}
	child.Key(0, ui.KeyDown)
	if node := comboFlowAccess(t, child, ui.RoleCell, "Go"); !node.Focused || node.RowIndex != 3 || node.ColumnIndex != 1 {
		t.Fatalf("navigation did not continue into the next group: %+v", node)
	}
	columns.Set(3)
	parent.Frame()
	child.Frame()
	grid = comboFlowAccess(t, child, ui.RoleGrid, "Framework options")
	if len(backend.surfaces) != 1 || grid.RowCount != 2 || grid.ColumnCount != 3 {
		t.Fatalf("changing columns did not reflow the same child: %+v, surfaces=%d", grid, len(backend.surfaces))
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if !state.Get().Value.Valid || state.Get().Value.Value != "Go" || state.Get().Open {
		t.Fatalf("grid cell did not commit from the independent editor: %+v", state.Get())
	}
	state.Update(func(value control.ComboboxState[string]) control.ComboboxState[string] {
		value.Value = control.ComboboxSelection[string]{}
		return value
	})
	parent.Frame()
	parent.Key(0, ui.KeyUp)
	if !state.Get().Open || len(backend.surfaces) != 2 {
		t.Fatal("Up did not reopen the independent grid")
	}
	child = ui.NewTester(backend.surfaces[1].view, 340, 265)
	if node := comboFlowAccess(t, child, ui.RoleCell, "Swift"); !node.Focused {
		t.Fatal("Up from the closed trigger did not enter the last grid cell")
	}
}

func TestHostedComboboxCustomVirtualGrid(t *testing.T) {
	for _, native := range []bool{false, true} {
		name := "styled"
		if native {
			name = "platform"
		}
		t.Run(name, func(t *testing.T) { testHostedComboboxVirtualGrid(t, native) })
	}
}

func testHostedComboboxVirtualGrid(t *testing.T, native bool) {
	t.Helper()
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := testSignalValue(control.ComboboxState[string]{Value: control.ComboboxSelection[string]{Value: "Project 198", Valid: true}})
	const rowHeight = 40
	columns := ui.NewSignal(2)
	const visibleRows = 8
	var editor ui.Element
	var scroll ui.ScrollState = *ui.NewScrollState()
	var rendered, changes, revealCalls int
	holdReveal := false
	revealed := -1
	items := make([]string, 240)
	for i := range items {
		items[i] = fmt.Sprintf("Project %03d", i)
	}
	catalog := ui.NewSignalFunc(items, slices.Equal)
	provider := func() control.ComboboxRootProps[string] {
		return control.ComboboxRootProps[string]{
			Items: catalog.Get(), Adapter: control.ComboboxStringAdapter(), Grid: true, GridColumns: columns.Get(),
			Virtualized: true, AutoHighlight: control.ComboboxHighlightOnInput,
			Reveal: func(index int) {
				revealCalls++
				revealed = index
				if !holdReveal {
					scroll.ScrollTo(scroll.X(), float32(index/columns.Peek()*rowHeight))
				}
			},
		}
	}
	disableCurrent := ui.NewSignal(false)
	slots := ComboboxSlots[string]{
		Value: func(value control.ComboboxValueView[string]) {
			ui.Text("Current: " + value.Value.Value)
		},
		Popup: func(b *control.ComboboxScope[string], search control.ComboboxInputProps) control.ComboboxInputParts {
			search.Label = "Project catalog search"
			input := b.Input(search)
			b.Empty("No catalog results")
			b.List(control.ComboboxListProps{Label: "Project catalog", Scroll: &scroll}, func() {
				ui.Dynamic(func() {
					filtered := b.FilteredItems()
					columns := columns.Get()
					rows := (len(filtered) + columns - 1) / columns
					first := min(max(0, int(scroll.Y()/rowHeight)-1), max(0, rows-visibleRows))
					last := min(rows, first+visibleRows)
					rendered = 0
					ui.Box().Style(s.Height(float32(first * rowHeight)))
					for row := first; row < last; row++ {
						b.Row(row, func() {
							for _, value := range filtered[row*columns : min((row+1)*columns, len(filtered))] {
								rendered++
								b.Item(value, control.ComboboxItemProps{Disabled: disableCurrent.Get() && value == "Project 198"}, func() {
									ui.Text("Catalog entry: " + value).Style(s.SingleLine(true))
								}).Style(s.Width(s.Percent(100/float32(columns))), s.Height(rowHeight))
							}
						})
					}
					ui.Box().Style(s.Height(float32((rows - last) * rowHeight)))
				})
			})
			return input
		},
	}
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()
		build := ComboboxWith[string]
		if native {
			build = NativeComboboxWith[string]
		}
		trigger, err := build(host, "catalog", state, ComboboxProps{Label: "Project", SearchHandle: &editor, Popup: PopoverProps{Width: 360, MaxHeight: 240}}, provider, slots)
		if err != nil {
			t.Fatal(err)
		}
		trigger.OnChange(func() {
			changes++
		})
		if (editor).Valid() {
			t.Fatal("the child editor handle resolved in the parent")
		}
	}, 400, 165)
	if err := parent.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("wanted one independent catalog, got %d", len(backend.surfaces))
	}
	child := ui.NewTester(backend.surfaces[0].view, 360, 240)
	child.Frame()
	grid := comboFlowAccess(t, child, ui.RoleGrid, "Project catalog")
	cell := comboFlowAccess(t, child, ui.RoleCell, "Project 198")
	if !cell.Focused || cell.Offscreen || !cell.Selected || cell.RowIndex != 100 || cell.ColumnIndex != 1 || cell.PosInSet != 199 || cell.SetSize != len(items) || grid.RowCount != 120 || rendered > visibleRows*columns.Peek() || revealed != 198 {
		t.Fatalf("virtual reveal lost full collection semantics: cell=%+v gridRows=%d rendered=%d revealed=%d", cell, grid.RowCount, rendered, revealed)
	}
	_, mounted := child.AccessByRole(ui.RoleCell, "Project 000")
	if mounted || !child.HasText("Catalog entry: Project 198") || !parent.HasText("Current: Project 198") {
		t.Fatal("custom rendering or virtualization did not stay in its own window")
	}
	catalog.Update(func(values []string) []string {
		next := slices.Clone(values)
		next[4], next[198] = next[198], next[4]
		return next
	})
	parent.Frame()
	child.Frame()
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 198"); !n.Focused || n.Offscreen || n.RowIndex != 3 || revealed != 4 {
		t.Fatalf("the active key did not move to its new row: node=%+v reveal=%d", n, revealed)
	}
	catalog.Update(func(values []string) []string {
		next := slices.Clone(values)
		next[4], next[198] = next[198], next[4]
		return next
	})
	parent.Frame()
	child.Frame()
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 198"); !n.Focused || n.RowIndex != 100 || revealed != 198 {
		t.Fatalf("restoring the collection order lost the active key: node=%+v reveal=%d", n, revealed)
	}
	beforeReflow := revealCalls
	columns.Set(3)
	parent.Frame()
	child.Frame()
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 198"); !n.Focused || n.Offscreen || n.RowIndex != 67 || revealCalls != beforeReflow+1 {
		t.Fatalf("column reflow did not reveal the same key at its new row: node=%+v calls=%d", n, revealCalls-beforeReflow)
	}
	columns.Set(2)
	parent.Frame()
	child.Frame()
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 198"); !n.Focused || n.Offscreen || n.RowIndex != 100 || revealCalls != beforeReflow+2 {
		t.Fatalf("returning to two columns lost the original cell: node=%+v calls=%d", n, revealCalls-beforeReflow)
	}
	beforeScroll := revealCalls
	child.Scroll(ui.Point{X: 160, Y: 100}, 0, -640)
	if _, mounted := child.AccessByRole(ui.RoleCell, "Project 198"); mounted || revealCalls != beforeScroll {
		t.Fatal("manual scrolling was overridden by the existing highlight")
	}
	disableCurrent.Set(true)
	child.Key(0, ui.KeyEnter)
	if !state.Get().Open || changes != 0 || state.Get().Value.Value != "Project 198" {
		t.Fatalf("Enter committed an offscreen option after it became disabled: %+v", state.Get())
	}
	if node := comboFlowAccess(t, child, ui.RoleCell, "Project 198"); !node.Disabled {
		t.Fatalf("Enter did not reveal the now-disabled cell: %+v", node)
	}
	disableCurrent.Set(false)
	child.Frame()
	child.Scroll(ui.Point{X: 160, Y: 100}, 0, -640)
	if _, mounted := child.AccessByRole(ui.RoleCell, "Project 199"); mounted {
		t.Fatal("manual scrolling did not unmount the next keyboard target")
	}
	holdReveal = true
	beforeMove := revealCalls
	child.Key(0, ui.KeyRight)
	child.Frame()
	if revealCalls != beforeMove+1 || revealed != 199 || child.FrameRequested() {
		t.Fatalf("delayed rendering re-requested the same reveal: calls=%d last=%d pending=%t", revealCalls-beforeMove, revealed, child.FrameRequested())
	}
	child.Key(0, ui.KeyEnter)
	child.Frame()
	if !state.Get().Open || state.Get().Value.Value != "Project 198" || revealCalls != beforeMove+2 || child.FrameRequested() {
		t.Fatalf("Enter did not retry just once while the target was unavailable: state=%+v calls=%d", state.Get(), revealCalls-beforeMove)
	}
	holdReveal = false
	scroll.ScrollTo(scroll.X(), float32(199/columns.Peek()*rowHeight))
	child.Frame()
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 199"); !n.Focused || n.Offscreen || revealed != 199 || !state.Get().Open || state.Get().Value.Value != "Project 198" {
		t.Fatalf("keyboard did not reveal an unmounted virtual cell: node=%+v reveal=%d", n, revealed)
	}
	child.Key(0, ui.KeyDown)
	child.Frame()
	if _, exists := child.AccessByRole(ui.RoleCell, "Project 201"); !exists {
		t.Fatalf("expected keyboard projection after Down: last reveal=%d scroll=%.1f names=%v", revealed, scroll.Y(), child.Texts())
	}
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 201"); !n.Focused || n.Offscreen {
		t.Fatalf("keyboard could not navigate inside the tracked grid: %+v", n)
	}
	child.Type("219")
	if n := comboFlowAccess(t, child, ui.RoleCell, "Project 219"); !n.Focused || n.PosInSet != 1 || n.SetSize != 1 || n.Offscreen {
		t.Fatalf("filtering from a far scroll offset did not expose the remaining choice: %+v", n)
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if state.Get().Value.Value != "Project 219" || state.Get().Open || changes != 1 || !parent.HasText("Current: Project 219") {
		t.Fatalf("custom choice did not return to its parent trigger: state=%+v changes=%d", state.Get(), changes)
	}
	if err := parent.Click("Project"); err != nil {
		t.Fatal(err)
	}
	if !state.Get().Open || len(backend.surfaces) != 2 {
		t.Fatal("virtual grid did not reopen")
	}
	child = ui.NewTester(backend.surfaces[1].view, 360, 240)
	child.Frame()
	scroll.ScrollTo(scroll.X(), 0)
	child.Frame()
	if _, mounted := child.AccessByRole(ui.RoleCell, "Project 219"); mounted {
		t.Fatal("test did not move the enabled selection offscreen")
	}
	revealed = -1
	child.Key(0, ui.KeyEnter)
	child.Frame()
	parent.Frame()
	if state.Get().Open || state.Get().Value.Value != "Project 219" || revealed != 219 || changes != 1 {
		t.Fatalf("Enter did not reveal and confirm the enabled cell once: state=%+v reveal=%d changes=%d", state.Get(), revealed, changes)
	}
}
