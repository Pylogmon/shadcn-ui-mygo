# 选择与切换控件

Checkbox、Switch、Radio 和 Toggle 使用 MyGo 原生 Base 控件处理键鼠、焦点和可访问性。错误状态同时接受显式 `Invalid` 与外围 `Field.Error`。

## 复选框、单选框与开关样式

Checkbox、Radio 和 Switch 的尺寸、圆角、背景和焦点提示跟随 `theme.Tokens.Style`，可从 Gallery 的「按钮与输入样式」切换。Sera 使用 18 DIP 的复选框和单选框，选中单选框用前景色描边及圆点。Nova 和 Lyra 的纵排单选项间距为 8 DIP，其余样式为 12 DIP。 [固定样式度量](../pkg/control/testdata/shadcn-choice/style-metrics.json)

```go
state := ui.CheckMixed // 保存到应用状态中
control.CheckboxState(c, &state, "Select all", control.CheckboxProps{
    Description: "Select every project",
    OnStateChange: func(next ui.CheckState) { updateChildren(next) },
})
```

`CheckboxState` 支持 Off、On 和 Mixed。Mixed 激活后变为 On。原 `Checkbox` 的
`Indeterminate` 由调用方控制，可以在 `OnStateChange` 中清除此标志。

`Checkbox`、`CheckboxState` 和 `Switch` 接收 `nil` 绑定时会在组件内保存状态，
并在挂载时读取一次 `DefaultChecked`。传入非空指针时，以调用方的值为准。

