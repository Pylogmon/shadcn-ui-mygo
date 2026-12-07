package gallery

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Persistent state is application data and the public menu model only. Every
// rich item/menu slot receives its current window Context.
type itemCompositionPreviewState struct {
	sourceRecipePicker
	menuOpen       *ui.Signal[bool]
	action         *ui.Signal[string]
	selectedPerson string
	menu           desktop.MenuState
}

var itemCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Basic and verified items"}, {Value: "variant", Label: "Three item variants"},
	{Value: "size", Label: "Three item sizes"}, {Value: "icon", Label: "Security icon"},
	{Value: "avatar", Label: "User and team avatars"}, {Value: "image", Label: "Music with cover images"},
	{Value: "group", Label: "People group"}, {Value: "header", Label: "Model image headers"},
	{Value: "link", Label: "Native item links"}, {Value: "dropdown", Label: "People dropdown"}, {Value: "rtl", Label: "Translated RTL items"},
	{Value: "create-default", Label: "Create: Default"}, {Value: "create-outline", Label: "Create: Outline"}, {Value: "create-muted", Label: "Create: Muted"},
	{Value: "create-default-small", Label: "Create: Default small"}, {Value: "create-outline-small", Label: "Create: Outline small"}, {Value: "create-muted-small", Label: "Create: Muted small"},
	{Value: "create-default-xs", Label: "Create: Default extra small"}, {Value: "create-outline-xs", Label: "Create: Outline extra small"}, {Value: "create-muted-xs", Label: "Create: Muted extra small"},
	{Value: "create-default-links", Label: "Create: Default links"}, {Value: "create-outline-links", Label: "Create: Outline links"}, {Value: "create-muted-links", Label: "Create: Muted links"},
	{Value: "create-default-group", Label: "Create: Default group"}, {Value: "create-outline-group", Label: "Create: Outline group"}, {Value: "create-muted-group", Label: "Create: Muted group"},
	{Value: "create-separator", Label: "Create: Separators"}, {Value: "create-header", Label: "Create: Headers"}, {Value: "create-footer", Label: "Create: Footers"}, {Value: "create-both", Label: "Create: Headers and footers"},
	{Value: "create-default-image", Label: "Create: Default images"}, {Value: "create-outline-image", Label: "Create: Outline images"}, {Value: "create-outline-image-small", Label: "Create: Outline images small"}, {Value: "create-outline-image-xs", Label: "Create: Outline images extra small"}, {Value: "create-muted-image", Label: "Create: Muted images"},
}

func (p *itemCompositionPreviewState) view(h *desktop.Host, native bool) {
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Item compositions")}, display.CardSlots{
		Title: tr("Item compositions"), Description: tr("Independent actions, real links, images and source collections."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-item", "Item configuration", "Item language", itemCompositionRecipes, func() { p.draw(h) })
			recipeStatus(signalField(&p.action).Get, ui.RoleStatus, style.FontSize(13))
		},
	})
}

func itemRecipeShape(recipe string) (display.ItemVariant, display.ItemSize) {
	v, s := display.ItemDefault, display.ItemDefaultSize
	if strings.Contains(recipe, "outline") {
		v = display.ItemOutline
	} else if strings.Contains(recipe, "muted") {
		v = display.ItemMuted
	}
	if strings.HasSuffix(recipe, "-small") {
		s = display.ItemSmall
	} else if strings.HasSuffix(recipe, "-xs") {
		s = display.ItemExtraSmall
	}
	return v, s
}

func (p *itemCompositionPreviewState) actionButton(text, label, result string, variant control.Variant, size control.Size, icon *ui.SVG) ui.Element {
	e := control.Button(tr(text), control.ButtonProps{Label: tr(label), Variant: variant, Size: size, Icon: icon})
	e.OnClick(func() {
		p.action.Set("Local item action: " + result)
	})
	return e
}
func (p *itemCompositionPreviewState) primary(label string) *display.ItemPrimary {
	return &display.ItemPrimary{Kind: display.ItemPrimaryLink, Label: label, OnActivate: func() { p.action.Set("Local item link: " + label) }}
}
func itemInbox() *display.ItemMediaProps {
	return &display.ItemMediaProps{Variant: display.ItemMediaIcon, Icon: outlined.Inbox(), Decorative: true}
}
func itemLinkContent(title, description string, icon *ui.SVG) func() {
	return func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center)).Children(func() {
			display.ItemContent(func() {
				display.ItemTitle(tr(title))
				if description != "" {
					display.ItemDescription(tr(description))
				}
			}).Style(style.Basis(0))
			material.Icon(icon, material.Props{Size: 16}).Style(style.NoShrink(true))
		})
	}
}

