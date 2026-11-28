package display

import (
	"bytes"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestItemRestylePreservesNarrowRTLLinkAndIndependentEditor(t *testing.T) {
	tokens := theme.Light()
	draft := "original note"
	linkActivations, pins := 0, 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(8).Children(func() {
			Item(c, ItemProps{
				Key: "report", Label: "Report", Title: "Quarterly report", Description: "Updated today", Size: ItemExtraSmall,
				Primary: &ItemPrimary{Kind: ItemPrimaryLink, Label: "Read report", OnActivate: func() { linkActivations++ }},
				Actions: func(child *ui.Context) {
					ui.Row(child).Gap(4).Children(func() {
						ui.TextInput(child, &draft).Width(88).Label("Item draft")
						if ui.Button(child, "Pin").Width(42).Clicked() {
							pins++
						}
					})
				},
			})
		})
	}, 220, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetDirection(ui.RightToLeft)
	displayClick(t, r, "Item draft")
	r.Command("selectAll")
	tokens.Style = theme.StyleMaia
	r.Frame()
	panel := itemAccess(t, r, ui.RoleGroup, "Report").Bounds
	link := itemAccess(t, r, ui.RoleLink, "Read report").Bounds
	pin := itemAccess(t, r, ui.RoleButton, "Pin").Bounds
	if !r.Focused("Item draft") || link.X < panel.X || link.X+link.W > panel.X+panel.W ||
		pin.X < panel.X || pin.X+pin.W > panel.X+panel.W || pin.Y <= link.Y {
		t.Fatalf("restyle lost editor focus or let actions escape the narrow item: panel=%v link=%v pin=%v", panel, link, pin)
	}
	r.Type("replacement")
	displayClick(t, r, "Pin")
	if draft != "replacement" || pins != 1 || linkActivations != 0 {
		t.Fatalf("restyle lost selection or action independence: draft=%q pins=%d link=%d", draft, pins, linkActivations)
	}
	displayClick(t, r, "Read report")
	if linkActivations != 1 {
		t.Fatalf("restyled native link did not activate exactly once: %d", linkActivations)
	}
}

func TestItemDisabledPrimaryDoesNotDimAnAlreadyDisabledItemTwice(t *testing.T) {
	primaryDisabled := false
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Apply(c)
		Item(c, ItemProps{
			Title: "Disabled report", Disabled: true,
			Primary: &ItemPrimary{Disabled: primaryDisabled},
		})
	}, 320, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	before := r.Image()
	primaryDisabled = true
	r.Frame()
	if !bytes.Equal(before.Pix, r.Image().Pix) {
		t.Fatal("disabling the primary of an already disabled item changed its painted opacity")
	}
}
