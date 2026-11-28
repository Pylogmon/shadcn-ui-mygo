# shadcn/ui for Native Go

基于 [MyGo](https://github.com/egoist/mygo) 的原生 Go UI Kit，移植 shadcn/ui 的组件和设计系统。采用 Go UI 树和 GPU 渲染，可组合、可主题化。

**组件实现阶段已收尾，正在做发布前验收。** 固定清单的 66 个组件都有可搜索直达的 Gallery 示例。Gallery 已通过 macOS、Windows 和 Linux 的原生窗口启动及缩窗检查。 [实施阶段](docs/implementation.md) · [已知差异](docs/parity.md)

Gallery 参考 [shadcn/create](https://ui.shadcn.com/create)：紧凑配置面板搭配独立实时预览，支持基础色、强调色、图表色、字体、圆角、外观、严格预设导入导出与撤销重做。默认菜单使用 shadcn Flyout，可切换系统原生样式。

Gallery 支持中文和英文，点击顶部的「中文」／「English」切换，语言偏好会保留到下次启动。搜索同时接受中文名称与英文组件名；切换语言会保留当前页面、设计配置和输入草稿。也可使用 `go run ./cmd/gallery -lang zh-Hans` 启动中文界面，或添加 `-lang en` 使用英文；截图命令同样支持 `-lang`。

普通启动时，Gallery 会从系统配置目录下的 `shadcn-ui-mygo/gallery.json` 恢复上次的设计配置，包括浅色、深色或跟随系统的选择。撤销、重做和重置都会保存当前配置。配置无法读取时会显示提示并使用默认设计，可以通过一次设计更改或点击「重置」恢复保存。`-dark`、`-preset` 和 `-snapshot` 使用本次运行的独立配置。

需要 Go 1.27.3 或更新版本。

```sh
make test       # 原生交互和模型测试
make vet
make run        # 原生 Gallery
go run ./cmd/gallery -verify-window -lang en  # 实窗启动、缩窗和退出检查
make snapshots  # 浅色、深色和主题页 PNG，输出 artifacts/
make build     # CGO_ENABLED=0 构建
make app       # macOS .app 输出 build/Shadcn Gallery.app
make popups-app # 小窗口对照：菜单、Popover、日期与悬停组件对
make charts-app # 自由组合图表：build/Shadcn Charts.app
make cartesian-app # 30个Cartesian源例：build/Shadcn Cartesian.app
make catalog-app # Chart70例、文档及Create预览：build/Shadcn Catalogue.app
make icons-app # Material Symbols 图标浏览：build/Shadcn Symbols.app
make verify-consumer # 空缓存、无replace的外部消费者和模块ZIP验收
```

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/pylogmon/shadcn-ui-mygo/pkg/control"
    "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var appearance theme.Controller // 默认跟随系统
var enabled bool

func view(c *ui.Context) {
    appearance.Apply(c)
    ui.Column(c).Padding(24).Gap(12).Children(func() {
        control.Button(c, "Save changes", control.ButtonProps{})
        control.Switch(c, &enabled, control.SwitchProps{Label: "Notifications"})
    })
}
```

| 模块 | 内容 |
| --- | --- |
| `pkg/theme` | 语义颜色、OKLCH、官方主题与色阶、作用域主题、浅/深/系统模式、偏好存储 |
| `pkg/fonts` / `pkg/fonts/all` | Create 的 26 族离线字体、按需函数、独立全量目录与显式原生注册 |
| `pkg/motion` | 交互过渡、浮层动画、减少动态效果支持 |
| `pkg/control` | 按钮、输入、选择、表单、OTP、开关、单值/范围/多拇指滑块 |
| `pkg/display` | 卡片、排版、日历、数据表、图表、代码块、可折叠/多面板布局与反馈 |
| `pkg/overlay` | 对话框、抽屉、菜单、命令、提示、通知 |
| `pkg/navigation` | 标签页、面包屑、分页、独立富内容导航面板/系统路由菜单、侧栏 |
| `pkg/desktop` | 成对桌面组件：Menu / NativeMenu、DropdownMenu、ContextMenu、Menubar、Popover、Select、日期、Tooltip、HoverCard；独立 Flyout 与系统样式 |
| `pkg/conversation` | 附件、消息、虚拟滚动、标记、Trace、多步问卷 |
| `internal/gallery` | 原生演示与集成验收 |

组件使用调用方持有的状态；在动态列表中使用稳定的 `c.Key(id)`。颜色通过 `theme.TokensOf(c)` 获取，局部完整主题使用 `theme.Scope(c, tokens).Children(...)`，不会影响其他窗口。

桌面弹出组件显式使用 `desktop.NewHost(parentWindow)`。`Menu` 使用统一 shadcn 样式的独立 Flyout；`NativeMenu` 使用系统菜单。没有 Host 时不会默默退回父窗口内绘制。窗口内旧组件以 `InWindow*` 明确命名；API、平台范围与迁移说明见 [原生浮层适配](docs/native-adaptation.md)，完整示例见 [native-popups](examples/native-popups/main.go)。

窗口可在 view 开头通过 `desktop.BindHost(c, host)` 绑定 Host，随后 Select、Tooltip、Menu 等传 nil 即继承；显式 Host 仍优先。Button、Select 和 NumberInput 支持主题字号、系统文字缩放及 `FontSize` 局部覆盖；数字输入还可用 `Stepper` 启用图标步进按钮。直接运行 [通用控件示例](examples/control-capabilities/README.md)，完整规则见 [控件字号与窗口上下文](docs/control-capabilities.md)。

Gallery 的 Navigation 页展示菜单栏、可切换尺寸的导航内容面板和响应式侧栏，Forms 页展示范围/多拇指滑块，Data 页包含保留状态的折叠内容和嵌套可调整面板。导航面板的子 Context、路由回传和 Tab 边界用法见 [导航 API](docs/navigation.md)。
在 Gallery 搜索 **Navigation Menu** 可试用 5 个上游配置。独立 Flyout 和系统菜单里的链接都可以跳转至预览内的路由。[导航菜单示例](docs/navigation.md)
搜索 **Breadcrumb** 或 **Pagination** 可试用 20 个面包屑与分页示例，包括从右向左的布局、可回退的页码链接和每页行数选择。[面包屑与分页](docs/navigation.md#面包屑与分页)
搜索 **Spinner** 或 **Skeleton** 可试用 27 个加载示例，包括自定义图形、按钮与输入组合，以及不同比例的卡片占位。[加载指示](docs/loading.md)
搜索 **Progress** 或 **Separator** 可试用 19 个上游示例，包括进度动画、文件上传列表、竖直分隔线和从右向左的布局。[进度条 API](docs/loading.md#进度条)

Forms 页也包含 [原生文本输入](docs/text-input.md)、[可调整高度的 Textarea](docs/textarea.md)、[分组 OTP](docs/input-otp.md) 与 [三态/单多选控件](docs/choices.md)。Bio 草稿和高度、验证码与选择状态跨页保留；Navigation 页的面包屑可切换独立 Flyout／系统菜单，并展示有界的大页数分页。
数值、日期、时间和系统文件选择可直接绑定应用模型，见[类型化输入](docs/typed-input.md)；运行 `go run ./examples/typed-input` 或 `make inputs-app`。
参考色块式[颜色选择组件](docs/color-picker.md)支持预设颜色、可选 MyGo 选色面板及方形／圆形／圆角方形；Gallery 搜索 `ColorPicker`，或运行 `go run ./examples/color-picker`。
在 Gallery 搜索 **Calendar** 或「日历组合」可试用 27 个日期配置，包括波斯历、日期范围、预订价格、原生时间字段和独立日期选择器。可编辑日期见 [历法与日期输入](docs/date-input.md)，也可运行 `go run ./examples/date-composition`。
搜索 **Date Picker** 或「日期选择器」可试用 9 个指南配置，包括范围调整、可编辑日期、自然语言、出生日期和英阿希布局。 [日期选择器用法](docs/date-input.md#gallery-上游示例)
Gallery 的整卡单选、进度标签与数值、灰度头像及 Skeleton 表单/表格见[组合示例](examples/gallery-recipes/README.md)。
独立展开布局、文件树、Radius输入和FAQ组合见 [Disclosure API](docs/disclosure-composition.md)；Data页的17个[源配置](examples/disclosure-composition/README.md)保留真实输入、同组键盘导航和跨页草稿。
Forms 页还提供可保存的预约表单。搜索 **InputGroup** 或「输入组组合」可试用 22 个配置，包括四种附加区位置、输入框内菜单、自动增高文本框和代码编辑器。编辑状态跨页保留。[Input Group](docs/input-group.md)

在 Data 页搜索 **Avatar** 或 **头像组合** 可试用 18 个头像配置，包括状态角标、首字母、头像组、个人菜单和团队邀请。对应 API 见 [Avatar](docs/avatar.md) 与 [Card 槽位](docs/card.md)。
Table composition 展示真实单元格选择、状态菜单、可编辑备注、稳定键重排、页脚总额与空表；窄窗口可横向滚动，状态和动作菜单跟随全局 Flyout／系统菜单选择。
搜索 **Table** 或 **表格** 可试用 12 个上游配置，包括发票页脚、翻译 RTL、行菜单、负责人下拉选择和数量编辑。[Table 示例](docs/table.md#gallery-上游示例)
搜索 **Resizable** 或 **可调整面板组合** 可试用 10 个上游配置，包括横向、纵向、嵌套面板和实时百分比。[Resizable](docs/resizable.md)
Cards 页提供 [Card 源组合](examples/card-composition/README.md)：尺寸、间距、边框、原图、独立登录草稿、会议笔记、条款滚动及 RTL；保留原有账号和偏好卡片。
同页的 [Payments 示例](examples/payments/README.md) 提供邮件过滤/排序、列显隐、当前页混合选择、分页及确认后的 ID 复制，状态跨页保留。

Content & feedback 页展示 [Badge](docs/badge.md)、[Item](docs/item.md)、[Alert/Empty](docs/status-surfaces.md) 的组合示例，包含真实原生按钮/链接、独立主动作、通知操作和空状态表单。
其中 [Alert／Empty 源组合](examples/status-composition/README.md) 提供20种通知与13种空状态配置，包含内联链接、明暗 amber 色、真实头像、404搜索和翻译RTL。
同页的 [Item 源组合](examples/item-composition/README.md) 提供35个配置，包含三尺寸／三变体、独立动作、音乐／模型原图、分组分隔、Header／Footer和成员菜单。
该页的 [Badge 源组合](examples/badge-composition/README.md) 提供14个配置，保留六变体、双侧图标、Spinner、真实原生链接、完整长文本横滚、自定义明暗颜色及翻译RTL。
Badge 的[主要、描边、柔和、链接和幽灵变体](docs/badge.md)与按钮一致，可通过 `BadgeProps.Color` 自定义颜色；nil 保留主题外观。原 BadgeDestructive 用法迁移为 BadgeSoft 并显式传入主题危险色。

Text & layout 页集中展示 [Typography/Kbd](docs/typography.md)、[CodeBlock](docs/code-block.md)、[Spinner/Skeleton](docs/loading.md) 与 [ScrollArea/AspectRatio](docs/scroll-area.md)。文章详情、确认后的复制反馈、加载暂停和滚动定位均可交互；滚动条统一使用 MyGo，代码 Buffer、输入草稿与滚动位置跨页保留。通过 Search 输入组件名，或运行 `go run ./cmd/gallery -page text-layout` 可直接进入。
搜索 **Scroll Area** 或 **Aspect Ratio** 可直达 15 个上游配置，包括横向照片、可用键盘滚动的标签列表和四种图片比例。
搜索 **Typography** 或「排版组合」可直达 15 个上游示例，包括英阿希三语文章、四级标题、行内代码和按文字分配列宽的表格。 [排版示例](docs/typography.md)
搜索 **Code Block** 或「代码块组合」可直达 56 个配置，包括 26 个指南配置和 30 个 Create 专页示例。可试用带颜色的终端日志、差异、文件导出、流式 Markdown 和代码对话框。 [代码块示例](docs/code-block.md)
搜索 **Direction** 或「文字方向」可试用英、阿、希三语登录卡，以及实时显示方向的原生弹层。 [文字方向](docs/direction.md)
该页的 [Kbd 源组合](examples/kbd-composition/README.md) 提供17个配置，包含静态修饰键／图标、真实按钮和输入框、独立富Tooltip及翻译RTL；键帽本身不安装快捷键。

响应式导航布局见 [Sidebar](docs/sidebar.md)；对话框焦点、固定页脚与抽屉吸附手势见 [Modal API](docs/modals.md)。
在 Gallery 搜索 **Sidebar** 或「侧栏组合」可试用 19 个配置，包括工作区切换、分组操作、图标折叠和移动面板。 [侧栏示例](docs/sidebar.md)
命令面板的虚拟列表、过滤、快捷键与自定义内容见 [Command](docs/command.md)。
在 Gallery 搜索 **Command** 或 **命令面板** 可试用 12 个配置，包括原生搜索、23 项虚拟列表和英阿希三语。[命令面板示例](docs/command.md#gallery-命令面板)
选值/搜索文本分离、可清除单选、多选标签、对象值与独立组合槽位见[Combobox](docs/combobox.md)。
越出父窗口的真实搜索编辑器使用 [`desktop.Combobox` / `NativeCombobox`](docs/combobox-hosted.md)，支持分组网格。使用 `With` 版本可组合富内容和虚拟列表。运行 [独立窗口示例](examples/desktop-combobox/README.md) 或 `make comboboxes-app` 试用。
Field 的多条错误、自定义原生正文与实际编辑器关联见 [Field errors 示例](examples/field-errors/README.md)。
独立 Label、Content、前置说明、整卡选择和 Legend/Separator 见 [Field 组合 API](docs/field-composition.md)；Forms 页提供13个文档示例和 Create 10 分区的[可操作组合](examples/field-composition/README.md)。
多项可见布局、独立轮播控件、吸附位置、应用控制器与原生编辑内容见[Carousel](docs/carousel.md)。
Gallery的Data & display页可切换Carousel布局、间距、循环和项目顺序，编辑卡片备注，并试用垂直/RTL导航。
Forms & controls页已接入框架搜索、国家分组/城市描述过滤、Office弹层搜索、多选技术标签与表单状态示例。
搜索 **Native Select** 或 **原生下拉选择** 可试用 12 个上游配置，包括系统分组菜单、禁用、错误状态、字段说明和 RTL。[Native Select 示例](docs/select.md#native-select-gallery)
同页可切换 [ButtonGroup 的13种组合](examples/control-compounds/README.md)，Data页提供同模块的Avatar下拉菜单；组内编辑与菜单动作随全局Flyout／Native模式切换。
Forms 页的 [Button 源组合](examples/button-composition/README.md) 提供20个配置，包含四尺寸／六变体矩阵、左右图标、独立原生链接、禁用／加载／Invalid、圆角与翻译RTL。
Button 的[主要、描边、柔和、链接和幽灵变体](docs/button.md)可通过 `ButtonProps.Color` 自定义颜色；nil 使用主题配色。原 Destructive 用法迁移为 Soft 并显式传入主题危险色。彩色小字已支持按实际 Sidebar/Card/Popover 表面校正；独立 SidebarMenuButton 与 MangGo 侧栏/底部状态用法见 [可读彩色文字](docs/readable-color.md)。
同页的 [Switch 源组合](examples/switch-composition/README.md) 提供12个配置，保留两尺寸、前置说明、整卡选择、禁用／错误状态和译文，操作真实原生Switch。
该页的 [Checkbox 源组合](examples/checkbox-composition/README.md) 提供15个配置，包含独立默认值、描述／整卡、分组、禁用／错误、真实表格选择和RTL；表格全选保持源布尔规则。
同页的 [RadioGroup 源组合](examples/radio-composition/README.md) 提供13个配置，包含原生键盘互斥、整卡计划、价格／Fieldset、两列网格、单项／整组禁用、错误与翻译RTL。
同页的 [Textarea 源组合](examples/textarea-composition/README.md) 提供11个配置，保留原生多行编辑、说明前后顺序、固定行数、禁用／错误、真实发送按钮与独立本地草稿。
同页的 [Input 源组合](examples/input-composition/README.md) 提供25个配置，包含密码、字段／表单、分组与选择器、原生数值／日期／时间／文件输入；数字空值与0独立，表单动作保存在应用内存。
同页的 [Label 源组合](examples/label-composition/README.md) 提供9个配置，包含独立标签、真实Checkbox／Input／Textarea关联、禁用与RTL，以及完整关联Field付款表单。
同页的 [Input OTP 源组合](examples/otp-composition/README.md) 提供18个配置，保留不同默认值、ASCII模式、原生编辑／选区／粘贴／撤销、两种尺寸的验证表单与本地动作。
同页的 [Slider 源组合](examples/slider-composition/README.md) 提供13个配置，包含单值、范围、多拇指、垂直双滑块、受控温度读数、禁用与RTL，均操作实际原生thumb。
同页的 [Select 源组合](examples/select-composition/README.md) 提供22个配置，保留分组／时区、100项、多选、富计划内容、逐项对齐、六侧与Dialog；源列表使用完整同窗Select，配置菜单随Flyout／Native设置切换。
Navigation页的 [Tabs 源组合](examples/tabs-composition/README.md) 提供20个配置，包含完整Dashboard内容、两种样式、垂直／图标／禁用、双Root对照及真实header输入、动作和双路菜单。

Gallery 搜索固定清单中的任一组件名称，会直达它的示例区。轮播打开交互演示，图表打开样例目录，组合框定位到可编辑的框架选择器。同页搜索也能重新定位，随后可正常滚动和编辑，跨页草稿保留。模糊关键词也可用于查找所属页面。
该页还可配置Combobox定位/RTL/高亮，试用对象多选表单、Dialog内搜索、Grid及100项滚动窗口。
通知的应用队列、六位置堆叠、loading更新、可阻止关闭的动作、原生滑动及完整自定义正文见 [Toast/Sonner](docs/toast.md)。
在 Gallery 搜索 **Toast** 或 **Sonner** 可试用 15 个上游配置，包括撤销、异步更新和六种位置。[通知示例](docs/toast.md#gallery-通知示例)
Overlays 页的 [Popover／HoverCard 源组合](examples/popup-composition/README.md) 提供12个配置：独立窗口表单、对齐和逻辑侧、Dialog内弹层、延迟预览及翻译RTL。
同页的 [Dialog 源组合](examples/dialog-composition/README.md) 提供12个配置，包含真实Profile编辑、两种无关闭按钮契约、固定页脚／完整滚动内容，以及四面板Chat Settings、菜单、Tooltip和Kbd。
搜索 **Alert Dialog** 或 **Sheet** 可试用 22 个上游配置，包括嵌套确认框、三语方向、自带表单的侧边面板和固定页脚。[确认对话框与侧边面板](docs/modals.md#gallery-确认对话框与侧边面板)
搜索 **Drawer** 或 **抽屉** 可试用 16 个上游配置，包括配送选择、四边位置、吸附点、多层嵌套和响应式表单。[抽屉示例](docs/modals.md#gallery-抽屉)
同页的 [Dropdown Menu 源组合](examples/dropdown-composition/README.md) 提供27个配置：嵌套动作、带图标的勾选／单选、独立组与行缩进、头像、六侧、Dialog及翻译RTL，随全局 Flyout／Native 模式切换。
Navigation 页的 [Context Menu 源组合](examples/context-menu-composition/README.md) 提供22个配置，可通过右键／菜单键操作，包含分组状态、逐项宽度的子菜单、六侧、Dialog、独立缩进与翻译RTL。
同页的 [Menubar 源组合](examples/menubar-composition/README.md) 用15个配置保留6份文档与12个Create分区：完整File／Edit／View／Profiles、格式／插入动作、独立状态与双路菜单。
可组合的原生文字扫光、颜色与字体传递见 [Shimmer](docs/shimmer.md)。
独立正文/标题字体、局部作用域和 styled Flyout 传递见 [字体角色](docs/font-roles.md)。
可分发的字体文件、许可、按需/全量注册与固定来源见 [Create 字体包](pkg/fonts/README.md)。
Persian 日历示例另提供显式可选的 `fonts.Vazirmatn()`，保持原示例字体及应用字体作用域。
Gallery 的 Font/Heading 可分别选择 26 族字体，默认 Inter/继承；旧预设仍可导入，选择和作用域见 [Gallery 字体](examples/font-gallery/README.md)。
静态共享列组合与原生虚拟表格见 [Table](docs/table.md)。
在 Gallery 搜索 **Data Table** 或「数据表组合」可试用 11 个配置，包括金额格式、排序、筛选、列显隐、跨页选择和阿拉伯语、希伯来语表格。 [数据表示例](examples/payments/README.md)
会话内容面、原生按钮/链接与反应层组合见 [Bubble](docs/bubble.md)。
在 Gallery 搜索 **Bubble** 或「消息气泡组合」可试用 21 个配置，包括 Markdown、长消息展开、反应按钮、已读提示和失败详情。[消息气泡示例](docs/bubble.md)
文件/图片卡片、应用持有的上传状态与横向附件组见 [Attachment](docs/attachment.md)。
在 Gallery 搜索 **Attachment** 或「附件组合」可试用 15 个配置，包括原图附件、两种方向的滚动组、整卡预览及移除后恢复。[附件示例](docs/attachment.md)
静态/动作步骤、运行状态扫光、原生展开详情与嵌套状态见 [Trace](docs/trace.md)。
在 Gallery 搜索 **Trace** 或「过程追踪组合」可试用 26 个配置，包括 18 个指南配置和 8 个 Create 示例。可以查看文件差异与嵌套步骤，也可以在三轮聊天中试用批准和拒绝。[过程追踪示例](docs/trace.md)
消息的完整槽位、布局/Tab顺序和稳定原生内容见 [Message](docs/message.md)。
在 Gallery 搜索 **Message** 或「消息组合」可试用 19 个配置，包括带头像的群聊、消息头尾信息、横向滚动的图片和文件组、Markdown 回复复制和赞踩切换。
静态标记、分隔线、状态扫光与原生链接组合见 [Marker](docs/marker.md)。
在 Gallery 搜索 **Marker** 或「标记组合」可试用 16 个配置，包括状态播报、链接与按钮、带标记的折叠面板和可向右滑动关闭的文件活动抽屉。[标记示例](docs/marker.md)
回合锚定、流式跟随、历史位置保持与跳转见 [Message Scroller](docs/message-scroller.md)。
在 Gallery 搜索 **Message Scroller** 或「消息滚动组合」可试用 13 个配置，包括恢复阅读位置、加载历史、按目录跳转、七种消息入场动画和可停止的流式聊天。
严格逐步导航、原生选项/输入、草稿与受控校验组合见 [Questionnaire](docs/questionnaire.md)。
在 Gallery 搜索 **Questionnaire** 或「问卷组合」可试用 20 个配置，包括多选、自由回答、显式跳过、条件题、跨题校验、草稿恢复、自定义进度和对话框。
Gallery 同页的 [Questionnaire workflows](examples/questionnaire-recipes/README.md) 提供条件步骤、保存进度恢复和跨答案校验，三个草稿各自保留。
同题多个独立原生输入、稳定 Key、同值提交及校验回焦可运行 [Questionnaire inputs](examples/questionnaire-inputs/README.md)。
横向柱形、分组/堆叠、原值检查与坐标轴配置见 [Chart](docs/chart.md)。
30个Area/Bar/Line源例及曲线、渐变、标签和自定义标记见[Cartesian配置](docs/chart-cartesian.md)。
31个Pie/Radar/Radial源例及角度、半径、扇区、网格与中心内容见[Polar配置](docs/chart-polar.md)。
70例目录、9种Tooltip、原始行payload及文档/RTL/Create流程见[Chart目录](docs/chart-catalog.md)，运行`go run ./examples/chart-catalog`；Gallery的Data & display页也可筛选和操作。
七类图表的数据几何动画、时序配置与减少动态效果见 [Chart动画](docs/chart-animation.md)。
独立容器、配置与原生Tooltip/Legend内容见 [Chart自由组合](docs/chart-composition.md)，可直接搭配MyGo Plot、Rule、Anchor与原生控件。
可运行的公开API示例见 [chart-composition](examples/chart-composition/README.md)，包含原生阈值线、柱顶标签、月份范围筛选及可编辑数据。
Gallery 的格式多选与切换按钮共用状态；Navigation页演示独立Tabs header动作，Tooltip展示可实际打开搜索的快捷键。
在 Gallery 搜索 **Toggle** 或 **Toggle Group** 可试用书签、格式、筛选、字重选择和 RTL 等 39 个文档与 Create 配置。[选择与切换控件](docs/choices.md)
无编辑器多选、独立槽位和选中项对齐见 [Select 组合](docs/select.md)。`desktop.SelectWith` 支持在独立 Flyout 中单选或多选富内容选项，运行 `go run ./examples/select-composition` 体验。
独立Tabs列表、同栏输入/菜单和外置面板见[Tabs组合](docs/tabs.md)，运行`go run ./examples/tabs-composition`。
在 Gallery 搜索 **Tooltip** 或「工具提示组合」可试用 14 个配置，包含英阿希位置切换、禁用按钮提示、快捷键和组内快速切换。也可运行 `go run ./examples/tooltip-composition` 查看独立示例。[Tooltip](docs/tooltips.md)
菜单颜色、强调及透明材质可在 Gallery 实时切换，应用接入见[菜单预设](docs/menu-presets.md)。
Material Symbols 提供按需函数与独立全量名称目录，包含4157名称、三种风格和填充状态；用法、尺寸/颜色及离线来源见[图标模块](docs/material-symbols.md)，可运行`go run ./examples/material-icons`。
Gallery 的 Data & display 页提供可切换方向、数据模式、坐标和图例的访问量图表，以及 Line、Area、Pie、Donut、Radar、Radial 六类预览。
Messages & questions 页展示反应按钮、共享备注Sheet、五种附件状态与取消/重试/完成、文件预览和可编辑Trace；草稿、反应与展开状态跨页保留，临时弹层在离页时关闭。还可试用完整消息/标记组合、发送与停止流式回复、前插历史与跳回最新，以及问卷的校验、跳过、结果复查、编辑和重置。支持用Message、Marker、MessageScroller、Questionnaire等组件名搜索进入。
Overlays页包含通知类型/位置、状态色与关闭按钮、堆叠、动作保持打开和上传完成更新的交互示例；通知与配置跨预览页保留。

固定上游源码、离线评分对照和对应许可见 [第三方声明](THIRD_PARTY_NOTICES.md)。

预设可从 Gallery 复制，并用 `go run ./cmd/gallery -preset path/to/preset.json` 加载；无效预设会在修改配置之前被拒绝。

参考 [Lobe MyGo](https://github.com/lobehub/lobe-mygo) 的分层组件库架构、[MyGo Music](https://github.com/egoist/mygo-music) 的原生应用实践，以及 [shadcn/ui](https://github.com/shadcn-ui/ui) 的组件与主题规范。来源及固定版本见实施文档和主题数据目录。

已执行的验证和平台范围见 [验证记录](docs/verification.md)。
公开API应用示例、模块ZIP和独立消费者构建流程见 [消费者验证](docs/consumer-verification.md)。
