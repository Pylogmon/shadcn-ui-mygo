package control

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestFieldChoiceCardOwnsFocusRingAcrossStyles(t *testing.T) {
	tokens := theme.Light()
	tokens.Background = s.RGB(255, 255, 255)
	tokens.Border, tokens.Input = s.RGB(90, 98, 108), s.RGB(142, 147, 153)
	tokens.Ring = s.RGB(29, 84, 151)
	profile := ui.NewSignal(theme.StyleVega)
	checked, separate, changes := ui.NewSignal(false), ui.NewSignal(false), 0
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			current := *tokens
			current.Style = profile.Get()
			return &current
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(18), s.Background(tokens.Background)).Children(func() {
			FieldWith(FieldProps{}, func(f *FieldScope) {
				f.Label(FieldLabelProps{Label: "Send updates", Choice: true, SelectedSource: checked.Get}, func() {
					FieldTitle("Send updates title")
					f.Control(func() ui.Element {
						return Checkbox(checked, "", CheckboxProps{OnCheckedChange: func(bool) { changes++ }})
					})
				})
			})
			Checkbox(separate, "", CheckboxProps{}).Label("Outside choice")
		})
	}, 290, 190, ui.TesterOptions{ReduceMotion: true})
	card := func() ui.Rect { return choiceAccess(t, r, ui.RoleGroup, "Send updates").Bounds }
	white := color.RGBA{255, 255, 255, 255}
	edge := func(box ui.Rect, above int) color.RGBA {
		return r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y)-above)
	}
	vegaIdleCheck := edge(choiceAccess(t, r, ui.RoleCheckBox, "Send updates").Bounds, 1)
	for _, current := range []theme.Style{theme.StyleVega, theme.StyleSera} {
		idleCheck := white
		if current == theme.StyleVega {
			idleCheck = vegaIdleCheck
			r.Key(0, ui.KeyTab)
		} else {
			profile.Set(current)
			r.Frame()
		}
		inside := choiceAccess(t, r, ui.RoleCheckBox, "Send updates")
		if !inside.Focused || inside.Checked || changes != 0 {
			t.Fatal("drawing the card's focus ring changed the actual control")
		}
		if outer, inner := edge(card(), 1), edge(inside.Bounds, 1); outer == white || inner != idleCheck {
			t.Fatalf("%s drew incorrect focus rings: card=%v control=%v", current, outer, inner)
		}
		if current == theme.StyleSera && edge(card(), 0) != (color.RGBA{90, 98, 108, 255}) {
			t.Fatal("Sera focus replaced the card border")
		}
	}
	r.Key(0, ui.KeySpace)
	if !checked.Get() || changes != 1 {
		t.Fatal("focused native checkbox did not respond once to Space")
	}
	r.Key(0, ui.KeyTab)
	outside := choiceAccess(t, r, ui.RoleCheckBox, "Outside choice").Bounds
	if !r.Focused("Outside choice") || edge(card(), 1) != white || edge(outside, 1) == white {
		t.Fatal("the choice-card focus scope leaked to the following checkbox")
	}
	box := card()
	r.ClickAt(ui.Point{X: box.X + box.W - 10, Y: box.Y + box.H - 10})
	if checked.Get() || changes != 2 {
		t.Fatal("the restyled card padding did not activate the real checkbox exactly once")
	}
}

func TestFieldSeraLabelsKeepNativeNamesAndChoiceTypography(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	checked := ui.NewSignal(false)
	r := ui.NewTester(func() {
		theme.Scope(tokens).Style(s.Align(s.Start)).Children(func() {
			Label("isim")
			ui.Text("İSİM").Style(s.FontSize(12), s.FontWeight(600), s.LineHeight(1.625), s.LetterSpacing(.3)).Label("Reference name")
			FieldWith(FieldProps{}, func(f *FieldScope) {
				f.Label(FieldLabelProps{Text: "Enable notices"}, nil)
				f.Control(func() ui.Element { return Checkbox(checked, "", CheckboxProps{}) })
			}).Style(s.Align(s.Start))
			ui.Text("Enable notices").Style(s.FontSize(14), s.FontWeight(400), s.LineHeight(1.625)).Label("Reference notice")
		})
	}, 300, 160)
	r.SetLocale("tr-TR")
	for _, labels := range [][2]string{{"isim", "Reference name"}, {"Enable notices", "Reference notice"}} {
		got, ok := r.Find(labels[0])
		want, refOK := r.Find(labels[1])
		if !ok || !refOK || math.Abs(float64(got.W-want.W)) > .1 || math.Abs(float64(got.H-want.H)) > .1 {
			t.Fatalf("Sera caption %q bounds=%+v, want same text metrics as %+v", labels[0], got, want)
		}
	}
	choiceAccess(t, r, ui.RoleText, "isim")
	checkbox := choiceAccess(t, r, ui.RoleCheckBox, "Enable notices")
	if checkbox.Checked {
		t.Fatal("Sera typography changed the choice's native state")
	}
	caption, _ := r.Find("Enable notices")
	r.ClickAt(ui.Point{X: caption.X + caption.W/2, Y: caption.Y + caption.H/2})
	if !checked.Get() {
		t.Fatal("the order-independent Sera caption did not activate its checkbox")
	}
}