设置 `ReadOnly` 后，控件依然可以通过 Tab 或关联标签获得焦点，并向读屏提供当前
状态及只读标记。鼠标和键盘激活均保留原值，应用仍可更新绑定值。Checkbox 在只读
时也会保留 Mixed 状态。 [固定 Base UI Checkbox](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/checkbox/root/CheckboxRoot.tsx#L217-L233) · [固定 Base UI Switch](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/switch/root/SwitchRoot.tsx#L256-L305)

Vega 的 Switch 默认轨道为 32×18.4 DIP，`Size: control.Small` 为 24×14 DIP。Luma 的两种轨道为 44×20 和 28×16 DIP，拇指为横向胶囊状。Sera 的两种尺寸为 33×18 和 25×14 DIP，轨道和拇指均为直角。RTL 使用镜像轨迹。动画途中切换样式、尺寸或方向时，拇指会按新轨道重新定位，当前值与原生焦点继续保留。Label 和 Description 由原生 Switch 提供。

`CheckboxProps`、`RadioProps`（用于 `RadioWith`）、`ToggleProps`、`ToggleGroupProps` 与 `SwitchProps` 都通过 `AlignSelf` 配置最外层控件在父容器交叉轴上的对齐，零值保留 `ui.Start`。例如 `control.Checkbox(c, &checked, "Accept terms", control.CheckboxProps{AlignSelf: ui.Center})` 可在横排中垂直居中，在纵排中水平居中；Center/End 保留内容自适应宽度。支持 `ui.End` / `ui.Stretch` 等 MyGo 对齐值，返回元素仍可继续链式调整；父容器的 `AlignItems` 不会覆盖显式 `AlignSelf`。

```go
control.RadioGroup(c, &plan, control.RadioGroupProps{
    Label: "Plan", Orientation: ui.Vertical, NoLoop: true,
    Options: []control.Option{
        {Value: "free", Label: "Free", Description: "Personal projects"},
        {Value: "pro", Label: "Pro", Description: "Your growing team"},
    },
})
```

显式 Orientation 约束方向键并设置原生方向语义；零值保留原 API 的四方向键行为。Horizontal 控制旧版水平布局。NoLoop 在有效首尾停住，跳过禁用项；RTL 使用逻辑左右。Radio/Toggle 的值采用稳定 key，重排不会把焦点错误转给另一个值。

`RadioGroup` 接收 `nil` 绑定时会自行保存选中项，并在挂载时读取一次
`DefaultValue`。省略默认值会从无选中项开始，指向空字符串的默认值可匹配值为
空字符串的选项。传入绑定指针时，以调用方的值为准。 [固定 Base UI Radio Group](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/radio-group/RadioGroup.tsx#L66-L83)

`ReadOnly` 保留组内的焦点导航和当前选中项。给 `RadioWith` 单独设置 `ReadOnly`
可以锁定一个选项。原生无障碍树在组上报告只读状态。 [固定 Base UI Radio](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/radio/root/RadioRoot.tsx#L129-L168)

`OnBeforeValueChange` 接收鼠标或键盘提出的下一项，返回 `false` 会保留原选中项。
方向键仍将焦点移到目标选项。`Changed()` 和 `OnValueChange` 只报告已接受的用户
选择，应用直接更新绑定值会立即生效。

## 切换按钮与切换按钮组样式

Toggle 和 ToggleGroup 跟随 `theme.Tokens.Style`。八套样式决定三档尺寸、图标、内边距和圆角。Sera 使用直角和大写文案，辅助技术仍读取原名称。应用可以用 Content 或 ItemContent 自行绘制内容。 [固定样式度量](../pkg/control/testdata/shadcn-toggle/style-metrics.json)

```go
gap := float32(0)
control.ToggleGroup(c, &formatting, control.ToggleGroupProps{
    Label: "Text formatting", Multiple: true, Outline: true, Spacing: &gap,
    Items: []control.Option{{Value: "bold", Label: "Bold"}, {Value: "italic", Label: "Italic"}},
    OnValueChange: func(values []string) { saveFormatting(values) },
})
```

Spacing 为 nil 使用 8 DIP，指向零则合并边框和外角；Vertical 支持竖向组合。单选组允许取消当前值。`Changed()` 与值回调在同一次用户事件中报告，空闲帧不重复；回调得到独立的 slice。

Vega 描边按钮合并时，整组使用一层外阴影。有间距时，阴影由各按钮绘制。合并组的内边距和两端圆角由当前样式决定。组内按钮保留自身内容宽度，获得焦点的按钮绘制在邻项上方。在窄视口切换样式或尺寸时，焦点项会滚动到可见位置。 [固定 Toggle Group 源码](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/ui/toggle-group.tsx)

传入 `nil` 作为状态绑定时，Toggle 和 Toggle Group 会在组件内保存状态。
`DefaultPressed` 与 `DefaultValues` 只在挂载时读取。传入指针时，以调用方的值为准。
例如 `control.Toggle(c, nil, "Bookmark", control.ToggleProps{DefaultPressed: true})`
会从按下状态开始。 [固定 Base UI Toggle](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toggle/Toggle.tsx#L27-L66) · [固定 Base UI Toggle Group](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toggle-group/ToggleGroup.tsx#L27-L59)

用 `OnBeforePressedChange` 判断是否接受一次切换，或用 `OnBeforeValueChange`
判断整组拟议值。例如，组的回调 `func(next []string) bool { return len(next) > 0 }`
会保留最后一个选中项。拦截和通知各收到独立的切片。拒绝时保留原状态，
`Changed()` 和成功回调只报告已接受的用户输入。 [固定 Base UI 组变更规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toggle-group/ToggleGroup.tsx#L60-L83)

Toggle 可用 Icon/EndIcon 或 Content 定制视觉。所有 Content/ItemContent 槽位为非交互内容；真实输入和可访问性由外围原生控件承担。图标按钮应提供明确 Label，Rich Content 仍应同时提供可访问名称与描述。

Vega 的悬停和按下背景立即生效，焦点环与错误环在 150 毫秒内过渡。其他七套样式会过渡背景和边框颜色，其中 Nova、Lyra 和 Mira 也过渡焦点环。错误状态使用错误环，深色描边使用半透明错误色。启用减少动态效果时，颜色和焦点提示立即更新。 [固定 Vega 样式](../pkg/control/testdata/shadcn-select/shadcn/styles/style-vega.css#L1341)

`ToggleGroupProps.ItemStyle` 接收当前帧的原生按钮、对应选项以及更新后的按下状态。它在默认样式和合并边框之后运行，可以调整按钮尺寸、圆角或按下时的背景。Gallery 的字重选择器用它将 `Aa` 和说明放入 64 × 64 DIP 按钮，星标、爱心和书签组合用它保留透明背景并切换图标填充。

ToggleGroup 在渲染 `ItemContent` 和 `ItemStyle` 前先完成本次选择。一次操作中，旧项和新项的默认背景、图标及读屏按下状态都使用同一组选中值。 [固定版选中规则](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toggle-group/ToggleGroup.tsx#L60-L83)

在 Gallery 搜索 **Toggle** 或 **Toggle Group** 可直接打开对应配置区。Toggle 有 7 个文档配置（含 Usage）和 8 个 Create 配置。Toggle Group 有 9 个文档配置（含 Usage）和 15 个 Create 配置，包括竖排组合、筛选、日期范围、排序，以及输入框和下拉菜单并排的例子。每个配置有独立状态。RTL 示例保留上游的英文、阿拉伯语和希伯来语，并默认使用阿拉伯语。窄窗口可横向滚动按钮组，方向键、Home 和 End 会将获得焦点的选项带入视口。图标沿用库中的 Material Symbols，组合示例中的菜单遵循 Gallery 的 Flyout 或系统菜单设置。固定文档、示例及 Create 源文件的校验值见 [上游清单](upstream.json)。

Select 的窗口内、独立 Flyout 和系统菜单入口共用 SVG 下箭头，颜色跟随主题 MutedForeground。尺寸由样式决定，独立于字体与行高。长标签不压缩图标，RTL 时图标位于逻辑末端。自定义 Trigger 内容仍由实际控件处理点击与名称。 [Select 样式](select.md) · [桌面浮层](native-adaptation.md)

可搜索单选/多选、清除、分组、自定义建议、共框标签与弹层内部搜索见[Combobox](combobox.md)。With入口区分选值和搜索文本；旧自由文本入口继续兼容。

39 项针对性检查覆盖原生状态、键鼠、RTL、尺寸/变体明暗像素、焦点、无效/禁用、稳定身份、同事件回调和动态减少动画。完整平台、屏幕阅读器和示例视觉矩阵仍需验收；固定上游基线见 [upstream.md](upstream.md)。

Gallery Forms 页的[Switch源组合](../examples/switch-composition/README.md)提供7份文档与5个Create分区的12个配置，保持各自默认、label／description、尺寸、禁用／错误与整卡布局。FieldLabel／整卡关联实际原生Switch，按键和指针更新独立的应用草稿；配置与页面切换后仍保留。

Vega 的 `control.FieldGroup` 默认间距是 28 DIP。紧凑复选组的 12 DIP 和嵌套组的 16 DIP 可在组元素上用 Gap 显式设置。 [Field 样式](field-composition.md)

[Checkbox源组合](../examples/checkbox-composition/README.md)映射8份文档和7个Create分区，共15个配置；原label、不同默认、组／整卡、错误／禁用、译文和四行表格独立保存。源Table的header只在全部行选中时checked，部分选择保持普通未勾选；原Workspace access示例另演示受控Mixed，不把该扩展替代源表格合同。

[RadioGroup源组合](../examples/radio-composition/README.md)映射7份文档与6个Create分区，共13个配置，保留不同标点／描述／默认、14与16DIP Legend、订阅价格、两列grid和单项／整组禁用差异。每组使用真实原生RadioGroup和独立值，整卡／Label／箭头键选中即互斥；内容自然宽的源CSS在当前原生示例中使用384DIP上界。
