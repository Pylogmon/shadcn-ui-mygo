package desktop

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

type selectDragBackend struct {
	alignedSelectBackend
	focuses    int
	loseOrigin bool
}

type selectDragSurface struct {
	*alignedSelectSurface
	backend *selectDragBackend
}

func (b *selectDragBackend) Open(spec Spec, view func(), closed func()) (Surface, error) {
	surface, err := b.alignedSelectBackend.Open(spec, view, closed)
	return &selectDragSurface{surface.(*alignedSelectSurface), b}, err
}

func (b *selectDragBackend) SelectPointerOrigin() (ui.Point, bool) {
	return ui.Point{X: b.parent.X, Y: b.parent.Y}, !b.loseOrigin
}

func (s *selectDragSurface) Focus() { s.backend.focuses++ }

func (s *selectDragSurface) SetDismissHandler(_ func() bool) {}

func TestSelectWithMouseHoverOnTouchFirstDesktop(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	selected := ui.NewSignal("one")
	prefs := ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerFine, NoHover: true}
	parent := ui.NewTesterWith(func() {
		_, err := Select(host, "hybrid", selected, control.SelectProps{
			Label: "Choice",
			Options: []control.Option{
				{Value: "one", Label: "One"},
				{Value: "two", Label: "Two"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 260, 120, ui.TesterOptions{Preferences: prefs, ReduceMotion: true})
	trigger := comboFlowAccess(t, parent, ui.RoleComboBox, "Choice")
	parent.Press(trigger.Bounds.Center(), 0)
	parent.Release(trigger.Bounds.Center())
	if len(backend.surfaces) != 1 {
		t.Fatal("the mouse click did not open the listbox")
	}

	child := ui.NewTesterWith(backend.surfaces[0].view, 200, 120, ui.TesterOptions{Preferences: prefs, ReduceMotion: true})
	child.MoveTo(comboFlowAccess(t, child, ui.RoleListItem, "Two").Bounds.Center())
	if !comboFlowAccess(t, child, ui.RoleListItem, "Two").Focused || selected.Peek() != "one" {
		t.Fatal("mouse hover should focus the hovered option while keeping the selected value")
	}
}

func TestSelectWithMouseDragAcrossWindows(t *testing.T) {
	for _, release := range []string{"choice", "trigger", "disabled", "outside", "canceled", "multiple", "disabled after move", "origin unavailable", "reopen before parent frame"} {
		t.Run(release, func(t *testing.T) {
			backend := &selectDragBackend{alignedSelectBackend: alignedSelectBackend{parent: ui.Rect{X: -400, Y: 70}}}
			host := NewHostWithBackend(backend)
			state := testSignalValue(control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}})
			multiple := release == "multiple"
			if multiple {
				state.Update(func(value control.SelectState) control.SelectState { value.Values = []string{"a"}; return value })
			}
			options := ui.NewSignalFunc([]control.Option{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma", Disabled: true}}, slices.Equal)
			var choices, changes []string
			var err error
			parent := ui.NewTesterWith(func() {
				c := ui.Current()
				c.SetZoom(1.25)

				ui.Box().Style(style.Position(style.Absolute), style.Left(60), style.Top(90)).Children(func() {
					var anchor ui.Element
					anchor, err = SelectWith(host, "drag", state, SelectWithProps{Popup: PopoverProps{Width: 200, Height: 150}}, func() SelectViewProps {
						return SelectViewProps{Trigger: control.SelectTriggerProps{Label: "Select to drag"}, Root: control.SelectRootProps{
							OptionsSource: options.Get, Multiple: multiple,
							OnValueChange:  func(_ control.SelectSelection, e *control.SelectChange) { choices = append(choices, e.Reason) },
							OnValuesChange: func(_ []string, e *control.SelectChange) { choices = append(choices, e.Reason) },
							OnOpenChange:   func(_ bool, e *control.SelectChange) { changes = append(changes, e.Reason) },
						}}
					})
					anchor.Style(style.Width(150))
				})
			}, 420, 180, ui.TesterOptions{ReduceMotion: release != "reopen before parent frame"})
			trigger, found := parent.AccessByRole(ui.RoleComboBox, "Select to drag")
			if !found {
				t.Fatal("missing parent trigger")
			}
			triggerX, triggerY := trigger.Bounds.X+10, trigger.Bounds.Y+trigger.Bounds.H/2
			x, y := triggerX, triggerY
			parent.Press(ui.Point{X: x, Y: y}, 0)
			surface := backend.surface
			if !state.Get().Open || surface == nil || !surface.spec.ShowInactive || backend.focuses != 0 || err != nil {
				t.Fatalf("mouse down did not show an inactive surface: open=%v surface=%v focus transfers=%d error=%v", state.Get().Open, surface, backend.focuses, err)
			}
			child := ui.NewTester(surface.view, 200, 150)
			if release != "outside" && release != "canceled" && release != "trigger" {
				label := "Beta"
				if release == "disabled" {
					label = "Gamma"
				}
				row, found := child.AccessByRole(ui.RoleListItem, label)
				if !found {
					t.Fatalf("missing %s in child", label)
				}
				x = surface.content.X - backend.parent.X + row.Bounds.X + 24
				y = surface.content.Y - backend.parent.Y + row.Bounds.Y + row.Bounds.H/2
				parent.MoveTo(ui.Point{X: x, Y: y})
				child.Frame()
				if len(choices) != 0 || backend.focuses != 0 {
					t.Fatalf("captured move committed or focused the child: choices=%v focus transfers=%d", choices, backend.focuses)
				}
				if release == "disabled after move" {
					next := slices.Clone(options.Peek())
					next[1].Disabled = true
					options.Set(next)
				}
				if release == "origin unavailable" {
					backend.loseOrigin = true
					parent.Frame()
				}
			} else if release == "outside" {
				x, y = 380, 160
			}
			if release == "canceled" {
				parent.CancelPress()
			} else {
				parent.Release(ui.Point{X: x, Y: y})
			}
			child.Frame()
			if release == "reopen before parent frame" {
				if state.Get().Open || state.Get().Value.Value != "b" {
					t.Fatalf("first drag did not choose Beta: %+v", state.Get())
				}
				// The child has committed, but the parent has not rebuilt yet.
				parent.Press(ui.Point{X: triggerX, Y: triggerY}, 0)
				parent.Release(ui.Point{X: triggerX, Y: triggerY})
				if !state.Get().Open || backend.surface != surface || backend.focuses != 1 || !slices.Equal(changes, []string{"trigger-press", "item-press", "trigger-press"}) {
					t.Fatalf("fresh press used the parent's stale open state: state=%+v same window=%v focus transfers=%d changes=%v", state.Get(), backend.surface == surface, backend.focuses, changes)
				}
				return
			}
			parent.Frame()
			wantOpen := release != "choice" && release != "outside" && release != "canceled"
			wantValue, wantFocus := "a", 0
			wantChanges := []string{"trigger-press"}
			var wantChoices []string
			if wantOpen {
				wantFocus = 1
			}
			switch release {
			case "choice":
				wantValue = "b"
				wantChoices, wantChanges = []string{"item-press"}, append(wantChanges, "item-press")
			case "multiple":
				wantChoices = []string{"item-press"}
				if !slices.Equal(state.Get().Values, []string{"a", "b"}) {
					t.Fatalf("multi-select release values = %v", state.Get().Values)
				}
			case "outside", "canceled":
				wantChanges = append(wantChanges, "cancel-open")
			}
			if state.Get().Open != wantOpen || state.Get().Value.Value != wantValue || backend.focuses != wantFocus || backend.surface != surface || !slices.Equal(choices, wantChoices) || !slices.Equal(changes, wantChanges) {
				t.Fatalf("release outcome state=%+v focus transfers=%d same window=%v choices=%v changes=%v", state.Get(), backend.focuses, backend.surface == surface, choices, changes)
			}
		})
	}
}

func TestSelectWithRichMultiSelectAcrossWindows(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := control.NewSelectState(control.SelectState{})
	options := ui.NewSignalFunc([]control.Option{{Value: "", Label: "Peach", Group: "Fruit", Description: "Stone fruit"}, {Value: "apple", Label: "Apple", Group: "Fruit"},
		{Separator: true}, {Value: "beans", Label: "Beans", Group: "Vegetables", Disabled: true}, {Value: "carrot", Label: "Carrot", Group: "Vegetables"}}, slices.Equal)
	var after ui.Element
	var requests, changed, dismissals, tabs int
	var tabBackward, rejectValue, rejectClose bool
	var closeReason string
	var popupErr error
	view := func() SelectViewProps {
		return SelectViewProps{
			Root: control.SelectRootProps{Multiple: true, OptionsSource: options.Get,
				OnValuesChange: func(next []string, event *control.SelectChange) {
					requests++
					if rejectValue {
						event.Cancel()
					}
					// Handler arguments must not alias the accepted selection.
					if len(next) > 0 {
						next[0] = "handler copy"
					}
				},
				OnOpenChange: func(open bool, event *control.SelectChange) {
					if !open {
						closeReason = event.Reason
						if rejectClose {
							event.Cancel()
						}
					}
				},
			},
			Trigger:     control.SelectTriggerProps{Label: "Produce"},
			Placeholder: "Pick produce",
			ItemContent: func(option control.Option) {
				ui.Column().Children(func() {
					ui.Text(option.Label)
					ui.Text("Details for " + option.Label)
				})
			},
			ValueContent: func(values control.SelectValueView) {
				if len(values.Values) > 0 {
					ui.Text("Your produce")
				}
			},
		}
	}
	parent := ui.NewTesterWith(func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			var anchor ui.Element
			anchor, popupErr = SelectWith(host, "produce", state, SelectWithProps{
				Popup: PopoverProps{Width: 200, MaxHeight: 180, OnDismiss: func() { dismissals++ }},
				OnTab: func(backward bool) { tabs++; tabBackward = backward; after.Focus() },
			}, view)
			anchor.OnChange(func() {
				changed++
			})
			ui.Button("After").Ref(&after)
		})
	}, 260, 120, ui.TesterOptions{ReduceMotion: true})
	open := func() (*comboFlowSurface, *ui.Tester) {
		t.Helper()
		if err := parent.Click("Produce"); err != nil {
			t.Fatal(err)
		}
		if popupErr != nil || !state.Peek().Open || !host.IsOpen("produce") {
			t.Fatalf("popup did not open: state=%v err=%v", state.Peek().Open, popupErr)
		}
		surface := backend.surfaces[len(backend.surfaces)-1]
		child := ui.NewTester(surface.view, 200, 180)
		return surface, child
	}
	surface, child := open()
	if surface.spec.Placement != mygo.PlacementBottomEnd || !surface.spec.FitContent || !surface.spec.Focusable {
		t.Fatalf("unexpected RTL popup geometry: %+v", surface.spec)
	}
	if _, ok := parent.AccessByRole(ui.RoleList, "Produce"); ok {
		t.Fatal("the independent listbox leaked into the parent")
	}
	if node := comboFlowAccess(t, child, ui.RoleList, "Produce"); !node.Multiselectable {
		t.Fatalf("listbox lost its multiple-selection semantics: %+v", node)
	}
	peach := comboFlowAccess(t, child, ui.RoleListItem, "Peach")
	if !peach.Focused || peach.Bounds.H <= 32 || !comboFlowAccess(t, child, ui.RoleListItem, "Beans").Disabled {
		t.Fatal("opening focus, rich row height or disabled option was lost")
	}
	if peach.Description != "Stone fruit" || !child.HasText("Details for Peach") {
		t.Fatal("rich row lost its native description or visible content")
	}
	if _, exposed := child.AccessByRole(ui.RoleText, "Details for Peach"); exposed {
		t.Fatal("the rich visual text was exposed as a separate accessible row child")
	}
	apple := comboFlowAccess(t, child, ui.RoleListItem, "Apple").Bounds
	child.MoveTo(ui.Point{X: apple.X + apple.W/2, Y: apple.Y + apple.H/2})
	if !comboFlowAccess(t, child, ui.RoleListItem, "Apple").Focused || len(state.Peek().Values) != 0 {
		t.Fatal("moving over a child row did not focus it without selecting")
	}
	child.Key(0, ui.KeyHome)
	child.Key(0, ui.KeySpace)
	parent.Frame()
	if !slices.Equal(state.Peek().Values, []string{""}) || requests != 1 || changed != 1 || !state.Peek().Open || !comboFlowAccess(t, child, ui.RoleListItem, "Peach").Selected {
		t.Fatalf("selecting the empty identity did not toggle exactly once: values=%q requests=%d changes=%d", state.Peek().Values, requests, changed)
	}
	if node := comboFlowAccess(t, parent, ui.RoleComboBox, "Produce"); node.Value != "Peach" || !node.Expanded {
		t.Fatalf("parent trigger missed the child selection: %+v", node)
	}
	rejectValue = true
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if requests != 2 || changed != 1 || len(state.Peek().Values) != 1 {
		t.Fatal("a canceled child selection reached the model")
	}
	rejectValue = false
	child.Type("car")
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if !slices.Equal(state.Peek().Values, []string{"", "carrot"}) || requests != 3 || changed != 2 || len(backend.surfaces) != 1 {
		t.Fatalf("typeahead failed to select a second option on the same surface: %q", state.Peek().Values)
	}
	next := slices.Clone(options.Peek())
	next[1].Label = "Green apple"
	options.Set(next)
	parent.Frame()
	child.Frame()
	comboFlowAccess(t, child, ui.RoleListItem, "Green apple")
	rejectClose = true
	if surface.outside() {
		t.Fatal("outside dismissal bypassed the current cancelable handler")
	}
	parent.Frame()
	if !state.Peek().Open || dismissals != 0 || closeReason != "outside-press" {
		t.Fatal("canceled native dismissal closed the list")
	}
	rejectClose = false
	child.Key(ui.Shift, ui.KeyTab)
	parent.Frame()
	if state.Peek().Open || host.IsPresent("produce") || tabs != 1 || !tabBackward || !comboFlowAccess(t, parent, ui.RoleButton, "After").Focused {
		t.Fatalf("cross-window Shift+Tab did not leave the list once: open=%v tabs=%d", state.Peek().Open, tabs)
	}
	stale := child
	surface, child = open()
	stale.Key(0, ui.KeyEnter)
	if requests != 3 || !state.Peek().Open {
		t.Fatal("stale closed window reached the current selection model")
	}
	if !surface.outside() || closeReason != "outside-press" || state.Peek().Open {
		t.Fatal("accepted outside dismissal did not reconcile the controlled state")
	}
	parent.Frame()
	if state.Peek().Open || dismissals != 1 || host.IsPresent("produce") || !comboFlowAccess(t, parent, ui.RoleComboBox, "Produce").Focused {
		t.Fatal("accepted outside dismissal failed to close and restore focus")
	}
}

func TestSelectWithRechecksTriggerDisabledBeforeChildCommits(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := control.NewSelectState(control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}})
	blocked := ui.NewSignal(false)
	requests := 0
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()

		_, err := SelectWith(host, "fruit", state, SelectWithProps{}, func() SelectViewProps {
			return SelectViewProps{
				Root: control.SelectRootProps{
					Options:       []control.Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}},
					OnValueChange: func(control.SelectSelection, *control.SelectChange) { requests++ },
				},
				Trigger: control.SelectTriggerProps{Label: "Fruit", DisabledSource: blocked.Get},
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 280, 180)
	if err := parent.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("opening Fruit created %d surfaces", len(backend.surfaces))
	}
	child := ui.NewTester(backend.surfaces[0].view, 200, 180)
	child.Key(0, ui.KeyDown)
	if !comboFlowAccess(t, child, ui.RoleListItem, "Banana").Focused {
		t.Fatal("second child option did not receive focus")
	}
	blocked.Set(true)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if requests != 0 || state.Peek().Value.Value != "a" || state.Peek().Open || host.IsPresent("fruit") {
		t.Errorf("disabled trigger accepted a child selection or retained the surface: state=%+v requests=%d", state, requests)
	}
}

