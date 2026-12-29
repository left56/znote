package vivaadapter

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/left56/znote/internal/editorcore"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
)

// ClipboardProvider 抽象系统剪贴板读取（便于单元测试注入真实 PNG 与图文混合场景）。
type ClipboardProvider interface {
	HasImage() bool
	ImagePNG() ([]byte, error)
	Files() ([]string, error)
	Text() (string, error)
}

type nativeClipboardProvider struct{}

func (nativeClipboardProvider) HasImage() bool            { return vivaapp.HasClipboardImage() }
func (nativeClipboardProvider) ImagePNG() ([]byte, error) { return vivaapp.ClipboardImagePNG() }
func (nativeClipboardProvider) Files() ([]string, error)  { return vivaapp.ClipboardFiles() }
func (nativeClipboardProvider) Text() (string, error)     { return vivaapp.ClipboardText() }

// ImageRef 描述文档中引用的单张本地图片（![alt](assets/...)）。
type ImageRef struct {
	Path    string
	Alt     string
	DocLine int
	StartB  int
	EndB    int
}

// ImagePillKind 区分图片引用行尾的可点击操作胶囊类型。
type ImagePillKind uint8

const (
	// ImagePillCopy 复制原图 PNG 到系统剪贴板。
	ImagePillCopy ImagePillKind = iota
	// ImagePillPreview 弹出大图预览对话框。
	ImagePillPreview
)

// ImagePillInfo 描述单个已渲染的图片行内胶囊热区（供测试与交互断言）。
type ImagePillInfo struct {
	Kind    ImagePillKind
	DocLine int
	Path    string
	Rect    gfx.Rect
}

type imagePillHit struct {
	id      gfx.ID
	kind    ImagePillKind
	docLine int
	path    string
	rect    gfx.Rect
}

// SetClipboardProvider 注入自定义剪贴板读取器（供测试模拟图片/图文粘贴）。
func (a *App) SetClipboardProvider(p ClipboardProvider) {
	if p == nil {
		a.clipboardRead = nativeClipboardProvider{}
		return
	}
	a.clipboardRead = p
}

// SetClipboardImageWriter 注入自定义图片剪贴板写入回调（供单元测试断言复制出的 PNG 字节）。
func (a *App) SetClipboardImageWriter(fn func([]byte) error) {
	a.clipboardWriteImage = fn
}

// ShowImageTray 返回底部图片托盘当前是否展开（默认收起）。
func (a *App) ShowImageTray() bool { return a.showImageTray }

// SetShowImageTray 设置是否展开底部图片托盘。
func (a *App) SetShowImageTray(show bool) { a.showImageTray = show }

// OpenImagePreview 打开指定图片的大图预览弹窗。
func (a *App) OpenImagePreview(path string, docLine int) {
	if strings.TrimSpace(path) == "" {
		return
	}
	a.previewImagePath = path
	a.previewImageLine = docLine
	a.previewImageOpen = true
}

// CloseImagePreview 关闭大图预览弹窗。
func (a *App) CloseImagePreview() {
	a.previewImageOpen = false
	a.previewImagePath = ""
	a.previewImageLine = 0
}

// ImagePills 返回最近一帧渲染出的图片行内胶囊按钮列表。
func (a *App) ImagePills() []ImagePillInfo {
	out := make([]ImagePillInfo, len(a.imagePills))
	for i, p := range a.imagePills {
		out[i] = ImagePillInfo{
			Kind:    p.kind,
			DocLine: p.docLine,
			Path:    p.path,
			Rect:    p.rect,
		}
	}
	return out
}

// imageBitmapCache 将磁盘或内存 assets/ 图片解码为 Viva 所需的预乘 BGRA gfx.Bitmap，
// 按「路径 + 尺寸规格」独立缓存原图预览与缩略图。
type imageBitmapCache struct {
	items  map[string]gfx.Bitmap
	sizes  map[string][2]int // 原始图片像素宽高
	nextID uint64
}

func newImageBitmapCache() *imageBitmapCache {
	return &imageBitmapCache{
		items:  make(map[string]gfx.Bitmap),
		sizes:  make(map[string][2]int),
		nextID: 1,
	}
}

