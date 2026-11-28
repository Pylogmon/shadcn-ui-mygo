package display

import (
	"bytes"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCardRestyleKeepsNativeEditorSelectionAndLocalizedTitle(t *testing.T) {
	tokens := theme.Light()
	var query = "draft to replace"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			CardWith(c, CardProps{Label: "Edit card"}, CardSlots{
				Title: "investigation", Footer: func(c *ui.Context) { ui.Button(c, "Save") },
				Content: func(c *ui.Context) { control.Input(c, &query, control.InputProps{Label: "Card editor"}) },
			})
		})
	}, 310, 270, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	displayClick(t, r, "Card editor")
	r.Command("selectAll")
	tokens.Style = theme.StyleNova
	r.Frame()
	if !r.Focused("Card editor") {
		t.Fatal("restyling the card lost its editor's focus")
	}
	r.Type("edited")
	if query != "edited" {
		t.Fatalf("restyling the card lost the native text selection: %q", query)
	}

	tokens.Style = theme.StyleSera
	captionView := func(reference bool) func(*ui.Context) {
		return func(c *ui.Context) {
			theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
				if reference {
					ui.Text(c, "İLERLEME").FontSize(18).LineHeight(28.0 / 18).FontWeight(600).LetterSpacing(.9)
					return
				}
				CardTitle(c, "ilerleme", CardSmall)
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
