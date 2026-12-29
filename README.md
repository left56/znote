# znote — 基于 Viva UI 的 Heynote Editor POC

`znote` 是一个使用 **Go + [Viva UI](https://github.com/vivaui/viva)** 原生渲染构建的 [Heynote](https://github.com/heyman/heynote) 风格多语言块草稿本技术验证项目（POC），用于实证评估 Viva 是否适合作为生产级 Heynote 重写的桌面 UI 与编辑底座。

- 纯 Go 原生桌面应用（macOS Cocoa + Metal，无 Electron / 无 WebView / 无 JS 前端框架）
- 单文档模型 + 单编辑表面（通过 `∞∞∞<lang>` 分隔多语言块）
- 核心逻辑（`editorcore` / `blockengine` / `langservice` / `persistence` / `samples`）**零 Viva 依赖**

## 运行截图预览

| 暗色主题多语言工作区 | 亮色主题多语言工作区 |
| --- | --- |
| ![暗色主题](docs/screenshots/01-dark-workspace.png) | ![亮色主题](docs/screenshots/02-light-workspace.png) |

| 查找与替换（跨块高亮） | 块折叠（`...` 徽标） |
| --- | --- |
| ![查找替换](docs/screenshots/03-find-replace.png) | ![块折叠](docs/screenshots/04-block-folding.png) |

| 中文 IME / Emoji / 代理对（含实测发现的覆盖层 Bug） | 性能诊断面板与实时基准数据 |
| --- | --- |
| ![IME 与 Unicode](docs/screenshots/05-cjk-unicode-ime.png) | ![性能诊断](docs/screenshots/06-diagnostics-panel.png) |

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

# 5. 重新生成 6 张 Metal 离屏渲染截图
go build -tags vivahead -o bin/screenshot-gen ./cmd/screenshot-gen
./bin/screenshot-gen
```

> 说明：如遇部分受限环境无法写入系统 Go 缓存目录，可在命令前加 `GOCACHE=/tmp/go-build`。

## 常用快捷键（macOS）

| 快捷键 | 功能 |
| --- | --- |
| `Cmd+Enter` | 在当前块后新建块 |
| `Cmd+Shift+Backspace` | 删除当前块 |
| `Ctrl+Alt+↑ / ↓` | 跳转到上一块 / 下一块（保留光标记忆） |
| `Cmd+D` | 选中当前词 / 添加下一处匹配光标 |
| `Cmd+Alt+↑ / ↓` | 在上一行 / 下一行添加副光标 |
| `Alt+Click` | 在点击位置添加副光标 |
| `Esc` | 退出多光标 / 关闭查找栏 |
| `Cmd+F` / `Cmd+Opt+F` | 打开查找 / 查找替换栏 |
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
