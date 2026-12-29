package main

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

func TestPhase1ProbeBasicEditingAndIME(t *testing.T) {
	p := newProbeApp()
	page := ui.NewPage(ui.PageConfig{
		View:  p.view,
		Theme: &p.theme,
	})
	defer page.Close()

	cfg := desktop.Configure(page, app.Config{
		Title:  "Probe Test",
		Width:  900,
		Height: 560,
	})
	session, err := headless.Open(cfg, nil, headless.Options{Scale: 2})
	if err != nil {
		t.Fatalf("打开 headless 会话失败: %v", err)
	}
	defer session.Close()

	// 点击编辑器获取焦点并验证文本输入
	if err := session.ClickLabel("ProbeEditor"); err != nil {
		t.Fatalf("点击编辑器失败: %v", err)
	}
	p.doc.SetSelection(text.Range{Start: 0, End: 0})
	if err := session.Type("// hello"); err != nil {
		t.Fatalf("输入英文失败: %v", err)
	}
	if !strings.HasPrefix(p.doc.String(), "// hello") {
		t.Fatalf("期望文本以 '// hello' 开头，实际: %q", p.doc.String()[:20])
	}

	// 验证中文 IME 组合态与提交
	if err := session.Compose("zhongwen"); err != nil {
		t.Fatalf("进入 IME 组合态失败: %v", err)
	}
	comp, ok := p.doc.Composition()
	if !ok || comp.End <= comp.Start {
		t.Fatalf("期望存在活跃 IME 组合区间，实际 ok=%v range=%+v", ok, comp)
	}
	if err := session.Type("中文"); err != nil {
		t.Fatalf("提交中文文本失败: %v", err)
	}
	if _, ok := p.doc.Composition(); ok {
		t.Fatalf("提交后不应仍处于组合态")
	}
	if !strings.Contains(p.doc.String(), "// hello中文") {
		t.Fatalf("未找到提交后的中文文本")
	}

	// 验证 CaretBounds 与剪贴板 API
	if err := session.Frame(); err != nil {
		t.Fatalf("刷新帧失败: %v", err)
	}
	rect, ok := p.editor.Code.CaretBounds()
	if !ok || rect.Height <= 0 {
		t.Fatalf("期望 CaretBounds 可见且高度 > 0，实际 ok=%v rect=%+v", ok, rect)
	}
	if err := app.SetClipboardText("probe-clip-中文"); err != nil {
		t.Fatalf("设置剪贴板失败: %v", err)
	}
}
