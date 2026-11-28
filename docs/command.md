# Command

`overlay.Command` 使用原生文本输入和虚拟列表，返回当前事件帧选中的Value；也可通过 `OnSelect` 收到完整条目。查询和异步结果由调用方持有。

```go
choice := overlay.Command(c, &query, overlay.CommandProps{
    Label: "Workspace commands", MaxHeight: 240,
    Items: []overlay.CommandItem{
        {Key: "open", Value: "open", Label: "Open project", Group: "Project",
            Description: "Choose a project from this device",
            Shortcut: "⌘O", Binding: &overlay.CommandBinding{Modifiers: ui.Cmd, Key: ui.KeyO}},
        {Key: "archive", Value: "archive", Label: "Archive project", Disabled: true},
    },
})
if choice == "open" { /* run the action */ }
```

`Shortcut` 仅绘制提示；`Binding` 提供真实修饰键/按键，`ui.Cmd` 在macOS为Command、其他平台为Control。快捷键仅在搜索输入聚焦且没有输入法组字时执行，精确匹配修饰键并抑制按住重复触发；普通、Shift或Alt字符保留给原生文本编辑。

方向键跳过禁用项，Home/End和PageUp/PageDown会把真实活动项滚入视口，页面跳转计入说明、分组标题和分隔符高度。默认循环，`NoLoop` 禁止回绕。输入始终保留键盘焦点，ActiveDescendant仅关联已经构建的可见原生选项。

`ui.Super` 加上／下方向键跳到首个／末个可用命令。在 macOS 上是 ⌘↑／⌘↓，其他平台仍可用 Home／End。组合键在搜索框内生效，尊重已注册的 `Binding`，输入法组字时交回原生编辑器处理。 [cmdk 1.1.1 首尾导航](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L507-L535)

文字、方向键和 Enter 在同一批输入中到达时，命令列表先读取原生编辑器提交的查询，再按顺序处理导航和确认。后续编辑可以使这批输入中针对旧查询的按键失效。单独按 Enter 时，已高亮的命令若被异步禁用或移除，需要重新确认当前高亮。

`OnQueryChange` 在原生编辑器提交文字后、过滤前收到新查询，可用于发起应用侧搜索。输入法候选文字和应用直接写入查询变量时保持静默。回调可改写绑定中的查询，过滤会使用改写后的值。 [cmdk 1.1.1 输入回调](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L66-L74)

Alt 加上／下方向键跳到相邻分组的首个可用命令，中间没有可用命令的分组会跳过。当前项没有分组，或对应方向没有可用分组时，按普通方向键规则移动。自定义按键绑定和输入法组字优先处理。[cmdk 1.1.1 分组导航](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L491-L535)

`VimBindings` 可启用 Ctrl+N／J 向下和 Ctrl+P／K 向上。加上 Alt 后按分组移动。默认由系统原生编辑器处理这些组合键，自定义 `Binding` 和输入法组字仍优先。[cmdk 1.1.1 Vim 导航](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L544-L577)

`DisablePointerSelection` 让指针移动时保持当前高亮。点击可用项仍会更新高亮并执行命令，焦点留在搜索框。默认允许指针移动改变高亮。[cmdk 1.1.1 指针事件](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L661-L675)

提供稳定且唯一的 `Key` 可在异步替换/重排结果时保留高亮和行状态，允许不同条目具有相同Value。未提供Key时用Value及其出现次序识别；空Value使用Label。结果的Value或Label应非空，以区别返回的“本帧没有选择”。

`DefaultActiveKey` 指定初次显示结果时的高亮项。可以填条目的 `Key` 或没有显式键时的有效 `Value`。初始加载和空列表会等到结果出现，缺失或禁用的目标按普通规则落到首个可用项。改写查询后按新结果重新高亮。有 `ActiveKey` 时，高亮由调用方决定。 [cmdk 1.1.1 初始高亮](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L162-L178)

给 `Command` 或 `CommandDialog` 传入 `ActiveKey`，可以由调用方指定高亮项。在下面的写法中，方向键、指针和搜索结果变化通过 `OnActiveChange` 提出新的高亮键。给变量赋值即可接受请求，也可以保持原值。用 `CommandItem.Key` 指定唯一项。没有 `Key` 时使用 `Value`，空 `Value` 则使用 `Label`。目标暂时被过滤或移除时，高亮会隐藏，目标恢复后会重新显示。Enter 执行当前高亮的命令，点击直接执行点中的命令，两者均通过 `OnSelect` 报告。[cmdk 1.1.1 受控值](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L204-L254)

```go
// active 和 query 由调用方跨帧持有。
overlay.Command(c, &query, overlay.CommandProps{
    Items: items,
    ActiveKey: &active,
    OnActiveChange: func(key string) { active = key },
    OnSelect: executeCommand,
})
```

默认使用cmdk 1.1.1的模糊评分：支持缩写、词边界优先、轻度相邻交换/重复输入容错，以及大小写和跳过距离的细微排序。原生API以显示Label为主要搜索文本，独立Value作为额外别名，Keywords继续追加；不会因路由ID与显示名称不同而搜不到可见名称。

`CommandScore(value, query, keywords...)` 也可独立使用，与固定上游函数的字符串/别名规则对应。若应用要精确按Value而非显示Label评分，可提供 `Filter: func(item overlay.CommandItem, query string) float64 { return overlay.CommandScore(item.Value, query, item.Keywords...) }`。

