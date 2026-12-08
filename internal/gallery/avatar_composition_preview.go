package gallery

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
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
	menuMount       uint64
	accountAction   *ui.Signal[string]
	inviteRequested *ui.Signal[bool]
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

func (p *avatarCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.sourceRecipePicker.view(h, native, "source-avatar", "Avatar compositions", "Avatar configuration", "Avatar language", avatarCompositionRecipes, func() {
		if p.recipe.Peek() == "dropdown" {
			p.dropdown(h)
		} else {
			p.draw()
		}
	})
}

func (p *avatarCompositionPreviewState) draw() {
	c := ui.Current()
	shadcn := display.AvatarProps{Image: cardMeetingImages[0], Label: "@shadcn", Fallback: "CN"}
	pranathi := display.AvatarProps{Image: avatarPranathi, Label: "@pranathip", Fallback: "PP"}
	green := avatarOnlineBadge()
	grayShadcn := shadcn
	grayShadcn.Image = statusGrayAvatars[0]
	switch signalField(&p.recipe).Peek() {
	case "demo", "rtl":
		gap := func() float32 {
			if c.Size().Get().Width >= 768 {
				return 48
			}
			return 24
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(gap), s.Align(s.Center)).Children(func() {
			display.Avatar(grayShadcn)
			display.Avatar(display.AvatarProps{Image: cardMeetingImages[2], Label: "@evilrabbit", Fallback: "ER", Badge: &green})
			language := ""
			if signalField(&p.recipe).Peek() == "rtl" {
				language = signalField(&p.language).Peek()
			}
			avatarSourceGroup(display.AvatarDefault, true, 3, false, language)
		})
	case "usage":
		display.Avatar(shadcn)
	case "basic":
		display.Avatar(grayShadcn)
	case "badge":
		shadcn.Badge = &green
		display.Avatar(shadcn)
	case "badge-icon":
		pranathi.Image = avatarPranathiGray
		pranathi.Badge = &display.AvatarBadgeProps{Label: tr("New member"), Icon: outlined.Add()}
		display.Avatar(pranathi)
	case "group", "group-count", "group-icon":
		more := 0
		if signalField(&p.recipe).Peek() == "group-count" {
			more = 3
		}
		avatarSourceGroup(display.AvatarDefault, true, more, signalField(&p.recipe).Peek() == "group-icon", "")
	case "size":
		avatarSourceSizeRow(grayShadcn)
	case "create-size", "create-badge", "create-badge-icon":
		photo := shadcn
		if signalField(&p.recipe).Peek() == "create-badge" {
			photo = display.AvatarProps{Image: avatarJorge, Label: "@jorgezreik", Fallback: "JZ", Badge: &display.AvatarBadgeProps{Label: tr("Online")}}
		} else if signalField(&p.recipe).Peek() == "create-badge-icon" {
			photo = pranathi
			photo.Badge = &display.AvatarBadgeProps{Label: tr("New member"), Icon: outlined.Add()}
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			avatarSourceSizeRow(photo)
			photo.Image, photo.Label = nil, trf("Initials %s", photo.Fallback)
			if signalField(&p.recipe).Peek() == "create-badge-icon" {
				photo.Badge = &display.AvatarBadgeProps{Label: tr("Verified"), Icon: avatarCheck}
			}
			avatarSourceSizeRow(photo)
		})
	case "create-group", "create-count", "create-icon":
		more, icon := 0, signalField(&p.recipe).Peek() == "create-icon"
		if signalField(&p.recipe).Peek() == "create-count" {
			more = 3
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, scale := range avatarSourceScales {
				avatarSourceGroup(scale, icon && scale == display.AvatarLarge, more, icon, "")
			}
		})
	case "create-empty":
		p.empty()
	}
}

func avatarOnlineBadge() display.AvatarBadgeProps {
	shade := 600
	if ui.Untrack(theme.TokensOf).Dark {
		shade = 800
	}
	color, _ := theme.Palette("green", shade)
	return display.AvatarBadgeProps{Label: tr("Online"), Color: &color}
}

