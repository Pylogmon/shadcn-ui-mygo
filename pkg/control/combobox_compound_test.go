package control

import (
	"fmt"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func comboCompoundStrings(state *ui.Signal[ComboboxState[string]], popup bool, onSubmit func()) {
	ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go", "Rust", "Swift"}, Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
		if popup {
			b.Trigger(ComboboxTriggerProps{Label: "Compound"}, func() { b.Value(ComboboxValueProps{Placeholder: "Choose"}) })
		} else {
			parts := b.Input(ComboboxInputProps{Label: "Compound", Placeholder: "Search"})
			parts.Root.Style(style.Width(240))
			if onSubmit != nil {
				parts.TextInput.OnSubmit(onSubmit)
			}
		}
		b.Content(ComboboxContentProps{}, func() {
			if popup {
				b.Input(ComboboxInputProps{Label: "Compound", Placeholder: "Search", HideTrigger: true})
			}
			b.Empty("No results")
			b.List(ComboboxListProps{}, func() {
				b.Collection(func(item string, _ int) {
					b.Item(item, ComboboxItemProps{}, func() { ui.Text(item) })
				})
			})
		})
	})
}

func TestComboboxCompoundIndependentSlotsUseNativeEditorAndSelection(t *testing.T) {
	for _, popup := range []bool{false, true} {
		t.Run(map[bool]string{false: "input", true: "trigger-dialog"}[popup], func(t *testing.T) {
			state := NewComboboxState(ComboboxState[string]{})
			submits := 0
			r := tester(func() { comboCompoundStrings(state, popup, func() { submits++ }) })
			comboBehaviorOpen(t, r, "Compound")
			r.Type("Ru")
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyEnter)
			r.Advance(120 * time.Millisecond)
			r.Frame()
			if state.Peek().Value != (ComboboxSelection[string]{"Rust", true}) || state.Peek().Open {
				t.Fatalf("compound native choice %+v", state)
			}
			if !popup && state.Peek().Query != "Rust" {
				t.Fatalf("external editor label=%q", state.Peek().Query)
			}
			if popup && state.Peek().Query != "" {
				t.Fatalf("completed popup query=%q", state.Peek().Query)
			}
			if !popup {
				comboBehaviorOpen(t, r, "Compound")
				r.Key(ui.Cmd, ui.KeyA)
				r.Type("missing")
				r.Key(0, ui.KeyEnter)
				r.Frame()
				if submits != 1 {
					t.Fatalf("public native Editor.OnSubmit calls=%d", submits)
				}
			}
		})
	}
}

func TestComboboxCompoundMountUnloadsAndUsesFreshCallbacks(t *testing.T) {
	state := NewComboboxState(ComboboxState[string]{})
	visible := ui.NewSignal(true)
	version := 1
	calls := []int{}
	other := ui.NewSignal("")
	var old, current *ComboboxScope[string]
	r := tester(func() {
		ui.Show(visible.Get, func() {
			v := version
			ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go"}, Adapter: ComboboxStringAdapter(), OnQueryChange: func(string, *ComboboxChange) { calls = append(calls, v) }}, func(b *ComboboxScope[string]) {
				current = b
				b.Input(ComboboxInputProps{Label: "Compound"})
				b.Content(ComboboxContentProps{}, func() {
					b.Empty("Empty")
					b.List(ComboboxListProps{}, func() {
						b.Collection(func(v string, _ int) { b.Item(v, ComboboxItemProps{}, nil) })
					})
				})
			})
		})
		Input(other, InputProps{Label: "Other"})
	})
	comboBehaviorOpen(t, r, "Compound")
	r.Type("G")
	old = current
	visible.Set(false)
	r.Frame()
	if old.anchor.Valid() {
		t.Fatal("headless mount retained its internal session after unmount")
	}
	if err := r.Click("Other"); err != nil {
		t.Fatal(err)
	}
	r.Type("next")
	if !slices.Equal(calls, []int{1}) {
		t.Fatalf("unmounted query callback survived: %v", calls)
	}
	version = 2
	visible.Set(true)
	state.Update(func(next ComboboxState[string]) ComboboxState[string] { next.Open = false; return next })
	r.Frame()
	if current == old || !current.anchor.Valid() {
		t.Fatal("remount reused the disposed session")
	}
	comboBehaviorOpen(t, r, "Compound")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("Go")
	if !slices.Equal(calls, []int{1, 2}) {
		t.Fatalf("remount invoked stale props: %v", calls)
	}
	func() {
		defer func() {
			if message := recover(); message != "control.ComboboxScope: slots must be built during ComboboxRoot" {
				t.Fatalf("expired public scope was not rejected: %v", message)
			}
		}()
		old.FormValues()
	}()
}

