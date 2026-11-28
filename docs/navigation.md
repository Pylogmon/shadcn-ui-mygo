# 独立导航面板

`navigation.NavigationMenuWith` 将描述链接或任意 Go 内容放入独立 shadcn Flyout，接收明确的父窗口 Host。`NativeNavigationMenu` 使用系统菜单，适合简单路由树。`NativeNavigationMenuWith` 复用带 `Links` 的路由定义及 URL 解析。原始 `NavigationMenu(c,items)` 保留为已废弃的窗口内接口。

```go
// host 在 App.WhenReady 中、创建父窗口后由 desktop.NewHost(window) 初始化。
var route string
var afterNavigation ui.Handle

func view(c *ui.Context) {
    theme.Apply(c)
    host.BeginFrame()
    defer host.EndFrame()

    _, err := navigation.NavigationMenuWith(c, host, "main-navigation", &route,
        navigation.NavigationMenuProps{
            Label: "Main navigation",
            Items: []navigation.NavigationMenuItem{
                {Key: "docs", Label: "Documentation", Width: 420,
                    Links: []navigation.NavItem{
                        {Key: "start", Label: "Getting started",
                            Description: "Create your first native application."},
                        {Key: "theme", Label: "Themes",
                            Description: "Colors and appearance."},
                    }},
                {Key: "components", Label: "Components", Width: 520,
                    Content: func(child *ui.Context, choose func(string)) {
                        ui.Text(child, "Composable by design").FontWeight(600)
                        if control.Button(child, "Browse components", control.ButtonProps{}).Clicked() {
                            choose("buttons")
                        }
                    }},
            },
            URL: func(key string) string {
                return map[string]string{"start": "/docs/start", "theme": "/docs/theme"}[key]
            },
            OnTab: func(backward bool) { afterNavigation.Focus() },
        })
    // 按应用约定显示 err；没有 Host 时不会退回窗口内浮层。
    _ = err
    control.Button(c, "Continue", control.ButtonProps{}).Bind(&afterNavigation)
}
```

Content 必须使用传入的子 Context，不能引用父窗口某帧的 Element。`choose` 仅在面板仍处于活动状态时提交非空路由；同一选择回调的重复通知不会重复执行。选中值写入调用方 `*string`，父窗口下一帧的返回 Element 报告 Changed。`OnSelect` 是另一条业务动作通知路径，调用方选择其中一条处理。

`URL` 可按链接 Key 返回目的地。相对 URL 使用父窗口的 MyGo Router，绝对 URL 交给父窗口的系统打开服务。返回空字符串时只更新选中项并通知 `OnSelect`。弹窗已经打开时也会使用父窗口最新提交的 URL 解析器和回调。父级禁用会关闭面板。

在自绘面板内给单条 `NavItem` 设置 `KeepOpen: true`，可以提交路由、标记当前页，并保留面板和焦点。默认链接仍在选中后请求关闭。系统菜单的关闭由平台处理。Gallery 的「应用控制导航面板」可通过「打开指南」后点选「安装」试用这一行为。 [固定 Base UI 链接源码](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/navigation-menu/link/NavigationMenuLink.tsx)

触屏在轻点结束时展开或切换自绘面板。手指落在触发项时会立即停掉等待中的鼠标悬停，即使原生滚动区还在等待判断是否滚动。按住未松开、移动到兄弟项或取消手势时保留当前面板。鼠标移动回来后继续使用 `OpenDelay` 和 `CloseDelay`。悬停展开后的 500 毫秒内，触发项收到鼠标点击会保留面板。macOS 有时把锚点按下作为原生关闭请求送达。该路径需要 MyGo 提供关闭来源才能应用点击保护。 [固定 Base UI 触发器](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/navigation-menu/trigger/NavigationMenuTrigger.tsx)

零 Height 自动测量内容，零 Width 使用组件默认宽度；各项可以有不同尺寸。标准 MyGo 后端在同一窗口内调整几何并保留已访问面板的局部状态；只有其他不可变原生选项变化才重建。注入后端若不实现 `desktop.SizeSurface`，保留原来的尺寸变化重建行为。`Duration` 为负或桌面减少动画时直接采用目标几何。

自绘触发项、内容链接、方向标记和弹出面板会随八套共享样式更新。样式控制字号、内边距、圆角、描边和触发项焦点环，面板按新内距重新测量。切换样式时，标准后端保留同一个窗口以及里面的编辑焦点和选区。 [固定 CSS 度量](../pkg/navigation/testdata/navigation-menu-style-metrics.json)

