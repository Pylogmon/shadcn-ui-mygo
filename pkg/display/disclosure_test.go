package display

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func disclosureAccess(t *testing.T, r *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleDisclosure && strings.HasPrefix(info.Name, label) {
			return info
		}
	}
	t.Fatalf("missing disclosure %q: %+v", label, r.AccessAll())
	return ui.AccessInfo{}
}

func TestAccordionSkipsDisabledHeaderAndReportsChanges(t *testing.T) {
	first, unavailable, last := false, false, false
	changes := 0
	r := displayTester(func(c *ui.Context) {
		if Accordion(c, AccordionProps{Items: []AccordionItem{
			{Key: "first", Title: "First", Open: &first},
			{Key: "off", Title: "Unavailable", Open: &unavailable, Disabled: true},
			{Key: "last", Title: "Last", Open: &last},
		}}).Changed() {
			changes++
		}
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyDown)
	if !disclosureAccess(t, r, "Last").Focused {
		t.Fatal("Down did not skip the disabled header")
	}
	r.Key(0, ui.KeySpace)
	if !last || changes != 1 {
		t.Fatalf("activation last=%v changes=%d", last, changes)
	}
	r.Frame()
	if changes != 1 {
		t.Fatal("activation reported more than once")
	}
}

func TestAccordionTabOnlyKeepsDisabledHeadersReachable(t *testing.T) {
	keys := []string{"first"}
	groupDisabled := false
	proposals, changes, disabledTriggerChanges := 0, 0, 0
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{
			OpenKeys: &keys, Single: true, TabOnly: true, Loop: true, Disabled: groupDisabled,
			Items: []AccordionItem{
				{Key: "first", Title: "First", Content: func() { ui.Button(c, "Panel action") }},
				{Key: "off", Title: "Unavailable", Description: "Requires a paid plan", Disabled: true},
				{Key: "last", Title: "Last"},
			},
			OnBeforeChange: func([]string) bool { proposals++; return true },
			OnChange:       func([]string) { changes++ },
			StyleItem: func(_ *ui.Context, parts AccordionItemParts) {
				if parts.Key == "off" && parts.Trigger.Changed() {
					disabledTriggerChanges++
				}
			},
		})
	})
	r.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd} {
		r.Key(0, key)
		if !disclosureAccess(t, r, "First").Focused {
			t.Fatalf("%v moved focus in TabOnly mode", key)
		}
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Panel action") {
		t.Fatal("open panel action was skipped in document order")
	}
	r.Key(0, ui.KeyTab)
	unavailable := disclosureAccess(t, r, "Unavailable")
	if !unavailable.Disabled || !unavailable.Focusable || !unavailable.Focused || unavailable.Description != "Requires a paid plan" {
		t.Fatalf("disabled header was not reachable and described: %+v", unavailable)
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeySpace)
	r.Key(0, ui.KeyTab)
	if !disclosureAccess(t, r, "Last").Focused {
		t.Fatal("Tab could not leave the unavailable header")
	}
	r.Key(ui.Shift, ui.KeyTab)
	if !disclosureAccess(t, r, "Unavailable").Focused {
		t.Fatal("Shift+Tab skipped the unavailable header")
	}
	r.Key(0, ui.KeyTab)
	r.ClickAt(unavailable.Bounds.X+8, unavailable.Bounds.Y+unavailable.Bounds.H/2)
	if disclosureAccess(t, r, "Unavailable").Focused || proposals != 0 || changes != 0 || disabledTriggerChanges != 0 || !slices.Equal(keys, []string{"first"}) {
		t.Fatalf("unavailable header accepted input: keys=%v proposals=%d changes=%d trigger changes=%d", keys, proposals, changes, disabledTriggerChanges)
	}
	if err := r.Click("Last"); err != nil {
		t.Fatal(err)
	}
	if proposals != 1 || changes != 1 || !slices.Equal(keys, []string{"last"}) {
		t.Fatalf("enabled header did not commit: keys=%v proposals=%d changes=%d", keys, proposals, changes)
	}
	groupDisabled = true
	r.Frame()
	last := disclosureAccess(t, r, "Last")
	if !last.Disabled || !last.Expanded || !last.Focused {
		t.Fatalf("disabling the group changed the section or its focus: %+v", last)
	}
	r.Key(0, ui.KeyEnter)
	if proposals != 1 || changes != 1 || !slices.Equal(keys, []string{"last"}) {
		t.Fatal("a disabled group allowed a focused header to close")
	}
}

