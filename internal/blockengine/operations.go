package blockengine

import (
	"strings"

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

// CreateBlockBefore 在指定块正上方插入新块（对应 ⌥+Enter），并将光标移入新块正文开头。
func CreateBlockBefore(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int, lang string, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	curBlockIdx = max(0, min(curBlockIdx, len(idx.Blocks)-1))
	cur := &idx.Blocks[curBlockIdx]
	if mem != nil {
		mem.Save(cur, backend.ByteOffset(backend.Caret()))
	}

	val := backend.String()
	insertAtB := cur.ContentStart
	if cur.HasDelimiter {
		insertAtB = cur.DelimiterStart
	}
	if insertAtB > len(val) {
		insertAtB = len(val)
	}
	delimLine := FormatDelimiterLine(lang)
	prefix := ""
	if insertAtB > 0 && val[insertAtB-1] != '\n' {
		prefix = "\n"
	}
	inserted := prefix + delimLine + "\n\n"
	if curBlockIdx == 0 && !cur.HasDelimiter {
		// 原块 0 为隐式默认块（无分隔行），在其前插新块时需补回原块 0 的分隔行，避免合并成同一块。
		inserted = prefix + delimLine + "\n\n" + FormatDelimiterLine(cur.Language) + "\n"
	}
	sr := backend.RuneIndex(insertAtB)
	backend.ReplaceRange(editorcore.Range{Start: sr, End: sr}, inserted)

	caretByte := insertAtB + len(prefix) + len(delimLine) + 1
	caretRune := backend.RuneIndex(caretByte)
	backend.SetSelection(editorcore.Range{Start: caretRune, End: caretRune})
	return Parse(backend.String(), idx)
}

// CreateBlockAtEnd 在缓冲区末尾追加新块（对应 ⌘+Shift+Enter），并将光标移入新块正文开头。
func CreateBlockAtEnd(backend editorcore.TextBackend, idx *DocumentIndex, lang string, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	return CreateBlockAfter(backend, idx, len(idx.Blocks)-1, lang, mem)
}

// CreateBlockAtStart 在缓冲区开头插入新块（对应 ⌥+Shift+Enter），并将光标移入新块正文开头。
func CreateBlockAtStart(backend editorcore.TextBackend, idx *DocumentIndex, lang string, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	return CreateBlockBefore(backend, idx, 0, lang, mem)
}

// SplitBlockAtCaret 在当前光标位置将当前块拆分为两个同语言块（对应 ⌘+⌥+Enter），
// 光标定位到拆分出的下半块正文开头。
func SplitBlockAtCaret(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return idx
	}
	curBlockIdx = max(0, min(curBlockIdx, len(idx.Blocks)-1))
	cur := idx.Blocks[curBlockIdx]
	val := backend.String()
	caretB := backend.ByteOffset(backend.Caret())
	if caretB < cur.ContentStart {
		caretB = cur.ContentStart
	}
	if caretB > cur.ContentEnd {
		caretB = cur.ContentEnd
	}
	delimLine := FormatDelimiterLine(cur.Language)
	prefix := "\n"
	if caretB == 0 || (caretB > 0 && val[caretB-1] == '\n') {
		prefix = ""
	}
	inserted := prefix + delimLine + "\n"
	sr := backend.RuneIndex(caretB)
	backend.ReplaceRange(editorcore.Range{Start: sr, End: sr}, inserted)

	newCaretB := caretB + len(inserted)
	newCaretR := backend.RuneIndex(newCaretB)
	backend.SetSelection(editorcore.Range{Start: newCaretR, End: newCaretR})
	next := Parse(backend.String(), idx)
	if mem != nil && curBlockIdx < len(next.Blocks) {
		mem.Save(&next.Blocks[curBlockIdx], next.Blocks[curBlockIdx].ContentEnd)
	}
	return next
}

// ExtractAndRemoveBlock 提取指定块的完整序列化文本（始终包含 ∞∞∞<lang> 头）并将其从当前文档移除，
// 用于 ⌘+S「将当前块移动到另一个（或新）缓冲区」。
func ExtractAndRemoveBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int) (rawBlock string, lang string, nextIdx *DocumentIndex) {
	if backend == nil || idx == nil || len(idx.Blocks) == 0 {
		return "", DefaultLanguage, idx
	}
	curBlockIdx = max(0, min(curBlockIdx, len(idx.Blocks)-1))
	b := idx.Blocks[curBlockIdx]
	lang = b.Language
	content := idx.BlockContent(b)
	rawBlock = FormatDelimiterLine(lang) + "\n" + content
	nextIdx = DeleteBlock(backend, idx, curBlockIdx)
	return rawBlock, lang, nextIdx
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
	next := Parse(backend.String(), idx)
	if len(next.Blocks) > 0 {
		var targetB int
		if curBlockIdx > 0 {
			prevIdx := min(curBlockIdx-1, len(next.Blocks)-1)
			targetB = next.Blocks[prevIdx].ContentEnd
		} else {
			targetB = next.Blocks[0].ContentStart
		}
		targetR := backend.RuneIndex(targetB)
		backend.SetSelection(editorcore.Range{Start: targetR, End: targetR})
	} else {
		newCaret := min(sr, backend.RuneCount())
		backend.SetSelection(editorcore.Range{Start: newCaret, End: newCaret})
	}
	return next
}