横排自绘面板默认在触发器下方，LTR 对齐左侧，RTL 对齐右侧。`Side` 可选上下左右，也可跟随阅读方向选择行首或行尾。`Align` 可沿贴合边选择开头、居中或末尾，`AlignOffset` 可在面板打开时沿这条边移动同一个窗口。`SideOffset` 可覆盖默认 8 DIP 的 `Gap`，显式传 `new(0)` 可消除间距，负值可让面板与触发器重叠。系统主题模式的间距和最终落位由平台决定。自绘面板的标记跟随可确认的实际落位，面板贴近屏幕边缘翻转时也会换边。更改侧边、对齐方式或间距时，后端可能重建窗口。 [固定 Navigation Menu 源码](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/ui/navigation-menu.tsx#L103-L124)

`DefaultOpenKey` 在自绘导航首次可用时打开指定面板。应用需要直接控制展开状态时，可以传入 `OpenKey`，其值是面板项的 `Key`，空字符串表示关闭。`OnOpenChange` 会报告交互请求及原因。应用可在回调中给 `OpenKey` 指向的变量赋值以立即接受，也可调用 `event.Cancel()` 保留当前面板。直接修改该变量时，在下一次父窗口渲染时同步，无需触发回调。`selected` 仍表示选中的路由，取消由链接激活发起的关闭请求时，链接照常提交。系统菜单的展开状态由平台管理。 [固定 Base UI 导航状态源码](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/navigation-menu/root/NavigationMenuRoot.tsx)

```go
var openKey string

// 放在现有 NavigationMenuProps 中，items 仍由应用提供。
props := navigation.NavigationMenuProps{
    Items: items,
    OpenKey: &openKey,
    OnOpenChange: func(next string, event *navigation.NavigationMenuOpenChange) {
        if next == "" && keepPanelOpen {
            event.Cancel()
            return
        }
        openKey = next
    },
}
```

指定项缺失、禁用或无面板内容时，展开请求等到该项可用。父窗口隐藏或应用失去活跃状态时，面板会隐藏。标准 MyGo Flyout 支持拒绝原生关闭请求并保留同一窗口。注入后端若只报告窗口已关闭，拒绝请求后会在下一帧按当前键重新打开，原窗口的局部状态随原窗口销毁。

横排模式用左右方向键逐个切换可用的导航项，RTL 用左方向键前进。浮层会在每次按键时切到新面板，接着按 Enter 会选择新面板里的链接，按 Escape 会回到当前面板的标题。方向键移到独立链接时会关闭浮层并聚焦链接。`NoLoop` 让自绘版和系统版的触发项都停在第一项或最后一项。

设置 `Vertical: true` 可纵向排列触发项，上下键移动，Home 和 End 跳到首尾。自绘版用向右键打开面板并聚焦首条链接，RTL 改用向左键。面板内的上下键浏览链接，Escape 回到触发项。自绘面板在纵向模式下默认朝阅读方向的末端展开，可以用 `Side` 覆盖。面板切换时沿纵向滑动。系统版的触发列表也支持纵向移动，用 Enter、Space 或点击打开平台菜单。 [固定 Base UI 列表](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/navigation-menu/list/NavigationMenuList.tsx) · [固定 Base UI 触发器](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/navigation-menu/trigger/NavigationMenuTrigger.tsx)

文本编辑器保留自己的光标键。自定义内容保留原生 Tab 顺序。内容首末边界通过真实可访问的面板区域检测。`OnTab` 可使用稳定 Handle 把焦点交给父窗口真实相邻控件。没有回调时恢复当前标题。

触发器会公布展开状态，独立窗口中的导航区域使用当前面板名称。父窗口触发器到子窗口导航区域的 `Controls` 关系仍需要 MyGo 的跨窗口无障碍支持。

外部闭包数据变化时增加 `Revision`。首次未访问面板延迟构建，避免隐藏内容的初始 AutoFocus 争抢。MyGo 当前显式 `Focus` / `AutoFocus` 可以绕过禁用祖先，已访问的隐藏内容动态创建新编辑器时，应先检查 `element.IsDisabled()` 再请求焦点。运行时统一 inert-focus 约束仍是完整目标的未完成项。

在 Gallery 搜索 **Navigation Menu** 可打开 5 个固定上游配置。「导航面板定位」可调侧边、对齐和偏移。「应用控制导航面板」可直接开关或切换面板，并演示拒绝 Escape 关闭。「纵向导航菜单」可试用上下键、侧向展开和真实链接。文档的默认示例和 RTL 示例在窗口宽度低于 768 DIP 时隐藏 Components，Create 示例在窄窗口保留入口并使用单列。RTL 可选择原文的阿拉伯语、希伯来语和英文。点击路由链接会显示预览内的目的地，每个示例状态独立。系统菜单遵循平台样式。独立 Flyout 保留图标、描述和响应式网格。 [上游清单](upstream.json)

## 面包屑与分页

`BreadcrumbWith` 的折叠祖先使用独立 shadcn Flyout；`NativeBreadcrumbWith` 使用系统菜单。两者保持相同的面包屑外观和选择结果，原简单 `Breadcrumb` 入口继续可用。

```go
items := []navigation.BreadcrumbItem{
    {Key: "home", Label: "Home", URL: "/"},
    {Key: "projects", Label: "Projects", URL: "/projects"},
    {Key: "team", Label: "Your team"},
    {Key: "current", Label: "Current project"},
}
selected, err := navigation.BreadcrumbWith(c, host, "project-trail", items,
    navigation.BreadcrumbProps{MaxItems: 3})
_ = selected
_ = err
// 系统菜单入口：navigation.NativeBreadcrumbWith(c, "project-trail", items, props)
```

URL 祖先是真实原生 Link，按 Enter 导航；相对 URL 优先使用当前 MyGo Router，绝对 URL 使用原生 OpenURL。没有 URL 的祖先是原生 Button。当前页始终为不可激活的 CurrentPage Link，即使提供 URL 也不会导航。MaxItems 折叠中间祖先并保留首项和当前页；小于三时按三项处理。Separator 和 Item.Content 是非交互视觉槽位，语义目标由原生控件持有。

选择以返回 Key 或 OnSelect 通知，避免同时把两条通知当成两个业务事件。Flyout 在当前父帧重查选中的祖先，仍有效时使用当前 URL。已移除、禁用或变为当前页的祖先会被忽略。菜单内容变化自动增加 Revision，Host 的 BeginFrame/EndFrame 负责离页清理。系统菜单的 tracking/cancel 能力取决于 MyGo 平台接口。

完全自定义组合可用 BreadcrumbNav/List/ListItem/Link/Page/Separator/Ellipsis。BreadcrumbLink 的可选 Handle 绑定真实 Link，返回值是可继续设置样式的视觉容器。需要交互省略号时，把 `BreadcrumbEllipsis` 放入实际菜单触发器。单独的 `BreadcrumbEllipsis` 是装饰。

生成和组合式面包屑都按父容器的可用宽度换行。原生链接覆盖整块标签，读屏可获取全名。八套共享样式决定字号和间距，Mira 使用更小的省略号，Sera 按当前语言显示大写文字。默认分隔箭头为 14 DIP，随 RTL 镜像。 [固定导航样式度量](../pkg/navigation/testdata/shadcn-routes/style-metrics.json)

在 Gallery 搜索 **Breadcrumb** 可打开 11 个配置，包括点分隔符、独立菜单、装饰性省略号、链接和阿拉伯语及希伯来语布局。示例链接走预览内的 Router。链接组件示例的 `#link-component` 会滚动到当前预览，MyGo Router 的历史记录保存路径和查询参数。

```go
var page = 1
zero, one := 0, 1
navigation.PaginationWith(c, &page, navigation.PaginationProps{
    Pages: 1_000_000, SiblingCount: &zero, BoundaryCount: &one,
    URL: func(n int) string { return fmt.Sprintf("?page=%d", n) },
})
```

不提供 URL 时使用原生 Button；提供时使用真实 Link。PaginationWith 返回组合根 Element；兼容入口 Pagination 返回本次用户变化的 bool。受控页码自动夹到一至 Pages，夹取本身不报告用户事件；零页显示空导航，负页数、nil 页码或不合法生成窗口标记 Invalid。

SiblingCount/BoundaryCount 的指针允许明确配置零；旧 Siblings 零值仍默认一个相邻页。算法只遍历边界和相邻窗口，支持 MaxInt 总页数；默认最多生成 4096 个数字控件，超出请求标记 Invalid/inert，不静默截断。上一页和下一页的身份不随目标页变化，可连续按 Enter 翻页。在 `PaginationWith` 生成的页码列表中，如果当前聚焦的箭头到达边界后禁用，焦点会移到当前页。此时按 Tab 或 Shift+Tab 可以沿原有顺序继续导航。

窄窗口自动省略前后按钮文字，`Compact` 可显式启用，`AlwaysShowText` 保留文字。页码在窄容器中换行，箭头适应 RTL。`PageContent` 为非交互视觉回调，`PageLabel` 设置完整可访问名称。一至三位页码使用当前按钮主题的方形尺寸，长页码按内容宽度展开。极大数字保留完整可访问名称。完整平台与视觉矩阵仍需验收。

**组合式分页**使用 `PaginationNav`、`PaginationContent` 和 `PaginationItem` 排列前后页、页码和省略号。`PaginationLink`、`PaginationPrevious`、`PaginationNext` 共享 `PaginationLinkProps`，可设置原生链接目的地、活动状态和禁用状态，并用 `Size` 指针选择明确的按钮尺寸。点击或键盘激活时返回的元素报告 `Changed()`，页码由应用控制。

生成和组合式分页都复用按钮的 Outline 当前页样式和 Ghost 普通页样式，显式按钮主题也会生效。分页列表间距、省略号尺寸和箭头侧内距跟随当前组件主题。RTL 布局镜像箭头和内距，键盘与读屏跳过装饰性省略号。 [固定导航样式度量](../pkg/navigation/testdata/shadcn-routes/style-metrics.json)

在 Gallery 搜索 **Pagination** 可打开 9 个配置，包括纯页码、前后页与每页行数选择、可返回上一历史记录的路由链接，以及使用 ١、٢、٣ 的阿拉伯语布局和希伯来语布局。每页行数示例用 250 行演示数据，调整行数后回到第一页。各配置独立保存页码。[上游清单](upstream.json)
