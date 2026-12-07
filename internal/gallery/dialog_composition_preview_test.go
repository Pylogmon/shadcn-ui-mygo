package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func dialogCompositionSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("GALLERY_DIALOG_COMPOSITION_SNAPSHOT_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, r.Image())
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("dialog image %v / %v", err, closeErr)
		}
	}
}

// One real-input workflow covers the complete source catalogue and application
// drafts. The injected tooltip/menu Backend does not prove OS/AT/IME behavior.
func TestDialogCompositionsSourceWorkflow(t *testing.T) {
	p := &dialogCompositionPreviewState{}
	b := &sourcePopupBackend{}
	h := desktop.NewHostWithBackend(b)
	native, dark, visible := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	p.nativeSource = native.Get
	r := ui.NewTesterWith(func() {
		palette := func() *theme.Tokens { return theme.Preset("blue", dark.Get()) }
		theme.ScopeFrom(palette).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(12), style.Background(func() style.Color { return palette().Background }), style.TextColor(func() style.Color { return palette().Foreground })).Children(func() {

			ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
				// TODO(mygo 1.0): this handler changes visible, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Button("Leave dialog examples").OnClick(func() {
					visible.Set(false)
				})
				ui.Button("Show dialog examples").OnClick(func() {
					visible.Set(true)
				})
			})
			ui.Show(visible.Get, func() { p.view(h, native.Peek()) }, func() { ui.Text("Another application page") })
		})
	}, 760, 900, ui.TesterOptions{ReduceMotion: true})
	access := func(role ui.AccessRole, name string) ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing native role=%v name=%q", role, name)
		}
		return a
	}
	click := func(role ui.AccessRole, name string) {
		t.Helper()
		a := access(role, name)
		if a.Offscreen {
			t.Fatalf("native %q is outside the actual viewport: %+v", name, a.Bounds)
		}
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	closeModal := func() {
		t.Helper()
		r.Key(0, ui.KeyEscape)
		r.Frame()
		r.Frame()
		if signalField(&p.draft().open).Peek() {
			t.Fatal("native Escape failed to dismiss source modal")
		}
	}
	choose := func(key string) {
		t.Helper()
		if p.drafts[signalField(&p.recipe).Peek()] != nil && signalField(&p.drafts[signalField(&p.recipe).Peek()].open).Peek() {
			closeModal()
		}
		index := -1
		for i, o := range dialogCompositionRecipes {
			if o.Value == key {
				index = i
				break
			}
		}
		if index < 0 {
			t.Fatalf("unknown dialog recipe %q", key)
		}
		click(ui.RoleMenuButton, "Dialog configuration")
		if native.Peek() {
			if err := r.ChooseMenuItem(dialogCompositionRecipes[index].Label); err != nil {
				t.Fatal(err)
			}
		} else {
			s := b.surfaces[len(b.surfaces)-1]
			s.tester.Key(0, ui.KeyHome)
			for range index {
				s.tester.Key(0, ui.KeyDown)
			}
			s.tester.Key(0, ui.KeyEnter)
			if !s.didClose {
				t.Fatal("styled source configuration selector stayed open")
			}
		}
		r.Frame()
		r.Frame()
		if signalField(&p.recipe).Peek() != key || p.popupError != "" {
			t.Fatalf("selected recipe=%s wanted=%s error=%s", p.recipe, key, p.popupError)
		}
	}
	// The selector's own native role changes with its presentation route.
	chooseStyled := func(key string) {
		t.Helper()
		index := -1
		for i, o := range dialogCompositionRecipes {
			if o.Value == key {
				index = i
				break
			}
		}
		if index < 0 {
			t.Fatal("missing recipe")
		}
		click(ui.RoleComboBox, "Dialog configuration")
		s := b.surfaces[len(b.surfaces)-1]
		s.tester.Key(0, ui.KeyHome)
		for range index {
			s.tester.Key(0, ui.KeyDown)
		}
		s.tester.Key(0, ui.KeyEnter)
		r.Frame()
		r.Frame()
		if signalField(&p.recipe).Peek() != key || !s.didClose || p.popupError != "" {
			t.Fatal("styled source selector failed its real child selection")
		}
	}
	open := func(label, title string) {
		t.Helper()
		click(ui.RoleButton, label)
		r.Frame()
		a := access(ui.RoleDialog, title)
		if !signalField(&p.draft().open).Peek() || a.Bounds.X < 15.5 || a.Bounds.Y < 15.5 {
			t.Fatalf("source native modal did not fit: %+v", a.Bounds)
		}
	}
	replace := func(name, text string) {
		t.Helper()
		click(ui.RoleTextField, name)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(text)
		r.Frame()
	}
	if len(dialogCompositionRecipes) != 13 || signalField(&p.recipe).Peek() != "demo" {
		t.Fatal("expected twelve source dialog recipes and the draft protection example")
	}
	open("Open Dialog", "Edit profile")
	if !access(ui.RoleTextField, "Name").Focused || access(ui.RoleDialog, "Edit profile").Bounds.W != 384 {
		t.Fatal("docs384 dialog or explicit first editor focus was lost")
	}
	if title, label := access(ui.RoleHeading, "Edit profile"), access(ui.RoleText, "Name"); title.Bounds.H > label.Bounds.H+.5 {
		t.Fatalf("source14DIP title did not match its native14DIP label metric: title%+v label%+v", title.Bounds, label.Bounds)
	}
	replace("Name", "Local source profile")
	replace("Username", "@native-profile")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if p.draft().saves != 0 || !signalField(&p.draft().open).Peek() {
		t.Fatal("source form acquired an invented Enter submit/dismiss handler")
	}
	click(ui.RoleButton, "Save changes")
	if p.draft().saves != 1 || p.draft().saved["name"] != "Local source profile" || p.draft().saved["username"] != "@native-profile" || !signalField(&p.draft().open).Peek() {
		t.Fatal("real source Save failed local snapshot or invented dialog-close behavior")
	}
	dialogCompositionSnapshot(t, r, "dialog-profile-light")
	click(ui.RoleButton, "Cancel")
	r.Frame()
	r.Frame()
	if signalField(&p.draft().open).Peek() || !access(ui.RoleButton, "Open Dialog").Focused {
		t.Fatal("Cancel did not close and return focus to its actual source opener")
	}
	// Every original source configuration is independently reachable by input.
	for _, example := range []struct{ key, trigger, title string }{
		{"usage", "Open", "Are you absolutely sure?"}, {"share", "Share", "Share link"}, {"no-close", "No Close Button", "No Close Button"}, {"sticky", "Sticky Footer", "Sticky Footer"}, {"scrollable", "Scrollable Content", "Scrollable Content"}, {"rtl", "فتح الحوار", "تعديل الملف الشخصي"}, {"create-form", "Edit Profile", "Edit profile"}, {"create-scrollable", "Scrollable Content", "Scrollable Content"}, {"create-sticky", "Sticky Footer", "Scrollable Content"}, {"create-no-close", "No Close Button", "No Close Button"}, {"create-chat", "Chat Settings", "Chat Settings"},
	} {
		choose(example.key)
		open(example.trigger, example.title)
		closeModal()
	}
	choose("share")
	open("Share", "Share link")
	if !access(ui.RoleTextField, "Link").ReadOnly {
		t.Fatal("source shared link lost native read-only semantics")
	}
	replace("Link", "rejected edit")
	if signalField(&p.draft().link).Peek() != "https://ui.shadcn.com/docs/installation" {
		t.Fatal("readonly share source accepted editing")
	}
	click(ui.RoleButton, "Close")
	r.Frame()
	r.Frame()
	if !access(ui.RoleButton, "Share").Focused {
		t.Fatal("custom footer Close did not restore Share opener")
	}
	choose("no-close")
	open("No Close Button", "No Close Button")
	if _, ok := r.AccessByRole(ui.RoleButton, "Close dialog"); ok {
		t.Fatal("source showCloseButton=false exposed a corner close")
	}
	if _, ok := r.AccessByRole(ui.RoleButton, "Close"); ok {
		t.Fatal("docs no-close example invented the Create-only footer")
	}
	r.ClickAt(ui.Point{X: 3, Y: 3})
	r.Frame()
	r.Frame()
	if signalField(&p.draft().open).Peek() {
		t.Fatal("no-close source incorrectly disabled normal backdrop dismissal")
	}
	choose("create-no-close")
	open("No Close Button", "No Close Button")
	access(ui.RoleButton, "Close")
	if _, ok := r.AccessByRole(ui.RoleButton, "Close dialog"); ok {
		t.Fatal("Create no-close example gained a corner close")
	}
	click(ui.RoleButton, "Close")
	r.Frame()
	r.Frame()
	choose("sticky")
	open("Sticky Footer", "Sticky Footer")
	scroll := access(ui.RoleRegion, "Dialog source scroll")
	footer := access(ui.RoleButton, "Close")
	heading := access(ui.RoleHeading, "Sticky Footer")
	if scroll.Bounds.H > 451 || footer.Bounds.Y < scroll.Bounds.Y+scroll.Bounds.H {
		t.Fatal("docs50vh scroll viewport or pinned footer was lost")
	}
	r.Scroll(ui.Point{X: scroll.Bounds.X + scroll.Bounds.W/2, Y: scroll.Bounds.Y + scroll.Bounds.H/2}, 0, 9000)
	r.Frame()
	if access(ui.RoleButton, "Close").Bounds.Y != footer.Bounds.Y || access(ui.RoleHeading, "Sticky Footer").Bounds.Y != heading.Bounds.Y {
		t.Fatal("long source content scrolled the fixed header/footer")
	}
	var paragraphs []ui.AccessInfo
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleText && a.Name == dialogSourceLorem {
			paragraphs = append(paragraphs, a)
		}
	}
	if len(paragraphs) != 10 || paragraphs[9].Offscreen {
		t.Fatal("source ten full paragraphs were truncated or unreachable")
	}
	dark.Set(true)
	r.Frame()
	dialogCompositionSnapshot(t, r, "dialog-sticky-dark")
	click(ui.RoleButton, "Close")
	r.Frame()
	r.Frame()
	choose("create-sticky")
	open("Sticky Footer", "Scrollable Content")
	if a := access(ui.RoleRegion, "Dialog source scroll"); a.Bounds.H <= scroll.Bounds.H {
		t.Fatal("Create70vh body was collapsed to the docs50vh viewport")
	}
	closeModal()
	choose("create-chat")
	r.Resize(1000, 1100)
	r.Frame()
	open("Chat Settings", "Chat Settings")
	if signalField(&p.draft().chatTheme).Peek() != "system" || signalField(&p.draft().accent).Peek() != "default" || signalField(&p.draft().spoken).Peek() != "en" || signalField(&p.draft().voice).Peek() != "samantha" || len(dialogChatLanguages) != 18 || len(dialogChatVoices) != 8 {
		t.Fatal("source complete settings options/defaults were collapsed")
	}
	access(ui.RoleTabList, "Chat settings tabs")
	for _, choice := range []struct{ label, item string }{{"Theme", "Dark"}, {"Accent Color", "Purple"}, {"Spoken Language", "Malayalam"}, {"Voice", "Daniel"}} {
		click(ui.RoleMenuButton, choice.label)
		if err := r.ChooseMenuItem(choice.item); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	if signalField(&p.draft().chatTheme).Peek() != "dark" || signalField(&p.draft().accent).Peek() != "purple" || signalField(&p.draft().spoken).Peek() != "ml" || signalField(&p.draft().voice).Peek() != "daniel" {
		t.Fatal("real chat settings selections did not share the controlled source model")
	}
	click(ui.RoleTab, "Notifications")
	var pushes []ui.AccessInfo
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleCheckBox && a.Name == "Push notifications" {
			pushes = append(pushes, a)
		}
	}
	if len(pushes) != 2 || !pushes[0].Disabled || !pushes[0].Checked || pushes[1].Disabled || pushes[1].Checked {
		t.Fatal("Responses disabled checked default and independent Tasks checkbox were lost")
	}
	r.ClickAt(ui.Point{X: pushes[1].Bounds.X + pushes[1].Bounds.W/2, Y: pushes[1].Bounds.Y + pushes[1].Bounds.H/2})
	r.Frame()
	click(ui.RoleCheckBox, "Email notifications")
	if !signalField(&p.draft().taskPush).Peek() || !signalField(&p.draft().taskEmail).Peek() {
		t.Fatal("Tasks native checkbox states were not independently editable")
	}
	click(ui.RoleLink, "Manage tasks")
	if p.action.Peek() != "Local dialog action: Manage tasks" || len(r.OpenedURLs()) != 0 {
		t.Fatal("source hash link escaped local routing or failed its real intent")
	}
	click(ui.RoleTab, "Personalization")
	replace("Nickname", "Broski Native")
	replace("More about you", "I build native apps.\nKeep the source multiline draft.")
	if !access(ui.RoleTextField, "More about you").Multiline || access(ui.RoleTextField, "More about you").Bounds.H < 120 || !signalField(&p.draft().custom).Peek() {
		t.Fatal("source personalization textarea/customization default was lost")
	}
	click(ui.RoleSwitch, "Enable customizations")
	if signalField(&p.draft().custom).Peek() {
		t.Fatal("source customizations real switch failed")
	}
	customCaptions := 0
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleText && a.Name == "Enable customizations" {
			customCaptions++
		}
	}
	if customCaptions != 1 {
		t.Fatal("the Field control invented a duplicate visible Switch caption")
	}
	info := access(ui.RoleButton, "Nickname help")
	if !strings.Contains(info.Description, "Used to identify you in the chat.") {
		t.Fatal("source rich tooltip failed the actual button description")
	}
	r.MoveTo(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	r.Frame()
	r.Advance(time.Millisecond)
	if len(b.surfaces) == 0 {
		t.Fatal("nickname help did not open its actual independent tooltip")
	}
	tip := b.surfaces[len(b.surfaces)-1]
	if !tip.spec.IgnoreMouseEvents || !tip.tester.HasText("Used to identify you in the chat.") || !tip.tester.HasText("N") {
		t.Fatal("source rich tooltip lost pointer transparency or original Kbd content")
	}
	r.MoveTo(ui.Point{X: 1, Y: 1})
	r.Frame()
	r.Advance(time.Millisecond)
	dialogCompositionSnapshot(t, r, "dialog-chat-personalization-dark")
	click(ui.RoleTab, "Security")
	click(ui.RoleSwitch, "Multi-factor authentication")
	click(ui.RoleButton, "Log Out")
	click(ui.RoleButton, "Log Out All")
	if !signalField(&p.draft().twoFactor).Peek() || p.action.Peek() != "Local dialog action: Log Out All" || !signalField(&p.draft().open).Peek() {
		t.Fatal("source security controls lost local intent or invented account/dismiss behavior")
	}
	r.Resize(360, 780)
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTabList, "Chat settings tabs"); ok {
		t.Fatal("narrow chat settings retained the desktop tablist")
	}
	click(ui.RoleMenuButton, "Chat settings section")
	if err := r.ChooseMenuItem("Personalization"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if signalField(&p.draft().tab).Peek() != "personalization" || signalField(&p.draft().nickname).Peek() != "Broski Native" || !strings.Contains(signalField(&p.draft().about).Peek(), "source multiline") {
		t.Fatal("responsive native section selection lost personalized drafts")
	}
	click(ui.RoleButton, "Close dialog")
	r.Frame()
	r.Frame()
	choose("rtl")
	click(ui.RoleMenuButton, "Dialog language")
	if err := r.ChooseMenuItem("עברית"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	open("פתח דיאלוג", "ערוך פרופיל")
	replace("שם", "פרופיל מקומי")
	modal := access(ui.RoleDialog, "ערוך פרופיל")
	if modal.Bounds.W > 328.5 {
		t.Fatal("native RTL dialog overflowed its narrow window")
	}
	corner := access(ui.RoleButton, "Close dialog")
	if corner.Bounds.W != 32 || corner.Bounds.X+corner.Bounds.W/2 >= modal.Bounds.X+modal.Bounds.W/2 {
		t.Fatal("the real source close target overlapped the RTL title instead of its logical end")
	}
	if access(ui.RoleButton, "שמור שינויים").Bounds.W < modal.Bounds.W-50.5 || access(ui.RoleButton, "בטל").Bounds.W < modal.Bounds.W-50.5 {
		t.Fatal("narrow source footer buttons did not stretch in their reversed column")
	}
	dialogCompositionSnapshot(t, r, "dialog-hebrew-narrow-dark")
	closeModal()
	choose("guarded")
	open("Edit draft", "Edit draft")
	r.Type("Unsaved draft")
	r.Key(0, ui.KeyEscape)
	if !signalField(&p.draft().open).Peek() || !r.Focused("Draft") || !r.HasText("Save or discard your draft before closing.") {
		t.Fatal("the draft guard did not preserve the editor or show its status")
	}
	click(ui.RoleButton, "Save draft")
	if signalField(&p.draft().open).Peek() || p.draft().saved["draft"] != "Unsaved draft" {
		t.Fatal("explicit Save did not close and retain the local draft")
	}
	access(ui.RoleStatus, "Draft saved")
	if !access(ui.RoleButton, "Edit draft").Focused {
		t.Fatal("the save confirmation did not follow dismissal and restored focus")
	}
	open("Edit draft", "Edit draft")
	closeModal()
	visible.Set(false)
	r.Frame()
	visible.Set(true)
	r.Frame()
	native.Set(false)
	r.Resize(760, 900)
	r.Frame()
	chooseStyled("demo")
	open("Open Dialog", "Edit profile")
	if access(ui.RoleTextField, "Name").Value != "Local source profile" || p.draft().saves != 1 || p.draft().saved["username"] != "@native-profile" {
		t.Fatal("page/style/recipe changes lost independent source drafts/snapshots")
	}
	closeModal()
}
