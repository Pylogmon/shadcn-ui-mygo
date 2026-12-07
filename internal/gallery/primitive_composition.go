package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

func (s *State) composedProjectTabs() {
	items := []struct{ value, label, content string }{
		{"overview", "Overview", "Your project at a glance."},
		{"activity", "Activity", "Your latest project updates."},
		{"settings", "Settings", "Manage your project preferences."},
	}
	if s.lineTab < 0 || s.lineTab >= len(items) {
		s.lineTab = 0
	}
	value := ui.NewSignal(items[s.lineTab].value)
	navigation.TabsRoot(value, navigation.TabsRootProps{Key: "project-tabs", Label: tr("Project view")}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			navigation.TabsList(navigation.TabsListProps{Variant: navigation.TabsLine}, func() {
				for _, item := range items {
					navigation.TabsTrigger(item.value, navigation.TabsTriggerProps{Label: tr(item.label)})
				}
			})
			ui.Box().Style(style.Grow(1), style.MinWidth(0))
			control.Button(tr("Show current view"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
				for _, item := range items {
					if item.value == value.Get() {
						signalField(&s.status).Set("Current view: " + item.label)
					}
				}
			})
		})
		for _, item := range items {
			navigation.TabsContent(item.value, navigation.TabsContentProps{}, func() {
				ui.Text(tr(item.content)).Style(style.Padding(12))
			})
		}
	})
	ui.Watch(value.Get, func(selected, _ string) {
		for index, item := range items {
			if item.value == selected {
				s.lineTab = index
				return
			}
		}
	})
}
