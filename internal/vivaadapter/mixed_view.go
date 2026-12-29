package vivaadapter

import (
	"math"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"
)

const mixedViewMaxBytes = 256 * 1024

type mixedSegmentKind uint8

const (
	segMarkdownRendered mixedSegmentKind = iota
	segCodeSlice
)

type mixedSegment struct {
	kind       mixedSegmentKind
	startBlock int
	endBlock   int
}

type mixedSliceKind uint8

const (
	sliceBlocks mixedSliceKind = iota
	sliceMarkdownLive
)

// mdToggleHit 记录源码态 Markdown 块右上角眼睛切换按钮的热区信息。
type mdToggleHit struct {
	id      gfx.ID
	blockID string
	rect    gfx.Rect
}

// mixedCodeSlice 将单一主文档 a.doc 的某一段字节范围渲染为可编辑的嵌入式 CodeEditor 切片。
type mixedCodeSlice struct {
	app            *App
	poolIdx        int
	kind           mixedSliceKind
	startBlock     int
	endBlock       int
	liveStartLine  int
	liveEndLine    int
	startB         int
	endB           int
	startLine      int
	endLine        int
	code           components.CodeEditor
	canvas         codeeditor.Canvas
	decorations    components.CodeEditorDecorations
	measuredHeight float32
	focused        bool
	selSpanBuf     []text.Span
	selBuf         []text.Range
	extraCarets    []components.CodeEditorCaret
}

// hasRenderedMarkdownBlocks 判断当前文档中是否存在至少一个处于渲染态的 Markdown 块。
func (a *App) hasRenderedMarkdownBlocks() bool {
	if a.index == nil {
		return false
	}
	for _, b := range a.index.Blocks {
		if b.Language == blockengine.LangMarkdown && (a.mdSourceMode == nil || !a.mdSourceMode[b.ID]) {
			return true
		}
	}
	return false
}

// shouldUseMixedView 决定是否启用统一混合文档视图（Markdown 渲染块与其他代码块同屏连续滚动）。
// 在 IME 组合态期间锁定上一帧视图模式，避免组合文字改变首行语言识别时卸载画布中断输入法。
func (a *App) shouldUseMixedView() bool {
	if a.showFind || a.index == nil || len(a.index.Blocks) == 0 {
		return false
	}
	if _, composing := a.doc.Composition(); composing {
		return a.lastMixedView
	}
	if len(a.doc.String()) > mixedViewMaxBytes {
		return false
	}
	return a.hasRenderedMarkdownBlocks()
}

// InMixedView 报告当前是否处于统一混合渲染视图。
func (a *App) InMixedView() bool {
	return a.shouldUseMixedView()
}

// MixedSegmentCount 返回当前文档在混合视图下的连续分段数量（供测试校验）。
func (a *App) MixedSegmentCount() int {
	if !a.shouldUseMixedView() {
		return 0
	}
	return len(a.buildMixedSegments())
}

// buildMixedSegments 将连续块合并为渲染态 Markdown 块段与连续代码/源码切片段。
func (a *App) buildMixedSegments() []mixedSegment {
	if a.index == nil || len(a.index.Blocks) == 0 {
		return nil
	}
	var segs []mixedSegment
	codeStart := -1
	flushCode := func(end int) {
		if codeStart >= 0 {
			segs = append(segs, mixedSegment{
				kind:       segCodeSlice,
				startBlock: codeStart,
				endBlock:   end,
			})
			codeStart = -1
		}
	}
	for i, b := range a.index.Blocks {
		renderedMD := b.Language == blockengine.LangMarkdown && (a.mdSourceMode == nil || !a.mdSourceMode[b.ID])
		if renderedMD {
			flushCode(i - 1)
			segs = append(segs, mixedSegment{
				kind:       segMarkdownRendered,
				startBlock: i,
				endBlock:   i,
			})
		} else if codeStart < 0 {
			codeStart = i
		}
	}
	flushCode(len(a.index.Blocks) - 1)
	return segs
}

func (a *App) resetMixedSliceHeights() {
	for _, s := range a.mixedSlices {
		if s != nil {
			s.measuredHeight = 0
		}
	}
}

