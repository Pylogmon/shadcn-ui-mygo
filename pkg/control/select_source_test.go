package control

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func selectSourceOptions(n int) []Option {
	options := make([]Option, n)
	for i := range options {
		options[i] = Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)}
	}
	return options
}
func selectSourceOpen(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleComboBox, label)
	if !ok {
		t.Fatalf("missing no-editor trigger: %v", r.AccessAll())
	}
	r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + n.Bounds.H/2})
	r.Frame()
}
func selectSourceOption(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleListItem, label)
	if !ok {
		t.Fatalf("missing %q: %v", label, r.AccessAll())
	}
	return n
}

func TestSelectSourceMousePressAndDrag(t *testing.T) {
	for _, name := range []string{"drag", "quick release", "short move", "hold selected", "outside", "disabled item", "disabled trigger", "cancel", "escape", "touch", "veto open", "multiple"} {
		t.Run(name, func(t *testing.T) {
			state := testSignalValue(SelectState{Value: SelectSelection{"0", true}})
			if name == "multiple" {
				state.Update(func(next SelectState) SelectState { next.Values = []string{"0"}; return next })
			}
			options := selectSourceOptions(4)
			options[2].Disabled = true
			triggerDisabled := ui.NewSignal(false)
			var chosen, opened []string
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Box().Style(style.Position(style.Absolute), style.Left(140), style.Top(160)).Children(func() {
					SelectWith(state, SelectWithProps{
						Root: SelectRootProps{Options: options, Multiple: name == "multiple", OnValueChange: func(_ SelectSelection, e *SelectChange) {
							chosen = append(chosen, e.Reason)
						}, OnValuesChange: func(_ []string, e *SelectChange) {
							chosen = append(chosen, e.Reason)
						}, OnOpenChange: func(open bool, e *SelectChange) {
							opened = append(opened, e.Reason)
							if open && name == "veto open" {
								e.Cancel()
							}
						}},
						Trigger: SelectTriggerProps{Label: "Drag to choose", DisabledSource: triggerDisabled.Get},
					}).Style(style.Width(180))
				})
			}, 480, 380)
			trigger, ok := r.AccessByRole(ui.RoleComboBox, "Drag to choose")
			if !ok {
				t.Fatal("missing select trigger")
			}
			x, y := trigger.Bounds.X+24, trigger.Bounds.Y+trigger.Bounds.H/2
			if name == "short move" {
				y = trigger.Bounds.Y + trigger.Bounds.H - 4
			}
			if name == "touch" {
				r.UsePointer(ui.PointerTouch, .5)
				r.Press(ui.Point{X: x, Y: y}, 0)
				if state.Get().Open {
					t.Fatal("touch opened before release")
				}
				r.Release(ui.Point{X: x, Y: y})
				if !state.Get().Open || len(chosen) != 0 {
					t.Fatalf("touch release: state %+v, chosen %v", state.Get(), chosen)
				}
				return
			}
			r.Press(ui.Point{X: x, Y: y}, 0)
			if name == "veto open" {
				r.Release(ui.Point{X: x, Y: y})
				if state.Get().Open || !slices.Equal(opened, []string{"trigger-press"}) || len(chosen) != 0 {
					t.Fatalf("vetoed opener was retried on release: state %+v, open events %v, chosen %v", state.Get(), opened, chosen)
				}
				return
			}
			if !state.Get().Open || !slices.Equal(opened, []string{"trigger-press"}) {
				t.Fatalf("primary down did not open once: state %+v, open events %v", state.Get(), opened)
			}
			releaseOn := func(label string) {
				row := selectSourceOption(t, r, label)
				rx, ry := row.Bounds.X+24, row.Bounds.Y+row.Bounds.H/2
				r.MoveTo(ui.Point{X: rx, Y: ry})
				r.Release(ui.Point{X: rx, Y: ry})
			}
			var wantChosen []string
			wantOpen, wantValue := true, "0"
			wantOpened := []string{"trigger-press"}
			switch name {
			case "drag":
				releaseOn("Item 01")
				wantOpen, wantValue = false, "1"
				wantChosen, wantOpened = []string{"item-press"}, append(wantOpened, "item-press")
			case "quick release":
				r.Release(ui.Point{X: x, Y: y})
			case "short move":
				if row := selectSourceOption(t, r, "Item 01"); !row.Bounds.Contains(ui.Point{X: x, Y: y + 6}) {
					t.Fatalf("short move did not land on the unselected row: point (%v,%v), row %+v", x, y+6, row.Bounds)
				}
				r.MoveTo(ui.Point{X: x, Y: y + 6})
				r.Release(ui.Point{X: x, Y: y + 6})
			case "hold selected":
				r.Advance(410 * time.Millisecond)
				r.Release(ui.Point{X: x, Y: y})
				wantOpen = false
				wantChosen, wantOpened = []string{"item-press"}, append(wantOpened, "item-press")
			case "outside":
				r.Release(ui.Point{X: 440, Y: 350})
				wantOpen, wantOpened = false, append(wantOpened, "cancel-open")
			case "disabled item":
				releaseOn("Item 02")
			case "disabled trigger":
				row := selectSourceOption(t, r, "Item 01").Bounds
				x, y := row.X+24, row.Y+row.H/2
				r.MoveTo(ui.Point{X: x, Y: y})
				triggerDisabled.Set(true)
				r.Release(ui.Point{X: x, Y: y})
			case "cancel":
				r.CancelPress()
				wantOpen, wantOpened = false, append(wantOpened, "cancel-open")
			case "escape":
				r.Key(0, ui.KeyEscape)
				r.Release(ui.Point{X: x, Y: y})
				wantOpen, wantOpened = false, append(wantOpened, "escape-key")
			case "multiple":
				releaseOn("Item 01")
				wantChosen = []string{"item-press"}
				if !slices.Equal(state.Get().Values, []string{"0", "1"}) {
					t.Fatalf("drag did not add exactly one item: %v", state.Get().Values)
				}
			}
			if state.Get().Open != wantOpen || !state.Get().Value.Valid || state.Get().Value.Value != wantValue || !slices.Equal(chosen, wantChosen) || !slices.Equal(opened, wantOpened) {
				t.Fatalf("state %+v, choices %v, open events %v, want open=%v value=%q choices=%v open events=%v", state.Get(), chosen, opened, wantOpen, wantValue, wantChosen, wantOpened)
			}
		})
	}
}

func TestSelectSourceCapturedMouseScrollsOnArrow(t *testing.T) {
	for _, releaseOnArrow := range []bool{true, false} {
		t.Run(fmt.Sprintf("releaseOnArrow=%t", releaseOnArrow), func(t *testing.T) {
			state := testSignalValue(SelectState{Value: SelectSelection{"0", true}})
			options := selectSourceOptions(32)
			var runtime *SelectScope
			r := ui.NewTester(func() {
				theme.Apply()
				ui.Box().Style(style.Position(style.Absolute), style.Left(140), style.Top(150)).Children(func() {
					SelectRoot(state, SelectRootProps{Options: options}, func(s *SelectScope) {
						runtime = s
						s.Trigger(SelectTriggerProps{Label: "Scroll to choose"}, nil).Style(style.Width(180))
						s.Content(SelectContentProps{MaxHeight: 160}, func() { s.optionList("Scroll options", nil) })
					})
				})
			}, 480, 380)
			trigger, ok := r.AccessByRole(ui.RoleComboBox, "Scroll to choose")
			if !ok {
				t.Fatal("missing select trigger")
			}
			r.Press(ui.Point{X: trigger.Bounds.X + 20, Y: trigger.Bounds.Y + trigger.Bounds.H/2}, 0)
			panel := runtime.panel.LayoutBounds()
			x, y := panel.X+panel.W/2, panel.Y+panel.H-8
			r.MoveTo(ui.Point{X: x, Y: y})
			r.Advance(190 * time.Millisecond)
			if runtime.scroll.Y() < 60 || state.Get().Value.Value != "0" || !state.Get().Open {
				t.Fatalf("captured drag did not scroll without choosing: scroll %.1f, state %+v", runtime.scroll.Y(), state.Get())
			}
			if releaseOnArrow {
				r.Release(ui.Point{X: x, Y: y})
				if !state.Get().Open || state.Get().Value.Value != "0" {
					t.Fatalf("arrow release hit a covered row: %+v", state.Get())
				}
				return
			}
			panel = runtime.panel.LayoutBounds()
			for value, row := range runtime.rows {
				box := row.element.LayoutBounds()
				if box.Y >= panel.Y+24 && box.Y+box.H <= panel.Y+panel.H-24 {
					rx, ry := box.X+20, box.Y+box.H/2
					r.MoveTo(ui.Point{X: rx, Y: ry})
					r.Release(ui.Point{X: rx, Y: ry})
					if state.Get().Open || state.Get().Value.Value != value {
						t.Fatalf("release after scrolling did not choose %s: %+v", value, state.Get())
					}
					return
				}
			}
			t.Fatal("no row remained fully visible between the arrows")
		})
	}
}

