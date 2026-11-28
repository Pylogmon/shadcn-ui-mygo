# 富内容 Tooltip

`desktop.TooltipWith` 在独立原生 Flyout 中组合文字、图标、Kbd 或分段排版，可以超出父窗口。保留的 `Tooltip` 简写继续接受字符串。

```go
desktop.TooltipWith(c, host, "save-hint", saveButton,
    desktop.TooltipProps{Description: "Save changes with S"},
    func(child *ui.Context) {
        ui.Text(child, "Save Changes")
        display.Kbd(child, "S")
    })
```

每个 Host 显式绑定父窗口，并由 `BeginFrame` / `EndFrame` 管理消失的触发器。内容回调使用传入的 child Context，只能构建非交互视觉内容；不能捕获父窗口 Context、Element 或旧帧。`Description` 是必填的无障碍描述，内容的应用状态改变时增加 `Revision`。视图卸载会关闭窗口并清理回调。

Tooltip 的气泡、箭头和 Kbd 跟随八套共享样式。样式提示使用反色背景，内部的 `Kbd` 自动使用反色键帽和紧凑右侧留白。`KbdProps.InTooltip` 也可在自定义提示里显式应用反色键帽。窗内入口共享气泡样式。切换主题时，打开的独立提示保留当前窗口和触发器焦点。 [固定样式度量](../pkg/desktop/testdata/shadcn-tooltip/style-metrics.json)

窗口视图调用 `desktop.BindHost(c, host)` 后，`NumberInput.Stepper` 内置的加减按钮提示也自动走这个 Host，与显式调用 `desktop.Tooltip` 的默认外观和交互一致。绑定按窗口隔离；`BindHost(c, nil)` 清除路由，没有绑定的独立窗口使用同窗提示。

Tooltip 不抢焦点，整个窗口穿透鼠标。悬停或键盘聚焦触发器时显示。Escape 关闭后保持抑制，直到指针与键盘焦点离开，避免立即重开。需要交互内容时使用 HoverCard。默认立即打开，仍支持 OpenDelay / CloseDelay、Disabled、MaxWidth 和 OnOpenChange。

独立窗口和窗内 Tooltip 都保留关闭视觉提示时的无障碍描述。触屏轻点直接操作触发器，鼠标悬停与键盘聚焦仍可显示提示。MyGo 将靠近触发器的手指引向该控件时，也按触屏输入处理。启用跟随指针的独立提示会忽略触摸产生的模拟鼠标位置。窗内提示根据输入方式决定是否参与切换，触屏悬停和 `HoverOnly` 的键盘焦点都不会抢占其他正常显示的提示。 [固定 Base UI 触发器](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/tooltip/trigger/TooltipTrigger.tsx)

