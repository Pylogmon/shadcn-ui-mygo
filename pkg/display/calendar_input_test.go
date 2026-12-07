package display

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
)

func TestDatePickerInputKeyboardOpensAndDismissesNativeCalendar(t *testing.T) {
	date := ui.NewSignal(time.Date(2025, 7, 9, 0, 0, 0, 0, time.UTC))
	state := NewDatePickerInputState("2025-07-09", date.Peek())
	r := displayTester(func() {
		DatePickerInput(date, state, DatePickerInputProps{Input: control.InputProps{Label: "Date input"}, Parse: func(text string) (time.Time, error) { return time.Parse(time.DateOnly, text) }})
	})
	if err := r.Focus("Date input"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyEscape)
	if state.Open.Peek() {
		t.Fatal("Escape opened a closed calendar")
	}
	if err := r.Focus("Date input"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyDown)
	if !state.Open.Peek() {
		t.Fatal("ArrowDown did not open the calendar")
	}
	r.Key(0, ui.KeyEscape)
	if state.Open.Peek() {
		t.Fatal("Escape did not dismiss the opened calendar")
	}
}

func TestDatePickerInputUsesLatestCompositionForArrowDown(t *testing.T) {
	date := ui.NewSignal(time.Time{})
	state := NewDatePickerInputState("", time.Time{})
	r := displayTester(func() {
		DatePickerInput(date, state, DatePickerInputProps{Input: control.InputProps{Label: "Date input"}, Parse: func(text string) (time.Time, error) { return time.Parse(time.DateOnly, text) }})
	})
	if err := r.Focus("Date input"); err != nil {
		t.Fatal(err)
	}
	r.Compose("2025-07-09", 10)
	r.Key(0, ui.KeyDown)
	if state.Open.Peek() {
		t.Fatal("ArrowDown interrupted native preedit")
	}
	r.Type("2025-07-09")
	r.Key(0, ui.KeyDown)
	if !state.Open.Peek() {
		t.Fatal("a completed native edit did not allow ArrowDown")
	}
}

