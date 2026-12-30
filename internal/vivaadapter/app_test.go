package vivaadapter

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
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

	// 确认块折叠与代码折叠已彻底关闭
	if a.Snapshot().FoldGutter || len(a.Snapshot().FoldedLines) != 0 || len(a.Snapshot().FoldMarkers) != 0 {
		t.Fatalf("折叠功能应已关闭: FoldGutter=%v FoldedLines=%d FoldMarkers=%d",
			a.Snapshot().FoldGutter, len(a.Snapshot().FoldedLines), len(a.Snapshot().FoldMarkers))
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
	if a2.Snapshot().FoldGutter || a2.Index().Blocks[0].Collapsed {
		t.Fatal("折叠已关闭，重启后不应出现折叠状态")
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

	// 验证分隔符行高亮被隐藏（颜色等于所在块实色背景）
	delimLine := goBlock.StartLine
	var runs []components.CodeEditorRun
	runs = a.highlightLine(blockengine.LangGo, delimLine, "∞∞∞go", runs[:0])
	wantDelimColor := blockSurfaceColor(a.darkTheme, goBlock.Index)
	if len(runs) != 1 || runs[0].Color != wantDelimColor {
		t.Fatalf("分隔符行应使用所在块背景色隐藏，期望 %+v，实际 runs=%+v", wantDelimColor, runs)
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
	foundUnit := false
	for _, r := range results {
		if r.HasValue && (r.Formatted == "33.02 cm" || r.Formatted == "130 minutes") {
			foundUnit = true
		}
	}
	if !foundUnit {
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

func TestTwoStageSelectAllAndBlockScopedFormat(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	// 设置自定义多块文档（包含未格式化的 JSON 块和空块）
	doc := "∞∞∞markdown\n# head\n  trailing   \n∞∞∞json\n{\"a\":1,\"b\":2}\n∞∞∞text\n"
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, doc)
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}

	// 定位到 JSON 块（下标 1）
	a.JumpToBlock(1)
	jsonBlk := a.Index().Blocks[1]
	// 第 1 次 Cmd+A：仅选中当前块正文
	res1 := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "a"})
	if !res1.Handled {
		t.Fatal("第一次 Cmd+A 应被处理")
	}
	sel1 := a.Doc().Selection()
	if a.Doc().ByteOffset(sel1.Start) != jsonBlk.ContentStart || a.Doc().ByteOffset(sel1.End) != jsonBlk.ContentEnd {
		t.Fatalf("第一次 Cmd+A 应仅选中当前块正文 [%d,%d]，实际 [%d,%d]",
			jsonBlk.ContentStart, jsonBlk.ContentEnd, a.Doc().ByteOffset(sel1.Start), a.Doc().ByteOffset(sel1.End))
	}

	// 第 2 次 Cmd+A：升级为全文选中
	res2 := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "a"})
	if !res2.Handled {
		t.Fatal("第二次 Cmd+A 应被处理")
	}
	sel2 := a.Doc().Selection()
	if sel2.Start != 0 || sel2.End != a.Doc().RuneCount() {
		t.Fatalf("第二次 Cmd+A 应全选全文 [0,%d]，实际 [%d,%d]", a.Doc().RuneCount(), sel2.Start, sel2.End)
	}

	// 空块两次全选测试
	a.JumpToBlock(2)
	emptyBlk := a.Index().Blocks[2]
	a.SelectAll()
	if s := a.Doc().Selection(); a.Doc().ByteOffset(s.Start) != emptyBlk.ContentStart || s.Start != s.End {
		t.Fatalf("空块第一次全选应保持光标在空块内: %+v", s)
	}
	a.SelectAll()
	if s := a.Doc().Selection(); s.Start != 0 || s.End != a.Doc().RuneCount() {
		t.Fatalf("空块第二次全选应全选全文: %+v", s)
	}

	// 查找栏打开且编辑器未聚焦时，Cmd+A 不应拦截（让查找框原生全选生效）
	a.editorFocused = false
	a.OpenFindBar(false)
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "a"}); res.Handled {
		t.Fatal("查找栏打开且编辑器未聚焦时不应拦截 Cmd+A")
	}
	a.showFind = false

	// 格式化 JSON 块：应只改动 JSON 块，Markdown 块尾随空格保持原样
	a.JumpToBlock(1)
	a.FormatActiveBlock()
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[0]), "  trailing   ") {
		t.Fatalf("格式化当前块不应改动其他块: %q", a.Index().BlockContent(a.Index().Blocks[0]))
	}
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[1]), "  \"a\": 1") {
		t.Fatalf("JSON 块应已被格式化: %q", a.Index().BlockContent(a.Index().Blocks[1]))
	}

	// Alt+Up / Alt+Down 不可越过当前块分隔符行
	firstJSON := a.Index().Blocks[1].ContentStart
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(firstJSON), End: a.Doc().RuneIndex(firstJSON)})
	a.syncDocumentState()
	before := a.Doc().String()
	a.onEditorKey(gfx.KeyEvent{Modifiers: gfx.ModifierAlt, Key: gfx.KeyUp})
	if a.Doc().String() != before {
		t.Fatalf("Alt+Up 不应把块首行移出当前块: %q", a.Doc().String())
	}
	lastJSON := a.Index().Blocks[1].ContentEnd
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(lastJSON), End: a.Doc().RuneIndex(lastJSON)})
	a.syncDocumentState()
	a.onEditorKey(gfx.KeyEvent{Modifiers: gfx.ModifierAlt, Key: gfx.KeyDown})
	if a.Doc().String() != before {
		t.Fatalf("Alt+Down 不应把块末行移出当前块: %q", a.Doc().String())
	}
}

