package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type previewState struct {
	static                                 bool
	saved, enabled, checked, bold, details bool
	dialog, popover, drawer, sheet         bool
	menu, confirm, command                 bool
	name, notes, code, framework, plan     string
	message, suggestion, action, query     string
	volume                                 float64
	page, tab, slide                       int
	panel                                  float32
	date                                   time.Time
	preset                                 string
	color                                  ui.Color
}

func newPreview() *previewState {
	return &previewState{
		enabled: true, framework: "Go", plan: "personal", volume: 64,
		page: 1, panel: 80, preset: "neutral", color: ui.Hex("#193cb8"), date: time.Now(),
	}
}

var previews = map[string]func(*previewState, *ui.Context){
	"home": (*previewState).showcase, "quickstart": (*previewState).buttons,
	"theme": (*previewState).themes, "buttons": (*previewState).buttons,
	"forms": (*previewState).forms, "choices": (*previewState).choices,
	"content": (*previewState).content, "data": (*previewState).data,
	"layout": (*previewState).layout, "navigation": (*previewState).navigation,
	"overlays": (*previewState).overlays, "conversation": (*previewState).conversation,
}

func (s *previewState) view(c *ui.Context, name string) {
	appearance := theme.Controller{Preset: s.preset}
	appearance.Apply(c)
	t := theme.TokensOf(c)
	padding := float32(20)
	if width, _ := c.Size(); width < 360 {
		padding = 12
	}
	maxWidth := float32(620)
	if name == "home" {
		maxWidth = 1180
	}
	ui.Column(c).Fill().Padding(padding).Background(t.Background).Children(func() {
		ui.Column(c).FillWidth().MaxWidth(maxWidth).AlignSelf(ui.Center).Gap(12).Children(func() {
			previews[name](s, c)
		})
	})
}

func (s *previewState) showcase(c *ui.Context) {
	if width, _ := c.Size(); width >= 760 && !s.static {
		ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Basis(0).Grow(1).MinWidth(0).Children(func() { s.projectCard(c) })
			ui.Column(c).Basis(0).Grow(1).MinWidth(0).Children(func() { s.activityCard(c) })
			ui.Column(c).Basis(0).Grow(1).MinWidth(0).Children(func() { s.buildCard(c) })
		})
		return
	}
	s.projectCard(c)
	s.activityCard(c)
}

func (s *previewState) projectCard(c *ui.Context) {
	display.CardWith(c, display.CardProps{Label: "Workspace settings"}, display.CardSlots{
		Title: "Workspace settings", Description: "Manage your project and preferences.",
		Action: func(c *ui.Context) { display.Badge(c, "Live", display.BadgeSoft) },
		Content: func(c *ui.Context) {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				control.Input(c, &s.name, control.InputProps{Label: "Project name", Placeholder: "Studio workspace"}).FillWidth()
				control.Switch(c, &s.enabled, control.SwitchProps{Label: "Email notifications"})
			})
		},
		Footer: func(c *ui.Context) {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				if control.Button(c, "Save changes", control.ButtonProps{}).Clicked() {
					s.saved = true
				}
				if s.saved {
					ui.Text(c, "Changes saved").Role(ui.RoleStatus)
				}
			})
		},
	}).FillWidth()
}

func (s *previewState) activityCard(c *ui.Context) {
	display.CardWith(c, display.CardProps{}, display.CardSlots{
		Title: "Weekly activity", Description: "Deployments by day.",
		Action: func(c *ui.Context) { display.Badge(c, "6 days", display.BadgeOutline) },
		Content: func(c *ui.Context) {
			activityChart(c, 126, s.static)
		},
	}).FillWidth()
}

func (s *previewState) buildCard(c *ui.Context) {
	display.CardWith(c, display.CardProps{}, display.CardSlots{
		Title: "Build status", Description: "Current desktop release.",
		Content: func(c *ui.Context) {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				display.Progress(c, .68, display.ProgressProps{Label: "Upload artifacts"})
				display.Separator(c, false)
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "macOS")
					display.Badge(c, "Ready", display.BadgeSoft)
				})
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Windows")
					display.Badge(c, "Building", display.BadgeOutline)
				})
			})
		},
	}).FillWidth()
}

