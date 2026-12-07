package desktop

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDesktopDatePickerInputPublishesInCurrentParent(t *testing.T) {
	for _, mode := range []struct {
		name      string
		native    bool
		direction ui.Direction
		placement mygo.Placement
		offset    float32
	}{
		{"styled", false, ui.LeftToRight, mygo.PlacementBottomEnd, -8},
		{"native-rtl", true, ui.RightToLeft, mygo.PlacementBottomStart, 8},
	} {
		t.Run(mode.name, func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			date := ui.NewSignal(desktopCivil(2025, time.June, 1))
			state := display.NewDatePickerInputState("June 01, 2025", date.Peek())
			version, changes := 1, 0
			var events []int
			parent := ui.NewTesterWith(func() {
				theme.Apply()

				ui.Column().Direction(mode.direction).Style(s.Padding(16)).Children(func() {
					build := DatePickerInput
					if mode.native {
						build = NativeDatePickerInput
					}
					parts, err := build(host, "subscription", date, state, DatePickerInputProps{DatePickerInputProps: display.DatePickerInputProps{
						Input: control.InputProps{Label: "Subscription date"}, Calendar: display.CalendarProps{Location: time.UTC, Caption: display.CalendarCaptionDropdown},
						Parse:    func(query string) (time.Time, error) { return time.Parse("2006-01-02", query) },
						OnChange: func(time.Time) { events = append(events, version) },
					}})
					if err != nil {
						t.Fatal(err)
					}
					parts.Root.OnChange(func() { changes++ })
				})
			}, 420, 180, ui.TesterOptions{ReduceMotion: true})
			pickerClickRole(t, parent, ui.RoleTextField, "Subscription date")
			parent.Key(ui.Cmd, ui.KeyA)
			parent.Type("2025-07-09")
			parent.Key(0, ui.KeyDown)
			parent.Frame()
			if len(backend.surfaces) != 1 || !state.Open.Peek() || changes != 1 || date.Get() != desktopCivil(2025, time.July, 9) {
				t.Fatalf("typed date and keyboard open did not reach the same model: %v, %+v, %d", date.Get(), state, changes)
			}
			surface := backend.surfaces[0]
			trigger, ok := parent.AccessByRole(ui.RoleButton, "Select date")
			if !ok || surface.spec.SystemPopover != mode.native || surface.spec.Placement != mode.placement || surface.spec.Gap != 10 || surface.spec.Anchor.X != trigger.Bounds.X+mode.offset {
				t.Fatalf("hosted picker anchor: %+v with trigger %+v", surface.spec, trigger.Bounds)
			}
			child := pickerChild(t, backend)
			if a, ok := child.AccessByRole(ui.RoleButton, "July 9, 2025"); !ok || !a.Checked || parent.HasText("July 9, 2025") {
				t.Fatal("reopened child did not show the typed date in July")
			}
			version = 2
			parent.Frame()
			pickerClickRole(t, child, ui.RoleButton, "July 14, 2025")
			if len(events) != 1 {
				t.Fatal("child ran the parent change callback")
			}
			parent.Frame()
			if state.Text.Peek() != "July 14, 2025" || date.Get() != desktopCivil(2025, time.July, 14) || state.Open.Peek() || !parent.Focused("Select date") || changes != 2 || len(events) != 2 || events[1] != 2 {
				t.Fatalf("commit did not publish once to the latest build and restore focus: %v, %+v, %d, %v", date.Get(), state, changes, events)
			}
			parent.Frame()
			pickerClickRole(t, parent, ui.RoleTextField, "Subscription date")
			parent.Key(ui.Cmd, ui.KeyA)
			parent.Type("unfinished")
			parent.Key(0, ui.KeyDown)
			parent.Frame()
			if len(backend.surfaces) != 2 || state.Error.Peek() == "" || date.Get().Day() != 14 {
				t.Fatalf("editing an invalid draft erased the last date or blocked browsing: %+v", state)
			}
			child = pickerChild(t, backend)
			pickerClickRole(t, child, ui.RoleButton, "Next month")
			// Escape in the platform flyout invokes the backend close callback.
			changesAfterEditing := changes
			if changesAfterEditing != 3 {
				t.Fatalf("edit event count=%d, want one event for the invalid draft", changesAfterEditing)
			}
			backend.surfaces[1].dismiss()
			parent.Frame()
			if changes != changesAfterEditing || len(events) != 2 || state.Open.Peek() || state.Text.Peek() != "unfinished" || date.Get().Day() != 14 || !parent.Focused("Select date") {
				t.Fatalf("escape committed or cleared the draft: %v, %+v, %v", date.Get(), state, events)
			}
		})
	}
}

func TestDesktopDateRangePickerPublishesAnIncompleteLiveRange(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	var dates *ui.Signal[display.DateRange] = ui.NewSignal(*new(display.DateRange))
	var changed, cancelled int
	parent := ui.NewTesterWith(func() {
		theme.Apply()

		_, err := DateRangePicker(host, "range", dates, DatePickerProps{
			Label: "Schedule", KeepOpenOnSelect: true, LiveRange: true,
			Calendar:      display.CalendarProps{DefaultMonth: desktopCivil(2025, time.June, 1), Location: time.UTC, Min: 2, ExtendRange: true},
			OnRangeChange: func(display.DateRange) { changed++ }, OnCancel: func() { cancelled++ },
		})
		if err != nil {
			t.Fatal(err)
		}
	}, 420, 140, ui.TesterOptions{ReduceMotion: true})
	pickerClickRole(t, parent, ui.RoleButton, "Schedule")
	child := pickerChild(t, backend)
	pickerClickRole(t, child, ui.RoleButton, "June 9, 2025")
	parent.Frame()
	if dates.Get().From != desktopCivil(2025, time.June, 9) || !dates.Get().To.IsZero() || !parent.HasText("Jun 9, 2025") || changed != 1 || backend.surfaces[0].closes != 0 {
		t.Fatalf("the first endpoint did not publish immediately: %+v", dates.Get())
	}
	pickerClickRole(t, child, ui.RoleButton, "June 10, 2025")
	parent.Frame()
	if dates.Get().From != desktopCivil(2025, time.June, 10) || !dates.Get().To.IsZero() || changed != 2 {
		t.Fatalf("invalid range length did not start a new range: %+v", dates.Get())
	}
	pickerClickRole(t, child, ui.RoleButton, "June 12, 2025")
	parent.Frame()
	backend.surfaces[0].dismiss()
	parent.Frame()
	if dates.Get().From != desktopCivil(2025, time.June, 10) || dates.Get().To != desktopCivil(2025, time.June, 12) || changed != 3 || cancelled != 0 || !parent.Focused("Schedule") {
		t.Fatalf("dismissal rolled back a published range or failed to restore focus: %+v, changes=%d, cancelled=%d", dates.Get(), changed, cancelled)
	}
}