func TestAccordionChevronFollowsExpandedStateDuringPanelMotion(t *testing.T) {
	open := false
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{Items: []AccordionItem{{Title: "Details", Open: &open, Content: func() {
			ui.Text(c, "Panel content")
		}}}})
	})
	icon := func() [12 * 12]color.RGBA {
		bounds := disclosureAccess(t, r, "Details").Bounds
		x, y := int(bounds.X+bounds.W)-14, int(bounds.Y+bounds.H/2)-6
		frame := r.Image()
		var pixels [12 * 12]color.RGBA
		for i := range pixels {
			pixels[i] = frame.RGBAAt(x+i%12, y+i/12)
		}
		return pixels
	}
	r.Key(0, ui.KeyTab)
	closedIcon := icon()
	r.Key(0, ui.KeySpace)
	openingIcon := icon()
	r.Advance(80 * time.Millisecond)
	openingPanel, ok := r.AccessByRole(ui.RoleRegion, "Details")
	midwayIcon := icon()
	r.Advance(160 * time.Millisecond)
	openedPanel, settled := r.AccessByRole(ui.RoleRegion, "Details")
	if !ok || !settled || openingPanel.Bounds.H <= 0 || openingPanel.Bounds.H >= openedPanel.Bounds.H {
		t.Fatalf("panel height did not animate: midway=%v settled=%v", openingPanel.Bounds.H, openedPanel.Bounds.H)
	}
	openedIcon := icon()
	if openedIcon == closedIcon || openingIcon != openedIcon || midwayIcon != openedIcon {
		t.Fatal("chevron should point up throughout the opening animation")
	}
	r.Key(0, ui.KeySpace)
	if icon() != closedIcon {
		t.Fatal("chevron should point down as soon as closing begins")
	}
}

func TestAccordionPanelFollowsSourceHeightCurve(t *testing.T) {
	open := false
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{
			Items: []AccordionItem{{Title: "Details", Open: &open, Content: func() { ui.Box(c).Height(120) }}},
		})
		ui.Text(c, "After accordion")
	})
	marker := func() float32 {
		t.Helper()
		if b, ok := r.Find("After accordion"); ok {
			return b.Y
		}
		t.Fatal("missing item below the accordion")
		return 0
	}
	closed := marker()
	open = true
	r.Frame()
	var opening [3]float32
	for i := range opening {
		r.Advance(50 * time.Millisecond)
		opening[i] = marker() - closed
	}
	r.Advance(50 * time.Millisecond)
	height := marker() - closed
	if height < 120 {
		t.Fatalf("fully open panel height=%g", height)
	}
	open = false
	r.Frame()
	for i, want := range []float32{.378138, .684643, .906535} {
		r.Advance(50 * time.Millisecond)
		actualOpen, actualClose := opening[i]/height, (marker()-closed)/height
		if math.Abs(float64(actualOpen-want)) > .012 || math.Abs(float64(actualClose-(1-want))) > .012 {
			t.Errorf("at %dms, open/close fractions = %.4f/%.4f, want %.4f/%.4f",
				(i+1)*50, actualOpen, actualClose, want, 1-want)
		}
	}
	r.Advance(50 * time.Millisecond)
	if marker() != closed {
		t.Fatalf("after 200ms the panel changed the following item: y=%g, closed=%g", marker(), closed)
	}
	r.Advance(35 * time.Millisecond)
	if r.FramePending() {
		t.Fatal("closed accordion left frames running")
	}
	open = true
	r.Frame()
	r.Advance(50 * time.Millisecond)
	partial := marker()
	open = false
	r.Frame()
	if marker() != partial {
		t.Fatal("reversing the animation jumped the visible height")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if marker() != closed || r.FramePending() {
		t.Fatal("enabling reduced motion did not settle the current close")
	}
}

