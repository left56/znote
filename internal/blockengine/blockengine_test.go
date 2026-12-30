package blockengine

import (
	"strings"
	"testing"

	"github.com/left56/znote/internal/editorcore"
)

func TestParseImplicitAndExplicitBlocks(t *testing.T) {
	doc := "开篇隐式文本\n∞∞∞go\npackage main\nfunc main() {}\n∞∞∞json\n{\"ok\": true}\n"
	idx := Parse(doc, nil)
	if len(idx.Blocks) != 3 {
		t.Fatalf("块数量 = %d, 期望 3", len(idx.Blocks))
	}
	if idx.Blocks[0].Language != LangMarkdown || idx.Blocks[0].HasDelimiter {
		t.Fatalf("首块应为隐式 markdown 块: %+v", idx.Blocks[0])
	}
	if idx.Blocks[1].Language != LangGo || !idx.Blocks[1].HasDelimiter {
		t.Fatalf("第二块应为 go 块: %+v", idx.Blocks[1])
	}
	if idx.Blocks[2].Language != LangJSON {
		t.Fatalf("第三块应为 json 块: %+v", idx.Blocks[2])
	}
	if got := idx.BlockContent(idx.Blocks[1]); got != "package main\nfunc main() {}" {
		t.Fatalf("Go 块正文 = %q", got)
	}
	b, i := idx.BlockAtLine(2)
	if i != 1 || b.Language != LangGo {
		t.Fatalf("BlockAtLine(2) = (%d, %+v)", i, b)
	}
}

func TestCreateDeleteAndChangeLanguagePreserveCursor(t *testing.T) {
	initial := "∞∞∞go\npackage main\nfunc main() {}"
	backend := editorcore.NewMemoryBackend(initial)
	idx := Parse(initial, nil)
	mem := NewBlockCursorMemory()

	// 光标放到 "main" 上（ContentStart + 8）
	targetByte := idx.Blocks[0].ContentStart + len("package ")
	backend.SetSelection(editorcore.Range{Start: backend.RuneIndex(targetByte), End: backend.RuneIndex(targetByte)})

	// 切换语言 go -> typescript，分隔符变长但块内相对光标位置应不变。
	idx = ChangeBlockLanguage(backend, idx, 0, "ts")
	if idx.Blocks[0].Language != LangTypeScript {
		t.Fatalf("语言未切换为 typescript: %q", idx.Blocks[0].Language)
	}
	relAfter := backend.ByteOffset(backend.Caret()) - idx.Blocks[0].ContentStart
	if relAfter != len("package ") {
		t.Fatalf("切换语言后相对光标 = %d, 期望 %d", relAfter, len("package "))
	}

	// 新建 SQL 块
	idx = CreateBlockAfter(backend, idx, 0, "sql", mem)
	if len(idx.Blocks) != 2 || idx.Blocks[1].Language != LangSQL {
		t.Fatalf("创建块失败: %+v", idx.Blocks)
	}
	backend.Insert("SELECT 1;")
	idx = Parse(backend.String(), idx)

	// 导航回上一块并验证光标记忆恢复
	nextIdx, ok := NavigateBlock(backend, idx, 1, -1, mem)
	if !ok || nextIdx != 0 {
		t.Fatalf("NavigateBlock 失败: nextIdx=%d ok=%v", nextIdx, ok)
	}
	if got := backend.ByteOffset(backend.Caret()) - idx.Blocks[0].ContentStart; got != len("package ") {
		t.Fatalf("恢复的光标相对偏移 = %d, 期望 %d", got, len("package "))
	}

	// 删除第二个块
	idx = DeleteBlock(backend, idx, 1)
	if len(idx.Blocks) != 1 || strings.Contains(backend.String(), "SELECT 1;") {
		t.Fatalf("删除块失败: count=%d text=%q", len(idx.Blocks), backend.String())
	}
}

func TestNormalizeAndFoldRanges(t *testing.T) {
	if NormalizeLanguage("JS") != LangJavaScript || NormalizeLanguage("yml") != LangYAML || NormalizeLanguage("bash") != LangShell {
		t.Fatal("语言别名规范化错误")
	}
	doc := "∞∞∞go\npackage a\n\nvar x = 1\n∞∞∞markdown\n# 标题\n正文\n"
	idx := Parse(doc, nil)
	folds := BlockFoldRanges(idx)
	if len(folds) != 2 {
		t.Fatalf("FoldRanges 数量 = %d, 期望 2", len(folds))
	}
	if folds[0].Header != 0 || folds[0].LastLine != 3 {
		t.Fatalf("首个块折叠范围异常: %+v", folds[0])
	}
}

