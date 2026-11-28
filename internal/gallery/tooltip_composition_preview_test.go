package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func hoverSourceTooltip(t *testing.T, r *ui.Tester, backend *sourcePopupBackend, role ui.Role, label, description string) *sourcePopupSurface {
	t.Helper()
	trigger := routeCompositionAccess(t, r, role, label)
	if trigger.Description != description {
		t.Fatalf("%q has description %q, want %q", label, trigger.Description, description)
	}
	before := len(backend.surfaces)
	b := trigger.Bounds
	r.Move(b.X+b.W/2, b.Y+b.H/2)
	if len(backend.surfaces) != before+1 {
		t.Fatalf("%q did not open a tooltip", label)
	}
	surface := backend.surfaces[before]
	if surface.spec.Focusable || !surface.spec.IgnoreMouseEvents || !surface.spec.ShowInactive || r.HasText(description) {
		t.Fatalf("%q did not build a pointer-transparent child: %+v", label, surface.spec)
	}
	routeCompositionAccess(t, surface.tester, ui.RoleTooltip, description)
	return surface
}

func TestCreatorTooltipDocsAndCreateConfigurations(t *testing.T) {
	var p tooltipCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		host.BeginFrame()
		defer host.EndFrame()
		p.view(c, host, true)
	}, 520, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	for _, recipe := range []struct {
		configuration, trigger, description, content string
		role                                         ui.Role
	}{
		{"Tooltip demo (docs)", "Hover", "Add to library", "Add to library", ui.RoleButton},
		{"Tooltip usage (docs)", "Hover", "Add to library", "Add to library", ui.RoleButton},
		{"Tooltip Sides (docs)", "Top", "Add to library", "Add to library", ui.RoleButton},
		{"Tooltip with Shortcut (docs)", "Save changes", "Save changes with S", "[S]", ui.RoleButton},
		{"Disabled Tooltip Trigger (docs)", "Disabled", "This feature is currently unavailable", "This feature is currently unavailable", ui.RoleButton},
		{"Translated Tooltip", "يسار", "إضافة إلى المكتبة", "إضافة إلى المكتبة", ui.RoleButton},
		{"Create: Basic Tooltip", "Show Tooltip", "Add to library", "Add to library", ui.RoleButton},
		{"Create: Tooltip Sides", "Inline End", "Add to library", "Add to library", ui.RoleButton},
		{"Create: Tooltip with Icon", "Info", "Additional information", "Additional information", ui.RoleButton},
		{"Create: Tooltip with Long Content", "Show Tooltip", tooltipLongDescription, tooltipLongDescription, ui.RoleButton},
		{"Create: Disabled Tooltip Trigger", "Disabled", "This feature is currently unavailable", "This feature is currently unavailable", ui.RoleButton},
		{"Create: Tooltip with Shortcut", "Save changes", "Save changes with S", "[S]", ui.RoleButton},
		{"Create: Tooltip on a Link", "Learn more", "Click to read the documentation", "Click to read the documentation", ui.RoleLink},
		{"Create: Formatted Tooltip", "Status", "Active. Last updated 2 hours ago.", "Last updated 2 hours ago", ui.RoleButton},
	} {
		chooseRouteComposition(t, r, "Tooltip configuration", recipe.configuration)
		surface := hoverSourceTooltip(t, r, backend, recipe.role, recipe.trigger, recipe.description)
		if !surface.tester.HasText(recipe.content) || surface.spec.MaxWidth != 320 {
			t.Fatalf("%q omitted %q or failed to use the platform surface width", recipe.configuration, recipe.content)
		}
		if recipe.trigger == "Disabled" {
			disabled := routeCompositionAccess(t, r, ui.RoleButton, "Disabled")
			if !disabled.Disabled || disabled.Focusable {
				t.Fatalf("the tooltip wrapper enabled its disabled button: %+v", disabled)
			}
		}
		if recipe.role == ui.RoleLink {
			clickRouteComposition(t, r, recipe.role, recipe.trigger)
			if len(r.OpenedURLs()) != 0 {
				t.Fatalf("the source hash link left its preview: %v", r.OpenedURLs())
			}
		}
		r.Move(510, 430)
		if !surface.didClose {
			t.Fatalf("%q tooltip stayed visible after its pointer left", recipe.configuration)
		}
	}
	chooseRouteComposition(t, r, "Tooltip configuration", "Tooltip cursor tracking")
	surface := hoverSourceTooltip(t, r, backend, ui.RoleButton, "Track both axes", "Tooltip follows the pointer")
	anchor := routeCompositionAccess(t, r, ui.RoleButton, "Track both axes").Bounds
	before := len(backend.surfaces)
	x, y := anchor.X+5, anchor.Y+7
	r.Move(x, y)
	if got, want := surface.spec.Anchor, (ui.Rect{X: x, Y: y}); got != want || len(backend.surfaces) != before {
		t.Fatalf("the Gallery cursor recipe did not move its existing surface: got %+v, want %+v", got, want)
	}

	chooseRouteComposition(t, r, "Tooltip configuration", "Application-controlled tooltip")
	clickRouteComposition(t, r, ui.RoleButton, "Show hint")
	r.Advance(500 * time.Millisecond)
	if !p.hintOpen || !host.IsOpen("source-tooltip-controlled") || !r.Focused("Hide hint") {
		t.Fatal("the application button did not keep a pointer-transparent hint visible")
	}
	routeCompositionAccess(t, backend.surfaces[len(backend.surfaces)-1].tester, ui.RoleTooltip, "This hint can be opened from the application.")
	r.Key(0, ui.KeyEscape)
	if p.hintOpen || host.IsPresent("source-tooltip-controlled") || !r.Focused("Show hint") {
		t.Fatal("Escape did not update the application button while keeping its focus")
	}
}