func TestAccordionCustomTriggerUsesOneNativeTarget(t *testing.T) {
	open, disabled := false, false
	activated := 0
	var visual ui.Rect
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{TabOnly: true, Items: []AccordionItem{{
			Title: "Details", Open: &open, Disabled: disabled,
			Trigger: func(child *ui.Context) {
				ui.Button(child, "Visual label").OnClick(func() { activated++ }).Draw(func(_ *ui.Painter, bounds ui.Rect) { visual = bounds })
			},
			Content: func() { ui.Button(c, "Panel action") },
		}}})
		ui.Button(c, "Following control")
	})
	if _, ok := r.AccessByRole(ui.RoleButton, "Visual label"); ok {
		t.Error("visual label exposed another accessible target")
	}
	r.ClickAt(visual.X+visual.W/2, visual.Y+visual.H/2)
	if !open || activated != 0 || !disclosureAccess(t, r, "Details").Focused {
		t.Errorf("click did not belong to the disclosure: open=%t nested clicks=%d", open, activated)
	}
	r.Key(0, ui.KeyTab)
	if !r.Focused("Panel action") {
		t.Error("Tab didn't go directly from the disclosure to its panel")
	}
	disabled = true
	r.Frame()
	r.ClickAt(visual.X+visual.W/2, visual.Y+visual.H/2)
	if !open || activated != 0 {
		t.Errorf("disabled visual accepted pointer input: open=%t nested clicks=%d", open, activated)
	}
}

func TestDisclosurePanelAssociationAndClosedContentIsInert(t *testing.T) {
	open := true
	value := ""
	r := displayTester(func(c *ui.Context) {
		Collapsible(c, "Details", &open, func() { ui.TextInput(c, &value).Label("Secret").AutoFocus() })
	})
	trigger := disclosureAccess(t, r, "Details")
	if len(trigger.Controls) == 0 {
		t.Fatal("disclosure has no controlled panel association")
	}
	open = false
	r.Frame()
	if _, ok := r.AccessByRole(ui.RoleTextField, "Secret"); ok {
		t.Fatal("closing panel still exposes an interactive editor")
	}
	if !disclosureAccess(t, r, "Details").Focused {
		t.Fatal("closing focused content did not return focus to trigger")
	}
	r.Advance(time.Second)
	if r.FramePending() {
		t.Fatal("closed disclosure has pending idle frames")
	}
}

func TestAccordionSingleKeyIdentityAndHeadingVariants(t *testing.T) {
	first, second, disabled := true, false, false
	items := []AccordionItem{
		{Key: "first", Title: "First", Open: &first, Content: func() {}},
		{Key: "second", Title: "Second", Open: &second},
		{Key: "off", Title: "Disabled", Open: &disabled, Disabled: true},
	}
	var events [][]string
	r := displayTester(func(c *ui.Context) {
		Accordion(c, AccordionProps{Items: items, Single: true, Bordered: true, HeadingLevel: 2, Loop: true,
			OnChange: func(keys []string) { events = append(events, slices.Clone(keys)) }})
	})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeySpace)
	if first || !second || len(events) != 1 || !slices.Equal(events[0], []string{"second"}) {
		t.Fatalf("single commit first=%v second=%v events=%v", first, second, events)
	}
	// Reordering with the same stable keys must retain the focused section.
	items[0], items[1] = items[1], items[0]
	r.Frame()
	if !disclosureAccess(t, r, "Second").Focused {
		t.Fatal("reordering lost stable header focus")
	}
	r.Key(0, ui.KeyUp)
	if !disclosureAccess(t, r, "First").Focused {
		t.Fatal("loop did not skip the disabled last header")
	}
	headings := 0
	for _, info := range r.AccessAll() {
		if info.Role == ui.RoleHeading {
			headings++
			if info.Level != 2 {
				t.Fatalf("heading level=%d", info.Level)
			}
		}
	}
	if headings != 3 {
		t.Fatalf("heading count=%d", headings)
	}
	first, second = true, true
	r.Frame()
	if !first || second || len(events) != 1 {
		t.Fatal("external controlled normalization did not prefer the newly opened section or reported a user event")
	}
}

