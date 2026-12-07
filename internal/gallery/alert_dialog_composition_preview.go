package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type alertDialogCompositionPreviewState struct {
	sourceRecipePicker
	action *ui.Signal[alertSourceAction]
}

type alertSourceAction struct{ name, recipe string }

type alertDialogSourceMount struct {
	open       [2]*ui.Signal[bool]
	triggers   [2]ui.Element
	parentOpen *ui.Signal[bool]
	parent     ui.Element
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

func (p *alertDialogCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.sourceRecipePicker.view(host, native, "source-alert-dialog", "Alert Dialog compositions", "Alert Dialog configuration",
		"Alert Dialog language", alertDialogCompositionRecipes, p.draw)
}

func (p *alertDialogCompositionPreviewState) draw() {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12))
	mount := new(alertDialogSourceMount{})
	root.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch signalField(&p.recipe).Get() {
		case "rtl":
			ui.Row().Style(s.Wrap(true), s.Gap(16), s.Justify(s.Center)).Children(func() {
				for i, sample := range alertSourcePair(signalField(&p.language).Get()) {
					p.example(sample, signalField(&mount.open[i]), &mount.triggers[i], control.Outline)
				}
			})
		case "create-nested":
			p.nested(mount)
		default:
			p.example(p.sample(), signalField(&mount.open[0]), &mount.triggers[0], control.Outline)
		}
		action := signalField(&p.action)
		recipe := p.recipe.Get()
		status := func() string {
			entry := action.Get()
			if entry.recipe != recipe {
				return ""
			}
			return trf("Local alert action: %s", entry.name)
		}
		ui.Show(func() bool { return status() != "" }, func() {
			ui.Text(status).Label(status).Role(ui.RoleStatus).Style(s.FontSize(13))
		})
	})
}

func (p *alertDialogCompositionPreviewState) sample() alertDialogSourceExample {
	switch signalField(&p.recipe).Get() {
	case "basic":
		return alertSourceConfirm("Show Dialog", alertSourceDeleteData)
	case "small":
		return alertSourceSmall("Show Dialog")
	case "media":
		return alertDialogSourceExample{trigger: "Share Project", title: "Share this project?",
			description: "Anyone with the link will be able to view and edit this project.", cancel: "Cancel", action: "Share", media: outlined.AddCircle()}
	case "small-media", "create-small-media":
		trigger := "Show Dialog"
		if signalField(&p.recipe).Get() == "create-small-media" {
			trigger = "Small (Media)"
		}
		sample := alertSourceSmall(trigger)
		sample.media = outlined.Bluetooth()
		return sample
	case "destructive", "create-destructive":
		return alertDialogSourceExample{trigger: "Delete Chat", title: "Delete chat?", description: alertSourceChatPrefix + "Settings" + alertSourceChatSuffix,
			cancel: "Cancel", action: "Delete", small: true, destructive: true, ghostCancel: signalField(&p.recipe).Get() == "create-destructive", media: outlined.Delete()}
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

func (p *alertDialogCompositionPreviewState) example(sample alertDialogSourceExample, open *ui.Signal[bool], trigger *ui.Element, variant control.Variant) {
	tokens := theme.TokensOf()
	button := control.ButtonProps{Variant: variant}
	if sample.destructive {
		button.Variant, button.Color = control.Soft, &tokens.Destructive
	}
	control.Button(sample.trigger, button).Ref(trigger).OnClick(func() {
		open.Set(true)
	})
	props := overlay.AlertDialogProps{
		Title: sample.title, Description: sample.description, CancelLabel: sample.cancel, ActionLabel: sample.action,
		Small: sample.small, ReturnFocus: trigger,
	}
	if sample.media != nil {
		props.Media = func() {
			icon := ui.Icon(sample.media).Style(s.NoShrink(true)).IgnoreInput(true).AccessHidden(true)
			if sample.destructive {
				icon.Style(s.TextColor(tokens.Destructive))
			}
		}
	}
	if sample.destructive {
		props.DescriptionContent = func() { p.chatDescription() }
		props.StyleMedia = func(e ui.Element) {
			e.Style(s.Background(alertSourceDestructiveFill(tokens)))
		}
		props.StyleAction = func(e ui.Element) {
			bg := alertSourceDestructiveFill(tokens)
			hover := tokens.Destructive.Alpha(.25)
			ink := func(fill s.Color) s.Attr {
				return s.TextColor(theme.EnsureContrast(tokens.Destructive, theme.Composite(fill, tokens.Popover), 4.5))
			}
			e.Style(s.Background(bg), ink(bg), s.Hover(s.Background(hover), ink(hover)))
		}
	}
	if sample.ghostCancel {
		props.StyleCancel = func(e ui.Element) {
			e.Style(s.BorderWidth(0), s.BorderColor(s.Transparent))
			e.Style(s.Background(s.Transparent), s.Hover(s.Background(tokens.Muted)))
		}
	}
	props.OnAction = func() {
		signalField(&p.action).Set(alertSourceAction{sample.action, p.recipe.Peek()})
	}
	overlay.AlertDialog(open, props)
}

func alertSourceDestructiveFill(t *theme.Tokens) s.Color {
	alpha := float32(.1)
	if t.Dark {
		alpha = .2
	}
	return t.Destructive.Alpha(alpha)
}

func (p *alertDialogCompositionPreviewState) chatDescription() {
	t := theme.TokensOf()
	ui.RichText(func() {
		ui.Text(alertSourceChatPrefix)
		link := ui.Link("Settings", "").Style(s.Underline(true), s.UnderlineOffset(3))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		link.Style(s.TextColor(t.MutedForeground), s.Hover(s.TextColor(t.PopoverForeground)), s.FocusVisible(s.TextColor(t.PopoverForeground)))
		link.OnClick(func() {
			signalField(&p.action).Set(alertSourceAction{"Settings", p.recipe.Peek()})
		})
		ui.Text(alertSourceChatSuffix)
	}).Style(s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.LineHeight(1.5))
}

func (p *alertDialogCompositionPreviewState) nested(mount *alertDialogSourceMount) {
	control.Button("Open Dialog", control.ButtonProps{Variant: control.Outline}).Ref(&mount.parent).OnClick(func() {
		signalField(&mount.parentOpen).Set(true)
	})
	overlay.Dialog(signalField(&mount.parentOpen), overlay.DialogProps{
		Title: "Alert Dialog Example", Description: "Click the button below to open an alert dialog.", ReturnFocus: &mount.parent,
		Footer: func() {
			sample := alertSourceConfirm("Open Alert Dialog", alertSourceDeleteData)
			sample.small = true
			p.example(sample, signalField(&mount.open[0]), &mount.triggers[0], control.Default)
		},
	}, nil)
}
