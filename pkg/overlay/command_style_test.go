package overlay

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/commandstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCommandStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                               string
		DialogWidth, Radius, RootPadding, InputHeight, InputRadius float32
		Font, Icon, Shortcut, RowHeight, RowX, RowRadius           float32
		DialogRowRadius, GroupPadding, HeadingX, HeadingHeight     float32
		ScrollPad, SeparatorX, SeparatorY                          float32
		InputDivider, Underline, UppercaseHeading                  bool
	}
	data, err := os.ReadFile("testdata/cmdk/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(fixture) != len(styles) {
		t.Fatal("command style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, p := fixture[style], commandstyle.Of(style)
			got := metrics{
				SourceSHA256: want.SourceSHA256, DialogWidth: p.DialogWidth, Radius: p.Radius, RootPadding: p.RootPadding,
				InputHeight: p.InputHeight, InputRadius: p.InputRadius, InputDivider: p.InputDivider, Underline: p.Underline,
				Font: p.Font, Icon: p.Icon, Shortcut: p.Shortcut, RowHeight: commandRowHeight(p, 0, p.Font),
				RowX: p.RowX, RowRadius: p.RowRadius, DialogRowRadius: p.DialogRowRadius,
				GroupPadding: p.GroupPadding, HeadingX: p.HeadingX, HeadingHeight: 16 + 2*p.HeadingY, UppercaseHeading: p.UppercaseHeading,
				ScrollPad: p.ScrollPad, SeparatorX: p.SeparatorX, SeparatorY: p.SeparatorY,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = style
			query, open := "", true
			items := []CommandItem{{Label: "First command", Group: "Suggestions"}, {Separator: true}, {Label: "Second command", Group: "Settings"}}
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Children(func() {
					CommandDialog(c, &open, &query, CommandProps{Items: items})
				})
			}, 640, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			bounds := func(role ui.Role, name string) ui.Rect {
				t.Helper()
				info, ok := r.AccessByRole(role, name)
				if !ok {
					t.Fatalf("missing %q", name)
				}
				return info.Bounds
			}
			inputHeight := want.InputHeight
			if want.Underline {
				inputHeight--
			} else if !want.InputDivider {
				inputHeight -= 2
			}
			first := bounds(ui.RoleOption, "First command")
			second := bounds(ui.RoleOption, "Second command")
			for _, size := range []struct {
				name      string
				got, want float32
			}{
				{"dialog width", bounds(ui.RoleDialog, "Command palette").W, want.DialogWidth},
				{"native editor height", bounds(ui.RoleComboBox, "Search commands").H, inputHeight},
				{"option height", first.H, want.RowHeight},
				{"heading height", bounds(ui.RoleHeading, "Suggestions").H, want.HeadingHeight},
				{"group spacing", second.Y - first.Y - first.H, 2*want.GroupPadding + 1 + 2*want.SeparatorY + want.HeadingHeight},
			} {
				if math.Abs(float64(size.got-size.want)) > .1 {
					t.Errorf("%s = %.2f, want %.2f", size.name, size.got, size.want)
				}
			}
		})
	}
}

func TestCommandRestyleKeepsVirtualHighlightAndEditor(t *testing.T) {
	tokens := theme.Light()
	query := "existing query"
	var selected string
	var items []CommandItem
	for i := range 128 {
		if i > 0 && i%8 == 0 {
			items = append(items, CommandItem{Separator: true, AlwaysRender: true})
		}
		items = append(items, CommandItem{Label: fmt.Sprintf("Option %03d", i), Group: fmt.Sprintf("Group %02d", i/8)})
	}
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			Command(c, &query, CommandProps{Items: items, AutoFocus: true, NoFilter: true, MaxHeight: 160,
				OnSelect: func(item CommandItem) { selected = item.Label },
			})
		})
	}, 480, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	r.Key(0, ui.KeyEnd)
	requireCommandHighlight(t, r, "Option 127")
	r.Command("selectAll")
	tokens.Style = theme.StyleSera
	r.Frame()
	last := requireCommandHighlight(t, r, "Option 127")
	list, ok := r.AccessByRole(ui.RoleListBox, "Commands")
	if !ok || last.Offscreen || !last.Focused || last.Bounds.H != 36 || last.Bounds.Y+last.Bounds.H > list.Bounds.Y+list.Bounds.H || !r.Focused("Search commands") {
		t.Fatalf("style change lost the visible highlight or editor focus: last=%+v list=%+v", last, list)
	}
	r.Key(0, ui.KeyPageUp)
	requireCommandHighlight(t, r, "Option 124")
	r.Key(0, ui.KeyPageDown)
	requireCommandHighlight(t, r, "Option 127")
	r.Key(0, ui.KeyEnter)
	if selected != "Option 127" {
		t.Fatalf("Enter chose %q", selected)
	}
	r.Type("replacement")
	if query != "replacement" {
		t.Fatalf("restyling lost the native text selection: %q", query)
	}
}
