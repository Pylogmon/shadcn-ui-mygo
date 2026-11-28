# 独立消费者与模块 ZIP 验证

`examples/consumer/main.go` 是只使用公开包的原生应用示例：主题控制器、局部Rose主题、原生输入、Flyout/系统菜单选择，以及调用方指定路径的主题保存与恢复。复制到自己的模块后可通过正常Go依赖构建；不需要导入本项目internal包。

```sh
go run ./examples/consumer
go run ./examples/consumer -preferences /tmp/native-theme.json
make verify-consumer
```

`verify-consumer` 将已提交HEAD打包为标准Go模块ZIP，并创建临时文件代理。新建的外部消费者模块使用require引用该版本；GOWORK关闭，不使用replace。模块缓存和构建缓存在每次验证开始时均为空，SDK从生成的ZIP读取，其余固定依赖从官方Go代理下载并按正常校验数据库验证。SDK本地制品尚未公开发布，因此仅它的校验数据库查询被禁用。

流程实际编译外部消费者、运行它的PNG渲染和主题保存，再启动第二个消费者进程只加载设置，比较主题与局部控件的实际像素。随后从模块代理运行Gallery的浅色和深色渲染。工作区未提交的SDK改动不会混入模块ZIP；消费者示例独立复制，其源码校验值另行记录。

输出保留在 `build/consumer-verification/run-*`：模块ZIP/版本信息、外部go.mod/go.sum、依赖图、命令日志、设置文件、四张PNG与receipt.json。记录包含SDK提交、伪版本、ZIP和示例SHA-256、Go版本及目标平台。临时模块/构建缓存完成后删除。

清理会先恢复本次独占缓存中只读目录/文件的owner权限，避免Go下载模块的只读目录残留；不沿符号链接进入其它目录。清理失败会与原验证错误合并并返回非零退出状态，不再静默忽略。此清理只作用于验证器自行创建的临时缓存，不处理用户现有缓存。

```sh
go run ./cmd/verify-consumer -ref <commit> -out build/consumer-verification
```

该流程证明本地模块制品可被独立消费者使用并运行无窗口原生渲染，没有发布到公共Go代理，也没有替代真正窗口的启动、系统主题变化、三平台运行或完整组件验收。新模块实现提交后可再次使用同一流程验证该提交。

会话SDK与Gallery阶段完成后，于2026-11-09再次验证提交`09a56667eac94250dc89a8fbc42534c5458faf77`，伪版本为`v0.0.0-20261109111738-09a56667eac9`。空模块/构建缓存、关闭workspace、无replace的外部构建、跨进程主题恢复像素及Gallery明暗渲染均通过。证据保存在`build/consumer-verification/run-1723552001`，模块ZIP的SHA-256为`1f1e7069991f4a38803b4bec0d4630f42a3a28cdc378b9821e4c8593934a0ba4`；消费者源码SHA-256为`b678ffb61c408baf655f9a26dfc89effa00a3c54041f25949d347a4c85efa91f`。Root另外核对receipt、实际依赖图、ZIP哈希，并查看恢复后的消费者与模块Gallery深色PNG。

图表SDK与Gallery阶段完成后，同日验证提交`d72dbc0238b7a6455be8838917b34d665469b224`，伪版本为`v0.0.0-20261109122650-d72dbc0238b7`。全新缓存、关闭workspace、无replace条件下的tidy、模块图、消费者编译、首次渲染、第二进程恢复、Gallery明暗渲染与环境检查八步通过。证据为`build/consumer-verification/run-3091013942`；ZIP SHA-256为`1fa04441a4665e63c2f909afe2ce822dd1ca90d03ef56a86474fc8a6cf17ba69`，消费者源码校验值不变。独审与Root均实际查看恢复消费者和Gallery深色PNG，Root另核验收据、实际模块图及两个文件哈希。该记录只覆盖该提交，不包含后续在途Chart自由组合实现。