// ExtractCopyText 提取单选区 [startB, endB] 的复制文本。
// 若选区跨越多个块（或包含分隔符行），且开头尚未包含 ∞∞∞ 分隔符，
// 会自动在开头补上起始块的语言分隔符行，以便粘贴回本程序时仍保留多块结构。
func ExtractCopyText(idx *DocumentIndex, startB, endB int) (copied string, crossBlock bool) {
	if idx == nil {
		return "", false
	}
	val := idx.Text
	if startB < 0 {
		startB = 0
	}
	if endB > len(val) {
		endB = len(val)
	}
	if endB <= startB {
		return "", false
	}
	raw := val[startB:endB]

	startBlk, startIdx := idx.BlockAtOffset(startB)
	_, endIdx := idx.BlockAtOffset(max(startB, endB-1))
	hasDelim := containsDelimiterLine(raw)
	if startIdx == endIdx && !hasDelim {
		return raw, false
	}

	// 跨块复制：若选区未以分隔符行起始，补齐起始块的 ∞∞∞<lang> 头。
	trimmed := strings.TrimLeft(raw, "\r\n")
	if startBlk != nil && !startsWithDelimiterLine(trimmed) {
		return FormatDelimiterLine(startBlk.Language) + "\n" + raw, true
	}
	return raw, true
}

// PlanCrossBlockPaste 判断 clipText 是否包含块分隔符行，若包含则返回执行跨块粘贴所需的
// 字节替换区间 [repStartB, repEndB]、插入文本以及相对 repStartB 的目标光标字节偏移。
func PlanCrossBlockPaste(idx *DocumentIndex, selStartB, selEndB int, clipText string) (repStartB, repEndB int, insertText string, caretRelByte int, ok bool) {
	if idx == nil || clipText == "" {
		return 0, 0, "", 0, false
	}
	norm := strings.ReplaceAll(clipText, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	if !containsDelimiterLine(norm) {
		return 0, 0, "", 0, false
	}

	val := idx.Text
	if selStartB < 0 {
		selStartB = 0
	}
	if selEndB > len(val) {
		selEndB = len(val)
	}
	if selEndB < selStartB {
		selStartB, selEndB = selEndB, selStartB
	}

	// 情况 A：文档为空或选区覆盖整篇文档，直接整篇替换。
	if len(val) == 0 || (selStartB == 0 && selEndB == len(val)) || len(idx.Blocks) == 0 {
		return 0, len(val), norm, len(norm), true
	}

	// 情况 B：在已有块内粘贴跨块内容。
	repStartB = selStartB
	repEndB = selEndB
	insertText = norm
	startsWithDelim := startsWithDelimiterLine(norm)
	curBlk, _ := idx.BlockAtOffset(selStartB)
	if curBlk != nil {
		// 若选区覆盖当前显式块的全部正文（含空块），从分隔符起始处替换，避免残留多余空块。
		if startsWithDelim && curBlk.HasDelimiter && selStartB == curBlk.ContentStart && selEndB == curBlk.ContentEnd {
			repStartB = curBlk.DelimiterStart
		} else if startsWithDelim && repStartB > 0 && val[repStartB-1] != '\n' {
			insertText = "\n" + insertText
		}

		// 若粘贴后当前块右侧仍有残余正文，追加原块语言分隔符以保持后半段块类型不变。
		if repEndB < curBlk.ContentEnd {
			if !strings.HasSuffix(insertText, "\n") {
				insertText += "\n"
			}
			caretRelByte = len(insertText) - 1
			if val[repEndB] == '\n' {
				insertText += FormatDelimiterLine(curBlk.Language)
			} else {
				insertText += FormatDelimiterLine(curBlk.Language) + "\n"
			}
			return repStartB, repEndB, insertText, caretRelByte, true
		}

		// 粘贴位于当前块末尾：对齐与下一块分隔符之间的换行。
		if repEndB == curBlk.ContentEnd && repEndB < len(val) {
			if val[repEndB] == '\n' {
				insertText = strings.TrimSuffix(insertText, "\n")
			} else if !strings.HasSuffix(insertText, "\n") {
				insertText += "\n"
			}
		}
	} else if startsWithDelim && repStartB > 0 && val[repStartB-1] != '\n' {
		insertText = "\n" + insertText
	}

	return repStartB, repEndB, insertText, len(insertText), true
}

func containsDelimiterLine(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if _, ok := ParseDelimiterLine(line); ok {
			return true
		}
	}
	return false
}

