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

// AddNextOccurrenceInRange 优先在 [scopeStartB, scopeEndB) 范围内查找下一个匹配项并加入多选区。
// 若无选区则先选中光标所在单词；若限定范围内已无未选匹配且 allowWrapGlobal 为 true，则回退全文查找。
func AddNextOccurrenceInRange(b TextBackend, scopeStartB, scopeEndB int, allowWrapGlobal bool) bool {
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

	sStart := clamp(scopeStartB, 0, len(val))
	sEnd := clamp(scopeEndB, sStart, len(val))
	searchFrom := max(sStart, b.ByteOffset(existing[len(existing)-1].End))
	if searchFrom < sEnd {
		if idx := findNextUnusedInBounds(b, val, needle, searchFrom, sEnd, existingSet); idx.Start != idx.End {
			return b.AddSelection(idx)
		}
	}
	if sEnd > sStart {
		if idx := findNextUnusedInBounds(b, val, needle, sStart, sEnd, existingSet); idx.Start != idx.End {
			return b.AddSelection(idx)
		}
	}
	if allowWrapGlobal {
		if idx := findNextUnusedOccurrence(b, val, needle, 0, existingSet); idx.Start != idx.End {
			return b.AddSelection(idx)
		}
	}
	return false
}

func findNextUnusedInBounds(b TextBackend, val, needle string, from, limit int, existing map[Range]struct{}) Range {
	sub := val[:limit]
	pos := clamp(from, 0, len(sub))
	for pos <= len(sub)-len(needle) {
		found := strings.Index(sub[pos:], needle)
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

// AddAllOccurrencesInRange 实现 Cmd+Shift+L：一次性选中 [scopeStartB, scopeEndB) 内的全部相同文本。
func AddAllOccurrencesInRange(b TextBackend, scopeStartB, scopeEndB int) int {
	if b == nil {
		return 0
	}
	if _, composing := b.Composition(); composing {
		return 0
	}
	primary := b.Selection()
	if primary.Start == primary.End {
		word := WordRangeAt(b, primary.Start)
		if word.Start == word.End {
			return 0
		}
		primary = word
	}
	val := b.String()
	sb := b.ByteOffset(primary.Start)
	eb := b.ByteOffset(primary.End)
	if eb <= sb || eb > len(val) {
		return 0
	}
	needle := val[sb:eb]
	if needle == "" {
		return 0
	}

	sStart := clamp(scopeStartB, 0, len(val))
	sEnd := clamp(scopeEndB, sStart, len(val))
	var sels []Range
	mainIdx := 0
	pos := sStart
	for pos <= sEnd-len(needle) {
		found := strings.Index(val[pos:sEnd], needle)
		if found < 0 {
			break
		}
		ms := pos + found
		me := ms + len(needle)
		r := Range{Start: b.RuneIndex(ms), End: b.RuneIndex(me)}
		if r == primary {
			mainIdx = len(sels)
		}
		sels = append(sels, r)
		pos = me
	}
	if len(sels) == 0 {
		return 0
	}
	b.SetSelections(sels, mainIdx)
	return len(sels)
}

// SplitSelectionIntoLineCursors 实现 Alt+Shift+I：将当前多行选区拆分为每一行行尾一个光标。
func SplitSelectionIntoLineCursors(b TextBackend) bool {
	if b == nil {
		return false
	}
	if _, composing := b.Composition(); composing {
		return false
	}
	sel := b.Selection()
	if sel.Start == sel.End {
		return false
	}
	val := b.String()
	startPos := PositionAt(val, b.ByteOffset(sel.Start))
	endByte := b.ByteOffset(sel.End)
	// 若选区正好在行首结束（即上一行末尾换行之后），不把下一空行包含进来。
	if endByte > 0 && endByte <= len(val) && val[endByte-1] == '\n' {
		endByte--
	}
	endPos := PositionAt(val, endByte)
	if endPos.Line < startPos.Line {
		return false
	}

	sels := make([]Range, 0, endPos.Line-startPos.Line+1)
	for line := startPos.Line; line <= endPos.Line; line++ {
		_, le := LineByteRange(val, line)
		ri := b.RuneIndex(le)
		sels = append(sels, Range{Start: ri, End: ri})
	}
	if len(sels) == 0 {
		return false
	}
	return b.SetSelections(sels, len(sels)-1)
}

// BuildColumnSelections 根据起止行列计算矩形/列选区集合（用于 Alt+Shift+拖动）。
func BuildColumnSelections(b TextBackend, startPos, endPos Position) ([]Range, int) {
	val := b.String()
	minLine, maxLine := startPos.Line, endPos.Line
	if minLine > maxLine {
		minLine, maxLine = maxLine, minLine
	}
	minCol, maxCol := startPos.Column, endPos.Column
	if minCol > maxCol {
		minCol, maxCol = maxCol, minCol
	}

	totalLines := LineCount(val)
	if minLine < 0 {
		minLine = 0
	}
	if maxLine >= totalLines {
		maxLine = totalLines - 1
	}

	sels := make([]Range, 0, maxLine-minLine+1)
	mainIdx := 0
	for line := minLine; line <= maxLine; line++ {
		ls, le := LineByteRange(val, line)
		lineText := val[ls:le]
		sb := byteOffsetAtColumn(lineText, minCol)
		eb := byteOffsetAtColumn(lineText, maxCol)
		r := Range{
			Start: b.RuneIndex(ls + sb),
			End:   b.RuneIndex(ls + eb),
		}
		if line == endPos.Line {
			mainIdx = len(sels)
		}
		sels = append(sels, r)
	}
	return sels, mainIdx
}

func byteOffsetAtColumn(line string, col int) int {
	if col <= 0 {
		return 0
	}
	at := 0
	for c := 0; c < col && at < len(line); c++ {
		_, size := utf8.DecodeRuneInString(line[at:])
		at += size
	}
	return at
}

// MoveAllSelectionsHorizontal 在保持所有副光标不丢失的前提下，同步左/右移动所有光标或扩展选区。
func MoveAllSelectionsHorizontal(b TextBackend, dir int, extend bool) bool {
	if b == nil || dir == 0 {
		return false
	}
	if _, composing := b.Composition(); composing {
		return false
	}
	sels := b.Selections()
	if len(sels) == 0 {
		return false
	}
	primary := b.Selection()
	maxRune := b.RuneCount()
	next := make([]Range, len(sels))
	mainIdx := 0
	for i, s := range sels {
		if s == primary {
			mainIdx = i
		}
		if extend {
			caret := clamp(s.End+dir, 0, maxRune)
			next[i] = Range{Start: s.Start, End: caret}
			continue
		}
		if s.Start != s.End {
			pos := s.Start
			if dir > 0 {
				pos = s.End
			}
			next[i] = Range{Start: pos, End: pos}
		} else {
			pos := clamp(s.Start+dir, 0, maxRune)
			next[i] = Range{Start: pos, End: pos}
		}
	}
	return b.SetSelections(next, mainIdx)
}

// MoveAllSelectionsLineBoundary 在保持所有副光标的前提下，同步移动到各自行首或行尾。
func MoveAllSelectionsLineBoundary(b TextBackend, toEnd bool, extend bool) bool {
	if b == nil {
		return false
	}
	if _, composing := b.Composition(); composing {
		return false
	}
	val := b.String()
	sels := b.Selections()
	primary := b.Selection()
	next := make([]Range, len(sels))
	mainIdx := 0
	for i, s := range sels {
		if s == primary {
			mainIdx = i
		}
		pos := PositionAt(val, b.ByteOffset(s.End))
		ls, le := LineByteRange(val, pos.Line)
		target := ls
		if toEnd {
			target = le
		}
		tr := b.RuneIndex(target)
		if extend {
			next[i] = Range{Start: s.Start, End: tr}
		} else {
			next[i] = Range{Start: tr, End: tr}
		}
	}
	return b.SetSelections(next, mainIdx)
}
