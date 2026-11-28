# 数值、日期、时间与文件输入

`NumberInput`、`DateInput`、`TimeInput`、`FileInput` 直接绑定应用拥有的数值、时间或文件路径；原有字符串 `Input` 的密码、搜索、只读、选区、撤销与 IME 行为保留。`StyleInput` 可把相同的主题、尺寸、禁用和错误外观应用到公开的原生编辑器根节点。

```go
// 状态保存在应用模型中，不在每次 View 中重新初始化。
amount := 123.0
minimum, maximum := 0.0, 10000.0

control.Field(c, control.FieldProps{
    Label: "Amount", Description: "Enter a unit price",
}, func() ui.Element {
    return control.InputGroup(c, control.InputGroupProps{Prefix: "USD"},
        func() ui.Element {
            return control.NumberInput(c, &amount, control.NumberInputProps{
                Min: &minimum, Max: &maximum, Step: .5,
                OnSubmit: func(value float64) { saveAmount(value) },
            })
        })
})
```

数值输入使用与 `Input` 相同的公开原生文本编辑器。可编辑 draft 与已提交的 `float64` 分开：符号、未完成指数或超出范围的文字保留在编辑器中，不覆盖最后有效值；有效、有限且在范围内的编辑触发 `OnChange`。Enter 和失焦规范化文字，无法提交的 draft 恢复为应用值。应用修改数值会更新 draft。默认 Step 为 1，Up/Down 递增并按可选上下界限制；Step 不决定输入精度，也不提供浏览器的 step-mismatch 验证。无效范围或非正、非有限 Step 会使编辑器只读并标记错误；非有限应用数值标记错误。

`NumberInputProps.Handle` 指向实际文本编辑器，返回的 Element 是布局根。Field、LabelFor、InputGroup 把标签、描述、错误和 addon 焦点关联到同一实际编辑器；同时提供上下界时，Range/Step 元数据也位于该编辑器。它保留原生文本选择、IME 和撤销，角色仍为文本字段。可用 `Stepper: &control.NumberInputStepperProps{}` 添加加减按钮；不提供浏览器约束验证气泡。

`NumberInputProps.FontSize` 直接覆盖真实编辑器字号，并保留系统文字缩放；0 使用主题和 Size 比例。Stepper 的加减按钮内嵌在与编辑器共用边框的 InputGroup 中；已有外层 InputGroup 时复用外层表面，不叠加内部边框。可分别配置 Decrement / Increment 的 ButtonProps（变体、图标、可访问性 Label）和 Tooltip；按钮复用键盘的范围、空值及草稿提交，边界、只读、禁用和 IME 组合期间统一禁用。调用 `desktop.BindHost` 后，提示自动使用同窗口的 `desktop.Tooltip`，共享外观、位置、焦点、Escape 和卸载生命周期；没有 Host 时使用标准同窗提示。配置示例见 [通用控件能力](control-capabilities.md)。

需要可选数值时，传入应用持有的 `Empty *bool`。`true` 显示真实空编辑器与 Placeholder；清空只改变 Empty 并保留最后数值，输入0则得到存在的0。未提供 Empty 时保留原来的必有值行为。`OnEmptyChange` 只通知用户引起的存在状态转换，应用外部同步不会触发；`OnChange` 只通知有效数值提交。从空变为数值会分别通知 `OnEmptyChange(false)` 与 `OnChange(value)`，应用若统计编辑次数，应分别处理存在与数值通道。空值Enter不提交，Up／Down从0开始再加减Step并遵守边界。空值不暴露有值的Range元数据。

两个回调均可同步重定向模型。`OnEmptyChange(false)` 若恢复Empty=true，将保留旧数值；回调主动写入的新数值优先保留。失焦／无效提交恢复当前空值或有效模型，不将空值伪造为0。原生选择、IME候选提交和撤销仍由同一编辑器处理。

```go
control.DateInput(c, &app.date, control.DateInputProps{Label: "Date"})
control.TimeInput(c, &app.time, control.TimeInputProps{Label: "Time"})
control.FileInput(c, &app.paths, control.FileInputProps{
    Label: "Picture", Parent: app.window,
    Filters: []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg"}}},
    OnChange: func(paths []string) { app.selectionChanged(paths) },
})
```

