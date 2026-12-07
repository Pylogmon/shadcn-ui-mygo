package conversation

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/layouttest"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestTraceStaticStepDoesNotCreateNativeAction(t *testing.T) {
	var state TraceState
	r := ui.NewTester(func() {
		theme.Apply()
		Trace(&state, []TraceStep{{ID: "static", Title: "Read configuration", Status: Complete}})
	}, 400, 180)
	for _, a := range r.AccessAll() {
		if (a.Role == ui.RoleButton || a.Role == ui.RoleDisclosure) && a.Name == "Read configuration" {
			t.Fatal("static source line became a keyboard action")
		}
	}
	if !r.HasText("Read configuration") {
		t.Fatal("static trace title disappeared")
	}
}

func traceAccess(t *testing.T, r *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := r.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing native role%d %q", role, name)
	}
	return a
}

func TestTraceCompleteAndDefaultHaveIdenticalMutedNativePixels(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			render := func(status TraceStatus) *ui.Tester {
				return ui.NewTesterWith(func() {
					tokens := theme.Light()
					if dark {
						tokens = theme.Dark()
					}
					theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
						TraceLine(TraceLineProps{Status: status}, func() { TraceTitle("Completed operation"); TraceDescription("14s") })
					})
				}, 360, 100, ui.TesterOptions{ReduceMotion: true})
			}
			normal, complete := render(""), render(Complete)
			if !bytes.Equal(normal.Image().Pix, complete.Image().Pix) {
				t.Fatal("complete incorrectly changed source neutral colors or font")
			}
		})
	}
}

func TestTraceStaticGeometryTruncatesTitleAndKeepsDescription(t *testing.T) {
	title := "Edited components/settings/notification-preferences-form.tsx"
	r := ui.NewTester(func() {
		theme.Apply()
		TraceGroup(func() {
			TraceLine(TraceLineProps{}, func() {
				TraceIcon(traceChevronIcon)
				TraceTitle(title)
				TraceDescription("+48 −12")
				TraceIcon(traceChevronIcon, TraceIconProps{Suffix: true})
			})
			TraceLine(TraceLineProps{}, func() { TraceTitle("Second row") })
		})
	}, 240, 160)
	a := traceAccess(t, r, ui.RoleText, title)
	description := traceAccess(t, r, ui.RoleText, "+48 −12")
	second := traceAccess(t, r, ui.RoleText, "Second row")
	if a.Bounds.W >= 220 || a.Bounds.H != 20 || description.Bounds.X+description.Bounds.W > 240 {
		t.Fatalf("title did not truncate around source fixed slots: title=%v description=%v", a.Bounds, description.Bounds)
	}
	if second.Bounds.Y-a.Bounds.Y-a.Bounds.H != 8 {
		t.Fatal("source trace group gap is not8DIP")
	}
	for _, node := range r.AccessAll() {
		if node.Role == ui.RoleImage || node.Role == ui.RoleButton {
			t.Fatal("decorative trace slots entered input or accessibility")
		}
	}
}

func TestTraceCollapsibleUsesSourceIndentAndRealControlledNativeRegion(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			open := ui.NewSignal(true)
			r := ui.NewTesterWith(func() {
				theme.Apply()
				TraceCollapsible(open, TraceCollapsibleProps{Label: "Details", Trigger: func() { TraceTitle("Details") }, Content: func() { ui.Text("Native details").Label("Native details") }})
			}, 400, 220, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			trigger := traceAccess(t, r, ui.RoleButton, "Details")
			panel := traceAccess(t, r, ui.RoleRegion, "Details")
			detail := traceAccess(t, r, ui.RoleText, "Native details")
			if !trigger.Expanded || len(trigger.Controls) != 1 || len(panel.DescribedBy) > 0 {
				t.Fatal("native disclosure/control relationship missing")
			}
			if math.Abs(float64(detail.Bounds.Y-trigger.Bounds.Y-trigger.Bounds.H-8)) > .1 {
				t.Fatalf("source detail mt8 missing: trigger=%v text=%v", trigger.Bounds, detail.Bounds)
			}
			if direction == ui.LeftToRight && detail.Bounds.X-panel.Bounds.X != 24 {
				t.Fatalf("source left indentation=%g want24", detail.Bounds.X-panel.Bounds.X)
			}
			if direction == ui.RightToLeft && panel.Bounds.X != 0 {
				t.Fatal("RTL changed physical panel origin")
			}
			if err := r.Click("Details"); err != nil {
				t.Fatal(err)
			}
			if open.Get() {
				t.Fatal("native disclosure did not change caller state")
			}
		})
	}
}