func TestSelectSourceNoEditorMultipleAndIndependentSlots(t *testing.T) {
	state := testSignalValue(SelectState{})
	changes := 0
	closeOnChange := false
	var submitted []string
	var derivedValues []string
	shown := ui.NewSignal(true)
	var scope *SelectScope
	r := tester(func() {
		ui.Show(shown.Get, func() {
			SelectRoot(state, SelectRootProps{Options: selectSourceOptions(3), Multiple: true, OnValuesChange: func(_ []string, _ *SelectChange) {
				changes++
				if closeOnChange {
					state.Update(func(next SelectState) SelectState { next.Open = false; return next })
				}
			}}, func(b *SelectScope) {
				scope = b
				ui.Row().Children(func() {
					b.Trigger(SelectTriggerProps{Label: "Fruit"}, func() {
						b.Value(SelectValueProps{Placeholder: "Choose fruits"}, func(v SelectValueView) { ui.Textf("%d selected", len(v.Values)) })
					}).Style(style.Width(200))
					Button("Submit", ButtonProps{}).OnClick(func() {
						state.Update(func(next SelectState) SelectState { next.Values = []string{"2"}; return next })
						submitted = b.FormValues()
					})
				})
				b.Content(SelectContentProps{}, func() {
					b.List(SelectListProps{Label: "Fruits"}, func() { b.Group("Fresh", func() { b.Collection(nil) }) })
					b.ScrollUpButton()
					b.ScrollDownButton()
				})
			})
		})
		// The local select owns its binding while mounted. Its native change
		// callback publishes the updated selection.

		derived := testSignalValue(slices.Clone(derivedValues))
		MultiSelect(derived, SelectProps{Label: "Derived selection", Options: selectSourceOptions(3)}).OnChange(func() {
			derivedValues = slices.Clone(derived.Get())
		})
	})
	selectSourceOpen(t, r, "Fruit")
	if n, _ := r.AccessByRole(ui.RoleComboBox, "Fruit"); n.HasPopup != ui.PopupListBox || !n.Expanded {
		t.Fatalf("trigger semantics %+v", n)
	}
	for _, n := range r.AccessAll() {
		if n.Role == ui.RoleTextField || n.Role == ui.RoleDialog || n.AutoComplete == ui.AutoCompleteList {
			t.Fatalf("no-editor Select introduced editor/dialog: %+v", n)
		}
	}
	list, ok := r.AccessByRole(ui.RoleList, "Fruits")
	if !ok || !list.Multiselectable {
		t.Fatalf("missing multiple listbox %+v", list)
	}
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeySpace)
	r.Frame()
	if !state.Get().Open || !slices.Equal(state.Get().Values, []string{"0", "1"}) || changes != 2 {
		t.Fatalf("multi selection %+v calls%d", state.Get(), changes)
	}
	if !selectSourceOption(t, r, "Item 00").Selected || !selectSourceOption(t, r, "Item 01").Selected {
		t.Fatal("actual selected options not exposed")
	}
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(state.Get().Values, []string{"1"}) || changes != 3 {
		t.Fatalf("toggle %+v calls%d", state.Get(), changes)
	}
	closeOnChange = true
	item := selectSourceOption(t, r, "Item 02")
	r.ClickAt(ui.Point{X: item.Bounds.X + 8, Y: item.Bounds.Y + item.Bounds.H/2})
	r.Frame()
	if state.Get().Open {
		t.Fatal("application-controlled close from selection callback did not apply")
	}
	if err := r.Click("Submit"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if !slices.Equal(submitted, []string{"2"}) {
		t.Fatalf("form read did not observe same-build application binding: %v", submitted)
	}
	selectSourceOpen(t, r, "Derived selection")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(derivedValues, []string{"0"}) {
		t.Fatalf("temporary multiple binding lost first native choice: %v", derivedValues)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	trigger, _ := r.AccessByRole(ui.RoleComboBox, "Derived selection")
	if !slices.Equal(derivedValues, []string{"0", "1"}) || !trigger.Expanded {
		t.Fatalf("temporary multiple binding lost open/values: %v expanded%v", derivedValues, trigger.Expanded)
	}
	r.Key(0, ui.KeyEscape)
	shown.Set(false)
	r.Frame()
	defer func() {
		if recover() == nil {
			t.Fatal("expired scope accepted form access")
		}
	}()
	scope.FormValues()
}

func TestSelectRichVisualsKeepNativeInputAndAccessibility(t *testing.T) {
	state := testSignalValue(SelectState{})
	var valueBox, itemBox ui.Rect
	var activation, requests int
	r := tester(func() {
		SelectWith(state, SelectWithProps{
			Root: SelectRootProps{Options: []Option{{Value: "a", Label: "Apple", Description: "Picked today"}},
				OnValueChange: func(SelectSelection, *SelectChange) { requests++ }},
			Trigger: SelectTriggerProps{Label: "Fruit"},
			ValueContent: func(_ SelectValueView) {
				ui.Button("Value decoration").OnClick(func() { activation++ }).Draw(func(_ *ui.Painter, rect ui.Rect) { valueBox = rect })
			},
			ItemContent: func(_ Option) {
				ui.Button("Option decoration").OnClick(func() { activation++ }).Draw(func(_ *ui.Painter, rect ui.Rect) { itemBox = rect })
			},
		}).Style(style.Width(240))
		ui.Button("Next control")
	})
	r.Key(0, ui.KeyTab)
	if !r.Focused("Fruit") {
		t.Fatal("the native trigger did not receive focus")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Next control") {
		t.Error("the custom value added a Tab stop")
	}
	r.ClickAt(ui.Point{X: valueBox.X + valueBox.W/2, Y: valueBox.Y + valueBox.H/2})
	if !state.Get().Open {
		t.Errorf("the custom value intercepted the opening click: decoration activations=%d", activation)
		r.Key(ui.Shift, ui.KeyTab)
		r.Key(0, ui.KeyDown)
	}
	row := selectSourceOption(t, r, "Apple")
	if row.Description != "Picked today" {
		t.Errorf("native option description = %q", row.Description)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Option decoration"); ok {
		t.Error("the option decoration exposed a nested button to assistive technology")
	}
	r.ClickAt(ui.Point{X: itemBox.X + itemBox.W/2, Y: itemBox.Y + itemBox.H/2})
	if state.Get().Open || state.Get().Value != (SelectSelection{"a", true}) || requests != 1 || activation != 0 {
		t.Errorf("clicking the decoration did not select the option exactly once: state=%+v requests=%d decoration activations=%d", state.Get(), requests, activation)
	}
}

func TestSelectValueKeepsItsImplicitTriggerName(t *testing.T) {
	state := testSignalValue(SelectState{})
	r := tester(func() {
		SelectWith(state, SelectWithProps{Placeholder: "Choose a fruit",
			Root: SelectRootProps{Options: []Option{{Value: "a", Label: "Apple"}}},
		})
	})
	if node, ok := r.AccessByRole(ui.RoleComboBox, "Choose a fruit"); !ok || node.Value != "Choose a fruit" {
		t.Fatalf("the placeholder did not name and describe the value of the unlabeled trigger: %+v", node)
	}
	state.Update(func(next SelectState) SelectState { next.Value = SelectSelection{"a", true}; return next })
	r.Frame()
	if node, ok := r.AccessByRole(ui.RoleComboBox, "Apple"); !ok || node.Value != "Apple" {
		t.Fatalf("the selected value did not name the unlabeled trigger: %+v", node)
	}
}

func TestSelectFocusOutsideUpdatesTriggerAndListTogether(t *testing.T) {
	for _, layout := range []string{"side placed", "item aligned", "separate anchor"} {
		t.Run(layout, func(t *testing.T) {
			itemAligned := layout == "item aligned"
			var state *ui.Signal[SelectState] = testSignalValue(*new(SelectState))
			var reasons []string
			var anchor ui.Element
			var next ui.Element
			r := tester(func() {
				c := ui.Current()
				c.DisableAnimations()
				next = ui.Button("Next field")
				content := SelectContentProps{AlignItemWithTrigger: &itemAligned}
				if layout == "separate anchor" {
					ui.Box().Style(style.Height(2)).Ref(&anchor)
					content.Anchor = &anchor
				}
				Field(FieldProps{Label: "Fruit", Description: "Choose a fruit in season", Error: "A fruit is required"}, func() ui.Element {
					var trigger ui.Element
					SelectRoot(state, SelectRootProps{
						Options: []Option{{Value: "a", Label: "Apple"}},
						OnOpenChange: func(open bool, e *SelectChange) {
							if !open {
								reasons = append(reasons, e.Reason)
							}
						},
					}, func(b *SelectScope) {
						trigger = b.Trigger(SelectTriggerProps{}, func() {
							b.Value(SelectValueProps{Placeholder: "Choose"}, nil)
						})
						b.Content(content, func() {
							b.List(SelectListProps{Label: "Available fruit"}, func() { b.Collection(nil) })
						})
					})
					return trigger
				})
			})
			selectSourceOpen(t, r, "Fruit")
			if itemAligned && !r.Focused("Apple") || !itemAligned && !r.Focused("Fruit") {
				t.Fatal("opening did not leave focus on the expected control")
			}
			trigger, _ := r.AccessByRole(ui.RoleComboBox, "Fruit")
			if !trigger.Expanded || !trigger.Invalid || trigger.Value != "Choose" || trigger.HasPopup != ui.PopupListBox ||
				!slices.Equal(trigger.Controls, []string{"Available fruit"}) ||
				!slices.Contains(trigger.DescribedBy, "Choose a fruit in season") ||
				!slices.Equal(trigger.ErrorMessage, []string{"A fruit is required"}) {
				t.Fatalf("the open trigger lost its list or Field relationships: %+v", trigger)
			}
			next.Focus()
			r.Frame()
			trigger, _ = r.AccessByRole(ui.RoleComboBox, "Fruit")
			_, listVisible := r.AccessByRole(ui.RoleList, "Available fruit")
			if state.Get().Open || trigger.Expanded || len(trigger.Controls) != 0 || listVisible || !r.Focused("Next field") || !slices.Equal(reasons, []string{"focus-out"}) {
				t.Errorf("focus moved out without a matching closed trigger/list: open=%t expanded=%t controls=%v list visible=%t reasons=%v", state.Get().Open, trigger.Expanded, trigger.Controls, listVisible, reasons)
			}
		})
	}
}

func TestSelectSourceMenuProfilePreservesMeasuredItem(t *testing.T) {
	state := testSignalValue(SelectState{})
	var runtime *SelectScope
	r := ui.NewTester(func() {
		theme.Apply()
		theme.MenuScope(theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInvertedTranslucent, InvertedTokens: theme.Preset("blue", true)}).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(20)).Children(func() {
			ui.Box().Style(style.Height(36))
			SelectRoot(state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
				runtime = b
				b.Trigger(SelectTriggerProps{Label: "Profile"}, nil)
				b.Content(SelectContentProps{}, func() {
					b.List(SelectListProps{}, func() {
						b.Group("", func() {
							b.Item("go", SelectItemProps{}, func() { ui.Box().Style(style.Width(16), style.Height(16), style.Background(style.RGB(255, 0, 0))) })
						})
					})
				})
			})
		})
	}, 400, 320)
	selectSourceOpen(t, r, "Profile")
	if area := menuRedArea(r.Image()); area < 250 {
		t.Fatalf("measured item clipped: area%d panel%+v", area, runtime.panel.LayoutBounds())
	}
}

