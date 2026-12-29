package blockengine

import (
	"github.com/left56/znote/internal/editorcore"
)

// BlockCursorMemory 记录每个块上次离开时的块内相对字节偏移，
// 使在块之间切换或修改语言时能够恢复光标位置。
type BlockCursorMemory struct {
	offsets map[string]int
}

// NewBlockCursorMemory 创建块光标记忆表。
func NewBlockCursorMemory() *BlockCursorMemory {
	return &BlockCursorMemory{offsets: make(map[string]int)}
}

// Save 保存块 b 的当前相对偏移（相对于 ContentStart）。
func (m *BlockCursorMemory) Save(b *Block, absoluteByteOffset int) {
	if m == nil || b == nil {
		return
	}
	if m.offsets == nil {
		m.offsets = make(map[string]int)
	}
	rel := absoluteByteOffset - b.ContentStart
	if rel < 0 {
		rel = 0
	}
	maxRel := b.ContentEnd - b.ContentStart
	if maxRel < 0 {
		maxRel = 0
	}
	if rel > maxRel {
		rel = maxRel
	}
	m.offsets[b.ID] = rel
}

// Restore 返回块 b 应恢复的绝对字节偏移。
func (m *BlockCursorMemory) Restore(b *Block) int {
	if b == nil {
		return 0
	}
	if m == nil || m.offsets == nil {
		return b.ContentStart
	}
	rel, ok := m.offsets[b.ID]
	if !ok {
		return b.ContentStart
	}
	abs := b.ContentStart + rel
	if abs > b.ContentEnd {
		abs = b.ContentEnd
	}
	if abs < b.ContentStart {
		abs = b.ContentStart
	}
	return abs
}

// Export 返回可序列化的浅拷贝映射（供持久化保存）。
func (m *BlockCursorMemory) Export() map[string]int {
	if m == nil || len(m.offsets) == 0 {
		return nil
	}
	out := make(map[string]int, len(m.offsets))
	for k, v := range m.offsets {
		out[k] = v
	}
	return out
}

// Import 从持久化数据恢复光标记忆映射。
func (m *BlockCursorMemory) Import(data map[string]int) {
	if m == nil {
		return
	}
	m.offsets = make(map[string]int, len(data))
	for k, v := range data {
		m.offsets[k] = v
	}
}

// CreateBlockAfter 在指定块之后插入一个新块（格式为 \n∞∞∞<lang>\n），
// 并将光标移动到新块正文起始处。
func CreateBlockAfter(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int, lang string, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	if curBlockIdx < 0 {
		curBlockIdx = 0
	}
	if curBlockIdx >= len(idx.Blocks) {
		curBlockIdx = len(idx.Blocks) - 1
	}
	cur := &idx.Blocks[curBlockIdx]
	if mem != nil {
		mem.Save(cur, backend.ByteOffset(backend.Caret()))
	}

	val := backend.String()
	insertAtB := cur.ContentEnd
	if insertAtB > len(val) {
		insertAtB = len(val)
	}
	delimLine := FormatDelimiterLine(lang)
	prefix := "\n"
	if insertAtB == 0 || (insertAtB > 0 && val[insertAtB-1] == '\n') {
		prefix = ""
	}
	inserted := prefix + delimLine + "\n"
	// 若后面还有下一块，保持空行间隔清晰。
	if insertAtB < len(val) && val[insertAtB] != '\n' {
		inserted += "\n"
	}

	insertRune := backend.RuneIndex(insertAtB)
	backend.ReplaceRange(editorcore.Range{Start: insertRune, End: insertRune}, inserted)

	caretByte := insertAtB + len(prefix) + len(delimLine) + 1
	caretRune := backend.RuneIndex(caretByte)
	backend.SetSelection(editorcore.Range{Start: caretRune, End: caretRune})

	return Parse(backend.String(), idx)
}

// DeleteBlock 删除指定块（含其分隔符行），并将光标放置在相邻块的合理位置。
func DeleteBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	if curBlockIdx < 0 || curBlockIdx >= len(idx.Blocks) {
		return idx
	}

	val := backend.String()
	// 仅有一个块时，清空内容但保留（若有）分隔符行，或清空整篇文档。
	if len(idx.Blocks) == 1 {
		b := idx.Blocks[0]
		if b.HasDelimiter {
			s := backend.RuneIndex(b.ContentStart)
			e := backend.RuneIndex(len(val))
			backend.ReplaceRange(editorcore.Range{Start: s, End: e}, "")
			backend.SetSelection(editorcore.Range{Start: s, End: s})
		} else {
			backend.ReplaceRange(editorcore.Range{Start: 0, End: backend.RuneCount()}, "")
			backend.SetSelection(editorcore.Range{Start: 0, End: 0})
		}
		return Parse(backend.String(), idx)
	}

	b := idx.Blocks[curBlockIdx]
	delStart := b.ContentStart
	if b.HasDelimiter {
		delStart = b.DelimiterStart
	}
	delEnd := len(val)
	if curBlockIdx+1 < len(idx.Blocks) {
		next := idx.Blocks[curBlockIdx+1]
		if next.HasDelimiter {
			delEnd = next.DelimiterStart
		} else {
			delEnd = next.ContentStart
		}
	} else if delStart > 0 && val[delStart-1] == '\n' {
		// 删除最后一个块时，同时移除其前导换行符。
		delStart--
	}

	sr := backend.RuneIndex(delStart)
	er := backend.RuneIndex(delEnd)
	backend.ReplaceRange(editorcore.Range{Start: sr, End: er}, "")
	newCaret := min(sr, backend.RuneCount())
	backend.SetSelection(editorcore.Range{Start: newCaret, End: newCaret})
	return Parse(backend.String(), idx)
}