// These tests exercise the independent public slots through actual native
// layout, input, AX and scroll integration, rather than duplicating helpers.
func TestComboboxCompoundContentPlacementAndAnchorSizing(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, side := range []ComboboxSide{ComboboxSideBottom, ComboboxSideTop, ComboboxSideLeft, ComboboxSideRight, ComboboxSideInlineStart, ComboboxSideInlineEnd} {
			state := NewComboboxState(ComboboxState[string]{Open: true})
			var anchorElement, panelElement ui.Element
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(style.Position(style.Absolute), style.Left(300), style.Top(250), style.Width(180)).Children(func() {
					ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
						parts := b.Input(ComboboxInputProps{Label: "Geometry"})
						anchorElement = parts.Root
						b.Content(ComboboxContentProps{Side: side, Style: func(el ui.Element) { panelElement = el }}, func() {
							b.Empty("Empty")
							b.List(ComboboxListProps{}, func() {
								b.Collection(func(v string, _ int) { b.Item(v, ComboboxItemProps{}, nil) })
							})
						})
					})
				})
			}, 800, 600)
			r.SetDirection(direction)
			r.Advance(120 * time.Millisecond)
			r.Frame()
			physical := selectPlacement(SelectSide(side), SelectAlignStart, direction, 0).Side
			anchor, panel := anchorElement.LayoutBounds(), panelElement.LayoutBounds()
			gap := float32(0)
			switch physical {
			case ui.SideTop:
				gap = anchor.Y - panel.Y - panel.H
			case ui.SideBottom:
				gap = panel.Y - anchor.Y - anchor.H
			case ui.SideLeft:
				gap = anchor.X - panel.X - panel.W
			case ui.SideRight:
				gap = panel.X - anchor.X - anchor.W
			}
			if comboCompoundAbs(gap-6) > 1 || comboCompoundAbs(panel.W-anchor.W-28) > 1 {
				t.Fatalf("%v/%s anchor=%+v panel=%+v gap=%g", direction, side, anchor, panel, gap)
			}
			if panel.X < 5 || panel.Y < 5 || panel.X+panel.W > 795 || panel.Y+panel.H > 595 {
				t.Fatalf("panel escaped available window: %+v", panel)
			}
		}
	}
	// Explicit anchors take the source data-chips branch (no added 28DIP),
	// even if the anchor is an arbitrary caller-owned element.
	state := NewComboboxState(ComboboxState[string]{Open: true})
	var handle ui.Element
	var anchorElement, panelElement ui.Element
	zero := float32(0)
	r := tester(func() {
		ComboboxRoot(state, ComboboxRootProps[string]{Items: []string{"Go"}, Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
			b.Input(ComboboxInputProps{Label: "Explicit"})
			a := ui.Box().Style(style.Width(120), style.Height(20)).Ref(&handle)
			anchorElement = a
			b.Content(ComboboxContentProps{Anchor: &handle, SideOffset: &zero, Style: func(el ui.Element) { panelElement = el }}, func() { b.List(ComboboxListProps{}, func() { b.Item("Go", ComboboxItemProps{}, nil) }) })
		})
	})
	r.Advance(120 * time.Millisecond)
	r.Frame()
	a, b := anchorElement.LayoutBounds(), panelElement.LayoutBounds()
	if comboCompoundAbs(b.W-a.W) > 1 || comboCompoundAbs(b.Y-a.Y-a.H) > 1 {
		t.Fatalf("explicit zero-offset anchor=%+v panel=%+v", a, b)
	}
}

