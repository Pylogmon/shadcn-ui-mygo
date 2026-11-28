# Select 组合

`SelectRoot` / `SelectScope` 提供独立 Trigger、Value、Content、List、Group、Label、Item、Separator 和滚动箭头。`SelectWith` 使用相同核心提供标准布局；原有 `Select(*string, SelectProps)` 保留，新增 `MultiSelect(*[]string, SelectProps)`。这些接口使用无编辑器的原生 listbox，选多项时保持展开。

```go
// state 保存在应用中，挂载期间地址稳定。
state := control.SelectState{
    Value: control.SelectSelection{Value: "pro", Valid: true},
}
control.SelectWith(c, &state, control.SelectWithProps{
    Root: control.SelectRootProps{Options: []control.Option{
        {Value: "free", Label: "Free"},
        {Value: "pro", Label: "Pro"},
    }},
    Trigger: control.SelectTriggerProps{Label: "Plan"},
})
```

`SelectSelection.Valid` 区分未选择与有效的空字符串；`UnselectedValue` 可显式指定一个清空选值的项目。对象保存在应用模型中，用稳定字符串 identity、ItemContent / ValueContent 组合固定源 Plan 的富内容。多选使用 `SelectRootProps.Multiple` 与 `SelectState.Values`，不会创建搜索输入框。

`SelectWith` 的 `ValueContent` 和 `ItemContent` 用于视觉展示。点击由原生触发器或选项处理，Tab 经过触发器和相邻控件。读屏从选项本身读取 `Option.Label` 和 `Option.Description`。手写选项也可在返回的原生元素上设置 `Description`。没有显式标签的触发器仍可以用值或占位文字作为名称。便捷 Select 和 NativeSelect 的 `TriggerContent` 也由外层触发器接收点击和键盘输入。

Root 不添加视觉布局，Scope 只在当前构建回调中有效。手写 Content 需显式组合 List、Group / Item；传入 Options 可在关闭状态提供标签与 typeahead，未传入时按实际 Item 注册集合。所有渲染和状态事件使用当前构建回调；持久状态仅保存值、几何和 Handle。`FormValues` 返回当前应用状态的副本，适合应用自己提交表单。

默认 Content 把选中项的实际文字对齐到触发器值，并提供原生有界滚动、选中项 reveal 和 hover 滚动箭头；此配置依源包装器关闭动画。`AlignItemWithTrigger` 显式为 false 时使用普通六侧、RTL、alignment/offset 定位和既有100ms保留退出动画。透明菜单使用已提交的真实场景材质和即时切换配置。MaxHeight、Width、Anchor 与 Style 提供当前内容配置。

窗口内的 Select、独立窗口的 Select、SelectWith 和 NativeSelect 触发器跟随 `theme.Tokens.Style`。例如 Mira 的默认和小号触发器为 28 和 24 DIP，Sera 为 40 和 36 DIP 并使用底边描边。自绘列表也按所选样式调整选项、边框和箭头。Mira 与 Sera 的箭头区域为 22 DIP，其余样式为 24 DIP。NativeSelect 的菜单由操作系统绘制。 [八套固定样式度量](../pkg/control/testdata/shadcn-select/style-metrics.json)

逐项对齐使用实际窗口内的拟合位置，长列表展开保持窗口边距。键盘打开／切换活动项时，定位会避开覆盖在列表上的上下滚动箭头；End／Home目标可用真实指针点击。该定位请求只执行到目标可见，随后用户可自由滚动，不持续锁定活动项。

鼠标移动到可用选项时，选项会高亮并获得焦点，当前选值会保留到点击或按 Enter。移动到滚动箭头可以连续滚动。方向键、Home、End 和匹配的前缀输入会停掉箭头的滚动，之后可再次移动鼠标来继续。

