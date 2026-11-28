package control

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestToggleStylesMatchFixedCSS(t *testing.T) {
	type sizeMetrics struct {
		Height, Padding, Leading, Font, Icon, RadiusAt20, GroupRadiusAt20 float32
	}
	type metrics struct {
		SourceSHA256, Transition                        string
		Gap, JoinedPadding, JoinedRadiusAt20, RingAlpha float32
		GroupRadiusOnlyJoinedOutline, Uppercase         bool
		OutlineShadow                                   bool
		Sizes                                           map[string]sizeMetrics
	}
	data, err := os.ReadFile("testdata/shadcn-toggle/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(styles) != len(fixture) {
		t.Fatal("toggle style inventory differs from fixed CSS")
	}
	sizes := []struct {
		key  string
		size Size
	}{{"default", DefaultSize}, {"sm", Small}, {"lg", Large}}
	for _, profile := range styles {
		t.Run(string(profile), func(t *testing.T) {
			want := fixture[profile]
			tokens := theme.Light()
			tokens.Style, tokens.Radius = profile, 20
			for _, sample := range sizes {
				s := toggleStyleOf(profile, sample.size)
				transition := "colors"
				if !s.transition.Colors {
					transition = "shadow"
				} else if s.transition.Shadows {
					transition = "all"
				}
				if len(want.SourceSHA256) != 64 || s.size.gap != want.Gap || s.joinedPadding != want.JoinedPadding ||
					s.joinedRadius*tokens.Radius != want.JoinedRadiusAt20 || s.joinedGroupOnly != want.GroupRadiusOnlyJoinedOutline ||
					s.ringAlpha != want.RingAlpha || s.uppercase != want.Uppercase || s.outlineShadow != want.OutlineShadow || transition != want.Transition {
					t.Errorf("style %s differs from fixed CSS: %+v", sample.key, s)
				}
				groupRadius := tokens.Radius * s.groupRadius
				if s.groupRadiusMax > 0 {
					groupRadius = min(groupRadius, s.groupRadiusMax)
				}
				m := s.size
				got := sizeMetrics{m.height, m.padding, m.leading, m.font, m.icon, s.radius(tokens), groupRadius}
				if got != want.Sizes[sample.key] {
					t.Errorf("size %s = %+v, fixed CSS %+v", sample.key, got, want.Sizes[sample.key])
				}
			}
			zero := float32(0)
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Gap(8).Children(func() {
					for _, sample := range sizes {
						Toggle(c.Key(sample.key), nil, "", ToggleProps{Label: sample.key, Icon: check, Size: sample.size})
					}
					ToggleGroup(c, nil, ToggleGroupProps{
						Spacing: &zero, Outline: true, Items: []Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}},
						ItemContent: func(c *ui.Context, _ Option, _ bool) { ui.Box(c).Size(30, 8) },
					})
				})
			}, 320, 240)
			for _, sample := range sizes {
				box := choiceAccess(t, r, ui.RoleToggleButton, sample.key).Bounds
				m := want.Sizes[sample.key]
				if width := max(m.Height, 2*m.Padding+m.Icon); box.W != width || box.H != m.Height {
					t.Errorf("size %s native geometry = %+v, want %.1f×%.1f", sample.key, box, width, m.Height)
				}
			}
			first := choiceAccess(t, r, ui.RoleToggleButton, "One").Bounds
			second := choiceAccess(t, r, ui.RoleToggleButton, "Two").Bounds
			width := 30 + 2*want.JoinedPadding
			if first.W != width+2 || second.W != width+1 || first.X+first.W != second.X {
				t.Errorf("outline seam or padding differs: first=%+v second=%+v joined padding=%.1f", first, second, want.JoinedPadding)
			}
		})
	}
}

func TestToggleSeraColorTransitionAndNativeName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	tokens.Background, tokens.Muted = ui.RGB(255, 255, 255), ui.RGB(32, 96, 148)
	value, changes := false, 0
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Background(tokens.Background).Children(func() {
			Toggle(c, &value, "Save draft", ToggleProps{OnPressedChange: func(bool) { changes++ }})
		})
	}, 220, 90)
	box := choiceAccess(t, r, ui.RoleToggleButton, "Save draft").Bounds
	sample := func() color.RGBA {
		return r.Image().RGBAAt(int(box.X+4), int(box.Y+4))
	}
	white := color.RGBA{255, 255, 255, 255}
	muted := color.RGBA{32, 96, 148, 255}
	if sample() != white {
		t.Fatal("Sera's idle toggle should be transparent")
	}
	if !r.HasText("SAVE DRAFT") {
		t.Fatal("Sera did not display the uppercase caption")
	}
	r.Move(box.X+4, box.Y+4)
	r.Advance(70 * time.Millisecond)
	if got := sample(); got == muted || got == white {
		t.Fatalf("Sera did not animate its hover fill: %v", got)
	}
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	if got := sample(); got != muted {
		t.Fatalf("enabling reduced motion did not settle Sera's hover: %v", got)
	}
	r.Key(0, ui.KeyTab)
	r.Key(0, ui.KeySpace)
	r.Move(0, 0)
	if a := choiceAccess(t, r, ui.RoleToggleButton, "Save draft"); !a.Checked || !a.Focused || !value || changes != 1 || sample() != muted {
		t.Fatalf("Sera lost native focus or pressed feedback: checked=%t focused=%t changes=%d", a.Checked, a.Focused, changes)
	}
}
