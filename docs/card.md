# Compound cards

`CardWith` 的间距、圆角、阴影和文字跟随 `theme.Tokens.Style`。`Spacing` 可以覆盖当前样式的间距。每个内容回调都收到卡片作用域的 Context。

| 样式 | 默认 / `CardSmall` 间距 |
| --- | --- |
| Vega、Maia、Luma | 24 / 16 DIP |
| Nova、Lyra、Mira | 16 / 12 DIP |
| Rhea | 20 / 16 DIP |
| Sera | 32 / 20 DIP |

```go
display.CardWith(c, display.CardProps{
    Label: "Meeting notes", Size: display.CardSmall,
    HeaderBorder: true, FooterBorder: true,
}, display.CardSlots{
    Title: "Design review", Description: "Updated today",
    Action: func(child *ui.Context) {
        control.Button(child, "Edit", control.ButtonProps{Variant: control.Ghost})
    },
    Content: func(child *ui.Context) { ui.Text(child, notes) },
    Footer: func(child *ui.Context) { control.Button(child, "Save", control.ButtonProps{}) },
})
```

`Action` 位于逻辑末端，RTL下会换边；标题和说明可以在剩余宽度换行。`Header` 可替换默认标题/说明栈，`Action` 仍独立布局。

`Media` 默认放在顶部并贴边。`MediaBottom` 将它放到页脚之后并贴住底边。媒体需要自己指定高度或宽高比，卡片负责外圆角裁剪。`ContentBleed` 让正文的表格、图像等贴左右边缘。`HeaderBorder` 和 `FooterBorder` 可添加分隔线。Nova 和 Lyra 的页脚默认带分隔线并贴住卡片边缘，Nova 的页脚还有半透明底色。

原有 `Card(c, content)` 使用当前样式的默认间距作为统一内边距，兼容 `CardHeader`、`CardContent` 和 `CardFooter` 组合。`CardWith` 会管理各区内边距。`CardTitle`、`CardDescription` 和 `CardAction` 可单独使用。Sera 会按当前语言把标题显示为大写，辅助技术仍使用原文。 [八套固定样式度量](../pkg/display/testdata/shadcn-card/style-metrics.json)

Gallery 的 Cards 页通过 `Card configuration` 展示固定 Create 的12种配置和文档不同内容，共17个可选配方。可切换16/20/24/32间距、默认/小尺寸的头尾边框和图片，编辑独立登录草稿、查看会议笔记和本地转写状态、滚动条款并接受/拒绝，以及切换阿拉伯语/希伯来语。登录和页内动作只更新本地状态。原始图片离线提供，媒体的灰度/亮度由应用侧处理；来源、映射和原生适配见[示例说明](../examples/card-composition/README.md)。搜索 Card 或 CardSpacing 可定位该页面，切页保留模型。