按名称输入时，750 毫秒内的空格会接在前缀后面。列表打开时只移动焦点，关闭的单选每次文本提交最多更新一次选值。匹配会跳过禁用项，支持 Unicode 大小写，选项重排后仍按当前顺序循环。焦点离开整个 Select 后，下一次输入从新前缀开始。 [固定 Base UI typeahead](../pkg/control/testdata/shadcn-select/npm/base-ui-react/floating-ui-react/hooks/useTypeahead.js)

弹层打开后，修改宽度、切换阅读方向或横向移动触发器时，会根据打开时的选项重新对齐文字。弹层高度保持稳定，当前滚动位置会在新范围内保留。窗口边缘会限制横向位置，宽度恢复后会重新贴齐。修改窗口高度或 `MaxHeight` 时，组件重新限制弹层高度，并尝试重新露出当前活动项一次。切换共享样式时，列表用新的行高重新计算对齐，并保留当前选值和活动项。显式禁用的 Trigger 采用单层 50% 透明度，继承的禁用状态由原生祖先负责绘制和输入阻止。

新 Root 保留 source 的无循环键盘导航及可聚焦的 aria-disabled 项（不可提交）；旧 Select 便捷入口保留跳过 disabled 的行为。触发器使用原生 ComboBox / PopupListBox 语义，消费测试或自动化应按新角色定位。便捷 Select / MultiSelect 允许每次构建重建临时绑定，挂载身份沿用原生位置/调用方 key；显式 Root 的状态地址仍需稳定。

弹层打开时，方向键和名称匹配按本次构建的 `Item` 顺序处理，并跳过原生禁用分组。手写列表关闭时也会用当前构建的分组做名称匹配。键盘确认和点击会检查选项及其分组是否可用。选项重排或移到其他分组时，键盘焦点会跟随原项。用户按 Tab 离开时，焦点按正常顺序移动。当前项移除或其分组被禁用时，焦点移到原位置的下一个可用项，后面没有可用项时回到前一个。列表暂时为空时，焦点留在弹层，选项重新出现后回到可用项。

`OnOpenChange` 取消键盘关闭时，当前项保留焦点，空列表保留弹层焦点。确认单选和关闭弹层各有自己的变更事件，应用可以接受选值并保持列表打开。接受 Escape 关闭时，焦点返回触发器。焦点移出触发器和列表时，窗口内的弹层请求关闭，即使 `Content.Anchor` 指向另一个元素。关闭后，触发器的无障碍展开状态和列表关联随即更新。

打开和选值请求使用本次构建的可用状态。触发器刚被禁用、祖先刚禁用或 Root 刚设为只读时，上一帧排队的打开、前缀选值和拖选不会执行。恢复可用后可以继续输入。独立弹窗会在提交前读取当前触发器配置。

Select 会在鼠标主键按下时展开。可以按住拖到选项再松手，也可以拖到滚动箭头继续浏览。快速松手会避免误选弹层打开时出现在光标下的行。移到触发器和弹层之外松手会取消这次打开。触摸在松手时打开。

`desktop.SelectWith` 在后端能定位两个窗口时也支持拖选，包括弹层伸出父窗口的部分。按住期间鼠标手势由父窗口处理。松手后，仍打开的弹层接收键盘焦点。坐标不可用时可以用完整点击打开和选择。触摸轻点按配置的方向打开弹层，长列表用手指滑动。再次用键盘或鼠标打开时可恢复选中文字对齐。`NativeSelect` 使用系统单选菜单。真实触摸、输入法候选窗口、跨显示器与辅助技术仍待验收。 [固定版触摸定位规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/select/positioner/SelectPositioner.tsx)

运行 `go run ./examples/select-composition` 或 `make selects-app`，三个操作区覆盖22份固定源例的实际配置及提交、Dialog、NativeSelect 流程。来源映射与边界见 [示例](../examples/select-composition/README.md)。

## Native Select Gallery

