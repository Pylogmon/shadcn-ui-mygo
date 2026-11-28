package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type alertDialogCompositionPreviewState struct {
	sourceRecipePicker
	action, actionRecipe string
}

type alertDialogSourceMount struct {
	open       [2]bool
	triggers   [2]ui.Handle
	parentOpen bool
	parent     ui.Handle
}

type alertDialogSourceExample struct {
	trigger, title, description, cancel, action string
	small, destructive, ghostCancel             bool
	media                                       *ui.SVG
}

var alertDialogCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Alert Dialog demo (docs)"},
	{Value: "usage", Label: "Alert Dialog usage (docs)"},
	{Value: "basic", Label: "Basic Alert Dialog (docs)"},
	{Value: "small", Label: "Small Alert Dialog (docs)"},
	{Value: "media", Label: "Alert Dialog with Media (docs)"},
	{Value: "small-media", Label: "Small Alert Dialog with Media (docs)"},
	{Value: "destructive", Label: "Destructive Alert Dialog (docs)"},
	{Value: "rtl", Label: "Translated Alert Dialog"},
	{Value: "create-basic", Label: "Create: Basic Alert Dialog"},
	{Value: "create-small", Label: "Create: Small Alert Dialog"},
	{Value: "create-media", Label: "Create: Alert Dialog with Media"},
	{Value: "create-small-media", Label: "Create: Small Alert Dialog with Media"},
	{Value: "create-destructive", Label: "Create: Destructive Alert Dialog"},
	{Value: "create-nested", Label: "Create: Alert Dialog in Dialog"},
}

const (
	alertSourceDeleteAccount = "This action cannot be undone. This will permanently delete your account from our servers."
	alertSourceDeleteData    = "This action cannot be undone. This will permanently delete your account and remove your data from our servers."
	alertSourceAccessory     = "Do you want to allow the USB accessory to connect to this device?"
	alertSourceChatPrefix    = "This will permanently delete this chat conversation. View "
	alertSourceChatSuffix    = " delete any memories saved during this chat."
)

func alertSourceConfirm(trigger, description string) alertDialogSourceExample {
	return alertDialogSourceExample{trigger: trigger, title: "Are you absolutely sure?", description: description, cancel: "Cancel", action: "Continue"}
}

func alertSourceSmall(trigger string) alertDialogSourceExample {
	return alertDialogSourceExample{trigger: trigger, title: "Allow accessory to connect?", description: alertSourceAccessory,
		cancel: "Don't allow", action: "Allow", small: true}
}

func alertSourcePair(language string) [2]alertDialogSourceExample {
	switch language {
	case "ar":
		return [2]alertDialogSourceExample{
			{trigger: "إظهار الحوار", title: "هل أنت متأكد تمامًا؟", description: "لا يمكن التراجع عن هذا الإجراء. سيؤدي هذا إلى حذف حسابك نهائيًا من خوادمنا.", cancel: "إلغاء", action: "متابعة"},
			{trigger: "إظهار الحوار (صغير)", title: "السماح للملحق بالاتصال؟", description: "هل تريد السماح لملحق USB بالاتصال بهذا الجهاز؟", cancel: "عدم السماح", action: "السماح", small: true, media: outlined.Bluetooth()},
		}
	case "he":
		return [2]alertDialogSourceExample{
			{trigger: "הצג דיאלוג", title: "האם אתה בטוח לחלוטין?", description: "פעולה זו לא ניתנת לביטול. זה ימחק לצמיתות את החשבון שלך מהשרתים שלנו.", cancel: "ביטול", action: "המשך"},
			{trigger: "הצג דיאלוג (קטן)", title: "לאפשר להתקן להתחבר?", description: "האם אתה רוצה לאפשר להתקן USB להתחבר למכשיר זה?", cancel: "אל תאפשר", action: "אפשר", small: true, media: outlined.Bluetooth()},
		}
	default:
		small := alertSourceSmall("Show Dialog (sm)")
		small.media = outlined.Bluetooth()
		return [2]alertDialogSourceExample{alertSourceConfirm("Show Dialog", alertSourceDeleteAccount), small}
	}
}

func (p *alertDialogCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(c, host, native, "source-alert-dialog", "Alert Dialog compositions", "Alert Dialog configuration",
		"Alert Dialog language", alertDialogCompositionRecipes, p.draw)
}

func (p *alertDialogCompositionPreviewState) draw(c *ui.Context) {
	root := ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12)
	mount := ui.Local(root, "alert-source-state", func() alertDialogSourceMount { return alertDialogSourceMount{} })
	root.Children(func() {
		switch p.recipe {
		case "rtl":
			ui.Row(c).Wrap().Gap(16).Justify(ui.Center).Children(func() {
				for i, sample := range alertSourcePair(p.language) {
					p.example(c.Key(i), sample, &mount.open[i], &mount.triggers[i], control.Outline)
				}
			})
		case "create-nested":
			p.nested(c, mount)
		default:
			p.example(c, p.sample(), &mount.open[0], &mount.triggers[0], control.Outline)
		}
		if p.action != "" && p.actionRecipe == p.recipe {
			ui.Text(c, trf(c, "Local alert action: %s", p.action)).Role(ui.RoleStatus).FontSize(13)
		}
	})
}

