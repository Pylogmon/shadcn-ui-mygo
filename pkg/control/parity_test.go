package control

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonLoadingAndIconSizes(t *testing.T) {
	loading := ui.NewSignal(true)
	activated := 0
	tt := tester(func() {
		Button("Upload", ButtonProps{LoadingSource: loading.Get}).OnClick(func() {
			activated++
		})
		ui.Row().Style(style.Gap(8)).Children(func() {
			for _, s := range []struct {
				label string
				size  Size
			}{{"Extra small action", IconExtraSmall}, {"Small action", IconSmall}, {"Action", Icon}, {"Large action", IconLarge}} {
				Button("+", ButtonProps{Label: s.label, Size: s.size})
			}
		})
	})
	button, ok := tt.AccessByRole(ui.RoleButton, "Upload")
	if !ok || !button.Busy || !button.Disabled {
		t.Fatalf("loading access = %+v", button)
	}
	click(t, tt, "Upload")
	if activated != 0 {
		t.Fatal("loading action activated")
	}
	for _, s := range []struct {
		label string
		size  float32
	}{{"Extra small action", 24}, {"Small action", 32}, {"Action", 36}, {"Large action", 40}} {
		b, ok := tt.AccessByRole(ui.RoleButton, s.label)
		if !ok || b.Bounds.W != s.size || b.Bounds.H != s.size {
			t.Fatalf("%s = %+v", s.label, b.Bounds)
		}
	}
	loading.Set(false)
	tt.Frame()
	click(t, tt, "Upload")
	if activated != 1 {
		t.Fatalf("ready button activated %d times", activated)
	}
}

func TestButtonGroupJoinedGeometryAndKeyboard(t *testing.T) {
	var pressed string
	tt := tester(func() {
		ButtonGroup(func() {
			for _, name := range []string{"First", "Disabled", "Last"} {
				Button(name, ButtonProps{Variant: Outline, Disabled: name == "Disabled"}).OnClick(func() {
					pressed = name
				})
			}
		}, ButtonGroupProps{Label: "Actions"})
		ButtonGroup(func() {
			Button("Up", ButtonProps{Variant: Outline})
			Button("Down", ButtonProps{Variant: Outline})
		}, ButtonGroupProps{Label: "Vertical actions", Vertical: true})
		Button("Separate", ButtonProps{Variant: Outline})
	})
	first, _ := tt.AccessByRole(ui.RoleButton, "First")
	disabled, _ := tt.AccessByRole(ui.RoleButton, "Disabled")
	last, _ := tt.AccessByRole(ui.RoleButton, "Last")
	if first.Bounds.X+first.Bounds.W-disabled.Bounds.X != 1 || disabled.Bounds.X+disabled.Bounds.W-last.Bounds.X != 1 {
		t.Fatalf("joined boundaries %+v %+v %+v", first.Bounds, disabled.Bounds, last.Bounds)
	}
	up, _ := tt.AccessByRole(ui.RoleButton, "Up")
	down, _ := tt.AccessByRole(ui.RoleButton, "Down")
	if up.Bounds.Y+up.Bounds.H-down.Bounds.Y != 1 {
		t.Fatalf("vertical boundaries %+v %+v", up.Bounds, down.Bounds)
	}
	g, _ := tt.AccessByRole(ui.RoleGroup, "Vertical actions")
	if !g.Vertical {
		t.Fatal("group orientation missing")
	}
	click(t, tt, "First")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if pressed != "Last" {
		t.Fatalf("roving keyboard action=%s", pressed)
	}
	// Interior seams have square corners; a missing fill at the top seam would
	// expose the page background and create the old scalloped group edge.
	image := tt.Image()
	at := image.RGBAAt(int(first.Bounds.X+first.Bounds.W-3), int(first.Bounds.Y))
	if at.R > 245 && at.G > 245 && at.B > 245 {
		t.Fatalf("interior seam has rounded gap: %+v", at)
	}
}

