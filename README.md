# znote — 基于 Viva UI 的 Heynote Editor POC

`znote` 是一个使用 **Go + [Viva UI](https://github.com/vivaui/viva)** 原生渲染构建的 [Heynote](https://github.com/heyman/heynote) 风格多语言块草稿本技术验证项目（POC），用于实证评估 Viva 是否适合作为生产级 Heynote 重写的桌面 UI 与编辑底座。

- 纯 Go 原生桌面应用（macOS Cocoa + Metal，无 Electron / 无 WebView / 无 JS 前端框架）
- 单文档模型 + 单编辑表面（通过 `∞∞∞<lang>` 分隔多语言块）
- 核心逻辑（`editorcore` / `blockengine` / `langservice` / `mathblock` / `persistence` / `samples`）**零 Viva 依赖**

## 运行截图预览

| 暗色主题多语言工作区（隐藏分隔符与块类型） | 亮色主题多语言工作区（活动块高亮对比） |
| --- | --- |
| ![暗色主题](docs/screenshots/01-dark-workspace.png) | ![亮色主题](docs/screenshots/02-light-workspace.png) |

| 查找与替换（默认当前块 / 可切跨块） | 大文本连续编辑与跨块选区（已关闭折叠） |
| --- | --- |
| ![查找替换](docs/screenshots/03-find-replace.png) | ![大文本连续编辑](docs/screenshots/04-continuous-blocks.png) |

| 中文 IME / Emoji / 代理对（已修复覆盖层与定位） | 性能诊断面板与实时基准数据 |
| --- | --- |
| ![IME 与 Unicode](docs/screenshots/05-cjk-unicode-ime.png) | ![性能诊断](docs/screenshots/06-diagnostics-panel.png) |

| Math Block 实时右侧计算结果 |
| --- |
| ![Math Block](docs/screenshots/07-math-and-multiline.png) |

## 环境要求

- Go `1.26+`（实测环境：Go `1.27.5`，`darwin/arm64`，Apple M4 / 16 GB）
- macOS 原生构建需要 `CGO_ENABLED=1`（默认开启）
- 生成离屏 Metal 截图需附加 `-tags vivahead` 构建标签

## 快速开始

```bash
# 1. 构建并运行主编辑器 POC
go build -o bin/znote ./cmd/znote
./bin/znote

# 可选参数
./bin/znote --sample workspace --theme dark --data-dir ~/.znote
./bin/znote --sample cjk-ime --theme light
./bin/znote --sample large-1mb

# 2. 运行 10KB / 100KB / 1MB / 10MB 真实性能基准
./bin/znote --bench

# 3. 运行 Phase 1 最小原生 API 验证探针
go build -o bin/phase1-probe ./cmd/phase1-probe
./bin/phase1-probe

# 4. 运行全部自动化测试
go test -v ./...

# 5. 重新生成 7 张 Metal 离屏渲染截图
go build -tags vivahead -o bin/screenshot-gen ./cmd/screenshot-gen
./bin/screenshot-gen
```

> 说明：如遇部分受限环境无法写入系统 Go 缓存目录，可在命令前加 `GOCACHE=/tmp/go-build`。

## 核心特性说明

- **块视觉隔离与无类型画布**：编辑区隐藏原始 `∞∞∞<lang>` 分隔符行与块类型文字，改以横贯分隔线区隔；非激活块自动降对比度遮罩，左侧块导航栏仅显示序号与内容摘要（当前块类型仅在顶部工具栏下拉与底部状态栏展示）。
- **大文本连续体验与关闭折叠**：总体原则为「虽然分了块，仍视为一个大文本」。已彻底关闭块折叠与代码折叠功能（编辑器 gutter 与左侧导航栏均无折叠图标），并通过接入 Viva 原生 `window.TextInput{State, OnEvent}` 让 `Left`/`Right`/`Up`/`Down`/`Backspace`/`Delete` 在块间顺滑跨越隐藏分隔符。
- **块级操作隔离与空块二次删除**：格式化、行移动/删除/注释/缩进与首次全选均仅影响当前激活块（`Cmd+A` 第一次选中当前块，再按一次升级为全文选中；支持 `Cmd+Shift+F` 或 `Opt+Shift+F` 格式化）；非首块正文清空后再按 `Backspace` 会自动删除当前块并将光标移回上一个块的末尾。
- **跨块复制与粘贴**：跨块选区复制时自动补齐起始块的 `∞∞∞<lang>` 语言头，粘贴回本程序时仍保留原有的多块结构（支持单步撤销）。
- **双模式查找与替换**：支持「当前块」（默认）和「跨块」两种范围，自动跳过隐藏的分隔符行；全部替换支持单步撤销。
- **多光标 / 多行编辑**：支持 `Cmd+D`、`Cmd+Shift+L`、`Alt+Shift+I`、`Alt+Click`、`Cmd+Alt+↑/↓` / `Ctrl+Shift+↑/↓`、`Alt+Shift+拖动` 列选区，以及多光标 `Enter`/`Tab`/方向键/行首行尾与等行粘贴分发。
- **Math Block 实时计算块**：支持 `math` 语言块（独立纯 Go 包 `internal/mathblock`），紧跟每行文本末尾渲染翠绿圆角结果按钮，点击即可快速复制结果；支持中文变量、`prev`/`ans`、百分比（`20% of 150` / `150 - 15%`）、空行分段的 `sum`/`avg`、常用数学函数、长度/重量/数据/时间/温度单位换算及变量单位延续（如 `time * 2`）。

## 常用快捷键（macOS）

| 快捷键 | 功能 |
| --- | --- |
| `Cmd+A` | 首次全选当前激活块，再按一次全选全文 |
| `Cmd+Enter` | 在当前块后新建块 |
| `Cmd+Shift+Backspace` | 删除当前块（空块再按 `Backspace` 亦可删除并返回上一块） |
| `Ctrl+Alt+↑ / ↓` | 跳转到上一块 / 下一块（保留光标记忆） |
| `Cmd+D` | 选中当前词 / 添加下一处匹配光标（尊重查找作用域） |
| `Cmd+Shift+L` | 选中全部匹配并添加多光标 |
| `Alt+Shift+I` | 将当前选区拆分为每行一个光标 |
| `Cmd+Alt+↑ / ↓` 或 `Ctrl+Shift+↑ / ↓` | 在上一行 / 下一行添加副光标 |
| `Alt+Click` | 在点击位置添加副光标 |
| `Alt+Shift+拖动` | 列选区（矩形多光标选择） |
| `Esc` | 退出多光标 / 关闭查找栏 |
| `Cmd+F` / `Cmd+Opt+F` | 打开查找 / 查找替换栏（默认「当前块」） |
| `Alt+B` | 切换查找作用域（当前块 / 跨块） |
| `F3` / `Shift+F3` | 下一个 / 上一个匹配 |
| `Cmd+/` | 切换当前行注释 |
| `Cmd+Shift+F` | 格式化当前块 |
| `Cmd+B` | 显示 / 隐藏左侧块导航面板 |
| `Cmd+Shift+B` | 显示 / 隐藏性能诊断面板 |
| `Cmd+S` | 立即保存（默认 800ms 防抖自动保存） |

## 文档索引

- [系统架构文档](docs/architecture.md)
- [Viva UI API 兼容性报告](docs/viva-api-compatibility.md)
- [已知限制与框架缺口报告](docs/known-limitations.md)
- [IME 与 Unicode 验证报告](docs/ime-validation-report.md)
- [性能基准测试报告（Apple M4 实测）](docs/benchmark-report.md)
- [手动验收测试清单](docs/manual-acceptance-checklist.md)
- [最终技术评估结论](docs/final-evaluation.md)
