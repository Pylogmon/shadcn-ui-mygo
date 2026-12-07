package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type dropdownSourceItem struct {
	Label, Group, Shortcut, Check, Radio, Value         string
	Icon                                                *ui.SVG
	Separator, Inset, GroupInset, Disabled, Destructive bool
	Children                                            []dropdownSourceItem
}
type dropdownSourceRecipe struct {
	Key, Title, Trigger string
	Width, MinWidth     float32
	Items               []dropdownSourceItem
	Checks              map[string]bool
	Radios              map[string]string
}
type dropdownSourceModel struct {
	checks map[string]*ui.Signal[bool]
	radios map[string]string
}
type dropdownSourceMenu struct {
	open  *ui.Signal[bool]
	state desktop.MenuState
}

// Only application data, public menu state and a stable focus handle persist.
// Child content is always built with the Context supplied by the active window.
type dropdownCompositionPreviewState struct {
	dialog             *ui.Signal[bool]
	ready, native      bool
	recipe, language   *ui.Signal[string]
	action, popupError string
	actionVersion      *ui.Signal[uint64]
	menuMount          menuPreviewMount
	models             map[string]*dropdownSourceModel
	menus              map[string]*dropdownSourceMenu
	nativeIcons        map[*ui.SVG]ui.MenuIcon
	dialogReturn       ui.Element
}

func (p *dropdownCompositionPreviewState) initialize(native bool) {
	if p.ready {
		return
	}
	p.ready, p.native = true, native
	p.recipe, p.language = ui.NewSignal("demo"), ui.NewSignal("ar")
	p.actionVersion = ui.NewSignal(uint64(0))
	p.models = map[string]*dropdownSourceModel{}
	p.menus = map[string]*dropdownSourceMenu{}
	p.nativeIcons = map[*ui.SVG]ui.MenuIcon{}
}
func dropdownRecipe(key string) dropdownSourceRecipe {
	for _, r := range dropdownSourceRecipes {
		if r.Key == key {
			return r
		}
	}
	return dropdownRecipe("demo")
}
func (p *dropdownCompositionPreviewState) model(r dropdownSourceRecipe) *dropdownSourceModel {
	if m := p.models[r.Key]; m != nil {
		return m
	}
	m := &dropdownSourceModel{checks: map[string]*ui.Signal[bool]{}, radios: map[string]string{}}
	for k, v := range r.Checks {
		value := v
		m.checks[k] = ui.NewSignal(value)
	}
	for k, v := range r.Radios {
		m.radios[k] = v
	}
	p.models[r.Key] = m
	return m
}
func (p *dropdownCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) {
	if native {
		control.NativeSelect(value, props)
		return
	}
	if _, err := previewSelect(h, key, value, props); err != nil {
		p.popupError = err.Error()
	}
}
func (p *dropdownCompositionPreviewState) closeMenus(h *desktop.Host) {
	for key, m := range p.menus {
		if h != nil {
			h.Close(p.menuMount.current(key))
		}
		signalField(&m.open).Set(false)
		m.state.Reset()
	}
}
func (p *dropdownCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.initialize(native)
	p.native = native
	locale := ui.Current().Locale
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Dropdown Menu compositions")}, display.CardSlots{
		Title: tr("Dropdown Menu compositions"), Description: tr("Docs and Create menus with local actions and independent source state."),
		Content: func() {
			options := make([]control.Option, 0, len(dropdownSourceRecipes))
			for _, r := range dropdownSourceRecipes {
				options = append(options, control.Option{Value: r.Key, Label: r.Title})
			}
			ui.DynamicOn(locale, func(string) {
				p.choose(h, native, p.menuMount.next("dropdown-recipe"), p.recipe, control.SelectProps{Label: tr("Dropdown Menu configuration"), Options: localizedOptions(options)})
				ui.Show(func() bool { return p.recipe.Get() == "rtl" }, func() {
					p.choose(h, native, p.menuMount.next("dropdown-language"), p.language, control.SelectProps{Label: tr("Dropdown Menu language"), Options: localizedOptions(statusLanguages())})
				})
			})
			ui.DynamicOn(func() menuPreviewSelection { return menuPreviewSelected(p.recipe, p.language, locale) }, func(selection menuPreviewSelection) {
				ui.OnCleanup(func() { signalField(&p.dialog).Set(false) })
				body := ui.Column().Key("dropdown-source:"+selection.recipe).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center))
				if selection.language != "" {
					body.Direction(childDirection(selection.language))
				}
				body.Children(func() { p.draw(h, native) })
			})
			menuPreviewStatus(p.actionVersion, func() string { return tr(p.action) }, "")
			if p.popupError != "" {
				ui.Text(p.popupError).Style(style.FontSize(13), style.TextColor(theme.TokensOf().Destructive)).Role(ui.RoleAlert)
			}
		}})
}

