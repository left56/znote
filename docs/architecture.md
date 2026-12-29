# 系统架构文档（znote — Heynote Editor POC）

## 1. 架构目标与约束

`znote` 的核心架构目标是验证 **Viva UI** 是否能够作为 Heynote 完整重写的原生桌面 UI 与编辑底座，同时保证：

1. **核心能力与 UI 框架彻底解耦**：`editorcore`、`blockengine`、`langservice`、`mathblock`、`persistence` 与 `samples` 六个核心包**零 Viva 依赖**，可独立于任何桌面框架进行单元测试、复用或替换渲染前端。
2. **单文档模型 + 单编辑表面**：所有内容块共享同一份 `text.Editor` 缓冲区和同一个 `components.CodeEditor` 画布，通过 `∞∞∞<lang>` 分隔符行切分语言块。禁止为每个块创建独立的编辑器实例。
3. **无 WebView / 无 Electron**：全部绘制与窗口事件直接通过 Viva 原生渲染层（macOS Metal + Cocoa）完成。

## 2. 模块拓扑与依赖关系

```mermaid
flowchart TB
    subgraph Entry["可执行入口 (cmd/)"]
        ZNote["cmd/znote<br/>主桌面 POC / --bench"]
        Probe["cmd/phase1-probe<br/>Phase 1 API 探针"]
        Shot["cmd/screenshot-gen<br/>Metal 离屏截图 (-tags vivahead)"]
    end

    subgraph Adapter["UI 适配层 (依赖 Viva)"]
        VA["internal/vivaadapter<br/>工作区 / 主题 / 输入路由 / 多光标 / 折叠 / 装饰"]
        Bench["internal/bench<br/>10KB~10MB 真实性能基准"]
    end

    subgraph Core["纯 Go 核心层 (零 Viva 依赖)"]
        EC["internal/editorcore<br/>TextBackend 接口 / 多光标 / 拖拽移动 / 行列换算"]
        BE["internal/blockengine<br/>∞∞∞ 解析 / 行索引 / 块操作 / 光标记忆"]
        LS["internal/langservice<br/>10 语言注册 / 词法高亮 / 自动检测 / 折叠 / 格式化"]
        MB["internal/mathblock<br/>Math Block 实时求值引擎（变量/百分比/单位/分段汇总）"]
        PS["internal/persistence<br/>原子落盘 / 防抖自动保存 / 崩溃恢复"]
        SP["internal/samples<br/>10 类内置示例 / 定长文档生成器"]
    end

    Viva["github.com/vivaui/viva<br/>text.Editor / ui/codeeditor / text/find / ui/desktop"]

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
| `internal/editorcore` | 定义 `TextBackend` 抽象接口与基础值类型（`Range`/`Span`/`Position`/`CodeOptions`）；提供 `MemoryBackend` 供无 UI 测试；实现范围感知的 `AddNextOccurrenceInRange`/`AddAllOccurrencesInRange`（`Cmd+D`/`Cmd+Shift+L`）、`SplitSelectionIntoLineCursors`（`Alt+Shift+I`）、`BuildColumnSelections`（`Alt+Shift+拖动`）、多光标水平与行边界移动、`AddCursorVertical`（`Cmd+Alt+↑/↓`）及选区拖拽移动。 | 否 |
| `internal/blockengine` | 维护 `∞∞∞<lang>` 分隔符规范、10 种规范化语言常量（含 `math`）、单文档全量行偏移表 `LineStarts` 与块索引 `Blocks`；提供 O(log B) 的 `BlockAtLine`/`BlockAtOffset` 查询；实现增/删块（删除非首块自动将光标定位到上一块末尾）、`ExtractCopyText`/`PlanCrossBlockPaste` 跨块复制粘贴规划、改语言并保持块内光标、块光标记忆 `BlockCursorMemory` 及块折叠范围输出。 | 否 |
| `internal/langservice` | 注册 `text`/`go`/`javascript`/`typescript`/`json`/`sql`/`yaml`/`markdown`/`shell`/`math` 的元信息与编辑选项；提供单行增量词法高亮 `HighlightLine`、启发式自动检测 `Detect`、块内折叠扫描 `ScanCodeFolds` 及标准库格式化 `Format`（Go 用 `go/format`、JSON 用 `encoding/json`）。 | 否 |
| `internal/mathblock` | 纯 Go 实时计算块求值引擎：支持四则运算、幂运算、取模、中英文变量、`prev`/`ans` 引用、百分比运算（`20% of 150` / `150 - 15%`）、空行重置的 `sum`/`avg` 分段汇总、常用数学函数、长度/重量/数据/时间/温度单位换算（含英文全称与复数）及变量单位延续。 | 否 |
| `internal/persistence` | 以纯 UTF-8 文本 `scratchpad.heynote.txt` + 元数据 `scratchpad.state.json` + 崩溃恢复快照 `scratchpad.recovery.txt` 落盘；通过临时文件 + `fsync` + `rename` 实现原子写入；提供防抖 `Autosaver`。 | 否 |
| `internal/samples` | 提供 10 个内置示例（含多语言工作区、Math Block、中英混排/IME 专项、Go/JS/JSON/SQL/YAML/Markdown、>=1MB 大文档）以及用于基准测试的 `GenerateSizedDocument(bytes)`。 | 否 |
| `internal/vivaadapter` | 唯一依赖 Viva 的应用层模块：实现 `VivaTextBackend`（零拷贝包装 `*text.Editor`）、克制的暗/亮双主题、单画布 `codeeditor.CanvasView`（规避 `codeeditor.View` 上游命中抢占 Bug）、`window.TextInput{State, OnEvent}` 原生文本命令桥接（确保 `Backspace`/`Delete`/方向键顺滑跨越隐藏分隔符并遵守大文本连续原则）、`paintBlockOverlays` 覆盖渲染层（非激活块遮罩、隐藏 `∞∞∞<lang>` 并绘水平分隔线、Math Block 跟随文本的可点击复制结果胶囊按钮）、两阶段全选、块级代码命令边界隔离、跨块复制粘贴与双模式查找栏（已彻底关闭块折叠与代码折叠）。 | 是 |
| `internal/bench` | 读取本机真实硬件与 Go 运行时信息，驱动真实 `text.Editor`、`blockengine`、`langservice`、`components.CodeEditor` 与 `text/find.Session` 完成 10KB/100KB/1MB/10MB 实测。 | 是 |

## 4. 单文档多块工作流

1. **编辑与解析**：用户在 `text.Editor` 中输入字符后，`vivaadapter.App.syncDocumentState()` 读取 `doc.String()`（Viva 内部已缓存），当文本变更时调用 `blockengine.Parse(val, prevIndex)` 重建块与行索引，并按语言/摘要尽量继承稳定的块 ID 与折叠状态。
2. **按行分语言高亮**：Viva 的 `CodeEditorSnapshot.HighlightLine` 回调在每次仅对**可见视口行**调用时传入零基逻辑行号 `lineIndex`。`vivaadapter` 通过二分查找 `index.BlockAtLine(lineIndex)` 获取该行所属块语言，再调用 `langservice.HighlightLine(lang, line, scratch)` 生成有序、无重叠的 `CodeEditorRun`。
3. **块边界视觉隔离与 Math Block 叠加层（`paintBlockOverlays`）**：先通过 `components.CodeEditorDecorations` 绘制 8px 左侧指示栏，再在 `a.code.Paint` 之后执行裁剪绘制层：
   - 对非激活块整宽叠加半透明降对比度遮罩，使当前活动块视觉焦点清晰突出；
   - 对 `∞∞∞<lang>` 分隔符行在词法着色阶段与背景色同色隐藏，并覆盖绘制横贯水平分隔线（激活块边缘高亮），不在画布或侧边栏暴露块类型名称；
   - 已彻底关闭块折叠与代码折叠（`FoldGutter: false`、`FoldedLines: nil`），保持 `foldLane = 0` 与 Viva `CodeEditor` 几何严格对齐；
   - 对 `math` 块在缓存未失效时调用 `mathblock.EvaluateBlock`，紧跟各表达式行末（自动折行时对齐末折行；使用行内末 rune 起始偏移规避 Viva `YAtOffset` 行尾 `fraction=1` 偏移到下一行的问题）渲染翠绿可点击复制胶囊按钮，通过 `gfx.HitWithOptions(RoleButton, SkipFocus: true)` 暴露热区并在 `onEditorPointer` 中优先响应复制（不移动光标）。
4. **大文本连续编辑与原生事件接管**：`onEditorText` 使用 `window.TextInput{State: vivaapp.TextStateOf(a.doc), OnEvent: a.handleEditorTextEvent}` 接管全部原生文本事件，使 macOS 桌面端与 headless 会话一致：`Left`/`Right`/`WordLeft`/`WordRight`/`Up`/`Down` 自动跳过隐藏分隔符；非首空块再按 `Backspace` 删除当前块并返回上一块末尾；`Cmd+A` 执行两阶段全选（当前块 -> 全文）；格式化与代码命令均约束在当前激活块边界内。
5. **双模式查找与替换**：`vivaadapter` 在 `text/find.Session` 之上封装 `FindScopeCurrentBlock`（默认）与 `FindScopeAllBlocks` 两种作用域，过滤掉命中分隔符行的结果；全部替换通过 `doc.ReplaceRangesWith` 保持单步撤销。
6. **状态同步陷阱规避**：由于 `ui/codeeditor.Editor.draw()` 不自动同步 `SelectionRanges` 与 `ExtraCarets`，且 `ScrollbarID` / `HorizontalScrollbarID` 必须显式赋非零值（如 `codeeditor.Shown`），均已在 `vivaadapter` 中集中处理。

## 5. 架构解耦验证

可通过以下命令直接验证核心六包零 Viva 依赖：

```bash
go list -f '{{.ImportPath}} -> {{.Imports}}' \
  ./internal/editorcore \
  ./internal/blockengine \
  ./internal/langservice \
  ./internal/mathblock \
  ./internal/persistence \
  ./internal/samples
```
