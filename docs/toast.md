# Toast 与 Sonner 通知

`Toaster` 使用固定 shadcn/Sonner 的通知样式。默认使用 Popover 语义色，错误通知通过图标表达状态，`RichColors` 可启用状态配色。默认右下、宽 356 DIP、间隔 14 DIP，桌面边距 24 DIP，窄窗口边距 16 DIP。关闭按钮默认隐藏。

`ToastOptions{Layout: overlay.ToastLayoutBase}` 使用 Base Toast 的卡片外观。它在卡片内显示描边动作和关闭按钮，错误图标采用警示色，仅有说明的通知也有可访问名称。纯 Base 通知堆栈默认宽 384 DIP、间距 12 DIP、边距 16 DIP，窄窗口居中。同一位置混合两种卡片时共享 Sonner 堆栈尺寸。

两种卡片都随八套主题切换圆角。Lyra 和 Sera 用方角，Mira 用主题的 `rounded-md`，其余用 `rounded-2xl`。Base 的动作和关闭按钮使用共享 Button 的小号描边和小号图标样式。关闭按钮的可点区域向四周延伸 8 DIP，键盘聚焦卡片时使用 3 DIP 主题焦点环。正在显示的通知切换样式后保留键盘焦点和原有计时。

`ToastOptions.Priority` 默认使用 `ToastPriorityLow`，让读屏软件读完当前内容后再播报。需要立即提醒时，传入 `ToastOptions{Priority: overlay.ToastPriorityHigh}`，组件会用标题和说明请求紧急播报。窗口隐藏或焦点位于通知区时，仍有效的紧急提醒会等到窗口可见且焦点离开通知区后再播报。同一条紧急提醒的正文更新会播报新内容，播报记录随队列跨页面保留。播报优先级可独立于卡片样式和状态配色设置。 [Base UI 1.6.0 源码](https://github.com/mui/base-ui/blob/b34551d644f2e58ebf8fc1050d949f6654ceca6c/packages/react/src/toast/viewport/ToastViewport.tsx)

```go
var notifications overlay.ToasterState

func view(c *ui.Context) {
    theme.Apply(c)
    if control.Button(c, "Save", control.ButtonProps{}).Clicked() {
        notifications.Show(ui.Toast{
            Title: "Workspace saved", Type: "success", Action: "Undo",
        }, overlay.ToastOptions{
            Action: func(event *overlay.ToastActionEvent) {
                // Apply the application's undo operation here.
                // event.PreventDefault() keeps the notification open.
            },
        })
    }
    overlay.ToasterWith(c, overlay.ToasterProps{
        State: &notifications, Position: overlay.ToastBottomRight,
        CloseButton: true,
    })
}
```

每个窗口构建一个通知区。显式 `ToasterState` 管理应用队列。`Show` 返回 ID，同 ID 的显示或更新沿用原位置。`Dismiss(id)` 关闭指定项，空 ID 关闭该状态中的全部项。`Toasts` 返回快照。状态在 UI 线程修改，异步结果通过窗口的 `Update` 调度。

Base 通知默认显示 5 秒，Sonner 默认 4 秒。`ToasterProps.Duration` 配置公用默认值，`BaseTimeout` 可单独指定 Base 默认值。单条通知可以通过 `ui.Toast.Timeout` 或优先级更高的 `ToastOptions.Timeout` 覆盖。`BaseTimeout` 和 `ToastOptions.Timeout` 接受显式的零值，表示持续显示。`ui.Toast.Timeout` 的零值继承默认值，负值持续显示。调节 Base 默认值会影响之后开始的计时，已经运行的计时保留原时长。 [Base UI 1.6.0 Provider](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/provider/ToastProvider.tsx)

`loading` 通知持续到应用完成或显式关闭。转为 success 或 error 后开始计时。Base 的正文更新保留剩余时间，同 ID 的 `Show` 或明确传入 `ToastOptions.Timeout` 的 `Update` 会重新计时。Base 已开始关闭时，迟到的 `Update` 返回 `false`。可见数量、六个物理位置、边距、宽度与间隔都可以配置。通知内部按逻辑方向排列图标、文字、动作和关闭按钮。 [Base UI 1.6.0 计时实现](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/store.ts)

`Expand` 控制常驻展开布局。用户交互展开、悬停、按住通知和 `Context.WindowHidden()` 暂停计时。Base 在窗口不活跃或通过键盘进入通知区时也暂停，恢复时继续使用剩余时间。窗口活跃状态使用 MyGo 的 `Context.WindowActive()`，拥有键盘焦点的子浮窗也可让父窗口保持活跃。Sonner 在鼠标离开时结束交互展开并恢复计时，窗口单独不活跃时继续计时。

有 Base 通知时，按 **F6** 进入通知区并暂停计时。按 **Tab** 进入最新的可操作 Base 通知并浏览堆栈中的卡片与按钮。再次按 **F6**、在通知区本身按 **Escape**，或用 Tab 离开堆栈时，焦点回到进入前的控件。控件已移除时，组件尝试使用当前 `ReturnFocus`。Sonner 的默认入口是 **Alt+T**，两种卡片混用时可以使用两个入口。`ToasterProps.Hotkey` 覆盖默认入口。可用快捷键会公布给辅助技术。 [Base UI 1.6.0 通知区](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/viewport/ToastViewport.tsx)

焦点在 Base 卡片或其中的控件时，按 **Escape** 会关闭这张卡片。自定义控件可以优先处理自己的 Escape，`Dismissible: false` 会阻止键盘关闭。关闭键盘正在聚焦的卡片后，焦点优先移到下一条更早的可见 Base 通知，其次是最近的一条较新通知。从 F6 进入后，最后一条 Base 通知关闭时，焦点回到进入前的控件。 [Base UI 卡片](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/root/ToastRoot.tsx) · [关闭后的焦点规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/store.ts)

应用切换页面时，ReturnFocus应指向当前仍挂载且可用的控件。MyGo的Handle.Focus会等待尚未出现的目标，持续传递旧页面Handle可能在返回该页时重放请求；Gallery使用当前预览标签作为跨页fallback，完成按钮禁用后改用Start upload。

Action通过ToastOptions.Action接收可调用PreventDefault的事件。Cancel遵循Dismissible，执行后关闭；程序调用Dismiss可以关闭持久或不可手动关闭的通知。OnDismiss、OnAutoClose与兼容的ui.Toast.OnClose区分手动关闭、到期和所有关闭原因。ToastOptions还可覆盖图标、位置、关闭按钮、状态色及内容。

普通 `Content` 替换标题和说明列。`Unstyled: true` 时，`Content` 接管整个通知正文。应用可组合真实原生编辑器、媒体与动作，并调用 `Dismiss`。队列身份、布局、语义、计时和手势仍由 Toaster 管理。

把 `ToastProvider` 放在页面切换的条件之外，Base 通知会在 `ToasterWith` 临时移除时继续计时，并在到期或显式关闭时执行回调。窗口隐藏或失去活跃状态时，Provider 会继续暂停计时。仍有效的通知回到通知区时保留原计时与播报状态。Provider 的 `Timeout` 为 Base 设置统一默认值，通知级的时长覆盖仍生效。

```go
overlay.ToastProvider(c, &notifications, overlay.ToastProviderProps{}, func(c *ui.Context) {
    if showNotifications {
        overlay.ToasterWith(c, overlay.ToasterProps{})
    }
})
```

单独调用 `ToasterWith` 时，Base 在重新挂载时结算已有计时，再处理到期通知和待关闭项。Sonner 通知在重新挂载时取得新的显示时长。 [Base UI 1.6.0 Provider](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/provider/ToastProvider.tsx)

两种布局都通过 MyGo 捕获指针。默认可沿靠近的窗口边缘向外滑动，底部右侧可以向下或向右。用 `ToasterProps.SwipeDirections` 可覆盖方向，传空切片可禁用滑动。子按钮、选中文字、右键、loading 与不可手动关闭项保留各自的交互。系统取消触屏手势时，卡片回到原位，下一次正常滑动仍可关闭。

Base 在允许的方向上移动超过 40 DIP 才关闭。允许两条轴时，首次有效移动决定方向轴。反向拖动会减弱位移，单向滑动折返后可取消关闭。拖动以原生按下的位置为起点。按住时保留卡片当时的位置和比例，系统取消会把卡片带回堆栈。指针移过展开堆栈的卡片间隙时，堆栈保持展开并继续暂停计时。从卡片空白处或间隙按住，拖到堆栈外松手后恢复计时。 [Base UI 1.6.0 手势实现](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/root/ToastRoot.tsx)

Sonner 在位移达到 45 DIP 或速度超过 0.11 DIP/ms 时关闭。

Base 卡片以自身高度的 150% 作为普通进出场位移。底部卡片向下退出，顶部卡片向上退出。滑动关闭沿所选方向追加自身尺寸的 150%。卡片位置、比例和超出可见上限时的淡入淡出使用 500 毫秒，卡片高度使用 150 毫秒，标准正文淡入淡出使用 250 毫秒。全部为 Base 的堆栈会在关闭开始时补位。Base 与 Sonner 混排时使用公用堆栈尺寸与排序。开启减少动画后，Base 直接切换到新位置并移除关闭项。 [固定版本的 shadcn 动画样式](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/ui/toast.tsx#L30-L70)

Sonner 普通进入为 400 毫秒，位移为整项高度。普通退出沿 400 毫秒曲线绘制，在 200 毫秒移除。滑动退出使用 200 毫秒，取消滑动使用 400 毫秒归位。减少动画会直接切换画面。原生定时器的 1 毫秒精度可能让移除在下一毫秒唤醒。

旧 `Toast(c, ui.Toast)` 和 `Toaster(c)` 保留MyGo窗口队列，直接调用 `c.AddToast` 的通知也能显示；这条兼容路径受运行时最新三项、后台继续计时、原生Action必关闭及Escape关闭等语义约束。这里的“原生队列”指MyGo窗口内队列，不是系统通知中心。需要Sonner完整队列语义时使用显式ToasterState；无需读取或修改运行时私有状态。

两条队列共用位置堆叠与可见数量。跨构建的到达顺序由实际发现次序统一。同一次构建首次同时出现时，旧队列公开 API 采用先发现 native、再发现应用项的顺序。卡片通过原生 Region、List 和 ListItem 暴露给辅助技术。普通提示使用显式 `Announce`，紧急提醒使用原生 `RoleAlert`。旧版 Linux ATK 若只支持普通播报，会按普通通知发送。各平台读屏实测仍待验收。

来源、原始源码、图标与许可证见 [upstream.md](upstream.md) 和 [第三方声明](../THIRD_PARTY_NOTICES.md)。真实平台、辅助技术与完整视觉矩阵按 [对齐记录](parity.md) 继续验收。

## Gallery 通知示例

在 Gallery 搜索 **Toast** 或 **Sonner** 可分别试用 8 个和 7 个上游配置，包括仅说明、Undo、状态类型、两秒模拟任务和六个通知位置。Toast 的 **播报优先级** 配置可用同一段文字对照普通提示与紧急提醒。Create 的 Toast 撤销示例会再发一条撤销确认。任务完成时更新同一条通知，切换 Gallery 页面也会继续处理。

两种卡片可出现在同一窗口。Gallery 将通知队列放在预览页面之外，切换页面时也能继续计时。实窗读屏与物理触控仍待验收。
