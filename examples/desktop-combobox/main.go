// Run with go run ./examples/desktop-combobox.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type project struct{ ID, Name, Stack string }

type appState struct {
	host                *desktop.Host
	appearance          theme.Controller
	single, multiple    *ui.Signal[control.ComboboxState[project]]
	catalog             *ui.Signal[control.ComboboxState[project]]
	projects, entries   []project
	catalogScroll       *ui.ScrollState
	native, cancelClose *ui.Signal[bool]
	message             *ui.Signal[string]
}

// Providers capture the application model. Every handler belongs to this build's
// current window; no parent Context, Element or ComboboxScope crosses windows.
func (a *appState) props(multiple bool) control.ComboboxRootProps[project] {
	return control.ComboboxRootProps[project]{
		Items: a.projects, Multiple: multiple, AutoHighlight: control.ComboboxHighlightOnInput,
		Adapter: control.ComboboxAdapter[project]{
			Key: func(p project) string { return p.ID }, Label: func(p project) string { return p.Name },
			FormValue: func(p project) string { return p.ID },
		},
		Filter: func(p project, query string) bool {
			return strings.Contains(strings.ToLower(p.Name+" "+p.Stack), strings.ToLower(strings.TrimSpace(query)))
		},
		OnValueChange: func(value control.ComboboxSelection[project], _ *control.ComboboxChange) {
			a.message.Set(fmt.Sprintf("Single callback: %s (valid: %t)", value.Value.ID, value.Valid))
		},
		OnValuesChange: func(values []project, _ *control.ComboboxChange) {
			a.message.Set(fmt.Sprintf("Multiple callback: %d projects", len(values)))
		},
		OnOpenChange: func(open bool, event *control.ComboboxChange) {
			if !open && a.cancelClose.Peek() {
				event.Cancel()
				a.message.Set("Close canceled. Turn off Cancel popup close to dismiss.")
			}
		},
	}
}
func (a *appState) singleView() control.ComboboxRootProps[project] {
	return a.props(false)
}
func (a *appState) multipleView() control.ComboboxRootProps[project] {
	return a.props(true)
}
func (a *appState) combo(key string, state *ui.Signal[control.ComboboxState[project]], view desktop.ComboboxView[project]) {
	draw := desktop.Combobox[project]
	if a.native.Peek() {
		draw = desktop.NativeCombobox[project]
	}
	_, err := draw(a.host, key, state, desktop.ComboboxProps{
		Label: key, Placeholder: "Choose projects", SearchPlaceholder: "Search name or stack…", ShowClear: true,
		Popup: desktop.PopoverProps{Width: 360, Height: 260, MaxHeight: 360},
	}, view)
	if err != nil {
		ui.Text(err.Error()).Role(ui.RoleAlert)
	}
}

func (a *appState) catalogCombobox() {
	const rowHeight = 56
	draw := desktop.ComboboxWith[project]
	if a.native.Peek() {
		draw = desktop.NativeComboboxWith[project]
	}
	_, err := draw(a.host, "catalog", a.catalog, desktop.ComboboxProps{
		Label: "Project catalog", Placeholder: "Choose a catalog project", SearchPlaceholder: "Search 240 projects…",
		Popup: desktop.PopoverProps{Width: 380, MaxHeight: 275},
	}, func() control.ComboboxRootProps[project] {
		root := a.props(false)
		root.Items, root.Virtualized = a.entries, true
		root.Reveal = func(index int) { a.catalogScroll.ScrollTo(0, float32(index*rowHeight)) }
		return root
	}, desktop.ComboboxSlots[project]{
		Popup: func(b *control.ComboboxScope[project], search control.ComboboxInputProps) control.ComboboxInputParts {
			input := b.Input(search)
			b.Empty("No catalog projects found.")
			b.List(control.ComboboxListProps{Scroll: a.catalogScroll}, func() {
				type window struct{ first, end int }
				rangeOf := func() window {
					const count = 10
					length := len(b.FilteredItems())
					first := min(max(0, int(a.catalogScroll.Y()/rowHeight)-1), max(0, length-count))
					return window{first, min(length, first+count)}
				}
				ui.Box().Style(s.Height(func() float32 { return float32(rangeOf().first * rowHeight) }))
				ui.For(func() []project {
					filtered, visible := b.FilteredItems(), rangeOf()
					return filtered[visible.first:visible.end]
				}, func(value project) string { return value.ID }, func(value project) {
					b.Item(value, control.ComboboxItemProps{}, func() {
						ui.Column().Children(func() {
							ui.Text(value.Name).Style(s.SingleLine(true))
							ui.Text(value.Stack).Style(s.SingleLine(true))
						})
					}).Style(s.Height(rowHeight))
				})
				ui.Box().Style(s.Height(func() float32 { return float32((len(b.FilteredItems()) - rangeOf().end) * rowHeight) }))
			})
			return input
		},
	})
	if err != nil {
		ui.Text(err.Error()).Role(ui.RoleAlert)
	}
}