func (c *imageBitmapCache) getScaled(a *App, relOrAbs, bucket string, maxW, maxH int) (gfx.Bitmap, [2]int, bool) {
	path := strings.TrimSpace(relOrAbs)
	if path == "" || a.workspace == nil {
		return gfx.Bitmap{}, [2]int{}, false
	}
	cacheKey := bucket + "::" + path
	if bmp, ok := c.items[cacheKey]; ok {
		return bmp, c.sizes[path], true
	}
	data, err := a.workspace.ReadAsset(path)
	if err != nil || len(data) == 0 {
		return gfx.Bitmap{}, [2]int{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return gfx.Bitmap{}, [2]int{}, false
	}
	orig := [2]int{img.Bounds().Dx(), img.Bounds().Dy()}
	c.sizes[path] = orig
	bmp := decodeToBGRABitmap(img, c.nextID, maxW, maxH)
	c.nextID++
	c.items[cacheKey] = bmp
	return bmp, orig, true
}

func (c *imageBitmapCache) getThumb(a *App, relOrAbs string, maxW, maxH int) (gfx.Bitmap, bool) {
	bmp, _, ok := c.getScaled(a, relOrAbs, fmt.Sprintf("thumb_%dx%d", maxW, maxH), maxW, maxH)
	return bmp, ok
}

func (c *imageBitmapCache) getPreview(a *App, relOrAbs string) (gfx.Bitmap, [2]int, bool) {
	return c.getScaled(a, relOrAbs, "preview_680", 680, 420)
}

// decodeToBGRABitmap 将 Go image.Image 转换为预乘 BGRA gfx.Bitmap，并按最大宽高比例缩小。
func decodeToBGRABitmap(src image.Image, id uint64, maxWidth, maxHeight int) gfx.Bitmap {
	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return gfx.Bitmap{}
	}
	dstW, dstH := srcW, srcH
	if maxWidth > 0 && dstW > maxWidth {
		dstH = max(1, dstH*maxWidth/dstW)
		dstW = maxWidth
	}
	if maxHeight > 0 && dstH > maxHeight {
		dstW = max(1, dstW*maxHeight/dstH)
		dstH = maxHeight
	}
	pix := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		sy := bounds.Min.Y + y*srcH/dstH
		rowOff := y * dstW * 4
		for x := 0; x < dstW; x++ {
			sx := bounds.Min.X + x*srcW/dstW
			// RGBA() 返回预乘 16-bit 值；钳制不超过 alpha，避免异常 PNG 造成颜色回绕。
			r, g, b, a := src.At(sx, sy).RGBA()
			rb, gb, bb, ab := byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8)
			if rb > ab {
				rb = ab
			}
			if gb > ab {
				gb = ab
			}
			if bb > ab {
				bb = ab
			}
			off := rowOff + x*4
			pix[off+0] = bb
			pix[off+1] = gb
			pix[off+2] = rb
			pix[off+3] = ab
		}
	}
	return gfx.Bitmap{
		Pix:     pix,
		Width:   dstW,
		Height:  dstH,
		Stride:  dstW * 4,
		ID:      id,
		Version: 1,
	}
}

func isImageFileExt(path string) (string, bool) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif", "webp":
		return ext, true
	default:
		return "", false
	}
}

func isLocalImagePath(raw string) bool {
	p := strings.TrimSpace(raw)
	if p == "" {
		return false
	}
	lower := strings.ToLower(p)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "data:") {
		return false
	}
	if strings.HasPrefix(lower, "assets/") {
		return true
	}
	_, ok := isImageFileExt(p)
	return ok
}

// extractImageRefsInLine 提取单行内所有本地 Markdown 图片引用 ![alt](path)。
func extractImageRefsInLine(line string, docLine, lineStartB int) []ImageRef {
	var refs []ImageRef
	offset := 0
	for offset < len(line) {
		relStart := strings.Index(line[offset:], "![")
		if relStart < 0 {
			break
		}
		start := offset + relStart
		mid := strings.Index(line[start+2:], "](")
		if mid < 0 {
			break
		}
		altEnd := start + 2 + mid
		endRel := strings.IndexByte(line[altEnd+2:], ')')
		if endRel < 0 {
			break
		}
		urlStart := altEnd + 2
		urlEnd := urlStart + endRel
		rawURL := strings.TrimSpace(line[urlStart:urlEnd])
		if isLocalImagePath(rawURL) {
			refs = append(refs, ImageRef{
				Path:    rawURL,
				Alt:     line[start+2 : altEnd],
				DocLine: docLine,
				StartB:  lineStartB + start,
				EndB:    lineStartB + urlEnd + 1,
			})
		}
		offset = urlEnd + 1
	}
	return refs
}

