package desktop

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func desktopCivil(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
func pickerClickRole(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) {
	t.Helper()
	info, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %q role %v: %v", label, role, r.Texts())
	}
	r.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}
func pickerChild(t *testing.T, b *fakeBackend) *ui.Tester {
	t.Helper()
	if len(b.surfaces) == 0 {
		t.Fatal("native date surface was not created")
	}
	r := ui.NewTester(b.surfaces[len(b.surfaces)-1].view, 680, 500)
	r.Advance(250 * time.Millisecond)
	return r
}

func TestDesktopDatePickerRestylesCalendarAndNavigationInPlace(t *testing.T) {
	b := &fakeBackend{}
	host := NewHostWithBackend(b)
	tokens := theme.Light()
	tokens.Primary = s.RGB(220, 20, 40)
	value := ui.NewSignal(desktopCivil(2032, time.January, 6))
	tokenSource := ui.NewSignalFunc(tokens, nil)
	variant := ui.NewSignal(control.Ghost)
	p := DatePickerProps{Label: "Styled date", CalendarSource: func() display.CalendarProps {
		v := variant.Get()
		return display.CalendarProps{NavigationVariant: &v}
	}}
	opts := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.ScopeFrom(tokenSource.Get).Style(s.Padding(12)).Children(func() {

			if _, err := DatePicker(host, "styled", value, p); err != nil {
				t.Fatal(err)
			}
		})
	}, 420, 180, opts)
	if err := parent.Click("Styled date"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	nav := func(width float32, filled bool) {
		t.Helper()
		button, ok := child.AccessByRole(ui.RoleButton, "Previous month")
		r := button.Bounds
		pixel := child.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+4))
		if !ok || r.W != width || (pixel.R == 220 && pixel.G == 20) != filled {
			t.Fatalf("previous button bounds=%+v pixel=%v, want width %v and filled=%v", r, pixel, width, filled)
		}
	}
	nav(32, false)
	surface := b.surfaces[0]
	variant.Set(control.Default)
	parent.Frame()
	if !child.FrameRequested() {
		t.Fatal("changing the navigation variant did not wake the open child")
	}
	child.Frame()
	nav(32, true)
	mira := *tokens
	mira.Style = theme.StyleMira
	tokenSource.Set(&mira)
	parent.Frame()
	child.Frame()
	nav(24, true)
	if len(b.surfaces) != 1 || surface.closes != 0 || value.Get() != desktopCivil(2032, time.January, 6) {
		t.Fatal("style change reopened the window or committed a date")
	}
}

