package layouttest_test

import "reflect"

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type alignedComponent struct {
	name       string
	build      func(s.Alignment) ui.Element
	legacy     func() ui.Element
	scope      func(func())
	fixedWidth bool
	editor     bool
}

func alignmentComponents() []alignedComponent {
	keys := func() { display.Kbd("Ctrl"); display.Kbd("K") }
	items := []control.Option{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}
	date := time.Date(2026, time.November, 11, 0, 0, 0, 0, time.UTC)
	return []alignedComponent{
		{name: "Checkbox", build: func(a s.Alignment) ui.Element {
			return control.Checkbox(ui.NewSignal(false), "Accept terms", control.CheckboxProps{AlignSelf: a, Description: "Read the terms\nbefore continuing"})
		}},
		{name: "CheckboxState", build: func(a s.Alignment) ui.Element {
			return control.CheckboxState(ui.NewSignal(ui.CheckState(0)), "Select all", control.CheckboxProps{AlignSelf: a})
		}},
		{name: "Radio", build: func(a s.Alignment) ui.Element {
			return control.RadioWith(ui.NewSignal(""), "a", "Alpha", control.RadioProps{AlignSelf: a, Description: "First option"})
		}, legacy: func() ui.Element { return control.Radio(ui.NewSignal(""), "a", "Alpha", false) }},
		{name: "Toggle", build: func(a s.Alignment) ui.Element {
			return control.Toggle(ui.NewSignal(false), "Bold", control.ToggleProps{AlignSelf: a})
		}},
		{name: "ToggleGroup", build: func(a s.Alignment) ui.Element {
			return control.ToggleGroup(testSignalValue([]string(nil)), control.ToggleGroupProps{AlignSelf: a, Items: items})
		}},
		{name: "ToggleGroup vertical", build: func(a s.Alignment) ui.Element {
			gap := float32(0)
			return control.ToggleGroup(testSignalValue([]string(nil)), control.ToggleGroupProps{AlignSelf: a, Items: items, Vertical: true, Spacing: &gap})
		}},
		{name: "Badge", build: func(a s.Alignment) ui.Element {
			return display.BadgeWith("Ready", display.BadgeProps{AlignSelf: a})
		}, legacy: func() ui.Element { return display.Badge("Ready", display.BadgeDefault) }},
		{name: "Badge button", build: func(a s.Alignment) ui.Element {
			return display.BadgeWith("Run", display.BadgeProps{AlignSelf: a, Button: true})
		}},
		{name: "Badge compound link", build: func(a s.Alignment) ui.Element {
			return display.BadgeWith("Guide", display.BadgeProps{AlignSelf: a, URL: "https://example.com", Leading: func() { ui.Box().Style(s.Width(12), s.Height(12)) }})
		}},
		{name: "Kbd", build: func(a s.Alignment) ui.Element {
			return display.KbdWith("K", display.KbdProps{AlignSelf: a})
		}, legacy: func() ui.Element { return display.Kbd("K") }},
		{name: "KbdGroup", build: func(a s.Alignment) ui.Element {
			return display.KbdGroupWith(display.KbdGroupProps{AlignSelf: a}, keys)
		}, legacy: func() ui.Element { return display.KbdGroup(keys) }},
		{name: "KbdShortcut", build: func(a s.Alignment) ui.Element {
			return display.KbdShortcutWith(ui.Cmd|ui.Shift, "K", display.KbdGroupProps{AlignSelf: a})
		}, legacy: func() ui.Element { return display.KbdShortcut(ui.Cmd|ui.Shift, "K") }},
		{name: "InputOTP", fixedWidth: true, editor: true, build: func(a s.Alignment) ui.Element {
			return control.InputOTP(ui.NewSignal(""), control.InputOTPProps{AlignSelf: a, Groups: []int{3, 3}}).Element
		}},
		{name: "CalendarWith", build: func(a s.Alignment) ui.Element {
			value := ui.NewSignal(date)
			return display.CalendarWith(value, display.CalendarProps{AlignSelf: a})
		}},
		{name: "CalendarMultiple", build: func(a s.Alignment) ui.Element {
			value := testSignalValue([]time.Time{date})
			return display.CalendarMultiple(value, display.CalendarProps{AlignSelf: a})
		}},
		{name: "CalendarRange", build: func(a s.Alignment) ui.Element {
			value := ui.NewSignal(display.DateRange{From: date})
			return display.CalendarRange(value, display.CalendarProps{AlignSelf: a})
		}},
		{name: "InlineCode", build: func(a s.Alignment) ui.Element {
			return display.TypographyWith("ui.Context", display.InlineCode, display.TypographyProps{AlignSelf: a})
		}, legacy: func() ui.Element { return display.Typography("ui.Context", display.InlineCode) }},
		{name: "TypographyCode", build: func(a s.Alignment) ui.Element {
			return display.TypographyCodeWith("ui.Context", display.TypographyProps{AlignSelf: a})
		}, legacy: func() ui.Element { return display.TypographyCode("ui.Context") }},
		{name: "Attachment", build: func(a s.Alignment) ui.Element {
			return conversation.Attachment(conversation.AttachmentProps{AlignSelf: a, Name: "report.pdf", MediaType: "application/pdf", SizeBytes: 2048})
		}},
		{name: "AttachmentWith vertical", fixedWidth: true, build: func(a s.Alignment) ui.Element {
			return conversation.AttachmentWith(conversation.AttachmentProps{AlignSelf: a, Name: "report.pdf", Orientation: ui.Vertical}, func(parts *conversation.AttachmentParts) {
				parts.Media(conversation.AttachmentIconMedia, nil)
				parts.Content(func() { ui.Text("Report") })
			}).Root
		}},
		{name: "TabsList", scope: func(content func()) {
			navigation.TabsRoot(ui.NewSignal(""), navigation.TabsRootProps{}, content).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, build: func(a s.Alignment) ui.Element {
			return navigation.TabsList(navigation.TabsListProps{AlignSelf: a}, func() {
				navigation.TabsTrigger("a", navigation.TabsTriggerProps{Label: "Alpha"})
				navigation.TabsTrigger("b", navigation.TabsTriggerProps{Label: "Beta"})
			})
		}},
		{name: "TabsList vertical line", scope: func(content func()) {
			navigation.TabsRoot(ui.NewSignal(""), navigation.TabsRootProps{Vertical: true}, content).Style(s.Width(s.Fill), s.Height(s.Fill))
		}, build: func(a s.Alignment) ui.Element {
			return navigation.TabsList(navigation.TabsListProps{AlignSelf: a, Variant: navigation.TabsLine}, func() {
				navigation.TabsTrigger("a", navigation.TabsTriggerProps{Label: "Alpha"})
				navigation.TabsTrigger("b", navigation.TabsTriggerProps{Label: "Beta"})
			})
		}},
	}
}

func requireNear(t *testing.T, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > .1 {
		t.Fatalf("got %g, want %g", got, want)
	}
}

func findBounds(t *testing.T, r *ui.Tester, label string) ui.Rect {
	t.Helper()
	bounds, ok := r.Find(label)
	if !ok || bounds.W <= 0 || bounds.H <= 0 {
		t.Fatalf("missing layout bounds for %q: %+v", label, bounds)
	}
	return bounds
}

// Measure real native layout rather than just checking a style setter. In
// particular, InputOTP's returned editor must move with its outer slot box.
func TestComponentOuterAlignment(t *testing.T) {
	for _, component := range alignmentComponents() {
		t.Run(component.name, func(t *testing.T) {
			for _, layout := range []struct {
				name      string
				column    bool
				direction ui.Direction
			}{
				{"row", false, ui.LeftToRight}, {"column", true, ui.LeftToRight},
				{"row RTL", false, ui.RightToLeft}, {"column RTL", true, ui.RightToLeft},
			} {
				t.Run(layout.name, func(t *testing.T) {
					type fixture struct {
						align                   s.Alignment
						fluent, legacy, natural bool
					}
					settings := fixture{align: s.Start}
					view := func() {
						config := settings
						parent := ui.Row().Style(s.Width(900), s.Gap(12), s.Align(s.Center)).Direction(layout.direction).Label("Parent")
						if !config.natural {
							parent.Style(s.Height(500))
						}
						if layout.column {
							parent.Style(s.Direction(s.Vertical))
						}
						parent.Children(func() {
							ui.Text("First line\nSecond line\nThird line\nFourth line").Style(s.Width(180), s.FontSize(16), s.LineHeight(1.5)).Label("Multiline peer")
							var element ui.Element
							if config.legacy {
								element = component.legacy()
							} else {
								element = component.build(config.align)
							}
							if config.fluent {
								element.Style(s.AlignSelf(s.Center))
							}
							element.Label("Measured component")
						})
					}
					mount := func() *ui.Tester {
						return ui.NewTesterWith(func() {
							theme.Apply()
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24)).Children(func() {
								if component.scope != nil {
									component.scope(view)
								} else {
									view()
								}
							})
						}, 1000, 600, ui.TesterOptions{ReduceMotion: true})
					}
					r := mount()
					apply := func() { r = mount() }
					initial := findBounds(t, r, "Measured component")
					if initial.W >= findBounds(t, r, "Parent").W {
						t.Fatalf("component should keep its content or slot width: %+v", initial)
					}
					check := func(t *testing.T, want s.Alignment) {
						t.Helper()
						bounds, parent := findBounds(t, r, "Measured component"), findBounds(t, r, "Parent")
						position, size, origin, available := bounds.Y, bounds.H, parent.Y, parent.H
						if layout.column {
							position, size, origin, available = bounds.X, bounds.W, parent.X, parent.W
							if layout.direction == ui.RightToLeft && want != s.Center {
								if want == s.Start {
									want = s.End
								} else {
									want = s.Start
								}
							}
						}
						offset := float32(0)
						if want == s.Center {
							offset = (available - size) / 2
						} else if want == s.End {
							offset = available - size
						}
						requireNear(t, position, origin+offset)
					}
					t.Run("default remains Start", func(t *testing.T) { check(t, s.Start) })
					for _, setting := range []struct {
						name  string
						align s.Alignment
					}{{"Center", s.Center}, {"End", s.End}} {
						t.Run(setting.name, func(t *testing.T) {
							settings.align = setting.align
							apply()
							check(t, settings.align)
							bounds := findBounds(t, r, "Measured component")
							requireNear(t, bounds.W, initial.W)
							requireNear(t, bounds.H, initial.H)
						})
					}
					if component.legacy != nil {
						t.Run("legacy remains Start", func(t *testing.T) {
							settings.legacy = true
							apply()
							check(t, s.Start)
						})
					}
					if !component.editor {
						t.Run("fluent override", func(t *testing.T) {
							settings.fluent = true
							apply()
							check(t, s.Center)
						})
					}
					settings = fixture{align: s.Center}
					if !layout.column {
						t.Run("natural height beside multiline text", func(t *testing.T) {
							settings.natural = true
							apply()
							bounds, peer := findBounds(t, r, "Measured component"), findBounds(t, r, "Multiline peer")
							requireNear(t, bounds.Y+bounds.H/2, peer.Y+peer.H/2)
							requireNear(t, bounds.W, initial.W)
						})
					} else {
						t.Run("Stretch respects fixed widths", func(t *testing.T) {
							settings.align = s.Stretch
							apply()
							want := findBounds(t, r, "Parent").W
							if component.fixedWidth {
								want = initial.W
							}
							requireNear(t, findBounds(t, r, "Measured component").W, want)
						})
					}
				})
			}
		})
	}
}

func testSignalValue[T any](value T) *ui.Signal[T] {
	return ui.NewSignalFunc(value, func(a, b T) bool { return reflect.DeepEqual(a, b) })
}

func testBoundSignal[T any](binding **ui.Signal[T]) *ui.Signal[T] {
	if *binding == nil {
		var initial T
		*binding = testSignalValue(initial)
	}
	return *binding
}
