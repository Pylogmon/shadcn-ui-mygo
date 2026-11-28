# 固定上游对照基线

阶段 5 从 shadcn/ui 提交 [`8ab27715521cbd4f87ae6886cd989cbb678f6de7`](https://github.com/shadcn-ui/ui/tree/8ab27715521cbd4f87ae6886cd989cbb678f6de7) 进行源码对照。组件采用 `apps/v4/registry/bases/base/ui` 的组合与行为约定，首个原生视觉配置对照 `style-vega.css`。其他 primitive 家族和视觉配置仍保留在最终差异审计范围，不能由当前配置的测试推定通过。

[upstream.json](upstream.json) 保存组件路径、固定提交和已读取的组件/样式文件 SHA-256。引用原文时使用该提交的 GitHub 路径；不要将不断变化的 `main` 或官网内容与这个基线混用。Data Table 与 Typography 是文档中的组合方案，Toast 对照 `sonner.tsx`，因此上游文件数量与组件目录数量不同。

原有 `pkg/theme/sources/manifest.json` 独立固定主题与色阶的原始字节、SHA-256 和 MIT 声明。主题源的固定字节与组件源的固定提交分别记录，生成器继续离线运行。

这些记录提供可复查的对照来源，不证明 Go 组件已与上游一致。行为、状态、视觉与平台验收继续记录在 [parity.md](parity.md) 与各阶段验证记录中。

## 第六阶段目录复核

2026-11-28 使用固定提交的官方源码归档复核组件目录。上游 Base 目录的 66 个实际文档页面与本地清单一致。目录元数据另有一条没有对应页面的 `form`，表单指南位于独立的 Forms 目录。源清单的 484 条文件记录与 Create 的 14 条记录均通过 SHA-256 比对，已记录的 Git blob 和字节数也全部相符。 [固定的上游 Base 目录](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/apps/v4/content/docs/components/base/meta.json)

以 `792d7ef` 的 Go 源码编译了逐项引用 66 个公开入口的调用方，并验证 Gallery 对每项名称均配置一个直达入口。原始归档、核对脚本、逐项报告和编译日志保留在 `build/consumer-verification/source-audit-8ab2771`。完整行为、视觉和平台结果继续按验收清单追踪。 [验收清单](parity.md#cross-cutting-acceptance-gates)

## 分组件来源

Marker另核对同一固定提交的primitive（Git blob `4fcf772c96f7649cea01ad6f7a688a521a817a42`）、registry组合示例（`d9eb82ae1ee3b405040716140b88991cea2c4a03`）、base文档，以及demo、variants、border、separator、icon、status、shimmer、link-button八个独立示例，共11份原始文件。Git blob与SHA-256记录在[upstream.json](upstream.json)；样式对照Vega的Marker段，不将独立示例中的base-rhea导入路径误作本阶段视觉基线。静态/显式状态语义与原生链接组合差异见[Marker指南](marker.md)。

MessageScroller行为另外核对同一提交的`packages/react/src/message-scroller`完整15份primitive、几何、命令、控制器、类型、测试与说明，原文及MIT许可归档于`pkg/conversation/testdata/message-scroller`。连同registry包装/组合示例、base/react文档和12个独立示例，共31份固定Git blob与SHA-256记录在[upstream.json](upstream.json)。Jump箭头为上述固定Lucide提交的ArrowDown，单独SVG/manifest在`pkg/conversation/assets`。滚动条统一使用`ui.Scroll`的MyGo标准实现，源渐隐采用同提交共享CSS；原生嵌套滚动、ARIA和虚拟化边界见[Message Scroller](message-scroller.md)。

Questionnaire另核对同一提交的`packages/react/src/questionnaire`完整14份primitive、collection、hooks、类型、测试与说明；原文和MIT许可归档于`pkg/conversation/testdata/questionnaire`。连同registry包装/组合示例、base/react文档和14个独立示例，共32份Git blob与SHA-256记录在[upstream.json](upstream.json)。Go公开API、成功控件数据、草稿/受控输入及浏览器校验差异见[Questionnaire](questionnaire.md)；未把仅包装组件的registry文件当作完整行为源。

Chart另核对同一提交的base `chart.tsx`、Vega样式及base文档，并读取new-york-v4的horizontal、mixed、negative三个Bar示例，原始四份文档/示例，以及base `chart.tsx`和完整Vega样式共六份参考、MIT许可与blob/SHA-256归档于`pkg/display/testdata/shadcn-chart`。这些示例提供几何与配置参照，Vega继续是本阶段视觉基线；mixed是单系列逐类别颜色，negative是纵向示例且另含LabelList。固定lockfile的Recharts版本为3.8.0；Go实现使用公开MyGo尺度与绘图能力，没有引入或复制Recharts实现。当前已表达的配置及剩余组合见[Chart](chart.md)。

Chart默认Tooltip的shadow-xl另与该shadcn lockfile锁定的官方Tailwind CSS 4.3.0发布包核对：下载tarball的SHA-512与lockfile的integrity一致，theme.css及MIT许可原文、各自SHA-256与发布包校验保存在同一Chart归档。两层阴影参数与较早单独归档的Tailwind main主题相同，本次用锁定发布包提供对应版本证据。Cartesian网格的Border/50来自base `chart.tsx` 的selector，不能仅因Vega段未重复声明而忽略。

Chart数据动画另固定Recharts 3.8.0的官方npm发布包及其gitHead `c04a79039ebc4d5057de163298d2e9917a5e5a66`。发布包SHA-512与上述lockfile及官方metadata一致，SHA-1也一致；六家族和动画引擎共11份TS/TSX逐一核对官方Git tree blob。33份原始源码/发布包辅助/包信息/许可及官方metadata，连同各自SHA-256，归档在`pkg/display/testdata/recharts-animation/`。默认时序及原生映射见[Chart动画](chart-animation.md)，没有引入React/Recharts运行时，也不把来源中的测量故障当作必须保留的交互行为。

Flyout菜单动画沿用upstream.json已声明的`bases/base`目标，归档于`pkg/desktop/testdata/shadcn-menu`。Base MenubarContent组合DropdownMenuContent，因此继承closed动画；Radix直接MenubarContent的独立规则不能替代该组合。Vega100ms、缩放/位移、data-open/closed工具与Base UI 1.6.0的定位/退出完成逻辑为主要证据，Radix Menu2.1.16/Presence1.1.5为对比。42份原文/metadata/许可均有SHA-256，9份shadcn文件匹配固定Git tree blob，5份官方npm包完整SHA-512匹配lockfile，所选发布成员逐字比较；[菜单动画](menu-motion.md)说明原生适配与可观测几何边界。

Combobox对照同一固定Base/Vega入口，归档于`pkg/control/testdata/shadcn-combobox`：registry、文档、完整collection及12份独立示例和许可共16份Git原文，Base UI1.6.0的27份发布成员/metadata及完整性证据另存。已有Vega/shared Tailwind归档通过固定Git blob核对后复用。原文中的选值/query、默认高亮、toggle、chips和内部搜索是行为目标；[Combobox指南](combobox.md)明确尚未完成的源动画及原生窗口边界。

共享文字扫光与滚动渐隐对照同一提交的 `packages/shadcn/src/tailwind.css`，Git blob为 `067bfc56fc086420835582f469e2c78d3942c69a`；Shimmer文档blob为 `6b12d933a3b8b421e49b7566857e19afa4fa99c6`。原始CSS/文档、MIT许可与SHA-256归档在 `internal/shimmer/testdata/shadcn`。普通文字仍由MyGo原生排版，公开ColorEffect处理字形覆盖内的扫光；sRGB检查不能推导为全部广色域平台已对齐。

Command 的评分行为另外固定到 shadcn 该提交在 `pnpm-lock.yaml` 锁定的 cmdk 1.1.1：提交 [`fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2`](https://github.com/dip/cmdk/tree/fb4ea04e9ec211777fbb39c6104e3c5f2ee107d2)，原仓库 `pacocoursey/cmdk` 现重定向到 `dip/cmdk`。原始 `command-score.ts`、MIT许可证、来源SHA-256和可离线生成的数值对照在 `pkg/overlay/testdata/cmdk`。Go移植的版权声明见 [第三方声明](../THIRD_PARTY_NOTICES.md)。

Input OTP 的底层行为固定到 input-otp 1.4.2 的发布 gitHead：[`81ccdb48c010d800b24942aa231909f0c971b1ca`](https://github.com/guilhermerodz/input-otp/tree/81ccdb48c010d800b24942aa231909f0c971b1ca)。原始 input.tsx、MIT许可证、SHA-256、发布版本证据和默认字符/完成/粘贴选择的精确行号保存在 `pkg/control/testdata/input-otp`。原生 rune 索引、构建预算、候选窗定位与特殊空剪贴板撤销限制见 [Input OTP](input-otp.md)。

Spinner 的 Loader2 图标对照 shadcn apps/v4 锁定的 Lucide 0.474.0，官方 tag 指向提交 [`97bbe1d6b2adc6767831e52f6b12b2886b6498d5`](https://github.com/lucide-icons/lucide/tree/97bbe1d6b2adc6767831e52f6b12b2886b6498d5)。SVG、ISC许可（包含Feather MIT说明）、来源证据和SHA-256在 `internal/indicator`；原始tag与不可变提交字节相同。Loading样式另外核对本次固定的 spinner.tsx、skeleton.tsx、style-vega.css，以及 globals.css 的比例圆角定义。

Toast 的底层参考固定到 shadcn 同一 `pnpm-lock.yaml` 中的 Sonner 2.0.7：官方 `v2.0.7` tag 指向提交 [`3ba7aa17ab7e8101b9cf4893936f873b0d4769b3`](https://github.com/emilkowalski/sonner/tree/3ba7aa17ab7e8101b9cf4893936f873b0d4769b3)。原始 index/styles/assets/types/state、MIT许可及SHA-256归档在 `pkg/overlay/testdata/sonner`，与发布tag字节核对一致。状态图标使用上述同一Lucide提交的CircleCheck、Info、TriangleAlert、OctagonX；关闭图标保留Sonner的12DIP原图形，来源见 `pkg/overlay/assets/manifest.json`。Vega的 `rounded-2xl` 受固定globals.css的比例定义覆盖，按当前radius×1.8处理。

Toast 播报优先级和键盘入口对照 Base UI 1.6.0 固定提交 `b34551d644f2e58ebf8fc1050d949f6654ceca6c` 的通知区。紧急提示用标题与说明组成原生警报，并在通知区取得焦点时暂缓。F6 进入原生通知区，Tab 浏览通知和动作，退出时回到进入前的控件。实现与生命周期差异见 [Toast](toast.md)。 [Base UI 通知区源码](https://github.com/mui/base-ui/blob/b34551d644f2e58ebf8fc1050d949f6654ceca6c/packages/react/src/toast/viewport/ToastViewport.tsx)

Base Toast 另对照同版本的 Provider 和 Store 计时规则。默认 5000 毫秒，零值持久显示，暂停后继续使用剩余时间。未改时长的正文更新保留计时，进行中的异步结果可更新原卡片，已关闭的 Base 卡片会拒绝迟到的更新。MyGo 对视口重新挂载和窗口活跃状态的映射见 [Toast](toast.md)。 [Provider](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/provider/ToastProvider.tsx) · [Store](https://github.com/mui/base-ui/blob/v1.6.0/packages/react/src/toast/store.ts)
