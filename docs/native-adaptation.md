# 桌面浮层：成对 API

按照用户确认的命名，`Menu` 使用独立原生 Flyout 加统一 shadcn 绘制；`NativeMenu` 使用系统菜单，保持系统样式。双组件的区别是外观与交互实现，而不是能否越出父窗口：两者都可以越窗。

## 已实现的组件对

桌面组件入口统一放在 `pkg/desktop`，显式绑定父窗口，不依赖全局当前窗口。

| Shadcn Flyout | 系统样式版本 | 行为 |
| --- | --- | --- |
| `Menu` | `NativeMenu` | 自绘可测量菜单与系统菜单 |
| `DropdownMenu` | `NativeDropdownMenu` | 对应菜单对的下拉命名 |
| `ContextMenu` | `NativeContextMenu` | 指针、Control-click、菜单键、Shift+F10 |
| `Menubar` | `NativeMenubar` | 同一 Flyout 的兄弟菜单切换与系统弹出菜单触发器组 |
| `Popover` | `NativePopover` | 自绘主题与平台原生 Popover 外观 |
| `Select` | `NativeSelect` | 独立 Flyout 选项与系统菜单选择 |
| `Combobox[T]` | `NativeCombobox[T]` | 独立可编辑 Flyout，统一主题与平台主题 |
| `DatePicker` | `NativeDatePicker` | 独立日期/时间窗口与平台样式容器 |
| `DateRangePicker` | `NativeDateRangePicker` | 隔离未完成范围、完整范围提交 |
| `Tooltip` | `NativeTooltip` | 鼠标穿透、不抢焦点的独立提示窗口 |
| `HoverCard` | `NativeHoverCard` | 延迟预览、跨窗口指针保持、显式键盘进入 |
| `navigation.NavigationMenuWith` | `navigation.NativeNavigationMenu` | 独立富内容导航面板与系统路由菜单组 |

`NativeMenu` 家族和 `NativeSelect` 强制走 `ui.SystemMenus`，并在同一帧恢复调用方的菜单策略；不会因为预览设置而偷偷改成自绘菜单。`NativePopover` 在 macOS 使用 NSPopover 材质/箭头与平台主题；其他平台使用 MyGo 的原生 Flyout 和该窗口的平台默认主题，不声称存在对应的操作系统通用 Popover 控件。

`Select` 与 `NativeSelect` 的关闭触发器都采用主题绘制，共享固定16DIP的SVG下箭头；系统负责后者展开后的菜单。箭头不继承文字字号/行高，禁止压缩并垂直居中，隐藏于无障碍树且不拦截触发器点击。

父窗口使用 `Context.SetZoom` 时，Host 会把控件坐标换算为原生窗口 DIPs，再放置或移动浮层。`desktop.SelectWith` 的可选逐项对齐还使用子窗口的实际布局和显示器工作区。Wayland 无可用屏幕位置、Windows 跨不同缩放比例的显示器或自定义后端缺少 `ItemAlignedSurface` 能力时，沿用普通 Flyout 定位。 [Select 组合](select.md)

`Combobox` 组件对把真实搜索编辑器和 typed 单选/多选集合放入子窗口，通过当前窗口的显式 provider 共享应用模型。`NativeCombobox` 使用 plain Flyout、子窗口自己的平台主题和基础控件；MyGo 没有公开系统可编辑 ComboBox。标准后端外点关闭可被当前处理器取消并保留同一编辑器，Tab 可用公开 Handle 指定父窗口相邻目标；API 与后端边界见[独立窗口 Combobox](combobox-hosted.md)。

自绘 Menu 的内容实际位于 Flyout 子窗口，使用 shadcn 颜色、字体、圆角与状态反馈。子菜单以可测量的相邻面板呈现，可使用键盘、typeahead、禁用项、复选/单选和长菜单滚动；原生窗口负责显示器工作区约束。它没有用父窗口内的绝对定位覆盖层冒充越窗实现。