自由组合API与示例完成后，提交`4f370c1e01d68ca72b0eb016b65700e571469cb1`以`v0.0.0-20261109125141-4f370c1e01d6`复验，ZIP SHA-256为`614923e93cd5f662c04d95f119ad63437a43e476ca6e01bd208a6f1d3b33a40f`。标准八步通过后，另建外部模块`example.invalid/chart-composition-consumer`，直接从该ZIP复制examples/chart-composition/main.go，使用另一套全新模块/构建缓存引用同一SDK版本。tidy、实际模块图、build、明暗渲染及环境检查六步均通过；GOWORK关闭、无replace，SDK确从新模块缓存解析。额外源码SHA-256为`d1f7ffd55c70bede08fa60203caa03341edc300dcd25269f22bd715591b55946`，两张PNG与先前隔离示例逐字节一致，确实使用新ChartContainer/config/Tooltip/Legend内容API。

完整标准及Chart证据在`build/consumer-verification/run-772084584/distribution-phase-receipt.json`，Root核验14条命令状态、模块图、ZIP/源码/PNG哈希，并实际查看恢复消费者及外部Chart深色图。首个标准运行的只读缓存曾需人工清理，已记录于该收据；随后缓存清理修复在`run-3088365774`用同一SDK制品完成标准八步，退出后缓存自动消失。额外Chart缓存也已删除。此次仍为本地制品/无窗口渲染验收，不包含后续在途动画，也未替代公共发布或平台GUI验收。

动画SDK、Line历史补修及静态导出修复完成后，最终提交`edbbf871116923d2a31348d50813aaa655af1e3b`以`v0.0.0-20261109135517-edbbf8711169`验证，模块ZIP SHA-256为`1626954f38f42faedeee69f0f856b204b97253145cc905321ae63237a0e2b5c4`。同一制品标准八步，以及另一个真正外部模块`example.invalid/chart-animation-consumer`的七条命令和11项公开API检查均通过。两轮模块/构建缓存均从空开始、GOWORK关闭且无replace，SDK从新缓存解析；两套临时缓存均已自动删除。外部工程实际使用Animation的Duration、Begin、Ease和Disabled，验证Bar/Line的100ms延迟、400ms linear半程像素、最新AX原值、减少动态效果及Line缺失/清空后恢复，另导出真实时钟明暗对照图。

最终证据位于`build/consumer-verification/run-3352262293/animation-distribution-receipt.json`，包含两份完整收据、15条命令、模块图、环境、SDK/消费者源码及PNG哈希。五张图由Owner逐张实际查看，Root核验ZIP内SDK/CLI源码与workspace逐字一致，并查看最终Gallery深色和外部动画深色图。旧提交`2c544f6`虽通过标准命令，但Gallery静态图停在动画入口；其诊断证据保留于`run-1965657269`，不冒充视觉通过。最终同ref已重新执行所有步骤，Gallery明暗六柱完整，不复用旧图或只靠文件大小判完成。此步骤仍是本地制品验收，不是公共发布或三平台实窗验收。

菜单动画、Gallery子菜单与Select箭头阶段提交`1d9601ef61be21cefe9585689b62d852fca84749`以`v0.0.0-20261109144504-1d9601ef61be`复验，ZIP SHA-256为`af88a0645342beee03f9b4803d02d681b18d2e95ac7591d8f027c463de638e47`。标准八步及第二个外部模块`example.invalid/menu-consumer`的tidy/模块图/test/vet/env五命令均通过；公开检查共五项，包括实现GeometrySurface/DismissInterceptor、实际左侧几何的进入像素、100ms完成、保留退出/AX排除/最终一次关闭回调，以及三路Select关闭触发器的10×6着墨与精确居中。

两轮缓存均从空开始并已删除，GOWORK关闭、依赖图无replace、SDK确来自同一ZIP。Root核对ZIP内十个产品文件与该提交原文、完整收据/哈希，并查看恢复消费者及Gallery明暗图。证据`build/consumer-verification/run-1641041268/menu-distribution-receipt.json`。首次自定义探针把OnDismiss误断言为退场开始时调用；按既有完成退场契约纠正测试后，最终五命令在另一套全新缓存完整重跑，产品未因此修改。并行Combobox候选未混入制品；公共发布、OS放置/实窗及完整平台矩阵仍未完成。

Material Symbols与Combobox最终代码提交`344311e962ce5717946a7fe89986d7ba0ff25125`以
`v0.0.0-20261109153319-344311e962ce`复验，ZIP SHA-256为
`c51916a6b0ec19943dccef507d69d0506d2dde965f4cf949762642b88124897a`。
标准八步，以及第二个真正外部模块的15命令、4项Combobox检查和13项Material公开API断言均通过。
后者验证合法空值、标签/query、无active Enter及多选IME/disabled；四个真实应用验证原始SVG、空导入、
按需Home与全量名称入口。全部应用像素和PNG相同，按需/空导入与baseline均4271650字节，
全量15637314字节；完整资源ZIP仅出现在显式全量应用中。

