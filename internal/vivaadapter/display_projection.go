package vivaadapter

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/window"
)

// displayBlock 描述单个块在原始文档（a.doc）与无空行显示投影（proj.Text）之间的双向映射。
type displayBlock struct {
	Index    int
	Language string

	DocStart     int
	DocEnd       int
	DocStartLine int
	DocEndLine   int
	DocStartRune int
	DocEndRune   int

	DispStart     int
	DispEnd       int
	DispStartLine int
	DispEndLine   int
	DispStartRune int
	DispEndRune   int
}

// displayProjection 是去除所有 ∞∞∞<lang>\n 分隔符行后的连续显示文本投影层。
// 块 i 的第 1 行紧贴块 i-1 末行，中间仅由单个 '\n' 分隔，彻底消除块首多余空行，
// 同时保持 a.doc（*text.Editor）作为唯一真实文档模型与撤销栈来源。
type displayProjection struct {
	SourceText string
	Text       string
	LineStarts []int
	Blocks     []displayBlock
	TotalRunes int
}

// buildDisplayProjection 基于当前文档与块索引构建无分隔符空行的显示投影。
func buildDisplayProjection(doc *text.Editor, idx *blockengine.DocumentIndex) *displayProjection {
	src := ""
	if doc != nil {
		src = doc.String()
	}
	if idx == nil || len(idx.Blocks) == 0 {
		totalRunes := utf8.RuneCountInString(src)
		lineStarts := buildDispLineStarts(src)
		return &displayProjection{
			SourceText: src,
			Text:       src,
			LineStarts: lineStarts,
			TotalRunes: totalRunes,
			Blocks: []displayBlock{{
				Index:         0,
				Language:      blockengine.DefaultLanguage,
				DocStart:      0,
				DocEnd:        len(src),
				DocStartLine:  0,
				DocEndLine:    max(0, len(lineStarts)-1),
				DocStartRune:  0,
				DocEndRune:    totalRunes,
				DispStart:     0,
				DispEnd:       len(src),
				DispStartLine: 0,
				DispEndLine:   max(0, len(lineStarts)-1),
				DispStartRune: 0,
				DispEndRune:   totalRunes,
			}},
		}
	}

	var b strings.Builder
	b.Grow(len(idx.Text))
	blocks := make([]displayBlock, 0, len(idx.Blocks))
	dispByte := 0
	dispRune := 0
	dispLine := 0

	for i, blk := range idx.Blocks {
		if i > 0 {
			b.WriteByte('\n')
			dispByte++
			dispRune++
			dispLine++
		}
		cs := clampInt(blk.ContentStart, 0, len(idx.Text))
		ce := clampInt(blk.ContentEnd, cs, len(idx.Text))
		raw := idx.Text[cs:ce]
		rawRunes := utf8.RuneCountInString(raw)
		lineSpan := blk.EndLine - blk.ContentStartLine
		if lineSpan < 0 {
			lineSpan = strings.Count(raw, "\n")
		}
		docStartRune := 0
		docEndRune := 0
		if doc != nil {
			docStartRune = doc.RuneIndex(cs)
			docEndRune = doc.RuneIndex(ce)
		} else {
			docStartRune = utf8.RuneCountInString(idx.Text[:cs])
			docEndRune = docStartRune + rawRunes
		}

		b.WriteString(raw)
		blocks = append(blocks, displayBlock{
			Index:         i,
			Language:      blk.Language,
			DocStart:      cs,
			DocEnd:        ce,
			DocStartLine:  blk.ContentStartLine,
			DocEndLine:    blk.EndLine,
			DocStartRune:  docStartRune,
			DocEndRune:    docEndRune,
			DispStart:     dispByte,
			DispEnd:       dispByte + len(raw),
			DispStartLine: dispLine,
			DispEndLine:   dispLine + lineSpan,
			DispStartRune: dispRune,
			DispEndRune:   dispRune + rawRunes,
		})
		dispByte += len(raw)
		dispRune += rawRunes
		dispLine += lineSpan
	}

	dispText := b.String()
	return &displayProjection{
		SourceText: src,
		Text:       dispText,
		LineStarts: buildDispLineStarts(dispText),
		Blocks:     blocks,
		TotalRunes: dispRune,
	}
}