func TestComboboxCompoundTypedControlledChangesAndCallbacks(t *testing.T) {
	type choice struct {
		ID, Version int
		Name        string
	}
	items := []choice{{1, 1, "Alpha"}, {2, 1, "Beta"}}
	state := NewComboboxState(ComboboxState[choice]{Value: ComboboxSelection[choice]{choice{1, 1, "Old Alpha"}, true}})
	adapter := ComboboxAdapter[choice]{Key: func(v choice) string { return strconv.Itoa(v.ID) }, Label: func(v choice) string { return v.Name }, FormValue: func(v choice) string { return "id=" + strconv.Itoa(v.ID) }, Equal: func(a, b choice) bool { return a.ID == b.ID && a.Version == b.Version }}
	rejectQuery, rejectValue, rejectOpen := false, false, false
	highlights, complete := []string{}, []bool{}
	var submitted []string
	r := tester(func() {
		ComboboxRoot(state, ComboboxRootProps[choice]{Items: items, Adapter: adapter, QueryControlled: true, AutoHighlight: ComboboxHighlightAlways,
			OnQueryChange: func(q string, e *ComboboxChange) {
				if rejectQuery {
					e.Cancel()
				}
			}, OnValueChange: func(_ ComboboxSelection[choice], e *ComboboxChange) {
				if rejectValue {
					e.Cancel()
				}
			}, OnOpenChange: func(_ bool, e *ComboboxChange) {
				if rejectOpen {
					e.Cancel()
				}
			},
			OnHighlighted: func(v ComboboxSelection[choice], _ *ComboboxChange) {
				if v.Valid {
					highlights = append(highlights, v.Value.Name)
				}
			}, OnOpenChangeComplete: func(open bool) { complete = append(complete, open) },
		}, func(b *ComboboxScope[choice]) {
			p := b.Input(ComboboxInputProps{Label: "Typed"})
			formValues := b.FormValues()
			p.TextInput.OnSubmit(func() { submitted = formValues })
			b.Content(ComboboxContentProps{}, func() {
				b.Empty("Empty")
				b.List(ComboboxListProps{}, func() {
					b.Collection(func(v choice, _ int) { b.Item(v, ComboboxItemProps{}, nil) })
				})
			})
		})
	})
	if state.Peek().Query != "" {
		t.Fatalf("controlled empty query overwritten: %q", state.Peek().Query)
	}
	rejectOpen = true
	comboBehaviorOpen(t, r, "Typed")
	if state.Peek().Open {
		t.Fatal("canceled open applied")
	}
	rejectOpen = false
	comboBehaviorOpen(t, r, "Typed")
	if !state.Peek().Open {
		t.Fatal("open was not controlled")
	}
	if comboBehaviorActive(r) != "Alpha" {
		t.Fatalf("always highlight=%q", comboBehaviorActive(r))
	}
	rejectQuery = true
	r.Type("B")
	r.Frame()
	if state.Peek().Query != "" {
		t.Fatalf("canceled query=%q", state.Peek().Query)
	}
	rejectQuery = false
	r.Type("B")
	r.Frame()
	if state.Peek().Query != "B" || comboBehaviorActive(r) != "Beta" {
		t.Fatalf("query/always active=%q/%q", state.Peek().Query, comboBehaviorActive(r))
	}
	rejectValue = true
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if state.Peek().Value.Value.Name != "Old Alpha" {
		t.Fatalf("canceled value=%+v", state.Peek().Value)
	}
	// Programmatic changes use the newest object, while Equal independently
	// determines item selection even when stable widget keys are reused.
	state.Update(func(next ComboboxState[choice]) ComboboxState[choice] {
		next.Value = ComboboxSelection[choice]{choice{1, 2, "Replacement Alpha"}, true}
		return next
	})
	state.Update(func(next ComboboxState[choice]) ComboboxState[choice] { next.Query = ""; return next })
	state.Update(func(next ComboboxState[choice]) ComboboxState[choice] { next.Open = true; return next })
	r.Frame()
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if option, ok := r.AccessByRole(ui.RoleListItem, "Alpha"); !ok || option.Selected {
		t.Fatalf("Key incorrectly overrode explicit Equal: %+v", option)
	}
	state.Update(func(next ComboboxState[choice]) ComboboxState[choice] { next.Query = "missing"; return next })
	r.Frame()
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(submitted, []string{"id=1"}) {
		t.Fatalf("real Editor submission=%v", submitted)
	}
	if !slices.Contains(highlights, "Beta") || !slices.Contains(complete, true) || !slices.Contains(complete, false) {
		t.Fatalf("current-frame lifecycle callbacks highlight=%v complete=%v", highlights, complete)
	}
	// Multiple widget keys can intentionally share selection equality. The
	// first source item wins deterministically, independently of map iteration.
	adapter.Equal = func(a, b choice) bool { return true }
	stable := NewComboboxState(ComboboxState[choice]{Value: ComboboxSelection[choice]{choice{9, 1, "Equal choice"}, true}, Open: true})
	first := tester(func() {
		ComboboxRoot(stable, ComboboxRootProps[choice]{Items: items, Adapter: adapter}, func(b *ComboboxScope[choice]) {
			b.Input(ComboboxInputProps{Label: "Stable equality"})
			b.Content(ComboboxContentProps{}, func() {
				b.List(ComboboxListProps{}, func() {
					b.Collection(func(v choice, _ int) { b.Item(v, ComboboxItemProps{}, nil) })
				})
			})
		})
	})
	first.Advance(120 * time.Millisecond)
	for range 3 {
		first.Frame()
		alpha, _ := first.AccessByRole(ui.RoleListItem, "Alpha")
		beta, _ := first.AccessByRole(ui.RoleListItem, "Beta")
		if !alpha.Selected || beta.Selected {
			t.Fatalf("Equal selection did not follow source order: alpha%v beta%v", alpha.Selected, beta.Selected)
		}
	}
}

