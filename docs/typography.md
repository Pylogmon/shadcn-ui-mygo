# Typography 与 Kbd

固定上游的 Typography 是一组排版示例，并不默认安装全局样式。`Typography` 保持单块组合，`TypographyProse` 为本模块的段落、标题、列表与表格管理示例中的文档间距。

在 Gallery 搜索 **Typography** 或「排版组合」可试用固定指南的 15 个示例。完整文章保留原文、列表、表格和返回文章开头的行内链接。多语言示例可在英语、阿拉伯语和希伯来语之间切换，并随语言改变方向。独立示例展示四级标题、段落、块引用、表格、列表、行内代码及四种辅助文字样式。 [固定 Typography 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/typography.mdx)

```go
display.TypographyProse(c, func(child *ui.Context) {
    display.Typography(child, "A clear interface", display.H2)
    display.TypographyRich(child, display.Paragraph, func(inline *ui.Context) {
        ui.Text(inline, "Build with ")
        ui.RichText(inline, display.TypographyCodeSpan(inline, "ui.Context"))
        ui.Text(inline, " and read the ")
        display.TypographyLink(inline, "guide", "https://example.com/guide")
        ui.Text(inline, ".")
    }).Selectable()
})
```

标题公开原生 heading rank；H2 有实际底部分隔线。段落、Lead、Small、Muted、引用和代码采用固定字体大小、行距、字重与 tracking；引用边框跟随逻辑起始侧。原生字体的真实字形盒可能大于 CSS leading-none 的数值，不用固定高度裁掉字形。

TypographyRich 的回调只构建原生 inline Text/Link/RichText；布局控件应放在外面。TypographyCodeSpan 有真正参与行内布局的背景与 padding。Selectable 是返回 Element 的原生能力。链接保留实际 URL/Router 和 Enter 激活，并根据承载背景调整主题链接色的对比度。

独立代码块的外层对齐可用 `TypographyWith(c, text, display.InlineCode, display.TypographyProps{AlignSelf: ui.Center})` 或 `TypographyCodeWith(c, text, display.TypographyProps{AlignSelf: ui.Center})` 设置。新入口的 AlignSelf 零值为 `ui.Start`；原 `Typography` 各样式与 `TypographyCode` 的默认布局保持兼容。

TypographyList 接受带稳定 Key 的 Text 或 Content，支持无序与有序原生 list/listitem、逻辑侧标记与动态重排。TypographyTable 是静态语义表格，包含 column header、row、cell、交替背景和横向滚动。默认等宽，可开启 `SizeColumnsToText`，根据当前字体测量标题和普通单元格，为内容较长的列分配更多空间。同一列的表头和单元格共用宽度。空间不足时表格可横向滚动，也可用 `MinWidth` 提高最小表宽。使用自定义 `CellContent` 时按表头文字测量。需要大数据虚拟化、排序和选择时使用 Table/DataTable 模块。

Prose 只管理本模块 helper 的流式间距。任意原始 UI sibling、嵌套业务组件的外边距由应用安排；不存在隐含的全局 CSS。

```go
display.KbdShortcut(c, ui.Cmd|ui.Shift, "K")
display.KbdGroup(c, func(child *ui.Context) {
    display.Kbd(child, "Ctrl")
    display.KbdWith(child, "K", display.KbdProps{InTooltip: true})
})
```

Kbd 的高度和最小宽度随当前样式取 20 或 22 DIP。Mira 使用 10 DIP 文字，其余样式使用 12 DIP。分组间距为 4 DIP，可放图标或非交互 Content。Label 和 Description 命名原生文字目标，外围按钮接收点击和键盘输入。

`KbdProps.AlignSelf` 对齐整个键帽；`KbdGroupWith(c, display.KbdGroupProps{AlignSelf: ui.Center}, content)` 和 `KbdShortcutWith(c, modifiers, key, display.KbdGroupProps{AlignSelf: ui.Center})` 对齐整个分组。零值与原有便捷入口均保留 `ui.Start`；Center/End 保持自然宽度，返回元素仍可链式覆盖对齐。

快捷键按实际平台显示修饰符。InTooltip 采用固定源的逆色样式。字体使用当前 native Theme.Font 的正文字体，避免继承局部 monospace；返回 Element 的 Font 仍可显式覆盖。应用选择字体时应同时设置其原生 scoped Theme.Font，而非仅修改一个父 Element。

21 项聚焦检查覆盖排版像素、间距/作用域、原生链接与选择、列表/表格语义、RTL、稳定身份、键帽组合与原生按钮激活、平台修饰符及字体覆写。完整字体、辅助技术与跨平台视觉矩阵继续验收。固定来源见 [upstream.md](upstream.md)。