func TestTraceCollapsibleReversesMeasuredHeightAndClosesInputImmediately(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	var bounds ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		root := TraceCollapsible(open, TraceCollapsibleProps{Label: "Output", Trigger: func() { TraceTitle("Output") }, Content: func() {
			control.Input(draft, control.InputProps{Label: "Detail draft"}).Style(s.Width(180))
			ui.Box().Style(s.Height(80))
		}})
		root.Draw(func(_ *ui.Painter, r ui.Rect) { bounds = r })
	}, 400, 300)
	closed := bounds.H
	if err := r.Click("Output"); err != nil {
		t.Fatal(err)
	}
	r.Advance(100 * time.Millisecond)
	middle := bounds.H
	if middle <= closed {
		t.Fatal("200ms source panel did not grow actual height")
	}
	open.Set(false)
	r.Frame()
	startClosing := bounds.H
	if _, ok := r.AccessByRole(ui.RoleTextField, "Detail draft"); ok {
		t.Fatal("closing panel remained accessible")
	}
	r.Advance(50 * time.Millisecond)
	closing := bounds.H
	if closing >= startClosing {
		t.Fatal("native close animation did not reverse smoothly")
	}
	open.Set(true)
	r.Frame()
	r.Advance(250 * time.Millisecond)
	if bounds.H <= middle || !traceAccess(t, r, ui.RoleButton, "Output").Expanded {
		t.Fatal("reversed opening did not reach natural height")
	}
	if err := r.Click("Detail draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("open")
	field := traceAccess(t, r, ui.RoleTextField, "Detail draft").Bounds
	open.Set(false)
	r.Frame()
	if !r.Focused("Output") {
		t.Fatal("controlled close did not restore focus from native content")
	}
	r.ClickAt(ui.Point{X: field.X + 10, Y: field.Y + field.H/2})
	r.Type("closed")
	if draft.Get() != "open" {
		t.Fatal("closing native input accepted text")
	}
	r.Advance(250 * time.Millisecond)
	if math.Abs(float64(bounds.H-closed)) > .1 {
		t.Fatalf("source panel did not finish at collapsed height: %g want%g", bounds.H, closed)
	}
}

func TestTraceKeepMountedIsLazyAndPreservesNativeSelection(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	built := 0
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Retained", KeepMounted: true, Trigger: func() { TraceTitle("Retained") }, Content: func() {
			built++
			control.Input(draft, control.InputProps{Label: "Retained draft"}).Style(s.Width(180))
		}})
	}, 400, 240, ui.TesterOptions{ReduceMotion: true})
	if built != 0 {
		t.Fatal("initially closed keep-mounted content was eagerly built")
	}
	if err := r.Click("Retained"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Retained draft"); err != nil {
		t.Fatal(err)
	}
	r.Type("selected")
	r.Key(ui.Cmd, ui.KeyA)
	open.Set(false)
	r.Frame()
	if !r.Focused("Retained") {
		t.Fatal("closing retained editor did not restore native trigger focus")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Retained draft"); ok {
		t.Fatal("retained closed editor remained accessible")
	}
	r.Key(0, ui.KeyEnter)
	r.Key(0, ui.KeyTab)
	r.Type("replacement")
	if draft.Get() != "replacement" || !r.Focused("Retained draft") {
		t.Fatalf("retained native editor lost selection/identity: %q", draft.Get())
	}
}

func TestTraceNestedOpenPointersDuplicateAndFallbackIDsStayIndependent(t *testing.T) {
	var state TraceState
	nested := ui.NewSignal(false)
	steps := []TraceStep{{ID: "same", Title: "Duplicate one", Detail: "One detail"}, {ID: "same", Title: "Duplicate two", Detail: "Two detail"}, {Title: "Fallback", Detail: "Fallback detail"}, {ID: "step-2", Title: "Explicit", Detail: "Explicit detail"}, {ID: "parent", Title: "Parent", Open: ui.NewSignal(false), Children: []TraceStep{{ID: "nested", Title: "Nested", Open: nested, Detail: "Nested detail"}}}}
	steps[4].Open.Set(true)
	r := ui.NewTesterWith(func() { theme.Apply(); Trace(&state, steps) }, 500, 400, ui.TesterOptions{ReduceMotion: true})
	for _, title := range []string{"Duplicate one", "Fallback", "Nested"} {
		if err := r.Click(title); err != nil {
			t.Fatal(err)
		}
	}
	if !nested.Peek() || !r.HasText("One detail") || r.HasText("Two detail") || !r.HasText("Fallback detail") || r.HasText("Explicit detail") {
		t.Fatal("duplicate/fallback/path identities linked unrelated disclosures")
	}
	if same, explicit := state.Expanded["same"], state.Expanded["step-2"]; same != nil && same.Peek() || explicit != nil && explicit.Peek() {
		t.Fatal("private duplicate/fallback paths polluted compatible explicit IDs")
	}
}