func TestSelectSourceLegacyProfileAfterCombobox(t *testing.T) {
	value, query, selected := ui.NewSignal(ComboboxValue{}), ui.NewSignal(""), ui.NewSignal("")
	var box ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		theme.MenuScope(theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInvertedTranslucent, InvertedTokens: theme.Preset("blue", true)}).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(20)).Children(func() {
			ComboboxWith(value, query, ComboboxWithProps{Label: "Combo", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}}})
			Select(selected, SelectProps{Label: "Legacy", Options: []Option{{Value: "go", Label: "Go"}}, ItemContent: func(_ Option) {
				ui.Box().Style(style.Width(16), style.Height(16), style.Background(style.RGB(255, 0, 0))).Draw(func(_ *ui.Painter, b ui.Rect) { box = b })
			}})
		})
	}, 400, 320)
	if err := r.Click("Combo"); err != nil {
		t.Fatal(err)
	}
	r.Type("Go")
	r.Key(0, ui.KeyEnter)
	if err := r.Click("Legacy"); err != nil {
		t.Fatal(err)
	}
	if area := menuRedArea(r.Image()); area < 250 {
		option, _ := r.AccessByRole(ui.RoleListItem, "Go")
		list, _ := r.AccessByRole(ui.RoleList, "")
		trigger, _ := r.AccessByRole(ui.RoleComboBox, "Legacy")
		t.Fatalf("legacy clipped area%d box%+v option%+v list%+v trigger%+v", area, box, option.Bounds, list.Bounds, trigger.Bounds)
	}
}

func TestSelectSourceLargeListRevealAndHoverArrows(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"80", true}})
	falseValue := false
	var scroll ui.ScrollState = *ui.NewScrollState()
	var runtime *SelectScope
	r := tester(func() {
		SelectRoot(state, SelectRootProps{Options: selectSourceOptions(100)}, func(b *SelectScope) {
			runtime = b
			b.Trigger(SelectTriggerProps{Label: "Large"}, nil).Style(style.Width(180))
			b.Content(SelectContentProps{AlignItemWithTrigger: &falseValue, MaxHeight: 180}, func() {
				b.List(SelectListProps{Scroll: &scroll}, func() { b.Group("", func() { b.Collection(nil) }) })
				b.ScrollUpButton()
				b.ScrollDownButton()
			})
		})
	})
	selectSourceOpen(t, r, "Large")
	r.Advance(120 * time.Millisecond)
	r.Frame()
	n := selectSourceOption(t, r, "Item 80")
	list, _ := r.AccessByRole(ui.RoleList, "")
	if scroll.Y() <= 0 || n.Bounds.Y < list.Bounds.Y || n.Bounds.Y+n.Bounds.H > list.Bounds.Y+list.Bounds.H {
		t.Fatalf("selected item not revealed item%+v list%+v scroll%+v", n.Bounds, list.Bounds, scroll)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	before := scroll.Y()
	p := runtime.panel.LayoutBounds()
	r.MoveTo(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H - 12})
	r.Advance(90 * time.Millisecond)
	r.Frame()
	if scroll.Y() <= before || runtime.active.Peek().Valid {
		t.Fatalf("hover arrow did not scroll one item/clear highlight: before%v after%v active%v", before, scroll.Y(), runtime.active.Peek().Valid)
	}
	r.Key(0, ui.KeyHome)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if first := selectSourceOption(t, r, "Item 00"); !first.Focused || !runtime.active.Peek().Valid || scroll.Y() != 0 {
		t.Fatalf("the parked pointer over the down arrow reclaimed Home: item=%+v scroll=%v active=%v", first, scroll.Y(), runtime.active.Peek().Valid)
	}
	r.MoveTo(ui.Point{X: p.X + p.W/2 + 12, Y: p.Y + p.H - 12})
	r.Advance(90 * time.Millisecond)
	if scroll.Y() <= 0 || runtime.active.Peek().Valid {
		t.Fatalf("pointer motion did not resume scrolling: scroll=%v active=%v", scroll.Y(), runtime.active.Peek().Valid)
	}
	r.MoveTo(ui.Point{X: p.X + p.W/2, Y: p.Y + 12})
	r.Key(0, ui.KeyEnd)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if last := selectSourceOption(t, r, "Item 99"); !last.Focused || last.Offscreen || scroll.Y() != scroll.MaxY() {
		t.Fatalf("the parked pointer over the up arrow reclaimed End: item=%+v scroll=%v", last, scroll)
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Value != (SelectSelection{"99", true}) || state.Get().Open {
		t.Fatalf("End choose %+v", state.Get())
	}
}

func TestSelectSourcePointerMoveFocusesEnabledOption(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"0", true}})
	options := selectSourceOptions(4)
	options[2].Disabled = true
	ordinaryPlacement := false
	r := tester(func() {
		c := ui.Current()
		c.DisableAnimations()
		SelectWith(state, SelectWithProps{
			Root:    SelectRootProps{Options: options},
			Trigger: SelectTriggerProps{Label: "Choose item"},
			Content: SelectContentProps{AlignItemWithTrigger: &ordinaryPlacement},
		}).Style(style.Width(180))
	})
	selectSourceOpen(t, r, "Choose item")
	for _, step := range []struct{ hovered, focused string }{
		{"Item 01", "Item 01"},
		{"Item 02", "Item 01"},
		{"Item 03", "Item 03"},
	} {
		bounds := selectSourceOption(t, r, step.hovered).Bounds
		r.MoveTo(ui.Point{X: bounds.X + bounds.W/2, Y: bounds.Y + bounds.H/2})
		if !selectSourceOption(t, r, step.focused).Focused || state.Get().Value.Value != "0" || !state.Get().Open {
			t.Fatalf("moving over %s did not leave the expected focus on %s with the original selection: %+v",
				step.hovered, step.focused, state.Get())
		}
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	if !selectSourceOption(t, r, "Item 00").Focused {
		t.Fatal("keyboard navigation did not take over from the parked pointer")
	}
	bounds := selectSourceOption(t, r, "Item 03").Bounds
	r.MoveTo(ui.Point{X: bounds.X + bounds.W/2 + 4, Y: bounds.Y + bounds.H/2})
	r.Key(0, ui.KeyEnter)
	if state.Get().Open || state.Get().Value != (SelectSelection{"3", true}) {
		t.Fatalf("Enter did not select the pointer-focused option: %+v", state.Get())
	}
}

func TestSelectTypeaheadKeepsCompositionOutOfAccessibleValues(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"a", true}})
	r := tester(func() {
		SelectWith(state, SelectWithProps{
			Root:    SelectRootProps{Options: []Option{{Value: "a", Label: "北京"}, {Value: "b", Label: "上海"}}},
			Trigger: SelectTriggerProps{Label: "City"},
		})
	})
	selectSourceOpen(t, r, "City")
	r.Compose("shang", 5)
	r.Frame()
	option := selectSourceOption(t, r, "北京")
	if !option.Focused || option.Value != "" {
		t.Fatalf("typeahead preedit changed the focused option: %+v", option)
	}
	if option.SelStart != 0 || option.SelEnd != 0 {
		t.Fatalf("typeahead exposed its IME selection on an option: %d..%d", option.SelStart, option.SelEnd)
	}
	r.Type("上")
	r.Frame()
	if !selectSourceOption(t, r, "上海").Focused {
		t.Fatal("committed text did not move focus to the matching option")
	}
	if trigger, ok := r.AccessByRole(ui.RoleComboBox, "City"); !ok || trigger.Value != "北京" {
		t.Fatalf("typeahead replaced the selected value: %+v", trigger)
	}
}