func (a *App) ensureMixedSlice(poolIdx int) *mixedCodeSlice {
	for len(a.mixedSlices) <= poolIdx {
		idx := len(a.mixedSlices)
		s := &mixedCodeSlice{
			app:     a,
			poolIdx: idx,
		}
		s.canvas.Role = gfx.RoleGroup
		s.canvas.Draw = s.draw
		s.canvas.Key = s.onKey
		s.canvas.Pointer = s.routePointer
		s.canvas.Scroll = s.routeScroll
		s.canvas.Text = s.onText
		a.mixedSlices = append(a.mixedSlices, s)
	}
	return a.mixedSlices[poolIdx]
}

// syncSliceBounds 从最新文档块索引刷新切片对应的字节与行范围，返回切片正文字符串。
func (a *App) syncSliceBounds(s *mixedCodeSlice) (string, bool) {
	if s == nil || a.index == nil || len(a.index.Blocks) == 0 {
		return "", false
	}
	full := a.doc.String()
	switch s.kind {
	case sliceBlocks:
		if s.startBlock < 0 || s.endBlock >= len(a.index.Blocks) || s.startBlock > s.endBlock {
			return "", false
		}
		first := a.index.Blocks[s.startBlock]
		last := a.index.Blocks[s.endBlock]
		s.startB = max(0, min(first.ContentStart, len(full)))
		s.endB = max(s.startB, min(last.ContentEnd, len(full)))
		s.startLine = first.ContentStartLine
		s.endLine = last.EndLine
		return full[s.startB:s.endB], true

	case sliceMarkdownLive:
		if s.startBlock < 0 || s.startBlock >= len(a.index.Blocks) {
			return "", false
		}
		b := a.index.Blocks[s.startBlock]
		if s.liveStartLine < b.ContentStartLine {
			s.liveStartLine = b.ContentStartLine
		}
		if s.liveEndLine > b.EndLine {
			s.liveEndLine = b.EndLine
		}
		if s.liveEndLine < s.liveStartLine {
			s.liveEndLine = s.liveStartLine
		}
		if s.liveStartLine >= len(a.index.LineStarts) {
			return "", false
		}
		startB := max(b.ContentStart, a.index.LineStarts[s.liveStartLine])
		endB := b.ContentEnd
		if s.liveEndLine+1 < len(a.index.LineStarts) {
			endB = min(b.ContentEnd, max(startB, a.index.LineStarts[s.liveEndLine+1]-1))
		}
		startB = max(0, min(startB, len(full)))
		endB = max(startB, min(endB, len(full)))
		s.startB = startB
		s.endB = endB
		s.startLine = s.liveStartLine
		s.endLine = s.liveEndLine
		return full[s.startB:s.endB], true
	}
	return "", false
}

// activeCodeSlice 返回混合视图中当前包含主光标的活跃切片（优先匹配原地实时编辑切片）。
func (a *App) activeCodeSlice() *mixedCodeSlice {
	if !a.shouldUseMixedView() || a.activeMixedCount == 0 {
		return nil
	}
	caretB := a.doc.ByteOffset(a.doc.Caret())
	for i := 0; i < a.activeMixedCount && i < len(a.mixedSlices); i++ {
		s := a.mixedSlices[i]
		if s == nil || s.kind != sliceMarkdownLive {
			continue
		}
		if _, ok := a.syncSliceBounds(s); ok && caretB >= s.startB && caretB <= s.endB {
			return s
		}
	}
	for i := 0; i < a.activeMixedCount && i < len(a.mixedSlices); i++ {
		s := a.mixedSlices[i]
		if s == nil || s.kind != sliceBlocks {
			continue
		}
		if _, ok := a.syncSliceBounds(s); ok && caretB >= s.startB && caretB <= s.endB {
			return s
		}
	}
	return nil
}

func (s *mixedCodeSlice) estimatedHeight(val string) float32 {
	lineCount := strings.Count(val, "\n") + 1
	lh := float32(21)
	if s.app != nil && s.app.theme.Metrics.FontSizeM > 0 {
		lh = max(21, float32(int(s.app.theme.Metrics.FontSizeM*1.5+0.5)))
	}
	return max(lh+16, float32(lineCount)*lh+16)
}

func (s *mixedCodeSlice) highlightLine(_ string, lineIndex int, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	if s.app == nil {
		return dst[:0]
	}
	return s.app.highlightLine("", s.startLine+lineIndex, line, dst)
}