func TestTraceActionsLinksDialogsAndCodeBlockUseActualNativeCapabilities(t *testing.T) {
	var state TraceState
	dialog, sheet := ui.NewSignal(false), ui.NewSignal(false)
	calls := 0
	var code display.CodeBlockState
	r := ui.NewTesterWith(func() {
		theme.Apply()
		Trace(&state, []TraceStep{{ID: "dialog", Title: "Search results", OnAction: func() { calls++; dialog.Set(true) }}, {ID: "sheet", Title: "Explore files", OnAction: func() { sheet.Set(true) }}, {ID: "url", Title: "Open docs", URL: "https://example.com/docs"}, {ID: "code", Title: "Command output", Content: func() {
			display.CodeBlock(display.CodeBlockProps{Label: "Native output", Code: "alpha\nbeta", Height: 80, State: &code, HideHeader: true})
		}}})
		overlay.Dialog(dialog, overlay.DialogProps{Title: "Results"}, func() { ui.Text("Three sources") })
		overlay.Sheet(sheet, overlay.SheetProps{Title: "Files", Side: overlay.Right}, func() { ui.Text("Read four files") })
	}, 600, 420, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Search results"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("native action repeated")
	}
	traceAccess(t, r, ui.RoleDialog, "Results")
	r.Key(0, ui.KeyEscape)
	if !r.Focused("Search results") {
		t.Fatal("native dialog did not restore trace action focus")
	}
	if err := r.Click("Explore files"); err != nil {
		t.Fatal(err)
	}
	traceAccess(t, r, ui.RoleDialog, "Files")
	r.Key(0, ui.KeyEscape)
	if err := r.Click("Open docs"); err != nil {
		t.Fatal(err)
	}
	if urls := r.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.com/docs" {
		t.Fatalf("actual native URL not opened: %v", urls)
	}
	if err := r.Click("Command output"); err != nil {
		t.Fatal(err)
	}
	if err := r.Click("Native output"); err != nil {
		t.Fatal(err)
	}
	r.Key(ui.Cmd, ui.KeyA)
	r.Key(ui.Cmd, ui.KeyC)
	if r.Clipboard() != "alpha\nbeta" {
		t.Fatal("composed CodeBlock did not expose actual native selection/copy")
	}
}

func TestTraceCompoundLinkActivatesAcrossNativeRow(t *testing.T) {
	const label, url = "Read the reference", "https://example.com/trace"
	disabled, activations := ui.NewSignal(false), 0
	r := ui.NewTester(func() {
		theme.Apply()
		row := TraceLinkWith(url, TraceLineProps{Label: label, DisabledSource: disabled.Get}, func() {
			TraceIcon(traceChevronIcon)
			TraceTitle(label)
			TraceDescription("2 pages")
			TraceIcon(traceChevronIcon, TraceIconProps{Suffix: true})
		})
		row.OnChange(func() {
			activations++
		})
	}, 350, 100)
	link := traceAccess(t, r, ui.RoleLink, label)
	for _, node := range r.AccessAll() {
		if node.Role != ui.RoleLink && node.Name == label {
			t.Fatal("the inert visual title duplicated the link in accessibility")
		}
	}
	b := link.Bounds
	r.ClickAt(ui.Point{X: b.X + 5, Y: b.Y + b.H/2})
	r.ClickAt(ui.Point{X: b.X + b.W - 5, Y: b.Y + b.H/2})
	r.Key(0, ui.KeySpace)
	if activations != 2 || len(r.OpenedURLs()) != 2 {
		t.Fatalf("the leading and trailing icon hit areas did not activate exactly once: %d / %v", activations, r.OpenedURLs())
	}
	r.Key(0, ui.KeyEnter)
	disabled.Set(true)
	r.Frame()
	r.ClickAt(ui.Point{X: b.X + 5, Y: b.Y + b.H/2})
	if activations != 3 || len(r.OpenedURLs()) != 3 || !traceAccess(t, r, ui.RoleLink, label).Disabled {
		t.Fatalf("native Enter or disabled behavior was lost: %d / %v", activations, r.OpenedURLs())
	}
}

