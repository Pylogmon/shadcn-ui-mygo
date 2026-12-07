package conversation

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestMarkerDefaultIsSourceStaticWithoutLiveStatus(t *testing.T) {
	r := ui.NewTester(func() { theme.Apply(); Marker("Today", MarkerProps{}) }, 400, 180)
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleStatus || node.Role == ui.RoleButton || node.Role == ui.RoleLink {
			t.Fatal("source default marker became a live or interactive control")
		}
	}
	if !r.HasText("Today") {
		t.Fatal("static marker text missing")
	}
}

func markerAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	node, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing role%d %q", role, name)
	}
	return node
}

func TestMarkerSourceDefaultAndBorderUse14pxInheritedFontPixels(t *testing.T) {
	for _, variant := range []MarkerVariant{Inline, Bordered} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			render := func(marker bool) *ui.Tester {
				return ui.NewTester(func() {
					tokens := theme.Light()
					tokens.MutedForeground = s.RGB(20, 90, 160)
					native := tokens.Theme()
					native.Font = "monospace"
					ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.FontWeight(700)).Children(func() {
						if marker {
							Marker("Native text", MarkerProps{Variant: variant})
						} else {
							row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(16), s.Gap(8), s.Align(s.Center), s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground))
							if variant == Bordered {
								row.Style(s.BorderColor(tokens.Border), s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0))
							}
							row.Children(func() { ui.Text("Native text") })
						}
					})
				}, 400, 140)
			}
			actual, reference := render(true), render(false)
			if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
				t.Fatal("marker replaced source typography or native theme/token inheritance")
			}
		})
	}
}

func TestMarkerEmptyRootAndDecorativeIconUseSourceMinimum(t *testing.T) {
	for _, icon := range []bool{false, true} {
		t.Run(fmt.Sprint(icon), func(t *testing.T) {
			var bounds ui.Rect
			r := ui.NewTester(func() {
				theme.Apply()
				MarkerWith(MarkerProps{}, func() {
					if icon {
						MarkerIcon(traceChevronIcon)
					}
				}).Draw(func(_ *ui.Painter, r ui.Rect) { bounds = r })
			}, 300, 100)
			if bounds.H != 16 || bounds.W != 300 {
				t.Fatalf("source minimum/root width lost: %v", bounds)
			}
			for _, node := range r.AccessAll() {
				if node.Role == ui.RoleImage || node.Focusable {
					t.Fatal("decorative marker icon became an AX/input control")
				}
			}
		})
	}
}

func TestMarkerSeparatorCentersContentAndPaintsPhysicalLinesInRTL(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Border = s.RGB(210, 20, 80)
			var content, root ui.Rect
			r := ui.NewTester(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					MarkerWith(MarkerProps{Variant: Separator}, func() {
						MarkerContent(func() { MarkerText("Worked for42s") }).Draw(func(_ *ui.Painter, r ui.Rect) { content = r })
					}).Draw(func(_ *ui.Painter, r ui.Rect) { root = r })
				})
			}, 400, 140)
			r.SetDirection(direction)
			if math.Abs(float64(content.X+content.W/2-200)) > .1 {
				t.Fatalf("source separator content not centered: %v", content)
			}
			image := r.Image()
			y := int(root.Y + root.H/2)
			want := color.RGBA{tokens.Border.R, tokens.Border.G, tokens.Border.B, 255}
			if image.RGBAAt(10, y) != want || image.RGBAAt(390, y) != want || root.H != 20 {
				t.Fatal("source separator lines/minimum text geometry missing")
			}
		})
	}
}