`Menu`、`DropdownMenu`、`ContextMenu` 与 `Menubar` 的默认 Flyout 对齐跟随阅读方向。省略 `Placement` 时，菜单对齐触发位置的下方起始边，指针调用的右键菜单仍从点击坐标打开。显式 `Placement` 继续按 MyGo 的物理边生效。 [文字方向](direction.md)

`MenuItem.Inset` 与 `GroupInset` 分别控制行、组标题的逻辑起点缩进（8→32DIP）；勾选／单选指示采用尾端16DIP SVG，独立前置图标同时保留。自绘桌面菜单默认普通动作关闭，勾选／单选保持打开，匹配固定 Base UI 1.6.0；`CloseOnSelect *bool` 可以逐项覆盖，`KeepOpenOnSelect` 优先保持全局打开。Select 内部单选项显式选后关闭。子菜单箭头复用固定16DIP SVG，按LTR／RTL旋转，避免文本双向算法再次镜像。系统菜单继续采用 OS tracking；旧 InWindow 关闭行为由 MyGo MenuBase 控制，不能用上述字段承诺自绘桌面菜单的生命周期。

菜单面板使用固定Base/Vega的100ms进退动画，退出时保留测量空间并立即移出输入及无障碍树，同路径重开接续当前姿态。方向与缩放原点采用可观测的原生几何；自定义Backend的可选GeometrySurface、未知side及平台边界见[菜单动画](menu-motion.md)。

`Menubar` 使用调用方持有的 `MenubarState{Open,Active}`，同一个 Flyout 在顶层标题间重锚。左右键与RTL、指针切换、子菜单优先、动态移除及结果只回传一次均已测试；子窗口连续按键可在父窗口尚未刷新前操作新菜单。Tab 关闭并恢复当前触发器，可通过 `MenubarProps.OnTab` 用真实控件 Handle 指定相邻目标。`NativeMenubar` 是系统弹出菜单的触发器组，不是应用级操作系统菜单栏；MyGo 目前没有暴露系统 tracking 期间跨顶层触发器切换的 hook。

## 父窗口与生命周期

```go
// 在 App.WhenReady 中、创建父窗口后：
state.Popovers = desktop.NewHost(parentWindow)

// 每个父窗口的 view 中：
state.Popovers.BeginFrame()
defer state.Popovers.EndFrame()

anchor := control.Button(c, "Menu", control.ButtonProps{Variant: control.Outline})
choice, err := desktop.Menu(c, state.Popovers, "project-actions", anchor,
    &state.MenuOpen, &state.MenuState, desktop.MenuProps{Items: items})
```

`Host` 关闭已消失的锚点、跟踪布局后的锚点位置、同步主题/减少动态效果、处理关闭与焦点恢复，并拒绝旧窗口的迟到关闭回调。Host 绑定明确的父窗口，子窗口接收自己的 `*ui.Context`；回调不得捕获并复用父窗口某一帧的 Context。子窗口可以共享应用状态，但必须在 UI 线程修改。

Host 同步父调用作用域的 LTR/RTL。打开期间方向变化会刷新子内容，解析出的原生放置发生变化时会重新创建 Flyout。标准 MyGo 后端支持 `SizeSurface.SetSize(width,height)`：仅宽高变化时原位调整窗口，保留子树和编辑状态；其他不可变窗口选项仍重建。显式注入且不支持该能力的后端保留原来的重建行为。

```go
err := desktop.Popover(c, host, "settings", anchor, &open,
    desktop.PopoverProps{Width: 320, Height: 220, Label: "Settings"},
    func(child *ui.Context) {
        control.Input(child, &name, control.InputProps{Label: "Name"})
    })
```

`theme.NativeScope(child)` 保留完整平台 Theme（字体、焦点尺寸、Tooltip 延迟等）并提供原生颜色的语义别名，可用于操作系统没有对应 API 的受约束 Go 内容；它不把平台主题重建成 shadcn 主题。