func TestComboboxCompoundGridNavigationAndNativeAccessibility(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		state := NewComboboxState(ComboboxState[string]{})
		items := []string{"A", "B", "C", "D", "E"}
		r := tester(func() {
			ComboboxRoot(state, ComboboxRootProps[string]{Items: items, Adapter: ComboboxStringAdapter(), Grid: true}, func(b *ComboboxScope[string]) {
				b.Input(ComboboxInputProps{Label: "Grid"})
				b.Content(ComboboxContentProps{}, func() {
					b.List(ComboboxListProps{}, func() {
						b.Row(0, func() { b.Item("A", ComboboxItemProps{}, nil); b.Item("B", ComboboxItemProps{}, nil) })
						b.Row(1, func() {
							b.Item("C", ComboboxItemProps{}, nil)
							b.Item("D", ComboboxItemProps{Disabled: true}, nil)
							b.Item("E", ComboboxItemProps{}, nil)
						})
					})
				})
			})
		})
		r.SetDirection(direction)
		comboBehaviorOpen(t, r, "Grid")
		r.Key(0, ui.KeyDown)
		forward := ui.KeyRight
		if direction == ui.RightToLeft {
			forward = ui.KeyLeft
		}
		r.Key(0, forward)
		if n, ok := r.AccessByRole(ui.RoleCell, "B"); !ok || !n.Focused || n.RowIndex != 1 || n.ColumnIndex != 2 {
			t.Fatalf("grid horizontal cell=%+v", n)
		}
		r.Key(0, ui.KeyDown)
		if n, ok := r.AccessByRole(ui.RoleCell, "C"); !ok || !n.Focused {
			t.Fatalf("ragged vertical failed to skip disabled: %+v", n)
		}
		r.Key(0, ui.KeyEnter)
		r.Advance(120 * time.Millisecond)
		r.Frame()
		if state.Peek().Value != (ComboboxSelection[string]{"C", true}) {
			t.Fatalf("grid chose %+v", state.Peek().Value)
		}
	}
}

