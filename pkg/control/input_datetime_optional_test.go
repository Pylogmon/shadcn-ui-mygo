package control_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

func TestDateInputOptionalDraftPublishesSameDayAndClears(t *testing.T) {
	loc := time.FixedZone("local date", 9*3600)
	seed := time.Date(2026, 11, 10, 14, 35, 20, 123, loc)
	value, empty := ui.NewSignal(seed), ui.NewSignal(true)
	var changes []time.Time
	var presence []bool
	r := typedTester(func() {
		control.Field(control.FieldProps{Label: "Date", Description: "Choose a day"}, func() ui.Element {
			return control.DateInput(value, control.DateInputProps{
				Optional: control.DateTimeOptionalProps{Empty: empty, Placeholder: "Pick a date", OnEmptyChange: func(v bool) { presence = append(presence, v) }},
				OnChange: func(v time.Time) { changes = append(changes, v) },
			})
		})
	})
	field, ok := r.AccessByRole(ui.RolePopUpButton, "Date")
	if !ok || field.Value != "" || !r.HasText("Pick a date") || !slices.Contains(field.DescribedBy, "Choose a day") {
		t.Fatalf("empty trigger metadata: %+v", field)
	}
	typedRoleClick(t, r, ui.RolePopUpButton, "Date")
	typedClick(t, r, "November 12, 2026")
	if !empty.Get() || value.Get() != seed || len(changes) != 0 || len(presence) != 0 {
		t.Fatal("date draft leaked before Apply")
	}
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Date") || !empty.Get() || value.Get() != seed {
		t.Fatal("Escape lost the model or return focus")
	}
	r.Key(0, ui.KeyEnter)
	typedRoleClick(t, r, ui.RoleButton, "Apply")
	if empty.Get() || value.Get() != seed || !r.Focused("Date") || !slices.Equal(changes, []time.Time{seed}) || !slices.Equal(presence, []bool{false}) {
		t.Fatalf("applying the seed day: %v empty=%t changes=%v presence=%v", value.Get(), empty.Get(), changes, presence)
	}
	r.Key(0, ui.KeyDelete)
	if !empty.Get() || value.Get() != seed || len(changes) != 1 || !slices.Equal(presence, []bool{false, true}) {
		t.Fatalf("clearing the date changed its retained value: %v %t %v %v", value.Get(), empty.Get(), changes, presence)
	}
	r.Key(0, ui.KeyEnter)
	typedClick(t, r, "November 12, 2026")
	typedRoleClick(t, r, ui.RoleButton, "Apply")
	want := seed.AddDate(0, 0, 2)
	if empty.Get() || value.Get() != want || !slices.Equal(changes, []time.Time{seed, want}) {
		t.Fatalf("calendar selection did not preserve location and clock: %v", value.Get())
	}
}

func TestTimeInputOptionalNativeSegmentsAndReplacement(t *testing.T) {
	loc := time.FixedZone("local clock", -8*3600)
	seed := time.Date(2026, 11, 10, 0, 0, 0, 42, loc)
	value, empty, disabled := ui.NewSignal(seed), ui.NewSignal(true), ui.NewSignal(false)
	var changes []time.Time
	var presence []bool
	r := typedTester(func() {
		control.Field(control.FieldProps{Label: "Alarm", DisabledSource: disabled.Get}, func() ui.Element {
			return control.TimeInput(value, control.TimeInputProps{
				Label:    "Alarm",
				Optional: control.DateTimeOptionalProps{Empty: empty, OnEmptyChange: func(v bool) { presence = append(presence, v) }},
				OnChange: func(v time.Time) { changes = append(changes, v) },
			})
		})
	})
	r.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24, FirstWeekday: time.Monday})
	typedRoleClick(t, r, ui.RolePopUpButton, "Alarm")
	r.Key(0, ui.KeyTab)
	if hours, ok := r.AccessByRole(ui.RoleStepper, "Alarm hours"); !ok || !hours.Focused {
		t.Fatalf("Tab did not reach the first native segment: %+v", hours)
	}
	r.Key(0, ui.KeyUp)
	if !empty.Get() || value.Get() != seed || len(changes) != 0 {
		t.Fatal("unconfirmed segment edit changed the model")
	}
	typedRoleClick(t, r, ui.RoleButton, "Cancel")
	if !r.Focused("Alarm") || !empty.Get() || value.Get() != seed {
		t.Fatal("Cancel lost the model or return focus")
	}
	r.Key(0, ui.KeyEnter)
	typedRoleClick(t, r, ui.RoleButton, "Apply")
	trigger, _ := r.AccessByRole(ui.RolePopUpButton, "Alarm")
	if empty.Get() || value.Get() != seed || trigger.Value != "00:00" || !slices.Equal(changes, []time.Time{seed}) {
		t.Fatalf("midnight was not a present value: %v empty=%t field=%+v changes=%v", value.Get(), empty.Get(), trigger, changes)
	}
	r.Key(0, ui.KeyEnter)
	typedRoleClick(t, r, ui.RoleStepper, "Alarm hours")
	r.Key(0, ui.KeyUp)
	external := seed.Add(22 * time.Hour)
	value.Set(external)
	r.Frame()
	if _, open := r.AccessByRole(ui.RoleButton, "Apply"); open || !slices.Equal(changes, []time.Time{seed}) {
		t.Fatal("external replacement retained the stale draft or called OnChange")
	}
	typedRoleClick(t, r, ui.RolePopUpButton, "Alarm")
	typedRoleClick(t, r, ui.RoleButton, "Clear")
	if !empty.Get() || value.Get() != external || !r.Focused("Alarm") || !slices.Equal(presence, []bool{false, true}) {
		t.Fatal("Clear did not preserve the external clock")
	}
	disabled.Set(true)
	r.Frame()
	r.Key(0, ui.KeyEnter)
	if _, open := r.AccessByRole(ui.RoleButton, "Apply"); open {
		t.Fatal("disabled time picker opened")
	}
}

