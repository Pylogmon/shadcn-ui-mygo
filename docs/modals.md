# Dialog、Sheet 与 Drawer

这些组件默认是当前窗口中的原生模态区域，使用 MyGo 的焦点作用域、键盘输入和可访问性；Drawer可选择NonModal。跨窗口菜单/Popover 的组件对见 [native-adaptation.md](native-adaptation.md)。

`Dialog` 支持 `Height` / `MaxHeight`、固定页脚、可滚动正文、独立禁止外部点击/Escape关闭和 `OnOpenChange`。只改变调用方的 `open` 值不会被当作用户关闭事件。设置 `Height` 时，普通正文和 `NoScroll` 正文都会填满标题与页脚之间的剩余空间；`NoScroll` 适合虚拟列表、编辑器等自行管理滚动的内容，子组件可直接用 `Fill()` / `Grow(1)`，无需手算正文高度。只设置 `MaxHeight` 时仍按内容自然高度布局。

`ContentPadding` 控制标题、正文内容和页脚的留白，`ContentGap` 控制各区间距。默认值跟随共享样式，Nova、Lyra 和 Mira 为 16 DIP，其余为 24 DIP。可用指针显式设为 0。正文留白加在滚动视口内，滚动条贴近弹窗边缘。

```go
var open bool
var opener, nameInput ui.Handle

if control.Button(c, "Edit profile", control.ButtonProps{}).Bind(&opener).Clicked() {
    open = true
}
overlay.Dialog(c, &open, overlay.DialogProps{
    Title: "Edit profile", Description: "Update your public name.",
    InitialFocus: &nameInput, ReturnFocus: &opener,
    Footer: func() {
        if control.Button(c, "Done", control.ButtonProps{}).Clicked() { open = false }
    },
}, func() {
    control.Input(c, &name, control.InputProps{Label: "Name"}).Bind(&nameInput)
})
```

使用稳定的 `ui.Handle` 指定初始焦点和返回焦点。组件在对应的开关过渡中解析一次目标，缺席或禁用时沿用 MyGo 的原生焦点处理。同一窗口中写在弹窗之后的控件也可以作为目标。嵌套模态可以用 `ReturnFocus` 指定触发器，避开 MyGo 优先聚焦父模态首控件的情况。退出期间保留动画像素，内容立即禁止输入并移出无障碍树。重开会反转退出。

