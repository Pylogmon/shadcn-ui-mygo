package main

type section struct {
	Title string
	Text  string
	Code  string
}

type page struct {
	Slug, Title, Description string
	Demo, DemoHeight         string
	Sections                 []section
	Packages                 []string
	Components               string
	Example                  string
}

const repository = "https://github.com/Pylogmon/shadcn-ui-mygo"
const module = "github.com/pylogmon/shadcn-ui-mygo"

var home = page{
	Title: "用 Go 构建原生界面", Description: "面向 MyGo 的 shadcn/ui 组件库。用 Go 组合表单、对话框、图表和聊天界面，并让它们共享一套主题。",
	Demo: "home", DemoHeight: "530",
}

var guides = []page{
	{
		Slug: "quickstart", Title: "快速开始", Description: "安装组件库，打开一个 MyGo 窗口，再用按钮更新你的应用状态。",
		Demo: "quickstart", DemoHeight: "210", Packages: []string{"control", "theme"}, Example: "quickstart",
		Sections: []section{
			{"安装", "使用 Go 1.27.3 或更新版本。在应用的 Go 模块中安装组件库。", "go get " + module + "@latest"},
			{"创建一个窗口", "将下面的代码保存为 main.go，执行 go mod tidy，再运行 go run .。", ""},
			{"管理状态", "将状态保存在 ui.Signal 中。输入控件读写这个信号，按钮通过 OnClick 处理动作。动态列表用 ui.For 和稳定的键保存焦点与编辑状态。", ""},
		},
	},
	{
		Slug: "theme", Title: "主题", Description: "从预设开始，用语义颜色和作用域主题统一应用外观。",
		Demo: "theme", DemoHeight: "270", Packages: []string{"theme", "fonts", "icons/material", "motion"}, Example: "consumer",
		Sections: []section{
			{"应用到窗口", "在窗口视图挂载时应用主题。将 Controller 放进信号并调用 BindController，即可切换浅色、深色或跟随系统。使用 style.Palette 中的语义颜色跟随主题。", `// In your window state:
appearance := ui.NewSignal(theme.Controller{Mode: theme.System, Preset: "blue"})

// In the window view:
theme.BindController(appearance)
ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill),
    style.Background(style.Palette.Background))`},
			{"设置局部外观", "用 theme.Scope 将预设限制在卡片或一组控件内。Preset 的第二个参数控制这个局部区域的明暗。", `tokens := theme.Preset("rose", theme.TokensOf().Dark)
theme.Scope(tokens).Children(func() {
    control.Button("Continue", control.ButtonProps{})
})`},
			{"字体、图标和动效", "用 fonts.Inter() 这类函数按需引入字体，调用 Register() 注册后，通过 theme.FontScope 指定正文或标题字体。需要完整字体目录时导入 pkg/fonts/all。Material Symbols 和动效分别在 pkg/icons/material 与 pkg/motion。", ""},
		},
	},
	{
		Slug: "desktop", Title: "桌面浮层", Description: "为 MyGo 原生窗口添加独立浮层，或使用操作系统的菜单。",
		Packages: []string{"desktop"}, Example: "native-popups",
		Sections: []section{
			{"绑定窗口", "在创建窗口后使用 desktop.NewHost(window)，把 Host 保存在窗口状态中。在视图开头调用 BindHost。支持 Host 的组件可传 nil 继承当前窗口的 Host，也可直接接收 Host。", `// After creating the window:
host = desktop.NewHost(window)

// At the top of the view:
desktop.BindHost(host)`},
			{"选择浮层类型", "desktop.Menu 使用独立的 MyGo Flyout，desktop.NativeMenu 使用系统菜单。Windows、macOS 和 Linux 的桌面窗口适配可从完整示例开始。网页演示使用 overlay 包的 InWindow 组件。", ""},
			{"选择器和导航", "桌面的 Select、Tooltip、Popover、日期选择器和导航菜单同样有 Host 版本。需要 NativeSelect 或系统菜单时，先确认目标平台支持所需能力。", ""},
		},
	},
}

