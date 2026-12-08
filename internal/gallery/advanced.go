package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (s *State) sliderRangesPreview() {
	display.Card(func() {
		s.cardHeader("Ranges & levels", "Drag a thumb or focus it with Tab and use the arrow keys.")
		ui.Row().Style(style.Gap(24), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(16)).Children(func() {
				format := tr("Price range: $%.0f–$%.0f")
				ui.DynamicOn(func() string {
					return fmt.Sprintf(format, s.SliderRange[0].Get(), s.SliderRange[1].Get())
				}, func(label string) { display.Typography(label, display.Small) })
				control.RangeSlider(signalField(&s.SliderRange[0]), signalField(&s.SliderRange[1]), control.SliderProps{Label: tr("Price"), Step: 5, MinGap: 10,
					FormatValue: func(_ int, value float64) string { return fmt.Sprintf("$%.0f", value) }})
				display.Typography(tr("Equalizer bands"), display.Small)
				control.SliderValues(signalField(&s.SliderBands), control.SliderProps{Label: tr("Equalizer"), Step: 5, MinGap: 5,
					ThumbIDs: []string{"bass", "mid", "treble"}, ThumbLabels: []string{"Bass", "Midrange", "Treble"}})
			})
			control.Slider(signalField(&s.VerticalLevel), control.SliderProps{Label: tr("Output level"), Vertical: true, Step: 5}).Style(style.Height(120))
		})
	})
}

func (s *State) workspacePreview() {
	display.Card(func() {
		s.cardHeader("Resizable workspace", "Drag a divider, use its arrow keys, or press Enter to collapse the file pane.")
		t := ui.Untrack(theme.TokensOf)
		display.ResizablePanelGroup(signalField(&s.WorkspaceLayout), display.ResizablePanelGroupProps{Label: tr("Workspace layout"), WithHandle: true, Panels: []display.ResizablePanelProps{
			{ID: "files", Label: tr("Files"), DefaultSize: 24, MinSize: 15, MaxSize: 40, Collapsible: true, Content: func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(8), style.Background(t.Muted)).Children(func() {
					display.Typography(tr("Explorer"), display.Small)
					ui.Text("main.go")
					ui.Text("theme.go")
				})
			}},
			{ID: "editor", Label: tr("Editor"), DefaultSize: 52, MinSize: 30, Content: func() {
				display.ResizablePanelGroup(signalField(&s.EditorLayout), display.ResizablePanelGroupProps{Label: tr("Editor panes"), Vertical: true, WithHandle: true, Panels: []display.ResizablePanelProps{
					{ID: "source", Label: tr("Source"), DefaultSize: 65, MinSize: 25, Content: func() {
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(8)).Children(func() {
							display.Typography(tr("Source"), display.Small)
							ui.Text("func main() {\n    app.Run()\n}").Style(style.Font("monospace"), style.FontSize(12))
						})
					}},
					{ID: "terminal", Label: tr("Terminal"), DefaultSize: 35, MinSize: 20, Content: func() {
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Background(t.Muted)).Children(func() { ui.Text(tr("✓ Build complete")).Style(style.FontSize(12)) })
					}},
				}})
			}},
			{ID: "inspector", Label: tr("Inspector"), DefaultSize: 24, MinSize: 15, MaxSize: 40, Content: func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16), style.Gap(8)).Children(func() {
					display.Typography(tr("Inspector"), display.Small)
					ui.Text(tr("Native Go\nTheme aware")).Style(style.FontSize(12))
				})
			}},
		}}).Style(style.Height(280), style.BorderWidth(1), style.BorderColor(t.Border), style.Radius(t.RadiusMD()), style.Overflow(style.Clip))
	})
}

var previewRoutes = []navigation.NavItem{
	{Key: "docs", Label: "Documentation", Children: []navigation.NavItem{
		{Key: "start", Label: "Getting started", Description: "Create your first native application."},
		{Key: "themes", Label: "Themes", Description: "Colors and appearance that work together."},
		{Key: "motion", Label: "Motion", Description: "Responsive transitions and reduced motion."},
	}},
	{Key: "components", Label: "Components", Children: []navigation.NavItem{
		{Key: "buttons", Label: "Buttons"}, {Key: "inputs", Label: "Inputs"}, {Key: "panels", Label: "Panels"},
	}},
	{Key: "updates", Label: "Updates"},
}

func (s *State) routePanelsPreview() {
	display.Card(func() {
		s.cardHeader("Explore the kit", "Hover for a preview, or open a section with the keyboard.")
		route := signalField(&s.navRoute)
		ui.DynamicOn(s.nativeMenus, func(native bool) {
			if native {
				navigation.NativeNavigationMenu(route, previewRoutes)
				return
			}
			_, err := navigation.NavigationMenuWith(s.Popovers, "preview-route-panels", route, navigation.NavigationMenuProps{
				Label: tr("Explore navigation"), Items: []navigation.NavigationMenuItem{
					{Key: "docs", Label: tr("Documentation"), Width: 420, Links: previewRoutes[0].Children, Columns: 1},
					{Key: "components", Label: tr("Components"), Width: 520, Content: func(_ *ui.Context, choose func(string)) {
						ui.Row().Style(style.Gap(16), style.Width(style.Fill)).Children(func() {
							display.Avatar(display.AvatarProps{Fallback: "Go", Size: 48})
							ui.Column().Style(style.Grow(1), style.Gap(10)).Children(func() {
								display.CardHeader("Composable by design", "Build native experiences from small, focused components.")
								control.Button(tr("Browse components"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
									choose("buttons")
								})
							})
						})
					}},
					{Key: "updates", Label: tr("Updates")},
				},
			})
			if err != nil {
				s.popupError(err)
			}
		})
		ui.DynamicOn(route.Get, func(value string) {
			if value != "" {
				display.Typography(tr("Selected: ")+value, display.Muted)
			}
		})
	})
}

func (s *State) menubarPreview() {
	menus := []overlay.MenubarItem{
		{Key: "file", Label: tr("File"), Items: []overlay.MenuItem{{Key: "new", Label: tr("New project")}, {Key: "open", Label: tr("Open project")}, projectExportMenuItem(), {Separator: true}, {Key: "close", Label: tr("Close project")}}},
		{Key: "edit", Label: tr("Edit"), Items: []overlay.MenuItem{{Key: "undo", Label: tr("Undo")}, {Key: "redo", Label: tr("Redo")}}},
	}
	ui.DynamicOn(s.nativeMenus, func(native bool) {
		if native {
			desktop.NativeMenubar(menus, s.showMenuAction)
			return
		}
		if s.Menubar.Open == nil {
			s.Menubar = *desktop.NewMenubarState("")
		}
		if _, err := desktop.Menubar(s.Popovers, "preview-menubar", &s.Menubar, desktop.MenubarProps{Items: menus, OnChoose: s.showMenuAction}); err != nil {
			s.popupError(err)
		}
	})
}
