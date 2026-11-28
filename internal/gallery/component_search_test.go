package gallery

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCreatorComponentSearchCoversPinnedInventory(t *testing.T) {
	data, err := os.ReadFile("../../docs/upstream.json")
	if err != nil {
		t.Fatal(err)
	}
	var upstream struct {
		Components []struct{ Name string } `json:"components"`
	}
	if err := json.Unmarshal(data, &upstream); err != nil {
		t.Fatal(err)
	}
	if len(upstream.Components) == 0 {
		t.Fatal("pinned inventory is empty")
	}
	for _, component := range upstream.Components {
		var matches []string
		for _, page := range pages {
			if componentSearchTarget(page.Key, component.Name) != "" {
				matches = append(matches, page.Key)
			}
		}
		if len(matches) != 1 {
			t.Errorf("component %q needs exactly one direct preview, found %v", component.Name, matches)
		}
	}
}

func TestCreatorComponentSearchRevealsInteractiveExplorers(t *testing.T) {
	s := New()
	s.Config.ReduceMotion = true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	for _, example := range []struct {
		query, page, label string
		role               ui.Role
	}{
		{"Combobox", "controls", "Framework search", ui.RoleComboBox},
		{"Chart", "display", "Find chart example", ui.RoleTextField},
		{"轮播", "display", "Carousel layout", ui.RoleRadioGroup},
		{"组合框", "controls", "Framework search", ui.RoleComboBox},
		{"多选组合框", "controls", "Project technologies", ui.RoleComboBox},
		{"ChartCatalogue", "display", "Find chart example", ui.RoleTextField},
		{"Slideshow", "display", "Carousel layout", ui.RoleRadioGroup},
	} {
		r.Key(ui.Cmd, ui.KeyK)
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(example.query)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if s.Page != example.page || s.Command || s.pendingPreview != "" {
			t.Errorf("search %q reached page=%q open=%v pending=%q", example.query, s.Page, s.Command, s.pendingPreview)
			continue
		}
		panel, panelFound := r.AccessByRole(ui.RoleRegion, pages[s.previewIndex].Label)
		control, controlFound := r.AccessByRole(example.role, example.label)
		if !panelFound || !controlFound || control.Bounds.H <= 0 || control.Bounds.Y < panel.Bounds.Y || control.Bounds.Y+control.Bounds.H > panel.Bounds.Y+panel.Bounds.H {
			t.Errorf("search %q did not reveal %q: %v (found %v) in %v", example.query, example.label, control.Bounds, controlFound, panel.Bounds)
			continue
		}
		switch example.query {
		case "Chart":
			b := control.Bounds
			r.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			r.Type("chart-bar-stacked")
			if s.chartCatalogue.Query != "chart-bar-stacked" {
				t.Fatal("revealed chart filter did not accept native input")
			}
		case "ChartCatalogue":
			if control.Value != "chart-bar-stacked" {
				t.Fatal("chart filter lost its draft after leaving and returning to its page")
			}
		}
	}
}