func TestButtonGroupsScopeNestedLayoutsAndRTL(t *testing.T) {
	tt := tester(func() {
		ui.Column().Children(func() {
			ButtonGroup(func() {
				Button("Start", ButtonProps{Variant: Outline})
				Button("End", ButtonProps{Variant: Outline})
			}, ButtonGroupProps{Label: "Directional"})
			ButtonGroup(func() {
				ButtonGroup(func() {
					Button("Nested A", ButtonProps{Variant: Outline})
					Button("Nested B", ButtonProps{Variant: Outline})
				})
				Button("Sibling", ButtonProps{Variant: Outline})
			})
		})
		Button("Independent", ButtonProps{Variant: Outline})
	})
	tt.SetDirection(ui.RightToLeft)
	a, _ := tt.AccessByRole(ui.RoleButton, "Start")
	b, _ := tt.AccessByRole(ui.RoleButton, "End")
	if a.Bounds.X <= b.Bounds.X {
		t.Fatalf("RTL order %+v %+v", a.Bounds, b.Bounds)
	}
	nestedA, _ := tt.AccessByRole(ui.RoleButton, "Nested A")
	nestedB, _ := tt.AccessByRole(ui.RoleButton, "Nested B")
	sibling, _ := tt.AccessByRole(ui.RoleButton, "Sibling")
	if math.Abs(float64(nestedA.Bounds.X-nestedB.Bounds.X-nestedB.Bounds.W+1)) > .01 {
		t.Fatalf("nested buttons were not joined: A=%+v B=%+v S=%+v", nestedA.Bounds, nestedB.Bounds, sibling.Bounds)
	}
	if math.Abs(float64(nestedB.Bounds.X-sibling.Bounds.X-sibling.Bounds.W-8)) > .01 {
		t.Fatalf("nested group gap=%v", nestedB.Bounds.X-sibling.Bounds.X-sibling.Bounds.W)
	}
	tt.SetDirection(ui.LeftToRight)
	a, _ = tt.AccessByRole(ui.RoleButton, "Start")
	b, _ = tt.AccessByRole(ui.RoleButton, "End")
	if a.Bounds.X >= b.Bounds.X {
		t.Fatal("direction did not update")
	}
	independent, _ := tt.AccessByRole(ui.RoleButton, "Independent")
	if independent.Bounds.W <= 0 {
		t.Fatal("group scope leaked to following control")
	}
}

func TestFieldCompoundInputAndAddonActions(t *testing.T) {
	value := ui.NewSignal("")
	calls := 0
	tt := tester(func() {
		Field(FieldProps{Label: "Website", Required: true, Description: "Your public page", Error: "Enter a URL", Orientation: FieldHorizontal, LabelWidth: 80}, func() ui.Element {
			return InputGroup(InputGroupProps{Prefix: "https://", BlockEnd: func() {
				InputGroupButton("Apply", ButtonProps{}).Label("Apply URL")
				Button("Save URL", ButtonProps{Size: ExtraSmall}).OnClick(func() {
					calls++
				})
			}}, func() ui.Element { return Input(value, InputProps{}) })
		})
	})
	field, ok := tt.AccessByRole(ui.RoleTextField, "Website *")
	if !ok || !field.Invalid || !slices.Contains(field.ErrorMessage, "Enter a URL") || !slices.Contains(field.DescribedBy, "Your public page") {
		t.Fatalf("compound field access %+v", field)
	}
	click(t, tt, "Website *")
	tt.Type("example.com")
	if value.Get() != "example.com" {
		t.Fatalf("label did not focus compound editor: %q", value.Get())
	}
	click(t, tt, "Save URL")
	if calls != 1 {
		t.Fatalf("addon action calls=%d", calls)
	}
	// Click on non-interactive prefix text focuses the same input, without
	// stealing activation from an embedded button.
	click(t, tt, "https://")
	tt.Type("/docs")
	if value.Get() != "example.com/docs" {
		t.Fatalf("addon text did not focus editor: %q", value.Get())
	}
}

