package control

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestFieldStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                              string
		Gap, GroupGap, SetGap, ContentGap, LegendMargin           float32
		LegendSize, LegendLabelSize, LabelSize, TitleSize         float32
		DescriptionSize, ErrorSize                                float32
		CardPadding, CardRadius, CardRingWidth, CardRingAlpha     float32
		Uppercase, CardFocusBorder, CardInputFill, CardInputHover bool
		CardSelectedBorder                                        bool
	}
	data, err := os.ReadFile("testdata/shadcn-field/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("field style inventory differs from fixed CSS")
	}
	for _, profile := range styles {
		t.Run(string(profile), func(t *testing.T) {
			want, look := fixture[profile], fieldStyleOf(profile)
			got := metrics{
				SourceSHA256: want.SourceSHA256,
				Gap:          look.gap, GroupGap: look.groupGap, SetGap: look.setGap, ContentGap: look.contentGap, LegendMargin: look.legendMargin,
				LegendSize: look.legend.size, LegendLabelSize: look.legendLabel.size, LabelSize: look.label.size, TitleSize: look.title.size,
				DescriptionSize: look.description.size, ErrorSize: look.message.size,
				CardPadding: look.cardPadding, CardRadius: look.cardRadius, CardRingWidth: look.cardRing.width, CardRingAlpha: look.cardRing.alpha,
				Uppercase: look.label.uppercase, CardFocusBorder: look.cardFocusBorder, CardInputFill: look.cardInputFill,
				CardInputHover: look.cardInputHover, CardSelectedBorder: look.cardSelectedBorder,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = profile
			value := ""
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Children(func() {
					FieldGroup(c, func() {
						FieldWith(c, FieldProps{}, func(f *FieldScope) {
							f.Content(c, func() {
								f.Label(c, FieldLabelProps{Text: "Caption"}, nil)
								f.Description(c, "Helper text")
							}).Label("Field content")
							f.Control(c, func() ui.Element { return Input(c, &value, InputProps{}) })
						}).Label("First field")
						FieldWith(c, FieldProps{}, func(f *FieldScope) {
							f.Label(c, FieldLabelProps{Text: "Another field"}, nil)
						}).Label("Second field")
					})
				})
			}, 290, 245)
			for _, check := range []struct {
				before, after string
				gap           float32
			}{
				{"Caption", "Helper text", want.ContentGap},
				{"Field content", "Caption editor", want.Gap},
				{"First field", "Second field", want.GroupGap},
			} {
				first, ok := r.Find(check.before)
				if !ok {
					t.Fatalf("missing %q", check.before)
				}
				next, ok := r.Find(check.after)
				if check.after == "Caption editor" {
					var editor ui.AccessInfo
					editor, ok = r.AccessByRole(ui.RoleTextField, "Caption")
					next = editor.Bounds
				}
				if gap := next.Y - (first.Y + first.H); !ok || math.Abs(float64(gap-check.gap)) > .1 {
					t.Errorf("%s before %s gap %.2f, want %.2f", check.before, check.after, gap, check.gap)
				}
			}
		})
	}
}

func TestFieldChoiceCardOwnsFocusRingAcrossStyles(t *testing.T) {
	tokens := theme.Light()
	tokens.Background = ui.RGB(255, 255, 255)
	tokens.Border, tokens.Input = ui.RGB(90, 98, 108), ui.RGB(142, 147, 153)
	tokens.Ring = ui.RGB(29, 84, 151)
	checked, separate, changes := false, false, 0
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Gap(18).Background(tokens.Background).Children(func() {
			FieldWith(c, FieldProps{}, func(f *FieldScope) {
				f.Label(c, FieldLabelProps{Label: "Send updates", Choice: true, Selected: checked}, func() {
					FieldTitle(c, "Send updates title")
					f.Control(c, func() ui.Element {
						return Checkbox(c, &checked, "", CheckboxProps{OnCheckedChange: func(bool) { changes++ }})
					})
				})
			})
			Checkbox(c, &separate, "", CheckboxProps{}).Label("Outside choice")
		})
	}, 290, 190, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	card := func() ui.Rect { return choiceAccess(t, r, ui.RoleGroup, "Send updates").Bounds }
	white := color.RGBA{255, 255, 255, 255}
	edge := func(box ui.Rect, above int) color.RGBA {
		return r.Image().RGBAAt(int(box.X+box.W/2), int(box.Y)-above)
	}
	vegaIdleCheck := edge(choiceAccess(t, r, ui.RoleCheckBox, "Send updates").Bounds, 1)
	for _, profile := range []theme.Style{theme.StyleVega, theme.StyleSera} {
		idleCheck := white
		if profile == theme.StyleVega {
			idleCheck = vegaIdleCheck
			r.Key(0, ui.KeyTab)
		} else {
			tokens.Style = profile
			r.Frame()
		}
		inside := choiceAccess(t, r, ui.RoleCheckBox, "Send updates")
		if !r.Focused("Send updates") || inside.Checked || changes != 0 {
			t.Fatal("drawing the card's focus ring changed the actual control")
		}
		if outer, inner := edge(card(), 1), edge(inside.Bounds, 1); outer == white || inner != idleCheck {
			t.Fatalf("%s drew incorrect focus rings: card=%v control=%v", profile, outer, inner)
		}
		if profile == theme.StyleSera && edge(card(), 0) != (color.RGBA{90, 98, 108, 255}) {
			t.Fatal("Sera focus replaced the card border")
		}
	}
	r.Key(0, ui.KeySpace)
	if !checked || changes != 1 {
		t.Fatal("focused native checkbox did not respond once to Space")
	}
	r.Key(0, ui.KeyTab)
	outside := choiceAccess(t, r, ui.RoleCheckBox, "Outside choice").Bounds
	if !r.Focused("Outside choice") || edge(card(), 1) != white || edge(outside, 1) == white {
		t.Fatal("the choice-card focus scope leaked to the following checkbox")
	}
	box := card()
	r.ClickAt(box.X+box.W-10, box.Y+box.H-10)
	if checked || changes != 2 {
		t.Fatal("the restyled card padding did not activate the real checkbox exactly once")
	}
}

func TestFieldSeraLabelsKeepNativeNamesAndChoiceTypography(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	checked := false
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).AlignItems(ui.Start).Children(func() {
			Label(c, "isim")
			ui.Text(c, "İSİM").FontSize(12).FontWeight(600).LineHeight(1.625).LetterSpacing(.3).Label("Reference name")
			FieldWith(c, FieldProps{}, func(f *FieldScope) {
				f.Label(c, FieldLabelProps{Text: "Enable notices"}, nil)
				f.Control(c, func() ui.Element { return Checkbox(c, &checked, "", CheckboxProps{}) })
			}).AlignItems(ui.Start)
			ui.Text(c, "Enable notices").FontSize(14).FontWeight(400).LineHeight(1.625).Label("Reference notice")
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
	r.ClickAt(caption.X+caption.W/2, caption.Y+caption.H/2)
	if !checked {
		t.Fatal("the order-independent Sera caption did not activate its checkbox")
	}
}
