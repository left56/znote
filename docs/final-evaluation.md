# 最终技术评估结论（Viva 是否适合完整重写 Heynote？）

基于本仓库完整可运行的 `znote` POC、真实源码核查、自动化测试、macOS Metal 离屏截图以及 Apple M4 本机 10KB~10MB 实测基准，给出如下客观工程结论。

## 1. 一句话结论

> **有条件适合（Conditional Go），但不建议在未解决上游关键缺口前直接启动“生产级全功能 Heynote 重写”。**

Viva UI 的**架构质量、原生渲染性能、启动速度、轻量级资源占用与零 WebView 设计**非常出色，在常规开发者草稿本体积（10 KB ~ 500 KB）下体验极其流畅，完全有潜力成为比 Electron + CodeMirror 轻一个数量级的原生桌面底座。但就“**生产级代码编辑器 + 中文重度用户**”标准而言，目前存在 **3 个必须优先评估/推动上游修复的关键阻断项**。

## 2. 能力分类盘点

### A. 开箱可用（验证通过）
- 原生 macOS 窗口、Cocoa/Metal 渲染、极小体积与低空闲开销。
- 单文档模型（`text.Editor`）+ 单画布网格渲染（`components.CodeEditor`）。
- 灵活的 `HighlightLine(language, lineIndex, line, dst)` 回调，天然适配单文档多语言块按视口行高亮（10 MB 文档下 40 行视口高亮仅 `0.022 ms`）。
- `CodeEditorDecorations`、`LineNumbers`、`MatchBrackets`、`FoldGutter`、自动缩进、括号自动闭合、注释切换、行移动/复制/删除。
- `text/find.Session` + `ui/codeeditor.FindBar` 完整查找替换链路（含正则与单步撤销）。
- 无头测试引擎（`headless` + `-tags vivahead`）可在 CI 与沙箱内驱动输入并输出 Retina 截图。

### B. 应用层需自研（POC 已验证可行）
- **Heynote 块引擎**（`∞∞∞` 解析、块导航、块光标记忆、增删块、语言切换保持光标）。
- **语言服务**（多语言注册、自动检测、词法/Tree-sitter 语法高亮、块内折叠与格式化）。
- **持久化与崩溃恢复**（原子写入、防抖自动保存、状态元数据恢复）。
- **多光标快捷键与渲染胶水**（`Cmd+D`/`Alt+Click`/`Cmd+Alt+↑↓`、手动同步 `SelectionRanges`/`ExtraCarets`、多选区 `CopyOverride`）。
- **编辑器内选区文本拖拽移动**。

### C. 必须由 Viva 上游修改（应用层无法彻底绕过）
1. **折叠态增量重排（`refit`）**：`components/code_editor_layout.go` 在 `len(editor.folds) > 0` 时直接放弃增量重排，实测导致输入延迟劣化 **2.2x ~ 3.5x**（1 MB 含折叠 `18.01 ms`，10 MB 含折叠 `180.43 ms`）。
2. **`ui/codeeditor.View` + `interaction.TextInputHit` 命中顺序 Bug（POC 已零侵入绕过，仍应提报上游）**：官方 `ui/codeeditor.View` 会使外层 `RoleTextField` 命中抢占内层带 `Placement` 的真实编辑器命中，导致鼠标定位偏差、IME 候选窗失位以及组合态白色覆盖层重叠。POC 已通过 `codeeditor.CanvasView(Role: gfx.RoleGroup)` 彻底绕过并通过截图与点击回归测试验证，但上游仍应修复 `TextInputHit` 或 `ui/codeeditor.View`。
3. **IME 子句级定位、多段下划线与多光标兼容**：`firstRectForCharacterRange` 精确逐子句定位、`validAttributesForMarkedText` 下划线样式、以及 `SetMarkedText` 保留副光标能力。
4. **Emoji ZWJ / 国旗 / Ext-B 字形回退**：确保等宽网格渲染器对复合 Emoji 与补充平面汉字的正确字形选择。
5. **10 MB 级大文档架构**：当前基于线性切片的 `runeStore` 与 `rows` 在 10 MB 下内存放大 5.4 倍（`53.75 MB`）且无折叠按键需 `51.67 ms`，若目标支持超大日志/文件，需上游演进为 Piece Table / Rope 或由产品限定单缓冲区合理上限。
6. **跨平台验证与跨应用文本拖拽**：需在 Windows 与 Linux 真机完成完整测试（特别是 Win32 TSF / Linux IBus/Fcitx 中文 IME），并补齐原生文本拖出/拖入能力。

## 3. 推荐的下一步决策路径

- **若目标产品聚焦“日常 10 KB ~ 500 KB 开发草稿本”**：在确认真机窗口未受 `05` 覆盖层 Bug 影响（或等上游修复该 Bug）后，即可推进基于 Viva 的 MVP 研发；优先将 `blockengine`、`langservice` 与 `persistence` 直接演进为正式核心模块，并接入 Tree-sitter 或更完整的词法器替代轻量按行扫描。
- **若要求“10 MB 级日志瞬时编辑 + 完美多光标中文 IME + 全平台同等成熟度”**：建议先向上游提交上述 3~4 项关键 Issue/PR（折叠增量 `refit`、IME 覆盖层 Bug、IME 子句定位与多光标兼容），在看到关键修复并补齐 Windows/Linux 真机验证后再投入完整产品重写。