func TestCrossBlockCopyAndPastePreservesBlocks(t *testing.T) {
	a, _ := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	doc := "∞∞∞go\npackage main\nvar x = 1\n∞∞∞json\n{\"ok\": true}\n∞∞∞markdown\n# notes"
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, doc)
	a.syncDocumentState()

	// 从 Go 块第二行选到 JSON 块末尾（跨块复制）
	startB := a.Index().Blocks[0].ContentStart + len("package main\n")
	endB := a.Index().Blocks[1].ContentEnd
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(startB), End: a.Doc().RuneIndex(endB)})
	a.syncDocumentState()

	copied := a.CopyText()
	wantCopied := "∞∞∞go\nvar x = 1\n∞∞∞json\n{\"ok\": true}"
	if copied != wantCopied {
		t.Fatalf("跨块复制文本 = %q, 期望 %q", copied, wantCopied)
	}

	// 将复制内容粘贴到 Markdown 块末尾，应仍保留 Go 与 JSON 块结构
	beforePaste := a.Doc().String()
	mdEnd := a.Index().Blocks[2].ContentEnd
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(mdEnd), End: a.Doc().RuneIndex(mdEnd)})
	a.syncDocumentState()
	if !a.PasteText(copied) {
		t.Fatal("PasteText 应识别并执行跨块粘贴")
	}
	if len(a.Index().Blocks) != 5 || a.Index().Blocks[3].Language != blockengine.LangGo || a.Index().Blocks[4].Language != blockengine.LangJSON {
		t.Fatalf("跨块粘贴后块结构异常: %+v text=%q", a.Index().Blocks, a.Doc().String())
	}

	// 单步 Undo 应完整恢复
	if !a.Doc().Undo() {
		t.Fatal("Undo 跨块粘贴失败")
	}
	a.syncDocumentState()
	if a.Doc().String() != beforePaste {
		t.Fatalf("Undo 后文档未完整还原: %q", a.Doc().String())
	}
}

func TestBackspaceOnEmptyBlockDeletesAndMovesToPrevious(t *testing.T) {
	a, _ := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	doc := "∞∞∞markdown\nfirst block\n∞∞∞go\na"
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, doc)
	a.syncDocumentState()

	// 先清空第二块正文（模拟用户删光内容）
	b1 := a.Index().Blocks[1]
	a.Doc().ReplaceRange(text.Range{Start: a.Doc().RuneIndex(b1.ContentStart), End: a.Doc().RuneIndex(b1.ContentEnd)}, "")
	a.syncDocumentState()
	if len(a.Index().Blocks) != 2 {
		t.Fatalf("清空内容时不应提前删除块: count=%d", len(a.Index().Blocks))
	}

	// 再按一次 Backspace：应删除第二块，光标回到第一块末尾
	res := a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyBackspace})
	if !res.Handled {
		t.Fatal("空块二次 Backspace 应被处理")
	}
	if len(a.Index().Blocks) != 1 {
		t.Fatalf("空块二次 Backspace 后应只剩 1 块，实际 %d (text=%q)", len(a.Index().Blocks), a.Doc().String())
	}
	if a.Doc().ByteOffset(a.Doc().Caret()) != a.Index().Blocks[0].ContentEnd {
		t.Fatalf("光标应回到上一块末尾 %d，实际 %d", a.Index().Blocks[0].ContentEnd, a.Doc().ByteOffset(a.Doc().Caret()))
	}

	// 清空第一块正文后再按 Backspace：不应删除第一块
	b0 := a.Index().Blocks[0]
	a.Doc().ReplaceRange(text.Range{Start: a.Doc().RuneIndex(b0.ContentStart), End: a.Doc().RuneIndex(b0.ContentEnd)}, "")
	a.syncDocumentState()
	a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyBackspace})
	if len(a.Index().Blocks) != 1 || !strings.HasPrefix(a.Doc().String(), "∞∞∞markdown") {
		t.Fatalf("第一块空内容再按 Backspace 不应删除第一块: %q", a.Doc().String())
	}
}