func TestTraceRunningTitleInheritsShimmerAndStopsWithoutPendingFrames(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			status := ui.NewSignal(Running)
			r := ui.NewTester(func() {
				tokens := theme.Light()
				if dark {
					tokens = theme.Dark()
				}
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					TraceLine(TraceLineProps{StatusSource: status.Get}, func() { TraceTitle("Running native 字形 text") })
				})
			}, 360, 100)
			before := append([]byte(nil), r.Image().Pix...)
			r.Advance(time.Second)
			if bytes.Equal(before, r.Image().Pix) || !r.FrameRequested() {
				t.Fatal("default title did not inherit source running shimmer")
			}
			traceAccess(t, r, ui.RoleText, "Running native 字形 text")
			status.Set(Complete)
			r.Frame()
			r.Advance(250 * time.Millisecond)
			idle := append([]byte(nil), r.Image().Pix...)
			r.Advance(3 * time.Second)
			if !bytes.Equal(idle, r.Image().Pix) || r.FrameRequested() {
				t.Fatal("completed trace title retained shimmer/timer")
			}
		})
	}
}

func TestTracePendingAppliesSourceOpacityToWholeLine(t *testing.T) {
	render := func(status TraceStatus, reference bool) *ui.Tester {
		return ui.NewTesterWith(func() {
			tokens := theme.Light()
			tokens.Background = s.RGB(20, 40, 60)
			theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
				parent := ui.Column()
				if reference {
					parent.Style(s.Opacity(.6))
				}
				parent.Children(func() {
					TraceLine(TraceLineProps{Status: status}, func() {
						TraceIcon(traceChevronIcon)
						TraceTitle("Pending operation")
						TraceDescription("14s")
					})
				})
			})
		}, 360, 100, ui.TesterOptions{ReduceMotion: true})
	}
	actual, reference := render(Pending, false), render(Complete, true)
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
		t.Fatal("pending source opacity was not0.6 on the entire line")
	}
}

func TestTraceErrorLinkHoverKeepsInheritedDestructiveColor(t *testing.T) {
	r := ui.NewTesterWith(func() {
		tokens := theme.Light()
		tokens.Destructive = s.RGB(220, 10, 20)
		tokens.Foreground = s.RGB(10, 120, 220)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
			TraceLine(TraceLineProps{Status: Error}, func() { TraceLink("Error documentation", "https://example.com/error") })
		})
	}, 400, 100, ui.TesterOptions{ReduceMotion: true})
	link := traceAccess(t, r, ui.RoleLink, "Error documentation")
	redPixels := func() int {
		count := 0
		image := r.Image()
		for y := int(link.Bounds.Y); y < int(link.Bounds.Y+link.Bounds.H-5); y++ {
			for x := int(link.Bounds.X); x < int(link.Bounds.X+link.Bounds.W); x++ {
				p := image.RGBAAt(x, y)
				if int(p.R) > int(p.G)*2 && int(p.R) > int(p.B)*2 {
					count++
				}
			}
		}
		return count
	}
	before := redPixels()
	r.MoveTo(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	after := redPixels()
	if before == 0 || after != before {
		t.Fatalf("hover replaced inherited error color: red=%d->%d", before, after)
	}
}

func TestTraceControlledCallbackReversalDoesNotReplayOrExposeContent(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Controlled", Trigger: func() { TraceTitle("Controlled") }, OnOpenChange: func(next bool) { calls++; open.Set(false) }, Content: func() {
			control.Input(ui.NewSignal(""), control.InputProps{Label: "Must stay closed"})
		}})
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Controlled"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || calls != 1 || traceAccess(t, r, ui.RoleButton, "Controlled").Expanded {
		t.Fatal("callback reversal was overwritten or left native expanded state stale")
	}
	if _, ok := r.AccessByRole(ui.RoleTextField, "Must stay closed"); ok {
		t.Fatal("rejected controlled opening exposed content")
	}
	open.Set(true)
	r.Frame()
	if calls != 1 {
		t.Fatal("programmatic controlled opening replayed onOpenChange")
	}
}

func TestTraceStructuredCallbackCanReplaceCompatibleMap(t *testing.T) {
	state := TraceState{}
	r := ui.NewTesterWith(func() {
		theme.Apply()
		Trace(&state, []TraceStep{{ID: "controlled", Title: "Controlled map", Detail: "Hidden result", OnOpenChange: func(bool) { state.Expanded = map[string]*ui.Signal[bool]{"controlled": ui.NewSignal(false)} }}})
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("Controlled map"); err != nil {
		t.Fatal(err)
	}
	if traceAccess(t, r, ui.RoleButton, "Controlled map").Expanded || r.HasText("Hidden result") {
		t.Fatal("structured callback replaced map but the stale local value won")
	}
}

func TestTraceKeepMountedAutoFocusIsLazyAndCannotReclaimClosedFocus(t *testing.T) {
	open := ui.NewSignal(false)
	draft := ui.NewSignal("")
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Button("Outside")
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Autofocus", KeepMounted: true, Trigger: func() { TraceTitle("Autofocus") }, Content: func() {
			control.Input(draft, control.InputProps{Label: "Auto draft"}).AutoFocus()
		}})
	}, 400, 200, ui.TesterOptions{ReduceMotion: true})
	if r.Focused("Auto draft") {
		t.Fatal("closed keep-mounted autofocus stole focus")
	}
	if err := r.Click("Autofocus"); err != nil {
		t.Fatal(err)
	}
	if !r.Focused("Auto draft") {
		t.Fatal("initial open failed to autofocus actual native content")
	}
	open.Set(false)
	r.Frame()
	r.Frame()
	if !r.Focused("Autofocus") {
		t.Fatal("retained closed autofocus reclaimed focus")
	}
}