func TestSelectSourceClosedTypeaheadDisabledAndComposition(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"a", true}})
	options := []Option{{Value: "a", Label: "Apple"}, {Value: "ap", Label: "Apricot", Disabled: true}, {Value: "b", Label: "Blueberry"}, {Value: "bl", Label: "Blackberry"}, {Value: "n", Label: "New York"}}
	readOnly, disabled := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	r := tester(func() {
		SelectWith(state, SelectWithProps{Root: SelectRootProps{Options: options, ReadOnlySource: readOnly.Get, DisabledSource: disabled.Get, OnValueChange: func(_ SelectSelection, _ *SelectChange) { calls++ }}, Trigger: SelectTriggerProps{Label: "Typeahead"}}).Style(style.Width(200))
	})
	n, _ := r.AccessByRole(ui.RoleComboBox, "Typeahead")
	r.ClickAt(ui.Point{X: n.Bounds.X + 8, Y: n.Bounds.Y + n.Bounds.H/2})
	r.Key(0, ui.KeyEscape)
	r.Type("b")
	r.Type("l")
	r.Frame()
	if state.Get().Value.Value != "b" || state.Get().Open || calls != 2 {
		t.Fatalf("closed prefix selected/opened incorrectly %+v calls%d", state.Get(), calls)
	}
	r.Advance(760 * time.Millisecond)
	r.Type("b")
	r.Frame()
	if state.Get().Value.Value != "bl" {
		t.Fatalf("750ms prefix reset/cycle selected %+v", state.Get())
	}
	r.Advance(760 * time.Millisecond)
	r.Type("a")
	r.Frame()
	if state.Get().Value.Value != "a" {
		t.Fatalf("closed typeahead selected disabled Apricot: %+v", state.Get())
	}
	old := calls
	r.Advance(760 * time.Millisecond)
	r.Compose("Bl", 2)
	if trigger, ok := r.AccessByRole(ui.RoleComboBox, "Typeahead"); !ok || trigger.Value != "Apple" || trigger.SelStart != 0 || trigger.SelEnd != 0 {
		t.Fatalf("typeahead preedit changed the trigger's accessible value or selection: %+v", trigger)
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Open || calls != old || state.Get().Value.Value != "a" {
		t.Fatal("IME preedit/Enter activated the no-editor trigger")
	}
	r.Type("Bl")
	r.Frame()
	if state.Get().Value.Value != "b" || state.Get().Open {
		t.Fatalf("IME commit failed source typeahead %+v", state.Get())
	}
	readOnly.Set(true)
	r.Frame()
	old = calls
	r.Type("n")
	r.Key(0, ui.KeyDown)
	r.Frame()
	if state.Get().Open || calls != old {
		t.Fatal("readonly trigger changed")
	}
	readOnly.Set(false)
	disabled.Set(true)
	r.Frame()
	r.Type("a")
	r.Key(0, ui.KeyDown)
	r.Frame()
	if state.Get().Open || calls != old {
		t.Fatal("disabled trigger changed")
	}
	// Base deliberately permits focus on an aria-disabled option after open,
	// while its initial arrow opening and closed typeahead skip it.
	disabled.Set(false)
	state.Update(func(next SelectState) SelectState { next.Value = SelectSelection{"a", true}; return next })
	r.Frame()
	if !r.Focused("Typeahead") {
		r.Key(0, ui.KeyTab)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyDown)
	r.Frame()
	if n := selectSourceOption(t, r, "Apricot"); !n.Focused || !n.Disabled {
		t.Fatalf("source disabled focus contract %+v", n)
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Value.Value != "a" || !state.Get().Open {
		t.Fatal("disabled focused item committed")
	}
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Value.Value != "n" || state.Get().Open {
		t.Fatalf("source non-loop end %+v", state.Get())
	}

	// A custom native trigger keeps one half-opacity disabled layer, while
	// both explicit and ancestor disablement still reject real native input.
	var pixelState *ui.Signal[SelectState] = testSignalValue(*new(SelectState))
	explicit, inherited := ui.NewSignal(false), ui.NewSignal(false)
	pixelTester := ui.NewTester(func() {
		tokens := theme.Preset("blue", false)
		theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Background(style.RGB(0, 0, 0))).Children(func() {
			ui.Column().Disabled(inherited).Children(func() {
				SelectRoot(pixelState, SelectRootProps{Options: selectSourceOptions(2), DisabledSource: explicit.Get}, func(b *SelectScope) {
					b.Trigger(SelectTriggerProps{Label: "Disabled pixels", Render: func() ui.Element {
						return ui.ButtonBase().Style(style.Width(180), style.Height(36), style.Background(style.RGB(255, 255, 255)), style.BorderWidth(0), style.BorderColor(style.Transparent)).FocusRing(false)
					}}, nil)
					b.Content(SelectContentProps{}, func() {
						b.List(SelectListProps{}, func() { b.Group("", func() { b.Collection(nil) }) })
					})
				})
			})
		})
	}, 220, 100)
	assertPixels := func(want uint8) {
		t.Helper()
		a, ok := pixelTester.AccessByRole(ui.RoleComboBox, "Disabled pixels")
		if !ok {
			t.Fatal("missing actual native select trigger for disabled pixels")
		}
		p := color.NRGBAModel.Convert(pixelTester.Image().At(int(a.Bounds.X+10), int(a.Bounds.Y+10))).(color.NRGBA)
		if p.R != want || p.G != want || p.B != want || p.A != 255 {
			t.Fatalf("explicit=%v inherited=%v pixel=%v want=%d", explicit.Peek(), inherited.Peek(), p, want)
		}
		if want == 128 {
			if !a.Disabled {
				t.Fatal("disabled trigger lost its native disabled state")
			}
			pixelTester.ClickAt(ui.Point{X: a.Bounds.X + 8, Y: a.Bounds.Y + a.Bounds.H/2})
			pixelTester.Key(0, ui.KeyDown)
			pixelTester.Frame()
			if pixelState.Get().Open || pixelState.Get().Value.Valid {
				t.Fatal("disabled native trigger accepted pointer or keyboard input")
			}
		}
	}
	assertPixels(255)
	explicit.Set(true)
	pixelTester.Frame()
	assertPixels(128)
	explicit.Set(false)
	inherited.Set(true)
	pixelTester.Frame()
	assertPixels(128)
}

func TestSelectTypeaheadTreatsSpaceAsPartOfThePrefix(t *testing.T) {
	for _, open := range []bool{false, true} {
		t.Run(fmt.Sprint(open), func(t *testing.T) {
			state := testSignalValue(SelectState{Open: open})
			choices := []Option{{Value: "newcastle", Label: "Newcastle"}, {Value: "disabled", Label: "New York", Disabled: true},
				{Value: "nz", Label: "New Zealand"}, {Value: "ny", Label: "New York Harbor"}}
			var events []string
			r := tester(func() {
				SelectWith(state, SelectWithProps{
					Root: SelectRootProps{Options: choices, OnValueChange: func(value SelectSelection, _ *SelectChange) {
						events = append(events, value.Value)
					}},
					Trigger: SelectTriggerProps{Label: "City"},
				}).Style(style.Width(180))
			})
			if !open {
				r.Key(0, ui.KeyTab)
			}
			r.Type("new")
			if !open && !slices.Equal(events, []string{"newcastle"}) {
				t.Errorf("one text commit delivered multiple selections: %v", events)
			}
			r.Key(0, ui.KeySpace)
			r.Type(" ")
			r.Type("y")
			if state.Get().Open != open {
				t.Fatalf("Space activated the select during typeahead: %+v", state.Get())
			}
			if open {
				if !selectSourceOption(t, r, "New York Harbor").Focused || len(events) != 0 {
					t.Fatal("typing did not focus the enabled multiword option without committing")
				}
				r.Key(0, ui.KeyEnter)
			}
			if state.Get().Open || state.Get().Value != (SelectSelection{"ny", true}) {
				t.Fatalf("multiword prefix did not select the enabled match: %+v", state.Get())
			}
		})
	}
}

func TestSelectTypeaheadUsesCurrentKeysAndResetsOnFocusLeave(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"alpha", true}})
	options := []Option{{Value: "alpha", Label: "Alpha"}, {Value: "", Label: "Bali"}, {Value: "boston", Label: "Boston"},
		{Value: "berlin", Label: "Berlin"}, {Value: "istanbul", Label: "Istanbul"}, {Value: "izmir", Label: "İzmir"}}
	r := tester(func() {
		SelectWith(state, SelectWithProps{Root: SelectRootProps{Options: options}, Trigger: SelectTriggerProps{Label: "City"}})
		ui.Button("Following action")
	})
	r.Key(0, ui.KeyTab)
	r.Type("b")
	if state.Get().Value != (SelectSelection{"", true}) {
		t.Fatalf("empty option identity did not match: %+v", state.Get().Value)
	}
	options = append(append([]Option{}, options[1:3]...), options[0], options[3], options[4], options[5])
	r.Frame()
	r.Type("b")
	if state.Get().Value.Value != "boston" {
		t.Errorf("cycling used the old row index after reordering: %+v", state.Get().Value)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Following action") {
		t.Fatal("focus did not leave the trigger")
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Type("İ")
	if state.Get().Value.Value != "izmir" || state.Get().Open {
		t.Errorf("returning focus kept an old prefix or lost Unicode casing: %+v", state.Get())
	}
}

