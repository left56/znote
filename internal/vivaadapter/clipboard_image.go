package vivaadapter

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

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

// SetClipboardProvider 注入自定义剪贴板读取器（供测试模拟图片/图文粘贴）。
func (a *App) SetClipboardProvider(p ClipboardProvider) {
	if p == nil {
		a.clipboardRead = nativeClipboardProvider{}
		return
	}
	a.clipboardRead = p
}

// imageBitmapCache 将磁盘或内存 assets/ 图片解码为 Viva 所需的预乘 BGRA gfx.Bitmap 并缓存。
type imageBitmapCache struct {
	items   map[string]gfx.Bitmap
	nextID  uint64
	maxSide int
}

func newImageBitmapCache() *imageBitmapCache {
	return &imageBitmapCache{
		items:   make(map[string]gfx.Bitmap),
		nextID:  1,
		maxSide: 760,
	}
}

func (c *imageBitmapCache) get(a *App, relOrAbs string) (gfx.Bitmap, bool) {
	key := strings.TrimSpace(relOrAbs)
	if key == "" {
		return gfx.Bitmap{}, false
	}
	if bmp, ok := c.items[key]; ok {
		return bmp, true
	}
	if a.workspace == nil {
		return gfx.Bitmap{}, false
	}
	data, err := a.workspace.ReadAsset(key)
	if err != nil || len(data) == 0 {
		return gfx.Bitmap{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return gfx.Bitmap{}, false
	}
	bmp := decodeToBGRABitmap(img, c.nextID, c.maxSide)
	c.nextID++
	c.items[key] = bmp
	return bmp, true
}

// decodeToBGRABitmap 将 Go image.Image 转换为预乘 BGRA gfx.Bitmap，并在超宽时按比例缩小。
func decodeToBGRABitmap(src image.Image, id uint64, maxWidth int) gfx.Bitmap {
	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return gfx.Bitmap{}
	}
	dstW, dstH := srcW, srcH
	if maxWidth > 0 && srcW > maxWidth {
		dstW = maxWidth
		dstH = max(1, srcH*maxWidth/srcW)
	}
	pix := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		sy := bounds.Min.Y + y*srcH/dstH
		rowOff := y * dstW * 4
		for x := 0; x < dstW; x++ {
			sx := bounds.Min.X + x*srcW/dstW
			// RGBA() 返回预乘 16-bit 值，右移 8 位后按 B,G,R,A 顺序写入。
			r, g, b, a := src.At(sx, sy).RGBA()
			off := rowOff + x*4
			pix[off+0] = byte(b >> 8)
			pix[off+1] = byte(g >> 8)
			pix[off+2] = byte(r >> 8)
			pix[off+3] = byte(a >> 8)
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
// 保存至 assets/ 后生成 Markdown 图片语法插入当前块，若当前块是 Plain Text 则自动升级为 Markdown。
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

	a.insertMarkdownImageSnippet(inserted)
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
	a.insertMarkdownImageSnippet(strings.Join(mdParts, "\n"))
	return true
}

func (a *App) insertMarkdownImageSnippet(snippet string) {
	// 若当前块为 Plain Text，自动升级为 Markdown 以便渲染图片。
	if a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
		b := a.index.Blocks[a.activeBlock]
		if b.Language == blockengine.LangText {
			a.index = blockengine.ChangeBlockLanguage(a.backend, a.index, a.activeBlock, blockengine.LangMarkdown)
			a.syncDocumentState()
		}
		// 若当前在渲染态且光标不在块内，默认追加到当前块正文末尾。
		if a.IsActiveBlockMarkdownRendered() && a.activeBlock < len(a.index.Blocks) {
			cur := a.index.Blocks[a.activeBlock]
			endR := a.doc.RuneIndex(cur.ContentEnd)
			a.doc.SetSelection(text.Range{Start: endR, End: endR})
			if cur.ContentEnd > cur.ContentStart && !strings.HasSuffix(a.index.BlockContent(cur), "\n") {
				snippet = "\n" + snippet
			}
		}
	}
	sel := a.doc.Selection()
	a.doc.ReplaceRange(sel, snippet)
	a.markDocumentChanged()
	a.statusNotice = "已粘贴图片并保存至 assets/"
}