func dropdownItemKey(path string, index int) string { return fmt.Sprintf("%s/%d", path, index) }
func (p *dropdownCompositionPreviewState) items(r dropdownSourceRecipe) []overlay.MenuItem {
	model := p.model(r)
	var build func([]dropdownSourceItem, string) []overlay.MenuItem
	build = func(source []dropdownSourceItem, path string) []overlay.MenuItem {
		result := make([]overlay.MenuItem, 0, len(source))
		radioGroups := map[string]string{}
		for i, s := range source {
			key := dropdownItemKey(path, i)
			label, group := s.Label, s.Group
			if r.Key == "rtl" {
				label = dropdownTranslation(signalField(&p.language).Get(), label)
				group = dropdownTranslation(signalField(&p.language).Get(), group)
			}
			// Group is also the SDK radio mutual-exclusion identity. Carry the
			// source caption onto every sibling radio; the renderer suppresses
			// repeated captions, and the child updates atomically before a
			// parent frame rebuilds from application state.
			if s.Radio != "" {
				if group != "" {
					radioGroups[s.Radio] = group
				} else {
					group = radioGroups[s.Radio]
				}
			}
			item := overlay.MenuItem{Key: key, Label: label, Group: group, Shortcut: s.Shortcut, Icon: s.Icon, Separator: s.Separator, Inset: s.Inset, GroupInset: s.GroupInset, Disabled: s.Disabled, Destructive: s.Destructive}
			if s.Check != "" {
				item.Checked = model.checks[s.Check]
			}
			if s.Radio != "" {
				item.Radio = true
				item.Selected = model.radios[s.Radio] == s.Value
			}
			item.Children = build(s.Children, key)
			result = append(result, item)
		}
		return result
	}
	return build(r.Items, r.Key)
}

// Platform menu images are cached public handles; no frame Context or Element
// is retained. The OS decides how template images appear in its native menus.
func (p *dropdownCompositionPreviewState) withNativeIcons(items []overlay.MenuItem) {
	for i := range items {
		item := &items[i]
		if item.Icon != nil {
			icon := p.nativeIcons[item.Icon]
			if icon == nil {
				created, err := mygo.NewMenuIconSVG(item.Icon, true)
				if err != nil {
					p.popupError = err.Error()
				} else {
					icon = created
					p.nativeIcons[item.Icon] = icon
				}
			}
			item.NativeIcon = icon
		}
		p.withNativeIcons(item.Children)
	}
}