func TestMarkerNativeRootButtonAndAnchorKeepKeyboardAndDisabledSemantics(t *testing.T) {
	for _, kind := range []MarkerTriggerKind{MarkerButton, MarkerAnchor} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			disabled := ui.NewSignal(false)
			calls := 0
			r := ui.NewTesterWith(func() {
				theme.Apply()
				MarkerWith(MarkerProps{DisabledSource: disabled.Get, Trigger: &MarkerTrigger{Kind: kind, Label: "Marker action", URL: "https://example.com/marker", OnActivate: func() { calls++ }}}, func() {
					MarkerIcon(traceChevronIcon)
					MarkerContent(func() { MarkerText("Marker action") })
				})
			}, 400, 180, ui.TesterOptions{ReduceMotion: true})
			if err := r.Click("Marker action"); err != nil {
				t.Fatal(err)
			}
			r.Key(0, ui.KeyEnter)
			r.Key(0, ui.KeySpace)
			want := 3
			if kind == MarkerAnchor {
				want = 2
				if len(r.OpenedURLs()) != 2 {
					t.Fatal("actual marker anchor did not open native URL exactly twice")
				}
			}
			if calls != want {
				t.Fatalf("native delivery=%d want%d", calls, want)
			}
			disabled.Set(true)
			r.Frame()
			before := calls
			urls := len(r.OpenedURLs())
			r.Key(0, ui.KeyEnter)
			r.Key(0, ui.KeySpace)
			role := ui.RoleButton
			if kind == MarkerAnchor {
				role = ui.RoleLink
			}
			node := markerAccess(t, r, role, "Marker action")
			r.ClickAt(ui.Point{X: node.Bounds.X + 10, Y: node.Bounds.Y + node.Bounds.H/2})
			if !node.Disabled || calls != before || len(r.OpenedURLs()) != urls {
				t.Fatal("disabled marker activated through native input")
			}
		})
	}
}

func TestMarkerStatusIsExplicitAndLeavesLiveAnnouncementsToNativeRole(t *testing.T) {
	text := ui.NewSignal("Checking logs")
	r := ui.NewTester(func() { theme.Apply(); Marker("", MarkerProps{TextSource: text.Get, Status: true}) }, 400, 120)
	markerAccess(t, r, ui.RoleStatus, text.Peek())
	r.Announcements()
	text.Set("Logs checked")
	r.Frame()
	markerAccess(t, r, ui.RoleStatus, text.Peek())
	// Tester.Announcements only observes Context.Announce; actual RoleStatus
	// updates are delivered by native accessibility, without a second explicit
	// announcement that would read the same text twice with a screen reader.
	r.Frame()
	if got := r.Announcements(); len(got) != 0 {
		t.Fatalf("idle status repeated announcement: %q", got)
	}
}

func TestMarkerShimmerUsesNativeGlyphsAndStopsWhenUnset(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			active := ui.NewSignal(true)
			r := ui.NewTester(func() {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() { Marker("Native 字形 working", MarkerProps{ShimmerSource: active.Get, Status: true}) })
			}, 400, 140)
			before := append([]byte(nil), r.Image().Pix...)
			r.Advance(time.Second)
			if bytes.Equal(before, r.Image().Pix) || !r.FrameRequested() {
				t.Fatal("marker shimmer did not affect actual native glyphs")
			}
			markerAccess(t, r, ui.RoleStatus, "Native 字形 working")
			active.Set(false)
			r.Frame()
			stable := append([]byte(nil), r.Image().Pix...)
			r.Advance(3 * time.Second)
			if !bytes.Equal(stable, r.Image().Pix) || r.FrameRequested() {
				t.Fatal("inactive marker retained shimmer work")
			}
		})
	}
}

func TestMarkerArbitraryNativeContentComposesWithAccordionAndDrawer(t *testing.T) {
	open, drawer := ui.NewSignal(false), ui.NewSignal(false)
	r := ui.NewTesterWith(func() {
		theme.Apply()
		display.CollapsibleWith(open, display.CollapsibleProps{Label: "Accordion marker", Trigger: func(trigger ui.Element) { trigger.Children(func() { Marker("Worked for42s", MarkerProps{}) }) }, Content: func() { ui.Text("Native accordion details") }})
		MarkerWith(MarkerProps{Variant: Separator}, func() {
			control.Button("Explore files", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				drawer.Set(true)
			})
		})
		overlay.Drawer(drawer, overlay.DrawerProps{Title: "File activity", Side: overlay.Right}, func() { ui.Text("Four files") })
	}, 400, 300, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Accordion marker"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !r.HasText("Native accordion details") {
		t.Fatal("passive marker interfered with native disclosure input")
	}
	if err := r.Click("Explore files"); err != nil {
		t.Fatal(err)
	}
	markerAccess(t, r, ui.RoleDialog, "File activity")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Explore files") {
		t.Fatal("native drawer did not return focus to custom marker content")
	}
}