func TestDeleteBlockMovesCaretToPreviousContentEnd(t *testing.T) {
	// 删除中间块（下标 1）应落到块 0 的 ContentEnd，而非块 2 的分隔符。
	initial := "∞∞∞markdown\nfirst line\n∞∞∞go\n\n∞∞∞json\n{\"a\":1}"
	backend := editorcore.NewMemoryBackend(initial)
	idx := Parse(initial, nil)
	idx = DeleteBlock(backend, idx, 1)
	if len(idx.Blocks) != 2 {
		t.Fatalf("删除中间块后数量 = %d, 期望 2", len(idx.Blocks))
	}
	gotB := backend.ByteOffset(backend.Caret())
	wantB := idx.Blocks[0].ContentEnd
	if gotB != wantB {
		t.Fatalf("删除中间块后光标字节偏移 = %d, 期望上一块末尾 %d (text=%q)", gotB, wantB, backend.String())
	}

	// 删除最后一个块（下标 1）同样应落到块 0 的 ContentEnd。
	idx = DeleteBlock(backend, idx, 1)
	if len(idx.Blocks) != 1 {
		t.Fatalf("删除末尾块后数量 = %d, 期望 1", len(idx.Blocks))
	}
	gotB = backend.ByteOffset(backend.Caret())
	wantB = idx.Blocks[0].ContentEnd
	if gotB != wantB {
		t.Fatalf("删除末尾块后光标字节偏移 = %d, 期望上一块末尾 %d", gotB, wantB)
	}
}

func TestExtractCopyTextAndPlanCrossBlockPaste(t *testing.T) {
	doc := "∞∞∞go\npackage main\nvar x = 1\n∞∞∞json\n{\"ok\": true}\n∞∞∞markdown\n# tail"
	idx := Parse(doc, nil)

	// 单块复制不补头、crossBlock=false
	singleStart := idx.Blocks[0].ContentStart
	singleEnd := idx.Blocks[0].ContentStart + len("package main")
	copied, cross := ExtractCopyText(idx, singleStart, singleEnd)
	if cross || copied != "package main" {
		t.Fatalf("单块复制异常: cross=%v copied=%q", cross, copied)
	}

	// 跨块复制（从 Go 正文中间开始到 JSON 末尾）应自动补齐 ∞∞∞go 头
	crossStart := idx.Blocks[0].ContentStart + len("package main\n")
	crossEnd := idx.Blocks[1].ContentEnd
	copied, cross = ExtractCopyText(idx, crossStart, crossEnd)
	if !cross {
		t.Fatal("跨块复制应返回 crossBlock=true")
	}
	wantCopied := "∞∞∞go\nvar x = 1\n∞∞∞json\n{\"ok\": true}"
	if copied != wantCopied {
		t.Fatalf("跨块复制结果 = %q, 期望 %q", copied, wantCopied)
	}

	// 场景 1：粘贴到空块
	emptyDoc := "∞∞∞markdown\nintro\n∞∞∞text\n"
	emptyIdx := Parse(emptyDoc, nil)
	rs, re, ins, rel, ok := PlanCrossBlockPaste(emptyIdx, emptyIdx.Blocks[1].ContentStart, emptyIdx.Blocks[1].ContentEnd, copied)
	if !ok {
		t.Fatal("空块跨块粘贴应被识别")
	}
	b1 := editorcore.NewMemoryBackend(emptyDoc)
	b1.ReplaceRange(editorcore.Range{Start: b1.RuneIndex(rs), End: b1.RuneIndex(re)}, ins)
	parsed1 := Parse(b1.String(), nil)
	if len(parsed1.Blocks) != 3 || parsed1.Blocks[1].Language != LangGo || parsed1.Blocks[2].Language != LangJSON {
		t.Fatalf("空块跨块粘贴解析失败: %+v text=%q", parsed1.Blocks, b1.String())
	}
	if rel != len(ins) {
		t.Fatalf("空块粘贴光标偏移异常: rel=%d len=%d", rel, len(ins))
	}

	// 场景 2：粘贴到非空块正文中间，后半段应保留原块语言 markdown
	midDoc := "∞∞∞markdown\nhello\nworld"
	midIdx := Parse(midDoc, nil)
	midPos := midIdx.Blocks[0].ContentStart + len("hello\n")
	rs, re, ins, _, ok = PlanCrossBlockPaste(midIdx, midPos, midPos, copied)
	if !ok {
		t.Fatal("块中跨块粘贴应被识别")
	}
	b2 := editorcore.NewMemoryBackend(midDoc)
	b2.ReplaceRange(editorcore.Range{Start: b2.RuneIndex(rs), End: b2.RuneIndex(re)}, ins)
	parsed2 := Parse(b2.String(), nil)
	if len(parsed2.Blocks) != 4 ||
		parsed2.Blocks[0].Language != LangMarkdown ||
		parsed2.Blocks[1].Language != LangGo ||
		parsed2.Blocks[2].Language != LangJSON ||
		parsed2.Blocks[3].Language != LangMarkdown {
		t.Fatalf("块中跨块粘贴解析失败: %+v text=%q", parsed2.Blocks, b2.String())
	}

	// 场景 3：整篇替换
	rs, re, ins, _, ok = PlanCrossBlockPaste(midIdx, 0, len(midDoc), copied)
	if !ok || rs != 0 || re != len(midDoc) || ins != copied {
		t.Fatalf("整篇替换异常: rs=%d re=%d ok=%v", rs, re, ok)
	}

	// 场景 4：粘贴到块末尾（后面还有下一块），不产生多余空行
	endDoc := "∞∞∞markdown\nhead\n∞∞∞sql\nSELECT 1;"
	endIdx := Parse(endDoc, nil)
	rs, re, ins, _, ok = PlanCrossBlockPaste(endIdx, endIdx.Blocks[0].ContentEnd, endIdx.Blocks[0].ContentEnd, copied)
	if !ok {
		t.Fatal("块末跨块粘贴应被识别")
	}
	b3 := editorcore.NewMemoryBackend(endDoc)
	b3.ReplaceRange(editorcore.Range{Start: b3.RuneIndex(rs), End: b3.RuneIndex(re)}, ins)
	parsed3 := Parse(b3.String(), nil)
	if len(parsed3.Blocks) != 4 || parsed3.Blocks[1].Language != LangGo || parsed3.Blocks[2].Language != LangJSON || parsed3.Blocks[3].Language != LangSQL {
		t.Fatalf("块末跨块粘贴解析失败: %+v text=%q", parsed3.Blocks, b3.String())
	}

	// 普通无分隔符粘贴应返回 ok=false
	if _, _, _, _, ok := PlanCrossBlockPaste(endIdx, 0, 0, "hello\nworld"); ok {
		t.Fatal("普通粘贴不应触发跨块粘贴")
	}
}

