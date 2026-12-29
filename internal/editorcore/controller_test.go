package editorcore

import "testing"

func TestPositionAndLineByteRange(t *testing.T) {
	text := "abc\n你好世界\n🚀end"
	pos := PositionAt(text, len("abc\n你好"))
	if pos.Line != 1 || pos.Column != 2 {
		t.Fatalf("PositionAt = %+v, 期望 Line=1 Column=2", pos)
	}
	s, e := LineByteRange(text, 1)
	if text[s:e] != "你好世界" {
		t.Fatalf("LineByteRange(1) = %q, 期望 '你好世界'", text[s:e])
	}
	if got := LineCount(text); got != 3 {
		t.Fatalf("LineCount = %d, 期望 3", got)
	}
}

func TestAddNextOccurrenceAndMultiInsert(t *testing.T) {
	b := NewMemoryBackend("foo bar foo baz foo")
	b.SetSelection(Range{Start: 0, End: 0})
	if !AddNextOccurrence(b) {
		t.Fatal("第一次 AddNextOccurrence 应选中当前词")
	}
	if sel := b.Selection(); sel != (Range{Start: 0, End: 3}) {
		t.Fatalf("选中词区间错误: %+v", sel)
	}
	if !AddNextOccurrence(b) {
		t.Fatal("第二次 AddNextOccurrence 应添加下一个 foo")
	}
	if b.SelectionCount() != 2 {
		t.Fatalf("SelectionCount = %d, 期望 2", b.SelectionCount())
	}
	b.Insert("qux")
	if got := b.String(); got != "qux bar qux baz foo" {
		t.Fatalf("多光标替换结果 = %q", got)
	}
	if !b.Undo() || b.String() != "foo bar foo baz foo" {
		t.Fatalf("撤销后应恢复原文，实际: %q", b.String())
	}
}

func TestAddCursorVertical(t *testing.T) {
	b := NewMemoryBackend("alpha\nbeta!\ngamma")
	b.SetSelection(Range{Start: 2, End: 2})
	if !AddCursorVertical(b, false) {
		t.Fatal("向下添加副光标失败")
	}
	if b.SelectionCount() != 2 {
		t.Fatalf("SelectionCount = %d, 期望 2", b.SelectionCount())
	}
	b.Insert("X")
	if got := b.String(); got != "alXpha\nbeXta!\ngamma" {
		t.Fatalf("多光标插入结果 = %q", got)
	}
}

func TestMoveSelectedTextForwardAndBackward(t *testing.T) {
	b := NewMemoryBackend("hello world!")
	b.SetSelection(Range{Start: 0, End: 5}) // "hello"
	if !MoveSelectedText(b, len("hello world")) {
		t.Fatal("向后拖拽移动失败")
	}
	if got := b.String(); got != " worldhello!" {
		t.Fatalf("向后移动结果 = %q", got)
	}
	if !b.Undo() || b.String() != "hello world!" {
		t.Fatalf("单步撤销应恢复原文，实际: %q", b.String())
	}

	b.SetSelection(Range{Start: 6, End: 11}) // "world"
	if !MoveSelectedText(b, 0) {
		t.Fatal("向前拖拽移动失败")
	}
	if got := b.String(); got != "worldhello !" {
		t.Fatalf("向前移动结果 = %q", got)
	}
}

func TestMoveSelectedTextInsideSelectionIsNoop(t *testing.T) {
	b := NewMemoryBackend("abcdef")
	b.SetSelection(Range{Start: 1, End: 5})
	if MoveSelectedText(b, 3) {
		t.Fatal("拖拽目标位于选区内部时应返回 false")
	}
	if b.String() != "abcdef" {
		t.Fatalf("文本不应发生变化: %q", b.String())
	}
}
