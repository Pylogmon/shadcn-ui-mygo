package display

import (
	"bytes"
	"encoding/json"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBadgeStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                            string
		Height, RadiusScale, Border, PaddingX, PaddingY         float32
		IconSide, Icon, Gap, Font, OutlineFill, DarkOutlineFill float32
		Weight                                                  int
		TextOnly                                                bool
	}
	data, err := os.ReadFile("testdata/shadcn-badge/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("badge style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, s := fixture[style], badgeStyleOf(style)
			got := metrics{SourceSHA256: want.SourceSHA256, Height: s.height, RadiusScale: s.radiusScale, Border: s.border,
				PaddingX: s.paddingX, PaddingY: s.paddingY, IconSide: s.iconSide, Icon: s.icon, Gap: s.gap,
				Font: s.font, Weight: s.weight, TextOnly: s.textOnly, OutlineFill: s.outlineFill, DarkOutlineFill: s.darkOutlineFill,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			for _, dark := range []bool{false, true} {
				tokens := theme.Preset("neutral", dark)
				tokens.Style = style
				tokens.Background, tokens.Input, tokens.Foreground = ui.RGB(0, 0, 0), ui.RGB(255, 0, 0), ui.RGB(0, 250, 0)
				r := ui.NewTester(func(c *ui.Context) {
					theme.Scope(c, tokens).Fill().Padding(20).Gap(8).Background(tokens.Background).Children(func() {
						BadgeWith(c, "", BadgeProps{Variant: BadgeOutline, Icon: badgeTestIcon, Label: "Icon badge"})
						BadgeWith(c, "", BadgeProps{Variant: BadgeOutline, Icon: badgeTestIcon, Label: "Wide badge"}).Width(80)
					})
				}, 140, 105)
				icon, ok := r.Find("Icon badge")
				wide, wideOK := r.Find("Wide badge")
				if !ok || !wideOK || icon.W != want.Icon+want.IconSide+want.PaddingX+2*want.Border || icon.H != max(want.Height, want.Icon) {
					t.Fatalf("dark=%t native badge slot/layout=%+v", dark, icon)
				}
				alpha := want.OutlineFill
				if dark {
					alpha = want.DarkOutlineFill
				}
				im := r.Image()
				fill := color.RGBA{R: tokens.Input.Alpha(alpha).A, A: 255}
				if p := im.RGBAAt(int(wide.X)+8, int(wide.Y+wide.H/2)); p != fill {
					t.Errorf("dark=%t outline fill=%v, want %v", dark, p, fill)
				}
				span := 0
				for x := int(icon.X); x < int(icon.X+icon.W); x++ {
					if im.RGBAAt(x, int(icon.Y+icon.H/2)).G >= 240 {
						span++
					}
				}
				if float32(span) != want.Icon {
					t.Errorf("dark=%t icon drew across %d DIP, want %g", dark, span, want.Icon)
				}
			}
		})
	}
}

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
