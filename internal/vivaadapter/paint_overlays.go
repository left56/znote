package vivaadapter

import (
	"math"
	"time"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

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

	for i, pb := range proj.Blocks {
		if pb.DispEndLine < firstVisLine || pb.DispStartLine > lastVisLine {
			continue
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
			// 末块使用 DispEnd（含自动折行后最后一行）确保折行内容背景完整铺满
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
// 1. 44px 块内独立行号槽（每块均从 1 起算）与贯穿 1px 竖分隔线；
// 2. 相邻块之间 1px 柔和横分隔线（块 i 第 1 行紧贴分隔线下方，零空行）；
// 3. 图片引用行尾紧跟文本的「复制图片」与「预览」圆角小胶囊；
// 4. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮。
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
	if decorWidth <= 0 || contentH <= 0 {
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
	caretLine := editorcore.PositionAt(proj.Text, snapshot.Caret).Line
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
		cells := lineDisplayCells(val[segStartB:lineEndB], tabWidth)
		return textOriginX + float32(cells)*cellWidth, yRow, true
	}

	gutterDivColor := gutterDividerColor(a.darkTheme)
	if decorWidth > 1 {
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

	for i, pb := range proj.Blocks {
		if pb.DispEndLine < firstVisLine || pb.DispStartLine > lastVisLine {
			continue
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

		// 2. 绘制块内独立行号（从 1 起算）与行内图片操作胶囊
		visStart := max(pb.DispStartLine, firstVisLine)
		visEnd := min(pb.DispEndLine, lastVisLine)
		for dispLine := visStart; dispLine <= visEnd; dispLine++ {
			yRow, ok := lineTopY(dispLine)
			if !ok || yRow+lineHeight <= contentY || yRow >= contentY+contentH {
				continue
			}
			relLine := dispLine - pb.DispStartLine + 1
			docLine := pb.DocStartLine + (dispLine - pb.DispStartLine)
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

			// 3. 图片引用行尾紧跟「复制图片」与「预览」紧凑胶囊按钮
			lineText := proj.LineSlice(dispLine)
			hasImgPills := false
			if len(lineText) > 0 && containsImageToken(lineText) {
				docLineStart := pb.DocStart
				if docLine >= 0 && docLine < len(a.index.LineStarts) {
					docLineStart = a.index.LineStarts[docLine]
				}
				refs := extractImageRefsInLine(lineText, docLine, docLineStart)
				if len(refs) > 0 {
					lineEndX, anchorY, okA := lineEndAnchor(dispLine)
					if okA {
						a.drawImageRowPills(canvas, parts, docLine, refs[0], lineEndX, anchorY, contentX, rightEdge, lineHeight, cellHeight, size, now)
						hasImgPills = true
					}
				}
			}

			// 3b. 行内颜色预览色块（Heynote 特色：支持 #hex / rgb() / rgba() / hsl() / hsla()）
			if !hasImgPills && len(lineText) > 0 && supportsColorPreview(pb.Language) {
				if colors := extractLineColors(lineText); len(colors) > 0 {
					if lineEndX, anchorY, okA := lineEndAnchor(dispLine); okA {
						a.drawLineColorSwatches(canvas, parts, docLine, colors, lineEndX, anchorY, contentX, rightEdge, lineHeight, now)
					}
				}
			}
		}

		// 4. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮
		if pb.Language == blockengine.LangMath && pb.Index >= 0 && pb.Index < len(a.index.Blocks) {
			b := a.index.Blocks[pb.Index]
			if b.ContentStart < b.ContentEnd {
				results := a.evalMathBlock(b)
				for _, res := range results {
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
}

func containsImageToken(line string) bool {
	for i := 0; i+1 < len(line); i++ {
		if line[i] == '!' && line[i+1] == '[' {
			return true
		}
	}
	return false
}

func (a *App) drawImageRowPills(
	canvas *gfx.Canvas,
	parts gfx.Scope,
	docLine int,
	ref ImageRef,
	lineEndX, yRow, contentX, rightEdge, lineHeight, cellHeight, fontSize float32,
	now time.Time,
) {
	copied := a.copiedImagePath == ref.Path && now.Sub(a.copiedImageAt) < 1200*time.Millisecond
	copyLabel := "复制图片"
	if copied {
		copyLabel = "✓ 已复制"
	}
	previewLabel := "预览"
	pillStyle := gfx.TextStyle{
		Size:   max(10, fontSize*0.84),
		Weight: gfx.WeightMedium,
	}
	pillH := max(17, cellHeight)
	copyW := max(canvas.TextWidthStyle(copyLabel, pillStyle)+14, 54)
	prevW := max(canvas.TextWidthStyle(previewLabel, pillStyle)+12, 36)
	gap := float32(6)
	totalW := copyW + gap + prevW

	startX := lineEndX + 10
	if startX+totalW > rightEdge {
		startX = max(contentX, rightEdge-totalW)
	}
	pillY := yRow + (lineHeight-pillH)/2

	var copyID, prevID gfx.ID
	if !parts.IsZero() {
		copyID = parts.At(2_000_000 + docLine*2)
		prevID = parts.At(2_000_000 + docLine*2 + 1)
	}

	// 1. 「复制图片」主胶囊
	copyRect := gfx.Rect{X: startX, Y: pillY, Width: copyW, Height: pillH}
	cst := canvas.StateOf(copyID)
	cbg, _, cfg := imagePillColors(a.darkTheme, cst.Hovered, cst.Pressed, copied, false)
	pillStyle.Color = cfg
	canvas.Rounded(copyRect, 4, cbg)
	canvas.LabelCenter(copyLabel, copyRect, pillStyle)
	if !copyID.IsZero() {
		canvas.HitWithOptions(copyID, copyRect, "复制图片到剪贴板 "+ref.Path, gfx.HitOptions{
			Role:      gfx.RoleButton,
			Cursor:    gfx.PointerCursorHand,
			SkipFocus: true,
		})
	}
	chit := imagePillHit{id: copyID, kind: ImagePillCopy, docLine: docLine, path: ref.Path, rect: copyRect}
	a.imagePills = append(a.imagePills, chit)
	if !copyID.IsZero() {
		a.imagePillByID[copyID] = chit
	}

	// 2. 「预览」次要胶囊
	prevRect := gfx.Rect{X: startX + copyW + gap, Y: pillY, Width: prevW, Height: pillH}
	pst := canvas.StateOf(prevID)
	pbg, pborder, pfg := imagePillColors(a.darkTheme, pst.Hovered, pst.Pressed, false, true)
	pillStyle.Color = pfg
	canvas.RoundedBorder(prevRect, 4, 1, pborder, pbg)
	canvas.LabelCenter(previewLabel, prevRect, pillStyle)
	if !prevID.IsZero() {
		canvas.HitWithOptions(prevID, prevRect, "预览图片 "+ref.Path, gfx.HitOptions{
			Role:      gfx.RoleButton,
			Cursor:    gfx.PointerCursorHand,
			SkipFocus: true,
		})
	}
	phit := imagePillHit{id: prevID, kind: ImagePillPreview, docLine: docLine, path: ref.Path, rect: prevRect}
	a.imagePills = append(a.imagePills, phit)
	if !prevID.IsZero() {
		a.imagePillByID[prevID] = phit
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
