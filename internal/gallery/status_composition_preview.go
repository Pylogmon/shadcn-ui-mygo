package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Persistent values belong to the application. Rich slots and menu callbacks
// are created only in the current window build; none are kept in this model.
type statusCompositionPreviewState struct {
	alertPicker, emptyPicker sourceRecipePicker
	enabled, undone          bool
	alertAction, emptyAction *ui.Signal[string]
	refreshes                int
	queries                  map[string]*ui.Signal[string]
}

var statusAlertRecipes = []control.Option{
	{Value: "basic", Label: "Account updated"},
	{Value: "color", Label: "Amber subscription notice"},
	{Value: "enable", Label: "Enable dark mode action"},
	{Value: "docs-payment", Label: "Payment successful"},
	{Value: "docs-feature", Label: "New feature available"},
	{Value: "docs-failed", Label: "Payment failed"},
	{Value: "rtl", Label: "Translated RTL alerts"},
	{Value: "basic-title", Label: "Title only"},
	{Value: "basic-both", Label: "Title and description"},
	{Value: "basic-description", Label: "Description only"},
	{Value: "icon-title-link", Label: "Icon and title link"},
	{Value: "icon-description-links", Label: "Icon and two inline links"},
	{Value: "icon-both", Label: "Icon, title and description"},
	{Value: "long-title", Label: "Long title"},
	{Value: "long-description", Label: "Long description"},
	{Value: "long-both", Label: "Long title and description"},
	{Value: "session", Label: "Expired session"},
	{Value: "payment-list", Label: "Destructive payment checklist"},
	{Value: "undo", Label: "Undo action"},
	{Value: "badge", Label: "Badge action slot"},
}

var statusEmptyRecipes = []control.Option{
	{Value: "projects", Label: "No projects"},
	{Value: "avatar", Label: "Offline user"},
	{Value: "team", Label: "No team members"},
	{Value: "notifications", Label: "Muted notifications"},
	{Value: "cloud", Label: "Dashed cloud storage"},
	{Value: "search", Label: "Search input group"},
	{Value: "rtl", Label: "Translated RTL projects"},
	{Value: "create-projects", Label: "Create: Basic projects"},
	{Value: "no-results", Label: "Create: No search results"},
	{Value: "border-search", Label: "Create: Bordered search"},
	{Value: "posts", Label: "Create: No posts"},
	{Value: "muted-search", Label: "Create: Muted search"},
	{Value: "card-projects", Label: "Create: Empty in Card"},
}

func (p *statusCompositionPreviewState) initialize() {
	if p.alertPicker.recipe != nil {
		return
	}
	p.alertPicker.recipe, p.emptyPicker.recipe = ui.NewSignal("basic"), ui.NewSignal("projects")
	p.alertAction, p.emptyAction = ui.NewSignal(""), ui.NewSignal("")
	p.queries = map[string]*ui.Signal[string]{}
}

func (p *statusCompositionPreviewState) query(key string) *ui.Signal[string] {
	if q := p.queries[key]; q != nil {
		return q
	}
	q := ""
	signal := ui.NewSignal(q)
	p.queries[key] = signal
	return signal
}

func (p *statusCompositionPreviewState) view(h *desktop.Host, native bool) (ui.Element, ui.Element) {
	p.initialize()
	status := func(action *ui.Signal[string]) {
		ui.Show(func() bool { return action.Get() != "" }, func() {
			ui.Text(action.Get).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(action.Get)
		})
	}
	alert := display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Alert compositions")}, display.CardSlots{
		Title: tr("Alert compositions"), Description: tr("Source notices, inline links and independent actions."),
		Content: func() {
			p.alertPicker.content(h, native, "status-alert", "Alert configuration", "Alert language", statusAlertRecipes, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(16)).Children(p.alert)
			})
			status(p.alertAction)
		},
	})
	empty := display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Empty compositions")}, display.CardSlots{
		Title: tr("Empty compositions"), Description: tr("A useful next step, real search and local actions."),
		Content: func() {
			p.emptyPicker.content(h, native, "status-empty", "Empty configuration", "Empty language", statusEmptyRecipes, func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(func() {
					if p.emptyPicker.recipe.Peek() == "card-projects" {
						display.CardWith(display.CardProps{}, display.CardSlots{Content: p.empty})
					} else {
						p.empty()
					}
				})
			})
			status(p.emptyAction)
		},
	})
	return alert, empty
}

func statusLanguages() []control.Option {
	return []control.Option{{Value: "ar", Label: "العربية"}, {Value: "he", Label: "עברית"}, {Value: "en", Label: "English"}}
}

