package theme_test

import (
	"image"

	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func fontAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	n, ok := r.AccessByRole(role, name)
	if !ok || n.Offscreen {
		t.Fatalf("missing font fixture %v %q", role, name)
	}
	return n
}
func fontInkWidth(im image.Image, rect ui.Rect) int {
	x0, x1 := int(rect.X), int(rect.X+rect.W+1)
	y0, y1 := int(rect.Y), int(rect.Y+rect.H+1)
	first, last := x1, x0-1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, g, b, a := im.At(x, y).RGBA()
			if a > 0 && r < 32000 && g < 32000 && b < 32000 {
				first, last = min(first, x), max(last, x)
			}
		}
	}
	return max(0, last-first+1)
}

func TestFontRolesSourceTitlesAndLiveNativeEditor(t *testing.T) {
	const sample = "iiiiiiiiiiiiiiii"
	fonts := theme.FontRoles{Body: "monospace", Heading: "Georgia"}
	controller := ui.NewSignal(theme.Controller{Fonts: &fonts})
	applyFonts := func() { next := fonts; controller.Set(theme.Controller{Fonts: &next}) }
	draft, open := ui.NewSignal("Keep this native draft"), ui.NewSignal(false)
	var nested, after theme.FontRoles
	var editor *ui.TextInputElement
	selection := func() [2]int { start, end := editor.TextSelection(); return [2]int{start, end} }
	r := ui.NewTesterWith(func() {
		theme.BindController(controller)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12), s.Background(s.RGB(255, 255, 255)), s.TextColor(s.RGB(0, 0, 0))).Children(func() {
			ui.Row().Children(func() { display.CardTitle(sample).Role(ui.RoleHeading).Label("Source card title") })
			ui.Row().Children(func() {
				ui.Text(sample).Style(s.FontSize(theme.ControlFontSize(16, 0)), s.FontWeight(500), s.LineHeight(1.5)).Role(ui.RoleHeading).Label("Body reference")
			})
			padding := float32(0)
			display.EmptyWith(display.EmptyProps{Padding: &padding}, display.EmptySlots{Title: func() {
				ui.Text(sample).Role(ui.RoleHeading).Label("Custom empty title")
			}})
			ui.Row().Children(func() {
				font := theme.ControlFontSize(18, 0)
				ui.Text(sample).Style(s.Font("Georgia"), s.FontSize(font), s.FontWeight(500), s.LineHeight(28.0/18), s.LetterSpacing(font*-.025)).Role(ui.RoleHeading).Label("Custom title reference")
			})
			theme.Scope(theme.Preset("rose", false)).Children(func() {
				theme.MenuScope(theme.Preset("blue", false), theme.MenuOptions{Color: theme.MenuInverted}).Children(func() {
					nested = theme.FontsOf()
				})
			})
			after = theme.FontsOf()
			editor = ui.TextInputBase(draft)
			editor.Label("Font editor")
			ui.Button("Open heading dialog").OnClick(func() {
				open.Set(true)
			})
			// The close glyph otherwise overlaps the heading's stretched AX box;
			// omit it from this native text-pixel fixture and dismiss with Escape.
			overlay.Dialog(open, overlay.DialogProps{Title: sample, Description: "The description keeps the body role.", HideClose: true}, func() {
				ui.Row().Children(func() {
					ui.Text(sample).Style(s.Font("monospace"), s.FontSize(theme.ControlFontSize(14, 0)), s.FontWeight(500), s.LineHeight(1)).Role(ui.RoleHeading).Label("Dialog reference")
				})
			})
		})
	}, 700, 500, ui.TesterOptions{ReduceMotion: true})
	ink := func(name string) int { return fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, name).Bounds) }
	if nested != fonts.Normalized() || after != fonts.Normalized() {
		t.Fatalf("color/menu scopes lost role values: nested%+v after%+v", nested, after)
	}
	if heading, body := ink("Source card title"), ink("Body reference"); heading == 0 || float64(heading) > float64(body)*.75 {
		t.Fatalf("actual title pixels did not use a distinct serif: heading%d body%d", heading, body)
	}
	if title, reference := ink("Custom empty title"), ink("Custom title reference"); title < reference-1 || title > reference+1 {
		t.Fatalf("custom Empty title did not inherit wrapper heading: title%d Georgia reference%d", title, reference)
	}
	fonts.Heading = theme.FontInherit
	applyFonts()
	r.Frame()
	if heading, body := ink("Source card title"), ink("Body reference"); heading != body {
		t.Fatalf("inherit retained a stale explicit heading font: %d/%d", heading, body)
	}
	if err := r.Click("Font editor"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Frame()
	before := selection()
	fonts.Body, fonts.Heading = "Georgia", "monospace"
	applyFonts()
	r.Frame()
	if draft.Get() != "Keep this native draft" || selection() != before || !r.Focused("Font editor") {
		t.Fatalf("font role update replaced native editor/state: %q %v/%v %+v", draft.Get(), selection(), before, after)
	}
	if heading, body := ink("Source card title"), ink("Body reference"); body == 0 || float64(body) > float64(heading)*.75 {
		t.Fatalf("live roles did not change actual glyphs: heading%d body%d", heading, body)
	}
	if err := r.Click("Open heading dialog"); err != nil {
		t.Fatal(err)
	}
	r.Frame()
	// The real modal correctly removes the underlying card from accessibility.
	if heading := ink(sample); heading != ink("Dialog reference") {
		t.Fatalf("dialog source title did not use heading role: %d", heading)
	}
	r.Key(0, ui.KeyEscape)
	r.Frame()
	if open.Get() || !r.Focused("Open heading dialog") {
		t.Fatal("heading role styling changed dialog dismissal/focus")
	}
}

