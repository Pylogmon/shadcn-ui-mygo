package gallery

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	nav "github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type tabsCompositionPreviewState struct {
	sourceRecipePicker
	action    *ui.Signal[string]
	drafts    map[string]*tabsCompositionDraft
	menuMount uint64
	triggers  map[tabsSourceTrigger]ui.Element
	focus     tabsSourceTrigger
}

type tabsSourceTrigger struct{ recipe, list, value string }

func (p *tabsCompositionPreviewState) rememberFocus() {
	p.focus = tabsSourceTrigger{}
	for id, tab := range p.triggers {
		if tab.Focused() {
			p.focus = id
			break
		}
	}
}

func (p *tabsCompositionPreviewState) trackTrigger(id tabsSourceTrigger, tab ui.Element) {
	if p.triggers == nil {
		p.triggers = make(map[tabsSourceTrigger]ui.Element)
	}
	p.triggers[id] = tab
	ui.OnCleanup(func() {
		if p.triggers[id] == tab {
			delete(p.triggers, id)
		}
	})
	if p.focus == id {
		p.focus = tabsSourceTrigger{}
		tab.Focus()
	}
}

type tabsCompositionDraft struct {
	query                *ui.Signal[string]
	value, second        *ui.Signal[string]
	savedQuery, savedTab string
	changes, actions     int
}
type tabsSourceRecipe struct {
	id, label                                   string
	values                                      []string
	line, vertical, icons, iconOnly, comparison bool
	disabled, content                           string
}

var tabsSourceRecipes = []tabsSourceRecipe{
	{id: "demo", label: "Dashboard cards (docs)", values: []string{"overview", "analytics", "reports", "settings"}, content: "cards"},
	{id: "usage", label: "Account and password (guide)", values: []string{"account", "password"}, content: "usage"},
	{id: "line", label: "Line (docs)", values: []string{"overview", "analytics", "reports"}, line: true},
	{id: "vertical", label: "Vertical triggers (docs)", values: []string{"account", "password", "notifications"}, vertical: true},
	{id: "disabled", label: "Disabled (docs)", values: []string{"home", "settings"}, disabled: "settings"},
	{id: "icons", label: "Icons (docs)", values: []string{"preview", "code"}, icons: true},
	{id: "rtl", label: "Translated dashboard", values: []string{"overview", "analytics", "reports", "settings"}, content: "cards"},
	{id: "create-basic", label: "Create: Basic", values: []string{"home", "settings"}},
	{id: "create-line", label: "Create: Line", values: []string{"overview", "analytics", "reports"}, line: true},
	{id: "create-comparison", label: "Create: Variants Alignment", values: []string{"overview", "analytics"}, comparison: true},
	{id: "create-disabled", label: "Create: Disabled", values: []string{"home", "settings"}, disabled: "settings"},
	{id: "create-icons", label: "Create: With Icons", values: []string{"preview", "code"}, icons: true},
	{id: "create-icon-only", label: "Create: Icon Only", values: []string{"home", "search", "settings"}, icons: true, iconOnly: true},
	{id: "create-multiple", label: "Create: Multiple", values: []string{"overview", "analytics", "reports", "settings"}},
	{id: "create-content", label: "Create: With Content", values: []string{"account", "password", "notifications"}, content: "account"},
	{id: "create-line-content", label: "Create: Line With Content", values: []string{"account", "password", "notifications"}, line: true, content: "account"},
	{id: "create-line-disabled", label: "Create: Line Disabled", values: []string{"overview", "analytics", "reports"}, line: true, disabled: "reports"},
	{id: "create-dropdown", label: "Create: With Dropdown", values: []string{"overview", "analytics", "reports"}, content: "dashboard"},
	{id: "create-vertical", label: "Create: Vertical", values: []string{"account", "password", "notifications"}, vertical: true, content: "vertical"},
	{id: "create-input", label: "Create: With Input and Button", values: []string{"overview", "analytics"}, content: "dashboard"},
	{id: "retained", label: "Retained panels", values: []string{"draft", "settings"}, content: "draft"},
}

