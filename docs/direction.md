# 文字方向

`display.Direction` 为一组原生控件设置文字和布局方向。用 `ui.RightToLeft` 从右向左排列，用 `ui.LeftToRight` 从左向右排列。

```go
display.Direction(c, ui.RightToLeft, func() {
    ui.Row(c).Children(func() {
        ui.Text(c, "نسيت كلمة المرور؟")
        control.Button(c, "تسجيل الدخول", control.ButtonProps{})
    })
})
```

子控件可以用 `c.Direction()` 读取当前方向。使用 `PaddingStart` 和 `PaddingEnd` 会跟随方向，`Padding` 的四个独立边距仍按物理边定义。图片和图标保持自身朝向，有方向含义的图标可按当前方向选择。

## 桌面菜单

`desktop.Menu`、`DropdownMenu` 和 `Menubar` 默认在触发控件下方对齐阅读方向的起始边。LTR 对齐左边，RTL 对齐右边。RTL 子菜单用左方向键展开，用右方向键返回上一级。用快捷键打开的 `ContextMenu` 会跟随目标的下角移动，切换方向时会换到另一侧。用鼠标打开时，菜单以实际点击位置为锚点，缩放目标时也会正确定位。

显式设置 `Placement` 时，使用 MyGo 的物理边。默认对齐随方向改变时，MyGo 会重新创建已打开的 Flyout，菜单继续使用调用方的状态。需要在切换方向时保留同一窗口中的本地编辑器或焦点，可以固定 `Placement`。

## 弹出层、悬停卡片和工具提示

`PopoverProps`、`HoverCardProps` 和 `TooltipProps` 都可以用 `Side` 选择浮层出现在哪一侧，用 `Align` 选择它在那条边上的对齐方式。

```go
desktop.PopoverProps{
    Side:        desktop.PopupBottom,
    Align:       desktop.PopupAlignStart,
    AlignOffset: 8,
}
```

这个设置让浮层出现在按钮下方，从起始边再向中间移 8 DIP。左到右时起始边在左边，右到左时在右边。左右侧的起点是顶部，终点是底部。`PopupInlineStart` 和 `PopupInlineEnd` 会随阅读方向切换左右侧。已有的 `Placement` 仍可指定固定的物理位置。

`AlignOffset` 也适用于 HoverCard、Tooltip 及其平台主题入口。`Align` 为 Start 或 End 时，正数从对应边向内移动。居中时，正数沿横向移向阅读方向的结束边，或沿纵向向下移动。负数反向移动。偏移会跟随父窗口缩放。位置和避让仍由原生窗口处理。 [固定 Base UI 偏移规则](../pkg/desktop/testdata/shadcn-menu/npm/base-ui-react/utils/useAnchorPositioning.mjs#L138)

在 Gallery 的 Popover 中选择「三种对齐方式」，用「弹出层对齐方向」和「沿边偏移」试用。单独修改偏移会移动已打开的同一个窗口。macOS 的 `NativePopover` 由系统将箭头放在所选边的中央。需要对齐边缘时可以使用样式 Popover。

## Gallery 示例

在 Gallery 搜索 **Direction** 或「文字方向」，可切换登录卡和 Direction 用法。语言菜单支持阿拉伯语、希伯来语和英语。登录卡里的标题和找回密码链接会跟随方向切换，表单草稿会保留。用法示例显示 `c.Direction()` 的当前值。父级方向更新时，已打开的样式浮层与系统风格弹层也会更新自己的文字和布局，关闭后把键盘焦点还给打开按钮。

共用 Button 对包含从右向左文字的标题使用不换行排版，避免阿拉伯语、希伯来语及混合文字在空间足够时出现省略号。按钮很窄时，可见文字裁切在标题区域内，完整名称仍可供辅助技术读取。

固定指南、原语和登录卡均已校验。实机读屏、触控以及其他组件的完整跨平台方向对照仍待验收。 [固定源码清单](upstream.json)
