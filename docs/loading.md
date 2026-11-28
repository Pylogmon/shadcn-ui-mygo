# 加载指示

Spinner 使用固定上游的 Lucide Loader2 轮廓，16 DIP 默认大小，一秒匀速旋转一周。图形继承实际当前文字颜色，因此可放入按钮、Badge、InputGroup 或 Empty；在返回 Element 上设置 TextColor/Size 同样生效。

```go
display.Spinner(c, display.SpinnerProps{
    Size: 24, Label: "Refreshing workspace",
    Description: "Your changes are being synchronized",
})

display.Spinner(c, display.SpinnerProps{Decorative: true})
```

默认向原生可访问性公开有名称的未知进度，保留原有 Native Go 语义。已有父控件播报加载状态时可设置 Decorative，避免重复目标。Spinner 不增加键盘停靠点。Static 禁用旋转；桌面 ReduceMotion 和 instant frame 也始终显示同一个静止图形，重绘其他控件时不会偷偷改变角度。

`SpinnerProps.Icon` 可以替换图形。传入 MyGo 的 `*ui.SVG` 后，尺寸、文字颜色、原生未知进度和旋转行为都沿用普通 Spinner。Gallery 的自定义示例使用同一 Lucide 版本的 Loader 图形。[图标清单](../internal/indicator/manifest.json)

Skeleton 默认 16 DIP 高且占满可用宽度，颜色为 Muted；Circle 用高度作为直径。Width、Height 为零使用默认；非法非有限尺寸回退为有限布局并标记 Invalid。返回值可继续设置百分比宽度、圆角、背景或布局。

```go
display.Skeleton(c, display.SkeletonProps{Circle: true, Height: 40})
display.Skeleton(c, display.SkeletonProps{}).WidthPercent(75)
```

矩形骨架的圆角跟随 `theme.Tokens.Style`。Vega、Nova 和 Mira 使用主题圆角的 0.8 倍，Maia 使用 1.4 倍，Luma 和 Rhea 使用 1.8 倍，Lyra 和 Sera 使用方角。圆形骨架继续按高度绘制。

脉冲按固定 Tailwind 默认的两秒周期、cubic-bezier(.4,0,.6,1) 在不透明度 1 与 0.5 之间变化。`Static`、减少动态效果或即时帧均跳过循环。恢复普通偏好后重启脉冲，移除控件后停止重绘。

Busy Button 与公开 Spinner 共用同一图形与动画；真实按钮继续承担 Busy、Disabled 和原生激活。图标字节、许可证和哈希在 `internal/indicator`，macOS 包携带 Lucide 许可证。源映射见 [upstream.md](upstream.md)。

像素、匀速周期、动态偏好、原生未知进度、尺寸/颜色继承及移除后的空闲行为已有检查。真实屏幕阅读器与完整平台/字体/视觉矩阵仍需验收。

在 Gallery 搜索 **Spinner** 可打开 14 个配置，涵盖付款条目、不同大小、按钮、徽章、输入组合和空状态。创建示例中的 Submit 和验证条中的 Send 保留独立操作。演示操作在本地显示结果。

搜索 **Skeleton** 可在 Data & display 打开 13 个配置。文档版卡片的媒体占位为 16:9，Create 版为 1:1。两版保留各自不同的表单高度和表格行数。占位形状对读屏隐藏，外层提供统一的忙碌状态。两张配置卡共用暂停开关，也随系统的减少动态效果设置停动。[上游清单](upstream.json)

## 进度条

`ProgressWith` 可以在同一个组件里排标题、进度值和进度条。两种进度条 API 都默认接收 0 到 1 的比例。在默认范围里，负数表示未知进度。传入 `Range` 后，组件接收该范围的原始数值，读屏可获得同样的最小值、最大值和当前值。

```go
parts := display.ProgressWith(c, 56, display.ProgressProps{
    Label: "Upload progress",
    Range: &display.ProgressRange{Min: 0, Max: 100},
}, display.ProgressSlots{
    Label: display.ProgressLabel,
    Value: display.ProgressValue,
})
parts.Root.MaxWidth(384)
```

`Range` 支持负数，数值超出边界时贴近最近的端点。范围无效时使用默认比例。`Indeterminate` 可显式表示未知进度，自定义范围中的非有限数值也视为未知。填充宽度按完成比例计算。 [固定 Base UI 进度条范围与填充](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/progress/indicator/ProgressIndicator.tsx#L20-L31)

默认显示完成百分比。`Locale` 可本地化百分号位置和数字。`Format` 接收 MyGo 的 `i18n.NumberOptions`，例如保留两位小数，按 `Locale` 或当前窗口的格式区域显示原始数值。启用任一选项时，可以用 `ValueText` 单独设置读屏文案。旧用法中的 `ValueText` 同时用于可见值和读屏值。 [固定 Base UI 进度值](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/progress/root/ProgressRoot.tsx#L26-L56)

`parts.Reading` 提供当前范围、界限内的数值、格式化文案和状态。状态包括 `ProgressIndeterminate`、`ProgressRunning` 和 `ProgressComplete`。未知进度时用状态判断，`Value` 此时等于范围下限。可用 `ProgressSlots.ValueContent` 根据整份读数自定义可见值。两种进度条都支持 `DescribeValue` 生成读屏文案。显式 `ValueText` 优先，回调返回空字符串时沿用格式化文案。[固定版状态与读屏文案](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/progress/root/ProgressRoot.tsx#L26-L56) · [固定版可见值](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/progress/value/ProgressValue.tsx#L23-L37)

返回的 `Track` 和 `Indicator` 可在当前帧内分别设置样式。可见标题与原生进度关联。实际数值立即更新，组合式进度的填充在 150 毫秒内过渡。开启减少动态效果后，填充立即到位，未知进度保持静止。简版 `Progress` 继续使用 MyGo 原生的圆头填充。

两种入口的轨道高度和圆角都跟随共享样式。默认高度从 Sera 的 2 DIP 到 Maia 和 Luma 的 12 DIP，可用 `ProgressProps.Height` 覆盖。`ProgressLabel` 和 `ProgressValue` 也应用样式的字体尺寸。Sera 按当前语言把可见标签转成大写，读屏仍使用调用方提供的标签。切换样式时，正在进行的填充动画会继续。 [八套固定样式度量](../pkg/display/testdata/shadcn-loading/style-metrics.json)

在 Gallery 搜索 **Progress** 可找到 9 个配置，包括 500 毫秒后从 13% 跳至 66% 的演示、可用键盘调节的滑块、阿拉伯语和希伯来语布局，以及四项文件上传列表。示例中的数值和剩余时间来自固定上游版本。[上游清单](upstream.json)
