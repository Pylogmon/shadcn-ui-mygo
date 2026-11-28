package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

type navigationMenuCompositionPreviewState struct {
	recipe, language string
	native           bool
	drafts           map[string]*navigationMenuCompositionDraft
}

type navigationMenuCompositionDraft struct {
	selected, side, align, openKey string
	offset                         float64
	ignoreDismissal                bool
	router                         *ui.Router
}

const sourceNavigationMenu = "source-navigation-menu"

var navigationMenuCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Navigation Menu demo (docs)"},
	{Value: "usage", Label: "Navigation Menu usage (docs)"},
	{Value: "link", Label: "Link Component (docs)"},
	{Value: "rtl", Label: "Translated Navigation Menu"},
	{Value: "create", Label: "Create: Navigation Menu"},
	{Value: "placement", Label: "Navigation panel placement"},
	{Value: "vertical", Label: "Vertical navigation menu"},
}

var navigationPanelSides = []control.Option{
	{Value: "bottom", Label: "Bottom"}, {Value: "top", Label: "Top"},
	{Value: "left", Label: "Left"}, {Value: "right", Label: "Right"},
	{Value: "inline-start", Label: "Inline Start"}, {Value: "inline-end", Label: "Inline End"},
}

var navigationPanelAlignments = []control.Option{
	{Value: "start", Label: "Start"}, {Value: "center", Label: "Center"}, {Value: "end", Label: "End"},
}

func (p *navigationMenuCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.drafts == nil {
		p.recipe, p.language, p.native = "demo", "ar", native
		p.drafts = make(map[string]*navigationMenuCompositionDraft)
	}
	if p.native != native {
		if host != nil {
			host.Close(sourceNavigationMenu + "-configuration")
			host.Close(sourceNavigationMenu + "-language")
			host.Close(sourceNavigationMenu + "-panel-side")
			host.Close(sourceNavigationMenu + "-panel-align")
			host.Close(sourceNavigationMenu + "-" + p.recipe)
		}
		p.native = native
		if native && p.recipe == "controlled" {
			p.recipe = "demo"
		}
	}
	recipes := navigationMenuCompositionRecipes
	if !p.native {
		recipes = append(recipes, control.Option{Value: "controlled", Label: "Controlled navigation panel"})
	}
	display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, "Navigation Menu compositions")}, display.CardSlots{
		Title: tr(c, "Navigation Menu compositions"),
		Content: func(child *ui.Context) {
			p.choose(child, host, "configuration", &p.recipe, "Navigation Menu configuration", recipes)
			if p.recipe == "rtl" {
				p.choose(child, host, "language", &p.language, "Navigation Menu language", statusLanguages())
			}
			p.draw(child, host)
		},
	})
}

func (p *navigationMenuCompositionPreviewState) choose(c *ui.Context, host *desktop.Host, key string, selected *string, label string, options []control.Option) {
	props := control.SelectProps{Label: tr(c, label), Options: localizedOptions(c, options)}
	if p.native {
		control.NativeSelect(c, selected, props)
	} else if _, err := desktop.Select(c, host, sourceNavigationMenu+"-"+key, selected, props); err != nil {
		ui.Text(c, err.Error()).Role(ui.RoleAlert)
	}
}