func TestSelectKeyboardUsesCurrentRenderedOptions(t *testing.T) {
	for _, mode := range []string{"catalog", "manual"} {
		t.Run(mode, func(t *testing.T) {
			var state *ui.Signal[SelectState] = testSignalValue(*new(SelectState))
			var options []Option
			if mode == "catalog" {
				options = []Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Cherry"}, {Value: "Dates"}}
			}
			order := ui.NewSignalFunc([]string{"Banana", "Apple", "Cherry", "Dates"}, slices.Equal)
			disabled := ui.NewSignal("")
			calls := 0
			r := tester(func() {
				SelectRoot(state, SelectRootProps{Options: options, OnValueChange: func(SelectSelection, *SelectChange) { calls++ }}, func(s *SelectScope) {
					s.Trigger(SelectTriggerProps{Label: "Fruit"}, nil)
					s.Content(SelectContentProps{}, func() {
						s.List(SelectListProps{Label: "Fruit options"}, func() {
							s.CollectionFrom(func() []Option {
								names := order.Get()
								items := make([]Option, 0, len(names))
								for _, name := range names {
									items = append(items, Option{Value: name, Disabled: name == disabled.Get()})
								}
								return items
							})
						})
					})
				})
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyDown)
			if n := selectSourceOption(t, r, "Banana"); !n.Focused {
				t.Fatal("opening with Down did not focus the first rendered row")
			}
			r.Key(0, ui.KeyDown)
			if n := selectSourceOption(t, r, "Apple"); !n.Focused {
				t.Fatal("Down did not follow rendered order")
			}
			disabled.Set("Apple")
			r.Key(0, ui.KeyEnter)
			if n := selectSourceOption(t, r, "Apple"); !n.Disabled || !n.Focused || calls != 0 || state.Get().Value.Valid || !state.Get().Open {
				t.Fatal("a newly disabled row was accepted or lost its native disabled-focus semantics")
			}
			r.Key(0, ui.KeyDown)
			if n := selectSourceOption(t, r, "Cherry"); !n.Focused {
				t.Fatal("could not move on from the disabled row")
			}
			order.Set([]string{"Banana", "Apple", "Dates", "Cherry"})
			r.Frame()
			if n := selectSourceOption(t, r, "Cherry"); !n.Focused || n.PosInSet != 4 {
				t.Fatal("reordering lost the current option's focus or position")
			}
			order.Set([]string{"Banana", "Apple", "Cherry", "Dates"})
			r.Frame()
			order.Set([]string{"Banana", "Apple", "Dates"})
			r.Key(0, ui.KeyEnter)
			if n := selectSourceOption(t, r, "Dates"); !n.Focused || calls != 0 || state.Get().Value.Valid || !state.Get().Open {
				t.Fatal("a removed row was accepted or did not give focus to its neighbor")
			}
			order.Set(nil)
			r.Frame()
			if !state.Get().Open {
				t.Fatal("an empty open list dismissed itself after losing the focused item")
			}
			order.Set([]string{"Banana", "Dates"})
			r.Frame()
			if n := selectSourceOption(t, r, "Banana"); !n.Focused {
				t.Fatal("the repopulated list did not regain row focus")
			}
			r.Key(0, ui.KeyEnter)
			if state.Get().Value != (SelectSelection{Value: "Banana", Valid: true}) || state.Get().Open || calls != 1 || !r.Focused("Fruit") {
				t.Fatalf("the replacement selection did not commit once and return focus: %+v calls=%d", state.Get(), calls)
			}
		})
	}
}

func TestSelectKeepsFocusWhenTheActiveOptionChangesGroups(t *testing.T) {
	for _, manual := range []bool{false, true} {
		t.Run(fmt.Sprintf("manual=%t", manual), func(t *testing.T) {
			state := testSignalValue(SelectState{})
			regrouped := ui.NewSignal(false)
			newGroupDisabled := ui.NewSignal(false)
			requests := 0
			r := tester(func() {
				root := SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}
				trigger := SelectTriggerProps{Label: "Fruit"}
				if manual {
					SelectRoot(state, root, func(s *SelectScope) {
						s.Trigger(trigger, nil)
						s.Content(SelectContentProps{}, func() {
							s.List(SelectListProps{}, func() {
								s.Item("Apple", SelectItemProps{}, nil)
								banana := func() { s.Item("Banana", SelectItemProps{}, nil) }
								ui.Show(regrouped, func() { s.GroupFrom("Tropical fruit", newGroupDisabled.Get, banana) },
									func() { s.Group("Fruit basket", banana) })
							})
						})
					})
				} else {
					root.OptionsSource = func() []Option {
						group := "Fruit basket"
						if regrouped.Get() {
							group = "Tropical fruit"
						}
						return []Option{{Value: "Apple", Group: "Fruit basket"}, {Value: "Banana", Group: group}}
					}
					SelectWith(state, SelectWithProps{Root: root, Trigger: trigger})
				}
				ui.Button("Next control")
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyDown)
			if !selectSourceOption(t, r, "Banana").Focused {
				t.Fatal("initial option did not receive focus")
			}
			regrouped.Set(true)
			r.Frame()
			row := selectSourceOption(t, r, "Banana")
			if !row.Focused || row.PosInSet != 2 || !state.Get().Open || requests != 0 {
				t.Fatalf("regrouping lost focus or changed selection: focused=%t position=%d open=%t requests=%d", row.Focused, row.PosInSet, state.Get().Open, requests)
			}
			r.Key(0, ui.KeyEnter)
			if state.Get().Value != (SelectSelection{"Banana", true}) || state.Get().Open || requests != 1 || !r.Focused("Fruit") {
				t.Fatalf("regrouped option did not commit exactly once: state=%+v requests=%d", state.Get(), requests)
			}
			r.Key(0, ui.KeyDown)
			regrouped.Set(false)
			r.Key(0, ui.KeyTab)
			if state.Get().Open || !r.Focused("Next control") || requests != 1 {
				t.Fatalf("regrouping overrode an intentional focus move: state=%+v requests=%d", state.Get(), requests)
			}
			if manual {
				r.Key(ui.Shift, ui.KeyTab)
				r.Key(0, ui.KeyDown)
				if !selectSourceOption(t, r, "Banana").Focused {
					t.Fatal("reopening did not focus the selected option")
				}
				newGroupDisabled.Set(true)
				regrouped.Set(true)
				r.Frame()
				if !selectSourceOption(t, r, "Apple").Focused {
					t.Fatal("regrouping into a disabled group did not focus the available option")
				}
			}
			if writes := r.OwnedWrites(); len(writes) != 0 {
				t.Errorf("regrouping wrote signals while building the options: %v", writes)
			}
		})
	}
}

func TestSelectRechecksContainingGroupBeforeConfirming(t *testing.T) {
	for _, pointer := range []bool{false, true} {
		t.Run(fmt.Sprintf("pointer=%t", pointer), func(t *testing.T) {
			state := testSignalValue(SelectState{Open: true, Value: SelectSelection{"Apple", true}})
			disabled, requests := ui.NewSignal(false), 0
			r := tester(func() {
				SelectRoot(state, SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}, func(s *SelectScope) {
					s.Trigger(SelectTriggerProps{Label: "Fruit"}, nil)
					s.Content(SelectContentProps{}, func() {
						s.List(SelectListProps{}, func() {
							s.Item("Apple", SelectItemProps{}, nil)
							s.GroupFrom("Tropical fruit", disabled.Get, func() { s.Item("Banana", SelectItemProps{}, nil) })
						})
					})
				})
			})
			if pointer {
				row := selectSourceOption(t, r, "Banana").Bounds
				x, y := row.X+12, row.Y+row.H/2
				r.Press(ui.Point{X: x, Y: y}, 0)
				disabled.Set(true)
				r.Release(ui.Point{X: x, Y: y})
			} else {
				r.Key(0, ui.KeyDown)
				disabled.Set(true)
				r.Key(0, ui.KeyEnter)
			}
			if !state.Get().Open || state.Get().Value.Value != "Apple" || requests != 0 {
				t.Fatalf("current group disable did not block confirmation: state=%+v requests=%d", state.Get(), requests)
			}
			disabled.Set(false)
			r.Frame()
			if err := r.Click("Banana"); err != nil {
				t.Fatal(err)
			}
			if state.Get().Open || state.Get().Value.Value != "Banana" || requests != 1 {
				t.Fatalf("re-enabled group did not accept one new selection: state=%+v requests=%d", state.Get(), requests)
			}
		})
	}
}

func TestSelectNavigationUsesCurrentGroupAvailability(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"Apple", true}})
	disabled, requests := ui.NewSignal(false), 0
	r := tester(func() {
		SelectRoot(state, SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}, func(s *SelectScope) {
			s.Trigger(SelectTriggerProps{Label: "Fruit"}, nil)
			s.Content(SelectContentProps{}, func() {
				s.List(SelectListProps{}, func() {
					s.Item("Apple", SelectItemProps{}, nil)
					s.GroupFrom("Seasonal fruit", disabled.Get, func() { s.Item("Blackberry", SelectItemProps{}, nil) })
					s.Item("Blueberry", SelectItemProps{}, nil)
				})
			})
		})
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyDown)
	if !selectSourceOption(t, r, "Apple").Focused {
		t.Fatal("setup did not focus the selected row")
	}
	disabled.Set(true)
	r.Key(0, ui.KeyDown)
	if !selectSourceOption(t, r, "Blueberry").Focused {
		t.Error("Down did not skip the group disabled in the input build")
	}
	r.Key(0, ui.KeyUp)
	if !selectSourceOption(t, r, "Apple").Focused {
		t.Error("Up did not skip the disabled group in reverse")
	}
	r.Type("bl")
	if !selectSourceOption(t, r, "Blueberry").Focused || requests != 0 {
		t.Error("typing in the popup did not highlight the available match without selecting")
	}
	r.Key(0, ui.KeyEscape)
	disabled.Set(false)
	r.Frame()
	disabled.Set(true)
	r.Type("bl")
	if state.Get().Open || state.Get().Value.Value != "Blueberry" || requests != 1 {
		t.Fatalf("closed typeahead did not use the current group: state=%+v requests=%d", state.Get(), requests)
	}
	disabled.Set(false)
	r.Frame()
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyUp)
	if !selectSourceOption(t, r, "Blackberry").Focused {
		t.Fatal("the re-enabled group did not receive keyboard focus")
	}
	disabled.Set(true)
	r.Frame()
	if !selectSourceOption(t, r, "Blueberry").Focused || requests != 1 {
		t.Fatal("disabling the focused group did not move focus to its available neighbor")
	}
}