func (s *previewState) buttons(c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		if control.Button(c, "Save changes", control.ButtonProps{}).Clicked() {
			s.saved = true
		}
		if control.Button(c, "Reset", control.ButtonProps{Variant: control.Outline}).Clicked() {
			s.saved = false
		}
		control.Button(c, "Disabled", control.ButtonProps{Disabled: true})
	})
	control.ButtonGroup(c, func() {
		control.ButtonGroupItem(c, control.Button(c, "Day", control.ButtonProps{Variant: control.Outline}))
		control.ButtonGroupItem(c, control.Button(c, "Week", control.ButtonProps{Variant: control.Outline}))
	})
	label := "No changes saved."
	if s.saved {
		label = "Changes saved."
	}
	ui.Text(c, label).Role(ui.RoleStatus).TextColor(theme.TokensOf(c).MutedForeground)
}

func (s *previewState) forms(c *ui.Context) {
	control.Field(c, control.FieldProps{Label: "Name", Description: "Shown on your profile."}, func() ui.Element {
		return control.Input(c, &s.name, control.InputProps{Placeholder: "Ada Lovelace"}).FillWidth()
	})
	control.Textarea(c, &s.notes, control.TextareaProps{Label: "Notes", Placeholder: "Tell us about your project."}).FillWidth()
	control.InputOTP(c, &s.code, control.InputOTPProps{Length: 6, Groups: []int{3, 3}, Label: "Verification code", DigitsOnly: true})
}

func (s *previewState) choices(c *ui.Context) {
	ui.Row(c).Wrap().Gap(12).Children(func() {
		control.Checkbox(c, &s.checked, "Send a receipt", control.CheckboxProps{})
		control.Switch(c, &s.enabled, control.SwitchProps{Label: "Notifications"})
		control.Toggle(c, &s.bold, "Bold", control.ToggleProps{})
	})
	control.RadioGroup(c, &s.plan, control.RadioGroupProps{Options: []control.Option{
		{Value: "personal", Label: "Personal"}, {Value: "team", Label: "Team"},
	}})
	control.Select(c, &s.framework, control.SelectProps{Label: "Language", Options: []control.Option{
		{Value: "Go", Label: "Go"}, {Value: "Rust", Label: "Rust"}, {Value: "Swift", Label: "Swift"},
	}})
	control.Slider(c, &s.volume, control.SliderProps{Min: 0, Max: 100, Step: 1, Label: "Volume"}).FillWidth()
	ui.Text(c, fmt.Sprintf("Volume: %.0f%%", s.volume))
	control.Combobox(c, &s.suggestion, control.ComboboxProps{Label: "Editor", Placeholder: "Find an editor", Options: []control.Option{
		{Value: "VS Code", Label: "VS Code"}, {Value: "Vim", Label: "Vim"}, {Value: "Zed", Label: "Zed"},
	}}).FillWidth()
	control.ColorPicker(c, &s.color, control.ColorPickerProps{Label: "Accent color", SwatchSize: 28})
}

func (s *previewState) content(c *ui.Context) {
	display.CardWith(c, display.CardProps{Size: display.CardSmall}, display.CardSlots{
		Title: "Release notes", Description: "Your latest workspace update.",
		Action: func(c *ui.Context) { display.Badge(c, "New", display.BadgeSoft) },
		Content: func(c *ui.Context) {
			display.Typography(c, "Your team can now share presets.", display.Paragraph)
			display.Collapsible(c, "Read more", &s.details, func() {
				ui.Text(c, "Presets are available in workspace settings.").Wrap()
			})
		},
	}).FillWidth()
	display.Alert(c, display.AlertProps{Title: "Up to date", Description: "All changes are synced."}).FillWidth()
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		display.Avatar(c, display.AvatarProps{Fallback: "AL"})
		ui.Text(c, "Ada Lovelace")
		display.Kbd(c, "Esc")
	})
	display.Item(c, display.ItemProps{Title: "Build artifacts", Description: "2 files", Variant: display.ItemOutline}).FillWidth()
	display.CodeBlock(c, display.CodeBlockProps{Title: "main.go", Language: "go", Code: "theme.Apply(c)", FitContent: true})
}