func (p *navigationMenuCompositionPreviewState) draw(c *ui.Context, host *desktop.Host) {
	draft := p.drafts[p.recipe]
	if draft == nil {
		router := ui.NewRouter("/")
		router.Transition = ui.TransitionNone
		draft = &navigationMenuCompositionDraft{router: router, side: "bottom", align: "start"}
		p.drafts[p.recipe] = draft
	}
	direction, language := c.Direction(), "en"
	if p.recipe == "rtl" {
		direction, language = childDirection(p.language), p.language
	}
	width, _ := c.Size()
	props := navigation.NavigationMenuProps{
		Label:    tr(c, "Source navigation links"),
		URL:      navigationSourceURL,
		Vertical: p.recipe == "vertical",
		NoLoop:   p.recipe == "vertical",
	}
	if p.recipe == "controlled" || props.Vertical {
		installation := navigation.NavItem{Key: "installation", Label: tr(c, "Installation")}
		if p.recipe == "controlled" {
			installation.KeepOpen = true
			installation.Description = tr(c, "Keeps the navigation panel open")
		}
		props.Items = []navigation.NavigationMenuItem{
			{Key: "guides", Label: tr(c, "Guides"), Width: 220, Links: []navigation.NavItem{installation}},
			{Key: "examples", Label: tr(c, "Examples"), Width: 220, Links: []navigation.NavItem{{Key: "tabs", Label: tr(c, "Tabs")}}},
		}
	} else {
		props.Items = navigationMenuSourceItems(p.recipe, language, width)
	}
	if p.recipe == "placement" && !p.native {
		p.choose(c, host, "panel-side", &draft.side, "Navigation panel side", navigationPanelSides)
		p.choose(c, host, "panel-align", &draft.align, "Navigation panel alignment", navigationPanelAlignments)
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			label := tr(c, "Alignment offset")
			ui.Text(c, label).AccessHidden(true)
			control.Slider(c, &draft.offset, control.SliderProps{Label: label, Min: -24, Max: 24, Step: 4}).MaxWidth(180)
		})
		props.Side, props.Align, props.AlignOffset = desktop.PopupSide(draft.side), desktop.PopupAlign(draft.align), float32(draft.offset)
	}
	if p.recipe == "controlled" {
		ui.Row(c).Gap(8).Wrap().Children(func() {
			for _, item := range []struct{ key, label string }{
				{"guides", "Open guides"}, {"examples", "Open examples"}, {"", "Close navigation panel"},
			} {
				if control.Button(c, tr(c, item.label), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Clicked() {
					draft.openKey = item.key
				}
			}
		})
		control.Checkbox(c, &draft.ignoreDismissal, tr(c, "Ignore menu dismissal"), control.CheckboxProps{})
		props.OpenKey = &draft.openKey
		props.OnOpenChange = func(next string, event *navigation.NavigationMenuOpenChange) {
			if next == "" && draft.ignoreDismissal {
				event.Cancel()
				return
			}
			draft.openKey = next
		}
	}
	ui.Column(c.Key(p.recipe)).FillWidth().MinWidth(0).Direction(direction).Children(func() {
		draft.router.View(c, func(_ *ui.Route) {
			var menu ui.Element
			if p.native {
				menu = navigation.NativeNavigationMenuWith(c, &draft.selected, props)
			} else {
				var err error
				menu, err = navigation.NavigationMenuWith(c, host, sourceNavigationMenu+"-"+p.recipe, &draft.selected, props)
				if err != nil {
					ui.Text(c, err.Error()).Role(ui.RoleAlert)
				}
			}
			menu.MinWidth(0)
			if props.Vertical {
				menu.AlignSelf(ui.Start)
			} else {
				menu.FillWidth().Wrap().Justify(ui.Center)
			}
			if draft.selected != "" && draft.router.Location() != "/" {
				label := tr(c, "Preview route: ") + draft.router.Location()
				ui.Text(c, label).FontSize(13).Role(ui.RoleStatus).Label(label)
			}
		}).Grow(0)
	})
}

var navigationSourceRoutes = map[string]string{
	"introduction":  "/docs",
	"installation":  "/docs/installation",
	"typography":    "/docs/primitives/typography",
	"alertDialog":   "/docs/primitives/alert-dialog",
	"hoverCard":     "/docs/primitives/hover-card",
	"progress":      "/docs/primitives/progress",
	"scrollArea":    "/docs/primitives/scroll-area",
	"tabs":          "/docs/primitives/tabs",
	"tooltip":       "/docs/primitives/tooltip",
	"backlog":       "#",
	"toDo":          "#",
	"done":          "#",
	"documentation": "/docs",
}

func navigationSourceURL(key string) string { return navigationSourceRoutes[key] }

func navigationMenuSourceItems(recipe, language string, width float32) []navigation.NavigationMenuItem {
	switch recipe {
	case "usage", "placement":
		return []navigation.NavigationMenuItem{{Key: "item", Label: "Item One", Width: 200, Links: []navigation.NavItem{{Key: "link", Label: "Link"}}}}
	case "link":
		return []navigation.NavigationMenuItem{{Key: "documentation", Label: "Documentation"}}
	}
	text := navigationSourceText[language]
	rows := func(keys ...string) []navigation.NavItem {
		items := make([]navigation.NavItem, 0, len(keys))
		for _, key := range keys {
			items = append(items, navigation.NavItem{Key: key, Label: text[key], Description: text[key+"Desc"]})
		}
		return items
	}
	icons := rows("backlog", "toDo", "done")
	icons[0].Icon, icons[1].Icon, icons[2].Icon = outlined.Error(), outlined.Pending(), outlined.CheckCircle()
	documentation := text["docs"]
	if recipe == "create" {
		documentation = "Documentation"
		for i := range icons {
			icons[i].Icon = outlined.Error()
		}
	}
	items := []navigation.NavigationMenuItem{
		{Key: "getting-started", Label: text["gettingStarted"], Width: 384, Links: rows("introduction", "installation", "typography")},
	}
	if recipe == "create" || width >= 768 {
		panelWidth, columns := float32(400), 1
		if width >= 1024 {
			panelWidth, columns = 600, 2
		} else if width >= 768 {
			panelWidth, columns = 500, 2
		}
		items = append(items, navigation.NavigationMenuItem{
			Key: "components", Label: text["components"], Width: panelWidth, Columns: columns,
			Links: rows("alertDialog", "hoverCard", "progress", "scrollArea", "tabs", "tooltip"),
		})
	}
	return append(items,
		navigation.NavigationMenuItem{Key: "icons", Label: text["withIcon"], Width: 200, Links: icons},
		navigation.NavigationMenuItem{Key: "documentation", Label: documentation},
	)
}

