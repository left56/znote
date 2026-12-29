package vivaadapter

import (
	"strings"
	"testing"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
)

func TestWorkspaceBlocksHighlightFoldSearchAndTheme(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if len(a.Index().Blocks) < 5 {
		t.Fatalf("多语言工作区应至少包含 5 个块，实际 %d", len(a.Index().Blocks))
	}

	// 验证 Go / JSON / SQL / Markdown 均能输出非空语法高亮 Run
	var runs []components.CodeEditorRun
	for _, want := range []struct {
		substr string
		lang   string
	}{
		{"package main", blockengine.LangGo},
		{`"service": "znote-poc"`, blockengine.LangJSON},
		{"SELECT u.id, u.name", blockengine.LangSQL},
		{"# znote 工作区草稿", blockengine.LangMarkdown},
	} {
		lineIdx := lineIndexContaining(a.Doc().String(), want.substr)
		if lineIdx < 0 {
			t.Fatalf("未找到测试行: %q", want.substr)
		}
		runs = a.highlightLine(want.lang, lineIdx, want.substr, runs[:0])
		if len(runs) == 0 {
			t.Errorf("语言 %s 的测试行 %q 未生成高亮 Run", want.lang, want.substr)
		}
	}

	// 创建新块并切换语言
	beforeCount := len(a.Index().Blocks)
	a.CreateBlockAfterActive(blockengine.LangGo)
	if len(a.Index().Blocks) != beforeCount+1 {
		t.Fatalf("创建块后数量异常: %d", len(a.Index().Blocks))
	}
	a.ChangeActiveBlockLanguage(blockengine.LangSQL)
	if a.Index().Blocks[a.activeBlock].Language != blockengine.LangSQL {
		t.Fatalf("语言切换失败: %q", a.Index().Blocks[a.activeBlock].Language)
	}

	// 折叠第一个块
	a.ToggleBlockFold(0)
	if !a.Index().Blocks[0].Collapsed {
		t.Fatal("块 0 应已折叠")
	}

	// 测试跨块查找与全部替换（当前块是新建空块，需切换到跨块模式）
	a.OpenFindBar(true)
	a.SetFindScope(FindScopeAllBlocks)
	a.findSession.Query.Insert("znote")
	a.findSession.Replacement.Insert("ZNOTE")
	a.syncFindState()
	if len(a.FindMatches()) == 0 {
		t.Fatal("跨块查找 'znote' 应至少命中 1 处")
	}
	if n := a.findReplaceAll(); n == 0 {
		t.Fatal("findReplaceAll 应至少替换 1 处")
	}
	if !strings.Contains(a.Doc().String(), "ZNOTE") {
		t.Fatal("替换后文档中应包含 'ZNOTE'")
	}
	// 单步撤销应恢复
	if !a.Doc().Undo() {
		t.Fatal("撤销 ReplaceAll 失败")
	}

	// 测试暗色/亮色主题切换
	darkBg := a.Theme().Background
	a.SetDarkTheme(false)
	if a.Theme().Background == darkBg {
		t.Fatal("切换亮色主题后背景色应发生变化")
	}

	// 测试多光标输入
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	a.Doc().AddSelection(text.Range{Start: 2, End: 2})
	a.syncDocumentState()
	if a.Doc().SelectionCount() != 2 || len(a.Snapshot().ExtraCarets) != 1 {
		t.Fatalf("多光标同步异常: count=%d extra=%d", a.Doc().SelectionCount(), len(a.Snapshot().ExtraCarets))
	}

	// 测试选区文本拖拽移动
	a.Doc().SetSelection(text.Range{Start: 0, End: 3})
	if !editorcore.MoveSelectedText(a.backend, a.Doc().ByteOffset(10)) {
		t.Fatal("MoveSelectedText 失败")
	}

	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
}

func TestPersistenceSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	a1, err := NewApp(Options{
		DataDir:         dir,
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err != nil {
		t.Fatalf("第一次启动失败: %v", err)
	}
	a1.Doc().SetSelection(text.Range{Start: 5, End: 5})
	a1.Doc().Insert("持久测试")
	a1.syncDocumentState()
	a1.ToggleBlockFold(0)
	savedCursor := a1.Doc().ByteOffset(a1.Doc().Caret())
	if err := a1.Close(); err != nil {
		t.Fatalf("退出保存失败: %v", err)
	}

	// 第二次启动（不指定 sample，应从磁盘完整恢复）
	a2, err := NewApp(Options{
		DataDir:         dir,
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err != nil {
		t.Fatalf("第二次启动失败: %v", err)
	}
	defer a2.Close()

	if !strings.Contains(a2.Doc().String(), "持久测试") {
		t.Fatal("重启后未恢复编辑内容")
	}
	if gotCursor := a2.Doc().ByteOffset(a2.Doc().Caret()); gotCursor != savedCursor {
		t.Fatalf("重启后光标偏移不一致: got=%d want=%d", gotCursor, savedCursor)
	}
	if !a2.Index().Blocks[0].Collapsed {
		t.Fatal("重启后未恢复块 0 的折叠状态")
	}
}

func TestMousePointerPositioningDragAndCollapseSelection(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	a.SetShowSidebar(true)
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧刷新失败: %v", err)
	}

	// 计算多行目标位置（包含英文行与中英混排行）的真实窗口坐标
	val := a.Doc().String()
	lines := strings.Split(val, "\n")
	if len(lines) < 10 {
		t.Fatalf("示例行数不足: %d", len(lines))
	}

	rectFor := func(runePos int) (float32, float32) {
		a.Doc().SetSelection(text.Range{Start: runePos, End: runePos})
		a.syncDocumentState()
		if err := sess.Frame(); err != nil {
			t.Fatalf("刷新帧失败: %v", err)
		}
		rect, ok := a.Code().CaretBounds()
		if !ok {
			t.Fatalf("位置 %d 的 CaretBounds 不可见", runePos)
		}
		return rect.X + 1, rect.Y + rect.Height/2
	}

	// 目标 1：第 10 行（"import \"fmt\""）中间位置
	line10Start := strings.Index(val, "import \"fmt\"")
	if line10Start < 0 {
		t.Fatal("未找到 import \"fmt\"")
	}
	target1Rune := a.Doc().RuneIndex(line10Start + len("import "))
	x1, y1 := rectFor(target1Rune)

	// 目标 2：第 3 行中文行内某位置（验证多字节中文字符点击列定位准确）
	cjkAnchor := strings.Index(val, "原")
	if cjkAnchor < 0 {
		t.Fatal("未找到中文测试锚点")
	}
	target2Rune := a.Doc().RuneIndex(cjkAnchor)
	x2, y2 := rectFor(target2Rune)

	// 先把光标移回开头，再真实点击目标 1（走完整 Viva painter.placeCaret 链路）
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("重置光标帧刷新失败: %v", err)
	}
	if err := sess.Click(x1, y1); err != nil {
		t.Fatalf("点击目标 1 失败: %v", err)
	}
	if got := a.Doc().Caret(); got != target1Rune {
		t.Fatalf("点击英文行定位错误: got=%d want=%d", got, target1Rune)
	}

	// 真实点击中文混排行目标 2
	if err := sess.Click(x2, y2); err != nil {
		t.Fatalf("点击目标 2 失败: %v", err)
	}
	if got := a.Doc().Caret(); got != target2Rune {
		t.Fatalf("点击中文混排行定位错误: got=%d want=%d", got, target2Rune)
	}

	// 跨行拖动选区（从 target2 到 target1）
	if err := sess.Press(x2, y2); err != nil {
		t.Fatalf("Press 失败: %v", err)
	}
	if err := sess.Move(x1, y1); err != nil {
		t.Fatalf("Move 失败: %v", err)
	}
	if err := sess.Release(x1, y1); err != nil {
		t.Fatalf("Release 失败: %v", err)
	}
	sel := a.Doc().Selection()
	if sel.Start != target2Rune || sel.End != target1Rune {
		t.Fatalf("跨行拖动选区异常: got=[%d:%d] want=[%d:%d]", sel.Start, sel.End, target2Rune, target1Rune)
	}

	// 在已有选区内单击（不拖动）：应取消选区并将光标落在点击位置
	midRune := a.Doc().RuneIndex(strings.Index(val, "func greet"))
	xm, ym := rectFor(midRune)
	// 先重新恢复跨行选区，但保持编辑器在相同滚动位置
	a.Doc().SetSelection(text.Range{Start: target2Rune, End: target1Rune})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("恢复选区帧失败: %v", err)
	}
	if midRune > target2Rune && midRune < target1Rune {
		if err := sess.Click(xm, ym); err != nil {
			t.Fatalf("选区内单击失败: %v", err)
		}
		after := a.Doc().Selection()
		if after.Start != after.End || after.Start != midRune {
			t.Fatalf("选区内单击未正确收起并定位光标: got=[%d:%d] want=%d", after.Start, after.End, midRune)
		}
	}
}

