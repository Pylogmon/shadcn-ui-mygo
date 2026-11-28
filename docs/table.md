# Table 组合与原生虚拟表格

`TableWith` 对应固定源的静态表格组合。标题在底部，Header、Body、Footer 共享列宽。行高随原生内容调整，较宽的表格支持水平滚动。单元格支持跨列、跨行和真实原生控件。标题可以换行，无法换行的部分会撑宽表格，横向滚动时可查看完整内容。 [CSS 表格标题宽度](https://www.w3.org/TR/CSS22/tables.html#auto-table-layout)

```go
display.TableWith(c, display.TableOptions{
    Label: "Invoices",
    Columns: []display.TableColumn{
        {Key: "invoice", Width: 120},
        {Key: "status"},
        {Key: "amount", Align: ui.End},
    },
},
    display.TableHeader(display.TableRow(display.TableRowProps{Key: "head"},
        display.TableHead("Invoice"),
        display.TableHead("Status"),
        display.TableHead("Amount"),
    )),
    display.TableBody(display.TableRow(display.TableRowProps{Key: "inv-1"},
        display.TableRowHead("INV001"),
        display.TableCell("Paid"),
        display.TableCell("$250.00"),
    )),
    display.TableFooter(display.TableRow(display.TableRowProps{Key: "total"},
        display.TableCell("Total", display.TableCellProps{ColSpan: 2}),
        display.TableCell("$250.00"),
    )),
    display.TableCaption("Recent invoices"),
)
```

Header、Body、Footer、Row、Head、RowHead、Cell、Caption构造的是描述符；TableWith一次性构建实际UI，使各区段共享列尺寸。Key保持单元格内编辑器、选区和焦点与记录绑定。Content回调替换Text，直接构建Input、Select、Checkbox、Badge或独立动作；回调不为测量而重复执行。动态列也应提供稳定Key。

`Row` 与 `Cell` 的 `Style` 回调接收当前构建中的原生 `ui.Element`，可设置颜色、字号、行高或无障碍描述。它在默认样式之后、构建子内容之前执行一次。元素只在当前构建中有效。共享列宽会计入原生内容的自然宽度和单元格实际使用的横向内边距与边框。

默认按实际原生内容测量自然宽度。`Columns` 可指定首选 `Width`、`MinWidth`、`MaxWidth` 和对齐。`TableCellProps` 可用 `Align` 覆盖对齐，也可同时指定 `ColSpan` 与 `RowSpan`。`RowSpan: 2` 占用当前行及下一行的对应列，下一行只声明其余单元格。跨行范围限制在当前 Header、Body 或 Footer 内。零值按单行处理。需要额外高度时由跨行单元格的起始行补足。较宽内容通过横向视口查看，应用可持有 `ScrollState` 保持位置。Gallery 的「跨行表格」配置提供可运行示例。

跨列单元格需要的额外宽度按覆盖列的当前宽度比例分配。某列达到 `MaxWidth` 后，仍有空间的列继续分担。若覆盖的列都达到上限，则按各列上限布局。处理重叠跨列时，先处理跨度较小的单元格，同跨度按逻辑列起点处理。重排行时，共享列宽仍按同一组内容计算。 [CSS 列宽分配](https://drafts.csswg.org/css-tables-3/#computing-column-measures) · [Chromium 跨列处理顺序](https://chromium.googlesource.com/chromium/src/+/8666e8454af6fedd422d24e6f94a48d1474d7b12/third_party/blink/renderer/core/layout/table/table_layout_utils.cc#134)

Selected只标记应用已选择的行；Expanded为true时应用源中后代aria-expanded=true的背景。Checkbox为true时移除该cell的物理右内边距，RTL仍是right。这两项需要调用方标记，因为MyGo没有公开后代角色/属性查询；组件不会读取私有UI树，也不额外注入选择、展开、排序或过滤行为。没有数据时不自动插入提示，可自行提供跨全部列的空态内容。

`TableWith` 按八套 Create 风格设置表头高度、单元格内距、字号及标题样式。Lyra 和 Mira 用 12 DIP 正文，其他风格用 14 DIP。Maia、Luma 和 Sera 使用 48 DIP 表头和 12 DIP 内距，其余使用 40 DIP 表头和 8 DIP 内距。Sera 的内置表头文字以当前语言转为大写，辅助技术读取原始名称。

`Table(c, TableProps)` 是适合大数据的 MyGo 虚拟表格。`State` 接受调用方的 `ListState`，包括行键、原生列尺寸与选择。`RowCount` 和 `CellContent` 按可见行构建，`Height` 限制视口。`Table` 和 `DataTable` 使用相同的风格字号、表头高度和行配色。MyGo 管理固定表头、列拖动和焦点，原生表头保留其内置字重和大小写。虚拟表格默认使用 MyGo 的正文行高下限，应用可用 `ListState.RowHeight` 指定固定行高。

`TableWith` 提供真实的 Table、Row、Cell、ColumnHeader 及 RowHeader，并公开行列索引和跨度。跨行单元格里的编辑器和按钮保留原生输入、焦点和辅助技术行为。完整平台、屏幕阅读器、字体与视觉矩阵继续记录在 [parity.md](parity.md)。

## Data Table 分页选择

`DataTableProps.Selectable` 启用行复选框和表头的 `Select page` 复选框。表头会显示未选、部分选中和全部选中三种状态。用鼠标或空格键可以切换当前页，其他页的选择按行键保留。没有匹配行时，表头复选框禁用。`Clear selection` 会清除所有页面的选择。 [shadcn/ui Data Table](https://ui.shadcn.com/docs/components/base/data-table#row-selection)

搜索或 `Toolbar` 更新筛选条件后，表头和表体使用同一批当前页数据。`List.HeaderCell` 仍可定制各列表头。

## Data Table 分页

分页器默认提供 10、20、25、30、40、50 条。应用传入的当前条数也会在菜单中显示。切换条数后，新的一页会包含上一页的第一行，按行键保存的勾选会保留。找不到结果时显示 `Page 0 of 0` 并禁用翻页按钮。 [shadcn/ui 分页示例](https://ui.shadcn.com/docs/components/base/data-table#pagination) · [TanStack 分页实现](https://github.com/TanStack/table/blob/v8.21.3/packages/table-core/src/features/RowPagination.ts)

上一页和下一页可用键盘操作。翻页或者更改搜索、筛选、排序和每页行数时，视口回到当前页首行。选中或取消选中记录时，视口停在原处。窗口宽度达到 1024 DIP 时会显示首页和末页按钮。焦点所在的按钮在边界禁用或因窗口缩小而隐藏时，焦点会移到页码。自定义分页器可以把 `DataRows` 返回的筛选后行数传给 `DataTableState.PageCount` 和 `SetPageSize`。

## Data Table 列操作

`DataColumn.Cell` 可以渲染徽标、按钮或编辑器。只要 `Value` 返回了非空文本，辅助技术就能读到这个值。自定义行标题会直接使用它作为名称，普通单元格通过内部原生分组提供它。单元格中的控件仍可分别聚焦和操作。

列头末端的选项按钮支持 Tab、Enter、空格和方向键。可排序列提供升序和降序，列头会向辅助技术报告当前方向。启用 `ShowColumnToggle` 后，允许隐藏的列还有 Hide。从列头菜单隐藏一列后，焦点会转到 `Columns`，可从那里恢复该列。`AlwaysVisible` 列会保留。用鼠标点击列标题仍可切换排序。 [shadcn/ui 列头示例](https://ui.shadcn.com/docs/components/base/data-table#column-header)

应用可用 `List.SortBy` 提供按优先级排列的多个排序条件。相同值会继续按下一列比较，所有条件都相同时保持输入顺序。菜单中的升序或降序会将排序切到该列。选择按行键保留。

## Gallery 上游示例

在 Gallery 搜索 **Table** 或 **表格** 可直达 12 个配置，包括文档的发票、用法、页脚、行操作、英阿希三语，以及 Create 的基础表格、页脚、人员、徽标、行操作、下拉选择和数字输入。首次打开显示七条发票。带页脚的示例保留三列跨度和源中写死的 `$2,500.00`，三条发票的配置也使用该原值。

行操作提供 Edit、Duplicate 和 Delete 演示菜单，选择后关闭菜单。负责人下拉选择和数量编辑会保留每一行的输入。数量框可清空，也可用方向键逐一调整，最小有效值为 0。Flyout 模式使用原生独立窗口，并着色当前展开的行。系统菜单模式的弹出样式和位置由操作系统管理。

窄窗口可横向滚动，每个配置独立记住位置。阿拉伯语和希伯来语翻转列顺序，金额保留源码的物理右对齐。固定版本及文件校验值见 [upstream.json](upstream.json)。