func TestCollapsibleRetainedContentCustomTriggerAndDisabled(t *testing.T) {
	open, disabled, created, changes := false, false, 0, 0
	r := displayTester(func(c *ui.Context) {
		if CollapsibleWith(c, &open, CollapsibleProps{Label: "Options", KeepMounted: true, Disabled: disabled,
			Trigger: func(tr ui.Element) { tr.Size(120, 32).Children(func() { ui.Text(c, "Show options") }) },
			Content: func() {
				e := ui.Column(c)
				n := ui.Local(e, "counter", func() int { created++; return 0 })
				e.Children(func() {
					if ui.Button(c, "Increment").Clicked() {
						*n++
					}
					ui.Textf(c, "Count %d", *n)
				})
			}, OnOpenChange: func(bool) { changes++ }}).Changed() && changes == 0 {
			t.Fatal("Changed and OnOpenChange disagreed")
		}
	})
	if _, ok := r.AccessByRole(ui.RoleButton, "Increment"); ok {
		t.Fatal("retained closed content is accessible")
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	r.Advance(300 * time.Millisecond)
	if err := r.Click("Increment"); err != nil {
		t.Fatal(err)
	}
	if !r.HasText("Count 1") {
		t.Fatal("retained content did not receive its own input")
	}
	open = false
	r.Frame()
	r.Advance(300 * time.Millisecond)
	open = true
	r.Frame()
	r.Advance(300 * time.Millisecond)
	if created != 1 || !r.HasText("Count 1") || changes != 1 {
		t.Fatalf("local state remounted or external value reported changes: created=%d changes=%d", created, changes)
	}
	disabled = true
	r.Frame()
	info := disclosureAccess(t, r, "Options")
	r.ClickAt(info.Bounds.X+5, info.Bounds.Y+5)
	if !open || !disclosureAccess(t, r, "Options").Disabled || changes != 1 {
		t.Fatal("disabled custom disclosure still toggled")
	}
}

func TestDisclosureAnimationReversalAndReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(map[bool]string{false: "animated", true: "reduced"}[reduced], func(t *testing.T) {
			open := true
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					Collapsible(c, "Details", &open, func() { ui.Box(c).Height(120).FillWidth().Background(ui.RGB(230, 0, 0)) })
					ui.Text(c, "Following content")
				})
			}, 360, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			marker := func() float32 {
				b, ok := r.Find("Following content")
				if !ok {
					t.Fatal("following marker missing")
				}
				return b.Y
			}
			start := marker()
			open = false
			r.Frame()
			if reduced {
				if marker() >= start-100 || r.FramePending() {
					t.Fatal("reduced disclosure did not close immediately and settle")
				}
				return
			}
			r.Advance(80 * time.Millisecond)
			// Sample at the exact current time before retargeting; Advance's
			// last refresh can precede its final timestamp by a fraction frame.
			r.Frame()
			middle := marker()
			if middle >= start || middle <= start-136 {
				t.Fatalf("no actual closing layout: start=%v middle=%v", start, middle)
			}
			open = true
			r.Frame()
			if math.Abs(float64(marker()-middle)) > 1 {
				t.Fatalf("reversal jumped: before=%v after=%v", middle, marker())
			}
			r.Advance(80 * time.Millisecond)
			if marker() <= middle {
				t.Fatal("reversal did not grow back toward the open height")
			}
			r.Advance(500 * time.Millisecond)
			if math.Abs(float64(marker()-start)) > 1 || r.FramePending() {
				t.Fatal("disclosure did not settle on its original layout")
			}
		})
	}
}

func TestReducedDisclosureRestoresOnlyItsOwnContentFocus(t *testing.T) {
	open, value := true, ""
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).FillWidth().Children(func() {
			Collapsible(c, "Details", &open, func() { ui.TextInput(c, &value).Label("Editor").AutoFocus() })
			ui.Button(c, "Other action")
		})
	}, 360, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !r.Focused("Editor") {
		t.Fatal("initial editor is not focused")
	}
	open = false
	r.Frame()
	if !r.Focused("Details") {
		t.Fatal("instant removal stranded content focus")
	}
	open = true
	r.Frame()
	if err := r.Click("Other action"); err != nil {
		t.Fatal(err)
	}
	open = false
	r.Frame()
	if !r.Focused("Other action") {
		t.Fatal("closure stole another control's focus")
	}
}