`Popover` 自动选择 plain Flyout 与完整 shadcn token；`NativePopover` 选择平台容器与子窗口自己的默认主题。原生样式内容使用 MyGo 的 `ui.*` 控件；不要在该回调中又强制安装 shadcn 主题。

自绘 Popover 和 HoverCard 的圆角、描边、内距和字号跟随八套共享样式，窗口内入口也使用同一套样式。自绘 HoverCard 的默认宽度为 256 或 288 DIP，显式尺寸可覆盖；更换主题时，MyGo 按内容重新测量同一个浮层窗口。系统入口使用平台外观。 [固定 Popover 与 HoverCard 样式度量](../pkg/desktop/testdata/shadcn-popups/style-metrics.json)

在自绘 Popover 的子窗口回调内，可用 `desktop.PopoverHeader(c).Children(...)` 组合 `PopoverTitle` 和 `PopoverDescription`。标题为默认面板提供无障碍名称，说明与面板关联；显式 `PopoverProps.Label` 优先。Sera 的可见标题随语言大写，无障碍名称保留原文。

两种入口都可用 `InitialFocus` 和 `ReturnFocus` 指定焦点。把前者绑定到弹层首个可见帧中的子窗口控件，把后者绑定到父窗口可见的控件。关闭完成后向回焦目标发出 MyGo 焦点请求，默认回到触发器。可用 `NoFocusRestore` 保留父窗口目前的焦点。Gallery 的「自定义焦点」会直接进入高度编辑框，退出后可以用键盘重置预览尺寸。 [Base UI Popover 焦点规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/popover/popup/PopoverPopup.tsx#L154-L184)

`OnOpenChangeComplete` 在 UI 线程报告弹层完成状态。自绘入口画完入场的最后一帧后报告打开。平台入口在首个可见内容帧后报告打开，窗口动画仍由系统管理。两种入口均等原生窗口确认关闭后才报告关闭。退场中途反转时只报告完成的重新打开。Gallery 在关闭通知到达后公布「已应用尺寸」。自定义 `Backend` 需在程序调用 `Surface.Close` 后也送达 `onClosed`。 [Base UI Popover 完成回调](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/popover/root/PopoverRoot.tsx#L131-L135)

上述组件共享的独立窗口根层保持透明，背景由实际内容面板绘制。普通 Flyout 在同一棵内容树上使用一套可逆的进退动画，进入时不再更换测量／可见节点，因此编辑器和局部状态从首帧起保持同一身份。关闭完成及过期回调也不补画窗口背景。菜单各面板独立绘制，主题容器和子菜单间隙保持透明。

自绘 Popover 和 HoverCard 使用八套样式共有的 100 毫秒进退动画。打开时从实际贴近触发器的一侧滑入 8 DIP，同时从 95% 缩放并淡入。关闭时缩小淡出，并立即移出键盘操作范围和无障碍树。能读取原生窗口坐标时，缩放围绕实际锚点，屏幕边缘翻转后也使用落位的一侧。窗口位置未知时，保持居中缩放和淡入淡出。系统减少动态效果启用时立即完成进退。 [固定 Vega 样式](../pkg/desktop/testdata/shadcn-menu/shadcn/style-vega.css#L926)

Windows 的自绘 Flyout 关闭系统窗口阴影：MyGo 的该选项在 Windows 11 上还会给整个窗口加圆角轮廓，包住 Tooltip 箭头留白和菜单透明间隙，且不会随内容淡出。Tooltip、Popover、菜单及其他自绘弹出组件统一采用此策略；Popover、HoverCard 和日期面板自行绘制主题细边框，菜单与 Combobox 保留面板原有边框，面板阴影也跟随内容动画。Tooltip 保留反色气泡，不额外加框。Native 系列的平台窗口装饰以及 macOS/Linux 的现有配置保留。

当 `child.Vibrancy()` 确认系统材质可用时，NativePopover 及原生日期／范围日历不再叠加实色底板，箭头与主体使用同一系统材质。原生日期和 Combobox 的主题包装也保持透明；没有系统材质的平台继续绘制平台主题背景。Tooltip 保留自己的反色气泡和透明箭头区域。

菜单动作既提供 `OnChoose`，也可在下一次父窗口构建中返回结果；应用选其中一条路径处理业务动作，避免自己重复执行。需要外部数据变化刷新子内容时使用 `Revision` 或 `Host.Refresh(key)`。普通空闲帧不会不断重绘子窗口。

Gallery 的日期、日期范围、Tooltip 和作者 HoverCard 已接入组件对，随 Menu style 配置切换。共享的层名称与订阅状态变化会更新子内容版本，避免父窗口已更新而子窗口仍显示旧值。小窗口对照示例同时展示两套 API。

Overlays 页另提供 [Popover／HoverCard 源组合](../examples/popup-composition/README.md)：四维输入/两项表单、三对齐与六侧、Dialog内真实独立窗口、Next.js及产品预览。每个编辑器和Title/Description关系都由当前子Context构造，父模型只持草稿/打开值/Handle；Native保持子窗口平台主题。逻辑侧与start/end按实际Direction映射，源10/100ms预览延迟明确传入。无Parent Context/Element跨窗复用，切页与配置变化释放旧弹层。

同页的 [Dropdown Menu 源组合](../examples/dropdown-composition/README.md) 保留13份文档示例和 Create 的14个配置，包含两种头像触发器、独立勾选和多组单选、带图标的状态项、六个方向及 Dialog；源动作只更新当前应用模型，不向外部服务提交。Native 使用系统菜单和公开模板图像能力，图标／缩进的精确外观由 OS 决定。

Navigation 页的 Menubar 和导航面板也随配置切换；普通模式支持同窗兄弟菜单及富内容，系统模式使用菜单栏触发器组和系统路由菜单。Forms 页新增范围/多拇指/竖向滑块，Data 页新增带禁用项的边框Accordion、保留笔记内容的Collapsible和可折叠/嵌套Resizable工作区。

Navigation 页的 Project actions、File 和 Project workspace 右键菜单共享 Export 子菜单，可选择 Go source 或 Preset JSON；workspace 支持 Shift+F10。Menu style 同时切换这三处的 Flyout/系统菜单路由，选择结果在 Last action 与通知中显示可读名称。

同页另提供 [Context Menu 源组合](../examples/context-menu-composition/README.md) 的22个配置，保留11份文档与11个Create分区的不同内容。右键、Context菜单键和Shift+F10操作真实目标；独立草稿保存复选与People／Theme多组单选。系统路线使用公开SVG模板图标，Flyout保留逻辑缩进、子菜单、六侧、Dialog及译文。源Demo／RTL的176DIP子菜单采用当前公共API的192DIP宽度；实际跨显示器放置与原生菜单跟踪仍需平台验收。

[Menubar 源组合](../examples/menubar-composition/README.md) 的15个配置映射6份文档与12个Create分区，保留两套Icons、Format／Insert、六侧／Inset／Dialog和完整译文。每项命令更新独立的Last command；真实复选与单选值随全局Menu style切换保留。`overlay.MenubarItem.Width` 可逐顶层覆盖 `MenubarProps.Width`，零值沿用共享默认；显式宽度在兄弟菜单切换时更新同一Flyout，不需要重建子窗口。源Demo／RTL的View、Checkbox的View、Insert的Tools、Destructive的File和Inset的View保留各自显式尺寸；无显式尺寸的源CSS采用内容自然宽，当前Go定宽默认仍是明确适配边界。Native继续是系统弹出菜单触发器组，其宽度由OS决定。

## 窗口内与迁移

`pkg/overlay` 保留 `InWindowDropdownMenu`、`InWindowContextMenu`、`InWindowMenubar`、`InWindowPopover`、`InWindowTooltip`、`InWindowHoverCard`，专门用于明确需要父窗口内表面的场景。第一版同名简写已标记 Deprecated。没有 Host 时，桌面组件可以绘制关闭状态的触发器，但尝试打开会报错，不会静默退回窗口内浮层。

`InWindowPopover` 的 `OnOpenChange(next, reason)` 在触发器激活、Escape、外部按下或 `InWindowPopoverClose` 按钮激活时先询问调用方。返回 `false` 会保留当前状态，可用于拦住有未保存改动的表单。`InWindowPopoverClose(c, ui.Button(c, "完成"))` 在内容回调中使用，也可传入已有样式的按钮。直接设置 `open` 会静默更新，`ManualTrigger` 允许完全由调用方处理触发器激活。返回面板的 `Dismissed()` 表示 MyGo 收到过原生关闭请求，实际开关状态读取 `open`。 [Base UI Popover Root](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/popover/root/PopoverRoot.tsx)

`InitialFocus` 绑定首帧可见的弹层控件，`ReturnFocus` 绑定关闭后可见的同窗控件。留空交由 MyGo 处理。外部按下仍传给指针下的控件，并保留该控件收到的焦点。 [Base UI Popover 焦点规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/popover/popup/PopoverPopup.tsx)

`Mode: PopoverTrapFocus` 保留背景点击和滚动，`Mode: PopoverModal` 用透明遮罩挡住背景区域。两种模式都在内容提供 `InWindowPopoverClose` 时把 Tab 循环和读屏导航限制在弹层内。模态模式保留触发器的点击区域，因此滚轮位于滚动容器内的触发器上时仍可能滚动该容器。点击模态遮罩关闭后使用关闭回焦规则。 [Base UI Popover 模式](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/popover/root/PopoverRoot.tsx)

`InlineStart` 和 `InlineEnd` 按触发器的阅读方向选边。`PopoverProps.Align` 可沿共享边起始对齐、居中或末端对齐。`SideOffset` 可显式设为 0 DIPs，省略时留 4 DIPs。`AlignOffset` 正值从对齐边向内移动，居中时向阅读方向的末端移动。靠近窗口边缘时，MyGo 会调整位置并在必要时翻到另一侧。Gallery 的三种对齐、六个方向和 RTL 示例均可切换到同窗模式。 [Popover 示例](../examples/popup-composition/README.md)

同窗 Popover 和 Hover Card 按固定 Vega 样式在 100 毫秒内淡入，从 95% 缩放至原尺寸，并沿实际展开方向从 8 DIP 外滑入。贴边翻向时，入场方向跟随原生布局。关闭时只淡出和缩小，退场像素会短暂保留，键盘、点击与读屏立即移出弹层。开启减少动态效果会立即完成当前过渡。 [固定 Vega 样式](../pkg/desktop/testdata/shadcn-menu/shadcn/style-vega.css)

日期组件对已实现；`NativeDatePicker` / `NativeDateRangePicker` 使用原生 Popover/Flyout 容器与平台主题的受约束 Go 日历，并不声称 MyGo 暴露了系统日期网格。原生版月份/年份下拉默认走系统菜单；`CalendarProps.CaptionSelect` 允许显式注入接收当前日历 Context 的选择器。普通选择提交一次；范围选择在完成有效端点对后才发布；`ShowTime` / `Confirm` 使用 Apply/Cancel 草稿。Footer 接受明确的子 Context，父窗口零参数 Calendar.Footer 不可跨窗口复用。

`Tooltip` 默认立即显示，`HoverCard` 默认延迟700ms打开、300ms关闭；关闭时取消计时，Escape 后不会因触发器仍有焦点而立即重开。指针打开的 HoverCard 保持父窗口键盘焦点；触发器上的 Down/Tab 可以进入内容，Escape/反向 Tab 返回。`NativeTooltip` 和 `NativeHoverCard` 使用平台主题的普通原生 Flyout：MyGo 没有暴露系统 Tooltip/HoverCard 控件，macOS NSPopover 会抢焦点，也不适合指针预览。NativeTooltip 保留显式反色配置，缺省时沿用 MyGo 的平台文字/背景回退。

平台主题的弹层从子窗口主题取得圆角和底色，子控件也按该底色计算可读性。父窗口调整主题圆角时，已打开的 NativeHoverCard 沿用现有窗口。Windows 在自绘与平台主题之间切换时，仍按原生窗口类更新系统阴影与轮廓。

窗内、独立窗口和平台主题 Hover Card 都由鼠标悬停或键盘聚焦打开。用手指轻点链接时直接激活链接，包括 MyGo 把落在链接边缘附近的手指引向该链接的情况。已经打开的预览仍可接收原生按钮和链接操作。 [固定 Base UI Preview Card 触发器](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/preview-card/trigger/PreviewCardTrigger.tsx)

键盘进入的窗口交接期间，父窗口和子窗口的绘制活跃状态可能短暂都未更新。`Host.FocusState(key)` 通过可选 `FocusSurface.IsFocused()` 查询实际键盘所有权；`Host.ApplicationState()` 通过可选后端 `ApplicationActive() bool` 区分应用交接与失活。标准 MyGo 后端提供两种查询，未知后端保留明确的 unknown 状态，不把继承的活跃外观猜成真实焦点。

HoverCard 仅在尚未确认的键盘交接期间使用应用活跃状态保持窗口；确认后按实际焦点或指针保持。两窗指针均离开、实际子焦点已丢失时按关闭延迟退出；原生关闭早于 blur 刷新的路径不会抢回父窗口新输入框的焦点。

`HoverCard` 和 `NativeHoverCard` 可用 `HoverCardProps.Open` 绑定应用里的 `*bool`。应用可直接改变该值，悬停、Escape 和原生窗口关闭也会更新同一个值。直接赋值不会触发 `OnOpenChange`，交互关闭会通知一次。省略 `Open` 时，`DefaultOpen` 可让卡片在第一次创建时显示。通过应用打开的卡片可在指针离开时保持显示，指针进入预览或获得焦点后恢复普通悬停规则。Gallery 的「应用控制的预览」提供按钮和悬停两种入口。 [Base UI Preview Card 打开状态](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/preview-card/root/PreviewCardRoot.tsx)

`Native*` 的平台适配范围在 API 和文档中明确；拥有系统控件 API 的菜单使用系统实现，其余采用上述平台主题和原生窗口能力。

导航内容面板放在 `pkg/navigation`，通过明确的 Host 参数使用上述窗口能力。`NavigationMenuWith` 支持描述链接网格与任意 `Content(child,choose)`；同一窗口在标题间移动并调整实际宽高，350ms尺寸/位置与内容过渡服从减少动画偏好。`NativeNavigationMenu` 仅提供系统路由菜单组，复杂富内容不伪装成系统菜单。原 `NavigationMenu(c,items)` 是已废弃的窗口内兼容入口，显式名为 `InWindowNavigationMenu`。新 API 示例及边界见 [navigation.md](navigation.md)。

## 验证范围

- 运行 `go run ./examples/native-popups`；macOS 可用 `make popups-app` 生成小窗口对照应用。
- 已在 macOS 实际观察 Menu 的 shadcn Flyout 越过父窗口下边界、NativeMenu 的系统菜单样式，以及自绘 Popover 同时越过父窗口右侧/下边界。子窗口 Done 关闭后恢复父窗口焦点。
- 自动测试验证独立 Context、系统与主题路由、锚点、无空闲帧循环、关闭保护、选择回传、键盘、子菜单与自定义选项。
- Plain Flyout 已增加可逆的短退场、原生外部/Escape 关闭拦截、减少动画立即关闭、迟到回调保护与所有者清理。NativePopover 保留操作系统动画。真实平台的全部关闭路径、多显示器/缩放边界和 Windows/Linux 运行矩阵仍需验收。
- `DismissInterceptor` 是扩展 Surface 能力：标准 MyGo 后端支持保留窗口完成退场；显式注入且没有该能力的后端保持立即关闭，避免留下无法驱动的子窗口。无窗口测试不能替代真实平台验收。
