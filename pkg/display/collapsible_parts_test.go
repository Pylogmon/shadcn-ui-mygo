package display_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// One native workflow composes the source Settings layout, a separate Order
// status and Accordion styling. It uses real native editors/disclosures rather
// than a second checkbox or a button simulating a disclosure.
func TestCollapsiblePartsIndependentLayoutAndScopedContent(t *testing.T) {
	open, disabled := ui.NewSignal(false), ui.NewSignal(false)
	values := [4]*ui.Signal[string]{ui.NewSignal("0"), ui.NewSignal("0"), ui.NewSignal("0"), ui.NewSignal("0")}
	scene, changes, builds := ui.NewSignal("settings"), 0, 0
	var escaped *display.CollapsibleScope
	var detail *ui.TextInputElement
	selection := func() [2]int { a, b := detail.TextSelection(); return [2]int{a, b} }
	var declaredTokens, builtTokens theme.Tokens
	var declaredFonts, builtFonts theme.FontRoles
	var declaredMenu, builtMenu theme.MenuSnapshot
	var builtDirection ui.Direction
	local, localDark := theme.Preset("rose", false), theme.Preset("rose", true)
	local.FontSize = 17
	first, second, legacyOpen := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	accordionCallbacks := 0
	r := ui.NewTester(func() {
		theme.Scope(theme.Light()).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20), style.Gap(12)).Children(func() {
			ui.DynamicOn(scene.Get, func(name string) {
				switch name {
				case "settings":
					display.CollapsibleRoot(open, display.CollapsibleRootProps{Label: "Radius settings", KeepMounted: true, DisabledSource: disabled.Get, OnOpenChange: func(bool) { changes++ }}, func(s *display.CollapsibleScope) {
						escaped = s
						ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Start)).Children(func() {
							theme.FontScope(theme.FontRoles{Body: "serif", Heading: "monospace"}).Style(style.Grow(1), style.MinWidth(0)).Children(func() {
								theme.MenuScope(local, theme.MenuOptions{Color: theme.MenuInverted, Accent: theme.MenuBold, InvertedTokens: localDark}).Children(func() {
									ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Font("monospace"), style.FontSize(23), style.TextColor(style.RGB(173, 34, 105))).Direction(ui.RightToLeft).Children(func() {
										ui.Text("MWMW 123").Label("Inheritance reference").Style(style.AlignSelf(style.Start))
										ui.Box().Style(style.Width(style.Fill), style.Columns(style.Repeat(2, style.Fr(1))), style.Gap(8)).Children(func() {
											control.Input(values[0], control.InputProps{Label: "Radius X"})
											control.Input(values[1], control.InputProps{Label: "Radius Y"})
											declaredTokens, declaredFonts, declaredMenu = *theme.TokensOf(), theme.FontsOf(), theme.MenuOf()
											before := builds
											parts := s.Content(display.CollapsibleContentProps{Label: "Radius detail panel"}, func() {
												child := ui.Current()
												builds++
												builtTokens, builtFonts, builtMenu, builtDirection = *theme.TokensOf(), theme.FontsOf(), theme.MenuOf(), child.Direction()
												control.Input(values[2], control.InputProps{Label: "Radius X detail", Editor: &detail})
												control.Input(values[3], control.InputProps{Label: "Radius Y detail"})
												ui.Column().Style(style.ColumnSpan(2), style.Align(style.Start)).Children(func() {
													ui.Text("MWMW 123").Label("Deferred inheritance")
												})
											})
											parts.Root.Style(style.ColumnSpan(2))
											parts.Content.Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Gap(8))
											if builds != before {
												t.Fatal("Content executed before the later Trigger")
											}
										})
									})
								})
							})
							s.Trigger(display.CollapsibleTriggerProps{Label: "Expand radius settings", Style: func(tr ui.Element) {
								control.StyleButton(tr, "", control.ButtonProps{Variant: control.Outline, Size: control.IconSmall})
							}}, func() { ui.Text("+").AccessHidden(true) })
						})
					})
				case "order":
					display.CollapsibleRoot(open, display.CollapsibleRootProps{Label: "Order #4189"}, func(s *display.CollapsibleScope) {
						ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
							ui.Text("Order #4189")
							s.Trigger(display.CollapsibleTriggerProps{Label: "Toggle order details"}, nil)
						})
						ui.Text("Status: Shipped")
						s.Content(display.CollapsibleContentProps{}, func() { ui.Text("100 Market St, San Francisco") })
					})
				case "accordion":
					display.Accordion(display.AccordionProps{Single: true, Items: []display.AccordionItem{
						{Key: "one", Title: "Styled first", Open: first, Content: func() { ui.Text("Styled body text") }},
						{Key: "two", Title: "Styled second", Open: second},
					}, StyleItem: func(parts display.AccordionItemParts) {
						accordionCallbacks++
						parts.Trigger.Style(style.Padding(0, 16, 0, 16))
						if parts.Content.Valid() {
							parts.Content.Style(style.Padding(0, 16, 0, 16))
						}
					}}).Style(style.BorderWidth(1), style.BorderColor(theme.TokensOf().Border))
				case "legacy":
					display.Collapsible("Legacy details", legacyOpen, func() {
						ui.Box().Style(style.Width(style.Fill), style.Height(120))
					})
				}
			})
		})
	}, 560, 600)
	access := func(role ui.AccessRole, name string) ui.AccessInfo {
		t.Helper()
		a, ok := r.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing native %v %q", role, name)
		}
		return a
	}
	click := func(name string) {
		t.Helper()
		if err := r.Click(name); err != nil {
			t.Fatal(err)
		}
		r.Frame()
	}
	if builds != 0 {
		t.Fatal("initially closed content was eagerly mounted")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Radius X detail"); ok {
		t.Fatal("initially closed editor was accessible")
	}
	if access(ui.RoleTextField, "Radius X").Bounds.H < 30 || access(ui.RoleTextField, "Radius Y").Bounds.H < 30 {
		t.Fatal("always-visible editors were compressed into the trigger")
	}
	click("Radius X")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("12")
	click("Expand radius settings")
	r.Advance(100 * time.Millisecond)
	enteringHeight := access(ui.RoleRegion, "Radius detail panel").Bounds.H
	r.Advance(150 * time.Millisecond)
	if full := access(ui.RoleRegion, "Radius detail panel").Bounds.H; enteringHeight <= 0 || enteringHeight >= full {
		t.Fatalf("native disclosure skipped its measured intermediate height: %.2f -> %.2f", enteringHeight, full)
	}
	if !open.Peek() || changes != 1 || values[0].Peek() != "12" || builds == 0 {
		t.Fatal("independent native trigger did not preserve/edit the two visible inputs")
	}
	if declaredTokens != builtTokens || declaredFonts != builtFonts || declaredMenu != builtMenu || builtDirection != ui.RightToLeft {
		t.Fatal("deferred content lost its declaration's current theme/font/menu/direction")
	}
	ref, deferred := access(ui.RoleText, "Inheritance reference"), access(ui.RoleText, "Deferred inheritance")
	if math.Abs(float64(ref.Bounds.W-deferred.Bounds.W)) > .1 || math.Abs(float64(ref.Bounds.H-deferred.Bounds.H)) > .1 {
		t.Fatalf("theme reentry replaced ordinary fluent text inheritance: %v vs %v", ref.Bounds, deferred.Bounds)
	}
	trigger := access(ui.RoleDisclosure, "Expand radius settings")
	if len(trigger.Controls) != 1 || trigger.Controls[0] != "Radius detail panel" {
		t.Fatalf("native trigger did not control its independent panel: %+v", trigger.Controls)
	}
	click("Radius X detail")
	r.Key(ui.Cmd, ui.KeyA)
	r.Type("1234")
	r.Key(ui.Shift, ui.KeyLeft)
	beforeSelection := selection()
	click("Expand radius settings")
	if open.Peek() || changes != 2 {
		t.Fatal("native close was not reported exactly once")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Radius X detail"); ok {
		t.Fatal("closing content was not immediately excluded from AX")
	}
	r.Advance(250 * time.Millisecond)
	if !r.Focused("Expand radius settings") || r.FrameRequested() {
		t.Fatal("closed retained content lost trigger focus or scheduled idle frames")
	}
	click("Expand radius settings")
	r.Advance(250 * time.Millisecond)
	if values[2].Peek() != "1234" || selection() != beforeSelection {
		t.Fatalf("reopening discarded the real editor draft/selection: %q %v vs %v", values[2].Peek(), selection(), beforeSelection)
	}
	disabled.Set(true)
	r.Frame()
	blocked := access(ui.RoleDisclosure, "Expand radius settings").Bounds
	r.ClickAt(ui.Point{X: blocked.X + blocked.W/2, Y: blocked.Y + blocked.H/2})
	if !open.Peek() || changes != 3 {
		t.Fatal("disabled trigger changed the disclosure")
	}
	disabled.Set(false)
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	open.Set(false)
	r.Frame()
	if access(ui.RoleTextField, "Radius X").Value != "12" || r.FrameRequested() {
		t.Fatal("reduced external close changed the always-visible input or stayed animated")
	}
	scene.Set("order")
	r.Frame()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("a retained scope stayed usable after removing the disclosure")
			}
		}()
		escaped.Open()
	}()
	if !r.HasText("Status: Shipped") || r.HasText("100 Market St, San Francisco") {
		t.Fatal("order status was hidden inside the closed panel")
	}
	click("Toggle order details")
	if !r.HasText("Status: Shipped") || !r.HasText("100 Market St, San Francisco") {
		t.Fatal("order content did not open independently of its status")
	}
	scene.Set("accordion")
	r.Frame()
	a, text := access(ui.RoleDisclosure, "Styled first"), access(ui.RoleText, "Styled body text")
	if math.Abs(float64(text.Bounds.X-a.Bounds.X-16)) > .1 || accordionCallbacks < 2 {
		t.Fatalf("current Accordion item style did not reach the actual panel: %v vs %v", text.Bounds, a.Bounds)
	}
	click("Styled first")
	r.Key(0, ui.KeyDown)
	if !r.Focused("Styled second") {
		t.Fatal("styling the items split native Accordion header navigation")
	}
	// The compatibility entry uses the same height measurement boundary. Its
	// first lazy opening must animate too, rather than wait for an unclipped Draw.
	r.SetPreferences(ui.Preferences{})
	scene.Set("legacy")
	r.Frame()
	click("Legacy details")
	r.Advance(100 * time.Millisecond)
	legacyMiddle := access(ui.RoleRegion, "Legacy details").Bounds.H
	r.Advance(150 * time.Millisecond)
	if full := access(ui.RoleRegion, "Legacy details").Bounds.H; legacyMiddle <= 0 || legacyMiddle >= full {
		t.Fatalf("legacy lazy disclosure skipped intermediate height: %.2f -> %.2f", legacyMiddle, full)
	}
}
