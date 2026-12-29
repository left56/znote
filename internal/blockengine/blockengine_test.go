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
	if idx.Blocks[0].Language != LangText || idx.Blocks[0].HasDelimiter {
		t.Fatalf("首块应为隐式 text 块: %+v", idx.Blocks[0])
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
