package conversation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestMessageProfilesMatchPinnedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                        string
		Font, Line, RowGap, ContentGap, GroupGap, ScrollGap float32
		MetadataFont, MetadataLine, MetadataX, Tracking     float32
		Uppercase                                           bool
	}
	raw, err := os.ReadFile("testdata/message-style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture) != len(theme.Styles()) {
		t.Fatal("message style inventory differs from fixed CSS")
	}
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			style, want := messageStyleOf(preset), fixture[preset]
			got := metrics{
				SourceSHA256: want.SourceSHA256, Font: style.font, Line: style.line,
				RowGap: style.rowGap, ContentGap: style.contentGap, GroupGap: style.groupGap, ScrollGap: style.scrollGap,
				MetadataFont: style.metadataFont, MetadataLine: style.metadataLine, MetadataX: style.metadataX, Tracking: style.tracking, Uppercase: style.uppercase,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Fatalf("profile=%+v, fixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = preset
			r := ui.NewTester(func(c *ui.Context) {
				theme.Scope(c, tokens).FillWidth().Children(func() {
					MessageGroup(c, func(c *ui.Context) {
						MessageWith(c, MessageProps{Sender: "ileti", Label: "First article"}, MessageSlots{
							Avatar:  func(c *ui.Context) { ui.Box(c).Size(32, 32) },
							Content: func(c *ui.Context) { ui.Text(c, "Message body") },
							Footer:  func(c *ui.Context) { MessageMetadataText(c, "bildirim") },
						})
						MessageWith(c, MessageProps{Sender: "other", Label: "Ghost article", Ghost: true}, MessageSlots{})
					})
				})
			}, 440, 260)
			r.SetLocale("tr-TR")
			header := bubbleNode(t, r, ui.RoleText, "ileti").Bounds
			body := bubbleNode(t, r, ui.RoleText, "Message body").Bounds
			footer := bubbleNode(t, r, ui.RoleText, "bildirim").Bounds
			first := bubbleNode(t, r, ui.RoleArticle, "First article").Bounds
			second := bubbleNode(t, r, ui.RoleArticle, "Ghost article").Bounds
			ghostHeader := bubbleNode(t, r, ui.RoleText, "other").Bounds
			near := func(a, b float32) bool { return math.Abs(float64(a-b)) < .1 }
			if !near(body.X, 32+want.RowGap) || !near(header.X-body.X, want.MetadataX) ||
				!near(footer.X-body.X, want.MetadataX) || !near(body.Y-header.Y-header.H, want.ContentGap) ||
				!near(footer.Y-body.Y-body.H, want.ContentGap) || !near(second.Y-first.Y-first.H, want.GroupGap) ||
				!near(header.H, want.MetadataFont*want.MetadataLine) || !near(body.H, want.Font*want.Line) ||
				!near(ghostHeader.X, second.X) {
				t.Fatalf("native message geometry header=%+v body=%+v footer=%+v articles=%+v/%+v ghost header=%+v",
					header, body, footer, first, second, ghostHeader)
			}
		})
	}
}

func TestMessageSeraMetadataPaintsLocalizedUppercaseWithOriginalName(t *testing.T) {
	tokens := theme.Light()
	tokens.Style = theme.StyleSera
	render := func(reference bool) *ui.Tester {
		r := ui.NewTester(func(c *ui.Context) {
			theme.Scope(c, tokens).Padding(20).Children(func() {
				MessageFooter(c, func(c *ui.Context) {
					if reference {
						ui.Text(c, "BİLDİRİM")
					} else {
						MessageMetadataText(c, "bildirim")
					}
				})
			})
		}, 180, 80)
		r.SetLocale("tr-TR")
		return r
	}
	actual, reference := render(false), render(true)
	bubbleNode(t, actual, ui.RoleText, "bildirim")
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
		t.Fatal("Sera metadata did not paint the localized uppercase text")
	}
}

func TestMessageScrollerRestyleKeepsReadingPositionAndUsesNewCommandGeometry(t *testing.T) {
	zero := float32(0)
	for _, tc := range []struct {
		name string
		gap  *float32
	}{{"theme gap", nil}, {"explicit zero gap", &zero}} {
		t.Run(tc.name, func(t *testing.T) {
			tokens := theme.Light()
			var state MessageScrollerState
			auto := false
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Direction(ui.RightToLeft).Children(func() {
					MessageScrollerWith(c, &state, MessageScrollerProviderProps{DefaultScrollPosition: MessageScrollerStart, AutoScroll: auto}, func(c *ui.Context) {
						MessageScrollerViewport(c, MessageScrollerViewportProps{}, func(c *ui.Context) {
							MessageScrollerContent(c, MessageScrollerContentProps{Gap: tc.gap}, func(c *ui.Context) {
								for i := range 24 {
									id := fmt.Sprintf("entry-%02d", i)
									MessageScrollerItem(c, MessageScrollerItemProps{ID: id}, func(c *ui.Context) {
										MessageWith(c, MessageProps{Sender: "Reader", Label: id}, MessageSlots{
											Content: func(c *ui.Context) { ui.Box(c).Height(52) },
										})
									})
								}
							})
						})
					})
				})
			}, 440, 240, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.Scroll(200, 100, 0, 920)
			scrollerIdle(t, r)
			if state.prepend == nil || state.Scroll.Y <= 100 || state.Mode() != MessageScrollerFree {
				t.Fatalf("did not enter free reading mode: y=%v mode=%s", state.Scroll.Y, state.Mode())
			}
			id := state.prepend.id
			before := bubbleNode(t, r, ui.RoleArticle, id).Bounds.Y
			tokens.Style = theme.StyleLyra
			r.Frame()
			scrollerIdle(t, r)
			after := bubbleNode(t, r, ui.RoleArticle, id).Bounds.Y
			if state.Mode() != MessageScrollerFree || math.Abs(float64(before-after)) > .5 {
				t.Fatalf("restyling moved %s from %v to %v (mode=%s)", id, before, after, state.Mode())
			}
			wantGap := float32(24)
			if tc.gap != nil {
				wantGap = *tc.gap
			}
			if got := state.rows[1].top - state.rows[0].top - state.rows[0].height; got != wantGap {
				t.Fatalf("restyled gap=%v, want %v", got, wantGap)
			}

			tokens.Style = theme.StyleSera
			if !state.ScrollToMessage("entry-17") {
				t.Fatal("current row ID was rejected")
			}
			r.Frame()
			scrollerIdle(t, r)
			target := bubbleNode(t, r, ui.RoleArticle, "entry-17").Bounds
			if math.Abs(float64(target.Y)) > .5 || math.Abs(float64(state.Scroll.Y-state.rows[17].top)) > .5 {
				t.Fatalf("explicit command did not use the new layout: bounds=%+v y=%v target=%v", target, state.Scroll.Y, state.rows[17].top)
			}
			auto = true
			state.ScrollToEnd()
			r.Frame()
			scrollerIdle(t, r)
			tokens.Style = theme.StyleMira
			r.Frame()
			scrollerIdle(t, r)
			if state.Mode() != MessageScrollerFollowing || math.Abs(float64(state.Scroll.Y-state.Scroll.MaxY)) > .5 {
				t.Fatalf("restyling interrupted bottom following: y=%v max=%v mode=%s", state.Scroll.Y, state.Scroll.MaxY, state.Mode())
			}
		})
	}
}
