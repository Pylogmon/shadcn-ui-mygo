package control

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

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
	r.ClickAt(n.Bounds.X+8, n.Bounds.Y+n.Bounds.H/2)
	r.Frame()
}
func selectSourceOption(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	n, ok := r.AccessByRole(ui.RoleOption, label)
	if !ok {
		t.Fatalf("missing %q: %v", label, r.AccessAll())
	}
	return n
}

func TestSelectSourceMousePressAndDrag(t *testing.T) {
	for _, name := range []string{"drag", "quick release", "short move", "hold selected", "outside", "disabled item", "disabled trigger", "cancel", "escape", "touch", "veto open", "multiple"} {
		t.Run(name, func(t *testing.T) {
			state := SelectState{Value: SelectSelection{"0", true}}
			if name == "multiple" {
				state.Values = []string{"0"}
			}
			options := selectSourceOptions(4)
			options[2].Disabled = true
			triggerDisabled := false
			var chosen, opened []string
			r := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Box(c).Absolute().Left(140).Top(160).Children(func() {
					SelectWith(c, &state, SelectWithProps{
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
						Trigger: SelectTriggerProps{Label: "Drag to choose", Disabled: triggerDisabled},
					}).Width(180)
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
				r.Press(x, y)
				if state.Open {
					t.Fatal("touch opened before release")
				}
				r.Release(x, y)
				if !state.Open || len(chosen) != 0 {
					t.Fatalf("touch release: state %+v, chosen %v", state, chosen)
				}
				return
			}
			r.Press(x, y)
			if name == "veto open" {
				r.Release(x, y)
				if state.Open || !slices.Equal(opened, []string{"trigger-press"}) || len(chosen) != 0 {
					t.Fatalf("vetoed opener was retried on release: state %+v, open events %v, chosen %v", state, opened, chosen)
				}
				return
			}
			if !state.Open || !slices.Equal(opened, []string{"trigger-press"}) {
				t.Fatalf("primary down did not open once: state %+v, open events %v", state, opened)
			}
			releaseOn := func(label string) {
				row := selectSourceOption(t, r, label)
				rx, ry := row.Bounds.X+24, row.Bounds.Y+row.Bounds.H/2
				r.Move(rx, ry)
				r.Release(rx, ry)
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
				r.Release(x, y)
			case "short move":
				if row := selectSourceOption(t, r, "Item 01"); !row.Bounds.Contains(x, y+6) {
					t.Fatalf("short move did not land on the unselected row: point (%v,%v), row %+v", x, y+6, row.Bounds)
				}
				r.Move(x, y+6)
				r.Release(x, y+6)
			case "hold selected":
				r.Advance(410 * time.Millisecond)
				r.Release(x, y)
				wantOpen = false
				wantChosen, wantOpened = []string{"item-press"}, append(wantOpened, "item-press")
			case "outside":
				r.Release(440, 350)
				wantOpen, wantOpened = false, append(wantOpened, "cancel-open")
			case "disabled item":
				releaseOn("Item 02")
			case "disabled trigger":
				row := selectSourceOption(t, r, "Item 01").Bounds
				x, y := row.X+24, row.Y+row.H/2
				r.Move(x, y)
				triggerDisabled = true
				r.Release(x, y)
			case "cancel":
				r.CancelPress()
				wantOpen, wantOpened = false, append(wantOpened, "cancel-open")
			case "escape":
				r.Key(0, ui.KeyEscape)
				r.Release(x, y)
				wantOpen, wantOpened = false, append(wantOpened, "escape-key")
			case "multiple":
				releaseOn("Item 01")
				wantChosen = []string{"item-press"}
				if !slices.Equal(state.Values, []string{"0", "1"}) {
					t.Fatalf("drag did not add exactly one item: %v", state.Values)
				}
			}
			if state.Open != wantOpen || !state.Value.Valid || state.Value.Value != wantValue || !slices.Equal(chosen, wantChosen) || !slices.Equal(opened, wantOpened) {
				t.Fatalf("state %+v, choices %v, open events %v, want open=%v value=%q choices=%v open events=%v", state, chosen, opened, wantOpen, wantValue, wantChosen, wantOpened)
			}
		})
	}
}

func TestSelectSourceCapturedMouseScrollsOnArrow(t *testing.T) {
	for _, releaseOnArrow := range []bool{true, false} {
		t.Run(fmt.Sprintf("releaseOnArrow=%t", releaseOnArrow), func(t *testing.T) {
			state := SelectState{Value: SelectSelection{"0", true}}
			options := selectSourceOptions(32)
			var runtime *selectRuntime
			r := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Box(c).Absolute().Left(140).Top(150).Children(func() {
					SelectRoot(c, &state, SelectRootProps{Options: options}, func(s *SelectScope) {
						runtime = s.f.s
						s.Trigger(c, SelectTriggerProps{Label: "Scroll to choose"}, nil).Width(180)
						s.Content(c, SelectContentProps{MaxHeight: 160}, func() { s.optionList(c, "Scroll options", nil) })
					})
				})
			}, 480, 380)
			trigger, ok := r.AccessByRole(ui.RoleComboBox, "Scroll to choose")
			if !ok {
				t.Fatal("missing select trigger")
			}
			r.Press(trigger.Bounds.X+20, trigger.Bounds.Y+trigger.Bounds.H/2)
			panel := runtime.panelBox
			x, y := panel.X+panel.W/2, panel.Y+panel.H-8
			r.Move(x, y)
			r.Advance(190 * time.Millisecond)
			if runtime.scroll.Y < 60 || state.Value.Value != "0" || !state.Open {
				t.Fatalf("captured drag did not scroll without choosing: scroll %.1f, state %+v", runtime.scroll.Y, state)
			}
			if releaseOnArrow {
				r.Release(x, y)
				if !state.Open || state.Value.Value != "0" {
					t.Fatalf("arrow release hit a covered row: %+v", state)
				}
				return
			}
			panel = runtime.panelBox
			for _, row := range runtime.geometry {
				if row.box.Y >= panel.Y+24 && row.box.Y+row.box.H <= panel.Y+panel.H-24 {
					rx, ry := row.box.X+20, row.box.Y+row.box.H/2
					r.Move(rx, ry)
					r.Release(rx, ry)
					if state.Open || state.Value.Value != row.value {
						t.Fatalf("release after scrolling did not choose %s: %+v", row.value, state)
					}
					return
				}
			}
			t.Fatal("no row remained fully visible between the arrows")
		})
	}
}

