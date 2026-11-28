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

Line固定源的14DIP字号与行高，其余槽位按源继承祖先字体/字重；Description还继承字号和行高，Content继承字号并使用1.625行高。MyGo没有计算祖先字体getter，Running标题默认3ch带宽只能用原生Theme字体估值；自定义祖先字体不影响实际字形。需要精确带宽时可组合公开ShimmerText并显式传MeasureFont或Spread。

`TraceAction` 返回原生按钮，可以在当前构建中读取 `Clicked`。`TraceLink` 提供文字链接。`TraceLinkWith` 将图标、标题、说明和末端图标放进同一个可点击的原生链接。用 `TraceLineProps.Label` 指定朗读名称，整行激活时可读取 `Changed`。两种链接均支持原生 URL 或 Router 导航与 Enter 激活。

TraceCollapsible由调用方持有open；OnOpenChange报告原生触发。KeepMounted在首次展开前保持惰性，关闭后立即从输入/AX排除正文，并在需要时把焦点返回Trigger。200ms高度与箭头动画可反转，减少动画时直接切换。正文可以组合真实输入、可选择文字、CodeBlock、Dialog、Sheet或嵌套Trace，不保存帧Context/Element。

自定义Trigger中的Error状态应同时传入TraceCollapsibleProps.Status，使外层箭头应用错误色；原生公开API没有后代属性查询。旧TraceStep便利入口已自动传播Status。

旧的Trace(c, state, steps)便利入口继续可用。TraceStep新增Content、Open、KeepMounted、Disabled、URL与OnOpenChange；唯一顶层ID仍使用公开Expanded map，嵌套路径/重复ID/空ID另行隔离，避免同名子步骤互相开关。稳定唯一ID可在重排时保留各记录的原生状态；重复ID使用出现次序作为回退，不能替代应用的记录键。

指南、示例、播放脚本和 Vega 样式的固定来源见 [upstream.json](upstream.json)。真实平台、触控、辅助技术和完整视觉对照仍待验收。
