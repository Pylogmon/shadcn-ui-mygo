package desktop

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo"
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

func (b *selectDragBackend) Open(spec Spec, view func(*ui.Context), closed func()) (Surface, error) {
	surface, err := b.alignedSelectBackend.Open(spec, view, closed)
	return &selectDragSurface{surface.(*alignedSelectSurface), b}, err
}

func (b *selectDragBackend) SelectPointerOrigin() (ui.Point, bool) {
	return ui.Point{X: b.parent.X, Y: b.parent.Y}, !b.loseOrigin
}

func (s *selectDragSurface) Focus() { s.backend.focuses++ }

func TestSelectWithMouseDragAcrossWindows(t *testing.T) {
	for _, release := range []string{"choice", "trigger", "disabled", "outside", "canceled", "multiple", "disabled after move", "origin unavailable", "reopen before parent frame"} {
		t.Run(release, func(t *testing.T) {
			backend := &selectDragBackend{alignedSelectBackend: alignedSelectBackend{parent: ui.Rect{X: -400, Y: 70}}}
			host := NewHostWithBackend(backend)
			state := control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}}
			multiple := release == "multiple"
			if multiple {
				state.Values = []string{"a"}
			}
			options := []control.Option{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}, {Value: "c", Label: "Gamma", Disabled: true}}
			var choices, changes []string
			var err error
			parent := ui.NewTester(func(c *ui.Context) {
				c.DisableAnimations()
				c.SetZoom(1.25)
				host.BeginFrame()
				defer host.EndFrame()
				ui.Box(c).Absolute().Left(60).Top(90).Children(func() {
					var anchor ui.Element
					anchor, err = SelectWith(c, host, "drag", &state, SelectWithProps{Popup: PopoverProps{Width: 200, Height: 150}}, func(*ui.Context) SelectViewProps {
						return SelectViewProps{Trigger: control.SelectTriggerProps{Label: "Select to drag"}, Root: control.SelectRootProps{
							Options: options, Multiple: multiple,
							OnValueChange:  func(_ control.SelectSelection, e *control.SelectChange) { choices = append(choices, e.Reason) },
							OnValuesChange: func(_ []string, e *control.SelectChange) { choices = append(choices, e.Reason) },
							OnOpenChange:   func(_ bool, e *control.SelectChange) { changes = append(changes, e.Reason) },
						}}
					})
					anchor.Width(150)
				})
			}, 420, 180)
			trigger, found := parent.AccessByRole(ui.RoleComboBox, "Select to drag")
			if !found {
				t.Fatal("missing parent trigger")
			}
			triggerX, triggerY := trigger.Bounds.X+10, trigger.Bounds.Y+trigger.Bounds.H/2
			x, y := triggerX, triggerY
			parent.Press(x, y)
			surface := backend.surface
			if !state.Open || surface == nil || !surface.spec.ShowInactive || backend.focuses != 0 || err != nil {
				t.Fatalf("mouse down did not show an inactive surface: open=%v surface=%v focus transfers=%d error=%v", state.Open, surface, backend.focuses, err)
			}
			child := ui.NewTester(surface.view, 200, 150)
			if release != "outside" && release != "canceled" && release != "trigger" {
				label := "Beta"
				if release == "disabled" {
					label = "Gamma"
				}
				row, found := child.AccessByRole(ui.RoleOption, label)
				if !found {
					t.Fatalf("missing %s in child", label)
				}
				x = surface.content.X - backend.parent.X + row.Bounds.X + 24
				y = surface.content.Y - backend.parent.Y + row.Bounds.Y + row.Bounds.H/2
				parent.Move(x, y)
				child.Frame()
				if len(choices) != 0 || backend.focuses != 0 {
					t.Fatalf("captured move committed or focused the child: choices=%v focus transfers=%d", choices, backend.focuses)
				}
				if release == "disabled after move" {
					options[1].Disabled = true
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
				parent.Release(x, y)
			}
			child.Frame()
			if release == "reopen before parent frame" {
				if state.Open || state.Value.Value != "b" {
					t.Fatalf("first drag did not choose Beta: %+v", state)
				}
				// The child has committed, but the parent has not rebuilt yet.
				parent.Press(triggerX, triggerY)
				parent.Release(triggerX, triggerY)
				if !state.Open || backend.surface != surface || backend.focuses != 1 || !slices.Equal(changes, []string{"trigger-press", "item-press", "trigger-press"}) {
					t.Fatalf("fresh press used the parent's stale open state: state=%+v same window=%v focus transfers=%d changes=%v", state, backend.surface == surface, backend.focuses, changes)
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
				if !slices.Equal(state.Values, []string{"a", "b"}) {
					t.Fatalf("multi-select release values = %v", state.Values)
				}
			case "outside", "canceled":
				wantChanges = append(wantChanges, "cancel-open")
			}
			if state.Open != wantOpen || state.Value.Value != wantValue || backend.focuses != wantFocus || backend.surface != surface || !slices.Equal(choices, wantChoices) || !slices.Equal(changes, wantChanges) {
				t.Fatalf("release outcome state=%+v focus transfers=%d same window=%v choices=%v changes=%v", state, backend.focuses, backend.surface == surface, choices, changes)
			}
		})
	}
}