func activityChart(c *ui.Context, height float32, static bool) {
	display.Chart(c, display.ChartProps{
		Kind: display.BarChart, Label: "Deployments", Height: height,
		Labels:                  []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		Series:                  []display.ChartSeries{{Name: "Deployments", Values: []float64{10, 18, 13, 24, 20, 28}}},
		Cartesian:               display.ChartCartesianProps{HideValueAxis: true},
		TooltipFollowInspection: true,
		Animation:               display.ChartAnimationProps{Disabled: static},
	})
}

func (s *previewState) data(c *ui.Context) {
	activityChart(c, 176, false)
	display.TableWith(c, display.TableOptions{},
		display.TableHeader(display.TableRow(display.TableRowProps{},
			display.TableHead("Environment"), display.TableHead("Status"))),
		display.TableBody(
			display.TableRow(display.TableRowProps{}, display.TableCell("Production"), display.TableCell("Ready")),
			display.TableRow(display.TableRowProps{}, display.TableCell("Staging"), display.TableCell("Building")),
		),
	)
}

func (s *previewState) layout(c *ui.Context) {
	display.Calendar(c, &s.date)
	display.Separator(c, false)
	display.Accordion(c, display.AccordionProps{Single: true, DefaultOpenKeys: []string{}, Items: []display.AccordionItem{
		{Key: "project", Title: "Project details", Description: "Created for the desktop app."},
	}})
	display.Resizable(c, &s.panel, display.ResizableProps{Min: 45, Max: 260}, func() {
		ui.Text(c, "Files").Padding(8)
	}, func() {
		ui.Text(c, "Editor").Padding(8)
	}).Height(54)
	display.Carousel(c, &s.slide, 3, func(i int) {
		ui.Box(c).FillWidth().Height(68).Center().Radius(8).Background(theme.TokensOf(c).Muted).Children(func() {
			ui.Text(c, fmt.Sprintf("Slide %d", i+1))
		})
	})
}

func (s *previewState) navigation(c *ui.Context) {
	navigation.Breadcrumb(c, []navigation.BreadcrumbItem{{Label: "Workspace"}, {Label: "Projects"}})
	navigation.Tabs(c, &s.tab, navigation.TabsProps{Variant: navigation.TabsLine, Items: []navigation.TabItem{
		{Key: "account", Label: "Account"}, {Key: "security", Label: "Security"},
	}}, func(i int) {
		ui.Box(c).FillWidth().Padding(12).Children(func() {
			ui.Text(c, []string{"Manage profile and preferences.", "Review sign-in settings."}[i])
		})
	})
	navigation.Pagination(c, &s.page, navigation.PaginationProps{Pages: 5, Compact: true})
	ui.Text(c, fmt.Sprintf("Page %d of 5", s.page))
}