func TestCreatorTooltipSourcePhysicalAndLogicalSides(t *testing.T) {
	var p tooltipCompositionPreviewState
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		host.BeginFrame()
		defer host.EndFrame()
		p.view(c, host, true)
	}, 244, 445, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	chooseRouteComposition(t, r, "Tooltip configuration", "Tooltip Sides (docs)")
	if _, ok := r.AccessByRole(ui.RoleButton, "Inline Start"); ok {
		t.Fatal("the docs physical-sides configuration added a logical trigger")
	}
	chooseRouteComposition(t, r, "Tooltip configuration", "Translated Tooltip")
	for _, sample := range []struct {
		lang  string
		words sourceTooltipWords
		rtl   bool
	}{
		{"العربية", sourceTooltipTranslations["ar"], true},
		{"עברית", sourceTooltipTranslations["he"], true},
		{"English", sourceTooltipTranslations["en"], false},
	} {
		chooseRouteComposition(t, r, "Tooltip language", sample.lang)
		first := routeCompositionAccess(t, r, ui.RoleButton, sample.words.labels[0]).Bounds
		last := routeCompositionAccess(t, r, ui.RoleButton, sample.words.labels[5]).Bounds
		if (first.X > last.X) != sample.rtl || first.Y != last.Y {
			t.Fatalf("%q logical row did not mirror: %v and %v", sample.lang, first, last)
		}
		start, end := mygo.PlacementLeft, mygo.PlacementRight
		if sample.rtl {
			start, end = end, start
		}
		for i, placement := range []mygo.Placement{start, mygo.PlacementLeft, mygo.PlacementTop, mygo.PlacementBottom, mygo.PlacementRight, end} {
			button := routeCompositionAccess(t, r, ui.RoleButton, sample.words.labels[i]).Bounds
			if button.X < 0 || button.X+button.W > 244 {
				t.Fatalf("%q exceeded the narrow viewport: %v", sample.words.labels[i], button)
			}
			surface := hoverSourceTooltip(t, r, backend, ui.RoleButton, sample.words.labels[i], sample.words.content)
			if surface.spec.Placement != placement {
				t.Fatalf("%q requested %s, want %s", sample.words.labels[i], surface.spec.Placement, placement)
			}
			r.Move(238, 435)
		}
		if sample.lang == "العربية" {
			popupCompositionSnapshot(t, r, "tooltip-arabic-narrow")
		}
	}
}

func TestCreatorStyledTooltipKeyboardAndLongContent(t *testing.T) {
	var p tooltipCompositionPreviewState
	p.recipe = "keyboard"
	backend := &sourcePopupBackend{}
	host := desktop.NewHostWithBackend(backend)
	show := true
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		host.BeginFrame()
		defer host.EndFrame()
		if show {
			p.view(c, host, false)
		}
	}, 320, 380, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyTab)
	if len(backend.surfaces) != 1 || !r.Focused("Save changes") {
		t.Fatal("keyboard focus did not open the styled source tooltip")
	}
	s := backend.surfaces[0]
	// The test backend uses the requested fallback size. The native backend
	// measures fitted content, including the keycap and arrow gutter.
	s.tester.SetSize(160, 46)
	key, found := s.tester.Find("S")
	if !found || key.H != 20 || s.spec.Focusable || !s.spec.FitContent || s.spec.MaxWidth != 334 {
		t.Fatalf("styled keycap semantics or layout: %+v", key)
	}
	popupCompositionSnapshot(t, s.tester, "tooltip-styled-keycap")
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if !r.Focused("Save changes") || !s.didClose || len(backend.surfaces) != 1 {
		t.Fatal("Escape closed the tooltip without keeping parent focus and suppression")
	}
	p.recipe = "create-long"
	r.Frame()
	s = hoverSourceTooltip(t, r, backend, ui.RoleButton, "Show Tooltip", tooltipLongDescription)
	s.tester.SetSize(334, 100)
	long := routeCompositionAccess(t, s.tester, ui.RoleTooltip, tooltipLongDescription).Bounds
	if long.W > 334 || long.H < 52 {
		t.Fatalf("long tooltip did not fit multiple lines within its width: %v", long)
	}
	popupCompositionSnapshot(t, s.tester, "tooltip-styled-long")
	show = false
	r.Frame()
	if !s.didClose || host.IsPresent("source-tooltip-create-long") {
		t.Fatal("unmount did not clear the long tooltip")
	}
}
