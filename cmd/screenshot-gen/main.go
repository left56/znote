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
		Title:          "znote",
		WindowMode:     app.WindowCustomTitlebar,
		TitlebarHeight: 36,
		Width:          1160,
		Height:         740,
		OnKey:          a.OnGlobalKey,
		OnShortcut:     a.OnShortcut,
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

func makeDemoDiagramPNG(seed int) []byte {
	w, h := 360, 128
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(x) / float64(w)
			u := float64(y) / float64(h)
			if seed == 0 {
				r := uint8(34 + 28*t + 16*u)
				g := uint8(118 + 68*t - 12*u)
				b := uint8(82 + 42*u)
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
			} else {
				r := uint8(42 + 44*u)
				g := uint8(98 + 72*t)
				b := uint8(84 + 34*t)
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
			}
		}
	}
	for y := 24; y < h-24; y++ {
		for x := 22; x < 118; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 245, G: 250, B: 247, A: 255})
		}
		for x := 134; x < 230; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 224, G: 242, B: 232, A: 255})
		}
		for x := 246; x < w-22; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 214, G: 236, B: 224, A: 255})
		}
	}
	for y := 44; y < 56; y++ {
		for x := 34; x < 104; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 61, G: 158, B: 108, A: 255})
		}
		for x := 146; x < 216; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 46, G: 126, B: 84, A: 255})
		}
		for x := 258; x < w-34; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 84, G: 148, B: 120, A: 255})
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

const (
	shotCJKIME = `∞∞∞text
# 中文输入法与 Unicode 补充平面测试样本
1. 中英混排：在 Go 与 Viva UI 中编辑中文字符串。
2. Emoji 与 ZWJ 序列：🚀 🔥 ✅ 👨‍👩‍👧‍👦 🇨🇳
3. 补充平面汉字：𠮷 𠀀 𪚥
∞∞∞go
package ime
// 混排注释 🚀
func hello() string { return "你好，世界 𠮷" }
`
	shotMath = `∞∞∞math
// 实时数学计算块
radius = 5
area = radius^2 * PI
sqrt(9)
13 inches in cm
time = 3900 seconds to minutes
time * 2
单价 = 199
数量 = 4
折后 = 单价 * 数量 - 15%
sum
`
	shotPolyglot = `∞∞∞python
@dataclass
class NoteItem:
    title: str
    done: bool = False
∞∞∞rust
pub struct Scratch {
    pub title: String,
    pub lines: usize,
}
∞∞∞css
.heynote-theme {
  accent: #3f9f6d;
  surface: rgb(245, 248, 246);
  highlight: hsl(149, 44%, 44%);
  muted: rgba(34, 43, 38, 0.72);
}
∞∞∞http
GET https://api.heynote.local/v1/buffers HTTP/1.1
∞∞∞math
budget = 100 EUR in USD
budget * 2
100 USD to CNY
`
)

func main() {
	outDir := filepath.Join("docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	// 1. 暗色主题纯文本多块工作区（默认收起图片托盘，满屏极简 + 每块独立行号）
	capture(filepath.Join(outDir, "01-dark-workspace.png"), vivaadapter.Options{
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.CreateBuffer("接口草稿")
		a.CreateBufferInFolder("待办清单", "")
		a.SwitchBuffer(a.Workspace().Index().Buffers[0].ID)
		a.SetShowSidebar(true)
		a.JumpToBlock(1)
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 2. 亮色主题纯文本多块工作区（松纸白 + 柔和松绿 + 独立行号）
	capture(filepath.Join(outDir, "02-light-workspace.png"), vivaadapter.Options{
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.CreateBuffer("文件2")
		a.CreateBufferInFolder("文件3", "")
		a.SwitchBuffer(a.Workspace().Index().Buffers[0].ID)
		a.SetShowSidebar(true)
		a.JumpToBlock(1)
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 3. 右上角浮动查找与替换卡片 + 默认当前块高亮匹配
	capture(filepath.Join(outDir, "03-find-replace.png"), vivaadapter.Options{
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
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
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
		InitialContent:  shotCJKIME,
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.Doc().SetSelection(text.Range{Start: a.Doc().RuneCount(), End: a.Doc().RuneCount()})
		_ = sess.Compose("zhongwen_shuru")
	})

	// 7. Math Block 跟随文本的翠绿可点击快速复制结果按钮
	capture(filepath.Join(outDir, "07-math-and-multiline.png"), vivaadapter.Options{
		InitialContent:  shotMath,
		DarkTheme:       true,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		_ = sess.ClickLabel("MainEditor")
		a.JumpToBlock(0)
	})

	// 8. 全新「图文 (richtext)」块：编辑框内直接渲染图片（文字与图片同行混排）+ 选中态翠绿框/缩放锚点/尺寸条
	capture(filepath.Join(outDir, "08-markdown-render-and-image.png"), vivaadapter.Options{
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(true)
		a.JumpToBlock(0)
		a.Doc().SetSelection(text.Range{Start: a.Doc().RuneIndex(a.Index().Blocks[0].ContentEnd), End: a.Doc().RuneIndex(a.Index().Blocks[0].ContentEnd)})
		a.SetClipboardProvider(fakeShotClipboard{pngBytes: makeDemoDiagramPNG(0)})
		a.PasteImageOrMixed("\n架构草图：")
		a.Doc().Insert("  ← 图片即文字，同行编排\n")
		a.SetClipboardProvider(fakeShotClipboard{pngBytes: makeDemoDiagramPNG(1)})
		a.PasteImageOrMixed("选中缩放：")
		a.Doc().Insert("\n下方正文自动避让，零重叠、可直接编辑。")
		_ = sess.Frame()
		imgs := a.InlineImages()
		if len(imgs) >= 2 {
			a.SelectImageAtDocStart(imgs[1].DocStart)
		}
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})

	// 9. ⌘+Shift+P 命令面板弹窗
	capture(filepath.Join(outDir, "09-command-palette.png"), vivaadapter.Options{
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

	// 10. Heynote 文档扩展：Python/Rust/CSS 行内颜色预览色块 + HTTP + 汇率换算 Math Block
	capture(filepath.Join(outDir, "10-polyglot-colors-currency.png"), vivaadapter.Options{
		InitialContent:  shotPolyglot,
		DarkTheme:       false,
		DisableAutosave: true,
	}, func(a *vivaadapter.App, sess *headless.Session) {
		a.SetShowSidebar(false)
		a.JumpToBlock(2)
		_ = sess.Frame()
		a.Code().SetScrollY(0)
	})
}
