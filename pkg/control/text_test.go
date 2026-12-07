package control

import (
	"image/color"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestInputUsesExactVegaHeightAndRowWidth(t *testing.T) {
	value := ui.NewSignal("")
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Padding(20), style.LineHeight(2)).Children(func() {
			ui.Row().Style(style.Width(300)).Children(func() { Input(value, InputProps{Label: "Full field"}) })
		})
	}, 800, 300)
	field, ok := r.AccessByRole(ui.RoleTextField, "Full field")
	if !ok || field.Bounds.W != 300 || field.Bounds.H != 36 {
		t.Fatalf("input did not use full width/exact height: %+v", field.Bounds)
	}
}

func TestInputNativeLengthSelectionPasteUndoAndCallbacks(t *testing.T) {
	value := ui.NewSignal("")
	var changes, submissions []string
	r := tester(func() {
		Input(value, InputProps{Label: "Limited", AutoFocus: true, MaxLength: 4,
			OnChange: func(s string) { changes = append(changes, s) }, OnSubmit: func(s string) { submissions = append(submissions, s) }})
	})
	r.Type("a😀b")
	if value.Get() != "a😀b" {
		t.Fatalf("native UTF-16 length limit split a scalar: %q", value.Get())
	}
	before := len(changes)
	r.Type("c")
	if value.Get() != "a😀b" || len(changes) != before {
		t.Fatal("rejected edit changed value or fired a duplicate callback")
	}
	r.Key(ui.Shift, ui.KeyLeft)
	r.SetClipboard("CD")
	r.Key(ui.Cmd, ui.KeyV)
	if value.Get() != "a😀C" {
		t.Fatalf("paste did not honor room left by native selection: %q", value.Get())
	}
	r.Key(ui.Cmd, ui.KeyZ)
	if value.Get() != "a😀b" {
		t.Fatalf("native undo did not restore selection replacement: %q", value.Get())
	}
	r.Key(0, ui.KeyEnter)
	if !slices.Equal(submissions, []string{"a😀b"}) {
		t.Fatalf("submit callback = %v", submissions)
	}
	before = len(changes)
	value.Set("application-owned value longer than four units")
	r.Frame()
	if len(changes) != before || value.Get() != "application-owned value longer than four units" {
		t.Fatal("app replacement was truncated or reported as a native edit")
	}
}

func TestInputCompositionDoesNotSubmitUntilNativeCommit(t *testing.T) {
	value, submitted, changed := ui.NewSignal(""), 0, 0
	r := tester(func() {
		Input(value, InputProps{Label: "Composing", AutoFocus: true, MaxLength: 4,
			OnChange: func(string) { changed++ }, OnSubmit: func(string) { submitted++ }})
	})
	r.Compose("你好", 2)
	if value.Get() != "" || submitted != 0 || changed != 0 {
		t.Fatalf("marked text escaped into committed state or submitted early: value=%q submit=%d changes=%d", value.Get(), submitted, changed)
	}
	// MyGo's Tester gives this key to the input method. Type supplies the commit.
	r.Key(0, ui.KeyEnter)
	if value.Get() != "" || changed != 0 || submitted != 0 {
		t.Fatalf("candidate key reached the editor: value=%q changes=%d submissions=%d", value.Get(), changed, submitted)
	}
	r.Type("你好")
	if value.Get() != "你好" || changed != 1 || submitted != 0 {
		t.Fatalf("native candidate commit = %q changes=%d submissions=%d", value.Get(), changed, submitted)
	}
	r.Key(0, ui.KeyEnter)
	if submitted != 1 {
		t.Fatal("committed native input did not submit")
	}
}