func TestSelectRechecksCurrentAvailabilityBeforeQueuedTriggerInput(t *testing.T) {
	for _, mode := range []string{"root", "read-only", "trigger", "ancestor"} {
		for _, input := range []string{"open", "typeahead"} {
			t.Run(mode+"/"+input, func(t *testing.T) {
				state := testSignalValue(SelectState{Value: SelectSelection{"a", true}})
				blocked := ui.NewSignal(false)
				openRequests, valueRequests := 0, 0
				r := tester(func() {
					ui.Column().Disabled(func() bool { return blocked.Get() && mode == "ancestor" }).Children(func() {
						SelectWith(state, SelectWithProps{
							Root: SelectRootProps{
								Options:        []Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}},
								DisabledSource: func() bool { return blocked.Get() && mode == "root" },
								ReadOnlySource: func() bool { return blocked.Get() && mode == "read-only" },
								OnOpenChange:   func(bool, *SelectChange) { openRequests++ },
								OnValueChange:  func(SelectSelection, *SelectChange) { valueRequests++ },
							},
							Trigger: SelectTriggerProps{Label: "Fruit", DisabledSource: func() bool { return blocked.Get() && mode == "trigger" }},
						})
					})
				})
				r.Key(0, ui.KeyTab)
				if !r.Focused("Fruit") {
					t.Fatal("initial trigger did not receive focus")
				}
				blocked.Set(true)
				// Deliver the event against the last painted, enabled trigger.
				if input == "open" {
					r.Key(0, ui.KeyDown)
				} else {
					r.Type("b")
				}
				if state.Get().Open || state.Get().Value != (SelectSelection{"a", true}) || openRequests != 0 || valueRequests != 0 {
					t.Fatalf("queued input bypassed current availability: state=%+v open requests=%d value requests=%d", state.Get(), openRequests, valueRequests)
				}
				blocked.Set(false)
				r.Frame()
				if state.Get().Open || state.Get().Value.Value != "a" || openRequests != 0 || valueRequests != 0 {
					t.Fatal("re-enabling replayed the discarded input")
				}
				if !r.Focused("Fruit") {
					r.Key(0, ui.KeyTab)
				}
				r.Type("b")
				if state.Get().Value.Value != "b" || openRequests != 0 || valueRequests != 1 {
					t.Fatalf("re-enabled trigger did not accept fresh input: state=%+v open requests=%d value requests=%d", state.Get(), openRequests, valueRequests)
				}
			})
		}
	}
}

func TestSelectCanceledDismissalKeepsActiveRowFocused(t *testing.T) {
	state := testSignalValue(SelectState{Open: true, Value: SelectSelection{"a", true}})
	options := []Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}}
	var reasons []string
	cancel := true
	r := tester(func() {
		SelectWith(state, SelectWithProps{
			Root: SelectRootProps{Options: options, OnOpenChange: func(open bool, e *SelectChange) {
				if !open {
					reasons = append(reasons, e.Reason)
					if cancel {
						e.Cancel()
					}
				}
			}},
			Trigger: SelectTriggerProps{Label: "Fruit"},
		})
		ui.Button("Following action")
	})
	r.Key(0, ui.KeyDown)
	if !selectSourceOption(t, r, "Banana").Focused {
		t.Fatal("Down did not move to the unselected option")
	}
	for i, key := range []ui.Key{ui.KeyEscape, ui.KeyTab, ui.KeyEnter} {
		r.Key(0, key)
		if !state.Get().Open || !selectSourceOption(t, r, "Banana").Focused || len(reasons) != i+1 {
			t.Errorf("canceled %v moved focus, closed the list or replayed dismissal: open=%t reasons=%v", key, state.Get().Open, reasons)
		}
	}
	if state.Get().Value != (SelectSelection{"b", true}) {
		t.Fatal("canceling dismissal also blocked the accepted selection")
	}
	cancel = false
	r.Key(0, ui.KeyEscape)
	if state.Get().Open || !r.Focused("Fruit") || !slices.Equal(reasons, []string{"escape-key", "focus-out", "item-press", "escape-key"}) {
		t.Fatalf("accepted Escape did not close once and restore focus: open=%t reasons=%v", state.Get().Open, reasons)
	}
}

func TestSelectCanceledTabKeepsEmptyListFocused(t *testing.T) {
	state := testSignalValue(SelectState{Open: true})
	requests := 0
	r := tester(func() {
		SelectWith(state, SelectWithProps{
			Root: SelectRootProps{Options: []Option{}, OnOpenChange: func(open bool, e *SelectChange) {
				if !open {
					requests++
					e.Cancel()
				}
			}},
			Trigger: SelectTriggerProps{Label: "Fruit"},
			Content: SelectContentProps{Style: func(panel ui.Element) { panel.Label("Fruit panel") }},
		})
		ui.Button("Following action")
	})
	if !r.Focused("Fruit panel") {
		t.Fatal("the empty list did not receive initial focus")
	}
	r.Key(0, ui.KeyTab)
	if !state.Get().Open || !r.Focused("Fruit panel") || requests != 1 {
		t.Fatalf("canceled Tab did not leave focus on the empty list: open=%t requests=%d", state.Get().Open, requests)
	}
}

func TestSelectSourceControlledCancellationTabAndMount(t *testing.T) {
	state := testSignalValue(SelectState{})
	show, cancelOpen, cancelValue := ui.NewSignal(true), true, true
	version := 1
	calls := []int{}
	var runtime, old *SelectScope
	manualDisabled := ui.NewSignal(false)
	r := tester(func() {
		Button("Before", ButtonProps{})
		ui.Show(show.Get, func() {
			SelectRoot(state, SelectRootProps{OnOpenChange: func(_ bool, e *SelectChange) {
				if cancelOpen {
					e.Cancel()
				}
			}, OnValueChange: func(_ SelectSelection, e *SelectChange) {
				calls = append(calls, version)
				if cancelValue {
					e.Cancel()
				}
			}}, func(b *SelectScope) {
				runtime = b
				b.Trigger(SelectTriggerProps{Label: "Manual"}, nil)
				b.Content(SelectContentProps{}, func() {
					b.List(SelectListProps{Label: "Manual items"}, func() {
						b.Group("Choices", func() {
							b.Item("zero", SelectItemProps{Label: "Zero", DisabledSource: manualDisabled.Get}, nil)
							b.Item("one", SelectItemProps{Label: "One"}, nil)
						})
					})
				})
			})
		})
		Button("After", ButtonProps{})
	})
	selectSourceOpen(t, r, "Manual")
	if state.Get().Open {
		t.Fatal("open cancellation ignored")
	}
	cancelOpen = false
	selectSourceOpen(t, r, "Manual")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Value.Valid || state.Get().Open || !slices.Equal(calls, []int{1}) {
		t.Fatalf("value cancellation/source close %+v calls%v", state.Get(), calls)
	}
	cancelValue = false
	version = 2
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Get().Value != (SelectSelection{"one", true}) || !slices.Equal(calls, []int{1, 2}) {
		t.Fatalf("current frame callback %+v %v", state.Get(), calls)
	}
	selectSourceOpen(t, r, "Manual")
	for _, name := range []string{"Zero", "One"} {
		n := selectSourceOption(t, r, name)
		if n.SetSize != 2 {
			t.Fatalf("manual first-build set size %+v", n)
		}
	}
	focusBefore := []string{}
	for _, n := range r.AccessAll() {
		if n.Focused {
			focusBefore = append(focusBefore, n.Name)
		}
	}
	r.Key(0, ui.KeyTab)
	r.Frame()
	after, _ := r.AccessByRole(ui.RoleButton, "After")
	if state.Get().Open || !after.Focused {
		names := []string{}
		for _, n := range r.AccessAll() {
			if n.Focused {
				names = append(names, n.Name)
			}
		}
		t.Fatalf("Tab did not leave popup to following control open%v after%v focus%v prior%v", state.Get().Open, after.Focused, names, focusBefore)
	}
	selectSourceOpen(t, r, "Manual")
	r.Key(ui.Shift, ui.KeyTab)
	r.Frame()
	before, _ := r.AccessByRole(ui.RoleButton, "Before")
	if state.Get().Open || !before.Focused {
		t.Fatalf("Shift+Tab did not leave before trigger open%v before%v", state.Get().Open, before.Focused)
	}
	manualDisabled.Set(true)
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	if !selectSourceOption(t, r, "Zero").Disabled {
		t.Fatal("manual disabled metadata stale")
	}
	r.Key(0, ui.KeyEscape)
	manualDisabled.Set(false)
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	if selectSourceOption(t, r, "Zero").Disabled {
		t.Fatal("manual disabled state latched from old frame")
	}
	r.Key(0, ui.KeyEscape)
	old = runtime
	show.Set(false)
	r.Frame()
	r.Frame()
	if old.trigger.Valid() {
		t.Fatal("removed mount retained its runtime")
	}
	show.Set(true)
	r.Frame()
	if runtime == old || !runtime.trigger.Valid() {
		t.Fatal("remount reused closed runtime")
	}
}