func (p *itemCompositionPreviewState) group(label string, items []display.ItemProps, gap float32) ui.Element {
	return display.ItemGroup(display.ItemGroupProps{Label: tr(label), Items: items, Gap: &gap}).Style(style.MaxWidth(448))
}

func (p *itemCompositionPreviewState) draw(h *desktop.Host) {
	switch signalField(&p.recipe).Peek() {
	case "demo", "rtl":
		p.demo()
	case "variant":
		items := []display.ItemProps{}
		for i, row := range [][2]string{{"Default Variant", "Transparent background with no border."}, {"Outline Variant", "Outlined style with a visible border."}, {"Muted Variant", "Muted background for secondary content."}} {
			items = append(items, display.ItemProps{Key: row[0], Title: tr(row[0]), Description: tr(row[1]), Variant: display.ItemVariant(i), Media: itemInbox()})
		}
		p.group("Item variants", items, 24)
	case "size":
		items := []display.ItemProps{}
		for i, row := range [][2]string{{"Default Size", "The standard size for most use cases."}, {"Small Size", "A compact size for dense layouts."}, {"Extra Small Size", "The most compact size available."}} {
			items = append(items, display.ItemProps{Key: row[0], Title: tr(row[0]), Description: tr(row[1]), Variant: display.ItemOutline, Size: display.ItemSize(i), Media: itemInbox()})
		}
		p.group("Item sizes", items, 24)
	case "icon":
		p.group("Security item", []display.ItemProps{{Key: "security", Title: tr("Security Alert"), Description: tr("New login detected from unknown device."), Variant: display.ItemOutline, Media: &display.ItemMediaProps{Variant: display.ItemMediaIcon, Icon: outlined.Shield(), Decorative: true}, Actions: func() {
			p.actionButton("Review", "Review security alert", "Security Alert", control.Outline, control.Small, nil)
		}}}, 24).Style(style.MaxWidth(512))
	case "avatar":
		p.avatars()
	case "group":
		p.people()
	case "image":
		p.music()
	case "header":
		p.models()
	case "dropdown":
		ui.DynamicOn(func() bool {
			if p.nativeSource != nil {
				return p.nativeSource()
			}
			return p.native
		}, func(native bool) { p.peopleMenu(h, native) })
	case "link":
		p.group("Item links", []display.ItemProps{
			{Key: "documentation", Title: tr("Visit our documentation"), Description: tr("Learn how to get started with our components."), Primary: p.primary("Visit our documentation"), Content: itemLinkContent("Visit our documentation", "Learn how to get started with our components.", outlined.ChevronRight())},
			{Key: "external", Title: tr("External resource"), Description: tr("Opens in a new tab with security attributes."), Variant: display.ItemOutline, Primary: p.primary("External resource"), Content: itemLinkContent("External resource", "Opens in a new tab with security attributes.", outlined.OpenInNew())},
		}, 16)
	default:
		p.create()
	}
}

func itemDemoWords(language string) (string, string, string, string) {
	switch language {
	case "ar":
		return "عنصر أساسي", "عنصر بسيط يحتوي على عنوان ووصف.", "إجراء", "تم التحقق من ملفك الشخصي."
	case "he":
		return "פריט בסיסי", "פריט פשוט עם כותרת ותיאור.", "פעולה", "הפרופיל שלך אומת."
	}
	return "Basic Item", "A simple item with title and description.", "Action", "Your profile has been verified."
}
func (p *itemCompositionPreviewState) demo() {
	language := "en"
	if signalField(&p.recipe).Peek() == "rtl" {
		language = signalField(&p.language).Get()
	}
	title, desc, action, verified := itemDemoWords(language)
	actionLabel := "Run basic item action"
	if signalField(&p.recipe).Peek() == "rtl" {
		actionLabel = action
	}
	p.group("Basic item examples", []display.ItemProps{
		{Key: "basic", Title: tr(title), Description: tr(desc), Variant: display.ItemOutline, Actions: func() {
			p.actionButton(action, actionLabel, title, control.Outline, control.Small, nil)
		}},
		{Key: "verified", Title: tr(verified), Size: display.ItemSmall, Variant: display.ItemOutline, Media: &display.ItemMediaProps{Icon: outlined.Verified(), IconSize: 20, Decorative: true}, Primary: p.primary(verified), Content: itemLinkContent(verified, "", outlined.ChevronRight())},
	}, 24)
}