func TestBlockCreateBeforeEndsSplitAndExtract(t *testing.T) {
	initial := "∞∞∞go\nline1\nline2"
	backend := editorcore.NewMemoryBackend(initial)
	idx := Parse(initial, nil)
	mem := NewBlockCursorMemory()

	// CreateBlockBefore
	idx = CreateBlockBefore(backend, idx, 0, LangMarkdown, mem)
	if len(idx.Blocks) != 2 || idx.Blocks[0].Language != LangMarkdown || idx.Blocks[1].Language != LangGo {
		t.Fatalf("CreateBlockBefore 失败: %+v text=%q", idx.Blocks, backend.String())
	}
	backend.Insert("# title")
	idx = Parse(backend.String(), idx)

	// CreateBlockAtStart
	idx = CreateBlockAtStart(backend, idx, LangYAML, mem)
	if len(idx.Blocks) != 3 || idx.Blocks[0].Language != LangYAML {
		t.Fatalf("CreateBlockAtStart 失败: %+v", idx.Blocks)
	}

	// CreateBlockAtEnd
	idx = CreateBlockAtEnd(backend, idx, LangJSON, mem)
	if len(idx.Blocks) != 4 || idx.Blocks[3].Language != LangJSON {
		t.Fatalf("CreateBlockAtEnd 失败: %+v", idx.Blocks)
	}

	// SplitBlockAtCaret 在 Go 块 line1 与 line2 之间拆分
	goBlk := idx.Blocks[2]
	splitB := goBlk.ContentStart + len("line1\n")
	backend.SetSelection(editorcore.Range{Start: backend.RuneIndex(splitB), End: backend.RuneIndex(splitB)})
	idx = SplitBlockAtCaret(backend, idx, 2, mem)
	if len(idx.Blocks) != 5 || idx.Blocks[2].Language != LangGo || idx.Blocks[3].Language != LangGo {
		t.Fatalf("SplitBlockAtCaret 失败: %+v text=%q", idx.Blocks, backend.String())
	}
	if got := strings.TrimSpace(idx.BlockContent(idx.Blocks[2])); got != "line1" {
		t.Fatalf("拆分上半块 = %q, 期望 line1", got)
	}
	if got := strings.TrimSpace(idx.BlockContent(idx.Blocks[3])); got != "line2" {
		t.Fatalf("拆分下半块 = %q, 期望 line2", got)
	}

	// ExtractAndRemoveBlock 提取并移除第 3 块（line2）
	raw, lang, idx := ExtractAndRemoveBlock(backend, idx, 3)
	if lang != LangGo || !strings.HasPrefix(raw, "∞∞∞go\n") || !strings.Contains(raw, "line2") {
		t.Fatalf("ExtractAndRemoveBlock 返回异常: lang=%q raw=%q", lang, raw)
	}
	if len(idx.Blocks) != 4 {
		t.Fatalf("移除后块数量应为 4，实际 %d", len(idx.Blocks))
	}
}