func TestDesktopDatePickerPairsSeparateContextAndCommitOnce(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(map[bool]string{false: "shadcn", true: "native"}[native], func(t *testing.T) {
			b := &fakeBackend{}
			h := NewHostWithBackend(b)
			loc := time.FixedZone("Test offset", -5*3600)
			value := ui.NewSignal(time.Date(2026, 11, 9, 14, 35, 10, 123, loc))
			changed, callbacks := 0, 0
			parentTokens := theme.Preset("violet", true)
			var parentContext *ui.Context
			var childPrimary, childNativeAccent s.Color
			props := DatePickerProps{Label: "Project date", Calendar: display.CalendarProps{Location: loc, MinDate: desktopCivil(2026, 11, 9), MaxDate: desktopCivil(2026, 11, 13), Disabled: func(d time.Time) bool { return d.Day() == 10 }, Hidden: func(d time.Time) bool { return d.Day() == 11 }}, OnChange: func(time.Time) { callbacks++ }, Footer: func() {
				child := ui.Current()
				if child == parentContext {
					t.Fatal("picker reused parent frame context")
				}
				childPrimary, childNativeAccent = theme.TokensOf().Primary, child.Theme().Accent
				ui.Text("Child footer")
			}}
			parent := ui.NewTester(func() {
				c := ui.Current()
				parentContext = c
				c.SetTheme(parentTokens.Theme())

				ui.Column().Style(s.Padding(16)).Children(func() {
					var e ui.Element
					var err error
					if native {
						e, err = NativeDatePicker(h, "project-date", value, props)
					} else {
						e, err = DatePicker(h, "project-date", value, props)
					}
					if err != nil {
						t.Fatal(err)
					}
					e.OnChange(func() {
						changed++
					})
				})
			}, 420, 160)
			if err := parent.Click("Project date"); err != nil {
				t.Fatal(err)
			}
			if b.surfaces[0].spec.SystemPopover != native || !b.surfaces[0].spec.FitContent {
				t.Fatalf("paired native configuration %+v", b.surfaces[0].spec)
			}
			if parent.HasText("November 2026") {
				t.Fatal("date calendar painted into the parent tree")
			}
			child := pickerChild(t, b)
			if !child.HasText("Child footer") {
				t.Fatal("typed child footer did not render")
			}
			if native {
				if childPrimary != childNativeAccent || childPrimary == parentTokens.Primary {
					t.Fatal("native date calendar did not alias its own platform accent")
				}
			} else if childPrimary != parentTokens.Primary {
				t.Fatal("shadcn date calendar lost its semantic theme")
			}
			child.Key(0, ui.KeyRight)
			if value.Get().Day() != 9 || changed != 0 {
				t.Fatal("keyboard browsing committed before activation")
			}
			child.Key(0, ui.KeyEnter)
			parent.Frame()
			if value.Get().Day() != 12 || value.Get().Hour() != 14 || value.Get().Minute() != 35 || value.Get().Second() != 10 || value.Get().Nanosecond() != 123 || value.Get().Location() != loc {
				t.Fatalf("selection lost constraints or wall clock: %v", value.Get())
			}
			if changed != 1 || callbacks != 1 {
				t.Fatalf("change events=%d callbacks=%d", changed, callbacks)
			}
			parent.Frame()
			if changed != 1 || callbacks != 1 {
				t.Fatal("date commit was delivered twice")
			}
			if !parent.Focused("Project date") {
				t.Fatal("selection did not restore the current parent trigger")
			}
		})
	}
}

func TestDesktopDatePickerEscapeClosesBeforeAnotherSelection(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			original := desktopCivil(2028, time.January, 31)
			value := ui.NewSignal(original)
			cancelled, changed := 0, 0
			parent := ui.NewTester(func() {

				_, err := datePicker(host, "date", value, nil, DatePickerProps{
					Label:    "Choose date",
					OnCancel: func() { cancelled++ },
					OnChange: func(time.Time) { changed++ },
				}, native)
				if err != nil {
					t.Fatal(err)
				}
			}, 400, 160)
			pickerClickRole(t, parent, ui.RoleButton, "Choose date")
			child := pickerChild(t, backend)
			child.Key(0, ui.KeyPageDown)
			child.Key(0, ui.KeyEscape)
			child.Key(0, ui.KeyEnter)
			parent.Frame()
			if value.Get() != original || changed != 0 || cancelled != 1 || host.IsOpen("date") || !parent.Focused("Choose date") {
				t.Fatalf("value=%v changed=%d cancelled=%d open=%v", value.Get(), changed, cancelled, host.IsOpen("date"))
			}
		})
	}
}

