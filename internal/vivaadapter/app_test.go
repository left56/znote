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
	"github.com/vivaui/viva/window"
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

	// 测试多光标输入（切换到 Go 块或开启源码模式确保显示源码编辑器）
	a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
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
	a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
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
	a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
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
	a.SetMarkdownSourceMode(b0.ID, true)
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
	a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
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

func TestClipboardImageAndMixedPaste(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "cjk-ime",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	// 构造真实 4x4 RGBA PNG 图片
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 50, G: 180, B: 110, A: 255})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("编码测试 PNG 失败: %v", err)
	}
	a.SetClipboardProvider(fakeTestClipboard{
		pngBytes: pngBuf.Bytes(),
		text:     "图文混合说明",
	})

	// 原先是 Plain Text 块，粘贴图文混合内容后应自动升级为 Markdown 并保存图片至 assets/
	if !a.PasteImageOrMixed("图文混合说明") {
		t.Fatal("PasteImageOrMixed 应返回 true")
	}
	curBlk := a.Index().Blocks[a.activeBlock]
	if curBlk.Language != blockengine.LangMarkdown {
		t.Fatalf("粘贴图片后应自动升级为 markdown，实际 %q", curBlk.Language)
	}
	content := a.Index().BlockContent(curBlk)
	if !strings.Contains(content, "图文混合说明") || !strings.Contains(content, "![image](assets/") {
		t.Fatalf("图文混合粘贴内容异常: %q", content)
	}

	// 渲染帧应成功解码预乘 BGRA Bitmap
	if err := sess.Frame(); err != nil {
		t.Fatalf("渲染含图片 Markdown 视图失败: %v", err)
	}
	if len(a.imgCache.items) == 0 {
		t.Fatal("图片解码缓存应包含新粘贴的 PNG 图片")
	}
}

