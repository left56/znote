# 已知限制与 Viva 框架缺口报告

本报告诚实记录 `znote` POC 在实现与实测过程中发现的所有框架级缺口、应用层限制及尚未覆盖的平台验证项，不隐瞒或伪造任何能力。

## 1. Viva 框架级缺口

1. **存在折叠块时增量重排（refit）完全失效**
   - 位置：`components/code_editor_layout.go` 中的 `refit()` 在开头直接判断 `if len(editor.folds) > 0 { return false }`。
   - 实测影响（Apple M4）：1 MB 文档输入延迟从 `5.29 ms` 飙升至 `18.01 ms`（**3.4x**）；10 MB 文档从 `51.67 ms` 飙升至 `180.43 ms`（**3.5x**），严重突破 16.6 ms 帧预算。
   - 建议：上游需要为折叠范围实现增量 `refit` 或将文档存储与行布局从线性切片升级为 Rope / Piece Table + B-Tree 行索引。

2. **多光标与 IME 组合无法同时工作**
   - 位置：`text/editor.go` 中的 `SetMarkedText()` 在进入组合态时会显式调用 `editor.clearSecondary()` 清除所有副光标。
   - 附加限制：`MoveLeft` / `MoveRight` / `MoveTo` 会清除副光标；`Undo` / `Redo` 仅恢复主选区；`ExtraCarets` 在 `CodeEditorSnapshot` 中仅作视觉绘制。
   - 影响：用户使用多光标输入英文/符号没问题，但一旦触发中文拼音 IME 输入，副光标会立刻丢失。

3. **macOS IME 候选窗定位、组合态覆盖层与子句下划线缺陷**
   - 位置：`internal/platform/darwin/native.m` 的 `firstRectForCharacterRange:` 在 `_textPlaced` 模式下直接返回整个光标矩形 `_textCaretFrame`，未按传入 `range` 计算组合文本内具体子句的精确坐标。
   - `validAttributesForMarkedText` 返回空数组 `@[]`，不支持区分“已选候选子句 / 未转化子句”的多段粗细或颜色下划线（`CodeEditor` 仅绘制统一 1px 底部细线）。
   - **已定位并绕过的上游 Bug（`ui/codeeditor.View` + `interaction.TextInputHit`）**：`ui/codeeditor.View` 将外层 `Slot` 的 `Role` 设为 `gfx.RoleTextField`（`Placement=nil`、不透明 `TextColor`、`HideNativeOverlays=false`），而 `internal/interaction/text.go` 从前向后遍历 `canvas.hits`，抢先返回了外层 Hit #1，导致鼠标定位错位、IME 候选窗丢失 `CaretBounds`、以及组合态出现白色单行覆盖层。**本 POC 已改用 `codeeditor.CanvasView`（`Role: gfx.RoleGroup`）零侵入绕过**，重新生成的 `05-cjk-unicode-ime.png` 已确认白色覆盖层彻底消失。
   - **Emoji 与罕见汉字字形渲染局限（`05-cjk-unicode-ime.png` 实测可见）**：ZWJ 家庭序列 `👨‍👩‍👧‍👦` 被拆分为 4 个独立头像渲染；国旗 `🇨🇳` 渲染为黑白方框 `CN`；Ext-B 汉字 `𠀀` 缺少字形回退显示为缺字框（`𠮷` 与 `𪚥` 正常显示）。

4. **缺乏原生文本拖拽（编辑器内与跨应用）**
   - Viva 仅内置文件拖拽（`OnFileDrop`），`CodeEditor` 未内置选中文本拖拽。
   - 本 POC 已在 `internal/vivaadapter/editor_input.go` 自研**编辑器内选区文本拖拽移动**（单步 Undo），但**跨应用文本拖出/拖入**仍不支持。

5. **超大文档全量重排与装饰校验开销**
   - `CodeEditor.refit()` 在 10 MB 无折叠时单次按键仍需 `51.67 ms`（源于字符串前缀/后缀比较及 `slices.Replace` 对 46 万行的偏移平移）。
   - `CodeEditorDecorations` 注释与源码均明确：每帧会全量校验所有 `GutterBars` 与 `IndicatorLayers`。本 POC 在 >5000 行时已做降级优化（仅渲染活动块竖条）。

6. **硬性内置上限**
   - `CodeEditorMaxHighlightedLine = 10_000`：单行超过 10,000 字节（如压缩 JSON）直接跳过高亮。
   - `text/find.DefaultLimit = 10_000`：单次查找最多收集 10,000 条匹配并标记 `Truncated`。
   - `text.Editor` 撤销历史上限为 `256` 条或 `256K` runes（单次替换上限 `4M` runes）。
   - `CodeEditor` 行偏移索引采用 `int32`（文档长度 > 1 GiB 会清空）。

## 2. 应用层与测试覆盖限制

1. **跨平台未实测**：本 POC 仅在 **macOS 26 / Apple M4 (darwin/arm64)** 上构建与测试，**Windows 与 Linux 均未实测**。根据 Viva 源码注释，`NavigationKeys` 等少量选项目前仅 macOS 实现。
2. **IME 真人交互待验收**：自动化测试已通过 `headless.Session.Compose`、`text.Editor` 源码与 `native.m` 审查验证了全部 10 项逻辑场景，但**系统中文拼音输入法的真实候选窗跟随视觉效果、翻页、双拼与第三方输入法（如搜狗/鼠须管）**仍需人工按 `docs/manual-acceptance-checklist.md` 在桌面窗口下逐项验收。
3. **块内词法高亮为轻量单行扫描器**：为保证低延迟与零额外依赖，本 POC 的 9 种语言高亮采用按行词法扫描，暂不支持跨行块注释状态持久化（如跨多行 `/* ... */` 或 Go 原始反引号多行字符串）。
4. **格式化能力边界**：Go（`go/format`）与 JSON（`encoding/json`）为标准库级完整格式化；SQL 仅做基础关键词换行整理；YAML/Markdown/Shell/JS/TS 仅做行尾空白清理。
5. **1 MB / 10 MB 下折叠范围扫描已做保护**：为避免大文档每次按键扫描全量代码块，块内代码折叠（括号/缩进/标题）当前仅对 `<= 256 KB` 文档开启；块级 `∞∞∞` 折叠已按产品需求关闭。
6. **固定行高下块间隐藏分隔行仍占 1 行高度**：Viva `components.CodeEditor` 当前采用统一固定行高布局，不支持单行 0 高度或自定义行间距；本应用已移除默认 Markdown 首块多余的 `∞∞∞markdown` 顶部空行，使行号 `1` 直接贴顶，但后续块之间的隐藏 `∞∞∞<lang>` 分隔行在当前架构下仍表现为 1 行干净的分隔留白带（无文字与行号、带 1px 细分隔线）。
