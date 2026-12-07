package gallery

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/commandstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type commandCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*commandSourceDraft
}

type commandSourceDraft struct {
	query    *ui.Signal[string]
	selected *ui.Signal[string]
}

type commandSourceMount struct {
	open   *ui.Signal[bool]
	opener ui.Element
}

var commandCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Inline Command (docs)"},
	{Value: "usage", Label: "Command usage (docs)"},
	{Value: "basic", Label: "Basic Command Dialog (docs)"},
	{Value: "shortcuts", Label: "Command Shortcuts (docs)"},
	{Value: "groups", Label: "Command Groups (docs)"},
	{Value: "scrollable", Label: "Scrollable Command (docs)"},
	{Value: "rtl", Label: "Translated Command"},
	{Value: "create-inline", Label: "Create: Inline Command"},
	{Value: "create-basic", Label: "Create: Basic Command"},
	{Value: "create-shortcuts", Label: "Create: Command with Shortcuts"},
	{Value: "create-groups", Label: "Create: Command with Groups"},
	{Value: "create-many", Label: "Create: Many Command Groups and Items"},
	{Value: "retained-groups", Label: "Retained command groups"},
}

const (
	commandSourcePlaceholder = "Type a command or search..."
	commandSourceEmpty       = "No results found."
)

var commandSourceTranslations = map[string]map[string]string{
	"ar": {
		commandSourcePlaceholder: "اكتب أمرًا أو ابحث...", commandSourceEmpty: "لم يتم العثور على نتائج.",
		"Suggestions": "اقتراحات", "Calendar": "التقويم", "Search Emoji": "البحث عن الرموز التعبيرية", "Calculator": "الآلة الحاسبة",
		"Settings": "الإعدادات", "Profile": "الملف الشخصي", "Billing": "الفوترة",
	},
	"he": {
		commandSourcePlaceholder: "הקלד פקודה או חפש...", commandSourceEmpty: "לא נמצאו תוצאות.",
		"Suggestions": "הצעות", "Calendar": "לוח שנה", "Search Emoji": "חפש אמוג'י", "Calculator": "מחשבון",
		"Settings": "הגדרות", "Profile": "פרופיל", "Billing": "חיוב",
	},
}

func commandSourceRow(label, group, shortcut string, icon *ui.SVG) overlay.CommandItem {
	return overlay.CommandItem{Value: label, Label: label, Group: group, Shortcut: shortcut, Icon: icon}
}

var commandSourceSuggestions = []overlay.CommandItem{
	commandSourceRow("Calendar", "Suggestions", "", outlined.CalendarToday()),
	commandSourceRow("Search Emoji", "Suggestions", "", outlined.SentimentSatisfied()),
	commandSourceRow("Calculator", "Suggestions", "", outlined.Calculate()),
}

var commandSourceSettings = []overlay.CommandItem{
	commandSourceRow("Profile", "Settings", "⌘P", outlined.Person()),
	commandSourceRow("Billing", "Settings", "⌘B", outlined.CreditCard()),
	commandSourceRow("Settings", "Settings", "⌘S", outlined.Settings()),
}

var commandSourceMany = []overlay.CommandItem{
	commandSourceRow("Home", "Navigation", "⌘H", outlined.Home()),
	commandSourceRow("Inbox", "Navigation", "⌘I", outlined.Inbox()),
	commandSourceRow("Documents", "Navigation", "⌘D", outlined.Description()),
	commandSourceRow("Folders", "Navigation", "⌘F", outlined.Folder()),
	{Separator: true},
	commandSourceRow("New File", "Actions", "⌘N", outlined.Add()),
	commandSourceRow("New Folder", "Actions", "⇧⌘N", outlined.CreateNewFolder()),
	commandSourceRow("Copy", "Actions", "⌘C", outlined.ContentCopy()),
	commandSourceRow("Cut", "Actions", "⌘X", outlined.ContentCut()),
	commandSourceRow("Paste", "Actions", "⌘V", outlined.ContentPaste()),
	commandSourceRow("Delete", "Actions", "⌫", outlined.Delete()),
	{Separator: true},
	commandSourceRow("Grid View", "View", "", outlined.GridView()),
	commandSourceRow("List View", "View", "", outlined.List()),
	commandSourceRow("Zoom In", "View", "⌘+", outlined.ZoomIn()),
	commandSourceRow("Zoom Out", "View", "⌘-", outlined.ZoomOut()),
	{Separator: true},
	commandSourceRow("Profile", "Account", "⌘P", outlined.Person()),
	commandSourceRow("Billing", "Account", "⌘B", outlined.CreditCard()),
	commandSourceRow("Settings", "Account", "⌘S", outlined.Settings()),
	commandSourceRow("Notifications", "Account", "", outlined.Notifications()),
	commandSourceRow("Help & Support", "Account", "", outlined.Help()),
	{Separator: true},
	commandSourceRow("Calculator", "Tools", "", outlined.Calculate()),
	commandSourceRow("Calendar", "Tools", "", outlined.CalendarToday()),
	commandSourceRow("Image Editor", "Tools", "", outlined.Image()),
	commandSourceRow("Code Editor", "Tools", "", outlined.Code()),
}