var itemPeople = []struct{ name, email, fallback string }{{"shadcn", "shadcn@vercel.com", "CN"}, {"maxleiter", "maxleiter@vercel.com", "LR"}, {"evilrabbit", "evilrabbit@vercel.com", "ER"}}

func itemAvatar(index int, gray bool, size float32) *display.ItemMediaProps {
	return &display.ItemMediaProps{Content: func() {
		image := cardMeetingImages[index]
		if gray {
			image = itemGrayPeople[index]
		}
		display.Avatar(display.AvatarProps{Image: image, Fallback: itemPeople[index].fallback, Label: "@" + itemPeople[index].name, Size: size})
	}}
}
func (p *itemCompositionPreviewState) avatars() {
	p.group("Item avatars", []display.ItemProps{
		{Key: "evilrabbit", Title: "Evil Rabbit", Description: tr("Last seen 5 months ago"), Variant: display.ItemOutline, Media: itemAvatar(2, false, 40), Actions: func() {
			p.actionButton("", "Invite Evil Rabbit", "Invite Evil Rabbit", control.Outline, control.IconSmall, outlined.Add()).Style(style.Radius(999))
		}},
		{Key: "team", Title: tr("No Team Members"), Description: tr("Invite your team to collaborate on this project."), Variant: display.ItemOutline, Media: &display.ItemMediaProps{Content: func() {
			size := ui.Current().Size()
			ui.DynamicOn(func() bool { return size.Get().Width < 640 }, func(narrow bool) {
				start := 0
				if narrow {
					start = 2
				}
				items := make([]display.AvatarProps, 0, 3-start)
				for i := start; i < 3; i++ {
					items = append(items, display.AvatarProps{Key: itemPeople[i].name, Label: "@" + itemPeople[i].name, Image: itemGrayPeople[i], Fallback: itemPeople[i].fallback})
				}
				display.AvatarGroup(display.AvatarGroupProps{Label: tr("Item team avatars"), Items: items, Max: 3, Total: len(items)})
			})
		}}, Actions: func() {
			p.actionButton("Invite", "Invite team members", "Invite team members", control.Outline, control.Small, nil)
		}},
	}, 24).Style(style.MaxWidth(512))
}
func (p *itemCompositionPreviewState) people() {
	items := []display.ItemProps{}
	for i, person := range itemPeople {
		i, person := i, person
		items = append(items, display.ItemProps{Key: person.name, Title: tr(person.name), Description: tr(person.email), Variant: display.ItemOutline, Media: itemAvatar(i, true, 32), Actions: func() {
			p.actionButton("", "Invite "+person.name, "Invite "+person.name, control.Ghost, control.Icon, outlined.Add()).Style(style.Radius(999))
		}})
	}
	p.group("People items", items, 16).Style(style.MaxWidth(384))
}

