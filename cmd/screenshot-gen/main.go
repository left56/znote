// Package main 使用 Viva 原生 macOS Metal 离屏渲染器生成真实运行截图。
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/left56/znote/internal/vivaadapter"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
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
		Title:      "znote — Heynote (Viva UI)",
		Width:      1160,
		Height:     740,
		OnKey:      a.OnGlobalKey,
		OnShortcut: a.OnShortcut,
		OnFileDrop: func(e gfx.FileDropEvent) gfx.EventResult {
			if a.OnFileDrop(e) {
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			return gfx.EventResult{}
		},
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

func makeDemoBannerPNG() []byte {
	w, h := 520, 128
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w)
			u := float64(y) / float64(h)
			r := uint8(28 + 30*t + 18*u)
			g := uint8(98 + 82*t - 18*u)
			b := uint8(168 - 32*t + 42*u)
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	// 绘制简洁的几何卡片条纹，模拟粘贴的架构/截图预览图
	for y := 24; y < h-24; y++ {
		for x := 24; x < 170; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 235})
		}
		for x := 190; x < 340; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 232, G: 248, B: 240, A: 220})
		}
		for x := 360; x < w-24; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 230, G: 240, B: 255, A: 220})
		}
	}
	for y := 44; y < 56; y++ {
		for x := 40; x < 150; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 56, G: 139, B: 253, A: 255})
		}
		for x := 206; x < 316; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 45, G: 164, B: 99, A: 255})
		}
		for x := 376; x < 476; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 130, G: 80, B: 223, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}

type fakeShotClipboard struct {
	pngBytes []byte
}

func (f fakeShotClipboard) HasImage() bool            { return len(f.pngBytes) > 0 }
func (f fakeShotClipboard) ImagePNG() ([]byte, error) { return f.pngBytes, nil }
func (f fakeShotClipboard) Files() ([]string, error)  { return nil, nil }
func (f fakeShotClipboard) Text() (string, error)     { return "", nil }

func main() {
	outDir := filepath.Join("docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// 1. 暗色主题主工作区（同屏混合渲染：渲染态 Markdown + 右上角眼睛图标 + Go/JSON 代码块独立行号）
	capture(filepath.Join(outDir, "01-dark-workspace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.CreateBuffer("接口草稿")
		a.CreateBufferInFolder("待办清单", "")
		a.SwitchBuffer(a.Workspace().Index().Buffers[0].ID)
		a.SetShowSidebar(true)
		_ = sess.Frame()
		_ = sess.Frame()
	})

	// 2. 亮色主题主工作区（全源码模式：块 0 Markdown 右上角带眼睛图标 + 多块独立行号从 1 起算）
	capture(filepath.Join(outDir, "02-light-workspace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.CreateBuffer("文件2")
		a.CreateBufferInFolder("文件3", "")
		a.SwitchBuffer(a.Workspace().Index().Buffers[0].ID)
		a.SetShowSidebar(true)
		a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
		a.JumpToBlock(1) // 展示多块独立行号
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 3. 右上角浮动查找与替换卡片 + 默认当前块高亮匹配
	capture(filepath.Join(outDir, "03-find-replace.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		a.JumpToBlock(1)
		_ = sess.Frame()
		_ = sess.ClickLabel("MainEditor")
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
		a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
		a.JumpToBlock(1)
		_ = sess.Frame()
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
		a.SetMarkdownSourceMode(a.Index().Blocks[0].ID, true)
		a.JumpToBlock(1)
		a.SetShowDiagnostics(true)
		a.RunInlineBenchmark()
	})

	// 7. Math Block 跟随文本的翠绿可点击快速复制结果按钮
	capture(filepath.Join(outDir, "07-math-and-multiline.png"), vivaadapter.Options{
		InitialSampleID: "math",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(0)
	})

	// 8. 混合渲染：Markdown（含真实 PNG 图片与右上角眼睛）+ 下方 Go/JSON 代码同屏呈现
	capture(filepath.Join(outDir, "08-markdown-render-and-image.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		a.JumpToBlock(0)
		a.SetClipboardProvider(fakeShotClipboard{pngBytes: makeDemoBannerPNG()})
		a.PasteImageOrMixed("以下为粘贴进来的真实 PNG 图片预览（图文混排已自动保存至 assets/）：")
		_ = sess.Frame()
		_ = sess.Frame()
	})

	// 9. ⌘+Shift+P 命令面板弹窗
	capture(filepath.Join(outDir, "09-command-palette.png"), vivaadapter.Options{
		InitialSampleID: "workspace",
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		a.JumpToBlock(1)
		_ = sess.Frame()
		a.OpenModal(vivaadapter.ModalCommandPalette)
		_ = sess.Frame()
		_ = sess.Rest()
	})
}