在 Gallery 搜索 **Native Select** 或 **原生下拉选择** 可直达 12 个上游配置，包括分组、单项禁用、整体禁用、错误状态、两种尺寸、Field 和英阿希三语。各配置的选择独立保存，切换语言时保留选项的实际值。

`NativeSelectOptGroup(label, disabled, options...)` 生成一段带分组标题的选项。禁用分组会禁用该组每个选项，生成选项时保留原始值和个别禁用状态。可把多组追加到同一个 `SelectProps.Options`。应用也可通过 `Option.Group` 直接标记相邻选项。

关闭后的触发器使用主题的浅色、深色、键盘焦点和无效样式。`FieldWith` 可将标签、说明和无效状态关联到真实菜单按钮。使用 `TriggerContent` 自定义触发器外观时，辅助技术仍读取真实选项的值和 `Label` 或 `FieldWith` 提供的名称。省略标签时使用选项文字作为名称。弹出菜单由操作系统绘制和定位。

Gallery 另有逐项映射的 22 个源配置。源列表使用当前窗口中的完整组合 API，配置和语言菜单随 Gallery Flyout／Native 设置切换。

便捷入口支持 `SelectProps.FontSize`，同时覆盖触发器和列表；`Content.FontSize` 可单独覆盖列表。`SelectProps.OnChange` 在存储更新后通知不同的用户选值；`desktop.Select` 从独立弹窗中立即通知，原 `Changed()` 继续在下一帧报告。窗口可用 `desktop.BindHost(c, host)` 绑定 Host，并对 Select 传 nil 继承；完整代码及生命周期约定见 [通用控件能力](control-capabilities.md)。

## 独立窗口中的富内容 Select

`desktop.SelectWith` 把原生列表放在独立的 Flyout 中，沿用 `control.SelectState`。设置 `Root.Multiple` 后，选项可逐个勾选或取消，列表保持打开。用 `ItemContent` 渲染图标、标题和说明，用 `ValueContent` 定制触发器文字。键盘支持上下键、Home／End、按名称跳转、Enter／Space 和 Escape。可用 `OnTab` 把焦点交给父窗口中相邻的控件。选择事件在其所在窗口的构建中执行，父窗口的 `Changed()` 在下一次构建中报告实际选值变化。

```go
// selection 保存在应用模型中。host 由 desktop.NewHost(parentWindow) 创建。
trigger, err := desktop.SelectWith(c, host, "extras", &selection, desktop.SelectWithProps{
    Popup: desktop.PopoverProps{Width: 300, MaxHeight: 220},
    AlignItemWithTrigger: true,
}, func(*ui.Context) desktop.SelectViewProps {
    return desktop.SelectViewProps{
        Root: control.SelectRootProps{Multiple: true, Options: extras},
        Trigger: control.SelectTriggerProps{Label: "Plan add-ons"},
        Placeholder: "Choose add-ons",
        ItemContent: func(child *ui.Context, option control.Option) {
            ui.Column(child).Children(func() {
                ui.Text(child, option.Label)
                ui.Text(child, option.Description)
            })
        },
    }
})
```

`SelectView` 分别用于父窗口和子窗口。按收到的 `Context` 构建界面，模型可以共享。通过 `Popup.Revision` 或 `Host.Refresh` 更新仅影响自定义渲染的外部模型。默认从触发器下方的逻辑起点打开，`Popup.Placement` 可指定其他位置。

启用 `AlignItemWithTrigger` 后，组件用触发器的实际值区域和打开时的选项定位弹窗。显示器工作区会限制弹窗位置，必要时只在打开时调整一次滚动。弹窗变宽或阅读方向切换时，横向对齐会更新，当前滚动位置和纵向位置会保留。移除原选项后，新的焦点项提供横向对齐位置。后端无法取得可靠的屏幕坐标或工作区时，沿用普通的弹层位置。运行 `go run ./examples/select-composition`，在 **Rich multi-select in a separate window** 区域操作。 [示例代码](../examples/select-composition/main.go)