// ChangeBlockLanguage 修改指定块的语言标识符，并尽量保持用户光标在块内的相对位置不变。
func ChangeBlockLanguage(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int, newLang string) *DocumentIndex {
	if backend == nil || idx == nil || curBlockIdx < 0 || curBlockIdx >= len(idx.Blocks) {
		return idx
	}
	norm := NormalizeLanguage(newLang)
	b := idx.Blocks[curBlockIdx]
	oldCaretB := backend.ByteOffset(backend.Caret())
	relInContent := oldCaretB - b.ContentStart
	onDelimLine := b.HasDelimiter && oldCaretB >= b.DelimiterStart && oldCaretB <= b.DelimiterEnd

	newDelim := FormatDelimiterLine(norm)
	if b.HasDelimiter {
		sr := backend.RuneIndex(b.DelimiterStart)
		er := backend.RuneIndex(b.DelimiterEnd)
		oldLen := b.DelimiterEnd - b.DelimiterStart
		backend.ReplaceRange(editorcore.Range{Start: sr, End: er}, newDelim)
		delta := len(newDelim) - oldLen
		var targetB int
		if onDelimLine {
			targetB = b.DelimiterStart + len(newDelim)
		} else {
			targetB = b.ContentStart + delta + max(0, relInContent)
		}
		targetRune := backend.RuneIndex(targetB)
		backend.SetSelection(editorcore.Range{Start: targetRune, End: targetRune})
	} else {
		// 隐式首块没有分隔符行：在文档开头补上 ∞∞∞<lang>\n，保持正文光标偏移不变。
		ins := newDelim + "\n"
		backend.ReplaceRange(editorcore.Range{Start: 0, End: 0}, ins)
		targetB := len(ins) + max(0, relInContent)
		targetRune := backend.RuneIndex(targetB)
		backend.SetSelection(editorcore.Range{Start: targetRune, End: targetRune})
	}

	next := Parse(backend.String(), idx)
	if curBlockIdx < len(next.Blocks) {
		next.Blocks[curBlockIdx].Language = norm
	}
	return next
}

// JumpToBlock 跳转到目标块，保存原块光标记忆并恢复目标块的光标位置。
func JumpToBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx, targetBlockIdx int, mem *BlockCursorMemory) bool {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return false
	}
	if targetBlockIdx < 0 || targetBlockIdx >= len(idx.Blocks) {
		return false
	}
	if curBlockIdx >= 0 && curBlockIdx < len(idx.Blocks) && mem != nil {
		mem.Save(&idx.Blocks[curBlockIdx], backend.ByteOffset(backend.Caret()))
	}
	target := &idx.Blocks[targetBlockIdx]
	targetB := mem.Restore(target)
	targetR := backend.RuneIndex(targetB)
	backend.SetSelection(editorcore.Range{Start: targetR, End: targetR})
	return true
}

// NavigateBlock 相对当前块向前/向后跳转 delta 个块（如 -1 上一块，+1 下一块）。
func NavigateBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx, delta int, mem *BlockCursorMemory) (int, bool) {
	if idx == nil || len(idx.Blocks) == 0 {
		return -1, false
	}
	target := curBlockIdx + delta
	if target < 0 {
		target = 0
	}
	if target >= len(idx.Blocks) {
		target = len(idx.Blocks) - 1
	}
	if target == curBlockIdx {
		return curBlockIdx, false
	}
	ok := JumpToBlock(backend, idx, curBlockIdx, target, mem)
	return target, ok
}

// FoldRange 描述一个块折叠对应的零基逻辑行范围 [Header, LastLine]（闭区间）。
type FoldRange struct {
	Header   int
	LastLine int
}

// BlockFoldRanges 返回所有可折叠块的范围（仅包含多行块），用于合并至编辑器的 FoldState。
func BlockFoldRanges(idx *DocumentIndex) []FoldRange {
	if idx == nil || len(idx.Blocks) == 0 {
		return nil
	}
	var out []FoldRange
	for _, b := range idx.Blocks {
		if b.HasDelimiter && b.EndLine > b.StartLine {
			out = append(out, FoldRange{
				Header:   b.StartLine,
				LastLine: b.EndLine,
			})
		}
	}
	return out
}