两轮模块/构建缓存均初始为空、GOWORK关闭、完整依赖图无replace；527份SDK ZIP文件与第二轮模块缓存
逐字节匹配，结束后独占缓存均已删除。Root核对同ref/版本/ZIP、15条命令及日志哈希、外部Go源码、
四份实际二进制/PNG/全ZIP包含关系。新标准四图与本轮此前实际查看的相应图片逐字节相同；Owner和Root
查看外部Home透明PNG，另三图与它字节相同。该PNG是raw SVG.Image默认黑色透明底，不代表全目录或
ui.Icon颜色/布局验收。

完整证据为`build/consumer-verification/run-1850267044/material-combobox-distribution-receipt.json`，
第二模块的源码、环境、图像、二进制、完整依赖图与复制再运行脚本在同目录的`external-icons-combobox`。
SDK来自本地标准模块代理；此验证未执行公开发布或替代原生平台/AT验收。


Carousel多项组合与Combobox源动画阶段完成后，实际提交
`4d39f7a6f2fab11152be115fe51d435a342da7fc`以
`v0.0.0-20261109161542-4d39f7a6f2fa`通过标准八步，ZIP SHA-256为
`c9d38a7f8252631b1f52a9877472a436fd776b57df2da0a2c6f8f6a33c10a454`。
另建真正外部模块`example.invalid/carousel-consumer`，另一套全新缓存从同一ZIP执行
八步：tidy、完整模块图、公开native测试、vet、build、明暗渲染及环境输出。
四个叶检查（含父项共五条通过结果）覆盖水平LTR/RTL和垂直Carousel、前置controls/snapshot、
五slides与四snaps、真实选择与禁用边界、独立slice，以及Combobox实际CSS-ease进入和100ms保留退出/AX排除。

两轮GOWORK均关闭、无replace、SDK来自新模块缓存；第二轮全部574份ZIP文件与实际缓存逐字节匹配，
结束后两套独占缓存均已确认删除。Root核对16条命令完成状态、完整收据、ZIP/源码/日志/二进制及PNG哈希。
标准四图与此前已实际查看的`run-1850267044`对应图逐字节一致；新增外部Carousel明暗两图实际查看。
静态导图关闭动画，独立时钟检查保留真实动画；两者的证据范围分开记录。

完整证据为`build/consumer-verification/run-1157201957/carousel-combobox-distribution-receipt.json`，
第二模块源码、日志和可重现脚本见同目录`external-carousel/README.audit.md`。
此次不包含在途Combobox Base交互修正，也不把兼容EaseOut计作Embla物理、完整controller/Autoplay，
更不代表公共发布或全平台GUI/AT验收。

Carousel控制器与Combobox组合API提交`1d50ec226dd1c4246d1e4e73319b1bff614f7dff`
以`v0.0.0-20261109172000-1d50ec226dd1`完成标准八步。ZIP SHA-256为
`6f04af0ab5af92b7c0e3de87ea34c2f8fd38be4ccb0c991475484e6b99a6833e`。
第二个真正外部模块使用另一套空缓存，从同一ZIP完成八步及一个公开集成流程：
对象型Combobox选值、实际Editor.OnSubmit/FormValues、分组Carousel控制器事件，
以及部分ReInit与下一条导航的FIFO处理。两个依赖图均无replace，GOWORK关闭；
605份SDK文件同时匹配已提交原文、ZIP和实际外部模块缓存，两套独占缓存已删除。

证据见`build/consumer-verification/run-1326536727/controller-compound-distribution-receipt.json`，
外部Go源码与复制再运行脚本见其`external-native-controls/README.audit.md`。
标准四图与此前实际查看的`run-1157201957`对应图逐字节相同；Root查看新的外部明暗两图，
其中实际显示分组跳转后的Project03/04。静态图及本次集成流程使用减少动态效果，
不充当新的源动画验收；本轮没有发布SDK，也未包含在途物理运动/菜单预设/Chart改动或替代平台GUI/AT验收。

