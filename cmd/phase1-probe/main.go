// Package main 实现 Phase 1 最小 Viva 原生编辑器 API 验证探针。
// 用于确认窗口、codeeditor、文本输入、光标、选区、剪贴板与 IME 组合状态均通过真实 Viva API 工作。
package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/ui/desktop"
	"github.com/vivaui/viva/window"
)

func init() {
	// macOS AppKit 要求 GUI 事件循环与窗口操作固定在主线程。
	runtime.LockOSThread()
}

const probeSample = `package main

import "fmt"

// Phase 1: Viva 原生编辑器验证探针
// 支持中文混排、Emoji 🚀 与补充平面字符 𠮷
func main() {
	fmt.Println("你好, Viva UI!")
}
`

// probeApp 持有最小验证探针的全部状态。
type probeApp struct {
	theme       gfx.Theme
	doc         *text.Editor
	editor      *codeeditor.Editor
	statusText  string
	clipboardOK string
}

func newProbeApp() *probeApp {
	doc := text.NewEditor(probeSample)
	doc.SetCode(text.CodeOptions{
		TabWidth:    4,
		HardTabs:    true,
		AutoIndent:  true,
		AutoClose:   true,
		IndentAfter: "{[(",
		LineComment: "//",
	})
	doc.SetSelection(text.Range{Start: 0, End: 0})

	ed := codeeditor.New(doc)
	ed.Snapshot.LineNumbers = true
	ed.Snapshot.CurrentLine = true
	ed.Snapshot.MatchBrackets = true
	ed.Snapshot.ShowCaret = true
	ed.Snapshot.ScrollbarID = codeeditor.Shown
	ed.Snapshot.HorizontalScrollbarID = codeeditor.Shown
	ed.Snapshot.TabWidth = 4

	p := &probeApp{
		theme:       gfx.DarkTheme(),
		doc:         doc,
		editor:      ed,
		statusText:  "就绪",
		clipboardOK: "未测试",
	}
	ed.Key = p.onKey
	ed.Text = p.onText
	return p
}

func (p *probeApp) onText(ctx window.TextInputContext) *window.TextInput {
	return &window.TextInput{
		Editor:             p.doc,
		HideNativeOverlays: true,
	}
}

func (p *probeApp) onKey(event gfx.KeyEvent) gfx.EventResult {
	if cmd, ok := components.CodeEditorCommandForKey(event); ok && cmd.Apply(p.doc) {
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	move, extend := components.TextareaMovementForKey(event.Key, event.Modifiers)
	if move == components.TextareaMoveNone {
		return gfx.EventResult{}
	}
	val := p.doc.String()
	to := p.editor.Code.Move(val, p.doc.ByteOffset(p.doc.Caret()), move)
	p.doc.MoveTo(p.doc.RuneIndex(to), extend)
	return gfx.EventResult{Handled: true, Repaint: true}
}

func (p *probeApp) view() {
	sel := p.doc.Selection()
	comp, composing := p.doc.Composition()
	caretRect, caretOK := p.editor.Code.CaretBounds()

	compInfo := "无"
	if composing {
		compInfo = fmt.Sprintf("[%d:%d]", comp.Start, comp.End)
	}
	caretInfo := "不可见"
	if caretOK {
		caretInfo = fmt.Sprintf("(%.0f,%.0f %.0fx%.0f)", caretRect.X, caretRect.Y, caretRect.Width, caretRect.Height)
	}

	ui.Column().Fill().Background(p.theme.Background).Children(func() {
		// 顶部极简探针操作栏
		ui.Row().FillWidth().Height(36).PadX(10).Gap(8).Items(ui.Center).
			Background(p.theme.Card).Children(func() {
			ui.Text("Viva Phase 1 探针").Weight(gfx.WeightSemibold)
			ui.Spacer()
			if ui.Button("写入剪贴板").XSmall().Outline().Clicked() {
				sample := "Viva 剪贴板测试 🚀 中文"
				if err := app.SetClipboardText(sample); err != nil {
					p.clipboardOK = "写入失败: " + err.Error()
				} else {
					p.clipboardOK = "已写入"
				}
			}
			if ui.Button("读取剪贴板").XSmall().Outline().Clicked() {
				got, err := app.ClipboardText()
				if err != nil {
					p.clipboardOK = "读取失败: " + err.Error()
				} else {
					p.clipboardOK = fmt.Sprintf("长度 %d", len(got))
				}
			}
			if ui.Button("插入 Emoji").XSmall().Outline().Clicked() {
				p.doc.Insert("👨‍👩‍👧‍👦𠮷")
			}
			if ui.Button("切换主题").XSmall().Ghost().Clicked() {
				if p.theme.Background.Red < 0.5 {
					p.theme = gfx.LightTheme()
				} else {
					p.theme = gfx.DarkTheme()
				}
			}
		})

		ui.Divider()

		// 单个原生 CodeEditor 视图
		p.editor.Snapshot.Focused = true
		p.editor.Snapshot.ShowCaret = true
		codeeditor.View("ProbeEditor", p.editor).Fill()

		ui.Divider()

		// 底部实时 API 状态栏
		ui.Row().FillWidth().Height(24).PadX(10).Gap(14).Items(ui.Center).
			Background(p.theme.Card).Children(func() {
			ui.Textf("Caret: %d", p.doc.Caret()).FontSize(11).Mono().Muted()
			ui.Textf("Sel: [%d:%d]", sel.Start, sel.End).FontSize(11).Mono().Muted()
			ui.Textf("IME组合: %s", compInfo).FontSize(11).Mono().Muted()
			ui.Textf("CaretBounds: %s", caretInfo).FontSize(11).Mono().Muted()
			ui.Spacer()
			ui.Textf("剪贴板: %s", p.clipboardOK).FontSize(11).Muted()
		})
	})
}

func main() {
	p := newProbeApp()
	cfg := app.Config{
		Title:     "Viva Phase 1 API Probe",
		Width:     920,
		Height:    580,
		MinWidth:  640,
		MinHeight: 400,
	}
	if err := desktop.Run(cfg, ui.PageConfig{
		View:  p.view,
		Theme: &p.theme,
	}); err != nil {
		log.Fatal(err)
	}
}