func TestFontScopeNativePropertiesAndDefaultLocalInheritance(t *testing.T) {
	native := *ui.LightTheme()
	native.Font, native.FontSize, native.TooltipDelay = "monospace", 17, 123*time.Millisecond
	var inside, outside, nativeRoles theme.FontRoles
	var preserved ui.Theme
	r := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(&native)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)), s.TextColor(s.RGB(0, 0, 0))).Children(func() {
			theme.FontScope(theme.FontRoles{Body: "Georgia", Heading: "monospace"}).Children(func() {
				inside, preserved = theme.FontsOf(), *c.Theme()
				theme.NativeScope().Children(func() { nativeRoles = theme.FontsOf() })
			})
			outside = theme.FontsOf()
			ui.Column().Style(s.Font("Georgia")).Children(func() {
				ui.Row().Children(func() { display.CardTitle("iiiiiiiiiiiiiiii").Role(ui.RoleHeading).Label("Local title") })
				ui.Row().Children(func() {
					ui.Text("iiiiiiiiiiiiiiii").Style(s.FontSize(theme.ControlFontSize(16, 0)), s.FontWeight(500), s.LineHeight(1.5)).Role(ui.RoleHeading).Label("Local reference")
				})
			})
			theme.FontScope(theme.FontRoles{Body: "monospace", Heading: theme.FontSystem}).Children(func() {
				ui.Row().Children(func() { display.EmptyTitle("iiiiiiiiiiiiiiii").Role(ui.RoleHeading).Label("System heading") })
			})
			// Independent system-font context, rather than another Font("")
			// under the mono theme: the two APIs must not share a false oracle.
			theme.FontScope(theme.FontRoles{Body: theme.FontSystem}).Children(func() {
				ui.Row().Children(func() {
					font := theme.ControlFontSize(18, 0)
					ui.Text("iiiiiiiiiiiiiiii").Style(s.FontSize(font), s.FontWeight(500), s.LineHeight(28.0/18), s.LetterSpacing(font*-.025)).Role(ui.RoleHeading).Label("System reference")
				})
			})
			ui.Row().Children(func() {
				font := theme.ControlFontSize(18, 0)
				ui.Text("iiiiiiiiiiiiiiii").Style(s.FontSize(font), s.FontWeight(500), s.LineHeight(28.0/18), s.LetterSpacing(font*-.025)).Role(ui.RoleHeading).Label("Mono reference")
			})
		})
	}, 700, 350)
	if inside != (theme.FontRoles{Body: "Georgia", Heading: "monospace"}) || outside != (theme.FontRoles{Body: "monospace", Heading: theme.FontInherit}) || nativeRoles != (theme.FontRoles{Body: "Georgia", Heading: theme.FontInherit}) {
		t.Fatalf("scope/native role boundary: %+v %+v %+v", inside, outside, nativeRoles)
	}
	preserved.Font = native.Font
	if preserved != native {
		t.Fatal("font-only scope changed non-font native properties")
	}
	for _, pair := range [][2]string{{"Local title", "Local reference"}, {"System heading", "System reference"}} {
		a := fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, pair[0]).Bounds)
		b := fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, pair[1]).Bounds)
		if a == 0 || a != b {
			t.Fatalf("default inheritance/explicit system pixels %v: %d/%d", pair, a, b)
		}
	}
	system := fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, "System heading").Bounds)
	mono := fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, "Mono reference").Bounds)
	t.Logf("native ink widths: explicit system heading=%d system-body reference=%d mono reference=%d", system, fontInkWidth(r.Image(), fontAccess(t, r, ui.RoleHeading, "System reference").Bounds), mono)
	if system == mono {
		t.Fatal("explicit system heading still inherits the mono body")
	}
}