func (p *alertDialogCompositionPreviewState) sample() alertDialogSourceExample {
	switch p.recipe {
	case "basic":
		return alertSourceConfirm("Show Dialog", alertSourceDeleteData)
	case "small":
		return alertSourceSmall("Show Dialog")
	case "media":
		return alertDialogSourceExample{trigger: "Share Project", title: "Share this project?",
			description: "Anyone with the link will be able to view and edit this project.", cancel: "Cancel", action: "Share", media: outlined.AddCircle()}
	case "small-media", "create-small-media":
		trigger := "Show Dialog"
		if p.recipe == "create-small-media" {
			trigger = "Small (Media)"
		}
		sample := alertSourceSmall(trigger)
		sample.media = outlined.Bluetooth()
		return sample
	case "destructive", "create-destructive":
		return alertDialogSourceExample{trigger: "Delete Chat", title: "Delete chat?", description: alertSourceChatPrefix + "Settings" + alertSourceChatSuffix,
			cancel: "Cancel", action: "Delete", small: true, destructive: true, ghostCancel: p.recipe == "create-destructive", media: outlined.Delete()}
	case "create-basic":
		return alertSourceConfirm("Default", alertSourceDeleteData)
	case "create-small":
		return alertSourceSmall("Small")
	case "create-media":
		sample := alertSourceConfirm("Default (Media)", "This will permanently delete your account and remove your data from our servers.")
		sample.media = outlined.Bluetooth()
		return sample
	default:
		return alertSourceConfirm("Show Dialog", alertSourceDeleteAccount)
	}
}

func (p *alertDialogCompositionPreviewState) example(c *ui.Context, sample alertDialogSourceExample, open *bool, trigger *ui.Handle, variant control.Variant) {
	tokens := theme.TokensOf(c)
	button := control.ButtonProps{Variant: variant}
	if sample.destructive {
		button.Variant, button.Color = control.Soft, &tokens.Destructive
	}
	if control.Button(c, sample.trigger, button).Bind(trigger).Clicked() {
		*open = true
	}
	props := overlay.AlertDialogProps{
		Title: sample.title, Description: sample.description, CancelLabel: sample.cancel, ActionLabel: sample.action,
		Small: sample.small, ReturnFocus: trigger,
	}
	if sample.media != nil {
		props.Media = func() {
			icon := material.Icon(c, sample.media, material.Props{Size: 32})
			if sample.destructive {
				icon.TextColor(tokens.Destructive)
			}
		}
	}
	if sample.destructive {
		props.DescriptionContent = func(child *ui.Context) { p.chatDescription(child) }
		props.StyleMedia = func(e ui.Element) { e.Background(alertSourceDestructiveFill(tokens)) }
		props.StyleAction = func(e ui.Element) {
			bg := alertSourceDestructiveFill(tokens)
			if e.Hovered() {
				bg = tokens.Destructive.Alpha(.25)
			}
			e.Background(bg).TextColor(theme.EnsureContrast(tokens.Destructive, theme.Composite(bg, tokens.Popover), 4.5))
		}
	}
	if sample.ghostCancel {
		props.StyleCancel = func(e ui.Element) {
			e.Border(0, ui.Transparent)
			if !e.Hovered() {
				e.Background(ui.Transparent)
			}
		}
	}
	if overlay.AlertDialog(c, open, props) {
		p.action, p.actionRecipe = sample.action, p.recipe
	}
}

func alertSourceDestructiveFill(t *theme.Tokens) ui.Color {
	alpha := float32(.1)
	if t.Dark {
		alpha = .2
	}
	return t.Destructive.Alpha(alpha)
}

func (p *alertDialogCompositionPreviewState) chatDescription(c *ui.Context) {
	t := theme.TokensOf(c)
	ui.RichText(c).FillWidth().MinWidth(0).TextAlign(ui.Center).LineHeight(1.5).Children(func() {
		ui.Text(c, alertSourceChatPrefix)
		link := ui.Link(c, "Settings", "").Underline().UnderlineOffset(3)
		if link.Hovered() || link.FocusVisible() {
			link.TextColor(t.PopoverForeground)
		} else {
			link.TextColor(t.MutedForeground)
		}
		if link.Clicked() {
			p.action, p.actionRecipe = "Settings", p.recipe
		}
		ui.Text(c, alertSourceChatSuffix)
	})
}

func (p *alertDialogCompositionPreviewState) nested(c *ui.Context, mount *alertDialogSourceMount) {
	if control.Button(c, "Open Dialog", control.ButtonProps{Variant: control.Outline}).Bind(&mount.parent).Clicked() {
		mount.parentOpen = true
	}
	overlay.Dialog(c, &mount.parentOpen, overlay.DialogProps{
		Title: "Alert Dialog Example", Description: "Click the button below to open an alert dialog.", ReturnFocus: &mount.parent,
		Footer: func() {
			sample := alertSourceConfirm("Open Alert Dialog", alertSourceDeleteData)
			sample.small = true
			p.example(c, sample, &mount.open[0], &mount.triggers[0], control.Default)
		},
	}, nil)
}
