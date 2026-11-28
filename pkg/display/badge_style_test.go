package display

import (
	"bytes"

	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBadgeSeraPaintsLocalizedUppercaseAndPreservesLinkFocus(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleMira
	activated := 0
	const label = "ilerleme"
	view := func(reference bool) func(*ui.Context) {
		return func(c *ui.Context) {
			theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
				if reference {
					ui.Text(c, "İLERLEME").SingleLine().AlignSelf(ui.Start).FontSize(10).LineHeight(1.5).
						FontWeight(600).LetterSpacing(1).TextColor(tokens.Foreground)
					return
				}
				BadgeWith(c, label, BadgeProps{URL: "https://example.com/status", OnActivate: func() { activated++ }})
			})
		}
	}
	r := ui.NewTesterWith(view(false), 170, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetLocale("tr-TR")
	link, ok := r.AccessByRole(ui.RoleLink, label)
	if !ok || link.Bounds.H != 20 {
		t.Fatalf("Mira link geometry=%+v", link)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	reference := ui.NewTester(view(true), 170, 80)
	reference.SetLocale("tr-TR")
	if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
		t.Error("Sera did not match the localized uppercase reference with transparent background")
	}
	tokens.Style = theme.StyleMira
	r.Frame()
	r.Key(0, ui.KeyTab)
	tokens.Style = theme.StyleSera
	r.Frame()
	link, ok = r.AccessByRole(ui.RoleLink, label)
	if !ok || !link.Focused || link.Bounds.H >= 20 || link.Bounds.H <= 0 {
		t.Fatalf("restyling lost the real link's focus or compact bounds: %+v", link)
	}
	r.Key(0, ui.KeySpace)
	if activated != 0 {
		t.Fatal("restyling changed native link keyboard handling")
	}
	r.Key(0, ui.KeyEnter)
	if activated != 1 || len(r.OpenedURLs()) != 1 {
		t.Fatalf("restyled link committed %d times, URLs=%v", activated, r.OpenedURLs())
	}
}