func (p *itemCompositionPreviewState) peopleMenu(h *desktop.Host, native bool) {
	items := []overlay.MenuItem{}
	for _, person := range itemPeople {
		items = append(items, overlay.MenuItem{Key: person.name, Label: person.name + " · " + person.email})
	}
	render := func(e ui.Element) {
		control.StyleButton(e, tr("Select"), control.ButtonProps{Variant: control.Outline, Label: tr("Select item person")})
		e.Children(func() { indicator.ChevronDown() })
	}
	choose := func(chosen string) {
		p.selectedPerson = chosen
		p.action.Set("Local person selection: " + chosen)
	}
	var err error
	if native {
		desktop.NativeMenu(overlay.MenuProps{OnChoose: choose, Items: items}, render)
	} else {
		anchor := ui.ButtonBase()
		render(anchor)
		err = desktop.DropdownMenu(h, "item-people", anchor, signalField(&p.menuOpen), &p.menu, desktop.MenuProps{OnChoose: choose, Label: tr("Item people menu"), Items: items, Width: 192, ItemHeight: 60, MaxHeight: 320, Placement: mygo.PlacementBottomEnd, Gap: 6, ItemContent: func(item overlay.MenuItem) {
			for i, person := range itemPeople {
				if person.name == item.Key {
					display.Item(display.ItemProps{Key: person.name, Size: display.ItemExtraSmall, Media: itemAvatar(i, true, 26), Content: func() {
						display.ItemContent(func() {
							display.ItemTitle(person.name)
							display.ItemDescription(person.email).Style(style.LineHeight(1))
						}).Style(style.Gap(0))
					}}).Style(style.Padding(8))
				}
			}
		}})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

func (p *itemCompositionPreviewState) create() {
	v, size := itemRecipeShape(signalField(&p.recipe).Get())
	switch {
	case strings.Contains(signalField(&p.recipe).Get(), "-links"):
		p.createLinks(v)
	case strings.Contains(signalField(&p.recipe).Get(), "-group"):
		p.createGroup(v)
	case signalField(&p.recipe).Get() == "create-separator":
		p.separator()
	case signalField(&p.recipe).Get() == "create-header" || signalField(&p.recipe).Get() == "create-footer" || signalField(&p.recipe).Get() == "create-both":
		p.headersFooters()
	case strings.Contains(signalField(&p.recipe).Get(), "-image"):
		p.createImages(v, size)
	default:
		p.createRows(v, size)
	}
}

func (p *itemCompositionPreviewState) createRows(v display.ItemVariant, size display.ItemSize) {
	titles := []string{"Title Only", "Title + Button", "Title + Description", "Title + Description + Button", "Media + Title", "Media + Title + Button", "Media + Title + Description", "Media + Title + Description + Button", "Multiple Actions"}
	desc := map[int]string{2: "This is a description that provides additional context.", 3: "This item includes a title, description, and action button.", 6: "This item includes media, title, and description.", 7: "Complete item with all components: media, title, description, and button.", 8: "Item with multiple action buttons in the actions area."}
	items := []display.ItemProps{}
	for i, title := range titles {
		i, title := i, title
		item := display.ItemProps{Key: fmt.Sprint(i), Title: tr(title), Description: tr(desc[i]), Variant: v, Size: size}
		if i >= 4 && i <= 7 {
			item.Media = itemInbox()
		}
		if i == 1 || i == 3 || i == 5 || i == 7 {
			buttonSize := control.Small
			if size == display.ItemDefaultSize && (i == 1 || i == 3) {
				buttonSize = control.DefaultSize
			}
			variant := control.Outline
			if i == 5 || i == 7 {
				variant = control.Default
			}
			item.Actions = func() {
				p.actionButton("Action", "Action for "+title, title, variant, buttonSize, nil)
			}
		}
		if i == 8 {
			item.Actions = func() {
				p.actionButton("Cancel", "Cancel multiple actions", "Cancel multiple actions", control.Outline, control.Small, nil)
				p.actionButton("Confirm", "Confirm multiple actions", "Confirm multiple actions", control.Default, control.Small, nil)
			}
		}
		items = append(items, item)
	}
	gap := float32(24)
	if size == display.ItemSmall {
		gap = 16
	} else if size == display.ItemExtraSmall {
		gap = 12
	}
	p.group("Create item collection", items, gap).Style(style.MaxWidth(512))
}
func (p *itemCompositionPreviewState) createLinks(v display.ItemVariant) {
	titles := []string{"Title Only (Link)", "Title + Description (Link)", "Media + Title (Link)", "Media + Title + Description (Link)", "With Actions (Link)"}
	descriptions := []string{"", "Clickable item with title and description.", "", "Complete link item with media, title, and description.", "Link item that also has action buttons."}
	items := []display.ItemProps{}
	for i, title := range titles {
		item := display.ItemProps{Key: fmt.Sprint(i), Title: tr(title), Description: tr(descriptions[i]), Variant: v, Primary: p.primary(title)}
		if i == 2 || i == 3 {
			item.Media = itemInbox()
		}
		if i == 4 {
			item.Actions = func() {
				p.actionButton("Share", "Share linked item", "Share linked item", control.Outline, control.Small, nil)
			}
		}
		items = append(items, item)
	}
	p.group("Create item links", items, 16)
}
func (p *itemCompositionPreviewState) createGroup(v display.ItemVariant) {
	items := []display.ItemProps{}
	for i, ordinal := range []string{"First", "Second", "Third"} {
		title := fmt.Sprintf("Item %d", i+1)
		desc := ordinal + " item in the group."
		if v == display.ItemOutline {
			desc = ordinal + " item with icon."
		} else if v == display.ItemMuted {
			desc = ordinal + " item in muted group."
		}
		item := display.ItemProps{Key: fmt.Sprint(i), Title: tr(title), Description: tr(desc), Variant: v}
		if v == display.ItemOutline {
			item.Media = itemInbox()
		}
		if v == display.ItemMuted {
			item.Actions = func() {
				p.actionButton("Action", "Run "+title, title, control.Outline, control.Small, nil)
			}
		}
		items = append(items, item)
	}
	p.group("Create grouped items", items, 16)
}
func (p *itemCompositionPreviewState) separator() {
	items := []display.ItemProps{}
	for _, row := range [][2]string{{"Inbox", "View all incoming messages."}, {"Sent", "View all sent messages."}, {"Drafts", "View all draft messages."}, {"Archive", "View archived messages."}} {
		items = append(items, display.ItemProps{Key: row[0], Title: tr(row[0]), Description: tr(row[1]), Variant: display.ItemOutline, Media: itemInbox()})
	}
	display.ItemGroup(display.ItemGroupProps{Label: tr("Separated mailbox items"), Items: items, Separators: true}).Style(style.MaxWidth(448))
}
func (p *itemCompositionPreviewState) headersFooters() {
	var data [][4]string
	switch signalField(&p.recipe).Get() {
	case "create-header":
		data = [][4]string{{"Design System", "Component Library", "A comprehensive collection of reusable UI components for building consistent interfaces.", ""}, {"Marketing", "Campaign Analytics", "Track performance metrics and engagement rates across all marketing channels.", ""}, {"Engineering", "API Documentation", "Complete reference guide for all available endpoints and authentication methods.", ""}}
	case "create-footer":
		data = [][4]string{{"", "Quarterly Report Q4 2024", "Financial overview including revenue, expenses, and growth metrics for the fourth quarter.", "Last updated 2 hours ago"}, {"", "User Research Findings", "Insights from interviews and surveys conducted with 50+ users across different demographics.", "Created by Sarah Chen"}, {"", "Product Roadmap", "Planned features and improvements scheduled for the next three months.", "12 comments"}}
	default:
		data = [][4]string{{"Team Project", "Website Redesign", "Complete overhaul of the company website with modern design principles and improved user experience.", "Updated 5 minutes ago"}, {"Client Work", "Mobile App Development", "Building a cross-platform mobile application for iOS and Android with React Native.", "Status: In Progress"}, {"Documentation", "API Integration Guide", "Step-by-step instructions for integrating third-party APIs with authentication and error handling.", "Category: Technical • 3 attachments"}}
	}
	items := []display.ItemProps{}
	for i, row := range data {
		row := row
		item := display.ItemProps{Key: fmt.Sprint(i), Title: tr(row[1]), Description: tr(row[2]), Variant: display.ItemVariant(i)}
		if row[0] != "" {
			item.Header = func() { ui.Text(row[0]).Style(style.FontSize(14), style.FontWeight(500)) }
		}
		if row[3] != "" {
			item.Footer = func() {
				ui.Text(row[3]).Style(style.FontSize(14), style.TextColor(theme.TokensOf().MutedForeground))
			}
		}
		items = append(items, item)
	}
	p.group("Item headers and footers", items, 24).Style(style.MaxWidth(512))
}

func (p *itemCompositionPreviewState) createImages(v display.ItemVariant, size display.ItemSize) {
	titles := []string{"Project Dashboard", "Document", "File Attachment"}
	descriptions := []string{"Overview of project settings and configuration.", "A document with metadata displayed.", "Complete file with image, title, description, and action button."}
	items := []display.ItemProps{}
	for i, title := range titles {
		i, title := i, title
		desc := descriptions[i]
		if size == display.ItemExtraSmall {
			desc = ""
		}
		item := display.ItemProps{Key: fmt.Sprint(i), Title: tr(title), Description: tr(desc), Variant: v, Size: size, Media: &display.ItemMediaProps{Variant: display.ItemMediaImage, Image: itemProjectImages[i], Label: tr([]string{"Project", "Document", "File"}[i])}}
		if i > 0 {
			text, variant := "View", control.Outline
			if i == 2 {
				text, variant = "Download", control.Default
			}
			item.Actions = func() {
				p.actionButton(text, text+" "+title, text+" "+title, variant, control.Small, nil)
			}
		}
		items = append(items, item)
	}
	p.group("Create image items", items, 24)
}

var itemSongs = []struct{ title, artist, album, duration string }{{"Midnight City Lights", "Neon Dreams", "Electric Nights", "3:45"}, {"Coffee Shop Conversations", "The Morning Brew", "Urban Stories", "4:05"}, {"Digital Rain", "Cyber Symphony", "Binary Beats", "3:30"}}

func (p *itemCompositionPreviewState) music() {
	items := []display.ItemProps{}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for i, song := range itemSongs {
		i, song := i, song
		items = append(items, display.ItemProps{Key: song.title, Title: tr(song.title), Description: song.artist + " · " + song.album + " · " + song.duration, Variant: display.ItemOutline, Primary: p.primary(song.title), Media: &display.ItemMediaProps{Variant: display.ItemMediaImage, Image: itemSongImages[i], Label: tr(song.title)}, Content: func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Align(style.Center)).Children(func() {
				display.ItemContent(func() {
					ui.RichText(func() {
						display.ItemTitle(song.title + " - ")
						display.ItemTitle(song.album).Style(style.TextColor(theme.TokensOf().MutedForeground))
					}).Style(style.MinWidth(0), style.MaxLines(1))
					display.ItemDescription(song.artist)
				}).Style(style.Basis(0))
				display.ItemDescription(song.duration).Style(style.NoShrink(true), style.TextAlign(style.Center))
			})
		}})
	}
	p.group("Music tracks", items, 16)
}
func (p *itemCompositionPreviewState) models() {
	ui.Row().Style(style.Width(style.Fill), style.MaxWidth(576), style.MinWidth(0), style.Gap(16), style.Align(style.Start)).Role(ui.RoleList).Label(tr("Model image items")).Children(func() {
		for i, row := range [][2]string{{"v0-1.5-sm", "Everyday tasks and UI generation."}, {"v0-1.5-lg", "Advanced thinking or reasoning."}, {"v0-2.0-mini", "Open Source model for everyone."}} {
			i, row := i, row
			ui.Column().Key(row[0]).Style(style.Basis(0), style.Grow(1), style.MinWidth(0)).Children(func() {
				display.Item(display.ItemProps{Key: row[0], Title: tr(row[0]), Description: tr(row[1]), Variant: display.ItemOutline, Header: func() {
					display.AspectRatioWith(display.AspectRatioProps{Ratio: 1}, func() {
						ui.Image(itemModelImages[i]).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(theme.TokensOf().RadiusSM())).Role(ui.RoleImage).Label(row[0])
					}).Style(style.Width(style.Fill))
				}}).Role(ui.RoleListItem).Label(row[0]).PositionInSet(i+1, 3)
			})
		}
	})
}