func TestMultiComboboxGridFollowsRenderedColumns(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(direction.String(), func(t *testing.T) {
			state := NewComboboxState(ComboboxState[string]{})
			items := []string{"Unrendered", "Alpha", "Beta", "Gamma", "Delta", "Zeta", "Eta"}
			r := tester(func() {
				ComboboxRoot(state, ComboboxRootProps[string]{Items: items, Adapter: ComboboxStringAdapter(), Multiple: true, Grid: true, GridColumns: 3, NoLoop: true}, func(b *ComboboxScope[string]) {
					b.Input(ComboboxInputProps{Label: "Grid"})
					b.Content(ComboboxContentProps{}, func() {
						b.List(ComboboxListProps{}, func() {
							b.Row(0, func() {
								b.Item("Gamma", ComboboxItemProps{}, nil).Style(style.Width(80))
								b.Item("Alpha", ComboboxItemProps{Disabled: true}, nil).Style(style.Width(80))
								b.Item("Beta", ComboboxItemProps{}, nil).Style(style.Width(80))
							})
							b.Row(100_000, func() {
								b.Item("Zeta", ComboboxItemProps{}, nil).Style(style.Width(80))
								b.Item("Delta", ComboboxItemProps{}, nil).Style(style.Width(80))
							})
							b.Row(1_000_000, func() { b.Item("Eta", ComboboxItemProps{}, nil).Style(style.Width(80)) })
						})
					})
				})
			})
			r.SetDirection(direction)
			r.Key(0, ui.KeyTab)
			checkActive := func(label string, row, column int) {
				t.Helper()
				node, ok := r.AccessByRole(ui.RoleCell, label)
				if !ok || !node.Focused || node.RowIndex != row || node.ColumnIndex != column {
					t.Fatalf("highlight did not reach %s at row %d column %d: %+v", label, row, column, node)
				}
			}
			r.Key(0, ui.KeyDown)
			checkActive("Gamma", 1, 1)
			back, forward := ui.KeyLeft, ui.KeyRight
			if direction == ui.RightToLeft {
				back, forward = forward, back
			}
			r.Key(0, forward)
			checkActive("Beta", 1, 3)
			r.Key(0, forward)
			checkActive("Beta", 1, 3)
			r.Key(0, back)
			checkActive("Gamma", 1, 1)
			r.Key(0, ui.KeyDown)
			checkActive("Zeta", 100_001, 1)
			r.Key(0, forward)
			checkActive("Delta", 100_001, 2)
			r.Key(0, ui.KeyDown)
			checkActive("Eta", 1_000_001, 1)
			r.Key(0, ui.KeyDown)
			checkActive("Eta", 1_000_001, 1)
			r.Key(0, ui.KeyUp)
			checkActive("Zeta", 100_001, 1)
			r.Key(0, ui.KeyDown)
			checkActive("Eta", 1_000_001, 1)
			r.Key(0, ui.KeyEnter)
			if len(state.Peek().Values) != 1 || state.Peek().Values[0] != "Eta" || !state.Peek().Open {
				t.Fatalf("did not select the highlighted cell and leave the multi-select open: %+v", state)
			}
		})
	}
}

