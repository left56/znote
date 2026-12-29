# Viva UI API 兼容性报告（终版）

本文基于本地 Viva 源码 `github.com/vivaui/viva v0.7.2-0.20261226015840-9a4a0798f3ae`（Go `1.27.5` / `darwin/arm64`）的实际代码核查、`cmd/phase1-probe` 探针、`internal/vivaadapter` 主工作区以及 `internal/bench` 实测结果整理而成。

## 1. 核心 API 兼容矩阵

| 能力领域 | Viva 实际包 / 类型 / API | 支持等级 | 适配方式与实测结论 |
| --- | --- | --- | --- |
| 窗口与平台集成 | `ui/desktop.Run`、`app.Config`、`runtime.LockOSThread()` | 完整支持 | macOS 使用 Cocoa + Metal；Windows/Linux 为 Win32+D3D11 / X11/Wayland+Vulkan（**本 POC 仅在 macOS 验证，未在 Windows/Linux 实测**）。 |
| 文本编辑与文档状态 | `text.Editor`、`NewEditor`、`String`、`CommittedString`、`Insert`、`Type`、`Paste`、`ReplaceRange`、`SetCode` | 完整支持 | 单文档模型由 `*text.Editor` 持有；内部缓存 UTF-8 字符串，提供 `ByteOffset`/`RuneIndex` 与 `RuneIndexToUTF16`/`UTF16ToRuneIndex`。 |
| 光标与选区 | `Caret`、`Selection`、`SetSelection`、`MoveTo`、`MatchBracket`、`PositionAt`、`CodeEditor.OffsetAt` | 完整支持（需绕过上游 Bug） | 支持正反向选区及 UAX #29 字素簇。**关键 Bug**：直接使用 `ui/codeeditor.View` 时，外层 `RoleTextField` 命中会抢占 `interaction.TextInputHit`，丢失 `Placement` 导致鼠标定位退化为单行比例计算；本 POC 已改用 `codeeditor.CanvasView`（`Role: gfx.RoleGroup`）零侵入修复。 |
| 多光标 / 多选区 | `text.Editor`: `AddSelection`、`SetSelections`、`SelectionSpansInto`；`components.CodeEditorSnapshot`: `SelectionRanges`、`ExtraCarets` | 部分支持 | 可通过 `Cmd+D`、`Alt+Click`、`Cmd+Alt+↑/↓` 添加多光标，并同步批量输入/删除（单步撤销）。**重要限制**：`ui/codeeditor.Editor.draw()` 不自动同步 `SelectionRanges` / `ExtraCarets`，需应用层手动复制；`ExtraCarets` 仅视觉绘制，`Undo`/`Redo` 仅恢复主选区。 |
| 撤销 / 重做 | `Undo`、`Redo`、`CanUndo`、`CanRedo`、`BreakUndoGroup`、`SetSavePoint`、`AtSavePoint` | 完整支持 | 注意保存点方法名为 `SetSavePoint()`（非 `MarkSavePoint`）。支持历史合并与多选区单步撤销；上限 `maxHistoryEntries=256`、`maxHistoryRunes=256K`（单次大编辑上限 `4M`）。 |
| 键盘输入与快捷键 | `ui.Handlers.Key`、`components.CodeEditorCommandForKey`、`components.TextareaMovementForKey` | 完整支持 | 内置 Tab/Shift+Tab 缩进、注释切换、行上下移动/复制/删除与智能 Home；应用级块快捷键在 `onEditorKey` 中前置拦截。 |
| IME 组合与候选窗定位 | `window.TextInput`、`window.TextEvent`、`internal/platform/darwin/native.m` (`NSTextInputClient`)、`CodeEditor.CaretBounds` | 部分支持 | 支持 `setMarkedText` / `insertText` / `unmarkText` / `CancelComposition` 与空 mark 自动提交。**缺口**：`firstRectForCharacterRange` 使用光标矩形 `_textCaretFrame` 而非逐子句精确坐标；无多段下划线样式区分；开始组合时 `SetMarkedText` 会清除副光标。 |
| 语法高亮与装饰 | `CodeEditorSnapshot.HighlightLine`、`CodeEditorRun`、`Marks`、`CurrentMark`、`CodeEditorDecorations` | 完整支持 | `HighlightLine` 直接传入零基逻辑行号 `lineIndex`，完美契合单文档多语言块；`GutterBars` 可实现块左侧活动/非活动色条。**限制**：单行超 `10,000` 字节跳过高亮。 |
| 行号与侧边栏 (Gutter) | `CodeEditorSnapshot.LineNumbers`、`FoldGutter`、`MarkerGutter`、`CodeEditorGutter` | 完整支持 | 支持自定义 lane 布局、行号缓存、当前行高亮，并通过 `Parts()` 分配独立点击命中 ID。 |
| 代码折叠 | `CodeEditorSnapshot.FoldedLines`、`FoldMarkers`、`CodeEditorFoldState` | 部分支持 | 支持块折叠与代码折叠、行内 `...` 徽标与编辑后行号漂移补偿。**性能缺陷**：`components/code_editor_layout.go` 在 `len(editor.folds) > 0` 时 `refit` 直接返回 `false`，实测导致输入延迟劣化 **2.2x ~ 3.5x**。 |
| 查找与替换 | `text/find.Session`、`text/find.Query`、`ui/codeeditor.FindBar` | 完整支持 | 支持大小写敏感、全词匹配、正则表达式、上一个/下一个、替换当前、全部替换（单步撤销）。**限制**：默认匹配收集上限 `DefaultLimit = 10,000`。 |
| 滚动处理 | `CodeEditor.Scroll`、`ScrollY`/`SetScrollY`、`ScrollX`/`SetScrollX`、`ScrollbarID`、`HorizontalScrollbarID`、`Wrap` | 完整支持 | **重要陷阱**：必须显式将 `ScrollbarID` / `HorizontalScrollbarID` 设为非零值（如 `codeeditor.Shown`），否则 `ui/codeeditor.Editor` 不会映射并绘制滚动条。 |
| 剪贴板操作 | `app.ClipboardText`、`app.SetClipboardText`、`TextInput.CopyOverride`、`TextInput.CopyText` | 完整支持 | 多选区模式下通过 `CopyOverride: true` 与 `CopyText` 回调拼接多选区文本，可正常支持 `Cmd+C`/`Cmd+X`。 |
| 拖拽操作 | `app.Config.OnFileDrop` | 缺口 | 仅提供操作系统**文件拖拽**，无内置选区文本拖拽移动与跨应用文本拖拽。本 POC 已在应用层通过 `OffsetAt` + 指针事件实现了**编辑器内选区文本拖拽移动**。 |
| 离屏渲染与截图 | `headless.Open`、`headless.Session.Screenshot` | 完整支持（需构建标签） | macOS 需使用 `-tags vivahead` 启用 Metal 离屏渲染器，否则返回 `headless: no offscreen renderer on this platform`。 |