func TestCollapsibleDisabledTriggerKeepsItsTabStop(t *testing.T) {
	for _, mode := range []string{"legacy", "root", "trigger"} {
		t.Run(mode, func(t *testing.T) {
			open, proposals := false, 0
			guard := func(bool) bool { proposals++; return true }
			r := displayTester(func(c *ui.Context) {
				ui.Button(c, "Before details")
				if mode == "legacy" {
					CollapsibleWith(c, &open, CollapsibleProps{Label: "Details", Disabled: true, OnBeforeOpenChange: guard})
				} else {
					CollapsibleRoot(c, &open, CollapsibleRootProps{Label: "Details", Disabled: mode == "root", OnBeforeOpenChange: guard}, func(s *CollapsibleScope) {
						s.Trigger(c, CollapsibleTriggerProps{Disabled: mode == "trigger"}, nil)
					})
				}
				ui.Button(c, "After details")
			})
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyTab)
			tr := disclosureAccess(t, r, "Details")
			if !tr.Disabled || !tr.Focusable || !tr.Focused {
				t.Errorf("disabled disclosure has disabled=%t focusable=%t focused=%t", tr.Disabled, tr.Focusable, tr.Focused)
			}
			r.Key(0, ui.KeyEnter)
			r.Key(0, ui.KeySpace)
			r.Key(0, ui.KeyTab)
			if !r.Focused("After details") {
				t.Error("Tab did not leave the disabled trigger")
			}
			r.ClickAt(tr.Bounds.X+8, tr.Bounds.Y+tr.Bounds.H/2)
			if open || proposals != 0 || disclosureAccess(t, r, "Details").Focused {
				t.Errorf("disabled trigger accepted input: open=%t proposals=%d", open, proposals)
			}
		})
	}
}