func TestTraceAncestorFontAndSemanticMetadataSurviveCompoundScopes(t *testing.T) {
	render := func(trace bool) *ui.Tester {
		return ui.NewTesterWith(func() {
			tokens := theme.Light()
			tokens.MutedForeground = s.RGB(30, 80, 140)
			native := tokens.Theme()
			native.Font = "monospace"
			ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background), s.Font("serif")).Children(func() {
				if trace {
					TraceLine(TraceLineProps{}, func() { TraceTitle("iii WWW 014") })
				} else {
					ui.Text("iii WWW 014").Style(s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground), s.SingleLine(true))
				}
			})
		}, 400, 100, ui.TesterOptions{ReduceMotion: true})
	}
	actual, reference := render(true), render(false)
	if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
		t.Fatal("Trace reset inherited native family or lost semantic token metadata")
	}
}

func TestTraceCompoundSlotsPreserveAncestorFont(t *testing.T) {
	r := ui.NewTesterWith(func() {
		theme.Apply()
		ui.Column().Style(s.Font("monospace")).Children(func() {
			TraceLine(TraceLineProps{}, func() { TraceTitle("iii WWW 014").Label("Trace sample") })
			ui.Text("iii WWW 014").Style(s.FontSize(14), s.LineHeight(10.0/7), s.AlignSelf(s.Start), s.SingleLine(true)).Label("Inherited sample")
		})
	}, 400, 160, ui.TesterOptions{ReduceMotion: true})
	actual, _ := r.Find("Trace sample")
	want, _ := r.Find("Inherited sample")
	if math.Abs(float64(actual.W-want.W)) > .1 {
		t.Fatalf("source font inheritance reset to window theme: trace=%v inherited=%v", actual, want)
	}
}

func TestTraceCompoundFamilyAndWeightMatchInheritedNativePixels(t *testing.T) {
	for _, family := range []string{"serif", "monospace"} {
		for _, weight := range []int{400, 700} {
			for _, fluent := range []bool{false, true} {
				for _, slot := range []string{"line", "link", "content", "action"} {
					t.Run(fmt.Sprintf("%s/%d/fluent%v/%s", family, weight, fluent, slot), func(t *testing.T) {
						render := func(actual bool) *ui.Tester {
							return ui.NewTesterWith(func() {
								theme.Apply()
								tokens := theme.TokensOf()
								parent := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Font("system-ui"), s.FontWeight(400), s.Background(tokens.Background))
								if !fluent {
									parent.Style(s.Font(family), s.FontWeight(s.Weight(weight)))
								}
								parent.Children(func() {
									var element ui.Element
									sourceLine := func() ui.Element {
										return ui.Row().Style(s.AlignSelf(s.Start), s.Shrink(1), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground)).Children(func() {
											ui.Text("iii WWW 014").Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true))
											ui.Text("+48 −12").Style(s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground.Alpha(.7)), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
										})
									}
									lineSlots := func() { TraceTitle("iii WWW 014"); TraceDescription("+48 −12") }
									switch slot {
									case "line":
										if actual {
											element = TraceLine(TraceLineProps{}, lineSlots)
										} else {
											element = sourceLine()
										}
									case "link":
										if actual {
											element = TraceLink("iii WWW 014", "https://example.com")
										} else {
											element = ui.Link("iii WWW 014", "https://example.com").Style(s.FontSize(14), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground), s.MinWidth(0), s.Shrink(1), s.SingleLine(true))
										}
									case "content":
										if actual {
											element = TraceCollapsibleContent(func() { ui.Text("iii WWW 014") })
										} else {
											element = ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.NoShrink(true), s.Margin(8, 0, 4, 7), s.BorderColor(tokens.Border), s.Padding(0, 4, 0, 16), s.LineHeight(1.625), s.TextColor(tokens.MutedForeground), s.BorderWidth(0, 0, 0, 1)).Children(func() { ui.Text("iii WWW 014") })
										}
									case "action":
										if actual {
											element = TraceAction(TraceLineProps{Label: "Native action"}, lineSlots)
										} else {
											element = ui.ButtonBase().Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Shrink(1), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Align(s.Center), s.Radius(tokens.RadiusMD()), s.Cursor(s.CursorPointer), s.Gap(0)).DimDisabled(false).FocusRing(false).Label("Native action").Children(func() { sourceLine() })
										}
									}
									if fluent {
										element.Style(s.Font(family), s.FontWeight(s.Weight(weight)))
									}
								})
							}, 400, 120, ui.TesterOptions{ReduceMotion: true})
						}
						actual, reference := render(true), render(false)
						if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
							t.Fatal("compound slot reset source native family or weight inheritance")
						}
						role, label := ui.RoleText, "iii WWW 014"
						if slot == "action" {
							role, label = ui.RoleButton, "Native action"
						} else if slot == "link" {
							role = ui.RoleLink
						}
						if _, ok := actual.AccessByRole(role, label); !ok {
							t.Fatal("inherited glyph styling lost native accessibility")
						}
						if actual.FrameRequested() {
							t.Fatal("static inherited text retained animation work")
						}
					})
				}
			}
		}
	}
}

