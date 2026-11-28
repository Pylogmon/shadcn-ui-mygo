# 历法与可编辑日期输入

`pkg/display` 的 Calendar 和日期输入都使用真实的 `time.Time`。历法决定民用年月日的划分与显示；解析规则由应用提供。可运行示例见 [date-composition](../examples/date-composition/README.md)，运行 `go run ./examples/date-composition` 或 `make dates-app`（`build/Shadcn Dates.app`）。

`CalendarWith`、`CalendarMultiple` 与 `CalendarRange` 共用 `CalendarProps.AlignSelf`，作用于整个日历的外层容器，零值为 `ui.Start`。设置 `ui.Center` 可在横排中垂直居中、纵排中水平居中，并保留自然宽度。普通 `Calendar` 是带有 `Browse()` 的 MyGo 原生日历，外层内边距随样式变化。

组合日历和自绘日期选择器跟随八套共享样式。样式决定日期格、翻月按钮、周数列、月份下拉框和日期范围圆角。`CellSize` 可覆盖日期格边长，默认由 `CalendarCellSize(c)` 提供，Mira 为 24 DIP，Nova 和 Lyra 为 28 DIP，其余为 32 DIP。`NavigationVariant` 可指定翻月按钮的按钮变体，省略时使用 Ghost。打开后切换样式可保留浏览的月份、键盘焦点和已选日期。 [固定日历源码](../pkg/display/testdata/shadcn-calendar/shadcn/calendar.tsx) · [固定 CSS 度量](../pkg/display/testdata/shadcn-calendar/style-metrics.json)

## Gallery 上游示例

搜索 **Calendar** 或「日历组合」可打开 13 个文档和 14 个 Create 配置。可选择单日、多日和日期范围，打开月份与年份菜单，查看已预订日期、平日与周末的每晚价格，以及波斯历、英阿希语言切换和西班牙语三个月布局。窄时多个月份纵向排列。日期选择器在独立窗口中显示日历，带下拉菜单的版本用「完成」关闭。带时间的示例使用原生时间编辑器和单独的秒数栏。[固定文档](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/calendar.mdx) · [Create 配置](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/calendar-example.tsx)

`DayDescription` 可以为读屏补充房价或已预订状态。`Locale` 单独设置一个日历的语言和 Gregorian 周起点。需要地区周数时，可用 `FirstWeekContainsDate` 指定一月第几日属于第一周，默认周数规则为 ISO。

