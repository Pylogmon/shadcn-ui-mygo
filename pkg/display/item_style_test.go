package display

import (
	"bytes"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestItemRestylePreservesNarrowRTLLinkAndIndependentEditor(t *testing.T) {
	tokens := theme.Light()
	draft := ui.NewSignal("original note")
	linkActivations, pins := 0, 0
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			Item(ItemProps{
				Key: "report", Label: "Report", Title: "Quarterly report", Description: "Updated today", Size: ItemExtraSmall,
				Primary: &ItemPrimary{Kind: ItemPrimaryLink, Label: "Read report", OnActivate: func() { linkActivations++ }},
				Actions: func() {
					ui.Row().Style(s.Gap(4)).Children(func() {
						ui.TextInput(draft).Style(s.Width(88)).Label("Item draft")
						ui.Button("Pin").Style(s.Width(42)).OnClick(func() {
							pins++
						})
					})
				},
			})
		})
	}, 220, 220, ui.TesterOptions{ReduceMotion: true})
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
	if draft.Get() != "replacement" || pins != 1 || linkActivations != 0 {
		t.Fatalf("restyle lost selection or action independence: draft=%q pins=%d link=%d", draft.Get(), pins, linkActivations)
	}
	displayClick(t, r, "Read report")
	if linkActivations != 1 {
		t.Fatalf("restyled native link did not activate exactly once: %d", linkActivations)
	}
}

func TestItemDisabledPrimaryDoesNotDimAnAlreadyDisabledItemTwice(t *testing.T) {
	primaryDisabled := false
	r := ui.NewTesterWith(func() {
		theme.Apply()
		Item(ItemProps{
			Title: "Disabled report", Disabled: true,
			Primary: &ItemPrimary{Disabled: primaryDisabled},
		})
	}, 320, 120, ui.TesterOptions{ReduceMotion: true})
	before := r.Image()
	primaryDisabled = true
	r.Frame()
	if !bytes.Equal(before.Pix, r.Image().Pix) {
		t.Fatal("disabling the primary of an already disabled item changed its painted opacity")
	}
}