func TestDesktopDatePickerSkipsDisabledMonthTarget(t *testing.T) {
	for _, native := range []bool{false, true} {
		t.Run(fmt.Sprintf("native=%t", native), func(t *testing.T) {
			backend := &fakeBackend{}
			host := NewHostWithBackend(backend)
			original := desktopCivil(2028, time.January, 31)
			value := ui.NewSignal(original)
			disabled := desktopCivil(2028, time.February, 29)
			changes := 0
			parent := ui.NewTester(func() {

				_, err := datePicker(host, "date", value, nil, DatePickerProps{
					Label:    "Choose date",
					Calendar: display.CalendarProps{Disabled: func(d time.Time) bool { return d == disabled }},
					OnChange: func(time.Time) { changes++ },
				}, native)
				if err != nil {
					t.Fatal(err)
				}
			}, 400, 160)
			pickerClickRole(t, parent, ui.RoleButton, "Choose date")
			child := pickerChild(t, backend)
			child.Key(0, ui.KeyPageDown)
			if value.Get() != original || changes != 0 || !host.IsOpen("date") {
				t.Fatalf("browsing committed %v (%d changes), open=%t", value.Get(), changes, host.IsOpen("date"))
			}
			child.Key(0, ui.KeyEnter)
			parent.Frame()
			if want := desktopCivil(2028, time.March, 29); value.Get() != want || changes != 1 || host.IsOpen("date") || !parent.Focused("Choose date") {
				t.Fatalf("committed %v, want %v; changes=%d open=%t focus=%t", value.Get(), want, changes, host.IsOpen("date"), parent.Focused("Choose date"))
			}
		})
	}
}

func TestDesktopDatePickerRefreshesWeekBoundaryKeysWhileOpen(t *testing.T) {
	backend := &fakeBackend{}
	host := NewHostWithBackend(backend)
	value := ui.NewSignal(desktopCivil(2026, time.December, 2))
	weekBoundary := ui.NewSignal(false)
	props := DatePickerProps{Label: "Choose date", CalendarSource: func() display.CalendarProps {
		return display.CalendarProps{Locale: "en-GB", WeekBoundaryKeys: weekBoundary.Get()}
	}}
	parent := ui.NewTester(func() {

		if _, err := DatePicker(host, "date", value, props); err != nil {
			t.Fatal(err)
		}
	}, 400, 160)
	pickerClickRole(t, parent, ui.RoleButton, "Choose date")
	child := pickerChild(t, backend)
	weekBoundary.Set(true)
	parent.Frame()
	if len(backend.surfaces) != 1 {
		t.Fatal("switching boundary keys created a second popup")
	}
	child.Frame()
	child.Key(0, ui.KeyHome)
	child.Key(0, ui.KeyEnter)
	parent.Frame()
	if want := desktopCivil(2026, time.November, 30); value.Get() != want {
		t.Fatalf("open calendar committed %v, want %v", value.Get(), want)
	}
}

