# 系统架构文档（znote — Heynote 原生桌面复刻）

## 1. 架构目标与约束

1. **核心能力与 UI 框架彻底解耦**：`editorcore`、`blockengine`、`langservice`、`mathblock`、`persistence` 与 `samples` 六个核心包**零 Viva 依赖**，可独立于任何桌面框架进行单元测试与复用。
2. **单文档模型 + 单编辑表面**：所有内容块共享同一份 `text.Editor` 缓冲区和同一个 `components.CodeEditor` 画布，通过隐藏的 `∞∞∞<lang>` 分隔符行切分语言块，并以纯实色交替背景区分邻近块。
3. **无 WebView / 无 Electron**：全部绘制、行内图片复制/预览胶囊、可收起底部图片托盘、大图预览弹窗与窗口事件直接通过 Viva 原生渲染层（macOS Metal + Cocoa）完成。

## 2. 模块拓扑与依赖关系

```mermaid
flowchart TB
    subgraph Entry["可执行入口 (cmd/)"]
        ZNote["cmd/znote<br/>主桌面应用 / --bench"]
        Probe["cmd/phase1-probe<br/>Phase 1 API 探针"]
        Shot["cmd/screenshot-gen<br/>Metal 离屏截图 (-tags vivahead)"]
    end

    subgraph Adapter["UI 适配层 (依赖 Viva)"]
        VA["internal/vivaadapter<br/>工作区 / 松绿主题 / 原生事件路由 / 图片托盘与剪贴板 / 命令面板"]
        Bench["internal/bench<br/>10KB~10MB 真实性能基准"]
    end

    subgraph Core["纯 Go 核心层 (零 Viva 依赖)"]
        EC["internal/editorcore<br/>TextBackend / 多光标 / 列选 / 拖拽移动"]
        BE["internal/blockengine<br/>∞∞∞ 解析 / 默认 Markdown / 增删拆移 / 跨块复制粘贴"]
        LS["internal/langservice<br/>12 语言注册 / 词法高亮 / 自动检测 / 多语言格式化"]
        MB["internal/mathblock<br/>Math Block 实时求值引擎（变量/百分比/单位延续/分段汇总）"]
        PS["internal/persistence<br/>多缓冲区 + 文件夹树 + assets/ 图片资源原子落盘"]
        SP["internal/samples<br/>11 类内置示例 / 定长文档生成器"]
    end

    Viva["github.com/vivaui/viva<br/>text.Editor / ui/codeeditor / ui.Modal / ui.Image / ui/desktop"]

    ZNote --> VA
    ZNote --> Bench
    Shot --> VA
    Probe --> Viva

    VA --> Viva
    VA --> EC
    VA --> BE
    VA --> LS
    VA --> MB
    VA --> PS
    VA --> SP
    VA --> Bench

    Bench --> Viva
    Bench --> BE
    Bench --> LS
    Bench --> SP

    BE --> EC
    LS --> BE
    LS --> EC
```

## 3. 核心模块职责

