// The fixed Tabs examples, composed with native slots and public kit controls.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	nav "github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type recipe struct {
	ID, Title                                                          string
	Values                                                             []string
	Line, Content, Vertical, Icons, IconOnly, Dropdown, Input, Compare bool
	Disabled                                                           int
}

var recipes = []recipe{
	{ID: "basic", Title: "Basic", Values: []string{"home", "settings"}, Disabled: -1},
	{ID: "line", Title: "Line", Values: []string{"overview", "analytics", "reports"}, Line: true, Disabled: -1},
	{ID: "comparison", Title: "Variants Alignment", Values: []string{"overview", "analytics"}, Compare: true, Disabled: -1},
	{ID: "disabled", Title: "Disabled", Values: []string{"home", "settings"}, Disabled: 1},
	{ID: "icons", Title: "With Icons", Values: []string{"preview", "code"}, Icons: true, Disabled: -1},
	{ID: "icon-only", Title: "Icon Only", Values: []string{"home", "search", "settings"}, Icons: true, IconOnly: true, Disabled: -1},
	{ID: "multiple", Title: "Multiple", Values: []string{"overview", "analytics", "reports", "settings"}, Disabled: -1},
	{ID: "content", Title: "With Content", Values: []string{"account", "password", "notifications"}, Content: true, Disabled: -1},
	{ID: "line-content", Title: "Line With Content", Values: []string{"account", "password", "notifications"}, Line: true, Content: true, Disabled: -1},
	{ID: "line-disabled", Title: "Line Disabled", Values: []string{"overview", "analytics", "reports"}, Line: true, Disabled: 2},
	{ID: "dropdown", Title: "With Dropdown", Values: []string{"overview", "analytics", "reports"}, Content: true, Dropdown: true, Disabled: -1},
	{ID: "vertical", Title: "Vertical", Values: []string{"account", "password", "notifications"}, Vertical: true, Content: true, Disabled: -1},
	{ID: "input", Title: "With Input and Button", Values: []string{"overview", "analytics"}, Content: true, Input: true, Disabled: -1},
}

type appState struct {
	appearance                theme.Controller
	recipe                    *ui.Signal[string]
	values                    map[string]*ui.Signal[string]
	notes                     map[string]*ui.Signal[string]
	second, query, status     *ui.Signal[string]
	manual, noLoop, rtl, menu *ui.Signal[bool]
}