func (p *statusCompositionPreviewState) inline(color s.Color, parts ...statusInlinePart) ui.Element {
	return ui.RichText(func() {
		for _, part := range parts {
			if part.action == "" {
				ui.Text(tr(part.text))
			} else {
				ui.Link(tr(part.text), "").Style(s.TextColor(color), s.Underline(true), s.UnderlineOffset(4)).OnClick(func() {
					p.alertAction.Set("Local alert link: " + part.action)
				})
			}
		}
	}).Style(s.Width(s.Fill), s.MinWidth(0), s.TextColor(color))
}

type statusInlinePart struct{ text, action string }

func (p *statusCompositionPreviewState) alert() {
	recipe := p.alertPicker.recipe.Peek()
	t := ui.Untrack(theme.TokensOf)
	props := display.AlertProps{}
	slots := display.AlertSlots{}
	width := float32(512)
	if !strings.Contains(recipe, "-") && recipe != "session" && recipe != "undo" && recipe != "badge" {
		width = 448
	}
	switch recipe {
	case "basic":
		props.Title, props.Description, props.Icon = "Account updated successfully", "Your profile information has been saved. Changes will be reflected immediately.", outlined.CheckCircle()
	case "color":
		foreground, background, border := statusAmber(900), statusAmber(50), statusAmber(200)
		if t.Dark {
			foreground, background, border = statusAmber(50), statusAmber(950), statusAmber(900)
		}
		props.Title, props.Icon = "Your subscription will expire in 3 days.", outlined.Warning()
		slots.Description = func() {
			ui.Text(tr("Renew now to avoid service interruption or upgrade to a paid plan to continue using the service.")).Style(s.TextColor(foreground))
		}
		display.AlertWith(props, slots).Style(s.MaxWidth(width), s.BorderWidth(1), s.BorderColor(border), s.Background(background), s.TextColor(foreground))
		return
	case "enable":
		props.Title, props.Description = "Dark mode is now available", "Enable it under your profile settings to get started."
		slots.Action = func() {
			control.Button(tr("Enable"), control.ButtonProps{Size: control.ExtraSmall}).OnClick(func() {
				p.enabled = true
				p.alertAction.Set("Dark mode preference enabled locally")
			})
		}
	case "docs-payment", "docs-feature":
		payment, paymentBody, feature, featureBody := statusAlertWords("en")
		props.Title, props.Description, props.Icon = payment, paymentBody, outlined.CheckCircle()
		if recipe == "docs-feature" {
			props.Title, props.Description, props.Icon = feature, featureBody, outlined.Info()
		}
		width = 448
	case "docs-failed":
		props.Title, props.Description, props.Icon, props.Destructive = "Payment failed", "Your payment could not be processed. Please check your payment method and try again.", outlined.Error(), true
		width = 448
	case "rtl":
		payment, paymentBody, feature, featureBody := statusAlertWords(p.alertPicker.language.Peek())
		display.Alert(display.AlertProps{Title: tr(payment), Description: tr(paymentBody), Icon: outlined.CheckCircle()}).Key("payment").Style(s.MaxWidth(448))
		display.Alert(display.AlertProps{Title: tr(feature), Description: tr(featureBody), Icon: outlined.Info()}).Key("feature").Style(s.MaxWidth(448))
		return
	case "basic-title", "basic-both":
		props.Title = "Success! Your changes have been saved."
		if recipe == "basic-both" {
			props.Description = "This is an alert with title and description."
		}
	case "basic-description":
		props.Description = "This one has a description only. No title. No icon."
	case "icon-title-link":
		props.Icon = outlined.Error()
		slots.Title = func() {
			p.inline(t.CardForeground, statusInlinePart{text: "Let's try one with icon, title and a "}, statusInlinePart{text: "link", action: "title"}, statusInlinePart{text: "."}).Style(s.FontWeight(500))
		}
	case "icon-description-links":
		props.Icon = outlined.Error()
		slots.Description = func() {
			p.inline(t.MutedForeground, statusInlinePart{text: "This one has an icon and a description only. No title. "}, statusInlinePart{text: "But it has a link", action: "first"}, statusInlinePart{text: " and a "}, statusInlinePart{text: "second link", action: "second"}, statusInlinePart{text: "."})
		}
	case "icon-both":
		props.Icon, props.Title, props.Description = outlined.Error(), "Success! Your changes have been saved", "This is an alert with icon, title and description."
	case "long-title":
		props.Icon, props.Title = outlined.Error(), "This is a very long alert title that demonstrates how the component handles extended text content and potentially wraps across multiple lines"
	case "long-description":
		props.Icon, props.Description = outlined.Error(), "This is a very long alert description that demonstrates how the component handles extended text content and potentially wraps across multiple lines"
	case "long-both":
		props.Icon, props.Title = outlined.Error(), "This is an extremely long alert title that spans multiple lines to demonstrate how the component handles very lengthy headings while maintaining readability and proper text wrapping behavior"
		props.Description = "This is an equally long description that contains detailed information about the alert. It shows how the component can accommodate extensive content while preserving proper spacing, alignment, and readability across different screen sizes and viewport widths. This helps ensure the user experience remains consistent regardless of the content length."
	case "session":
		props.Icon, props.Title, props.Description, props.Destructive = outlined.Error(), "Something went wrong!", "Your session has expired. Please log in again.", true
	case "payment-list":
		props.Icon, props.Title, props.Destructive = outlined.Error(), "Unable to process your payment.", true
		slots.Description = func() {
			p.inline(t.Destructive.Alpha(.9), statusInlinePart{text: "Please verify your "}, statusInlinePart{text: "billing information", action: "billing"}, statusInlinePart{text: " and try again."})
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleList).Label(tr("Payment recovery checklist")).Children(func() {
				for i, text := range []string{"Check your card details", "Ensure sufficient funds", "Verify billing address"} {
					ui.Row().Key(i).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Role(ui.RoleListItem).Label(tr(text)).PositionInSet(i+1, 3).Children(func() {
						ui.Text("•").AccessHidden(true)
						ui.Text(tr(text)).Style(s.MinWidth(0), s.Grow(1)).AccessHidden(true)
					})
				}
			})
		}
	case "undo", "badge":
		props.Icon, props.Title = outlined.Error(), "The selected emails have been marked as spam."
		if recipe == "undo" {
			slots.Action = func() {
				control.Button(tr("Undo"), control.ButtonProps{Size: control.ExtraSmall}).OnClick(func() {
					p.undone = true
					p.alertAction.Set("Local spam action undone")
				})
			}
		} else {
			props.Description = "This is a very long alert title that demonstrates how the component handles extended text content."
			slots.Action = func() { display.Badge(tr("Badge"), display.BadgeSecondary) }
		}
	}
	display.AlertWith(props, slots).Style(s.MaxWidth(width))
}

