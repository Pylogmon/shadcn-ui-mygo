# Trace 组合

`TraceGroup`、`TraceLine`、`TraceIcon`、`TraceTitle`、`TraceDescription` 与可折叠槽位对应固定源中的独立组合。静态Line不自动变成按钮；Action、Link、Collapsible分别使用真实原生动作、URL链接与受控展开。

在 Gallery 搜索 **Trace** 或「过程追踪组合」可打开固定指南的 16 个示例、两个基础用法和 Create 专页的 8 个示例。可展开三层步骤、从侧边面板查看文件差异、打开搜索结果，或按原示例的时间间隔播放文字和命令状态。 [固定 Trace 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/trace.mdx) [固定 Create 示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/trace-example.tsx)

Create 的聊天示例在本地播放三轮预设问答，可展开工具的输入和输出、阅读示例 README，并选择批准或拒绝。第三轮等待选择，再播放对应的命令结果与回复。窄窗口会把审批按钮移到完整命令的下方。

```go
conversation.TraceGroup(c, func(c *ui.Context) {
    conversation.TraceLine(c, conversation.TraceLineProps{
        Status: conversation.Complete,
    }, func(c *ui.Context) {
        conversation.TraceTitle(c, "Read project files")
        conversation.TraceDescription(c, "12 files")
    })
    conversation.TraceCollapsible(c, &open, conversation.TraceCollapsibleProps{
        Label: "Build details", Status: conversation.Running,
        KeepMounted: true,
        Trigger: func(c *ui.Context) {
            conversation.TraceTitle(c, "Building native views")
        },
        Content: func(c *ui.Context) {
            control.Input(c, &note, control.InputProps{Label: "Build note"})
        },
    })
})
```

Running使直接Title使用共享Shimmer；Pending降低整行透明度，Error使用Destructive，Complete保持源的MutedForeground。Description为MutedForeground的70%并使用等宽数字。Title默认继承所在Line的状态；传TraceTitleProps可显式覆盖。静态Title不自动增加live announcement。

八套共享样式决定步骤间距、图标尺寸、键盘焦点环和展开面板的内外缩进。Lyra 与 Mira 的步骤文本为 12 DIP，其余为 14 DIP。Description 继承所在行的字号与行高。展开面板继承字号，Mira 延续父级行高，其余样式使用 1.625 倍行高。Running 标题默认用当前主题字号估算 3ch 扫光宽度。需要精确带宽时可组合 `ShimmerText` 并显式传入 `MeasureFont` 或 `Spread`。 [固定 CSS 度量](../pkg/conversation/testdata/trace-marker-style-metrics.json)

`TraceAction` 返回原生按钮，可以在当前构建中读取 `Clicked`。`TraceLink` 提供文字链接。`TraceLinkWith` 将图标、标题、说明和末端图标放进同一个可点击的原生链接。用 `TraceLineProps.Label` 指定朗读名称，整行激活时可读取 `Changed`。两种链接均支持原生 URL 或 Router 导航与 Enter 激活。

`TraceCollapsible` 由调用方持有展开状态，`OnOpenChange` 报告原生触发。使用 `KeepMounted` 时，正文在首次展开时创建，关闭时立即退出输入和无障碍导航，必要时焦点回到触发项。200 ms 的高度与箭头动画可以反转，切换样式后按新的面板尺寸展开。减少动画时直接切换。正文可以组合原生输入、可选择文字、CodeBlock、Dialog、Sheet 或嵌套 Trace。

自定义Trigger中的Error状态应同时传入TraceCollapsibleProps.Status，使外层箭头应用错误色；原生公开API没有后代属性查询。旧TraceStep便利入口已自动传播Status。

旧的Trace(c, state, steps)便利入口继续可用。TraceStep新增Content、Open、KeepMounted、Disabled、URL与OnOpenChange；唯一顶层ID仍使用公开Expanded map，嵌套路径/重复ID/空ID另行隔离，避免同名子步骤互相开关。稳定唯一ID可在重排时保留各记录的原生状态；重复ID使用出现次序作为回退，不能替代应用的记录键。

指南、示例、播放脚本和 Vega 样式的固定来源见 [upstream.json](upstream.json)。真实平台、触控、辅助技术和完整视觉对照仍待验收。
