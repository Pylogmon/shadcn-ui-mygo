package overlay

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestModalStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                                  string
		Shade, Blur, DialogWidth, DialogPadding, DialogGap            float32
		DialogRadius, DialogRadiusCap, Ring, DarkRing                 float32
		DialogCloseInset, SheetCloseInset, DialogCloseSize            float32
		AlertWidth, SmallAlertWidth, AlertGap, MediaSize, MediaRadius float32
		MediaIcon, SheetPadding, SheetGap                             float32
		FooterFill                                                    bool
	}
	data, err := os.ReadFile("testdata/shadcn-modals/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("modal style inventory differs from fixed CSS")
	}
	for _, style := range theme.Styles() {
		t.Run(string(style), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Style = style
			want, s := fixture[style], modalStyleOf(tokens)
			got := metrics{SourceSHA256: want.SourceSHA256, Shade: s.shade, Blur: s.blur, DialogWidth: s.width, DialogPadding: s.padding, DialogGap: s.gap,
				DialogRadius: s.radius, DialogRadiusCap: s.radiusCap, Ring: s.ring, DarkRing: s.darkRing,
				DialogCloseInset: s.dialogClose.inset, SheetCloseInset: s.sheetClose.inset, DialogCloseSize: s.dialogClose.size,
				AlertWidth: s.alertWidth, SmallAlertWidth: s.smallAlertWidth, AlertGap: s.alertGap, MediaSize: s.mediaSize,
				MediaRadius: s.mediaRadius, MediaIcon: s.mediaIcon, SheetPadding: s.sheetPadding, SheetGap: s.sheetGap, FooterFill: s.footerFill}
			if len(want.SourceSHA256) != 64 || want != got {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			open := true
			tester := func(build func(*ui.Context)) *ui.Tester {
				return ui.NewTesterWith(func(c *ui.Context) { theme.Scope(c, tokens).Fill().Children(func() { build(c) }) },
					760, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
			}
			r := tester(func(c *ui.Context) {
				Dialog(c, &open, DialogProps{Title: "Styled dialog", Footer: func() { ui.Button(c, "Submit") }}, func() { ui.Button(c, "Edit") })
			})
			panel := dialogBounds(t, r, ui.RoleDialog, "Styled dialog")
			body := dialogBounds(t, r, ui.RoleButton, "Edit")
			close := dialogBounds(t, r, ui.RoleButton, "Close dialog")
			if panel.W != want.DialogWidth || body.X-panel.X != 1+want.DialogPadding || close.W != want.DialogCloseSize ||
				panel.X+panel.W-close.X-close.W != 1+want.DialogCloseInset {
				t.Errorf("dialog profile bounds: panel=%+v body=%+v close=%+v", panel, body, close)
			}
			for _, small := range []bool{false, true} {
				r = tester(func(c *ui.Context) {
					AlertDialog(c, &open, AlertDialogProps{Title: "Styled warning", Small: small,
						Media: func() { ui.Box(c).Fill().Role(ui.RoleImage).Label("Warning graphic") }})
				})
				panel := dialogBounds(t, r, ui.RoleAlertDialog, "Styled warning")
				media := dialogBounds(t, r, ui.RoleImage, "Warning graphic")
				width := want.AlertWidth
				if small {
					width = want.SmallAlertWidth
				}
				if panel.W != width || media.W != want.MediaSize || media.H != want.MediaSize || !r.Focused("Cancel") {
					t.Errorf("AlertDialog (small=%v) lost actual profile or cancel autofocus: panel=%+v media=%+v", small, panel, media)
				}
			}
			r = tester(func(c *ui.Context) {
				Sheet(c, &open, SheetProps{Title: "Styled sheet", Side: Right, Footer: func() { ui.Button(c, "Save"); ui.Button(c, "Cancel") }},
					func() { ui.Button(c, "Change") })
			})
			panel = dialogBounds(t, r, ui.RoleDialog, "Styled sheet")
			body = dialogBounds(t, r, ui.RoleButton, "Change")
			close = dialogBounds(t, r, ui.RoleButton, "Close sheet")
			save, cancel := dialogBounds(t, r, ui.RoleButton, "Save"), dialogBounds(t, r, ui.RoleButton, "Cancel")
			if panel.W != 384 || body.X-panel.X != 1+want.SheetPadding || close.W != want.DialogCloseSize ||
				panel.X+panel.W-close.X-close.W != want.SheetCloseInset || cancel.Y != save.Y+save.H+8 {
				t.Errorf("sheet profile bounds: panel=%+v body=%+v close=%+v Save=%+v Cancel=%+v", panel, body, close, save, cancel)
			}
		})
	}
}

func TestDialogBackdropBlursAndHonorsReduceTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleLuma
	open := true
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			ui.Row(c).Fill().Children(func() {
				ui.Box(c).WidthPercent(50).FillHeight().Background(ui.RGB(255, 0, 0))
				ui.Box(c).WidthPercent(50).FillHeight().Background(ui.RGB(0, 0, 255))
			})
			Dialog(c, &open, DialogProps{Title: "Backdrop", Width: 180}, nil)
		})
	}, 400, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	blurred := r.Image().RGBAAt(198, 14)
	r.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	flat := r.Image().RGBAAt(198, 14)
	if blurred.R == 0 || blurred.B < 10 || flat.B != 0 || flat.R < 175 || flat.R > 182 {
		t.Fatalf("expected a mixed backdrop with the same .3 tint without blur under ReduceTransparency: blurred=%v flat=%v", blurred, flat)
	}
}

func TestDialogRestylingPreservesNativeEditorAndReturnFocus(t *testing.T) {
	tokens := theme.Light()
	var opener ui.Handle
	open, draft := false, "existing draft"
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			if ui.Button(c, "Open settings").Bind(&opener).Clicked() {
				open = true
			}
			Dialog(c, &open, DialogProps{Title: "ilerleme", ReturnFocus: &opener}, func() {
				control.Input(c, &draft, control.InputProps{Label: "Draft"})
			})
		})
	}, 630, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: true}})
	r.SetLocale("tr-TR")
	if err := r.Click("Open settings"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	r.Command("selectAll")
	tokens.Style = theme.StyleSera
	r.Frame()
	dialogBounds(t, r, ui.RoleDialog, "ilerleme")
	dialogBounds(t, r, ui.RoleHeading, "ilerleme")
	if !r.Focused("Draft") {
		t.Fatal("restyling lost native editor focus")
	}
	r.Type("replacement")
	if draft != "replacement" {
		t.Fatalf("restyling lost the original selection: %q", draft)
	}
	r.Key(0, ui.KeyEscape)
	if open || !r.Focused("Open settings") {
		t.Fatal("Escape did not dismiss the restyled dialog and return focus")
	}
}