func TestSelectWithCanceledKeyboardDismissalKeepsChildFocus(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := control.NewSelectState(control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}})
	options := []control.Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}}
	cancel := true
	var reasons []string
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()

		_, err := SelectWith(host, "fruit", state, SelectWithProps{}, func() SelectViewProps {
			return SelectViewProps{
				Root: control.SelectRootProps{Options: options, OnOpenChange: func(open bool, e *control.SelectChange) {
					if !open {
						reasons = append(reasons, e.Reason)
						if cancel {
							e.Cancel()
						}
					}
				}},
				Trigger: control.SelectTriggerProps{Label: "Fruit"},
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 280, 180)
	if err := parent.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	if len(backend.surfaces) != 1 {
		t.Fatalf("opening Fruit created %d surfaces", len(backend.surfaces))
	}
	child := ui.NewTester(backend.surfaces[0].view, 200, 180)
	child.Key(0, ui.KeyDown)
	for i, key := range []ui.Key{ui.KeyEscape, ui.KeyTab} {
		child.Key(0, key)
		parent.Frame()
		if !state.Peek().Open || !host.IsOpen("fruit") || !comboFlowAccess(t, child, ui.RoleListItem, "Banana").Focused || len(reasons) != i+1 {
			t.Errorf("canceled %v changed the child focus or replayed dismissal: open=%t reasons=%v", key, state.Peek().Open, reasons)
		}
	}
	cancel = false
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if state.Peek().Open || host.IsPresent("fruit") || !parent.Focused("Fruit") || !slices.Equal(reasons, []string{"escape-key", "focus-out", "escape-key"}) {
		t.Fatalf("accepted Escape did not close and restore parent focus: open=%t reasons=%v", state.Peek().Open, reasons)
	}
}

func TestSelectWithTracksActiveOptionAcrossGroupChangesAndRemoval(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	var state *ui.Signal[control.SelectState] = testSignalValue(*new(control.SelectState))
	options := ui.NewSignalFunc([]control.Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Cherry"}, {Value: "Dates"}}, slices.Equal)
	calls := 0
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()
		_, err := SelectWith(host, "live-fruit", state, SelectWithProps{}, func() SelectViewProps {
			return SelectViewProps{
				Root:    control.SelectRootProps{OptionsSource: options.Get, OnValueChange: func(control.SelectSelection, *control.SelectChange) { calls++ }},
				Trigger: control.SelectTriggerProps{Label: "Fruit"},
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 340, 160)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if !state.Get().Open || len(backend.surfaces) != 1 {
		t.Fatal("select did not open an independent window")
	}
	child := ui.NewTester(backend.surfaces[0].view, 240, 200)
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyDown)
	if !comboFlowAccess(t, child, ui.RoleListItem, "Cherry").Focused {
		t.Fatal("setup did not focus the row to be removed")
	}
	rearranged := slices.Clone(options.Peek())
	rearranged[2].Group = "Stone fruit"
	options.Set(rearranged)
	parent.Frame()
	child.Frame()
	if !comboFlowAccess(t, child, ui.RoleListItem, "Cherry").Focused || !state.Get().Open || calls != 0 {
		t.Fatal("moving the row to another group lost its focus inside the child")
	}
	options.Set([]control.Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Dates"}})
	child.Key(0, ui.KeyEnter)
	if !comboFlowAccess(t, child, ui.RoleListItem, "Dates").Focused || !state.Get().Open || calls != 0 || len(backend.surfaces) != 1 {
		t.Fatal("the child did not skip stale selection and transfer focus to the neighbor")
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if state.Get().Value != (control.SelectSelection{Value: "Dates", Valid: true}) || state.Get().Open || calls != 1 || !parent.Focused("Fruit") {
		t.Fatalf("the replacement row did not commit and restore focus: %+v calls=%d", state.Get(), calls)
	}
	if reads, writes := child.Untracked(), child.OwnedWrites(); len(reads) != 0 || len(writes) != 0 {
		t.Fatalf("updating the open Select produced reactive diagnostics: reads %v, writes %v", reads, writes)
	}
}

func TestSelectWithLongSingleListAndOwnerReplacement(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	first, second := control.NewSelectState(control.SelectState{}), control.NewSelectState(control.SelectState{})
	owner := ui.NewSignal(first)
	options := make([]control.Option, 80)
	for i := range options {
		options[i] = control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)}
	}
	var changes int
	var triggerHandle ui.Element
	visible := ui.NewSignal(true)
	parent := ui.NewTesterWith(func() {
		ui.Show(visible.Get, func() {
			ui.DynamicOn(owner.Get, func(owner *ui.Signal[control.SelectState]) {
				trigger, err := SelectWith(host, "long", owner, SelectWithProps{Popup: PopoverProps{MaxHeight: 160}}, func() SelectViewProps {
					return SelectViewProps{
						Root:        control.SelectRootProps{Options: options},
						Trigger:     control.SelectTriggerProps{Label: "Long list"},
						Placeholder: "Pick a number",
					}
				})
				if err != nil {
					t.Fatal(err)
				}
				trigger.Ref(&triggerHandle)
				trigger.OnChange(func() {
					changes++
				})
			})
		})
	}, 310, 150, ui.TesterOptions{ReduceMotion: true})
	if node := comboFlowAccess(t, parent, ui.RoleComboBox, "Long list"); node.Value != "Pick a number" {
		t.Fatalf("unexpected accessible placeholder: %+v", node)
	}
	open := func() (*comboFlowSurface, *ui.Tester) {
		t.Helper()
		triggerHandle.Focus()
		parent.Frame()
		parent.Key(0, ui.KeyUp)
		if !host.IsOpen("long") {
			t.Fatal("Up did not open the popup")
		}
		surface := backend.surfaces[len(backend.surfaces)-1]
		return surface, ui.NewTester(surface.view, 200, 160)
	}
	_, child := open()
	last := comboFlowAccess(t, child, ui.RoleListItem, "Option 79")
	if !last.Focused || last.Offscreen || last.Bounds.Y < 0 || last.Bounds.Y+last.Bounds.H > 160 {
		t.Fatalf("keyboard opening did not reveal the last row: %+v", last)
	}
	child.ClickAt(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2})
	parent.Frame()
	if first.Peek().Value != (control.SelectSelection{Value: "79", Valid: true}) || host.IsPresent("long") || changes != 1 {
		t.Fatalf("last-row pointer input did not commit and close: value=%+v changes=%d", first.Peek().Value, changes)
	}
	stale, child := open()
	owner.Set(second)
	parent.Frame()
	if host.IsPresent("long") || stale.closes != 1 || first.Peek().Open {
		t.Fatal("the replaced owner retained its native popup")
	}
	surface, next := open()
	stale.closed()
	child.Key(0, ui.KeyEnter)
	if second.Peek().Value.Valid || !second.Peek().Open || !host.IsOpen("long") {
		t.Fatal("an obsolete window acted on the replacement")
	}
	next.Key(0, ui.KeyEscape)
	parent.Frame()
	parent.Frame()
	focused := comboFlowAccess(t, parent, ui.RoleComboBox, "Long list").Focused
	if second.Peek().Open || host.IsPresent("long") || changes != 1 || !focused {
		t.Fatalf("Escape did not restore focus without reporting a value change: open=%t present=%t changes=%d focused=%t", second.Peek().Open, host.IsPresent("long"), changes, focused)
	}
	surface, _ = open()
	visible.Set(false)
	parent.Frame()
	if host.IsPresent("long") || surface.closes != 1 || second.Peek().Open {
		t.Fatal("a removed anchor retained its native popup")
	}
	if writes := parent.OwnedWrites(); len(writes) != 0 {
		t.Errorf("replacing the select popup owner wrote signals during view construction: %v", writes)
	}
}