func TestFieldSetAndStandaloneLabel(t *testing.T) {
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(true)
	tt := tester(func() {
		FieldSet(FieldSetProps{Legend: "Preferences", Description: "Your notification settings", DisabledSource: disabled.Get}, func() { e := Checkbox(checked, "", CheckboxProps{}); LabelFor("Send updates", e) })
	})
	group, ok := tt.AccessByRole(ui.RoleGroup, "Preferences")
	if !ok || group.Description != "Your notification settings" {
		t.Fatalf("fieldset access %+v", group)
	}
	click(t, tt, "Send updates")
	if checked.Get() {
		t.Fatal("disabled fieldset toggled checkbox")
	}
	disabled.Set(false)
	tt.Frame()
	click(t, tt, "Send updates")
	if !checked.Get() {
		t.Fatal("standalone label did not toggle checkbox")
	}

	peerDisabled, ancestorDisabled, peerChecked := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	draft, changes, toggles := ui.NewSignal("draft"), 0, 0
	var editor *ui.TextInputElement
	var paragraphs ui.Element
	r := ui.NewTester(func() {
		theme.Apply()
		paragraphs = ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(0, 0, 0))).Selectable().Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(8), style.LineHeight(2)).Disabled(ancestorDisabled).Children(func() {
				Label("Source line height").Label("Source line height")
				ui.Text("Reference line height").Style(style.FontSize(14), style.FontWeight(500), style.LineHeight(1)).Label("Reference line height")
				e := Checkbox(peerChecked, "", CheckboxProps{DisabledSource: peerDisabled.Get, OnCheckedChange: func(bool) { toggles++ }})
				LabelFor("Peer caption", e).Style(style.Background(style.RGB(255, 255, 255)))
				input := Input(draft, InputProps{Editor: &editor, OnChange: func(string) { changes++ }})
				LabelFor("Editor caption", input).Style(style.Background(style.RGB(255, 255, 255)))
			})
		})
	}, 400, 280)
	text := func(name string) ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(ui.RoleText, name)
		if !ok {
			t.Fatalf("missing actual source Label %q", name)
		}
		return a
	}
	if text("Source line height").Bounds.H != text("Reference line height").Bounds.H {
		t.Fatal("plain Label inherited the parent's double line-height instead of source leading-none")
	}
	captionPixel := func(want uint8) {
		t.Helper()
		a := text("Peer caption")
		p := color.NRGBAModel.Convert(r.Image().At(int(a.Bounds.X+a.Bounds.W-4), int(a.Bounds.Y+a.Bounds.H/2))).(color.NRGBA)
		if p.R != want || p.G != want || p.B != want || p.A != 255 {
			t.Fatalf("peer=%v ancestor=%v caption pixel=%v want=%d", peerDisabled.Peek(), ancestorDisabled.Peek(), p, want)
		}
	}
	clickText := func(name string) {
		t.Helper()
		a := text(name)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	captionPixel(255)
	clickText("Editor caption")
	if !editor.Focused() {
		t.Fatal("standalone Label failed to focus the real native editor")
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("native draft")
	r.Key(ui.Cmd, ui.KeyA)
	r.Frame()
	before := changes
	clickText("Editor caption")
	start, end := editor.TextSelection()
	if draft.Get() != "native draft" || changes != before || changes == 0 || start != 0 || end != len(draft.Get()) || !editor.Focused() {
		t.Fatal("Label focus replaced the editor, changed its value, or lost its native selection")
	}
	clickText("Peer caption")
	if !peerChecked.Get() || toggles != 1 {
		t.Fatal("plain peer Label failed one actual native checkbox activation")
	}
	peerChecked.Set(false)
	peerDisabled.Set(true)
	r.Frame()
	captionPixel(128)
	clickText("Peer caption")
	r.Key(0, ui.KeySpace)
	if peerChecked.Get() || toggles != 1 {
		t.Fatal("disabled peer Label activated its native checkbox")
	}
	peerDisabled.Set(false)
	ancestorDisabled.Set(true)
	r.Frame()
	captionPixel(128)
	clickText("Peer caption")
	r.Key(0, ui.KeySpace)
	if peerChecked.Get() || toggles != 1 {
		t.Fatal("ancestor-disabled Label activated its native checkbox")
	}
	ancestorDisabled.Set(false)
	r.Frame()
	captionPixel(255)
	clickText("Peer caption")
	if !peerChecked.Get() || toggles != 2 {
		t.Fatal("removing disablement failed to restore the original Label association")
	}
	clickText("Reference line height")
	r.Key(ui.Cmd, ui.KeyA)
	r.Frame()
	selectedCaptions := paragraphs.SelectedTexts()
	if len(selectedCaptions) != 1 || selectedCaptions[0].Text != "Reference line height" {
		t.Fatalf("source select-none Label joined ancestor text selection: %+v", selectedCaptions)
	}
}

func TestResponsiveFieldsUseTheirContainerWidth(t *testing.T) {
	width := ui.NewSignal(float32(300))
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(width)).Children(func() {
			FieldGroup(func() {
				Field(FieldProps{Label: "Caption", Orientation: FieldResponsive, LabelWidth: 100}, func() ui.Element { return Input(value, InputProps{}) })
			})
		})
	}, 800, 300)
	label, _ := tt.AccessByRole(ui.RoleText, "Caption")
	input, _ := tt.AccessByRole(ui.RoleTextField, "Caption")
	if input.Bounds.Y < label.Bounds.Y+label.Bounds.H {
		t.Fatalf("narrow field did not stack: label=%+v input=%+v", label.Bounds, input.Bounds)
	}
	width.Set(600)
	tt.Frame()
	tt.Frame()
	label, _ = tt.AccessByRole(ui.RoleText, "Caption")
	input, _ = tt.AccessByRole(ui.RoleTextField, "Caption")
	if input.Bounds.X < label.Bounds.X+100 {
		t.Fatalf("wide field did not become horizontal: label=%+v input=%+v", label.Bounds, input.Bounds)
	}
}