func TestSelectSourceSidesLogicalAlignmentAndItemAlignment(t *testing.T) {
	falseValue := false
	for _, side := range []SelectSide{SelectSideTop, SelectSideBottom, SelectSideLeft, SelectSideRight, SelectSideInlineStart, SelectSideInlineEnd} {
		t.Run(string(side), func(t *testing.T) {
			state := testSignalValue(SelectState{Open: true})
			var panelElement, triggerElement ui.Element
			r := ui.NewTesterWith(func() {
				theme.Apply()
				ui.Box().Style(style.Position(style.Absolute), style.Left(300), style.Top(220)).Children(func() {
					SelectRoot(state, SelectRootProps{Options: selectSourceOptions(3)}, func(b *SelectScope) {
						triggerElement = b.Trigger(SelectTriggerProps{Label: "Side"}, nil).Style(style.Width(160))
						b.Content(SelectContentProps{Side: side, Align: SelectAlignStart, AlignItemWithTrigger: &falseValue, AlignOffset: 7, Style: func(e ui.Element) { panelElement = e }}, func() { b.List(SelectListProps{}, func() { b.Group("", func() { b.Collection(nil) }) }) })
					})
				})
			}, 800, 600, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(ui.RightToLeft)
			r.Frame()
			r.Frame()
			physical := selectPlacement(side, SelectAlignStart, ui.RightToLeft, 0).Side
			panel, trigger := panelElement.LayoutBounds(), triggerElement.LayoutBounds()
			if panel.W != trigger.W {
				t.Fatalf("anchor width panel%+v trigger%+v", panel, trigger)
			}
			switch physical {
			case ui.SideTop:
				if panel.Y+panel.H > trigger.Y-3 {
					t.Fatalf("top %+v %+v", panel, trigger)
				}
			case ui.SideBottom:
				if panel.Y < trigger.Y+trigger.H+3 {
					t.Fatalf("bottom %+v %+v", panel, trigger)
				}
			case ui.SideLeft:
				if panel.X+panel.W > trigger.X-3 {
					t.Fatalf("left %+v %+v", panel, trigger)
				}
			case ui.SideRight:
				if panel.X < trigger.X+trigger.W+3 {
					t.Fatalf("right %+v %+v", panel, trigger)
				}
			}
		})
	}
	state := testSignalValue(SelectState{Value: SelectSelection{"2", true}, Open: true})
	var runtime *SelectScope
	var drawn bool
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(style.Position(style.Absolute), style.Left(150), style.Top(200)).Children(func() {
			SelectRoot(state, SelectRootProps{Options: selectSourceOptions(5)}, func(b *SelectScope) {
				runtime = b
				b.Trigger(SelectTriggerProps{Label: "Aligned"}, nil).Style(style.Width(200)).
					DrawOver(func(*ui.Painter, ui.Rect) { drawn = true })
				b.Content(SelectContentProps{}, func() { b.List(SelectListProps{}, func() { b.Group("", func() { b.Collection(nil) }) }) })
			})
		})
	}, 600, 500)
	r.Frame()
	r.Frame()
	if !drawn || runtime.panel.LayoutBounds().W != 200 {
		t.Fatalf("custom drawing and panel width must coexist: drawn=%t bounds=%+v", drawn, runtime.panel.LayoutBounds())
	}
	selected := selectSourceOption(t, r, "Item 02")
	if math.Abs(float64(selected.Bounds.Y+selected.Bounds.H/2-runtime.value.LayoutBounds().Y-runtime.value.LayoutBounds().H/2)) > 1.1 {
		t.Fatalf("selected row not aligned to actual value: item%+v value%+v", selected.Bounds, runtime.value.LayoutBounds())
	}
	if r.FrameRequested() {
		t.Fatal("item-aligned source popup animated")
	}
}

func TestSelectSourceAlignedLongListExpandsAndPreservesNativeReveal(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"0", true}, Open: true})
	var runtime *SelectScope
	var scroll ui.ScrollState = *ui.NewScrollState()
	contentMaxHeight := ui.NewSignal(float32(0))
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Box().Style(style.Position(style.Absolute), style.Left(160), style.Top(200)).Children(func() {
			SelectRoot(state, SelectRootProps{Options: selectSourceOptions(100)}, func(b *SelectScope) {
				runtime = b
				b.Trigger(SelectTriggerProps{Label: "Long aligned"}, nil).Style(style.Width(180))
				b.Content(SelectContentProps{MaxHeightSource: contentMaxHeight.Get}, func() {
					b.List(SelectListProps{Scroll: &scroll}, func() { b.Group("", func() { b.Collection(nil) }) })
					b.ScrollUpButton()
					b.ScrollDownButton()
				})
			})
		})
	}, 600, 600)
	r.Frame()
	r.Frame()
	initial := runtime.panel.LayoutBounds().H
	first := selectSourceOption(t, r, "Item 00")
	if math.Abs(float64(first.Bounds.Y+first.Bounds.H/2-runtime.value.LayoutBounds().Y-runtime.value.LayoutBounds().H/2)) > 1.1 {
		t.Fatalf("first item did not align: item%+v value%+v", first.Bounds, runtime.value.LayoutBounds())
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	last := selectSourceOption(t, r, "Item 99")
	if last.Offscreen || scroll.Y() <= 0 || runtime.panel.LayoutBounds().H <= initial+20 || runtime.panel.LayoutBounds().H > 580.5 {
		t.Fatalf("native reveal/expansion: last%+v scroll%v initial%v final%v list=%v max=%v", last.Bounds, scroll.Y(), initial, runtime.panel.LayoutBounds(), runtime.list.LayoutBounds(), scroll.MaxY())
	}
	if p := runtime.panel.LayoutBounds(); p.Y < 9.5 || p.Y+p.H > 590.5 || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H || scroll.Y() < scroll.MaxY() && last.Bounds.Y+last.Bounds.H > p.Y+p.H-24 {
		t.Fatalf("End left the aligned last row outside fitted panel/arrow gutters: item%+v panel%+v scroll%+v", last.Bounds, p, scroll)
	}
	// An active item may leave the viewport during ordinary user scrolling.
	// Extra frames must not turn the one-shot reveal into a scroll lock.
	before := scroll.Y()
	p := runtime.panel.LayoutBounds()
	r.Scroll(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2}, 0, -120)
	r.Frame()
	scrolled := scroll.Y()
	r.Frame()
	if scrolled >= before || scroll.Y() != scrolled {
		t.Fatalf("active reveal absorbed manual scrolling: before%v user%v final%v", before, scrolled, scroll.Y())
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	// A live resize must replace the old measured cap and reveal only once.
	// The fixed trigger extends beyond this narrow window, so the popup must
	// also clamp its independent horizontal bounds before a real row click.
	r.Resize(300, 360)
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	if p := runtime.panel.LayoutBounds(); p.X < 4.5 || p.X+p.W > 295.5 || p.Y < 9.5 || p.Y+p.H > 350.5 || last.Offscreen || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H {
		t.Fatalf("live narrow/short resize retained an old popup pose: item%+v panel%+v scroll%+v", last.Bounds, p, scroll)
	}
	shrunkHeight := runtime.panel.LayoutBounds().H
	p = runtime.panel.LayoutBounds()
	before = scroll.Y()
	r.Scroll(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2}, 0, -90)
	r.Frame()
	scrolled = scroll.Y()
	r.Frame()
	if scrolled >= before || scroll.Y() != scrolled {
		t.Fatalf("resize reveal absorbed later user scrolling: before%v user%v final%v", before, scrolled, scroll.Y())
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	r.ClickAt(ui.Point{X: last.Bounds.X + last.Bounds.W/2, Y: last.Bounds.Y + last.Bounds.H/2})
	r.Frame()
	if state.Get().Value.Value != "99" || state.Get().Open {
		t.Fatalf("aligned long-list pointer choice %+v", state.Get())
	}
	selectSourceOpen(t, r, "Long aligned")
	r.Resize(600, 600)
	r.Frame()
	r.Frame()
	if p := runtime.panel.LayoutBounds(); p.H <= shrunkHeight+100 || p.X < 4.5 || p.X+p.W > 595.5 || p.Y < 9.5 || p.Y+p.H > 590.5 {
		t.Fatalf("restoring window size did not recover a bounded expanded popup: %+v", p)
	}
	contentMaxHeight.Set(220)
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	if p := runtime.panel.LayoutBounds(); p.H > 220.5 || last.Offscreen || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H {
		t.Fatalf("current Content.MaxHeight did not replace the measured cap: item%+v panel%+v", last.Bounds, p)
	}
	contentMaxHeight.Set(0)
	r.Frame()
	r.Frame()
	if p := runtime.panel.LayoutBounds(); p.H <= 320 || p.Y < 9.5 || p.Y+p.H > 590.5 {
		t.Fatalf("removing the current content cap did not recover bounded height: %+v", p)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	r.Frame()
	first = selectSourceOption(t, r, "Item 00")
	if p := runtime.panel.LayoutBounds(); p.Y < 9.5 || p.Y+p.H > 590.5 || first.Bounds.Y < p.Y || scroll.Y() > 0 && first.Bounds.Y < p.Y+24 {
		t.Fatalf("Home left the first row under an arrow or outside the window: item%+v panel%+v scroll%+v", first.Bounds, p, scroll)
	}
	r.ClickAt(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
	r.Frame()
	if state.Get().Value.Value != "0" || state.Get().Open || !r.Focused("Long aligned") {
		t.Fatalf("aligned first-row pointer/focus return %+v", state.Get())
	}
}

func TestSelectSourceAlignedListTracksHorizontalReflow(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"4", true}, Open: true})
	options := selectSourceOptions(30)
	var scroll ui.ScrollState = *ui.NewScrollState()
	direction := ui.NewSignal(ui.LeftToRight)
	left, width := ui.NewSignal(float32(240)), ui.NewSignal(float32(200))
	var panelBox, valueBox ui.Rect
	var openingBox ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		anchor := ui.Box().Style(style.Position(style.Absolute), style.Left(left.Get), style.Top(190))
		ui.Watch(direction.Get, func(dir, _ ui.Direction) { anchor.Direction(dir) })
		anchor.Children(func() {
			SelectRoot(state, SelectRootProps{Options: options}, func(b *SelectScope) {
				var value, opening ui.Element
				b.Trigger(SelectTriggerProps{Label: "Live alignment"}, func() {
					b.Value(SelectValueProps{}, func(SelectValueView) { value = ui.Text("Item 04").Style(style.SingleLine(true)) })
				}).Style(style.Width(180))
				b.Content(SelectContentProps{WidthSource: width.Get, DirectionSource: direction.Get, MaxHeight: 160, Style: func(panel ui.Element) {
					panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						panelBox, valueBox, openingBox = panel.LayoutBounds(), value.LayoutBounds(), opening.LayoutBounds()
					})
				}}, func() {
					b.List(SelectListProps{Scroll: &scroll}, func() {
						b.Group("", func() {
							b.Collection(func(option Option, _ int) {
								item := b.Item(option.Value, SelectItemProps{}, func() {
									text := ui.Text(option.Label).Style(style.SingleLine(true))
									if option.Value == "4" {
										opening = text
									}
								})
								if option.Value == "29" {
									// Keyboard focus can have a different inset from the opening row.
									item.Style(style.PaddingStart(28))
								}
							})
						})
					})
					b.ScrollUpButton()
					b.ScrollDownButton()
				})
			})
		})
	}, 720, 500)
	checkEdges := func(stage string) {
		t.Helper()
		r.Frame()
		r.Frame()
		valueX, openingX := valueBox.X, openingBox.X
		if direction.Peek() == ui.RightToLeft {
			valueX, openingX = valueBox.X+valueBox.W, openingBox.X+openingBox.W
		}
		if !state.Get().Open || openingBox.W == 0 || math.Abs(float64(valueX-openingX)) > 1 {
			t.Errorf("%s: value and opening text differ by %.1f DIP (value %+v, opening %+v, panel %+v)", stage, valueX-openingX, valueBox, openingBox, panelBox)
		}
	}
	checkEdges("initial LTR")
	r.Key(0, ui.KeyEnd)
	r.Frame()
	before := scroll.Y()
	r.Scroll(ui.Point{X: panelBox.X + panelBox.W/2, Y: panelBox.Y + panelBox.H/2}, 0, -100)
	r.Frame()
	manual := scroll.Y()
	if manual <= 0 || manual >= before {
		t.Fatalf("manual scroll did not leave the active row: before %.1f, after %.1f", before, manual)
	}
	top, height := panelBox.Y, panelBox.H
	checkViewport := func(stage string) {
		t.Helper()
		if scroll.Y() != manual || panelBox.Y != top || panelBox.H != height {
			t.Errorf("%s changed the viewport: scroll %.1f -> %.1f, top %.1f -> %.1f, height %.1f -> %.1f", stage, manual, scroll.Y(), top, panelBox.Y, height, panelBox.H)
		}
		if r.FrameRequested() {
			t.Errorf("%s continued to request frames after placement settled", stage)
		}
	}
	direction.Set(ui.RightToLeft)
	checkEdges("switch nested scope to RTL")
	checkViewport("RTL switch")
	width.Set(264)
	checkEdges("widen in RTL")
	checkViewport("popup width")
	left.Set(left.Peek() + 44)
	checkEdges("move the trigger in RTL")
	checkViewport("trigger movement")
	direction.Set(ui.LeftToRight)
	checkEdges("switch nested scope back to LTR")
	checkViewport("LTR switch")
	r.Resize(470, 500)
	r.Frame()
	if right := panelBox.X + panelBox.W; math.Abs(float64(right-465)) > 1 {
		t.Errorf("narrow window missed the right edge margin: panel %+v", panelBox)
	}
	checkViewport("narrow window")
	r.Resize(720, 500)
	checkEdges("restore window width")
	checkViewport("restored window width")
}

