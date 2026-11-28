# 原生 CodeBlock

CodeBlock 使用一个真正的 MyGo 只读代码编辑器处理选择、复制、查找、滚动和语法着色。原 `CodeBlock` 入口保留默认 200 DIP viewport；`CodeBlockWith` 默认按内容高度，并提供复合槽位。

在 Gallery 搜索 **Code Block** 或「代码块组合」可试用固定指南的 25 个示例、一个内联用法和 Create 专页的 30 个示例。Create 配置包含仅标题与浮动复制、带语法高亮的折行差异、双围栏 Markdown、三个文件标签和带代码块的卡片与对话框。指南和 Create 的配置各自保留折行、展开和标签页状态。 [固定 Code Block 指南](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/code-block.mdx) [固定 Create 示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/code-block-example.tsx)

```go
var codeState display.CodeBlockState

display.CodeBlockWith(c, display.CodeBlockProps{
    Title: "main.go", Language: "go", Code: source,
    LineNumbers: true, StartLine: 10, Wrap: true,
    MaxHeight: 300, State: &codeState,
    Lines: []display.CodeBlockLine{
        {Index: 3, Variant: display.CodeLineAdded},
    },
    OnCopy: func(value string) { copied = true },
}, display.CodeBlockSlots{
    Footer: func(child *ui.Context) { ui.Text(child, "Read-only example") },
})
```

支持 Default/Destructive、DefaultSize/Small、固定/内容高度和上下限、隐藏 Header/Copy、折行、起始行号以及 Added/Removed/Highlighted 行。行号与 diff 符号在装饰性 gutter 中，行背景覆盖整个代码内容宽度；原生选择和复制只包含实际源文字。

默认的 `CodeBlockScrollFadeAuto` 在开启折行时，按原生编辑器的滚动位置渐隐可继续滚动的上下边缘。视口宽度改变后，会按新的折行结果更新内容高度和渐隐。`CodeBlockScrollFadeVertical` 可在不折行时启用相同效果，`CodeBlockScrollFadeNone` 可显式关闭，`CodeBlockScrollFadeBottom` 用于固定长度的预览。Gallery 中的 Show More 收起时提供前十行，工具栏仍可复制完整原文。指南的差异工具栏复制保留原始补丁标记，Create 的流式差异复制去掉行首标记。

自定义 Header/Actions/Footer 在对应原生容器构建。复合 helpers 包括 CodeBlockHeader/Title/Actions/Footer/Content/CopyButton。自定义原生按钮可调用 `CodeBlockAction` 应用浮动背景、描边和标题栏的主题悬停色。没有标题时操作浮在逻辑末端。鼠标悬停或键盘焦点进入时显示操作。系统报告主指针为低精度设备时，操作直接可见。代码本身保持 LTR，RTL 镜像外围操作布局。

八套共享风格套用固定 CSS 的两种尺寸、标题字号、内边距、工具栏位置、圆角和键盘焦点圈。Luma 和 Rhea 使用外描边，错误状态和差异行以半透明底色区分。ANSI 的反显和淡色根据当前代码块的实际底色计算。