func (s *mixedCodeSlice) draw(d *ui.DrawContext) {
	a := s.app
	if a == nil || d.Canvas == nil {
		return
	}
	sliceVal, ok := a.syncSliceBounds(s)
	if !ok {
		return
	}
	s.decorations.GutterBackground = gfx.Color{}
	s.decorations.GutterBars = nil
	if s.kind == sliceBlocks {
		s.decorations.GutterWidth = 44
	} else {
		s.decorations.GutterWidth = 0
	}

	fullCaretB := a.doc.ByteOffset(a.doc.Caret())
	sel := a.doc.Selection()
	fullSelStartB := a.doc.ByteOffset(sel.Start)
	fullSelEndB := a.doc.ByteOffset(sel.End)

	ownsCaret := fullCaretB >= s.startB && fullCaretB <= s.endB
	if s.kind == sliceBlocks {
		ownsCaret = ownsCaret && a.activeBlock >= s.startBlock && a.activeBlock <= s.endBlock
	} else {
		ownsCaret = ownsCaret && a.activeBlock == s.startBlock && a.mdLiveEditBlockID == a.index.Blocks[s.startBlock].ID
	}

	parts := s.canvas.Parts()
	snapshot := components.CodeEditorSnapshot{
		ID:            d.Node.ID,
		Label:         d.Label,
		Value:         sliceVal,
		LineNumbers:   false,
		CurrentLine:   ownsCaret,
		MatchBrackets: true,
		FoldGutter:    false,
		ShowCaret:     ownsCaret,
		Wrap:          a.wrap,
		TabWidth:      4,
		HighlightLine: s.highlightLine,
		Decorations:   &s.decorations,
	}
	if s.kind == sliceBlocks && !a.wrap {
		snapshot.HorizontalScrollbarID = parts.At(1)
	}
	if ownsCaret {
		snapshot.Caret = max(0, min(fullCaretB-s.startB, len(sliceVal)))
		snapshot.SelectionStart = max(0, min(fullSelStartB-s.startB, len(sliceVal)))
		snapshot.SelectionEnd = max(0, min(fullSelEndB-s.startB, len(sliceVal)))
		if comp, composing := a.doc.Composition(); composing {
			cs := a.doc.ByteOffset(comp.Start)
			ce := a.doc.ByteOffset(comp.End)
			if cs >= s.startB && ce <= s.endB {
				snapshot.CompositionStart = cs - s.startB
				snapshot.CompositionEnd = ce - s.startB
			}
		}
		if a.doc.SelectionCount() > 1 {
			s.selSpanBuf = a.doc.SelectionSpansInto(s.selSpanBuf[:0])
			s.selBuf = a.doc.SelectionsInto(s.selBuf[:0])
			primary := a.doc.Selection()
			var clippedSpans []text.Span
			for _, sp := range s.selSpanBuf {
				if sp.End < s.startB || sp.Start > s.endB {
					continue
				}
				clippedSpans = append(clippedSpans, text.Span{
					Start: max(0, sp.Start-s.startB),
					End:   min(len(sliceVal), sp.End-s.startB),
				})
			}
			s.extraCarets = s.extraCarets[:0]
			for _, sr := range s.selBuf {
				if sr == primary {
					continue
				}
				eb := a.doc.ByteOffset(sr.End)
				if eb >= s.startB && eb <= s.endB {
					s.extraCarets = append(s.extraCarets, components.CodeEditorCaret{
						Offset: eb - s.startB,
					})
				}
			}
			snapshot.SelectionRanges = clippedSpans
			snapshot.ExtraCarets = s.extraCarets
		}
	}

	s.focused = d.Canvas.Focused() == d.Node.ID
	if s.focused {
		a.editorFocused = true
	}
	if d.Rect.Width > 0 && d.Rect.Height > 0 && s.kind == sliceBlocks {
		// 记录有效编辑器宽度，供浮动查找定位兜底参考
		if a.editorPaneRect.Width <= 0 {
			a.editorPaneRect = d.Rect
		}
	}

	// 先绘制纯实色块背景（消除暗色“贴膜”）
	if s.kind == sliceBlocks {
		a.paintRangeBlockBackgrounds(d, snapshot, &s.code, s.startBlock, s.endBlock, s.startB, s.endB, s.startLine)
	} else {
		blockBg := blockSurfaceColor(a.darkTheme, s.startBlock)
		d.Canvas.Fill(d.Rect, blockBg)
		hl := gfx.RGBA(56, 178, 115, 0.08)
		if a.darkTheme {
			hl = gfx.RGBA(56, 178, 115, 0.12)
		}
		d.Canvas.Rounded(d.Rect, 4, hl)
	}

	editorTheme := *d.Theme
	editorTheme.Background.Alpha = 0
	editorTheme.Input = gfx.Color{}
	editorTheme.Ring = gfx.Color{}
	s.code.SetScrollY(0)
	s.code.Paint(d.Canvas, editorTheme, d.Rect, snapshot)
	s.code.SetScrollY(0)

	if s.kind == sliceBlocks {
		a.paintRangeBlockOverlays(d, snapshot, &s.code, parts, s.startBlock, s.endBlock, s.startB, s.endB, s.startLine, s.decorations.GutterWidth)
	}

	// 计算精确折行高度写回缓存，下一帧立即无缝贴合（无多余空白与截断）。
	size := snapshot.FontSize
	if size <= 0 {
		size = d.Theme.Metrics.FontSizeM
	}
	_, cellHeight := d.Canvas.MonoCellSize(size, snapshot.MonoFace)
	lineHeight := max(cellHeight, float32(int(size*1.5+0.5)))
	barH := float32(0)
	if !snapshot.HorizontalScrollbarID.IsZero() && !a.wrap && s.code.MaxScrollX() > 0 {
		barH = 12
	}
	contentH := max(0, d.Rect.Height-16-barH)
	exactRowsH := lineHeight
	if maxSY := s.code.MaxScrollY(); maxSY > 0 {
		exactRowsH = contentH + maxSY
	} else if len(sliceVal) > 0 {
		lastOff := len(sliceVal)
		_, lastSize := utf8.DecodeLastRuneInString(sliceVal)
		lastRune := max(0, lastOff-lastSize)
		if sliceVal[len(sliceVal)-1] == '\n' {
			// 末尾换行后还有一个空编辑行
			if yLast, ok := s.code.YAtOffset(len(sliceVal)); ok {
				exactRowsH = max(exactRowsH, float32(math.Floor(float64(yLast/lineHeight+1e-4))+1)*lineHeight)
			}
		} else if yLast, ok := s.code.YAtOffset(lastRune); ok {
			exactRowsH = max(exactRowsH, float32(math.Floor(float64(yLast/lineHeight+1e-4))+1)*lineHeight)
		}
	}
	exactH := exactRowsH + 16 + barH
	if math.Abs(float64(exactH-s.measuredHeight)) > 0.5 {
		s.measuredHeight = exactH
	}

	if a.focusEditorPending && ownsCaret && !d.Node.ID.IsZero() {
		a.focusEditorPending = false
		d.Canvas.RequestFocusOnce(d.Node.ID)
	}
}