func TestDatePickerInputNativeParseDraftBrowseAndSelection(t *testing.T) {
	loc := time.FixedZone("Recipe", 8*3600)
	value := ui.NewSignal(time.Date(2025, 6, 1, 14, 35, 10, 123, loc))
	state := NewDatePickerInputState("June 01, 2025", value.Peek())
	version, parses, changes, submits := 1, []int{}, 0, 0
	var parts DatePickerInputParts
	var editor *ui.TextInputElement
	selection := func() [2]int { a, b := editor.TextSelection(); return [2]int{a, b} }
	r := displayTester(func() {
		control.Field(control.FieldProps{Label: "Subscription date", Error: state.Error.Peek()}, func() ui.Element {
			parts = DatePickerInput(value, state, DatePickerInputProps{Input: control.InputProps{Label: "Date query", Editor: &editor, OnSubmit: func(string) { submits++ }}, TriggerLabel: "Choose subscription date", Calendar: CalendarProps{Location: loc}, Parse: func(text string) (time.Time, error) {
				parses = append(parses, version)
				date, err := time.ParseInLocation("January 02, 2006", text, loc)
				if err != nil {
					return time.Time{}, fmt.Errorf("Use June 12, 2025")
				}
				return time.Date(date.Year(), date.Month(), date.Day(), 14, 35, 10, 123, loc), nil
			}, OnChange: func(time.Time) { changes++ }})
			return parts.Root
		})
	})
	clickAccessible(t, r, ui.RoleTextField, "Subscription date")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("June 12, 2025")
	r.Frame()
	if value.Get().Day() != 12 || value.Get().Hour() != 14 || value.Get().Nanosecond() != 123 || value.Get().Location() != loc || state.Error.Peek() != "" || changes != 1 || len(parses) != 1 || parses[0] != 1 {
		t.Fatalf("valid parse value%v error%q callbacks%v/%d", value.Get(), state.Error, parses, changes)
	}
	before, month := value.Get(), state.Month.Peek()
	version = 2
	r.Frame()
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("not a date")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if value.Get() != before || state.Month.Peek() != month || state.Text.Peek() != "not a date" || state.Error.Peek() == "" || changes != 1 || submits != 1 || parses[len(parses)-1] != 2 {
		t.Fatalf("invalid draft/date/submit %+v value%v callbacks%v/%d submit%d", state, value.Get(), parses, changes, submits)
	}
	if n, _ := r.AccessByRole(ui.RoleTextField, "Subscription date"); !n.Invalid {
		t.Fatal("parse error was not exposed on actual native editor")
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("June 12, 2025")
	r.Frame()
	caret := selection()
	r.Key(0, ui.KeyDown)
	r.Frame()
	if !state.Open.Peek() {
		t.Fatal("ArrowDown did not open Calendar")
	}
	clickAccessible(t, r, ui.RoleButton, "Next month")
	if state.Text.Peek() != "June 12, 2025" || value.Get() != before || selection() != caret {
		t.Fatalf("browsing changed date/text/native selection: %+v selection%v/%v", state, selection(), caret)
	}
	clickAccessible(t, r, ui.RoleButton, "July 15, 2025")
	if value.Get().Month() != time.July || value.Get().Day() != 15 || value.Get().Hour() != 14 || value.Get().Nanosecond() != 123 || value.Get().Location() != loc || state.Text.Peek() != "July 15, 2025" || state.Open.Peek() || state.Error.Peek() != "" || changes != 2 {
		t.Fatalf("calendar publication value%v state%+v changes%d", value.Get(), state, changes)
	}
	if !r.Focused("Choose subscription date") {
		t.Fatal("calendar choice did not restore native trigger focus")
	}
}

func TestDatePickerInputPersianParseAndNativeComposition(t *testing.T) {
	initial, _ := (PersianDate{1404, 3, 22}).Time(time.UTC)
	value := ui.NewSignal(initial)
	state := NewDatePickerInputState("1404/03/22", value.Peek())
	parses, submits := 0, 0
	var inputs []string
	r := displayTester(func() {
		DatePickerInput(value, state, DatePickerInputProps{Input: control.InputProps{Label: "Persian input", OnSubmit: func(string) { submits++ }}, Calendar: CalendarProps{System: CalendarPersian, Location: time.UTC}, TriggerLabel: "Choose Persian date", Parse: func(text string) (time.Time, error) {
			parses++
			inputs = append(inputs, text)
			p := PersianDate{}
			if n, _ := fmt.Sscanf(text, "%d/%d/%d", &p.Year, &p.Month, &p.Day); n != 3 {
				return time.Time{}, fmt.Errorf("Use 1404/03/22")
			}
			return p.Time(time.UTC)
		}, Format: func(date time.Time) string {
			if date.IsZero() {
				return ""
			}
			p, _ := PersianDateOf(date)
			return fmt.Sprintf("%04d/%02d/%02d", p.Year, p.Month, p.Day)
		}})
	})
	clickAccessible(t, r, ui.RoleTextField, "Persian input")
	r.Key(ui.Cmd, ui.KeyA)
	r.Compose("1404/03/23", 10)
	r.Frame()
	if parses != 0 || submits != 0 {
		t.Fatalf("preedit parsed/submitted: %d/%d", parses, submits)
	}
	r.Type("1404/03/23")
	r.Frame()
	if p, _ := PersianDateOf(value.Get()); p != (PersianDate{1404, 3, 23}) || parses != 1 {
		t.Fatalf("native commit %+v parses%d text%q error%q inputs%v", p, parses, state.Text, state.Error, inputs)
	}
	// The candidate's Enter goes to the IME. Commit its text separately.
	r.Key(ui.Cmd, ui.KeyA)
	r.Compose("1404/03/24", 10)
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if parses != 1 || submits != 0 {
		t.Fatal("composition Enter parsed or submitted the editor")
	}
	r.Type("1404/03/24")
	if p, _ := PersianDateOf(value.Get()); p != (PersianDate{1404, 3, 24}) || parses != 2 || submits != 0 {
		t.Fatalf("candidate committed %+v, parses=%d submits=%d", p, parses, submits)
	}

	r.Key(0, ui.KeyDown)
	r.Frame()
	if !state.Open.Peek() || !r.HasText("خرداد ۱۴۰۴") {
		t.Fatal("parsed real date did not open Persian month")
	}
	model := modelFor(CalendarPersian)
	target, _ := (PersianDate{1404, 3, 25}).Time(time.UTC)
	clickAccessible(t, r, ui.RoleButton, model.label("en-US", target, false))
	if state.Text.Peek() != "1404/03/25" || state.Open.Peek() || value.Get() != target {
		t.Fatalf("Persian selection did not format/commit %+v %v", state, value.Get())
	}
}
