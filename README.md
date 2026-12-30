# znote

**基于 Go 与 [Viva UI](https://github.com/vivaui/viva) 构建的 [Heynote](https://github.com/heyman/heynote) 风格原生桌面草稿本。**

`znote` 是一个纯 Go 开发的 macOS 原生多语言块草稿本（Cocoa + Metal 硬件加速渲染，无 Electron、无 WebView、无前端 JS 框架）。它采用单文档多块编辑模型，集成了 42 种语言高亮、图文（`richtext`）块框内图片编排与选中缩放、实时 Math Block（含单位与汇率换算）、VS Code 风格浮动查找替换、多缓冲区与文件夹管理、macOS iCloud Drive 同步、全局热键、菜单栏状态图标、4 种界面语言以及内置 Maple Mono NF CN 等宽字体。

架构上保持清晰解耦：核心七个包（`blockengine`、`editorcore`、`langservice`、`mathblock`、`persistence`、`fonts`、`i18n`）**零 Viva UI 依赖**，可独立编译、测试与复用。

---

## 运行截图预览

| 暗色主题多块工作区（标题栏 Tab + 块内独立行号） | 亮色主题多块工作区（松纸白 + 柔和松绿） |
| --- | --- |
| ![暗色主题多块工作区](docs/screenshots/01-dark-workspace.png) | ![亮色主题多块工作区](docs/screenshots/02-light-workspace.png) |

| VS Code 风格浮动查找与替换 | 连续多块编辑与跨块选区 |
| --- | --- |
| ![浮动查找与替换](docs/screenshots/03-find-replace.png) | ![连续多块编辑](docs/screenshots/04-continuous-blocks.png) |

| 中文 IME 组合输入与 Emoji / 补充平面字符 | Math Block 实时计算与可点击复制结果按钮 |
| --- | --- |
| ![中文 IME 与 Unicode](docs/screenshots/05-cjk-unicode-ime.png) | ![Math Block](docs/screenshots/07-math-and-multiline.png) |

| 图文（`richtext`）块框内图片编排与选中缩放 | 命令面板（`⌘ + ⇧ + P`） |
| --- | --- |
| ![图文块内图片编排与缩放](docs/screenshots/08-markdown-render-and-image.png) | ![命令面板](docs/screenshots/09-command-palette.png) |

| 多语言高亮、行内颜色预览与汇率换算 |
| --- |
| ![多语言高亮与汇率换算](docs/screenshots/10-polyglot-colors-currency.png) |

---

## 安装说明

从 GitHub Releases 下载对应平台的安装包（提供 `darwin/arm64`、`darwin/amd64`、`linux/amd64`、`linux/arm64` 与 `windows/amd64`、`windows/arm64`）：

### macOS

1. 下载 `znote-<version>-darwin-arm64.dmg`（Apple Silicon）或 `znote-<version>-darwin-amd64.dmg`（Intel）并双击挂载磁盘镜像。
2. 将镜像中的 **`znote.app`**（全小写，无首字母大写）拖入 **`Applications`**（`/Applications/`）快捷方式目录。
3. 由于安装包当前仅使用 ad-hoc 本地签名、未经过 Apple Developer ID 公证，首次安装后需在终端执行以下命令清除 macOS 隔离属性（否则可能提示“已损坏，无法打开”或“无法验证开发者”）：

```bash
sudo xattr -cr /Applications/znote.app
```

> 完成后即可正常从「应用程序」或聚焦搜索启动 `znote`。

### Linux / Windows

- **Linux**：解压 `znote-<version>-linux-<arch>.tar.gz` 后直接运行其中的 `./znote`。
- **Windows**：解压 `znote-<version>-windows-<arch>.zip` 后双击运行其中的 `znote.exe`。

---

## 核心功能说明

- **单文档多语言块（42 种语言）**
  - 使用 `∞∞∞<lang>` 分隔同一文档中的多个逻辑块，**每个块的行号从 `1` 开始**。编辑区使用统一底色，相邻块以 1px 横线分隔，当前块左侧显示 3px 松绿色竖线。关闭行号后仍保留这两种标记。
  - 支持 42 种语言：Markdown、Plain Text、图文（`richtext`）、Math、JSON、JavaScript、TypeScript、JSX、TSX、Vue、HTML、CSS、XML、Go、Python、Rust、SQL、YAML、TOML、INI、CSV、Shell、Dockerfile、HTTP、GraphQL、Mermaid、Diff、C、C++、C#、Java、Kotlin、Swift、Dart、Scala、Groovy、PHP、Ruby、Lua、Elixir、Erlang、Clojure。
  - 语言选择器（`⌘ + L`）支持名称、ID 与常用别名模糊搜索；可开启粘贴时自动识别语言。

- **图文（`richtext`）块框内图片编排**
  - 支持 `⌘ + V` 粘贴剪贴板图片、图片文件、图文混合内容，以及直接将图片文件拖放进窗口；图片按内容去重保存至工作区的 `assets/` 目录。
  - 在 `richtext` 块编辑框内直接渲染图片并与文字同行混排，支持单击选中、拖拽角标或操作工具条进行缩放与重置尺寸，以及通过 `⌘ + ⇧ + C` 将当前原图写回系统剪贴板。

- **Math Block 实时计算**
  - 在行尾紧随文本渲染翠绿圆角结果按钮，点击即可复制计算结果。
  - 支持四则运算、乘方、取模、中英文变量赋值、`prev` / `ans` 引用、百分比计算、空行分段 `sum` / `avg`、常用数学函数、单位换算，以及货币汇率换算（例如 `100 EUR in USD`、`100 USD to CNY`）。

- **行内颜色预览**
  - 自动识别 `#hex`、`rgb()`、`rgba()`、`hsl()` 等颜色字面量，在编辑器行内绘制直观的色块预览（可在偏好设置中开关）。

- **多缓冲区、文件夹与标题栏 Tab 布局**
  - 自定义窗口标题栏内建可关闭的缓冲区 Tab 标签条与新建按钮；左侧极简文件树支持目录展开/折叠以及文件夹、缓冲区的右键菜单（新建、重命名、移动到文件夹、删除）。
  - 侧边栏底部提供 `Buffers | Search` 双页签切换，兼容迁移旧版单文件 `scratchpad.heynote.txt`。

- **VS Code 风格浮动查找替换与全局搜索**
  - `⌘ + F` / `⌘ + ⌥ + F` 在编辑区右上角展开带阴影边框的浮窗，不挤压正文布局；默认仅搜索当前块，可切换跨块作用域，支持大小写敏感、全词匹配与正则表达式。
  - `⌘ + ⇧ + F` 打开侧边栏跨缓冲区全局搜索，点击结果可直接跳转定位。

- **命令面板与文本/块级工具**
  - `⌘ + ⇧ + P`（或在笔记选择器 `⌘ + P` 中以 `>` 开头输入）打开命令面板。
  - 内置块操作（在上方/下方/开头/末尾新建、光标处拆分、复制、上移/下移、清空、删除）、代码格式化（Go、JSON、JS/TS、HTML、CSS、Markdown、SQL、YAML 等）、JSON 压缩、Markdown 待办复选框切换（`⌘ + ⇧ + X`），以及行排序、去重、反转、去空行、裁剪首尾空白、合并行、大小写转换（大写/小写/词首大写）、Base64 与 URL 编解码。

- **偏好设置（`⌘ + ,`）与 macOS 原生集成**
  - **常规**：支持 4 种界面语言即时切换（简体中文 / 繁體中文 / English / Русский）、系统级全局呼出/隐藏热键、窗口置顶、菜单栏状态图标、启动时隐藏、自定义存储路径与 **macOS iCloud Drive 同步**（与自定义路径互斥，切换时自动进行非破坏性迁移）。
  - **外观与编辑**：暗/亮双主题、内置 [Maple Mono NF CN](https://github.com/subframe7536/maple-font) 与系统等宽字体切换、字号缩放（`⌘ + =` / `⌘ + -` / `⌘ + 0`）、空白字符/缩进参考线/行尾符/颜色预览/当前行高亮/括号匹配开关、光标宽度与闪烁周期、默认块语言、Tab 宽度、制表符/空格缩进与自动保存延迟。
  - **快捷键**：全部 **33 项**核心操作支持在设置界面中搜索、可视化录制重绑与一键重置。

---

## 与原版 Heynote 的区别

`znote` 延续了原版 [Heynote](https://github.com/heyman/heynote) 的单文档多语言块核心工作流，同时在技术底座、视觉交互与 macOS 原生能力上做了重新设计与扩展，也存在现阶段的取舍与边界：

| 对比维度 | 原版 Heynote | znote |
| --- | --- | --- |
| **技术栈与渲染** | Electron + Vue + CodeMirror 6（WebView） | 纯 Go + Viva UI（macOS Cocoa + Metal 原生渲染，无 Electron / 无 WebView，体积小、启动快、内存占用低） |
| **平台支持** | macOS / Windows / Linux 全平台成熟支持 | 当前主要面向 macOS 12+（`darwin/arm64` 实测），Windows / Linux 尚未完成真机验证 |
| **图文与图片支持** | 纯文本与代码草稿本 | 新增图文（`richtext`）块：支持 `⌘+V` / 拖放粘贴图片（去重存至 `assets/`）、框内图文混排、选中拖拽缩放与 `⌘+⇧+C` 复制原图 |
| **窗口与界面布局** | 标准标题栏，通过选择器/列表切换缓冲区 | 自定义无边框标题栏内建可关闭 Tab 标签条、左侧折叠文件夹树 + `Buffers \| Search` 双页签、VS Code 风格右上角浮动查找替换卡片 |
| **界面语言与字体** | 英文界面，依赖系统字体 | 支持 4 种界面语言即时切换（简中 / 繁中 / English / Русский），内置开源 Maple Mono NF CN 等宽中英文字体 |
| **云同步与存储** | 本地目录或自定义存储路径 | 除自定义存储路径外，内置 macOS iCloud Drive 一键同步（与自定义路径互斥，自动非破坏性迁移） |
| **Math Block 引擎** | 基于 Math.js，支持复杂数学表达式与在线汇率 | 纯 Go 零依赖求值引擎，支持中文变量、`prev`/`ans`、百分比、分段 `sum`/`avg`、常用函数、单位换算与内置汇率换算 |
| **高亮与格式化** | CodeMirror 6 完整语法树解析 + Prettier 级格式化 | 纯 Go 轻量按行词法高亮（42 种语言，视口渲染极快，暂不支持跨行块注释状态）；Go/JSON 为标准库级格式化，其他语言提供内置整理格式化 |
| **快捷键与设置** | 支持常规偏好配置 | 内置 4 页签偏好设置（`⌘+,`），支持 33 项核心命令可视化录制重绑与一键重置 |
| **折叠与编辑边界** | 支持块/代码折叠，具备成熟的跨平台 IME 与多光标联动 | 默认关闭块折叠以保障连续大文本编辑流畅度；受底层框架阶段限制，多光标与中文 IME 组合态暂不可同时生效，跨应用文本拖拽暂不支持（已支持编辑器内选区拖拽） |

- **适合选择 `znote` 的场景**：偏好原生轻量化 macOS 应用、需要中文/多语言界面与开箱即用中英等宽字体、希望在草稿本中直接粘贴编排/缩放图片、习惯标题栏多 Tab + 浮动查找替换及 iCloud Drive 同步。
- **原版 Heynote 的优势**：需要 Windows/Linux 全平台同等成熟度、重度依赖 Math.js 高阶公式 / Prettier 全语言格式化 / 跨行语法树高亮或块折叠功能。

---

## 默认快捷键（macOS）

以下为默认键位；全部快捷键均可在 **偏好设置 → 快捷键**（`⌘ + ,`）中自定义修改或恢复默认。

### 通用与窗口

| 快捷键 | 功能 |
| --- | --- |
| `⌘ + ⇧ + P` | 打开命令面板 |
| `⌘ + P` | 打开笔记选择器（输入 `>` 自动切换为命令面板） |
| `⌘ + L` | 更改当前块语言 |
| `⌘ + ,` | 打开偏好设置 |
| `⌘ + B` | 显示或隐藏左侧导航栏 |
| `⌘ + =` / `⌘ + -` / `⌘ + 0` | 编辑器字体放大 / 缩小 / 重置 |

### 缓冲区与查找

| 快捷键 | 功能 |
| --- | --- |
| `⌘ + N` | 新建笔记缓冲区 |
| `⌘ + W` | 关闭当前标签页 |
| `⌘ + S` | 将当前块移动到其他缓冲区 |
| `⌘ + ⇧ + S` | 立即保存工作区 |
| `⌘ + F` | 打开浮动查找栏（默认当前块） |
| `⌘ + ⌥ + F` | 打开浮动查找与替换栏 |
| `⌘ + ⇧ + F` | 跨缓冲区全局搜索 |

### 块操作

| 快捷键 | 功能 |
| --- | --- |
| `⌘ + Enter` | 在当前块下方新建块 |
| `⌥ + Enter` | 在当前块上方新建块 |
| `⌘ + ⇧ + Enter` | 在缓冲区末尾新建块 |
| `⌥ + ⇧ + Enter` | 在缓冲区开头新建块 |
| `⌘ + ⌥ + Enter` | 在光标位置拆分当前块 |
| `⌘ + ⇧ + ⌫` | 删除当前块 |
| `⌘ + ↑` / `⌘ + ↓` | 跳转到上一个块 / 下一个块 |

### 编辑与多光标

| 快捷键 | 功能 |
| --- | --- |
| `⌥ + ⇧ + F` | 格式化当前块代码 |
| `⌘ + ⇧ + X` | 切换 Markdown 待办复选框 |
| `⌘ + ⇧ + C` | 复制当前选中或所在行引用的原图至系统剪贴板 |
| `⌘ + V` | 粘贴文本、剪贴板图片、图片文件或图文混合内容 |
| `⌘ + A` | 选择当前块全部文本（再次按住/连按选择整个缓冲区） |
| `⌘ + D` | 选中下一处匹配项 |
| `⌘ + ⇧ + L` | 选中全部匹配项 |
| `⌥ + ⇧ + I` | 将选区拆分为多行光标 |
| `⌘ + ⌥ + ↑` / `⌘ + ⌥ + ↓` | 在上方 / 下方添加光标 |
| `⌥ + ⇧ + ↑` / `⌥ + ⇧ + ↓` | 向上 / 向下复制当前行 |

---

## 项目结构与架构说明

```text
znote/
├── cmd/
│   ├── znote/             # 主桌面应用入口（窗口、菜单栏图标、全局热键、目录选择）
│   └── screenshot-gen/    # 基于 Metal 离屏渲染的截图生成工具（-tags vivahead）
├── internal/
│   ├── blockengine/       # [零 Viva 依赖] 单文档多块解析、索引、语言表与块操作
│   ├── editorcore/        # [零 Viva 依赖] 编辑器控制抽象与行/编码文本转换
│   ├── langservice/       # [零 Viva 依赖] 42 种语言元数据、高亮、检测与格式化
│   ├── mathblock/         # [零 Viva 依赖] Math Block 逐行求值、单位与汇率换算引擎
│   ├── persistence/       # [零 Viva 依赖] 工作区、应用配置、自动保存与 iCloud 迁移
│   ├── fonts/             # [零 Viva 依赖] 内置 Maple Mono NF CN 字体资源解压
│   ├── i18n/              # [零 Viva 依赖] 四语言界面文案（zh-CN / zh-TW / en / ru）
│   └── vivaadapter/       # Viva UI 适配层（主题、绘制叠加层、图文编排、浮窗、设置与弹窗）
├── docs/screenshots/      # 运行界面截图（供 README 展示）
├── Makefile               # 统一构建、运行、打包、测试与检查脚本
└── README.md
```

### 磁盘数据目录结构

默认数据目录为 `~/.znote`；使用 `make run-test` 启动时会隔离使用项目根目录下的 `.znote-data`（不会影响日常笔记）：

```text
<data-dir>/
├── config.json            # 全局应用配置（语言、热键、路径、iCloud、窗口行为、自定义快捷键）
├── workspace.json         # 工作区索引（文件夹树、缓冲区元数据、打开的标签页）
├── buffers/
│   └── *.heynote.txt      # 各缓冲区纯文本多块文件
└── assets/                # 去重保存的粘贴/拖放图片资源
```

---

## 开发、构建与测试指南

### 环境要求

- Go `1.26+`（实测环境：`go1.27.5 darwin/arm64`）
- macOS `12.0+`（原生 Cocoa + Metal 渲染）
- `CGO_ENABLED=1`（默认开启）
- 离屏 Metal 截图工具需要附加 `-tags vivahead` 构建标签

### 快速运行（Makefile）

```bash
# 查看全部可用目标与参数说明
make help

# 编译开发版 / 测试调试版 / 全部工具
make build
make build-test
make build-test RACE=1
make build-all

# 运行应用
make run                    # 使用默认数据目录 ~/.znote
make run-test               # 使用隔离测试目录 .znote-data（推荐开发调试使用）
make run-test THEME=light   # 以亮色主题启动隔离测试版
make open-app               # 在 macOS 上构建并启动 dist/znote.app
```

常用 Makefile 参数覆盖：

| 参数 | 说明 | 默认值 |
| --- | --- | --- |
| `THEME` | 启动主题（`dark` 或 `light`） | `dark` |
| `DATA_DIR` | 指定数据目录路径 | `run` 为 `~/.znote`，`run-test` 为 `.znote-data` |
| `RACE` | 设为 `1` 时为 `build-test` 启用 `-race` 竞态检测 | `0` |
| `VERSION` | 指定打包版本号 | `git describe` 结果 |
| `TEST_PKG` | 指定测试目标包范围 | `./...` |
| `ARGS` | 附加传递给应用的额外命令行参数 | 空 |

### 手动命令与 CLI 参数

```bash
# 手动编译并运行主应用
go build -o bin/znote ./cmd/znote
./bin/znote --theme dark --data-dir ~/.znote
./bin/znote --theme light --data-dir .znote-data
```

> 提示：在部分受限环境中若无法写入系统 Go 构建缓存，可在命令前附加 `GOCACHE=/tmp/go-build`。

### 测试与代码检查

```bash
# 运行全部单元与集成测试
make test                   # 详细输出（等同 go test -v ./...）
make test-short             # 简洁输出
make test TEST_PKG=./internal/mathblock   # 仅测试指定包

# 竞态检测、格式化与静态检查
make test-race              # go test -race ./...
make fmt                    # gofmt -w cmd internal
make vet                    # go vet ./...
make check                  # 执行 vet、竞态测试与 gofmt 检查

# 生成测试覆盖率报告（输出 coverage.out 与 coverage.html）
make cover

# 重新生成离屏 Metal 渲染截图（docs/screenshots/）
make screenshots
# 或手动执行：
go build -tags vivahead -o bin/screenshot-gen ./cmd/screenshot-gen
./bin/screenshot-gen
```

### 打包与清理

```bash
# 打包测试版（生成 dist/znote-test、dist/znote-test.app、tar.gz 与 SHA256SUMS-test）
make package-test

# 打包 Release 版（优化剥离符号，macOS 生成 dist/znote、dist/znote.app、.dmg 与 SHA256SUMS；其他平台生成 .tar.gz）
make release

# 清理构建产物（bin/ dist/ coverage.*）
make clean

# 清理本地隔离测试数据目录（.znote-data/）
make clean-data
```

### CI 与跨平台发布（Linux / Windows / macOS）

仓库内置两条 GitHub Actions 工作流（均基于 Viva UI 的 `CGO_ENABLED=0` 纯 Go 交叉构建）：

- **[.github/workflows/ci.yml](.github/workflows/ci.yml)**：在推送 `main` / `master`、发起 PR 或手动触发时，于 Ubuntu 与 Windows 上运行 `gofmt`、`go vet`、单元测试及四目标交叉检查，并构建上传 `linux/amd64`、`linux/arm64`（`.tar.gz`）与 `windows/amd64`、`windows/arm64`（`.zip`）客户端 Artifact（保留 14 天）。
- **[.github/workflows/release.yml](.github/workflows/release.yml)**：已调整为**仅手动触发**（`workflow_dispatch`），需要时可由 CI 构建 Linux / Windows 客户端并写入 Draft Release（避免与本地全平台打包重复构建）。

**推荐：在本地 macOS 一键打全 6 平台包并发布 Release：**

```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin main v0.1.0

# 仅打包全 6 平台（darwin arm64/amd64 .dmg + linux amd64/arm64 .tar.gz + windows amd64/arm64 .zip）到 dist/
make release-all VERSION=v0.1.0

# 一键打包并上传发布到 GitHub Release（加 DRAFT=1 可先创建草稿）
make release-upload-all VERSION=v0.1.0
```

**备选：CI 构建 Linux/Windows + 本地上传 macOS：**

```bash
# 1. 在 GitHub Actions 手动运行 release.yml（输入 tag=v0.1.0）
# 2. 本地打包 macOS 并上传
make release-upload-mac VERSION=v0.1.0 PUBLISH=1
```

> 说明：备选方案中 CI 生成 `SHA256SUMS-linux-windows.txt`，本地 macOS 生成 `SHA256SUMS-darwin-<arch>.txt`，两者互不覆盖。

---

## 致敬上游开源项目

`znote` 的诞生离不开以下优秀开源项目的启发与支撑，在此诚挚致敬：

- **[Heynote](https://github.com/heyman/heynote)**（`https://github.com/heyman/heynote`）：致敬原版 Heynote 极简而优雅的开发者多语言块草稿本设计理念——包括 `∞∞∞` 单文档多块模型、Math Block 实时计算、高效的快捷键工作流以及克制柔和的松绿视觉风格。
- **[Viva UI](https://github.com/vivaui/viva)**（`https://github.com/vivaui/viva`）：致敬 Viva UI 为 Go 生态提供的原生 macOS Metal 硬件加速 GUI 框架，让纯 Go 构建流畅的代码编辑器、自定义标题栏、全局热键、菜单栏状态图标与离屏渲染测试成为可能。
- **[Maple Mono NF CN](https://github.com/subframe7536/maple-font)**（`SIL OFL 1.1`）：感谢开源社区提供的优质等宽中英文字体，为 `znote` 的代码与中文混排阅读体验提供默认字体支持（许可文本见 [internal/fonts/assets/LICENSE.txt](internal/fonts/assets/LICENSE.txt)）。
