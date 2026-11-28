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

func TestInputStylesMatchFixedCSS(t *testing.T) {
	data, err := os.ReadFile("testdata/shadcn-input/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	type metrics struct {
		SourceSHA256                                          string
		Height, PaddingX, PaddingY, TextareaPaddingY          float32
		Radius, TextareaRadius, GroupRadius, BlockGroupRadius float32
		Background, DarkBackground, RingWidth, RingAlpha      float32
		TransparentBorder, Underline, DisabledFill, Shadow    bool
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(styles) != len(fixture) || len(styles) != len(inputStyles) {
		t.Fatal("input style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, look := fixture[style], inputStyles[style]
			got := metrics{want.SourceSHA256,
				look.height, look.paddingX, look.paddingY, look.textareaPaddingY,
				look.radius, look.textareaRadius, look.groupRadius, look.blockGroupRadius,
				look.background, look.darkBackground, look.ringWidth, look.ringAlpha,
				look.transparentBorder, look.underline, look.disabledFill, look.shadow}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = style
			var text, grouped, notes string
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Gap(12).Children(func() {
					Input(c, &text, InputProps{Label: "Input"})
					InputGroup(c, InputGroupProps{Prefix: "$"}, func() ui.Element {
						return Input(c, &grouped, InputProps{Label: "Amount"})
					}).Label("Group")
					Textarea(c, &notes, TextareaProps{Label: "Notes"})
				})
			}, 500, 240)
			for _, width := range []int{500, 900} {
				r.SetSize(width, 240)
				input, iok := r.AccessByRole(ui.RoleTextField, "Input")
				group, gok := r.AccessByRole(ui.RoleGroup, "Group")
				notes, nok := r.AccessByRole(ui.RoleTextField, "Notes")
				if !iok || !gok || !nok || math.Abs(float64(input.Bounds.H-want.Height)) > .01 || notes.Bounds.H < 64 {
					t.Fatalf("width %d native field=%v group=%v textarea=%v", width, input.Bounds, group.Bounds, notes.Bounds)
				}
				if math.Abs(float64(group.Bounds.H-want.Height)) > .01 {
					t.Errorf("width %d inline group height=%f want=%f", width, group.Bounds.H, want.Height)
				}
			}
		})
	}
}

func TestInputStyleSeraKeepsEditorAndPaintsBottomBorder(t *testing.T) {
	value := "abcd"
	tokens := theme.Light()
	tokens.Background = ui.RGB(255, 255, 255)
	tokens.Input, tokens.Ring = ui.RGB(155, 50, 45), ui.RGB(20, 80, 150)
	var selection [2]int
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
			InputGroup(c, InputGroupProps{Prefix: "/"}, func() ui.Element {
				editor := Input(c, &value, InputProps{Label: "Draft"})
				selection[0], selection[1] = editor.TextSelection()
				return editor
			}).Label("Draft group")
		})
	}, 260, 140, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeyEnd)
	r.Key(ui.Shift, ui.KeyLeft)
	if !r.Focused("Draft") || selection != [2]int{3, 4} {
		t.Fatalf("could not select native text: %v", selection)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	if !r.Focused("Draft") || selection != [2]int{3, 4} {
		t.Fatalf("style change lost editor or selection: %v", selection)
	}
	group, _ := r.AccessByRole(ui.RoleGroup, "Draft group")
	x := int(group.Bounds.X + group.Bounds.W/2)
	preview := r.Image()
	for _, sample := range []struct {
		y    int
		want color.RGBA
	}{
		{int(group.Bounds.Y), color.RGBA{255, 255, 255, 255}},
		{int(group.Bounds.Y + group.Bounds.H - 1), color.RGBA{20, 80, 150, 255}},
	} {
		if got := preview.RGBAAt(x, sample.y); got != sample.want {
			t.Errorf("Sera group pixel at y=%d: got %v want %v", sample.y, got, sample.want)
		}
	}
	r.Type("z")
	if value != "abcz" {
		t.Fatalf("restyled editor did not replace its retained selection: %q", value)
	}
}