func TestComboboxCompoundVirtualWindowRevealsNativeScrollAndFullPositions(t *testing.T) {
	items := make([]string, 100)
	for i := range items {
		items[i] = fmt.Sprintf("Item %03d", i)
	}
	state := NewComboboxState(ComboboxState[string]{Value: ComboboxSelection[string]{items[80], true}})
	scroll := *ui.NewScrollState()
	rendered := 0
	revealed := -1
	r := tester(func() {
		ComboboxRoot(state, ComboboxRootProps[string]{Items: items, Adapter: ComboboxStringAdapter(), Virtualized: true, Reveal: func(index int) { revealed = index; scroll.ScrollTo(scroll.X(), float32(index*32)) }}, func(b *ComboboxScope[string]) {
			b.Input(ComboboxInputProps{Label: "Window"})
			b.Content(ComboboxContentProps{}, func() {
				b.Empty("Empty")
				b.List(ComboboxListProps{Scroll: &scroll}, func() {
					first := func() int { return min(max(0, int(scroll.Y()/32)-1), max(0, len(b.FilteredItems())-12)) }
					last := func() int { return min(len(b.FilteredItems()), first()+12) }
					ui.Box().Style(style.Height(func() float32 { return float32(first() * 32) }), style.Width(style.Fill))
					ui.For(func() []string { return b.FilteredItems()[first():last()] }, func(value string) string { return value }, func(value string) {
						b.Item(value, ComboboxItemProps{}, nil).Style(style.Height(32))
					})
					ui.Box().Style(style.Height(func() float32 { return float32((len(b.FilteredItems()) - last()) * 32) }), style.Width(style.Fill))
					ui.Watch(func() int { return last() - first() }, func(count, _ int) { rendered = count })
				})
			})
		})
	})
	comboBehaviorOpen(t, r, "Window")
	r.Frame()
	n, ok := r.AccessByRole(ui.RoleListItem, items[80])
	if !ok || !n.Focused || n.Offscreen || n.PosInSet != 81 || n.SetSize != 100 || rendered >= 100 || revealed != 80 || scroll.Y() <= 0 {
		t.Fatalf("native window reveal=%d built=%d scroll=%g item=%+v", revealed, rendered, scroll.Y(), n)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if state.Peek().Value.Value != items[81] {
		t.Fatalf("offscreen indexed selection=%+v", state.Peek().Value)
	}
}

func comboCompoundAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func TestComboboxCompoundManualItemsGroupsAndEmptyListLayers(t *testing.T) {
	state := NewComboboxState(ComboboxState[string]{Open: true})
	showBeta := ui.NewSignal(true)
	r := tester(func() {
		ComboboxRoot(state, ComboboxRootProps[string]{Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
			b.Input(ComboboxInputProps{Label: "Manual"})
			b.Content(ComboboxContentProps{}, func() {
				b.Empty("Nothing here")
				b.List(ComboboxListProps{}, func() {
					b.Item("Alpha", ComboboxItemProps{}, nil)
					ui.Show(showBeta, func() { b.Item("Beta", ComboboxItemProps{}, nil) })
				})
			})
		})
	})
	// Inspect the first submitted native AX tree. No Advance, warm-up frame or
	// second application build may be needed to finalize manual registration.
	if _, exists := r.AccessByRole(ui.RoleStatus, "Nothing here"); exists {
		t.Fatal("first AX submission exposed Empty beside real manual items")
	}
	for index, label := range []string{"Alpha", "Beta"} {
		item, exists := r.AccessByRole(ui.RoleListItem, label)
		if !exists || item.PosInSet != index+1 || item.SetSize != 2 {
			t.Fatalf("first AX submission %s position=%d size=%d", label, item.PosInSet, item.SetSize)
		}
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	state.Update(func(next ComboboxState[string]) ComboboxState[string] { next.Open = false; return next })
	r.Frame()
	comboBehaviorOpen(t, r, "Manual")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyDown)
	if comboBehaviorActive(r) != "Beta" {
		t.Fatalf("manual registration navigation=%q", comboBehaviorActive(r))
	}
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if state.Peek().Value != (ComboboxSelection[string]{"Beta", true}) {
		t.Fatalf("manual Item selection=%+v", state.Peek().Value)
	}
	showBeta.Set(false)
	comboBehaviorOpen(t, r, "Manual")
	r.Frame()
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("missing")
	r.Frame()
	status, ok := r.AccessByRole(ui.RoleStatus, "Nothing here")
	if !ok {
		t.Fatal("Empty sibling status missing")
	}
	list, ok := r.AccessByRole(ui.RoleList, "Manual options")
	if !ok || list.Bounds.H > 1 || status.Bounds.H <= 0 {
		t.Fatalf("Empty/List did not have separate visible/empty layers: empty=%+v list=%+v", status.Bounds, list.Bounds)
	}
	if _, ok := r.AccessByRole(ui.RoleListItem, "Beta"); ok {
		t.Fatal("removed manual Item remained rendered")
	}

	groupState := NewComboboxState(ComboboxState[string]{})
	groups := []ComboboxGroupData[string]{{Key: "", Label: "Letters", Items: []string{"Alpha", "Beta"}}, {Key: "numbers", Label: "Numbers", Items: []string{"One", "Two"}}}
	g := tester(func() {
		ComboboxRoot(groupState, ComboboxRootProps[string]{Groups: groups, Adapter: ComboboxStringAdapter()}, func(b *ComboboxScope[string]) {
			b.Input(ComboboxInputProps{Label: "Groups"})
			b.Content(ComboboxContentProps{}, func() {
				b.Empty("No groups")
				b.List(ComboboxListProps{}, func() {
					b.Groups(func(data ComboboxGroupData[string], index int) {
						if index > 0 {
							b.Separator()
						}
						b.Group(data, func() {
							b.Label(data.Label)
							b.Collection(func(value string, _ int) { b.Item(value, ComboboxItemProps{}, nil) })
						})
					})
				})
			})
		})
	})
	comboBehaviorOpen(t, g, "Groups")
	g.Type("One")
	g.Frame()
	if _, ok := g.AccessByRole(ui.RoleGroup, "Letters"); ok {
		t.Fatal("empty group retained")
	}
	if _, ok := g.AccessByRole(ui.RoleGroup, "Numbers"); !ok {
		t.Fatal("matching group missing")
	}
	if g.HasText("Alpha") || g.HasText("Beta") {
		t.Fatal("empty-key Group leaked another collection")
	}
	for _, n := range g.AccessAll() {
		if n.Role == ui.RoleSeparator {
			t.Fatal("orphan separator after group filtering")
		}
	}
}