func TestInputTraitsExposeNativeReturnHintsAndKeepIMEPrivate(t *testing.T) {
	var (
		email   *ui.Signal[string] = ui.NewSignal("")
		skipped *ui.Signal[string] = ui.NewSignal("")
		notes   *ui.Signal[string] = ui.NewSignal("")
	)
	returnKey := ui.NewSignal(ui.ReturnNext)
	var submitted []string
	r := tester(func() {
		Input(email, InputProps{
			Label: "Email", Search: true, AutoFocus: true,
			Traits:   TextInputTraits{Keyboard: ui.KeyboardEmail, ReturnKeySource: returnKey.Get, Autofill: ui.AutofillEmail, Capitalize: ui.CapitalizeNone},
			OnSubmit: func(value string) { submitted = append(submitted, value) },
		})
		Input(skipped, InputProps{Label: "Skipped", Disabled: true})
		Textarea(notes, TextareaProps{Label: "Notes", Traits: TextInputTraits{ReturnKey: ui.ReturnNext}})
	})
	r.Compose("朋友", 2)
	r.Key(0, ui.KeyEnter)
	if !r.Focused("Email") || email.Get() != "" || len(submitted) != 0 {
		t.Fatalf("candidate key moved focus or submitted: %q %v", email.Get(), submitted)
	}
	if traits := r.TextInputState().Traits; traits.ReturnKey != ui.ReturnNext || traits.Keyboard != ui.KeyboardEmail {
		t.Fatalf("incorrect platform input hints: %+v", traits)
	}
	r.Type("friend@example.com")
	r.Key(0, ui.KeyEnter)
	if !r.Focused("Email") || !slices.Equal(submitted, []string{"friend@example.com"}) {
		t.Fatalf("hardware Enter did not submit: focus=%t submits=%v", r.Focused("Email"), submitted)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Notes") || r.TextInputState().Traits.ReturnKey != ui.ReturnDefault {
		t.Fatal("Tab did not skip the disabled input and reach the multiline editor")
	}
	r.Type("First line")
	r.Key(0, ui.KeyEnter)
	r.Type("Second line")
	if !r.Focused("Notes") || notes.Get() != "First line\nSecond line" {
		t.Fatalf("multiline field lost native newline or focus: %q", notes.Get())
	}
	returnKey.Set(ui.ReturnDone)
	r.Frame()
	r.Key(ui.Shift, ui.KeyTab)
	if r.TextInputState().Traits.ReturnKey != ui.ReturnDone {
		t.Fatal("changed return hint did not reach the native field")
	}
	r.Key(0, ui.KeyEnter)
	if !r.Focused("Email") || !slices.Equal(submitted, []string{"friend@example.com", "friend@example.com"}) {
		t.Fatalf("changed return trait was stale: focus=%t submits=%v", r.Focused("Email"), submitted)
	}
}

func TestInputTraitsReachNumberAndOTPEditors(t *testing.T) {
	amount, code := ui.NewSignal(2.5), ui.NewSignal("")
	var submissions []float64
	var completions []string
	r := tester(func() {
		NumberInput(amount, NumberInputProps{
			Label: "Amount", AutoFocus: true, Traits: TextInputTraits{Keyboard: ui.KeyboardDecimal, ReturnKey: ui.ReturnNext},
			OnSubmit: func(value float64) { submissions = append(submissions, value) },
		})
		InputOTP(code, InputOTPProps{
			Label: "Code", Length: 2, Traits: &TextInputTraits{Autofill: ui.AutofillOneTimeCode, ReturnKey: ui.ReturnNext},
			OnComplete: func(value string) { completions = append(completions, value) },
		})
		Button("Continue", ButtonProps{})
	})
	if traits := r.TextInputState().Traits; traits.ReturnKey != ui.ReturnNext || traits.Keyboard != ui.KeyboardDecimal {
		t.Fatalf("numeric field lost its keyboard or return hints: %+v", traits)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("-12.5")
	r.Key(0, ui.KeyEnter)
	if !r.Focused("Amount") || amount.Get() != -12.5 || !slices.Equal(submissions, []float64{-12.5}) {
		t.Fatalf("numeric editor lost its signed value or submit: %g %v", amount.Get(), submissions)
	}
	r.Key(0, ui.KeyTab)
	if traits := r.TextInputState().Traits; !r.Focused("Code") || traits.ReturnKey != ui.ReturnNext || traits.Autofill != ui.AutofillOneTimeCode {
		t.Fatalf("OTP field lost its native keyboard hints: %+v", traits)
	}
	r.Type("A7")
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyTab)
	if !r.Focused("Continue") || code.Get() != "A7" || !slices.Equal(completions, []string{"A7"}) {
		t.Fatalf("OTP editor lost native completion or Tab order: %q %v", code.Get(), completions)
	}
}