func (s *mixedCodeSlice) onKey(event gfx.KeyEvent) gfx.EventResult {
	if s.app == nil {
		return gfx.EventResult{}
	}
	return s.app.onEditorKey(event)
}

func (s *mixedCodeSlice) routePointer(event gfx.PointerEvent) gfx.EventResult {
	if s.app == nil {
		return gfx.EventResult{}
	}
	// 先让切片自身处理指针（含点击/拖选与水平滚动条）；
	// 需拦截眼睛按钮与 Math 胶囊点击，避免误动光标。
	if event.Kind == gfx.PointerDown && event.Button == gfx.PointerButtonPrimary {
		if res := s.app.handleOverlayButtonHit(event); res.Handled {
			return res
		}
	}
	if result := s.code.Pointer(event); result.Handled {
		return result
	}
	return s.app.onEditorPointerWithSlice(s, event)
}

func (s *mixedCodeSlice) routeScroll(event gfx.ScrollEvent) gfx.EventResult {
	if s.app == nil {
		return gfx.EventResult{}
	}
	// 仅在关闭自动折行且存在水平滚动空间时消费水平滚轮；
	// 垂直滚轮一律透传给外层统一 ui.Scroll()，实现跨 Markdown 与代码块的顺滑滚动。
	if !s.app.wrap && event.DeltaX != 0 && s.code.MaxScrollX() > 0 {
		return s.code.Scroll(event)
	}
	return gfx.EventResult{}
}