func TestMarkerBorderUsesOnlySourceBottomBorderAndPadding(t *testing.T) {
	var bounds ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		Marker("Border marker", MarkerProps{Variant: Bordered}).Draw(func(_ *ui.Painter, r ui.Rect) { bounds = r })
	}, 400, 180)
	text, _ := r.Find("Border marker")
	if bounds.H != 29 || text.X != 0 {
		t.Fatalf("source border variant should be20+8+1 tall without inset: bounds=%v text=%v", bounds, text)
	}
}

func TestMarkerKeyedPrependEmptyIconAndContentKeepNativeEditorIdentity(t *testing.T) {
	prepend, icon := false, false
	draft := ui.NewSignal("draft")
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			if prepend {
				Marker("Earlier", MarkerProps{Key: "earlier"})
			}
			MarkerWith(MarkerProps{Key: "live"}, func() {
				if icon {
					MarkerIcon(nil, MarkerIconProps{Content: func() {}})
				}
				MarkerContent(func() {
					control.Input(draft, control.InputProps{Label: "Marker draft"}).Style(s.Width(180))
				})
			})
		})
	}, 400, 200)
	if err := r.Click("Marker draft"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	prepend, icon = true, true
	r.Frame()
	r.Type("replacement")
	if draft.Get() != "replacement" || !r.Focused("Marker draft") {
		t.Fatal("marker keyed prepend or empty icon changed native selection")
	}
	r.Compose("文", 1)
	icon = false
	r.Frame()
	r.Type("文")
	if draft.Get() != "replacement文" {
		t.Fatalf("marker slot toggle lost native IME composition: %q", draft.Get())
	}
}

func TestMarkerLongTextWrapsAndUsesNativeSelectionInBothDirections(t *testing.T) {
	text := strings.Repeat("Long native text 字形 ", 8)
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			var root, content ui.Rect
			r := ui.NewTester(func() {
				theme.Apply()
				MarkerWith(MarkerProps{}, func() {
					MarkerIcon(traceChevronIcon)
					MarkerContent(func() { MarkerText(text).Selectable() }).Draw(func(_ *ui.Painter, r ui.Rect) { content = r })
				}).Draw(func(_ *ui.Painter, r ui.Rect) { root = r })
			}, 190, 300)
			r.SetDirection(direction)
			if root.W != 190 || root.H <= 20 || content.W > 166 || content.X < 0 || content.X+content.W > 190.1 {
				t.Fatalf("long marker did not wrap inside native parent: root=%v content=%v", root, content)
			}
			if err := r.Click(text); err != nil {
				t.Fatal(err)
			}
			r.Key(ui.Cmd, ui.KeyA)
			r.Key(ui.Cmd, ui.KeyC)
			if r.Clipboard() != text {
				t.Fatal("marker replaced native selectable text")
			}
		})
	}
}

