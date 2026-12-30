package vivaadapter

import (
	"fmt"
	"math"
	"sort"
	"time"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// 显示块按行号有序，滚动时只访问与视口相交的部分。
func (p *displayProjection) firstVisibleBlock(line int) int {
	return sort.Search(len(p.Blocks), func(i int) bool { return p.Blocks[i].DispEndLine >= line })
}

// paintBlockBackgrounds 按块奇偶绘制干净的纯实色邻近块背景（基于无空行显示投影，无激活/非激活明暗遮罩）。
func (a *App) paintBlockBackgrounds(d *ui.DrawContext, snapshot components.CodeEditorSnapshot) {
	if d.Canvas == nil {
		return
	}
	proj := a.ensureProjection()
	if len(proj.Blocks) == 0 {
		return
	}
	canvas := d.Canvas
	bounds := d.Rect
	baseBg := blockSurfaceColor(a.darkTheme, 0)
	canvas.Fill(bounds, baseBg)

	if a.code.LineCount() == 0 {
		return
	}
	size := snapshot.FontSize
	if size <= 0 {
		size = d.Theme.Metrics.FontSizeM
	}
	_, cellHeight := canvas.MonoCellSize(size, snapshot.MonoFace)
	if cellHeight <= 0 {
		return
	}
	lineHeight := max(cellHeight, float32(int(size*1.5+0.5)))
	contentY := bounds.Y + 8
	contentH := max(0, bounds.Height-16)
	scrollY := a.code.ScrollY()
	barWidth := float32(0)
	if !snapshot.ScrollbarID.IsZero() {
		barWidth = 12
	}
	fillW := max(0, bounds.Width-barWidth)
	firstVisLine, lastVisLine := a.code.VisibleLines()

	canvas.Clip(gfx.Rect{X: bounds.X, Y: bounds.Y, Width: fillW, Height: bounds.Height})
	defer canvas.Unclip()

	for i := proj.firstVisibleBlock(firstVisLine); i < len(proj.Blocks); i++ {
		pb := proj.Blocks[i]
		if pb.DispStartLine > lastVisLine {
			break
		}
		visStart := max(pb.DispStartLine, firstVisLine)
		if visStart < 0 || visStart >= len(proj.LineStarts) {
			continue
		}
		y0Doc, ok0 := a.code.YAtOffset(proj.LineStarts[visStart])
		if !ok0 {
			continue
		}
		y0 := contentY + y0Doc - scrollY
		y1 := y0 + lineHeight
		if i+1 < len(proj.Blocks) {
			nextStartLine := proj.Blocks[i+1].DispStartLine
			if nextStartLine >= 0 && nextStartLine < len(proj.LineStarts) {
				if yNextDoc, okN := a.code.YAtOffset(proj.LineStarts[nextStartLine]); okN {
					y1 = contentY + yNextDoc - scrollY
				}
			}
		} else {
			endProbe := pb.DispEnd
			if endProbe > pb.DispStart {
				_, lastSz := utf8.DecodeLastRuneInString(proj.Text[pb.DispStart:endProbe])
				endProbe = max(pb.DispStart, endProbe-lastSz)
			}
			if yLastDoc, ok1 := a.code.YAtOffset(endProbe); ok1 {
				y1 = contentY + yLastDoc - scrollY + lineHeight
			}
		}
		top := max(bounds.Y, y0)
		bottom := min(bounds.Y+bounds.Height, y1)
		if i == 0 && top > bounds.Y {
			top = bounds.Y
		}
		if i == len(proj.Blocks)-1 && bottom < contentY+contentH+8 {
			bottom = bounds.Y + bounds.Height
		}
		if bottom > top {
			canvas.Fill(gfx.Rect{
				X:      bounds.X,
				Y:      top,
				Width:  fillW,
				Height: bottom - top,
			}, blockSurfaceColor(a.darkTheme, i))
		}
	}
}

// paintBlockOverlays 在无空行单画布编辑器之上绘制：
// 1. 44px 块内独立行号槽（每块均从 1 起算，自动跳过内联图片垂直占位行）；
// 2. 相邻块之间 1px 柔和横分隔线（块 i 第 1 行紧贴分隔线下方，零空行）；
// 3. richtext 块内按原子“文字”编排的高清内联图片、选中框、拖拽缩放锚点与尺寸控制条；
// 4. 行内颜色预览色块（#hex / rgb / hsl）；
// 5. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮。
func (a *App) paintBlockOverlays(d *ui.DrawContext, snapshot components.CodeEditorSnapshot, parts gfx.Scope) {
	if d.Canvas == nil || a.index == nil {
		return
	}
	proj := a.ensureProjection()
	if len(proj.Blocks) == 0 {
		return
	}
	canvas := d.Canvas
	theme := *d.Theme
	bounds := d.Rect
	size := snapshot.FontSize
	if size <= 0 {
		size = theme.Metrics.FontSizeM
	}
	cellWidth, cellHeight := canvas.MonoCellSize(size, snapshot.MonoFace)
	if cellWidth <= 0 || cellHeight <= 0 {
		return
	}
	lineHeight := max(cellHeight, float32(int(size*1.5+0.5)))
	contentY := bounds.Y + 8
	contentH := max(0, bounds.Height-16)
	scrollY := a.code.ScrollY()
	barWidth := float32(0)
	if !snapshot.ScrollbarID.IsZero() {
		barWidth = 12
	}
	decorWidth := a.decorations.GutterWidth
	if contentH <= 0 {
		return
	}
	inset := theme.Metrics.TextInsetX()
	contentX := bounds.X + inset + decorWidth
	textOriginX := contentX - a.code.ScrollX()
	tabWidth := snapshot.TabWidth
	if tabWidth <= 0 {
		tabWidth = 4
	}
	rightEdge := bounds.X + bounds.Width - barWidth - 12

	firstVisLine, lastVisLine := a.code.VisibleLines()
	caretLine := lineAtOffset(proj.LineStarts, snapshot.Caret)
	lineTopY := func(dispLine int) (float32, bool) {
		if dispLine < 0 || dispLine >= len(proj.LineStarts) {
			return 0, false
		}
		yDoc, ok := a.code.YAtOffset(proj.LineStarts[dispLine])
		if !ok {
			return 0, false
		}
		return contentY + yDoc - scrollY, true
	}

	lineEndAnchor := func(dispLine int) (lineEndX, yRow float32, ok bool) {
		val := proj.Text
		if dispLine < 0 || dispLine >= len(proj.LineStarts) {
			return 0, 0, false
		}
		lineStartB := proj.LineStarts[dispLine]
		lineEndB := len(val)
		if dispLine+1 < len(proj.LineStarts) {
			lineEndB = max(lineStartB, proj.LineStarts[dispLine+1]-1)
		}
		if lineEndB > lineStartB && val[lineEndB-1] == '\r' {
			lineEndB--
		}
		yStartDoc, okS := a.code.YAtOffset(lineStartB)
		if !okS {
			return 0, 0, false
		}
		yEndRowDoc := yStartDoc
		if lineEndB > lineStartB {
			_, lastSize := utf8.DecodeLastRuneInString(val[lineStartB:lineEndB])
			lastRuneB := max(lineStartB, lineEndB-lastSize)
			if ye, okE := a.code.YAtOffset(lastRuneB); okE {
				yEndRowDoc = float32(math.Floor(float64(ye/lineHeight+1e-4))) * lineHeight
			}
		}
		yRow = contentY + yEndRowDoc - scrollY
		if yRow+lineHeight <= contentY || yRow >= contentY+contentH {
			return 0, 0, false
		}
		segStartB := lineStartB
		if yEndRowDoc > yStartDoc+lineHeight*0.5 {
			if off, okOff := a.code.OffsetAt(gfx.Point{X: contentX + 1, Y: yRow + lineHeight/2}); okOff && off > lineStartB && off <= lineEndB {
				segStartB = off
			}
		}
		cells := proj.displayCellsUpTo(dispLine, lineEndB, tabWidth)
		if segStartB > lineStartB {
			cells -= proj.displayCellsUpTo(dispLine, segStartB, tabWidth)
		}
		return textOriginX + float32(cells)*cellWidth, yRow, true
	}

	gutterDivColor := gutterDividerColor(a.darkTheme)
	if a.showLineNumbers && decorWidth > 1 {
		canvas.Fill(gfx.Rect{
			X:      bounds.X + decorWidth - 1,
			Y:      bounds.Y,
			Width:  1,
			Height: bounds.Height,
		}, gutterDivColor)
	}

	clipRect := gfx.Rect{
		X:      bounds.X,
		Y:      contentY,
		Width:  max(0, bounds.Width-barWidth),
		Height: contentH,
	}
	canvas.Clip(clipRect)
	defer canvas.Unclip()

	hairline := blockHairlineColor(a.darkTheme)
	numFontSize := max(11, size*0.88)
	now := time.Now()

	for i := proj.firstVisibleBlock(firstVisLine); i < len(proj.Blocks); i++ {
		pb := proj.Blocks[i]
		if pb.DispStartLine > lastVisLine {
			break
		}
		effLang := pb.EffectiveLanguage
		if effLang == "" {
			effLang = pb.Language
		}

		// 1. 相邻块之间绘制 1px 柔和横分隔线（块 i 第 1 行紧贴其下，零空行）
		if i > 0 && pb.DispStartLine >= firstVisLine && pb.DispStartLine <= lastVisLine {
			if yTop, ok := lineTopY(pb.DispStartLine); ok {
				if yTop >= contentY-1 && yTop < contentY+contentH {
					canvas.Fill(gfx.Rect{
						X:      bounds.X,
						Y:      yTop,
						Width:  max(0, bounds.Width-barWidth),
						Height: 1,
					}, hairline)
				}
			}
		}

		// 2. 绘制块内独立行号（跳过内联图片垂直占位行，逻辑行号严格 1..N 连续）与行内颜色色块
		visStart := max(pb.DispStartLine, firstVisLine)
		visEnd := min(pb.DispEndLine, lastVisLine)
		for dispLine := visStart; dispLine <= visEnd; dispLine++ {
			yRow, ok := lineTopY(dispLine)
			if !ok || yRow+lineHeight <= contentY || yRow >= contentY+contentH {
				continue
			}
			relLine := dispLine - pb.DispStartLine + 1
			docLine := pb.DocStartLine + (dispLine - pb.DispStartLine)
			if dispLine < len(proj.DispLineLogical) {
				relLine = proj.DispLineLogical[dispLine]
			}
			if dispLine < len(proj.DispLineDocLine) {
				docLine = proj.DispLineDocLine[dispLine]
			}
			if a.showLineNumbers && decorWidth > 1 && relLine > 0 {
				numStyle := gfx.TextStyle{
					Size:     numFontSize,
					Weight:   gfx.WeightRegular,
					Color:    gutterNumberColor(a.darkTheme, dispLine == caretLine),
					Mono:     true,
					MonoFace: snapshot.MonoFace,
				}
				canvas.LabelAligned(
					strconvItoa(relLine),
					gfx.Rect{
						X:      bounds.X + 4,
						Y:      yRow,
						Width:  max(0, decorWidth-14),
						Height: lineHeight,
					},
					numStyle,
					gfx.AlignRight,
				)
			}

			// 3. 行内颜色预览色块（仅对非占位行、且不含图片令牌的位置绘制）
			if a.showColorPreviews && relLine > 0 && supportsColorPreview(effLang) {
				lineText := proj.LineSlice(dispLine)
				if len(lineText) > 0 {
					if colors := extractLineColors(lineText); len(colors) > 0 {
						if lineEndX, anchorY, okA := lineEndAnchor(dispLine); okA {
							a.drawLineColorSwatches(canvas, parts, docLine, colors, lineEndX, anchorY, contentX, rightEdge, lineHeight, now)
						}
					}
				}
			}
		}

		// 4. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮
		if effLang == blockengine.LangMath && pb.Index >= 0 && pb.Index < len(a.index.Blocks) {
			b := a.index.Blocks[pb.Index]
			if b.ContentStart < b.ContentEnd {
				results := a.evalMathBlock(b)
				// EvaluateBlock 为每一行保留一项，包括空行和注释。
				for j := visStart - pb.DispStartLine; j < len(results) && j <= visEnd-pb.DispStartLine; j++ {
					res := results[j]
					if !res.HasValue {
						continue
					}
					dispLine := pb.DispStartLine + res.LineIndex
					docLine := pb.DocStartLine + res.LineIndex
					if dispLine < firstVisLine || dispLine > lastVisLine || dispLine < 0 || dispLine >= len(proj.LineStarts) {
						continue
					}
					lineEndX, yRow, okA := lineEndAnchor(dispLine)
					if !okA {
						continue
					}
					copied := a.copiedMathLine == docLine && now.Sub(a.copiedMathAt) < 1200*time.Millisecond
					label := res.Formatted
					if copied {
						label = "✓ " + res.Formatted
					}
					pillStyle := gfx.TextStyle{
						Size:     max(10, size*0.9),
						Weight:   gfx.WeightMedium,
						Mono:     true,
						MonoFace: snapshot.MonoFace,
					}
					pillH := max(16, cellHeight)
					pillW := max(canvas.TextWidthStyle(label, pillStyle)+14, 24)
					pillX := lineEndX + 10
					if pillX+pillW > rightEdge {
						pillX = max(contentX, rightEdge-pillW)
					}
					pillY := yRow + (lineHeight-pillH)/2
					pillRect := gfx.Rect{X: pillX, Y: pillY, Width: pillW, Height: pillH}

					var pillID gfx.ID
					if !parts.IsZero() {
						pillID = parts.At(1_000_000 + docLine)
					}
					st := canvas.StateOf(pillID)
					bg, fg := mathPillColors(a.darkTheme, st.Hovered, st.Pressed, copied)
					pillStyle.Color = fg

					canvas.Rounded(pillRect, 4, bg)
					canvas.LabelCenter(label, pillRect, pillStyle)
					if !pillID.IsZero() {
						canvas.HitWithOptions(pillID, pillRect, "复制计算结果 "+res.Formatted, gfx.HitOptions{
							Role:      gfx.RoleButton,
							Cursor:    gfx.PointerCursorHand,
							SkipFocus: true,
						})
					}
					hit := mathPillHit{
						id:       pillID,
						docLine:  docLine,
						rect:     pillRect,
						copyText: res.Formatted,
					}
					a.mathPills = append(a.mathPills, hit)
					if !pillID.IsZero() {
						a.mathPillByID[pillID] = hit
					}
				}
			}
		}
	}

	// 5. 绘制 richtext 块内的原子内联图片（与文字同排编排，支持选中框、四角缩放锚点与尺寸控制条）
	if len(proj.Images) > 0 {
		if a.imgCache == nil {
			a.imgCache = newImageBitmapCache()
		}
		firstImage := sort.Search(len(proj.Images), func(i int) bool {
			img := &proj.Images[i]
			return img.DispLine+img.SpacerRows >= firstVisLine
		})
		for _, img := range proj.Images[firstImage:] {
			if img.DispLine > lastVisLine {
				break
			}
			yRow, okY := lineTopY(img.DispLine)
			if !okY {
				continue
			}
			col := proj.displayCellsUpTo(img.DispLine, img.DispStart, tabWidth)
			imgX := textOriginX + float32(col)*cellWidth
			imgY := yRow + 2
			imgRect := gfx.Rect{X: imgX, Y: imgY, Width: img.DispW, Height: img.DispH}

			if bmp, okBmp := a.imgCache.getForSize(a, img.Path, int(img.DispW), int(img.DispH)); okBmp && bmp.Width > 0 && bmp.Height > 0 {
				srcRect := gfx.Rect{Width: float32(bmp.Width), Height: float32(bmp.Height)}
				// Viva DrawBitmapShaded 的 fade 为 1 - opacity，传 0 表示完全不透明。
				canvas.DrawBitmapShaded(bmp, srcRect, imgRect, 4, 0)
				canvas.RoundedBorder(imgRect, 4, 1, blockHairlineColor(a.darkTheme), gfx.Color{})
			} else {
				canvas.RoundedBorder(imgRect, 4, 1, a.theme.Border, a.theme.Card)
				canvas.LabelCenter("图片缺失: "+img.Path, imgRect, gfx.TextStyle{
					Size:  11,
					Color: a.theme.MutedForeground,
				})
			}

			var imgID, handleID gfx.ID
			if !parts.IsZero() {
				imgID = parts.At(4_000_000 + img.Index*16)
				handleID = parts.At(4_000_000 + img.Index*16 + 1)
			}
			if !imgID.IsZero() {
				canvas.HitWithOptions(imgID, imgRect, "图片 "+img.Path, gfx.HitOptions{
					Role:      gfx.RoleButton,
					Cursor:    gfx.PointerCursorHand,
					SkipFocus: true,
				})
			}

			selected := a.selectedImgEnd > a.selectedImgStart &&
				a.selectedImgStart == img.DocStart && a.selectedImgEnd == img.DocEnd
			var handleRect gfx.Rect
			if selected {
				// 翠绿选中框
				canvas.RoundedBorder(imgRect, 4, 2, a.theme.Accent, gfx.Color{})
				// 四角缩放锚点
				const hs = float32(8)
				corners := []gfx.Point{
					{X: imgRect.X - hs/2, Y: imgRect.Y - hs/2},
					{X: imgRect.X + imgRect.Width - hs/2, Y: imgRect.Y - hs/2},
					{X: imgRect.X - hs/2, Y: imgRect.Y + imgRect.Height - hs/2},
					{X: imgRect.X + imgRect.Width - hs/2, Y: imgRect.Y + imgRect.Height - hs/2},
				}
				for _, pt := range corners {
					r := gfx.Rect{X: pt.X, Y: pt.Y, Width: hs, Height: hs}
					canvas.RoundedBorder(r, 2, 1.5, a.theme.Accent, gfx.RGB(255, 255, 255))
				}
				// 右下角主拖拽缩放热区（扩大命中面方便拖动）
				handleRect = gfx.Rect{
					X:      imgRect.X + imgRect.Width - 10,
					Y:      imgRect.Y + imgRect.Height - 10,
					Width:  18,
					Height: 18,
				}
				if !handleID.IsZero() {
					canvas.HitWithOptions(handleID, handleRect, "拖拽缩放图片", gfx.HitOptions{
						Role:      gfx.RoleButton,
						Cursor:    gfx.PointerCursorResizeNWSE,
						SkipFocus: true,
					})
				}

				// 右上角紧凑悬浮尺寸控制条：[ 240×85 ] [-] [+] [1:1] [复制]
				a.drawSelectedImageToolbar(canvas, parts, img, imgRect, contentX, rightEdge, now)
			}

			hit := renderedImageHit{
				id:         imgID,
				handleID:   handleID,
				docStart:   img.DocStart,
				docEnd:     img.DocEnd,
				docLine:    img.DocLine,
				path:       img.Path,
				widthPx:    img.WidthPx,
				origW:      img.OrigW,
				origH:      img.OrigH,
				selected:   selected,
				rect:       imgRect,
				handleRect: handleRect,
			}
			a.renderedImages = append(a.renderedImages, hit)
			if !imgID.IsZero() {
				a.renderedImageByID[imgID] = hit
			}
			if !handleID.IsZero() && selected {
				a.imageHandleByID[handleID] = hit
			}
		}
	}
}

func (a *App) drawSelectedImageToolbar(
	canvas *gfx.Canvas,
	parts gfx.Scope,
	img inlineImageSpan,
	imgRect gfx.Rect,
	contentX, rightEdge float32,
	now time.Time,
) {
	copied := a.copiedImagePath == img.Path && now.Sub(a.copiedImageAt) < 1200*time.Millisecond
	copyLabel := a.T("image.copy")
	if copied {
		copyLabel = "✓"
	}
	dimText := fmt.Sprintf("%d×%d", int(img.DispW), int(img.DispH))
	items := []struct {
		action imageToolbarAction
		label  string
		tip    string
	}{
		{imgActionNone, dimText, ""},
		{imgActionShrink, "−", a.T("image.shrink_tip")},
		{imgActionGrow, "+", a.T("image.grow_tip")},
		{imgActionReset, "1:1", a.T("image.reset_tip")},
		{imgActionCopy, copyLabel, a.T("image.copy_tip")},
	}

	style := gfx.TextStyle{Size: 10, Weight: gfx.WeightMedium}
	const barH = float32(20)
	const gap = float32(2)
	widths := make([]float32, len(items))
	totalW := float32(6)
	for i, it := range items {
		w := canvas.TextWidthStyle(it.label, style) + 10
		if it.action == imgActionShrink || it.action == imgActionGrow {
			w = 20
		}
		widths[i] = w
		totalW += w
		if i > 0 {
			totalW += gap
		}
	}
	barX := imgRect.X + imgRect.Width - totalW - 4
	if barX < contentX {
		barX = contentX
	}
	if barX+totalW > rightEdge {
		barX = max(contentX, rightEdge-totalW)
	}
	barY := imgRect.Y + 4
	barBg := gfx.RGBA(20, 32, 26, 0.86)
	barBorder := gfx.RGBA(82, 184, 131, 0.72)
	canvas.RoundedBorder(gfx.Rect{X: barX, Y: barY, Width: totalW, Height: barH}, 5, 1, barBorder, barBg)

	x := barX + 3
	for i, it := range items {
		r := gfx.Rect{X: x, Y: barY + 2, Width: widths[i], Height: barH - 4}
		if it.action == imgActionNone {
			style.Color = gfx.RGBA(220, 238, 228, 0.9)
			canvas.LabelCenter(it.label, r, style)
		} else {
			var id gfx.ID
			if !parts.IsZero() {
				id = parts.At(4_000_000 + img.Index*16 + 2 + i)
			}
			st := canvas.StateOf(id)
			if st.Hovered {
				canvas.Rounded(r, 3, gfx.RGBA(70, 168, 118, 0.45))
			}
			style.Color = gfx.RGB(245, 250, 247)
			if it.action == imgActionCopy && copied {
				style.Color = gfx.RGB(122, 232, 168)
			}
			canvas.LabelCenter(it.label, r, style)
			if !id.IsZero() {
				canvas.HitWithOptions(id, r, it.tip, gfx.HitOptions{
					Role:      gfx.RoleButton,
					Cursor:    gfx.PointerCursorHand,
					SkipFocus: true,
				})
				ah := imageActionHit{
					id:       id,
					action:   it.action,
					docStart: img.DocStart,
					docEnd:   img.DocEnd,
					path:     img.Path,
					rect:     r,
				}
				a.imageActions = append(a.imageActions, ah)
				a.imageActionByID[id] = ah
			}
		}
		x += widths[i] + gap
	}
}

func strconvItoa(n int) string {
	if n >= 0 && n < 10 {
		return string(rune('0' + n))
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n >= 10 {
		i--
		q := n / 10
		buf[i] = byte('0' + n - q*10)
		n = q
	}
	i--
	buf[i] = byte('0' + n)
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
