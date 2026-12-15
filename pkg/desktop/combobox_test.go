package desktop

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type comboFlowSurface struct {
	spec                Spec
	view                func()
	closed              func()
	dismiss             func() bool
	tester              *ui.Tester
	invalidates, closes int
}

func (s *comboFlowSurface) SetAnchor(r ui.Rect) { s.spec.Anchor = r }
func (s *comboFlowSurface) Invalidate()         { s.invalidates++ }
func (s *comboFlowSurface) Close() {
	if s.closes == 0 {
		s.closes++
		s.closed()
	}
}
func (s *comboFlowSurface) SetDismissHandler(fn func() bool) { s.dismiss = fn }
func (s *comboFlowSurface) outside() bool {
	if s.dismiss != nil && s.dismiss() {
		return false
	}
	s.Close()
	return true
}

type comboFlowBackend struct {
	surfaces    []*comboFlowSurface
	invalidates int
}

func (b *comboFlowBackend) Open(spec Spec, view func(), closed func()) (Surface, error) {
	s := &comboFlowSurface{spec: spec, view: view, closed: closed}
	b.surfaces = append(b.surfaces, s)
	return s, nil
}
func (b *comboFlowBackend) InvalidateParent() { b.invalidates++ }

func comboFlowAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func TestHostedComboboxReadOnlyTriggerKeepsFocusAndExposesSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		draw func(*Host, string, *ui.Signal[control.ComboboxState[string]], ComboboxProps, ComboboxView[string]) (ui.Element, error)
	}{
		{"styled", Combobox[string]},
		{"platform", NativeCombobox[string]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &comboFlowBackend{}
			host := NewHostWithBackend(backend)
			state := testSignalValue(control.ComboboxState[string]{Value: control.ComboboxSelection[string]{Value: "Go", Valid: true}})
			readOnly := ui.NewSignal(true)
			r := ui.NewTester(func() {

				ui.Button("Before")
				_, err := tc.draw(host, "language", state, ComboboxProps{Label: "Language"}, func() control.ComboboxRootProps[string] {
					return control.ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: control.ComboboxStringAdapter(), ReadOnly: readOnly.Get()}
				})
				if err != nil {
					t.Fatal(err)
				}
				ui.Button("After")
			}, 330, 220)
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			trigger := comboFlowAccess(t, r, ui.RoleComboBox, "Language")
			if !trigger.Focused || trigger.Disabled || !trigger.ReadOnly || trigger.Value != "Go" {
				t.Errorf("read-only trigger AX state: %+v", trigger)
			}
			r.Key(0, ui.KeyR)
			r.Type("r")
			r.Key(0, ui.KeyDown)
			r.Key(0, ui.KeyEnter)
			if err := r.Click("Language"); err != nil {
				t.Fatal(err)
			}
			if state.Get().Open || len(backend.surfaces) != 0 || state.Get().Value.Value != "Go" {
				t.Fatal("read-only trigger opened or changed its selection")
			}
			readOnly.Set(false)
			state.Update(func(value control.ComboboxState[string]) control.ComboboxState[string] {
				value.Value.Value = "Rust"
				return value
			})
			r.Frame()
			trigger = comboFlowAccess(t, r, ui.RoleComboBox, "Language")
			if trigger.Value != "Rust" || trigger.ReadOnly || !trigger.Focused {
				t.Errorf("programmatic update lost focus or left stale AX state: %+v", trigger)
			}
			r.Key(0, ui.KeyDown)
			if !state.Get().Open || len(backend.surfaces) != 1 {
				t.Fatal("editing was not restored when read-only turned off")
			}
		})
	}
}

