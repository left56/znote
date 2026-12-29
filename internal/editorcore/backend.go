// Package editorcore 定义独立于 UI 框架的编辑器核心模型、接口与通用编辑命令。
// 本包不得依赖 github.com/vivaui/viva。
package editorcore

// Range 表示半开区间 [Start, End)，按 Unicode 码点（rune）下标计数。
type Range struct {
	Start int
	End   int
}

// Span 表示半开区间 [Start, End)，按 UTF-8 字节偏移计数。
type Span struct {
	Start int
	End   int
}

// Position 表示零基逻辑行号与列号（列号按 rune 计数）。
type Position struct {
	Line   int
	Column int
}

// CodeOptions 描述语言感知编辑选项（自动缩进、自动闭合括号、注释前缀等）。
type CodeOptions struct {
	TabWidth    int
	HardTabs    bool
	AutoIndent  bool
	AutoClose   bool
	IndentAfter string
	LineComment string
}

// TextBackend 抽象底层文本编辑缓冲，使编辑器核心与块引擎可独立于 Viva 进行单元测试与复用。
type TextBackend interface {
	// String 返回当前完整 UTF-8 文本。
	String() string
	// RuneCount 返回文本中的 Unicode 码点总数。
	RuneCount() int
	// Caret 返回主光标的 rune 下标。
	Caret() int
	// Selection 返回规范化后的主选区（Start <= End，按 rune 计数）。
	Selection() Range
	// Selections 返回全部选区（含主选区），按位置升序且互不重叠。
	Selections() []Range
	// SelectionCount 返回当前选区数量（含主选区，至少为 1）。
	SelectionCount() int
	// SetSelection 设置主选区并清除副选区，结束活跃 IME 组合。
	SetSelection(r Range)
	// SetSelections 批量设置选区，main 为主选区在切片中的索引。
	SetSelections(selections []Range, main int) bool
	// AddSelection 添加一个选区并设为主选区；若与现有选区重叠则自动合并。
	AddSelection(r Range) bool
	// ClearSecondarySelections 清除全部副选区，仅保留主选区。
	ClearSecondarySelections() bool
	// MoveTo 将主光标移动到指定 rune 下标；extend 为 true 时扩展选区。
	MoveTo(runeIndex int, extend bool)
	// Insert 在当前选区/多选区处插入文本。
	Insert(value string)
	// Type 按代码感知选项插入单个输入或提交文本。
	Type(value string)
	// Paste 作为独立撤销单元粘贴文本。
	Paste(value string)
	// DeleteBackward 向后删除。
	DeleteBackward() bool
	// DeleteForward 向前删除。
	DeleteForward() bool
	// ReplaceRange 将指定 rune 区间替换为 value，作为一个撤销单元。
	ReplaceRange(target Range, value string)
	// Undo 撤销上一步编辑。
	Undo() bool
	// Redo 重做下一步编辑。
	Redo() bool
	// CanUndo 是否存在可撤销步骤。
	CanUndo() bool
	// CanRedo 是否存在可重做步骤。
	CanRedo() bool
	// BreakUndoGroup 强制断开连续输入撤销合并组。
	BreakUndoGroup()
	// ByteOffset 将 rune 下标转换为 UTF-8 字节偏移。
	ByteOffset(runeIndex int) int
	// RuneIndex 将 UTF-8 字节偏移转换为 rune 下标。
	RuneIndex(byteOffset int) int
	// Composition 返回当前 IME 组合区间与是否处于组合态。
	Composition() (Range, bool)
	// SetCode 更新语言感知编辑选项。
	SetCode(options CodeOptions)
	// MarkSavePoint 将当前状态标记为已保存基准点。
	MarkSavePoint()
	// AtSavePoint 当前状态是否与保存基准点一致。
	AtSavePoint() bool
}
