package display

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAlertAndEmptyStylesMatchFixedCSS(t *testing.T) {
	type alertMetrics struct {
		Radius, X, Y, Gap, IconGap, Icon, IconTop, Font float32
		ParagraphGap, ActionTop, ActionEnd              float32
		Weight                                          int
		Stripe                                          bool
	}
	type emptyMetrics struct {
		Radius, Padding, HeaderGap, DescriptionTop, MediaSize, MediaRadius float32
		Icon, Font, ContentGap, TitleFont                                  float32
		Weight                                                             int
		Uppercase                                                          bool
	}
	data, err := os.ReadFile("testdata/shadcn-status/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]struct {
		SourceSHA256 string
		Alert        alertMetrics
		Empty        emptyMetrics
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("status style inventory differs from fixed CSS")
	}
	for _, style := range theme.Styles() {
		t.Run(string(style), func(t *testing.T) {
			want, a, e := fixture[style], alertStyleOf(style), emptyStyleOf(style)
			alert := alertMetrics{Radius: a.radius, X: a.x, Y: a.y, Gap: a.gap, IconGap: a.iconGap, Icon: a.icon, IconTop: a.iconTop,
				Font: a.font, ParagraphGap: a.paragraphGap, ActionTop: a.actionTop, ActionEnd: a.actionEnd, Weight: a.weight, Stripe: a.stripe}
			if len(want.SourceSHA256) != 64 || alert != want.Alert {
				t.Errorf("Alert profile=%+v, fixed CSS=%+v", alert, want.Alert)
			}
			empty := emptyMetrics{Radius: e.radius, Padding: e.padding, HeaderGap: e.headerGap, DescriptionTop: e.descriptionTop,
				MediaSize: e.mediaSize, MediaRadius: e.mediaRadius, Icon: e.icon, Font: e.font, ContentGap: e.contentGap,
				TitleFont: e.titleFont, Weight: e.titleWeight, Uppercase: e.uppercase}
			if empty != want.Empty {
				t.Errorf("Empty profile=%+v, fixed CSS=%+v", empty, want.Empty)
			}
			tokens := theme.Light()
			tokens.Style = style
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(20).Gap(8).Children(func() {
					AlertWith(c, AlertProps{Icon: surfaceGlyph, Title: "Account", Description: "Signed in", Label: "Notice"}, AlertSlots{
						Action: func(c *ui.Context) { ui.Button(c, "Dismiss").Width(52) },
					}).Width(330)
					EmptyWith(c, EmptyProps{Label: "Empty box"}, EmptySlots{Header: func(c *ui.Context) {
						EmptyMedia(c, EmptyMediaProps{Label: "Files icon", Variant: EmptyMediaIcon, Icon: surfaceGlyph})
						EmptyTitle(c, "No files")
						EmptyDescription(c, "Add a file to begin")
					}}).Grow(0)
				})
			}, 400, 370)
			frame := surfaceAccess(t, r, ui.RoleAlert, "Notice").Bounds
			button := surfaceAccess(t, r, ui.RoleButton, "Dismiss").Bounds
			title, titleOK := r.Find("Account")
			if !titleOK || title.X-frame.X != want.Alert.X+want.Alert.Icon+want.Alert.IconGap+1 || title.Y-frame.Y != want.Alert.Y+1 ||
				button.Y-frame.Y != want.Alert.ActionTop+1 || frame.X+frame.W-button.X-button.W != want.Alert.ActionEnd+1 {
				t.Errorf("native alert insets: frame=%+v title=%+v action=%+v", frame, title, button)
			}
			box := surfaceAccess(t, r, ui.RoleGroup, "Empty box").Bounds
			media := surfaceAccess(t, r, ui.RoleImage, "Files icon").Bounds
			title, titleOK = r.Find("No files")
			description, descriptionOK := r.Find("Add a file to begin")
			if !titleOK || !descriptionOK || media.W != want.Empty.MediaSize || media.H != want.Empty.MediaSize || media.Y-box.Y != want.Empty.Padding ||
				description.Y-title.Y-title.H != want.Empty.HeaderGap+want.Empty.DescriptionTop {
				t.Errorf("native empty insets: box=%+v icon=%+v title=%+v description=%+v", box, media, title, description)
			}
		})
	}
}

func TestAlertSeraStripePaintsAtLogicalStart(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	tokens.Foreground, tokens.Destructive, tokens.Border = ui.RGB(20, 130, 40), ui.RGB(220, 25, 70), ui.RGB(32, 60, 143)
	r := ui.NewTester(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Padding(20).Gap(12).Children(func() {
			Alert(c, AlertProps{Label: "Success", Title: "All set"}).Width(200)
			Alert(c, AlertProps{Label: "Error", Title: "Try again", Destructive: true}).Width(200)
		})
	}, 270, 170)
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		r.SetDirection(direction)
		for label, stripe := range map[string]ui.Color{"Success": tokens.Foreground, "Error": tokens.Destructive} {
			bounds := surfaceAccess(t, r, ui.RoleAlert, label).Bounds
			x, y := int(bounds.X), int(bounds.Y+bounds.H/2)
			step := 1
			if direction == ui.RightToLeft {
				x, step = int(bounds.X+bounds.W)-1, -1
			}
			img := r.Image()
			want := color.RGBA{R: stripe.R, G: stripe.G, B: stripe.B, A: stripe.A}
			if img.RGBAAt(x, y) != want || img.RGBAAt(x+step, y) != want || img.RGBAAt(x+2*step, y) == want {
				t.Errorf("%s %s did not paint a two-DIP stripe at the logical start", direction, label)
			}
		}
	}
}