func TestCollapsibleNotifiesAfterPanelStateAndFullyClosedLayoutAgree(t *testing.T) {
	for _, compound := range []bool{false, true} {
		t.Run(map[bool]string{false: "legacy", true: "compound"}[compound], func(t *testing.T) {
			open, panelEnabled := false, false
			mounts, changes := 0, 0
			body := func(c *ui.Context) {
				box := ui.Box(c).Height(60)
				panelEnabled = !box.IsDisabled()
				ui.Local(box, "panel mount", func() bool { mounts++; return true })
			}
			onChange := func(next bool) {
				changes++
				if next != open || next != panelEnabled {
					t.Errorf("committed %t before the panel was ready: bound=%t panel=%t", next, open, panelEnabled)
				}
			}
			r := ui.NewTesterWith(func(c *ui.Context) {
				panelEnabled = false
				ui.Column(c).FillWidth().Children(func() {
					if compound {
						CollapsibleRoot(c, &open, CollapsibleRootProps{Label: "Details", KeepMounted: true, OnOpenChange: onChange}, func(s *CollapsibleScope) {
							s.Content(c, CollapsibleContentProps{}, body)
							s.Trigger(c, CollapsibleTriggerProps{}, nil)
						}).Gap(12)
					} else {
						CollapsibleWith(c, &open, CollapsibleProps{Label: "Details", KeepMounted: true, OnOpenChange: onChange, Content: func() { body(c) }}).Gap(12)
					}
					ui.Text(c, "After details")
				})
			}, 260, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			marker := func() float32 {
				b, ok := r.Find("After details")
				if !ok {
					t.Fatal("missing following text")
				}
				return b.Y
			}
			closed := marker()
			r.Key(0, ui.KeyTab)
			r.Key(0, ui.KeyEnter)
			if !open || marker() < closed+60 {
				t.Fatal("opening did not make room for the panel")
			}
			r.Key(0, ui.KeySpace)
			if open || marker() != closed || changes != 2 || mounts != 1 || r.FramePending() {
				t.Errorf("closed height=%v want %v (open=%t changes=%d mounts=%d pending=%t)", marker(), closed, open, changes, mounts, r.FramePending())
			}
		})
	}
}

func TestClosedRetainedDisclosureDoesNotStealInitialFocus(t *testing.T) {
	open, value := false, ""
	r := displayTester(func(c *ui.Context) {
		ui.Button(c, "Outside").AutoFocus()
		CollapsibleWith(c, &open, CollapsibleProps{Label: "Details", KeepMounted: true, Content: func() {
			ui.TextInput(c, &value).Label("Hidden editor").AutoFocus()
		}})
	})
	if !r.Focused("Outside") {
		t.Fatal("retained closed content captured initial focus")
	}
	r.Type("unexpected")
	if value != "" {
		t.Fatal("closed retained editor accepted keyboard input")
	}
	open = true
	r.Frame()
	r.Advance(300 * time.Millisecond)
	if _, ok := r.AccessByRole(ui.RoleTextField, "Hidden editor"); !ok {
		t.Fatal("retained editor did not become accessible on opening")
	}
}

func TestDisclosureMountClosedRetainsEditorThroughFirstAnimation(t *testing.T) {
	for _, kind := range []string{"accordion", "collapsible", "compound"} {
		t.Run(kind, func(t *testing.T) {
			var open bool
			var draft string
			var editor ui.Handle
			var mounts, anchor, caret int
			body := func(c *ui.Context) {
				input := ui.TextInput(c, &draft).Label("Retained editor").Bind(&editor)
				ui.Local(input, "mount", func() bool { mounts++; return true })
				anchor, caret = input.TextSelection()
				ui.Box(c).Height(74)
			}
			r := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Gap(8).Children(func() {
					ui.Button(c, "Before details").AutoFocus()
					switch kind {
					case "accordion":
						Accordion(c, AccordionProps{MountClosed: true, Items: []AccordionItem{
							{Key: "details", Title: "Details", Open: &open, Content: func() { body(c) }},
						}})
					case "collapsible":
						CollapsibleWith(c, &open, CollapsibleProps{Label: "Details", MountClosed: true, Content: func() { body(c) }})
					case "compound":
						CollapsibleRoot(c, &open, CollapsibleRootProps{Label: "Details"}, func(s *CollapsibleScope) {
							s.Content(c, CollapsibleContentProps{MountClosed: true}, body)
							s.Trigger(c, CollapsibleTriggerProps{}, nil)
						})
					}
					ui.Button(c, "After details")
				})
			}, 400, 360)
			marker := func() float32 {
				t.Helper()
				b, ok := r.Find("After details")
				if !ok {
					t.Fatal("missing following button")
				}
				return b.Y
			}
			closedY := marker()
			initialEditor := editor
			if mounts != 1 || editor == (ui.Handle{}) || !r.Focused("Before details") {
				t.Fatal("initial hidden mount lost the outside focus or did not bind the editor")
			}
			if _, ok := r.AccessByRole(ui.RoleTextField, "Retained editor"); ok || len(disclosureAccess(t, r, "Details").Controls) != 0 {
				t.Fatal("initially hidden editor appeared in the accessibility tree")
			}
			r.Key(0, ui.KeyTab)
			if !disclosureAccess(t, r, "Details").Focused {
				t.Fatal("closed panel intercepted Tab")
			}
			r.Key(0, ui.KeyTab)
			if !r.Focused("After details") {
				t.Fatal("closed panel intercepted Tab after its trigger")
			}
			open = true
			r.Frame()
			r.Advance(80 * time.Millisecond)
			partialY := marker()
			r.Advance(200 * time.Millisecond)
			if partialY <= closedY || partialY >= marker() || len(disclosureAccess(t, r, "Details").Controls) != 1 {
				t.Fatal("the initial hidden mount did not animate into a visible controlled panel")
			}
			if err := r.Click("Retained editor"); err != nil {
				t.Fatal(err)
			}
			r.Type("draft")
			r.Key(ui.Shift, ui.KeyLeft)
			open = false
			r.Frame()
			if _, ok := r.AccessByRole(ui.RoleTextField, "Retained editor"); ok || !disclosureAccess(t, r, "Details").Focused {
				t.Fatal("closing kept the editor exposed or failed to return focus to the disclosure")
			}
			r.Advance(300 * time.Millisecond)
			if marker() != closedY {
				t.Fatal("fully closed content occupied layout space")
			}
			open = true
			r.Frame()
			r.Advance(300 * time.Millisecond)
			if mounts != 1 || editor != initialEditor || draft != "draft" || min(anchor, caret) != 4 || max(anchor, caret) != 5 {
				t.Fatalf("mounts=%d draft=%q selection=%d/%d", mounts, draft, anchor, caret)
			}
			editor.Focus()
			r.Frame()
			r.Key(ui.Cmd, ui.KeyZ)
			if draft != "" {
				t.Fatal("reopening lost the native undo record")
			}
		})
	}
}

func TestAccordionMountClosedItemsOverrideRoot(t *testing.T) {
	open := []string{}
	mountClosed, lazy := true, false
	rootMountClosed := true
	mounts := map[string]int{}
	r := displayTester(func(c *ui.Context) {
		item := func(key string, override *bool) AccordionItem {
			return AccordionItem{Key: key, Title: key, MountClosed: override, Content: func() {
				ui.Local(ui.Box(c), "mount", func() bool { mounts[key]++; return true })
			}}
		}
		Accordion(c, AccordionProps{OpenKeys: &open, MountClosed: rootMountClosed, Items: []AccordionItem{
			item("inherited", nil), item("override lazy", &lazy), item("override eager", &mountClosed),
		}})
	})
	if mounts["inherited"] != 1 || mounts["override lazy"] != 0 || mounts["override eager"] != 1 {
		t.Fatalf("unexpected initial mounts: %v", mounts)
	}
	rootMountClosed = false
	r.Frame()
	rootMountClosed = true
	r.Frame()
	if mounts["inherited"] != 2 || mounts["override lazy"] != 0 || mounts["override eager"] != 1 {
		t.Fatalf("item overrides did not survive root changes: %v", mounts)
	}
}

