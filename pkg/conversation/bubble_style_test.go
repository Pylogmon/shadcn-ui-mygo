package conversation

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestBubbleProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                        string
		X, Y, Font, Radius, FocusRing, FocusAlpha           float32
		ReactionX, ReactionFont, ReactionLine, ReactionRing float32
		SquareReaction                                      bool
	}
	data, err := os.ReadFile("testdata/bubble-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("bubble style inventory differs from the fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			style, want := bubbleStyleOf(preset), fixture[preset]
			got := metrics{
				SourceSHA256: want.SourceSHA256, X: style.x, Y: style.y, Font: style.font,
				Radius: style.radius, FocusRing: style.focusRing, FocusAlpha: style.focusAlpha,
				ReactionX: style.reactionX, ReactionFont: style.reactionFont, ReactionLine: style.reactionLine,
				ReactionRing: style.reactionRing, SquareReaction: style.squareReaction,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v, fixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style, tokens.Radius = preset, 10
			tokens.Primary, tokens.Ring = ui.RGB(220, 20, 40), ui.RGB(0, 0, 0)
			tokens.Card, tokens.Muted = ui.RGB(20, 90, 160), ui.RGB(100, 160, 80)
			white := color.RGBA{255, 255, 255, 255}
			var sampleW float32
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Padding(48).Background(ui.RGB(255, 255, 255)).Children(func() {
					BubbleWith(c, BubbleProps{Trigger: &BubbleTrigger{Label: "Face"}}, BubbleSlots{
						Content: func(child *ui.Context, p BubbleContentProps) {
							BubbleContent(child, p, func() { ui.Box(child).Size(90, 32) })
						},
						Reactions: func(child *ui.Context) {
							BubbleReactions(child, BubbleReactionsProps{Label: "Passive reactions", Side: BubbleReactionTop}, func() {
								ui.Text(child, "Like").Draw(func(_ *ui.Painter, bounds ui.Rect) { sampleW = bounds.W })
							})
						},
					})
				})
			}, 440, 280, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			face := bubbleNode(t, r, ui.RoleButton, "Face").Bounds
			pill := bubbleNode(t, r, ui.RoleImage, "Passive reactions").Bounds
			if face.W != 90+2*(want.X+1) || face.H != 32+2*(want.Y+1) ||
				sampleW <= 0 || pill.W != sampleW+2*want.ReactionX {
				t.Fatalf("unexpected theme padding: face=%+v pill=%+v reaction text width=%v", face, pill, sampleW)
			}
			image := r.Image()
			x, y := int(face.X), int(face.Y+face.H/2)
			corner := image.RGBAAt(x+2, int(face.Y)+2)
			if (corner.G < 45) != (want.Radius == 0) {
				t.Fatalf("unexpected face corner for radius multiplier %v: %v", want.Radius, corner)
			}
			pillCorner := image.RGBAAt(int(math.Ceil(float64(pill.X)))+1, int(math.Ceil(float64(pill.Y)))+1)
			if (pillCorner == (color.RGBA{100, 160, 80, 255})) != want.SquareReaction {
				t.Fatalf("unexpected reaction corner: square=%v pixel=%v", want.SquareReaction, pillCorner)
			}
			pillSide := int(pill.Y + pill.H/2)
			ringX := int(math.Ceil(float64(pill.X - want.ReactionRing)))
			ringPixel := image.RGBAAt(ringX, pillSide)
			outsidePill := image.RGBAAt(ringX-2, pillSide)
			if abs(int(ringPixel.R)-20) > 12 || abs(int(ringPixel.G)-90) > 12 || abs(int(ringPixel.B)-160) > 12 || outsidePill != white {
				t.Fatalf("unexpected reaction ring: center=%v outside=%v pill=%+v", ringPixel, outsidePill, pill)
			}
			r.Key(0, ui.KeyTab)
			image = r.Image()
			if !r.Focused("Face") {
				t.Fatal("missing native keyboard focus")
			}
			ringStart := image.RGBAAt(x-int(want.FocusRing), y)
			ring := image.RGBAAt(x-1, y)
			edge := image.RGBAAt(x-int(want.FocusRing)-1, y)
			if abs(int(ring.R)-int(255*(1-want.FocusAlpha))) > 2 || ringStart.R > 240 || edge != white {
				t.Fatalf("unexpected focus ring: center=%v edge=%v outside=%v, width=%v alpha=%v", ring, ringStart, edge, want.FocusRing, want.FocusAlpha)
			}
		})
	}
}