// Original images are embedded unchanged. See item-assets/README.md for attribution.
//
//go:embed item-assets/model-small.jpg
var itemModelSmall []byte

//go:embed item-assets/model-large.jpg
var itemModelLarge []byte

//go:embed item-assets/model-mini.jpg
var itemModelMini []byte

//go:embed item-assets/song-midnight.png
var itemSongMidnight []byte

//go:embed item-assets/song-coffee.png
var itemSongCoffee []byte

//go:embed item-assets/song-rain.png
var itemSongRain []byte

//go:embed item-assets/project.png
var itemProject []byte

//go:embed item-assets/document.png
var itemDocument []byte

//go:embed item-assets/file.png
var itemFile []byte

var itemModelImages = []*ui.Bitmap{cardDecodeBitmap(itemModelSmall), cardDecodeBitmap(itemModelLarge), cardDecodeBitmap(itemModelMini)}
var itemSongImages = []*ui.Bitmap{cardFilteredImage(cardDecodeImage(itemSongMidnight), 1, nil), cardFilteredImage(cardDecodeImage(itemSongCoffee), 1, nil), cardFilteredImage(cardDecodeImage(itemSongRain), 1, nil)}
var itemProjectImages = []*ui.Bitmap{cardFilteredImage(cardDecodeImage(itemProject), 1, nil), cardFilteredImage(cardDecodeImage(itemDocument), 1, nil), cardFilteredImage(cardDecodeImage(itemFile), 1, nil)}
var itemGrayPeople = []*ui.Bitmap{cardFilteredImage(cardDecodeImage(cardShadcnBytes), 1, nil), cardFilteredImage(cardDecodeImage(cardMaxleiterBytes), 1, nil), cardFilteredImage(cardDecodeImage(cardEvilrabbitBytes), 1, nil)}