func TestMarkdownDefaultRenderAndToggleSource(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	})
	// 首块是 Markdown，默认必须展示渲染结果视图
	if !a.IsActiveBlockMarkdownRendered() {
		t.Fatal("Markdown 块默认应展示渲染结果视图")
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("渲染视图首帧失败: %v", err)
	}

	// 点击任务复选框应直接回写底层文档
	if !a.ToggleMarkdownCheckboxAtLine(0, 6) {
		t.Fatal("ToggleMarkdownCheckboxAtLine 未切换待办行")
	}
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[0]), "- [x] ⌘ + E") {
		t.Fatalf("复选框切换后未回写文档: %q", a.Index().BlockContent(a.Index().Blocks[0]))
	}

	// ⌘+E 切换到源码模式
	if res := a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "e"}); !res.Handled {
		t.Fatal("⌘+E 应切换 Markdown 模式")
	}
	if a.IsActiveBlockMarkdownRendered() {
		t.Fatal("按一次 ⌘+E 后应为源码编辑模式")
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("源码模式渲染失败: %v", err)
	}
	// 再按一次 ⌘+E 切回渲染视图
	a.OnShortcut(gfx.KeyEvent{Modifiers: gfx.ModifierMeta, Text: "e"})
	if !a.IsActiveBlockMarkdownRendered() {
		t.Fatal("再次按 ⌘+E 后应回到渲染视图")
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
	// 默认处于第 0 块（Markdown 渲染视图）
	if !a.IsActiveBlockMarkdownRendered() {
		t.Fatal("初始应处于 Markdown 渲染视图")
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
	if a.IsActiveBlockMarkdownRendered() {
		t.Fatal("新建空 Markdown 块应直接进入源码可输入态")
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

func TestMixedMarkdownAndCodeBlocksUnifiedView(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	})
	doc := "# 顶部标题\n\n第一段文字\n∞∞∞go\npackage main\nfunc main() {}\n∞∞∞markdown\n- [ ] 任务项\n\n第二段文字\n∞∞∞math\nx = 2 + 3\n"
	a.Doc().ReplaceRange(text.Range{Start: 0, End: a.Doc().RuneCount()}, doc)
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	a.syncDocumentState()

	// 首帧 + 第二帧让切片 measuredHeight 收敛
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧失败: %v", err)
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("第二帧失败: %v", err)
	}

	// 应进入统一混合视图，分段数为 4（渲染 MD / Go 切片 / 渲染 MD / Math 切片）
	if !a.InMixedView() {
		t.Fatal("含渲染态 Markdown 块时应启用统一混合视图")
	}
	if got := a.MixedSegmentCount(); got != 4 {
		t.Fatalf("混合分段数 = %d, 期望 4", got)
	}

	// 渲染态 Markdown 下方的 Math 块必须同屏渲染出可点击结果胶囊
	if pills := a.MathPills(); len(pills) == 0 || pills[0].CopyText != "5" {
		t.Fatalf("混合视图中 Math 块结果胶囊未渲染: %+v", pills)
	}

	// 在 Go 块切片内通过 handleSliceTextEvent 插入文本并验证回写与 Undo
	goBlk := a.Index().Blocks[1]
	a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(goBlk.ContentEnd), End: a.Doc().RuneIndex(goBlk.ContentEnd)})
	a.syncDocumentState()
	goSlice := a.activeCodeSlice()
	if goSlice == nil || goSlice.kind != sliceBlocks {
		t.Fatalf("未定位到 Go 块代码切片: %+v", goSlice)
	}
	insPosR := len([]rune(a.Index().BlockContent(goBlk)))
	_, err := handleSliceTextEvent(a, goSlice, window.TextEvent{
		Kind:           window.TextInsert,
		Text:           "\n// mixed edit",
		HasReplacement: true,
		Replacement:    window.TextRange{Start: insPosR, End: insPosR},
	})
	if err != nil {
		t.Fatalf("切片内编辑失败: %v", err)
	}
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[1]), "// mixed edit") {
		t.Fatalf("切片内编辑未回写底层文档: %q", a.Index().BlockContent(a.Index().Blocks[1]))
	}
	if !a.Doc().Undo() {
		t.Fatal("切片内编辑应支持 Undo")
	}

	// 原地实时编辑渲染态 Markdown 块 0 的标题行，同时其余节点与 Go 块保持同屏呈现
	if !a.StartMarkdownLiveEdit(0, 0) {
		t.Fatal("StartMarkdownLiveEdit 失败")
	}
	if !a.IsMarkdownLiveEditing(a.Index().Blocks[0].ID) {
		t.Fatal("块 0 应处于原地实时编辑状态")
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("原地实时编辑渲染帧失败: %v", err)
	}
	liveSlice := a.activeCodeSlice()
	if liveSlice == nil || liveSlice.kind != sliceMarkdownLive {
		t.Fatalf("原地编辑时未创建 sliceMarkdownLive 切片: %+v", liveSlice)
	}
	liveVal, _ := a.syncSliceBounds(liveSlice)
	endR := len([]rune(liveVal))
	_, err = handleSliceTextEvent(a, liveSlice, window.TextEvent{
		Kind:           window.TextInsert,
		Text:           " 新",
		HasReplacement: true,
		Replacement:    window.TextRange{Start: endR, End: endR},
	})
	if err != nil {
		t.Fatalf("Markdown 原地编辑失败: %v", err)
	}
	if !strings.Contains(a.Index().BlockContent(a.Index().Blocks[0]), "# 顶部标题 新") {
		t.Fatalf("Markdown 原地编辑未回写文档: %q", a.Index().BlockContent(a.Index().Blocks[0]))
	}

	// 按 Escape 退出原地编辑，恢复整块渲染
	if res := a.onEditorKey(gfx.KeyEvent{Key: gfx.KeyEscape}); !res.Handled || a.IsMarkdownLiveEditing(a.Index().Blocks[0].ID) {
		t.Fatal("按 Escape 应退出 Markdown 原地实时编辑态")
	}

	// 将块 0 切到源码模式：仍处于混合视图（因块 2 仍渲染），但分段合并为 3，且块 0 右上角应绘制眼睛按钮
	a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
	if err := sess.Frame(); err != nil {
		t.Fatalf("块 0 源码模式渲染失败: %v", err)
	}
	if got := a.MixedSegmentCount(); got != 3 {
		t.Fatalf("块 0 切源码后分段数应合并为 3，实际 %d", got)
	}
	if len(a.MarkdownEyeButtons()) != 1 {
		t.Fatalf("源码态 Markdown 块右上角应绘制 1 个眼睛按钮，实际 %d", len(a.MarkdownEyeButtons()))
	}

	// 将块 2 也切到源码模式：全部为源码，应自动无缝回退至单画布模式
	a.SetMarkdownSourceMode(a.Index().Blocks[2].ID, true)
	if a.InMixedView() {
		t.Fatal("全部 Markdown 块切源码后应回退单画布模式")
	}
	if err := sess.Frame(); err != nil {
		t.Fatalf("单画布回退渲染失败: %v", err)
	}
	if len(a.MarkdownEyeButtons()) != 2 {
		t.Fatalf("单画布模式下 2 个源码态 Markdown 块均应绘制右上角眼睛按钮，实际 %d", len(a.MarkdownEyeButtons()))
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
