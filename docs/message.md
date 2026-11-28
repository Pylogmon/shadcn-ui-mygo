# Message 组合

`Message` 保留Sender、Avatar、Header、Footer与正文的便利入口。`MessageWith`、`MessageGroup`、`MessageAvatar`、`MessageContent`、`MessageHeader`和`MessageFooter`对应固定源的独立槽位，正文可以放Bubble、Attachment、Trace、可选择文字与真实原生操作。

```go
conversation.MessageWith(c, conversation.MessageProps{
    Key: "reply-1", Label: "Assistant reply",
}, conversation.MessageSlots{
    Avatar: func(c *ui.Context) {
        display.Avatar(c, display.AvatarProps{Fallback: "AI", Size: 32})
    },
    Header: func(c *ui.Context) { conversation.MessageMetadataText(c, "Assistant · Just now") },
    Content: func(c *ui.Context) {
        conversation.Bubble(c, conversation.BubbleProps{
            Variant: conversation.Secondary,
        }, func() { ui.Text(c, "Ready to review.") })
    },
    Footer: func(c *ui.Context) {
        control.Button(c, "Copy reply", control.ButtonProps{
            Variant: control.Ghost, Size: control.ExtraSmall,
        })
    },
})
```

八套共享样式决定根行和页眉、页脚的字号，以及根行、正文和消息组的间距。Lyra 和 Mira 的根行间距为 6 DIP，正文槽位间距为 8 DIP，其余样式分别为 8 和 10 DIP。正文占可用剩余宽。头像至少宽 32 DIP，位于底部，有页脚时向上移动 32 DIP。End 反转原生布局并保留头像、正文、页脚的构建与 Tab 顺序，RTL 遵循逻辑方向。 [固定 CSS 度量](../pkg/conversation/testdata/message-style-metrics.json)

默认 `Sender` 标题以及用 `MessageMetadataText` 构建的页眉和页脚文字，在 Sera 下按当前语言显示大写并保留原无障碍名称。自定义页眉和页脚可以直接放入链接、按钮和编辑器。

Bubble、Header/Footer会自动采用Message的End规则。其它直接组件可用MessageSlot(c, element)显式应用同一规则，它不增加布局wrapper；普通裸Text不会被当成data-slot强制靠尾。MyGo没有公开后代data-slot查询，因此Ghost正文需声明MessageProps.Ghost以移除metadata水平padding。使用MessageSlots.Children完全自组根内容时，若包含Footer，需声明HasFooter以应用Avatar位移。

Label命名整个原生Article；Sender同时生成默认Header，是兼容入口。只需要无可见Header的语义名称时使用Label。稳定Key保留消息重排/前插后的编辑器身份、焦点与选区；回调和返回的Element只在当前构建中使用。流式内容、动作、分支与错误展示由应用模型组合，不自动启动AI或上传服务。

## Gallery 示例

在 Gallery 搜索 **Message** 或「消息组合」，通过「消息配置」切换固定版本的 19 个配置。包括六个指南预览、三个内联用法、两个独立示例以及八个 Create 示例。固定 primitive、Vega 样式和示例源码都有校验记录。 [上游清单](upstream.json) [离线头像来源](../internal/gallery/message-assets/README.md)

群聊示例保留消息侧向、头像占位、消息分组和状态提示。附件组分别横向滚动图片与文件。消息交互示例可复制完整 Markdown 回复，成功后显示两秒确认，也可切换或撤销赞踩。下载、重试和其他演示按钮的实际业务行为由应用接入。平台实机、读屏、触控和完整视觉对照仍待验收。
