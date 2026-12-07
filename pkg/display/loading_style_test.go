package display

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestProgressRestyleKeepsAnimationAndNativeReading(t *testing.T) {
	tokens := theme.Light()
	tokens.Primary = s.RGB(11, 86, 203)
	stable := *tokens
	value := ui.NewSignal(.2)
	profile := ui.NewSignal(theme.StyleVega)
	r := ui.NewTester(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			current := *tokens
			current.Style = profile.Get()
			return &current
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ProgressWith(value, ProgressProps{Label: "File transfer"}, ProgressSlots{
				Label: ProgressLabel, Value: ProgressValue,
			}).Root.Style(s.Width(200))
			Progress(value, ProgressProps{Height: 9, Label: "Custom height"}).Style(s.Width(200))
			theme.Scope(&stable).Children(func() {
				ProgressWith(value, ProgressProps{Label: "Unchanged style"}, ProgressSlots{}).Root.Style(s.Width(200))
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
	value.Set(.8)
	r.Frame()
	r.Advance(60 * time.Millisecond)
	before := width("File transfer", 6)
	if before <= 40 || before >= 160 {
		t.Fatalf("fill not in flight: %d", before)
	}
	profile.Set(theme.StyleSera)
	r.Frame()
	after, control := width("File transfer", 2), width("Unchanged style", 6)
	if after < control-2 || after > control+2 || after >= 160 {
		t.Fatalf("switching styles restarted or jumped the fill: before=%d after=%d control=%d", before, after, control)
	}
	r.Advance(150 * time.Millisecond)
	if after := width("File transfer", 2); after != 160 || r.FrameRequested() {
		t.Fatalf("Sera fill did not settle: width=%d", after)
	}
}

func TestProgressSeraLabelUsesLocaleForVisibleUppercase(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	view := func(reference bool) func() {
		return func() {
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				if reference {
					ui.Text("İLERLEME").Style(s.FontSize(12), s.LineHeight(4.0/3), s.FontWeight(600), s.LetterSpacing(.3))
				} else {
					ProgressLabel("ilerleme")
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