默认在按下触发器时关闭已显示的提示，并取消等待打开的提示。按钮的正常激活照常处理。鼠标移开后再次悬停会重新计时，即使按钮仍保留鼠标焦点。给独立窗口入口设置 `TooltipProps{KeepOpenOnPress: true}` 可以在触发器按下或激活时保留提示，仍可用 Escape 关闭。[固定 Base UI 触发器按下和点击行为](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/tooltip/trigger/TooltipTrigger.tsx#L269-L281)

设置 `TooltipProps{HoverOnly: true}` 可仅由悬停触发视觉提示，焦点不会打开或维持提示，也不会跳过 `OpenDelay`；指针离开后按 `CloseDelay` 关闭，Escape 后移出再移入可重新触发。默认 `false` 保留键盘聚焦显示，所有模式都保留触发器的无障碍描述和正常键盘焦点。该选项适用于 `Tooltip`、`TooltipWith` 及对应的 Native 入口；`overlay.InWindowTooltip` 和兼容入口也接受 `HoverOnly`，继续使用 MyGo 的原生 Tooltip 延迟与关闭策略。

给独立窗口入口设置 `TooltipProps.TrackCursorAxis`，可以让悬停打开的提示随指针移动。`TooltipCursorX` 跟随横向，纵向沿用触发器的位置。`TooltipCursorY` 跟随纵向，横向沿用触发器的位置。`TooltipCursorBoth` 跟随两轴。默认 `TooltipCursorNone` 始终定位到触发器。由键盘打开的提示在整个显示期间都定位到触发器。跟随使用同一个原生窗口，继续应用打开和关闭延迟。Gallery 的「工具提示跟随指针」提供三种方式。 [Base UI Tooltip 位置设置](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/tooltip/positioner/TooltipPositioner.tsx#L43-L77)

`AlignOffset` 沿提示与触发器共享的边移动窗口，可与 `TrackCursorAxis` 一起使用。能够读取实际窗口位置时，样式提示的箭头仍朝向原来的触发器或指针。 [方向与偏移](direction.md#弹出层悬停卡片和工具提示)

样式和平台主题入口都可用 `TooltipProps.Open` 绑定应用中的 `*bool`。直接改值可以开关提示，`OnOpenChange` 则报告悬停、Escape、组内切换或原生窗口关闭。省略 `Open` 时，`DefaultOpen` 只在首次创建时生效。应用直接打开的提示跟随触发控件，指针进入触发控件或控件获得键盘焦点后恢复普通延迟规则。组内仍同时显示一条提示，切换时旧提示的绑定会先更新。Gallery 的「应用控制的工具提示」可以用按钮试用。 [Base UI Tooltip 打开状态](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/tooltip/root/TooltipRoot.tsx#L31-L58)

把同一个 `desktop.TooltipGroup` 传给同一父窗口内各提示的 `TooltipProps.Group`，它们就会互相接替。组内提示显示时，或关闭后 400 毫秒内，移向同组另一个触发器会立即显示提示。可以用 `TooltipGroup.Timeout` 调整这段时间。设为负数时，从已显示的提示直接移到同组触发器仍会立即切换；先移出提示组，再悬停则使用原来的打开延迟。切换时清除旧提示的退场画面，并先报告旧提示关闭，再报告新提示打开。构建触发器的先后顺序不影响这些行为。[Base UI 提示组](https://base-ui.com/react/components/tooltip#provider)

`Placement` 接受十二种物理位置。可用 `Side` 选择物理侧或阅读方向的起始／结束侧，已有的 `TooltipTop` 到 `TooltipInlineEnd` 仍可使用。`Align` 接受 `PopupAlignStart`、`PopupAlignCenter` 和 `PopupAlignEnd`，指定后会覆盖 `Placement` 中的对齐方式。独立窗口由系统翻转或移动后，箭头与 150 毫秒入场动画根据实际位置朝向触发器。几何未知时只淡入和缩放。箭头由 10 DIP 的方形旋转 45 度形成，Lyra 与 Sera 使用直角。原生窗口四周保留 7 DIP 透明空间，`Gap` 量到外窗口边缘。 [方向与对齐](direction.md)

`NativeTooltipWith` 接受相同的富内容与描述，保留独立窗口的平台主题，不绘制 styled 箭头。MyGo 没有 OS Tooltip widget 接口，因此它是平台主题的 Flyout。原有 `NativeTooltip`、同窗兼容 API 与 HoverCard 行为保留；菜单透明预设不会改变 Tooltip 自己的动画。

运行 `go run ./examples/tooltip-composition` 或 `make tooltips-app`，可操作固定源的八种配置（含六个侧向按钮）、状态更新与平台主题切换。Disabled 例使用外层容器承载提示。原文、许可、SHA 与配置映射见 [source archive](../pkg/desktop/testdata/shadcn-tooltip/README.md)。真实平台的完整辅助技术与多显示器验收仍需完成。

## Gallery 上游示例

搜索 **Tooltip** 或「工具提示组合」可打开六个文档和八个 Create 配置。可试用四个物理位置、两个随语言镜像的位置、英阿希翻译、禁用按钮说明、带快捷键提示、图标按钮、本地链接以及长文和分段提示。平台主题使用方括号显示快捷键，样式主题显示原生键帽。用 Tab 聚焦时，按 Escape 可关闭提示并保留焦点。[固定文档](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/tooltip.mdx) · [Create 配置](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/tooltip-example.tsx)
