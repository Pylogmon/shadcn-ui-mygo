# Message Scroller

`MessageScrollerWith`及其Provider、Root、Viewport、Content、Item、Button部件移植固定shadcn primitive的回合锚定与跳转行为。状态由应用持有，每个同时挂载的Provider使用独立的`MessageScrollerState`。

```go
conversation.MessageScrollerWith(c, &scroll, conversation.MessageScrollerProviderProps{
    AutoScroll: true,
}, func(c *ui.Context) {
    conversation.MessageScrollerViewport(c, conversation.MessageScrollerViewportProps{}, func(c *ui.Context) {
        conversation.MessageScrollerContent(c, conversation.MessageScrollerContentProps{}, func(c *ui.Context) {
            for _, message := range messages {
                conversation.MessageScrollerItem(c, conversation.MessageScrollerItemProps{
                    ID: message.ID, ScrollAnchor: message.IsUser,
                }, func(c *ui.Context) {
                    ui.Text(c, message.Text).Selectable()
                })
            }
        })
    })
    conversation.MessageScrollerButton(c, conversation.MessageScrollerButtonProps{})
})
```

应用把`scroll`保存在窗口或页面状态中，放在有明确高度约束的容器内。ID应稳定且唯一；默认ID也作为原生部件Key，可显式提供可比较的Key。正文可以放Bubble、Message、附件及实际原生编辑器。

默认`AutoScroll`为false，初始位置为End；还可选择Start或LastAnchor。默认边缘阈值8DIP、上一回合预览64DIP、命令偏移0DIP。可选数值使用指针，允许显式传0。初次按End或LastAnchor打开、且没有显式ID恢复时，Viewport在等待定位期间暂时隐藏。已排队的消息ID命令优先于默认位置。

开启自动滚动后，停在末端时跟随流式正文；读者滚轮、键盘或操作滚动条会中断跟随。新单个锚点回合放到阅读线附近，末尾暂留空白让后续回答增长；空白被消耗后交回末端跟随。历史前插默认按可见消息ID保留相对位置；开启跟随时，批量新增多个锚点仍保持末端。返回末端可恢复跟随。卸载Root、Viewport或Content会清理过期布局、即时命令及原生平滑滚动；等待尚未出现ID的命令单独保留。

`ScrollToMessage(id, options...)`支持Start、Center、End、Nearest四种对齐及Smooth。空列表可预先排队一个ID；非空列表的未知ID返回false。`ScrollToStart`和`ScrollToEnd`要求Viewport已挂载。`Scroll`是真实的`ui.ScrollState`，可读取原生坐标；命令和应用状态变更在UI线程执行。

`Scrollable()`区分两端是否还有真实内容，排除回合尾部占位；Following期间也会抑制流式追加尚未追上的短暂End缺口。`Visibility()`按阅读线返回当前锚点及可见消息ID。`Mode()`报告Following、Free、Anchored或Jumping，`Pending()`、`AutoScrolling()`及`TailSpace()`提供对应状态。跳转按钮默认平滑滚动，可设置Instant；OnClick返回false取消默认跳转。按钮离场动画期间已退出输入、Tab及无障碍导航。

Content 的默认行距随样式变化，Nova、Lyra 和 Mira 用 24 DIP，其余用 32 DIP。通过 `MessageScrollerContentProps` 设置 `Gap`、`PaddingStart`、`PaddingEnd`，跳转会纳入这些值。自由阅读时切换样式，会尽量让首条可见消息留在原来的屏幕位置。显式跳转按新布局定位，跟随模式继续贴住底部。内容继承祖先字体和颜色。Viewport 使用 `ui.Scroll` 的原生滚动条，颜色、宽度、RTL 位置、悬停显示和拖拽均遵循 MyGo。动态启用减少动画会停止本组件已知目标的平滑滚动。

Viewport默认保留嵌套原生滚动与常规链式滚动。仅在没有嵌套Scroll的平面正文中，可显式设置`ContainScrollAtEdges`阻止边缘事件向外传播。MyGo先向祖先分发自定义输入，再执行子Scroll默认行为，公开API没有CSS overscroll-behavior或已处理wheel查询，不能对任意嵌套正文自动复刻该CSS规则。

平滑跳转期间，在消息内的原生滚动区滚动会让外层消息列表停在当前位置，内层照常接收滚轮。触屏读取 MyGo 的触点移动事件，解除回合锚定或停止平滑跳转。即使消息内的编辑器接管了滑动，外层列表也会停下来，内层仍可正常滑动。开启减少动态效果的同时发出新跳转时，以新目标为准并直接定位。

Content使用原生RoleLog，Viewport为有名称的Region；ARIA的独立relevant/live配置没有公开对应字段。真实读屏、触摸、跨平台及全部源示例视觉矩阵仍须验收。

旧`MessageScroller(c, *ui.ListState, count, props, row)`保留MyGo可变高度虚拟列表接口，适合大列表；FollowEnd、HoldPlace及按索引跳转遵循原生ListState。新的回合锚定组合构建完整原生Scroll内容，没有声称提供虚拟化锚定或VirtualViewport。

完整primitive、几何/控制器/命令源码及测试固定归档于`pkg/conversation/testdata/message-scroller`；文件校验与许可随归档保存，来源索引见[固定上游](upstream.md)。

## Gallery 示例

在 Gallery 搜索 **Message Scroller** 或「消息滚动组合」，可切换固定版本的 13 个配置。组件指南有 11 个预览，其中包括用户或助手回合锚定、群聊加入标记、可调的上一回合留白、流式跟随、已保存对话的三种打开位置、历史前插、七种消息入场动画、指定消息跳转、当前回合目录与滚动方向提示。此外还有独立滚动状态示例和一个 Create 聊天示例。 [固定源码清单](upstream.json)

模拟聊天使用固定原文、等待时间和按词输出节奏。Create 示例可以停止当前回复并保留已经收到的文字。入场动画作用于消息的视觉层，原生滚动组件继续测量稳定的行尺寸。阅读目录使用独立原生 HoverCard，遵循桌面弹层的非负间距。读屏、触控和完整的跨平台视觉对照仍待验收。
