package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDialogBackdropBlursAndHonorsReduceTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	open := true
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			ui.Row(c).Fill().Children(func() {
				ui.Box(c).WidthPercent(50).FillHeight().Background(ui.RGB(255, 0, 0))
				ui.Box(c).WidthPercent(50).FillHeight().Background(ui.RGB(0, 0, 255))
			})
			Dialog(c, &open, DialogProps{Title: "Backdrop", Width: 180}, nil)
		})
	}, 400, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	blurred := r.Image().RGBAAt(198, 14)
	r.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	flat := r.Image().RGBAAt(198, 14)
	if blurred.R == 0 || blurred.B < 10 || flat.B != 0 || flat.R < 175 || flat.R > 182 {
		t.Fatalf("expected a mixed backdrop with the same .3 tint without blur under ReduceTransparency: blurred=%v flat=%v", blurred, flat)
	}
}

func TestDialogRestylingPreservesNativeEditorAndReturnFocus(t *testing.T) {
	tokens := theme.Light()
	var opener ui.Handle
	open, draft := false, "existing draft"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			if ui.Button(c, "Open settings").Bind(&opener).Clicked() {
				open = true
			}
			Dialog(c, &open, DialogProps{Title: "ilerleme", ReturnFocus: &opener}, func() {
				control.Input(c, &draft, control.InputProps{Label: "Draft"})
			})
		})
	}, 630, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
	r.SetLocale("tr-TR")
	if err := r.Click("Open settings"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Command("selectAll")
	tokens.Style = theme.StyleSera
	r.Frame()
	dialogBounds(t, r, ui.RoleDialog, "ilerleme")
	dialogBounds(t, r, ui.RoleHeading, "ilerleme")
	if !r.Focused("Draft") {
		t.Fatal("restyling lost native editor focus")
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyling lost the original selection: %q", draft)
	}
	r.Key(0, ui.KeyEscape)
	if open || !r.Focused("Open settings") {
		t.Fatal("Escape did not dismiss the restyled dialog and return focus")
	}
}
