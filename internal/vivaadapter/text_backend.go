// Package vivaadapter 是唯一依赖 Viva UI 的应用层适配包，
// 负责将 editorcore、blockengine、langservice 与 persistence 连接到 Viva 原生界面。
package vivaadapter

import (
	"github.com/left56/znote/internal/editorcore"
	"github.com/vivaui/viva/text"
)

// VivaTextBackend 将 Viva 的 *text.Editor 适配为 editorcore.TextBackend 接口，
// 避免在核心逻辑与 UI 层之间复制文本缓冲。
type VivaTextBackend struct {
	editor *text.Editor
}

// NewVivaTextBackend 包装给定的 *text.Editor。
func NewVivaTextBackend(editor *text.Editor) *VivaTextBackend {
	return &VivaTextBackend{editor: editor}
}

func (b *VivaTextBackend) Raw() *text.Editor { return b.editor }

func (b *VivaTextBackend) String() string { return b.editor.String() }

func (b *VivaTextBackend) RuneCount() int { return b.editor.RuneCount() }

func (b *VivaTextBackend) Caret() int { return b.editor.Caret() }

func (b *VivaTextBackend) Selection() editorcore.Range {
	s := b.editor.Selection()
	return editorcore.Range{Start: s.Start, End: s.End}
}

func (b *VivaTextBackend) Selections() []editorcore.Range {
	sels := b.editor.Selections()
	out := make([]editorcore.Range, len(sels))
	for i, s := range sels {
		out[i] = editorcore.Range{Start: s.Start, End: s.End}
	}
	return out
}

func (b *VivaTextBackend) SelectionCount() int { return b.editor.SelectionCount() }

func (b *VivaTextBackend) SetSelection(r editorcore.Range) {
	b.editor.SetSelection(text.Range{Start: r.Start, End: r.End})
}

func (b *VivaTextBackend) SetSelections(selections []editorcore.Range, main int) bool {
	rs := make([]text.Range, len(selections))
	for i, s := range selections {
		rs[i] = text.Range{Start: s.Start, End: s.End}
	}
	return b.editor.SetSelections(rs, main)
}

func (b *VivaTextBackend) AddSelection(r editorcore.Range) bool {
	return b.editor.AddSelection(text.Range{Start: r.Start, End: r.End})
}

func (b *VivaTextBackend) ClearSecondarySelections() bool {
	return b.editor.ClearSecondarySelections()
}

func (b *VivaTextBackend) MoveTo(runeIndex int, extend bool) {
	b.editor.MoveTo(runeIndex, extend)
}

func (b *VivaTextBackend) Insert(value string) { b.editor.Insert(value) }

func (b *VivaTextBackend) Type(value string) { b.editor.Type(value) }

func (b *VivaTextBackend) Paste(value string) { b.editor.Paste(value) }

func (b *VivaTextBackend) DeleteBackward() bool { return b.editor.DeleteBackward() }

func (b *VivaTextBackend) DeleteForward() bool { return b.editor.DeleteForward() }

func (b *VivaTextBackend) ReplaceRange(target editorcore.Range, value string) {
	b.editor.ReplaceRange(text.Range{Start: target.Start, End: target.End}, value)
}

func (b *VivaTextBackend) Undo() bool { return b.editor.Undo() }

func (b *VivaTextBackend) Redo() bool { return b.editor.Redo() }

func (b *VivaTextBackend) CanUndo() bool { return b.editor.CanUndo() }

func (b *VivaTextBackend) CanRedo() bool { return b.editor.CanRedo() }

func (b *VivaTextBackend) BreakUndoGroup() { b.editor.BreakUndoGroup() }

func (b *VivaTextBackend) ByteOffset(runeIndex int) int {
	return b.editor.ByteOffset(runeIndex)
}

func (b *VivaTextBackend) RuneIndex(byteOffset int) int {
	return b.editor.RuneIndex(byteOffset)
}

func (b *VivaTextBackend) Composition() (editorcore.Range, bool) {
	c, ok := b.editor.Composition()
	return editorcore.Range{Start: c.Start, End: c.End}, ok
}

func (b *VivaTextBackend) SetCode(options editorcore.CodeOptions) {
	b.editor.SetCode(text.CodeOptions{
		TabWidth:    options.TabWidth,
		HardTabs:    options.HardTabs,
		AutoIndent:  options.AutoIndent,
		AutoClose:   options.AutoClose,
		IndentAfter: options.IndentAfter,
		LineComment: options.LineComment,
	})
}

func (b *VivaTextBackend) MarkSavePoint() { b.editor.SetSavePoint() }

func (b *VivaTextBackend) AtSavePoint() bool { return b.editor.AtSavePoint() }