func TestMathResultPillFollowsTextAndClickCopies(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "math",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	var copied string
	a.SetClipboardWriter(func(s string) error {
		copied = s
		return nil
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧渲染失败: %v", err)
	}

	pills := a.MathPills()
	if len(pills) == 0 {
		t.Fatal("Math Block 应渲染至少一个可点击结果胶囊")
	}

	// 找到 "radius = 5" 行对应的胶囊，验证紧跟文本而非贴在窗口右边缘
	var target *MathPillInfo
	for i := range pills {
		if pills[i].CopyText == "5" {
			target = &pills[i]
			break
		}
	}
	if target == nil {
		t.Fatalf("未找到 '5' 对应的结果胶囊: %+v", pills)
	}
	if target.Rect.X > 400 {
		t.Fatalf("结果胶囊应跟随短行文本 'radius = 5'，而不是靠右对齐: rect=%+v", target.Rect)
	}

	caretBefore := a.Doc().Caret()
	clickX := target.Rect.X + target.Rect.Width/2
	clickY := target.Rect.Y + target.Rect.Height/2
	if err := sess.Click(clickX, clickY); err != nil {
		t.Fatalf("点击结果胶囊失败: %v", err)
	}
	if copied != "5" {
		t.Fatalf("点击结果胶囊后剪贴板 = %q, 期望 \"5\" (status=%q)", copied, a.statusNotice)
	}
	if a.Doc().Caret() != caretBefore {
		t.Fatalf("点击结果胶囊不应移动编辑器光标: before=%d after=%d", caretBefore, a.Doc().Caret())
	}
}

func TestContinuousBigTextNavigationViaNativeSession(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	doc := "∞∞∞markdown\nfirst line\n∞∞∞go\npackage main"
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, doc)
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.ClickLabel("MainEditor"); err != nil {
		t.Fatalf("点击编辑器失败: %v", err)
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧失败: %v", err)
	}

	// 1. 真实原生 KeyLeft：从第 2 块开头按左键，跳过隐藏分隔符顺滑落到第 1 块末尾
	b1Start := a.Index().Blocks[1].ContentStart
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(b1Start), End: a.Doc().RuneIndex(b1Start)})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.Driver().Key(gfx.KeyLeft, 0); err != nil {
		t.Fatalf("sess.Driver().Key(KeyLeft) 失败: %v", err)
	}
	if got := a.Doc().ByteOffset(a.Doc().Caret()); got != a.Index().Blocks[0].ContentEnd {
		t.Fatalf("KeyLeft 应跳过分隔符落回上一块末尾 %d，实际 %d", a.Index().Blocks[0].ContentEnd, got)
	}

	// 2. 真实原生 KeyRight：从第 1 块末尾按右键，跳过隐藏分隔符顺滑进入第 2 块开头
	if err := sess.Driver().Key(gfx.KeyRight, 0); err != nil {
		t.Fatalf("sess.Driver().Key(KeyRight) 失败: %v", err)
	}
	if got := a.Doc().ByteOffset(a.Doc().Caret()); got != a.Index().Blocks[1].ContentStart {
		t.Fatalf("KeyRight 应跳过分隔符进入下一块开头 %d，实际 %d", a.Index().Blocks[1].ContentStart, got)
	}

	// 3. 非空块开头按真实 Backspace：不破坏隐藏分隔符
	before := a.Doc().String()
	if err := sess.Driver().Key(gfx.KeyBackspace, 0); err != nil {
		t.Fatalf("sess.Driver().Key(KeyBackspace) 失败: %v", err)
	}
	if a.Doc().String() != before || len(a.Index().Blocks) != 2 {
		t.Fatalf("非空块开头 Backspace 不应删除分隔符: text=%q", a.Doc().String())
	}

	// 4. 在第 1 块末尾按真实 KeyDelete：不吃掉下一块分隔符前换行符
	b0End := a.Index().Blocks[0].ContentEnd
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(b0End), End: a.Doc().RuneIndex(b0End)})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.Driver().Key(gfx.KeyDelete, 0); err != nil {
		t.Fatalf("sess.Driver().Key(KeyDelete) 失败: %v", err)
	}
	if a.Doc().String() != before {
		t.Fatalf("块尾 KeyDelete 不应破坏块分隔符: text=%q", a.Doc().String())
	}

	// 5. 清空第 2 块内容后再按真实 Backspace：删除第 2 块并回到第 1 块最后编辑点（ContentEnd）
	b1 := a.Index().Blocks[1]
	a.Doc().ReplaceRange(text.Range{Start: a.Doc().RuneIndex(b1.ContentStart), End: a.Doc().RuneIndex(b1.ContentEnd)}, "")
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.Driver().Key(gfx.KeyBackspace, 0); err != nil {
		t.Fatalf("空块二次 Backspace 失败: %v", err)
	}
	if len(a.Index().Blocks) != 1 {
		t.Fatalf("空块二次原生 Backspace 后应只剩 1 块，实际 %d (text=%q)", len(a.Index().Blocks), a.Doc().String())
	}
	if got := a.Doc().ByteOffset(a.Doc().Caret()); got != a.Index().Blocks[0].ContentEnd {
		t.Fatalf("空块删除后应回到上一块最后编辑点 %d，实际 %d", a.Index().Blocks[0].ContentEnd, got)
	}

	// 6. 清空第 1 块后再按真实 Backspace：不删除第 1 块
	b0 := a.Index().Blocks[0]
	a.Doc().ReplaceRange(text.Range{Start: a.Doc().RuneIndex(b0.ContentStart), End: a.Doc().RuneIndex(b0.ContentEnd)}, "")
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.ClickLabel("MainEditor"); err != nil {
		t.Fatalf("重新聚焦编辑器失败: %v", err)
	}
	if err := sess.Driver().Key(gfx.KeyBackspace, 0); err != nil {
		t.Fatalf("首块空内容 Backspace 失败: %v", err)
	}
	if len(a.Index().Blocks) != 1 || !strings.HasPrefix(a.Doc().String(), "∞∞∞markdown") {
		t.Fatalf("第 1 块空内容再按 Backspace 不应删除第 1 块: %q", a.Doc().String())
	}

	// 7. 真实 KeyUp / KeyDown 跳过隐藏分隔符
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, "∞∞∞markdown\nline A\n∞∞∞go\nline B")
	a.syncDocumentState()
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(a.Index().Blocks[0].ContentStart), End: a.Doc().RuneIndex(a.Index().Blocks[0].ContentStart)})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	if err := sess.ClickLabel("MainEditor"); err != nil {
		t.Fatalf("重新聚焦编辑器失败: %v", err)
	}
	if err := sess.Driver().Key(gfx.KeyDown, 0); err != nil {
		t.Fatalf("KeyDown 失败: %v", err)
	}
	posDown := editorcore.PositionAt(a.Doc().String(), a.Doc().ByteOffset(a.Doc().Caret()))
	if _, isDelim := a.Index().IsDelimiterLine(posDown.Line); isDelim {
		t.Fatalf("KeyDown 不应停留在隐藏分隔符行: line=%d", posDown.Line)
	}
}

type fakeTestClipboard struct {
	pngBytes []byte
	text     string
}

func (f fakeTestClipboard) HasImage() bool            { return len(f.pngBytes) > 0 }
func (f fakeTestClipboard) ImagePNG() ([]byte, error) { return f.pngBytes, nil }
func (f fakeTestClipboard) Files() ([]string, error)  { return nil, nil }
func (f fakeTestClipboard) Text() (string, error)     { return f.text, nil }

