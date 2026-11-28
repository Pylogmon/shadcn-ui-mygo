package display

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCardStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                string
		Spacing, SmallSpacing, HeaderGap            float32
		Radius, RadiusCap, RingAlpha, DarkRingAlpha float32
		BodyFont, BodyLine, DescriptionLine         float32
		TitleFont, SmallTitleFont, TitleLine        float32
		TitleWeight                                 int
		Uppercase, FittedFooter, MutedFooter        bool
		Shadow                                      cardShadow
	}
	data, err := os.ReadFile("testdata/shadcn-card/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("card style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, s := fixture[style], cardStyleOf(style)
			got := metrics{SourceSHA256: want.SourceSHA256, Spacing: s.spacing, SmallSpacing: s.smallSpacing, HeaderGap: s.headerGap,
				Radius: s.radius, RadiusCap: s.radiusCap, RingAlpha: s.ringAlpha, DarkRingAlpha: s.darkRingAlpha,
				BodyFont: s.bodyFont, BodyLine: s.bodyLine, DescriptionLine: s.descriptionLine,
				TitleFont: s.titleFont, SmallTitleFont: s.smallTitleFont, TitleLine: s.titleLine, TitleWeight: s.titleWeight,
				Uppercase: s.uppercase, FittedFooter: s.fittedFooter, MutedFooter: s.mutedFooter, Shadow: s.shadow,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius = style, 16
			tokens.Card, tokens.Muted = ui.RGB(243, 246, 250), ui.RGB(93, 106, 120)
			var footerSurface ui.Color
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(16).Gap(12).Children(func() {
					for _, spec := range []struct {
						label string
						size  CardSize
					}{{"Normal", CardDefault}, {"Small", CardSmall}} {
						CardWith(c.Key(spec.label), CardProps{Label: spec.label, Size: spec.size}, CardSlots{
							Title: spec.label + " title", Description: spec.label + " description",
							Content: func(c *ui.Context) { ui.Box(c).FillWidth().Height(12).Label(spec.label + " body") },
							Footer: func(c *ui.Context) {
								footerSurface = theme.SurfaceOf(c)
								ui.Box(c).Size(10, 12).Label(spec.label + " footer")
							},
						})
					}
					Card(c, func() { ui.Box(c).Height(12).Label("Legacy body") }).Role(ui.RoleGroup).Label("Legacy")
				})
			}, 320, 520)
			for _, spec := range []struct {
				label   string
				spacing float32
			}{{"Normal", want.Spacing}, {"Small", want.SmallSpacing}, {"Legacy", want.Spacing}} {
				card, ok := r.AccessByRole(ui.RoleGroup, spec.label)
				body, found := r.Find(spec.label + " body")
				if !ok || !found || body.X-card.Bounds.X != spec.spacing+1 {
					t.Fatalf("%s: card=%+v body=%+v, want inset %g", spec.label, card.Bounds, body, spec.spacing+1)
				}
				if spec.label == "Legacy" {
					continue
				}
				footer, ok := r.Find(spec.label + " footer")
				gap := spec.spacing
				if want.FittedFooter {
					gap += spec.spacing + 1
				}
				if !ok || footer.Y-body.Y-body.H != gap || card.Bounds.Y+card.Bounds.H-footer.Y-footer.H != spec.spacing+1 {
					t.Errorf("%s: card=%+v body=%+v footer=%+v, want footer gap %g", spec.label, card.Bounds, body, footer, gap)
				}
			}
			fill := tokens.Card
			if want.MutedFooter {
				fill = theme.Composite(tokens.Muted.Alpha(.5), fill)
			}
			if footerSurface != fill {
				t.Errorf("footer colors resolve over %v, want %v", footerSurface, fill)
			}
		})
	}
}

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
