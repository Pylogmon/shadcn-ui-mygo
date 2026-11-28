package display

import (
	"bytes"
	"encoding/json"
	"image/color"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestProgressAndSkeletonStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                               string
		TrackHeight, TrackRadius, SkeletonRadius   float32
		LabelFont, LabelLine, ValueFont, ValueLine float32
		LabelWeight                                int
		Uppercase                                  bool
	}
	data, err := os.ReadFile("testdata/shadcn-loading/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("loading style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, s := fixture[style], progressStyleOf(style)
			if len(want.SourceSHA256) != 64 || s.height != want.TrackHeight || s.radiusScale != want.TrackRadius ||
				s.labelFont != want.LabelFont || s.labelLine != want.LabelLine || s.labelWeight != want.LabelWeight ||
				s.valueFont != want.ValueFont || s.valueLine != want.ValueLine || s.uppercase != want.Uppercase {
				t.Errorf("profile=%+v\nfixed CSS=%+v", s, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius = style, 16
			tokens.Background, tokens.Muted = ui.RGB(255, 255, 255), ui.RGB(27, 54, 132)
			view := func(reference bool) func(*ui.Context) {
				return func(c *ui.Context) {
					theme.Scope(c, tokens).Fill().Padding(20).Gap(8).Background(tokens.Background).Children(func() {
						if reference {
							radius := want.TrackRadius * tokens.Radius
							if want.TrackRadius < 0 {
								radius = want.TrackHeight / 2
							}
							ui.Box(c).Size(100, want.TrackHeight).Radius(radius).Background(tokens.Muted)
							ui.Box(c).Size(100, want.TrackHeight).Radius(radius).Background(tokens.Muted)
							ui.Box(c).Size(80, 40).Radius(want.SkeletonRadius * tokens.Radius).Background(tokens.Muted)
							ui.Box(c).Size(24, 24).Radius(12).Background(tokens.Muted)
							return
						}
						Progress(c, 0, ProgressProps{Label: "Simple"}).Width(100)
						ProgressWith(c, 0, ProgressProps{Label: "Compound"}, ProgressSlots{}).Root.Width(100)
						Skeleton(c, SkeletonProps{Width: 80, Height: 40, Static: true})
						Skeleton(c, SkeletonProps{Height: 24, Circle: true, Static: true})
					})
				}
			}
			r := ui.NewTester(view(false), 160, 158)
			for _, name := range []string{"Simple", "Compound"} {
				bar, ok := r.AccessByRole(ui.RoleProgress, name)
				if !ok || bar.Bounds.H != want.TrackHeight || bar.Now != 0 || bar.Value != "0%" {
					t.Errorf("native track %q = %+v, want height %.0f and value 0%%", name, bar, want.TrackHeight)
				}
			}
			if reference := ui.NewTester(view(true), 160, 158); !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
				t.Error("painted loading shapes differ from the fixed CSS dimensions and radii")
			}
		})
	}
}

func TestProgressRestyleKeepsAnimationAndNativeReading(t *testing.T) {
	tokens := theme.Light()
	tokens.Primary = ui.RGB(11, 86, 203)
	stable := *tokens
	value := .2
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
			ProgressWith(c, value, ProgressProps{Label: "File transfer"}, ProgressSlots{
				Label: ProgressLabel, Value: ProgressValue,
			}).Root.Width(200)
			Progress(c, value, ProgressProps{Height: 9, Label: "Custom height"}).Width(200)
			theme.Scope(c, &stable).Children(func() {
				ProgressWith(c, value, ProgressProps{Label: "Unchanged style"}, ProgressSlots{}).Root.Width(200)
			})
		})
	}, 260, 110)
	width := func(label string, height float32) int {
		t.Helper()
		bar, ok := r.AccessByRole(ui.RoleProgress, label)
		if !ok || bar.Bounds.H != height || bar.Now != .8 {
			t.Fatalf("native reading=%+v, want height %g and value .8", bar, height)
		}
		custom, _ := r.AccessByRole(ui.RoleProgress, "Custom height")
		if custom.Bounds.H != 9 {
			t.Fatalf("explicit height did not override profile: %+v", custom)
		}
		fill := color.RGBA{R: tokens.Primary.R, G: tokens.Primary.G, B: tokens.Primary.B, A: 255}
		pixels, bounds := r.Image(), bar.Bounds
		count := 0
		for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
			if pixels.RGBAAt(x, int(bounds.Y+bounds.H/2)) == fill {
				count++
			}
		}
		return count
	}
	value = .8
	r.Frame()
	r.Advance(60 * time.Millisecond)
	before := width("File transfer", 6)
	if before <= 40 || before >= 160 {
		t.Fatalf("fill not in flight: %d", before)
	}
	tokens.Style = theme.StyleSera
	r.Frame()
	after, control := width("File transfer", 2), width("Unchanged style", 6)
	if after < control-2 || after > control+2 || after >= 160 {
		t.Fatalf("switching styles restarted or jumped the fill: before=%d after=%d control=%d", before, after, control)
	}
	r.Advance(150 * time.Millisecond)
	if after := width("File transfer", 2); after != 160 || r.FramePending() {
		t.Fatalf("Sera fill did not settle: width=%d", after)
	}
}

func TestProgressSeraLabelUsesLocaleForVisibleUppercase(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	view := func(reference bool) func(*ui.Context) {
		return func(c *ui.Context) {
			theme.Scope(c, tokens).Fill().Padding(12).Children(func() {
				if reference {
					ui.Text(c, "İLERLEME").FontSize(12).LineHeight(4.0 / 3).FontWeight(600).LetterSpacing(.3)
				} else {
					ProgressLabel(c, "ilerleme")
				}
			})
		}
	}
	r, reference := ui.NewTester(view(false), 150, 64), ui.NewTester(view(true), 150, 64)
	r.SetLocale("tr-TR")
	reference.SetLocale("tr-TR")
	if !bytes.Equal(r.Image().Pix, reference.Image().Pix) {
		t.Fatal("the Sera caption did not paint the localized uppercase label")
	}
}
