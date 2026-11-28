# ScrollArea 与 AspectRatio

ScrollAreaWith 把布局 Root 与 MyGo 滚动 Viewport 分开。竖向、横向和双轴分别使用 `ui.Scroll`、`ui.ScrollHorizontal`、`ui.ScrollBoth`，滚动条的样式、尺寸、显示、拖拽和输入均由 MyGo 统一处理。组件库不单独绘制滚动条。

```go
var position ui.ScrollState

parts := display.ScrollAreaWith(c, display.ScrollAreaProps{
    Label: "Project notes", State: &position,
    Orientation: ui.Horizontal | ui.Vertical,
    Scrollbars: display.ScrollbarsAuto,
    OnScrollSettled: func(p display.ScrollAreaPosition) { savePlace(p.X, p.Y) },
}, func(child *ui.Context) {
    buildNotes(child)
})
parts.Root.Size(360, 240).Radius(8)
```

零 Orientation 是竖向，支持横向与双轴。零 State 使用实例本地状态；提供指针可在离页后保留位置。Root 用于 Size/Border/Radius，Viewport 用于实际原生滚动配置。兼容 ScrollArea 保持返回真实竖向 viewport 的旧契约。

默认 `ScrollbarsAuto` 使用 MyGo 的悬停与拖动显示策略；`ScrollbarsAlways` 映射到 `KeepScrollbars(true)`，在对应轴溢出时保持显示；`ScrollbarsHidden` 映射到 `Scrollbars(false)`，隐藏滚动条但保留原生滚轮、键盘和 AX 滚动。双轴角落、RTL 位置及横向逻辑坐标均遵循 MyGo。

滚动条使用当前 MyGo 主题的 `Scrollbar` 与 `ScrollbarWidth`，与应用的其他原生滚动区域一致。需要调整时在应用主题中统一设置。滚动条不增加独立 Tab 目标，键盘与无障碍滚动由真实 Viewport 处理。

视口失去溢出后，Tab 和 Shift+Tab 会从当前焦点继续向前或向后移动。内容一屏装得下时，后续 Tab 遍历会跳过视口本身，仍可进入其中的控件。

当键盘焦点在视口上且只有横向内容溢出时，Home／End 到达阅读方向的首尾，Page Up／Page Down 横向翻页。LTR 从左侧开始，RTL 从右侧开始。双轴视口出现纵向溢出时，这些键交回原生纵向滚动。视口内的编辑器继续处理自己的光标按键。

父字体、当前颜色、完整自定义 token 和内部编辑器身份均保留。原来的独立 `ScrollBar` / `ScrollBarProps`、自绘条部件以及 `NativeScrollbars`、`Thickness`、`MinThumbSize`、`FocusableScrollbars` 参数已移除。原有调用应删除这些参数，直接使用 MyGo Viewport 与应用主题。

OnScroll 在本帧原生 layout/clamp 后的 Draw 中报告接受的位置，初始放置静默，应用更改 offset 也会通知。Root.Changed 在一次修正构建中报告。回调可以改位置，下一帧重新报告最终接受值；稳定位置不持续重绘。

`OnScrollSettled` 适合保存位置。滚动位置连续 100 毫秒没有变化且原生 `ScrollTo` 动画结束后，它会报告一次最终坐标和当前范围。挂载和更换 `State` 绑定时使用新位置作为起点，后续滚动才触发通知。实时显示继续使用 `OnScroll`。[固定版滚动结束计时](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/scroll-area/viewport/ScrollAreaViewport.tsx)

从 `parts.Overflow` 可读取最近一次原生测量。`HasX` 和 `HasY` 表示两轴是否可滚动，`XStart`、`XEnd`、`YStart`、`YEnd` 表示对应方向还有内容，可以用来显示渐隐提示或启用方向按钮。RTL 布局下横向起点在右侧。`OverflowEdgeThreshold` 可为每条边设置 DIP 阈值，隐藏内容严格超过阈值才报告该边。负数和非有限值按零处理。`OnOverflowChange` 会报告首次测量及后续变化，包括尺寸和阈值变化。[固定版边缘计算](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/scroll-area/viewport/ScrollAreaViewport.tsx)