func TestTracePrimitiveTypographyInheritsNativeSizeAndLineHeight(t *testing.T) {
	for _, slot := range []string{"description", "content", "fluent line"} {
		t.Run(slot, func(t *testing.T) {
			render := func(actual bool) *ui.Tester {
				return ui.NewTesterWith(func() {
					theme.Apply()
					tokens := theme.TokensOf()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Font("monospace"), s.FontSize(22), s.FontWeight(700), s.LineHeight(2), s.Background(tokens.Background)).Children(func() {
						switch slot {
						case "description":
							if actual {
								TraceDescription("003.25 seconds")
							} else {
								ui.Text("003.25 seconds").Style(s.TextColor(tokens.MutedForeground.Alpha(.7)), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
							}
						case "content":
							if actual {
								TraceCollapsibleContent(func() { ui.Text("Inherited native panel") })
							} else {
								ui.Column().Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.NoShrink(true), s.Margin(8, 0, 4, 7), s.BorderColor(tokens.Border), s.Padding(0, 4, 0, 16), s.LineHeight(1.625), s.TextColor(tokens.MutedForeground), s.BorderWidth(0, 0, 0, 1)).Children(func() { ui.Text("Inherited native panel") })
							}
						case "fluent line":
							if actual {
								TraceLine(TraceLineProps{}, func() { TraceTitle("Glyphs"); TraceDescription("14s") }).Style(s.FontSize(22))
							} else {
								ui.Row().Style(s.AlignSelf(s.Start), s.Shrink(1), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Gap(8), s.Align(s.Center), s.FontSize(22), s.LineHeight(10.0/7), s.TextColor(tokens.MutedForeground)).Children(func() {
									ui.Text("Glyphs").Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true))
									ui.Text("14s").Style(s.TextColor(tokens.MutedForeground.Alpha(.7)), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
								})
							}
						}
					})
				}, 500, 160, ui.TesterOptions{ReduceMotion: true})
			}
			actual, reference := render(true), render(false)
			if !bytes.Equal(actual.Image().Pix, reference.Image().Pix) {
				t.Fatal("primitive reset inherited22DIP size, native line height or bold glyphs")
			}
			if actual.FrameRequested() {
				t.Fatal("inherited static primitive retained animation work")
			}
		})
	}
}

func TestTraceDisabledNativeTriggerAndActionIgnorePointerAndKeys(t *testing.T) {
	open := ui.NewSignal(false)
	calls := 0
	r := ui.NewTesterWith(func() {
		theme.Apply()
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Disabled disclosure", Disabled: true, Trigger: func() { TraceTitle("Disabled disclosure") }, Content: func() { ui.Text("Hidden") }, OnOpenChange: func(bool) { calls++ }})
		TraceAction(TraceLineProps{Label: "Disabled action", Disabled: true}, func() { TraceTitle("Disabled action") }).OnClick(func() {
			calls++
		})
	}, 400, 180, ui.TesterOptions{ReduceMotion: true})
	for _, name := range []string{"Disabled disclosure", "Disabled action"} {
		a := traceAccess(t, r, ui.RoleButton, name)
		if !a.Disabled {
			t.Fatal("native disabled state missing")
		}
		r.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		r.Key(0, ui.KeyEnter)
		r.Key(0, ui.KeySpace)
	}
	if open.Get() || calls != 0 || r.HasText("Hidden") {
		t.Fatal("disabled native controls accepted input")
	}
}