func (a *appState) view() {
	a.appearance.Apply()
	t := theme.TokensOf()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Background), s.TextColor(t.Foreground)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			ui.Text("Projects in a separate window").Style(s.FontSize(20), s.FontWeight(600))
			ui.Text("Search by name or stack. The popup can extend beyond this window.").Style(s.TextColor(t.MutedForeground))
			control.Switch(a.native, control.SwitchProps{Label: "Platform theme (NativeCombobox)"})
			control.Switch(a.cancelClose, control.SwitchProps{Label: "Cancel popup close"})
			ui.DynamicOn(a.native.Get, func(_ bool) {
				control.Label("Single project")
				a.combo("Single project", a.single, a.singleView)
				ui.Text(func() string {
					selection := a.single.Get().Value
					if selection.Valid {
						return "Selected ID: " + selection.Value.ID
					}
					return "Selected ID: none"
				}).Style(s.FontSize(13))
				control.Label("Multiple projects")
				a.combo("Multiple projects", a.multiple, a.multipleView)
				ui.Text(func() string {
					values := a.multiple.Get().Values
					ids := make([]string, 0, len(values))
					for _, value := range values {
						ids = append(ids, value.ID)
					}
					return "Selected IDs: " + strings.Join(ids, ", ")
				}).Style(s.FontSize(13))
				control.Label("Project catalog")
				a.catalogCombobox()
			})
			ui.Text(a.message).Style(s.FontSize(13), s.TextColor(t.MutedForeground)).Role(ui.RoleStatus)
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write the closed parent window as a PNG")
	native := flag.Bool("native", false, "start with platform-themed controls")
	flag.Parse()
	a := &appState{native: ui.NewSignal(*native), cancelClose: ui.NewSignal(false), catalogScroll: ui.NewScrollState(), message: ui.NewSignal("Values stay local to this example."), projects: []project{
		{"atlas", "Atlas", "Go"}, {"beacon", "Beacon", "Rust"}, {"cedar", "Cedar", "TypeScript"},
		{"delta", "Delta", "Python"}, {"ember", "Ember", "Go"}, {"fjord", "Fjord", "Swift"},
		{"grove", "Grove", "Kotlin"}, {"harbor", "Harbor", "Rust"}, {"iris", "Iris", "TypeScript"},
		{"juniper", "Juniper", "Go"}, {"kite", "Kite", "Python"}, {"lumen", "Lumen", "Swift"},
	}}
	a.single = control.NewComboboxState(control.ComboboxState[project]{Value: control.ComboboxSelection[project]{Value: a.projects[0], Valid: true}})
	a.multiple = control.NewComboboxState(control.ComboboxState[project]{Values: []project{a.projects[1], a.projects[4]}})
	for i := range 240 {
		base := a.projects[i%len(a.projects)]
		a.entries = append(a.entries, project{fmt.Sprintf("%s-%03d", base.ID, i+1), fmt.Sprintf("%s %03d", base.Name, i+1), base.Stack})
	}
	a.catalog = control.NewComboboxState(control.ComboboxState[project]{Value: control.ComboboxSelection[project]{Value: a.entries[160], Valid: true}})
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(f, ui.Render(func() { c := ui.Current(); c.DisableAnimations(); a.view() }, 520, 500, 1))
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			log.Fatal(err, closeErr)
		}
		return
	}
	mygo.App.WhenReady(func() {
		parentWindow := mygo.NewWindow(mygo.WindowOptions{Title: "Desktop Combobox", Width: 520, Height: 500, Hidden: true, Content: ui.View(a.view)})
		a.host = desktop.NewHost(parentWindow)
		parentWindow.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