func TestSelectWithRichMultiSelectAcrossWindows(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := &control.SelectState{}
	options := []control.Option{{Value: "", Label: "Peach", Group: "Fruit", Description: "Stone fruit"}, {Value: "apple", Label: "Apple", Group: "Fruit"},
		{Separator: true}, {Value: "beans", Label: "Beans", Group: "Vegetables", Disabled: true}, {Value: "carrot", Label: "Carrot", Group: "Vegetables"}}
	var after ui.Handle
	var requests, changed, dismissals, tabs int
	var tabBackward, rejectValue, rejectClose bool
	var closeReason string
	var popupErr error
	view := func(*ui.Context) SelectViewProps {
		return SelectViewProps{
			Root: control.SelectRootProps{Multiple: true, Options: options,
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
			ItemContent: func(c *ui.Context, option control.Option) {
				ui.Column(c).Children(func() {
					ui.Text(c, option.Label)
					ui.Text(c, "Details for "+option.Label)
				})
			},
			ValueContent: func(c *ui.Context, values control.SelectValueView) {
				if len(values.Values) > 0 {
					ui.Text(c, "Your produce")
				}
			},
		}
	}
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		host.BeginFrame()
		defer host.EndFrame()
		ui.Column(c).Direction(ui.RightToLeft).Children(func() {
			var anchor ui.Element
			anchor, popupErr = SelectWith(c, host, "produce", state, SelectWithProps{
				Popup: PopoverProps{Width: 200, MaxHeight: 180, OnDismiss: func() { dismissals++ }},
				OnTab: func(backward bool) { tabs++; tabBackward = backward; after.Focus(c) },
			}, view)
			if anchor.Changed() {
				changed++
			}
			ui.Button(c, "After").Bind(&after)
		})
	}, 260, 120)
	open := func() (*comboFlowSurface, *ui.Tester) {
		t.Helper()
		if err := parent.Click("Produce"); err != nil {
			t.Fatal(err)
		}
		if popupErr != nil || !state.Open || !host.IsOpen("produce") {
			t.Fatalf("popup did not open: state=%v err=%v", state.Open, popupErr)
		}
		surface := backend.surfaces[len(backend.surfaces)-1]
		child := ui.NewTester(surface.view, 200, 180)
		return surface, child
	}
	surface, child := open()
	if surface.spec.Placement != mygo.PlacementBottomEnd || !surface.spec.FitContent || !surface.spec.Focusable {
		t.Fatalf("unexpected RTL popup geometry: %+v", surface.spec)
	}
	if _, ok := parent.AccessByRole(ui.RoleListBox, "Produce"); ok {
		t.Fatal("the independent listbox leaked into the parent")
	}
	if node := comboFlowAccess(t, child, ui.RoleListBox, "Produce"); !node.Multiselectable {
		t.Fatalf("listbox lost its multiple-selection semantics: %+v", node)
	}
	peach := comboFlowAccess(t, child, ui.RoleOption, "Peach")
	if !peach.Focused || peach.Bounds.H <= 32 || !comboFlowAccess(t, child, ui.RoleOption, "Beans").Disabled {
		t.Fatal("opening focus, rich row height or disabled option was lost")
	}
	if peach.Description != "Stone fruit" || !child.HasText("Details for Peach") {
		t.Fatal("rich row lost its native description or visible content")
	}
	if _, exposed := child.AccessByRole(ui.RoleText, "Details for Peach"); exposed {
		t.Fatal("the rich visual text was exposed as a separate accessible row child")
	}
	apple := comboFlowAccess(t, child, ui.RoleOption, "Apple").Bounds
	child.Move(apple.X+apple.W/2, apple.Y+apple.H/2)
	if !comboFlowAccess(t, child, ui.RoleOption, "Apple").Focused || len(state.Values) != 0 {
		t.Fatal("moving over a child row did not focus it without selecting")
	}
	child.Key(0, ui.KeyHome)
	child.Key(0, ui.KeySpace)
	parent.Frame()
	if !slices.Equal(state.Values, []string{""}) || requests != 1 || changed != 1 || !state.Open || !comboFlowAccess(t, child, ui.RoleOption, "Peach").Selected {
		t.Fatalf("selecting the empty identity did not toggle exactly once: values=%q requests=%d changes=%d", state.Values, requests, changed)
	}
	if node := comboFlowAccess(t, parent, ui.RoleComboBox, "Produce"); node.Value != "Peach" || !node.Expanded {
		t.Fatalf("parent trigger missed the child selection: %+v", node)
	}
	rejectValue = true
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if requests != 2 || changed != 1 || len(state.Values) != 1 {
		t.Fatal("a canceled child selection reached the model")
	}
	rejectValue = false
	child.Type("car")
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if !slices.Equal(state.Values, []string{"", "carrot"}) || requests != 3 || changed != 2 || len(backend.surfaces) != 1 {
		t.Fatalf("typeahead failed to select a second option on the same surface: %q", state.Values)
	}
	options[1].Label = "Green apple"
	parent.Frame()
	child.Frame()
	comboFlowAccess(t, child, ui.RoleOption, "Green apple")
	rejectClose = true
	if surface.outside() {
		t.Fatal("outside dismissal bypassed the current cancelable handler")
	}
	parent.Frame()
	if !state.Open || dismissals != 0 || closeReason != "outside-press" {
		t.Fatal("canceled native dismissal closed the list")
	}
	rejectClose = false
	child.Key(ui.Shift, ui.KeyTab)
	parent.Frame()
	if state.Open || host.IsPresent("produce") || tabs != 1 || !tabBackward || !comboFlowAccess(t, parent, ui.RoleButton, "After").Focused {
		t.Fatalf("cross-window Shift+Tab did not leave the list once: open=%v tabs=%d", state.Open, tabs)
	}
	stale := child
	surface, child = open()
	stale.Key(0, ui.KeyEnter)
	if requests != 3 || !state.Open {
		t.Fatal("stale closed window reached the current selection model")
	}
	if surface.outside() {
		t.Fatal("outside dismissal skipped controlled reconciliation")
	}
	parent.Frame()
	if state.Open || dismissals != 1 || host.IsPresent("produce") || !comboFlowAccess(t, parent, ui.RoleComboBox, "Produce").Focused {
		t.Fatal("accepted outside dismissal failed to close and restore focus")
	}
}