// CollectImageRefs 按作用域收集当前活动块或整个缓冲区中的本地图片引用（自动跳过隐藏分隔符行）。
func (a *App) CollectImageRefs(allBlocks bool) []ImageRef {
	if a.index == nil || len(a.index.Blocks) == 0 {
		return nil
	}
	val := a.index.Text
	startBlk, endBlk := 0, len(a.index.Blocks)-1
	if !allBlocks && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
		startBlk, endBlk = a.activeBlock, a.activeBlock
	}
	var out []ImageRef
	for i := startBlk; i <= endBlk; i++ {
		b := a.index.Blocks[i]
		for docLine := b.ContentStartLine; docLine <= b.EndLine && docLine < len(a.index.LineStarts); docLine++ {
			ls := a.index.LineStarts[docLine]
			le := len(val)
			if docLine+1 < len(a.index.LineStarts) {
				le = max(ls, a.index.LineStarts[docLine+1]-1)
			}
			if le > ls && val[le-1] == '\r' {
				le--
			}
			if le <= ls {
				continue
			}
			line := val[ls:le]
			if !strings.Contains(line, "![") {
				continue
			}
			out = append(out, extractImageRefsInLine(line, docLine, ls)...)
		}
	}
	return out
}

// CopyImageAsset 读取本地图片资源并以标准 PNG 写入系统图片剪贴板，供其他应用直接 ⌘+V 粘贴。
func (a *App) CopyImageAsset(path string) bool {
	if a.workspace == nil || a.clipboardWriteImage == nil {
		return false
	}
	data, err := a.workspace.ReadAsset(path)
	if err != nil || len(data) == 0 {
		a.statusNotice = "未找到图片文件: " + path
		return false
	}
	pngBytes := data
	// 若不是标准 PNG 文件头（例如 JPG/GIF），解码后重编码为 PNG 确保各对话框兼容性。
	if len(data) < 8 || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		img, _, derr := image.Decode(bytes.NewReader(data))
		if derr != nil {
			a.statusNotice = "图片解码失败: " + derr.Error()
			return false
		}
		var buf bytes.Buffer
		if eerr := png.Encode(&buf, img); eerr != nil {
			a.statusNotice = "图片编码失败: " + eerr.Error()
			return false
		}
		pngBytes = buf.Bytes()
	}
	if err := a.clipboardWriteImage(pngBytes); err != nil {
		a.statusNotice = "复制图片失败: " + err.Error()
		return false
	}
	a.copiedImagePath = path
	a.copiedImageAt = time.Now()
	a.statusNotice = "已复制图片到剪贴板，可直接 ⌘V 粘贴"
	return true
}

// CopyImageAtCaretLine 复制当前光标所在行引用的第一张本地图片到系统剪贴板（⌘+Shift+C）。
func (a *App) CopyImageAtCaretLine() bool {
	val := a.doc.String()
	caretB := a.doc.ByteOffset(a.doc.Caret())
	pos := editorcore.PositionAt(val, caretB)
	ls, le := editorcore.LineByteRange(val, pos.Line)
	if le <= ls {
		a.statusNotice = "当前行不包含图片引用"
		return false
	}
	refs := extractImageRefsInLine(val[ls:le], pos.Line, ls)
	if len(refs) == 0 {
		a.statusNotice = "当前行不包含图片引用"
		return false
	}
	return a.CopyImageAsset(refs[0].Path)
}

// PasteImageOrMixed 检查剪贴板中是否包含图片或图片文件（可同时伴随文字）。
// 保存至 assets/ 后在当前光标处原位插入 Markdown 图片语法，不改变当前块语言。
func (a *App) PasteImageOrMixed(clipText string) bool {
	if a.clipboardRead == nil || a.workspace == nil {
		return false
	}

	var mdParts []string
	if a.clipboardRead.HasImage() {
		if pngBytes, err := a.clipboardRead.ImagePNG(); err == nil && len(pngBytes) > 0 {
			if rel, saveErr := a.workspace.SaveAsset(pngBytes, "png"); saveErr == nil {
				mdParts = append(mdParts, fmt.Sprintf("![image](%s)", rel))
			}
		}
	}
	if len(mdParts) == 0 {
		if files, err := a.clipboardRead.Files(); err == nil && len(files) > 0 {
			for _, fp := range files {
				if ext, ok := isImageFileExt(fp); ok {
					if data, rerr := os.ReadFile(fp); rerr == nil && len(data) > 0 {
						if rel, serr := a.workspace.SaveAsset(data, ext); serr == nil {
							name := strings.TrimSuffix(filepath.Base(fp), filepath.Ext(fp))
							mdParts = append(mdParts, fmt.Sprintf("![%s](%s)", name, rel))
						}
					}
				}
			}
		}
	}

	if len(mdParts) == 0 {
		return false
	}

	// 图文混合时保留粘贴文本并附加图片 Markdown。
	var inserted string
	if strings.TrimSpace(clipText) != "" {
		inserted = clipText
		if !strings.HasSuffix(inserted, "\n") {
			inserted += "\n"
		}
		inserted += strings.Join(mdParts, "\n")
	} else {
		inserted = strings.Join(mdParts, "\n")
	}

	a.insertImageSnippet(inserted)
	return true
}