func TestGroupedSelectCustomContentAndScrolling(t *testing.T) {
	value := ui.NewSignal("")
	options := []Option{{Value: "go", Label: "Go", Group: "Languages"}, {Separator: true}, {Value: "disabled", Label: "Unavailable", Disabled: true, Group: "Other"}, {Value: "rust", Label: "Rust", Group: "Other"}}
	tt := tester(func() {
		Select(value, SelectProps{Placeholder: "Choose language", Options: options, ItemContent: func(o Option) { ui.Text("★ " + o.Label) }}).Style(style.Width(240))
	})
	click(t, tt, "Choose language")
	if !tt.HasText("Languages") || !tt.HasText("Other") {
		t.Fatal("select group headings missing")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "★ Rust"); ok {
		t.Fatal("custom decoration changed accessible option label")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if value.Get() != "rust" {
		t.Fatalf("grouped select chose %q", value.Get())
	}
}

func TestNativeSelectUsesSystemMenuAndControlledValue(t *testing.T) {
	value := ui.NewSignal("go")
	disabled := ui.NewSignal(false)
	changes := 0
	tt := tester(func() {
		c := ui.Current()
		c.SetMenuPresentation(ui.SystemMenus)
		NativeSelect(value, SelectProps{Label: "Native language", DisabledSource: disabled.Get, Options: []Option{
			{Value: "go", Label: "Go", Group: "Languages"},
			{Value: "off", Label: "Unavailable", Disabled: true},
			{Separator: true}, {Value: "rust", Label: "Rust"},
		}}).OnChange(func() {
			changes++
		})

	})
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Native language"); !ok {
		t.Fatal("native select is not a native menu button")
	}
	click(t, tt, "Native language")
	if !slices.Equal(tt.Menu(), []string{"Languages", "Go", "Unavailable", "-", "Rust"}) {
		t.Fatalf("native menu = %v", tt.Menu())
	}
	if tt.HasText("Rust") {
		t.Fatal("system options were painted inside the window")
	}
	if err := tt.ChooseMenuItem("Unavailable"); err == nil {
		t.Fatal("disabled native option was selectable")
	}
	if err := tt.ChooseMenuItem("Rust"); err != nil {
		t.Fatal(err)
	}
	if value.Get() != "rust" || changes == 0 {
		t.Fatalf("native choice=%q changes=%v", value.Get(), changes)
	}
	if len(tt.Menu()) != 0 {
		t.Fatal("native popup did not dismiss")
	}
	disabled.Set(true)
	tt.Frame()
	click(t, tt, "Native language")
	if len(tt.Menu()) != 0 {
		t.Fatal("disabled native select opened a menu")
	}
}

