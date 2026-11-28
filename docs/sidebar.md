# Responsive Sidebar

`SidebarWith` 组合侧栏和主内容区域，状态由调用方持有；旧 `Sidebar` 继续提供静态导航列表。

在 Gallery 搜索 **Sidebar** 或「侧栏组合」可试用 19 个配置，涵盖 14 个固定示例、指南内联用法和四个 Create 变体。可以切换工作区和文档版本、展开分组、试用项目和账号菜单，并在英、阿、希三种语言之间切换。缩窄窗口后，同一触发器会打开移动面板。悬浮订阅示例会在预览中显示提交结果。 [固定 Sidebar 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/sidebar.mdx)

```go
var sidebar navigation.SidebarState
var route = "home"

_, err := navigation.SidebarWith(c, host, "workspace", &route, &sidebar,
    navigation.SidebarLayoutProps{
        Label: "Workspace", Variant: navigation.SidebarInset,
        Collapse: navigation.SidebarIcon,
        Items: []navigation.SidebarItem{
            {Key: "home", Label: "Home", Group: "Workspace"},
            {Key: "projects", Label: "Projects", DefaultOpen: true,
                Children: []navigation.SidebarItem{{Key: "current", Label: "Current project"}}},
        },
    }, func(child *ui.Context) { ui.Text(child, "Selected: " + route) })
_ = err // 按应用约定显示错误
```

默认桌面宽256 DIP、图标模式48 DIP、移动面板288 DIP；根据布局自身测量宽度在768 DIP切换为Sheet。嵌入其他容器时不会一直使用外层窗口宽度。`AvailableWidth` 可以显式指定可用宽度，`Mobile` 可以覆盖响应式判断。桌面 `Collapsed` 与 `MobileOpen` 相互独立。

可用 `SidebarLayoutProps.DesktopOpen` 绑定应用自己的桌面展开值。按钮、轨道和快捷键会调用 `OnDesktopOpenChange` 提出请求。应用写入绑定就接受请求，保留原值则维持现状。直接赋值也能更新布局，无需伪造按钮事件。移动面板继续使用独立的 `SidebarState.MobileOpen`。Gallery 的 **Controlled Sidebar** 展示了这条绑定路径。

`SidebarStandard` / `SidebarFloating` / `SidebarInset` 提供标准、悬浮、内嵌主区变体。`SidebarOffcanvas` / `SidebarIcon` / `SidebarFixed` 控制完全移出、图标折叠或固定布局。`SidebarStart` / `SidebarEnd` 跟随RTL，`SidebarLeft` / `SidebarRight` 始终是物理边。

八套共享样式控制菜单行高、缩进、分组间距、面板圆角与键盘焦点环。Maia、Luma 和 Sera 的普通菜单行高为 36 DIP，其余为 32 DIP。Lyra 和 Mira 用较小的菜单文字，Sera 按当前语言将分组标题显示为大写，辅助技术读取原名称。图标折叠时仍有 32 DIP 的路由按钮。展开和折叠按钮使用当前主题的 Ghost 图标按钮，轨道保留 16 DIP 的抓取宽度，悬停时只绘制中间 2 DIP 线条。

可选Header/Footer回调支持搜索、工作区和账号操作；条目支持分组、子项、角标、独立Action、尺寸、描边和Tooltip。条目Key必须全树唯一且非空，分组展开状态保存在 `SidebarState.Groups`。`SidebarState` 可直接JSON保存/载入导出状态。

`SidebarLayoutProps.Groups` 把菜单组织为独立的 `SidebarGroup`。每组可以有标题旁的 `Action`、折叠状态和自定义 `Content`。组和条目的键共同保持唯一。条目可用 `AlwaysShowChildren` 保持子菜单展开，或用 `SeparateDisclosure` 把进入路由和展开子菜单设为两个独立控件。`ActionOnHover` 在鼠标悬停、键盘聚焦和移动侧栏中显示条目操作。用 `SidebarTriggerWith` 可自定义触发器的图标和文字，同时复用移动面板的关闭回焦。

默认主区包含 `SidebarTrigger`，也可隐藏后自己放置。轨道可点击折叠。Cmd/Ctrl+B 只切换焦点所在的侧栏，在移动面板内也能用同一快捷键关闭。`NoShortcut` 同时关闭主区和移动面板的这两个按键绑定。移动面板提供模态焦点约束。按钮打开的面板关闭后回到触发器，快捷键打开的面板回到打开前聚焦的控件。该控件已移除时回到可用的触发器，触发器也已移除时回到主区。`OnToggle`、`OnGroupChange`、`OnSelect` 通知实际用户变化，返回Element的Changed供另一种处理路径。

需要给移动侧栏的页眉留出完整空间时，可设置 `HideMobileClose` 隐藏角落的关闭按钮。仍可点背景、按 Escape 或选择路由关闭面板。

设置 `MobileSwipe: true` 可启用移动侧栏的滑动手势。从侧栏所在侧 12 DIP 的边缘区域向内拖动可打开，从面板内侧的原生手柄向同一侧滑回可关闭。菜单仍可竖向触摸滚动。取消预览保留原焦点，取消关闭手势会让面板恢复原位。打开后使用同一个模态焦点范围，支持原有触发器、键盘关闭和关闭后的回焦。手势跟随侧栏的物理边或 RTL 逻辑方向。Gallery 的「移动侧栏滑动手势」配置可直接试用。

图标模式的Tooltip使用显式 `desktop.Host` 的独立shadcn Flyout，可越出父窗口；必须在父View中调用Host.BeginFrame/EndFrame。没有Host而实际请求打开Tooltip会返回错误，不伪造窗口内替代品。主面板和移动Sheet本身在当前窗口中布局。

首次未显示的offcanvas内容延迟构建以避免AutoFocus抢主区焦点。已经保留的隐藏内容中动态插入显式Focus/AutoFocus仍受MyGo的祖先禁用检查限制，应先检查 `element.IsDisabled()`，详见 [parity.md](parity.md)。

独立 `SidebarMenuButton` / `StyleSidebarMenuButton` 支持自定义非交互内容、字号、active 与禁用状态。nil Color 遵循官方 SidebarForeground / SidebarAccent / SidebarAccentForeground；显式 Color 提供原生彩色选中态，Muted 用于免费版状态文字。固定图标列、居中文字区域由调用方配置。`StyleSidebarMenuAction` 把已有的原生按钮或菜单触发器画成 20 DIP 的独立行操作。见 [公开 API、MangGo 消费示例与视觉验证](readable-color.md) 和 [可运行示例](../examples/sidebar-composition/README.md)。