func TestHeynoteFullShortcutsAndBuffers(t *testing.T) {
	a, _ := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	baseCount := len(a.Index().Blocks)

	// ⌘+Enter 下方添加块
	if res := a.OnGlobalKey(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Key: gfx.KeyEnter}); !res.Handled {
		t.Fatal("⌘+Enter 未处理")
	}
	if len(a.Index().Blocks) != baseCount+1 {
		t.Fatalf("⌘+Enter 后块数量异常: %d", len(a.Index().Blocks))
	}

	// ⌥+Enter 上方添加块
	if res := a.OnGlobalKey(gfx.KeyEvent{Modifiers: gfx.ModifierAlt, Key: gfx.KeyEnter}); !res.Handled {
		t.Fatal("⌥+Enter 未处理")
	}
	if len(a.Index().Blocks) != baseCount+2 {
		t.Fatalf("⌥+Enter 后块数量异常: %d", len(a.Index().Blocks))
	}

	// ⌘+Shift+Enter 末尾添加块
	if res := a.OnGlobalKey(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Key: gfx.KeyEnter}); !res.Handled {
		t.Fatal("⌘+Shift+Enter 未处理")
	}
	// ⌥+Shift+Enter 开头添加块
	if res := a.OnGlobalKey(gfx.KeyEvent{Modifiers: gfx.ModifierAlt | gfx.ModifierShift, Key: gfx.KeyEnter}); !res.Handled {
		t.Fatal("⌥+Shift+Enter 未处理")
	}
	if len(a.Index().Blocks) != baseCount+4 {
		t.Fatalf("首尾加块后数量异常: %d", len(a.Index().Blocks))
	}

	// ⌘+⌥+Enter 拆分当前块
	a.Doc().Insert("partA\npartB")
	a.syncDocumentState()
	splitPos := a.Index().Blocks[0].ContentStart + len("partA\n")
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(splitPos), End: a.Doc().RuneIndex(splitPos)})
	a.syncDocumentState()
	beforeSplit := len(a.Index().Blocks)
	if res := a.OnGlobalKey(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierAlt, Key: gfx.KeyEnter}); !res.Handled {
		t.Fatal("⌘+⌥+Enter 未处理")
	}
	if len(a.Index().Blocks) != beforeSplit+1 {
		t.Fatalf("拆分块后数量异常: got=%d want=%d", len(a.Index().Blocks), beforeSplit+1)
	}

	// ⌘+L / ⌘+P / ⌘+Shift+P / ⌘+S 弹窗触发
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "l"}); !res.Handled || a.ActiveModal() != ModalLanguagePicker {
		t.Fatal("⌘+L 应打开语言选择器")
	}
	a.CloseModal()
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "p"}); !res.Handled || a.ActiveModal() != ModalBufferPicker {
		t.Fatal("⌘+P 应打开笔记选择器")
	}
	a.CloseModal()
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Text: "p"}); !res.Handled || a.ActiveModal() != ModalCommandPalette {
		t.Fatal("⌘+Shift+P 应打开命令面板")
	}
	a.CloseModal()
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "s"}); !res.Handled || a.ActiveModal() != ModalMoveBlock {
		t.Fatal("⌘+S 应打开移动当前块弹窗")
	}
	a.CloseModal()

	// ⌘+N 创建新缓冲区
	origBufID := a.Workspace().Index().ActiveBufferID
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "n"}); !res.Handled {
		t.Fatal("⌘+N 应创建新缓冲区")
	}
	if a.Workspace().Index().ActiveBufferID == origBufID {
		t.Fatal("⌘+N 后应自动切换到新缓冲区")
	}

	// 将当前块移动到原缓冲区
	a.Doc().Insert("moved-block-content")
	a.syncDocumentState()
	if !a.MoveActiveBlockToBuffer(origBufID) {
		t.Fatal("MoveActiveBlockToBuffer 失败")
	}
	a.SwitchBuffer(origBufID)
	if !strings.Contains(a.Doc().String(), "moved-block-content") {
		t.Fatalf("目标缓冲区未包含移动过来的块内容: %q", a.Doc().String())
	}

	// 文件夹新建与切换
	a.CreateFolder("测试目录")
	if len(a.Workspace().Index().Folders) < 2 {
		t.Fatal("新建文件夹失败")
	}
}

