package display

import (
	"bytes"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBadgeSeraPaintsLocalizedUppercaseAndPreservesLinkFocus(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleMira
	appearance := ui.NewSignal(tokens.Style)
	activated := 0
	const label = "ilerleme"
	view := func(reference bool) func() {
		return func() {
			theme.ScopeFrom(func() *theme.Tokens { copy := *tokens; copy.Style = appearance.Get(); return &copy }).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(tokens.Background)).Children(func() {
				if reference {
					ui.Text("İLERLEME").Style(s.SingleLine(true), s.AlignSelf(s.Start), s.FontSize(10), s.LineHeight(1.5), s.FontWeight(600), s.LetterSpacing(1), s.TextColor(tokens.Foreground))
					return
				}
				BadgeWith(label, BadgeProps{URL: "https://example.com/status", OnActivate: func() { activated++ }})
			})
		}
	}
	r := ui.NewTesterWith(view(false), 170, 80, ui.TesterOptions{ReduceMotion: true})
	r.SetLocale("tr-TR")
	link, ok := r.AccessByRole(ui.RoleLink, label)
	if !ok || link.Bounds.H != 18 {
		t.Fatalf("Mira link geometry=%+v", link)
	}
	appearance.Set(theme.StyleSera)
	r.Frame()
	reference := ui.NewTester(view(true), 170, 80)
	reference.SetLocale("tr-TR")
	if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
		t.Error("Sera did not match the localized uppercase reference with transparent background")
	}
	appearance.Set(theme.StyleMira)
	r.Frame()
	r.Key(0, ui.KeyTab)
	appearance.Set(theme.StyleSera)
	r.Frame()
	link, ok = r.AccessByRole(ui.RoleLink, label)
	if !ok || !link.Focused || link.Bounds.H >= 18 || link.Bounds.H <= 0 {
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