// One actual narrow RTL search/edit/scroll workflow exercises the post-layout
// reveal, including same-page searches and independently built sibling cards.
func TestCreatorComponentSearchRevealsSourceOnce(t *testing.T) {
	s := New()
	s.Config.NativeMenus, s.Config.ReduceMotion = true, true
	r := ui.NewTester(s.View, 500, 900)
	r.SetDirection(ui.RightToLeft)
	navigate := func(query, page, card, configuration string) ui.AccessInfo {
		t.Helper()
		r.Key(ui.Cmd, ui.KeyK)
		r.Frame()
		r.Key(ui.Cmd, ui.KeyA)
		r.Type(query)
		r.Key(0, ui.KeyEnter)
		r.Frame()
		if s.Page != page || s.Command || s.pendingPreview != "" {
			t.Fatalf("search %q page=%q open=%v pending=%q", query, s.Page, s.Command, s.pendingPreview)
		}
		panel, ok := r.AccessByRole(ui.RoleRegion, pages[s.previewIndex].Label)
		if !ok {
			t.Fatal("missing actual page scroll viewport")
		}
		group, ok := r.AccessByRole(ui.RoleGroup, card)
		if !ok {
			t.Fatalf("missing actual source card %q", card)
		}
		control, ok := r.AccessByRole(ui.RoleMenuButton, configuration)
		if !ok || control.Bounds.Y < panel.Bounds.Y || control.Bounds.Y+control.Bounds.H > panel.Bounds.Y+panel.Bounds.H || control.Bounds.Y < group.Bounds.Y || control.Bounds.X < panel.Bounds.X-1 || control.Bounds.X+control.Bounds.W > panel.Bounds.X+panel.Bounds.W+1 {
			t.Fatalf("search %q did not reveal source selector %q: %v in %v", query, configuration, control.Bounds, panel.Bounds)
		}
		return control
	}
	snapshot := func(name string) {
		t.Helper()
		if dir := os.Getenv("GALLERY_COMPONENT_SEARCH_SNAPSHOT_DIR"); dir != "" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			file, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, r.Image())
			closeErr := file.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("snapshot %v / %v", err, closeErr)
			}
		}
	}
	navigate("Input", "controls", "Input compositions", "Input configuration")
	editor, ok := r.AccessByRole(ui.RoleTextField, "API Key")
	if !ok || !editor.Password {
		t.Fatal("search did not retain the real protected source editor")
	}
	r.ClickAt(editor.Bounds.X+editor.Bounds.W/2, editor.Bounds.Y+editor.Bounds.H/2)
	r.Type("sk-search-draft")
	r.Frame()
	if *s.inputCompositions.drafts["demo"].texts["api"] != "sk-search-draft" {
		t.Fatal("revealed source editor did not accept native input")
	}
	snapshot("component-search-input-rtl")
	panel, _ := r.AccessByRole(ui.RoleRegion, "Forms & controls")
	before, _ := r.AccessByRole(ui.RoleGroup, "Input compositions")
	r.Scroll(panel.Bounds.X+panel.Bounds.W-12, panel.Bounds.Y+panel.Bounds.H/2, 0, 300)
	after, _ := r.AccessByRole(ui.RoleGroup, "Input compositions")
	if after.Bounds.Y >= before.Bounds.Y-100 {
		t.Fatal("search reveal prevented manual scrolling")
	}
	for range 3 {
		r.Frame()
	}
	settled, _ := r.AccessByRole(ui.RoleGroup, "Input compositions")
	if settled.Bounds.Y != after.Bounds.Y {
		t.Fatal("the consumed search request snapped the page back on a later frame")
	}
	for _, target := range []struct{ query, page, card, configuration string }{
		{"Card", "overview", "Card compositions", "Card configuration"},
		{"Button", "controls", "Button compositions", "Button configuration"},
		{"Textarea", "controls", "Textarea compositions", "Textarea configuration"},
		{"Switch", "controls", "Switch compositions", "Switch configuration"},
		{"Toggle", "controls", "Toggle compositions", "Toggle configuration"},
		{"ToggleGroup", "controls", "Toggle Group compositions", "Toggle Group configuration"},
		{"Checkbox", "controls", "Checkbox compositions", "Checkbox configuration"},
		{"RadioGroup", "controls", "Radio Group compositions", "Radio Group configuration"},
		{"Field", "controls", "Field compositions", "Field configuration"},
		{"InputGroup", "controls", "Input Group compositions", "Input Group configuration"},
		{"ButtonGroup", "controls", "Button group examples", "Button group configuration"},
		{"Disclosure", "display", "Disclosure compositions", "Disclosure configuration"},
		{"Calendar", "display", "Calendar compositions", "Calendar configuration"},
		{"Date Picker", "display", "Date Picker compositions", "Date Picker configuration"},
		{"日期选择器", "display", "Date Picker compositions", "Date Picker configuration"},
		{"Typography", "text-layout", "Typography compositions", "Typography configuration"},
		{"排版组合", "text-layout", "Typography compositions", "Typography configuration"},
		{"CodeBlock", "text-layout", "Code Block compositions", "Code Block configuration"},
		{"代码块组合", "text-layout", "Code Block compositions", "Code Block configuration"},
		{"Sidebar", "navigation", "Sidebar compositions", "Sidebar configuration"},
		{"侧栏组合", "navigation", "Sidebar compositions", "Sidebar configuration"},
		{"Badge", "content", "Badge compositions", "Badge configuration"},
		{"Item", "content", "Item compositions", "Item configuration"},
		{"Empty", "content", "Empty compositions", "Empty configuration"},
		{"Alert", "content", "Alert compositions", "Alert configuration"},
		{"HoverCard", "overlays", "Hover card compositions", "Hover card configuration"},
		{"Tooltip", "overlays", "Tooltip compositions", "Tooltip configuration"},
		{"Popover", "overlays", "Popover compositions", "Popover configuration"},
		{"DropdownMenu", "overlays", "Dropdown Menu compositions", "Dropdown Menu configuration"},
		{"Alert Dialog", "overlays", "Alert Dialog compositions", "Alert Dialog configuration"},
		{"Sheet", "overlays", "Sheet compositions", "Sheet configuration"},
		{"Drawer", "overlays", "Drawer compositions", "Drawer configuration"},
		{"抽屉", "overlays", "Drawer compositions", "Drawer configuration"},
		{"Command", "overlays", "Command compositions", "Command configuration"},
		{"Toast", "overlays", "Toast compositions", "Toast configuration"},
		{"Sonner", "overlays", "Sonner compositions", "Sonner configuration"},
		{"ContextMenu", "navigation", "Context menu compositions", "Context menu configuration"},
		{"Menubar", "navigation", "Menubar compositions", "Menubar configuration"},
		{"Navigation Menu", "navigation", "Navigation Menu compositions", "Navigation Menu configuration"},
		{"Breadcrumb", "navigation", "Breadcrumb compositions", "Breadcrumb configuration"},
		{"Pagination", "navigation", "Pagination compositions", "Pagination configuration"},
		{"Spinner", "text-layout", "Spinner compositions", "Spinner configuration"},
		{"Skeleton", "display", "Skeleton compositions", "Skeleton configuration"},
		{"Progress", "display", "Progress compositions", "Progress configuration"},
		{"头像组合", "display", "Avatar compositions", "Avatar configuration"},
		{"Resizable", "display", "Resizable compositions", "Resizable configuration"},
		{"Separator", "text-layout", "Separator compositions", "Separator configuration"},
		{"Scroll Area", "text-layout", "Scroll Area compositions", "Scroll Area configuration"},
		{"Table", "display", "Table compositions", "Table configuration"},
		{"数据表组合", "display", "Data Table compositions", "Data Table configuration"},
		{"Native Select", "controls", "Native Select compositions", "Native Select configuration"},
		{"Direction", "text-layout", "Direction", "Direction language"},
		{"AspectRatio", "text-layout", "Aspect Ratio compositions", "Aspect Ratio configuration"},
		{"过程追踪组合", "conversation", "Trace compositions", "Trace configuration"},
		{"标记组合", "conversation", "Marker compositions", "Marker configuration"},
		{"附件组合", "conversation", "Attachment compositions", "Attachment configuration"},
		{"消息气泡组合", "conversation", "Bubble compositions", "Bubble configuration"},
		{"消息组合", "conversation", "Message compositions", "Message configuration"},
		{"消息滚动组合", "conversation", "Message Scroller compositions", "Message Scroller configuration"},
		{"问卷组合", "conversation", "Questionnaire compositions", "Questionnaire source configuration"},
	} {
		navigate(target.query, target.page, target.card, target.configuration)
	}
	s.Config.Appearance = "dark"
	r.Frame()
	snapshot("component-search-menubar-rtl-dark")
	navigate("ResizablePanelGroup", "display", "Resizable compositions", "Resizable configuration")
	chooseRouteComposition(t, r, "Resizable configuration", "Create: Controlled Resizable")
	clickRouteComposition(t, r, ui.RoleSplitter, "Resize Left panel")
	r.Key(0, ui.KeyLeft)
	if splitter := routeCompositionAccess(t, r, ui.RoleSplitter, "Resize Left panel"); splitter.Now != 35 || !r.HasText("35%") {
		t.Fatalf("revealed RTL splitter did not update the live percentage: %+v", splitter)
	}
	navigate("Input", "controls", "Input compositions", "Input configuration")
	if *s.inputCompositions.drafts["demo"].texts["api"] != "sk-search-draft" || s.Name != "Sofia Davis" || s.Bio != "" {
		t.Fatal("search changed the independent draft or original Profile data")
	}
	navigate("可调整面板组合", "display", "Resizable compositions", "Resizable configuration")
	if splitter := routeCompositionAccess(t, r, ui.RoleSplitter, "Resize Left panel"); splitter.Now != 35 {
		t.Fatalf("resizable layout was lost across Gallery pages: %+v", splitter)
	}
	// An unregistered fuzzy query still selects its existing page and consumes
	// no component target; a page choice cannot accidentally reveal another page.
	if componentSearchTarget("content", "Input") != "" || componentSearchTarget("controls", "inp") != "" {
		t.Fatal("page/fuzzy search was turned into an unrelated exact component request")
	}
}
