package control

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestButtonGroupStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-button-group/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixed map[theme.Style]struct {
		SourceSHA256                                          string
		TextFont, TextLine, TextIcon, TextInset, TextGap      float32
		InputInset                                            float32
		TextWeight                                            int
		TextUppercase, TextFill, TextUnderline, OutlineFields bool
	}
	if err := json.Unmarshal(data, &fixed); err != nil {
		t.Fatal(err)
	}
	if len(fixed) != len(theme.Styles()) {
		t.Fatal("button group style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			want := fixed[preset]
			if len(want.SourceSHA256) != 64 {
				t.Fatal("missing fixed CSS checksum")
			}
			tokens := buttonGroupTestTokens()
			tokens.Style = preset
			label, visual := "Group caption", "Member"
			if want.TextUppercase {
				visual = strings.ToUpper(visual)
			}
			variant, value := Secondary, ""
			var separator ui.Rect
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(12).Gap(24).Children(func() {
					ButtonGroup(c, func() {
						ButtonGroupTextWith(c, ButtonGroupTextProps{Text: "Member", Label: label, Icon: outlined.Add()})
						Input(c, &value, InputProps{Label: "Member field", Placeholder: "Draft value"})
						ButtonGroupSeparator(c).Draw(func(_ *ui.Painter, bounds ui.Rect) { separator = bounds })
						Button(c, "Apply", ButtonProps{Variant: variant}).Width(76)
					}, ButtonGroupProps{Label: "Membership"}).FillWidth()
					ui.Text(c, visual).Label("Font reference").AlignSelf(ui.Start).
						FontSize(want.TextFont).FontWeight(want.TextWeight).LineHeight(want.TextLine)
				})
			}, 410, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			read := func(role ui.Role, name string) ui.AccessInfo {
				info, ok := r.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q (role %v)", name, role)
				}
				return info
			}
			caption := read(ui.RoleText, label).Bounds
			group := read(ui.RoleGroup, "Membership").Bounds
			input := read(ui.RoleTextField, "Member field").Bounds
			button := read(ui.RoleButton, "Apply").Bounds
			text, textOK := r.Find(visual)
			ref, refOK := r.Find("Font reference")
			inset := want.TextInset + 1 + want.TextGap + want.TextIcon
			if !textOK || !refOK || math.Abs(float64(text.X-caption.X-inset)) > .1 || text.W != ref.W || text.H != ref.H {
				t.Fatalf("caption layout differs from source: caption=%+v text=%+v reference=%+v", caption, text, ref)
			}
			if math.Abs(float64(caption.X+caption.W-input.X-1)) > .1 || math.Abs(float64(button.X+button.W-group.X-group.W)) > .1 {
				t.Fatalf("input did not join and fit its group: caption=%+v input=%+v button=%+v group=%+v", caption, input, button, group)
			}
			if separator.W != 1 || separator.Y != group.Y+1 || separator.H != group.H-2 {
				t.Fatalf("vertical separator should have a 1-DIP inset: separator=%+v group=%+v", separator, group)
			}
			assertGroupPixel(t, r, separator.X, separator.Y+separator.H/2, tokens.Input)
			background := tokens.Background
			if want.TextFill {
				background = tokens.Muted
			}
			assertGroupPixel(t, r, caption.X+caption.W-6, caption.Y+caption.H/2, background)
			if want.TextUnderline {
				assertGroupPixel(t, r, caption.X+caption.W/2, caption.Y, tokens.Background)
				assertGroupPixel(t, r, caption.X+caption.W/2, caption.Y+caption.H-1, tokens.Input)
			}
			variant = Outline
			r.Frame()
			input = read(ui.RoleTextField, "Member field").Bounds
			border := tokens.Input
			if want.OutlineFields {
				border = tokens.Border
			}
			assertGroupPixel(t, r, input.X+input.W/2, input.Y, border)
			if want.TextUnderline {
				assertGroupPixel(t, r, caption.X+caption.W/2, caption.Y, tokens.Border)
			}
			if want.InputInset > 0 {
				x := input.X + want.InputInset + 1
				found := false
				for y := int(input.Y + 4); y < int(input.Y+input.H-4); y++ {
					for dx := range 4 {
						if p := r.Image().RGBAAt(int(x)+dx, y); p != groupRGBA(tokens.Background) {
							found = true
						}
					}
				}
				if !found {
					t.Fatalf("input placeholder has no ink near its source inset x=%g", x)
				}
				assertGroupPixel(t, r, x-3, input.Y+input.H/2, tokens.Background)
			}
		})
	}
}