func TestSelectWithRechecksTriggerDisabledBeforeChildCommits(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := &control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}}
	blocked := false
	requests := 0
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		host.BeginFrame()
		defer host.EndFrame()
		_, err := SelectWith(c, host, "fruit", state, SelectWithProps{}, func(*ui.Context) SelectViewProps {
			return SelectViewProps{
				Root: control.SelectRootProps{
					Options:       []control.Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}},
					OnValueChange: func(control.SelectSelection, *control.SelectChange) { requests++ },
				},
				Trigger: control.SelectTriggerProps{Label: "Fruit", Disabled: blocked},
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
	if !comboFlowAccess(t, child, ui.RoleOption, "Banana").Focused {
		t.Fatal("second child option did not receive focus")
	}
	blocked = true
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if requests != 0 || state.Value.Value != "a" || state.Open || host.IsPresent("fruit") {
		t.Errorf("disabled trigger accepted a child selection or retained the surface: state=%+v requests=%d", state, requests)
	}
}

func TestSelectWithCanceledKeyboardDismissalKeepsChildFocus(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	state := &control.SelectState{Value: control.SelectSelection{Value: "a", Valid: true}}
	options := []control.Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}}
	cancel := true
	var reasons []string
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		host.BeginFrame()
		defer host.EndFrame()
		_, err := SelectWith(c, host, "fruit", state, SelectWithProps{}, func(*ui.Context) SelectViewProps {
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
		if !state.Open || !host.IsOpen("fruit") || !comboFlowAccess(t, child, ui.RoleOption, "Banana").Focused || len(reasons) != i+1 {
			t.Errorf("canceled %v changed the child focus or replayed dismissal: open=%t reasons=%v", key, state.Open, reasons)
		}
	}
	cancel = false
	child.Key(0, ui.KeyEscape)
	parent.Frame()
	if state.Open || host.IsPresent("fruit") || !parent.Focused("Fruit") || !slices.Equal(reasons, []string{"escape-key", "focus-out", "escape-key"}) {
		t.Fatalf("accepted Escape did not close and restore parent focus: open=%t reasons=%v", state.Open, reasons)
	}
}

