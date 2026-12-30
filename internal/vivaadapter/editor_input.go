package vivaadapter

import (
	"sort"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/left56/znote/internal/langservice"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/window"
)

// onEditorText 向 Viva 原生文本服务提供当前文档编辑接口。
// 采用 State + OnEvent 接管全部原生文本事件，确保 macOS 桌面端与 headless 会话下的
// Backspace / Delete / 方向键 / Cmd+A / 多光标 / IME 均统一遵守「分块但视为一个大文本」规则。
// - 多选区模式：通过 CopyOverride 拼接各选区文本，并通过 Paste 支持等行分发粘贴；
// - 跨块单选区：通过 CopyOverride 调用 blockengine.ExtractCopyText 补齐起始块语言头；
// - 跨块粘贴：通过 Paste 调用 blockengine.PlanCrossBlockPaste 保留多块结构。
func (a *App) onEditorText(_ window.TextInputContext) *window.TextInput {
	input := &window.TextInput{
		State:              a.displayTextState(false),
		OnEvent:            a.handleDisplayTextEvent,
		HideNativeOverlays: true,
		Paste:              a.handleEditorPaste,
	}
	if a.doc.SelectionCount() > 1 {
		input.CopyOverride = true
		input.CopyText = a.copyMultiSelectionText
		input.CanCut = func() bool {
			for _, s := range a.doc.Selections() {
				if s.Start != s.End {
					return true
				}
			}
			return false
		}
		return input
	}
	if a.doc.SelectionCount() == 1 {
		sel := a.doc.Selection()
		sb := a.doc.ByteOffset(sel.Start)
		eb := a.doc.ByteOffset(sel.End)
		if span, ok := a.ensureProjection().ImageCoveringDocSpan(sb, eb); ok {
			input.CopyOverride = true
			input.CopyText = func() string {
				a.CopyImageAsset(span.Path)
				return a.doc.String()[span.DocStart:span.DocEnd]
			}
			input.CanCut = func() bool { return true }
			return input
		}
	}
	sel := a.doc.Selection()
	if sel.Start != sel.End && a.index != nil {
		sb := a.doc.ByteOffset(sel.Start)
		eb := a.doc.ByteOffset(sel.End)
		if _, cross := blockengine.ExtractCopyText(a.index, sb, eb); cross {
			input.CopyOverride = true
			input.CopyText = a.copySingleOrCrossBlockText
			input.CanCut = func() bool {
				s := a.doc.Selection()
				return s.Start != s.End
			}
		}
	}
	return input
}

// CopyText 返回当前选区（多选区拼接 / 单选区跨块补齐起始块语言头 / 单块原文）的复制文本。
func (a *App) CopyText() string {
	if a.doc.SelectionCount() > 1 {
		return a.copyMultiSelectionText()
	}
	return a.copySingleOrCrossBlockText()
}

func (a *App) copySingleOrCrossBlockText() string {
	sel := a.doc.Selection()
	if sel.Start == sel.End {
		return ""
	}
	sb := a.doc.ByteOffset(sel.Start)
	eb := a.doc.ByteOffset(sel.End)
	if a.index != nil {
		copied, _ := blockengine.ExtractCopyText(a.index, sb, eb)
		return copied
	}
	val := a.doc.String()
	if sb >= 0 && eb <= len(val) && eb > sb {
		return val[sb:eb]
	}
	return ""
}

// PasteText 尝试按多光标等行分发或跨块粘贴处理剪贴板文本；返回 false 表示交由普通粘贴。
func (a *App) PasteText(clipText string) bool {
	return a.handleEditorPaste(clipText)
}

func (a *App) handleEditorPaste(clipText string) bool {
	// 优先处理纯图片或图文混合剪贴板粘贴（存入 assets/ 并插入 Markdown 图片语法）
	if a.PasteImageOrMixed(clipText) {
		return true
	}
	if clipText == "" {
		return false
	}
	if a.doc.SelectionCount() > 1 {
		return a.handleMultiCursorPaste(clipText)
	}
	if a.index == nil {
		return false
	}
	sel := a.doc.Selection()
	sb := a.doc.ByteOffset(sel.Start)
	eb := a.doc.ByteOffset(sel.End)
	rs, re, insertText, caretRel, ok := blockengine.PlanCrossBlockPaste(a.index, sb, eb, clipText)
	if !ok {
		// 空默认块（markdown/text）粘贴代码或数据文本时自动识别并切换块语言
		if a.autoDetectOnPaste && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
			b := a.index.Blocks[a.activeBlock]
			if b.ContentStart == b.ContentEnd && (b.Language == blockengine.LangMarkdown || b.Language == blockengine.LangText) {
				detected := langservice.Detect(clipText)
				if detected != blockengine.LangText && detected != blockengine.LangMarkdown && detected != b.Language {
					a.doc.ReplaceRange(sel, clipText)
					a.markDocumentChanged()
					a.ChangeActiveBlockLanguage(detected)
					a.statusNotice = "已自动识别语言: " + langservice.DisplayName(detected)
					return true
				}
			}
		}
		return false
	}
	a.doc.ReplaceRange(text.Range{Start: a.doc.RuneIndex(rs), End: a.doc.RuneIndex(re)}, insertText)
	caretR := a.doc.RuneIndex(rs + caretRel)
	a.doc.SetSelection(text.Range{Start: caretR, End: caretR})
	a.markDocumentChanged()
	a.statusNotice = "已跨块粘贴"
	return true
}

