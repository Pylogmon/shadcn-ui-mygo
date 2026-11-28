# Bubble 组合

`Bubble` 保留原来的单内容面便利入口。`BubbleWith`、`BubbleContent`、`BubbleGroup` 和 `BubbleReactions` 对应固定源中的独立组合槽位，可在一个外壳中放多个内容面与独立反应层。

在 Gallery 搜索 **Bubble** 或「消息气泡组合」可试用 21 个配置。这包括指南的 9 个预览、一个独立的 Markdown 示例、3 个内联配置与 Create 的 8 个示例。长消息可展开与收起，已读提示和失败详情使用独立弹层。快捷回复和反应按钮显示示例通知，反应位置示例的最后一组按实际布局标为上方末端。 [固定 Bubble 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/bubble.mdx) [固定 Create 示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/bubble-example.tsx)

```go
conversation.BubbleWith(c, conversation.BubbleProps{
    Key: "reply-1", Variant: conversation.Secondary,
}, conversation.BubbleSlots{
    Content: func(c *ui.Context, p conversation.BubbleContentProps) {
        conversation.BubbleContent(c, p, func() { ui.Text(c, "Hello") })
    },
    Reactions: func(c *ui.Context) {
        conversation.BubbleReactions(c, conversation.BubbleReactionsProps{
            Interactive: true,
        }, func() {
            conversation.BubbleReaction(c, conversation.Reaction{
                Key: "like", Label: "Like", Count: 3, Selected: liked,
                OnSelectedChange: func(v bool) { liked = v },
            })
        })
    },
})
```

七种变体为Primary（BubbleDefault）、Secondary、Muted、Tinted、Outline、Ghost、Destructive。默认最大宽度80%，Ghost为100%；长文字自然换行，MaxWidth可附加DIP上限。Align沿文本方向，Message的End祖先规则也传入子Bubble。源中没有单独的尾巴或size API；大小示例通过内容和组合实现。

八套共享样式分别设置内容面的字号、内边距、圆角和键盘焦点环。Lyra、Mira 使用 12 DIP，其余样式使用 14 DIP，行高比例为 1.625。普通内容、Button 和 Link 都继承祖先的字体与字重。 [固定 CSS 度量](../pkg/conversation/testdata/bubble-style-metrics.json)

Reaction 是由调用方控制的原生切换按钮。使用稳定的 `Key` 可在样式切换和重排时保留焦点与按下状态。反应层不占正文高度，支持 Top、Bottom、Start 和 End。Start 与 End 对应物理左右两侧，RTL 时也按物理方向定位。Lyra 和 Sera 使用方角反应条，其余样式使用圆角。仅展示反应时使用样式内边距，包含按钮时设置 `Interactive`。

BubbleTrigger选择真实Button或Link；可提供Label、Handle及OnActivate。Link保留原生URL/Router与Enter语义，Button保留Space/Enter。`BubbleContent`返回内容面，激活后其`Changed()`为true；Handle绑定实际的原生交互目标，OnActivate也由该目标驱动。交互控件宜放在普通内容面中，避免把按钮嵌入另一个按钮。Bubble的Expanded/Summary便利接口仍由调用方控制。

默认Link内容面使用覆盖整个面的真实原生Link接收点击、键盘及URL路由，视觉内容是不可交互的原生兄弟节点。可组合Column、Row、Icon和富文本，不受MyGo原生Link只接受文字子节点的限制。请用Label给复杂内容命名；省略时使用URL作为无障碍名称，框架没有公开的后代名称聚合接口。视觉内容不重复进入无障碍树。

```go
conversation.BubbleContent(c, conversation.BubbleContentProps{
    Variant: conversation.Outline,
    Trigger: &conversation.BubbleTrigger{
        Kind: conversation.BubbleLink,
        Label: "打开构建报告", URL: "https://example.com/report",
    },
}, func() {
    ui.Row(c).Gap(8).Children(func() {
        ui.Icon(c, reportIcon).Size(16, 16)
        ui.Text(c, "构建报告")
    })
})
```

仅包含原生文字时，可显式设置`BubbleTrigger.TextOnly: true`，直接使用MyGo的文字Link并从文字获得自然名称。该入口不能放Box、Row、Column或Icon；它保留MyGo的hover下划线，quiet变体使用语义Foreground，可在返回Element上显式TextColor覆盖。

Muted、Outline、Ghost的普通内容、Button及默认组合Link继承祖先文字颜色和字重。默认组合Link不额外添加文字下划线。Tinted与hover按源的OKLCH相对色和混色计算；输入token已转为sRGB，不能恢复其原始广色域坐标。

实机读屏、触控和跨平台视觉对照仍待验收。