日期使用 MyGo 的本地化日期按钮和日历，支持系统键盘选择和 Escape 取消。更改日期保留 `time.Time` 的时钟字段与 Location。时间使用原生小时、分钟及 AM/PM 分段，按用户的 12/24 小时制显示。数字、Up/Down 和段间左右键由原生控件处理。

可编辑的内联 Time 把 Handle、Invalid、描述和错误关联放在原生组上。Field 和 LabelFor 给组设置标签，内部时间段继承可读的标签前缀。用户可以通过 Tab 和方向键进入原生时间段。指定段的程序聚焦需要 MyGo 公开分段接口。Date 的 Handle 和 AutoFocus 作用于日期按钮。

日期和时间的 `ReadOnly` 模式使用可选择、可复制的原生文本字段。文案按当前地区和 12／24 小时制格式化，Handle 与 Field 关联指向文本字段。应用可以直接更新显示值。切换到只读时会丢弃打开的选择器草稿。可在独立输入示例的 **Basic and Field states** 试用两个只读字段。

### 可选日期和时间

绑定 `Optional.Empty` 后，日期和时间可以留空。应用持有一个 `bool` 记录是否为空，并继续用 `time.Time` 保留上次的日期、时刻和时区。Gallery 的 Input Types 从空值开始，打开原生弹层可用日期网格或时间分段编辑草稿。按 Apply 确认，按 Cancel 或 Escape 放弃草稿。已有值时，可以在弹层按 Clear，或在触发按钮上按 Delete 或 Backspace 清空。

```go
control.TimeInput(c, &app.time, control.TimeInputProps{
    Label: "Time",
    Optional: control.DateTimeOptionalProps{
        Empty: &app.timeEmpty, Placeholder: "Select time",
    },
})
```

空字段从保留值开始编辑，零 `time.Time` 使用本地当天和午夜作为草稿。当天或午夜都可以作为有效值确认。`OnEmptyChange` 在用户改变是否为空时先通知，有效值发生变化或从空变为有值时再调用 `OnChange`。应用可以在 `OnEmptyChange` 中拒绝这次切换，也可以同步替换值或空状态并关闭旧草稿。可选模式的 Handle 绑定触发按钮，`Label` 同时命名打开后的选择器。文案可通过 `Placeholder`、`ApplyLabel`、`CancelLabel`、`ClearLabel` 本地化。

`Optional.AutoFocus` 在可选日期或时间字段首次出现时聚焦触发按钮。用户激活按钮后打开选择器，按 Escape 回到按钮。只读模式下，自动聚焦和空值占位文字都作用于文本字段。

文件输入是主题化原生按钮，用户通过点击或键盘激活后才调用 `mygo.Dialog.Open`。对话框在 View 外运行；结果通过值和弱 Services 请求新构建，再使用当前属性中的 `OnChange` / `OnError`。取消保留原选择，等待时禁用并标记 Busy；卸载或换绑状态会丢弃旧结果。Filters 与回调路径均复制，默认单选只保留首个路径，Multiple 支持多选。应用也可提供长期拥有的 `FilePicker`，它只能携带值与原生 Window，不能捕获 Context 或 Element。绑定值是桌面本地路径，不是浏览器 File/Blob。

固定源的 email、tel、URL 使用字符串 Input，并通过 `Traits` 请求对应的原生软键盘。邮件和电话示例也为支持的平台提供填充提示。应用仍在 Field 中显示校验错误。`NumberInputProps.Traits` 将同一设置转给内部编辑器，示例请求小数键盘。硬件键盘和粘贴仍可输入带符号、带小数或使用指数的数值。`StyleInput` 负责传入根节点的外观。 [软键盘与系统填充](text-input.md#软键盘与系统填充)

运行 `go run ./examples/typed-input` 或 `make inputs-app`。Input Types、Basic and Field states、With controls、Form 四个区域覆盖固定源输入类型、独立文件例、Field/InputGroup、选择器、搜索按钮与表单校验/提交/取消。可用 `-section types|states|composition|form`、`-dark`、`-snapshot /path/input.png` 生成实际原生画面。来源、18 份原文摘要与原生边界见 [源归档](../pkg/control/testdata/shadcn-input/README.md)；真实系统文件选择器、输入法候选窗和辅助技术仍属于平台验收。