func statusAmber(shade int) s.Color { color, _ := theme.Palette("amber", shade); return color }

func statusAlertWords(language string) (string, string, string, string) {
	switch language {
	case "ar":
		return "تم الدفع بنجاح", "تمت معالجة دفعتك البالغة 29.99 دولارًا. تم إرسال إيصال إلى عنوان بريدك الإلكتروني.", "ميزة جديدة متاحة", "لقد أضفنا دعم الوضع الداكن. يمكنك تفعيله في إعدادات حسابك."
	case "he":
		return "התשלום בוצע בהצלחה", "התשלום שלך בסך 29.99 דולר עובד. קבלה נשלחה לכתובת האימייל שלך.", "תכונה חדשה זמינה", "הוספנו תמיכה במצב כהה. אתה יכול להפעיל אותו בהגדרות החשבון שלך."
	default:
		return "Payment successful", "Your payment of $29.99 has been processed. A receipt has been sent to your email address.", "New feature available", "We've added dark mode support. You can enable it in your account settings."
	}
}

func (p *statusCompositionPreviewState) button(label string, variant control.Variant, size control.Size, icon *ui.SVG, link bool) ui.Element {
	props := control.ButtonProps{Variant: variant, Size: size, Icon: icon, Label: tr(label)}
	var e ui.Element
	if link {
		e = control.StyleButton(ui.Link(tr(label), ""), "", props)
	} else {
		e = control.Button(tr(label), props)
	}
	e.OnClick(func() {
		p.emptyAction.Set("Local action: " + label)
	})
	return e
}

func (p *statusCompositionPreviewState) learnMore(label string) {
	c := ui.Current()
	var rotation float32
	if p.emptyPicker.recipe.Peek() == "rtl" && c.Direction() == ui.RightToLeft {
		rotation = 270
	}
	previewMutedLink(tr(label), "", outlined.ArrowOutward(), rotation).OnClick(func() {
		p.emptyAction.Set("Local action: " + label)
	})
}

