# IME 与 Unicode 验证报告

本报告基于三类真实证据编制：
1. Viva macOS 平台实现源码审查（`internal/platform/darwin/native.m` 的 `NSTextInputClient` 与 `text/editor.go`）。
2. 自动化测试验证（`internal/vivaadapter/ime_test.go`，全部通过）。
3. macOS Metal 离屏渲染截图视觉核查（[05-cjk-unicode-ime.png](file:///Users/zln/Projects/left56/znote/docs/screenshots/05-cjk-unicode-ime.png)）。

> **诚实声明**：本报告明确区分“已通过源码与自动化测试验证”的项与“必须由人工使用 macOS 系统拼音输入法在真实桌面窗口中交互验收”的项。未经过真人输入法交互的视觉体验不标记为“完全通过”。

## 1. 10 项需求场景验证矩阵

| # | 验证场景 | 自动化/源码结果 | 截图/实测证据 | 真人交互待验收项 |
| --- | --- | :---: | --- | --- |
| 1 | 中文拼音组合态 | 通过 | `TestIMECompositionPositioningAndCommit` 验证 `Compose("nihao")` 正确维护 `Composition()=[0:5]` 且 `CommittedString()` 不含未提交拼音。 | 系统拼音输入法实时输入时是否出现闪烁或吞键。 |
| 2 | 候选词窗口定位 | 部分通过 | `CodeEditor.CaretBounds()` 返回正确窗口矩形；源码审查确认 `native.m` `firstRectForCharacterRange:` 直接返回光标框 `_textCaretFrame`。 | **需人工确认**：在多行滚动、窗口底部、软换行折行处候选窗是否紧贴光标且不遮挡文字。 |
| 3 | 提交组合文本 | 通过 | `TestIMECompositionPositioningAndCommit` 验证 `Type("你好")` 结束组合并写入文档，单次 `Undo()` 完整回退。 | 空格选词、数字键选词、回车提交英文原串。 |
| 4 | 组合期间替换已选文本 | 通过 | `TestIMEReplaceSelectionAndCancel` 验证选中 `"hello"` -> `SetMarkedText("zhong")` -> `CancelComposition()` 无损还原 `"hello"`，再次组合并提交 `"中"` 正确。 | 真实输入法下按 `Esc` 取消组合是否可靠还原选中内容。 |
| 5 | 组合期间移动光标 | 通过 | `TestIMECursorMoveBackspaceDeleteAndEmoji` 验证 `MoveLeft` 会结束组合态。 | 真实拼音输入法内用左右方向键调整待选拼音光标与子句切分。 |
| 6 | Backspace 与 Delete | 通过 | 验证 `DeleteBackward()` 对 ZWJ 序列 `👨‍👩‍👧‍👦` 执行整簇删除（UAX #29）；`DeleteForward()` 正常。源码确认 `native.m` 对空 marked text 会自动调用 `unmarkText`。 | 拼音组合中按退格删光最后一个字母后的后续按键是否正常。 |
| 7 | 多行中文输入 | 通过 | `TestIMEMultilineSupplementaryUnicodeAndMixedMetrics` 验证含中文自动缩进多行输入正确。 | 连续回车换行后立即中文组合输入。 |
| 8 | Emoji 与补充平面字符 | **部分通过（有渲染局限）** | `RuneIndexToUTF16`/`UTF16ToRuneIndex` 对 `你好🚀𠮷` 正确返回 UTF-16 长度 `6` 与边界 `3`。**实测截图问题**：`05-cjk-unicode-ime.png` 中 `👨‍👩‍👧‍👦` 被拆成 4 个独立头像，`🇨🇳` 渲染为黑白 `CN`，Ext-B 字 `𠀀` 显示缺字框（`𠮷`/`𪚥` 正常）。 | 不同等宽字体配置下的宽字符对齐手感。 |
| 9 | 中英混排定位与点击 | 通过 | `CaretBounds()` -> `OffsetAt()` 往返坐标反算有效；等宽双格对齐正确。 | 鼠标拖动选中混排文本时的视觉流畅度。 |
| 10 | 多光标下 IME 行为 | **不支持（已证实限制）** | `TestIMEMultiCursorLimitationDocumented` 证实：`text.Editor.SetMarkedText()` 在进入组合态时会显式调用 `clearSecondary()`，3 个光标退化为 1 个光标。 | 确认此限制是否满足产品预期，或需要上游改进。 |

## 2. 已定位并修复的上游组合态覆盖层 Bug（截图验证）

- **初版问题**：使用 Viva 官方 `ui/codeeditor.View` 时，[05-cjk-unicode-ime.png](file:///Users/zln/Projects/left56/znote/docs/screenshots/05-cjk-unicode-ime.png) 曾出现白色单行文本覆盖层严重遮挡第 16 行 `zhongwen_shuru` 组合下划线，同时鼠标点击/拖动定位也退化为单行比例字体计算。
- **真实根因**：`ui/codeeditor.View` 在 `base/paint.go` 中先发出外层 `RoleTextField` 的 Hit #1（`Placement=nil`、`TextColor=theme.Foreground`、`HideNativeOverlays=false`），而 `internal/interaction/text.go` 的 `TextInputHit` 从前向后遍历 `canvas.hits`，抢先返回了 Hit #1，跳过 `CodeEditor.Paint` 发出的真正 Hit #2（带 `Placement`、`Multiline=true`、透明 `TextColor` 与 `HideNativeOverlays=true`）。
- **修复与验证**：改用 `codeeditor.CanvasView` 并保持外层 `Role: gfx.RoleGroup`，零侵入绕过该缺陷。重新运行 `TestMousePointerPositioningDragAndCollapseSelection`（验证英文行点击、中文混排行点击、跨行拖动选区、选区内单击收起光标）全部通过；重新生成的 [05-cjk-unicode-ime.png](file:///Users/zln/Projects/left56/znote/docs/screenshots/05-cjk-unicode-ime.png) 已确认白色覆盖层彻底消失，组合态下划线显示清晰。

## 3. macOS `NSTextInputClient` 源码审查摘要

- `setMarkedText:selectedRange:replacementRange:`：已处理 `NSAttributedString` 解包、Esc 取消拦截以及空字符串自动 `unmarkText`。
- `firstRectForCharacterRange:actualRange:`：当 `_textPlaced` 为真时直接采用 `_textCaretFrame` 转换为屏幕坐标，不区分 marked 内部子句偏移。
- `validAttributesForMarkedText`：返回 `@[]`，不支持输入法原生多段下划线属性。
- `attributedSubstringForProposedRange:actualRange:`：已实现，支持输入法查询上下文字符。