`Dialog`、`Sheet`、`AlertDialog` 和 `Drawer` 可用 `OnBeforeDismiss` 判断一次用户关闭请求。回调收到 `ModalDismissOutsidePress`、`ModalDismissEscape`、`ModalDismissCloseButton` 或 `ModalDismissSwipe`。返回 `false` 会保留弹窗和草稿，抽屉被拒绝的滑动会回到原吸附点。`PreventOutsideDismiss` 等固定规则先于回调生效。应用仍可直接更新 `open`，例如完成保存后关闭。 [Base UI Dialog 关闭原因](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/dialog/root/DialogRoot.tsx#L92-L103)

```go
overlay.Dialog(c, &open, overlay.DialogProps{
    Title: "Edit draft",
    OnBeforeDismiss: func(reason overlay.ModalDismissReason) bool {
        return draft == savedDraft
    },
}, editDraft)
```

Gallery 的 Dialog 配置中可以选择「保护未保存的草稿」。输入草稿后按 Escape、点击背景或关闭图标，会提示保存或放弃修改。

`OnOpenChangeComplete` 在 Dialog、AlertDialog、Sheet 或 Drawer 的入场和退场结束后各报告一次。应用直接改变 `open` 也会收到完成通知。回调执行时，动画的最终状态已经绘制，退出时原生模态作用域已移除，可用的回焦目标已恢复焦点。中途反转只报告实际完成的过渡，减少动态效果下也会完成。Gallery 的草稿示例在弹窗退出后显示「草稿已保存」。 [Base UI Dialog 动画完成回调](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/dialog/root/DialogRoot.tsx#L43-L50)

`AlertDialog` 的确认返回值只在可用的动作激活时为true，调用方决定何时关闭。异步工作中设置 `Pending` 防止重复确认；默认同时锁定取消和Escape，`AllowCancelWhilePending` 可允许取消。`ActionDisabled`、`CancelDisabled` 可独立控制按钮。`Small` 提供小号布局，`Media` / `Content` 可补充图标和正文。

`DescriptionContent` 可以在说明中构建原生链接，`Description` 仍提供整个确认框的无障碍说明。`StyleCancel`、`StyleAction` 和 `StyleMedia` 可以在当前构建中调整按钮和媒体样式。

`Sheet` 支持四边，`Left` / `Right` 默认是物理边；`LogicalSide=true` 时根据RTL解释为逻辑起止边。正文真实滚动，页脚保持可操作。`ContentPadding` / `ContentGap` 的nil使用默认值，传指针可明确指定0。

`Header` 可自定义固定标题区，`Title` 和 `Description` 为原生面板提供无障碍名称和说明。内置关闭图标跟随文字方向，显示在标题区的末端。

`Dialog`、`AlertDialog` 和 `Sheet` 使用 `theme.Tokens.Style` 的八套遮罩、间距、描边和标题样式。内容可在弹窗开启时随主题变化，原生编辑器保留焦点和选区。Nova 的对话框页脚带分隔线和独立底色，Mira 的小确认框默认宽 256 DIP。Sera 的可见标题按当前语言转为大写，辅助技术仍读取原文。开启系统的减少透明效果后，遮罩保留明暗并停止模糊背景。`DialogProps.CloseLabel` 和 `SheetProps.CloseLabel` 可设置内置关闭图标的无障碍名称。 [固定样式度量](../pkg/overlay/testdata/shadcn-modals/style-metrics.json)

`Drawer` 支持与 Sheet 相同的四边定位和焦点约定，并提供固定页脚、原生指针捕获、取消回滚与速度投影。`SnapPoints` 中的 `Size` 是DIP，`Fraction` 是当前窗口沿滑动轴的比例，每个点只设一种单位；解析后的点受MaxSize（默认窗口轴长减16）限制，必须严格递增，裁剪后重复也视为无效。`ActiveSnap` 是从0开始的调用方索引，有效点列下越界会夹到合法范围，用户改变吸附点时触发 `OnSnapChange`；无效点列显示Invalid并禁用拖动，不会默默排序或覆盖错误索引。

`DefaultSnap` 可指定组件自己保存的初始档位，`ActiveSnap` 可接管当前档位。`OnBeforeSnapChange` 会收到拖动或键盘提出的新索引。返回 `false` 时面板回到原档位。直接修改 `ActiveSnap` 会安静地更新停靠位置。 [固定版 Drawer 根组件](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/root/DrawerRoot.tsx)

用户用 Escape、遮罩、滑动或关闭按钮关闭抽屉时，会提出回到 `DefaultSnap` 的请求，退场从当前画面继续。`OnBeforeSnapChange` 可以拒绝 `DrawerSnapReset`，关闭仍会完成。设置 `KeepSnapOnDismiss` 或直接将 `open` 设为 false 会保留当前档位。要让自定义关闭按钮使用相同规则，可在 Header、Footer 或正文中调用 `DrawerClose(c, button)`。 [固定版 Drawer 关闭规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/root/DrawerRoot.tsx)

Drawer 跟随八套共享样式的标题、圆角、滑柄、边框和遮罩。Maia、Mira、Luma 和 Rhea 在四周内缩 8 DIP，紧凑吸附点仍按指定尺寸露出。滑柄保留 20 DIP 的原生抓取区域。页脚按调用方提供的顺序纵向排列。 [固定 Drawer 样式度量](../pkg/overlay/testdata/shadcn-modals/drawer-style-metrics.json)

指定吸附点后，可设置 `SnapToSequentialPoints: true`，让抽屉按实际拖动距离选择最近的停靠位置。短快划可以推进到相邻一档，实际拖得够远时仍可跨档。在最小一档向外快划可以关闭抽屉，慢拖超过该档可见高度或宽度的一半也可以关闭。`DismissThreshold` 可调整位移阈值，`PreventSwipeDismiss` 可禁用滑动关闭。 [Base UI 1.6.0 抽屉手势](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/viewport/DrawerViewport.tsx)

手势决定关闭后，抽屉根据松手时向外的速度和剩余距离，在 40 至 400 毫秒内滑出。面板与遮罩同时退场，焦点随后返回。退场中重新打开会从当前画面反向移动。开启减少动态效果时立即完成退出。 [Base UI 1.6.0 松手速度与退场时长](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/viewport/DrawerViewport.tsx)

`DrawerSwipeArea` 和 `Drawer` 共用同一个 `*bool`。手势区默认是父容器边缘一条透明的 24 DIP 区域，可用 `Side`、`LogicalSide`、`Thickness` 和返回的原生元素调整。向内拖动会露出预览，松手达到抽屉尺寸的一半，或向内速度达到 100 DIP/s 时确认打开。未测到抽屉尺寸时使用 40 DIP 距离门槛。短慢拖、取消和失去捕获会退回。预览期间焦点留在原控件，确认后交由抽屉管理。为键盘和辅助技术同时提供普通打开按钮，并把它的句柄传给抽屉的 `ReturnFocus`。 [Base UI 滑动打开](https://base-ui.com/react/components/drawer#swipe-to-open)

在滚动区内，触屏沿抽屉轴向从边缘拖动时可打开抽屉，垂直于抽屉轴向的滑动继续交给原生滚动区。例如，竖向列表右侧的手势区可以横向拉开抽屉，竖向滑动则继续浏览列表。 [固定 Base UI 手势区](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/swipe-area/DrawerSwipeArea.tsx)

`DrawerProvider` 可以让同组抽屉和页面背景联动。在 provider 内先放 `DrawerIndentBackground`，再用 `DrawerIndent` 包住页面内容。默认缩放到 96%、上移 12 DIP，并使用当前主题的圆角，也可用 `DrawerIndentProps` 调整。打开、关闭、边缘预览和取消都会更新页面；只要组内还有一个抽屉打开，页面就保持缩进。嵌套 provider 各自管理自己的页面。需要滑动入口时，把 `DrawerSwipeArea` 放在缩进页面旁边，让抓取区域固定。 [Base UI 背景缩进](https://base-ui.com/react/components/drawer#indent-effect)

顶部或底部抽屉设置 `FitContent: true` 后，会按标题、正文和页脚的实际高度布局。默认上限为窗口高度减 96 DIP，也可以用 `MaxSize` 指定。超过上限时，默认正文区域可以滚动，标题和页脚留在面板中。手势距离和入场位置使用测量到的高度。内容变化时，抽屉沿固定边以 450 毫秒过渡到新高度。拖动和离场期间沿用当时画出的高度。开启减少动态效果后，直接采用新高度。显式 `Size`、`Height` 和吸附点优先。 [上游 Drawer 尺寸文档](https://ui.shadcn.com/docs/components/base/drawer#custom-sizes)

捕获期间改变尺寸、边、滑动模式、吸附点或受控索引会取消旧手势并回到目标，保留正文编辑器身份。

`HandleOnly` 仅允许从可见拖动柄滑动，拖动柄也支持方向键/Home/End；`ShowSwipeHandle` 在整面板模式显示拖动柄。触屏从面板或拖动柄开始的滑动被系统取消时，抽屉回到原档位。`DisableSwipe` 禁用滑动，`PreventSwipeDismiss` 保留吸附但禁止滑动关闭。`NonModal` 允许背景继续接收输入。

`TrapFocus: true` 让 Tab 和 Shift+Tab 留在抽屉内，同时允许指针点击和滚动背景。它优先于 `NonModal`。抽屉开启时，底层页面从可访问树中隐藏。点击外部默认关闭最上面的焦点锁定抽屉，焦点留在实际接收点击的控件上。设置 `PreventOutsideDismiss` 可让抽屉继续打开，背景仍能响应指针。 [Base UI Drawer 模式](https://base-ui.com/react/components/drawer#root)

模态抽屉的遮罩会随向外拖动变淡，取消拖动时随抽屉恢复。配置吸附点后，打开期间保留至少一半遮罩浓度，关闭时淡出。嵌套抽屉共用外层遮罩，点外部仍只关闭最上面的抽屉。 [Base UI Drawer 遮罩](https://base-ui.com/react/components/drawer#backdrop)

向外拖动最上层抽屉时，后面的抽屉跟着展开。取消拖动会恢复原来的叠放位置，滑动关闭则继续展开到少一层的位置。开启减少动态效果后，抽屉仍跟手移动，松手后直接回到停靠位置。 [Base UI 1.6.0 嵌套手势](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/viewport/DrawerViewport.tsx)

从同一条顶部或底部边缘打开的嵌套抽屉，后层跟随最上层面板的高度，并遵守各自的 `MaxSize`。不同方向的抽屉沿用各自的尺寸。逐层关闭时，按内容定高的抽屉会根据最新内容重新布局，编辑草稿仍保留。 [Base UI 1.6.0 嵌套高度](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/popup/DrawerPopup.tsx)

模态子抽屉打开时，后层内容在 300 毫秒内淡出，滑柄在 200 毫秒内淡出。向外拖动子抽屉时，后层内容会重新显露，输入仍由前层模态抽屉接收。非模态和焦点锁定子抽屉会保留背景操作的可见性。开启减少动态效果时，内容和滑柄直接切换可见状态。 [Base UI 嵌套内容](https://base-ui.com/react/components/drawer#stacking-and-animations)

有子抽屉时，后层面板以 95% 的亮度显示，子抽屉退出后恢复。拖动、点击外部和 Escape 由最上层抽屉处理。打开子抽屉会取消后层正在进行的拖动。子抽屉允许背景点击时，后层的普通按钮仍可操作。 [Base UI 1.6.0 嵌套手势](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/viewport/DrawerViewport.tsx)

有多个吸附点且显示拖动柄时，Tab 可以把焦点移到柄上，再用方向键或 Home/End 切换位置。指针仍可从未被子控件占用的面板区域拖动。`NoScroll` 适合由调用方管理滚动或无需滚动的正文，`Header` 可自定义标题区。嵌套抽屉可以放在正文或页脚中，前面的抽屉关闭后会显露后面的抽屉。

顶部和底部的整面板抽屉支持默认正文的触屏接力。手指先让正文滚动，在同一次手势中到达关闭方向的边界后，超出边界的位移开始拖动抽屉。一次快速滑动直接跨过边界时，确认正文实际滚动后，剩余位移也会交给抽屉。松手沿用抽屉的吸附和关闭规则，系统取消时回到当前档位。滚轮、内嵌列表和普通子控件继续使用原生输入。手势从已到边界的正文开始时，以及任意内嵌滚动区的接力，仍需要 MyGo 提供实际滚动目标。真实触屏、全平台及完整上游视觉矩阵仍待验收。 [固定 Base UI 触屏逻辑](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/drawer/viewport/DrawerViewport.tsx)

## Gallery 确认对话框与侧边面板

搜索 **Alert Dialog** 或 **确认对话框** 可试用 14 个配置，包括大小切换、图标、带 Settings 链接的危险操作、嵌套弹窗和英阿希三语。确认动作在 Gallery 记录到本地，取消和 Escape 用于关闭并恢复焦点。

搜索 **Sheet** 或 **侧边面板** 可试用 8 个配置，包括独立表单草稿、四边位置、固定页脚、隐藏关闭图标与英阿希三语。资料保存保留在本地示例。无关闭图标的配置可以点外部或按 Escape 退出。

## Gallery 抽屉

搜索 **Drawer** 或 **抽屉** 可试用 16 个配置，包括配送时段、四边和自定义尺寸、可滚动正文、键盘吸附、最多四层嵌套及非模态抽屉。配送和资料表单的底部抽屉按内容定高。响应式资料表单在 768 DIP 以下使用底部抽屉，在较宽窗口使用居中对话框。调整宽度时保留当前草稿。

另有 **Drawer Focus Trap（抽屉焦点锁定）** 配置。打开后可用 Tab 在备注框和关闭按钮之间切换，同时用鼠标操作背景开关。

**Drawer Sequential Snaps（抽屉顺序吸附）** 提供三档停靠位置。拖动手柄体验顺序吸附，打开「惯性投射」可切换到默认投射行为。「禁用紧凑停靠」开启后，向最小档位的拖动会回到原档位。

**Drawer Swipe to Open（滑动打开抽屉）** 提供标记的右侧手势区和键盘打开按钮。

**Drawer Indent Effect（抽屉背景缩进）** 可通过通知抽屉查看页面缩放和恢复。

吸附示例在窗口足够高时提供 496 DIP 的紧凑位置和接近全高的位置。短窗口会缩小紧凑位置，两个停靠位置依然可选。配送确认通过本地通知显示所选时段。
