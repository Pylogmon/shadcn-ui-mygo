package control_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func errorAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %v %q", role, name)
	}
	return a
}

func TestFieldErrorsLinkDeduplicatedListAndPreserveTheEditor(t *testing.T) {
	value, other := ui.NewSignal(""), ui.NewSignal("")
	messages := []string{"Choose a different name", "", "Use at least four characters", "Choose a different name"}
	original := slices.Clone(messages)
	validator := ui.NewSignalFunc(messages, slices.Equal)
	var editor *ui.TextInputElement
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
			control.Field(control.FieldProps{Label: "Account name", Required: true, Description: "Your public name", Error: "Choose a different name", ErrorsSource: func() control.FieldErrorProps { return control.FieldErrorProps{Errors: validator.Get()} }}, func() ui.Element {
				return control.InputGroup(control.InputGroupProps{Prefix: "@"}, func() ui.Element {
					return control.Input(value, control.InputProps{Editor: &editor})
				})
			})
			control.Input(other, control.InputProps{Label: "Unrelated"})
		})
	}, 460, 360, ui.TesterOptions{})
	const summary = "Choose a different name\nUse at least four characters"
	a := errorAccess(t, r, ui.RoleTextField, "Account name *")
	if !a.Invalid || !slices.Equal(a.ErrorMessage, []string{summary}) || !slices.Contains(a.DescribedBy, "Your public name") || !slices.Contains(a.DescribedBy, summary) {
		t.Fatalf("multiple errors are not linked to the real group editor: %+v", a)
	}
	errorAccess(t, r, ui.RoleAlert, summary)
	errorAccess(t, r, ui.RoleList, "Validation errors")
	for index, message := range []string{"Choose a different name", "Use at least four characters"} {
		item := errorAccess(t, r, ui.RoleListItem, message)
		if item.PosInSet != index+1 || item.SetSize != 2 {
			t.Fatalf("list order/count lost: %+v", item)
		}
	}
	if !slices.Equal(messages, original) || errorAccess(t, r, ui.RoleTextField, "Unrelated").Invalid {
		t.Fatal("error rendering mutated validator output or leaked field appearance")
	}
	if err := r.Click("Account name *"); err != nil {
		t.Fatal(err)
	}
	r.Type("alex")
	r.Key(0, ui.KeyLeft)
	validator.Set([]string{"Choose a different name"})
	r.Frame()
	anchor, caret := editor.TextSelection()
	if !r.Focused("Account name *") || value.Get() != "alex" || anchor != 3 || caret != 3 {
		t.Fatal("changing list content replaced the editor or its selection")
	}
	if _, ok := r.AccessByRole(ui.RoleList, "Validation errors"); ok {
		t.Fatal("one deduplicated message retained a list")
	}
	// The legacy Error stays valid independently of the optional error slice.
	validator.Set(nil)
	r.Frame()
	if !errorAccess(t, r, ui.RoleTextField, "Account name *").Invalid {
		t.Fatal("an empty slice suppressed the legacy single error")
	}
}

func TestFieldErrorCustomContentAndClearingUseCurrentNativeRelations(t *testing.T) {
	value := ui.NewSignal("draft")
	errors := ui.NewSignalFunc([]string{"Default message"}, slices.Equal)
	custom, generation, chosen := ui.NewSignal(true), ui.NewSignal(1), 0
	standalone := ui.NewSignalFunc([]string{""}, slices.Equal)
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16)).Children(func() {
			control.FieldErrorFrom(func() control.FieldErrorProps { return control.FieldErrorProps{Errors: standalone.Get()} })
			props := control.FieldProps{Label: "Profile notes", Description: "Keep your draft", ErrorsSource: func() control.FieldErrorProps {
				current := control.FieldErrorProps{Errors: errors.Get()}
				if custom.Get() {
					index := generation.Get()
					current.Label = "Review the profile requirements"
					current.Content = func() {
						ui.Text("Profile requirements").Style(s.FontWeight(500))
						control.Button("Show requirements", control.ButtonProps{Variant: control.Link}).OnClick(func() { chosen = index })
					}
				}
				return current
			}}
			control.Field(props, func() ui.Element {
				return control.InputGroup(control.InputGroupProps{BlockEnd: func() { ui.Text("Local draft") }}, func() ui.Element {
					return control.Textarea(value, control.TextareaProps{Rows: 3})
				})
			})
		})
	}, 460, 360, ui.TesterOptions{})
	a := errorAccess(t, r, ui.RoleTextField, "Profile notes")
	if !a.Invalid || !a.Multiline || !slices.Equal(a.ErrorMessage, []string{"Review the profile requirements"}) || r.HasText("Default message") {
		t.Fatal("custom content did not replace the default message with an accessible summary")
	}
	generation.Set(2)
	errors.Set(nil)
	r.Frame()
	if err := r.Click("Show requirements"); err != nil {
		t.Fatal(err)
	}
	if chosen != 2 {
		t.Fatal("the error action used an obsolete content builder")
	}
	custom.Set(false)
	errors.Set([]string{"Default message"})
	r.Frame()
	errorAccess(t, r, ui.RoleAlert, "Default message")
	if r.HasText("Profile requirements") || !slices.Equal(errorAccess(t, r, ui.RoleTextField, "Profile notes").ErrorMessage, []string{"Default message"}) {
		t.Fatal("custom content or its old error relation survived replacement")
	}
	errors.Set([]string{"", ""})
	standalone.Set(nil)
	r.Frame()
	a = errorAccess(t, r, ui.RoleTextField, "Profile notes")
	if a.Invalid || len(a.ErrorMessage) != 0 || !slices.Equal(a.DescribedBy, []string{"Keep your draft"}) || value.Get() != "draft" {
		t.Fatalf("cleared errors left stale metadata or lost the draft: %+v", a)
	}
	if _, ok := r.AccessByRole(ui.RoleAlert, ""); ok {
		t.Fatal("empty error arrays exposed an empty native alert")
	}
	standalone.Set([]string{"Standalone issue", "Standalone issue"})
	r.Frame()
	errorAccess(t, r, ui.RoleAlert, "Standalone issue")
	if _, ok := r.AccessByRole(ui.RoleList, "Validation errors"); ok {
		t.Fatal("a standalone single issue was incorrectly rendered as a list")
	}
}
