// Package main 使用 Viva 原生 macOS Metal 离屏渲染器生成真实运行截图。
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/left56/znote/internal/vivaadapter"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

func init() {
	runtime.LockOSThread()
}

func capture(outPath string, opts vivaadapter.Options, setup func(*vivaadapter.App, *headless.Session)) {
	a, err := vivaadapter.NewApp(opts)
	if err != nil {
		log.Fatalf("初始化 %s 失败: %v", outPath, err)
	}
	page := ui.NewPage(ui.PageConfig{
		View:  a.View,
		Theme: a.Theme(),
	})
	defer page.Close()

	cfg := desktop.Configure(page, app.Config{
		Title:      "znote — Heynote Editor POC (Viva UI)",
		Width:      1120,
		Height:     720,
		OnShortcut: a.OnShortcut,
	})
	sess, err := headless.Open(cfg, nil, headless.Options{Scale: 2})
	if err != nil {
		log.Fatalf("打开 headless 渲染会话失败: %v", err)
	}
	defer sess.Close()

	if err := sess.Frame(); err != nil {
		log.Fatalf("首帧渲染失败: %v", err)
	}
	if setup != nil {
		setup(a, sess)
	}
	if err := sess.Frame(); err != nil {
		log.Fatalf("状态帧渲染失败: %v", err)
	}
	if err := sess.Screenshot(outPath); err != nil {
		log.Fatalf("生成截图 %s 失败: %v", outPath, err)
	}
	fmt.Printf("已生成截图: %s\n", outPath)
}

func main() {
	outDir := filepath.Join("docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// 1. 暗色主题主工作区（含左侧块导航）
	capture(filepath.Join(outDir, "01-dark-workspace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(1) // 定位到 Go 块，凸显活动块指示条
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 2. 亮色主题主工作区
	capture(filepath.Join(outDir, "02-light-workspace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(2) // 定位到 JSON 块
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 3. 查找与替换浮动栏 + 默认当前块高亮匹配（跨块匹配保持未选中）
	capture(filepath.Join(outDir, "03-find-replace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(1) // 定位到 Go 块，展示当前块模式仅匹配 Go 块中的 "name"
		_ = sess.Frame()
		a.Code().SetScrollY(0)
		a.OpenFindBar(true)
		a.SetFindQuery("name", "user_name")
	})

	// 4. 关闭折叠后的连续大文本多块编辑与跨块选区展示
	capture(filepath.Join(outDir, "04-continuous-blocks.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		_ = sess.ClickLabel("MainEditor")
		idx := a.Index()
		if len(idx.Blocks) >= 3 {
			startB := idx.Blocks[1].ContentStart + len("package main\n\n")
			endB := min(idx.Blocks[2].ContentEnd, idx.Blocks[2].ContentStart+45)
			a.Doc().SetSelection(text.Range{
				Start: a.Doc().RuneIndex(startB),
				End:   a.Doc().RuneIndex(endB),
			})
		}
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 5. 中英混排、Emoji 与 IME 组合态下划线展示
	capture(filepath.Join(outDir, "05-cjk-unicode-ime.png"), vivaadapter.Options{
		InitialSampleID: "cjk-ime",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.Doc().SetSelection(text.Range{Start: a.Doc().RuneCount(), End: a.Doc().RuneCount()})
		_ = sess.Compose("zhongwen_shuru")
	})

	// 6. 性能诊断面板 + 真实 10KB~10MB 基准数据
	capture(filepath.Join(outDir, "06-diagnostics-panel.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		a.SetShowDiagnostics(true)
		a.RunInlineBenchmark()
	})

	// 7. Math Block 实时右侧计算结果 + 多光标多行编辑展示
	capture(filepath.Join(outDir, "07-math-and-multiline.png"), vivaadapter.Options{
		InitialSampleID: "math",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(0)
	})
}