func TestRichTextInlineImageFlowSelectResizeAndCopy(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "cjk-ime",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	// 构造真实 240x120 RGBA PNG 图片
	img := image.NewRGBA(image.Rect(0, 0, 240, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 240; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 50, G: 168, B: 110, A: 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("编码测试 PNG 失败: %v", err)
	}
	a.SetClipboardProvider(fakeTestClipboard{
		pngBytes: pngBuf.Bytes(),
		text:     "前方文字 ",
	})

	// 1. 在普通 text 块粘贴图文混合内容：应自动将块语言切换为 richtext（「图文」）
	if !a.PasteImageOrMixed("前方文字 ") {
		t.Fatal("PasteImageOrMixed 应返回 true")
	}
	curBlk := a.Index().Blocks[a.activeBlock]
	if curBlk.Language != blockengine.LangRichText {
		t.Fatalf("粘贴图片后应自动切换为 richtext 类型，实际 %q", curBlk.Language)
	}
	if !strings.Contains(a.Index().BlockContent(curBlk), "[[img:assets/") {
		t.Fatalf("块正文应包含内联图片令牌: %q", a.Index().BlockContent(curBlk))
	}

	// 在图片后追加同一行文字与下一行文字，验证“图片即文字”整体编排
	a.Doc().Insert(" 后方文字\n图片下方紧跟的正文行")
	a.markDocumentChanged()

	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧渲染内联图片失败: %v", err)
	}

	// 2. 验证显示投影：图片被投影为单个 PUA rune + Representations 占宽 + 垂直占位行
	proj := a.ensureProjection()
	if len(proj.Images) != 1 {
		t.Fatalf("期望投影出 1 张内联图片，实际 %d", len(proj.Images))
	}
	if len(proj.Representations) != 1 || len(proj.Representations[0].Label) < 10 {
		t.Fatalf("图片应通过 CodeRepresentation 预留水平列宽: %+v", proj.Representations)
	}
	if proj.Images[0].SpacerRows <= 0 {
		t.Fatalf("120px 高图片应预留垂直占位行避免覆盖下方文字: %+v", proj.Images[0])
	}

	// 3. 验证编辑框内实际渲染出图片矩形，且点击图片进入选中态（含缩放锚点）
	rendered := a.InlineImages()
	if len(rendered) != 1 || rendered[0].Rect.Width <= 0 || rendered[0].Rect.Height <= 0 {
		t.Fatalf("编辑框内未渲染出有效图片矩形: %+v", rendered)
	}
	ir := rendered[0].Rect
	if err := sess.Click(ir.X+ir.Width/2, ir.Y+ir.Height/2); err != nil {
		t.Fatalf("点击内联图片失败: %v", err)
	}
	selImg, ok := a.SelectedImage()
	if !ok || !selImg.Selected {
		t.Fatal("点击图片后应进入选中态")
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("渲染选中图片帧失败: %v", err)
	}
	selImg, ok = a.SelectedImage()
	if !ok || selImg.HandleRect.Width <= 0 {
		t.Fatalf("选中图片应生成右下角缩放锚点热区: %+v", selImg)
	}

	// 4. 验证拖拽右下角缩放锚点调整图片宽度（单步 Undo 可还原）
	origWidth := selImg.WidthPx
	hx := selImg.HandleRect.X + selImg.HandleRect.Width/2
	hy := selImg.HandleRect.Y + selImg.HandleRect.Height/2
	if err := sess.Press(hx, hy); err != nil {
		t.Fatalf("按下缩放锚点失败: %v", err)
	}
	if err := sess.Move(hx+80, hy+20); err != nil {
		t.Fatalf("拖动缩放锚点失败: %v", err)
	}
	if err := sess.Release(hx+80, hy+20); err != nil {
		t.Fatalf("释放缩放锚点失败: %v", err)
	}
	resized, ok := a.SelectedImage()
	if !ok || resized.WidthPx <= origWidth {
		t.Fatalf("拖拽缩放后宽度应增大: orig=%d after=%+v", origWidth, resized)
	}
	if !strings.Contains(a.Doc().String(), "|w=") {
		t.Fatalf("缩放后文档令牌应持久化新宽度: %q", a.Doc().String())
	}

	// 5. 验证选中图片后按 ⌘+= / ⌘+- 缩放与 ⌘+Shift+C 复制原图 PNG
	wBeforeKey := resized.WidthPx
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "="}); !res.Handled {
		t.Fatal("选中图片时 ⌘+= 应放大图片")
	}
	if after, ok := a.SelectedImage(); !ok || after.WidthPx != wBeforeKey+40 {
		t.Fatalf("⌘+= 后宽度 = %+v, 期望 %d", after, wBeforeKey+40)
	}
	var copiedPNG []byte
	a.SetClipboardImageWriter(func(data []byte) error {
		copiedPNG = append([]byte(nil), data...)
		return nil
	})
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Text: "c"}); !res.Handled {
		t.Fatal("⌘+Shift+C 应复制选中图片原图")
	}
	if !bytes.Equal(copiedPNG, pngBuf.Bytes()) {
		t.Fatalf("复制出的 PNG 字节不匹配: got=%d want=%d", len(copiedPNG), len(pngBuf.Bytes()))
	}

	// 6. 验证原子键盘操作：取消选中后光标位于图片末尾按 ← 一步跨图，按 Backspace 一步删图，Undo 恢复
	a.ClearSelectedImage()
	imgSpan := a.ensureProjection().Images[0]
	a.Doc().SetSelection(text.Range{Start: imgSpan.DocEndRune, End: imgSpan.DocEndRune})
	a.syncDocumentState()
	if res := a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyBackspace}); !res.Handled {
		t.Fatal("图片末尾 Backspace 应整张删除图片")
	}
	if len(a.ensureProjection().Images) != 0 {
		t.Fatal("Backspace 后应整张删除内联图片")
	}
	if !a.Doc().Undo() {
		t.Fatal("Undo 应恢复刚删除的图片")
	}
	a.syncDocumentState()
	if len(a.ensureProjection().Images) != 1 {
		t.Fatal("Undo 后应恢复 1 张内联图片")
	}
}

func TestCmdEnterViaOnShortcutCreatesAndFocusesNewBlock(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧失败: %v", err)
	}
	beforeCount := len(a.Index().Blocks)

	// 模拟 macOS native.m 实际派发给 OnShortcut 的 Command+Enter（Text 为空，Key=KeyEnter）
	res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Key: gfx.KeyEnter})
	if !res.Handled {
		t.Fatal("OnShortcut 应拦截并处理 Command+Enter")
	}
	if len(a.Index().Blocks) != beforeCount+1 {
		t.Fatalf("Command+Enter 后块数量 = %d, 期望 %d", len(a.Index().Blocks), beforeCount+1)
	}
	if a.activeBlock != 1 {
		t.Fatalf("Command+Enter 后活动块应切入新建块 1，实际 %d", a.activeBlock)
	}

	// 刷新帧后无需手动点击，直接键入文本应落入新建块正文
	if err := sess.Frame(); err != nil {
		t.Fatalf("新建块帧刷新失败: %v", err)
	}
	if err := sess.Type("new block text"); err != nil {
		t.Fatalf("未获得焦点，直接输入失败: %v", err)
	}
	newBlk := a.Index().Blocks[1]
	if got := a.Index().BlockContent(newBlk); !strings.Contains(got, "new block text") {
		t.Fatalf("新块内容 = %q, 期望包含 \"new block text\"", got)
	}
}