func (p *dropdownCompositionPreviewState) selected(r dropdownSourceRecipe, key string) {
	model := p.model(r)
	var find func([]dropdownSourceItem, string) bool
	find = func(items []dropdownSourceItem, path string) bool {
		for i, item := range items {
			itemKey := dropdownItemKey(path, i)
			if itemKey == key {
				if item.Radio != "" {
					model.radios[item.Radio] = item.Value
				}
				label := item.Label
				if r.Key == "rtl" {
					label = dropdownTranslation(signalField(&p.language).Get(), label)
				}
				p.action = "Local dropdown action: " + label
				p.actionVersion.Update(func(n uint64) uint64 { return n + 1 })
				return true
			}
			if find(item.Children, itemKey) {
				return true
			}
		}
		return false
	}
	find(r.Items, r.Key)
}
func (p *dropdownCompositionPreviewState) trigger(b ui.Element, label, avatar string) ui.Element {
	if avatar == "" {
		return control.StyleButton(b, tr(label), control.ButtonProps{Label: tr(label), Variant: control.Outline})
	}
	b = control.StyleButton(b, "", control.ButtonProps{Label: tr(label), Variant: control.Ghost, Size: control.Icon}).Style(style.Radius(999))
	if avatar == "account" {
		b = control.StyleButton(b, "", control.ButtonProps{Label: tr(label), Variant: control.Outline}).Style(style.Height(48), style.Width(200), style.Padding(0, 8, 0, 8), style.Justify(style.Start))
	}
	return b.Children(func() {
		fallback := "CN"
		if avatar != "account" {
			fallback = "LR"
		}
		display.Avatar(display.AvatarProps{Image: cardMeetingImages[0], Fallback: fallback, Label: "shadcn", Size: 32})
		if avatar == "account" {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(0), style.Align(style.Start)).Children(func() {
				ui.Text("shadcn").Style(style.FontSize(14), style.FontWeight(600))
				ui.Text("shadcn@example.com").Style(style.FontSize(12), style.TextColor(theme.TokensOf().MutedForeground))
			})
			ui.Icon(outlined.UnfoldMore()).Style(style.Width(16), style.Height(16)).AccessHidden(true)
		}
	})
}
func (p *dropdownCompositionPreviewState) menu(h *desktop.Host, native bool, r dropdownSourceRecipe, id, label, side, avatar string) {
	c := ui.Current()
	key := "dropdown-source:" + r.Key + ":" + id
	m := p.menus[key]
	if m == nil {
		m = &dropdownSourceMenu{}
		p.menus[key] = m
	}
	itemsSource := func() []overlay.MenuItem { return localizedMenuItems(p.items(r)) }
	items := itemsSource()
	if native {
		p.withNativeIcons(items)
		desktop.NativeDropdownMenu(overlay.MenuProps{Items: items, ItemsSource: func() []overlay.MenuItem {
			items := itemsSource()
			p.withNativeIcons(items)
			return items
		}, Width: r.Width, OnChoose: func(value string) { p.selected(r, value) }},
			func(b ui.Element) { p.trigger(b, label, avatar) }).Key(id)
		return
	}
	if h == nil && desktop.HostOf() == nil {
		overlay.InWindowDropdownMenu(signalField(&m.open), overlay.MenuProps{Items: items, Width: r.Width, OnChoose: func(value string) { p.selected(r, value) }},
			func(b ui.Element) { p.trigger(b, label, avatar) }).Key(id)
		return
	}
	anchor := p.trigger(ui.ButtonBase().Key(id), label, avatar)
	minWidth := r.MinWidth
	if avatar == "account" {
		minWidth = 224
	}
	var placement mygo.Placement
	switch {
	case avatar == "top":
		placement = mygo.PlacementTopEnd
	case side != "start":
		placement = popupPlacement(side, c.Direction())
	}
	err := desktop.DropdownMenu(h, p.menuMount.next(key), anchor, signalField(&m.open), &m.state, desktop.MenuProps{Label: r.Title + " menu", Items: items, Width: r.Width, MinWidth: minWidth, MaxHeight: 600, Placement: placement, Gap: 4, OnChoose: func(key string) { p.selected(r, key) }})
	if err != nil {
		p.popupError = err.Error()
	}
}
func (p *dropdownCompositionPreviewState) draw(h *desktop.Host, native bool) {
	r := dropdownRecipe(signalField(&p.recipe).Get())
	switch signalField(&p.recipe).Get() {
	case "create-sides":
		ui.Row().Style(style.Wrap(true), style.Gap(8), style.Justify(style.Center)).Children(func() {
			for _, side := range []string{"inline-start", "left", "top", "bottom", "right", "inline-end"} {
				p.menu(h, native, r, side, strings.ReplaceAll(side, "-", " "), side, "")
			}
		})
	case "create-with-avatar":
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			p.menu(h, native, r, "account", "Open shadcn account menu", "start", "account")
			p.menu(h, native, r, "top", "Open shadcn avatar menu above", "top", "top")
		})
	case "avatar":
		p.menu(h, native, r, "avatar", "Open shadcn avatar menu", "end", "avatar")
	case "create-in-dialog":
		b := control.Button(tr("Open Dialog"), control.ButtonProps{Label: tr("Open dropdown dialog"), Variant: control.Outline}).Ref(&p.dialogReturn)
		b.OnClick(func() {
			signalField(&p.dialog).Set(true)
		})
		overlay.Dialog(signalField(&p.dialog), overlay.DialogProps{Title: tr("Dropdown Menu Example"), Description: tr("Click the button below to see the dropdown menu."), ReturnFocus: &p.dialogReturn}, func() { p.menu(h, native, r, "dialog", "Open Menu", "start", "") })
	default:
		label := r.Trigger
		if signalField(&p.recipe).Get() == "rtl" {
			label = dropdownTranslation(signalField(&p.language).Get(), "{t.open}")
		}
		p.menu(h, native, r, "main", label, "start", "")
	}
}