func TestInputReadOnlyPasswordSearchAndPastePolicy(t *testing.T) {
	readOnly, password, search := ui.NewSignal("Copy me"), ui.NewSignal("fixture-secret"), ui.NewSignal("")
	readOnlyPaste, pasteCalls := 0, 0
	r := tester(func() {
		Input(readOnly, InputProps{Label: "Read only", ReadOnly: true, OnPaste: func(string) bool { readOnlyPaste++; return false }})
		Input(password, InputProps{Label: "Password", Password: true})
		Input(search, InputProps{Label: "Search files", Search: true, OnPaste: func(text string) bool { pasteCalls++; return strings.HasPrefix(text, "block") }})
	})
	click(t, r, "Read only")
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "Copy me" {
		t.Fatal("read-only field prevented native selection/copy")
	}
	r.SetClipboard("replacement")
	r.Key(ui.Cmd, ui.KeyV)
	r.Type("x")
	if readOnly.Get() != "Copy me" || readOnlyPaste != 0 {
		t.Fatal("read-only field accepted edits or paste callbacks")
	}
	secure, _ := r.AccessByRole(ui.RoleTextField, "Password")
	if !secure.Password || secure.Value != "" {
		t.Fatal("password did not use native protected text semantics")
	}
	click(t, r, "Password")
	r.SetClipboard("unchanged")
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "unchanged" {
		t.Fatal("password copied protected text")
	}
	info, _ := r.AccessByRole(ui.RoleTextField, "Search files")
	if !info.Search {
		t.Fatal("search did not expose the native search-field state")
	}
	click(t, r, "Search files")
	r.SetClipboard("blocked content")
	r.Command("paste")
	if search.Get() != "" || pasteCalls != 1 {
		t.Fatal("consumed paste changed native editor contents")
	}
	r.SetClipboard("accepted content")
	r.Command("paste")
	if search.Get() != "accepted content" || pasteCalls != 2 {
		t.Fatal("allowed native paste did not insert")
	}
}

func TestInputNativeTextKeyCanConsumeEnterWithoutSubmitting(t *testing.T) {
	value, submitted := ui.NewSignal("draft"), 0
	r := tester(func() {
		Input(value, InputProps{Label: "Command editor", AutoFocus: true, OnSubmit: func(string) { submitted++ }, OnTextKey: func(key ui.TextKey) bool {
			if key.Key == ui.KeyEnter && key.Mods == 0 {
				key.SetText(strings.ToUpper(key.Text()))
				return true
			}
			return false
		}})
	})
	r.Key(0, ui.KeyEnter)
	if value.Get() != "DRAFT" || submitted != 0 {
		t.Fatalf("pre-editor key handling failed: value=%q submit=%d", value.Get(), submitted)
	}
}

func TestInputDisabledAncestorDoesNotAutofocusAndSizesScale(t *testing.T) {
	value, outside := ui.NewSignal(""), ui.NewSignal("")
	r := tester(func() {
		Input(outside, InputProps{Label: "Outside", AutoFocus: true})
		ui.Column().Disabled(true).Children(func() { Input(value, InputProps{Label: "Hidden focus", AutoFocus: true}) })
	})
	if !r.Focused("Outside") {
		t.Fatal("disabled descendant stole explicit autofocus")
	}
	for _, size := range []Size{ExtraSmall, Small, DefaultSize, Large} {
		r := ui.NewTester(func() {
			theme.Apply()
			Input(value, InputProps{Label: "Sized field", Size: size})
		}, 800, 200)
		x, _ := r.AccessByRole(ui.RoleTextField, "Sized field")
		want := map[Size]float32{ExtraSmall: 24, Small: 32, DefaultSize: 36, Large: 40}[size]
		if x.Bounds.H != want {
			t.Fatalf("size %v height=%g want=%g", size, x.Bounds.H, want)
		}
		r.SetPreferences(ui.Preferences{TextScale: 2})
		x, _ = r.AccessByRole(ui.RoleTextField, "Sized field")
		if err := r.Click("Sized field"); err != nil {
			t.Fatal(err)
		}
		r.Type("Sample")
		caret, active := r.TextCaret()
		if !active || caret.Y < x.Bounds.Y+1 || caret.Y+caret.H > x.Bounds.Y+x.Bounds.H-1 {
			t.Fatalf("native large text caret clipped into fixed control: field=%+v caret=%+v", x.Bounds, caret)
		}
	}
}

func moveToTextareaEnd(r *ui.Tester) {
	if runtime.GOOS == "darwin" {
		r.Key(ui.Cmd, ui.KeyDown)
	} else {
		r.Key(ui.Ctrl, ui.KeyEnd)
	}
	r.Frame()
}

