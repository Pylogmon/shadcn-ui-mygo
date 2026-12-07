package gallery

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const commandSourceInput = "Search example commands"

func commandSourceTester(p *commandCompositionPreviewState, tokens func() *theme.Tokens) *ui.Tester {
	return ui.NewTesterWith(func() {
		theme.ScopeFrom(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { p.view(nil, true) })
	}, 520, 480, ui.TesterOptions{ReduceMotion: true})
}

func TestCreatorCommandSourceConfigurations(t *testing.T) {
	var p commandCompositionPreviewState
	r := commandSourceTester(&p, theme.Light)
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Command configuration", label)
	}
	for _, sample := range []struct {
		config, first string
		rows          int
		dialog        bool
	}{
		{"Inline Command (docs)", "Calendar", 6, false},
		{"Command usage (docs)", "Calendar", 6, false},
		{"Basic Command Dialog (docs)", "Calendar", 3, true},
		{"Command Shortcuts (docs)", "Profile", 3, true},
		{"Command Groups (docs)", "Calendar", 6, true},
		{"Scrollable Command (docs)", "Home", 23, true},
		{"Translated Command", "التقويم", 6, false},
		{"Create: Inline Command", "Calendar", 6, false},
		{"Create: Basic Command", "Calendar", 3, true},
		{"Create: Command with Shortcuts", "Profile", 3, true},
		{"Create: Command with Groups", "Calendar", 6, true},
		{"Create: Many Command Groups and Items", "Home", 23, true},
	} {
		choose(sample.config)
		if sample.dialog {
			clickRouteComposition(t, r, ui.RoleButton, "Open Menu")
			dialog := routeCompositionAccess(t, r, ui.RoleDialog, "Command Palette")
			if dialog.Description != "Search for a command to run..." || !r.Focused(commandSourceInput) {
				t.Fatalf("%s: dialog description or editor focus was lost: %+v", sample.config, dialog)
			}
		}
		first := routeCompositionAccess(t, r, ui.RoleListItem, sample.first)
		if first.SetSize != sample.rows || first.PosInSet != 1 || first.Disabled {
			t.Fatalf("%s: source rows/initial order changed: %+v", sample.config, first)
		}
		if sample.dialog {
			r.Key(0, ui.KeyEscape)
			if !r.Focused("Open Menu") {
				t.Fatalf("%s: Escape did not restore the trigger", sample.config)
			}
		}
	}
	choose("Inline Command (docs)")
	if disabled := routeCompositionAccess(t, r, ui.RoleListItem, "Calculator"); !disabled.Disabled {
		t.Fatal("the docs Calculator should be disabled")
	}
	clickRouteComposition(t, r, ui.RoleComboBox, commandSourceInput)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if p.drafts["demo"].selected.Peek() != "Profile" || !r.Focused(commandSourceInput) || !r.HasText("Selected command: Profile") {
		t.Fatal("keyboard selection did not skip the disabled Calculator")
	}
	choose("Create: Inline Command")
	if item := routeCompositionAccess(t, r, ui.RoleListItem, "Calculator"); item.Disabled {
		t.Fatal("the Create inline Calculator should be enabled")
	}
	clickRouteComposition(t, r, ui.RoleListItem, "Calculator")
	if p.drafts["create-inline"].selected.Peek() != "Calculator" || p.drafts["demo"].selected.Peek() != "Profile" {
		t.Fatal("pointer choice changed another recipe's selection")
	}
	choose("Retained command groups")
	clickRouteComposition(t, r, ui.RoleComboBox, commandSourceInput)
	if help := routeCompositionAccess(t, r, ui.RoleListItem, "Help & Support"); !help.Selected {
		t.Fatalf("retained help was not initially highlighted: %+v", help)
	}
	r.Key(ui.Super, ui.KeyUp)
	if first := routeCompositionAccess(t, r, ui.RoleListItem, "Open project"); !first.Selected {
		t.Fatalf("first project command was not highlighted: %+v", first)
	}
	r.Type("zzzzzzzz")
	routeCompositionAccess(t, r, ui.RoleStatus, "No results found.")
	routeCompositionAccess(t, r, ui.RoleHeading, "Always available")
	if help := routeCompositionAccess(t, r, ui.RoleListItem, "Help & Support"); help.SetSize != 2 {
		t.Fatalf("unmatched search left the wrong set of commands: %+v", help)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if p.drafts["retained-groups"].selected.Peek() != "Keyboard shortcuts" {
		t.Fatal("retained command could not be executed from the keyboard")
	}
}