func previewMutedLink(label, url string, icon *ui.SVG, rotation float32) ui.Element {
	t := ui.Untrack(theme.TokensOf)
	// Native Link is text-only. An actual Link overlays inert visual content,
	// matching the kit's existing compound Badge/Bubble link contract.
	face := control.StyleButton(ui.Row(), "", control.ButtonProps{Variant: control.Link, Size: control.Small}).Style(s.TextColor(t.MutedForeground))
	var target ui.Element
	hovered := ui.NewSignal(false)
	face.Children(func() {
		target = ui.Link("", url).Key("learn-target").OnHover(hovered.Set).Label(label).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Cursor(s.CursorPointer)).FocusRing(false)
		ui.Row().Key("learn-visual").Style(s.Gap(6), s.Align(s.Center)).IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).Children(func() {
			text := ui.Text(label).Style(s.SingleLine(true))
			text.Style(s.When(hovered, s.Underline(true), s.UnderlineOffset(4)))
			material.Icon(icon, material.Props{Size: 16}).Style(s.Of(s.Rotate(rotation)))
		})
	})
	face.Style(s.When(target.FocusVisible, s.BorderWidth(1), s.BorderColor(t.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: t.Ring.Alpha(.5)})))
	return target
}

func (p *statusCompositionPreviewState) empty() {
	recipe := p.emptyPicker.recipe.Peek()
	t := ui.Untrack(theme.TokensOf)
	props := display.EmptyProps{Label: tr("Source empty")}
	slots := display.EmptySlots{}
	outsideMore, lowerCase, learnLabel := false, false, "Learn More"
	projectDescription := "You haven't created any projects yet. Get started by creating your first project."
	switch recipe {
	case "projects", "rtl", "create-projects", "card-projects":
		props.Title, props.Description = "No Projects Yet", projectDescription
		create, importProject := "Create Project", "Import Project"
		if recipe == "create-projects" || recipe == "card-projects" {
			props.Title, create, importProject, learnLabel, lowerCase = "No projects yet", "Create project", "Import project", "Learn more", true
		}
		if recipe != "create-projects" {
			props.Icon, props.MediaVariant = outlined.FolderCode(), display.EmptyMediaIcon
			if recipe == "card-projects" {
				props.Icon = outlined.Folder()
			}
		}
		if recipe == "rtl" {
			props.Title, props.Description, create, importProject, learnLabel = statusEmptyWords(p.emptyPicker.language.Peek())
		}
		outsideMore = recipe == "projects" || recipe == "rtl"
		slots.Content = func() {
			ui.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.Center)).Children(func() {
				p.button(create, control.Default, control.DefaultSize, nil, lowerCase)
				p.button(importProject, control.Outline, control.DefaultSize, nil, false)
			})
			if !outsideMore {
				p.learnMore(learnLabel)
			}
		}
	case "avatar":
		props.Title, props.Description = "User Offline", "This user is currently offline. You can leave a message to notify them or try again later."
		slots.Media = func() {
			display.Avatar(display.AvatarProps{Image: statusGrayAvatars[0], Fallback: "LR", Label: "@shadcn", Size: 48})
		}
		slots.Content = func() { p.button("Leave Message", control.Default, control.Small, nil, false) }
	case "team":
		props.Title, props.Description = "No Team Members", "Invite your team to collaborate on this project."
		slots.Media = func() {
			display.AvatarGroup(display.AvatarGroupProps{Label: tr("Team invitation avatars"), Items: []display.AvatarProps{
				{Key: "shadcn", Image: statusGrayAvatars[0], Fallback: "CN", Label: "@shadcn", Size: 48},
				{Key: "maxleiter", Image: statusGrayAvatars[1], Fallback: "LR", Label: "@maxleiter", Size: 48},
				{Key: "evilrabbit", Image: statusGrayAvatars[2], Fallback: "ER", Label: "@evilrabbit", Size: 48},
			}})
		}
		slots.Content = func() {
			p.button("Invite Members", control.Default, control.Small, outlined.Add(), false)
		}
	case "notifications":
		props.Title, props.Description, props.Icon, props.MediaVariant = "No Notifications", "You're all caught up. New notifications will appear here.", outlined.Notifications(), display.EmptyMediaIcon
		slots.Description = func() { display.EmptyDescription(tr(props.Description)).Style(s.MaxWidth(320)) }
		slots.Content = func() {
			p.button("Refresh", control.Outline, control.DefaultSize, outlined.Refresh(), false).OnClick(func() {
				p.refreshes++
				p.emptyAction.Set(fmt.Sprintf("Local notification refresh: %d", p.refreshes))
			})
		}
	case "cloud":
		props.Title, props.Description, props.Icon, props.MediaVariant, props.Bordered = "Cloud Storage Empty", "Upload files to your cloud storage to access them anywhere.", outlined.Cloud(), display.EmptyMediaIcon, true
		slots.Content = func() { p.button("Upload Files", control.Outline, control.Small, nil, false) }
	case "search", "border-search", "muted-search":
		props.Title, props.Description = "404 - Not Found", "The page you're looking for doesn't exist. Try searching for what you need below."
		slots.Content = func() {
			child := ui.Current()
			icon := outlined.ProgressActivity()
			if recipe == "search" {
				icon = outlined.Search()
			}
			q := p.query(recipe)
			group := control.InputGroup(control.InputGroupProps{Label: tr("Search missing pages"), InlineStart: func() { material.Icon(icon, material.Props{Size: 16}) }, InlineEnd: func() { display.Kbd("/") }}, func() ui.Element {
				return control.Input(q, control.InputProps{Label: tr("Search missing pages"), Placeholder: tr("Try searching for pages..."), OnSubmit: func(value string) { p.emptyAction.Set("Local page search: " + value) }})
			}).Label(tr("Search"))
			group.Style(s.Width(func() s.Length {
				if recipe != "search" || child.Size().Get().Width >= 640 {
					return s.Percent(75)
				}
				return s.Fill
			}))
			ui.RichText(func() {
				ui.Text(tr("Need help? "))
				ui.Link(tr("Contact support"), "").Style(s.Underline(true), s.UnderlineOffset(4), s.TextColor(t.MutedForeground)).OnClick(func() {
					p.emptyAction.Set("Local help action: Contact support")
				})
			}).Style(s.Width(s.Fill), s.TextAlign(s.Center), s.TextColor(t.MutedForeground))
		}
	case "no-results":
		props.Title, props.Description, props.Muted = "No results found", "No results found for your search. Try adjusting your search terms.", true
		slots.Content = func() {
			p.button("Try again", control.Default, control.DefaultSize, nil, false)
			p.learnMore("Learn more")
		}
	case "posts":
		props.Title, props.Icon, props.MediaVariant = "Nothing to see here", outlined.Folder(), display.EmptyMediaIcon
		slots.Description = func() {
			ui.RichText(func() {
				ui.Text(tr("No posts have been created yet. Get started by "))
				ui.Link(tr("creating your first post"), "").Style(s.TextColor(t.MutedForeground), s.Underline(true), s.UnderlineOffset(4)).OnClick(func() {
					p.emptyAction.Set("Local action: creating your first post")
				})
				ui.Text(".")
			}).Style(s.Width(s.Fill), s.TextAlign(s.Center), s.TextColor(t.MutedForeground))
		}
		slots.Content = func() {
			p.button("New Post", control.Outline, control.DefaultSize, outlined.Add(), false)
		}
	}
	root := display.EmptyWith(props, slots)
	switch recipe {
	case "notifications":
		root.Style(s.Background(t.Muted.Alpha(.3)))
	case "border-search", "posts":
		root.Style(s.BorderWidth(1), s.BorderColor(t.Border), s.BorderStyle(s.Solid))
	case "muted-search":
		root.Style(s.Background(t.Muted.Alpha(.5)))
	}
	if outsideMore {
		root.Children(func() { p.learnMore(learnLabel) })
	}
}

func statusEmptyWords(language string) (string, string, string, string, string) {
	switch language {
	case "ar":
		return "لا توجد مشاريع بعد", "لم تقم بإنشاء أي مشاريع بعد. ابدأ بإنشاء مشروعك الأول.", "إنشاء مشروع", "استيراد مشروع", "تعرف على المزيد"
	case "he":
		return "אין פרויקטים עדיין", "עדיין לא יצרת פרויקטים. התחל על ידי יצירת הפרויקט הראשון שלך.", "צור פרויקט", "ייבא פרויקט", "למד עוד"
	default:
		return "No Projects Yet", "You haven't created any projects yet. Get started by creating your first project.", "Create Project", "Import Project", "Learn More"
	}
}

// Reuse the exact source-profile bytes already embedded for Card examples.
// Each bitmap is transformed once by the same application-owned pixel filter.
var statusGrayAvatars = []*ui.Bitmap{
	cardFilteredImage(cardDecodeImage(cardShadcnBytes), 1, nil),
	cardFilteredImage(cardDecodeImage(cardMaxleiterBytes), 1, nil),
	cardFilteredImage(cardDecodeImage(cardEvilrabbitBytes), 1, nil),
}
