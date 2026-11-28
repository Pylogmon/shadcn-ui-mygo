# 原生文本输入

`control.Input` 与 `Textarea` 返回真正的 MyGo 原生编辑器。选择、剪贴板、撤销/重做、组字、密码保护和光标滚动由同一个编辑器处理；调用方持有字符串状态。

```go
control.Field(c, control.FieldProps{
    Label: "Display name", Error: nameError,
}, func() ui.Element {
    return control.Input(c, &name, control.InputProps{
        Placeholder: "Your name", MaxLength: 40,
        OnChange: func(value string) { nameError = validateName(value) },
        OnSubmit: func(value string) { saveName(value) },
    })
})
```

Vega 的默认 Input 高度为 36 DIP，XS、Small、Large 分别为 24、32、40 DIP。输入占满可用宽度，并允许收缩。Vega 字体在宽度 768 DIP 以下为 16、以上为 14。系统文字缩放会相应增高输入框，为原生光标留出空间。

## 按钮与输入样式

`theme.Controller.Style` 和 `theme.Tokens.Style` 可以选择固定 shadcn 的八套样式。Input、Textarea、InputGroup、InputOTP 和使用 `StyleInput` 的类型化输入跟随同一设置。Mira 的默认单行输入与按钮均为 28 DIP。Sera 的输入只在底部绘制边线，焦点和校验错误也通过这条线呈现。切换样式时，原生编辑器保留当前草稿、焦点和选区。 [验证码槽位与样式](input-otp.md#槽位与样式)

Gallery 的「按钮与输入样式」会把选择记录在预设的 `style` 字段。导入含 `buttonStyle` 的旧 Gallery 预设时，会把原来的选项迁移为共享样式。 [固定样式度量](../pkg/control/testdata/shadcn-input/style-metrics.json)

`MaxLength` 使用原生编辑器的 UTF-16 单位限制，覆盖输入、粘贴和 IME 提交，零表示无限。应用直接替换字符串不会被截断，也不会触发 `OnChange`。`OnPaste` 返回 true 消费本次粘贴；返回 false 保持原生选择、插入和撤销。`OnTextKey` 接收原生非文本按键，可通过当次 `TextKey.SetText` 修改文字并消费该键；组字期间交由原生输入法处理。

`OnSubmit` 只报告普通回车。用于提交 IME 候选文字的同一次回车不会同时提交表单；随后再按回车才提交。`Password` 使用原生受保护文本，不向可访问性值或复制操作暴露内容；`Search` 使用原生搜索框语义。`ReadOnly` 保留选择与复制。

## 软键盘与系统填充

通过 `InputProps.Traits` 为原生编辑器指定 `Keyboard`、`Autofill`、`Capitalize`、`Autocorrect` 或 `ReturnKey`。例如邮件字段可使用 `ui.KeyboardEmail`、`ui.AutofillEmail` 和 `ui.CapitalizeNone`。`Autocorrect` 省略时沿用平台偏好。`Search` 默认请求搜索键盘和搜索回车键，调用方可以用 `Traits` 覆盖。

```go
control.Input(c, &email, control.InputProps{
    Label: "Email",
    Traits: control.TextInputTraits{
        Keyboard: ui.KeyboardEmail, Autofill: ui.AutofillEmail,
        Capitalize: ui.CapitalizeNone, ReturnKey: ui.ReturnNext,
    },
})
```

单行编辑器的 `ui.ReturnNext` 提交当前值后把焦点交给下一个可用控件。`TextareaProps.Traits` 支持键盘、填充和文字建议设置，回车继续输入换行。键盘和填充提示交由支持它们的平台处理。桌面硬件输入、粘贴和应用校验继续使用相同的原生路径。Gallery 和独立输入示例为邮件、电话、网址、搜索及数值字段设置相应的键盘。

## 多行输入与表单

```go
control.Textarea(c, &notes, control.TextareaProps{
    Label: "Notes", MinRows: 2, MaxRows: 6,
})
```

Textarea 默认最小高度 64 DIP，按换行和折行内容增长；`MaxRows: 0` 不额外限制增长，`Rows > 0` 固定原生行数。达到显式上限后，原生编辑器滚动以保持光标可见。用户拖拽/键盘调整高度使用 [TextareaWith](textarea.md)，保留原 Textarea 的原生编辑器契约。

禁用的 Textarea 仍向辅助技术提供屏幕上可见的草稿和字段说明，同时保持原生禁用状态。禁用时的占位提示与多行标记仍需 MyGo 提供。

`Field.Error` 在构建编辑器时作用于错误外观，并关联原生错误描述。`InputGroup` 把环与边框放在组合根节点，保留内部编辑器自己的 Disabled/Invalid、原生回调和选择状态；独立输入不继承相邻字段的错误状态。

`FieldProps.Errors` 可同时显示多条错误：忽略空字符串、按原顺序去除完全相同的消息，原有 `Error` 放在列表最前。单条显示普通错误文字，多条显示带原生列表语义的 alert；清空后移除错误容器与编辑器错误关联，保留草稿和选择。

`ErrorContent` 可用当前构建回调替换错误正文，`ErrorLabel` 提供可访问摘要，省略时使用合并后的消息。没有消息的自定义正文必须提供非空摘要。独立槽位使用 `control.FieldError`，由调用方将返回元素关联到实际编辑器；无消息及正文时返回无效 Element。验证规则和提交、编辑或失焦时机由应用持有，参见可运行的 [Field errors 示例](../examples/field-errors/README.md)。

本阶段验证了实际像素、键鼠、剪贴板、原生 IME 客户端和光标几何。真实中文候选窗、辅助技术播报和完整跨平台视觉矩阵仍需验收；对照基线见 [upstream.md](upstream.md)。
