package vivaadapter

import (
	"sort"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/left56/znote/internal/langservice"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"
)

// onEditorText 向 Viva 原生文本服务提供当前文档编辑接口。
// 多选区模式下通过 CopyOverride 拼接各选区文本，确保 Cmd+C/Cmd+X 可用。
func (a *App) onEditorText(_ window.TextInputContext) *window.TextInput {
	input := &window.TextInput{
		Editor:             a.doc,
		HideNativeOverlays: true,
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
	}
	return input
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

// onEditorKey 统一处理编辑器快捷键、多光标、块导航、查找栏快捷键与移动键。
func (a *App) onEditorKey(event gfx.KeyEvent) gfx.EventResult {
	if event.Release {
		return gfx.EventResult{}
	}

	primary := event.Modifiers&(gfx.ModifierMeta|gfx.ModifierControl) != 0
	shift := event.Modifiers&gfx.ModifierShift != 0
	alt := event.Modifiers&gfx.ModifierAlt != 0
	lower := strings.ToLower(event.Text)

	// 查找栏打开/切换命令
	if cmd, ok := components.FindBarCommandForKey(event, false); ok {
		switch cmd {
		case components.FindBarOpen:
			a.openFindBar(false)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarOpenReplace:
			a.openFindBar(true)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarNext:
			a.findStep(true)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarPrevious:
			a.findStep(false)
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	// Heynote 块操作与应用级快捷键
	switch {
	case primary && !alt && !shift && event.Key == gfx.KeyEnter:
		a.CreateBlockAfterActive(blockengine.LangText)
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && shift && event.Key == gfx.KeyBackspace:
		a.DeleteActiveBlock()
		return gfx.EventResult{Handled: true, Repaint: true}
	case event.Modifiers&gfx.ModifierControl != 0 && alt && event.Key == gfx.KeyUp:
		a.NavigateBlock(-1)
		return gfx.EventResult{Handled: true, Repaint: true}
	case event.Modifiers&gfx.ModifierControl != 0 && alt && event.Key == gfx.KeyDown:
		a.NavigateBlock(1)
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && !alt && !shift && lower == "d":
		if editorcore.AddNextOccurrence(a.backend) {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case primary && alt && !shift && event.Key == gfx.KeyUp:
		if editorcore.AddCursorVertical(a.backend, true) {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case primary && alt && !shift && event.Key == gfx.KeyDown:
		if editorcore.AddCursorVertical(a.backend, false) {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	case primary && !alt && !shift && lower == "s":
		_ = a.SaveNow()
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && !alt && !shift && lower == "b":
		a.showSidebar = !a.showSidebar
		a.scheduleAutosave()
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && shift && !alt && lower == "b":
		a.showDiagnostics = !a.showDiagnostics
		return gfx.EventResult{Handled: true, Repaint: true}
	case primary && shift && !alt && lower == "f":
		a.FormatActiveBlock()
		return gfx.EventResult{Handled: true, Repaint: true}
	case event.Key == gfx.KeyEscape:
		if a.doc.ClearSecondarySelections() {
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
		if a.showFind {
			a.showFind = false
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	// 复用 Viva 内置代码编辑命令（Tab 缩进、注释、行移动/复制/删除）
	if cmd, ok := components.CodeEditorCommandForKey(event); ok && cmd.Apply(a.doc) {
		a.markDocumentChanged()
		return gfx.EventResult{Handled: true, Repaint: true}
	}

	// 复用 Viva 网格移动键（上下行、翻页、智能行首/行尾）
	move, extend := components.TextareaMovementForKey(event.Key, event.Modifiers)
	if move == components.TextareaMoveNone {
		return gfx.EventResult{}
	}
	val := a.doc.String()
	to := a.code.Move(val, a.doc.ByteOffset(a.doc.Caret()), move)
	a.doc.MoveTo(a.doc.RuneIndex(to), extend)
	a.syncDocumentState()
	return gfx.EventResult{Handled: true, Repaint: true}
}

// onEditorPointer 处理折叠图标/徽标点击、Alt+Click 添加多光标以及选区内拖拽文本移动。
func (a *App) onEditorPointer(event gfx.PointerEvent) gfx.EventResult {
	// 1. 优先响应 gutter 折叠按钮与行内 "..." 展开徽标
	if event.Kind == gfx.PointerDown && event.Button == gfx.PointerButtonPrimary {
		if line, ok := a.foldLineByID[event.Target]; ok {
			a.toggleFoldAtLine(line)
			return gfx.EventResult{Handled: true, Repaint: true}
		}

		// 2. Alt+Click 在点击位置添加副光标
		if event.Modifiers&gfx.ModifierAlt != 0 {
			if off, ok := a.code.OffsetAt(gfx.Point{X: event.X, Y: event.Y}); ok {
				ri := a.doc.RuneIndex(off)
				a.doc.AddSelection(text.Range{Start: ri, End: ri})
				a.syncDocumentState()
				return gfx.EventResult{Handled: true, Repaint: true}
			}
		}

		// 3. 检测是否按在已有选区内，开启编辑器内选区文本拖拽移动
		sel := a.doc.Selection()
		if sel.Start != sel.End && a.doc.SelectionCount() == 1 && event.Modifiers == 0 {
			if off, ok := a.code.OffsetAt(gfx.Point{X: event.X, Y: event.Y}); ok {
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
	}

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
				if targetOff, ok := a.code.OffsetAt(gfx.Point{X: event.X, Y: event.Y}); ok {
					if editorcore.MoveSelectedText(a.backend, targetOff) {
						a.markDocumentChanged()
						a.statusNotice = "已移动选中文本"
						return gfx.EventResult{Handled: true, Repaint: true}
					}
				}
			} else if off, ok := a.code.OffsetAt(gfx.Point{X: event.X, Y: event.Y}); ok {
				// 选区内单击但未发生拖动：收起选区并将光标落在点击位置。
				ri := a.doc.RuneIndex(off)
				a.doc.SetSelection(text.Range{Start: ri, End: ri})
				a.syncDocumentState()
			}
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}

	return gfx.EventResult{}
}

// onFindText 提供查找框与替换框各自的 text.Editor。
func (a *App) onFindText(ctx window.TextInputContext) *window.TextInput {
	parts := a.findBar.Parts()
	if ctx.ID == parts.At(codeeditor.PartReplacement) {
		return &window.TextInput{Editor: &a.findSession.Replacement}
	}
	return &window.TextInput{Editor: &a.findSession.Query}
}

// onFindKey 处理查找替换栏内的 Enter/Shift+Enter/Escape。
func (a *App) onFindKey(event gfx.KeyEvent) gfx.EventResult {
	if cmd, ok := components.FindBarCommandForKey(event, true); ok {
		switch cmd {
		case components.FindBarNext:
			a.findStep(true)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarPrevious:
			a.findStep(false)
			return gfx.EventResult{Handled: true, Repaint: true}
		case components.FindBarCloseCommand:
			a.showFind = false
			a.syncDocumentState()
			return gfx.EventResult{Handled: true, Repaint: true}
		}
	}
	return gfx.EventResult{}
}

// onFindPointer 处理查找栏各图标与按钮点击。
func (a *App) onFindPointer(event gfx.PointerEvent) gfx.EventResult {
	if event.Kind != gfx.PointerDown || event.Button != gfx.PointerButtonPrimary {
		return gfx.EventResult{}
	}
	parts := a.findBar.Parts()
	switch event.Target {
	case parts.At(codeeditor.PartPrevious):
		a.findStep(false)
	case parts.At(codeeditor.PartNext):
		a.findStep(true)
	case parts.At(codeeditor.PartClose):
		a.showFind = false
	case parts.At(codeeditor.PartMatchCase):
		a.findSession.Options.CaseSensitive = !a.findSession.Options.CaseSensitive
	case parts.At(codeeditor.PartWholeWord):
		a.findSession.Options.WholeWord = !a.findSession.Options.WholeWord
	case parts.At(codeeditor.PartRegexp):
		a.findSession.Options.Regexp = !a.findSession.Options.Regexp
	case parts.At(codeeditor.PartToggleReplace):
		a.findReplacing = !a.findReplacing
	case parts.At(codeeditor.PartReplaceOne):
		if a.findSession.ReplaceCurrent(a.doc) {
			a.markDocumentChanged()
		}
	case parts.At(codeeditor.PartReplaceAll):
		if count := a.findSession.ReplaceAll(a.doc); count > 0 {
			a.markDocumentChanged()
			a.statusNotice = "已替换全部匹配"
		}
	default:
		return gfx.EventResult{}
	}
	a.syncFindState()
	return gfx.EventResult{Handled: true, Repaint: true}
}

// highlightLine 按逻辑行号定位所属块，并使用该块的语言规则生成高亮 Run。
func (a *App) highlightLine(_ string, lineIndex int, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	if len(line) == 0 {
		return dst[:0]
	}
	lang := blockengine.LangText
	if a.index != nil {
		if b, _ := a.index.BlockAtLine(lineIndex); b != nil {
			lang = b.Language
		}
	}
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
	// 保证返回有序（词法器已按升序输出，此处兜底校验）。
	if len(dst) > 1 {
		sort.SliceStable(dst, func(i, j int) bool {
			return dst[i].Start < dst[j].Start
		})
	}
	return dst
}
