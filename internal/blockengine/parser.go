package blockengine

import (
	"fmt"
	"sort"
	"strings"
)

// DocumentIndex 保存单文档的完整行偏移表与块结构索引。
// 每次文本变更后通过 Parse 更新；按行/按偏移查询均为 O(log B)。
type DocumentIndex struct {
	// Text 是构建本次索引所基于的文本快照。
	Text string
	// LineStarts 保存每一零基逻辑行在 Text 中的起始字节偏移。
	LineStarts []int
	// Blocks 按顺序保存全部块元数据。
	Blocks []Block
	// nextIDSeq 用于分配单调递增且不重复的块 ID。
	nextIDSeq int
}

// Parse 扫描文本并构建 DocumentIndex。若传入 previous，则尽量复用已有块的稳定 ID 与折叠状态。
func Parse(text string, previous *DocumentIndex) *DocumentIndex {
	idx := &DocumentIndex{
		Text:       text,
		LineStarts: buildLineStarts(text),
	}
	if previous != nil {
		idx.nextIDSeq = previous.nextIDSeq
		idx.Blocks = make([]Block, 0, min(len(previous.Blocks)+1, len(idx.LineStarts)))
	}

	lineCount := len(idx.LineStarts)
	hasAnyDelimiter := false

	for line, start := range idx.LineStarts {
		if !strings.HasPrefix(text[start:], DelimiterPrefix) {
			continue
		}
		ls, le := idx.lineRange(line)
		lineText := text[ls:le]
		lang, isDelim := ParseDelimiterLine(lineText)
		if !isDelim {
			continue
		}
		hasAnyDelimiter = true

		// 若第一个分隔符出现在第 0 行之后，先把其前面的内容作为隐式首块。
		if len(idx.Blocks) == 0 && line > 0 {
			contentEnd := idx.LineStarts[line] - 1
			if contentEnd < 0 {
				contentEnd = 0
			}
			if contentEnd > 0 && text[contentEnd-1] == '\r' {
				contentEnd--
			}
			b := Block{
				Index:            0,
				Language:         DefaultLanguage,
				HasDelimiter:     false,
				ContentStart:     0,
				ContentEnd:       contentEnd,
				StartLine:        0,
				ContentStartLine: 0,
				EndLine:          line - 1,
			}
			idx.Blocks = append(idx.Blocks, b)
		}

		// 收口上一个块的正文边界与结束行号。
		if n := len(idx.Blocks); n > 0 {
			prev := &idx.Blocks[n-1]
			prev.EndLine = line - 1
			cEnd := idx.LineStarts[line] - 1
			if cEnd < prev.ContentStart {
				cEnd = prev.ContentStart
			}
			if cEnd > prev.ContentStart && text[cEnd-1] == '\r' {
				cEnd--
			}
			prev.ContentEnd = cEnd
		}

		contentStart := len(text)
		contentStartLine := line + 1
		if contentStartLine < lineCount {
			contentStart = idx.LineStarts[contentStartLine]
		} else {
			contentStartLine = line
		}
		idx.Blocks = append(idx.Blocks, Block{
			Index:            len(idx.Blocks),
			Language:         lang,
			HasDelimiter:     true,
			DelimiterStart:   ls,
			DelimiterEnd:     le,
			ContentStart:     contentStart,
			ContentEnd:       len(text),
			StartLine:        line,
			ContentStartLine: contentStartLine,
			EndLine:          lineCount - 1,
		})
	}

	if !hasAnyDelimiter {
		idx.Blocks = append(idx.Blocks, Block{
			Index:            0,
			Language:         DefaultLanguage,
			HasDelimiter:     false,
			ContentStart:     0,
			ContentEnd:       len(text),
			StartLine:        0,
			ContentStartLine: 0,
			EndLine:          max(0, lineCount-1),
		})
	} else if n := len(idx.Blocks); n > 0 {
		last := &idx.Blocks[n-1]
		last.EndLine = max(last.StartLine, lineCount-1)
		last.ContentEnd = len(text)
	}

	for i := range idx.Blocks {
		idx.Blocks[i].Preview = buildPreview(text, idx.Blocks[i])
	}
	idx.reconcileMetadata(previous)
	return idx
}

func buildLineStarts(text string) []int {
	lines := strings.Count(text, "\n") + 1
	starts := make([]int, lines)
	for i := 1; i < lines; i++ {
		start := starts[i-1]
		starts[i] = start + strings.IndexByte(text[start:], '\n') + 1
	}
	return starts
}

func (idx *DocumentIndex) lineRange(line int) (start, end int) {
	if line < 0 || line >= len(idx.LineStarts) {
		return len(idx.Text), len(idx.Text)
	}
	start = idx.LineStarts[line]
	if line+1 < len(idx.LineStarts) {
		end = idx.LineStarts[line+1] - 1
	} else {
		end = len(idx.Text)
	}
	if end > start && idx.Text[end-1] == '\r' {
		end--
	}
	return start, end
}

