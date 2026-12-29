package editorcore

import (
	"sort"
	"strings"
	"unicode/utf8"
)

// memoryHistoryItem 保存一次可撤销/重做的文本快照。
type memoryHistoryItem struct {
	text   string
	anchor int
	caret  int
}

// MemoryBackend 是纯 Go 实现的 TextBackend，用于编辑器核心、块引擎与无 UI 单元测试。
type MemoryBackend struct {
	runes        []rune
	anchor       int
	caret        int
	secondary    []Range
	composition  Range
	composing    bool
	code         CodeOptions
	history      []memoryHistoryItem
	historyIndex int
	saveIndex    int
}

// NewMemoryBackend 创建一个初始文本为 initial、光标位于末尾的内存文本后端。
func NewMemoryBackend(initial string) *MemoryBackend {
	rs := []rune(initial)
	m := &MemoryBackend{
		runes:  rs,
		anchor: len(rs),
		caret:  len(rs),
	}
	m.history = []memoryHistoryItem{{text: initial, anchor: m.anchor, caret: m.caret}}
	m.historyIndex = 0
	m.saveIndex = 0
	return m
}

func (m *MemoryBackend) pushHistory() {
	if m.historyIndex < len(m.history)-1 {
		m.history = m.history[:m.historyIndex+1]
		if m.saveIndex > m.historyIndex {
			m.saveIndex = -1
		}
	}
	m.history = append(m.history, memoryHistoryItem{
		text:   string(m.runes),
		anchor: m.anchor,
		caret:  m.caret,
	})
	m.historyIndex = len(m.history) - 1
}

func (m *MemoryBackend) String() string { return string(m.runes) }

func (m *MemoryBackend) RuneCount() int { return len(m.runes) }

func (m *MemoryBackend) Caret() int { return m.caret }

func (m *MemoryBackend) Selection() Range {
	return normalizeRange(Range{Start: m.anchor, End: m.caret}, len(m.runes))
}

func (m *MemoryBackend) Selections() []Range {
	all := make([]Range, 0, 1+len(m.secondary))
	all = append(all, m.Selection())
	all = append(all, m.secondary...)
	sort.Slice(all, func(i, j int) bool {
		if all[i].Start != all[j].Start {
			return all[i].Start < all[j].Start
		}
		return all[i].End < all[j].End
	})
	return all
}

func (m *MemoryBackend) SelectionCount() int { return 1 + len(m.secondary) }

func (m *MemoryBackend) SetSelection(r Range) {
	a := clamp(r.Start, 0, len(m.runes))
	c := clamp(r.End, 0, len(m.runes))
	m.anchor, m.caret = a, c
	m.secondary = nil
	m.composing = false
}

func (m *MemoryBackend) SetSelections(selections []Range, main int) bool {
	if len(selections) == 0 {
		m.ClearSecondarySelections()
		return false
	}
	if m.composing || main < 0 || main >= len(selections) {
		return false
	}
	type tagged struct {
		r    Range
		main bool
	}
	items := make([]tagged, len(selections))
	for i, s := range selections {
		items[i] = tagged{
			r:    normalizeRange(s, len(m.runes)),
			main: i == main,
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].r.Start != items[j].r.Start {
			return items[i].r.Start < items[j].r.Start
		}
		return items[i].r.End < items[j].r.End
	})
	merged := items[:0]
	for _, it := range items {
		if len(merged) > 0 {
			last := &merged[len(merged)-1]
			if it.r.Start < last.r.End || it.r.Start == last.r.Start {
				if it.r.End > last.r.End {
					last.r.End = it.r.End
				}
				last.main = last.main || it.main
				continue
			}
		}
		merged = append(merged, it)
	}
	m.secondary = nil
	for _, it := range merged {
		if it.main {
			m.anchor, m.caret = it.r.Start, it.r.End
		} else {
			m.secondary = append(m.secondary, it.r)
		}
	}
	return true
}

func (m *MemoryBackend) AddSelection(r Range) bool {
	if m.composing {
		return false
	}
	all := append(m.Selections(), r)
	return m.SetSelections(all, len(all)-1)
}

func (m *MemoryBackend) ClearSecondarySelections() bool {
	if len(m.secondary) == 0 {
		return false
	}
	m.secondary = nil
	return true
}

func (m *MemoryBackend) MoveTo(runeIndex int, extend bool) {
	idx := clamp(runeIndex, 0, len(m.runes))
	if extend {
		m.caret = idx
	} else {
		m.anchor, m.caret = idx, idx
	}
	m.secondary = nil
	m.composing = false
}