var componentPages = []page{
	{
		Slug: "buttons", Title: "按钮", Description: "处理操作、呈现禁用和加载状态，或把相关操作排成一组。",
		Demo: "buttons", DemoHeight: "210", Packages: []string{"control"},
		Components: "Button · ButtonGroup",
		Sections: []section{
			{"用法", "通过 OnClick 处理动作。Variant 选择样式，Loading 禁止重复操作并显示加载指示。纯图标按钮应提供 Label。", `saved := ui.NewSignal(false)
control.Button("Save changes", control.ButtonProps{}).OnClick(func() {
    saved.Set(true)
})
control.Button("Reset", control.ButtonProps{Variant: control.Outline}).OnClick(func() {
    saved.Set(false)
})`},
		},
	},
	{
		Slug: "forms", Title: "表单与输入", Description: "把输入和应用状态绑定，并为字段添加标签、说明和错误反馈。",
		Demo: "forms", DemoHeight: "300", Packages: []string{"control"}, Example: "typed-input",
		Components: "Input · Textarea · Field · Label · InputGroup · InputOTP · NumberInput · DateInput · TimeInput · FileInput",
		Sections: []section{
			{"用法", "保留每个字段的值，交给相应的输入控件。用 Field 组合标题、说明和编辑器，校验后通过字段或控件的 Invalid 属性显示错误状态。", `name := ui.NewSignal("")
control.Field(control.FieldProps{Label: "Name", Description: "Shown on your profile."}, func() ui.Element {
    return control.Input(name, control.InputProps{Placeholder: "Ada Lovelace"})
})`},
			{"组织复杂表单", "用 InputGroup 放置前后缀或动作，用 FieldSet 组织一组字段。InputOTP 使用一个编辑器处理整段验证码，可通过 Groups 分组。需要数值或日期时，可直接绑定对应 Go 类型。", ""},
		},
	},
	{
		Slug: "choices", Title: "选择控件", Description: "收集布尔值、单选、多选或连续范围。",
		Demo: "choices", DemoHeight: "435", Packages: []string{"control", "desktop"}, Example: "select-composition",
		Components: "Checkbox · Switch · Toggle · ToggleGroup · RadioGroup · Select · NativeSelect · Combobox · MultiCombobox · Slider · RangeSlider · ColorPicker",
		Sections: []section{
			{"用法", "即时设置用 Switch，勾选或多选用 Checkbox。少量互斥选项可用 RadioGroup；较长的可搜索列表可用 Combobox。使用 Option.Value 作为稳定值，以 Label 呈现文字。", `enabled, framework := ui.NewSignal(true), ui.NewSignal("Go")
control.Switch(enabled, control.SwitchProps{Label: "Notifications"})
control.Select(framework, control.SelectProps{Label: "Language", Options: []control.Option{
    {Value: "Go", Label: "Go"},
    {Value: "Rust", Label: "Rust"},
}})`},
			{"范围和多个值", "Slider 写入单个数值；RangeSlider 绑定上下界；SliderValues 绑定多个点。对于可移除的多选项，使用 MultiCombobox。", ""},
		},
	},
	{
		Slug: "content", Title: "内容与反馈", Description: "组合卡片、内容行、提示和加载状态。",
		Demo: "content", DemoHeight: "530", Packages: []string{"display"},
		Components: "Card · Badge · Avatar · Item · Alert · Empty · Typography · Kbd · CodeBlock · Progress · Spinner · Skeleton",
		Sections: []section{
			{"用法", "CardWith 用槽位组织标题、操作、正文和页脚。在槽位回调中构建子组件，子组件会继承卡片表面与主题。", `display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
    Title: "Release notes",
    Action: func() { display.Badge("New", display.BadgeSoft) },
    Content: func() {
        display.Typography("Your team can now share presets.", display.Paragraph)
    },
})`},
			{"显示状态", "用 Alert 显示需要留意的消息，用 Empty 告知用户下一步，用 Progress 表示有界进度，加载期间可用 Spinner 或 Skeleton。CodeBlock 可显示并复制源码。", ""},
		},
	},
	{
		Slug: "data", Title: "图表与表格", Description: "在 MyGo 画布上展示数据。试着悬停图表，或聚焦后用方向键查看数据。",
		Demo: "data", DemoHeight: "360", Packages: []string{"display"}, Example: "chart-composition",
		Components: "Chart · ChartTooltip · ChartLegend · Table · DataTable",
		Sections: []section{
			{"绘制图表", "Chart 用 Labels 标记分类，Series 按相同顺序提供数值。Kind 支持柱状、折线、面积、饼、圆环、雷达和径向图。", `display.Chart(display.ChartProps{
    Kind: display.BarChart, Label: "Deployments",
    Labels: []string{"Mon", "Tue", "Wed"},
    Series: []display.ChartSeries{{Name: "Deployments", Values: []float64{10, 18, 13}}},
})`},
			{"选择表格 API", "静态数据可用 Table；自定义表头、单元格和页脚可用 TableWith。需要筛选、排序和分页时，使用 DataTable 并保留 DataTableState。", ""},
		},
	},
	{
		Slug: "layout", Title: "布局与日期", Description: "安排可展开内容、滚动区域和可调整面板，也可内嵌日期选择。",
		Demo: "layout", DemoHeight: "655", Packages: []string{"display", "desktop"}, Example: "date-composition",
		Components: "Accordion · Collapsible · ScrollArea · AspectRatio · Resizable · Separator · Calendar · DatePicker · Carousel · Direction",
		Sections: []section{
			{"布局", "用 Collapsible 保存独立的开合状态，用 Accordion 协调多段内容。Resizable 绑定两栏的 DIP 宽度；多个面板可用 ResizablePanelGroup 保存百分比布局。", `open := ui.NewSignal(false)
display.Collapsible("Details", open, func() {
    ui.Text("Project details")
})
display.Separator(false)`},
			{"日期与轮播", "内嵌 Calendar 可绑定储存 time.Time 的信号；需要范围、多个日期或不同历法时使用 CalendarWith。桌面弹出式日期选择器可用 desktop。Carousel 将当前页写回调用方状态。", ""},
		},
	},
	{
		Slug: "navigation", Title: "导航", Description: "组织标签页、路径、页码和侧栏。",
		Demo: "navigation", DemoHeight: "285", Packages: []string{"navigation", "desktop"}, Example: "sidebar-composition",
		Components: "Tabs · Breadcrumb · Pagination · NavigationMenu · Sidebar",
		Sections: []section{
			{"用法", "Tabs 接收当前标签页索引。为每个 TabItem 设置稳定的 Key。将分页状态与应用数据源一起保存，用 Pages 告诉组件总页数。", `tab, page := ui.NewSignal(0), ui.NewSignal(1)
navigation.Tabs(tab, navigation.TabsProps{Items: []navigation.TabItem{
    {Key: "account", Label: "Account"},
    {Key: "security", Label: "Security"},
}}, func(i int) {
    ui.Text([]string{"Account settings", "Security settings"}[i])
})
navigation.Pagination(page, navigation.PaginationProps{Pages: 5})`},
			{"接入路由", "使用 Breadcrumb 和导航菜单接入应用自己的路由。需要窗口边栏时，调用 SidebarWith 并保留 SidebarState 管理折叠状态。", ""},
		},
	},
	{
		Slug: "overlays", Title: "浮层与通知", Description: "在窗口内呈现提示、操作菜单、对话框与短暂通知。",
		Demo: "overlays", DemoHeight: "350", Packages: []string{"overlay", "desktop"}, Example: "native-popups",
		Components: "Dialog · AlertDialog · Sheet · Drawer · Popover · Tooltip · HoverCard · DropdownMenu · ContextMenu · Menubar · Command · Toast · Sonner",
		Sections: []section{
			{"用法", "把打开状态保存在调用方。在 Dialog 的内容中完成确认或保存。用 AlertDialog 呈现关键确认，用 Toast 给出简短反馈。", `open, name := ui.NewSignal(false), ui.NewSignal("")
control.Button("Rename", control.ButtonProps{}).OnClick(func() {
    open.Set(true)
})
overlay.Dialog(open, overlay.DialogProps{Title: "Rename project"}, func() {
    control.Input(name, control.InputProps{Label: "Project name"})
})`},
			{"选择容器", "浏览器示例使用 InWindowPopover 和 InWindowTooltip，浮层位于预览画布中。需要独立桌面浮层或系统菜单时，参见桌面浮层指南。", ""},
		},
	},
	{
		Slug: "conversation", Title: "对话界面", Description: "组合消息、气泡、附件与问卷，适用于聊天或带反馈的流程。",
		Demo: "conversation", DemoHeight: "425", Packages: []string{"conversation"}, Example: "questionnaire-inputs",
		Components: "Message · Bubble · Attachment · Marker · MessageScroller · Trace · Questionnaire",
		Sections: []section{
			{"组合消息", "Message 组织一条记录，Bubble 显示正文，Attachment 根据应用状态呈现文件、进度或错误。发送请求和上传由应用处理。", `conversation.Message(conversation.MessageProps{}, func() {
    conversation.Bubble(conversation.BubbleProps{}, func() {
        ui.Text("The build is ready for review.")
    })
    conversation.Attachment(conversation.AttachmentProps{
        Name: "build-report.pdf", SizeBytes: 86_400,
    })
})`},
			{"列表和流程", "长记录可使用 MessageScroller 管理可见行与滚动。用 Marker 标记时间或状态变化，用 Trace 展示步骤，用 QuestionnaireWith 组织多步提问与校验。", ""},
		},
	},
}