### 滚动边缘渐隐

设置 `Fade` 后，滚动视口只在还有内容可滚入的一侧渐隐。到达某条边时该边恢复清晰。一屏装得下时，整个视口都清晰。渐隐使用透明遮罩，背景和边框可放在外层 `Root`。 [固定 scroll-fade 源码](../internal/shimmer/testdata/shadcn/tailwind.css#L158)

```go
parts := display.ScrollAreaWith(c, display.ScrollAreaProps{
    Label: "Photo strip",
    Orientation: ui.Horizontal,
    Fade: display.ScrollAreaFade{
        Edges: display.ScrollAreaFadeHorizontal,
        InlineEnd: display.ScrollAreaFadeDepth{DIPs: 24},
    },
}, buildPhotos)
```

`Edges` 可指定横向、纵向、双轴或单独的边。`InlineStart` 和 `InlineEnd` 随 RTL 镜像，`Left` 和 `Right` 始终指物理左、右侧。将 `Edges` 设为零可关闭渐隐。各边默认最大深度为轴长的 12%，上限 40 DIP。可以用 `Depth` 统一设置深度，也可以按逻辑边覆盖，用 `DIPs` 或 `Percent` 指定尺寸。`RevealDistance` 默认 96 DIP，表示沿滚动方向需要多少距离才能达到最大深度。 [scroll-fade 用法](https://ui.shadcn.com/docs/utils/scroll-fade)

需要通过按钮或快捷键滚动时，在当前构建中调用 `parts.ScrollTo(c, x, y, animation)`。坐标遵循 MyGo 的逻辑滚动方向，`math.MaxFloat32` 表示对应轴的末端。

```go
if ui.Button(c, "Back to top").Clicked() {
    parts.ScrollTo(c, parts.State.X, 0, ui.Smooth)
}
```

开启减少动态效果时，该方法会立即定位到目标。动画已经开始或仍在等待延迟时，打开设置也会直接定位到目标。用户滚动、应用直接设置 `State.X`／`State.Y`、更换绑定或移除组件时会取消该请求。直接使用 `State.ScrollTo` 发起的在途动画需要 MyGo 支持，才能响应中途切换减少动态效果。

在 Gallery 搜索 **Scroll Area** 可打开 6 个固定上游配置，以及可用滚轮或滚动条试用的「滚动区域边缘渐隐」。纵向示例保留 50 个发行标签和每个配置的独立滚动位置，横向示例把 3 张原始照片打包进 Gallery。照片保留作者署名，运行时从本地解码。阿拉伯语和希伯来语示例保留原文标题和从右向左的布局。 [图片来源和校验值](../internal/gallery/scroll-area-assets/manifest.json)

## 图片宽高比

```go
display.AspectRatioWith(c, display.AspectRatioProps{
    Ratio: 16.0 / 9, MaxWidth: 640, Clip: true,
}, func(child *ui.Context) {
    ui.Image(child, artwork).Fill().Fit(ui.Cover)
})
```

AspectRatioWith 默认允许内容溢出，与源 primitive 一致；旧 AspectRatio 保留剪裁契约。支持 Width/MaxWidth/MaxHeight、命名与描述。非正、非有限或无法表示高度的比值回退有限正方形并标记 Invalid；尺寸限制不伪造图片缩放。原生 Image 决定 Cover/Contain。

在 Gallery 搜索 **Aspect Ratio** 可找到 9 个固定上游配置，覆盖 16:9、21:9、1:1 和 9:16。示例复用 Card 已打包的同一张渐变图，并保留上游的灰阶、深色亮度和圆角裁剪。RTL 示例另有阿拉伯语、希伯来语和英语图注。[上游清单](upstream.json)

回归检查将 ScrollArea 与直接使用 MyGo 的滚动区域逐像素、逐位置比较，覆盖明暗主题、自定义原生滚动条颜色与宽度、三种轴向、RTL、显示策略、滚轮与真实拇指拖动，并验证回调、编辑器身份和嵌套滚动。真实触屏、全部平台/辅助技术/视觉与上述运行时动画缺口继续验收。