func TestSelectSourceNoEditorMultipleAndIndependentSlots(t *testing.T) {
	state := SelectState{}
	changes := 0
	closeOnChange := false
	var submitted []string
	var derivedValues []string
	var scope *SelectScope
	r := tester(func(c *ui.Context) {
		SelectRoot(c, &state, SelectRootProps{Options: selectSourceOptions(3), Multiple: true, OnValuesChange: func(_ []string, _ *SelectChange) {
			changes++
			if closeOnChange {
				state.Open = false
			}
		}}, func(b *SelectScope) {
			scope = b
			ui.Row(c).Children(func() {
				b.Trigger(c, SelectTriggerProps{Label: "Fruit"}, func() {
					b.Value(c, SelectValueProps{Placeholder: "Choose fruits"}, func(v SelectValueView) { ui.Text(c, fmt.Sprintf("%d selected", len(v.Values))) })
				}).Width(200)
				if Button(c, "Submit", ButtonProps{}).Clicked() {
					state.Values = []string{"2"}
					submitted = b.FormValues()
				}
			})
			b.Content(c, SelectContentProps{}, func() {
				b.List(c, SelectListProps{Label: "Fruits"}, func() { b.Group(c, "Fresh", func() { b.Collection(c, nil) }) })
				b.ScrollUpButton(c)
				b.ScrollDownButton(c)
			})
		})
		// Like the calendar caption, this binding is reconstructed on every
		// build. Convenience widgets retain their native identity independently
		// of that temporary address; Changed publishes the derived values.
		derived := slices.Clone(derivedValues)
		if MultiSelect(c, &derived, SelectProps{Label: "Derived selection", Options: selectSourceOptions(3)}).Changed() {
			derivedValues = slices.Clone(derived)
		}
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
	list, ok := r.AccessByRole(ui.RoleListBox, "Fruits")
	if !ok || !list.Multiselectable {
		t.Fatalf("missing multiple listbox %+v", list)
	}
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeySpace)
	r.Frame()
	if !state.Open || !slices.Equal(state.Values, []string{"0", "1"}) || changes != 2 {
		t.Fatalf("multi selection %+v calls%d", state, changes)
	}
	if !selectSourceOption(t, r, "Item 00").Selected || !selectSourceOption(t, r, "Item 01").Selected {
		t.Fatal("actual selected options not exposed")
	}
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if !slices.Equal(state.Values, []string{"1"}) || changes != 3 {
		t.Fatalf("toggle %+v calls%d", state, changes)
	}
	closeOnChange = true
	item := selectSourceOption(t, r, "Item 02")
	r.ClickAt(item.Bounds.X+8, item.Bounds.Y+item.Bounds.H/2)
	r.Frame()
	if state.Open {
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
	r.Frame()
	defer func() {
		if recover() == nil {
			t.Fatal("expired scope accepted form access")
		}
	}()
	scope.FormValues()
}

func TestSelectRichVisualsKeepNativeInputAndAccessibility(t *testing.T) {
	state := SelectState{}
	var valueBox, itemBox ui.Rect
	var activation, requests int
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{
			Root: SelectRootProps{Options: []Option{{Value: "a", Label: "Apple", Description: "Picked today"}},
				OnValueChange: func(SelectSelection, *SelectChange) { requests++ }},
			Trigger: SelectTriggerProps{Label: "Fruit"},
			ValueContent: func(child *ui.Context, _ SelectValueView) {
				ui.Button(child, "Value decoration").OnClick(func() { activation++ }).Draw(func(_ *ui.Painter, rect ui.Rect) { valueBox = rect })
			},
			ItemContent: func(child *ui.Context, _ Option) {
				ui.Button(child, "Option decoration").OnClick(func() { activation++ }).Draw(func(_ *ui.Painter, rect ui.Rect) { itemBox = rect })
			},
		}).Width(240)
		ui.Button(c, "Next control")
	})
	r.Key(0, ui.KeyTab)
	if !r.Focused("Fruit") {
		t.Fatal("the native trigger did not receive focus")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Next control") {
		t.Error("the custom value added a Tab stop")
	}
	r.ClickAt(valueBox.X+valueBox.W/2, valueBox.Y+valueBox.H/2)
	if !state.Open {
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
	r.ClickAt(itemBox.X+itemBox.W/2, itemBox.Y+itemBox.H/2)
	if state.Open || state.Value != (SelectSelection{"a", true}) || requests != 1 || activation != 0 {
		t.Errorf("clicking the decoration did not select the option exactly once: state=%+v requests=%d decoration activations=%d", state, requests, activation)
	}
}

func TestSelectValueKeepsItsImplicitTriggerName(t *testing.T) {
	state := SelectState{}
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{Placeholder: "Choose a fruit",
			Root: SelectRootProps{Options: []Option{{Value: "a", Label: "Apple"}}},
		})
	})
	if node, ok := r.AccessByRole(ui.RoleComboBox, "Choose a fruit"); !ok || node.Value != "Choose a fruit" {
		t.Fatalf("the placeholder did not name and describe the value of the unlabeled trigger: %+v", node)
	}
	state.Value = SelectSelection{"a", true}
	r.Frame()
	if node, ok := r.AccessByRole(ui.RoleComboBox, "Apple"); !ok || node.Value != "Apple" {
		t.Fatalf("the selected value did not name the unlabeled trigger: %+v", node)
	}
}