2026-11-10，当前SDK提交`9674a812da1b206a2628459b4a39fd6a9e690755`以
`v0.0.0-20261110042106-9674a812da1b`完成标准八步及第二外部模块六步。
ZIP SHA-256为`668df036f11ad950fa497e4806bd6212a0c89e1f92e2654ef7c2df9de586a3eb`。
外部模块的一个集中公开原生流程实际消费Field独立顺序／丰富label、Radio键盘、
独立Combobox当前child编辑／typed选择、Menubar逐菜单宽度与child先行切换、显式Inter和Material SVG。
两轮空模块／构建缓存、GOWORK关闭、依赖图无replace；1297份Git／ZIP／实际模块缓存文件逐字节一致，缓存已删除。

最终收据为`build/consumer-verification/run-1920561925/current-module-distribution-receipt.json`，
SHA-256为`35eea14c8be20ce07a3d260dc6772c4d525eb947aa826cb2662042d7fd711332`。
Root核验14命令日志、全部Git／ZIP原文、消费者与图片哈希及实际依赖图／缓存清理；
独审查看8PNG，Root实际查看恢复消费者、Gallery深色、外部表单浅色、可编辑child和Menubar深色5图。
首次受限网络失败与两处消费者AX locator诊断独立保留，修正后正常require使用全新缓存完成，不计失败为通过。
此记录仅覆盖9674a81，不包含后续NumberInput空值API或Input／Textarea候选，也不替代公共发布、OS窗口／AT／IME或三平台运行时验收。

## 当前制品验证

### 第六阶段候选制品

2026-11-28 验证了 `61e7fa8`，版本为 `v0.0.0-20261128113328-61e7fa8b25fd`。独立应用从空模块和构建缓存开始，以普通 `require` 加载模块 ZIP，关闭 `GOWORK`，依赖图无 `replace`。标准八步通过，第二次启动渲染恢复了保存的主题。

在仓库之外用 `go install` 安装同一模块版本的 Gallery。二进制元数据确认模块版本和 MyGo v0.10.0，macOS arm64 实窗从 1280 × 827 DIP 缩到 500 × 720 DIP 后仍有画面，并自动退出。此轮使用本地模块代理。

模块 ZIP 的 SHA-256 为 `217956bad82d1ba0424683875f53a2d65408a4585e8826a0f0b6513eef3c38b0`。收据、截图和实窗日志保留在 `build/consumer-verification/run-3231232515`。

按从候选提交导出的 56 个 Go 包核对本地回归，31 个包通过测试，25 个包没有测试。另在干净源码目录执行了 `go vet ./...`，结果通过。工作区回归还扫到了旧图集的两个临时测试目录，造成命令退出码为 1。已隔离该本地证据目录，`go list ./...` 与干净源码的包清单一致。

### 第五阶段收尾制品

2026-11-28 验证了提交 `995b059c2a0c6fd3fc128a7f639484a8d16900a5`，伪版本为 `v0.0.0-20261128111923-995b059c2a0c`。模块 ZIP 的 1737 个文件与 Git 归档逐字节一致，SHA-256 为 `418ba5190378edd02ec4dce9a39208fda458e825fe8506ce7db081ad5dfa1d6f`。

独立应用从空模块和构建缓存开始，关闭 `GOWORK`，依赖图无 `replace`。标准八步通过。新进程恢复主题后的主区域像素相同，已查看恢复后的消费者和 Gallery 的浅色、深色截图。

同一个 ZIP 构建的独立应用在 macOS arm64 实窗中通过项目名编辑、取消和重新选择独立 Select、保存外观及重启恢复。macOS Gallery 的窗口由系统窗口列表确认可见。

独立应用与 Gallery 的 Linux amd64 和 Windows amd64 交叉构建均通过。六份二进制的构建元数据都指向同一个模块版本。第二轮验证从空模块缓存开始，复用本地编译缓存。两轮的临时模块缓存以及第一轮的临时编译缓存均已清理。Windows／Linux 实窗、读屏、输入法和完整视觉对照仍待验收。

证据保留在 `build/consumer-verification/run-2545679452`。标准收据 `receipt.json` 的 SHA-256 为 `8f30308305c0129b18652e5dcc737eda03dabbf0eab13a7e64a6ce4957e02172`，实窗和平台构建日志在同目录的 `platform` 下。

### 三平台候选打包