func TestFindScopeCurrentBlockAndAllBlocks(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	// 默认必须为当前块查询模式
	if a.FindScope() != FindScopeCurrentBlock {
		t.Fatalf("默认查找范围应为 FindScopeCurrentBlock，实际: %v", a.FindScope())
	}

	// 跳转到 Go 块（块 1）
	a.JumpToBlock(1)
	a.OpenFindBar(true)
	a.SetFindQuery("name", "item")

	// 当前块内匹配应全部位于 Go 块正文区间内
	curMatches := append([]text.Span(nil), a.FindMatches()...)
	if len(curMatches) == 0 {
		t.Fatal("Go 块内应至少匹配到 'name'")
	}
	goBlock := a.Index().Blocks[1]
	for _, m := range curMatches {
		if m.Start < goBlock.ContentStart || m.End > goBlock.ContentEnd {
			t.Fatalf("当前块查找越界: match=%+v block=[%d:%d]", m, goBlock.ContentStart, goBlock.ContentEnd)
		}
	}

	// 切换到跨块查询后匹配数应严格大于仅 Go 块（SQL 块中也含 name）
	a.SetFindScope(FindScopeAllBlocks)
	allMatches := append([]text.Span(nil), a.FindMatches()...)
	if len(allMatches) <= len(curMatches) {
		t.Fatalf("跨块匹配数(%d)应大于当前块匹配数(%d)", len(allMatches), len(curMatches))
	}

	// 跨块搜索关键词 "json" 不应命中隐藏的 ∞∞∞json 分隔符行
	a.SetFindQuery("json", "JSON")
	for _, m := range a.FindMatches() {
		if a.overlapsDelimiterLine(m.Start, m.End) {
			t.Fatalf("跨块匹配不应包含隐藏分隔符行: %+v", m)
		}
	}

	// 验证分隔符行高亮被隐藏（颜色等于背景色）
	delimLine := goBlock.StartLine
	var runs []components.CodeEditorRun
	runs = a.highlightLine(blockengine.LangGo, delimLine, "∞∞∞go", runs[:0])
	if len(runs) != 1 || runs[0].Color != a.Theme().Background {
		t.Fatalf("分隔符行应使用背景色隐藏，实际 runs=%+v", runs)
	}

	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
}

func TestMultiLineEditingAndMathBlock(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "math",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧刷新失败: %v", err)
	}

	// 1. 验证 Math Block 求值缓存产生正确结果
	mathBlk := a.Index().Blocks[0]
	results := a.evalMathBlock(mathBlk)
	foundSum := false
	for _, r := range results {
		if r.HasValue && strings.Contains(r.Formatted, "km") || r.Formatted == "4 gb" {
			foundSum = true
		}
	}
	if !foundSum {
		t.Fatalf("Math Block 应算出单位换算结果，实际 results=%+v", results)
	}

	// 2. 验证 OnShortcut 触发 Cmd+D 与 Cmd+Shift+L
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, "∞∞∞text\nalpha beta\nalpha gamma\nalpha delta\n")
	a.syncDocumentState()
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(len("∞∞∞text\n")), End: a.Doc().RuneIndex(len("∞∞∞text\nalpha"))})
	res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Text: "l"})
	if !res.Handled || a.Doc().SelectionCount() != 3 {
		t.Fatalf("Cmd+Shift+L 应选中 3 处 alpha: handled=%v count=%d", res.Handled, a.Doc().SelectionCount())
	}

	// 3. 验证多光标下 Left / Right / Enter / Tab 均不丢失副光标
	if r := a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyRight}); !r.Handled || a.Doc().SelectionCount() != 3 {
		t.Fatalf("多光标 KeyRight 后丢失副光标: count=%d", a.Doc().SelectionCount())
	}
	if r := a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyTab}); !r.Handled || a.Doc().SelectionCount() != 3 {
		t.Fatalf("多光标 KeyTab 后丢失副光标: count=%d", a.Doc().SelectionCount())
	}
	if !a.handleMultiCursorPaste("1\n2\n3") {
		t.Fatal("多光标等行粘贴应返回 true")
	}
	if !strings.Contains(a.Doc().String(), "alpha    1") && !strings.Contains(a.Doc().String(), "alpha\t1") {
		t.Fatalf("多光标按行分发粘贴结果异常: %q", a.Doc().String())
	}
}

func lineIndexContaining(doc, substr string) int {
	for i, line := range strings.Split(doc, "\n") {
		if strings.Contains(line, substr) {
			return i
		}
	}
	return -1
}