搜索 **Date Picker** 或「日期选择器」可打开固定指南的 9 个配置，包括内联用法、单日、范围、出生日期、可编辑日期、日期与时间、自然语言，以及英阿希方向切换。基础版和范围版选日后保留弹窗，出生日期和日期与时间版选日后关闭。范围版可调整已有范围的任一端，窄窗口会纵排两个月。时间使用原生时间输入与独立秒数栏，选日不改变时间。 [固定 Date Picker 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/date-picker.mdx) · [React DayPicker 范围规则](https://github.com/gpbl/react-day-picker/blob/v9.8.1/src/utils/addToRange.ts)

## CalendarSystem 与 PersianDate

`CalendarProps.System` 默认为 `CalendarGregorian`。`CalendarPersian` 对应固定 shadcn 示例 `calendar-hijri.tsx` 实际导入的 `react-day-picker/persian`：它使用 Persian/Jalali 太阳历。该文件名不表示伊斯兰阴历。

实现依据固定的 `react-day-picker@9.8.1` 和 `date-fns-jalali@4.1.0-0`，转换采用后者 `_lib/jalali.js` 的 **33 年算术算法**。它没有调用天文观测历法或系统 ICU 转换。原文、MIT 许可、包完整性和可再现的 JavaScript oracle 位于 [固定来源档案](../pkg/display/testdata/shadcn-calendar/README.md)。

```go
persian, err := display.PersianDateOf(date)
midnight, err := (display.PersianDate{
    Year: 1404, Month: 3, Day: 22,
}).Time(location)
```

`PersianDateOf` 按 `date` 自身 Location 的民用年月日转换，不改变原始 instant 或 Location。零时间表示未选值，不能转换为 PersianDate；超出范围也返回错误。`PersianDate.Time` 接受完整的正 Persian 年 **1–275138**、月 1–12，以及该月有效的日；此范围位于固定源 JavaScript Date 可表示的完整年份内。无效日期返回错误，不会自动溢出到下个月。

`Time(location)` 返回该民用日的本地午夜，`nil` Location 使用 `time.Local`。时区变更若使整个民用日期不存在，转换返回错误；普通 DST 重叠或午夜跳变沿用 Go `time.Time` 的行为。转换函数本身不携带原来的时分秒，需要保留时钟时应继续持有原始 `time.Time`。

## 方向、周与本地时钟

`CalendarPersian` 默认使用 Farsi 月名、星期名、Eastern Arabic-Indic 数字，星期六为一周起点，方向为 RTL。`CalendarProps.Direction` 可显式覆盖方向，`WeekStartsOn` 可覆盖周起点。Gregorian 在这两个字段为空时分别继承父方向和区域周起点。Persian 周数按固定源的周起点与包含一月一日的第一周计算；既有 Gregorian 周数保持 ISO 行为。

`CalendarProps.Location` 控制 Calendar 的本地民用日计算；未显式设置时沿用既有 Calendar 的选择值/本地区域规则。选择另一天保留原值在该 Location 的时分秒和纳秒，浏览月份或切换历法不会选择新日期。单选、多选、范围、约束与 DST 处理继续共用原来的真实时间路径。`Month`、`MinDate`、`MaxDate`、`StartMonth`、`EndMonth` 都仍是 `time.Time`，无需传入另一种日期对象。

Persian 的 PageUp/PageDown、Shift 加翻页键和月份/年份菜单使用 Persian 月年边界，左右方向键与导航按钮遵循实际方向。自定义日期单元仍接收真实 `CalendarDay.Date`。原生字体回退与辅助功能状态属于平台表现，不能据此宣称与网页字体或 DOM 逐字相同。

`CalendarProps.WeekBoundaryKeys` 让 Home 和 End 跳到当前周的首日和末日，按下 Shift 时行为相同。周首取自日历显示使用的区域、Persian 默认值或显式 `WeekStartsOn`。周边界可以跨月，受月份和导航限制约束。目标被禁用或隐藏时，焦点留在当前日期。该选项已用于 Gallery 的上游日历与日期选择器示例。默认 Home 和 End 使用月首和月末。 [DayPicker 9.8.1 键盘映射](../pkg/display/testdata/shadcn-calendar/npm/react-day-picker/dist/esm/DayPicker.js#L139) · [周边界的源实现](https://github.com/gpbl/react-day-picker/blob/v9.8.1/src/helpers/getFocusableDate.ts)

`CalendarWith`、`CalendarMultiple`、`CalendarRange` 和使用它们的日期选择器按到达顺序处理连续键盘输入。方向键按日或周移动，PageUp/PageDown 和 Shift 加左右键按月移动，Shift 加上下键或翻页键按年移动。左右方向跟随当前阅读方向。多月日历的日期网格只在当前月份停一次 Tab。翻月后紧接 Enter 或空格会提交新焦点上的日期，Escape 之后到达旧网格的确认键不再提交日期。 [固定 DayPicker 键盘映射](../pkg/display/testdata/shadcn-calendar/npm/react-day-picker/dist/esm/DayPicker.js#L139)

跳过禁用或隐藏的日期时，每次仍走同样的步长。例如按下键从星期三出发，遇到已订日期就继续找下一个可用的星期三。翻月遇到较短的月份，后续搜索从这个月的最后一天继续。按键跨出 `StartMonth`、`EndMonth`、`MinDate` 或 `MaxDate` 时，先尝试允许的边界日期。边界日期不可用时，焦点留在原处。设置 `DisableNavigation` 后，按日或周移动仅限当前可见的月份，按月或年跳转停用。 [固定 DayPicker 日期搜索](../pkg/display/testdata/shadcn-calendar/npm/react-day-picker/dist/esm/helpers/getNextFocus.js)

## DatePickerInput 的状态与解析

`DatePickerInput` 组合真实原生输入框、图标触发器与 `CalendarWith`。应用持有选中日期和地址稳定的 `DatePickerInputState`：

```go
type DatePickerInputState struct {
    Text  string
    Month time.Time
    Open  bool
    Error string
}
```

首次挂载前由应用显式初始化 `Text`；例如选中值是 June 12, 2025 时，可将它初始化成 `"June 12, 2025"`。日期不会在每次构建时覆盖正在编辑的原始文本。应用也可控制 `Month` 与 `Open`，而组件会在解析、浏览、选择和关闭时回写这些状态。调用方应将该 state 存在窗口或页面状态中，避免在每次构建时创建临时值。

`DatePickerInputProps.Parse` 是必填的 `func(string) (time.Time, error)`。文本提交到原生编辑器后，组件以原始文本调用当前构建的 parser；应用决定语言、空值规则、参考日期、时区及错误文案。返回的有效时间保留 parser 产生的 instant、Location 与时钟。Calendar 约束拒绝的日期会被视为错误；成功返回零时间可以清空选值。

解析失败时，原始草稿和 `state.Error` 保留，输入框暴露 Invalid，最近一次有效的日期和显示月份保持可用。解析成功会清除 Error，并把有效日期对应的月份写入 Month。程序直接修改 Text 不等于产生一次原生编辑提交；受控应用同时更新 Text 和日期时应自行执行其解析/校验规则。

`Format` 决定从日历选择后发布的文本。未提供时，Gregorian 使用 `January 02, 2006` 格式，Persian 使用固定 Farsi 完整日期标签。应用应使用与自身 parser 一致的 formatter；组件不会假设任意自然语言 parser 都能识别默认标签。

`OnChange` 仅在接受的日期发生变化时调用，不用于逐字文本通知。`parts.ValueChanged` 区分日期发布；`parts.Root.Changed()` 还包含 InputGroup 传递的原始文本变化。应用回调只从当前构建读取，挂载运行状态不保存 Context、Element 或应用回调。

## Field、真实 Editor 与键盘

返回值 `DatePickerInputParts` 暴露 `Root`、`Editor`、`Trigger`、`Popup` 和 `ValueChanged`。`Root` 可直接返回给 `control.Field`，`Editor` 是保持挂载的真实原生编辑器，浏览日历时不会用文本节点替换它。

```go
control.Field(c, control.FieldProps{
    Label: "Subscription date",
    Error: state.Error,
}, func() ui.Element {
    parts := display.DatePickerInput(c, &date, &state,
        display.DatePickerInputProps{
            Input: control.InputProps{
                Label: "Subscription query",
                OnSubmit: func(text string) { submit(text) },
            },
            Calendar: display.CalendarProps{Location: location},
            Parse: parseDate,
            Format: formatDate,
        })
    return parts.Root
})
```

输入框原有选区、撤销、Field 标签和 `Input.OnSubmit` 路径保持可用。IME 预编辑期间不解析草稿，也不把组合输入的确认键当作应用提交；原生提交标记文本后再解析。正式 native 测试覆盖公开合成输入的组合/提交流程，尚未把真实 Cocoa 取消组合或屏幕阅读器公告计为通过。

编辑器中无修饰键的 ArrowDown 打开日历。图标触发器可切换开关，Disabled 或 ReadOnly 输入无法打开它。浏览月份时保留文本和日期。选日会更新日期、格式化 Text、清除错误并关闭，焦点返回触发器。对于同窗日历，Escape 关闭并返回触发器，点击外部时保留外部目标焦点。日历支持方向键以及月份和年份键盘操作。

文字和 ArrowDown 在同一批到达时，日历会使用解析后的日期。打开前紧接 Escape 会取消打开，紧接 Tab 或 Shift+Tab 会让焦点正常离开编辑器，已输入的文本仍会解析。输入法正在组字时，编辑器会把 ArrowDown 留给输入法处理。

默认使用逻辑末端对齐，间距 10 DIP、对齐偏移 −8 DIP。用 `SideOffset`、`AlignOffset` 可设置自然语言示例的 8 DIP 和 0 DIP。RTL 会镜像对齐偏移。

`display.DatePickerInput` 在父窗口内打开日历。`desktop.DatePickerInput` 和 `desktop.NativeDatePickerInput` 共用同一原生编辑器与状态，在独立窗口渲染日历。两者接收 `desktop.DatePickerInputProps`，内嵌上面的输入属性并通过 `Popup` 配置浮层。传入父窗口的 `Host`，或在父 Context 中预先调用 `desktop.BindHost`。独立路线的 `parts.Popup` 为空，`parts.ValueChanged` 和 `OnChange` 由收到所选日期的父窗口构建发出。`NativeDatePickerInput` 使用子窗口的平台主题，月份和年份可用系统菜单。变更 `Calendar` 的自定义匹配器或渲染回调时，可递增 `Popup.Revision` 来刷新已打开的子窗口。

对按钮触发的独立选择器，用 `desktop.DatePickerProps.FormatDate` 格式化选中值，用 `BuildTrigger` 返回真实按钮。`KeepOpenOnSelect` 允许在即时更新后继续浏览。对范围选择器，可配合 `LiveRange` 发布未完成的首端点或清除当前范围。`Calendar.ExtendRange` 启用已有范围端点的调整，与 `LiveRange` 可独立配置。开启 `Confirm` 或 `ShowTime` 时仍用显式 Apply 提交。

## 英文自然语言示例

Gallery 和独立日期示例通过 `Parse` 回调运行固定上游的 Chrono 2.8.4 英文解析器。可输入 `tomorrow at noon`、`in 3 hours and 12 minutes`、`next Friday at 7pm EST` 或带日期范围的句子。行为沿用上游 `parseDate`，返回首个匹配的起始日期和时间。无匹配时保留已接受的日期，输入框仍可继续编辑。Gallery 使用当前本地时间，独立程序使用 Asia/Tehran 的 June 10, 2025 作为参考时间。 [固定上游示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/examples/base/date-picker-natural-language.tsx)

解析资源随应用打包，由进程内的 Goja 执行，可离线运行。应用仍可通过同一回调接入自己的解析器、业务时钟或服务。固定 npm 版本、生成步骤、许可证及 Node 对照用例见[解析器归档](../internal/datedemo/chrono/README.md)。真实窗口、输入法与辅助技术仍待完整验收。