func TestCollapsibleCanRejectUserOpenAndClose(t *testing.T) {
	for _, mode := range []string{"legacy", "compound"} {
		t.Run(mode, func(t *testing.T) {
			var open, allow, disabled bool
			var proposed, committed []bool
			var changes, mounts int
			before := func(next bool) bool {
				if open == next {
					t.Fatal("guard observed the proposal already committed")
				}
				proposed = append(proposed, next)
				return allow
			}
			onChange := func(next bool) { committed = append(committed, next) }
			body := func(c *ui.Context) {
				e := ui.Box(c).Height(120).Label("Details body").Role(ui.RoleGroup)
				ui.Local(e, "mount", func() bool { mounts++; return true })
			}
			r := ui.NewTester(func(c *ui.Context) {
				var root ui.Element
				if mode == "legacy" {
					root = CollapsibleWith(c, &open, CollapsibleProps{
						Label: "Details", Disabled: disabled, KeepMounted: true,
						OnBeforeOpenChange: before, OnOpenChange: onChange,
						Content: func() { body(c) },
					})
				} else {
					root = CollapsibleRoot(c, &open, CollapsibleRootProps{
						Label: "Details", Disabled: disabled, KeepMounted: true,
						OnBeforeOpenChange: before, OnOpenChange: onChange,
					}, func(scope *CollapsibleScope) {
						scope.Content(c, CollapsibleContentProps{}, body)
						scope.Trigger(c, CollapsibleTriggerProps{}, nil)
					})
				}
				if root.Changed() {
					changes++
				}
			}, 420, 380)
			if err := r.Click("Details"); err != nil {
				t.Fatal(err)
			}
			r.Advance(250 * time.Millisecond)
			if open || disclosureAccess(t, r, "Details").Expanded || mounts != 0 || changes != 0 {
				t.Fatalf("rejected open changed native state: open=%v mounts=%d changes=%d", open, mounts, changes)
			}
			allow = true
			r.Key(0, ui.KeySpace)
			r.Advance(100 * time.Millisecond)
			panel, ok := r.AccessByRole(ui.RoleRegion, "Details")
			if !ok || panel.Bounds.H <= 0 || panel.Bounds.H >= 120 {
				t.Fatalf("approved opening did not animate: %+v", panel)
			}
			r.Advance(150 * time.Millisecond)
			allow = false
			r.Key(0, ui.KeyEnter)
			if !open || !disclosureAccess(t, r, "Details").Expanded || mounts != 1 || changes != 1 {
				t.Fatalf("rejected close changed expanded state: open=%v mounts=%d changes=%d", open, mounts, changes)
			}
			open = false
			r.Frame()
			r.Advance(250 * time.Millisecond)
			disabled = true
			r.Frame()
			trigger := disclosureAccess(t, r, "Details")
			r.ClickAt(trigger.Bounds.X+2, trigger.Bounds.Y+2)
			if open || mounts != 1 || changes != 1 || !slices.Equal(proposed, []bool{true, true, false}) || !slices.Equal(committed, []bool{true}) {
				t.Fatalf("proposed=%v committed=%v open=%v mounts=%d changes=%d", proposed, committed, open, mounts, changes)
			}
		})
	}
}

