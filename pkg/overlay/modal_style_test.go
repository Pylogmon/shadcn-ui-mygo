package overlay

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestDialogHeaderFollowsTextScaleWhileOpen(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	open := ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Dialog(open, DialogProps{Title: "Profile", Description: "Edit details"}, nil)
		})
	}, 640, 480, ui.TesterOptions{ReduceMotion: true})
	if reads := r.Untracked(); len(reads) != 0 {
		t.Errorf("untracked dialog reads: %v", reads)
	}
	title := dialogBounds(t, r, ui.RoleHeading, "Profile")
	description, ok := r.Find("Edit details")
	if !ok {
		t.Fatal("missing description")
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1.5})
	scaled := dialogBounds(t, r, ui.RoleHeading, "Profile")
	details, ok := r.Find("Edit details")
	if !ok || scaled.H <= title.H || details.H <= description.H {
		t.Fatalf("header did not scale: title %v → %v, description %v → %v", title, scaled, description, details)
	}
}

func TestDialogBackdropBlursAndHonorsReduceTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	open := ui.NewSignal(true)
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Width(s.Percent(50)), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0)))
				ui.Box().Style(s.Width(s.Percent(50)), s.Height(s.Fill), s.Background(s.RGB(0, 0, 255)))
			})
			Dialog(open, DialogProps{Title: "Backdrop", Width: 180}, nil)
		})
	}, 400, 220, ui.TesterOptions{ReduceMotion: true})
	blurred := r.Image().RGBAAt(198, 14)
	r.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	flat := r.Image().RGBAAt(198, 14)
	if blurred.R == 0 || blurred.B < 10 || flat.B != 0 || flat.R < 175 || flat.R > 182 {
		t.Fatalf("expected a mixed backdrop with the same .3 tint without blur under ReduceTransparency: blurred=%v flat=%v", blurred, flat)
	}
}

func TestDialogRestylingPreservesNativeEditorAndReturnFocus(t *testing.T) {
	tokens := theme.Light()
	var opener ui.Element
	open, draft := ui.NewSignal(false), ui.NewSignal("existing draft")
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Open settings").Ref(&opener).OnClick(func() {
				open.Set(true)
			})
			Dialog(open, DialogProps{Title: "ilerleme", ReturnFocus: &opener}, func() {
				control.Input(draft, control.InputProps{Label: "Draft"})
			})
		})
	}, 630, 420, ui.TesterOptions{ReduceMotion: true, Preferences: ui.Preferences{ReduceTransparency: true}})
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
	if draft.Get() != "replacement" {
		t.Fatalf("restyling lost the original selection: %q", draft.Get())
	}
	r.Key(0, ui.KeyEscape)
	if open.Get() || !r.Focused("Open settings") {
		t.Fatal("Escape did not dismiss the restyled dialog and return focus")
	}
}