func (a *App) handleEditorTextEvent(event window.TextEvent) (window.TextState, error) {
	returnState := func(mutated bool) (window.TextState, error) {
		if mutated {
			a.markDocumentChanged()
		} else {
			a.syncDocumentState()
		}
		st := vivaapp.TextStateOf(a.doc)
		st.Redraw = true
		return st, nil
	}

	switch event.Kind {
	case window.TextInsert, window.TextSetMarked, window.TextUnmark, window.TextCancelComposition, window.TextPaste:
		event.Apply(a.doc)
		return returnState(true)

	case window.TextPasteNoText:
		return returnState(false)

	case window.TextSetSelection:
		event.Apply(a.doc)
		// 若单折叠光标落入隐藏的 ∞∞∞<lang> 分隔符行，则吸附至可见正文。
		if a.doc.SelectionCount() == 1 {
			if _, composing := a.doc.Composition(); !composing {
				sel := a.doc.Selection()
				if sel.Start == sel.End {
					caretB := a.doc.ByteOffset(sel.Start)
					if snapped := a.snapOffsetOffDelimiter(caretB, 1); snapped != caretB {
						r := a.doc.RuneIndex(snapped)
						a.doc.SetSelection(text.Range{Start: r, End: r})
					}
				}
			}
		}
		return returnState(false)

	case window.TextCommandEvent:
		_, composing := a.doc.Composition()
		switch event.Command {
		case window.TextSelectAll:
			a.SelectAll()
			st := vivaapp.TextStateOf(a.doc)
			st.Redraw = true
			return st, nil

		case window.TextUndo, window.TextRedo:
			event.Apply(a.doc)
			if a.doc.SelectionCount() == 1 {
				sel := a.doc.Selection()
				if sel.Start == sel.End {
					caretB := a.doc.ByteOffset(sel.Start)
					if snapped := a.snapOffsetOffDelimiter(caretB, 1); snapped != caretB {
						r := a.doc.RuneIndex(snapped)
						a.doc.SetSelection(text.Range{Start: r, End: r})
					}
				}
			}
			return returnState(true)

		case window.TextDeleteBackward:
			if !composing && a.doc.SelectionCount() == 1 {
				sel := a.doc.Selection()
				proj := a.ensureProjection()
				if sel.Start == sel.End {
					caretB := a.doc.ByteOffset(sel.Start)
					if img, ok := proj.ImageAtDocEnd(caretB); ok {
						a.doc.ReplaceRange(text.Range{Start: img.DocStartRune, End: img.DocEndRune}, "")
						a.ClearSelectedImage()
						a.statusNotice = "已删除内联图片"
						return returnState(true)
					}
				} else {
					sb, eb := a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)
					if img, ok := proj.ImageCoveringDocSpan(sb, eb); ok {
						a.doc.ReplaceRange(text.Range{Start: img.DocStartRune, End: img.DocEndRune}, "")
						a.ClearSelectedImage()
						a.statusNotice = "已删除内联图片"
						return returnState(true)
					}
				}
			}
			if !composing && a.doc.SelectionCount() == 1 && a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
				sel := a.doc.Selection()
				if sel.Start == sel.End {
					b := a.index.Blocks[a.activeBlock]
					caretB := a.doc.ByteOffset(sel.Start)
					if caretB == b.ContentStart {
						if a.activeBlock > 0 && b.ContentStart == b.ContentEnd {
							a.DeleteActiveBlock()
							a.statusNotice = "已删除空块并返回上一块"
							return returnState(false)
						}
						if b.HasDelimiter {
							return returnState(false)
						}
					}
				}
			}
			event.Apply(a.doc)
			return returnState(true)

		case window.TextDeleteWordBackward, window.TextDeleteToLineStart:
			if !composing && a.doc.SelectionCount() == 1 && a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
				sel := a.doc.Selection()
				if sel.Start == sel.End {
					b := a.index.Blocks[a.activeBlock]
					caretB := a.doc.ByteOffset(sel.Start)
					if b.HasDelimiter && caretB == b.ContentStart {
						return returnState(false)
					}
					if b.HasDelimiter && caretB > b.ContentStart && editorcore.PositionAt(a.doc.String(), caretB).Line == b.ContentStartLine {
						if event.Command == window.TextDeleteToLineStart {
							sr := a.doc.RuneIndex(b.ContentStart)
							a.doc.ReplaceRange(text.Range{Start: sr, End: sel.Start}, "")
							a.doc.SetSelection(text.Range{Start: sr, End: sr})
							return returnState(true)
						}
						oldSel := sel
						a.doc.MoveWord(false, false)
						targetB := max(b.ContentStart, a.doc.ByteOffset(a.doc.Caret()))
						a.doc.SetSelection(oldSel)
						if targetB < caretB {
							sr := a.doc.RuneIndex(targetB)
							a.doc.ReplaceRange(text.Range{Start: sr, End: sel.Start}, "")
							a.doc.SetSelection(text.Range{Start: sr, End: sr})
							return returnState(true)
						}
						return returnState(false)
					}
				}
			}
			event.Apply(a.doc)
			return returnState(true)

		case window.TextDeleteForward, window.TextDeleteWordForward, window.TextDeleteToLineEnd:
			if !composing && event.Command == window.TextDeleteForward && a.doc.SelectionCount() == 1 {
				sel := a.doc.Selection()
				proj := a.ensureProjection()
				if sel.Start == sel.End {
					caretB := a.doc.ByteOffset(sel.Start)
					if img, ok := proj.ImageAtDocStart(caretB); ok {
						a.doc.ReplaceRange(text.Range{Start: img.DocStartRune, End: img.DocEndRune}, "")
						a.ClearSelectedImage()
						a.statusNotice = "已删除内联图片"
						return returnState(true)
					}
				}
			}
			if !composing && a.doc.SelectionCount() == 1 && a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
				sel := a.doc.Selection()
				if sel.Start == sel.End {
					b := a.index.Blocks[a.activeBlock]
					caretB := a.doc.ByteOffset(sel.Start)
					hasNext := a.activeBlock+1 < len(a.index.Blocks)
					if hasNext && caretB == b.ContentEnd {
						return returnState(false)
					}
					if hasNext && caretB < b.ContentEnd && editorcore.PositionAt(a.doc.String(), caretB).Line == b.EndLine {
						if event.Command == window.TextDeleteToLineEnd {
							er := a.doc.RuneIndex(b.ContentEnd)
							a.doc.ReplaceRange(text.Range{Start: sel.Start, End: er}, "")
							a.doc.SetSelection(text.Range{Start: sel.Start, End: sel.Start})
							return returnState(true)
						}
						if event.Command == window.TextDeleteWordForward {
							oldSel := sel
							a.doc.MoveWord(true, false)
							targetB := min(b.ContentEnd, a.doc.ByteOffset(a.doc.Caret()))
							a.doc.SetSelection(oldSel)
							if targetB > caretB {
								er := a.doc.RuneIndex(targetB)
								a.doc.ReplaceRange(text.Range{Start: sel.Start, End: er}, "")
								a.doc.SetSelection(text.Range{Start: sel.Start, End: sel.Start})
								return returnState(true)
							}
							return returnState(false)
						}
					}
				}
			}
			event.Apply(a.doc)
			return returnState(true)

		case window.TextMoveLeft, window.TextMoveLeftAndModifySelection, window.TextMoveWordLeft, window.TextMoveWordLeftAndModifySelection:
			extend := event.Command == window.TextMoveLeftAndModifySelection || event.Command == window.TextMoveWordLeftAndModifySelection
			if !composing && a.doc.SelectionCount() > 1 && (event.Command == window.TextMoveLeft || event.Command == window.TextMoveLeftAndModifySelection) {
				editorcore.MoveAllSelectionsHorizontal(a.backend, -1, extend)
				return returnState(false)
			}
			if !composing && a.doc.SelectionCount() == 1 {
				caretB := a.doc.ByteOffset(a.doc.Caret())
				if img, ok := a.ensureProjection().ImageAtDocEnd(caretB); ok {
					a.doc.MoveTo(img.DocStartRune, extend)
					a.ClearSelectedImage()
					return returnState(false)
				}
			}
			event.Apply(a.doc)
			caretB := a.doc.ByteOffset(a.doc.Caret())
			if snapped := a.snapOffsetOffDelimiter(caretB, -1); snapped != caretB {
				a.doc.MoveTo(a.doc.RuneIndex(snapped), extend)
			}
			a.ClearSelectedImage()
			return returnState(false)

		case window.TextMoveRight, window.TextMoveRightAndModifySelection, window.TextMoveWordRight, window.TextMoveWordRightAndModifySelection:
			extend := event.Command == window.TextMoveRightAndModifySelection || event.Command == window.TextMoveWordRightAndModifySelection
			if !composing && a.doc.SelectionCount() > 1 && (event.Command == window.TextMoveRight || event.Command == window.TextMoveRightAndModifySelection) {
				editorcore.MoveAllSelectionsHorizontal(a.backend, 1, extend)
				return returnState(false)
			}
			if !composing && a.doc.SelectionCount() == 1 {
				caretB := a.doc.ByteOffset(a.doc.Caret())
				if img, ok := a.ensureProjection().ImageAtDocStart(caretB); ok {
					a.doc.MoveTo(img.DocEndRune, extend)
					a.ClearSelectedImage()
					return returnState(false)
				}
			}
			event.Apply(a.doc)
			caretB := a.doc.ByteOffset(a.doc.Caret())
			if snapped := a.snapOffsetOffDelimiter(caretB, 1); snapped != caretB {
				a.doc.MoveTo(a.doc.RuneIndex(snapped), extend)
			}
			a.ClearSelectedImage()
			return returnState(false)

		case window.TextMoveLineStart, window.TextMoveLineStartAndModifySelection:
			extend := event.Command == window.TextMoveLineStartAndModifySelection
			if !composing && a.doc.SelectionCount() > 1 {
				editorcore.MoveAllSelectionsLineBoundary(a.backend, false, extend)
				return returnState(false)
			}
			event.Apply(a.doc)
			return returnState(false)

		case window.TextMoveLineEnd, window.TextMoveLineEndAndModifySelection:
			extend := event.Command == window.TextMoveLineEndAndModifySelection
			if !composing && a.doc.SelectionCount() > 1 {
				editorcore.MoveAllSelectionsLineBoundary(a.backend, true, extend)
				return returnState(false)
			}
			event.Apply(a.doc)
			return returnState(false)

		case window.TextMoveDocumentStart, window.TextMoveDocumentStartAndModifySelection:
			extend := event.Command == window.TextMoveDocumentStartAndModifySelection
			if !extend && !composing {
				a.NavigateBlock(-1)
				return returnState(false)
			}
			event.Apply(a.doc)
			if a.index != nil && len(a.index.Blocks) > 0 && a.index.Blocks[0].HasDelimiter {
				b0 := a.index.Blocks[0]
				caretB := a.doc.ByteOffset(a.doc.Caret())
				if caretB < b0.ContentStart {
					a.doc.MoveTo(a.doc.RuneIndex(b0.ContentStart), extend)
				}
			}
			return returnState(false)

		case window.TextMoveDocumentEnd, window.TextMoveDocumentEndAndModifySelection:
			extend := event.Command == window.TextMoveDocumentEndAndModifySelection
			if !extend && !composing {
				a.NavigateBlock(1)
				return returnState(false)
			}
			event.Apply(a.doc)
			return returnState(false)

		case window.TextInsertNewline, window.TextInsertLineBreak:
			if !composing && a.doc.SelectionCount() > 1 {
				a.doc.Insert("\n")
				return returnState(true)
			}
			event.Apply(a.doc)
			return returnState(true)

		case window.TextInsertTab:
			if !composing && a.doc.SelectionCount() > 1 {
				opts, _ := a.doc.Code()
				unit := "\t"
				if !opts.HardTabs {
					w := opts.TabWidth
					if w <= 0 {
						w = 4
					}
					unit = strings.Repeat(" ", w)
				}
				a.doc.Insert(unit)
				return returnState(true)
			}
			mutated := a.applyBlockScopedCodeCommand(components.CodeEditorInsertTab)
			return returnState(mutated)

		default:
			event.Apply(a.doc)
			return returnState(false)
		}
	}

	return returnState(false)
}