func TestDateTimeReadOnlyFieldsCopyLocalizedValuesAndKeepPresence(t *testing.T) {
	loc := time.FixedZone("wall clock", -8*3600)
	seed := time.Date(2026, 11, 10, 7, 6, 4, 42, loc)
	for _, tc := range []struct {
		name, displayed, updated string
		clock                    bool
	}{
		{name: "date", displayed: "10/11/2026", updated: "12/11/2026"},
		{name: "time", displayed: "07:06", updated: "08:06", clock: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value, empty, changes, presence := ui.NewSignal(seed), ui.NewSignal(false), 0, 0
			var handle ui.Element
			r := typedTester(func() {
				control.Field(control.FieldProps{Label: "Scheduled", Description: "Local time", Error: "Check schedule"}, func() ui.Element {
					changed := func(time.Time) { changes++ }
					if tc.clock {
						return control.TimeInput(value, control.TimeInputProps{ReadOnly: true, Handle: &handle, OnChange: changed,
							Optional: control.DateTimeOptionalProps{Empty: empty, Placeholder: "No time set", AutoFocus: true, OnEmptyChange: func(bool) { presence++ }}})
					}
					return control.DateInput(value, control.DateInputProps{ReadOnly: true, AutoFocus: true, Handle: &handle, OnChange: changed})
				})
			})
			r.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24, FirstWeekday: time.Monday})
			field, ok := r.AccessByRole(ui.RoleTextField, "Scheduled")
			if !ok || !field.ReadOnly || !field.Focused || !field.Invalid || field.Value != tc.displayed ||
				!slices.Contains(field.DescribedBy, "Local time") || !slices.Contains(field.ErrorMessage, "Check schedule") {
				t.Fatalf("read-only editor metadata: %+v", field)
			}
			r.Command("selectAll")
			r.Command("copy")
			if r.Clipboard() != tc.displayed {
				t.Fatalf("native copy=%q want=%q", r.Clipboard(), tc.displayed)
			}
			r.SetClipboard("new value")
			r.Command("paste")
			r.Key(0, ui.KeyBackspace)
			r.Key(0, ui.KeyEnter)
			if value.Get() != seed || empty.Get() || changes != 0 || presence != 0 {
				t.Fatalf("read-only input changed: value=%v empty=%t changes=%d presence=%d", value.Get(), empty.Get(), changes, presence)
			}
			if _, open := r.AccessByRole(ui.RoleButton, "Apply"); open {
				t.Fatal("read-only field opened an editable picker")
			}
			value.Set(seed.AddDate(0, 0, 2).Add(time.Hour))
			r.Frame()
			updated, _ := r.AccessByRole(ui.RoleTextField, "Scheduled")
			if updated.Value != tc.updated || changes != 0 || presence != 0 {
				t.Fatalf("model refresh left a stale native value or fired callbacks: %+v", updated)
			}
			if tc.clock {
				empty.Set(true)
				r.Frame()
				placeholder, _ := r.AccessByRole(ui.RoleTextField, "Scheduled")
				if placeholder.Value != "" || placeholder.Placeholder != "No time set" || value.Get().IsZero() || presence != 0 {
					t.Fatalf("read-only empty state lost its placeholder or retained time: %+v", placeholder)
				}
			}
		})
	}
}