func buildDispLineStarts(s string) []int {
	lines := strings.Count(s, "\n") + 1
	starts := make([]int, 0, lines)
	starts = append(starts, 0)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// DocByteToDisp 将原始文档字节偏移映射为显示投影字节偏移。
// 若 docByte 落在隐藏的 ∞∞∞<lang>\n 分隔符行内，吸附至该块正文首字节。
func (p *displayProjection) DocByteToDisp(docByte int) int {
	if p == nil || len(p.Blocks) == 0 {
		return 0
	}
	docByte = clampInt(docByte, 0, len(p.SourceText))
	// 二分查找第一个 DocEnd >= docByte 的块
	i := sort.Search(len(p.Blocks), func(i int) bool {
		return p.Blocks[i].DocEnd >= docByte
	})
	if i >= len(p.Blocks) {
		return len(p.Text)
	}
	pb := p.Blocks[i]
	if docByte <= pb.DocStart {
		return pb.DispStart
	}
	return pb.DispStart + (docByte - pb.DocStart)
}

// DispByteToDoc 将显示投影字节偏移映射回原始文档字节偏移。
func (p *displayProjection) DispByteToDoc(dispByte int) int {
	if p == nil || len(p.Blocks) == 0 {
		return 0
	}
	dispByte = clampInt(dispByte, 0, len(p.Text))
	i := sort.Search(len(p.Blocks), func(i int) bool {
		return p.Blocks[i].DispEnd >= dispByte
	})
	if i >= len(p.Blocks) {
		return len(p.SourceText)
	}
	pb := p.Blocks[i]
	if dispByte <= pb.DispStart {
		return pb.DocStart
	}
	return pb.DocStart + (dispByte - pb.DispStart)
}

// DocRuneToDisp 将原始文档 rune 下标映射为显示投影 rune 下标。
func (p *displayProjection) DocRuneToDisp(docRune int) int {
	if p == nil || len(p.Blocks) == 0 {
		return 0
	}
	if docRune < 0 {
		return 0
	}
	i := sort.Search(len(p.Blocks), func(i int) bool {
		return p.Blocks[i].DocEndRune >= docRune
	})
	if i >= len(p.Blocks) {
		return p.TotalRunes
	}
	pb := p.Blocks[i]
	if docRune <= pb.DocStartRune {
		return pb.DispStartRune
	}
	return pb.DispStartRune + (docRune - pb.DocStartRune)
}

// DispRuneToDoc 将显示投影 rune 下标映射回原始文档 rune 下标。
func (p *displayProjection) DispRuneToDoc(dispRune int) int {
	if p == nil || len(p.Blocks) == 0 {
		return 0
	}
	dispRune = clampInt(dispRune, 0, p.TotalRunes)
	i := sort.Search(len(p.Blocks), func(i int) bool {
		return p.Blocks[i].DispEndRune >= dispRune
	})
	if i >= len(p.Blocks) {
		last := p.Blocks[len(p.Blocks)-1]
		return last.DocEndRune
	}
	pb := p.Blocks[i]
	if dispRune <= pb.DispStartRune {
		return pb.DocStartRune
	}
	return pb.DocStartRune + (dispRune - pb.DispStartRune)
}

// DispUTF16ToDispRune 将显示投影上的 UTF-16 码元偏移换算为 display rune 下标（正确处理代理对）。
func (p *displayProjection) DispUTF16ToDispRune(u16 int) int {
	if p == nil || u16 <= 0 {
		return 0
	}
	units := 0
	runeIdx := 0
	for _, r := range p.Text {
		if units >= u16 {
			return runeIdx
		}
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
		runeIdx++
	}
	return runeIdx
}

// DispUTF16RangeToDoc 将显示投影上的 UTF-16 区间映射回原始文档 UTF-16 区间。
func (p *displayProjection) DispUTF16RangeToDoc(doc *text.Editor, r text.UTF16Range) text.UTF16Range {
	if p == nil || doc == nil {
		return r
	}
	startDispRune := p.DispUTF16ToDispRune(r.Start)
	endDispRune := p.DispUTF16ToDispRune(r.Start + r.Length)
	startDocRune := p.DispRuneToDoc(startDispRune)
	endDocRune := p.DispRuneToDoc(endDispRune)
	startDocU16 := doc.RuneIndexToUTF16(startDocRune)
	endDocU16 := doc.RuneIndexToUTF16(endDocRune)
	if endDocU16 < startDocU16 {
		endDocU16 = startDocU16
	}
	return text.UTF16Range{Start: startDocU16, Length: endDocU16 - startDocU16}
}

// BlockAtDisplayLine 按显示投影行号二分查找所属 displayBlock。
func (p *displayProjection) BlockAtDisplayLine(dispLine int) (displayBlock, bool) {
	if p == nil || len(p.Blocks) == 0 || dispLine < 0 {
		return displayBlock{}, false
	}
	i := sort.Search(len(p.Blocks), func(i int) bool {
		return p.Blocks[i].DispEndLine >= dispLine
	})
	if i >= len(p.Blocks) {
		return displayBlock{}, false
	}
	pb := p.Blocks[i]
	if dispLine < pb.DispStartLine || dispLine > pb.DispEndLine {
		return displayBlock{}, false
	}
	return pb, true
}

// LineSlice 返回显示投影第 dispLine 行的纯文本切片（去除行尾 \r/\n）。
func (p *displayProjection) LineSlice(dispLine int) string {
	if p == nil || dispLine < 0 || dispLine >= len(p.LineStarts) {
		return ""
	}
	ls := p.LineStarts[dispLine]
	le := len(p.Text)
	if dispLine+1 < len(p.LineStarts) {
		le = max(ls, p.LineStarts[dispLine+1]-1)
	}
	if le > ls && p.Text[le-1] == '\r' {
		le--
	}
	return p.Text[ls:le]
}

// ensureProjection 返回与当前 a.doc 内容严格同步的缓存 displayProjection。
func (a *App) ensureProjection() *displayProjection {
	val := a.doc.String()
	if a.index == nil || a.index.Text != val {
		a.index = blockengine.Parse(val, a.index)
		a.lastText = val
		a.proj = nil
	}
	if a.proj == nil || a.proj.SourceText != val {
		a.proj = buildDisplayProjection(a.doc, a.index)
	}
	return a.proj
}

// revealDocByte 将原始文档字节偏移转换为投影偏移并滚动编辑器使其可见。
func (a *App) revealDocByte(docByte int) {
	proj := a.ensureProjection()
	a.code.Reveal(proj.DocByteToDisp(docByte))
}

// docOffsetAtPoint 将编辑器屏幕坐标命中结果从显示投影字节偏移还原为原始文档字节偏移。
func (a *App) docOffsetAtPoint(pt gfx.Point) (int, bool) {
	dispOff, ok := a.code.OffsetAt(pt)
	if !ok {
		return 0, false
	}
	return a.ensureProjection().DispByteToDoc(dispOff), true
}

// displayTextState 生成供 Viva 原生文本输入系统（含 macOS IME）使用的投影 TextState。
func (a *App) displayTextState(redraw bool) window.TextState {
	proj := a.ensureProjection()
	st := vivaapp.TextStateOf(a.doc)
	st.Value = proj.Text
	st.Selection = window.TextRange{
		Start: proj.DocRuneToDisp(st.Selection.Start),
		End:   proj.DocRuneToDisp(st.Selection.End),
	}
	if st.Composing {
		st.Composition = window.TextRange{
			Start: proj.DocRuneToDisp(st.Composition.Start),
			End:   proj.DocRuneToDisp(st.Composition.End),
		}
	}
	st.Redraw = redraw
	return st
}

// handleDisplayTextEvent 将原生文本事件中的投影坐标换算回原始文档坐标，复用现有块编辑与 IME 逻辑。
func (a *App) handleDisplayTextEvent(event window.TextEvent) (window.TextState, error) {
	proj := a.ensureProjection()
	if event.Kind == window.TextSetSelection {
		event.Selection = window.TextRange{
			Start: proj.DispRuneToDoc(event.Selection.Start),
			End:   proj.DispRuneToDoc(event.Selection.End),
		}
	}
	if event.HasReplacement {
		event.Replacement = window.TextRange{
			Start: proj.DispRuneToDoc(event.Replacement.Start),
			End:   proj.DispRuneToDoc(event.Replacement.End),
		}
	}
	if event.HasReplacementUTF16 {
		event.ReplacementUTF16 = proj.DispUTF16RangeToDoc(a.doc, event.ReplacementUTF16)
	}
	_, err := a.handleEditorTextEvent(event)
	return a.displayTextState(true), err
}

// highlightDisplayLine 为无分隔符空行的显示投影行生成对应语言高亮 Run。
func (a *App) highlightDisplayLine(_ string, dispLine int, line string, dst []components.CodeEditorRun) []components.CodeEditorRun {
	if len(line) == 0 {
		return dst[:0]
	}
	proj := a.ensureProjection()
	lang := blockengine.LangText
	if pb, ok := proj.BlockAtDisplayLine(dispLine); ok {
		lang = pb.Language
	}
	return a.highlightLineWithLang(lang, line, dst)
}