func (p *commandCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*commandSourceDraft)
	}
	p.sourceRecipePicker.view(host, native, "source-command", "Command compositions", "Command configuration",
		"Command language", commandCompositionRecipes, p.draw)
}

func (p *commandCompositionPreviewState) translate(text string) string {
	if signalField(&p.recipe).Get() == "rtl" {
		if result := commandSourceTranslations[signalField(&p.language).Get()][text]; result != "" {
			return result
		}
	}
	return text
}

func (p *commandCompositionPreviewState) sourceItems() ([]overlay.CommandItem, bool) {
	switch signalField(&p.recipe).Get() {
	case "basic", "create-basic":
		items := slices.Clone(commandSourceSuggestions)
		for i := range items {
			items[i].Icon = nil
		}
		return items, true
	case "shortcuts", "create-shortcuts":
		return commandSourceSettings, true
	case "scrollable", "create-many":
		return commandSourceMany, true
	case "retained-groups":
		return []overlay.CommandItem{
			{Value: "Open project", GroupKey: "workspace", Icon: outlined.Folder()},
			{Value: "Calendar", GroupKey: "workspace", Icon: outlined.CalendarToday()},
			{Value: "Help & Support", GroupKey: "help", Icon: outlined.Help()},
			{Value: "Keyboard shortcuts", GroupKey: "help", Icon: outlined.Keyboard()},
		}, false
	}
	items := slices.Concat(commandSourceSuggestions, []overlay.CommandItem{{Separator: true}}, commandSourceSettings)
	switch signalField(&p.recipe).Get() {
	case "usage":
		for i := range items {
			items[i].Icon, items[i].Shortcut = nil, ""
		}
	case "demo", "rtl":
		for i := range items {
			items[i].Disabled = items[i].Value == "Calculator"
			items[i].Label, items[i].Group = p.translate(items[i].Label), p.translate(items[i].Group)
		}
	}
	return items, signalField(&p.recipe).Get() == "groups" || signalField(&p.recipe).Get() == "create-groups"
}

func (p *commandCompositionPreviewState) draw() {
	draft := p.drafts[signalField(&p.recipe).Get()]
	if draft == nil {
		draft = &commandSourceDraft{}
		p.drafts[p.recipe.Get()] = draft
	}
	items, dialog := p.sourceItems()
	props := overlay.CommandProps{
		Items: items, Label: "Example command menu", InputLabel: "Search example commands", ListLabel: "Example command results",
		Placeholder: p.translate(commandSourcePlaceholder), EmptyText: p.translate(commandSourceEmpty), NoLoop: true,
		Filter: func(item overlay.CommandItem, query string) float64 { return overlay.CommandScore(item.Label, query) },
		OnSelect: func(item overlay.CommandItem) {
			signalField(&draft.selected).Set(item.Value)
		},
	}
	if signalField(&p.recipe).Get() == "retained-groups" {
		props.DefaultActiveKey = "Help & Support"
		props.Groups = map[string]overlay.CommandGroup{
			"workspace": {Label: tr("Suggestions")},
			"help":      {Label: tr("Always available"), ForceMount: true},
		}
		props.Placeholder, props.EmptyText = tr(commandSourcePlaceholder), tr(commandSourceEmpty)
		for i := range items {
			items[i].Label = tr(items[i].Value)
		}
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12))
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if dialog {
			mount := new(commandSourceMount)
			control.Button("Open Menu", control.ButtonProps{Variant: control.Outline}).Ref(&mount.opener).OnClick(func() {
				signalField(&mount.open).Set(true)
			})
			props.DialogTitle, props.DialogDescription = "Command Palette", "Search for a command to run..."
			props.KeepOpenOnSelect, props.ReturnFocus = true, &mount.opener
			overlay.CommandDialog(signalField(&mount.open), signalField(&draft.query), props)
		} else {
			tokens := theme.TokensReader()
			frame := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.BorderWidth(1), s.Overflow(s.Clip),
				s.Radius(func() float32 { t := tokens(); return t.Radius * commandstyle.Of(t.Style).Radius }),
				s.BorderColor(func() s.Color { return tokens().Border }))
			if signalField(&p.recipe).Get() != "create-inline" {
				frame.Style(s.MaxWidth(384))
			}
			frame.Children(func() { overlay.Command(signalField(&draft.query), props) })
		}
		selected := signalField(&draft.selected)
		locale := ui.Current().Locale()
		message := messages.Format(locale, "Selected command: %s", nil)
		ui.Show(func() bool { return selected.Get() != "" }, func() {
			ui.Text(func() string {
				label := p.translate(selected.Get())
				if signalField(&p.recipe).Get() == "retained-groups" {
					label = messages.Format(locale, label, nil)
				}
				return fmt.Sprintf(message, label)
			}).Style(s.FontSize(13)).Role(ui.RoleStatus)
		})
	})
}