func TestButtonGroupOutlineFocusAndInvalidFollowTheNativeEditor(t *testing.T) {
	tokens := buttonGroupTestTokens()
	tokens.Style = theme.StyleSera
	value, invalid := "draft", false
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			ButtonGroup(c, func() {
				Button(c, "Save", ButtonProps{Variant: Outline})
				Input(c, &value, InputProps{Label: "Draft", Invalid: invalid})
			}, ButtonGroupProps{Label: "Joined draft"}).FillWidth()
		})
	}, 350, 110, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.SetDirection(ui.RightToLeft)
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyLeft)
	if !r.Focused("Draft") {
		t.Fatal("RTL group keyboard navigation did not reach its editor")
	}
	checkBorder := func(want ui.Color) {
		info, ok := r.AccessByRole(ui.RoleTextField, "Draft")
		if !ok || !info.Focused || info.Invalid != invalid {
			t.Fatalf("editor lost its native focus or validation state: %+v", info)
		}
		b := info.Bounds
		assertGroupPixel(t, r, b.X+b.W/2, b.Y, want)
	}
	checkBorder(tokens.Ring)
	r.Key(ui.Cmd, ui.KeyA)
	tokens.Style = theme.StyleRhea
	r.Frame()
	r.Type("replacement")
	if value != "replacement" {
		t.Fatalf("theme switch lost the native text selection: %q", value)
	}
	checkBorder(tokens.Ring)
	invalid = true
	r.Frame()
	checkBorder(tokens.Destructive)
}

func TestButtonGroupSelectAndInputGroupUseOnlyTheOuterOutline(t *testing.T) {
	tokens := buttonGroupTestTokens()
	tokens.Style = theme.StyleSera
	value, selected, variant := "", "USD", Secondary
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			ButtonGroup(c, func() {
				Select(c, &selected, SelectProps{Label: "Currency", Options: []Option{{Value: "USD", Label: "US Dollar"}}}).Width(100)
				InputGroup(c, InputGroupProps{InlineEnd: func() {
					InputGroupButton(c, "Internal", ButtonProps{Variant: Outline})
				}}, func() ui.Element {
					return Input(c, &value, InputProps{Label: "Amount"})
				}).Label("Amount box").Width(160)
				Button(c, "Continue", ButtonProps{Variant: variant})
			})
		})
	}, 460, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	checkSurfaces := func(want ui.Color) {
		t.Helper()
		selectInfo, foundSelect := r.AccessByRole(ui.RoleComboBox, "Currency")
		inputInfo, foundInput := r.AccessByRole(ui.RoleGroup, "Amount box")
		if !foundSelect || !foundInput || selectInfo.Value != "US Dollar" {
			t.Fatalf("group changed the controls' semantics: Select=%+v InputGroup=%+v", selectInfo, inputInfo)
		}
		for _, b := range []ui.Rect{selectInfo.Bounds, inputInfo.Bounds} {
			assertGroupPixel(t, r, b.X+b.W/2, b.Y, want)
		}
	}
	checkSurfaces(tokens.Background)
	variant = Outline
	r.Frame()
	checkSurfaces(tokens.Border)
}

func buttonGroupTestTokens() *theme.Tokens {
	t := theme.Light()
	t.Background, t.Muted = ui.RGB(246, 237, 227), ui.RGB(221, 209, 196)
	t.Input, t.Border, t.Ring = ui.RGB(181, 83, 52), ui.RGB(66, 97, 131), ui.RGB(37, 158, 106)
	return t
}

func groupRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func assertGroupPixel(t *testing.T, r *ui.Tester, x, y float32, want ui.Color) {
	t.Helper()
	if got := r.Image().RGBAAt(int(x), int(y)); got != groupRGBA(want) {
		t.Fatalf("group pixel at %.1f,%.1f = %v, want %v", x, y, got, groupRGBA(want))
	}
}