var navigationSourceText = map[string]map[string]string{
	"en": {
		"gettingStarted":   "Getting started",
		"introduction":     "Introduction",
		"introductionDesc": "Re-usable components built with Tailwind CSS.",
		"installation":     "Installation",
		"installationDesc": "How to install dependencies and structure your app.",
		"typography":       "Typography",
		"typographyDesc":   "Styles for headings, paragraphs, lists...etc",
		"components":       "Components",
		"alertDialog":      "Alert Dialog",
		"alertDialogDesc":  "A modal dialog that interrupts the user with important content and expects a response.",
		"hoverCard":        "Hover Card",
		"hoverCardDesc":    "For sighted users to preview content available behind a link.",
		"progress":         "Progress",
		"progressDesc":     "Displays an indicator showing the completion progress of a task, typically displayed as a progress bar.",
		"scrollArea":       "Scroll-area",
		"scrollAreaDesc":   "Visually or semantically separates content.",
		"tabs":             "Tabs",
		"tabsDesc":         "A set of layered sections of content—known as tab panels—that are displayed one at a time.",
		"tooltip":          "Tooltip",
		"tooltipDesc":      "A popup that displays information related to an element when the element receives keyboard focus or the mouse hovers over it.",
		"withIcon":         "With Icon",
		"backlog":          "Backlog",
		"toDo":             "To Do",
		"done":             "Done",
		"docs":             "Docs",
	},
	"ar": {
		"gettingStarted":   "البدء",
		"introduction":     "مقدمة",
		"introductionDesc": "مكونات قابلة لإعادة الاستخدام مبنية باستخدام Tailwind CSS.",
		"installation":     "التثبيت",
		"installationDesc": "كيفية تثبيت التبعيات وتنظيم تطبيقك.",
		"typography":       "الطباعة",
		"typographyDesc":   "أنماط للعناوين والفقرات والقوائم...إلخ",
		"components":       "المكونات",
		"alertDialog":      "حوار التنبيه",
		"alertDialogDesc":  "حوار نافذة يقطع المستخدم بمحتوى مهم ويتوقع استجابة.",
		"hoverCard":        "بطاقة التحويم",
		"hoverCardDesc":    "للمستخدمين المبصرين لمعاينة المحتوى المتاح خلف الرابط.",
		"progress":         "التقدم",
		"progressDesc":     "يعرض مؤشرًا يوضح تقدم إتمام المهمة، عادةً يتم عرضه كشريط تقدم.",
		"scrollArea":       "منطقة التمرير",
		"scrollAreaDesc":   "يفصل المحتوى بصريًا أو دلاليًا.",
		"tabs":             "التبويبات",
		"tabsDesc":         "مجموعة من أقسام المحتوى المتعددة الطبقات—المعروفة بألواح التبويب—التي يتم عرضها واحدة في كل مرة.",
		"tooltip":          "تلميح",
		"tooltipDesc":      "نافذة منبثقة تعرض معلومات متعلقة بعنصر عندما يتلقى العنصر التركيز على لوحة المفاتيح أو عند تحويم الماوس فوقه.",
		"withIcon":         "مع أيقونة",
		"backlog":          "قائمة الانتظار",
		"toDo":             "المهام",
		"done":             "منجز",
		"docs":             "الوثائق",
	},
	"he": {
		"gettingStarted":   "התחלה",
		"introduction":     "הקדמה",
		"introductionDesc": "רכיבים לשימוש חוזר שנבנו עם Tailwind CSS.",
		"installation":     "התקנה",
		"installationDesc": "כיצד להתקין תלויות ולבנות את האפליקציה שלך.",
		"typography":       "טיפוגרפיה",
		"typographyDesc":   "סגנונות לכותרות, פסקאות, רשימות...וכו'",
		"components":       "רכיבים",
		"alertDialog":      "דיאלוג התראה",
		"alertDialogDesc":  "דיאלוג מודאלי שמפריע למשתמש עם תוכן חשוב ומצפה לתגובה.",
		"hoverCard":        "כרטיס ריחוף",
		"hoverCardDesc":    "למשתמשים רואים כדי להציג תצוגה מקדימה של תוכן זמין מאחורי קישור.",
		"progress":         "התקדמות",
		"progressDesc":     "מציג אינדיקטור המציג את התקדמות ההשלמה של משימה, בדרך כלל מוצג כסרגל התקדמות.",
		"scrollArea":       "אזור גלילה",
		"scrollAreaDesc":   "מפריד תוכן חזותית או סמנטית.",
		"tabs":             "כרטיסיות",
		"tabsDesc":         "קבוצה של חלקי תוכן מרובדים—המכונים לוחות כרטיסיות—המוצגים אחד בכל פעם.",
		"tooltip":          "טולטיפ",
		"tooltipDesc":      "חלון קופץ המציג מידע הקשור לאלמנט כאשר האלמנט מקבל מיקוד מקלדת או כאשר העכבר מרחף מעליו.",
		"withIcon":         "עם אייקון",
		"backlog":          "רשימת המתנה",
		"toDo":             "לעשות",
		"done":             "הושלם",
		"docs":             "תיעוד",
	},
}