func TestSelectSourceOrdinaryMotionRetainsInertExitAndReverses(t *testing.T) {
	falseValue := false
	state := testSignalValue(SelectState{Value: SelectSelection{"go", true}, Open: true})
	r := tester(func() {
		SelectRoot(state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
			b.Trigger(SelectTriggerProps{Label: "Motion"}, nil)
			b.Content(SelectContentProps{AlignItemWithTrigger: &falseValue}, func() {
				b.List(SelectListProps{}, func() {
					b.Group("", func() {
						b.Item("go", SelectItemProps{}, func() { ui.Box().Style(style.Width(16), style.Height(16), style.Background(style.RGB(255, 0, 0))) })
					})
				})
			})
		})
	})
	r.Advance(120 * time.Millisecond)
	r.Frame()
	trigger, ok := r.AccessByRole(ui.RoleComboBox, "Motion")
	if !ok {
		t.Fatal("missing Select trigger")
	}
	full := selectRedCoverage(r.Image(), trigger.Bounds)
	state.Update(func(next SelectState) SelectState { next.Open = false; return next })
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleListItem, "Go"); ok {
		t.Fatal("closing option remained accessible")
	}
	if n, _ := r.AccessByRole(ui.RoleComboBox, "Motion"); !n.Focused {
		t.Fatal("programmatic close retained focus in inert options")
	}
	r.Advance(30 * time.Millisecond)
	middle := selectRedCoverage(r.Image(), trigger.Bounds)
	if middle <= 0 || middle >= full {
		t.Fatalf("exit did not interpolate native pixels: middle=%d full=%d", middle, full)
	}
	state.Update(func(next SelectState) SelectState { next.Open = true; return next })
	r.Advance(120 * time.Millisecond)
	if area := selectRedCoverage(r.Image(), trigger.Bounds); area != full {
		t.Fatalf("reopened option did not return to its original pixels: %d != %d", area, full)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	state.Update(func(next SelectState) SelectState { next.Open = false; return next })
	r.Frame()
	if selectRedCoverage(r.Image(), trigger.Bounds) != 0 {
		t.Fatal("reduced close retained an active animation")
	}
}

func TestSelectSourceTouchOpeningKeepsItsExitMotion(t *testing.T) {
	state := testSignalValue(SelectState{Value: SelectSelection{"go", true}})
	var scope *SelectScope
	r := tester(func() {
		SelectRoot(state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
			b.Trigger(SelectTriggerProps{Label: "Touch motion"}, nil)
			b.Content(SelectContentProps{}, func() {
				b.List(SelectListProps{}, func() {
					b.Item("go", SelectItemProps{}, func() { ui.Box().Style(style.Width(16), style.Height(16), style.Background(style.RGB(255, 0, 0))) })
				})
			})
			scope = b
		})
	})
	trigger, ok := r.AccessByRole(ui.RoleComboBox, "Touch motion")
	if !ok {
		t.Fatal("missing Select trigger")
	}
	x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
	r.UsePointer(ui.PointerTouch, .5)
	r.Press(ui.Point{X: x, Y: y}, 0)
	r.Release(ui.Point{X: x, Y: y})
	r.Advance(120 * time.Millisecond)
	if !state.Get().Open || !scope.openedByTouch.Peek() {
		t.Fatal("touch did not open with ordinary placement")
	}
	full := selectRedCoverage(r.Image(), trigger.Bounds)
	r.Key(0, ui.KeyEscape)
	r.Advance(50 * time.Millisecond)
	if middle := selectRedCoverage(r.Image(), trigger.Bounds); state.Get().Open || middle <= 0 || middle >= full {
		t.Fatalf("touch popup did not retain its exit animation: open=%t pixels=%d/%d", state.Get().Open, middle, full)
	}
	r.Key(0, ui.KeyEnter)
	if !state.Get().Open || scope.openedByTouch.Peek() {
		t.Fatal("the next keyboard opening did not restore item alignment")
	}
}

func selectRedCoverage(im *image.RGBA, trigger ui.Rect) int {
	var total int
	box := im.Bounds()
	// Both popups open below the trigger. Its text can have red subpixel fringes.
	box.Min.Y = max(box.Min.Y, int(math.Ceil(float64(trigger.Y+trigger.H))))
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			c := im.RGBAAt(x, y)
			dominance := int(c.R) - max(int(c.G), int(c.B))
			if dominance > 0 {
				total += dominance
			}
		}
	}
	return total
}
