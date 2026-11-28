# Attachment 组合

`Attachment` 提供文件图标/图片、标题、描述和独立操作。`AttachmentWith` 暴露Media、Content、Actions、Title、Description、Action和Trigger槽位；Parts只在当前构建中使用，不保存到后续帧。

在 Gallery 搜索 **Attachment** 或「附件组合」可试用固定指南的 6 个示例、一个内联用法和 Create 的 8 个示例。图片缩略图内置，可离线查看。点击整卡链接会交给系统浏览器打开源链接。合同示例支持移除与恢复，研究摘要示例打开原生预览对话框。上传进度、下载和复制操作使用上游的示例数据和按钮，实际传输和文件操作由应用提供。 [固定 Attachment 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/attachment.mdx) [固定 Create 示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/attachment-example.tsx)

```go
conversation.Attachment(c, conversation.AttachmentProps{
    ID: "report", Name: "report.pdf", MediaType: "application/pdf",
    State: conversation.AttachmentUploading, Progress: .64,
    OnCancel: cancelUpload,
    OnRemove: removeAttachment,
})
```

状态为Idle、Uploading、Processing、Error、Done；空值和旧ready值兼容Done。Progress是0到1的显示值。三种Size与水平/竖直Orientation可组合；Image使用真实原生图片、Cover裁剪和ImageAlt。HideMedia可做纯内容组合。上传/处理标题使用共享Shimmer，桌面减少动画下显示静态文字。

八套共享样式分别设置三种尺寸的卡片内边距、标题字号、卡片与媒体圆角，以及键盘焦点环的透明度。Lyra 和 Mira 的默认卡片更紧凑，Lyra 和 Sera 使用方角。附件 ID 在样式切换与重排时保留编辑器焦点和输入法组合。 [固定 CSS 度量](../pkg/conversation/testdata/attachment-style-metrics.json)

`AttachmentProps.AlignSelf` 对 `Attachment` 与 `AttachmentWith` 的外层 Root 生效，零值保留 `ui.Start`；`ui.Center` 在横排中垂直居中、纵排中水平居中。Center/End 不改变附件自然宽度，竖向附件继续保留固定宽度；也可在返回元素或 `Parts.Root` 上链式设置对齐。

`OnOpen` 提供独立的打开动作，`OpenLabel` 可以重命名。在 `AttachmentWith` 中，`Parts.ButtonTrigger` 或 `Parts.LinkTrigger` 将原生按钮或链接覆盖在媒体和正文上。操作区的按钮在上层，各自保留点击、键盘焦点和无障碍名称。正文包含编辑器时可使用 `Parts.Trigger`，由附件根节点处理点击，保留编辑器的输入和选区。取消、重试、下载和移除都是显式回调。

```go
conversation.AttachmentWith(c, props, func(a *conversation.AttachmentParts) {
    a.Media(conversation.AttachmentIconMedia, func(c *ui.Context) {
        ui.Icon(c, fileIcon).Size(20, 20)
    })
    a.Content(func(c *ui.Context) {
        a.Title("Design tokens")
        a.Description("JSON · 2.4 KB")
    })
    a.Trigger("Open design tokens")
})
```

`AttachmentGroup` 和 `AttachmentGroupWith` 提供原生横向视口、吸附和边缘渐隐，调用方可持有 `ScrollState`。默认视口按 Vega 的 4 DIP 留白吸附，LTR 用左侧，RTL 用右侧。滚轮、键盘聚焦和触屏滑动都能停靠到附件卡片。触屏在拖动的手指正常松开且惯性滚动结束后吸附。手势取消时保留当前滚动位置。竖向手势仍可滚动外层。附件 ID 让重排后的焦点和停靠位置跟着原卡片走。首尾受实际可滚动范围限制。 [固定 Vega 样式](../pkg/desktop/testdata/shadcn-menu/shadcn/style-vega.css#L1568)

通过 `AttachmentGroupProps.PaddingStart` 和 `PaddingEnd` 可以设置横向内边距，滚轮、焦点和触屏会按同一内容区域吸附。卡片比内容区域宽时，可以停在卡片仍盖满该区域的任意位置。触屏吸附从这两个参数读取内边距，直接给返回的 `ui.Element` 设置内边距的路径仍需要 MyGo 提供度量接口。

Home 和 End 在视口自身聚焦时滚至首尾。内层编辑器继续处理自己的光标按键。纯水平越界滚动被包含，普通竖直滚动交给外层。边界处混合横向和竖向的输入仍受 `HandleInput` 整包转发限制。

OnDropFiles是可选的原生文件拖入组合；应用收到路径副本并负责验证、传输与持久状态。源Attachment本身也不是上传引擎或自动dropzone。所有回调都在UI构建线程中处理；异步任务通过窗口Update更改应用模型。

原生Theme没有计算祖先颜色getter，上传标题的扫光以CardForeground为基础；自定义父文字色应通过显式组合控制。完整平台、触控、文件拖入、辅助技术和视觉矩阵继续记录在对齐文档。
