# Resizable 可调整面板

在 Gallery 搜索 **Resizable** 可打开「可调整面板组合」。配置菜单包含五个文档配置和五个 Create 配置，涵盖横向、纵向、嵌套、带手柄、英阿希三语和实时百分比。每个配置记住自己的面板大小，嵌套的两组比例分别保存。

拖动分隔条，或按 Tab 聚焦后用方向键调整。Gallery 示例每次按方向键移动 5 个百分点。Home 和 End 移到允许的两端，受控示例的左侧面板保持在 20% 至 70% 之间，两个面板实时显示各自的比例。[固定文档](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/resizable.mdx) · [Create 源配置](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/resizable-example.tsx) · [上游依赖锁定](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/pnpm-lock.yaml)

## Go API

把 `display.ResizableLayout` 持有在调用方状态里，再传给 `display.ResizablePanelGroup`。给每个面板指定稳定的 `ID`。初次显示时使用 `DefaultSize`，后续读取布局里的比例。用 `encoding/json` 可以保存和回载这份布局。`OnLayout` 会在交互改变比例时收到一份布局副本。

把保存逻辑放在 `OnLayoutCommitted`，拖动松手时会收到一次最终布局，键盘完成调整时会立即收到。取消拖动会恢复起始比例，也保留面板原先记住的展开尺寸。初次显示、应用直接设置布局、取消拖动和松手时回到起始比例都不会触发提交回调。`OnLayout` 仍可用来刷新实时显示，两个回调各自收到独立的布局副本。[固定版布局回调](https://github.com/bvaughn/react-resizable-panels/blob/4.5.8/lib/components/group/Group.tsx#L256-L277)

在 `ResizablePanelProps.OnResize` 中可以读取单个面板的实际尺寸。事件包含面板 `ID`、沿调整轴测出的 DIPs，以及扣除分隔条空间后的占比。第一次测量的 `Previous` 为 `nil`，后续事件带上次读数。窗口变宽时，即使布局占比没变，实际宽度变化也会触发回调。这个回调也会报告滚动视口外已经参与布局的面板。 [固定版面板回调契约](https://www.npmjs.com/package/react-resizable-panels/v/4.5.8)

使用 `ResizablePanelGroupWith` 可以在当前构建中按 `ID` 操作面板。`Resize` 传百分比，`ResizeDIPs` 传实际长度。`Collapse` 保留该面板上一次展开的尺寸，`Expand` 尝试恢复。`Panel` 可读取布局占比、上次原生测得的 DIPs 和折叠状态。操作按请求顺序使用当前约束，生效时触发 `OnLayoutCommitted`。更换布局绑定或移除面板后，旧请求会失效。

```go
group := display.ResizablePanelGroupWith(c, &layout, props)
if ui.Button(c, "Expand tools").Clicked() {
    group.Expand(c, "tools")
}
```

`Vertical` 切换纵向布局，`WithHandle` 显示手柄，`Step` 调整键盘步长，默认每次移动 2 个百分点。F6 和 Shift+F6 在当前组的分隔条之间循环。可用 `SeparatorLabel` 给面板后方的分隔条提供适合当前语言的可访问名称。

双击分隔条会按布局顺序恢复相邻面板中第一个显式设置的 `DefaultSize`，并遵守当前尺寸约束。一次点击只会聚焦分隔条。

分隔线和手柄使用主题的边框色。手柄为 4 × 24 DIP，随分隔线方向旋转。Lyra 与 Sera 使用方角，其余六套共享样式使用主题的 `rounded-lg` 圆角。键盘聚焦时，1 DIP 焦点环沿分隔线绘制。原有 `Resizable` 双面板入口使用 MyGo 原生 Split 外观。

分隔条向辅助技术报告它所控制面板的当前比例，以及在这条分隔线上用 Home 和 End 能达到的两端。控制目标是布局列表中紧挨分隔条之前的面板。若该面板允许折叠，Enter 会在当前约束下折叠它或恢复上次展开的尺寸。应用直接载入布局并折叠面板时，也会记住该面板折叠前显示的尺寸。初次显示就已折叠时，Enter 会尝试展开到允许的最小尺寸。[分隔条无障碍规范](https://www.w3.org/WAI/ARIA/apg/patterns/windowsplitter/)

分隔条的抓取范围以分隔线为中心。系统主指针为鼠标、触控板或笔时默认宽 10 DIP，触屏等低精度指针默认宽 20 DIP。可通过 `ResizeTargetMinimumSize` 的 `Fine` 和 `Coarse` 分别指定宽度。抓取范围限制在面板组内，分隔线仍占 1 DIP。平行分隔条的抓取范围重叠时，取画面中偏右或偏下的分隔条。滚动容器里，从抓取区域开始的触摸拖动由分隔条接收，松手提交，系统取消时恢复起始比例。[固定版默认尺寸](https://github.com/bvaughn/react-resizable-panels/blob/4.5.8/lib/components/group/Group.tsx#L48-L52) · [固定版抓取区域](https://github.com/bvaughn/react-resizable-panels/blob/4.5.8/lib/global/dom/calculateHitRegions.ts)

`DisableCursor` 关闭分隔条专用的调整尺寸光标，拖动和键盘调整仍可使用。 [固定版面板组配置](https://www.npmjs.com/package/react-resizable-panels/v/4.5.8)

真实触摸、读屏和完整平台视觉验收见 [验收清单](parity.md#cross-cutting-acceptance-gates)。