func TestTraceTitleExplicitStatusAndScopeRestorationDoNotShimmer(t *testing.T) {
	r := ui.NewTester(func() {
		theme.Apply()
		TraceLine(TraceLineProps{Status: Running}, func() { TraceTitle("Explicit normal", TraceTitleProps{Status: Complete}) })
		TraceTitle("Outside line")
	}, 400, 180)
	before := append([]byte(nil), r.Image().Pix...)
	r.Advance(3 * time.Second)
	if !bytes.Equal(before, r.Image().Pix) || r.FrameRequested() {
		t.Fatal("explicit status or numeric scope restoration leaked running shimmer")
	}
}

func TestTraceEmptySlotsDoNotInjectTextLineHeight(t *testing.T) {
	var h float32
	r := ui.NewTester(func() {
		theme.Apply()
		TraceLine(TraceLineProps{}, func() { TraceTitle(""); TraceDescription("") }).Draw(func(_ *ui.Painter, bounds ui.Rect) { h = bounds.H })
	}, 400, 180)
	if h != 0 {
		t.Fatalf("empty source spans injected line height: %g", h)
	}
	if r.FrameRequested() {
		t.Fatal("empty slots left animation work")
	}
}

func TestTraceContentPhysicalBorderAndPaddingPixelsInRTL(t *testing.T) {
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(direction), func(t *testing.T) {
			open := ui.NewSignal(true)
			tokens := theme.Light()
			tokens.Border = s.RGB(220, 20, 70)
			r := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
					TraceCollapsible(open, TraceCollapsibleProps{Label: "Panel", Trigger: func() { TraceTitle("Panel") }, Content: func() { ui.Box().Style(s.Width(s.Fill), s.Height(30), s.Background(s.RGB(20, 80, 180))) }})
				})
			}, 400, 180, ui.TesterOptions{ReduceMotion: true})
			r.SetDirection(direction)
			trigger := traceAccess(t, r, ui.RoleButton, "Panel")
			y := int(trigger.Bounds.Y + trigger.Bounds.H + 10)
			image := r.Image()
			border := image.RGBAAt(7, y)
			inside := image.RGBAAt(24, y)
			right := image.RGBAAt(399, y)
			if border.R != 220 || border.G != 20 || border.B != 70 || inside.B != 180 || right.R != 255 || right.G != 255 || right.B != 255 {
				t.Fatalf("physical source content spacing lost dir%v: border=%v inside=%v right=%v", direction, border, inside, right)
			}
		})
	}
}

func TestTraceNativeActionTitleHoverInterpolatesSourceColor(t *testing.T) {
	r := ui.NewTester(func() {
		tokens := theme.Light()
		tokens.MutedForeground = s.RGB(30, 70, 120)
		tokens.Foreground = s.RGB(220, 80, 20)
		theme.Scope(tokens).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tokens.Background)).Children(func() {
			TraceAction(TraceLineProps{Label: "Hover action"}, func() { TraceTitle("MMMM native glyphs") })
		})
	}, 400, 160)
	before := append([]byte(nil), r.Image().Pix...)
	action := traceAccess(t, r, ui.RoleButton, "Hover action")
	r.MoveTo(ui.Point{X: action.Bounds.X + action.Bounds.W/2, Y: action.Bounds.Y + action.Bounds.H/2})
	r.Advance(75 * time.Millisecond)
	middle := append([]byte(nil), r.Image().Pix...)
	r.Advance(100 * time.Millisecond)
	after := r.Image().Pix
	if bytes.Equal(middle, before) || bytes.Equal(middle, after) {
		t.Fatal("source hover transition did not interpolate actual title glyphs")
	}
}

func TestTraceDynamicOffscreenContentUsesFreshNaturalHeight(t *testing.T) {
	open := ui.NewSignal(true)
	height := ui.NewSignal(float32(40))
	var trace layouttest.BoundsProbe
	r := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(500), s.NoShrink(true))
			root := TraceCollapsible(open, TraceCollapsibleProps{Label: "Offscreen", KeepMounted: true, Trigger: func() { TraceTitle("Offscreen") }, Content: func() { ui.Box().Style(s.Height(height.Get), s.NoShrink(true)) }}).Role(ui.RoleGroup).Label("Offscreen trace")
			trace.Bind(root)
		})
	}, 400, 240)
	height.Set(240)
	r.Frame()
	full := trace.Bounds().H
	if math.Abs(float64(full-272)) > .1 {
		t.Fatalf("offscreen open natural height=%g want272", full)
	}
	open.Set(false)
	r.Frame()
	r.Advance(100 * time.Millisecond)
	middle := trace.Bounds().H
	if middle <= 20 || middle >= full {
		t.Fatalf("offscreen closing did not use newly measured height: %g", middle)
	}
	open.Set(true)
	r.Frame()
	height.Set(320)
	r.Frame()
	r.Advance(250 * time.Millisecond)
	if got := trace.Bounds().H; math.Abs(float64(got-352)) > .1 {
		t.Fatalf("dynamic offscreen reversal ended at stale height: %g", got)
	}
}