`Filter` 返回正数匹配分数，组内按分数稳定排序，分组按最高分排序，未分组结果位于分组之前。空查询保持注册顺序并绕过过滤器，清空后恢复原顺序。`NoFilter` 让应用自行提供过滤后的结果。`Loading` 显示加载状态并暂停选择，`Disabled` 禁止输入/选择，`EmptyContent` / `LoadingContent` 可自定义状态内容。

给 `CommandItem` 设置 `ForceMount: true`，可以在过滤时保留「打开帮助」之类的常驻动作。搜索排序时常驻项位于组内的匹配项之后，彼此保留原顺序。普通命令都未匹配时，空状态与常驻动作一起显示，并共享 `MaxHeight`。常驻项仍遵守禁用和加载状态。[cmdk 1.1.1 常驻项](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L625-L644)

在 `CommandProps.Groups` 中设置 `ForceMount: true`，可以让同组命令默认常驻。单个命令可通过 `FilterInForcedGroup: true` 继续按查询过滤。分组项在 `Items` 中按组排列，`GroupKey` 用于排序和键盘导航，`CommandGroup.Label` 用于展示标题。省略 `GroupKey` 时沿用 `CommandItem.Group` 作为分组键和默认标题，因此已有用法照常工作。翻译标题时可以保留键，同名组也可以用不同的键。组标题随可见命令一起显示。[cmdk 1.1.1 常驻分组](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L685-L718)

```go
overlay.Command(c, &query, overlay.CommandProps{
    Groups: map[string]overlay.CommandGroup{
        "help": {Label: "Help", ForceMount: true},
    },
    Items: []overlay.CommandItem{
        {Value: "open", Label: "Open project"},
        {Value: "help", Label: "Open help", GroupKey: "help"},
        {Value: "contact", Label: "Contact support", GroupKey: "help", FilterInForcedGroup: true},
    },
})
```

使用 `CommandItem{Separator: true, AlwaysRender: true}` 可以在搜索时保留分隔线。分隔线和结果一起滚动，普通选项继续按实际命令编号和导航。空结果时会一并显示分隔线和空状态。[cmdk 1.1.1 分隔线](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L723-L733)

`Loading` 保留搜索框编辑，并提供原生进度条语义。`LoadingProgress` 可传入 0 至 100 的百分比指针，nil、负数和非有限值表示进度未知，大于 100 的数值按 100 处理。`LoadingLabel` 指定辅助技术读取的名称，默认沿用可见的 `LoadingText`。使用 `LoadingContent` 时，自定义内容负责显示，进度和名称由外层进度条统一提供。[cmdk 1.1.1 加载状态](https://github.com/dip/cmdk/blob/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2/cmdk/src/index.tsx#L848-L867)

`ItemContent` 用当前虚拟行的 Context 构建内容。`RowHeight` 可覆盖样式的默认行高，包含 `Description` 的行至少高 48 DIP。按钮、编辑器等交互控件应放在选项之外。分组标题和分隔符随选项一起虚拟化。

`CommandDialog` 使用窗口内的 Dialog 焦点作用域，正常窗口从高度 1/3 处展开，短窗口会上移并约束列表。`DialogTitle` / `DialogDescription` 提供无障碍说明，`ShowClose` 显示关闭按钮。选择后关闭，查询仍由调用方保留。同一批输入中若 Escape 已关闭弹窗，该批次的待确认命令会被取消。完整平台输入法、屏幕阅读器与视觉矩阵仍待验收。

`KeepOpenOnSelect` 可以让菜单在选择后继续接受搜索，`ReturnFocus` 可以指定关闭后回到的控件。窄窗口会同时限制弹窗和内部列表宽度，关闭图标及其预留空间随文字方向移动。

## 共享样式

内嵌面板和弹窗跟随 `theme.Tokens.Style` 的八套样式，应用各自的搜索框、行高、图标、分组间距和圆角。Lyra 使用方角和搜索区分隔线，Sera 使用底边输入框和大写分组标题，辅助技术仍读原始分组名称。弹窗默认宽度为 448 DIP，Nova、Lyra 和 Mira 为 384 DIP，可用 `Width` 覆盖。切换样式时保留原生编辑器的选区，活动命令按新行高滚入视口，Page Up 与 Page Down 也使用新的布局尺寸。 [固定 Command 源码](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/ui/command.tsx)

## Gallery 命令面板

搜索 **Command** 或 **命令面板** 可试用 12 个上游配置，包括内嵌搜索、禁用选项、分组、快捷键提示、23 项虚拟列表和英阿希三语。「常驻命令分组」另有帮助和快捷键操作示例。各配置分别保存查询和所选命令。本地状态会显示选中的命令，弹窗可用 Escape 关闭并回到打开按钮。

示例里的快捷键文字沿用上游展示。Backspace 和剪贴板按键保留原生编辑行为。需要让快捷键执行应用动作时，可传入 `CommandBinding`。

算法源码、MIT声明、SHA-256与2,299条固定JavaScript数值对照保存在 `pkg/overlay/testdata/cmdk`，Go测试无需Node或网络。可选 `node pkg/overlay/testdata/cmdk/generate-fixtures.mjs --check` 离线复验（生成环境Node 26.12.0 / Unicode 17）。对照另记录5条上游因Unicode大小写展开递归溢出的输入；Go实现将越过原始查询长度视为终止，保证安全返回有限评分。
