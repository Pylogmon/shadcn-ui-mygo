package gallery

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func tabsCompositionSnapshot(t *testing.T, r *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("GALLERY_TABS_COMPOSITION_SNAPSHOT_DIR")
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
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("tabs image %v/%v", err, closeErr)
	}
}

// One actual native-input flow checks the complete fixed source recipes. The
// injected menu backend and software PNGs do not prove OS/IME/AT acceptance.
func TestTabsCompositionsSourceWorkflow(t *testing.T) {
	p := &tabsCompositionPreviewState{}
	backend := &sourcePopupBackend{}
	h := desktop.NewHostWithBackend(backend)
	native, dark, visible := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		ui.DynamicOn(dark.Get, func(isDark bool) {
			tokens := theme.Preset("blue", isDark)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(tokens.Background), s.TextColor(tokens.Foreground)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					ui.Button("Leave tabs examples").OnClick(func() { visible.Set(false) })
					ui.Button("Show tabs examples").OnClick(func() { visible.Set(true) })
				})
				ui.DynamicOn(visible.Get, func(show bool) {
					if !show {
						ui.Text("Another application page")
						return
					}
					ui.DynamicOn(native.Get, func(useNative bool) { p.view(h, useNative) })
				})
			})
		})
	}, 760, 850, ui.TesterOptions{ReduceMotion: true})
	access := func(role ui.AccessRole, label string) ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing native %v %q", role, label)
		}
		return a
	}
	click := func(role ui.AccessRole, label string) {
		t.Helper()
		a := access(role, label)
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Frame()
	}
	choose := func(key string) {
		t.Helper()
		index := -1
		for i, recipe := range tabsSourceRecipes {
			if recipe.id == key {
				index = i
				break
			}
		}
		if index < 0 {
			t.Fatalf("unknown recipe %q", key)
		}
		if err := r.Click("Tabs configuration"); err != nil {
			t.Fatal(err)
		}
		if native.Get() {
			if err := r.ChooseMenuItem(tabsSourceRecipes[index].label); err != nil {
				t.Fatal(err)
			}
		} else {
			popup := backend.surfaces[len(backend.surfaces)-1]
			popup.tester.Key(0, ui.KeyHome)
			for range index {
				popup.tester.Key(0, ui.KeyDown)
			}
			popup.tester.Key(0, ui.KeyEnter)
			r.Frame()
			if !popup.didClose {
				t.Fatal("styled configuration selector did not close")
			}
		}
		r.Frame()
		if signalField(&p.recipe).Peek() != key || p.popupError != "" {
			t.Fatalf("configuration %q reached %q error=%q", key, p.recipe, p.popupError)
		}
	}
	if len(tabsSourceRecipes) != 21 || signalField(&p.recipe).Peek() != "demo" || !access(ui.RoleTab, "Overview").Selected || !r.HasText("You have 12 active projects and 3 pending tasks.") {
		t.Fatal("the complete source catalogue or docs dashboard default was lost")
	}
	click(ui.RoleTab, "Analytics")
	if signalField(&p.drafts["demo"].value).Peek() != "analytics" || p.drafts["demo"].changes != 1 || !r.HasText("Page views are up 25% compared to last month.") || access(ui.RoleTab, "Overview").Selected {
		t.Fatal("source tab selection/card did not update exactly once in the native frame")
	}
	r.Key(0, ui.KeyRight)
	r.Frame()
	if signalField(&p.drafts["demo"].value).Peek() != "reports" || p.drafts["demo"].changes != 2 || !r.HasText("You have 5 reports ready and available to export.") {
		t.Fatal("native source tab keyboard selection lost its panel")
	}
	tabsCompositionSnapshot(t, r, "tabs-dashboard-light")
	for _, recipe := range tabsSourceRecipes {
		choose(recipe.id)
	}
	choose("retained")
	click(ui.RoleTextField, "Draft editor")
	r.Type("draft text")
	click(ui.RoleTab, "Settings")
	if _, ok := r.AccessByRole(ui.RoleTextField, "Draft editor"); ok {
		t.Fatal("retained Gallery draft stayed exposed on the settings tab")
	}
	click(ui.RoleTab, "Draft")
	click(ui.RoleTextField, "Draft editor")
	r.Key(ui.Cmd, ui.KeyZ)
	if signalField(&p.drafts["retained"].query).Peek() != "" {
		t.Fatal("the Gallery example did not retain native undo history")
	}
	choose("usage")
	click(ui.RoleTab, "Password")
	if !r.HasText("Change your password here.") || signalField(&p.drafts["usage"].value).Peek() != "password" {
		t.Fatal("the guide's distinct plain content was replaced by a Create panel")
	}
	choose("disabled")
	if !access(ui.RoleTab, "Disabled").Disabled {
		t.Fatal("source disabled did not reach the real tab")
	}
	click(ui.RoleTab, "Disabled")
	click(ui.RoleTab, "Home")
	r.Key(0, ui.KeyRight)
	r.Frame()
	if signalField(&p.drafts["disabled"].value).Peek() != "home" || p.drafts["disabled"].changes != 0 {
		t.Fatal("native navigation selected the disabled source trigger")
	}
	choose("vertical")
	click(ui.RoleTab, "Account")
	r.Key(0, ui.KeyDown)
	r.Frame()
	if signalField(&p.drafts["vertical"].value).Peek() != "password" || !access(ui.RoleTabList, "Source tabs main").Vertical {
		t.Fatal("the docs vertical source did not use real vertical native tabs")
	}
	r.Key(0, ui.KeyRight)
	r.Frame()
	if signalField(&p.drafts["vertical"].value).Peek() != "password" {
		t.Fatal("vertical tabs used a horizontal navigation key")
	}
	choose("create-comparison")
	second := access(ui.RoleTabList, "Source tabs line")
	found := false
	for _, a := range r.AccessAll() {
		if a.Role == ui.RoleTab && a.Name == "Analytics" && a.Bounds.X >= second.Bounds.X && a.Bounds.X+a.Bounds.W <= second.Bounds.X+second.Bounds.W+1 && a.Bounds.Y >= second.Bounds.Y && a.Bounds.Y+a.Bounds.H <= second.Bounds.Y+second.Bounds.H+1 {
			r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			found = true
			break
		}
	}
	r.Frame()
	if !found || signalField(&p.drafts["create-comparison"].value).Peek() != "overview" || signalField(&p.drafts["create-comparison"].second).Peek() != "analytics" || p.drafts["create-comparison"].changes != 1 {
		t.Fatal("the source comparison's two actual tab roots were not independent")
	}
	choose("create-icon-only")
	for _, name := range []string{"Home", "Search", "Settings"} {
		if access(ui.RoleTab, name).Bounds.W > 60 {
			t.Fatal("source icon-only retained visible label width")
		}
	}
	click(ui.RoleTab, "Search")
	if signalField(&p.drafts["create-icon-only"].value).Peek() != "search" {
		t.Fatal("icon-only source lost its meaningful native target")
	}
	choose("create-line-disabled")
	click(ui.RoleTab, "Overview")
	r.Key(0, ui.KeyEnd)
	r.Frame()
	if signalField(&p.drafts["create-line-disabled"].value).Peek() != "analytics" || !access(ui.RoleTab, "Reports").Disabled {
		t.Fatal("line tabs did not skip the source's disabled last trigger")
	}
	choose("create-content")
	click(ui.RoleTab, "Notifications")
	if !r.HasText("Configure how you receive notifications and alerts.") {
		t.Fatal("Create source panel wording changed")
	}
	choose("create-vertical")
	click(ui.RoleTab, "Password")
	if !r.HasText("Update your password to keep your account secure. Use a strong password with a mix of letters, numbers, and symbols.") {
		t.Fatal("the longer Create vertical panel was collapsed into generic content")
	}
	dark.Set(true)
	r.Frame()
	tabsCompositionSnapshot(t, r, "tabs-vertical-dark")
	choose("create-input")
	field := access(ui.RoleTextField, "Search tabs")
	if math.Abs(float64(field.Bounds.W-176)) > .01 {
		t.Fatalf("source header input width=%v want176", field.Bounds.W)
	}
	header, ok := r.Find("Tabs header viewport")
	action := access(ui.RoleButton, "Action")
	if !ok || math.Abs(float64(action.Bounds.X+action.Bounds.W-header.X-header.W)) > .01 {
		t.Fatal("source ml-auto header actions did not align with the panel edge")
	}
	click(ui.RoleTextField, "Search tabs")
	r.Type("native query")
	r.Key(0, ui.KeyEnter)
	r.Frame()
	if signalField(&p.drafts["create-input"].query).Peek() != "native query" || p.drafts["create-input"].actions != 0 {
		t.Fatal("source input was fake or invented an Enter action")
	}
	click(ui.RoleButton, "Action")
	if p.drafts["create-input"].actions != 1 || p.drafts["create-input"].savedQuery != "native query" || p.drafts["create-input"].savedTab != "overview" || p.action.Get() != "Local tabs action: Action" {
		t.Fatal("actual Action did not record its local source snapshot once")
	}
	click(ui.RoleTab, "Analytics")
	if access(ui.RoleTextField, "Search tabs").Value != "native query" || !r.HasText("Detailed analytics and insights about your data.") {
		t.Fatal("tab selection replaced the independent native header input")
	}
	tabsCompositionSnapshot(t, r, "tabs-input-dark")
	r.Resize(360, 850)
	narrowHeader, ok := r.Find("Tabs header viewport")
	if !ok {
		t.Fatal("missing narrow source header viewport")
	}
	r.Scroll(ui.Point{X: narrowHeader.X + narrowHeader.W/2, Y: narrowHeader.Y + narrowHeader.H/2}, 600, 0)
	r.Frame()
	narrowAction := access(ui.RoleButton, "Action")
	if narrowAction.Bounds.X < narrowHeader.X || narrowAction.Bounds.X+narrowAction.Bounds.W > narrowHeader.X+narrowHeader.W+1 || access(ui.RoleTextField, "Search tabs").Bounds.W != 176 {
		t.Fatal("the narrow header did not retain/reveal its real source input and action")
	}
	click(ui.RoleButton, "Action")
	if p.drafts["create-input"].actions != 2 || p.drafts["create-input"].savedQuery != "native query" {
		t.Fatal("the horizontally revealed native Action did not consume its retained draft")
	}
	r.Resize(760, 850)
	r.Frame()
	signalField(&p.drafts["create-input"].value).Set("reports")
	r.Frame()
	if !r.HasText("Generate and view custom reports.") {
		t.Fatal("the source's untriggered Reports content declaration was lost")
	}
	choose("create-dropdown")
	click(ui.RoleMenuButton, "More options")
	if err := r.ChooseMenuItem("Export"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if p.action.Get() != "Local tabs menu: Export" || p.drafts["create-dropdown"].actions != 1 {
		t.Fatal("the native source menu did not dispatch one local intent")
	}
	native.Set(false)
	r.Frame()
	choose("create-dropdown")
	click(ui.RoleButton, "More options")
	popup := backend.surfaces[len(backend.surfaces)-1]
	popup.tester.Key(0, ui.KeyEnd)
	popup.tester.Key(0, ui.KeyEnter)
	r.Frame()
	if p.action.Get() != "Local tabs menu: Archive" || p.drafts["create-dropdown"].actions != 2 || !popup.didClose {
		t.Fatal("styled source menu did not use its independent child window")
	}
	native.Set(true)
	r.Frame()
	choose("rtl")
	if err := r.Click("Tabs language"); err != nil {
		t.Fatal(err)
	}
	if err := r.ChooseMenuItem("עברית"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	r.Resize(360, 850)
	click(ui.RoleTab, "אנליטיקה")
	if signalField(&p.drafts["rtl"].value).Peek() != "analytics" || !r.HasText("צפיות בדף עלו ב-25% בהשוואה לחודש שעבר.") {
		t.Fatal("the narrow translated source did not select its native Hebrew panel")
	}
	tabsCompositionSnapshot(t, r, "tabs-hebrew-narrow-dark")
	listViewport, ok := r.Find("Source tab list viewport")
	if !ok {
		t.Fatal("missing real translated source list viewport")
	}
	r.Scroll(ui.Point{X: listViewport.X + listViewport.W/2, Y: listViewport.Y + listViewport.H/2}, -400, 0)
	r.Frame()
	settings := access(ui.RoleTab, "הגדרות")
	if settings.Bounds.X < listViewport.X || settings.Bounds.X+settings.Bounds.W > listViewport.X+listViewport.W+1 {
		t.Fatal("horizontal native scrolling did not expose the complete last RTL trigger")
	}
	click(ui.RoleTab, "הגדרות")
	if signalField(&p.drafts["rtl"].value).Peek() != "settings" || !r.HasText("הגדר התראות, אבטחה וערכות נושא.") {
		t.Fatal("the horizontally revealed RTL native tab did not select its actual source panel")
	}
	if err := r.Click("Leave tabs examples"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTab, "אנליטיקה"); ok {
		t.Fatal("leaving the page retained active source tabs")
	}
	if err := r.Click("Show tabs examples"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	if !access(ui.RoleTab, "הגדרות").Selected {
		t.Fatal("page return lost the independent native source selection")
	}
	r.Resize(760, 850)
	native.Set(false)
	r.Frame()
	choose("demo")
	if signalField(&p.drafts["demo"].value).Peek() != "reports" || !access(ui.RoleTab, "Reports").Selected || signalField(&p.drafts["create-input"].query).Peek() != "native query" || p.drafts["create-dropdown"].actions != 2 {
		t.Fatal("recipe/style/page changes crossed independent application values")
	}
}