func dropdownTranslation(language, key string) string {
	if !strings.HasPrefix(key, "{t.") {
		return key
	}
	key = strings.TrimSuffix(strings.TrimPrefix(key, "{t."), "}")
	words := map[string][3]string{
		"open": {"Open", "افتح القائمة", "פתח תפריט"}, "account": {"Account", "الحساب", "חשבון"}, "profile": {"Profile", "الملف الشخصي", "פרופיל"}, "billing": {"Billing", "الفوترة", "חיוב"}, "settings": {"Settings", "الإعدادات", "הגדרות"}, "logout": {"Log out", "تسجيل الخروج", "התנתק"}, "team": {"Team", "الفريق", "הצוות"}, "inviteUsers": {"Invite users", "دعوة المستخدمين", "הזמן משתמשים"}, "email": {"Email", "البريد الإلكتروني", "אימייל"}, "message": {"Message", "رسالة", "הודעה"}, "more": {"More", "المزيد", "עוד"}, "calendar": {"Calendar", "تقويم", "יומן"}, "chat": {"Chat", "دردشة", "צ'אט"}, "webhook": {"Webhook", "خطاف ويب", "Webhook"}, "advanced": {"Advanced...", "متقدم...", "מתקדם..."}, "newTeam": {"New Team", "فريق جديد", "צוות חדש"}, "view": {"View", "عرض", "תצוגה"}, "statusBar": {"Status Bar", "شريط الحالة", "שורת סטטוס"}, "activityBar": {"Activity Bar", "شريط النشاط", "שורת פעילות"}, "panel": {"Panel", "اللوحة", "לוח"}, "position": {"Position", "الموضع", "מיקום"}, "top": {"Top", "أعلى", "למעלה"}, "bottom": {"Bottom", "أسفل", "למטה"}, "right": {"Right", "يمين", "ימין"}, "left": {"Left", "يسار", "שמאל"},
	}
	index := 0
	if language == "ar" {
		index = 1
	}
	if language == "he" {
		index = 2
	}
	return words[key][index]
}

