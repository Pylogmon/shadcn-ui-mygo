<p align="center">
  <img src="docs/static/mark.svg" width="56" height="56" alt="shadcn/ui for MyGo 图标">
</p>
<h1 align="center">shadcn/ui for MyGo</h1>

![shadcn/ui for MyGo 封面，展示由 MyGo 渲染的桌面发布工作台、图表和进度通知](docs/static/banner.png)

用 Go 构建原生桌面界面。将 [shadcn/ui](https://ui.shadcn.com/) 的设计语言带到 [MyGo](https://github.com/egoist/mygo)，提供可组合的组件、明暗主题和独立桌面浮层。

[文档](#文档) · [快速开始](#快速开始) · [Go API](https://pkg.go.dev/github.com/pylogmon/shadcn-ui-mygo) · [反馈问题](https://github.com/Pylogmon/shadcn-ui-mygo/issues)

## 文档

[在线文档](https://pylogmon.github.io/shadcn-ui-mygo/)由 GitHub Actions 在每次推送到 `main` 后构建并发布。

安装 Node.js 22.12 或更新版本后，在仓库根目录运行 `make docs-serve`，打开 [本地文档站](http://127.0.0.1:4173/)。文档界面使用 shadcn/ui。可以搜索组件、复制 Go 示例，在浏览器里试用由 MyGo 通过 WebAssembly 渲染的组件。

`make docs` 将静态网站构建到 `build/docs/`。

## 快速开始

需要 Go 1.27.3 或更新版本。在你的 Go 模块中安装组件库。

```sh
go get github.com/pylogmon/shadcn-ui-mygo@latest
```

将 [最小示例](examples/quickstart/main.go) 保存为 `main.go`，执行 `go mod tidy` 和 `go run .`。在视图中先应用主题，然后组合组件。

```go
theme.Apply(c)
if control.Button(c, "Save changes", control.ButtonProps{}).Clicked() {
    saved = true
}
```

在仓库内运行 `go run ./cmd/gallery`，即可在原生窗口里浏览组件和主题。

## 组件包

| 包 | 用途 |
| --- | --- |
| [control](pkg/control) | 按钮、文本输入、表单、选择和滑块 |
| [display](pkg/display) | 卡片、日历、布局、表格、图表和反馈 |
| [navigation](pkg/navigation) | 标签页、分页、面包屑和侧栏 |
| [overlay](pkg/overlay) · [desktop](pkg/desktop) | 窗口内浮层、独立 Flyout 和系统菜单 |
| [conversation](pkg/conversation) | 消息、附件、滚动历史和问卷 |
| [theme](pkg/theme) · [fonts](pkg/fonts) · [icons](pkg/icons) · [motion](pkg/motion) | 主题、字体、图标和动效 |

## 参与贡献

欢迎通过 [Issues](https://github.com/Pylogmon/shadcn-ui-mygo/issues) 报告问题或提出建议。提交代码前运行 `make test` 和 `make vet`。

项目基于 MyGo，设计源于 shadcn/ui，README 和文档站组织参考 [Lobe MyGo](https://github.com/lobehub/lobe-mygo)。第三方代码和资源的许可见 [第三方声明](THIRD_PARTY_NOTICES.md)。