func newState(dark bool, id string) *appState {
	s := &appState{appearance: theme.Controller{Preset: "neutral", Mode: theme.LightMode}, recipe: ui.NewSignal(id), values: map[string]*ui.Signal[string]{}, notes: map[string]*ui.Signal[string]{}, second: ui.NewSignal("overview"), query: ui.NewSignal(""), status: ui.NewSignal(""),
		manual: ui.NewSignal(false), noLoop: ui.NewSignal(false), rtl: ui.NewSignal(false), menu: ui.NewSignal(false)}
	if dark {
		s.appearance.Mode = theme.DarkMode
	}
	for _, r := range recipes {
		s.values[r.ID] = ui.NewSignal(r.Values[0])
	}
	return s
}
func label(value string) string {
	if value == "code" {
		return "Code"
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
func tabIcon(value string) *ui.SVG {
	switch value {
	case "home":
		return outlined.Home()
	case "search":
		return outlined.Search()
	case "settings":
		return outlined.Settings()
	case "code":
		return outlined.Code()
	default:
		return outlined.Window()
	}
}
func (s *appState) view() {
	s.appearance.Apply()
	t := theme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(24), style.Gap(16), style.Background(t.Background), style.TextColor(t.Foreground)).Children(func() {
		display.Typography("Tabs composition", display.H2)
		ui.Text("Choose an example, edit a note, or use the controls beside the tab list.").Style(style.TextColor(t.MutedForeground))
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			options := make([]control.Option, 0, len(recipes))
			for _, r := range recipes {
				options = append(options, control.Option{Value: r.ID, Label: r.Title})
			}
			control.NativeSelect(s.recipe, control.SelectProps{Label: "Tabs example", Options: options}).Style(style.Width(230))
			control.Switch(s.manual, control.SwitchProps{Label: "Manual activation", Size: control.Small})
			control.Switch(s.noLoop, control.SwitchProps{Label: "Stop at ends", Size: control.Small})
			control.Switch(s.rtl, control.SwitchProps{Label: "Right to left", Size: control.Small})
		})
		type settings struct {
			id                  string
			manual, noLoop, rtl bool
		}
		ui.DynamicOn(func() settings { return settings{s.recipe.Get(), s.manual.Get(), s.noLoop.Get(), s.rtl.Get()} }, func(config settings) {
			selected := recipes[0]
			for _, r := range recipes {
				if r.ID == config.id {
					selected = r
					break
				}
			}
			display.Card(func() {
				display.Typography(selected.Title, display.H3)
				wrapper := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0))
				if config.rtl {
					wrapper.Direction(ui.RightToLeft)
				}
				wrapper.Children(func() {
					if selected.Compare {
						ui.Row().Style(style.Wrap(true), style.Gap(24)).Children(func() {
							s.group(selected, s.values[selected.ID], nav.TabsDefault, "default")
							s.group(selected, s.second, nav.TabsLine, "line")
						})
					} else {
						variant := nav.TabsDefault
						if selected.Line {
							variant = nav.TabsLine
						}
						s.group(selected, s.values[selected.ID], variant, selected.ID)
					}
				})
			}).Style(style.Width(style.Fill))
		})
		ui.Show(func() bool { return s.status.Get() != "" }, func() { ui.Text(s.status).Role(ui.RoleStatus) })
	})
}
func (s *appState) group(r recipe, value *ui.Signal[string], variant nav.TabsVariant, key string) {
	root := nav.TabsRoot(value, nav.TabsRootProps{Key: key, Label: r.Title + " " + key, Vertical: r.Vertical, Manual: s.manual.Peek(), NoLoop: s.noLoop.Peek(), OnValueChange: func(v string) { s.status.Set("Selected " + label(v)) }}, func() {
		header := ui.Row().Style(style.Gap(16), style.Align(style.Center))
		if r.Vertical {
			header.Style(style.NoShrink(true), style.AlignSelf(style.Start))
		} else if !r.Compare {
			header.Style(style.Width(style.Fill), style.Wrap(true))
		}
		header.Children(func() {
			nav.TabsList(nav.TabsListProps{Variant: variant}, func() {
				for i, v := range r.Values {
					p := nav.TabsTriggerProps{Label: label(v), Disabled: i == r.Disabled, HideLabel: r.IconOnly}
					if r.ID == "disabled" && i == r.Disabled {
						p.Label = "Disabled"
					}
					if r.Icons {
						p.Icon = tabIcon(v)
					}
					nav.TabsTrigger(v, p)
				}
			})
			if r.Input || r.Dropdown {
				ui.Box().Style(style.Grow(1), style.MinWidth(0))
			}
			if r.Input {
				control.Input(s.query, control.InputProps{Label: "Search tabs", Placeholder: "Search..."}).Style(style.Width(176))
				control.Button("Action", control.ButtonProps{}).OnClick(func() { s.status.Set("Action for " + value.Peek() + ": " + s.query.Peek()) })
			}
			if r.Dropdown {
				overlay.InWindowDropdownMenu(s.menu, overlay.MenuProps{OnChoose: func(chosen string) { s.status.Set("Menu " + chosen + " for " + value.Peek()) }, Items: []overlay.MenuItem{{Key: "settings", Label: "Settings"}, {Key: "export", Label: "Export"}, {Separator: true}, {Key: "archive", Label: "Archive"}}}, func(e ui.Element) {
					control.StyleButton(e, "", control.ButtonProps{Label: "More options", Icon: outlined.MoreHoriz(), Variant: control.Ghost, Size: control.IconSmall})
				})
			}
		})
		if r.Content {
			panel := ui.Column().Style(style.MinWidth(0), style.Padding(16), style.Radius(theme.TokensOf().RadiusMD()), style.BorderWidth(1), style.BorderColor(theme.TokensOf().Border))
			if r.Vertical {
				panel.Style(style.Basis(0), style.Grow(1))
			} else {
				panel.Style(style.Width(style.Fill))
			}
			panel.Children(func() {
				values := r.Values
				if r.Input {
					values = append(append([]string(nil), values...), "reports")
				}
				for _, v := range values {
					nav.TabsContent(v, nav.TabsContentProps{}, func() {
						description := map[string]string{"account": "Manage your account preferences and profile information.", "password": "Update your password to keep your account secure.", "notifications": "Configure how you receive notifications and alerts.", "overview": "View your dashboard metrics and key performance indicators.", "analytics": "Detailed analytics and insights about your data.", "reports": "Generate and view custom reports."}[v]
						ui.Text(description)
						noteKey := r.ID + "/" + v
						if s.notes[noteKey] == nil {
							s.notes[noteKey] = ui.NewSignal("")
						}
						control.Input(s.notes[noteKey], control.InputProps{Label: "Note for " + label(v), Placeholder: "Keep a note for this panel"}).Style(style.Width(style.Fill))
					})
				}
			})
		}
	})
	if !r.Compare {
		root.Style(style.Width(style.Fill))
	}
}
func main() {
	snapshot := flag.String("snapshot", "", "render the actual example as PNG")
	dark := flag.Bool("dark", false, "use dark appearance")
	id := flag.String("recipe", "input", "fixed example ID")
	flag.Parse()
	s := newState(*dark, *id)
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if err = png.Encode(f, ui.Render(s.view, 1000, 620, 1)); err != nil {
			f.Close()
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Tabs composition", Width: 1000, Height: 620, Content: ui.View(s.view)})
		w.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