func TestTimeInputOptionalAutoFocusOpensOnlyOnActivation(t *testing.T) {
	value, empty := ui.NewSignal(time.Time{}), ui.NewSignal(true)
	r := typedTester(func() {
		control.TimeInput(value, control.TimeInputProps{Label: "Alarm", Optional: control.DateTimeOptionalProps{Empty: empty, AutoFocus: true}})
	})
	trigger, ok := r.AccessByRole(ui.RolePopUpButton, "Alarm")
	if !ok || !trigger.Focused || trigger.Expanded {
		t.Fatalf("initial optional time trigger: %+v", trigger)
	}
	r.Key(0, ui.KeyEnter)
	if _, open := r.AccessByRole(ui.RoleDialog, "Alarm"); !open {
		t.Fatal("Enter did not open the time picker")
	}
	r.Key(0, ui.KeyEscape)
	if trigger, ok = r.AccessByRole(ui.RolePopUpButton, "Alarm"); !ok || trigger.Expanded || !trigger.Focused || !empty.Get() || !value.Get().IsZero() {
		t.Fatalf("Escape did not restore focus and keep the empty value: %+v", trigger)
	}
}

func TestDateInputReadOnlyDiscardsOpenPickerBeforeEditingResumes(t *testing.T) {
	for _, optional := range []bool{false, true} {
		name := "required"
		if optional {
			name = "optional"
		}
		t.Run(name, func(t *testing.T) {
			value := ui.NewSignal(time.Date(2026, 11, 10, 14, 35, 20, 123, time.UTC))
			readOnly, empty := ui.NewSignal(false), ui.NewSignal(false)
			r := typedTester(func() {
				ui.DynamicOn(readOnly.Get, func(readOnly bool) {
					p := control.DateInputProps{Label: "Date", ReadOnly: readOnly, AutoFocus: true}
					if optional {
						p.Optional.Empty = empty
					}
					control.DateInput(value, p).Key("controlled date")
				})
			})
			r.Key(0, ui.KeyEnter)
			if field, ok := r.AccessByRole(ui.RolePopUpButton, "Date"); !ok || !field.Expanded {
				t.Fatalf("failed to open date picker: %+v", field)
			}
			readOnly.Set(true)
			r.Frame()
			if field, ok := r.AccessByRole(ui.RoleTextField, "Date"); !ok || !field.ReadOnly {
				t.Fatalf("failed to show read-only date: %+v", field)
			}
			readOnly.Set(false)
			r.Frame()
			if field, ok := r.AccessByRole(ui.RolePopUpButton, "Date"); !ok || field.Expanded {
				t.Fatalf("return to editing reopened a discarded picker: %+v", field)
			}
		})
	}
}

func TestDateInputOptionalZeroSeedAndPresenceVeto(t *testing.T) {
	var value *ui.Signal[time.Time] = ui.NewSignal(*new(time.Time))
	empty, reject, changes := ui.NewSignal(true), true, 0
	var client *ui.Context
	r := typedTester(func() {
		client = ui.Current()
		control.DateInput(value, control.DateInputProps{
			Label: "Date", OnChange: func(time.Time) { changes++ },
			Optional: control.DateTimeOptionalProps{Empty: empty, OnEmptyChange: func(wasCleared bool) {
				if reject && !wasCleared {
					empty.Set(true)
				}
			}},
		})
	})
	typedRoleClick(t, r, ui.RolePopUpButton, "Date")
	typedRoleClick(t, r, ui.RoleButton, "Apply")
	if !empty.Get() || !value.Get().IsZero() || changes != 0 {
		t.Fatalf("veto published the picker draft: %v empty=%t changes=%d", value.Get(), empty.Get(), changes)
	}
	reject = false
	r.Key(0, ui.KeyEnter)
	typedRoleClick(t, r, ui.RoleButton, "Apply")
	now := client.Now().In(time.Local)
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	if empty.Get() || value.Get() != today || changes != 1 {
		t.Fatalf("zero seed opened or published the wrong day: %v want %v", value.Get(), today)
	}
}
