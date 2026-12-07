package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func compoundPreviewTester(s *State) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		theme.ScopeFrom(func() *theme.Tokens {
			signalField(&s.appearanceChanged).Get()
			return s.Config.Tokens(false)
		}).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(20)).Children(func() { s.comboboxCompoundPreview() })
	}, 1200, 1600)
}
func compoundOpen(t *testing.T, r *ui.Tester, label string) {
	t.Helper()
	comboboxClick(t, r, ui.RoleComboBox, label)
	r.Advance(120 * time.Millisecond)
	r.Frame()
}
func TestCreatorCompoundContentExplorerAndNativeChoice(t *testing.T) {
	s := New()
	r := compoundPreviewTester(s)
	for _, label := range []string{"Right to left", "12 DIP gap", "Icon addon"} {
		if err := r.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	p := &s.comboboxCompound
	if !signalField(&p.rtl).Peek() || !signalField(&p.extraGap).Peek() || !signalField(&p.iconAddon).Peek() {
		t.Fatal("placement configuration switches did not update")
	}
	compoundOpen(t, r, "Placement framework")
	r.Type("Remi")
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if !signalField(&p.layout).Peek().Value.Valid || signalField(&p.layout).Peek().Value.Value != "Remix" || signalField(&p.layout).Peek().Open {
		t.Fatalf("configured native Content choice=%+v", p.layout)
	}
}
func TestCreatorCompoundObjectChipsPopupFormAndPermissions(t *testing.T) {
	s := New()
	r := compoundPreviewTester(s)
	p := &s.comboboxCompound
	compoundOpen(t, r, "Trip destinations")
	r.Type("Germany")
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if len(signalField(&p.destination).Peek().Values) != 2 || signalField(&p.destination).Peek().Values[1].Code != "de" {
		t.Fatalf("typed chips selected %+v", signalField(&p.destination).Peek().Values)
	}
	if err := r.Click("Submit trip"); err != nil {
		t.Fatal(err)
	}
	if signalField(&p.submitted).Peek() != "Trip saved: Japan, Germany" {
		t.Fatalf("real form result=%q", signalField(&p.submitted).Peek())
	}
	if err := r.Click("Hide chip remove buttons"); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Remove Japan"); ok {
		t.Fatal("no-remove configuration left a remove action")
	}
	if err := r.Click("Show destination error"); err != nil {
		t.Fatal(err)
	}
	editor := comboboxAccess(t, r, ui.RoleComboBox, "Trip destinations")
	if !editor.Invalid {
		t.Fatal("Field error did not reach actual editor")
	}
	if err := r.Click("Read only destination"); err != nil {
		t.Fatal(err)
	}
	editor = comboboxAccess(t, r, ui.RoleComboBox, "Trip destinations")
	if !editor.ReadOnly {
		t.Fatal("readonly configuration did not reach native editor")
	}
	if err := r.Click("Read only destination"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Disable destination field"); err != nil {
		t.Fatal(err)
	}
	if !comboboxAccess(t, r, ui.RoleComboBox, "Trip destinations").Disabled {
		t.Fatal("multiple disabled configuration did not disable actual editor")
	}
	if err := r.Click("Disable destination field"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Group separators"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Search in dialog popup"); err != nil {
		t.Fatal(err)
	}
	compoundOpen(t, r, "Trip destinations")
	r.Type("Norway")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if len(signalField(&p.destination).Peek().Values) != 2 {
		t.Fatalf("disabled destination chosen: %+v", signalField(&p.destination).Peek().Values)
	}
}
func TestCreatorCompoundGridVirtualCollectionAndDialog(t *testing.T) {
	s := New()
	r := compoundPreviewTester(s)
	p := &s.comboboxCompound
	compoundOpen(t, r, "Grid framework")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyRight)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if !signalField(&p.grid).Peek().Value.Valid || signalField(&p.grid).Peek().Value.Value != "Remix" {
		t.Fatalf("grid navigation=%+v", p.grid)
	}
	preset := s.Config
	preset.Style = theme.StyleSera
	if err := s.ApplyPreset(preset); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	compoundOpen(t, r, "Large collection search")
	r.Type("099")
	if row := comboboxAccess(t, r, ui.RoleListItem, "Item 099"); row.Bounds.H != 36 {
		t.Fatalf("virtual collection row did not adopt Sera: %+v", row.Bounds)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if !signalField(&p.virtual).Peek().Value.Valid || signalField(&p.virtual).Peek().Value.Value != "Item 099" {
		t.Fatalf("virtual native choice=%+v", p.virtual)
	}
	if err := r.Click("Choose framework in dialog"); err != nil {
		t.Fatal(err)
	}
	r.Advance(150 * time.Millisecond)
	r.Frame()
	compoundOpen(t, r, "Dialog framework")
	r.Type("Astro")
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	r.Advance(120 * time.Millisecond)
	r.Frame()
	if !signalField(&p.dialog).Peek() || !signalField(&p.modal).Peek().Value.Valid || signalField(&p.modal).Peek().Value.Value != "Astro" {
		t.Fatalf("nested dialog choice=%+v dialog=%v", p.modal, p.dialog)
	}
	if err := r.Click("Confirm framework"); err != nil {
		t.Fatal(err)
	}
	r.Advance(150 * time.Millisecond)
	r.Frame()
	if signalField(&p.dialog).Peek() {
		t.Fatal("dialog confirm did not close")
	}
}