// OnFileDrop 支持将系统图片文件直接拖入编辑器导入 assets/ 并插入 Markdown 图片语法。
func (a *App) OnFileDrop(event gfx.FileDropEvent) bool {
	if a.workspace == nil || len(event.Files) == 0 {
		return false
	}
	var mdParts []string
	for _, f := range event.Files {
		fp := ui.FilePath(f)
		if fp == "" {
			continue
		}
		if ext, ok := isImageFileExt(fp); ok {
			if data, err := os.ReadFile(fp); err == nil && len(data) > 0 {
				if rel, serr := a.workspace.SaveAsset(data, ext); serr == nil {
					name := strings.TrimSuffix(filepath.Base(fp), filepath.Ext(fp))
					mdParts = append(mdParts, fmt.Sprintf("![%s](%s)", name, rel))
				}
			}
		}
	}
	if len(mdParts) == 0 {
		return false
	}
	a.insertImageSnippet(strings.Join(mdParts, "\n"))
	return true
}

func (a *App) insertImageSnippet(snippet string) {
	sel := a.doc.Selection()
	a.doc.ReplaceRange(sel, snippet)
	a.markDocumentChanged()
	a.statusNotice = "已粘贴图片至 assets/（可点行尾「复制图片」贴到其他软件）"
}

func (a *App) jumpToImageLine(docLine int) {
	if a.index == nil || docLine < 0 || docLine >= len(a.index.LineStarts) {
		return
	}
	off := a.index.LineStarts[docLine]
	r := a.doc.RuneIndex(off)
	a.doc.SetSelection(text.Range{Start: r, End: r})
	a.syncDocumentState()
	a.revealDocByte(off)
	a.focusEditorPending = true
}