func startsWithDelimiterLine(text string) bool {
	first := text
	if nl := strings.IndexByte(text, '\n'); nl >= 0 {
		first = text[:nl]
	}
	_, ok := ParseDelimiterLine(first)
	return ok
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

// DuplicateBlock 在指定块正下方复制一份相同语言与正文的副本块，并将光标移入新块正文开头。
func DuplicateBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx int, mem *BlockCursorMemory) *DocumentIndex {
	if backend == nil || idx == nil || curBlockIdx < 0 || curBlockIdx >= len(idx.Blocks) {
		return idx
	}
	b := idx.Blocks[curBlockIdx]
	if mem != nil {
		mem.Save(&b, backend.ByteOffset(backend.Caret()))
	}
	content := idx.BlockContent(b)
	val := backend.String()
	insertAt := b.ContentEnd
	prefix := "\n"
	if insertAt > 0 && insertAt <= len(val) && val[insertAt-1] == '\n' {
		prefix = ""
	}
	delim := FormatDelimiterLine(b.Language) + "\n"
	ins := prefix + delim + content
	posR := backend.RuneIndex(insertAt)
	backend.ReplaceRange(editorcore.Range{Start: posR, End: posR}, ins)
	newContentStartB := insertAt + len(prefix) + len(delim)
	newR := backend.RuneIndex(newContentStartB)
	backend.SetSelection(editorcore.Range{Start: newR, End: newR})
	return Parse(backend.String(), idx)
}

// MoveBlock 将指定块与上一块（delta=-1）或下一块（delta=+1）整块互换位置。
// 保留双方语言标识符与正文内容，并将光标保持在被移动块内。
func MoveBlock(backend editorcore.TextBackend, idx *DocumentIndex, curBlockIdx, delta int, mem *BlockCursorMemory) (*DocumentIndex, bool) {
	if backend == nil || idx == nil || len(idx.Blocks) < 2 {
		return idx, false
	}
	if delta != -1 && delta != 1 {
		return idx, false
	}
	targetIdx := curBlockIdx + delta
	if curBlockIdx < 0 || curBlockIdx >= len(idx.Blocks) || targetIdx < 0 || targetIdx >= len(idx.Blocks) {
		return idx, false
	}
	cur := idx.Blocks[curBlockIdx]
	relCaret := max(0, backend.ByteOffset(backend.Caret())-cur.ContentStart)

	// 统一按 (first, second) 升序序列化两块后互换
	firstIdx := min(curBlockIdx, targetIdx)
	secondIdx := max(curBlockIdx, targetIdx)
	first := idx.Blocks[firstIdx]
	second := idx.Blocks[secondIdx]

	spanStart := first.ContentStart
	if first.HasDelimiter {
		spanStart = first.DelimiterStart
	}
	spanEnd := second.ContentEnd

	serialize := func(b Block) string {
		return FormatDelimiterLine(b.Language) + "\n" + idx.BlockContent(b)
	}
	firstRaw := serialize(first)
	secondRaw := serialize(second)
	replacement := secondRaw + "\n" + firstRaw

	sr := backend.RuneIndex(spanStart)
	er := backend.RuneIndex(spanEnd)
	backend.ReplaceRange(editorcore.Range{Start: sr, End: er}, replacement)

	var newDelimStart int
	if delta == -1 {
		// 当前块是原来的 second，互换后移至 spanStart
		newDelimStart = spanStart
	} else {
		// 当前块是原来的 first，互换后移至 secondRaw + "\n" 之后
		newDelimStart = spanStart + len(secondRaw) + 1
	}
	newContentStart := newDelimStart + len(FormatDelimiterLine(cur.Language)) + 1
	newCaretB := min(newContentStart+relCaret, newContentStart+len(idx.BlockContent(cur)))
	nr := backend.RuneIndex(newCaretB)
	backend.SetSelection(editorcore.Range{Start: nr, End: nr})

	next := Parse(backend.String(), idx)
	if mem != nil && targetIdx < len(next.Blocks) {
		mem.Save(&next.Blocks[targetIdx], newCaretB)
	}
	return next, true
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
