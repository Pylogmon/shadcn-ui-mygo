package conversation

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestAttachmentProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		Media, Gap, Font, Line              float32
		ContentX, ContentY, MediaPad        float32
		CardRadius, MediaRadius, FocusAlpha float32
	}
	raw, err := os.ReadFile("testdata/attachment-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]struct {
		SourceSHA256 string
		Sizes        map[string]metrics
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("attachment style inventory differs from the fixed CSS")
	}
	for _, preset := range theme.Styles() {
		for index, name := range []string{"default", "sm", "xs"} {
			t.Run(string(preset)+"/"+name, func(t *testing.T) {
				size := AttachmentSize(index)
				s, want := attachmentStyleOf(preset, size), fixture[preset].Sizes[name]
				got := metrics{
					Media: s.media, Gap: s.gap, Font: s.font, Line: s.line,
					ContentX: s.contentX, ContentY: s.contentY, MediaPad: s.mediaPad,
					CardRadius: s.cardRadius, MediaRadius: s.mediaRadius, FocusAlpha: s.focusAlpha,
				}
				if len(fixture[preset].SourceSHA256) != 64 || got != want {
					t.Fatalf("profile=%+v, fixed CSS=%+v", got, want)
				}
				tokens := theme.Light()
				tokens.Style, tokens.Radius = preset, 10
				tokens.Card, tokens.Border = ui.RGB(220, 20, 40), ui.RGB(220, 20, 40)
				tokens.Muted, tokens.Ring = ui.RGB(30, 180, 80), ui.RGB(0, 0, 0)
				r := ui.NewTesterWith(func(c *ui.Context) {
					theme.Scope(c, tokens).Fill().Padding(24).Gap(16).Background(ui.RGB(255, 255, 255)).Children(func() {
						AttachmentWith(c, AttachmentProps{Name: "Media card", Size: size}, func(a *AttachmentParts) {
							a.Media(AttachmentIconMedia, nil).Role(ui.RoleImage).Label("Media slot")
							a.Content(func(child *ui.Context) { ui.Box(child).Height(12) }).Role(ui.RoleGroup).Label("Details")
							a.ButtonTrigger("Open card")
						}).Root.Width(300)
						AttachmentWith(c, AttachmentProps{Name: "Text card", Size: size}, func(a *AttachmentParts) {
							a.Content(func(child *ui.Context) { ui.Box(child).Height(12) }).Role(ui.RoleGroup).Label("Text slot")
						}).Root.Width(300)
					})
				}, 400, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				card := bubbleNode(t, r, ui.RoleGroup, "Media card").Bounds
				media := bubbleNode(t, r, ui.RoleImage, "Media slot").Bounds
				detail := bubbleNode(t, r, ui.RoleGroup, "Details").Bounds
				textCard := bubbleNode(t, r, ui.RoleGroup, "Text card").Bounds
				text := bubbleNode(t, r, ui.RoleGroup, "Text slot").Bounds
				if media.W != want.Media || media.H != want.Media ||
					media.X-card.X != want.MediaPad+1 || media.Y-card.Y != want.MediaPad+1 ||
					detail.X-media.X-media.W != want.Gap ||
					text.X-textCard.X != want.ContentX+1 || text.Y-textCard.Y != want.ContentY+1 {
					t.Fatalf("media=%v card=%v detail=%v text=%v text card=%v", media, card, detail, text, textCard)
				}
				picture := r.Image()
				cardCorner := picture.RGBAAt(int(card.X)+1, int(card.Y)+1)
				mediaCorner := picture.RGBAAt(int(media.X)+1, int(media.Y)+1)
				if (cardCorner.G == 20) != (want.CardRadius == 0) ||
					(mediaCorner.G == 180) != (want.MediaRadius == 0) {
					t.Fatalf("unexpected preset clipping: card=%v media=%v", cardCorner, mediaCorner)
				}
				r.Key(0, ui.KeyTab)
				image := r.Image()
				y := int(card.Y + card.H/2)
				center := image.RGBAAt(int(card.X)-1, y)
				outside := image.RGBAAt(int(card.X)-2, y)
				if !r.Focused("Open card") || absAttachment(int(center.R)-int(255*(1-want.FocusAlpha))) > 12 ||
					outside != (color.RGBA{255, 255, 255, 255}) {
					t.Fatalf("focus ring=%v outside=%v alpha=%v", center, outside, want.FocusAlpha)
				}
			})
		}
	}
}