func TestHostedComboboxCanceledTabKeepsTheFocusedChild(t *testing.T) {
	for _, tc := range []struct {
		name         string
		focusedChild string
		modifiers    ui.Modifiers
		native       bool
	}{
		{name: "styled forward from the editor", focusedChild: "Language search"},
		{name: "platform backward from a popup action", focusedChild: "Popup action", modifiers: ui.Shift, native: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &comboFlowBackend{}
			host := NewHostWithBackend(backend)
			state := testSignalValue(control.ComboboxState[string]{})
			var before, after ui.Element
			var transfers []bool
			closes, cancel := 0, true
			var selection [2]int
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.DisableAnimations()

				ui.Column().Children(func() {
					ui.Button("Before").Ref(&before)
					draw := ComboboxWith[string]
					if tc.native {
						draw = NativeComboboxWith[string]
					}
					_, err := draw(host, "language", state, ComboboxProps{Label: "Language", OnTab: func(backward bool) {
						transfers = append(transfers, backward)
						if backward {
							before.Focus()
						} else {
							after.Focus()
						}
					}}, func() control.ComboboxRootProps[string] {
						return control.ComboboxRootProps[string]{Items: []string{"Go", "Rust"}, Adapter: control.ComboboxStringAdapter(),
							OnOpenChange: func(open bool, e *control.ComboboxChange) {
								if !open {
									closes++
									if cancel {
										e.Cancel()
									}
								}
							},
						}
					}, ComboboxSlots[string]{Popup: func(b *control.ComboboxScope[string], search control.ComboboxInputProps) control.ComboboxInputParts {
						input := b.Input(search)
						selection[0], selection[1] = input.TextInput.TextSelection()
						ui.Button("Popup action")
						return input
					}})
					if err != nil {
						t.Fatal(err)
					}
					ui.Button("After").Ref(&after)
				})
			}, 280, 180)
			if err := parent.Click("Language"); err != nil || len(backend.surfaces) != 1 {
				t.Fatalf("opening Combobox: surfaces=%d error=%v", len(backend.surfaces), err)
			}
			surface := backend.surfaces[0]
			child := ui.NewTester(surface.view, 250, 160)
			child.Type("Rust")
			child.Key(ui.Shift, ui.KeyLeft)
			if tc.focusedChild == "Popup action" {
				if err := child.Click(tc.focusedChild); err != nil {
					t.Fatal(err)
				}
			}
			wantSelection := selection
			if !child.Focused(tc.focusedChild) || state.Get().Query != "Rust" {
				t.Fatalf("invalid starting focus or query: query=%q tree=%v", state.Get().Query, child.AccessAll())
			}
			child.Key(tc.modifiers, ui.KeyTab)
			parent.Frame()
			if !state.Get().Open || closes != 1 || len(transfers) != 0 || surface.closes != 0 || !child.Focused(tc.focusedChild) || state.Get().Query != "Rust" || selection != wantSelection {
				t.Errorf("canceled Tab lost child input state: open=%t closes=%d transfers=%v focused=%t query=%q selection=%v", state.Get().Open, closes, transfers, child.Focused(tc.focusedChild), state.Get().Query, selection)
			}
			cancel = false
			child.Key(tc.modifiers, ui.KeyTab)
			parent.Frame()
			backward := tc.modifiers == ui.Shift
			focus := "After"
			if backward {
				focus = "Before"
			}
			if state.Get().Open || closes != 2 || !slices.Equal(transfers, []bool{backward}) || !parent.Focused(focus) || state.Get().Query != "" || surface.closes != 1 {
				t.Errorf("accepted Tab did not transfer once: state=%+v closes=%d transfers=%v parent focus=%t", state.Get(), closes, transfers, parent.Focused(focus))
			}
		})
	}
}