func TestPerBlockLineNumbersAndRelativeStatusPos(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	// 块 0 为隐式 Markdown（无顶部多余 ∞∞∞markdown 分隔行）
	if a.Index().Blocks[0].HasDelimiter {
		t.Fatal("默认工作区首块不应带有冗余 ∞∞∞markdown 分隔行")
	}
	if a.Snapshot().LineNumbers {
		t.Fatal("应关闭 Viva 全局连续行号，改用块内独立行号")
	}
	if a.decorations.GutterWidth != 44 {
		t.Fatalf("块内行号栏宽度 = %v, 期望 44", a.decorations.GutterWidth)
	}

	// 验证多个块的首行相对行号均从 1 开始
	for _, bIdx := range []int{0, 1, 2} {
		a.JumpToBlock(bIdx)
		b := a.Index().Blocks[bIdx]
		r := a.Doc().RuneIndex(b.ContentStart)
		a.Doc().SetSelection(text.Range{Start: r, End: r})
		a.syncDocumentState()
		relLine, relCol := a.ActiveBlockRelativePosition()
		if relLine != 1 || relCol != 1 {
			t.Fatalf("块 %d 首行相对位置应为 (1,1)，实际 (%d,%d)", bIdx, relLine, relCol)
		}
	}

	// 切换到块 1（Go）第 3 行，确认状态栏相对行号为 3
	goBlk := a.Index().Blocks[1]
	thirdLineOff := a.Index().LineStarts[goBlk.ContentStartLine+2]
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(thirdLineOff), End: a.Doc().RuneIndex(thirdLineOff)})
	a.syncDocumentState()
	if relLine, _ := a.ActiveBlockRelativePosition(); relLine != 3 {
		t.Fatalf("Go 块第 3 行相对行号应为 3，实际 %d", relLine)
	}

	if err := sess.Frame(); err != nil {
		t.Fatalf("绘制块内独立行号帧失败: %v", err)
	}
}

func TestSidebarSearchFolderRenameAndFloatingFind(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	firstBufID := a.Workspace().Index().ActiveBufferID
	firstFolderID := a.Workspace().Index().Folders[0].ID

	// 重命名文件夹
	a.RenameFolderByID(firstFolderID, "工作目录")
	if got := a.Workspace().Index().Folders[0].Name; got != "工作目录" {
		t.Fatalf("文件夹重命名失败: got=%q", got)
	}

	// 在根目录新建缓冲区（应无多余 ∞∞∞markdown 顶部空行）
	secondBufID := a.CreateBufferInFolder("跨库检索样本", "")
	if secondBufID == "" {
		t.Fatal("CreateBufferInFolder 返回空 ID")
	}
	if a.Index().Blocks[0].HasDelimiter {
		t.Fatal("新建空 Markdown 缓冲区不应包含多余的 ∞∞∞markdown 分隔行")
	}
	a.Doc().Insert("unique_needle_token\n第二行")
	a.syncDocumentState()
	if err := a.SaveNow(); err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	// 移动第二个缓冲区到文件夹
	a.MoveBufferToFolder(secondBufID, firstFolderID)
	if meta := a.Workspace().BufferByID(secondBufID); meta == nil || meta.FolderID != firstFolderID {
		t.Fatalf("移动缓冲区到文件夹失败: %+v", meta)
	}

	// 切回第一个缓冲区，测试跨缓冲区搜索
	a.SwitchBuffer(firstBufID)
	a.SetSidebarTab(SidebarTabSearch)
	hits := a.SearchAcrossBuffers("unique_needle_token")
	if len(hits) != 1 || hits[0].BufferID != secondBufID || hits[0].RelLine != 1 {
		t.Fatalf("跨缓冲区搜索结果异常: %+v", hits)
	}
	a.sidebarSearchQuery = "unique_needle_token"
	if err := sess.Frame(); err != nil {
		t.Fatalf("侧边栏搜索页签渲染失败: %v", err)
	}

	// 打开右上角浮动查找/替换卡片，确认浮窗正常渲染不挤压编辑器
	a.SetSidebarTab(SidebarTabBuffers)
	a.JumpToBlock(1)
	a.OpenFindBar(true)
	a.SetFindQuery("name", "user_name")
	if err := sess.Frame(); err != nil {
		t.Fatalf("浮动查找/替换卡片渲染失败: %v", err)
	}
	if a.editorPaneRect.Width <= 0 || a.editorPaneRect.Height <= 0 {
		t.Fatalf("editorPaneRect 应已记录有效尺寸: %+v", a.editorPaneRect)
	}
}

