# Avatar

`display.Avatar` 接受 MyGo 已解码的 `ui.ImageSource`（Bitmap/SVG），默认直径32 DIP；`AvatarSmall` 为24、`AvatarLarge` 为40。`Size` 可显式覆盖直径。

八套共享样式使用相同的头像尺寸和组重叠。计数字号随样式变化，Lyra 和 Mira 默认用 12 DIP，其余用 14 DIP。自定义计数也继承字号和行高。头像的 1 DIP 描边和实际画面混色，在浅色主题中压暗边缘，在深色主题中提亮边缘。 [固定头像样式度量](../pkg/display/testdata/shadcn-avatar/style-metrics.json)

```go
display.Avatar(c, display.AvatarProps{
    Image: photo, Fallback: "SD", Label: "Sofia Davis",
    Scale: display.AvatarLarge,
    Badge: &display.AvatarBadgeProps{Label: "Online"},
})

display.AvatarGroup(c, display.AvatarGroupProps{
    Label: "Project team", Max: 3, Total: 8,
    Items: members, // each AvatarProps.Key is a stable member ID
})
```

设置 `Loading` / `Error` 表达应用自己的异步加载状态，经 `Window.Update` 在UI线程发布解码图像。组件没有隐式网络请求。无图像或解码尺寸无效时显示首字母或 `FallbackContent`；`OnLoadingStatusChange` 仅在 idle/loading/loaded/error 状态变化时通知。

`FallbackDelay` 从首次挂载计时，仅经过一次；后续图像变更不会重启已完成的延迟。这对应上游 [Base UI Avatar Fallback.delay](https://base-ui.com/react/components/avatar) 的挂载语义。延迟中不会提前画出回退底色。

头像组默认重叠 8 DIP。`Max` 限制当前显示数量，`Total` 包括尚未传入的成员。计数头像优先采用可见成员中的小尺寸，其次是大尺寸。组的 `Size` 或 `Scale` 可覆盖计数尺寸。可用 `CountLabel` 本地化，用 `CountIcon` 显示随头像直径变化的图标，或用 `CountContent` 自定义。给每个成员稳定的 `Key`，重排或换主题时保留已经开始的回退计时。

头像根节点提供原生 image 角色和姓名，角标说明合并到头像的 Description。装饰性头像设置 `Decorative`。角标位于阅读方向末端的下角，用 `AvatarBadgeProps.Color` 可以调整状态颜色。角标用于显示状态。

## Gallery 上游示例

搜索 **Avatar** 或 **头像组合** 可打开 18 个配置。文档示例涵盖灰阶照片、明暗绿点、头像组、计数图标、下拉菜单和英阿希方向切换。Create 示例展示三种尺寸的照片与首字母、状态图标、分组以及团队邀请的空状态。[固定文档](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/avatar.mdx) · [Create 示例](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/registry/bases/base/examples/avatar-example.tsx)

头像下拉菜单跟随 Gallery 的 Flyout／系统菜单选项。菜单和邀请按钮在预览内显示选择结果。五张原始头像在构建时嵌入，可离线查看。[图片来源](../internal/gallery/avatar-assets/README.md)