func tabsCompositionOptions() []control.Option {
	options := make([]control.Option, len(tabsSourceRecipes))
	for i, r := range tabsSourceRecipes {
		options[i] = control.Option{Value: r.id, Label: r.label}
	}
	return options
}
func (p *tabsCompositionPreviewState) selectedRecipe() tabsSourceRecipe {
	for _, r := range tabsSourceRecipes {
		if r.id == signalField(&p.recipe).Get() {
			return r
		}
	}
	return tabsSourceRecipes[0]
}
func (p *tabsCompositionPreviewState) draft(r tabsSourceRecipe) *tabsCompositionDraft {
	if d := p.drafts[r.id]; d != nil {
		return d
	}
	d := &tabsCompositionDraft{value: ui.NewSignal(r.values[0]), second: ui.NewSignal("overview")}
	p.drafts[r.id] = d
	return d
}
func (p *tabsCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = map[string]*tabsCompositionDraft{}
		p.action = ui.NewSignal("")
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Tabs compositions")}, display.CardSlots{Title: tr("Tabs compositions"), Description: tr("Source native tab lists, independent panels, dashboard cards and real header controls."), Content: func() {
		p.sourceRecipePicker.content(h, native, "source-tabs", "Tabs configuration", "Tabs language", tabsCompositionOptions(), func() { p.draw(h, native) })
		ui.Show(func() bool { return p.action.Get() != "" }, func() {
			ui.Text(p.action).Style(s.FontSize(13)).Role(ui.RoleStatus)
		})
	}})
}
func tabsSourceLabel(value string) string {
	if value == "" {
		return ""
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
func tabsSourceIcon(value string) *ui.SVG {
	switch value {
	case "home":
		return outlined.Home()
	case "search":
		return outlined.Search()
	case "settings":
		return outlined.Settings()
	case "code":
		return outlined.Code()
	default:
		return outlined.Window()
	}
}
func (p *tabsCompositionPreviewState) draw(h *desktop.Host, native bool) {
	r := p.selectedRecipe()
	d := p.draft(r)
	width := float32(400)
	if r.id == "rtl" {
		width = 384
	}
	if r.id == "create-input" {
		width = 512
	}
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MaxWidth(width), s.AlignSelf(s.Center), s.Align(s.Center)).Children(func() {
		if r.comparison {
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Label(tr("Tabs variant comparison viewport")).Children(func() {
				ui.Row().Style(s.Gap(16)).Children(func() {
					p.group(h, native, r, d, signalField(&d.value), "default", false)
					p.group(h, native, r, d, signalField(&d.second), "line", true)
				})
			})
		} else {
			p.group(h, native, r, d, signalField(&d.value), "main", r.line)
		}
	})
}
func (p *tabsCompositionPreviewState) group(h *desktop.Host, native bool, r tabsSourceRecipe, d *tabsCompositionDraft, value *ui.Signal[string], key string, line bool) {
	root := nav.TabsRoot(value, nav.TabsRootProps{Key: r.id + ":" + key, Label: tr("Source tabs ") + key, Vertical: r.vertical, OnValueChange: func(string) { d.changes++ }}, func() {
		list := func() {
			variant := nav.TabsDefault
			if line {
				variant = nav.TabsLine
			}
			nav.TabsList(nav.TabsListProps{Label: tr("Source tabs ") + key, Variant: variant}, func() {
				for _, v := range r.values {
					label := tabsSourceLabel(v)
					if r.id == "rtl" {
						label = tabsSourceTranslations[signalField(&p.language).Get()][v]
					}
					if v == "settings" && r.disabled == v {
						label = "Disabled"
					}
					props := nav.TabsTriggerProps{Label: tr(label), Disabled: r.disabled == v, HideLabel: r.iconOnly}
					if r.icons {
						props.Icon = tabsSourceIcon(v)
					}
					p.trackTrigger(tabsSourceTrigger{r.id, key, v}, nav.TabsTrigger(v, props))
				}
			})
		}
		if r.id == "create-input" || r.id == "create-dropdown" {
			headerMinimum := float32(400)
			if r.id == "create-input" {
				headerMinimum = 512
			}
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Label(tr("Tabs header viewport")).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(headerMinimum), s.Gap(16), s.Align(s.Center)).Children(func() {
					list()
					ui.Box().Style(s.Grow(1))
					if r.id == "create-input" {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							control.Input(signalField(&d.query), control.InputProps{Label: tr("Search tabs"), Placeholder: tr("Search...")}).Style(s.Width(176), s.NoShrink(true))
							control.Button(tr("Action"), control.ButtonProps{}).Style(s.NoShrink(true)).OnClick(func() {
								d.savedQuery, d.savedTab = signalField(&d.query).Get(), value.Get()
								d.actions++
								p.action.Set(tr("Local tabs action: Action"))
							})
						})
					} else {
						p.more(h, native, d)
					}
				})
			})
		} else if r.content != "" && !r.vertical {
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Label(tr("Source tab list viewport")).Children(list)
		} else {
			list()
		}
		if r.content != "" {
			panel := ui.Column().Style(s.MinWidth(0))
			if r.vertical {
				panel.Style(s.Basis(0), s.Grow(1))
			} else {
				panel.Style(s.Width(s.Fill))
			}
			if r.content != "cards" && r.content != "usage" {
				panel.Style(s.Padding(24), s.Radius(theme.TokensOf().Radius), s.BorderWidth(1), s.BorderColor(theme.TokensOf().Border))
			}
			panel.Children(func() {
				values := r.values
				if r.id == "create-input" {
					values = []string{"overview", "analytics", "reports"}
				}
				for _, v := range values {
					nav.TabsContent(v, nav.TabsContentProps{KeepMounted: r.id == "retained"}, func() { p.panel(r, v) })
				}
			})
		}
	})
	if r.content != "" {
		root.Style(s.Width(s.Fill))
	} else {
		root.Style(s.AlignSelf(s.Center))
	}
}
func (p *tabsCompositionPreviewState) panel(r tabsSourceRecipe, value string) {
	if r.content == "draft" {
		if value == "draft" {
			control.Input(signalField(&p.draft(r).query), control.InputProps{Label: tr("Draft editor"), Placeholder: tr("Write a draft…")})
		} else {
			ui.Text(tr("Switch back to Draft to keep editing.")).Style(s.FontSize(14))
		}
		return
	}
	if r.content == "cards" {
		language := "en"
		if r.id == "rtl" {
			language = signalField(&p.language).Get()
		}
		words := tabsSourceTranslations[language]
		display.CardWith(display.CardProps{}, display.CardSlots{Title: tr(words[value+"Title"]), Description: tr(words[value+"Desc"]), Content: func() {
			ui.Text(words[value+"Content"]).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
		}})
		return
	}
	text := ""
	if r.content == "usage" {
		text = map[string]string{"account": "Make changes to your account here.", "password": "Change your password here."}[value]
	} else if r.content == "dashboard" {
		text = map[string]string{"overview": "View your dashboard metrics and key performance indicators.", "analytics": "Detailed analytics and insights about your data.", "reports": "Generate and view custom reports."}[value]
	} else {
		text = map[string]string{"account": "Manage your account preferences and profile information.", "password": "Update your password to keep your account secure.", "notifications": "Configure how you receive notifications and alerts."}[value]
		if r.content == "vertical" {
			if value == "password" {
				text += " Use a strong password with a mix of letters, numbers, and symbols."
			}
			if value == "notifications" {
				text += " Choose which types of notifications you want to receive and how you want to receive them."
			}
		}
	}
	ui.Text(tr(text)).Style(s.FontSize(14))
}
func (p *tabsCompositionPreviewState) more(h *desktop.Host, native bool, d *tabsCompositionDraft) {
	items := []overlay.MenuItem{{Key: "settings", Label: tr("Settings")}, {Key: "export", Label: tr("Export")}, {Separator: true}, {Key: "archive", Label: tr("Archive")}}
	decorate := func(e ui.Element) {
		control.StyleButton(e, "", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, Label: tr("More options"), Icon: outlined.MoreHoriz()}).Style(s.Width(32), s.Height(32))
	}
	choose := func(choice string) {
		d.actions++
		p.action.Set(tr("Local tabs menu: " + tabsSourceLabel(choice)))
	}
	var err error
	if native {
		desktop.NativeMenu(overlay.MenuProps{OnChoose: choose, Items: items}, decorate)
	} else {
		anchor := ui.ButtonBase()
		decorate(anchor)
		p.menuMount++
		key := "source-tabs-more-" + strconv.FormatUint(p.menuMount, 10)
		err = desktop.DropdownMenu(h, key, anchor, ui.NewSignal(false), &desktop.MenuState{}, desktop.MenuProps{OnChoose: choose, Label: tr("More options"), Items: items, Width: 192, Placement: mygo.PlacementBottomEnd, Gap: 4})
	}
	if err != nil {
		p.popupError = err.Error()
	}
}

