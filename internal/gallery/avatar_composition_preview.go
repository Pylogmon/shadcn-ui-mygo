package gallery

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

//go:embed avatar-assets/jorgezreik.jpg
var avatarJorgeBytes []byte

//go:embed avatar-assets/pranathip.png
var avatarPranathiBytes []byte

var avatarJorge = cardDecodeBitmap(avatarJorgeBytes)
var avatarPranathi = cardDecodeBitmap(avatarPranathiBytes)
var avatarPranathiGray = cardFilteredImage(cardDecodeImage(avatarPranathiBytes), 1, nil)
var avatarSourceScales = [...]display.AvatarSize{display.AvatarSmall, display.AvatarDefault, display.AvatarLarge}

const sourceAvatarMenuKey = "source-avatar-menu"

type avatarCompositionPreviewState struct {
	sourceRecipePicker
	menu            controlCompoundMenu
	accountAction   string
	inviteRequested bool
}

var avatarCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Avatar demo (docs)"},
	{Value: "usage", Label: "Avatar usage (docs)"},
	{Value: "basic", Label: "Basic Avatar (docs)"},
	{Value: "badge", Label: "Avatar with Badge (docs)"},
	{Value: "badge-icon", Label: "Avatar with Badge Icon (docs)"},
	{Value: "group", Label: "Avatar Group (docs)"},
	{Value: "group-count", Label: "Avatar Group with Count (docs)"},
	{Value: "group-icon", Label: "Avatar Group with Icon (docs)"},
	{Value: "size", Label: "Avatar Sizes (docs)"},
	{Value: "dropdown", Label: "Avatar Dropdown (docs)"},
	{Value: "rtl", Label: "Translated Avatar"},
	{Value: "create-size", Label: "Create: Avatar Sizes"},
	{Value: "create-badge", Label: "Create: Avatar Badge"},
	{Value: "create-badge-icon", Label: "Create: Avatar Badge with Icon"},
	{Value: "create-group", Label: "Create: Avatar Group"},
	{Value: "create-count", Label: "Create: Avatar Group with Count"},
	{Value: "create-icon", Label: "Create: Avatar Group with Icon"},
	{Value: "create-empty", Label: "Create: Avatar in Empty"},
}

func (p *avatarCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) {
	if p.native != native {
		p.menu = controlCompoundMenu{}
	}
	p.sourceRecipePicker.view(c, h, native, "source-avatar", "Avatar compositions", "Avatar configuration", "Avatar language", avatarCompositionRecipes, func(child *ui.Context) {
		if p.recipe == "dropdown" {
			p.dropdown(child, h)
			return
		}
		if p.menu.open {
			if h != nil {
				h.Close(sourceAvatarMenuKey)
			}
			p.menu = controlCompoundMenu{}
		}
		p.draw(child)
	}, sourceAvatarMenuKey)
}

func (p *avatarCompositionPreviewState) draw(c *ui.Context) {
	shadcn := display.AvatarProps{Image: cardMeetingImages[0], Label: "@shadcn", Fallback: "CN"}
	pranathi := display.AvatarProps{Image: avatarPranathi, Label: "@pranathip", Fallback: "PP"}
	green := avatarOnlineBadge(c)
	grayShadcn := shadcn
	grayShadcn.Image = statusGrayAvatars[0]
	switch p.recipe {
	case "demo", "rtl":
		gap := float32(24)
		if width, _ := c.Size(); width >= 768 {
			gap = 48
		}
		ui.Row(c).FillWidth().Wrap().Gap(gap).AlignItems(ui.Center).Children(func() {
			display.Avatar(c, grayShadcn)
			display.Avatar(c, display.AvatarProps{Image: cardMeetingImages[2], Label: "@evilrabbit", Fallback: "ER", Badge: &green})
			language := ""
			if p.recipe == "rtl" {
				language = p.language
			}
			avatarSourceGroup(c, display.AvatarDefault, true, 3, false, language)
		})
	case "usage":
		display.Avatar(c, shadcn)
	case "basic":
		display.Avatar(c, grayShadcn)
	case "badge":
		shadcn.Badge = &green
		display.Avatar(c, shadcn)
	case "badge-icon":
		pranathi.Image = avatarPranathiGray
		pranathi.Badge = &display.AvatarBadgeProps{Label: tr(c, "New member"), Icon: outlined.Add()}
		display.Avatar(c, pranathi)
	case "group", "group-count", "group-icon":
		more := 0
		if p.recipe == "group-count" {
			more = 3
		}
		avatarSourceGroup(c, display.AvatarDefault, true, more, p.recipe == "group-icon", "")
	case "size":
		avatarSourceSizeRow(c, grayShadcn)
	case "create-size", "create-badge", "create-badge-icon":
		photo := shadcn
		if p.recipe == "create-badge" {
			photo = display.AvatarProps{Image: avatarJorge, Label: "@jorgezreik", Fallback: "JZ", Badge: &display.AvatarBadgeProps{Label: tr(c, "Online")}}
		} else if p.recipe == "create-badge-icon" {
			photo = pranathi
			photo.Badge = &display.AvatarBadgeProps{Label: tr(c, "New member"), Icon: outlined.Add()}
		}
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			avatarSourceSizeRow(c, photo)
			photo.Image, photo.Label = nil, trf(c, "Initials %s", photo.Fallback)
			if p.recipe == "create-badge-icon" {
				photo.Badge = &display.AvatarBadgeProps{Label: tr(c, "Verified"), Icon: avatarCheck}
			}
			avatarSourceSizeRow(c, photo)
		})
	case "create-group", "create-count", "create-icon":
		more, icon := 0, p.recipe == "create-icon"
		if p.recipe == "create-count" {
			more = 3
		}
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			for _, scale := range avatarSourceScales {
				avatarSourceGroup(c.Key(scale), scale, icon && scale == display.AvatarLarge, more, icon, "")
			}
		})
	case "create-empty":
		p.empty(c)
	}
}

