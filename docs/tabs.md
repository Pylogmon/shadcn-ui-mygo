# Tabs 独立组合

`TabsRoot`、`TabsList`、`TabsTrigger` 和 `TabsContent` 将标签列表与面板布局分开。列表可与输入框、按钮或菜单放在同一 header；面板可以位于独立的容器中。原有 int 状态的 `Tabs` / `TabsProps` 保留。

```go
// selected 和 query 由应用持有，显式初始化 selected = "overview"。
navigation.TabsRoot(c, &selected, navigation.TabsRootProps{Label: "Workspace"},
    func(c *ui.Context) {
        ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
            navigation.TabsList(c, navigation.TabsListProps{AlignSelf: ui.Center}, func(c *ui.Context) {
                navigation.TabsTrigger(c, "overview", navigation.TabsTriggerProps{Label: "Overview"})
                navigation.TabsTrigger(c, "analytics", navigation.TabsTriggerProps{Label: "Analytics"})
            })
            control.Input(c, &query, control.InputProps{Label: "Search"})
        })
        navigation.TabsContent(c, "overview", navigation.TabsContentProps{}, func(c *ui.Context) {
            ui.Text(c, "Overview content")
        })
        navigation.TabsContent(c, "analytics", navigation.TabsContentProps{KeepMounted: true}, func(c *ui.Context) {
            ui.Text(c, "Analytics content")
        })
    })
```

Root 使用应用的 `*string`，空值不选中任何项；不匹配 trigger 的值也能显示对应 Content。Root 显式设置 `Vertical`、`Manual`、`NoLoop` 和 `OnValueChange`。List 支持 default/line 两种样式。Trigger 的 `HideLabel` 隐藏视觉文字并保留有用的原生 Label，`Content` 可以替换图标和文字。

`TabsListProps.AlignSelf` 对实际参与当前父布局的列表容器生效，零值保留 `ui.Start`。`ui.Center` 可用于横排 header 的垂直居中或纵排的水平居中，Center/End 保留列表自然宽度；返回列表仍可链式覆盖对齐。

两种入口都跟随 `theme.Tokens.Style` 的八套样式。横向列表在 Nova、Lyra、Mira 和 Rhea 中高 32 DIP，Vega、Maia 和 Luma 高 36 DIP，Sera 高 40 DIP。纵向列表使用各样式的内边距和自然内容高度。Sera 按当前语言把默认标签文字显示为大写，辅助技术仍使用传入的原文。 [八套固定样式度量](../pkg/navigation/testdata/shadcn-tabs/style-metrics.json)

`TabsLine` 的指示线位于横排标签下方，纵排时位于阅读方向的末侧。切换样式保留当前标签和原生焦点。切换标签时指示线继续跟随选中项移动，减少动态效果开启时立即到位。

所有槽位必须在 Root 当前构建回调中调用，不能替换返回根元素的 Children 后继续调用槽位。槽位返回实际原生 Element，可在当前帧设置样式或绑定 Handle；同步 scope 支持兄弟与嵌套 Root，不跨帧保存 Context、Element 或应用内容回调。

方向键按 orientation 和 RTL 导航，跳过禁用项。Manual 模式需 Enter 或 Space 激活。两种 Tabs 入口都为可聚焦的面板使用 MyGo 的 `ui.RoleTabPanel`。选中的标签通过 `Controls` 指向当前面板，面板由标签命名。测试和自动化可以按 `ui.RoleTabPanel` 定位。面板可在 List 前声明。

`TabsContentProps.KeepMounted` 可按面板启用，对应 Base UI 的 `Tabs.Panel.keepMounted`。启用后切走会隐藏面板，同时保留子控件的局部状态，例如编辑器的选区和撤销记录。隐藏面板不占布局空间，不参与 Tab 导航和无障碍树。隐藏期间仍会运行构建回调，显式调用 `Element.Focus()` 或 `AutoFocus()` 时应以应用的选中值为条件。默认只构建当前面板，跨面板保留的草稿可放在应用模型里。Gallery 的 Tabs 配置可选「保留面板状态」试用。 [Base UI Tabs.Panel](https://base-ui.com/react/components/tabs#panel)

方向键和确认键在同一批输入中到达时，Enter 或 Space 激活按到该键时聚焦的标签。自动激活后立即按 Tab 或 Shift+Tab，若焦点进入面板，会交接给新选中的面板。两个入口都保留 `NoLoop` 的边界和原生的禁用跳过。

运行 `go run ./examples/tabs-composition` 或 `make tabs-app` 可操作固定源的13种配置，包含实际 header 菜单、输入/动作与独立面板草稿。示例菜单显式选择同窗适配器；同一槽位也可放入 desktop Flyout 或 NativeMenu。来源与边界见 [source archive](../pkg/navigation/testdata/shadcn-tabs/README.md)。完整平台、字体与辅助技术验收仍待完成。