func TestNativeSelectGroupDisablesAllOptionsAndKeepsAdjacentSections(t *testing.T) {
	archived := []Option{{Value: "old", Label: "Old result"}, {Value: "draft", Label: "Draft"}}
	options := slices.Concat(
		[]Option{{Label: "All results"}},
		NativeSelectOptGroup("Archived", true, archived...),
		[]Option{{Value: "now", Label: "Current"}},
		NativeSelectOptGroup("Archived", false, Option{Value: "restored", Label: "Restored"}, Option{Value: "hidden", Label: "Hidden", Disabled: true}),
	)
	value := ui.NewSignal("old")
	var notifications []string
	tt := tester(func() {
		NativeSelect(value, SelectProps{Label: "Results", Options: options, OnChange: func(value string) {
			notifications = append(notifications, value)
		}})
	})
	assertValue := func(want string) {
		t.Helper()
		if node, ok := tt.AccessByRole(ui.RoleMenuButton, "Results"); !ok || node.Value != want {
			t.Fatalf("native selection value=%q want=%q", node.Value, want)
		}
	}
	assertValue("Old result")
	click(t, tt, "Results")
	if !slices.Equal(tt.Menu(), []string{"All results", "Archived", "Old result", "Draft", "Current", "Archived", "Restored", "Hidden"}) {
		t.Fatalf("group adjacency or heading order changed: %v", tt.Menu())
	}
	for _, label := range []string{"Archived", "Old result", "Draft", "Hidden"} {
		if err := tt.ChooseMenuItem(label); err == nil || value.Get() != "old" {
			t.Fatalf("%q accepted a disabled system menu choice: value=%q err=%v", label, value.Get(), err)
		}
	}
	if err := tt.ChooseMenuItem("Restored"); err != nil {
		t.Fatal(err)
	}
	assertValue("Restored")
	click(t, tt, "Results")
	if err := tt.ChooseMenuItem("All results"); err != nil {
		t.Fatal(err)
	}
	assertValue("All results")
	if value.Get() != "" || !slices.Equal(notifications, []string{"restored", ""}) || archived[0].Disabled || archived[0].Group != "" {
		t.Fatalf("selection, notifications or caller options changed unexpectedly: value=%q notifications=%v archived=%v", value.Get(), notifications, archived)
	}
}

func TestNativeSelectUsesFieldAppearanceAndKeyboardFocus(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tokens := theme.Preset("neutral", dark)
		selected := ui.NewSignal("")
		invalid := ui.NewSignal(false)
		tt := ui.NewTesterWith(func() {
			theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(tokens.Background), style.Padding(20)).Children(func() {
				FieldWith(FieldProps{InvalidSource: invalid.Get}, func(f *FieldScope) {
					f.Label(FieldLabelProps{Text: "Country"}, nil)
					f.Control(func() ui.Element {
						return NativeSelect(selected, SelectProps{Options: []Option{{Label: "Select a country"}}})
					})
					f.Description("Select your country of residence.")
				})
			})
		}, 340, 160, ui.TesterOptions{ReduceMotion: true})
		node, ok := tt.AccessByRole(ui.RoleMenuButton, "Country")
		if !ok || len(node.DescribedBy) != 1 || node.DescribedBy[0] != "Select your country of residence." {
			t.Fatalf("country label or description did not reach its real menu trigger: %+v", node)
		}
		b := node.Bounds
		x, y := int(b.X-2), int(b.Y+b.H/2)
		rest := tt.Image().RGBAAt(x, y)
		tt.Key(0, ui.KeyTab)
		focused := tt.Image().RGBAAt(x, y)
		node, _ = tt.AccessByRole(ui.RoleMenuButton, "Country")
		if rest == focused || !node.Focused {
			t.Fatalf("Tab did not produce a visible focus ring: rest=%v focus=%v", rest, focused)
		}
		invalid.Set(true)
		tt.Frame()
		node, _ = tt.AccessByRole(ui.RoleMenuButton, "Country")
		invalidRing := tt.Image().RGBAAt(x, y)
		if !node.Invalid || invalidRing == focused || invalidRing.R <= invalidRing.G {
			t.Fatalf("Field didn't apply an invalid ring: node=%+v ring=%v", node, invalidRing)
		}
	}
}