func TestTraceLateSecondDisclosureDoesNotPingPongIdleFrames(t *testing.T) {
	first, second := ui.NewSignal(true), ui.NewSignal(true)
	late := ui.NewSignal(false)
	builds := 0
	r := ui.NewTesterWith(func() {
		c := ui.Current()
		builds++
		theme.Apply()
		TraceGroup(func() {
			TraceCollapsible(first, TraceCollapsibleProps{Label: "First", Trigger: func() { TraceTitle("First") }, Content: func() { ui.Box().Style(s.Height(40)) }}).Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !late.Peek() {
					c.Post(func() { late.Set(true) })
				}
			})
			ui.Show(late, func() {
				TraceCollapsible(second, TraceCollapsibleProps{Label: "Second", Trigger: func() { TraceTitle("Second") }, Content: func() { ui.Box().Style(s.Height(70)) }})
			})
		})
	}, 400, 240, ui.TesterOptions{ReduceMotion: true})
	r.Advance(80 * time.Millisecond)
	if builds != 1 || r.FrameRequested() {
		t.Fatalf("independent disclosures ping-ponged correction frames: builds=%d pending=%v", builds, r.FrameRequested())
	}
	r.Advance(time.Second)
	if r.FrameRequested() {
		t.Fatal("static multi-Trace view did not remain idle")
	}
}

func TestTraceEmptyContentMarginsStillAnimate(t *testing.T) {
	open := ui.NewSignal(false)
	var height float32
	r := ui.NewTester(func() {
		theme.Apply()
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Empty details", Trigger: func() { TraceTitle("Empty details") }, Content: func() {}}).Draw(func(_ *ui.Painter, b ui.Rect) { height = b.H })
	}, 400, 180)
	if err := r.Click("Empty details"); err != nil {
		t.Fatal(err)
	}
	r.Advance(100 * time.Millisecond)
	if height <= 20 || height >= 32 {
		t.Fatalf("empty source detail margins did not animate: %g", height)
	}
	r.Advance(150 * time.Millisecond)
	if height != 32 {
		t.Fatalf("empty source detail natural margin height=%g want32", height)
	}
}

func TestTraceNestedDuplicateIDsKeepIndependentOpenState(t *testing.T) {
	state := TraceState{Expanded: map[string]*ui.Signal[bool]{"first": ui.NewSignal(true), "second": ui.NewSignal(true)}}
	steps := []TraceStep{
		{ID: "first", Title: "First branch", Children: []TraceStep{{ID: "shared", Title: "First child", Detail: "First details"}}},
		{ID: "second", Title: "Second branch", Children: []TraceStep{{ID: "shared", Title: "Second child", Detail: "Second details"}}},
	}
	r := ui.NewTesterWith(func() { theme.Apply(); Trace(&state, steps) }, 500, 400, ui.TesterOptions{ReduceMotion: true})
	if err := r.Click("First child"); err != nil {
		t.Fatal(err)
	}
	if !r.HasText("First details") || r.HasText("Second details") {
		t.Fatal("same child ID linked independent branch disclosures")
	}
}

func TestTraceScaledDisclosureUsesLayoutHeightAndSettles(t *testing.T) {
	open := ui.NewSignal(false)
	var actual ui.Rect
	r := ui.NewTester(func() {
		theme.Apply()
		TraceCollapsible(open, TraceCollapsibleProps{Label: "Scaled details", KeepMounted: true,
			Trigger: func() { TraceTitle("Scaled details") },
			Content: func() { ui.Box().Style(s.Height(80), s.NoShrink(true)) },
		}).Style(s.Scale(.75)).Draw(func(_ *ui.Painter, bounds ui.Rect) { actual = bounds })
	}, 400, 250)
	open.Set(true)
	r.Frame()
	r.Advance(100 * time.Millisecond)
	if actual.H <= 20 || actual.H >= 112 {
		t.Fatalf("scaled opening did not animate true layout height: %v", actual)
	}
	r.Advance(150 * time.Millisecond)
	if math.Abs(float64(actual.H-112)) > .1 || r.FrameRequested() {
		t.Fatalf("scaled open disclosure did not settle: height=%v frame=%v", actual.H, r.FrameRequested())
	}
	open.Set(false)
	r.Frame()
	r.Advance(250 * time.Millisecond)
	if math.Abs(float64(actual.H-20)) > .1 || r.FrameRequested() {
		t.Fatalf("scaled close did not settle: height=%v frame=%v", actual.H, r.FrameRequested())
	}
}