`CodeBlockProps.SkipTab` 和 `CodeBlockContentProps.SkipTab` 可让 Tab 与 Shift+Tab 跳过代码编辑器。点击、显式聚焦、选区和复制仍可使用，复制等按钮保持原有键盘顺序。Gallery 的终端输出示例可以切换这个行为。 [Code Block 可访问性](https://ui.shadcn.com/docs/components/base/code-block#accessibility)

切换 Language、主题、Size、Wrap 或流式追加代码不会重建 Buffer。受控文字按 UTF-8 边界做局部 Edit，原生锚点继续跟踪；调用方可持有 CodeBlockState 保留 owner 移除期间的 editor。行号/折行的默认原生编辑器快捷键不能覆盖受控展示，其他原生和应用 bindings 保留。

CopyButton 等待真正的 WriteClipboardThen 成功后才显示 Copied、播报并调用 OnCopy。错误调用 OnError（整块属性为 OnCopyError）；不会显示伪成功。反馈持续两秒，重复复制不延长已显示反馈，空闲时不持续重绘。异步完成只保留数据，回调与播报在存活的当前构建执行；卸载后不回放旧反馈。

内容选择与查找仍用原生编辑器。默认语法使用 MyGo 已提供的 lexer、别名及主题，未知语言显示为纯文本。横向渐隐需要读取实际横向偏移和可滚动范围。MyGo v0.10.0 编辑器状态提供竖向偏移和视口高度，横向数据仍需运行时公开。完整的字体、平台与读屏矩阵仍待验收。

## 预计算高亮

`CodeBlockProps.Highlights` 和 `CodeBlockContentProps.Highlights` 可接收 Shiki 等高亮器已经算好的文本样式。把换行统一为 LF，再使用有序、互不重叠的 UTF-8 字节区间。原生编辑器支持前景色、背景色、粗体和斜体。超过 24 种的前景样式使用默认文字样式，背景色仍会绘制。只有当前代码与高亮源文字相同才应用这些样式，因此延迟返回的数据可以和流式代码更新一起使用。

```go
code := "result = 42"
highlight, err := display.NewCodeBlockHighlights(code, []display.CodeBlockHighlightSpan{
    {Start: 9, End: 11, Foreground: ui.Hex("#005cc5"), Bold: true},
})
if err != nil {
    return err
}
display.CodeBlock(c, display.CodeBlockProps{Code: code, Highlights: highlight})
```

Gallery 的 JSON、CSS 和 Python 示例使用固定上游的 Shiki 3.23.0、TextMate 10.0.2 和 GitHub 明暗主题。程序运行时直接使用生成的 Go 数据。重新生成时，在独立 Node 项目安装 `shiki@3.23.0`，把 `@shikijs/vscode-textmate` 的版本覆盖为 `10.0.2`，再运行下面的命令。 [固定上游高亮器](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/lib/highlighter.tsx)

```sh
node scripts/code-block-highlights.mjs /path/to/node/project | gofmt
```

## 在应用内使用 Shiki

应用可选用 `pkg/display/shiki` 为任意输入生成明暗高亮。它通过一个长期运行的本地 Node 进程调用固定上游的 JavaScript 引擎。13 种语言及其别名按需加载。连续追加代码时，已完成行的语法状态和颜色会复用，尾端半行会重新计算。ANSI 继续使用 Code Block 的终端模式。

在独立目录保存以下 `package.json`，再在其中运行 `npm install --ignore-scripts`。

```json
{
  "private": true,
  "dependencies": { "shiki": "3.23.0" },
  "overrides": { "@shikijs/vscode-textmate": "10.0.2" }
}
```

```sh
go run ./examples/code-block-shiki -shiki-project /path/to/node/project
```

示例可直接粘贴代码，修改语言或切换明暗主题。集成时在后台调用 `shiki.Open` 和 `Client.Highlight`。通过 `Window.Update` 按当前代码和语言发布结果，将 `Light` 或 `Dark` 赋给 `CodeBlockProps.Highlights`。从 Open 传入的 Context 或 `Client.Close` 可结束进程。普通 Code Block 和 Gallery 内置示例仍直接运行 Go 代码。

设置 `Language: "ansi"` 可显示带颜色的终端日志。支持 GitHub 明暗主题的基本和高亮终端色、256 色、RGB 前景与背景，以及粗体、半透明淡色、斜体和反色。每条原始日志行独立着色。软折行仍属于原行，未结束的控制序列止于该行。进入原生编辑器及默认复制前会去掉控制序列。用自定义复制按钮时，可传入 `display.CodeBlockANSIText(output)`。文本样式使用原生编辑器的 24 个额外样式槽，超过容量的前景使用普通文本样式。 [固定上游高亮器](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/lib/highlighter.tsx#L85-L99)

SDK 回归覆盖明暗主题下的滚动渐隐、原生 UTF-8 选择与剪贴板、异步复制、真实折行与横向滚动、十万行文件、稳定的编辑器标识、RTL 及显示快捷键隔离。Copy/Check 使用固定 Lucide 0.474.0 原始 SVG，来源和哈希在 `pkg/display/assets`，共享许可证随应用打包。