// renderImageTray 渲染默认收起的底部图片托盘，方便在多张截图中直观认图并一键复制原图。
func (a *App) renderImageTray() {
	refs := a.CollectImageRefs(a.imageTrayAllBlocks)
	_, activeBorder, _ := activeSidebarRowColors(a.darkTheme)
	activeBg, _, _ := activeSidebarRowColors(a.darkTheme)
	now := time.Now()

	ui.Row().FillWidth().Height(96).PadX(10).PadY(8).Gap(10).Items(ui.Center).
		Background(a.theme.Card).Children(func() {
		// 左侧控制列：标题 + 作用域切换 + 收起按钮
		ui.Column().Width(104).FillHeight().Gap(6).Children(func() {
			ui.Row().FillWidth().Items(ui.Center).Children(func() {
				ui.Textf("图片 (%d)", len(refs)).FontSize(11).Weight(gfx.WeightSemibold).Color(a.theme.Foreground)
				ui.Spacer()
				if chromeIconButton(iconClose, "收起图片托盘", "收起图片托盘 (⌘⇧I)", false,
					a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
					a.showImageTray = false
				}
			})
			ui.Row().FillWidth().Gap(4).Children(func() {
				cur := ui.Row().Height(22).PadX(7).Radius(4).Items(ui.Center)
				if !a.imageTrayAllBlocks {
					cur = cur.Background(activeBg).Border(1, activeBorder)
				} else {
					cur = cur.Background(a.theme.Muted)
				}
				cur = cur.Hit(ui.ID(), "当前块图片")
				if cur.Clicked() {
					a.imageTrayAllBlocks = false
				}
				cur.Children(func() {
					ui.Text("当前块").FontSize(10).Color(a.theme.Foreground)
				})

				all := ui.Row().Height(22).PadX(7).Radius(4).Items(ui.Center)
				if a.imageTrayAllBlocks {
					all = all.Background(activeBg).Border(1, activeBorder)
				} else {
					all = all.Background(a.theme.Muted)
				}
				all = all.Hit(ui.ID(), "本页全部图片")
				if all.Clicked() {
					a.imageTrayAllBlocks = true
				}
				all.Children(func() {
					ui.Text("本页").FontSize(10).Color(a.theme.Foreground)
				})
			})
		})

		ui.Row().Width(1).FillHeight().Background(a.theme.Border)

		// 右侧缩略图区（单排横向展示，超出自动换排并可滚动）
		if len(refs) == 0 {
			ui.Row().Fill().Items(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text("暂无图片 · ⌘V 粘贴截图或拖入图片文件即可保存").FontSize(11).Muted()
			})
			return
		}
		if a.imgCache == nil {
			a.imgCache = newImageBitmapCache()
		}
		ui.Scroll().Fill().Children(func() {
			ui.Flow().FillWidth().Gap(8).Children(func() {
				for idx, ref := range refs {
					r := ref
					copied := a.copiedImagePath == r.Path && now.Sub(a.copiedImageAt) < 1200*time.Millisecond
					ui.KeyInt(idx)
					cardBorder := a.theme.Border
					cardBg := a.theme.Background
					if copied {
						cardBorder = activeBorder
						cardBg = activeBg
					}
					card := ui.Row().Height(74).Pad(4).Gap(6).Radius(6).Items(ui.Center).
						Background(cardBg).Border(1, cardBorder).
						Hit(ui.ID(), "复制图片 "+r.Path).Tooltip("点击卡片直接复制原图到剪贴板")
					if card.Clicked() {
						a.CopyImageAsset(r.Path)
					}
					card.Children(func() {
						if bmp, ok := a.imgCache.getThumb(a, r.Path, 108, 62); ok {
							ui.Image(bmp).Width(float32(bmp.Width)).Height(float32(bmp.Height))
						} else {
							ui.Row().Size(84, 62).Radius(4).Items(ui.Center).Justify(ui.Center).
								Background(a.theme.Muted).Children(func() {
								ui.Icon(iconImage).Size(18, 18).Color(a.theme.MutedForeground)
							})
						}
						ui.Column().Height(62).Justify(ui.Between).Children(func() {
							label := "复制"
							fg := a.theme.MutedForeground
							if copied {
								label = "✓ 已复制"
								fg = activeBorder
							}
							ui.Text(label).FontSize(10).Weight(gfx.WeightMedium).Color(fg)
							ui.Row().Gap(2).Children(func() {
								if chromeIconButton(iconSearch, "预览图片", "查看大图", false,
									a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
									a.OpenImagePreview(r.Path, r.DocLine)
								}
								if chromeIconButton(iconArrowUp, "定位图片行", "跳转到对应文本行", false,
									a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
									a.jumpToImageLine(r.DocLine)
								}
							})
						})
					})
				}
			})
		})
	})
}

// renderImagePreviewModal 渲染大图预览弹窗（含一键复制原图与定位文本行）。
func (a *App) renderImagePreviewModal() {
	if !a.previewImageOpen || a.previewImagePath == "" {
		return
	}
	if a.imgCache == nil {
		a.imgCache = newImageBitmapCache()
	}
	path := a.previewImagePath
	docLine := a.previewImageLine
	copied := a.copiedImagePath == path && time.Since(a.copiedImageAt) < 1200*time.Millisecond

	closed := ui.Modal(&a.previewImageOpen, "图片预览", ui.ModalSpec{Width: 720}, func() {
		ui.Column().FillWidth().Gap(8).Items(ui.Center).Children(func() {
			bmp, orig, ok := a.imgCache.getPreview(a, path)
			if ok {
				ui.Row().Pad(6).Radius(6).Background(a.theme.Card).Border(1, a.theme.Border).Children(func() {
					ui.Image(bmp).Width(float32(bmp.Width)).Height(float32(bmp.Height))
				})
				ui.Textf("%s · %d × %d px", path, orig[0], orig[1]).FontSize(11).Mono().Muted()
			} else {
				ui.Text("无法加载图片: "+path).FontSize(12).Muted()
			}
		})
	}, func() {
		if ui.Button("定位到文本行").Small().Ghost().Clicked() {
			a.CloseImagePreview()
			a.jumpToImageLine(docLine)
		}
		if ui.Button("关闭").Small().Ghost().Clicked() {
			a.CloseImagePreview()
		}
		copyLabel := "复制图片"
		if copied {
			copyLabel = "✓ 已复制"
		}
		if ui.Button(copyLabel).Small().Clicked() {
			a.CopyImageAsset(path)
		}
	})
	if closed || !a.previewImageOpen {
		a.CloseImagePreview()
	}
}