## 2. 本次 POC 实测中踩到的关键 API 陷阱

1. `ui/codeeditor.Editor.draw()` 不复制 `SelectionRanges` 与 `ExtraCarets`，多光标渲染需手动同步。
2. `ui/codeeditor.Editor.draw()` 仅在 `ScrollbarID` / `HorizontalScrollbarID` 非零时映射滚动条部件 ID。
3. macOS 离屏渲染截图必须加 `-tags vivahead` 构建标签。
4. `text.Editor` 的保存点方法为 `SetSavePoint()` / `AtSavePoint()`。
5. `components.CodeEditor` 在存在任意折叠范围时跳过增量 `refit`，每次按键触发全量行重排。
6. `components.CodeEditorDecorations` 在每帧会完整校验 `GutterBars` 切片（非仅可见行），因此超大文档（>5000 行）需只传入活动块附近的指示条以维持 60fps。
7. **严重上游缺陷（`ui/codeeditor.View` + `interaction.TextInputHit`）**：`ui/codeeditor.View` 外层 `Slot` 的 `Role` 被设为 `gfx.RoleTextField`（无 `Placement`、不透明 `TextColor`、`HideNativeOverlays=false`），而 `internal/interaction/text.go` 的 `TextInputHit` 从前向后遍历 `canvas.hits`，抢先返回了外层命中，同时引发**鼠标点击/拖动定位错位**与**IME 组合态白色单行文字覆盖层重叠**两大故障。改用 `codeeditor.CanvasView`（保持外层 `Role: gfx.RoleGroup`）即可零侵入彻底绕过。
8. **全局快捷键分流（`app.Config.OnShortcut`）**：`Cmd+F` / `Cmd+D` / `Cmd+Shift+L` / `Alt+B` / `Cmd+S` 等应用级组合键需通过 `app.Config.OnShortcut` 前置路由，且仅对应用接管的组合键返回 `Handled: true`，以确保 `Cmd+C/V/X/Z/A` 继续由原生文本系统处理。