// handleMultiCursorPaste 当剪贴板行数恰好等于光标数量时，按行一一分发粘贴到各个光标处（单步撤销）。
func (a *App) handleMultiCursorPaste(clipText string) bool {
	if a.doc.SelectionCount() <= 1 || clipText == "" {
		return false
	}
	lines := strings.Split(strings.ReplaceAll(clipText, "\r\n", "\n"), "\n")
	sels := a.doc.Selections()
	if len(lines) != len(sels) {
		return false
	}
	repls := make([]text.Replacement, len(sels))
	for i, s := range sels {
		repls[i] = text.Replacement{
			Range: s,
			Text:  lines[i],
		}
	}
	if err := a.doc.ReplaceRangesWith(repls, text.ReplaceRangesOptions{}); err != nil {
		return false
	}
	// 计算替换后的多光标位置并恢复。
	newSels := make([]text.Range, len(sels))
	shift := 0
	for i, s := range sels {
		insRunes := len([]rune(lines[i]))
		pos := s.Start + shift + insRunes
		newSels[i] = text.Range{Start: pos, End: pos}
		shift += insRunes - (s.End - s.Start)
	}
	a.doc.SetSelections(newSels, len(newSels)-1)
	a.markDocumentChanged()
	return true
}

func (a *App) copyMultiSelectionText() string {
	val := a.doc.String()
	sels := a.doc.Selections()
	var parts []string
	for _, s := range sels {
		if s.Start == s.End {
			continue
		}
		sb := a.doc.ByteOffset(s.Start)
		eb := a.doc.ByteOffset(s.End)
		if sb >= 0 && eb <= len(val) && eb > sb {
			parts = append(parts, val[sb:eb])
		}
	}
	return strings.Join(parts, "\n")
}