func (s *mixedCodeSlice) onText(_ window.TextInputContext) *window.TextInput {
	a := s.app
	if a == nil {
		return nil
	}
	st, ok := sliceTextState(a, s)
	if !ok {
		return nil
	}
	input := &window.TextInput{
		State:              st,
		OnEvent:            func(event window.TextEvent) (window.TextState, error) { return handleSliceTextEvent(a, s, event) },
		HideNativeOverlays: true,
		Paste:              a.handleEditorPaste,
	}
	if a.doc.SelectionCount() > 1 {
		input.CopyOverride = true
		input.CopyText = a.copyMultiSelectionText
		input.CanCut = func() bool {
			for _, sel := range a.doc.Selections() {
				if sel.Start != sel.End {
					return true
				}
			}
			return false
		}
		return input
	}
	sel := a.doc.Selection()
	if sel.Start != sel.End && a.index != nil {
		sb := a.doc.ByteOffset(sel.Start)
		eb := a.doc.ByteOffset(sel.End)
		if _, cross := blockengine.ExtractCopyText(a.index, sb, eb); cross {
			input.CopyOverride = true
			input.CopyText = a.copySingleOrCrossBlockText
			input.CanCut = func() bool {
				cur := a.doc.Selection()
				return cur.Start != cur.End
			}
		}
	}
	return input
}