func TestDesktopDateTimeDraftCancelConstraintsAndApply(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal(time.Date(2026, 11, 9, 14, 30, 0, 0, time.UTC))
	initial := value.Get()
	changes, cancels := 0, 0
	p := DatePickerProps{Label: "Date and time", ShowTime: true, Calendar: display.CalendarProps{Location: time.UTC, DefaultMonth: desktopCivil(2026, 11, 1), MinDate: desktopCivil(2026, 11, 9), MaxDate: desktopCivil(2026, 11, 12), Disabled: func(d time.Time) bool { return d.Hour() == 15 }}, OnCancel: func() { cancels++ }}
	parent := ui.NewTester(func() {
		theme.Apply()

		e, err := DatePicker(h, "datetime", value, p)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 400, 170)
	if err := parent.Click("Date and time"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	pickerClickRole(t, child, ui.RoleButton, "November 10, 2026")
	if value.Get() != initial || changes != 0 {
		t.Fatal("date-time draft published before Apply")
	}
	pickerClickRole(t, child, ui.RoleButton, "Cancel")
	parent.Frame()
	if value.Get() != initial || changes != 0 || cancels != 1 {
		t.Fatalf("cancel value=%v changes=%d cancels=%d", value.Get(), changes, cancels)
	}
	if err := parent.Click("Date and time"); err != nil {
		t.Fatal(err)
	}
	child = pickerChild(t, b)
	pickerClickRole(t, child, ui.RoleButton, "November 10, 2026")
	pickerClickRole(t, child, ui.RoleStepper, "Time hours")
	child.Key(0, ui.KeyUp)
	// 15:30 is forbidden by the complete-timestamp matcher; native segmented
	// editing is rolled back to 14:30 before the next accepted key.
	child.Key(0, ui.KeyDown)
	pickerClickRole(t, child, ui.RoleButton, "Apply")
	parent.Frame()
	if value.Get().Day() != 10 || value.Get().Hour() != 13 || value.Get().Minute() != 30 || changes != 1 {
		t.Fatalf("date-time constraints or commit failed value=%v changes=%d", value.Get(), changes)
	}
}

func TestDesktopDateRangeIsolatesPartialSelectionAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal(display.DateRange{})
	changes := 0
	p := DatePickerProps{Label: "Trip dates", Format: "2006-01-02", Calendar: display.CalendarProps{Location: loc, DefaultMonth: time.Date(2026, 3, 1, 0, 0, 0, 0, loc), NumberOfMonths: 1, Min: 2, Max: 2, ExcludeDisabled: true}}
	parent := ui.NewTester(func() {
		theme.Apply()

		e, err := DateRangePicker(h, "trip", value, p)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 450, 160)
	if err := parent.Click("Trip dates"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	pickerClickRole(t, child, ui.RoleButton, "March 7, 2026")
	parent.Frame()
	if !value.Get().From.IsZero() || changes != 0 {
		t.Fatalf("incomplete range leaked into parent: %v", value.Get())
	}
	pickerClickRole(t, child, ui.RoleButton, "March 8, 2026")
	if !value.Get().To.IsZero() {
		t.Fatal("minimum two nights was ignored")
	}
	pickerClickRole(t, child, ui.RoleButton, "March 9, 2026")
	parent.Frame()
	if value.Get().From.Day() != 7 || value.Get().To.Day() != 9 || changes != 1 || value.Get().To.Sub(value.Get().From) != 47*time.Hour {
		t.Fatalf("civil DST range=%v events=%d", value.Get(), changes)
	}
	if !parent.HasText("2026-03-07 – 2026-03-09") {
		t.Fatalf("range display format lost: %v", parent.Texts())
	}
}

func TestDesktopDatePresetsValidateAndNativeRangeKeepsPlatformColors(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal(display.DateRange{From: desktopCivil(2026, 11, 9), To: desktopCivil(2026, 11, 10)})
	changes := 0
	props := DatePickerProps{Label: "Native trip", Calendar: display.CalendarProps{Location: time.UTC, Hidden: func(d time.Time) bool { return d.Day() == 12 }, ExcludeDisabled: true, Disabled: func(d time.Time) bool { return d.Day() == 14 }}, RangePresets: []display.DateRangePreset{
		{Label: "Hidden endpoint", Range: display.DateRange{From: desktopCivil(2026, 11, 9), To: desktopCivil(2026, 11, 12)}},
		{Label: "Disabled interior", Range: display.DateRange{From: desktopCivil(2026, 11, 13), To: desktopCivil(2026, 11, 15)}},
		{Label: "Valid trip", Range: display.DateRange{From: desktopCivil(2026, 11, 16), To: desktopCivil(2026, 11, 18)}},
	}}
	parent := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.Preset("rose", true).Theme())

		e, err := NativeDateRangePicker(h, "native-trip", value, props)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 450, 160)
	if err := parent.Click("Native trip"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	for _, label := range []string{"Hidden endpoint", "Disabled interior"} {
		button, ok := child.AccessByRole(ui.RoleButton, label)
		if !ok || !button.Disabled {
			t.Fatalf("invalid preset selectable: %q %+v", label, button)
		}
	}
	pickerClickRole(t, child, ui.RoleButton, "Valid trip")
	parent.Frame()
	if value.Get().From.Day() != 16 || value.Get().To.Day() != 18 || changes != 1 {
		t.Fatalf("native range preset %v changes=%d", value.Get(), changes)
	}
}

func TestDesktopDatePickerDismissExternalValueAndMissingHost(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal(desktopCivil(2026, 11, 9))
	changes, cancels := 0, 0
	disabled := ui.NewSignal(false)
	props := DatePickerProps{Label: "Date", Confirm: true, DisabledSource: disabled.Get, Calendar: display.CalendarProps{Location: time.UTC}, OnCancel: func() { cancels++ }}
	parent := ui.NewTester(func() {
		theme.Apply()

		e, err := DatePicker(h, "date", value, props)
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 400, 160)
	if err := parent.Click("Date"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	pickerClickRole(t, child, ui.RoleButton, "November 10, 2026")
	b.surfaces[0].dismiss()
	parent.Frame()
	if value.Get().Day() != 9 || changes != 0 || cancels != 1 {
		t.Fatal("outside dismissal published a draft")
	}
	if err := parent.Click("Date"); err != nil {
		t.Fatal(err)
	}
	child = pickerChild(t, b)
	value.Set(desktopCivil(2026, 12, 12))
	parent.Frame()
	child.Frame()
	button, ok := child.AccessByRole(ui.RoleButton, "December 12, 2026")
	if !ok || !button.Checked || changes != 0 {
		t.Fatalf("external controlled value did not refresh draft %+v events=%d", button, changes)
	}
	disabled.Set(true)
	parent.Frame()
	if e, _ := parent.AccessByRole(ui.RoleButton, "Date"); !e.Disabled || e.Expanded {
		t.Fatalf("disabled picker kept open state %+v", e)
	}
	missingError := false
	r := ui.NewTester(func() {
		theme.Apply()
		_, err := DatePicker(nil, "no-host", value, DatePickerProps{Label: "No host"})
		missingError = missingError || err != nil
	}, 400, 160)
	if !missingError {
		t.Fatal("binding a desktop picker without a host did not report its setup error")
	}
	if err := r.Click("No host"); err != nil {
		t.Fatal(err)
	}
	if anchor, _ := r.AccessByRole(ui.RoleButton, "No host"); anchor.Expanded || r.HasText("November 2026") {
		t.Fatal("missing host opened an unbound calendar")
	}
}

func TestDesktopDatePickerRejectsParentFooterAndInvalidCompleteTime(t *testing.T) {
	value := ui.NewSignal(time.Date(2026, 11, 9, 14, 0, 0, 0, time.UTC))
	var footerErr error
	ui.NewTester(func() {
		_, footerErr = DatePicker(nil, "footer", value, DatePickerProps{Calendar: display.CalendarProps{Footer: func() {}}})
	}, 400, 160)
	if footerErr == nil {
		t.Fatal("unsafe zero-argument footer accepted")
	}
	loc := time.UTC
	p := display.CalendarProps{MinDate: desktopCivil(2026, 11, 9), MaxDate: desktopCivil(2026, 11, 12), Disabled: func(d time.Time) bool { return d.Hour() == 15 }, Hidden: func(d time.Time) bool { return d.Day() == 10 }}
	for _, v := range []time.Time{value.Get().Add(time.Hour), desktopCivil(2026, 11, 10), desktopCivil(2026, 11, 13)} {
		if pickerValidDate(v, p, loc) {
			t.Fatalf("invalid timestamp was accepted: %v", v)
		}
	}
	if pickerValidRange(display.DateRange{From: value.Get(), To: value.Get().Add(-time.Hour)}, p, loc) {
		t.Fatal("same-day inverted time range accepted")
	}
}

func TestNativeDateRangeTimeDraftPreservesEndpointClocksAndRejectsInversion(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	value := ui.NewSignal(display.DateRange{From: time.Date(2026, 11, 9, 9, 15, 0, 0, loc), To: time.Date(2026, 11, 9, 10, 45, 0, 0, loc)})
	initial := value.Get()
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	changes := 0
	parent := ui.NewTester(func() {
		theme.Apply()

		e, err := NativeDateRangePicker(h, "range-time", value, DatePickerProps{Label: "Range time", ShowTime: true, Calendar: display.CalendarProps{Location: loc, NumberOfMonths: 1}})
		if err != nil {
			t.Fatal(err)
		}
		e.OnChange(func() {
			changes++
		})
	}, 400, 160)
	if err := parent.Click("Range time"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	pickerClickRole(t, child, ui.RoleButton, "November 12, 2026")
	pickerClickRole(t, child, ui.RoleButton, "November 12, 2026")
	if !pickerRangeEqual(value.Get(), initial) || changes != 0 {
		t.Fatal("date-time range leaked before confirmation")
	}
	pickerClickRole(t, child, ui.RoleStepper, "Start time hours")
	child.Key(0, ui.KeyUp)
	child.Key(0, ui.KeyUp) // 11:15 would be later than the 10:45 endpoint.
	pickerClickRole(t, child, ui.RoleButton, "Apply")
	parent.Frame()
	if changes != 1 || value.Get().From.Day() != 12 || value.Get().To.Day() != 12 || value.Get().From.Hour() != 10 || value.Get().From.Minute() != 15 || value.Get().To.Hour() != 10 || value.Get().To.Minute() != 45 || value.Get().From.Location() != loc || value.Get().To.Location() != loc {
		t.Fatalf("range clock preservation/inversion: %+v changes=%d", value.Get(), changes)
	}
}

func TestDesktopDatePickerRefreshesLiveConstraintsWithoutIdleRedraws(t *testing.T) {
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	value := ui.NewSignal(desktopCivil(2026, 11, 9))
	config := ui.NewSignalFunc(display.CalendarProps{Location: time.UTC, MinDate: desktopCivil(2026, 11, 9)}, nil)
	direction := ui.NewSignal(ui.LeftToRight)
	overrideDirection := ui.NewSignal(false)
	p := DatePickerProps{Label: "Live constraints", Confirm: true, CalendarSource: func() display.CalendarProps {
		options := config.Get()
		if overrideDirection.Get() {
			flow := direction.Get()
			options.Direction = &flow
		}
		return options
	}}
	parent := ui.NewTester(func() {
		theme.Apply()

		if _, err := DatePicker(h, "live-date", value, p); err != nil {
			t.Fatal(err)
		}
	}, 400, 160)
	if err := parent.Click("Live constraints"); err != nil {
		t.Fatal(err)
	}
	child := pickerChild(t, b)
	options := config.Peek()
	options.MinDate = desktopCivil(2026, 11, 12)
	config.Set(options)
	parent.Frame()
	if !child.FrameRequested() {
		t.Fatal("live date constraint did not invalidate open child")
	}
	child.Frame()
	day, _ := child.AccessByRole(ui.RoleButton, "November 9, 2026")
	apply, _ := child.AccessByRole(ui.RoleButton, "Apply")
	if !day.Disabled || !apply.Disabled || value.Get().Day() != 9 {
		t.Fatalf("updated constraint bypassed: day=%+v apply=%+v value=%v", day, apply, value.Get())
	}
	child.Advance(300 * time.Millisecond)
	for range 3 {
		parent.Frame()
	}
	if child.FrameRequested() {
		t.Fatal("stable date options caused idle child invalidation")
	}
	options.MinDate = value.Get()
	options.System = display.CalendarPersian
	config.Set(options)
	parent.Frame()
	child.Frame()
	if len(b.surfaces) != 1 || !child.HasText("آبان ۱۴۰۵") || value.Get().Day() != 9 {
		t.Fatal("live month model did not refresh the same child without changing its real value")
	}
	overrideDirection.Set(true)
	parent.Frame()
	child.Frame()
	saturday, _ := child.AccessByRole(ui.RoleColumnHeader, "ش")
	friday, _ := child.AccessByRole(ui.RoleColumnHeader, "ج")
	if saturday.Bounds.X >= friday.Bounds.X {
		t.Fatal("explicit direction did not refresh Persian child")
	}
	direction.Set(ui.RightToLeft)
	parent.Frame()
	child.Frame()
	saturday, _ = child.AccessByRole(ui.RoleColumnHeader, "ش")
	friday, _ = child.AccessByRole(ui.RoleColumnHeader, "ج")
	if saturday.Bounds.X <= friday.Bounds.X {
		t.Fatal("reversing the explicit direction did not refresh child")
	}
}