func TestCollapsibleDefaultOpenIsSampledOnce(t *testing.T) {
	for _, mode := range []string{"legacy", "compound"} {
		t.Run(mode, func(t *testing.T) {
			initial, allow := true, true
			var changes []bool
			mounts := 0
			body := func(c *ui.Context) {
				ui.Local(ui.Text(c, "Body"), "mount", func() bool { mounts++; return true })
			}
			before := func(bool) bool { return allow }
			changed := func(open bool) { changes = append(changes, open) }
			r := displayTester(func(c *ui.Context) {
				if mode == "compound" {
					CollapsibleRoot(c, nil, CollapsibleRootProps{
						Label: "Details", DefaultOpen: initial, KeepMounted: true,
						OnBeforeOpenChange: before, OnOpenChange: changed,
					}, func(s *CollapsibleScope) {
						s.Trigger(c, CollapsibleTriggerProps{}, nil)
						s.Content(c, CollapsibleContentProps{}, body)
					})
				} else {
					CollapsibleWith(c, nil, CollapsibleProps{
						Label: "Details", DefaultOpen: initial, KeepMounted: true,
						OnBeforeOpenChange: before, OnOpenChange: changed, Content: func() { body(c) },
					})
				}
			})
			initial = false
			r.Frame()
			if !disclosureAccess(t, r, "Details").Expanded || mounts != 1 || len(changes) != 0 {
				t.Fatal("an update to DefaultOpen changed a mounted disclosure")
			}
			if err := r.Click("Details"); err != nil {
				t.Fatal(err)
			}
			initial, allow = true, false
			r.Frame()
			r.Key(0, ui.KeyEnter)
			if disclosureAccess(t, r, "Details").Expanded || !slices.Equal(changes, []bool{false}) {
				t.Fatal("a changed default or rejected key press reopened the panel")
			}
			allow = true
			r.Key(0, ui.KeySpace)
			if !disclosureAccess(t, r, "Details").Expanded || mounts != 1 || !slices.Equal(changes, []bool{false, true}) {
				t.Fatalf("local reopening failed: mounts=%d changes=%v", mounts, changes)
			}
		})
	}
}

func TestAccordionCanRejectAnOpenSetBeforeReplacingPanels(t *testing.T) {
	for _, mode := range []string{"single", "multiple"} {
		t.Run(mode, func(t *testing.T) {
			single := mode == "single"
			first, second, accept := true, false, false
			var draft string
			var proposals, changes [][]string
			var changedFrames, secondMounts int
			r := ui.NewTester(func(c *ui.Context) {
				root := Accordion(c, AccordionProps{
					Single: single,
					Items: []AccordionItem{
						{Key: "one", Title: "First", Open: &first, Content: func() { ui.TextInput(c, &draft).Label("First draft") }},
						{Key: "two", Title: "Second", Open: &second, Content: func() {
							ui.Local(ui.Text(c, "Second content"), "mount", func() bool { secondMounts++; return true })
						}},
					},
					OnBeforeChange: func(keys []string) bool {
						if slices.Contains(keys, "two") == second {
							t.Fatal("guard observed the proposed set already committed")
						}
						proposals = append(proposals, slices.Clone(keys))
						return accept
					},
					OnChange: func(keys []string) { changes = append(changes, keys) },
				})
				if root.Changed() {
					changedFrames++
				}
			}, 420, 380)
			if err := r.Click("First draft"); err != nil {
				t.Fatal(err)
			}
			r.Type("unsaved changes")
			if err := r.Click("Second"); err != nil {
				t.Fatal(err)
			}
			r.Advance(250 * time.Millisecond)
			if !first || second || draft != "unsaved changes" || changedFrames != 0 || secondMounts != 0 ||
				!disclosureAccess(t, r, "First").Expanded || disclosureAccess(t, r, "Second").Expanded {
				t.Fatalf("rejected replacement changed state: first=%v second=%v draft=%q changed=%d mounts=%d", first, second, draft, changedFrames, secondMounts)
			}
			accept = true
			r.Key(0, ui.KeyEnter)
			r.Advance(250 * time.Millisecond)
			if first == single || !second || !disclosureAccess(t, r, "Second").Expanded || changedFrames != 1 || secondMounts != 1 {
				t.Fatalf("accepted set did not commit once: first=%v second=%v changed=%d mounts=%d", first, second, changedFrames, secondMounts)
			}
			accept = false
			r.Key(0, ui.KeySpace)
			if !second || !disclosureAccess(t, r, "Second").Expanded {
				t.Fatal("rejected close hid the active section")
			}
			wantOpen, wantClose := []string{"one", "two"}, []string{"one"}
			if single {
				wantOpen, wantClose = []string{"two"}, nil
			}
			second = false
			r.Frame()
			if len(proposals) != 3 || !slices.Equal(proposals[0], wantOpen) || !slices.Equal(proposals[1], wantOpen) || !slices.Equal(proposals[2], wantClose) ||
				len(changes) != 1 || !slices.Equal(changes[0], wantOpen) || changedFrames != 1 {
				t.Fatalf("proposals=%v changes=%v changed=%d", proposals, changes, changedFrames)
			}
		})
	}
}
