# Button

`control.Button` 提供 Default、Secondary、Outline、Ghost、Soft、Link 六种变体；`control.StyleButton` 可将同样的外观应用到原生菜单或对话框触发器。

## 按钮样式

Gallery 的 **Button and input style** 可切换 Vega、Nova、Maia、Lyra、Mira、Luma、Rhea 和 Sera。各样式使用固定上游的按钮高度、间距、图标尺寸、圆角、描边背景和焦点环。Sera 绘制大写字样，辅助技术继续读取原标签。按钮组的外角沿用对应样式。选择随 Gallery 预设保存，也可以撤销和重做。

```go
design := theme.Controller{Style: theme.StyleMira}
design.Apply(c)
control.Button(c, "应用", control.ButtonProps{})
```

局部预览可设置 `theme.Tokens.Style` 并用 `theme.Scope` 应用。未指定时使用 Vega。应用仍可以设置 `ButtonStyle`，为按钮及按钮组的文字和外角单独覆盖共享样式。 [固定样式对照](../pkg/control/testdata/shadcn-button-styles/README.md)

## 按钮组

`ButtonGroup` 拼接组内的按钮、`Input`、`InputGroup` 和 Select，保留原生焦点与输入。独立原生控件可用 `ButtonGroupItem` 加入。`ButtonGroupText` 可作为标签、单位或前缀，`ButtonGroupTextWith` 还可带图标和显式的辅助技术名称。分隔线跟随组的方向和输入边框色，两端各留 1 DIP。

Luma、Rhea 和 Sera 的组内有 Outline 按钮时，相邻字段使用同一套描边，焦点与错误仍使用各自的语义色。Sera 的组内文字按当前语言显示大写，辅助技术读取原名称。Sera 的普通输入框带 16 DIP 水平内距。 [按钮组 Gallery 示例](../examples/control-compounds/README.md)

## 颜色与变体

```go
// Soft 默认使用当前主题的 Primary 色。
control.Button(c, "查看详情", control.ButtonProps{Variant: control.Soft})

// 五种变体都可通过 Color 设置颜色。
green := ui.RGB(22, 163, 74)
for _, variant := range []control.Variant{
    control.Default, control.Outline, control.Soft, control.Link, control.Ghost,
} {
    control.Button(c, "确认", control.ButtonProps{Variant: variant, Color: &green})
}

// 危险操作通过 Soft + 主题危险色表达。
tokens := theme.TokensOf(c)
control.Button(c, "删除", control.ButtonProps{
    Variant: control.Soft,
    Color: &tokens.Destructive,
})
```

`ButtonProps.Color` 类型为 `*ui.Color`，支持主要（Default）、描边（Outline）、柔和（Soft）、链接（Link）和幽灵（Ghost）变体。nil 使用各变体主题配色，彩色文字仍参与可读性校正；Secondary 继续使用主题次要色。可显式指定黑色、透明色或半透明色，`StyleButton` 同样支持。

| 变体 | 自定义颜色的作用 |
| --- | --- |
| Default | 填充背景；悬停／按下为颜色自身透明度的 80%；文字和图标根据填充色与主题背景的合成结果，自动选择对比度较高的黑色或白色 |
| Outline | 派生可读文字、图标和原始色描边；静止背景透明，悬停／按下使用原始色浅背景，亮色主题为 10%，暗色主题为 20% |
| Soft | 派生可读文字、图标及原始色浅背景；亮色主题背景为 10%，悬停／按下为 20%；暗色主题分别为 20%／30% |
| Link | 派生可读文字和图标；保留透明背景与悬停下划线 |
| Ghost | 派生可读文字和图标；默认透明背景，悬停／按下使用同色浅背景，亮色主题为 10%，暗色主题为 20% |

上述透明度与自定义颜色自身的透明度相乘。五种变体的焦点边框和焦点环均跟随自定义颜色：边框透明度为 40%，焦点环在亮色主题下为 20%、暗色主题下为 40%。`Invalid` 仍优先使用主题危险色提示错误。

原 `control.Destructive` 已替换为 `control.Soft`。旧用法迁移为 `ButtonProps{Variant: control.Soft, Color: &tokens.Destructive}`，可保留原有危险操作外观。Gallery 的 Buttons 展示默认 Soft，Themes 页演示成功、警告、危险色；固定源组合中的 Destructive 示例也通过此方式保留。

尺寸、图标、Loading、Disabled、Invalid 和原生按钮的键盘／可访问性行为沿用其他变体。字号与系统缩放规则见 [控件字号与窗口上下文](control-capabilities.md)，完整源组合见 [Button compositions](../examples/button-composition/README.md)。

彩色小字现在通过 `theme.ReadableForeground` 对实际承载面校正，默认目标 4.5:1；背景、边框和焦点仍使用原始 Color。`Surface` 可覆盖承载背景，库的 Card/Sidebar/Popover 自动声明作用域；自定义容器用 `theme.WithSurface`。HighContrast 使用增强目标与主题焦点色。这些是原生扩展，公开 API、状态/动画策略及兼容性见 [可读彩色文字](readable-color.md)。