// OnShortcut 供 app.Config.OnShortcut 接入，确保 macOS 下 Cmd+字母 组合键能可靠到达应用层。
// 仅对本应用明确认领的快捷键返回 Handled=true，其余一律放行给原生文本系统（如 Cmd+C/V/X/Z/A）。
func (a *App) OnShortcut(event gfx.KeyEvent) gfx.EventResult {
	if event.Release {
		return gfx.EventResult{}
	}
	primary := event.Modifiers&(gfx.ModifierMeta|gfx.ModifierControl) != 0
	shift := event.Modifiers&gfx.ModifierShift != 0
	alt := event.Modifiers&gfx.ModifierAlt != 0
	lower := strings.ToLower(event.Text)

	// 弹窗打开时：仅响应切出/关闭命令，其余键放行给弹窗内 TextField 输入
	if a.activeModal != ModalNone {
		if event.Key == gfx.KeyEscape {
			a.CloseModal()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if primary && shift && !alt && lower == "p" {
			a.OpenModal(ModalCommandPalette)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if primary && !shift && !alt && lower == "p" {
			a.OpenModal(ModalBufferPicker)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}

	// macOS 原生桥（native.m）会把 Command+Enter / Command+Shift+Enter / Command+Option+Enter
	// 等命名键组合直接派发给 OnShortcut（Key=gfx.KeyEnter, Text=""），优先委托给 OnGlobalKey。
	if event.Key != gfx.KeyUnknown {
		if res := a.OnGlobalKey(event); res.Handled {
			return res
		}
	}

	// Heynote 全局字符快捷键
	if primary && shift && !alt && lower == "p" {
		a.OpenModal(ModalCommandPalette)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "p" {
		a.OpenModal(ModalBufferPicker)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "l" {
		a.OpenModal(ModalLanguagePicker)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "," {
		a.OpenModal(ModalSettings)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !alt && (lower == "=" || lower == "+") {
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx + 40)
		} else {
			a.ZoomFont(1)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "-" {
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx - 40)
		} else {
			a.ZoomFont(-1)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "0" {
		if info, ok := a.SelectedImage(); ok {
			resetW := clampInt(info.OrigW, 120, 320)
			if info.OrigW > 0 {
				resetW = clampInt(info.OrigW, 48, 680)
			}
			a.ResizeSelectedImage(resetW)
		} else {
			a.ResetFontSize()
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && shift && !alt && lower == "x" {
		a.ToggleMarkdownCheckboxActive()
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "n" {
		a.CreateBuffer("")
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "w" {
		if a.workspace != nil && len(a.OpenTabs()) > 1 {
			if cur, ok := a.workspace.ActiveBuffer(); ok {
				a.CloseTab(cur.ID)
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}
		return gfx.EventResult{}
	}
	if primary && !shift && !alt && lower == "s" {
		a.OpenModal(ModalMoveBlock)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && shift && !alt && lower == "s" {
		_ = a.SaveNow()
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "c" {
		return gfx.EventResult{}
	}
	if primary && shift && !alt && lower == "c" {
		if a.CopySelectedImagePNG() {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}

	// 查找与替换（Cmd+F / Cmd+Opt+F / Cmd+Shift+F 全局跨缓冲区搜索 / Alt+B 切换范围）
	if primary && shift && !alt && lower == "f" {
		a.SetShowSidebar(true)
		a.SetSidebarTab(SidebarTabSearch)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && !shift && !alt && lower == "f" {
		a.openFindBar(false)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if event.Modifiers&gfx.ModifierMeta != 0 && alt && !shift && (lower == "f" || event.Text == "ƒ") {
		a.openFindBar(true)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if alt && !primary && !shift && (lower == "b" || event.Text == "∫") && a.showFind {
		if a.findScope == FindScopeCurrentBlock {
			a.SetFindScope(FindScopeAllBlocks)
		} else {
			a.SetFindScope(FindScopeCurrentBlock)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}

	// 多行编辑快捷键（Cmd+D / Cmd+Shift+L / Alt+Shift+I）
	if primary && !alt && !shift && lower == "d" {
		scopeS, scopeE := a.activeBlockByteBounds()
		if editorcore.AddNextOccurrenceInRange(a.backend, scopeS, scopeE, true) {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}
	if primary && shift && !alt && lower == "l" {
		scopeS, scopeE := a.activeBlockByteBounds()
		if n := editorcore.AddAllOccurrencesInRange(a.backend, scopeS, scopeE); n > 0 {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}
	if alt && shift && !primary && (lower == "i" || event.Text == "ˆ") {
		if editorcore.SplitSelectionIntoLineCursors(a.backend) {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}

	// 两阶段全选（Cmd+A / Ctrl+A）：仅在编辑器焦点（或查找栏关闭）时生效，避免拦截查找框全选
	if primary && !alt && !shift && lower == "a" {
		if !a.showFind || a.editorFocused {
			if a.SelectAll() {
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}
		return gfx.EventResult{}
	}

	// 侧栏 / 诊断 / 格式化
	if primary && !alt && !shift && lower == "b" {
		a.showSidebar = !a.showSidebar
		a.scheduleAutosave()
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if primary && shift && !alt && lower == "b" {
		a.showDiagnostics = !a.showDiagnostics
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	if (primary || alt) && shift && !(primary && alt) && (lower == "f" || event.Text == "Ï") {
		a.FormatActiveBlock()
		return gfx.EventResult{Handled: true, Repaint: true}
	}

	// 代码编辑字符快捷键（Cmd+/、Cmd+[、Cmd+]、Cmd+Shift+K），限制在当前激活块内
	if cmd, ok := components.CodeEditorCommandForKey(event); ok && a.applyBlockScopedCodeCommand(cmd) {
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

// applyBlockScopedCodeCommand 执行 Viva 内置代码编辑命令，并确保不会越过或破坏块分隔符行。
func (a *App) applyBlockScopedCodeCommand(cmd components.CodeEditorCommand) bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		if cmd.Apply(a.doc) {
			a.markDocumentChanged()
			return true
		}
		return false
	}
	b := a.index.Blocks[a.activeBlock]
	val := a.doc.String()
	sel := a.doc.Selection()
	sb, eb := a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)
	if eb < sb {
		sb, eb = eb, sb
	}
	startLine := editorcore.PositionAt(val, sb).Line
	endCheckB := eb
	if eb > sb && eb <= len(val) && val[eb-1] == '\n' {
		endCheckB = eb - 1
	}
	endLine := editorcore.PositionAt(val, endCheckB).Line

	switch cmd {
	case components.CodeEditorMoveLinesUp:
		if startLine <= b.ContentStartLine {
			return true
		}
	case components.CodeEditorMoveLinesDown:
		if endLine >= b.EndLine {
			return true
		}
	case components.CodeEditorDeleteLines:
		// 若选区覆盖分隔符行或当前块仅有一行，改为清空该行正文，不删除分隔符与块边界。
		if a.doc.SelectionCount() == 1 && (startLine < b.ContentStartLine || endLine > b.EndLine || b.ContentStartLine == b.EndLine) {
			ls, le := editorcore.LineByteRange(val, max(startLine, b.ContentStartLine))
			if ls < b.ContentStart {
				ls = b.ContentStart
			}
			if le > b.ContentEnd {
				le = b.ContentEnd
			}
			if le > ls {
				sr, er := a.doc.RuneIndex(ls), a.doc.RuneIndex(le)
				a.doc.ReplaceRange(text.Range{Start: sr, End: er}, "")
				a.doc.SetSelection(text.Range{Start: sr, End: sr})
				a.markDocumentChanged()
			}
			return true
		}
	case components.CodeEditorToggleComment,
		components.CodeEditorIndent,
		components.CodeEditorOutdent,
		components.CodeEditorInsertTab,
		components.CodeEditorDuplicateLinesUp,
		components.CodeEditorDuplicateLinesDown:
		if a.doc.SelectionCount() == 1 && (sb < b.ContentStart || eb > b.ContentEnd) {
			cs := max(sb, b.ContentStart)
			ce := min(eb, b.ContentEnd)
			if ce < cs {
				cs, ce = b.ContentStart, b.ContentStart
			}
			a.doc.SetSelection(text.Range{Start: a.doc.RuneIndex(cs), End: a.doc.RuneIndex(ce)})
		}
	}

	if cmd.Apply(a.doc) {
		a.markDocumentChanged()
		return true
	}
	return false
}

func (a *App) activeBlockByteBounds() (start, end int) {
	if a.index == nil || len(a.index.Blocks) == 0 || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return 0, len(a.doc.String())
	}
	b := a.index.Blocks[a.activeBlock]
	return b.ContentStart, b.ContentEnd
}

// OnGlobalKey 供 app.Config.OnKey 接入，处理弹窗导航以及完整 Heynote 块创建/拆分/跳转/多光标快捷键。
func (a *App) OnGlobalKey(event gfx.KeyEvent) gfx.EventResult {
	if event.Release {
		return gfx.EventResult{}
	}
	if a.activeModal != ModalNone {
		if a.handleModalKey(event) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{}
	}

	primary := event.Modifiers&(gfx.ModifierMeta|gfx.ModifierControl) != 0
	meta := event.Modifiers&gfx.ModifierMeta != 0
	ctrl := event.Modifiers&gfx.ModifierControl != 0
	shift := event.Modifiers&gfx.ModifierShift != 0
	alt := event.Modifiers&gfx.ModifierAlt != 0

	// 在编辑区（或 Markdown 渲染态）均有效的 Heynote 块级快捷键
	switch {
	case primary && alt && !shift && event.Key == gfx.KeyEnter:
		a.SplitActiveBlockAtCaret()
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && shift && !alt && event.Key == gfx.KeyEnter:
		a.CreateBlockAtEnd(blockengine.DefaultLanguage)
		return gfx.EventResult{Handled: true, Repaint: true}
	case alt && shift && !primary && event.Key == gfx.KeyEnter:
		a.CreateBlockAtStart(blockengine.DefaultLanguage)
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && !alt && !shift && event.Key == gfx.KeyEnter:
		a.CreateBlockAfterActive(blockengine.DefaultLanguage)
		return gfx.EventResult{Handled: true, Repaint: true}
	case alt && !primary && !shift && event.Key == gfx.KeyEnter:
		a.CreateBlockBeforeActive(blockengine.DefaultLanguage)
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && shift && event.Key == gfx.KeyBackspace:
		a.DeleteActiveBlock()
		return gfx.EventResult{Handled: true, Repaint: true}
	case (meta && !alt && !shift && event.Key == gfx.KeyUp) || (ctrl && alt && event.Key == gfx.KeyUp):
		a.NavigateBlock(-1)
		return gfx.EventResult{Handled: true, Repaint: true}
	case (meta && !alt && !shift && event.Key == gfx.KeyDown) || (ctrl && alt && event.Key == gfx.KeyDown):
		a.NavigateBlock(1)
		return gfx.EventResult{Handled: true, Repaint: true}
	case (primary && alt && !shift && event.Key == gfx.KeyUp) || (ctrl && shift && !alt && event.Key == gfx.KeyUp):
		if a.AddCursorVertical(true) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case (primary && alt && !shift && event.Key == gfx.KeyDown) || (ctrl && shift && !alt && event.Key == gfx.KeyDown):
		if a.AddCursorVertical(false) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case !primary && alt && shift && event.Key == gfx.KeyUp:
		if a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesUp) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case !primary && alt && shift && event.Key == gfx.KeyDown:
		if a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesDown) {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	return gfx.EventResult{}
}

// onEditorKey 统一处理编辑器快捷键、多光标、块导航、查找栏快捷键与移动键。
func (a *App) onEditorKey(event gfx.KeyEvent) gfx.EventResult {
	if event.Release {
		return gfx.EventResult{}
	}

	primary := event.Modifiers&(gfx.ModifierMeta|gfx.ModifierControl) != 0
	shift := event.Modifiers&gfx.ModifierShift != 0
	alt := event.Modifiers&gfx.ModifierAlt != 0

	// 字符类快捷键复用 OnShortcut（兼容无独立 OnShortcut 通道的测试驱动）
	if event.Text != "" {
		if res := a.OnShortcut(event); res.Handled {
			return res
		}
	}

	// 查找栏 F3 / Shift+F3 步进
	if cmd, ok := components.FindBarCommandForKey(event, false); ok {
		switch cmd {
		case components.FindBarNext:
			a.findStep(true)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarPrevious:
			a.findStep(false)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	// 复用 OnGlobalKey 处理完整 Heynote 块创建/拆分/跳转/多光标快捷键
	if res := a.OnGlobalKey(event); res.Handled {
		return res
	}

	if event.Key == gfx.KeyEscape {
		if a.doc.ClearSecondarySelections() {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if a.selectedImgEnd > a.selectedImgStart {
			a.ClearSelectedImage()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if a.showFind {
			a.showFind = false
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	// 多光标模式下拦截 Enter/Tab/Left/Right/Home/End，避免 text.Editor 退化为单光标
	if a.doc.SelectionCount() > 1 {
		if _, composing := a.doc.Composition(); !composing {
			switch event.Key {
			case gfx.KeyEnter:
				a.doc.Insert("\n")
				a.markDocumentChanged()
				return gfx.EventResult{Handled: true, Repaint: true}
			case gfx.KeyTab:
				if !primary && !alt {
					opts, _ := a.doc.Code()
					unit := "\t"
					if !opts.HardTabs {
						w := opts.TabWidth
						if w <= 0 {
							w = 4
						}
						unit = strings.Repeat(" ", w)
					}
					a.doc.Insert(unit)
					a.markDocumentChanged()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			case gfx.KeyLeft:
				if !primary && !alt && editorcore.MoveAllSelectionsHorizontal(a.backend, -1, shift) {
					a.syncDocumentState()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			case gfx.KeyRight:
				if !primary && !alt && editorcore.MoveAllSelectionsHorizontal(a.backend, 1, shift) {
					a.syncDocumentState()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			case gfx.KeyHome:
				if editorcore.MoveAllSelectionsLineBoundary(a.backend, false, shift) {
					a.syncDocumentState()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			case gfx.KeyEnd:
				if editorcore.MoveAllSelectionsLineBoundary(a.backend, true, shift) {
					a.syncDocumentState()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			}
		}
	}

	// 单光标下：
	// - 在块正文首字节按 Backspace 时，若当前非首块且正文已清空，则删除当前块并将光标移到上一块末尾；
	//   否则拦截防止误删隐藏的 ∞∞∞<lang> 分隔符行。
	// - 在块正文末字节按 Delete 时，若后面仍有下一块，则拦截防止吃掉分隔符前换行符。
	if !primary && !alt && !shift && a.doc.SelectionCount() == 1 {
		if _, composing := a.doc.Composition(); !composing {
			sel := a.doc.Selection()
			if sel.Start == sel.End && a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
				b := a.index.Blocks[a.activeBlock]
				caretB := a.doc.ByteOffset(sel.Start)
				if event.Key == gfx.KeyBackspace {
					if img, ok := a.ensureProjection().ImageAtDocEnd(caretB); ok {
						a.doc.ReplaceRange(text.Range{Start: img.DocStartRune, End: img.DocEndRune}, "")
						a.ClearSelectedImage()
						a.markDocumentChanged()
						a.statusNotice = "已删除内联图片"
						return gfx.EventResult{Handled: true, Repaint: true}
					}
				}
				if event.Key == gfx.KeyDelete {
					if img, ok := a.ensureProjection().ImageAtDocStart(caretB); ok {
						a.doc.ReplaceRange(text.Range{Start: img.DocStartRune, End: img.DocEndRune}, "")
						a.ClearSelectedImage()
						a.markDocumentChanged()
						a.statusNotice = "已删除内联图片"
						return gfx.EventResult{Handled: true, Repaint: true}
					}
				}
				if event.Key == gfx.KeyBackspace && caretB == b.ContentStart {
					if a.activeBlock > 0 && b.ContentStart == b.ContentEnd {
						a.DeleteActiveBlock()
						a.statusNotice = "已删除空块并返回上一块"
						return gfx.EventResult{Handled: true, Repaint: true}
					}
					if b.HasDelimiter {
						return gfx.EventResult{Handled: true, Repaint: false}
					}
				}
				if event.Key == gfx.KeyDelete && caretB == b.ContentEnd && a.activeBlock+1 < len(a.index.Blocks) {
					return gfx.EventResult{Handled: true, Repaint: false}
				}
			}
		}
	}

	// 复用 Viva 内置代码编辑命令（Tab 缩进、注释、行移动/复制/删除），并限制在当前块内
	if cmd, ok := components.CodeEditorCommandForKey(event); ok && a.applyBlockScopedCodeCommand(cmd) {
		return gfx.EventResult{Handled: true, Repaint: true}
	}

	// 复用 Viva 网格移动键（上下行、翻页、智能行首/行尾），在无空行显示投影上计算后映射回文档偏移
	move, extend := components.TextareaMovementForKey(event.Key, event.Modifiers)
	if move == components.TextareaMoveNone {
		return gfx.EventResult{}
	}
	proj := a.ensureProjection()
	dispCaret := proj.DocByteToDisp(a.doc.ByteOffset(a.doc.Caret()))
	dispTo := a.code.Move(proj.Text, dispCaret, move)
	if move == components.TextareaMoveUp || move == components.TextareaMoveDown {
		for guard := 0; guard < 40 && len(proj.SpacerLines) > 0; guard++ {
			dl := editorcore.PositionAt(proj.Text, dispTo).Line
			if !proj.SpacerLines[dl] {
				break
			}
			next := a.code.Move(proj.Text, dispTo, move)
			if next == dispTo {
				break
			}
			dispTo = next
		}
	}
	to := proj.DispByteToDoc(dispTo)
	dir := 1
	if move == components.TextareaMoveUp || move == components.TextareaMovePageUp {
		dir = -1
	}
	to = a.snapOffsetOffDelimiter(to, dir)
	a.doc.MoveTo(a.doc.RuneIndex(to), extend)
	a.syncDocumentState()
	return gfx.EventResult{Handled: true, Repaint: true}
}

// snapOffsetOffDelimiter 防止光标停留在隐藏的 ∞∞∞<lang> 分隔符行上。
func (a *App) snapOffsetOffDelimiter(byteOffset int, preferDir int) int {
	if a.index == nil || len(a.index.Blocks) == 0 {
		return byteOffset
	}
	val := a.doc.String()
	pos := editorcore.PositionAt(val, byteOffset)
	b, isDelim := a.index.IsDelimiterLine(pos.Line)
	if !isDelim || b == nil {
		return byteOffset
	}
	if preferDir < 0 && pos.Line > 0 {
		_, prevEnd := editorcore.LineByteRange(val, pos.Line-1)
		return prevEnd
	}
	if b.ContentStart <= len(val) {
		return b.ContentStart
	}
	return byteOffset
}

func rectContains(r gfx.Rect, x, y float32) bool {
	return x >= r.X && x <= r.X+r.Width && y >= r.Y && y <= r.Y+r.Height
}

// handleOverlayButtonHit 优先拦截绘制在编辑器画布上的悬浮控制条、缩放锚点、内联图片、Math 胶囊与颜色色块。
func (a *App) handleOverlayButtonHit(event gfx.PointerEvent) gfx.EventResult {
	// 1. 选中图片的右下角缩放锚点
	if h, ok := a.imageHandleByID[event.Target]; ok {
		a.beginImageResize(h, event.X)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	for _, img := range a.renderedImages {
		if img.selected && rectContains(img.handleRect, event.X, event.Y) {
			a.beginImageResize(img, event.X)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	// 2. 选中图片的悬浮工具条按钮（- / + / 1:1 / 复制）
	if ah, ok := a.imageActionByID[event.Target]; ok {
		a.execImageToolbarAction(ah)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	for _, ah := range a.imageActions {
		if rectContains(ah.rect, event.X, event.Y) {
			a.execImageToolbarAction(ah)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	// 3. 任意内联图片点击 -> 选中该图片
	if img, ok := a.renderedImageByID[event.Target]; ok {
		a.SelectImageAtDocStart(img.docStart)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	for _, img := range a.renderedImages {
		if rectContains(img.rect, event.X, event.Y) {
			a.SelectImageAtDocStart(img.docStart)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	if pill, ok := a.mathPillByID[event.Target]; ok {
		a.copyMathPill(pill)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	for _, pill := range a.mathPills {
		if rectContains(pill.rect, event.X, event.Y) {
			a.copyMathPill(pill)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	if sw, ok := a.colorSwatchByID[event.Target]; ok {
		a.copyColorSwatch(sw)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	for _, sw := range a.colorSwatches {
		if rectContains(sw.rect, event.X, event.Y) {
			a.copyColorSwatch(sw)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	return gfx.EventResult{}
}

func (a *App) beginImageResize(img renderedImageHit, startX float32) {
	a.selectedImgStart = img.docStart
	a.selectedImgEnd = img.docEnd
	a.imgResizeActive = true
	a.imgResizeDocStart = img.docStart
	a.imgResizeStartX = startX
	a.imgResizeStartWidth = img.widthPx
	a.imgResizeWidth = img.widthPx
}

func (a *App) execImageToolbarAction(ah imageActionHit) {
	a.selectedImgStart = ah.docStart
	a.selectedImgEnd = ah.docEnd
	info, ok := a.SelectedImage()
	if !ok {
		return
	}
	switch ah.action {
	case imgActionShrink:
		a.ResizeSelectedImage(info.WidthPx - 40)
	case imgActionGrow:
		a.ResizeSelectedImage(info.WidthPx + 40)
	case imgActionReset:
		resetW := clampInt(info.OrigW, 48, 680)
		a.ResizeSelectedImage(resetW)
	case imgActionCopy:
		a.CopyImageAsset(ah.path)
	}
}

// onEditorPointer 处理编辑器画布上的图片拖拽缩放、覆盖按钮、Alt+Click 多光标、Alt+Shift+拖动 列选区以及选区内拖拽移动。
func (a *App) onEditorPointer(event gfx.PointerEvent) gfx.EventResult {
	if a.imgResizeActive {
		switch event.Kind {
		case gfx.PointerMove:
			delta := int(event.X - a.imgResizeStartX)
			maxW := 680
			if a.lastContentWidth > 80 {
				maxW = min(680, max(80, int(a.lastContentWidth-24)))
			}
			a.imgResizeWidth = clampInt(a.imgResizeStartWidth+delta, 48, maxW)
			a.proj = nil
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerUp:
			finalW := a.imgResizeWidth
			a.imgResizeActive = false
			a.proj = nil
			a.ResizeSelectedImage(finalW)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		return gfx.EventResult{Handled: true, Repaint: false}
	}
	if event.Kind == gfx.PointerUp && event.Button == gfx.PointerButtonPrimary {
		if _, ok := a.mathPillByID[event.Target]; ok {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if _, ok := a.renderedImageByID[event.Target]; ok {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if _, ok := a.imageActionByID[event.Target]; ok {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if _, ok := a.imageHandleByID[event.Target]; ok {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if _, ok := a.colorSwatchByID[event.Target]; ok {
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	if event.Kind == gfx.PointerDown && event.Button == gfx.PointerButtonPrimary {
		// 0. 最优先响应行内图片复制/预览胶囊与 Math 结果胶囊
		if res := a.handleOverlayButtonHit(event); res.Handled {
			return res
		}

		// 1. Alt+Shift+按下 开启多行矩形/列选区拖拽
		if event.Modifiers&gfx.ModifierAlt != 0 && event.Modifiers&gfx.ModifierShift != 0 {
			if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				a.columnDragActive = true
				a.columnDragAnchor = editorcore.PositionAt(a.doc.String(), off)
				ri := a.doc.RuneIndex(off)
				a.doc.SetSelection(text.Range{Start: ri, End: ri})
				a.syncDocumentState()
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}

		// 3. Alt+Click 在点击位置添加副光标
		if event.Modifiers&gfx.ModifierAlt != 0 {
			if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				off = a.snapOffsetOffDelimiter(off, 1)
				ri := a.doc.RuneIndex(off)
				a.doc.AddSelection(text.Range{Start: ri, End: ri})
				a.syncDocumentState()
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}

		// 4. 检测是否按在已有选区内，开启编辑器内选区文本拖拽移动
		sel := a.doc.Selection()
		if sel.Start != sel.End && a.doc.SelectionCount() == 1 && event.Modifiers == 0 {
			if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				sb := a.doc.ByteOffset(sel.Start)
				eb := a.doc.ByteOffset(sel.End)
				if off >= sb && off < eb {
					a.dragTextActive = true
					a.dragTextMoved = false
					a.dragStartPoint = gfx.Point{X: event.X, Y: event.Y}
					return gfx.EventResult{Handled: true, Repaint: false}
				}
			}
		}

		// 5. 普通点击若落在隐藏分隔符行，吸附到正文首行
		if event.Modifiers == 0 {
			if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				snapped := a.snapOffsetOffDelimiter(off, 1)
				if snapped != off {
					ri := a.doc.RuneIndex(snapped)
					a.doc.SetSelection(text.Range{Start: ri, End: ri})
					a.syncDocumentState()
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			}
		}
	}

	// Alt+Shift+拖动 列选更新
	if a.columnDragActive {
		switch event.Kind {
		case gfx.PointerMove:
			if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				curPos := editorcore.PositionAt(a.doc.String(), off)
				sels, mainIdx := editorcore.BuildColumnSelections(a.backend, a.columnDragAnchor, curPos)
				a.backend.SetSelections(sels, mainIdx)
				a.syncDocumentState()
			}
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerUp:
			a.columnDragActive = false
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	// 选区内文本拖拽移动
	if a.dragTextActive {
		switch event.Kind {
		case gfx.PointerMove:
			dx := event.X - a.dragStartPoint.X
			dy := event.Y - a.dragStartPoint.Y
			if dx*dx+dy*dy > 16 {
				a.dragTextMoved = true
			}
			return gfx.EventResult{Handled: true, Repaint: true}
		case gfx.PointerUp:
			a.dragTextActive = false
			if a.dragTextMoved {
				a.dragTextMoved = false
				if targetOff, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
					targetOff = a.snapOffsetOffDelimiter(targetOff, 1)
					if editorcore.MoveSelectedText(a.backend, targetOff) {
						a.markDocumentChanged()
						a.statusNotice = "已移动选中文本"
						return gfx.EventResult{Handled: true, Repaint: true}
					}
				}
			} else if off, ok := a.docOffsetAtPoint(gfx.Point{X: event.X, Y: event.Y}); ok {
				off = a.snapOffsetOffDelimiter(off, 1)
				ri := a.doc.RuneIndex(off)
				a.doc.SetSelection(text.Range{Start: ri, End: ri})
				a.syncDocumentState()
			}
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	return gfx.EventResult{}
}

// highlightLine 按逻辑行号定位所属块，并使用该块的语言规则生成高亮 Run。
// 分隔符行（∞∞∞<lang>）返回空 Run，配合 paintBlockOverlays 隐藏原文本并绘制分隔线。
func (a *App) highlightLine(_ string, lineIndex int, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	if len(line) == 0 {
		return dst[:0]
	}
	if a.index != nil {
		if b, isDelim := a.index.IsDelimiterLine(lineIndex); isDelim && b != nil {
			return append(dst[:0], components.CodeEditorRun{
				Start: 0,
				End:   len(line),
				Color: blockSurfaceColor(a.darkTheme, b.Index),
			})
		}
	}
	lang := blockengine.LangText
	if a.index != nil {
		if b, _ := a.index.BlockAtLine(lineIndex); b != nil {
			lang = b.Language
		}
	}
	return a.highlightLineWithLang(lang, line, dst)
}

func (a *App) highlightLineWithLang(lang, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	a.tokenScratch = langservice.HighlightLine(lang, line, a.tokenScratch[:0])
	for _, tok := range a.tokenScratch {
		if tok.Kind == langservice.TokenPlain || tok.End <= tok.Start {
			continue
		}
		color, italic := tokenColor(tok.Kind, a.darkTheme)
		dst = append(dst, components.CodeEditorRun{
			Start:  tok.Start,
			End:    tok.End,
			Color:  color,
			Italic: italic,
		})
	}
	if len(dst) > 1 {
		sort.SliceStable(dst, func(i, j int) bool {
			return dst[i].Start < dst[j].Start
		})
	}
	return dst
}