// Source menu data is derived from the pinned docs and Create examples.
var dropdownSourceRecipes = []dropdownSourceRecipe{
	{Key: "avatar", Title: "Avatar", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Account", Icon: outlined.Verified()},
		{Label: "Billing", Icon: outlined.CreditCard()},
		{Label: "Notifications", Icon: outlined.Notifications()},
		{Separator: true},
		{Label: "Sign Out", Icon: outlined.Logout()}}},
	{Key: "basic", Title: "Basic", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account"},
		{Label: "Billing"},
		{Label: "Settings"},
		{Separator: true},
		{Label: "GitHub"},
		{Label: "Support"},
		{Label: "API", Disabled: true}}},
	{Key: "checkboxes-icons", Title: "Checkboxes Icons", Trigger: "Notifications", Width: 192, Items: []dropdownSourceItem{{Label: "Email notifications", Group: "Notification Preferences", Check: "notifications.email", Icon: outlined.Mail()},
		{Label: "SMS notifications", Check: "notifications.sms", Icon: outlined.Chat()},
		{Label: "Push notifications", Check: "notifications.push", Icon: outlined.Notifications()}}, Checks: map[string]bool{"notifications.email": true, "notifications.sms": false, "notifications.push": true}},
	{Key: "checkboxes", Title: "Checkboxes", Trigger: "Open", Width: 160, Items: []dropdownSourceItem{{Label: "Status Bar", Group: "Appearance", Check: "showStatusBar"},
		{Label: "Activity Bar", Check: "showActivityBar", Disabled: true},
		{Label: "Panel", Check: "showPanel"}}, Checks: map[string]bool{"showStatusBar": true, "showActivityBar": false, "showPanel": false}},
	{Key: "complex", Title: "Complex", Trigger: "Complex Menu", Width: 176, Items: []dropdownSourceItem{{Label: "New File", Group: "File", Shortcut: "⌘N", Icon: outlined.Draft()},
		{Label: "New Folder", Shortcut: "⇧⌘N", Icon: outlined.Folder()},
		{Label: "Open Recent", Icon: outlined.FolderOpen(), Children: []dropdownSourceItem{{Label: "Project Alpha", Group: "Recent Projects", Icon: outlined.Code()},
			{Label: "Project Beta", Icon: outlined.Code()},
			{Label: "More Projects", Icon: outlined.MoreHoriz(), Children: []dropdownSourceItem{{Label: "Project Gamma", Icon: outlined.Code()},
				{Label: "Project Delta", Icon: outlined.Code()}}},
			{Separator: true},
			{Label: "Browse...", Icon: outlined.FolderOpen()}}},
		{Separator: true},
		{Label: "Save", Shortcut: "⌘S", Icon: outlined.Save()},
		{Label: "Export", Shortcut: "⇧⌘E", Icon: outlined.Download()},
		{Separator: true},
		{Label: "Show Sidebar", Group: "View", Check: "notifications.email", Icon: outlined.Visibility()},
		{Label: "Show Status Bar", Check: "notifications.sms", Icon: outlined.Dashboard()},
		{Label: "Theme", Icon: outlined.Palette(), Children: []dropdownSourceItem{{Label: "Light", Group: "Appearance", Radio: "theme", Value: "light", Icon: outlined.LightMode()},
			{Label: "Dark", Radio: "theme", Value: "dark", Icon: outlined.DarkMode()},
			{Label: "System", Radio: "theme", Value: "system", Icon: outlined.Computer()}}},
		{Separator: true},
		{Label: "Profile", Group: "Account", Shortcut: "⇧⌘P", Icon: outlined.Person()},
		{Label: "Billing", Icon: outlined.CreditCard()},
		{Label: "Settings", Icon: outlined.Settings(), Children: []dropdownSourceItem{{Label: "Keyboard Shortcuts", Group: "Preferences", Icon: outlined.Keyboard()},
			{Label: "Language", Icon: outlined.Translate()},
			{Label: "Notifications", Icon: outlined.Notifications(), Children: []dropdownSourceItem{{Label: "Push Notifications", Group: "Notification Types", Check: "notifications.push", Icon: outlined.Notifications()},
				{Label: "Email Notifications", Check: "notifications.email", Icon: outlined.Mail()}}},
			{Separator: true},
			{Label: "Privacy & Security", Icon: outlined.Shield()}}},
		{Separator: true},
		{Label: "Help & Support", Icon: outlined.Help()},
		{Label: "Documentation", Icon: outlined.Description()},
		{Separator: true},
		{Label: "Sign Out", Shortcut: "⇧⌘Q", Destructive: true, Icon: outlined.Logout()}}, Checks: map[string]bool{"notifications.email": true, "notifications.sms": false, "notifications.push": true}, Radios: map[string]string{"theme": "light"}},
	{Key: "demo", Title: "Demo", Trigger: "Open", Width: 160, Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account", Shortcut: "⇧⌘P"},
		{Label: "Billing", Shortcut: "⌘B"},
		{Label: "Settings", Shortcut: "⌘S"},
		{Separator: true},
		{Label: "Team"},
		{Label: "Invite users", Children: []dropdownSourceItem{{Label: "Email"},
			{Label: "Message"},
			{Separator: true},
			{Label: "More..."}}},
		{Label: "New Team", Shortcut: "⌘+T"},
		{Separator: true},
		{Label: "GitHub"},
		{Label: "Support"},
		{Label: "API", Disabled: true},
		{Separator: true},
		{Label: "Log out", Shortcut: "⇧⌘Q"}}},
	{Key: "destructive", Title: "Destructive", Trigger: "Actions", Items: []dropdownSourceItem{{Label: "Edit", Icon: outlined.Edit()},
		{Label: "Share", Icon: outlined.Share()},
		{Separator: true},
		{Label: "Delete", Destructive: true, Icon: outlined.Delete()}}},
	{Key: "icons", Title: "Icons", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Icon: outlined.Person()},
		{Label: "Billing", Icon: outlined.CreditCard()},
		{Label: "Settings", Icon: outlined.Settings()},
		{Separator: true},
		{Label: "Log out", Destructive: true, Icon: outlined.Logout()}}},
	{Key: "radio-group", Title: "Radio Group", Trigger: "Open", Width: 128, Items: []dropdownSourceItem{{Label: "Top", Group: "Panel Position", Radio: "position", Value: "top"},
		{Label: "Bottom", Radio: "position", Value: "bottom"},
		{Label: "Right", Radio: "position", Value: "right"}}, Radios: map[string]string{"position": "bottom"}},
	{Key: "radio-icons", Title: "Radio Icons", Trigger: "Payment Method", MinWidth: 224, Items: []dropdownSourceItem{{Label: "Credit Card", Group: "Select Payment Method", Radio: "paymentMethod", Value: "card", Icon: outlined.CreditCard()},
		{Label: "PayPal", Radio: "paymentMethod", Value: "paypal", Icon: outlined.AccountBalanceWallet()},
		{Label: "Bank Transfer", Radio: "paymentMethod", Value: "bank", Icon: outlined.AccountBalance()}}, Radios: map[string]string{"paymentMethod": "card"}},
	{Key: "rtl", Title: "Rtl", Trigger: "Open", Width: 144, Items: []dropdownSourceItem{{Label: "{t.account}", Children: []dropdownSourceItem{{Label: "{t.profile}", Icon: outlined.Person()},
		{Label: "{t.billing}", Icon: outlined.CreditCard()},
		{Label: "{t.settings}", Icon: outlined.Settings()}}},
		{Separator: true},
		{Label: "{t.team}", Group: "{t.team}"},
		{Label: "{t.inviteUsers}", Children: []dropdownSourceItem{{Label: "{t.email}"},
			{Label: "{t.message}"},
			{Label: "{t.more}", Children: []dropdownSourceItem{{Label: "{t.calendar}"},
				{Label: "{t.chat}"},
				{Separator: true},
				{Label: "{t.webhook}"}}},
			{Separator: true},
			{Label: "{t.advanced}"}}},
		{Label: "{t.newTeam}", Shortcut: "⌘+T"},
		{Separator: true},
		{Label: "{t.statusBar}", Group: "{t.view}", Check: "showStatusBar"},
		{Label: "{t.activityBar}", Check: "showActivityBar"},
		{Label: "{t.panel}", Check: "showPanel"},
		{Separator: true},
		{Label: "{t.top}", Group: "{t.position}", Radio: "position", Value: "top"},
		{Label: "{t.bottom}", Radio: "position", Value: "bottom"},
		{Label: "{t.right}", Radio: "position", Value: "right"},
		{Label: "{t.left}", Radio: "position", Value: "left"},
		{Separator: true},
		{Label: "{t.logout}", Destructive: true}}, Checks: map[string]bool{"showStatusBar": true, "showActivityBar": false, "showPanel": false}, Radios: map[string]string{"position": "bottom"}},
	{Key: "shortcuts", Title: "Shortcuts", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account", Shortcut: "⇧⌘P"},
		{Label: "Billing", Shortcut: "⌘B"},
		{Label: "Settings", Shortcut: "⌘S"},
		{Separator: true},
		{Label: "Log out", Shortcut: "⇧⌘Q"}}},
	{Key: "submenu", Title: "Submenu", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Team"},
		{Label: "Invite users", Children: []dropdownSourceItem{{Label: "Email"},
			{Label: "Message"},
			{Label: "More options", Children: []dropdownSourceItem{{Label: "Calendly"},
				{Label: "Slack"},
				{Separator: true},
				{Label: "Webhook"}}},
			{Separator: true},
			{Label: "Advanced..."}}},
		{Label: "New Team", Shortcut: "⌘+T"}}},
	{Key: "create-basic", Title: "Create: Basic", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account"},
		{Label: "Billing"},
		{Label: "Settings"},
		{Separator: true},
		{Label: "GitHub"},
		{Label: "Support"},
		{Label: "API", Disabled: true}}},
	{Key: "create-sides", Title: "Create: Sides", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile"},
		{Label: "Billing"},
		{Label: "Settings"}}},
	{Key: "create-with-icons", Title: "Create: With Icons", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Icon: outlined.Person()},
		{Label: "Billing", Icon: outlined.CreditCard()},
		{Label: "Settings", Icon: outlined.Settings()},
		{Separator: true},
		{Label: "Log out", Destructive: true, Icon: outlined.Logout()}}},
	{Key: "create-with-shortcuts", Title: "Create: With Shortcuts", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account", Shortcut: "⇧⌘P"},
		{Label: "Billing", Shortcut: "⌘B"},
		{Label: "Settings", Shortcut: "⌘S"},
		{Label: "Keyboard shortcuts", Shortcut: "⌘K"},
		{Separator: true},
		{Label: "Log out", Shortcut: "⇧⌘Q"}}},
	{Key: "create-with-submenu", Title: "Create: With Submenu", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Team"},
		{Label: "Invite users", Children: []dropdownSourceItem{{Label: "Email"},
			{Label: "Message"},
			{Separator: true},
			{Label: "More..."}}},
		{Label: "New Team", Shortcut: "⌘+T"}}},
	{Key: "create-with-checkboxes", Title: "Create: With Checkboxes", Trigger: "Checkboxes", MinWidth: 160, Items: []dropdownSourceItem{{Label: "Status Bar", Group: "Appearance", Check: "showStatusBar", Icon: outlined.Dashboard()},
		{Label: "Activity Bar", Check: "showActivityBar", Disabled: true, Icon: outlined.VitalSigns()},
		{Label: "Panel", Check: "showPanel", Icon: outlined.ViewSidebar()}}, Checks: map[string]bool{"showStatusBar": true, "showActivityBar": false, "showPanel": false}},
	{Key: "create-with-radio", Title: "Create: With Radio Group", Trigger: "Radio Group", Items: []dropdownSourceItem{{Label: "Top", Group: "Panel Position", Radio: "position", Value: "top", Icon: outlined.ArrowUpward()},
		{Label: "Bottom", Radio: "position", Value: "bottom", Icon: outlined.ArrowDownward()},
		{Label: "Right", Radio: "position", Value: "right", Disabled: true, Icon: outlined.ArrowForward()}}, Radios: map[string]string{"position": "bottom"}},
	{Key: "create-with-checkboxes-icons", Title: "Create: Checkboxes with Icons", Trigger: "Notifications", MinWidth: 224, Items: []dropdownSourceItem{{Label: "Email notifications", Group: "Notification Preferences", Check: "notifications.email", Icon: outlined.Mail()},
		{Label: "SMS notifications", Check: "notifications.sms", Icon: outlined.Chat()},
		{Label: "Push notifications", Check: "notifications.push", Icon: outlined.Notifications()}}, Checks: map[string]bool{"notifications.email": true, "notifications.sms": false, "notifications.push": true}},
	{Key: "create-with-radio-icons", Title: "Create: Radio with Icons", Trigger: "Payment Method", MinWidth: 224, Items: []dropdownSourceItem{{Label: "Credit Card", Group: "Select Payment Method", Radio: "paymentMethod", Value: "card", Icon: outlined.CreditCard()},
		{Label: "PayPal", Radio: "paymentMethod", Value: "paypal", Icon: outlined.AccountBalanceWallet()},
		{Label: "Bank Transfer", Radio: "paymentMethod", Value: "bank", Icon: outlined.AccountBalance()}}, Radios: map[string]string{"paymentMethod": "card"}},
	{Key: "create-with-destructive", Title: "Create: With Destructive Items", Trigger: "Actions", Items: []dropdownSourceItem{{Label: "Edit", Icon: outlined.Edit()},
		{Label: "Share", Icon: outlined.Share()},
		{Separator: true},
		{Label: "Archive", Icon: outlined.Archive()},
		{Label: "Delete", Destructive: true, Icon: outlined.Delete()}}},
	{Key: "create-with-avatar", Title: "Create: With Avatar", Trigger: "Open", Items: []dropdownSourceItem{{Label: "Account", Icon: outlined.Verified()},
		{Label: "Billing", Icon: outlined.CreditCard()},
		{Label: "Notifications", Icon: outlined.Notifications()},
		{Separator: true},
		{Label: "Sign Out", Icon: outlined.Logout()}}},
	{Key: "create-in-dialog", Title: "Create: In Dialog", Trigger: "Open Menu", Items: []dropdownSourceItem{{Label: "Copy", Icon: outlined.ContentCopy()},
		{Label: "Cut", Icon: outlined.ContentCut()},
		{Label: "Paste", Icon: outlined.ContentPaste()},
		{Separator: true},
		{Label: "More Options", Children: []dropdownSourceItem{{Label: "Save Page..."},
			{Label: "Create Shortcut..."},
			{Label: "Name Window..."},
			{Separator: true},
			{Label: "Developer Tools"}}},
		{Separator: true},
		{Label: "Delete", Destructive: true, Icon: outlined.Delete()}}},
	{Key: "create-with-inset", Title: "Create: With Inset", Trigger: "Open", Width: 176, Items: []dropdownSourceItem{{Label: "Copy", Group: "Actions", Icon: outlined.ContentCopy()},
		{Label: "Cut", Icon: outlined.ContentCut()},
		{Label: "Paste", Inset: true},
		{Separator: true},
		{Label: "Bookmarks", Group: "Appearance", Check: "showBookmarks", Inset: true, GroupInset: true},
		{Label: "Full URLs", Check: "showUrls", Inset: true},
		{Separator: true},
		{Label: "Light", Group: "Theme", Radio: "theme", Value: "light", Inset: true, GroupInset: true},
		{Label: "Dark", Radio: "theme", Value: "dark", Inset: true},
		{Label: "System", Radio: "theme", Value: "system", Inset: true},
		{Separator: true},
		{Label: "More Options", Inset: true, Children: []dropdownSourceItem{{Label: "Save Page..."},
			{Label: "Create Shortcut..."}}}}, Checks: map[string]bool{"showBookmarks": true, "showUrls": false}, Radios: map[string]string{"theme": "system"}},
	{Key: "create-complex", Title: "Create: Complex", Trigger: "Complex Menu", Width: 224, Items: []dropdownSourceItem{{Label: "Profile", Group: "My Account", Shortcut: "⇧⌘P", Icon: outlined.Person()},
		{Label: "Billing", Shortcut: "⌘B", Icon: outlined.CreditCard()},
		{Label: "Settings", Shortcut: "⌘S", Icon: outlined.Settings()},
		{Separator: true},
		{Label: "Sidebar", Group: "View", Check: "showSidebar", Icon: outlined.ViewSidebar()},
		{Label: "Status Bar", Check: "showStatusBar", Icon: outlined.Dashboard()},
		{Separator: true},
		{Label: "Invite Users", Icon: outlined.Group(), Children: []dropdownSourceItem{{Label: "Email", Icon: outlined.Mail()},
			{Label: "Message", Icon: outlined.Chat()},
			{Separator: true},
			{Label: "More...", Icon: outlined.AddCircle()}}},
		{Separator: true},
		{Label: "Support", Icon: outlined.Help()},
		{Label: "Sign Out", Shortcut: "⇧⌘Q", Destructive: true, Icon: outlined.Logout()}}, Checks: map[string]bool{"showSidebar": true, "showStatusBar": false}},
}