var tabsSourceTranslations = map[string]map[string]string{
	"en": {
		"overview":         "Overview",
		"analytics":        "Analytics",
		"reports":          "Reports",
		"settings":         "Settings",
		"overviewTitle":    "Overview",
		"overviewDesc":     "View your key metrics and recent project activity. Track progress across all your active projects.",
		"overviewContent":  "You have 12 active projects and 3 pending tasks.",
		"analyticsTitle":   "Analytics",
		"analyticsDesc":    "Track performance and user engagement metrics. Monitor trends and identify growth opportunities.",
		"analyticsContent": "Page views are up 25% compared to last month.",
		"reportsTitle":     "Reports",
		"reportsDesc":      "Generate and download your detailed reports. Export data in multiple formats for analysis.",
		"reportsContent":   "You have 5 reports ready and available to export.",
		"settingsTitle":    "Settings",
		"settingsDesc":     "Manage your account preferences and options. Customize your experience to fit your needs.",
		"settingsContent":  "Configure notifications, security, and themes.",
	},
	"ar": {
		"overview":         "نظرة عامة",
		"analytics":        "التحليلات",
		"reports":          "التقارير",
		"settings":         "الإعدادات",
		"overviewTitle":    "نظرة عامة",
		"overviewDesc":     "عرض مقاييسك الرئيسية وأنشطة المشروع الأخيرة. تتبع التقدم عبر جميع مشاريعك النشطة.",
		"overviewContent":  "لديك ١٢ مشروعًا نشطًا و٣ مهام معلقة.",
		"analyticsTitle":   "التحليلات",
		"analyticsDesc":    "تتبع مقاييس الأداء ومشاركة المستخدمين. راقب الاتجاهات وحدد فرص النمو.",
		"analyticsContent": "زادت مشاهدات الصفحة بنسبة ٢٥٪ مقارنة بالشهر الماضي.",
		"reportsTitle":     "التقارير",
		"reportsDesc":      "إنشاء وتنزيل تقاريرك التفصيلية. تصدير البيانات بتنسيقات متعددة للتحليل.",
		"reportsContent":   "لديك ٥ تقارير جاهزة ومتاحة للتصدير.",
		"settingsTitle":    "الإعدادات",
		"settingsDesc":     "إدارة تفضيلات حسابك وخياراته. تخصيص تجربتك لتناسب احتياجاتك.",
		"settingsContent":  "تكوين الإشعارات والأمان والسمات.",
	},
	"he": {
		"overview":         "סקירה כללית",
		"analytics":        "אנליטיקה",
		"reports":          "דוחות",
		"settings":         "הגדרות",
		"overviewTitle":    "סקירה כללית",
		"overviewDesc":     "הצג את המדדים העיקריים שלך ופעילות הפרויקט האחרונה. עקוב אחר התקדמות בכל הפרויקטים הפעילים שלך.",
		"overviewContent":  "יש לך 12 פרויקטים פעילים ו-3 משימות ממתינות.",
		"analyticsTitle":   "אנליטיקה",
		"analyticsDesc":    "עקוב אחר ביצועים ומדדי מעורבות משתמשים. עקוב אחר מגמות וזהה הזדמנויות צמיחה.",
		"analyticsContent": "צפיות בדף עלו ב-25% בהשוואה לחודש שעבר.",
		"reportsTitle":     "דוחות",
		"reportsDesc":      "צור והורד את הדוחות המפורטים שלך. ייצא נתונים בפורמטים מרובים לניתוח.",
		"reportsContent":   "יש לך 5 דוחות מוכנים וזמינים לייצוא.",
		"settingsTitle":    "הגדרות",
		"settingsDesc":     "נהל את העדפות החשבון והאפשרויות שלך. התאם אישית את החוויה שלך כך שתתאים לצרכים שלך.",
		"settingsContent":  "הגדר התראות, אבטחה וערכות נושא.",
	},
}
