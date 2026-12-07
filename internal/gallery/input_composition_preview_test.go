package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func inputSourceSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("GALLERY_INPUT_COMPOSITION_SNAPSHOT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, r.Image())
	cerr := f.Close()
	if err != nil || cerr != nil {
		t.Fatalf("image %v/%v", err, cerr)
	}
}

// One public native-input flow uses current-frame editors and value-only picker
// injection. Software images do not establish OS picker or platform IME/AT proof.
func TestInputCompositionsSourceWorkflow(t *testing.T) {
	p := &inputCompositionPreviewState{}
	b := &creatorPopupBackend{}
	h := desktop.NewHostWithBackend(b)
	native, dark, visible := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	p.nativeSource = native.Get
	r := ui.NewTesterWith(func() {
		tokens := func() *theme.Tokens { return theme.Preset("blue", dark.Get()) }
		theme.ScopeFrom(tokens).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(12), style.Background(func() style.Color { return tokens().Background }), style.TextColor(func() style.Color { return tokens().Foreground })).Children(func() {

			ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Role(ui.RoleRegion).Label("Input workspace").Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
					ui.Show(visible, func() {
						p.view(nil, h, native.Peek())
					}, func() {
						ui.Text("Another application page")
					})
				})
			})
		})
	}, 620, 900, ui.TesterOptions{ReduceMotion: true})
	r.SetRegion(i18n.Region{Locale: "en-GB", HourCycle: 24, FirstWeekday: time.Monday})
	access := func(role ui.AccessRole, name string) ui.AccessInfo {
		t.Helper()
		for range 8 {
			a, ok := r.AccessByRole(role, name)
			v, vok := r.AccessByRole(ui.RoleRegion, "Input workspace")
			if !ok || !vok {
				t.Fatalf("missing native source target %v/%s", role, name)
			}
			if a.Bounds.Y >= v.Bounds.Y && a.Bounds.Y+a.Bounds.H <= v.Bounds.Y+v.Bounds.H {
				if a.Bounds.W <= 0 || a.Bounds.X < v.Bounds.X-1 || a.Bounds.X+a.Bounds.W > v.Bounds.X+v.Bounds.W+1 {
					t.Fatalf("source target exceeds viewport: %s %v in %v", name, a.Bounds, v.Bounds)
				}
				return a
			}
			r.Scroll(ui.Point{X: v.Bounds.X + v.Bounds.W - 12, Y: v.Bounds.Y + v.Bounds.H/2}, 0, a.Bounds.Y+a.Bounds.H/2-v.Bounds.Y-v.Bounds.H/2)
		}
		t.Fatalf("cannot reveal %s", name)
		return ui.AccessInfo{}
	}
	click := func(role ui.AccessRole, name string) {
		t.Helper()
		a := access(role, name)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	replace := func(name, text string) {
		t.Helper()
		click(ui.RoleTextField, name)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(text)
		r.Frame()
	}
	choose := func(key string) {
		t.Helper()
		role := ui.RoleMenuButton
		if !native.Peek() {
			role = ui.RoleComboBox
		}
		click(role, "Input configuration")
		if native.Peek() {
			for _, o := range inputCompositionRecipes {
				if o.Value == key {
					if err := r.ChooseMenuItem(o.Label); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
		} else {
			s := b.surfaces[len(b.surfaces)-1]
			s.tester.Key(0, ui.KeyHome)
			for _, o := range inputCompositionRecipes {
				if o.Value == key {
					break
				}
				s.tester.Key(0, ui.KeyDown)
			}
			s.tester.Key(0, ui.KeyEnter)
			r.Frame()
			if !s.didClose {
				t.Fatal("styled selector did not close after choice")
			}
		}
		r.Frame()
		if signalField(&p.recipe).Peek() != key || p.popupError != "" {
			t.Fatalf("configuration %q got %q error %q", key, p.recipe, p.popupError)
		}
	}
	if signalField(&p.recipe).Peek() != "demo" || len(inputCompositionRecipes) != 25 || !access(ui.RoleTextField, "API Key").Password {
		t.Fatal("source API-key default or complete configurations lost")
	}
	replace("API Key", "sk-native-secret")
	if p.drafts["demo"].texts["api"].Peek() != "sk-native-secret" || signalField(&p.action).Peek() != "Local input edit: API Key" {
		t.Fatal("actual protected native editor did not update its model")
	}
	for _, o := range inputCompositionRecipes {
		choose(o.Value)
	}
	choose("disabled")
	a := access(ui.RoleTextField, "Email")
	if !a.Disabled {
		t.Fatal("disabled field did not reach actual native editor")
	}
	r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	r.Type("blocked")
	if p.draft().text("email").Peek() != "" {
		t.Fatal("disabled source accepted input")
	}
	choose("invalid")
	replace("Invalid Input", "editable invalid draft")
	if !access(ui.RoleTextField, "Invalid Input").Invalid || p.draft().text("invalid").Peek() != "editable invalid draft" {
		t.Fatal("invalid source was incorrectly disabled")
	}
	choose("fieldgroup")
	replace("Name", "Jordan")
	replace("Email", "bad-email")
	click(ui.RoleButton, "Submit")
	if signalField(&p.draft().error).Peek() == "" || signalField(&p.draft().saved).Peek() != nil {
		t.Fatal("source email form accepted malformed value")
	}
	replace("Email", "jordan@example.com")
	click(ui.RoleButton, "Submit")
	if signalField(&p.draft().saved).Peek()["name"] != "Jordan" || signalField(&p.draft().saved).Peek()["email"] != "jordan@example.com" {
		t.Fatal("real source form did not save local values")
	}
	click(ui.RoleButton, "Reset")
	if p.draft().text("name").Peek() != "" || p.draft().text("email").Peek() != "" || signalField(&p.draft().saved).Peek() != nil {
		t.Fatal("source reset did not restore empty defaults")
	}
	choose("form")
	click(ui.RoleButton, "Submit")
	if signalField(&p.draft().error).Peek() != "Name is required." || !r.Focused("Name") {
		t.Fatal("docs required Name was not enforced")
	}
	replace("Name", "Evil Rabbit")
	replace("Email", "rabbit@example.com")
	replace("Phone", "+1 555 123 4567")
	replace("Address", "123 Main St")
	click(ui.RoleMenuButton, "Country")
	if err := r.ChooseMenuItem("Canada"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	click(ui.RoleButton, "Submit")
	if signalField(&p.draft().saved).Peek()["country"] != "ca" || signalField(&p.draft().saved).Peek()["name"] != "Evil Rabbit" {
		t.Fatal("source form select and text values did not share the model")
	}
	inputSourceSnapshot(t, r, "input-contact-form-light")
	choose("create-form")
	click(ui.RoleButton, "Submit")
	if signalField(&p.draft().error).Peek() != "" || p.draft().submitted != 1 {
		t.Fatal("Create form inherited the docs-only required Name rule")
	}
	choose("button-group")
	replace("Search", "native grouped query")
	r.Key(0, ui.KeyEnter)
	if p.draft().submitted != 0 {
		t.Fatal("the plain source Button Group editor invented an Enter search action")
	}
	click(ui.RoleButton, "Search")
	if signalField(&p.draft().saved).Peek()["query"] != "native grouped query" {
		t.Fatal("joined group action did not use its real editor")
	}
	choose("input-group")
	replace("Website URL", "native.example")
	if p.draft().text("website").Peek() != "native.example" {
		t.Fatal("addon group did not bind its editor")
	}
	if err := r.Click("https://"); err != nil {
		t.Fatal(err)
	}
	r.Type(".org")
	if p.draft().text("website").Peek() != "native.example.org" {
		t.Fatal("prefix addon did not focus the actual editor")
	}
	choose("create-select")
	replace("Amount", "125")
	click(ui.RoleMenuButton, "Currency")
	if err := r.ChooseMenuItem("EUR"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if signalField(&p.draft().choice).Peek() != "eur" || p.draft().text("amount").Peek() != "125" {
		t.Fatal("currency/source amount drafts lost")
	}
	choose("create-native-select")
	click(ui.RoleMenuButton, "Phone country code")
	if err := r.ChooseMenuItem("+44"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if signalField(&p.draft().choice).Peek() != "+44" {
		t.Fatal("source native select did not use its real route")
	}
	choose("create-types")
	if a := access(ui.RoleTextField, "Number"); a.Value != "" || a.Placeholder != "123" || !signalField(&p.draft().numberEmpty).Peek() {
		t.Fatal("source numeric placeholder was replaced by a forced zero")
	}
	replace("Number", "42.5")
	r.Key(0, ui.KeyUp)
	if signalField(&p.draft().number).Peek() != 43.5 || signalField(&p.draft().numberEmpty).Peek() {
		t.Fatal("numeric native input failed edit/step")
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(0, ui.KeyBackspace)
	r.Frame()
	if !signalField(&p.draft().numberEmpty).Peek() || signalField(&p.draft().number).Peek() != 43.5 || access(ui.RoleTextField, "Number").Value != "" {
		t.Fatal("numeric clear lost empty presence or the last valid number")
	}
	beforeNumberChanges := p.draft().changes
	replace("Number", "0")
	if signalField(&p.draft().numberEmpty).Peek() || signalField(&p.draft().number).Peek() != 0 || p.draft().changes != beforeNumberChanges+1 {
		t.Fatal("present zero was confused with empty or counted twice")
	}

	beforeDate := p.draft().date.Peek()
	if !signalField(&p.draft().dateEmpty).Peek() || !signalField(&p.draft().timeEmpty).Peek() || access(ui.RolePopUpButton, "Date").Value != "" || access(ui.RolePopUpButton, "Time").Value != "" {
		t.Fatal("source inputs exposed dates or times before choosing a value")
	}
	click(ui.RolePopUpButton, "Date")
	r.Key(0, ui.KeyRight)
	if !signalField(&p.draft().dateEmpty).Peek() || signalField(&p.draft().date).Peek() != beforeDate {
		t.Fatal("browsing the date picker committed an unconfirmed day")
	}
	click(ui.RoleButton, "Apply")
	if signalField(&p.draft().dateEmpty).Peek() || signalField(&p.draft().date).Peek().Format(time.DateOnly) != beforeDate.AddDate(0, 0, 1).Format(time.DateOnly) {
		t.Fatal("native date popup did not apply the next day")
	}
	click(ui.RolePopUpButton, "Time")
	click(ui.RoleStepper, "Time hours")
	r.Key(0, ui.KeyUp)
	click(ui.RoleButton, "Apply")
	if signalField(&p.draft().timeEmpty).Peek() || signalField(&p.draft().clock).Peek().Hour() != 1 {
		t.Fatal("native typed time segment did not change")
	}
	r.Key(0, ui.KeyBackspace)
	if !signalField(&p.draft().timeEmpty).Peek() || signalField(&p.draft().clock).Peek().Hour() != 1 || access(ui.RolePopUpButton, "Time").Value != "" {
		t.Fatal("clearing time did not preserve its previous draft seed")
	}
	dark.Set(true)
	r.Resize(620, 1200)
	r.Frame()
	access(ui.RoleTextField, "Password")
	inputSourceSnapshot(t, r, "input-typed-controls-dark")
	r.Resize(620, 900)
	picked := make(chan mygo.OpenDialogOptions, 1)
	p.picker = func(opts mygo.OpenDialogOptions) ([]string, error) {
		picked <- opts
		return []string{"/tmp/source-picture.png"}, nil
	}
	choose("file")
	click(ui.RoleButton, "Picture")
	deadline := time.Now().Add(time.Second)
	for len(signalField(&p.draft().files).Peek()) == 0 && time.Now().Before(deadline) {
		r.Frame()
		time.Sleep(time.Millisecond)
	}
	if len(signalField(&p.draft().files).Peek()) != 1 || signalField(&p.draft().files).Peek()[0] != "/tmp/source-picture.png" {
		t.Fatal("injected native picker result did not reach source model")
	}
	select {
	case <-picked:
	default:
		t.Fatal("file input fabricated a text selection without calling picker")
	}
	choose("grid")
	r.Resize(360, 900)
	replace("First Name", "Jordan")
	replace("Last Name", "Lee")
	if p.draft().text("first").Peek() != "Jordan" || p.draft().text("last").Peek() != "Lee" {
		t.Fatal("narrow two-column native editing failed")
	}
	inputSourceSnapshot(t, r, "input-grid-narrow-dark")
	r.Resize(620, 900)
	choose("rtl")
	click(ui.RoleMenuButton, "Input language")
	if err := r.ChooseMenuItem("עברית"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	replace("מפתח API", "sk-hebrew")
	inputSourceSnapshot(t, r, "input-hebrew-dark")
	choose("demo")
	if p.draft().text("api").Peek() != "sk-native-secret" {
		t.Fatal("source configuration transition mixed secret drafts")
	}
	visible.Set(false)
	r.Frame()
	visible.Set(true)
	r.Frame()
	if p.draft().text("api").Peek() != "sk-native-secret" || !access(ui.RoleTextField, "API Key").Password {
		t.Fatal("hide/return lost protected model")
	}
	native.Set(false)
	r.Frame()
	choose("create-basic")
	replace("Email", "flyout@example.com")
	if p.draft().text("email").Peek() != "flyout@example.com" {
		t.Fatal("styled source route failed real input")
	}
}
