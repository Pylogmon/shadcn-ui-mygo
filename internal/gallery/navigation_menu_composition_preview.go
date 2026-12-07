package gallery

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
)

type navigationMenuCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*navigationMenuCompositionDraft
	mount  uint64
}

type navigationMenuCompositionDraft struct {
	selected, openKey *ui.Signal[string]
	side, align       *ui.Signal[string]
	offset            *ui.Signal[float64]
	ignoreDismissal   *ui.Signal[bool]
	router            *ui.Router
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

func (p *navigationMenuCompositionPreviewState) view(host *desktop.Host, native bool, source ...func() bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*navigationMenuCompositionDraft)
	}
	readNative := func() bool {
		if len(source) > 0 && source[0] != nil {
			return source[0]()
		}
		return native
	}
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Navigation Menu compositions")}, display.CardSlots{
		Title: tr("Navigation Menu compositions"),
		Content: func() {
			ui.DynamicOn(readNative, func(useNative bool) {
				recipes := navigationMenuCompositionRecipes
				if !useNative {
					recipes = append(append([]control.Option(nil), recipes...), control.Option{Value: "controlled", Label: "Controlled navigation panel"})
				} else if signalField(&p.recipe).Peek() == "controlled" {
					p.recipe.Set("demo")
				}
				p.sourceRecipePicker.content(host, useNative, sourceNavigationMenu, "Navigation Menu configuration",
					"Navigation Menu language", recipes, func() { p.draw(host, useNative) })
			})
		},
	})
}

func (p *navigationMenuCompositionPreviewState) choose(host *desktop.Host, key string, selected *ui.Signal[string], label string, options []control.Option) {
	props := control.SelectProps{Label: tr(label), Options: localizedOptions(options)}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if p.native {
		control.NativeSelect(selected, props)
	} else if _, err := previewSelect(host, sourceNavigationMenu+"-"+key, selected, props); err != nil {
		ui.Text(err.Error()).Role(ui.RoleAlert)
	}
}

func (p *navigationMenuCompositionPreviewState) draw(host *desktop.Host, native bool) {
	c := ui.Current()
	draft := p.drafts[signalField(&p.recipe).Get()]
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if draft == nil {
		router := ui.NewRouter("/")
		router.Transition = ui.PageNone
		draft = &navigationMenuCompositionDraft{router: router, side: ui.NewSignal("bottom"), align: ui.NewSignal("start")}
		p.drafts[p.recipe.Get()] = draft
	}
	direction, language := c.Direction(), "en"
	if signalField(&p.recipe).Get() == "rtl" {
		direction, language = childDirection(signalField(&p.language).Get()), signalField(&p.language).Get()
	}
	recipe := p.recipe.Get()
	props := navigation.NavigationMenuProps{
		Label:    tr("Source navigation links"),
		URL:      navigationSourceURL,
		Router:   draft.router,
		Vertical: signalField(&p.recipe).Get() == "vertical",
		NoLoop:   signalField(&p.recipe).Get() == "vertical",
	}
	if signalField(&p.recipe).Get() == "controlled" || props.Vertical {
		installation := navigation.NavItem{Key: "installation", Label: tr("Installation")}
		if signalField(&p.recipe).Get() == "controlled" {
			installation.KeepOpen = true
			installation.Description = tr("Keeps the navigation panel open")
		}
		props.Items = []navigation.NavigationMenuItem{
			{Key: "guides", Label: tr("Guides"), Width: 220, Links: []navigation.NavItem{installation}},
			{Key: "examples", Label: tr("Examples"), Width: 220, Links: []navigation.NavItem{{Key: "tabs", Label: tr("Tabs")}}},
		}
	}
	if recipe == "placement" && !native {
		p.choose(host, "panel-side", signalField(&draft.side), "Navigation panel side", navigationPanelSides)
		p.choose(host, "panel-align", signalField(&draft.align), "Navigation panel alignment", navigationPanelAlignments)
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			label := tr("Alignment offset")
			ui.Text(label).AccessHidden(true)
			control.Slider(signalField(&draft.offset), control.SliderProps{Label: label, Min: -24, Max: 24, Step: 4}).Style(s.MaxWidth(180))
		})
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if signalField(&p.recipe).Get() == "controlled" {
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			for _, item := range []struct{ key, label string }{
				{"guides", "Open guides"}, {"examples", "Open examples"}, {"", "Close navigation panel"},
			} {
				control.Button(tr(item.label), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
					signalField(&draft.openKey).Set(item.key)
				})
			}
		})
		control.Checkbox(signalField(&draft.ignoreDismissal), tr("Ignore menu dismissal"), control.CheckboxProps{})
		props.OpenKey = signalField(&draft.openKey)
		props.OnOpenChange = func(next string, event *navigation.NavigationMenuOpenChange) {
			if next == "" && signalField(&draft.ignoreDismissal).Get() {
				event.Cancel()
				return
			}
			signalField(&draft.openKey).Set(next)
		}
	}
	ui.Column().Key(recipe).Style(s.Width(s.Fill), s.MinWidth(0)).Direction(direction).Children(func() {
		type navigationLayout struct {
			width  float32
			side   desktop.PopupSide
			align  desktop.PopupAlign
			offset float32
		}
		ui.DynamicOn(func() navigationLayout {
			var value navigationLayout
			if len(props.Items) == 0 {
				switch width := c.Size().Get().Width; {
				case width >= 1024:
					value.width = 1024
				case width >= 768:
					value.width = 768
				}
			}
			if recipe == "placement" && !native {
				value.side = desktop.PopupSide(signalField(&draft.side).Get())
				value.align = desktop.PopupAlign(signalField(&draft.align).Get())
				value.offset = float32(signalField(&draft.offset).Get())
			}
			return value
		}, func(layout navigationLayout) {
			resolved := props
			if len(resolved.Items) == 0 {
				resolved.Items = navigationMenuSourceItems(recipe, language, layout.width)
			}
			resolved.Side, resolved.Align, resolved.AlignOffset = layout.side, layout.align, layout.offset
			var menu ui.Element
			if native {
				menu = navigation.NativeNavigationMenuWith(signalField(&draft.selected), resolved)
			} else {
				key := sourceNavigationMenu + "-" + recipe
				if recipe != "controlled" {
					p.mount++
					key += "-" + strconv.FormatUint(p.mount, 10)
				}
				var err error
				menu, err = navigation.NavigationMenuWith(host, key, signalField(&draft.selected), resolved)
				if err != nil {
					ui.Text(err.Error()).Role(ui.RoleAlert)
				}
			}
			menu.Style(s.MinWidth(0))
			if resolved.Vertical {
				menu.Style(s.AlignSelf(s.Start))
			} else {
				menu.Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.Center))
			}
		})
		label := func() string { return tr("Preview route: ") + draft.router.Location() }
		ui.Show(func() bool { return signalField(&draft.selected).Get() != "" && draft.router.Location() != "/" }, func() {
			ui.Text(label).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(label)
		})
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