func TestTextareaNativeRowsWrapScrollAndCaretRemainCoherent(t *testing.T) {
	value := ui.NewSignal(strings.Repeat("A native line\n", 15) + "Last line")
	rows := ui.NewSignal(0)
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(300), style.Padding(20)).Children(func() {
			Textarea(value, TextareaProps{Label: "Bounded notes", MinRows: 2, MaxRows: 4, RowsSource: rows.Get, AutoFocus: true})
		})
	}, 800, 500)
	field, _ := r.AccessByRole(ui.RoleTextField, "Bounded notes")
	if !field.Multiline || field.Bounds.H != 102 {
		t.Fatalf("native line bound did not constrain height: %+v", field)
	}
	moveToTextareaEnd(r)
	caret, ok := r.TextCaret()
	if !ok || caret.Y < field.Bounds.Y || caret.Y+caret.H > field.Bounds.Y+field.Bounds.H {
		t.Fatalf("native caret was not scrolled into the constrained textarea: %+v", caret)
	}
	rows.Set(6)
	r.Frame()
	field, _ = r.AccessByRole(ui.RoleTextField, "Bounded notes")
	if field.Bounds.H != 144 || !r.Focused("Bounded notes") {
		t.Fatal("row-count change replaced editor or lost its content size")
	}
	info, _ := r.AccessByRole(ui.RoleTextField, "Bounded notes")
	if info.Value != value.Get() {
		t.Fatal("row-count change mutated controlled content")
	}
}

func TestTextareaNoWrapKeepsCaretOnTheSameLine(t *testing.T) {
	const phrase = "word "
	value := ui.NewSignal(strings.Repeat(phrase, 80))
	r := ui.NewTester(func() {
		theme.Apply()
		Textarea(value, TextareaProps{Label: "Long line", NoWrap: true, MinRows: 2, AutoFocus: true}).Style(style.Width(240))
	}, 300, 160)
	field, found := r.AccessByRole(ui.RoleTextField, "Long line")
	r.Key(0, ui.KeyHome)
	start, startActive := r.TextCaret()
	r.Key(0, ui.KeyEnd)
	end, endActive := r.TextCaret()
	if !found || !startActive || !endActive || end.Y != start.Y || end.X <= start.X || end.X+end.W > field.Bounds.X+field.Bounds.W {
		t.Fatalf("the caret did not scroll along one line: %v -> %v in %v", start, end, field.Bounds)
	}
	r.Type("end")
	if value.Get() != strings.Repeat(phrase, 80)+"end" {
		t.Fatal("typing after horizontal scrolling did not update the end of the line")
	}
}

func TestTextareaDisabledKeepsAccessibleDraft(t *testing.T) {
	value := ui.NewSignal("第一行\nSecond line")
	disabled := ui.NewSignal(true)
	var handle ui.Element
	r := tester(func() {
		Textarea(value, TextareaProps{Label: "Draft", Description: "Saved notes", DisabledSource: disabled.Get, Handle: &handle})
	})
	check := func(wantDisabled bool) {
		t.Helper()
		info, ok := r.AccessByRole(ui.RoleTextField, "Draft")
		if !ok || info.Disabled != wantDisabled || info.Value != value.Get() || info.Description != "Saved notes" {
			t.Fatalf("the accessible field lost its draft or semantics: %+v", info)
		}
	}
	check(true)
	value.Set("外部更新\nUpdated")
	r.Frame()
	check(true)
	handle.Focus()
	r.Frame()
	r.Type("Blocked")
	if r.Focused("Draft") || value.Get() != "外部更新\nUpdated" {
		t.Fatal("the disabled editor accepted focus or editing")
	}
	disabled.Set(false)
	r.Frame()
	check(false)
	handle.Focus()
	r.Frame()
	r.Type("\nEditable")
	if value.Get() != "外部更新\nUpdated\nEditable" {
		t.Fatalf("the enabled textarea did not resume native input: %q", value.Get())
	}
	check(false)
}