func avatarSourceSizeRow(photo display.AvatarProps) {

	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
		for _, scale := range avatarSourceScales {
			photo.Scale = scale
			display.Avatar(photo).Key(scale)
		}
	})
}

func avatarSourceGroup(scale display.AvatarSize, gray bool, more int, icon bool, language string) {
	items := cardMeetingParticipants()
	if gray {
		for i := range items {
			items[i].Image = statusGrayAvatars[i]
		}
	}
	p := display.AvatarGroupProps{Label: tr("Avatar group"), Scale: scale, Items: items, Total: len(items) + more,
		CountLabel: func(n int) string { return trf("%d more people", n) },
	}
	if icon {
		p.Total = len(items) + 1
		p.CountIcon = outlined.Add()
		p.CountLabel = func(int) string { return tr("More people") }
	}
	if language == "ar" {
		p.Label = "مجموعة الصور الشخصية"
		p.CountLabel = func(int) string { return "٣ أشخاص آخرون" }
		p.CountContent = func(_ int) { ui.Text("+٣").AccessHidden(true) }
	} else if language == "he" {
		p.Label = "קבוצת תמונות פרופיל"
		p.CountLabel = func(n int) string { return fmt.Sprintf("עוד %d אנשים", n) }
	} else if language == "en" {
		p.Label = "Avatar group"
		p.CountLabel = func(n int) string { return fmt.Sprintf("%d more people", n) }
	}
	display.AvatarGroup(p)
}

func (p *avatarCompositionPreviewState) dropdown(h *desktop.Host) {
	label := tr("Open profile actions")
	items := []overlay.MenuItem{
		{Key: "profile", Label: tr("Profile")}, {Key: "billing", Label: tr("Billing")}, {Key: "settings", Label: tr("Settings")},
		{Separator: true}, {Key: "logout", Label: tr("Log out"), Destructive: true},
	}
	action := signalField(&p.accountAction)
	var menu controlCompoundMenu
	p.menuMount++
	key := fmt.Sprintf("%s-%d", sourceAvatarMenuKey, p.menuMount)
	err := menu.popup(h, p.native, key, desktop.MenuProps{
		OnChoose: func(chosen string) { action.Set(chosen); p.popupError = "" }, Label: label, Items: items, Width: 128, Placement: mygo.PlacementBottomEnd, Gap: 6,
	}, func(e ui.Element) {
		control.StyleButton(e, "", control.ButtonProps{Variant: control.Ghost, Size: control.Icon, Label: label}).Style(s.Radius(999)).Children(func() {
			display.Avatar(display.AvatarProps{Image: cardMeetingImages[0], Fallback: "CN", Decorative: true})
		})
	})
	if err != nil {
		p.popupError = err.Error()
	}
	locale := ui.Current().Locale()
	text := func() string {
		key := action.Get()
		if key != "" {
			for _, item := range items {
				if item.Key == key {
					return fmt.Sprintf(messages.Format(locale, "Selected account action: %s", nil), item.Label)
				}
			}
		}
		return ""
	}
	ui.Show(func() bool { return action.Get() != "" }, func() {
		ui.Text(text).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(text)
	})
}

func (p *avatarCompositionPreviewState) empty() {
	c := ui.Current()
	padding := func() float32 {
		if c.Size().Get().Width >= 640 {
			return 48
		}
		return 24
	}
	display.EmptyWith(display.EmptyProps{Label: tr("Team invitation"), Title: tr("No Team Members"),
		Description: tr("Invite your team to collaborate on this project."), Bordered: true, PaddingSource: padding}, display.EmptySlots{
		Media: func() { avatarSourceGroup(display.AvatarLarge, true, 0, true, "") },
		Content: func() {
			invited := signalField(&p.inviteRequested)
			control.Button(tr("Invite Members"), control.ButtonProps{Icon: outlined.Add()}).OnClick(func() { invited.Set(true) })
			ui.Show(invited.Get, func() {
				ui.Text(tr("Invitation requested in preview")).Style(s.FontSize(13)).Role(ui.RoleStatus)
			})
		},
	}).Style(s.BorderStyle(s.Solid))
}