func TestSelectWithTracksActiveOptionAcrossGroupChangesAndRemoval(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	var state control.SelectState
	options := []control.Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Cherry"}, {Value: "Dates"}}
	calls := 0
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		_, err := SelectWith(c, host, "live-fruit", &state, SelectWithProps{}, func(*ui.Context) SelectViewProps {
			return SelectViewProps{
				Root:    control.SelectRootProps{Options: options, OnValueChange: func(control.SelectSelection, *control.SelectChange) { calls++ }},
				Trigger: control.SelectTriggerProps{Label: "Fruit"},
			}
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 340, 160)
	parent.Key(0, ui.KeyTab)
	parent.Key(0, ui.KeyDown)
	if !state.Open || len(backend.surfaces) != 1 {
		t.Fatal("select did not open an independent window")
	}
	child := ui.NewTester(backend.surfaces[0].view, 240, 200)
	child.Key(0, ui.KeyDown)
	child.Key(0, ui.KeyDown)
	if !comboFlowAccess(t, child, ui.RoleOption, "Cherry").Focused {
		t.Fatal("setup did not focus the row to be removed")
	}
	options[2].Group = "Stone fruit"
	parent.Frame()
	child.Frame()
	if !comboFlowAccess(t, child, ui.RoleOption, "Cherry").Focused || !state.Open || calls != 0 {
		t.Fatal("moving the row to another group lost its focus inside the child")
	}
	options = []control.Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Dates"}}
	child.Key(0, ui.KeyEnter)
	if !comboFlowAccess(t, child, ui.RoleOption, "Dates").Focused || !state.Open || calls != 0 || len(backend.surfaces) != 1 {
		t.Fatal("the child did not skip stale selection and transfer focus to the neighbor")
	}
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if state.Value != (control.SelectSelection{Value: "Dates", Valid: true}) || state.Open || calls != 1 || !parent.Focused("Fruit") {
		t.Fatalf("the replacement row did not commit and restore focus: %+v calls=%d", state, calls)
	}
}

func TestSelectWithLongSingleListAndOwnerReplacement(t *testing.T) {
	backend := &comboFlowBackend{}
	host := NewHostWithBackend(backend)
	first, second := &control.SelectState{}, &control.SelectState{}
	owner := first
	options := make([]control.Option, 80)
	for i := range options {
		options[i] = control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Option %02d", i)}
	}
	var changes int
	var triggerHandle ui.Handle
	visible := true
	parent := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		if !visible {
			return
		}
		trigger, err := SelectWith(c, host, "long", owner, SelectWithProps{Popup: PopoverProps{MaxHeight: 160}}, func(*ui.Context) SelectViewProps {
			return SelectViewProps{
				Root:        control.SelectRootProps{Options: options},
				Trigger:     control.SelectTriggerProps{Label: "Long list"},
				Placeholder: "Pick a number",
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		trigger.Bind(&triggerHandle)
		if trigger.Changed() {
			changes++
		}
	}, 310, 150)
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
	last := comboFlowAccess(t, child, ui.RoleOption, "Option 79")
	if !last.Focused || last.Offscreen || last.Bounds.Y < 0 || last.Bounds.Y+last.Bounds.H > 160 {
		t.Fatalf("keyboard opening did not reveal the last row: %+v", last)
	}
	child.ClickAt(last.Bounds.X+last.Bounds.W/2, last.Bounds.Y+last.Bounds.H/2)
	parent.Frame()
	if first.Value != (control.SelectSelection{Value: "79", Valid: true}) || host.IsPresent("long") || changes != 1 {
		t.Fatalf("last-row pointer input did not commit and close: value=%+v changes=%d", first.Value, changes)
	}
	stale, child := open()
	owner = second
	parent.Frame()
	if host.IsPresent("long") || stale.closes != 1 || first.Open {
		t.Fatal("the replaced owner retained its native popup")
	}
	surface, next := open()
	stale.closed()
	child.Key(0, ui.KeyEnter)
	if second.Value.Valid || !second.Open || !host.IsOpen("long") {
		t.Fatal("an obsolete window acted on the replacement")
	}
	next.Key(0, ui.KeyEscape)
	parent.Frame()
	if second.Open || host.IsPresent("long") || changes != 1 || !comboFlowAccess(t, parent, ui.RoleComboBox, "Long list").Focused {
		t.Fatal("Escape did not restore focus without reporting a value change")
	}
	surface, _ = open()
	visible = false
	parent.Frame()
	if host.IsPresent("long") || surface.closes != 1 || second.Open {
		t.Fatal("a removed anchor retained its native popup")
	}
}