func TestMarkerAnchorsKeepNativeRouterAndWholeCardTargetWithNaturalAndFluentName(t *testing.T) {
	for _, fluent := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprint(fluent, direction), func(t *testing.T) {
				router := ui.NewRouter("/activity")
				var handle ui.Element
				r := ui.NewTesterWith(func() {
					theme.Apply()
					router.View(func(route *ui.Route) {
						if !route.Match("/activity") {
							ui.Text("Native settings page")
							return
						}
						marker := MarkerWith(MarkerProps{Key: "route", Trigger: &MarkerTrigger{Kind: MarkerAnchor, URL: "/settings", Handle: &handle}}, func() {
							MarkerIcon(nil, MarkerIconProps{Content: func() {
								MarkerText("Decorative")
							}})
							MarkerContent(func() {
								MarkerText("Open settings")
								ui.Box().Style(s.Width(50), s.Height(10))
							})
						})
						if fluent {
							marker.Label("Fluent settings")
						}
					})
				}, 400, 160, ui.TesterOptions{ReduceMotion: true})
				r.SetDirection(direction)
				name := "Open settings"
				if fluent {
					name = "Fluent settings"
				}
				link := markerAccess(t, r, ui.RoleLink, name)
				if link.Bounds.W != 400 || !link.Focusable {
					t.Fatalf("anchor target lost full card/focus: %+v", link)
				}
				handle.Focus()
				r.Frame()
				if !handle.Focused() || !markerAccess(t, r, ui.RoleLink, name).Focused {
					t.Fatal("marker Handle did not bind actual native Link")
				}
				r.Key(0, ui.KeySpace)
				if !r.HasText("Open settings") {
					t.Fatal("Space activated anchor")
				}
				r.ClickAt(ui.Point{X: link.Bounds.X + link.Bounds.W - 2, Y: link.Bounds.Y + link.Bounds.H/2})
				if !r.HasText("Native settings page") || len(r.OpenedURLs()) != 0 {
					t.Fatal("full-card anchor bypassed actual native router")
				}
			})
		}
	}
}

func TestMarkerPersistentRootAndInlineLinkUnderlineHasSourceThreeDIPOffset(t *testing.T) {
	for _, rootLink := range []bool{false, true} {
		t.Run(fmt.Sprint(rootLink), func(t *testing.T) {
			render := func(marker bool, offset float32) *ui.Tester {
				return ui.NewTester(func() {
					tokens := theme.Light()
					theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
						if marker && rootLink {
							Marker("Source underline", MarkerProps{Trigger: &MarkerTrigger{Kind: MarkerAnchor, URL: "https://example.com"}})
							return
						}
						row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(16), s.Gap(8), s.Align(s.Center), s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground))
						if rootLink {
							row.Style(s.Underline(true), s.UnderlineOffset(offset))
						}
						row.Children(func() {
							if rootLink {
								ui.Text("Source underline")
							} else if marker {
								MarkerLink("Source underline", "https://example.com")
							} else {
								ui.Link("Source underline", "https://example.com").Style(s.TextColor(tokens.MutedForeground), s.Underline(true), s.UnderlineOffset(offset))
							}
						})
					})
				}, 300, 100)
			}
			actual, reference, wrong := render(true, 3), render(false, 3), render(false, 1)
			if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
				t.Fatal("persistent native marker underline differs from explicit3DIP reference before hover")
			}
			if bytes.Equal(reference.Image().Pix, wrong.Image().Pix) {
				t.Fatal("underline assertion failed to distinguish a wrong offset")
			}
		})
	}
}

func TestMarkerMixedNativeRichTextLinksAndVerticalSlotsRemainRealCompositions(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			MarkerWith(MarkerProps{Variant: Separator}, func() {
				MarkerContent(func() {
					ui.RichText(func() {
						ui.Text("Preview ")
						MarkerLink("example.com", "https://example.com/preview")
						ui.Text(" is ready.").Style(s.FontWeight(500))
					})
				})
			})
			MarkerWith(MarkerProps{}, func() {
				MarkerIcon(nil, MarkerIconProps{Content: func() { display.Spinner() }})
				MarkerContent(func() { MarkerText("Review completed") })
			}).Style(s.Direction(s.Vertical), s.Align(s.Center)).Role(ui.RoleGroup).Label("Vertical marker")
			Marker("Checking files", MarkerProps{Busy: true})
		})
	}, 420, 200, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("example.com"); err != nil {
		t.Fatal(err)
	}
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com/preview" {
		t.Fatalf("rich inline marker link lost native target: %v", urls)
	}
	vertical := markerAccess(t, r, ui.RoleGroup, "Vertical marker").Bounds
	text, ok := r.Find("Review completed")
	if !ok || vertical.H != 44 || math.Abs(float64(text.X+text.W/2-210)) > .1 || text.Y-vertical.Y != 24 {
		t.Fatalf("source vertical consumer override failed: root=%v text=%v", vertical, text)
	}
	if !markerAccess(t, r, ui.RoleStatus, "Checking files").Busy {
		t.Fatal("explicit Busy marker lost native busy semantics")
	}
}
