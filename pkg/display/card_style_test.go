package display

import (
	"bytes"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCardRestyleKeepsNativeEditorSelectionAndLocalizedTitle(t *testing.T) {
	tokens := theme.Light()
	var query = ui.NewSignal[string]("draft to replace")
	r := ui.NewTesterWith(func() {
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			CardWith(CardProps{Label: "Edit card"}, CardSlots{
				Title: "investigation", Footer: func() { ui.Button("Save") },
				Content: func() { control.Input(query, control.InputProps{Label: "Card editor"}) },
			})
		})
	}, 310, 270, ui.TesterOptions{ReduceMotion: true})
	displayClick(t, r, "Card editor")
	r.Command("selectAll")
	tokens.Style = theme.StyleNova
	r.Frame()
	if !r.Focused("Card editor") {
		t.Fatal("restyling the card lost its editor's focus")
	}
	r.Type("edited")
	if query.Get() != "edited" {
		t.Fatalf("restyling the card lost the native text selection: %q", query.Get())
	}

	tokens.Style = theme.StyleSera
	captionView := func(reference bool) func() {
		return func() {
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				if reference {
					ui.Text("İLERLEME").Style(s.FontSize(18), s.LineHeight(28.0/18), s.FontWeight(600), s.LetterSpacing(.9))
					return
				}
				CardTitle("ilerleme", CardSmall)
			})
		}
	}
	actual, reference := ui.NewTester(captionView(false), 160, 70), ui.NewTester(captionView(true), 160, 70)
	actual.SetLocale("tr-TR")
	reference.SetLocale("tr-TR")
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) || !actual.HasText("ilerleme") {
		t.Error("Sera did not use the styled local title with the original accessible name")
	}
}