// One real two-context flow exercises typed single/multiple application values,
// current-window filters/handlers, cancellation, editor lifetime and both themes.
func TestHostedComboboxTypedIndependentWindowWorkflow(t *testing.T) {
	type country struct {
		Code, Label string
		Disabled    bool
	}
	initialItems := []country{{"go", "Go", false}, {"gio", "Gio", false}, {"kr", "South Korea", false}, {"blocked", "Unavailable", true}, {"tr", "Istanbul", false}}
	state := testSignalValue(control.ComboboxState[country]{})
	b := &comboFlowBackend{}
	h := NewHostWithBackend(b)
	native, multiple := ui.NewSignal(false), ui.NewSignal(false)
	rejectValue, rejectQuery, rejectClose := false, false, false
	reduced := true
	locale, customFilter := ui.NewSignal("en"), ui.NewSignal(true)
	version := ui.NewSignal(1)
	seenVersion, changes, changedReturns, opens, closes := 0, 0, 0, 0, 0
	var queryEvents []string
	var completions []bool
	var search, afterHandle ui.Element
	var searchEditor *ui.TextInputElement
	var anchor ui.Element
	var selection [2]int
	var providerFont string
	var popupErr error
	var parentHasChildEditor bool
	items := ui.NewSignalFunc(initialItems, slices.Equal)
	view := func() control.ComboboxRootProps[country] {
		stamp := version.Get()
		var filter func(country, string) bool
		if customFilter.Get() {
			filter = func(v country, q string) bool { return strings.Contains(v.Code, strings.ToLower(q)) }
		}
		return control.ComboboxRootProps[country]{Items: items.Get(), Multiple: multiple.Get(), QueryControlled: true, AutoHighlight: control.ComboboxHighlightOnInput,
			Adapter: control.ComboboxAdapter[country]{Key: func(v country) string { return v.Code }, Label: func(v country) string { return v.Label }, Disabled: func(v country) bool { return v.Disabled }},
			Filter:  filter, Locale: locale.Get(),
			OnQueryChange: func(q string, event *control.ComboboxChange) {
				queryEvents = append(queryEvents, q)
				if rejectQuery {
					event.Cancel()
				}
			},
			OnValueChange: func(v control.ComboboxSelection[country], event *control.ComboboxChange) {
				seenVersion = stamp
				changes++
				if rejectValue {
					event.Cancel()
				}
			},
			OnValuesChange: func(values []country, event *control.ComboboxChange) {
				seenVersion = stamp
				changes++
				if rejectValue {
					event.Cancel()
				}
			},
			OnOpenChange: func(open bool, event *control.ComboboxChange) {
				if open {
					opens++
				} else {
					closes++
					if rejectClose {
						event.Cancel()
					}
				}
			},
			OnOpenChangeComplete: func(open bool) { completions = append(completions, open) },
		}
	}
	after := ui.NewSignal("")
	parent := ui.NewTester(func() {
		c := ui.Current()
		if reduced {
			c.DisableAnimations()
		}
		fonts := theme.FontRoles{Body: "monospace", Heading: "Georgia"}
		theme.FontScope(fonts).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(8)).Children(func() {

			ui.DynamicOn(native.Get, func(platform bool) {
				p := ComboboxProps{Label: "Country", Placeholder: "Choose country", SearchHandle: &search, ShowClear: true, OnTab: func(bool) { afterHandle.Focus() }}
				if platform {
					anchor, popupErr = NativeCombobox(h, "country-native", state, p, view)
				} else {
					anchor, popupErr = Combobox(h, "country", state, p, view)
				}
				anchor.OnChange(func() { changedReturns++ })
			})
			control.Input(after, control.InputProps{Label: "After", Handle: &afterHandle})
			parentHasChildEditor = (search).Valid()
		})
	}, 260, 160)
	snapshot := func(name string, current *ui.Tester) {
		t.Helper()
		if dir := os.Getenv("SHADCN_COMBOBOX_SNAPSHOTS"); dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, current.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	open := func() *comboFlowSurface {
		t.Helper()
		if err := parent.Click("Country"); err != nil {
			t.Fatal(err)
		}
		parent.Frame()
		if popupErr != nil || !state.Get().Open || len(b.surfaces) == 0 {
			t.Fatalf("open=%v err=%v surfaces=%d", state.Get().Open, popupErr, len(b.surfaces))
		}
		s := b.surfaces[len(b.surfaces)-1]
		platform := *ui.LightTheme()
		platform.Font = "Georgia"
		platform.FontSize = 19
		platform.Spacing = 5
		s.tester = ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(&platform)
			s.view()
			providerFont = ui.Current().Theme().Font
			if editor := searchEditor; editor != nil && editor.Valid() {
				selection[0], selection[1] = editor.TextSelection()
			}
		}, float32(s.spec.Width), float32(s.spec.MaxHeight))
		return s
	}
	s := open()
	child := s.tester
	dialogs := 0
	for _, node := range child.AccessAll() {
		if node.Role == ui.RoleDialog {
			dialogs++
		}
	}
	if _, ok := child.AccessByRole(ui.RoleGroup, "Country content"); !ok || dialogs != 1 {
		t.Fatalf("expected one hosted dialog and its content group: %v", child.AccessAll())
	}
	if opens != 1 || s.spec.SystemPopover || !s.spec.Focusable || s.spec.MaxHeight <= 160 || parent.HasText("South Korea") || providerFont != "monospace" || !child.Focused("Country search") {
		t.Fatalf("not an independent source popup: opens%d spec%+v font%q focus%v", opens, s.spec, providerFont, child.AccessAll())
	}
	snapshot("styled-country", child)
	parent.Frame()
	if parentHasChildEditor {
		t.Fatal("the child editor Handle resolved in the parent Context")
	}
	// IME preedit never executes the custom filter or chooses an option.
	child.Compose("kr", 2)
	if state.Get().Value.Valid || len(queryEvents) != 0 || !child.HasText("Go") {
		t.Fatal("preedit was published as a query or selection")
	}
	child.Key(0, ui.KeyEnter)
	if state.Get().Value.Valid || state.Get().Query != "" {
		t.Fatal("candidate-confirming Enter published a query or selected an option")
	}
	// The platform commits the marked text separately from the Enter key.
	child.Type("kr")
	if state.Get().Query != "kr" || !child.HasText("South Korea") || child.HasText("Gio") {
		t.Fatalf("committed query did not use the child filter: query=%q visible=%v", state.Get().Query, child.Texts())
	}
	rejectQuery = true
	child.Key(ui.Cmd, ui.KeyA)
	child.Type("deny")
	if state.Get().Query != "kr" || comboFlowAccess(t, child, ui.RoleComboBox, "Country search").Value != "kr" {
		t.Fatal("query cancellation lost the current editor/controlled value")
	}
	rejectQuery = false
	version.Set(2)
	child.Frame()
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	parent.Frame()
	if !state.Get().Value.Valid || state.Get().Value.Value.Code != "kr" || state.Get().Open || seenVersion != 2 || changes != 1 || changedReturns != 1 || !parent.Focused("Country") || state.Get().Query != "" {
		t.Fatalf("typed commit/current callback/focus: state%+v version%d changes%d returns%d focused%v", state.Get(), seenVersion, changes, changedReturns, parent.AccessAll())
	}
	// Metadata changes refresh the same native child. Outside cancellation must
	// keep its actual editor instance and selection, not close and rebuild it.
	s = open()
	child = s.tester
	child.Type("g")
	child.Key(ui.Shift, ui.KeyLeft)
	before := selection
	rejectClose = true
	if s.outside() {
		t.Fatal("standard dismiss interceptor allowed destruction before Cancel")
	}
	parent.Frame()
	child.Frame()
	if !state.Get().Open || s.closes != 0 || b.surfaces[len(b.surfaces)-1] != s || selection != before {
		t.Fatal("canceled outside dismissal destroyed the child or its native selection")
	}
	items.Update(func(current []country) []country {
		return append(slices.Clone(current), country{"gr", "Greece", false})
	})
	parent.Frame()
	if !child.FrameRequested() {
		t.Fatal("external collection change did not wake the existing child")
	}
	child.Frame()
	if !child.HasText("Greece") {
		t.Fatal("existing child retained the obsolete collection")
	}
	rejectClose = false
	s.outside()
	parent.Frame()
	if state.Get().Open || s.closes != 1 || !parent.Focused("Country") {
		t.Fatal("accepted outside dismissal did not use the host close/focus lifecycle")
	}
	// Native is a plain platform-themed Flyout, not a static OS menu. Multiple
	// selection reuses the same typed state and current cancellation handlers.
	multiple.Set(true)
	native.Set(true)
	locale.Set("tr")
	customFilter.Set(false)
	parent.Frame()
	s = open()
	child = s.tester
	if providerFont != "Georgia" || s.spec.SystemPopover || !s.spec.Focusable {
		t.Fatal("Native did not retain the child's own platform theme in a plain editable Flyout")
	}
	nativeList := comboFlowAccess(t, child, ui.RoleList, "Country options")
	if !nativeList.Multiselectable {
		t.Fatal("native child lost multiple-list semantics")
	}
	if nativeList.Bounds.Y+nativeList.Bounds.H > float32(s.spec.MaxHeight) {
		t.Fatalf("platform font overflowed the independent scroll viewport: %+v", nativeList.Bounds)
	}
	snapshot("native-country", child)
	child.Type("ı")
	if !child.HasText("Istanbul") {
		t.Fatal("native search lost the provider's Turkish locale")
	}
	locale.Set("en")
	parent.Frame()
	child.Frame()
	if child.HasText("Istanbul") || !child.HasText("No items found.") {
		t.Fatal("external locale change did not refresh the same native child")
	}
	locale.Set("tr")
	customFilter.Set(true)
	parent.Frame()
	child.Frame()
	child.Key(ui.Cmd, ui.KeyA)
	child.Type("gio")
	rejectValue = true
	child.Key(0, ui.KeyEnter)
	if len(state.Get().Values) != 0 || !state.Get().Open || state.Get().Query != "gio" {
		t.Fatal("canceled typed multiple change mutated the selection or discarded the editable query")
	}
	rejectValue = false
	child.Key(0, ui.KeyEnter)
	if !slices.ContainsFunc(state.Get().Values, func(v country) bool { return v.Code == "gio" }) || !state.Get().Open {
		t.Fatalf("native multi selection was not a real editable typed collection: %+v", state.Get())
	}
	parent.Frame()
	child.Key(0, ui.KeyTab)
	parent.Frame()
	parent.Frame()
	if state.Get().Open || !parent.Focused("After") {
		t.Fatalf("cross-window Tab did not use the explicit adjacent Handle: open%v AX%v", state.Get().Open, parent.AccessAll())
	}
	parent.Frame()
	if popupErr != nil || changedReturns != 2 || closes < 3 {
		t.Fatalf("events were duplicated or missing: returns%d close%d err%v", changedReturns, closes, popupErr)
	}
	// The same workflow also accepts an outside close with motion enabled.
	// Repeated gestures during its exit cannot replace Host completion or emit
	// another close transaction when the retained surface is finally released.
	native.Set(false)
	multiple.Set(false)
	reduced = false
	parent.Frame()
	s = open()
	child = s.tester
	child.Advance(150 * time.Millisecond)
	closeBefore, completeBefore := closes, len(completions)
	child.Type("g")
	rejectQuery = true
	queryBefore := len(queryEvents)
	if s.outside() {
		t.Fatal("outside close escaped the current-handler transaction")
	}
	parent.Frame()
	if state.Get().Open || !h.IsPresent("country") || !h.entries["country"].closing || s.closes != 0 {
		t.Fatal("accepted close skipped the Host's retained exit")
	}
	child.Frame()
	if s.outside() {
		t.Fatal("repeated outside gesture destroyed an exiting surface")
	}
	child.Advance(50 * time.Millisecond)
	if s.closes != 0 {
		t.Fatal("surface closed before the 100ms exit completed")
	}
	child.Advance(100 * time.Millisecond)
	parent.Frame()
	parent.Frame()
	if s.closes != 1 || h.IsPresent("country") || !parent.Focused("Country") || closes != closeBefore+1 || len(completions) != completeBefore+1 || completions[len(completions)-1] {
		t.Fatalf("exit completion was replaced/duplicated: closes%d/%d completion%v surface%d present%v", closes, closeBefore, completions, s.closes, h.IsPresent("country"))
	}
	if state.Get().Query != "g" || len(queryEvents) != queryBefore+1 || queryEvents[len(queryEvents)-1] != "" {
		t.Fatal("host close cleanup lost cancellation or published the same query cleanup twice")
	}
}