func (s *previewState) overlays(c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		if control.Button(c, "Open dialog", control.ButtonProps{}).Clicked() {
			s.dialog = true
		}
		anchor := control.Button(c, "Popover", control.ButtonProps{Variant: control.Outline})
		if anchor.Clicked() {
			s.popover = !s.popover
		}
		overlay.InWindowPopover(c, anchor, &s.popover, overlay.PopoverProps{}, func() {
			ui.Text(c, "Changes are saved locally.").Padding(12)
		})
		if control.Button(c, "Show toast", control.ButtonProps{Variant: control.Outline}).Clicked() {
			overlay.Toast(c, ui.Toast{Title: "Project saved"})
		}
		tip := control.Button(c, "Tooltip", control.ButtonProps{Variant: control.Ghost})
		overlay.InWindowTooltip(c, tip, "Workspace shortcuts", overlay.TooltipProps{})
	})
	ui.Row(c).Wrap().Gap(8).Children(func() {
		if control.Button(c, "Drawer", control.ButtonProps{Variant: control.Outline}).Clicked() {
			s.drawer = true
		}
		if control.Button(c, "Sheet", control.ButtonProps{Variant: control.Outline}).Clicked() {
			s.sheet = true
		}
		if control.Button(c, "Confirm", control.ButtonProps{Variant: control.Outline}).Clicked() {
			s.confirm = true
		}
		if control.Button(c, "Command", control.ButtonProps{Variant: control.Outline}).Clicked() {
			s.command = true
		}
		chosen := overlay.InWindowDropdownMenu(c, &s.menu, overlay.MenuProps{Items: []overlay.MenuItem{
			{Key: "duplicated", Label: "Duplicate project"}, {Key: "archived", Label: "Archive project"},
		}}, func(trigger ui.Element) {
			control.StyleButton(c, trigger, "Project menu", control.ButtonProps{Variant: control.Outline})
		})
		if chosen != "" {
			s.action = "Project " + chosen
		}
	})
	if s.action != "" {
		ui.Text(c, s.action).Role(ui.RoleStatus)
	}
	overlay.Dialog(c, &s.dialog, overlay.DialogProps{Title: "Rename project", Description: "Choose a name for the workspace."}, func() {
		control.Input(c, &s.name, control.InputProps{Label: "Project name"}).FillWidth()
		if control.Button(c, "Done", control.ButtonProps{}).Clicked() {
			s.dialog = false
		}
	})
	overlay.Drawer(c, &s.drawer, overlay.DrawerProps{Title: "Workspace activity", Side: overlay.Bottom, Height: 180, ShowSwipeHandle: true}, func() {
		ui.Text(c, "The workspace is up to date.").Wrap()
	})
	overlay.Sheet(c, &s.sheet, overlay.SheetProps{Title: "Project details", Side: overlay.Right}, func() {
		ui.Text(c, "Visibility: private").Wrap()
	})
	if overlay.AlertDialog(c, &s.confirm, overlay.AlertDialogProps{Title: "Archive project?", ActionLabel: "Archive", CancelLabel: "Cancel", Small: true}) {
		s.confirm, s.action = false, "Project archived"
	}
	command := overlay.CommandDialog(c, &s.command, &s.query, overlay.CommandProps{Placeholder: "Search project actions", Items: []overlay.CommandItem{
		{Label: "Open settings", Value: "Settings opened"}, {Label: "Show activity", Value: "Activity opened"},
	}})
	if command != "" {
		s.action = command
	}
	overlay.Toaster(c)
}

func (s *previewState) conversation(c *ui.Context) {
	conversation.Marker(c, "Workspace assistant", conversation.MarkerProps{})
	conversation.Message(c, conversation.MessageProps{}, func() {
		conversation.Bubble(c, conversation.BubbleProps{}, func() {
			ui.Text(c, "The build is ready for review.").Wrap()
		})
		conversation.Attachment(c, conversation.AttachmentProps{Name: "build-report.pdf", SizeBytes: 86_400})
	})
	control.Input(c, &s.notes, control.InputProps{Label: "Reply", Placeholder: "Write a message"}).FillWidth()
	if control.Button(c, "Send", control.ButtonProps{Disabled: s.notes == ""}).Clicked() {
		s.message, s.notes = s.notes, ""
	}
	if s.message != "" {
		conversation.Bubble(c, conversation.BubbleProps{}, func() {
			ui.Text(c, s.message).Wrap()
		})
	}
}

func (s *previewState) themes(c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		for _, preset := range []string{"blue", "rose", "green"} {
			if control.Button(c.Key(preset), preset, control.ButtonProps{Variant: control.Outline}).Clicked() {
				s.preset = preset
			}
		}
	})
	display.CardWith(c, display.CardProps{}, display.CardSlots{
		Title: "Workspace theme", Description: "Choose a color above.",
		Content: func(c *ui.Context) {
			display.Badge(c, "Active", display.BadgeSoft)
			control.Button(c, "Primary action", control.ButtonProps{})
			display.Progress(c, .68, display.ProgressProps{Label: "Setup progress"})
		},
	}).FillWidth()
}