func TestCustomFindOverlayOneToOneControls(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	// 默认必须忽略大小写、仅当前块查询、关闭全字与正则
	if a.findSession.Options.CaseSensitive || a.findSession.Options.WholeWord || a.findSession.Options.Regexp {
		t.Fatalf("默认查找选项应全为 false: %+v", a.findSession.Options)
	}
	if a.FindScope() != FindScopeCurrentBlock {
		t.Fatalf("默认查找范围应为当前块，实际: %v", a.FindScope())
	}

	// 打开查找替换卡片并渲染帧
	a.JumpToBlock(1)
	a.OpenFindBar(true)
	a.SetFindQuery("name", "user_name")
	if err := sess.Frame(); err != nil {
		t.Fatalf("查找替换卡片渲染失败: %v", err)
	}

	// Find 与 Replace 输入框必须严格左对齐、同宽
	fRect, rRect := a.FindInputRects()
	if fRect.Width <= 0 || rRect.Width <= 0 {
		t.Fatalf("Find/Replace 输入框尺寸无效: find=%+v replace=%+v", fRect, rRect)
	}
	if fRect.X != rRect.X || fRect.Width != rRect.Width {
		t.Fatalf("Find/Replace 输入框必须严格对齐同宽: find=%+v replace=%+v", fRect, rRect)
	}

	// 依次点击 4 个行内开关（查找范围、区分大小写 Aa、全字匹配 ab、正则 .*）
	parts := a.findCanvas.Parts()
	clickPart := func(part int) {
		t.Helper()
		res := a.onFindOverlayPointer(gfx.PointerEvent{
			Kind:   gfx.PointerDown,
			Button: gfx.PointerButtonPrimary,
			Target: parts.At(part),
		})
		if !res.Handled {
			t.Fatalf("点击查找控件 part=%d 未被处理", part)
		}
	}
	clickPart(findPartScope)
	if a.FindScope() != FindScopeAllBlocks {
		t.Fatal("点击查找范围按钮后应切换为跨块")
	}
	clickPart(findPartCase)
	if !a.findSession.Options.CaseSensitive {
		t.Fatal("点击 Aa 后应启用区分大小写")
	}
	clickPart(findPartWholeWord)
	if !a.findSession.Options.WholeWord {
		t.Fatal("点击 ab 后应启用全字匹配")
	}
	clickPart(findPartRegexp)
	if !a.findSession.Options.Regexp {
		t.Fatal("点击 .* 后应启用正则匹配")
	}
	clickPart(findPartToggleReplace)
	if a.findReplacing {
		t.Fatal("点击展开/收起箭头后应折叠替换行")
	}
	clickPart(findPartClose)
	if a.showFind {
		t.Fatal("点击 × 后应关闭查找栏")
	}
}

func TestZeroBlankLineDisplayProjectionAndTabClose(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧渲染失败: %v", err)
	}

	// 1. 验证显示投影完全移除 ∞∞∞ 分隔符行，每个块顶部零空行
	proj := a.ensureProjection()
	if strings.Contains(proj.Text, "∞∞∞") {
		t.Fatalf("显示投影不应包含任何 ∞∞∞ 分隔符行: %q", proj.Text)
	}
	if len(proj.Blocks) < 3 {
		t.Fatalf("期望至少 3 个投影块，实际 %d", len(proj.Blocks))
	}
	if proj.Blocks[0].DispStartLine != 0 {
		t.Fatalf("首块应从第 0 行开始，无顶部空行，实际 %d", proj.Blocks[0].DispStartLine)
	}
	for i := 1; i < len(proj.Blocks); i++ {
		wantStart := proj.Blocks[i-1].DispEndLine + 1
		if proj.Blocks[i].DispStartLine != wantStart {
			t.Fatalf("块 %d 与块 %d 之间存在多余空行: prevEnd=%d curStart=%d", i-1, i, proj.Blocks[i-1].DispEndLine, proj.Blocks[i].DispStartLine)
		}
	}

	// 2. 点击第 2 块（Go 块）"package main" 位置并键入，验证映射回 a.doc 精确无误
	goBlk := a.Index().Blocks[1]
	targetDocByte := goBlk.ContentStart + len("package ")
	targetDocRune := a.Doc().RuneIndex(targetDocByte)
	a.Doc().SetSelection(text.Range{Start: targetDocRune, End: targetDocRune})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("定位帧刷新失败: %v", err)
	}
	caretRect, ok := a.Code().CaretBounds()
	if !ok {
		t.Fatal("Go 块目标位置 CaretBounds 不可见")
	}
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	a.syncDocumentState()
	if err := sess.Frame(); err != nil {
		t.Fatalf("重置光标帧失败: %v", err)
	}
	if err := sess.Click(caretRect.X+1, caretRect.Y+caretRect.Height/2); err != nil {
		t.Fatalf("点击 Go 块目标位置失败: %v", err)
	}
	if got := a.Doc().ByteOffset(a.Doc().Caret()); got != targetDocByte {
		t.Fatalf("投影点击映射偏移错误: got=%d want=%d", got, targetDocByte)
	}
	if err := sess.Type("demo_"); err != nil {
		t.Fatalf("在 Go 块内键入失败: %v", err)
	}
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[1]), "package demo_main") {
		t.Fatalf("编辑 Go 块后内容异常: %q", a.Index().BlockContent(a.Index().Blocks[1]))
	}

	// 3. 验证标题栏 Tab 关闭按钮（点击 × 仅关闭标签，不删除缓冲区）与 Cmd+W
	secondID := a.CreateBuffer("临时笔记")
	if err := sess.Frame(); err != nil {
		t.Fatalf("新建缓冲区帧刷新失败: %v", err)
	}
	if len(a.OpenTabs()) != 2 {
		t.Fatalf("期望 2 个打开标签，实际 %d", len(a.OpenTabs()))
	}
	if err := sess.ClickLabel("关闭标签 临时笔记"); err != nil {
		t.Fatalf("点击标签关闭按钮失败: %v", err)
	}
	if len(a.OpenTabs()) != 1 {
		t.Fatalf("关闭后期望 1 个打开标签，实际 %d", len(a.OpenTabs()))
	}
	if a.Workspace().BufferByID(secondID) == nil {
		t.Fatal("关闭标签不应删除左侧栏/磁盘中的缓冲区")
	}
	// 从左侧栏点击重新打开该缓冲区，标签应重新出现
	if !a.SwitchBuffer(secondID) || len(a.OpenTabs()) != 2 {
		t.Fatalf("重新打开缓冲区后期望 2 个标签，实际 %d", len(a.OpenTabs()))
	}
	// 测试 Cmd+W 关闭当前标签
	res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "w"})
	if !res.Handled || len(a.OpenTabs()) != 1 {
		t.Fatalf("Cmd+W 应关闭当前标签: handled=%v tabs=%d", res.Handled, len(a.OpenTabs()))
	}

	// 4. 验证收起/展开侧边栏两种标题栏布局均可正常渲染
	a.SetShowSidebar(false)
	if err := sess.Frame(); err != nil {
		t.Fatalf("收起侧边栏帧刷新失败: %v", err)
	}
	a.SetShowSidebar(true)
	if err := sess.Frame(); err != nil {
		t.Fatalf("展开侧边栏帧刷新失败: %v", err)
	}
}