func (m *MemoryBackend) Insert(value string) {
	ins := []rune(value)
	if len(m.secondary) > 0 && !m.composing {
		type item struct {
			r    Range
			main bool
		}
		primary := m.Selection()
		all := make([]item, 0, 1+len(m.secondary))
		all = append(all, item{r: primary, main: true})
		for _, s := range m.secondary {
			all = append(all, item{r: s})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].r.Start < all[j].r.Start })
		var next []rune
		cursor := 0
		shift := 0
		var newSec []Range
		for _, it := range all {
			next = append(next, m.runes[cursor:it.r.Start]...)
			next = append(next, ins...)
			pos := it.r.Start + shift + len(ins)
			if it.main {
				m.anchor, m.caret = pos, pos
			} else {
				newSec = append(newSec, Range{Start: pos, End: pos})
			}
			shift += len(ins) - (it.r.End - it.r.Start)
			cursor = it.r.End
		}
		next = append(next, m.runes[cursor:]...)
		m.runes = next
		m.secondary = newSec
		m.pushHistory()
		return
	}
	sel := m.Selection()
	m.replaceRunes(sel, ins)
	pos := sel.Start + len(ins)
	m.anchor, m.caret = pos, pos
	m.composing = false
	m.pushHistory()
}

func (m *MemoryBackend) Type(value string) { m.Insert(value) }

func (m *MemoryBackend) Paste(value string) { m.Insert(value) }

func (m *MemoryBackend) DeleteBackward() bool {
	if len(m.secondary) == 0 {
		sel := m.Selection()
		if sel.Start != sel.End {
			m.replaceRunes(sel, nil)
			m.anchor, m.caret = sel.Start, sel.Start
			m.pushHistory()
			return true
		}
		if sel.Start == 0 {
			return false
		}
		m.replaceRunes(Range{Start: sel.Start - 1, End: sel.Start}, nil)
		m.anchor, m.caret = sel.Start-1, sel.Start-1
		m.pushHistory()
		return true
	}
	m.Insert("")
	return true
}

func (m *MemoryBackend) DeleteForward() bool {
	sel := m.Selection()
	if sel.Start != sel.End {
		m.replaceRunes(sel, nil)
		m.anchor, m.caret = sel.Start, sel.Start
		m.pushHistory()
		return true
	}
	if sel.End >= len(m.runes) {
		return false
	}
	m.replaceRunes(Range{Start: sel.Start, End: sel.Start + 1}, nil)
	m.pushHistory()
	return true
}

func (m *MemoryBackend) ReplaceRange(target Range, value string) {
	t := normalizeRange(target, len(m.runes))
	ins := []rune(value)
	m.replaceRunes(t, ins)
	m.secondary = nil
	pos := t.Start + len(ins)
	m.anchor, m.caret = pos, pos
	m.composing = false
	m.pushHistory()
}

func (m *MemoryBackend) replaceRunes(target Range, ins []rune) {
	next := make([]rune, 0, len(m.runes)-(target.End-target.Start)+len(ins))
	next = append(next, m.runes[:target.Start]...)
	next = append(next, ins...)
	next = append(next, m.runes[target.End:]...)
	m.runes = next
}

func (m *MemoryBackend) Undo() bool {
	if !m.CanUndo() {
		return false
	}
	m.historyIndex--
	it := m.history[m.historyIndex]
	m.runes = []rune(it.text)
	m.anchor, m.caret = clamp(it.anchor, 0, len(m.runes)), clamp(it.caret, 0, len(m.runes))
	m.secondary = nil
	m.composing = false
	return true
}

func (m *MemoryBackend) Redo() bool {
	if !m.CanRedo() {
		return false
	}
	m.historyIndex++
	it := m.history[m.historyIndex]
	m.runes = []rune(it.text)
	m.anchor, m.caret = clamp(it.anchor, 0, len(m.runes)), clamp(it.caret, 0, len(m.runes))
	m.secondary = nil
	m.composing = false
	return true
}

func (m *MemoryBackend) CanUndo() bool { return m.historyIndex > 0 }

func (m *MemoryBackend) CanRedo() bool { return m.historyIndex < len(m.history)-1 }

func (m *MemoryBackend) BreakUndoGroup() {}

func (m *MemoryBackend) ByteOffset(runeIndex int) int {
	idx := clamp(runeIndex, 0, len(m.runes))
	offset := 0
	for i := 0; i < idx; i++ {
		offset += utf8.RuneLen(m.runes[i])
	}
	return offset
}

func (m *MemoryBackend) RuneIndex(byteOffset int) int {
	s := string(m.runes)
	b := clamp(byteOffset, 0, len(s))
	return utf8.RuneCountInString(s[:b])
}

func (m *MemoryBackend) Composition() (Range, bool) { return m.composition, m.composing }

func (m *MemoryBackend) SetCode(options CodeOptions) { m.code = options }

func (m *MemoryBackend) MarkSavePoint() { m.saveIndex = m.historyIndex }

func (m *MemoryBackend) AtSavePoint() bool { return m.saveIndex == m.historyIndex }

func normalizeRange(r Range, maxLen int) Range {
	a := clamp(r.Start, 0, maxLen)
	b := clamp(r.End, 0, maxLen)
	if a > b {
		return Range{Start: b, End: a}
	}
	return Range{Start: a, End: b}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// TrimTrailingNewlines 供内部测试辅助使用。
func TrimTrailingNewlines(s string) string {
	return strings.TrimRight(s, "\r\n")
}