func avatarOnlineBadge(c *ui.Context) display.AvatarBadgeProps {
	shade := 600
	if theme.TokensOf(c).Dark {
		shade = 800
	}
	color, _ := theme.Palette("green", shade)
	return display.AvatarBadgeProps{Label: tr(c, "Online"), Color: &color}
}

func avatarSourceSizeRow(c *ui.Context, photo display.AvatarProps) {
	ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
		for _, scale := range avatarSourceScales {
			photo.Scale = scale
			display.Avatar(c.Key(scale), photo)
		}
	})
}

func avatarSourceGroup(c *ui.Context, scale display.AvatarSize, gray bool, more int, icon bool, language string) {
	items := cardMeetingParticipants()
	if gray {
		for i := range items {
			items[i].Image = statusGrayAvatars[i]
		}
	}
	p := display.AvatarGroupProps{Label: tr(c, "Avatar group"), Scale: scale, Items: items, Total: len(items) + more,
		CountLabel: func(n int) string { return trf(c, "%d more people", n) },
	}
	if icon {
		p.Total = len(items) + 1
		p.CountIcon = outlined.Add()
		p.CountLabel = func(int) string { return tr(c, "More people") }
	}
	if language == "ar" {
		p.Label = "مجموعة الصور الشخصية"
		p.CountLabel = func(int) string { return "٣ أشخاص آخرون" }
		p.CountContent = func(child *ui.Context, _ int) { ui.Text(child, "+٣").FontSize(14).AccessHidden(true) }
	} else if language == "he" {
		p.Label = "קבוצת תמונות פרופיל"
		p.CountLabel = func(n int) string { return fmt.Sprintf("עוד %d אנשים", n) }
	} else if language == "en" {
		p.Label = "Avatar group"
		p.CountLabel = func(n int) string { return fmt.Sprintf("%d more people", n) }
	}
	display.AvatarGroup(c, p)
}

func (p *avatarCompositionPreviewState) dropdown(c *ui.Context, h *desktop.Host) {
	label := tr(c, "Open profile actions")
	items := []overlay.MenuItem{
		{Key: "profile", Label: tr(c, "Profile")}, {Key: "billing", Label: tr(c, "Billing")}, {Key: "settings", Label: tr(c, "Settings")},
		{Separator: true}, {Key: "logout", Label: tr(c, "Log out"), Destructive: true},
	}
	chosen, err := p.menu.popup(c, h, p.native, sourceAvatarMenuKey, desktop.MenuProps{
		Label: label, Items: items, Width: 128, Placement: mygo.PlacementBottomEnd, Gap: 6,
	}, func(e ui.Element) {
		control.StyleButton(c, e, "", control.ButtonProps{Variant: control.Ghost, Size: control.Icon, Label: label}).Radius(999).Children(func() {
			display.Avatar(c, display.AvatarProps{Image: cardMeetingImages[0], Fallback: "CN", Decorative: true})
		})
	})
	if err != nil {
		p.popupError = err.Error()
	} else if chosen != "" {
		p.accountAction, p.popupError = chosen, ""
	}
	for _, item := range items {
		if p.accountAction != "" && item.Key == p.accountAction {
			ui.Text(c, trf(c, "Selected account action: %s", item.Label)).FontSize(13).Role(ui.RoleStatus)
			break
		}
	}
}

func (p *avatarCompositionPreviewState) empty(c *ui.Context) {
	padding := float32(24)
	if width, _ := c.Size(); width >= 640 {
		padding = 48
	}
	display.EmptyWith(c, display.EmptyProps{Label: tr(c, "Team invitation"), Title: tr(c, "No Team Members"),
		Description: tr(c, "Invite your team to collaborate on this project."), Bordered: true, Padding: &padding}, display.EmptySlots{
		Media: func(child *ui.Context) { avatarSourceGroup(child, display.AvatarLarge, true, 0, true, "") },
		Content: func(child *ui.Context) {
			if control.Button(child, tr(child, "Invite Members"), control.ButtonProps{Icon: outlined.Add()}).Clicked() {
				p.inviteRequested = true
			}
			if p.inviteRequested {
				ui.Text(child, tr(child, "Invitation requested in preview")).FontSize(13).Role(ui.RoleStatus)
			}
		},
	}).BorderStyle(ui.BorderSolid)
}