| 模块路径 | 职责边界 | 是否依赖 Viva |
| --- | --- | :---: |
| `internal/editorcore` | 定义 `TextBackend` 抽象接口与基础值类型；实现范围感知的 `AddNextOccurrenceInRange`/`AddAllOccurrencesInRange`、`SplitSelectionIntoLineCursors`、`BuildColumnSelections`、多光标水平/行边界移动、`AddCursorVertical` 及选区拖拽移动。 | 否 |
| `internal/blockengine` | 维护 `∞∞∞<lang>` 分隔符规范、12 种语言常量（默认 `markdown`，含 `html`/`css`/`math`）；实现 `CreateBlockAfter`/`CreateBlockBefore`/`CreateBlockAtStart`/`CreateBlockAtEnd`/`SplitBlockAtCaret`/`ExtractAndRemoveBlock`、`DeleteBlock`（非首块回到上一块末尾）、`ExtractCopyText`/`PlanCrossBlockPaste` 与光标记忆。 | 否 |
| `internal/langservice` | 注册 12 种语言的元信息与编辑选项；提供单行增量词法高亮（含 HTML/CSS/Math）、自动检测及完整格式化（JSON、JS/TS、HTML、CSS、Markdown、Go、SQL、YAML）。 | 否 |
| `internal/mathblock` | 纯 Go 实时计算块求值引擎：支持四则运算、幂/取模、中英文变量、`prev`/`ans`、百分比、空行分段 `sum`/`avg`、常用函数、单位换算（含英文全称与复数）及变量单位延续。 | 否 |
| `internal/persistence` | 提供兼容旧单文件的 `Store`/`Autosaver`，以及新版 `WorkspaceStore`（`workspace.json` + `buffers/*.heynote.txt` + `assets/<sha256>.<ext>`），支持文件夹与多缓冲区 CRUD、块跨缓冲区追加及图片内容去重存储（亦支持纯内存模式）。 | 否 |
| `internal/samples` | 提供 11 个内置示例（含多语言工作区、Math、HTML/CSS、IME 专项、1MB 大文档）及 `GenerateSizedDocument`。 | 否 |
| `internal/vivaadapter` | 唯一依赖 Viva 的应用层模块：`clipboard_image.go`（剪贴板图片/图文混合粘贴、拖放导入、原生 `SetClipboardImage` 复制、图片引用扫描、缩略图托盘与大图预览弹窗）、`paint_overlays.go`（块内独立行号、隐藏分隔符、Math 胶囊与行内图片复制/预览胶囊）、`modals.go`（命令面板/笔记选择器/语言选择器/移动块/文件夹/重命名）、`app.go`/`editor_input.go`/`theme.go`（松绿统一主题、单画布 `MainEditor` 与双模式查找）。 | 是 |
| `internal/bench` | 驱动真实 `text.Editor`、`blockengine`、`langservice`、`components.CodeEditor` 与 `text/find.Session` 完成 10KB/100KB/1MB/10MB 实测。 | 是 |

## 4. 关键视觉与交互设计

1. **彻底去贴膜 & 邻近块区分**：
   - 在 `drawEditor` 中**先**执行 `paintBlockBackgrounds` 按块奇偶直接填充纯实色背景（亮色 `#FFFFFF`/`#F5F7FA`，暗色 `#16181D`/`#1D2028`），再向 `a.code.Paint` 传入 `Background.Alpha = 0`、`Input = zero`、`Ring = zero` 的主题副本，消除 Viva `textEntryTokens` 自动叠加的暗色灰白半透明膜与外框。
   - 左侧采用 4px 透明底交替色条 + 1px 细分隔线，**取消激活/非激活明暗遮罩**。
2. **纯文本图片粘贴与一键复制贴图（方案 A，默认收起托盘）**：
   - 彻底移除 Markdown 所见即所得视图与混合切片，回归单一 `MainEditor` 画布保证流畅编辑、多光标与中文 IME 零复杂度。
   - 粘贴图片（PNG 或图片文件）或拖放图片自动按 SHA-256 去重写入 `assets/` 并原位插入 `![image](assets/...)`。
   - 每行图片引用末尾绘制松绿 **`[ 复制图片 ]`**（原生 `vivaapp.SetClipboardImage` 写入标准 PNG）与 **`[ 预览 ]`** 胶囊；支持 **`⌘+Shift+C`** 复制当前行图片，以及默认收起的底部「图片托盘」（**`⌘+Shift+I`** 或状态栏图片图标展开）。
3. **大文本连续编辑与完整 Heynote 快捷键**：
   - 彻底关闭块折叠与代码折叠（`FoldGutter: false`）。
   - `onEditorText` 使用 `window.TextInput{State, OnEvent}` 统一接管原生文本命令，确保 `Left`/`Right`/`Up`/`Down`/`Backspace`/`Delete` 顺滑跨越隐藏分隔符；`OnGlobalKey`（`app.Config.OnKey`）与 `OnShortcut` 完整覆盖全部 Heynote 快捷键及 6 类 `ui.Modal` 弹窗（以 `App.modalOpen` 稳定字段指针绑定 `BoundScope`）。

## 5. 架构解耦验证

```bash
go list -f '{{.ImportPath}} -> {{.Imports}}' \
  ./internal/mathblock \
  ./internal/markdown \
  ./internal/editorcore \
  ./internal/blockengine \
  ./internal/langservice \
  ./internal/persistence \
  ./internal/samples
```
