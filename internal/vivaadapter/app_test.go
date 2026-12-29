package vivaadapter

import (
	"strings"
	"testing"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/vivaui/viva/components"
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

	// 测试查找与全部替换
	a.OpenFindBar(true)
	a.findSession.Query.Insert("znote")
	a.findSession.Replacement.Insert("ZNOTE")
	a.syncFindState()
	if len(a.findSession.Matches()) == 0 {
		t.Fatal("查找 'znote' 应至少命中 1 处")
	}
	if n := a.findSession.ReplaceAll(a.Doc()); n == 0 {
		t.Fatal("ReplaceAll 应至少替换 1 处")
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
	if a.Doc().SelectionCount() != 2 || len(a.Editor().Snapshot.ExtraCarets) != 1 {
		t.Fatalf("多光标同步异常: count=%d extra=%d", a.Doc().SelectionCount(), len(a.Editor().Snapshot.ExtraCarets))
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

func lineIndexContaining(doc, substr string) int {
	for i, line := range strings.Split(doc, "\n") {
		if strings.Contains(line, substr) {
			return i
		}
	}
	return -1
}
