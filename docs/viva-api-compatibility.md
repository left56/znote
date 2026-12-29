# Viva UI API 兼容性报告（Phase 1 初版）

本文基于本地已缓存 Viva 源码 `github.com/vivaui/viva v0.7.2-0.20261226015840-9a4a0798f3ae`（Go `1.27.5` / `darwin/arm64`）的实际源码核查与 `cmd/phase1-probe` 原生探针验证编制，所有结论均来源于真实源代码与自动化验证，不依赖文档推测。

## 兼容矩阵

| 能力领域 | Viva 实际包 / 类型 / API | 支持状态 | 适配方式与实测备注 |
| --- | --- | --- | --- |
| 窗口与平台集成 | `ui/desktop.Run`、`app.Config`、`runtime.LockOSThread()` | 完整支持 | macOS 使用原生 Cocoa + Metal；Windows/Linux 架构为 Win32+D3D11 / X11/Wayland+Vulkan（**当前仅在 macOS 验证**）。 |
| 文本编辑与文档状态 | `text.Editor`、`NewEditor`、`String`、`CommittedString`、`Insert`、`Type`、`Paste`、`ReplaceRange`、`SetCode` | 完整支持 | 单文档模型由 `text.Editor` 持有；内部使用 rune 存储与缓存 UTF-8 字符串快照，支持 `ByteOffset`/`RuneIndex` 换算。 |
| 光标与选区 | `Caret`、`Selection`、`SetSelection`、`MoveTo`、`PositionAt`、`MatchBracket` | 完整支持 | 支持正向与反向选区（`anchor`/`caret`），按 UAX #29 grapheme 簇移动与删除。 |
| 多光标 / 多选区 | `text.Editor`: `AddSelection`、`SetSelections`、`SelectionSpansInto`；`components.CodeEditorSnapshot`: `SelectionRanges`、`ExtraCarets` | 部分支持 | **重要陷阱**：`ui/codeeditor.Editor.draw()` 不会自动复制 `SelectionRanges` 与 `ExtraCarets`，需应用层在绘制前手动填充；且 `ExtraCarets` 仅视觉绘制，`Undo`/`Redo` 只恢复主选区。 |
| 撤销 / 重做 | `Undo`、`Redo`、`CanUndo`、`CanRedo`、`BreakUndoGroup`、`MarkSavePoint`、`AtSavePoint` | 完整支持 | 支持输入合并组、多光标单次替换单步撤销；上限 `maxHistoryEntries=256`、`maxHistoryRunes=256K`（单次大替换上限 `4M`）。 |
| 键盘输入与快捷键 | `ui.Handlers.Key`、`components.CodeEditorCommandForKey`、`components.TextareaMovementForKey` | 完整支持 | 涵盖 Tab/Shift+Tab 缩进、注释切换、行上下移动/复制/删除、智能 Home；自定义块快捷键可在 `Key` 回调中拦截。 |
| IME 组合与候选窗定位 | `window.TextInput`、`window.TextEvent`、`internal/platform/darwin/native.m` (`NSTextInputClient`)、`CodeEditor.CaretBounds` | 部分支持 | 基础组合输入、提交、取消、替换选区、退格清空均已实现；**缺口**：`firstRectForCharacterRange` 以光标矩形 `_textCaretFrame` 定位而非逐子句；不支持多段下划线样式区分；开始组合时 `SetMarkedText` 会清除副光标。 |
| 语法高亮与装饰 | `CodeEditorSnapshot.HighlightLine`、`CodeEditorRun`、`Marks`、`CurrentMark`、`MarkLayers`、`CodeEditorDecorations` | 完整支持 | `HighlightLine` 直接传入零基逻辑行号 `lineIndex`，极适合单文档多语言块按行高亮；`CodeEditorDecorations` 支持左侧块竖条 `GutterBars` 与下划线指示器；**限制**：单行超过 `CodeEditorMaxHighlightedLine` (10,000 字节) 会跳过高亮。 |
| 行号与侧边栏 (Gutter) | `CodeEditorSnapshot.LineNumbers`、`FoldGutter`、`MarkerGutter`、`CodeEditorGutter` | 完整支持 | 支持自定义 lane 宽度、当前行高亮、行号数字缓存；通过 `Parts()` 路由点击事件。 |
| 代码折叠 | `CodeEditorSnapshot.FoldedLines`、`FoldMarkers`、`CodeEditorFoldState` | 部分支持 | 支持块与代码折叠、行内 `...` 展开徽标及编辑时行号偏移追踪；**性能陷阱**：`components/code_editor_layout.go` 在 `len(editor.folds) > 0` 时 `refit` 会直接返回 `false`，退化为全量重排。 |
| 查找与替换 | `text/find.Session`、`text/find.Query`、`ui/codeeditor.FindBar` | 完整支持 | 支持区分大小写、全词匹配、正则、上一个/下一个、替换当前、全部替换（单步撤销）；默认匹配数上限 `DefaultLimit = 10,000`。 |
| 滚动处理 | `CodeEditor.Scroll`、`ScrollY`/`SetScrollY`、`ScrollX`/`SetScrollX`、`ScrollbarID`、`HorizontalScrollbarID`、`Wrap` | 完整支持 | **重要陷阱**：`ui/codeeditor.Editor` 仅在 `ScrollbarID` / `HorizontalScrollbarID` 预设非零值（如 `codeeditor.Shown`）时才启用滚动条。 |
| 剪贴板操作 | `app.ClipboardText`、`app.SetClipboardText`、`TextInput.CopyOverride`、`TextInput.CopyText` | 完整支持 | 支持系统纯文本剪贴板、富文本/文件/矩形选区接口，且通过 `CopyOverride` 可在多选区场景自定义复制内容。 |
| 拖拽操作 | `app.Config.OnFileDrop` | 缺口 | Viva 仅支持**文件拖入/拖出**，未内置编辑器选区文本拖拽移动或跨应用文本拖拽。编辑器内选区拖拽需在应用层自研。 |

## Phase 1 验证记录

- 探针路径：[cmd/phase1-probe/main.go](file:///Users/zln/Projects/left56/znote/cmd/phase1-probe/main.go)
- 自动化测试：[cmd/phase1-probe/main_test.go](file:///Users/zln/Projects/left56/znote/cmd/phase1-probe/main_test.go)
- 实测命令：`GOCACHE=/tmp/go-build go test -v ./cmd/phase1-probe` -> **PASS (0.02s)**
- 验证项目：窗口创建、英文输入、中文 IME 组合态与提交、`CaretBounds` 窗口坐标获取、剪贴板 API 写入。