// reconcileMetadata 在文本重新解析后尽量保持块 ID 和折叠状态的连续性。
func (idx *DocumentIndex) reconcileMetadata(previous *DocumentIndex) {
	if previous == nil || len(previous.Blocks) == 0 {
		for i := range idx.Blocks {
			idx.Blocks[i].ID = idx.allocID()
		}
		return
	}

	// 若块数量一致，直接按顺序继承 ID 与折叠状态，避免编辑正文时丢失折叠状态。
	if len(previous.Blocks) == len(idx.Blocks) {
		for i := range idx.Blocks {
			idx.Blocks[i].ID = previous.Blocks[i].ID
			idx.Blocks[i].Collapsed = previous.Blocks[i].Collapsed
		}
		return
	}

	// 逆序建链，按原顺序取同语言、同摘要的旧块。下标加一，零表示链尾。
	type key struct{ language, preview string }
	head := make(map[key]int, len(previous.Blocks))
	next := make([]int, len(previous.Blocks))
	for i := len(previous.Blocks) - 1; i >= 0; i-- {
		b := &previous.Blocks[i]
		k := key{b.Language, b.Preview}
		next[i] = head[k]
		head[k] = i + 1
	}

	used := make([]bool, len(previous.Blocks))
	for i := range idx.Blocks {
		cur := &idx.Blocks[i]
		k := key{cur.Language, cur.Preview}
		matched := -1
		// 同位置回退可能提前占用了链中的块。
		for j := head[k] - 1; j >= 0; j = next[j] - 1 {
			head[k] = next[j]
			if !used[j] {
				matched = j
				break
			}
		}
		if matched < 0 && i < len(previous.Blocks) && !used[i] && previous.Blocks[i].Language == cur.Language {
			matched = i
		}
		if matched >= 0 {
			used[matched] = true
			cur.ID = previous.Blocks[matched].ID
			cur.Collapsed = previous.Blocks[matched].Collapsed
		} else {
			cur.ID = idx.allocID()
		}
	}
}

func (idx *DocumentIndex) allocID() string {
	idx.nextIDSeq++
	return fmt.Sprintf("blk-%04d", idx.nextIDSeq)
}

func buildPreview(text string, b Block) string {
	if b.ContentStart >= b.ContentEnd || b.ContentStart >= len(text) {
		return "(空块)"
	}
	content := text[b.ContentStart:min(b.ContentEnd, len(text))]
	for rawLine := range strings.SplitSeq(content, "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		const limit = 36
		var prefix [limit + 1]rune
		n := 0
		for _, r := range trimmed {
			if n == limit {
				prefix[n] = '…'
				return string(prefix[:])
			}
			prefix[n] = r
			n++
		}
		return trimmed
	}
	return "(空块)"
}

// BlockAtLine 使用二分查找返回包含指定零基逻辑行的块及其下标。
func (idx *DocumentIndex) BlockAtLine(line int) (*Block, int) {
	if idx == nil || len(idx.Blocks) == 0 {
		return nil, -1
	}
	if line < 0 {
		return &idx.Blocks[0], 0
	}
	pos := sort.Search(len(idx.Blocks), func(i int) bool {
		return idx.Blocks[i].StartLine > line
	}) - 1
	if pos < 0 {
		pos = 0
	}
	return &idx.Blocks[pos], pos
}

// BlockAtOffset 使用二分查找返回包含指定 UTF-8 字节偏移的块及其下标。
func (idx *DocumentIndex) BlockAtOffset(byteOffset int) (*Block, int) {
	if idx == nil || len(idx.LineStarts) == 0 {
		return nil, -1
	}
	if byteOffset < 0 {
		byteOffset = 0
	}
	line := sort.Search(len(idx.LineStarts), func(i int) bool {
		return idx.LineStarts[i] > byteOffset
	}) - 1
	if line < 0 {
		line = 0
	}
	return idx.BlockAtLine(line)
}

// IsDelimiterLine 判断指定逻辑行是否为某个块的分隔符行。
func (idx *DocumentIndex) IsDelimiterLine(line int) (*Block, bool) {
	b, _ := idx.BlockAtLine(line)
	if b == nil || !b.HasDelimiter || b.StartLine != line {
		return nil, false
	}
	return b, true
}

// BlockContent 返回块的正文字符串快照。
func (idx *DocumentIndex) BlockContent(b Block) string {
	if idx == nil || b.ContentStart >= b.ContentEnd || b.ContentStart >= len(idx.Text) {
		return ""
	}
	return idx.Text[b.ContentStart:min(b.ContentEnd, len(idx.Text))]
}

// BlockByID 根据块 ID 查找块及其下标。
func (idx *DocumentIndex) BlockByID(id string) (*Block, int) {
	if idx == nil || id == "" {
		return nil, -1
	}
	for i := range idx.Blocks {
		if idx.Blocks[i].ID == id {
			return &idx.Blocks[i], i
		}
	}
	return nil, -1
}

// FoldedBlockIDs 返回当前所有处于折叠状态的块 ID 列表。
func (idx *DocumentIndex) FoldedBlockIDs() []string {
	if idx == nil {
		return nil
	}
	var ids []string
	for _, b := range idx.Blocks {
		if b.Collapsed {
			ids = append(ids, b.ID)
		}
	}
	return ids
}

// ApplyFoldedBlockIDs 将持久化保存的折叠块 ID 列表应用到当前索引。
func (idx *DocumentIndex) ApplyFoldedBlockIDs(ids []string) {
	if idx == nil || len(ids) == 0 {
		return
	}
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	for i := range idx.Blocks {
		_, ok := set[idx.Blocks[i].ID]
		idx.Blocks[i].Collapsed = ok
	}
}
