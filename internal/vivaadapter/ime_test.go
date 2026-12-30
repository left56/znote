package vivaadapter

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

func openTestSession(t testing.TB, opts Options) (*App, *headless.Session) {
	t.Helper()
	return openTestSessionWithCanvas(t, opts, nil)
}

func openTestSessionWithCanvas(t testing.TB, opts Options, canvas *gfx.Canvas) (*App, *headless.Session) {
	t.Helper()
	a, err := NewApp(opts)
	if err != nil {
		t.Fatalf("NewApp 失败: %v", err)
	}
	page := ui.NewPage(ui.PageConfig{
		View:  a.View,
		Theme: a.Theme(),
	})
	t.Cleanup(page.Close)

	cfg := desktop.Configure(page, app.Config{
		Title:      "znote test",
		Width:      1120,
		Height:     720,
		OnKey:      a.OnGlobalKey,
		OnShortcut: a.OnShortcut,
	})
	sess, err := headless.Open(cfg, canvas, headless.Options{Scale: 2})
	if err != nil {
		t.Fatalf("headless.Open 失败: %v", err)
	}
	t.Cleanup(sess.Close)
	return a, sess
}

// 场景 1 & 2 & 3：中文组合态、候选词窗口定位 (CaretBounds)、提交组合文本与撤销。
func TestIMECompositionPositioningAndCommit(t *testing.T) {
	a, sess := openTestSession(t, Options{
		InitialContent:  testFixtureCJKIME,
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err := sess.ClickLabel("MainEditor"); err != nil {
		t.Fatalf("点击编辑器失败: %v", err)
	}
	a.Doc().SetSelection(text.Range{Start: 0, End: 0})
	if err := sess.Frame(); err != nil {
		t.Fatalf("首帧刷新失败: %v", err)
	}

	// 进入中文拼音组合态
	if err := sess.Compose("nihao"); err != nil {
		t.Fatalf("Compose 失败: %v", err)
	}
	comp, ok := a.Doc().Composition()
	if !ok || comp.Start != 0 || comp.End != 5 {
		t.Fatalf("组合区间异常: ok=%v comp=%+v", ok, comp)
	}
	if !strings.HasPrefix(a.Doc().CommittedString(), "∞∞∞text") {
		t.Fatalf("组合态下 CommittedString 不应包含未提交拼音")
	}

	// 候选窗定位依赖 CaretBounds（对应 native.m firstRectForCharacterRange）
	if err := sess.Frame(); err != nil {
		t.Fatalf("组合态帧刷新失败: %v", err)
	}
	rect, visible := a.Code().CaretBounds()
	if !visible || rect.Height <= 0 {
		t.Fatalf("组合态 CaretBounds 不可见: visible=%v rect=%+v", visible, rect)
	}
	if a.Snapshot().CompositionEnd <= a.Snapshot().CompositionStart {
		// drawEditor 在绘制时从 Doc 复制组合区间，这里验证底层状态与快照一致
		if _, composing := a.Doc().Composition(); !composing {
			t.Fatal("期望文档处于组合态")
		}
	}

	// 提交中文文本
	if err := sess.Type("你好"); err != nil {
		t.Fatalf("提交中文失败: %v", err)
	}
	if _, ok := a.Doc().Composition(); ok {
		t.Fatal("提交后不应仍处于组合态")
	}
	if !strings.HasPrefix(a.Doc().String(), "你好") {
		t.Fatalf("提交后文本前缀错误: %q", a.Doc().String()[:20])
	}
	if !a.Doc().Undo() || !strings.HasPrefix(a.Doc().String(), "∞∞∞text") {
		t.Fatal("撤销应完整回退已提交的中文组合")
	}
}

// 场景 4：组合期间替换已选文本，以及取消组合时还原原选区文本。
func TestIMEReplaceSelectionAndCancel(t *testing.T) {
	doc := text.NewEditor("prefix hello suffix")
	doc.SetSelection(text.Range{Start: 7, End: 12}) // 选中 "hello"

	doc.SetMarkedText("zhong", text.Range{Start: 5, End: 5})
	if got := doc.String(); got != "prefix zhong suffix" {
		t.Fatalf("组合态替换选区错误: %q", got)
	}
	// 取消组合应无损还原 "hello"
	if !doc.CancelComposition() {
		t.Fatal("CancelComposition 应返回 true")
	}
	if got := doc.String(); got != "prefix hello suffix" {
		t.Fatalf("取消组合后未还原原文: %q", got)
	}

	// 重新组合并正式提交
	doc.SetSelection(text.Range{Start: 7, End: 12})
	doc.SetMarkedText("zhong", text.Range{Start: 5, End: 5})
	doc.Insert("中")
	if got := doc.String(); got != "prefix 中 suffix" {
		t.Fatalf("提交替换后文本错误: %q", got)
	}
}

// 场景 5 & 6：组合期间移动光标与 Backspace / Delete（含 ZWJ Emoji 整簇删除）。
func TestIMECursorMoveBackspaceDeleteAndEmoji(t *testing.T) {
	doc := text.NewEditor("abc")
	doc.SetMarkedText("ping", text.Range{Start: 4, End: 4})
	doc.MoveLeft(false)
	if _, ok := doc.Composition(); ok {
		t.Fatal("移动光标后应结束活跃组合态")
	}

	// 测试 ZWJ 家庭 Emoji 按完整 grapheme 簇删除
	emojiDoc := text.NewEditor("A👨‍👩‍👧‍👦B")
	emojiDoc.SetSelection(text.Range{Start: emojiDoc.RuneCount() - 1, End: emojiDoc.RuneCount() - 1})
	if !emojiDoc.DeleteBackward() {
		t.Fatal("DeleteBackward 失败")
	}
	if got := emojiDoc.String(); got != "AB" {
		t.Fatalf("期望整簇删除 ZWJ Emoji 得到 'AB'，实际: %q", got)
	}

	// 测试 DeleteForward
	emojiDoc.SetSelection(text.Range{Start: 0, End: 0})
	if !emojiDoc.DeleteForward() || emojiDoc.String() != "B" {
		t.Fatalf("DeleteForward 后期望 'B'，实际: %q", emojiDoc.String())
	}
}

// 场景 7 & 8 & 9：多行中文输入、Emoji 与补充平面字符（UTF-16 代理对）与中英混排坐标换算。
func TestIMEMultilineSupplementaryUnicodeAndMixedMetrics(t *testing.T) {
	doc := text.NewEditor("你好🚀𠮷")
	// 验证 UTF-16 代理对偏移换算：你(1)+好(1)+🚀(2)+𠮷(2) = 6
	if u16 := doc.RuneIndexToUTF16(doc.RuneCount()); u16 != 6 {
		t.Fatalf("UTF-16 长度 = %d, 期望 6", u16)
	}
	if back := doc.UTF16ToRuneIndex(4); back != 3 {
		t.Fatalf("UTF16ToRuneIndex(4) = %d, 期望 3", back)
	}

	doc.SetCode(text.CodeOptions{TabWidth: 4, AutoIndent: true})
	doc.Insert("\n  第一行中文")
	doc.NewLine()
	doc.Insert("第二行 English")
	if !strings.Contains(doc.String(), "\n  第一行中文\n  第二行 English") {
		t.Fatalf("多行中文自动缩进结果异常: %q", doc.String())
	}

	// 验证中英混排下 OffsetAt 与 CaretBounds 的往返有效性
	a, sess := openTestSession(t, Options{
		InitialContent:  testFixtureCJKIME,
		DarkTheme:       true,
		DisableAutosave: true,
	})
	if err := sess.Frame(); err != nil {
		t.Fatalf("帧刷新失败: %v", err)
	}
	caretRect, ok := a.Code().CaretBounds()
	if !ok {
		t.Fatal("期望初始 CaretBounds 可见")
	}
	if _, hitOK := a.Code().OffsetAt(gfx.Point{X: caretRect.X, Y: caretRect.Y}); !hitOK {
		t.Fatal("OffsetAt 无法根据 CaretBounds 坐标反算偏移")
	}
}

// 场景 10：验证多光标下 IME 组合的真实行为（Viva 当前会清除副光标）。
func TestIMEMultiCursorLimitationDocumented(t *testing.T) {
	doc := text.NewEditor("foo foo foo")
	doc.SetSelections([]text.Range{
		{Start: 0, End: 0},
		{Start: 4, End: 4},
		{Start: 8, End: 8},
	}, 0)
	if doc.SelectionCount() != 3 {
		t.Fatalf("期望 3 个光标，实际 %d", doc.SelectionCount())
	}
	// Viva text.Editor.SetMarkedText 开始组合时会显式调用 clearSecondary()
	doc.SetMarkedText("ni", text.Range{Start: 2, End: 2})
	if got := doc.SelectionCount(); got != 1 {
		t.Fatalf("实测记录变更：期望 Viva 清除副光标后剩余 1 个选区，实际 %d（若上游已修复，请同步更新报告）", got)
	}
	doc.Insert("你")
	if got := doc.String(); got != "你foo foo foo" {
		t.Fatalf("多光标 IME 实际结果: %q", got)
	}
}