func TestHeynoteDocsLanguagesFeaturesAndColorSwatches(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "polyglot",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	var copied string
	a.SetClipboardWriter(func(s string) error {
		copied = s
		return nil
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("polyglot 首帧渲染失败: %v", err)
	}

	// 1. 验证行内颜色预览色块渲染与点击复制（#3f9f6d / rgb(...) / hsl(...)）
	swatches := a.ColorSwatches()
	if len(swatches) < 3 {
		t.Fatalf("CSS 块应渲染至少 3 个行内颜色色块，实际 %d (%+v)", len(swatches), swatches)
	}
	target := swatches[0]
	if err := sess.Click(target.Rect.X+target.Rect.Width/2, target.Rect.Y+target.Rect.Height/2); err != nil {
		t.Fatalf("点击颜色色块失败: %v", err)
	}
	if copied != target.Text {
		t.Fatalf("点击色块后剪贴板 = %q, 期望 %q", copied, target.Text)
	}

	// 2. 验证语言选择器别名搜索（py -> Python, rs -> Rust）
	a.OpenModal(ModalLanguagePicker)
	a.SetModalQuery("py")
	items := a.currentModalItems()
	if len(items) == 0 || !strings.HasPrefix(items[0].subtitle, blockengine.LangPython) {
		t.Fatalf("语言选择器搜索 'py' 应命中 python: %+v", items)
	}
	a.SetModalQuery("rs")
	items = a.currentModalItems()
	foundRust := false
	for _, it := range items {
		if strings.HasPrefix(it.subtitle, blockengine.LangRust) {
			foundRust = true
		}
	}
	if !foundRust {
		t.Fatalf("语言选择器搜索 'rs' 应命中 rust: %+v", items)
	}
	a.CloseModal()

	// 3. 验证 ⌘+P 中输入 '>' 自动切换为命令面板
	a.OpenModal(ModalBufferPicker)
	a.SetModalQuery(">base64")
	if a.ActiveModal() != ModalCommandPalette {
		t.Fatalf("⌘+P 输入 '>' 应切换至命令面板，实际 %v", a.ActiveModal())
	}
	a.CloseModal()

	// 4. 验证 ⌘+Shift+F 打开全局搜索、⌘+, 打开偏好设置、⌘+=/⌘+-/⌘+0 缩放字号
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Text: "f"}); !res.Handled || a.SidebarTab() != SidebarTabSearch {
		t.Fatal("⌘+Shift+F 应打开侧边栏全局搜索")
	}
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: ","}); !res.Handled || a.ActiveModal() != ModalSettings {
		t.Fatal("⌘+, 应打开偏好设置弹窗")
	}
	a.CloseModal()
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "="}); !res.Handled || a.FontSize() != 15 {
		t.Fatalf("⌘+= 应放大字号至 15，实际 %v", a.FontSize())
	}
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "-"}); !res.Handled || a.FontSize() != 14 {
		t.Fatalf("⌘+- 应缩小字号至 14，实际 %v", a.FontSize())
	}
	a.SetFontSize(18)
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "0"}); !res.Handled || a.FontSize() != 14 {
		t.Fatalf("⌘+0 应重置字号至 14，实际 %v", a.FontSize())
	}

	// 5. 验证空默认块粘贴 JSON 自动识别并切换语言
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, "")
	a.syncDocumentState()
	if !a.PasteText(`{"auto": true, "count": 3}`) {
		t.Fatal("空默认块粘贴合法 JSON 应自动识别并处理")
	}
	if a.Index().Blocks[0].Language != blockengine.LangJSON {
		t.Fatalf("自动识别后语言应为 json，实际 %q", a.Index().Blocks[0].Language)
	}

	// 6. 验证 ⌘+Shift+X 复选框切换、块复制、块移动、Base64 转换
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, "∞∞∞markdown\n- [ ] task one\n∞∞∞text\nhello")
	a.syncDocumentState()
	a.JumpToBlock(0)
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta | gfx.ModifierShift, Text: "x"}); !res.Handled || !strings.Contains(a.Doc().String(), "- [x] task one") {
		t.Fatalf("⌘+Shift+X 切换复选框失败: %q", a.Doc().String())
	}
	a.JumpToBlock(1)
	if !a.MoveActiveBlock(-1) || a.Index().Blocks[0].Language != blockengine.LangText {
		t.Fatalf("上移块失败: %+v", a.Index().Blocks)
	}
	beforeDup := len(a.Index().Blocks)
	a.DuplicateActiveBlock()
	if len(a.Index().Blocks) != beforeDup+1 {
		t.Fatalf("复制当前块后数量异常: %d", len(a.Index().Blocks))
	}
	if !a.ApplyTextTransform("Base64 编码", func(s string) (string, error) { return editorcore.Base64Encode(s), nil }) {
		t.Fatal("Base64 转换失败")
	}
	if !strings.Contains(a.Doc().String(), "aGVsbG8=") {
		t.Fatalf("Base64 结果异常: %q", a.Doc().String())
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