func TestSelectFocusOutsideUpdatesTriggerAndListTogether(t *testing.T) {
	for _, layout := range []string{"side placed", "item aligned", "separate anchor"} {
		t.Run(layout, func(t *testing.T) {
			itemAligned := layout == "item aligned"
			var state SelectState
			var reasons []string
			var anchor ui.Handle
			moveFocus := false
			r := tester(func(c *ui.Context) {
				c.DisableAnimations()
				next := ui.Button(c, "Next field")
				if moveFocus {
					next.Focus()
				}
				content := SelectContentProps{AlignItemWithTrigger: &itemAligned}
				if layout == "separate anchor" {
					ui.Box(c).Height(2).Bind(&anchor)
					content.Anchor = &anchor
				}
				Field(c, FieldProps{Label: "Fruit", Description: "Choose a fruit in season", Error: "A fruit is required"}, func() ui.Element {
					var trigger ui.Element
					SelectRoot(c, &state, SelectRootProps{
						Options: []Option{{Value: "a", Label: "Apple"}},
						OnOpenChange: func(open bool, e *SelectChange) {
							if !open {
								reasons = append(reasons, e.Reason)
							}
						},
					}, func(b *SelectScope) {
						trigger = b.Trigger(c, SelectTriggerProps{}, func() {
							b.Value(c, SelectValueProps{Placeholder: "Choose"}, nil)
						})
						b.Content(c, content, func() {
							b.List(c, SelectListProps{Label: "Available fruit"}, func() { b.Collection(c, nil) })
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
			moveFocus = true
			r.Frame()
			trigger, _ = r.AccessByRole(ui.RoleComboBox, "Fruit")
			_, listVisible := r.AccessByRole(ui.RoleListBox, "Available fruit")
			if state.Open || trigger.Expanded || len(trigger.Controls) != 0 || listVisible || !r.Focused("Next field") || !slices.Equal(reasons, []string{"focus-out"}) {
				t.Errorf("focus moved out without a matching closed trigger/list: open=%t expanded=%t controls=%v list visible=%t reasons=%v", state.Open, trigger.Expanded, trigger.Controls, listVisible, reasons)
			}
		})
	}
}

func TestSelectSourceMenuProfilePreservesMeasuredItem(t *testing.T) {
	state := SelectState{}
	var runtime *selectRuntime
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		theme.MenuScope(c, theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInvertedTranslucent, InvertedTokens: theme.Preset("blue", true)}).Fill().Padding(20).Gap(20).Children(func() {
			ui.Box(c).Height(36)
			SelectRoot(c, &state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
				runtime = b.f.s
				b.Trigger(c, SelectTriggerProps{Label: "Profile"}, nil)
				b.Content(c, SelectContentProps{}, func() {
					b.List(c, SelectListProps{}, func() {
						b.Group(c, "", func() {
							b.Item(c, "go", SelectItemProps{}, func() { ui.Box(c).Size(16, 16).Background(ui.RGB(255, 0, 0)) })
						})
					})
				})
			})
		})
	}, 400, 320)
	selectSourceOpen(t, r, "Profile")
	if area := menuRedArea(r.Image()); area < 250 {
		t.Fatalf("measured item clipped: area%d panel%+v items%+v content%v alignment%v,%v/%v", area, runtime.panelBox, runtime.geometry, runtime.contentHeight, runtime.alignX, runtime.alignY, runtime.alignHeight)
	}
}

func TestSelectSourceLegacyProfileAfterCombobox(t *testing.T) {
	value, query, selected := ComboboxValue{}, "", ""
	var box ui.Rect
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		theme.MenuScope(c, theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInvertedTranslucent, InvertedTokens: theme.Preset("blue", true)}).Fill().Padding(20).Gap(20).Children(func() {
			ComboboxWith(c, &value, &query, ComboboxWithProps{Label: "Combo", AutoHighlight: true, Options: []Option{{Value: "go", Label: "Go"}}})
			Select(c, &selected, SelectProps{Label: "Legacy", Options: []Option{{Value: "go", Label: "Go"}}, ItemContent: func(c *ui.Context, _ Option) {
				ui.Box(c).Size(16, 16).Background(ui.RGB(255, 0, 0)).Draw(func(_ *ui.Painter, b ui.Rect) { box = b })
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
		option, _ := r.AccessByRole(ui.RoleOption, "Go")
		list, _ := r.AccessByRole(ui.RoleListBox, "")
		trigger, _ := r.AccessByRole(ui.RoleComboBox, "Legacy")
		t.Fatalf("legacy clipped area%d box%+v option%+v list%+v trigger%+v", area, box, option.Bounds, list.Bounds, trigger.Bounds)
	}
}

func TestSelectSourceLargeListRevealAndHoverArrows(t *testing.T) {
	state := SelectState{Value: SelectSelection{"80", true}}
	falseValue := false
	var scroll ui.ScrollState
	var runtime *selectRuntime
	r := tester(func(c *ui.Context) {
		SelectRoot(c, &state, SelectRootProps{Options: selectSourceOptions(100)}, func(b *SelectScope) {
			runtime = b.f.s
			b.Trigger(c, SelectTriggerProps{Label: "Large"}, nil).Width(180)
			b.Content(c, SelectContentProps{AlignItemWithTrigger: &falseValue, MaxHeight: 180}, func() {
				b.List(c, SelectListProps{Scroll: &scroll}, func() { b.Group(c, "", func() { b.Collection(c, nil) }) })
				b.ScrollUpButton(c)
				b.ScrollDownButton(c)
			})
		})
	})
	selectSourceOpen(t, r, "Large")
	r.Advance(120 * time.Millisecond)
	r.Frame()
	n := selectSourceOption(t, r, "Item 80")
	list, _ := r.AccessByRole(ui.RoleListBox, "")
	if scroll.Y <= 0 || n.Bounds.Y < list.Bounds.Y || n.Bounds.Y+n.Bounds.H > list.Bounds.Y+list.Bounds.H {
		t.Fatalf("selected item not revealed item%+v list%+v scroll%+v", n.Bounds, list.Bounds, scroll)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	before := scroll.Y
	p := runtime.panelBox
	r.Move(p.X+p.W/2, p.Y+p.H-12)
	r.Advance(90 * time.Millisecond)
	r.Frame()
	if scroll.Y <= before || runtime.hasActive {
		t.Fatalf("hover arrow did not scroll one item/clear highlight: before%v after%v active%v", before, scroll.Y, runtime.hasActive)
	}
	r.Key(0, ui.KeyHome)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if first := selectSourceOption(t, r, "Item 00"); !first.Focused || !runtime.hasActive || scroll.Y != 0 {
		t.Fatalf("the parked pointer over the down arrow reclaimed Home: item=%+v scroll=%v active=%v", first, scroll.Y, runtime.hasActive)
	}
	r.Move(p.X+p.W/2+12, p.Y+p.H-12)
	r.Advance(90 * time.Millisecond)
	if scroll.Y <= 0 || runtime.hasActive {
		t.Fatalf("pointer motion did not resume scrolling: scroll=%v active=%v", scroll.Y, runtime.hasActive)
	}
	r.Move(p.X+p.W/2, p.Y+12)
	r.Key(0, ui.KeyEnd)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if last := selectSourceOption(t, r, "Item 99"); !last.Focused || last.Offscreen || scroll.Y != scroll.MaxY {
		t.Fatalf("the parked pointer over the up arrow reclaimed End: item=%+v scroll=%v", last, scroll)
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Value != (SelectSelection{"99", true}) || state.Open {
		t.Fatalf("End choose %+v", state)
	}
}

func TestSelectSourcePointerMoveFocusesEnabledOption(t *testing.T) {
	state := SelectState{Value: SelectSelection{"0", true}}
	options := selectSourceOptions(4)
	options[2].Disabled = true
	ordinaryPlacement := false
	r := tester(func(c *ui.Context) {
		c.DisableAnimations()
		SelectWith(c, &state, SelectWithProps{
			Root:    SelectRootProps{Options: options},
			Trigger: SelectTriggerProps{Label: "Choose item"},
			Content: SelectContentProps{AlignItemWithTrigger: &ordinaryPlacement},
		}).Width(180)
	})
	selectSourceOpen(t, r, "Choose item")
	for _, step := range []struct{ hovered, focused string }{
		{"Item 01", "Item 01"},
		{"Item 02", "Item 01"},
		{"Item 03", "Item 03"},
	} {
		bounds := selectSourceOption(t, r, step.hovered).Bounds
		r.Move(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
		if !selectSourceOption(t, r, step.focused).Focused || state.Value.Value != "0" || !state.Open {
			t.Fatalf("moving over %s did not leave the expected focus on %s with the original selection: %+v",
				step.hovered, step.focused, state)
		}
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	if !selectSourceOption(t, r, "Item 00").Focused {
		t.Fatal("keyboard navigation did not take over from the parked pointer")
	}
	bounds := selectSourceOption(t, r, "Item 03").Bounds
	r.Move(bounds.X+bounds.W/2+4, bounds.Y+bounds.H/2)
	r.Key(0, ui.KeyEnter)
	if state.Open || state.Value != (SelectSelection{"3", true}) {
		t.Fatalf("Enter did not select the pointer-focused option: %+v", state)
	}
}

func TestSelectSourceClosedTypeaheadDisabledAndComposition(t *testing.T) {
	state := SelectState{Value: SelectSelection{"a", true}}
	options := []Option{{Value: "a", Label: "Apple"}, {Value: "ap", Label: "Apricot", Disabled: true}, {Value: "b", Label: "Blueberry"}, {Value: "bl", Label: "Blackberry"}, {Value: "n", Label: "New York"}}
	readOnly, disabled := false, false
	calls := 0
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{Root: SelectRootProps{Options: options, ReadOnly: readOnly, Disabled: disabled, OnValueChange: func(_ SelectSelection, _ *SelectChange) { calls++ }}, Trigger: SelectTriggerProps{Label: "Typeahead"}}).Width(200)
	})
	n, _ := r.AccessByRole(ui.RoleComboBox, "Typeahead")
	r.ClickAt(n.Bounds.X+8, n.Bounds.Y+n.Bounds.H/2)
	r.Key(0, ui.KeyEscape)
	r.Type("b")
	r.Type("l")
	r.Frame()
	if state.Value.Value != "b" || state.Open || calls != 2 {
		t.Fatalf("closed prefix selected/opened incorrectly %+v calls%d", state, calls)
	}
	r.Advance(760 * time.Millisecond)
	r.Type("b")
	r.Frame()
	if state.Value.Value != "bl" {
		t.Fatalf("750ms prefix reset/cycle selected %+v", state)
	}
	r.Advance(760 * time.Millisecond)
	r.Type("a")
	r.Frame()
	if state.Value.Value != "a" {
		t.Fatalf("closed typeahead selected disabled Apricot: %+v", state)
	}
	old := calls
	r.Advance(760 * time.Millisecond)
	r.Compose("Bl", 2)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Open || calls != old || state.Value.Value != "a" {
		t.Fatal("IME preedit/Enter activated the no-editor trigger")
	}
	r.Type("Bl")
	r.Frame()
	if state.Value.Value != "b" || state.Open {
		t.Fatalf("IME commit failed source typeahead %+v", state)
	}
	readOnly = true
	r.Frame()
	old = calls
	r.Type("n")
	r.Key(0, ui.KeyDown)
	r.Frame()
	if state.Open || calls != old {
		t.Fatal("readonly trigger changed")
	}
	readOnly = false
	disabled = true
	r.Frame()
	r.Type("a")
	r.Key(0, ui.KeyDown)
	r.Frame()
	if state.Open || calls != old {
		t.Fatal("disabled trigger changed")
	}
	// Base deliberately permits focus on an aria-disabled option after open,
	// while its initial arrow opening and closed typeahead skip it.
	disabled = false
	state.Value = SelectSelection{"a", true}
	r.Frame()
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyDown)
	r.Frame()
	if n := selectSourceOption(t, r, "Apricot"); !n.Focused || !n.Disabled {
		t.Fatalf("source disabled focus contract %+v", n)
	}
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Value.Value != "a" || !state.Open {
		t.Fatal("disabled focused item committed")
	}
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Value.Value != "n" || state.Open {
		t.Fatalf("source non-loop end %+v", state)
	}

	// A custom native trigger keeps one half-opacity disabled layer, while
	// both explicit and ancestor disablement still reject real native input.
	var pixelState SelectState
	explicit, inherited := false, false
	pixelTester := ui.NewTester(func(c *ui.Context) {
		tokens := theme.Preset("blue", false)
		theme.Scope(c, tokens).Fill().Padding(20).Background(ui.RGB(0, 0, 0)).Children(func() {
			ui.Column(c).Disabled(inherited).Children(func() {
				SelectRoot(c, &pixelState, SelectRootProps{Options: selectSourceOptions(2), Disabled: explicit}, func(b *SelectScope) {
					b.Trigger(c, SelectTriggerProps{Label: "Disabled pixels", Render: func(current *ui.Context) ui.Element {
						return ui.ButtonBase(current).Size(180, 36).Background(ui.RGB(255, 255, 255)).Border(0, ui.Transparent).FocusRing(false)
					}}, nil)
					b.Content(c, SelectContentProps{}, func() {
						b.List(c, SelectListProps{}, func() { b.Group(c, "", func() { b.Collection(c, nil) }) })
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
			t.Fatalf("explicit=%v inherited=%v pixel=%v want=%d", explicit, inherited, p, want)
		}
		if want == 128 {
			if !a.Disabled {
				t.Fatal("disabled trigger lost its native disabled state")
			}
			pixelTester.ClickAt(a.Bounds.X+8, a.Bounds.Y+a.Bounds.H/2)
			pixelTester.Key(0, ui.KeyDown)
			pixelTester.Frame()
			if pixelState.Open || pixelState.Value.Valid {
				t.Fatal("disabled native trigger accepted pointer or keyboard input")
			}
		}
	}
	assertPixels(255)
	explicit = true
	pixelTester.Frame()
	assertPixels(128)
	explicit, inherited = false, true
	pixelTester.Frame()
	assertPixels(128)
}

func TestSelectTypeaheadTreatsSpaceAsPartOfThePrefix(t *testing.T) {
	for _, open := range []bool{false, true} {
		t.Run(fmt.Sprint(open), func(t *testing.T) {
			state := SelectState{Open: open}
			choices := []Option{{Value: "newcastle", Label: "Newcastle"}, {Value: "disabled", Label: "New York", Disabled: true},
				{Value: "nz", Label: "New Zealand"}, {Value: "ny", Label: "New York Harbor"}}
			var events []string
			r := tester(func(c *ui.Context) {
				SelectWith(c, &state, SelectWithProps{
					Root: SelectRootProps{Options: choices, OnValueChange: func(value SelectSelection, _ *SelectChange) {
						events = append(events, value.Value)
					}},
					Trigger: SelectTriggerProps{Label: "City"},
				}).Width(180)
			})
			if !open {
				r.Key(0, ui.KeyTab)
			}
			r.Type("new")
			if !open && !slices.Equal(events, []string{"newcastle"}) {
				t.Errorf("one text commit delivered multiple selections: %v", events)
			}
			r.TypeKey(0, ui.KeySpace, " ")
			r.Type("y")
			if state.Open != open {
				t.Fatalf("Space activated the select during typeahead: %+v", state)
			}
			if open {
				if !selectSourceOption(t, r, "New York Harbor").Focused || len(events) != 0 {
					t.Fatal("typing did not focus the enabled multiword option without committing")
				}
				r.Key(0, ui.KeyEnter)
			}
			if state.Open || state.Value != (SelectSelection{"ny", true}) {
				t.Fatalf("multiword prefix did not select the enabled match: %+v", state)
			}
		})
	}
}

func TestSelectTypeaheadUsesCurrentKeysAndResetsOnFocusLeave(t *testing.T) {
	state := SelectState{Value: SelectSelection{"alpha", true}}
	options := []Option{{Value: "alpha", Label: "Alpha"}, {Value: "", Label: "Bali"}, {Value: "boston", Label: "Boston"},
		{Value: "berlin", Label: "Berlin"}, {Value: "istanbul", Label: "Istanbul"}, {Value: "izmir", Label: "İzmir"}}
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{Root: SelectRootProps{Options: options}, Trigger: SelectTriggerProps{Label: "City"}})
		ui.Button(c, "Following action")
	})
	r.Key(0, ui.KeyTab)
	r.Type("b")
	if state.Value != (SelectSelection{"", true}) {
		t.Fatalf("empty option identity did not match: %+v", state.Value)
	}
	options = append(append([]Option{}, options[1:3]...), options[0], options[3], options[4], options[5])
	r.Frame()
	r.Type("b")
	if state.Value.Value != "boston" {
		t.Errorf("cycling used the old row index after reordering: %+v", state.Value)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Following action") {
		t.Fatal("focus did not leave the trigger")
	}
	r.Key(ui.Shift, ui.KeyTab)
	r.Type("İ")
	if state.Value.Value != "izmir" || state.Open {
		t.Errorf("returning focus kept an old prefix or lost Unicode casing: %+v", state)
	}
}

func TestSelectKeyboardUsesCurrentRenderedOptions(t *testing.T) {
	for _, mode := range []string{"catalog", "manual"} {
		t.Run(mode, func(t *testing.T) {
			var state SelectState
			var options []Option
			if mode == "catalog" {
				options = []Option{{Value: "Apple"}, {Value: "Banana"}, {Value: "Cherry"}, {Value: "Dates"}}
			}
			order := []string{"Banana", "Apple", "Cherry", "Dates"}
			disabled := ""
			calls := 0
			r := tester(func(c *ui.Context) {
				SelectRoot(c, &state, SelectRootProps{Options: options, OnValueChange: func(SelectSelection, *SelectChange) { calls++ }}, func(s *SelectScope) {
					s.Trigger(c, SelectTriggerProps{Label: "Fruit"}, nil)
					s.Content(c, SelectContentProps{}, func() {
						s.List(c, SelectListProps{Label: "Fruit options"}, func() {
							for _, name := range order {
								s.Item(c, name, SelectItemProps{Disabled: name == disabled}, nil)
							}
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
			disabled = "Apple"
			r.Key(0, ui.KeyEnter)
			if n := selectSourceOption(t, r, "Apple"); !n.Disabled || !n.Focused || calls != 0 || state.Value.Valid || !state.Open {
				t.Fatal("a newly disabled row was accepted or lost its native disabled-focus semantics")
			}
			r.Key(0, ui.KeyDown)
			if n := selectSourceOption(t, r, "Cherry"); !n.Focused {
				t.Fatal("could not move on from the disabled row")
			}
			order = []string{"Banana", "Apple", "Dates", "Cherry"}
			r.Frame()
			if n := selectSourceOption(t, r, "Cherry"); !n.Focused || n.PosInSet != 4 {
				t.Fatal("reordering lost the current option's focus or position")
			}
			order = []string{"Banana", "Apple", "Cherry", "Dates"}
			r.Frame()
			order = []string{"Banana", "Apple", "Dates"}
			r.Key(0, ui.KeyEnter)
			if n := selectSourceOption(t, r, "Dates"); !n.Focused || calls != 0 || state.Value.Valid || !state.Open {
				t.Fatal("a removed row was accepted or did not give focus to its neighbor")
			}
			order = nil
			r.Frame()
			if !state.Open {
				t.Fatal("an empty open list dismissed itself after losing the focused item")
			}
			order = []string{"Banana", "Dates"}
			r.Frame()
			if n := selectSourceOption(t, r, "Banana"); !n.Focused {
				t.Fatal("the repopulated list did not regain row focus")
			}
			r.Key(0, ui.KeyEnter)
			if state.Value != (SelectSelection{Value: "Banana", Valid: true}) || state.Open || calls != 1 || !r.Focused("Fruit") {
				t.Fatalf("the replacement selection did not commit once and return focus: %+v calls=%d", state, calls)
			}
		})
	}
}

func TestSelectKeepsFocusWhenTheActiveOptionChangesGroups(t *testing.T) {
	for _, manual := range []bool{false, true} {
		t.Run(fmt.Sprintf("manual=%t", manual), func(t *testing.T) {
			state := SelectState{}
			group := "Fruit basket"
			requests := 0
			r := tester(func(c *ui.Context) {
				root := SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}
				trigger := SelectTriggerProps{Label: "Fruit"}
				if manual {
					SelectRoot(c, &state, root, func(s *SelectScope) {
						s.Trigger(c, trigger, nil)
						s.Content(c, SelectContentProps{}, func() {
							s.List(c, SelectListProps{}, func() {
								s.Item(c, "Apple", SelectItemProps{}, nil)
								s.Group(c.Key(group), group, func() { s.Item(c, "Banana", SelectItemProps{}, nil) })
							})
						})
					})
				} else {
					root.Options = []Option{{Value: "Apple", Group: "Fruit basket"}, {Value: "Banana", Group: group}}
					SelectWith(c, &state, SelectWithProps{Root: root, Trigger: trigger})
				}
				ui.Button(c, "Next control")
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyDown)
			if !selectSourceOption(t, r, "Banana").Focused {
				t.Fatal("initial option did not receive focus")
			}
			group = "Tropical fruit"
			r.Frame()
			row := selectSourceOption(t, r, "Banana")
			if !row.Focused || row.PosInSet != 2 || !state.Open || requests != 0 {
				t.Fatalf("regrouping lost focus or changed selection: focused=%t position=%d open=%t requests=%d", row.Focused, row.PosInSet, state.Open, requests)
			}
			r.Key(0, ui.KeyEnter)
			if state.Value != (SelectSelection{"Banana", true}) || state.Open || requests != 1 || !r.Focused("Fruit") {
				t.Fatalf("regrouped option did not commit exactly once: state=%+v requests=%d", state, requests)
			}
			r.Key(0, ui.KeyDown)
			group = "Another group"
			r.Key(0, ui.KeyTab)
			if state.Open || !r.Focused("Next control") || requests != 1 {
				t.Fatalf("regrouping overrode an intentional focus move: state=%+v requests=%d", state, requests)
			}
		})
	}
}

func TestSelectRechecksContainingGroupBeforeConfirming(t *testing.T) {
	for _, pointer := range []bool{false, true} {
		t.Run(fmt.Sprintf("pointer=%t", pointer), func(t *testing.T) {
			state := SelectState{Open: true, Value: SelectSelection{"Apple", true}}
			disabled, requests := false, 0
			r := tester(func(c *ui.Context) {
				SelectRoot(c, &state, SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}, func(s *SelectScope) {
					s.Trigger(c, SelectTriggerProps{Label: "Fruit"}, nil)
					s.Content(c, SelectContentProps{}, func() {
						s.List(c, SelectListProps{}, func() {
							s.Item(c, "Apple", SelectItemProps{}, nil)
							s.Group(c, "Tropical fruit", func() { s.Item(c, "Banana", SelectItemProps{}, nil) }).Disabled(disabled)
						})
					})
				})
			})
			if pointer {
				row := selectSourceOption(t, r, "Banana").Bounds
				x, y := row.X+12, row.Y+row.H/2
				r.Press(x, y)
				disabled = true
				r.Release(x, y)
			} else {
				r.Key(0, ui.KeyDown)
				disabled = true
				r.Key(0, ui.KeyEnter)
			}
			if !state.Open || state.Value.Value != "Apple" || requests != 0 {
				t.Fatalf("current group disable did not block confirmation: state=%+v requests=%d", state, requests)
			}
			disabled = false
			r.Frame()
			if err := r.Click("Banana"); err != nil {
				t.Fatal(err)
			}
			if state.Open || state.Value.Value != "Banana" || requests != 1 {
				t.Fatalf("re-enabled group did not accept one new selection: state=%+v requests=%d", state, requests)
			}
		})
	}
}

func TestSelectNavigationUsesCurrentGroupAvailability(t *testing.T) {
	state := SelectState{Value: SelectSelection{"Apple", true}}
	disabled, requests := false, 0
	r := tester(func(c *ui.Context) {
		SelectRoot(c, &state, SelectRootProps{OnValueChange: func(SelectSelection, *SelectChange) { requests++ }}, func(s *SelectScope) {
			s.Trigger(c, SelectTriggerProps{Label: "Fruit"}, nil)
			s.Content(c, SelectContentProps{}, func() {
				s.List(c, SelectListProps{}, func() {
					s.Item(c, "Apple", SelectItemProps{}, nil)
					s.Group(c, "Seasonal fruit", func() { s.Item(c, "Blackberry", SelectItemProps{}, nil) }).Disabled(disabled)
					s.Item(c, "Blueberry", SelectItemProps{}, nil)
				})
			})
		})
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyDown)
	if !selectSourceOption(t, r, "Apple").Focused {
		t.Fatal("setup did not focus the selected row")
	}
	disabled = true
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
	disabled = false
	r.Frame()
	disabled = true
	r.Type("bl")
	if state.Open || state.Value.Value != "Blueberry" || requests != 1 {
		t.Fatalf("closed typeahead did not use the current group: state=%+v requests=%d", state, requests)
	}
	disabled = false
	r.Frame()
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyUp)
	if !selectSourceOption(t, r, "Blackberry").Focused {
		t.Fatal("the re-enabled group did not receive keyboard focus")
	}
	disabled = true
	r.Frame()
	if !selectSourceOption(t, r, "Blueberry").Focused || requests != 1 {
		t.Fatal("disabling the focused group did not move focus to its available neighbor")
	}
}

func TestSelectRechecksCurrentAvailabilityBeforeQueuedTriggerInput(t *testing.T) {
	for _, mode := range []string{"root", "read-only", "trigger", "ancestor"} {
		for _, input := range []string{"open", "typeahead"} {
			t.Run(mode+"/"+input, func(t *testing.T) {
				state := SelectState{Value: SelectSelection{"a", true}}
				blocked := false
				openRequests, valueRequests := 0, 0
				r := tester(func(c *ui.Context) {
					ui.Column(c).Disabled(blocked && mode == "ancestor").Children(func() {
						SelectWith(c, &state, SelectWithProps{
							Root: SelectRootProps{
								Options:       []Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}},
								Disabled:      blocked && mode == "root",
								ReadOnly:      blocked && mode == "read-only",
								OnOpenChange:  func(bool, *SelectChange) { openRequests++ },
								OnValueChange: func(SelectSelection, *SelectChange) { valueRequests++ },
							},
							Trigger: SelectTriggerProps{Label: "Fruit", Disabled: blocked && mode == "trigger"},
						})
					})
				})
				r.Key(0, ui.KeyTab)
				if !r.Focused("Fruit") {
					t.Fatal("initial trigger did not receive focus")
				}
				blocked = true
				// Deliver the event against the last painted, enabled trigger.
				if input == "open" {
					r.Key(0, ui.KeyDown)
				} else {
					r.Type("b")
				}
				if state.Open || state.Value != (SelectSelection{"a", true}) || openRequests != 0 || valueRequests != 0 {
					t.Fatalf("queued input bypassed current availability: state=%+v open requests=%d value requests=%d", state, openRequests, valueRequests)
				}
				blocked = false
				r.Frame()
				if state.Open || state.Value.Value != "a" || openRequests != 0 || valueRequests != 0 {
					t.Fatal("re-enabling replayed the discarded input")
				}
				if !r.Focused("Fruit") {
					r.Key(0, ui.KeyTab)
				}
				r.Type("b")
				if state.Value.Value != "b" || openRequests != 0 || valueRequests != 1 {
					t.Fatalf("re-enabled trigger did not accept fresh input: state=%+v open requests=%d value requests=%d", state, openRequests, valueRequests)
				}
			})
		}
	}
}

func TestSelectCanceledDismissalKeepsActiveRowFocused(t *testing.T) {
	state := SelectState{Open: true, Value: SelectSelection{"a", true}}
	options := []Option{{Value: "a", Label: "Apple"}, {Value: "b", Label: "Banana"}}
	var reasons []string
	cancel := true
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{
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
		ui.Button(c, "Following action")
	})
	r.Key(0, ui.KeyDown)
	if !selectSourceOption(t, r, "Banana").Focused {
		t.Fatal("Down did not move to the unselected option")
	}
	for i, key := range []ui.Key{ui.KeyEscape, ui.KeyTab, ui.KeyEnter} {
		r.Key(0, key)
		if !state.Open || !selectSourceOption(t, r, "Banana").Focused || len(reasons) != i+1 {
			t.Errorf("canceled %v moved focus, closed the list or replayed dismissal: open=%t reasons=%v", key, state.Open, reasons)
		}
	}
	if state.Value != (SelectSelection{"b", true}) {
		t.Fatal("canceling dismissal also blocked the accepted selection")
	}
	cancel = false
	r.Key(0, ui.KeyEscape)
	if state.Open || !r.Focused("Fruit") || !slices.Equal(reasons, []string{"escape-key", "focus-out", "item-press", "escape-key"}) {
		t.Fatalf("accepted Escape did not close once and restore focus: open=%t reasons=%v", state.Open, reasons)
	}
}

func TestSelectCanceledTabKeepsEmptyListFocused(t *testing.T) {
	state := SelectState{Open: true}
	requests := 0
	r := tester(func(c *ui.Context) {
		SelectWith(c, &state, SelectWithProps{
			Root: SelectRootProps{Options: []Option{}, OnOpenChange: func(open bool, e *SelectChange) {
				if !open {
					requests++
					e.Cancel()
				}
			}},
			Trigger: SelectTriggerProps{Label: "Fruit"},
			Content: SelectContentProps{Style: func(panel ui.Element) { panel.Label("Fruit panel") }},
		})
		ui.Button(c, "Following action")
	})
	if !r.Focused("Fruit panel") {
		t.Fatal("the empty list did not receive initial focus")
	}
	r.Key(0, ui.KeyTab)
	if !state.Open || !r.Focused("Fruit panel") || requests != 1 {
		t.Fatalf("canceled Tab did not leave focus on the empty list: open=%t requests=%d", state.Open, requests)
	}
}

func TestSelectSourceControlledCancellationTabAndMount(t *testing.T) {
	state := SelectState{}
	show, cancelOpen, cancelValue := true, true, true
	version := 1
	calls := []int{}
	var runtime, old *selectRuntime
	var expired *SelectScope
	manualDisabled := false
	r := tester(func(c *ui.Context) {
		Button(c, "Before", ButtonProps{})
		if show {
			v := version
			SelectRoot(c, &state, SelectRootProps{OnOpenChange: func(_ bool, e *SelectChange) {
				if cancelOpen {
					e.Cancel()
				}
			}, OnValueChange: func(_ SelectSelection, e *SelectChange) {
				calls = append(calls, v)
				if cancelValue {
					e.Cancel()
				}
			}}, func(b *SelectScope) {
				runtime = b.f.s
				expired = b
				b.Trigger(c, SelectTriggerProps{Label: "Manual"}, nil)
				b.Content(c, SelectContentProps{}, func() {
					b.List(c, SelectListProps{Label: "Manual items"}, func() {
						b.Group(c, "Choices", func() {
							b.Item(c, "zero", SelectItemProps{Label: "Zero", Disabled: manualDisabled}, nil)
							b.Item(c, "one", SelectItemProps{Label: "One"}, nil)
						})
					})
				})
			})
		}
		Button(c, "After", ButtonProps{})
	})
	selectSourceOpen(t, r, "Manual")
	if state.Open {
		t.Fatal("open cancellation ignored")
	}
	cancelOpen = false
	selectSourceOpen(t, r, "Manual")
	r.Key(0, ui.KeyHome)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Value.Valid || state.Open || !slices.Equal(calls, []int{1}) {
		t.Fatalf("value cancellation/source close %+v calls%v", state, calls)
	}
	cancelValue = false
	version = 2
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	r.Key(0, ui.KeyEnd)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if state.Value != (SelectSelection{"one", true}) || !slices.Equal(calls, []int{1, 2}) {
		t.Fatalf("current frame callback %+v %v", state, calls)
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
	if state.Open || !after.Focused {
		names := []string{}
		for _, n := range r.AccessAll() {
			if n.Focused {
				names = append(names, n.Name)
			}
		}
		t.Fatalf("Tab did not leave popup to following control open%v after%v focus%v prior%v", state.Open, after.Focused, names, focusBefore)
	}
	selectSourceOpen(t, r, "Manual")
	r.Key(ui.Shift, ui.KeyTab)
	r.Frame()
	before, _ := r.AccessByRole(ui.RoleButton, "Before")
	if state.Open || !before.Focused {
		t.Fatalf("Shift+Tab did not leave before trigger open%v before%v", state.Open, before.Focused)
	}
	manualDisabled = true
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	if !selectSourceOption(t, r, "Zero").Disabled {
		t.Fatal("manual disabled metadata stale")
	}
	r.Key(0, ui.KeyEscape)
	manualDisabled = false
	r.Frame()
	selectSourceOpen(t, r, "Manual")
	if selectSourceOption(t, r, "Zero").Disabled {
		t.Fatal("manual disabled state latched from old frame")
	}
	r.Key(0, ui.KeyEscape)
	old = runtime
	show = false
	r.Frame()
	r.Frame()
	if !old.closed {
		t.Fatal("removed mount retained its runtime")
	}
	show = true
	r.Frame()
	if runtime == old || runtime.closed {
		t.Fatal("remount reused closed runtime")
	}
	for _, call := range []func(){func() { expired.FormValues() }, func() { expired.Value(nil, SelectValueProps{}, nil) }, func() { expired.Collection(nil, nil) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expired scope accepted a public slot")
				}
			}()
			call()
		}()
	}
}

func TestSelectSourceSidesLogicalAlignmentAndItemAlignment(t *testing.T) {
	falseValue := false
	for _, side := range []SelectSide{SelectSideTop, SelectSideBottom, SelectSideLeft, SelectSideRight, SelectSideInlineStart, SelectSideInlineEnd} {
		t.Run(string(side), func(t *testing.T) {
			state := SelectState{Open: true}
			var panel, trigger ui.Rect
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				ui.Box(c).Absolute().Left(300).Top(220).Children(func() {
					SelectRoot(c, &state, SelectRootProps{Options: selectSourceOptions(3)}, func(b *SelectScope) {
						tr := b.Trigger(c, SelectTriggerProps{Label: "Side"}, nil).Width(160)
						p := b.Content(c, SelectContentProps{Side: side, Align: SelectAlignStart, AlignItemWithTrigger: &falseValue, AlignOffset: 7}, func() { b.List(c, SelectListProps{}, func() { b.Group(c, "", func() { b.Collection(c, nil) }) }) })
						trigger = tr.LayoutBounds()
						if p.Valid() {
							panel = p.LayoutBounds()
						}
					})
				})
			}, 800, 600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.SetDirection(ui.RightToLeft)
			r.Frame()
			r.Frame()
			physical := comboPhysicalSide(ComboboxSide(side), ui.RightToLeft)
			if panel.W != trigger.W {
				t.Fatalf("anchor width panel%+v trigger%+v", panel, trigger)
			}
			switch physical {
			case ComboboxSideTop:
				if panel.Y+panel.H > trigger.Y-3 {
					t.Fatalf("top %+v %+v", panel, trigger)
				}
			case ComboboxSideBottom:
				if panel.Y < trigger.Y+trigger.H+3 {
					t.Fatalf("bottom %+v %+v", panel, trigger)
				}
			case ComboboxSideLeft:
				if panel.X+panel.W > trigger.X-3 {
					t.Fatalf("left %+v %+v", panel, trigger)
				}
			case ComboboxSideRight:
				if panel.X < trigger.X+trigger.W+3 {
					t.Fatalf("right %+v %+v", panel, trigger)
				}
			}
		})
	}
	state := SelectState{Value: SelectSelection{"2", true}, Open: true}
	var runtime *selectRuntime
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Box(c).Absolute().Left(150).Top(200).Children(func() {
			SelectRoot(c, &state, SelectRootProps{Options: selectSourceOptions(5)}, func(b *SelectScope) {
				runtime = b.f.s
				b.Trigger(c, SelectTriggerProps{Label: "Aligned"}, nil).Width(200)
				b.Content(c, SelectContentProps{}, func() { b.List(c, SelectListProps{}, func() { b.Group(c, "", func() { b.Collection(c, nil) }) }) })
			})
		})
	}, 600, 500)
	r.Frame()
	r.Frame()
	selected := selectSourceOption(t, r, "Item 02")
	if math.Abs(float64(selected.Bounds.Y+selected.Bounds.H/2-runtime.valueBox.Y-runtime.valueBox.H/2)) > 1.1 {
		t.Fatalf("selected row not aligned to actual value: item%+v value%+v", selected.Bounds, runtime.valueBox)
	}
	if runtime.motion.from != comboPoseShown || runtime.motion.to != comboPoseShown {
		t.Fatal("item-aligned source popup animated")
	}
}

func TestSelectSourceAlignedLongListExpandsAndPreservesNativeReveal(t *testing.T) {
	state := SelectState{Value: SelectSelection{"0", true}, Open: true}
	var runtime *selectRuntime
	var scroll ui.ScrollState
	var contentMaxHeight float32
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Box(c).Absolute().Left(160).Top(200).Children(func() {
			SelectRoot(c, &state, SelectRootProps{Options: selectSourceOptions(100)}, func(b *SelectScope) {
				runtime = b.f.s
				b.Trigger(c, SelectTriggerProps{Label: "Long aligned"}, nil).Width(180)
				b.Content(c, SelectContentProps{MaxHeight: contentMaxHeight}, func() {
					b.List(c, SelectListProps{Scroll: &scroll}, func() { b.Group(c, "", func() { b.Collection(c, nil) }) })
					b.ScrollUpButton(c)
					b.ScrollDownButton(c)
				})
			})
		})
	}, 600, 600)
	r.Frame()
	r.Frame()
	initial := runtime.alignHeight
	first := selectSourceOption(t, r, "Item 00")
	if math.Abs(float64(first.Bounds.Y+first.Bounds.H/2-runtime.valueBox.Y-runtime.valueBox.H/2)) > 1.1 {
		t.Fatalf("first item did not align: item%+v value%+v", first.Bounds, runtime.valueBox)
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	last := selectSourceOption(t, r, "Item 99")
	if last.Offscreen || scroll.Y <= 0 || runtime.alignHeight <= initial+20 || runtime.alignHeight > 580.5 {
		t.Fatalf("native reveal/expansion: last%+v scroll%v initial%v final%v", last.Bounds, scroll.Y, initial, runtime.alignHeight)
	}
	if p := runtime.panelBox; p.Y < 9.5 || p.Y+p.H > 590.5 || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H || scroll.Y < scroll.MaxY && last.Bounds.Y+last.Bounds.H > p.Y+p.H-24 {
		t.Fatalf("End left the aligned last row outside fitted panel/arrow gutters: item%+v panel%+v scroll%+v", last.Bounds, p, scroll)
	}
	// An active item may leave the viewport during ordinary user scrolling.
	// Extra frames must not turn the one-shot reveal into a scroll lock.
	before := scroll.Y
	p := runtime.panelBox
	r.Scroll(p.X+p.W/2, p.Y+p.H/2, 0, -120)
	r.Frame()
	scrolled := scroll.Y
	r.Frame()
	if scrolled >= before || scroll.Y != scrolled {
		t.Fatalf("active reveal absorbed manual scrolling: before%v user%v final%v", before, scrolled, scroll.Y)
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	// A live resize must replace the old measured cap and reveal only once.
	// The fixed trigger extends beyond this narrow window, so the popup must
	// also clamp its independent horizontal bounds before a real row click.
	r.SetSize(300, 360)
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	if p := runtime.panelBox; p.X < 4.5 || p.X+p.W > 295.5 || p.Y < 9.5 || p.Y+p.H > 350.5 || last.Offscreen || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H {
		t.Fatalf("live narrow/short resize retained an old popup pose: item%+v panel%+v scroll%+v", last.Bounds, p, scroll)
	}
	shrunkHeight := runtime.panelBox.H
	p = runtime.panelBox
	before = scroll.Y
	r.Scroll(p.X+p.W/2, p.Y+p.H/2, 0, -90)
	r.Frame()
	scrolled = scroll.Y
	r.Frame()
	if scrolled >= before || scroll.Y != scrolled {
		t.Fatalf("resize reveal absorbed later user scrolling: before%v user%v final%v", before, scrolled, scroll.Y)
	}
	r.Key(0, ui.KeyEnd)
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	r.ClickAt(last.Bounds.X+last.Bounds.W/2, last.Bounds.Y+last.Bounds.H/2)
	r.Frame()
	if state.Value.Value != "99" || state.Open {
		t.Fatalf("aligned long-list pointer choice %+v", state)
	}
	selectSourceOpen(t, r, "Long aligned")
	r.SetSize(600, 600)
	r.Frame()
	r.Frame()
	if p := runtime.panelBox; p.H <= shrunkHeight+100 || p.X < 4.5 || p.X+p.W > 595.5 || p.Y < 9.5 || p.Y+p.H > 590.5 {
		t.Fatalf("restoring window size did not recover a bounded expanded popup: %+v", p)
	}
	contentMaxHeight = 220
	r.Frame()
	r.Frame()
	last = selectSourceOption(t, r, "Item 99")
	if p := runtime.panelBox; p.H > 220.5 || last.Offscreen || last.Bounds.Y < p.Y || last.Bounds.Y+last.Bounds.H > p.Y+p.H {
		t.Fatalf("current Content.MaxHeight did not replace the measured cap: item%+v panel%+v", last.Bounds, p)
	}
	contentMaxHeight = 0
	r.Frame()
	r.Frame()
	if p := runtime.panelBox; p.H <= 320 || p.Y < 9.5 || p.Y+p.H > 590.5 {
		t.Fatalf("removing the current content cap did not recover bounded height: %+v", p)
	}
	r.Key(0, ui.KeyHome)
	r.Frame()
	r.Frame()
	first = selectSourceOption(t, r, "Item 00")
	if p := runtime.panelBox; p.Y < 9.5 || p.Y+p.H > 590.5 || first.Bounds.Y < p.Y || scroll.Y > 0 && first.Bounds.Y < p.Y+24 {
		t.Fatalf("Home left the first row under an arrow or outside the window: item%+v panel%+v scroll%+v", first.Bounds, p, scroll)
	}
	r.ClickAt(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+first.Bounds.H/2)
	r.Frame()
	if state.Value.Value != "0" || state.Open || !r.Focused("Long aligned") {
		t.Fatalf("aligned first-row pointer/focus return %+v", state)
	}
}

func TestSelectSourceAlignedListTracksHorizontalReflow(t *testing.T) {
	state := SelectState{Value: SelectSelection{"4", true}, Open: true}
	options := selectSourceOptions(30)
	var scroll ui.ScrollState
	direction := ui.LeftToRight
	left, width := float32(240), float32(200)
	var panelBox, valueBox ui.Rect
	var openingBox ui.Rect
	r := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Box(c).Absolute().Left(left).Top(190).Direction(direction).Children(func() {
			SelectRoot(c, &state, SelectRootProps{Options: options}, func(b *SelectScope) {
				var value, opening ui.Element
				b.Trigger(c, SelectTriggerProps{Label: "Live alignment"}, func() {
					b.Value(c, SelectValueProps{}, func(SelectValueView) { value = ui.Text(c, "Item 04").SingleLine() })
				}).Width(180)
				panel := b.Content(c, SelectContentProps{Width: width, MaxHeight: 160}, func() {
					b.List(c, SelectListProps{Scroll: &scroll}, func() {
						b.Group(c, "", func() {
							b.Collection(c, func(c *ui.Context, option Option, _ int) {
								item := b.Item(c, option.Value, SelectItemProps{}, func() {
									text := ui.Text(c, option.Label).SingleLine()
									if option.Value == "4" {
										opening = text
									}
								})
								if option.Value == "29" {
									// Keyboard focus can have a different inset from the opening row.
									item.PaddingStart(28)
								}
							})
						})
					})
					b.ScrollUpButton(c)
					b.ScrollDownButton(c)
				})
				if panel.Valid() {
					panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
						panelBox, valueBox, openingBox = panel.LayoutBounds(), value.LayoutBounds(), opening.LayoutBounds()
					})
				}
			})
		})
	}, 720, 500)
	checkEdges := func(stage string) {
		t.Helper()
		r.Frame()
		valueX, openingX := valueBox.X, openingBox.X
		if direction == ui.RightToLeft {
			valueX, openingX = valueBox.X+valueBox.W, openingBox.X+openingBox.W
		}
		if !state.Open || openingBox.W == 0 || math.Abs(float64(valueX-openingX)) > 1 {
			t.Errorf("%s: value and opening text differ by %.1f DIP (value %+v, opening %+v, panel %+v)", stage, valueX-openingX, valueBox, openingBox, panelBox)
		}
	}
	checkEdges("initial LTR")
	r.Key(0, ui.KeyEnd)
	r.Frame()
	before := scroll.Y
	r.Scroll(panelBox.X+panelBox.W/2, panelBox.Y+panelBox.H/2, 0, -100)
	r.Frame()
	manual := scroll.Y
	if manual <= 0 || manual >= before {
		t.Fatalf("manual scroll did not leave the active row: before %.1f, after %.1f", before, manual)
	}
	top, height := panelBox.Y, panelBox.H
	checkViewport := func(stage string) {
		t.Helper()
		if scroll.Y != manual || panelBox.Y != top || panelBox.H != height {
			t.Errorf("%s changed the viewport: scroll %.1f -> %.1f, top %.1f -> %.1f, height %.1f -> %.1f", stage, manual, scroll.Y, top, panelBox.Y, height, panelBox.H)
		}
		if r.FramePending() {
			t.Errorf("%s continued to request frames after placement settled", stage)
		}
	}
	direction = ui.RightToLeft
	checkEdges("switch nested scope to RTL")
	checkViewport("RTL switch")
	width = 264
	checkEdges("widen in RTL")
	checkViewport("popup width")
	left += 44
	checkEdges("move the trigger in RTL")
	checkViewport("trigger movement")
	direction = ui.LeftToRight
	checkEdges("switch nested scope back to LTR")
	checkViewport("LTR switch")
	r.SetSize(470, 500)
	r.Frame()
	if right := panelBox.X + panelBox.W; math.Abs(float64(right-465)) > 1 {
		t.Errorf("narrow window missed the right edge margin: panel %+v", panelBox)
	}
	checkViewport("narrow window")
	r.SetSize(720, 500)
	checkEdges("restore window width")
	checkViewport("restored window width")
}

func TestSelectSourceOrdinaryMotionRetainsInertExitAndReverses(t *testing.T) {
	falseValue := false
	state := SelectState{Value: SelectSelection{"go", true}, Open: true}
	var runtime *selectRuntime
	r := tester(func(c *ui.Context) {
		SelectRoot(c, &state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
			runtime = b.f.s
			b.Trigger(c, SelectTriggerProps{Label: "Motion"}, nil)
			b.Content(c, SelectContentProps{AlignItemWithTrigger: &falseValue}, func() {
				b.List(c, SelectListProps{}, func() {
					b.Group(c, "", func() {
						b.Item(c, "go", SelectItemProps{}, func() { ui.Box(c).Size(16, 16).Background(ui.RGB(255, 0, 0)) })
					})
				})
			})
		})
	})
	r.Advance(120 * time.Millisecond)
	r.Frame()
	state.Open = false
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleOption, "Go"); ok {
		t.Fatal("closing option remained accessible")
	}
	if n, _ := r.AccessByRole(ui.RoleComboBox, "Motion"); !n.Focused {
		t.Fatal("programmatic close retained focus in inert options")
	}
	r.Advance(50 * time.Millisecond)
	r.Frame()
	pose := runtime.motion.sample(r.Now())
	if pose.opacity <= 0 || pose.opacity >= 1 {
		t.Fatalf("exit was not retained/interpolated %+v", pose)
	}
	state.Open = true
	r.Frame()
	if !runtime.open || runtime.motion.from.opacity <= 0 || runtime.motion.from.opacity >= 1 {
		t.Fatalf("reopen did not reverse current pose %+v", runtime.motion.from)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Frame()
	if runtime.motion.sample(r.Now()) != comboPoseShown {
		t.Fatal("reduced motion did not finish active entry")
	}
	state.Open = false
	r.Frame()
	if runtime.motion.sample(r.Now()) != runtime.motion.to {
		t.Fatal("reduced close retained an active animation")
	}
}

func TestSelectSourceTouchOpeningKeepsItsExitMotion(t *testing.T) {
	state := SelectState{Value: SelectSelection{"go", true}}
	var runtime *selectRuntime
	aligned := false
	r := tester(func(c *ui.Context) {
		SelectRoot(c, &state, SelectRootProps{Options: []Option{{Value: "go", Label: "Go"}}}, func(b *SelectScope) {
			runtime = b.f.s
			b.Trigger(c, SelectTriggerProps{Label: "Touch motion"}, nil)
			b.Content(c, SelectContentProps{}, func() {
				b.List(c, SelectListProps{}, func() { b.Item(c, "go", SelectItemProps{}, nil) })
			})
			aligned = b.f.itemAligned
		})
	})
	trigger, ok := r.AccessByRole(ui.RoleComboBox, "Touch motion")
	if !ok {
		t.Fatal("missing Select trigger")
	}
	x, y := trigger.Bounds.X+trigger.Bounds.W/2, trigger.Bounds.Y+trigger.Bounds.H/2
	r.FingerDown(x, y)
	r.FingerUp(x, y)
	r.Advance(120 * time.Millisecond)
	if !state.Open || aligned {
		t.Fatal("touch did not open with ordinary placement")
	}
	r.Key(0, ui.KeyEscape)
	r.Advance(50 * time.Millisecond)
	if pose := runtime.motion.sample(r.Now()); state.Open || pose.opacity <= 0 || pose.opacity >= 1 {
		t.Fatalf("touch popup did not retain its exit animation: open=%t pose=%+v", state.Open, pose)
	}
	r.Key(0, ui.KeyEnter)
	if !state.Open || !aligned {
		t.Fatal("the next keyboard opening did not restore item alignment")
	}
}
