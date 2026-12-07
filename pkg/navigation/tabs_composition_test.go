package navigation_test

import (
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	nav "github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func tabsAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, label string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q", role, label)
	}
	return a
}
func TestTabsCompositionHeaderControlsExternalPanelAndNativeAX(t *testing.T) {
	value, query, draft := ui.NewSignal("home"), ui.NewSignal(""), ui.NewSignal("kept")
	clicks, changes := 0, 0
	var trigger, panel ui.Element
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			nav.TabsRoot(value, nav.TabsRootProps{Label: "Workspace", OnValueChange: func(string) { changes++ }}, func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					nav.TabsList(nav.TabsListProps{}, func() {
						nav.TabsTrigger("home", nav.TabsTriggerProps{Label: "Home"}).Ref(&trigger)
						nav.TabsTrigger("settings", nav.TabsTriggerProps{Label: "Settings"})
					})
					control.Input(query, control.InputProps{Label: "Header search"}).Style(s.Width(140))
					control.Button("Header action", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
						clicks++
					})
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(100), s.Padding(12), s.BorderWidth(1), s.BorderColor(theme.TokensOf().Border)).Role(ui.RoleGroup).Label("External panel").Children(func() {
					nav.TabsContent("home", nav.TabsContentProps{}, func() { control.Input(draft, control.InputProps{Label: "Home draft"}) }).Ref(&panel)
					nav.TabsContent("settings", nav.TabsContentProps{}, func() { ui.Text("Settings panel") })
				})
			}).Style(s.Width(s.Fill))
		})
	}, 700, 280, ui.TesterOptions{ReduceMotion: true})
	list := tabsAccess(t, r, ui.RoleTabList, "Workspace")
	external := tabsAccess(t, r, ui.RoleGroup, "External panel")
	search := tabsAccess(t, r, ui.RoleTextField, "Header search")
	if external.Bounds.Y < list.Bounds.Y+list.Bounds.H || search.Bounds.Y >= list.Bounds.Y+list.Bounds.H || trigger == (ui.Element{}) || panel == (ui.Element{}) {
		t.Fatal("slots did not produce independent real layout/handles")
	}
	tab := tabsAccess(t, r, ui.RoleTab, "Home")
	accessPanel := tabsAccess(t, r, ui.RoleTabPanel, "Home")
	if !slices.Equal(tab.Controls, []string{"Home"}) || !accessPanel.Focusable || accessPanel.RoleDescription != "" {
		t.Fatal("native panel relations missing")
	}
	r.Click("Header search")
	r.Type("query")
	r.Key(0, ui.KeyLeft)
	if query.Get() != "query" || value.Get() != "home" || !r.Focused("Header search") {
		t.Fatal("list captured unrelated input keys")
	}
	r.Click("Header action")
	if clicks != 1 || value.Get() != "home" {
		t.Fatal("header action became a tab")
	}
	r.Click("Settings")
	if value.Get() != "settings" || changes != 1 || !r.HasText("Settings panel") || !r.Focused("Settings") {
		t.Fatal("independent trigger did not activate panel")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Home draft"); ok {
		t.Fatal("inactive panel controls remained exposed")
	}
	settingsTab := tabsAccess(t, r, ui.RoleTab, "Settings")
	if panel := tabsAccess(t, r, ui.RoleTabPanel, "Settings"); !slices.Equal(settingsTab.Controls, []string{panel.Name}) {
		t.Fatal("switching tabs did not associate the new tab panel")
	}
	r.Click("Home")
	if tabsAccess(t, r, ui.RoleTextField, "Home draft").Value != "kept" {
		t.Fatal("application draft lost on panel switch")
	}
}
func TestTabsCompositionManualDisabledOrientationAndRTL(t *testing.T) {
	value := ui.NewSignal("a")
	p := nav.TabsRootProps{Manual: true, NoLoop: true}
	vertical := ui.NewSignal(false)
	changes := 0
	p.OnValueChange = func(string) { changes++ }
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20)).Children(func() {
			ui.DynamicOn(vertical.Get, func(isVertical bool) {
				p.Vertical = isVertical
				nav.TabsRoot(value, p, func() {
					nav.TabsList(nav.TabsListProps{Label: "Modes", Variant: nav.TabsLine}, func() {
						nav.TabsTrigger("a", nav.TabsTriggerProps{Label: "First"})
						nav.TabsTrigger("disabled", nav.TabsTriggerProps{Label: "Disabled", Disabled: true})
						nav.TabsTrigger("b", nav.TabsTriggerProps{Label: "Last"})
					})
					nav.TabsContent("a", nav.TabsContentProps{}, func() { ui.Text("First panel") })
					nav.TabsContent("b", nav.TabsContentProps{}, func() { ui.Text("Last panel") })
				})
			})
		})
	}, 500, 250)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyRight)
	if value.Get() != "a" || !r.Focused("Last") || changes != 0 {
		t.Fatal("manual navigation selected or failed to skip disabled")
	}
	r.Key(0, ui.KeySpace)
	if value.Get() != "b" || changes != 1 {
		t.Fatal("Space did not activate manual tab")
	}
	r.Key(0, ui.KeyRight)
	if !r.Focused("Last") {
		t.Fatal("NoLoop wrapped")
	}
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyRight)
	if !r.Focused("First") || value.Get() != "b" {
		t.Fatalf("RTL manual direction was not logical: value=%q first=%+v last=%+v", value.Get(), tabsAccess(t, r, ui.RoleTab, "First"), tabsAccess(t, r, ui.RoleTab, "Last"))
	}
	vertical.Set(true)
	r.Frame()
	if err := r.Focus("First"); err != nil {
		t.Fatal(err)
	}
	r.Key(0, ui.KeyLeft)
	if !r.Focused("First") {
		t.Fatal("vertical list used horizontal key")
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if value.Get() != "b" || !tabsAccess(t, r, ui.RoleTabList, "Modes").Vertical {
		t.Fatal("native vertical orientation/activation lost")
	}
	r.Click("Disabled")
	if value.Get() != "b" {
		t.Fatal("disabled trigger activated")
	}

	// Light idle foreground starts at 60% opacity. Explicit and inherited
	// disabled states apply one half-opacity layer and block native input.
	glyph := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><path fill="currentColor" d="M0 0h16v16H0z"/></svg>`))
	for _, legacy := range []bool{false, true} {
		explicit, inherited := ui.NewSignal(false), ui.NewSignal(false)
		selected, index := ui.NewSignal("enabled"), ui.NewSignal(0)
		pixels := ui.NewTester(func() {
			tokens := theme.Preset("blue", false)
			tokens.Background, tokens.Muted = s.RGB(0, 0, 0), s.RGB(0, 0, 0)
			tokens.Foreground, tokens.MutedForeground = s.RGB(255, 255, 255), s.RGB(255, 255, 255)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
				ui.Column().Disabled(inherited).Children(func() {
					if legacy {
						nav.Tabs(index, nav.TabsProps{Items: []nav.TabItem{{Label: "Enabled", Icon: glyph}, {Label: "Pixel disabled", Icon: glyph, DisabledSource: explicit.Get}}}, nil)
					} else {
						nav.TabsRoot(selected, nav.TabsRootProps{}, func() {
							nav.TabsList(nav.TabsListProps{}, func() {
								nav.TabsTrigger("enabled", nav.TabsTriggerProps{Label: "Enabled", Icon: glyph})
								nav.TabsTrigger("disabled", nav.TabsTriggerProps{Label: "Pixel disabled", Icon: glyph, DisabledSource: explicit.Get})
							})
						})
					}
				})
			})
		}, 420, 100)
		check := func(want uint8) {
			t.Helper()
			a := tabsAccess(t, pixels, ui.RoleTab, "Pixel disabled")
			p := color.NRGBAModel.Convert(pixels.Image().At(int(a.Bounds.X+20), int(a.Bounds.Y+a.Bounds.H/2))).(color.NRGBA)
			if p.R != want || p.G != want || p.B != want || p.A != 255 {
				t.Fatalf("legacy=%v explicit=%v inherited=%v pixel=%v want=%d", legacy, explicit.Peek(), inherited.Peek(), p, want)
			}
		}
		check(153)
		explicit.Set(true)
		pixels.Frame()
		check(77)
		explicit.Set(false)
		inherited.Set(true)
		pixels.Frame()
		check(77)
		explicit.Set(true)
		pixels.Frame()
		check(77)
		a := tabsAccess(t, pixels, ui.RoleTab, "Pixel disabled")
		if !a.Disabled {
			t.Fatal("ancestor disabled failed to reach the actual tab")
		}
		pixels.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		pixels.Key(0, ui.KeyEnter)
		if selected.Get() != "enabled" || index.Get() != 0 {
			t.Fatal("ancestor disabled tab accepted input")
		}
	}
}
func TestTabsCompositionNestedSiblingScopesAndPanelBeforeList(t *testing.T) {
	outer, inner, sibling := ui.NewSignal("a"), ui.NewSignal("x"), ui.NewSignal("one")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Padding(20), s.Gap(20)).Children(func() {
			nav.TabsRoot(outer, nav.TabsRootProps{Key: "outer"}, func() {
				nav.TabsContent("a", nav.TabsContentProps{}, func() {
					nav.TabsRoot(inner, nav.TabsRootProps{Key: "inner"}, func() {
						nav.TabsList(nav.TabsListProps{}, func() {
							nav.TabsTrigger("x", nav.TabsTriggerProps{Label: "Inner X"})
							nav.TabsTrigger("y", nav.TabsTriggerProps{Label: "Inner Y"})
						})
						nav.TabsContent("x", nav.TabsContentProps{}, func() { ui.Text("Inner X panel") })
						nav.TabsContent("y", nav.TabsContentProps{}, func() { ui.Text("Inner Y panel") })
					})
				})
				nav.TabsList(nav.TabsListProps{}, func() {
					nav.TabsTrigger("a", nav.TabsTriggerProps{Label: "Outer A"})
					nav.TabsTrigger("b", nav.TabsTriggerProps{Label: "Outer B"})
				})
				nav.TabsContent("b", nav.TabsContentProps{}, func() { ui.Text("Outer B panel") })
			})
			nav.TabsRoot(sibling, nav.TabsRootProps{Key: "sibling"}, func() {
				nav.TabsList(nav.TabsListProps{}, func() {
					nav.TabsTrigger("one", nav.TabsTriggerProps{Label: "Sibling One"})
					nav.TabsTrigger("two", nav.TabsTriggerProps{Label: "Sibling Two"})
				})
				nav.TabsContent("one", nav.TabsContentProps{}, func() { ui.Text("Sibling panel") })
			})
		})
	}, 620, 460, ui.TesterOptions{ReduceMotion: true})
	if !slices.Equal(tabsAccess(t, r, ui.RoleTab, "Outer A").Controls, []string{"Outer A"}) {
		t.Fatal("panel before list was not linked")
	}
	r.Click("Inner Y")
	if outer.Get() != "a" || inner.Get() != "y" || sibling.Get() != "one" || !r.HasText("Inner Y panel") {
		t.Fatal("nested scope selected another root")
	}
	r.Click("Sibling Two")
	r.Click("Outer B")
	if inner.Get() != "y" || sibling.Get() != "two" || !r.HasText("Outer B panel") {
		t.Fatal("scope restoration lost sibling or outer state")
	}
}

func TestTabsCompositionKeepMountedRetainsNativeEditor(t *testing.T) {
	value := ui.NewSignal("draft")
	var editor *ui.TextInputElement
	var draftMounts, settingsMounts, defaultBuilds int
	draft := ui.NewSignal("")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		nav.TabsRoot(value, nav.TabsRootProps{}, func() {
			nav.TabsContent("draft", nav.TabsContentProps{Label: "Draft panel", KeepMounted: true}, func() {
				editor = ui.TextInputBase(draft)
				editor.Label("Draft editor").Style(s.Width(s.Fill), s.Height(30))
				draftMounts++
			})
			nav.TabsContent("settings", nav.TabsContentProps{Label: "Settings panel", KeepMounted: true}, func() {
				ui.Button("Settings action")
			}).Style(s.Height(140))
			settingsMounts++
			nav.TabsContent("preview", nav.TabsContentProps{}, func() { defaultBuilds++ })
			nav.TabsList(nav.TabsListProps{Label: "Workspace"}, func() {
				nav.TabsTrigger("draft", nav.TabsTriggerProps{Label: "Draft"})
				nav.TabsTrigger("settings", nav.TabsTriggerProps{Label: "Settings"})
			})
		})
	}, 500, 250, ui.TesterOptions{ReduceMotion: true})
	if draftMounts != 1 || settingsMounts != 1 || defaultBuilds != 0 {
		t.Fatalf("initial builders: draft=%d settings=%d default=%d", draftMounts, settingsMounts, defaultBuilds)
	}
	if _, visible := r.AccessByRole(ui.RoleButton, "Settings action"); visible || len(tabsAccess(t, r, ui.RoleTab, "Settings").Controls) != 0 {
		t.Fatal("inactive settings panel remained exposed")
	}
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleTabPanel && node.Name != "Draft panel" {
			t.Fatalf("inactive panel remained in the accessibility tree: %+v", node)
		}
	}
	if tabsAccess(t, r, ui.RoleTabList, "Workspace").Bounds.Y >= 140 {
		t.Fatal("inactive settings panel occupied layout space")
	}
	if err := r.Click("Draft editor"); err != nil {
		t.Fatal(err)
	}
	r.Type("draft")
	r.Key(ui.Shift, ui.KeyLeft)
	value.Set("settings")
	r.Frame()
	settingsTab := tabsAccess(t, r, ui.RoleTab, "Settings")
	if !tabsAccess(t, r, ui.RoleTabPanel, "Settings panel").Focused || !slices.Equal(settingsTab.Controls, []string{"Settings panel"}) {
		t.Fatal("controlled selection did not move focus and the tab relation to the visible panel")
	}
	if _, visible := r.AccessByRole(ui.RoleTextField, "Draft editor"); visible {
		t.Fatal("inactive editor remained exposed")
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Settings action") {
		t.Fatal("keyboard traversal did not stay in the visible panel")
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	draftTab := tabsAccess(t, r, ui.RoleTab, "Draft")
	if !draftTab.Focused || !slices.Equal(draftTab.Controls, []string{"Draft panel"}) {
		t.Fatal("pointer activation did not restore the draft panel and keep focus on the clicked tab")
	}
	editor.Focus()
	r.Frame()
	start, end := editor.TextSelection()
	selection := string([]rune(draft.Peek())[start:end])
	if !r.Focused("Draft editor") || draft.Get() != "draft" || selection != "t" || draftMounts != 1 || settingsMounts != 1 {
		t.Fatalf("retained draft=%q selection=%q, draft mounts=%d settings mounts=%d", draft.Get(), selection, draftMounts, settingsMounts)
	}
	r.Key(ui.Cmd, ui.KeyZ)
	if draft.Get() != "" {
		t.Fatalf("editor lost its undo history on switching tabs: %q", draft.Get())
	}
}

func TestTabsCompositionIconLabelReorderAndIndicator(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "motion", true: "reduced"}[reduced], func(t *testing.T) {
			value := ui.NewSignal("home")
			order := []string{"home", "search"}
			labels := map[string]string{"home": "Home icon", "search": "Search icon"}
			r := ui.NewTesterWith(func() {
				theme.Apply()
				ui.Column().Style(s.Padding(20)).Children(func() {
					nav.TabsRoot(value, nav.TabsRootProps{}, func() {
						nav.TabsList(nav.TabsListProps{Variant: nav.TabsLine}, func() {
							for _, v := range order {
								icon := outlined.Home()
								if v == "search" {
									icon = outlined.Search()
								}
								nav.TabsTrigger(v, nav.TabsTriggerProps{Label: labels[v], Icon: icon, HideLabel: true})
							}
						})
						nav.TabsContent(value.Get(), nav.TabsContentProps{}, func() { ui.Text("Icon content") })
					})
				})
			}, 450, 200, ui.TesterOptions{ReduceMotion: reduced})
			if tabsAccess(t, r, ui.RoleTab, "Home icon").Bounds.W > 42 || tabsAccess(t, r, ui.RoleTab, "Search icon").Bounds.W > 42 {
				t.Fatalf("HideLabel painted its accessible label: %v", r.Texts())
			}
			r.Click("Search icon")
			if value.Get() != "search" || !tabsAccess(t, r, ui.RoleTab, "Search icon").Selected {
				t.Fatal("icon-only trigger had no usable native name")
			}
			if !reduced && !r.FrameRequested() {
				t.Fatal("composed indicator did not animate")
			}
			r.Advance(400 * time.Millisecond)
			if r.FrameRequested() {
				t.Fatal("composed indicator did not settle")
			}
			slices.Reverse(order)
			r.Frame()
			if !r.Focused("Search icon") || value.Get() != "search" {
				t.Fatal("keyed reorder lost focused semantic trigger")
			}
		})
	}
}
