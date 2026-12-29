# znote — 基于 Viva UI 的 Heynote 原生桌面复刻

`znote` 是一个使用 **Go + [Viva UI](https://github.com/vivaui/viva)** 原生渲染构建的 [Heynote](https://github.com/heyman/heynote) 风格多语言块草稿本。已从技术验证 POC 演进为具备完整快捷键、命令面板、文件夹与多缓冲区、默认 Markdown 渲染视图、图文混合粘贴以及 Math Block 实时计算的原生桌面应用。

- 纯 Go 原生桌面应用（macOS Cocoa + Metal，无 Electron / 无 WebView / 无 JS 前端框架）
- 单文档多块模型 + **块内独立行号（每块从 1 起算）** + **邻近块交替纯实色区分**（极简边框、无顶部臃肿文字工具栏、标签页切换、关闭块折叠与代码折叠）
- **极简左侧文件树 + 右键菜单 + 底部 `Buffers | Search` 切换**（已移除“快速定位块”列表），**右上角浮动查找/替换卡片**与 **Heynote 翠绿底部图标状态栏**
- **纯文本极速多块编辑 + 一键存图/取图**：移除 Markdown 所见即所得预览与混合切片，回归单一 `MainEditor` 画布保证极致编辑手感；支持 `⌘+V` / 拖放粘贴图片保存至 `assets/`，每行图片引用末尾跟随松绿 **`[ 复制图片 ]` `[ 预览 ]`** 胶囊（一键写入原生 PNG 剪贴板，切去任意对话框直接 `⌘+V`），并提供**默认收起**的底部缩略图「图片托盘」（`⌘+⇧+I` 或状态栏图标展开）
- 核心六包（`editorcore` / `blockengine` / `langservice` / `mathblock` / `persistence` / `samples`）**零 Viva 依赖**

## 运行截图预览

| 暗色主题纯文本工作区（默认收起图片托盘 + 独立行号） | 亮色主题纯文本工作区（晨雾松绿 + 独立行号） |
| --- | --- |
| ![暗色主题](docs/screenshots/01-dark-workspace.png) | ![亮色主题](docs/screenshots/02-light-workspace.png) |

| 查找与替换（默认当前块 / 可切跨块） | 大文本连续编辑与跨块选区（已关闭折叠） |
| --- | --- |
| ![查找替换](docs/screenshots/03-find-replace.png) | ![大文本连续编辑](docs/screenshots/04-continuous-blocks.png) |

| 中文 IME / Emoji / 代理对（已修复覆盖层与定位） | 性能诊断面板与实时基准数据 |
| --- | --- |
| ![IME 与 Unicode](docs/screenshots/05-cjk-unicode-ime.png) | ![性能诊断](docs/screenshots/06-diagnostics-panel.png) |

| Math Block 跟随式翠绿可点击结果按钮 | 图片粘贴：行内「复制图片 / 预览」胶囊 + 底部图片托盘 |
| --- | --- |
| ![Math Block](docs/screenshots/07-math-and-multiline.png) | ![图片粘贴与托盘](docs/screenshots/08-markdown-render-and-image.png) |

| 命令面板（`⌘ + Shift + P`） |
| --- |
| ![命令面板](docs/screenshots/09-command-palette.png) |

## 环境要求

- Go `1.26+`（实测环境：Go `1.27.5`，`darwin/arm64`，Apple M4 / 16 GB）
- macOS 原生构建需要 `CGO_ENABLED=1`（默认开启）
- 生成离屏 Metal 截图需附加 `-tags vivahead` 构建标签

## 快速开始

```bash
# 1. 构建并运行主应用
go build -o bin/znote ./cmd/znote
./bin/znote

# 可选参数
./bin/znote --sample workspace --theme dark --data-dir ~/.znote
./bin/znote --sample math --theme light
./bin/znote --sample large-1mb

# 2. 运行 10KB / 100KB / 1MB / 10MB 真实性能基准
./bin/znote --bench

# 3. 运行 Phase 1 最小原生 API 验证探针
go build -o bin/phase1-probe ./cmd/phase1-probe
./bin/phase1-probe

# 4. 运行全部自动化测试
go test -v ./...

# 5. 重新生成 9 张 Metal 离屏渲染截图
go build -tags vivahead -o bin/screenshot-gen ./cmd/screenshot-gen
./bin/screenshot-gen
```

> 说明：如遇部分受限环境无法写入系统 Go 缓存目录，可在命令前加 `GOCACHE=/tmp/go-build`。

## 核心功能说明

- **文件夹与多缓冲区（Buffers）**：左侧极简文件树（支持展开/折叠目录、右键上下文菜单重命名/移动到文件夹/新建/删除）与底部 `Buffers | Search` 双页签（含跨缓冲区全文搜索跳转），顶部提供干净的缓冲区标签条与 `+` 图标按钮，兼容迁移旧版单文件 `scratchpad.heynote.txt`。磁盘结构为 `workspace.json` + `buffers/*.heynote.txt` + `assets/*`。
- **块内独立行号与邻近块区分**：关闭 Viva 全局连续行号，自绘 44px 独立行号栏与 1px 竖分隔线，使**每个块均从 `1` 重新计行号**（状态栏 `Ln X Col Y` 同步为块内相对位置）；首块默认隐式 Markdown 无顶部多余空行；明暗双主题以纯实色交替背景 + 1px 横分隔线区分邻近块。
- **浮动查找与图标化翠绿状态栏**：`⌘+F` 在编辑器右上角以带阴影边框的浮窗展开，不挤压编辑器布局，作用域切换为纯图标按钮（当前块/跨块）；底部状态栏采用 Heynote 翠绿配色，以 Lucide 风格矢量图标提供侧栏开关、Markdown 模式切换、格式化、自动折行、查找、主题切换与右下角设置菜单（含命令面板、加载示例与性能诊断）。
- **纯文本图片中转（存图 + 一键复制贴到其他软件）**：移除体验不佳的 Markdown 所见即所得视图，回归单一 `MainEditor` 纯文本画布。任意位置 `⌘+V`（纯图片/图文混合/图片文件）或拖放图片文件均可自动按 SHA-256 去重保存至 `assets/` 并原位插入 `![image](assets/...)`。每行图片引用末尾跟随 **`[ 复制图片 ]`**（原生 `app.SetClipboardImage` 写入标准 PNG，可直接切去微信/飞书/浏览器 `⌘+V` 贴出真图）与 **`[ 预览 ]`**（弹出大图预览弹窗）；光标在图片行时按 **`⌘+Shift+C`** 亦可一键复制原图。底部「图片托盘」**默认收起**，点击状态栏图片图标或按 **`⌘+Shift+I`** 按需展开，直观挑选「当前块 / 本页」缩略图并单击复制。
- **大文本连续编辑（关闭折叠）**：已彻底关闭块折叠与代码折叠，并通过 Viva 原生 `window.TextInput{State, OnEvent}` 让方向键、`Backspace`/`Delete`、`Undo`/`Redo` 顺滑跨越隐藏分隔符；非首空块再按 `Backspace` 自动删除并返回上一块末尾。
- **双模式查找与块级操作隔离**：查找默认仅搜索「当前块」（可切「跨块」）；格式化支持 JSON、JavaScript/TypeScript、HTML、CSS、Markdown、Go、SQL、YAML；跨块复制自动保留起始块语言头。
- **Math Block 实时计算块**：紧跟每行文本末尾渲染翠绿圆角结果按钮，点击即可快速复制结果；支持中文变量、`prev`/`ans`、百分比、分段 `sum`/`avg`、常用函数及单位换算（含英文全称/复数与变量单位延续）。

## 完整快捷键（macOS，对标原版 Heynote）

| 快捷键 | 功能 |
| --- | --- |
| `⌘ + Enter` | 在当前块下方添加新块 |
| `⌥ + Enter` | 在当前块上方添加新块 |
| `⌘ + Shift + Enter` | 在缓冲区末尾添加新块 |
| `⌥ + Shift + Enter` | 在缓冲区开头添加新块 |
| `⌘ + ⌥ + Enter` | 在光标位置拆分当前块 |
| `⌘ + L` | 更改块语言 |
| `⌘ + N` | 创建新的笔记缓冲区 |
| `⌘ + S` | 将当前块移动到另一个（或新）缓冲区 |
| `⌘ + Shift + S` | 立即保存工作区 |
| `⌘ + P` | 打开笔记选择器 |
| `⌘ + Shift + P` | 打开命令面板 |
| `⌘ + Down` / `⌘ + Up` | 跳转到下一个块 / 上一个块 |
| `⌘ + A` | 选择当前块全部文本；再次按住/连按选择整个缓冲区 |
| `⌘ + ⌥ + 上 / 下` | 在上方 / 下方添加额外光标 |
| `⌥ + Shift + F`（或 `⌘ + Shift + F`） | 格式化当前块（JSON / JS / TS / HTML / CSS / Markdown / Go / SQL） |
| `⌘ + Shift + C` | 复制当前光标所在行引用的图片到系统剪贴板（PNG） |
| `⌘ + Shift + I` | 展开 / 收起底部图片托盘（默认收起） |
| `⌘ + V` | 支持直接粘贴剪贴板图片 / 图片文件 / 图文混合内容 |
| `⌘ + Shift + Backspace` | 删除当前块（空块再按 `Backspace` 亦可删除并返回上一块） |
| `⌘ + D` / `⌘ + Shift + L` / `⌥ + Shift + I` | 选中下一处匹配 / 全部匹配 / 拆分选区为多行光标 |
| `⌘ + F` / `⌘ + ⌥ + F` / `⌥ + B` | 查找 / 替换（默认当前块）/ 切换查找作用域 |
| `⌘ + B` / `⌘ + Shift + B` | 显示或隐藏左侧导航栏 / 性能诊断面板 |

## 文档索引

- [系统架构文档](docs/architecture.md)
- [Viva UI API 兼容性报告](docs/viva-api-compatibility.md)
- [已知限制与框架缺口报告](docs/known-limitations.md)
- [IME 与 Unicode 验证报告](docs/ime-validation-report.md)
- [性能基准测试报告（Apple M4 实测）](docs/benchmark-report.md)
- [手动验收测试清单](docs/manual-acceptance-checklist.md)
- [最终技术评估结论](docs/final-evaluation.md)