func TestCreatorCommandSourceScrollAndTranslation(t *testing.T) {
	var p commandCompositionPreviewState
	preset := ui.NewSignal(theme.StyleVega)
	r := commandSourceTester(&p, func() *theme.Tokens {
		tokens := theme.Light()
		tokens.Style = preset.Get()
		return tokens
	})
	choose := func(label string) {
		t.Helper()
		chooseRouteComposition(t, r, "Command configuration", label)
	}
	choose("Scrollable Command (docs)")
	r.Resize(286, 252)
	clickRouteComposition(t, r, ui.RoleButton, "Open Menu")
	r.Key(0, ui.KeyEnd)
	preset.Set(theme.StyleSera)
	r.Frame()
	list := routeCompositionAccess(t, r, ui.RoleList, "Example command results").Bounds
	last := routeCompositionAccess(t, r, ui.RoleListItem, "Code Editor")
	if !last.Selected || !last.Focused || last.PosInSet != 23 || last.Bounds.H != 36 || last.Bounds.Y+last.Bounds.H > list.Y+list.H {
		t.Fatalf("End and the style change did not reveal the final source option: last=%+v list=%v", last, list)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if p.drafts["scrollable"].selected.Peek() != "Code Editor" || !r.Focused(commandSourceInput) {
		t.Fatal("the source list wrapped or closed on selection")
	}
	r.Type("inbo")
	r.Key(0, ui.KeyBackspace)
	if signalField(&p.drafts["scrollable"].query).Peek() != "inb" || p.drafts["scrollable"].selected.Peek() != "Code Editor" {
		t.Fatal("the display-only Delete hint overrode editor Backspace")
	}
	r.Key(0, ui.KeyEnter)
	if p.drafts["scrollable"].selected.Peek() != "Inbox" {
		t.Fatal("the literal source label did not match the native fuzzy search")
	}
	r.Key(0, ui.KeyEscape)
	choose("Create: Many Command Groups and Items")
	clickRouteComposition(t, r, ui.RoleButton, "Open Menu")
	if signalField(&p.drafts["create-many"].query).Peek() != "" {
		t.Fatal("Create inherited the docs search")
	}
	r.Key(ui.Alt, ui.KeyDown)
	next := routeCompositionAccess(t, r, ui.RoleListItem, "New File")
	if !next.Selected || next.Offscreen || !r.Focused(commandSourceInput) {
		t.Fatalf("Alt+Down did not reveal the first action while preserving search focus: %+v", next)
	}
	r.Key(0, ui.KeyEscape)
	choose("Scrollable Command (docs)")
	clickRouteComposition(t, r, ui.RoleButton, "Open Menu")
	if input := routeCompositionAccess(t, r, ui.RoleComboBox, commandSourceInput); input.Value != "inb" {
		t.Fatalf("reopening the docs dialog discarded the caller's query: %+v", input)
	}
	r.Key(0, ui.KeyEscape)
	r.Resize(420, 480)
	choose("Translated Command")
	ar := routeCompositionAccess(t, r, ui.RoleComboBox, commandSourceInput)
	if ar.Placeholder != "اكتب أمرًا أو ابحث..." {
		t.Fatalf("Arabic search placeholder is wrong: %+v", ar)
	}
	clickRouteComposition(t, r, ui.RoleComboBox, commandSourceInput)
	r.Type("الرموز")
	r.Key(0, ui.KeyEnter)
	if p.drafts["rtl"].selected.Peek() != "Search Emoji" || !r.HasText("Selected command: البحث عن الرموز التعبيرية") {
		t.Fatal("the Arabic translated label was not searchable")
	}
	chooseRouteComposition(t, r, "Command language", "עברית")
	he := routeCompositionAccess(t, r, ui.RoleComboBox, commandSourceInput)
	if he.Placeholder != "הקלד פקודה או חפש..." || he.Value != "الرموز" || !r.HasText("לא נמצאו תוצאות.") || !r.HasText("Selected command: חפש אמוג'י") {
		t.Fatalf("Hebrew did not retain the query and translate the result state: %+v", he)
	}
	chooseRouteComposition(t, r, "Command language", "English")
	en := routeCompositionAccess(t, r, ui.RoleComboBox, commandSourceInput)
	if en.Bounds.X <= ar.Bounds.X || en.Placeholder != commandSourcePlaceholder || !r.HasText("No results found.") {
		t.Fatalf("English did not restore LTR editor placement and contents: ar=%+v en=%+v", ar, en)
	}
}
