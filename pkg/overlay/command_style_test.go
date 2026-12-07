package overlay

import (
	"fmt"

	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestCommandRestyleKeepsVirtualHighlightAndEditor(t *testing.T) {
	preset := ui.NewSignal(theme.StyleVega)
	query := ui.NewSignal("existing query")
	var selected string
	var items []CommandItem
	for i := range 128 {
		if i > 0 && i%8 == 0 {
			items = append(items, CommandItem{Separator: true, AlwaysRender: true})
		}
		items = append(items, CommandItem{Label: fmt.Sprintf("Option %03d", i), Group: fmt.Sprintf("Group %02d", i/8)})
	}
	r := ui.NewTesterWith(func() {
		theme.ScopeFrom(func() *theme.Tokens {
			tokens := theme.Light()
			tokens.Style = preset.Get()
			return tokens
		}).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Command(query, CommandProps{Items: items, AutoFocus: true, NoFilter: true, MaxHeight: 160,
				OnSelect: func(item CommandItem) { selected = item.Label },
			})
		})
	}, 480, 360, ui.TesterOptions{ReduceMotion: true})
	r.Key(0, ui.KeyEnd)
	requireCommandHighlight(t, r, "Option 127")
	r.Command("selectAll")
	preset.Set(theme.StyleSera)
	r.Frame()
	last := requireCommandHighlight(t, r, "Option 127")
	list, ok := r.AccessByRole(ui.RoleList, "Commands")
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
	if query.Get() != "replacement" {
		t.Fatalf("restyling lost the native text selection: %q", query.Get())
	}
}