func utf16Units(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

func sliceTextState(a *App, s *mixedCodeSlice) (window.TextState, bool) {
	sliceVal, ok := a.syncSliceBounds(s)
	if !ok {
		return window.TextState{}, false
	}
	full := vivaapp.TextStateOf(a.doc)
	startR := a.doc.RuneIndex(s.startB)
	sliceLenR := len([]rune(sliceVal))
	clampR := func(r int) int {
		if r < 0 {
			return 0
		}
		if r > sliceLenR {
			return sliceLenR
		}
		return r
	}
	out := window.TextState{
		Value:                sliceVal,
		SelectionReversed:    full.SelectionReversed,
		Selection:            window.TextRange{Start: clampR(full.Selection.Start - startR), End: clampR(full.Selection.End - startR)},
		Composing:            full.Composing,
		TentativeComposition: full.TentativeComposition,
		CompositionIdentity:  full.CompositionIdentity,
	}
	if full.Composing {
		cs := clampR(full.Composition.Start - startR)
		ce := clampR(full.Composition.End - startR)
		if full.Composition.Start >= startR && full.Composition.End <= startR+sliceLenR {
			out.Composition = window.TextRange{Start: cs, End: ce}
		} else {
			out.Composing = false
		}
	}
	return out, true
}

func handleSliceTextEvent(a *App, s *mixedCodeSlice, event window.TextEvent) (window.TextState, error) {
	if _, ok := a.syncSliceBounds(s); !ok {
		return vivaapp.TextStateOf(a.doc), nil
	}
	fullStr := a.doc.String()
	startR := a.doc.RuneIndex(s.startB)
	startUTF16 := utf16Units(fullStr[:s.startB])

	translated := event
	switch translated.Kind {
	case window.TextSetSelection:
		translated.Selection.Start += startR
		translated.Selection.End += startR
	case window.TextInsert, window.TextSetMarked, window.TextUnmark, window.TextCancelComposition, window.TextPaste:
		if translated.HasReplacement {
			translated.Replacement.Start += startR
			translated.Replacement.End += startR
		}
		if translated.HasReplacementUTF16 {
			translated.ReplacementUTF16.Start += startUTF16
		}
	}

	// 若原地编辑态的 Markdown 切片发生增删换行，动态扩缩该切片行范围以包裹新输入内容。
	prevLineCount := strings.Count(fullStr, "\n") + 1
	_, err := a.handleEditorTextEvent(translated)
	nextLineCount := strings.Count(a.doc.String(), "\n") + 1
	if s.kind == sliceMarkdownLive && nextLineCount != prevLineCount {
		s.liveEndLine = max(s.liveStartLine, s.liveEndLine+(nextLineCount-prevLineCount))
	}

	nextState, ok := sliceTextState(a, s)
	if !ok {
		st := vivaapp.TextStateOf(a.doc)
		st.Redraw = true
		return st, err
	}
	nextState.Redraw = true
	return nextState, err
}

// renderMixedDocumentView 在单个统一滚动容器中连续渲染 Markdown 渲染块与可编辑代码块切片。
func (a *App) renderMixedDocumentView() {
	segs := a.buildMixedSegments()
	hairline := blockHairlineColor(a.darkTheme)
	gutterDiv := gutterDividerColor(a.darkTheme)
	baseBg := blockSurfaceColor(a.darkTheme, 0)
	if len(segs) > 0 && a.index != nil && len(a.index.Blocks) > 0 {
		baseBg = blockSurfaceColor(a.darkTheme, segs[len(segs)-1].endBlock)
	}

	slicePoolIdx := 0
	ui.Scroll().Fill().Background(baseBg).Children(func() {
		ui.Column().FillWidth().Background(baseBg).Children(func() {
			for si, seg := range segs {
				if si > 0 {
					ui.Row().FillWidth().Height(1).Background(hairline)
				}
				ui.KeyInt(si)
				switch seg.kind {
				case segMarkdownRendered:
					b := a.index.Blocks[seg.startBlock]
					a.renderInlineMarkdownBlock(b, seg.startBlock, &slicePoolIdx)

				case segCodeSlice:
					s := a.ensureMixedSlice(slicePoolIdx)
					slicePoolIdx++
					s.kind = sliceBlocks
					s.startBlock = seg.startBlock
					s.endBlock = seg.endBlock
					sliceVal, ok := a.syncSliceBounds(s)
					if !ok {
						continue
					}
					h := s.measuredHeight
					if h <= 0 {
						h = s.estimatedHeight(sliceVal)
					}
					label := "CodeSlice"
					if seg.startBlock == 0 {
						label = "MainEditor"
					}
					codeeditor.CanvasView(label, &s.canvas).FillWidth().Height(h)
				}
			}
			a.activeMixedCount = slicePoolIdx

			// 底部留白区延续 44px 槽与 1px 竖分隔线，避免短文档下方边框中断。
			ui.Row().FillWidth().Height(48).Background(baseBg).Children(func() {
				ui.Row().Width(43).Height(48)
				ui.Row().Width(1).Height(48).Background(gutterDiv)
				ui.Spacer()
			})
		})
	})
}

// paintRangeBlockBackgrounds 绘制指定块区间的交替纯实色背景（单画布与混合切片共用）。
func (a *App) paintRangeBlockBackgrounds(
	d *ui.DrawContext,
	snapshot components.CodeEditorSnapshot,
	code *components.CodeEditor,
	startBlock, endBlock, startB, endB, startLine int,
) {
	if d.Canvas == nil || a.index == nil || len(a.index.Blocks) == 0 {
		return
	}
	canvas := d.Canvas
	bounds := d.Rect
	baseBg := blockSurfaceColor(a.darkTheme, max(0, startBlock))
	canvas.Fill(bounds, baseBg)

	if code.LineCount() == 0 {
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
	scrollY := code.ScrollY()
	barWidth := float32(0)
	if !snapshot.ScrollbarID.IsZero() {
		barWidth = 12
	}
	fillW := max(0, bounds.Width-barWidth)
	firstVisLocal, lastVisLocal := code.VisibleLines()

	canvas.Clip(gfx.Rect{X: bounds.X, Y: bounds.Y, Width: fillW, Height: bounds.Height})
	defer canvas.Unclip()

	for i := startBlock; i <= endBlock && i < len(a.index.Blocks); i++ {
		b := a.index.Blocks[i]
		bStart := b.StartLine
		if i == startBlock && bStart < startLine {
			bStart = startLine
		}
		bStartLocal := bStart - startLine
		bEndLocal := b.EndLine - startLine
		if bEndLocal < firstVisLocal || bStartLocal > lastVisLocal {
			continue
		}
		visStart := max(bStart, startLine+firstVisLocal)
		visEnd := min(b.EndLine, startLine+lastVisLocal)
		if visStart < 0 || visStart >= len(a.index.LineStarts) {
			continue
		}
		localStartB := max(0, a.index.LineStarts[visStart]-startB)
		y0Doc, ok0 := code.YAtOffset(localStartB)
		if !ok0 {
			continue
		}
		y0 := contentY + y0Doc - scrollY
		y1 := y0 + lineHeight
		if visEnd >= 0 && visEnd < len(a.index.LineStarts) {
			localEndB := max(0, min(endB-startB, a.index.LineStarts[visEnd]-startB))
			if yLastDoc, ok1 := code.YAtOffset(localEndB); ok1 {
				y1 = contentY + yLastDoc - scrollY + lineHeight
			}
		}
		top := max(bounds.Y, y0)
		bottom := min(bounds.Y+bounds.Height, y1)
		if i == startBlock && top > bounds.Y {
			top = bounds.Y
		}
		if i == endBlock && bottom < contentY+contentH+8 {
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

// paintRangeBlockOverlays 在编辑器画布或混合切片之上绘制：
// 1. 干净的 44px 块内独立行号槽（每块从 1 开始计行号）与 1px 竖分隔线；
// 2. 隐藏 ∞∞∞<lang> 分隔符原文本，填充块实色并绘制 1px 柔和横分隔线；
// 3. 源码态 Markdown 块右上角眼睛图标按钮（点击切换回渲染视图）；
// 4. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮。
func (a *App) paintRangeBlockOverlays(
	d *ui.DrawContext,
	snapshot components.CodeEditorSnapshot,
	code *components.CodeEditor,
	parts gfx.Scope,
	startBlock, endBlock, startB, endB, startLine int,
	decorWidth float32,
) {
	if a.index == nil || len(a.index.Blocks) == 0 || d.Canvas == nil {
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
	scrollY := code.ScrollY()
	barWidth := float32(0)
	if !snapshot.ScrollbarID.IsZero() {
		barWidth = 12
	}
	foldLane := float32(0)
	numberLane := float32(0)
	if snapshot.LineNumbers {
		lines := max(code.LineCount(), len(a.index.LineStarts))
		numberLane = float32(max(countDecimalDigits(lines), 2)+2) * cellWidth
	}
	inset := theme.Metrics.TextInsetX()
	contentX := bounds.X + inset + decorWidth + foldLane + numberLane
	textOriginX := contentX - code.ScrollX()
	tabWidth := snapshot.TabWidth
	if tabWidth <= 0 {
		tabWidth = 4
	}
	if decorWidth <= 0 || contentH <= 0 {
		return
	}

	firstVisLocal, lastVisLocal := code.VisibleLines()
	firstVisDoc := startLine + firstVisLocal
	lastVisDoc := startLine + lastVisLocal
	caretByteDoc := startB + snapshot.Caret
	if !snapshot.ShowCaret {
		caretByteDoc = -1
	}
	caretLine := -1
	if caretByteDoc >= 0 {
		caretLine = editorcore.PositionAt(a.index.Text, caretByteDoc).Line
	}

	lineTopY := func(docLine int) (float32, bool) {
		if docLine < startLine || docLine >= len(a.index.LineStarts) {
			return 0, false
		}
		localB := max(0, min(endB-startB, a.index.LineStarts[docLine]-startB))
		yDoc, ok := code.YAtOffset(localB)
		if !ok {
			return 0, false
		}
		return contentY + yDoc - scrollY, true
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

	for i := startBlock; i <= endBlock && i < len(a.index.Blocks); i++ {
		b := a.index.Blocks[i]
		bStartDoc := b.StartLine
		if i == startBlock && bStartDoc < startLine {
			bStartDoc = startLine
		}
		if b.EndLine < firstVisDoc || bStartDoc > lastVisDoc {
			continue
		}
		blockBg := blockSurfaceColor(a.darkTheme, i)

		// 1. 隐藏 ∞∞∞<lang> 分隔符行原文本，填充块实色并绘制 1px 横分隔线
		if b.HasDelimiter && b.StartLine >= startLine && b.StartLine >= firstVisDoc && b.StartLine <= lastVisDoc {
			if yDelim, ok := lineTopY(b.StartLine); ok {
				if yDelim+lineHeight > contentY && yDelim < contentY+contentH {
					canvas.Fill(gfx.Rect{
						X:      bounds.X,
						Y:      yDelim,
						Width:  max(0, bounds.Width-barWidth),
						Height: lineHeight,
					}, blockBg)
					if decorWidth > 1 {
						canvas.Fill(gfx.Rect{
							X:      bounds.X + decorWidth - 1,
							Y:      yDelim,
							Width:  1,
							Height: lineHeight,
						}, gutterDivColor)
					}
					if i > startBlock {
						canvas.Fill(gfx.Rect{
							X:      bounds.X,
							Y:      yDelim,
							Width:  max(0, bounds.Width-barWidth),
							Height: 1,
						}, hairline)
					}
				}
			}
		}

		// 2. 绘制块内独立行号（从 1 起算）
		visContentStart := max(max(b.ContentStartLine, startLine), firstVisDoc)
		visContentEnd := min(b.EndLine, lastVisDoc)
		for docLine := visContentStart; docLine <= visContentEnd; docLine++ {
			yRow, ok := lineTopY(docLine)
			if !ok || yRow+lineHeight <= contentY || yRow >= contentY+contentH {
				continue
			}
			relLine := docLine - b.ContentStartLine + 1
			numStyle := gfx.TextStyle{
				Size:     numFontSize,
				Weight:   gfx.WeightRegular,
				Color:    gutterNumberColor(a.darkTheme, docLine == caretLine),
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

		// 3. 源码态 Markdown 块右上角眼睛图标按钮（一键切换渲染视图）
		if b.Language == blockengine.LangMarkdown {
			eyeAnchorLine := max(b.ContentStartLine, startLine)
			if yTop, ok := lineTopY(eyeAnchorLine); ok {
				if yTop+24 > contentY && yTop < contentY+contentH {
					eyeRect := gfx.Rect{
						X:      bounds.X + bounds.Width - barWidth - 32,
						Y:      yTop + max(0, (lineHeight-24)/2),
						Width:  24,
						Height: 24,
					}
					var eyeID gfx.ID
					if !parts.IsZero() {
						eyeID = parts.At(2_000_000 + i)
					}
					st := canvas.StateOf(eyeID)
					iconCol := theme.MutedForeground
					if st.Hovered || st.Pressed {
						bg := gfx.RGBA(56, 178, 115, 0.14)
						if st.Pressed {
							bg = gfx.RGBA(56, 178, 115, 0.24)
						}
						canvas.Rounded(eyeRect, 4, bg)
						iconCol = gfx.RGB(56, 178, 115)
					}
					iconBounds := gfx.Rect{X: eyeRect.X + 5, Y: eyeRect.Y + 5, Width: 14, Height: 14}
					canvas.DrawIcon(iconEye, iconBounds, iconCol)
					if !eyeID.IsZero() {
						canvas.HitWithOptions(eyeID, eyeRect, "切换为 Markdown 渲染视图", gfx.HitOptions{
							Role:      gfx.RoleButton,
							Cursor:    gfx.PointerCursorHand,
							SkipFocus: true,
						})
					}
					hit := mdToggleHit{id: eyeID, blockID: b.ID, rect: eyeRect}
					a.mdToggleBtns = append(a.mdToggleBtns, hit)
					if !eyeID.IsZero() {
						a.mdToggleByID[eyeID] = hit
					}
				}
			}
		}

		// 4. Math Block 行内跟随文本的可点击翠绿结果胶囊按钮
		if b.Language == blockengine.LangMath && b.ContentStart < b.ContentEnd {
			results := a.evalMathBlock(b)
			val := a.index.Text
			rightEdge := bounds.X + bounds.Width - barWidth - 12
			now := time.Now()
			for _, res := range results {
				if !res.HasValue {
					continue
				}
				docLine := b.ContentStartLine + res.LineIndex
				if docLine < firstVisDoc || docLine > lastVisDoc || docLine < startLine || docLine >= len(a.index.LineStarts) {
					continue
				}
				lineStartB := a.index.LineStarts[docLine]
				lineEndB := len(val)
				if docLine+1 < len(a.index.LineStarts) {
					lineEndB = max(lineStartB, a.index.LineStarts[docLine+1]-1)
				}
				if lineEndB > lineStartB && val[lineEndB-1] == '\r' {
					lineEndB--
				}
				localLineStartB := max(0, min(endB-startB, lineStartB-startB))
				localLineEndB := max(localLineStartB, min(endB-startB, lineEndB-startB))
				yStartDoc, okS := code.YAtOffset(localLineStartB)
				if !okS {
					continue
				}
				yEndRowDoc := yStartDoc
				if localLineEndB > localLineStartB {
					_, lastSize := utf8.DecodeLastRuneInString(val[lineStartB:lineEndB])
					lastRuneB := max(localLineStartB, localLineEndB-lastSize)
					if ye, okE := code.YAtOffset(lastRuneB); okE {
						yEndRowDoc = float32(math.Floor(float64(ye/lineHeight+1e-4))) * lineHeight
					}
				}
				yRow := contentY + yEndRowDoc - scrollY
				if yRow+lineHeight <= contentY || yRow >= contentY+contentH {
					continue
				}
				segStartB := lineStartB
				if yEndRowDoc > yStartDoc+lineHeight*0.5 {
					if off, okOff := code.OffsetAt(gfx.Point{X: contentX + 1, Y: yRow + lineHeight/2}); okOff {
						docOff := startB + off
						if docOff > lineStartB && docOff <= lineEndB {
							segStartB = docOff
						}
					}
				}
				cells := lineDisplayCells(val[segStartB:lineEndB], tabWidth)
				lineEndX := textOriginX + float32(cells)*cellWidth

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
