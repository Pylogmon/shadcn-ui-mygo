# Chart

`display.Chart`使用MyGo原生Plot、坐标尺度、矩形和路径绘图，支持Bar、Line、Area、Pie、Donut、Radar与Radial。数据来自应用的Labels和Series，颜色默认取当前主题的五个Chart token；也可为系列显式设置Color。

Pie、Donut、Radial和Radar会在当前构建作用域内解析调色板，再把独立颜色与数值快照交给延迟绘制。局部主题、并列的不同主题及动态换色因此与各自的Legend和Tooltip保持一致；显式Series.Color和CategoryColors仍优先。绘制回调不保留Context或应用格式化/内容回调。

```go
radius := float32(5)
display.Chart(c, display.ChartProps{
    Kind: display.BarChart,
    Orientation: display.ChartHorizontal,
    Label: "过去六个月的访问量", Height: 240,
    Labels: []string{"January", "February", "March", "April", "May", "June"},
    Series: []display.ChartSeries{
        {Name: "Desktop", Values: []float64{186, 305, 237, 73, 209, 214}},
    },
    Cartesian: display.ChartCartesianProps{
        HideValueAxis: true, HideGrid: true, HideCursor: true,
        BarRadius: &radius,
        FormatCategory: func(label string) string {
            letters := []rune(label)
            return string(letters[:min(3, len(letters))])
        },
    },
})
```

FormatCategory只改变坐标轴显示，Tooltip、检查值和数据索引仍保留原始分类。

Orientation的零值ChartVertical保持现有纵向入口；ChartHorizontal仅作用于Bar。它让数值沿物理X轴增长，正值向右、负值向左，分类从上到下排列。RTL保留这一数据坐标方向，分类文本本身仍按应用方向排版。Line/Area及极坐标家族不随该属性转置。

Cartesian配置提供隐藏数值轴、分类轴、网格和检查线的独立选项，以及分类/数值轴格式化和Bar圆角。BarRadius为nil时沿用原来的3DIP，可显式传0。横向分类轴默认最多占60DIP，长文字省略以保留绘图区；CategoryAxisMaxWidth可以设置其它有限正值。分类轴隐藏时不预留对应轨道。

单系列Bar可使用CategoryColors逐分类着色。它同时作用于条形、Tooltip指标和可选分类Legend；多系列Bar继续按系列着色与生成Legend。应用也可直接组合ChartLegend和ChartTooltip，或用TooltipContent自组原生内容，例如省略标题、指标或添加应用信息。回调只在当前构建调用，不保存Context或Element。

Radar的图形、Legend与Tooltip按系列取色，切换分类不会改变系列的提示色块；CategoryColors不覆盖Radar的系列颜色。Pie、Donut与未堆叠Radial继续按分类取色，堆叠Radial按系列取色。

未堆叠的Pie、Donut和Radial只绘制第一个Series；额外系列也不会进入数值域、指针命中、Tooltip或无障碍检查值。堆叠模式及Radar保留所有实际绘制系列。独立ChartTooltip/ChartLegend的空内容不参与父布局，不额外占用Gap；非空内容恢复显示时仍保留相邻原生编辑器的身份。

默认和自由组合的 Tooltip 共用八套样式的外观。最小宽度为 128 DIP，横向内边距为 10 DIP，纵向为 6 DIP。Vega、Nova、Maia、Lyra 和 Mira 使用背景色、半透明边框和两层阴影。Luma、Rhea 和 Sera 使用 `Popover` 底色、`PopoverForeground` 标题色和外描边。Lyra 和 Sera 为直角，Mira 的标题行高为 1.625。数值采用前景色、等宽字体、500 字重和等宽数字。省略标题会收起标题行，空 `Items` 会隐藏 Tooltip，宽格式化值可撑开布局。

独立 Legend 使用 8 DIP 色块、6 DIP 条目间距、16 DIP 外层间距和 12 DIP 顶部留白，继承父前景、字体与字重。窄图表按整项换行，空间充足时排成单行。

原生 Text 的行盒至少容纳字体度量，即使 `LineHeight` 设为 1，系统字体仍可能高于 CSS 的 12 DIP 行盒。默认数字格式跟随当前窗口的地区格式，未指定地区时使用界面语言。Tooltip 和无障碍读值按源用法最多显示三位小数，坐标刻度和数据标签保留原有精度与指数。格式化只改变文字，回调仍收到原始数值。`FormatValue`、`Cartesian.FormatValue` 和各标签的格式化回调保留优先级。

Stacked使用正负分开的堆叠，Normalized沿MyGo的StackNormalized契约，按每个分类中全部有限值的绝对值总量计算比例；混合正负值分别保留方向，两侧不会各自变成100%。数值轴以实际几何单位格式化，Tooltip仍接收原始数据值；Cartesian.FormatValue可独立格式化数值轴，顶层FormatValue继续作为通用值格式入口。缺失、NaN和Infinity不伪造为测量值；极大或极小的有限值只缩放绘图计算，不改变检查回调中的原始值。

Selected是应用持有的分类索引，-1表示未检查；省略时使用组件局部状态。每个图表只有一个原生键盘停靠点，纵向用Left/Right、横向用Up/Down检查有效分类，Home/End到首尾，Escape退出检查。指针移动按对应分类维度选择；键盘操作不会被静止指针立即覆盖。无障碍Value包含分类、系列及格式化值。真实读屏与平台输入矩阵仍须验证。

Gallery的Data & display页包含两张交互示例卡。Visitor explorer可切换横纵方向、单系列/分组/堆叠/绝对比例、正负变化和浏览器分类配色，单独显示坐标值、网格与Legend，并更新或恢复实际数据。比例坐标只改变轴格式，Tooltip仍显示原始计数。Chart style explorer可切换Line、堆叠Area、Pie、Donut、Radar和Radial；自己的Update/Restore按钮会改变月份两系列或浏览器分布。两卡共用默认开启的Animate chart changes开关，Reduce motion优先；两个图表分别持有选择和更新状态，离页返回保留应用配置。所有示例均直接调用公开Chart API。

高层Chart默认对七类图表的实际矩形、曲线和极坐标角度做数据动画，可配置时长、延迟及缓动，减少动态效果会立即收敛；具体时序与原生适配见[Chart动画](chart-animation.md)。

ChartContainer在网页源中负责上下文和样式，Recharts负责几何。高层Chart以外，现在可以通过[Chart自由组合](chart-composition.md)的独立配置作用域、TooltipContent与LegendContent，直接组合原生Plot/Rule/Anchor及其它控件。任意Recharts组合、完整Brush/ReferenceLine/LabelList配置、自由margin语义及其它动画选项仍未全部具备；当前入口不代表完整图表目录已验收。对应固定示例、文档、MIT许可及文件校验归档于`pkg/display/testdata/shadcn-chart`，完整差异见[parity.md](parity.md)。