从 `3b84ca0` 的 Git 归档构建 macOS arm64 Gallery ZIP、Linux amd64 二进制和 Windows amd64 二进制。在不同目录解出同一份源码并使用同一 Go 工具链和 `-trimpath` 重建，三份可执行文件均逐字节一致。

macOS ZIP 解包后的 64 个文件与打包前一致，包含 62 份第三方声明。解包后的应用通过实窗启动和缩窗，内容区从 1280 × 827 DIP 缩至 500 × 720 DIP。Linux 和 Windows 此轮完成了候选文件构建与校验。构建脚本、SHA-256 和实窗日志保存在 `build/consumer-verification/package-3b84ca0.M16xou`。

较早提交 `242b8ce` 的全库测试、`go vet`、生成文件检查、Gallery 截图和三平台实窗任务均通过远端 CI。 [CI 运行记录](https://github.com/Pylogmon/shadcn-ui-mygo/actions/runs/46142265190)

### Gallery 实窗启动与缩窗

在有图形桌面的 macOS、Linux 或 Windows 上执行：

```sh
go run ./cmd/gallery -verify-window -lang en
```

命令打开 Gallery，确认原生窗口可见、取到尺寸吻合的非空画面，再重复检查 500 DIP 窄窗口并自动退出。启动和缩窗均通过时退出码为 0。验证模式使用临时设计状态。

GitHub Actions 的 `native-window` 使用与候选打包一致的编译参数。macOS 用 `make app` 生成应用包，Linux 和 Windows 生成各自的候选可执行文件。任务先记录该文件的构建信息和 SHA-256，再运行同一个文件的 `-verify-window` 检查。Linux 使用 Ubuntu 24.04 的 GTK 环境和 Xvfb 虚拟显示器。比较本地和 CI 校验值时需要使用相同的源码、Go 版本和目标架构。

本地用 CI 同版本的 Go 1.27.3 从 `3959377` 构建了三份比对文件，并验证 macOS 应用启动与缩窗。构建信息和 SHA-256 保存在 `build/consumer-verification/ci-candidate-go1.27.3`。

2026-11-28，候选提交 `61e7fa8` 在 macOS arm64、Windows amd64 和 Ubuntu amd64 的 CI 窗口任务均通过，三者均缩至 500 DIP 宽。Ubuntu 通过 Xvfb 验证 GTK 后端。后续仍需验证读屏、输入法、触屏与多显示器。 [三平台运行记录](https://github.com/Pylogmon/shadcn-ui-mygo/actions/runs/46140655019)

### Gallery 实窗弹窗键盘

在图形桌面运行以下命令，可复验个人资料弹窗的键盘流程。

```sh
go test -tags gallery_native_e2e -run '^TestNativeGalleryDialog$' -count=1 -v ./cmd/gallery
```

检查会打开独立的 Gallery 测试进程。通过 MyGo 发送 Enter、Tab、Shift+Tab、全选和文字提交，检查两个输入框的焦点和实际内容。Escape 关闭弹窗并把焦点还给打开按钮，再次打开时保留草稿。macOS、Windows 和 Linux 的实窗任务均通过。平台读屏器和真实输入法候选窗继续单独验收。 [三平台运行记录](https://github.com/Pylogmon/shadcn-ui-mygo/actions/runs/46142265190)

### Gallery 独立浮层键盘

```sh
go test -tags gallery_native_e2e -run '^TestNativeGalleryPopover$' -count=1 -v ./cmd/gallery
```

检查从主窗口按 Enter 打开独立的 Popover 窗口，编辑其中的输入框，再按 Escape。检查会确认浮层窗口关闭、焦点回到主窗口的打开按钮，以及重新打开后仍能读取编辑过的文字。本地 macOS 实窗通过，Windows 和 Linux 的同项结果待 CI 验证。

### Gallery 实窗主题保存

```sh
go test -tags gallery_native_e2e -run '^TestNativeGalleryPreferences$' -count=1 -v ./cmd/gallery
```

检查使用临时配置目录启动 Gallery，读取浅色设置，操作界面里的主题按钮切到深色，并核对写入的设计文件。随后启动一个新进程，确认界面从该文件恢复深色。macOS、Windows 和 Linux 的实窗任务均通过。 [三平台运行记录](https://github.com/Pylogmon/shadcn-ui-mygo/actions/runs/46142265190)

### Gallery 实窗外观变化

```sh
go test -tags gallery_native_e2e -run '^TestNativeGallerySystemAppearance$' -count=1 -v ./cmd/gallery
```

测试通过临时应用菜单改变 MyGo 进程内的有效外观。Gallery 从保存的「跟随系统」启动，预览背景随浅色、深色、浅色依次变化，保存的设置保持为「跟随系统」。切换为显式深色后，应用外观再变为浅色，预览仍保持深色。macOS 实窗已通过，Windows 和 Linux 待 CI 验证。系统设置触发的原生通知仍待验收。

### Gallery 系统剪贴板

实窗 CI 会启动两个各自使用临时配置的 Gallery 进程。第一个进程复制预设，第二个进程通过「粘贴剪贴板」读取并应用。检查同时比较粘贴内容和实际保存的设计文件。该用例在专用 CI 桌面启用，Linux 使用 Xvfb。

本地定向检查已验证剪贴板拒绝写入时显示「无法复制预设」，原有内容保留，重试成功才显示「预设已复制」。从空或只有空白字符的剪贴板粘贴时，保留已编辑的草稿及原验证提示。有文字时先填入编辑框，待用户点击「应用预设」再生效。三平台实窗测试均停在复制提示检查，跨进程粘贴仍待验证。 [CI 运行记录](https://github.com/Pylogmon/shadcn-ui-mygo/actions/runs/46143758423)

### macOS 键盘与文本输入

同一模块制品在 macOS arm64 实窗通过了 AppKit 键盘和无障碍检查。窗内、独立 Flyout 和平台样式三个只读 Combobox 都能用 Tab 聚焦，系统无障碍接口报告 `AXComboBox`、当前选项 `Go` 和不可写的 `AXValue`。按下方向键、Enter 和空格后，焦点和选值都保持，弹层继续关闭。Tab 和 Shift+Tab 都跳过禁用触发器。

通过实窗的 Cocoa `NSTextInputClient` 向 Textarea 发送带表情符号的组字文本，标记范围以 UTF-16 的 3 个单元报告。清空标记没有改变草稿。确认另一段候选文本时，只产生一次变更，AppKit 报告最终文字。VoiceOver 语音播报与真实输入法候选窗仍待验收。

探针源码、二进制元数据和运行日志保留在 `build/consumer-verification/run-2545679452/appkit`。元数据确认使用 `995b059` 的模块制品和 MyGo v0.10.0。

候选模块 `61e7fa8` 的独立应用还通过了弹窗表单的 AppKit 检查。Enter 打开弹窗后，AppKit 报告 `AXDialog` 子角色、弹窗名称和获得焦点的 `AXTextField`。错误状态下，字段同时公开提示文字、`AXInvalid` 和一条 `AXErrorMessageElements` 关联。通过 Cocoa 提交有效文字后，应用只收到一次更改，AppKit 同步更新值并清除错误状态及错误关联，保留原有帮助文字。Tab 到达保存按钮，Escape 移除弹窗并归还焦点。证据保留在 `build/consumer-verification/run-3231232515/appkit-dialog`。

### 八套样式明暗对照

同一模块制品和 WebKit 分别渲染五类控件。每套样式在浅色、深色各比较 14 个样例，涵盖 Button 的三种尺寸和禁用状态、Input 的正常／禁用／错误状态、Checkbox 的两种选中状态、Switch 的两种尺寸以及 Badge 的实心和描边变体。

WebKit 使用固定版 shadcn 的八份样式和 `globals.css` 中的主题映射。九份文件的 SHA-256 与源清单相符。Tailwind 4.3.0 的发布包完整性值与固定 lockfile 相符。浏览器和原生样例使用同一份 Neutral 色值和 10 DIP 圆角基准，以便观察组件样式。

224 个样例的高度差均小于 0.01 DIP。Checkbox、Switch 与统一设为 140 DIP 的 Input 共 128 个宽度读数一致。按内容定宽的 Button 和 Badge 最大相差 0.14 DIP。逐张查看八幅对照图，所抽查的圆角、禁用、错误描边和选中样式与参考图一致，保留字形抗锯齿与阴影的细微差别。其余组件、焦点与动画状态、字体及缩放留待完整视觉验收。

PNG、测量值 `measurements.json`、参考 CSS 和生成脚本保存在 `build/consumer-verification/run-2545679452/visual`。`compare-*.png` 左侧是 WebKit，右侧是 MyGo，上排浅色，下排深色。

#### 多行输入、切换按钮、单选和选择框

以源码提交 `e371bc3` 和固定上游样式为基线，八套样式的明暗模式各比较 15 个样本，共 240 个。样本包含 Textarea 的正常、禁用和错误状态，Toggle 的选中、描边和尺寸，Radio 的未选、选中、禁用和错误状态，以及 Select 关闭时的尺寸、禁用和错误状态。九份 CSS 与固定上游归档逐份核对。

宽度差最大约 0.064 DIP。234 个样本的高度一致，Sera 的 6 个 Textarea 样本原生高度为 73 DIP，WebKit 为 74 DIP。逐张查看了八张明暗对照图。浏览器样本在部分样式中展示系统自带的 Textarea 调整手柄。对照图、测量值和生成脚本保存在 `build/consumer-verification/form-visual`。

### Gallery 组件明暗图集

以 `995b059` 为基线，使用 MyGo Tester 在 1280 × 900 DIP 的 Gallery 中，通过命令面板逐项搜索固定清单的 66 个组件。浅色与深色均验证了页面、跳转位置和可见控件，共导出 132 张预览区域截图。统一使用 Vega、Neutral 和减少动态效果。

首轮发现 Accordion 搜索选中了共用面板中的 Collapsible 示例。修复后两个名称打开各自的示例，并分别恢复上次选中的配置。窄屏 RTL 下的中英文搜索、切换配置和原生草稿保留检查通过。加入修复后，重新生成了整套图集并核对输出与源码校验值。

图集入口为 `build/consumer-verification/run-2545679452/catalogue/index.html`，同目录保留原图、控件位置、初次运行记录和截图脚本。图集覆盖组件搜索的代表性状态，上游逐状态对照和平台视觉验收继续进行。

### 窄窗口与放大文字

用 MyGo Tester 验证 `4ca548d` 的 Gallery。在 500 × 900 DIP 的窗口内将文字放大到 125%，分别运行浅色 LTR 与深色 RTL、高对比度两组。两组均逐项搜索 66 个组件，检查示例入口完整落在预览视口内，并输出 132 张截图。

两组还实际编辑了受保护的输入框，在焦点内从 125% 切到 150% 后替换选中文字，确认焦点、原生选区和跨页草稿保留。Select 可用键盘选中 Apple 并提交一次，Accordion 的原生触发器可关闭当前项。

图集、控件位置和操作日志在 `build/consumer-verification/run-2545679452/scaled-gallery`。图集入口为 `index.html`。真实平台的动态缩放与系统高对比度切换仍待验收。

### 之前的实窗验证

2026-11-28 验证提交 `09d04e00ec28036f72dba5e871e3c6e4907df71d`，伪版本为 `v0.0.0-20261128061250-09d04e00ec28`。模块 ZIP 的 SHA-256 为 `3b85274be48ca7195c5df0f3d13485b11a3075907c1ee40ee7e26cce17165f17`，其中 1566 个文件与该提交的 Git 归档逐字节一致。两个外部模块都使用独立空缓存，关闭 `GOWORK`，依赖图无 `replace`。标准八步通过。新进程恢复主题后的主区域像素一致，已查看消费者两张图和 Gallery 明暗两张图。

第二个外部模块 `example.invalid/native-kit-release-check` 在 macOS arm64 实窗通过编辑项目名、打开独立 Select 后取消并重新选择、切换并保存主题、新进程恢复主题。轮播、可调整面板和弹出层从同一 ZIP 构建，在 macOS 实窗分别通过 27、32 和 9 条流程。两个外部模块的临时缓存已清理。

外部应用和 Gallery 的 Linux amd64、Windows amd64 构建均通过。另从同一 ZIP 构建 macOS arm64 Gallery，构建复用了本地编译缓存，经系统窗口列表确认窗口实际显示。安装使用本地模块代理。Linux 和 Windows 实窗、读屏与输入法矩阵仍待验收。

收据、命令日志、外部源码和渲染图保留在 `build/consumer-verification/run-3419951209`，汇总收据 `release-verification.json` 的 SHA-256 为 `f6ac739001eb61c444c7b59b8ece4daad387cc6d58974a017c4e919c328d9f5e`。
