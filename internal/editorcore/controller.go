package editorcore

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// PositionAt 根据 UTF-8 字节偏移计算零基逻辑行号与列号（按 rune 计数）。
func PositionAt(text string, byteOffset int) Position {
	offset := clamp(byteOffset, 0, len(text))
	for offset > 0 && offset < len(text) && !utf8.RuneStart(text[offset]) {
		offset--
	}
	head := text[:offset]
	lineStart := strings.LastIndexByte(head, '\n') + 1
	return Position{
		Line:   strings.Count(head, "\n"),
		Column: utf8.RuneCountInString(head[lineStart:]),
	}
}

// LineByteRange 返回指定零基逻辑行的起止字节偏移 [start, end)（不含结尾 '\n'）。
func LineByteRange(text string, line int) (start, end int) {
	if line < 0 {
		line = 0
	}
	pos := 0
	for cur := 0; cur < line; cur++ {
		nl := strings.IndexByte(text[pos:], '\n')
		if nl < 0 {
			pos = len(text)
			return pos, pos
		}
		pos += nl + 1
	}
	nl := strings.IndexByte(text[pos:], '\n')
	if nl < 0 {
		return pos, len(text)
	}
	end = pos + nl
	if end > pos && text[end-1] == '\r' {
		end--
	}
	return pos, end
}

// LineCount 返回文本逻辑行数。
func LineCount(text string) int {
	return strings.Count(text, "\n") + 1
}

// WordRangeAt 返回 runeIndex 所在单词的半开 rune 区间。
func WordRangeAt(b TextBackend, runeIndex int) Range {
	val := b.String()
	bytePos := b.ByteOffset(runeIndex)
	bytePos = clamp(bytePos, 0, len(val))
	start, end := bytePos, bytePos
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(val[:start])
		if !isWordRune(r) {
			break
		}
		start -= size
	}
	for end < len(val) {
		r, size := utf8.DecodeRuneInString(val[end:])
		if !isWordRune(r) {
			break
		}
		end += size
	}
	return Range{Start: b.RuneIndex(start), End: b.RuneIndex(end)}
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// AddNextOccurrence 实现 Cmd+D：无选区时先选中当前光标所在单词；
// 已有选区时查找文档中下一处相同文本（支持回绕）并加入多选区集合。
func AddNextOccurrence(b TextBackend) bool {
	if b == nil {
		return false
	}
	if _, composing := b.Composition(); composing {
		return false
	}
	primary := b.Selection()
	if primary.Start == primary.End {
		word := WordRangeAt(b, primary.Start)
		if word.Start == word.End {
			return false
		}
		b.SetSelection(word)
		return true
	}

	val := b.String()
	startB := b.ByteOffset(primary.Start)
	endB := b.ByteOffset(primary.End)
	if endB <= startB || endB > len(val) {
		return false
	}
	needle := val[startB:endB]
	if needle == "" {
		return false
	}

	existing := b.Selections()
	existingSet := make(map[Range]struct{}, len(existing))
	for _, s := range existing {
		existingSet[s] = struct{}{}
	}

	// 从最后一个选区的末尾开始向后搜索，未命中再从文档开头回绕搜索。
	searchFrom := b.ByteOffset(existing[len(existing)-1].End)
	if idx := findNextUnusedOccurrence(b, val, needle, searchFrom, existingSet); idx.Start != idx.End {
		return b.AddSelection(idx)
	}
	if idx := findNextUnusedOccurrence(b, val, needle, 0, existingSet); idx.Start != idx.End {
		return b.AddSelection(idx)
	}
	return false
}

func findNextUnusedOccurrence(b TextBackend, val, needle string, from int, existing map[Range]struct{}) Range {
	pos := clamp(from, 0, len(val))
	for pos <= len(val)-len(needle) {
		found := strings.Index(val[pos:], needle)
		if found < 0 {
			return Range{}
		}
		sb := pos + found
		eb := sb + len(needle)
		cand := Range{Start: b.RuneIndex(sb), End: b.RuneIndex(eb)}
		if _, dup := existing[cand]; !dup {
			return cand
		}
		pos = eb
	}
	return Range{}
}

// AddCursorVertical 在相邻上一行或下一行的相同列处添加一个副光标。
func AddCursorVertical(b TextBackend, up bool) bool {
	if b == nil {
		return false
	}
	if _, composing := b.Composition(); composing {
		return false
	}
	val := b.String()
	totalLines := LineCount(val)
	if totalLines <= 1 {
		return false
	}

	all := b.Selections()
	base := all[0]
	if !up {
		base = all[len(all)-1]
	}
	pos := PositionAt(val, b.ByteOffset(base.End))
	targetLine := pos.Line + 1
	if up {
		targetLine = pos.Line - 1
	}
	if targetLine < 0 || targetLine >= totalLines {
		return false
	}
	ls, le := LineByteRange(val, targetLine)
	lineText := val[ls:le]
	col := pos.Column
	byteAt := ls
	for c := 0; c < col && byteAt < le; c++ {
		_, size := utf8.DecodeRuneInString(lineText[byteAt-ls:])
		byteAt += size
	}
	runeAt := b.RuneIndex(byteAt)
	return b.AddSelection(Range{Start: runeAt, End: runeAt})
}

// MoveSelectedText 将主选区文本拖拽移动到目标字节偏移处，保持为单一原子撤销单元。
// 若目标位置位于选区内则不做修改并返回 false。
func MoveSelectedText(b TextBackend, targetByteOffset int) bool {
	if b == nil {
		return false
	}
	sel := b.Selection()
	if sel.Start == sel.End {
		return false
	}
	val := b.String()
	srcStartB := b.ByteOffset(sel.Start)
	srcEndB := b.ByteOffset(sel.End)
	targetB := clamp(targetByteOffset, 0, len(val))
	// 对齐到 UTF-8 字符起点。
	for targetB > 0 && targetB < len(val) && !utf8.RuneStart(val[targetB]) {
		targetB--
	}
	// 落在选区内部或边界时不产生无意义移动。
	if targetB >= srcStartB && targetB <= srcEndB {
		return false
	}

	moved := val[srcStartB:srcEndB]
	movedRunes := utf8.RuneCountInString(moved)
	targetRune := b.RuneIndex(targetB)

	if targetB < srcStartB {
		// 向前移动：替换 [target, srcEnd) = moved + val[target:srcStart]
		combined := moved + val[targetB:srcStartB]
		b.ReplaceRange(Range{Start: targetRune, End: sel.End}, combined)
		b.SetSelection(Range{Start: targetRune, End: targetRune + movedRunes})
		return true
	}

	// 向后移动：替换 [srcStart, target) = val[srcEnd:target] + moved
	combined := val[srcEndB:targetB] + moved
	newStart := sel.Start + utf8.RuneCountInString(val[srcEndB:targetB])
	b.ReplaceRange(Range{Start: sel.Start, End: targetRune}, combined)
	b.SetSelection(Range{Start: newStart, End: newStart + movedRunes})
	return true
}