func TestNativeSelectCustomTriggerKeepsOneAccessibleControl(t *testing.T) {
	for _, name := range []string{"value", "explicit label", "field label"} {
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("go")
			changes, artworkActions := 0, 0
			wantName := "Go"
			if name != "value" {
				wantName = "Language"
			}
			r := tester(func() {
				props := SelectProps{Options: []Option{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}},
					TriggerContent: func(_ Option) {
						ui.Button("Artwork").OnClick(func() {
							artworkActions++
						})
					}, OnChange: func(string) { changes++ }}
				if name == "field label" {
					FieldWith(FieldProps{}, func(field *FieldScope) {
						field.Label(FieldLabelProps{Text: "Language"}, nil)
						field.Control(func() ui.Element { return NativeSelect(selected, props) })
					})
				} else {
					if name == "explicit label" {
						props.Label = "Language"
					}
					NativeSelect(selected, props)
				}
				ui.Button("After select")
			})
			checkTrigger := func(label, value string) {
				t.Helper()
				trigger, ok := r.AccessByRole(ui.RoleMenuButton, label)
				if !ok || trigger.Value != value {
					t.Errorf("expected native trigger %q with value %q, got %+v", label, value, r.AccessAll())
				}
				if _, exposed := r.AccessByRole(ui.RoleButton, "Artwork"); exposed {
					t.Error("custom artwork exposed a second accessible button")
				}
			}
			checkTrigger(wantName, "Go")
			r.Key(0, ui.KeyTab)
			trigger, _ := r.AccessByRole(ui.RoleMenuButton, wantName)
			if !trigger.Focused {
				t.Error("Tab did not focus the select")
			}
			r.Key(0, ui.KeyEnter)
			if err := r.ChooseMenuItem("Rust"); err != nil {
				t.Fatal(err)
			}
			if name == "value" {
				wantName = "Rust"
			}
			checkTrigger(wantName, "Rust")
			r.Key(0, ui.KeyTab)
			if !r.Focused("After select") || changes != 1 || artworkActions != 0 {
				t.Fatalf("expected one native selection and Tab to the next control, changes=%d artwork actions=%d", changes, artworkActions)
			}
		})
	}
}

func TestMultiComboboxSelectionRemovalAndLimit(t *testing.T) {
	selected := testSignalValue([]string{})
	query := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	tt := tester(func() {
		MultiComboboxWith(selected, query, ComboboxWithProps{AutoHighlight: true, HideTrigger: true, Label: "Languages", Placeholder: "Search languages", MaxSelected: 2, DisabledSource: disabled.Get, Options: []Option{{Value: "go", Label: "Go", Group: "Languages"}, {Value: "off", Label: "Unavailable", Disabled: true}, {Value: "rust", Label: "Rust", Group: "Languages"}, {Value: "swift", Label: "Swift", Group: "Languages"}}})
	})
	input, ok := tt.AccessByRole(ui.RoleComboBox, "Languages")
	if !ok {
		t.Fatal("missing native combo box")
	}
	tt.ClickAt(ui.Point{X: input.Bounds.X + 8, Y: input.Bounds.Y + 8})
	tt.Type("go")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(selected.Get(), []string{"go"}) || query.Get() != "" {
		t.Fatalf("first choice %v query=%q", selected.Get(), query.Get())
	}
	tt.Type("rust")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(selected.Get(), []string{"go", "rust"}) {
		t.Fatalf("second choice %v query=%q texts=%v focused=%v", selected.Get(), query.Get(), tt.Texts(), tt.Focused("Languages"))
	}
	tt.Type("swift")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(selected.Get()) != 2 {
		t.Fatalf("max selected ignored: %v", selected.Get())
	}
	query.Set("")
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if !slices.Equal(selected.Get(), []string{"go"}) {
		t.Fatalf("empty backspace=%v", selected.Get())
	}
	click(t, tt, "Remove Go")
	if len(selected.Get()) != 0 {
		t.Fatalf("chip remove=%v", selected.Get())
	}
	selected.Set([]string{"go"})
	disabled.Set(true)
	tt.Frame()
	remove, _ := tt.Find("Remove Go")
	tt.ClickAt(ui.Point{X: remove.X + remove.W/2, Y: remove.Y + remove.H/2})
	if len(selected.Get()) != 1 {
		t.Fatal("disabled chip removed")
	}
	for _, node := range tt.AccessAll() {
		r := node.Bounds
		if math.IsNaN(float64(r.X + r.Y + r.W + r.H)) {
			t.Fatal("nonfinite bounds")
		}
	}
}