func TestDuplicateAndMoveBlock(t *testing.T) {
	b := editorcore.NewMemoryBackend("∞∞∞markdown\nfirst\n∞∞∞go\npackage main\n∞∞∞json\n{\"ok\":true}")
	idx := Parse(b.String(), nil)
	mem := NewBlockCursorMemory()

	// 复制第 2 块（Go）
	idx = DuplicateBlock(b, idx, 1, mem)
	if len(idx.Blocks) != 4 {
		t.Fatalf("复制块后应有 4 块，实际 %d", len(idx.Blocks))
	}
	if idx.Blocks[2].Language != LangGo || idx.BlockContent(idx.Blocks[2]) != "package main" {
		t.Fatalf("复制块内容异常: %+v %q", idx.Blocks[2], idx.BlockContent(idx.Blocks[2]))
	}

	// 将第 1 块（index 1）上移到 index 0
	var moved bool
	idx, moved = MoveBlock(b, idx, 1, -1, mem)
	if !moved || idx.Blocks[0].Language != LangGo || idx.Blocks[1].Language != LangMarkdown {
		t.Fatalf("上移块异常: moved=%v b0=%s b1=%s", moved, idx.Blocks[0].Language, idx.Blocks[1].Language)
	}
	// 顶块继续上移应返回 false
	if _, ok := MoveBlock(b, idx, 0, -1, mem); ok {
		t.Fatal("首块上移应返回 false")
	}
	// 将顶块下移回 index 1
	idx, moved = MoveBlock(b, idx, 0, 1, mem)
	if !moved || idx.Blocks[0].Language != LangMarkdown || idx.Blocks[1].Language != LangGo {
		t.Fatalf("下移块异常: moved=%v b0=%s b1=%s", moved, idx.Blocks[0].Language, idx.Blocks[1].Language)
	}
}

func TestRichTextLanguageAndInlineImageTokens(t *testing.T) {
	if NormalizeLanguage("图文") != LangRichText || NormalizeLanguage("img") != LangRichText || NormalizeLanguage("text+image") != LangRichText {
		t.Fatal("richtext 语言别名规范化失败")
	}
	tokStr := FormatInlineImageToken("assets/abc123.png", 260)
	if tokStr != "[[img:assets/abc123.png|w=260]]" {
		t.Fatalf("FormatInlineImageToken = %q", tokStr)
	}
	line := "前缀文字 " + tokStr + " 中间 [[img:assets/def456.png]] 后缀"
	toks := ParseInlineImages(line)
	if len(toks) != 2 {
		t.Fatalf("ParseInlineImages 期望 2 个令牌，实际 %d (%+v)", len(toks), toks)
	}
	if toks[0].Path != "assets/abc123.png" || toks[0].Width != 260 {
		t.Fatalf("toks[0] 解析异常: %+v", toks[0])
	}
	if toks[1].Path != "assets/def456.png" || toks[1].Width != 0 {
		t.Fatalf("toks[1] 解析异常: %+v", toks[1])
	}
}

func TestAutoBlockLanguageFirstAndDelimiterRoundTrip(t *testing.T) {
	if len(SupportedLanguages) == 0 || SupportedLanguages[0] != LangAuto {
		t.Fatalf("SupportedLanguages 首项应为 LangAuto, 实际 %+v", SupportedLanguages[:min(3, len(SupportedLanguages))])
	}
	if DefaultNewBlockLanguage != LangAuto {
		t.Fatalf("DefaultNewBlockLanguage = %q, 期望 %q", DefaultNewBlockLanguage, LangAuto)
	}
	for _, alias := range []string{"auto", "AUTO", "自动", "自動", "авто"} {
		if got := NormalizeLanguage(alias); got != LangAuto {
			t.Errorf("NormalizeLanguage(%q) = %q, 期望 %q", alias, got, LangAuto)
		}
	}
	delim := FormatDelimiterLine(LangAuto)
	if delim != "∞∞∞auto" {
		t.Fatalf("FormatDelimiterLine(LangAuto) = %q", delim)
	}
	lang, ok := ParseDelimiterLine(delim)
	if !ok || lang != LangAuto {
		t.Fatalf("ParseDelimiterLine(%q) = (%q, %v)", delim, lang, ok)
	}
	idx := Parse("∞∞∞auto\npackage main\nfunc main() {}", nil)
	if len(idx.Blocks) != 1 || idx.Blocks[0].Language != LangAuto || !idx.Blocks[0].HasDelimiter {
		t.Fatalf("解析 auto 块失败: %+v", idx.Blocks)
	}
	if got := idx.BlockContent(idx.Blocks[0]); got != "package main\nfunc main() {}" {
		t.Fatalf("auto 块正文 = %q", got)
	}
}
