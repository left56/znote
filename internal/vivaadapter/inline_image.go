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

	"github.com/left56/znote/internal/blockengine"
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

// InlineImageInfo 描述编辑器内已渲染的单张内联图片（供测试与交互断言）。
type InlineImageInfo struct {
	DocStart   int
	DocEnd     int
	DocLine    int
	Path       string
	WidthPx    int
	OrigW      int
	OrigH      int
	Selected   bool
	Rect       gfx.Rect
	HandleRect gfx.Rect
}

type renderedImageHit struct {
	id         gfx.ID
	handleID   gfx.ID
	docStart   int
	docEnd     int
	docLine    int
	path       string
	widthPx    int
	origW      int
	origH      int
	selected   bool
	rect       gfx.Rect
	handleRect gfx.Rect
}

type imageToolbarAction uint8

const (
	imgActionNone imageToolbarAction = iota
	imgActionShrink
	imgActionGrow
	imgActionReset
	imgActionCopy
)

type imageActionHit struct {
	id       gfx.ID
	action   imageToolbarAction
	docStart int
	docEnd   int
	path     string
	rect     gfx.Rect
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

// InlineImages 返回最近一帧在编辑框内渲染的全部内联图片列表。
func (a *App) InlineImages() []InlineImageInfo {
	out := make([]InlineImageInfo, len(a.renderedImages))
	for i, img := range a.renderedImages {
		out[i] = InlineImageInfo{
			DocStart:   img.docStart,
			DocEnd:     img.docEnd,
			DocLine:    img.docLine,
			Path:       img.path,
			WidthPx:    img.widthPx,
			OrigW:      img.origW,
			OrigH:      img.origH,
			Selected:   img.selected,
			Rect:       img.rect,
			HandleRect: img.handleRect,
		}
	}
	return out
}

// SelectedImage 返回当前选中的内联图片信息（若无选中图片则返回 false）。
// 始终以最新显示投影中的 WidthPx/DocStart/DocEnd 为准，确保连续按键缩放时不会读取到上一帧旧宽度。
func (a *App) SelectedImage() (InlineImageInfo, bool) {
	if a.selectedImgEnd <= a.selectedImgStart {
		return InlineImageInfo{}, false
	}
	span, ok := a.ensureProjection().ImageCoveringDocSpan(a.selectedImgStart, a.selectedImgEnd)
	if !ok {
		return InlineImageInfo{}, false
	}
	info := InlineImageInfo{
		DocStart: span.DocStart,
		DocEnd:   span.DocEnd,
		DocLine:  span.DocLine,
		Path:     span.Path,
		WidthPx:  span.WidthPx,
		OrigW:    span.OrigW,
		OrigH:    span.OrigH,
		Selected: true,
	}
	for _, img := range a.renderedImages {
		if img.selected && img.docStart == span.DocStart && img.docEnd == span.DocEnd {
			info.Rect = img.rect
			info.HandleRect = img.handleRect
			break
		}
	}
	return info, true
}

// ClearSelectedImage 取消当前内联图片的选中状态。
func (a *App) ClearSelectedImage() {
	a.selectedImgStart = 0
	a.selectedImgEnd = 0
	a.imgResizeActive = false
}

// SelectImageAtDocStart 按文档起始字节选中指定的内联图片，并将编辑器选区对齐到令牌边界。
func (a *App) SelectImageAtDocStart(docStart int) bool {
	span, ok := a.ensureProjection().ImageAtDocStart(docStart)
	if !ok {
		return false
	}
	a.selectedImgStart = span.DocStart
	a.selectedImgEnd = span.DocEnd
	a.doc.SetSelection(text.Range{Start: span.DocStartRune, End: span.DocEndRune})
	a.syncDocumentState()
	a.statusNotice = "已选中图片（拖拽右下角或 ⌘+/⌘- 可缩放）"
	return true
}

// ResizeSelectedImage 将当前选中的内联图片调整为指定宽度（单步可撤销）。
func (a *App) ResizeSelectedImage(newWidth int) bool {
	span, ok := a.ensureProjection().ImageCoveringDocSpan(a.selectedImgStart, a.selectedImgEnd)
	if !ok {
		return false
	}
	newWidth = clampInt(newWidth, 48, 680)
	if newWidth == span.WidthPx {
		return true
	}
	newTok := blockengine.FormatInlineImageToken(span.Path, newWidth)
	a.doc.ReplaceRange(text.Range{Start: span.DocStartRune, End: span.DocEndRune}, newTok)
	newEndB := span.DocStart + len(newTok)
	newEndR := a.doc.RuneIndex(newEndB)
	a.selectedImgStart = span.DocStart
	a.selectedImgEnd = newEndB
	a.doc.SetSelection(text.Range{Start: span.DocStartRune, End: newEndR})
	a.markDocumentChanged()
	a.statusNotice = fmt.Sprintf("图片宽度已调整为 %dpx", newWidth)
	return true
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

// CopySelectedImagePNG 将当前选中图片的原图 PNG 写入系统剪贴板。
func (a *App) CopySelectedImagePNG() bool {
	info, ok := a.SelectedImage()
	if !ok {
		return false
	}
	return a.CopyImageAsset(info.Path)
}

// imageBitmapCache 缓存内联图片的原始尺寸与按显示尺寸缩放后的预乘 BGRA gfx.Bitmap。
type imageBitmapCache struct {
	items  map[string]gfx.Bitmap
	sizes  map[string][2]int
	nextID uint64
}

func newImageBitmapCache() *imageBitmapCache {
	return &imageBitmapCache{
		items:  make(map[string]gfx.Bitmap),
		sizes:  make(map[string][2]int),
		nextID: 1,
	}
}

func (c *imageBitmapCache) dimensions(a *App, relOrAbs string) (w, h int, ok bool) {
	path := strings.TrimSpace(relOrAbs)
	if path == "" || a.workspace == nil {
		return 0, 0, false
	}
	if sz, exists := c.sizes[path]; exists {
		return sz[0], sz[1], sz[0] > 0 && sz[1] > 0
	}
	data, err := a.workspace.ReadAsset(path)
	if err != nil || len(data) == 0 {
		return 0, 0, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 0, 0, false
	}
	c.sizes[path] = [2]int{cfg.Width, cfg.Height}
	return cfg.Width, cfg.Height, true
}

func (c *imageBitmapCache) getForSize(a *App, relOrAbs string, targetW, targetH int) (gfx.Bitmap, bool) {
	path := strings.TrimSpace(relOrAbs)
	if path == "" || a.workspace == nil || targetW <= 0 || targetH <= 0 {
		return gfx.Bitmap{}, false
	}
	// 量化到 4px 网格避免实时拖拽缩放时缓存键爆炸
	qw := max(4, (targetW+2)/4*4)
	qh := max(4, (targetH+2)/4*4)
	cacheKey := fmt.Sprintf("%dx%d::%s", qw, qh, path)
	if bmp, ok := c.items[cacheKey]; ok {
		return bmp, true
	}
	if len(c.items) > 48 {
		clear(c.items)
	}
	data, err := a.workspace.ReadAsset(path)
	if err != nil || len(data) == 0 {
		return gfx.Bitmap{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return gfx.Bitmap{}, false
	}
	c.sizes[path] = [2]int{img.Bounds().Dx(), img.Bounds().Dy()}
	bmp := resampleToBGRABitmap(img, c.nextID, qw, qh)
	c.nextID++
	c.items[cacheKey] = bmp
	return bmp, true
}

// resampleToBGRABitmap 使用双线性近似将 Go image.Image 重采样为指定尺寸的预乘 BGRA gfx.Bitmap。
func resampleToBGRABitmap(src image.Image, id uint64, dstW, dstH int) gfx.Bitmap {
	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return gfx.Bitmap{}
	}
	pix := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		sy := bounds.Min.Y + y*srcH/dstH
		rowOff := y * dstW * 4
		for x := 0; x < dstW; x++ {
			sx := bounds.Min.X + x*srcW/dstW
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

// PasteImageOrMixed 检查剪贴板中是否包含图片或图片文件（可同时伴随文字）。
// 保存至 assets/ 后自动将当前块切换为「图文（richtext）」类型并在光标处原位插入内联图片令牌。
func (a *App) PasteImageOrMixed(clipText string) bool {
	if a.clipboardRead == nil || a.workspace == nil {
		return false
	}
	if a.imgCache == nil {
		a.imgCache = newImageBitmapCache()
	}

	var tokens []string
	if a.clipboardRead.HasImage() {
		if pngBytes, err := a.clipboardRead.ImagePNG(); err == nil && len(pngBytes) > 0 {
			if rel, saveErr := a.workspace.SaveAsset(pngBytes, "png"); saveErr == nil {
				w := 240
				if origW, _, ok := a.imgCache.dimensions(a, rel); ok {
					w = clampInt(origW, 120, 320)
				}
				tokens = append(tokens, blockengine.FormatInlineImageToken(rel, w))
			}
		}
	}
	if len(tokens) == 0 {
		if files, err := a.clipboardRead.Files(); err == nil && len(files) > 0 {
			for _, fp := range files {
				if ext, ok := isImageFileExt(fp); ok {
					if data, rerr := os.ReadFile(fp); rerr == nil && len(data) > 0 {
						if rel, serr := a.workspace.SaveAsset(data, ext); serr == nil {
							w := 240
							if origW, _, ok := a.imgCache.dimensions(a, rel); ok {
								w = clampInt(origW, 120, 320)
							}
							tokens = append(tokens, blockengine.FormatInlineImageToken(rel, w))
						}
					}
				}
			}
		}
	}
	if len(tokens) == 0 {
		return false
	}

	var inserted string
	if strings.TrimSpace(clipText) != "" {
		inserted = clipText + strings.Join(tokens, " ")
	} else {
		inserted = strings.Join(tokens, " ")
	}
	a.insertInlineImageAndSwitchType(inserted)
	return true
}

// OnFileDrop 支持将系统图片文件直接拖入编辑器导入 assets/，自动切换为「图文」类型并内联渲染。
func (a *App) OnFileDrop(event gfx.FileDropEvent) bool {
	if a.workspace == nil || len(event.Files) == 0 {
		return false
	}
	if a.imgCache == nil {
		a.imgCache = newImageBitmapCache()
	}
	var tokens []string
	for _, f := range event.Files {
		fp := ui.FilePath(f)
		if fp == "" {
			continue
		}
		if ext, ok := isImageFileExt(fp); ok {
			if data, err := os.ReadFile(fp); err == nil && len(data) > 0 {
				if rel, serr := a.workspace.SaveAsset(data, ext); serr == nil {
					w := 240
					if origW, _, ok := a.imgCache.dimensions(a, rel); ok {
						w = clampInt(origW, 120, 320)
					}
					tokens = append(tokens, blockengine.FormatInlineImageToken(rel, w))
				}
			}
		}
	}
	if len(tokens) == 0 {
		return false
	}
	a.insertInlineImageAndSwitchType(strings.Join(tokens, " "))
	return true
}

// insertInlineImageAndSwitchType 自动将当前活动块切换为 LangRichText（图文），并在光标处插入内联图片令牌。
func (a *App) insertInlineImageAndSwitchType(snippet string) {
	a.syncDocumentState()
	if a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
		sel := a.doc.Selection()
		if sel.Start == sel.End {
			caretB := a.snapOffsetOffDelimiter(a.doc.ByteOffset(sel.Start), 1)
			r := a.doc.RuneIndex(caretB)
			a.doc.SetSelection(text.Range{Start: r, End: r})
		}
		if a.index.Blocks[a.activeBlock].Language != blockengine.LangRichText {
			a.index = blockengine.ChangeBlockLanguage(a.backend, a.index, a.activeBlock, blockengine.LangRichText)
		}
		if a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
			b := a.index.Blocks[a.activeBlock]
			s := a.doc.Selection()
			sb := a.doc.ByteOffset(s.Start)
			eb := a.doc.ByteOffset(s.End)
			if sb < b.ContentStart {
				sb = b.ContentStart
			}
			if eb < sb {
				eb = sb
			}
			a.doc.SetSelection(text.Range{Start: a.doc.RuneIndex(sb), End: a.doc.RuneIndex(eb)})
		}
	}
	sel := a.doc.Selection()
	a.doc.ReplaceRange(sel, snippet)
	a.proj = nil
	a.markDocumentChanged()
	a.statusNotice = "已插入图片并切换为「图文」模式（点击图片可缩放）"
}
