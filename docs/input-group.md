# Input Group 输入组

在 Gallery 搜索 **InputGroup** 或「输入组组合」，可打开 15 个文档配置和七个 Create 配置。示例覆盖行首、行尾、顶部和底部的附加区，以及图标、文字、加载指示器、快捷键、菜单、卡片表单和代码编辑器。窄窗口可试用英阿希三语布局，切换语言时保留正在编辑的内容。[固定文档](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/input-group.mdx) · [Create 源码](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/input-group-example.tsx)

点击附加区里的文字或图标可聚焦编辑器。附加区按钮可独立打开菜单、复制当前文字或提交预览。剪贴板反馈以系统写入结果为准。代码编辑器按原生光标显示行列号，「运行」会显示当前草稿。提交和发布操作在 Gallery 里显示本地预览。

`control.InputGroup` 可包住 `control.Input`、`control.Textarea` 或自定义原生编辑器。`InlineStart` 和 `InlineEnd` 随当前阅读方向换边，`BlockStart` 和 `BlockEnd` 分别位于编辑器上下。用 `StyleAddon` 可以给某个位置的附加区设置分隔线、间距等样式。回调收到本次构建的原生元素。组合外观、Field 关联和编辑器焦点由输入组统一处理。

`InputGroupButton` 用于附加区中的独立按钮，图标按钮沿用原生图标按钮的内边距。快捷键示例使用 Kbd 显示按键，应用可另外绑定相应操作。[Kbd 示例](../examples/kbd-composition/README.md)

输入组与普通输入框共享 `theme.Style`。外层负责背景、描边和焦点反馈。横排组把外层描边算在总高度内，例如默认 Vega 输入组为 36 DIP。多行输入和上下附加区可按内容增高。附加区按钮使用对应样式的尺寸和圆角。 [按钮与输入样式](text-input.md#按钮与输入样式)