func TestFieldErrorStylesTextAndCompoundEditorWithoutLeakingScope(t *testing.T) {
	value, other, message := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("Required field")
	var tokens *theme.Tokens
	r := tester(func() {
		tokens = theme.TokensOf()
		Field(FieldProps{Label: "Address", ErrorSource: message.Get}, func() ui.Element {
			return InputGroup(InputGroupProps{Prefix: "https://"}, func() ui.Element { return Input(value, InputProps{}) }).Label("Address group")
		})
		Input(other, InputProps{Label: "Unrelated"})
	})
	input, _ := r.AccessByRole(ui.RoleTextField, "Address")
	if !input.Invalid || len(input.ErrorMessage) != 1 {
		t.Fatal("field did not expose native error metadata")
	}
	group, _ := r.Find("Address group")
	unrelated, _ := r.Find("Unrelated")
	groupPixel := r.Image().RGBAAt(int(group.X), int(group.Y+group.H/2))
	otherPixel := r.Image().RGBAAt(int(unrelated.X), int(unrelated.Y+unrelated.H/2))
	near := func(a, b uint8) bool { delta := int(a) - int(b); return delta >= -2 && delta <= 2 }
	if !near(groupPixel.R, tokens.Destructive.R) || !near(groupPixel.G, tokens.Destructive.G) || !near(otherPixel.R, tokens.Input.R) || !near(otherPixel.G, tokens.Input.G) {
		t.Fatalf("borders groupR=%d want=%d otherRGB=%d,%d,%d want=%d,%d,%d", groupPixel.R, tokens.Destructive.R, otherPixel.R, otherPixel.G, otherPixel.B, tokens.Input.R, tokens.Input.G, tokens.Input.B)
	}
	message.Set("")
	r.Frame()
	input, _ = r.AccessByRole(ui.RoleTextField, "Address")
	if input.Invalid || len(input.ErrorMessage) != 0 {
		t.Fatal("cleared field error left stale native state")
	}
}

func TestInputGroupPreservesEditorDisabledInvalidAndCallbacks(t *testing.T) {
	value, changes := ui.NewSignal("initial"), 0
	r := tester(func() {
		InputGroup(InputGroupProps{Label: "Inner editor"}, func() ui.Element {
			return Input(value, InputProps{Disabled: true, Invalid: true, OnChange: func(string) { changes++ }})
		})
	})
	info, _ := r.AccessByRole(ui.RoleTextField, "Inner editor")
	if !info.Disabled || !info.Invalid {
		t.Fatalf("compound wrapper overrode editor state: disabled=%v invalid=%v", info.Disabled, info.Invalid)
	}
	click(t, r, "Inner editor")
	r.Type("edited")
	if value.Get() != "initial" || changes != 0 {
		t.Fatal("disabled compound editor accepted native edits")
	}
}

func TestInputUsesTransparentLightAndSoftDarkSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(map[bool]string{false: "light", true: "dark"}[dark], func(t *testing.T) {
			value := ui.NewSignal("")
			r := ui.NewTester(func() {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				theme.Scope(tokens).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(12), style.Background(style.RGB(160, 190, 220))).Children(func() {
						Input(value, InputProps{Label: "Surface"}).Style(style.Width(200))
						bg := style.Transparent
						if dark {
							bg = tokens.Input.Alpha(.3)
						}
						ui.Box().Style(style.Width(200), style.Height(36), style.Background(bg)).Label("Reference surface")
					})
				})
			}, 800, 250)
			field, _ := r.Find("Surface")
			reference, _ := r.Find("Reference surface")
			got := r.Image().RGBAAt(int(field.X+100), int(field.Y+8))
			want := r.Image().RGBAAt(int(reference.X+100), int(reference.Y+8))
			if got != want || got == (color.RGBA{}) {
				t.Fatalf("input surface got %v want %v", got, want)
			}
		})
	}
}

func TestTextareaDefaultHasVegaMinimumAndGrowsBeyondEightLines(t *testing.T) {
	value := ui.NewSignal("")
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(400), style.Padding(20)).Children(func() { Textarea(value, TextareaProps{Label: "Growing notes"}) })
	}, 800, 700)
	field, _ := r.AccessByRole(ui.RoleTextField, "Growing notes")
	if field.Bounds.H != 64 {
		t.Fatalf("empty textarea minimum=%g, want 64", field.Bounds.H)
	}
	value.Set(strings.Repeat("A line\n", 11) + "Last line")
	r.Frame()
	field, _ = r.AccessByRole(ui.RoleTextField, "Growing notes")
	if field.Bounds.H <= 200 {
		t.Fatalf("default content-sizing textarea remained capped at eight rows: %+v", field.Bounds)
	}
}
