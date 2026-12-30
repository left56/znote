package vivaadapter

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/langservice"
	vivaapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/window"
)

const (
	puaImageBase = rune(0xE000)
	puaImageMax  = rune(0xF8FF)
)

type projSegKind uint8

const (
	segText projSegKind = iota
	segImage
	segSpacer
)

type projSeg struct {
	Kind          projSegKind
	DocStart      int
	DocEnd        int
	DocStartRune  int
	DocEndRune    int
	DispStart     int
	DispEnd       int
	DispStartRune int
	DispEndRune   int
}

// inlineImageSpan 记录单张内联图片在原始文档与显示投影中的完整几何与偏移信息。
type inlineImageSpan struct {
	Index      int
	BlockIndex int
	DocLine    int
	DispLine   int
	PUARune    rune

	DocStart      int
	DocEnd        int
	DocStartRune  int
	DocEndRune    int
	DispStart     int
	DispEnd       int
	DispStartRune int
	DispEndRune   int

	Path       string
	OrigW      int
	OrigH      int
	WidthPx    int
	DispW      float32
	DispH      float32
	Cols       int
	SpacerRows int
}

// displayBlock 描述单个块在原始文档（a.doc）与无空行显示投影（proj.Text）之间的双向映射。
type displayBlock struct {
	Index             int
	Language          string
	EffectiveLanguage string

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

// displayProjection 是去除所有 ∞∞∞<lang>\n 分隔符行、并将 richtext 块内 [[img:...]]
// 令牌投影为原子 PUA 字符 + 垂直占位行的连续显示投影层。
type displayProjection struct {
	SourceText string
	Text       string
	LineStarts []int
	Blocks     []displayBlock
	TotalRunes int

	// Segs 保存全部投影分段（含 segSpacer），RealSegs 仅保存非占位分段用于 O(log S) doc->disp 映射。
	Segs     []projSeg
	RealSegs []projSeg

	// 内联图片（仅在 richtext 块内生成，其余语言零开销）。
	Images          []inlineImageSpan
	Representations []components.CodeRepresentation
	RepCols         map[rune]int
	SpacerLines     map[int]bool
	DispLineLogical []int // 每个 dispLine 对应的块内 1-based 逻辑行号；占位行为 0
	DispLineDocLine []int // 每个 dispLine 对应的原始文档 0-based docLine

	// 布局与拖拽缩放失效签名
	CellWidth        float32
	LineHeight       float32
	MaxContentW      float32
	ResizeTokenStart int
	ResizeWidth      int
}

type projLayoutOpts struct {
	cellWidth        float32
	lineHeight       float32
	maxContentW      float32
	resizeTokenStart int
	resizeWidth      int
	imageDims        func(path string) (w, h int, ok bool)
}

func defaultProjLayoutOpts() projLayoutOpts {
	return projLayoutOpts{
		cellWidth:        8.4,
		lineHeight:       21,
		maxContentW:      860,
		resizeTokenStart: -1,
	}
}

func (p *displayProjection) matchesLayout(opts projLayoutOpts) bool {
	if p == nil {
		return false
	}
	return math.Abs(float64(p.CellWidth-opts.cellWidth)) < 0.05 &&
		math.Abs(float64(p.LineHeight-opts.lineHeight)) < 0.05 &&
		math.Abs(float64(p.MaxContentW-opts.maxContentW)) < 1.0 &&
		p.ResizeTokenStart == opts.resizeTokenStart &&
		p.ResizeWidth == opts.resizeWidth
}

// 插入或删除块后，未变化的块可能仍在原位置，也可能相对文末的位置不变。
func (prev *displayProjection) unchangedBlock(i, count int, lang, raw string) *displayBlock {
	if prev != nil {
		for _, j := range [...]int{i, i + len(prev.Blocks) - count} {
			if j < 0 || j >= len(prev.Blocks) {
				continue
			}
			old := &prev.Blocks[j]
			if old.Language == lang && prev.SourceText[old.DocStart:old.DocEnd] == raw {
				return old
			}
			if count == len(prev.Blocks) {
				break
			}
		}
	}
	return nil
}

// buildDisplayProjection 基于当前文档、块索引与布局参数构建无分隔符空行且支持原子内联图片的显示投影。
func buildDisplayProjection(doc *text.Editor, idx *blockengine.DocumentIndex, opts projLayoutOpts, prev *displayProjection) *displayProjection {
	if opts.cellWidth <= 0 {
		opts.cellWidth = 8.4
	}
	if opts.lineHeight <= 0 {
		opts.lineHeight = 21
	}
	if opts.maxContentW <= 0 {
		opts.maxContentW = 860
	}
	if idx == nil || len(idx.Blocks) == 0 {
		src := ""
		if doc != nil {
			src = doc.String()
		}
		totalRunes := utf8.RuneCountInString(src)
		lineStarts := buildDispLineStarts(src)
		logical := make([]int, len(lineStarts))
		docLines := make([]int, len(lineStarts))
		for i := range lineStarts {
			logical[i] = i + 1
			docLines[i] = i
		}
		seg := projSeg{
			Kind:          segText,
			DocStart:      0,
			DocEnd:        len(src),
			DocStartRune:  0,
			DocEndRune:    totalRunes,
			DispStart:     0,
			DispEnd:       len(src),
			DispStartRune: 0,
			DispEndRune:   totalRunes,
		}
		return &displayProjection{
			SourceText:       src,
			Text:             src,
			LineStarts:       lineStarts,
			TotalRunes:       totalRunes,
			Segs:             []projSeg{seg},
			RealSegs:         []projSeg{seg},
			DispLineLogical:  logical,
			DispLineDocLine:  docLines,
			CellWidth:        opts.cellWidth,
			LineHeight:       opts.lineHeight,
			MaxContentW:      opts.maxContentW,
			ResizeTokenStart: opts.resizeTokenStart,
			ResizeWidth:      opts.resizeWidth,
			Blocks: []displayBlock{{
				Index:             0,
				Language:          blockengine.DefaultLanguage,
				EffectiveLanguage: blockengine.DefaultLanguage,
				DocStart:          0,
				DocEnd:            len(src),
				DocStartLine:      0,
				DocEndLine:        max(0, len(lineStarts)-1),
				DocStartRune:      0,
				DocEndRune:        totalRunes,
				DispStart:         0,
				DispEnd:           len(src),
				DispStartLine:     0,
				DispEndLine:       max(0, len(lineStarts)-1),
				DispStartRune:     0,
				DispEndRune:       totalRunes,
			}},
		}
	}

	var b strings.Builder
	if len(idx.Blocks) > 1 {
		b.Grow(len(idx.Text))
	}
	var singleText string
	blocks := make([]displayBlock, 0, len(idx.Blocks))
	segs := make([]projSeg, 0, len(idx.Blocks))
	lineStarts := make([]int, 0, len(idx.LineStarts))
	var images []inlineImageSpan
	var reps []components.CodeRepresentation
	var repCols map[rune]int
	var spacerLines map[int]bool
	dispLineLogical := make([]int, 0, max(1, len(idx.LineStarts)))
	dispLineDocLine := make([]int, 0, max(1, len(idx.LineStarts)))

	dispByte := 0
	dispRune := 0
	dispLine := 0

	appendSeg := func(s projSeg) {
		segs = append(segs, s)
	}

	// 块按文档顺序排列，累计正文与块间分隔符的 rune 数。
	prevEnd, prevEndRune := 0, 0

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
		docStartRune := prevEndRune + utf8.RuneCountInString(idx.Text[prevEnd:cs])
		old := prev.unchangedBlock(i, len(idx.Blocks), blk.Language, raw)
		var docEndRune int
		switch {
		case old != nil:
			docEndRune = docStartRune + old.DocEndRune - old.DocStartRune
		case ce == len(idx.Text) && doc != nil && doc.String() == idx.Text:
			docEndRune = doc.RuneCount()
		default:
			docEndRune = docStartRune + utf8.RuneCountInString(raw)
		}
		prevEnd, prevEndRune = ce, docEndRune
		blkDispStart := dispByte
		blkDispRuneStart := dispRune
		blkDispLineStart := dispLine

		if blk.Language != blockengine.LangRichText || !blockengine.ContainsInlineImage(raw) {
			rawRunes := docEndRune - docStartRune
			lineSpan := blk.EndLine - blk.ContentStartLine
			if lineSpan < 0 {
				lineSpan = strings.Count(raw, "\n")
			}
			if len(idx.Blocks) == 1 {
				singleText = raw
			} else {
				b.WriteString(raw)
			}
			appendSeg(projSeg{
				Kind:          segText,
				DocStart:      cs,
				DocEnd:        ce,
				DocStartRune:  docStartRune,
				DocEndRune:    docEndRune,
				DispStart:     dispByte,
				DispEnd:       dispByte + len(raw),
				DispStartRune: dispRune,
				DispEndRune:   dispRune + rawRunes,
			})
			for li := 0; li <= lineSpan; li++ {
				start := dispByte
				if li > 0 {
					start += idx.LineStarts[blk.ContentStartLine+li] - cs
				}
				lineStarts = append(lineStarts, start)
				dispLineLogical = append(dispLineLogical, li+1)
				dispLineDocLine = append(dispLineDocLine, blk.ContentStartLine+li)
			}
			dispByte += len(raw)
			dispRune += rawRunes
			dispLine += lineSpan
		} else {
			// richtext 块且包含 [[img:...]]：逐行扫描并展开为原子 PUA 字符 + 垂直占位行
			lines := strings.Split(raw, "\n")
			docOff := cs
			docR := docStartRune
			for li, line := range lines {
				if li > 0 {
					b.WriteByte('\n')
					appendSeg(projSeg{
						Kind:          segText,
						DocStart:      docOff,
						DocEnd:        docOff + 1,
						DocStartRune:  docR,
						DocEndRune:    docR + 1,
						DispStart:     dispByte,
						DispEnd:       dispByte + 1,
						DispStartRune: dispRune,
						DispEndRune:   dispRune + 1,
					})
					docOff++
					docR++
					dispByte++
					dispRune++
					dispLine++
				}
				lineStarts = append(lineStarts, dispByte)
				docLine := blk.ContentStartLine + li
				dispLineLogical = append(dispLineLogical, li+1)
				dispLineDocLine = append(dispLineDocLine, docLine)

				toks := blockengine.ParseInlineImages(line)
				if len(toks) == 0 {
					lr := utf8.RuneCountInString(line)
					b.WriteString(line)
					appendSeg(projSeg{
						Kind:          segText,
						DocStart:      docOff,
						DocEnd:        docOff + len(line),
						DocStartRune:  docR,
						DocEndRune:    docR + lr,
						DispStart:     dispByte,
						DispEnd:       dispByte + len(line),
						DispStartRune: dispRune,
						DispEndRune:   dispRune + lr,
					})
					docOff += len(line)
					docR += lr
					dispByte += len(line)
					dispRune += lr
					continue
				}

				// 该逻辑行含 1 张或多张内联图片
				cursor := 0
				lineImgStartIdx := len(images)
				maxLineDispH := opts.lineHeight

				for _, tok := range toks {
					if tok.Start > cursor {
						chunk := line[cursor:tok.Start]
						cr := utf8.RuneCountInString(chunk)
						b.WriteString(chunk)
						appendSeg(projSeg{
							Kind:          segText,
							DocStart:      docOff,
							DocEnd:        docOff + len(chunk),
							DocStartRune:  docR,
							DocEndRune:    docR + cr,
							DispStart:     dispByte,
							DispEnd:       dispByte + len(chunk),
							DispStartRune: dispRune,
							DispEndRune:   dispRune + cr,
						})
						docOff += len(chunk)
						docR += cr
						dispByte += len(chunk)
						dispRune += cr
					}

					rawTok := line[tok.Start:tok.End]
					tr := utf8.RuneCountInString(rawTok)
					pua := puaImageBase + rune(len(images))
					if pua > puaImageMax {
						// 超出 PUA 容量兜底为普通文本
						b.WriteString(rawTok)
						appendSeg(projSeg{
							Kind:          segText,
							DocStart:      docOff,
							DocEnd:        docOff + len(rawTok),
							DocStartRune:  docR,
							DocEndRune:    docR + tr,
							DispStart:     dispByte,
							DispEnd:       dispByte + len(rawTok),
							DispStartRune: dispRune,
							DispEndRune:   dispRune + tr,
						})
						docOff += len(rawTok)
						docR += tr
						dispByte += len(rawTok)
						dispRune += tr
						cursor = tok.End
						continue
					}

					origW, origH := 240, 120
					if opts.imageDims != nil {
						if w, h, ok := opts.imageDims(tok.Path); ok && w > 0 && h > 0 {
							origW, origH = w, h
						}
					}
					widthPx := tok.Width
					if opts.resizeTokenStart == docOff && opts.resizeWidth > 0 {
						widthPx = opts.resizeWidth
					}
					if widthPx <= 0 {
						widthPx = clampInt(origW, 120, 320)
					}
					maxW := max(80, int(opts.maxContentW-24))
					widthPx = clampInt(widthPx, 48, min(680, maxW))
					dispW := float32(widthPx)
					dispH := max(opts.lineHeight, float32(math.Round(float64(dispW)*float64(origH)/float64(max(1, origW)))))
					cols := max(2, int(math.Ceil(float64(dispW)/float64(opts.cellWidth))))
					if dispH > maxLineDispH {
						maxLineDispH = dispH
					}

					var puaBuf [utf8.UTFMax]byte
					puaLen := utf8.EncodeRune(puaBuf[:], pua)
					b.Write(puaBuf[:puaLen])

					appendSeg(projSeg{
						Kind:          segImage,
						DocStart:      docOff,
						DocEnd:        docOff + len(rawTok),
						DocStartRune:  docR,
						DocEndRune:    docR + tr,
						DispStart:     dispByte,
						DispEnd:       dispByte + puaLen,
						DispStartRune: dispRune,
						DispEndRune:   dispRune + 1,
					})
					if repCols == nil {
						repCols = make(map[rune]int)
					}
					repCols[pua] = cols
					reps = append(reps, components.CodeRepresentation{
						Character: pua,
						Label:     strings.Repeat(" ", cols),
						Blob:      false,
					})
					images = append(images, inlineImageSpan{
						Index:         len(images),
						BlockIndex:    i,
						DocLine:       docLine,
						DispLine:      dispLine,
						PUARune:       pua,
						DocStart:      docOff,
						DocEnd:        docOff + len(rawTok),
						DocStartRune:  docR,
						DocEndRune:    docR + tr,
						DispStart:     dispByte,
						DispEnd:       dispByte + puaLen,
						DispStartRune: dispRune,
						DispEndRune:   dispRune + 1,
						Path:          tok.Path,
						OrigW:         origW,
						OrigH:         origH,
						WidthPx:       widthPx,
						DispW:         dispW,
						DispH:         dispH,
						Cols:          cols,
					})

					docOff += len(rawTok)
					docR += tr
					dispByte += puaLen
					dispRune++
					cursor = tok.End
				}

				if cursor < len(line) {
					tail := line[cursor:]
					tr := utf8.RuneCountInString(tail)
					b.WriteString(tail)
					appendSeg(projSeg{
						Kind:          segText,
						DocStart:      docOff,
						DocEnd:        docOff + len(tail),
						DocStartRune:  docR,
						DocEndRune:    docR + tr,
						DispStart:     dispByte,
						DispEnd:       dispByte + len(tail),
						DispStartRune: dispRune,
						DispEndRune:   dispRune + tr,
					})
					docOff += len(tail)
					docR += tr
					dispByte += len(tail)
					dispRune += tr
				}

				// 为该行图片在下方预留垂直占位空行（保证图片不压住下一行文字）
				spacerRows := max(0, int(math.Ceil(float64(maxLineDispH+6)/float64(opts.lineHeight)))-1)
				for idxImg := lineImgStartIdx; idxImg < len(images); idxImg++ {
					images[idxImg].SpacerRows = spacerRows
				}
				if spacerRows > 0 {
					if spacerLines == nil {
						spacerLines = make(map[int]bool)
					}
					for s := 0; s < spacerRows; s++ {
						b.WriteByte('\n')
						appendSeg(projSeg{
							Kind:          segSpacer,
							DocStart:      docOff,
							DocEnd:        docOff,
							DocStartRune:  docR,
							DocEndRune:    docR,
							DispStart:     dispByte,
							DispEnd:       dispByte + 1,
							DispStartRune: dispRune,
							DispEndRune:   dispRune + 1,
						})
						dispByte++
						dispRune++
						dispLine++
						spacerLines[dispLine] = true
						lineStarts = append(lineStarts, dispByte)
						dispLineLogical = append(dispLineLogical, 0)
						dispLineDocLine = append(dispLineDocLine, docLine)
					}
				}
			}
		}

		effLang := blk.Language
		if effLang == blockengine.LangAuto {
			if old != nil && old.EffectiveLanguage != "" {
				effLang = old.EffectiveLanguage
			} else {
				effLang = langservice.Detect(raw)
			}
		}
		blocks = append(blocks, displayBlock{
			Index:             i,
			Language:          blk.Language,
			EffectiveLanguage: effLang,
			DocStart:          cs,
			DocEnd:            ce,
			DocStartLine:      blk.ContentStartLine,
			DocEndLine:        blk.EndLine,
			DocStartRune:      docStartRune,
			DocEndRune:        docEndRune,
			DispStart:         blkDispStart,
			DispEnd:           dispByte,
			DispStartLine:     blkDispLineStart,
			DispEndLine:       dispLine,
			DispStartRune:     blkDispRuneStart,
			DispEndRune:       dispRune,
		})
	}

	dispText := b.String()
	if singleText != "" {
		dispText = singleText
	}
	// 无占位行时两个映射完全相同，直接共享只读切片。
	realSegs := segs
	if len(spacerLines) > 0 {
		realSegs = make([]projSeg, 0, len(segs)-len(spacerLines))
		for _, seg := range segs {
			if seg.Kind != segSpacer {
				realSegs = append(realSegs, seg)
			}
		}
	}
	return &displayProjection{
		SourceText:       idx.Text,
		Text:             dispText,
		LineStarts:       lineStarts,
		Blocks:           blocks,
		TotalRunes:       dispRune,
		Segs:             segs,
		RealSegs:         realSegs,
		Images:           images,
		Representations:  reps,
		RepCols:          repCols,
		SpacerLines:      spacerLines,
		DispLineLogical:  dispLineLogical,
		DispLineDocLine:  dispLineDocLine,
		CellWidth:        opts.cellWidth,
		LineHeight:       opts.lineHeight,
		MaxContentW:      opts.maxContentW,
		ResizeTokenStart: opts.resizeTokenStart,
		ResizeWidth:      opts.resizeWidth,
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
// 跳过隐藏分隔符行（吸附到正文首字节），并跳过垂直占位行（保持在逻辑行末尾）。
func (p *displayProjection) DocByteToDisp(docByte int) int {
	if p == nil || len(p.RealSegs) == 0 {
		return 0
	}
	docByte = clampInt(docByte, 0, len(p.SourceText))
	i := sort.Search(len(p.RealSegs), func(i int) bool {
		return p.RealSegs[i].DocEnd >= docByte
	})
	if i >= len(p.RealSegs) {
		return len(p.Text)
	}
	seg := p.RealSegs[i]
	if docByte <= seg.DocStart {
		return seg.DispStart
	}
	if seg.Kind == segImage {
		if docByte >= seg.DocEnd {
			return seg.DispEnd
		}
		return seg.DispStart
	}
	return seg.DispStart + (docByte - seg.DocStart)
}

// DispByteToDoc 将显示投影字节偏移映射回原始文档字节偏移。
func (p *displayProjection) DispByteToDoc(dispByte int) int {
	if p == nil || len(p.Segs) == 0 {
		return 0
	}
	dispByte = clampInt(dispByte, 0, len(p.Text))
	i := sort.Search(len(p.Segs), func(i int) bool {
		return p.Segs[i].DispEnd >= dispByte
	})
	if i >= len(p.Segs) {
		return len(p.SourceText)
	}
	seg := p.Segs[i]
	switch seg.Kind {
	case segSpacer:
		return seg.DocEnd
	case segImage:
		if dispByte >= seg.DispEnd {
			return seg.DocEnd
		}
		return seg.DocStart
	default:
		if dispByte <= seg.DispStart {
			return seg.DocStart
		}
		return seg.DocStart + (dispByte - seg.DispStart)
	}
}

// DocRuneToDisp 将原始文档 rune 下标映射为显示投影 rune 下标。
func (p *displayProjection) DocRuneToDisp(docRune int) int {
	if p == nil || len(p.RealSegs) == 0 || docRune < 0 {
		return 0
	}
	i := sort.Search(len(p.RealSegs), func(i int) bool {
		return p.RealSegs[i].DocEndRune >= docRune
	})
	if i >= len(p.RealSegs) {
		return p.TotalRunes
	}
	seg := p.RealSegs[i]
	if docRune <= seg.DocStartRune {
		return seg.DispStartRune
	}
	if seg.Kind == segImage {
		if docRune >= seg.DocEndRune {
			return seg.DispEndRune
		}
		return seg.DispStartRune
	}
	return seg.DispStartRune + (docRune - seg.DocStartRune)
}

// DispRuneToDoc 将显示投影 rune 下标映射回原始文档 rune 下标。
func (p *displayProjection) DispRuneToDoc(dispRune int) int {
	if p == nil || len(p.Segs) == 0 {
		return 0
	}
	dispRune = clampInt(dispRune, 0, p.TotalRunes)
	i := sort.Search(len(p.Segs), func(i int) bool {
		return p.Segs[i].DispEndRune >= dispRune
	})
	if i >= len(p.Segs) {
		return p.Segs[len(p.Segs)-1].DocEndRune
	}
	seg := p.Segs[i]
	switch seg.Kind {
	case segSpacer:
		return seg.DocEndRune
	case segImage:
		if dispRune >= seg.DispEndRune {
			return seg.DocEndRune
		}
		return seg.DocStartRune
	default:
		if dispRune <= seg.DispStartRune {
			return seg.DispStartRune
		}
		return seg.DocStartRune + (dispRune - seg.DispStartRune)
	}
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

// displayCellsUpTo 计算第 dispLine 行内从行首到 targetDispByte 的精确等宽列数（支持中文双宽、Tab 与内联图片宽度）。
func (p *displayProjection) displayCellsUpTo(dispLine, targetDispByte, tabWidth int) int {
	if p == nil || dispLine < 0 || dispLine >= len(p.LineStarts) {
		return 0
	}
	if tabWidth <= 0 {
		tabWidth = 4
	}
	ls := p.LineStarts[dispLine]
	end := clampInt(targetDispByte, ls, len(p.Text))
	col := 0
	for _, r := range p.Text[ls:end] {
		if r == '\t' {
			col += tabWidth - (col % tabWidth)
			continue
		}
		if p.RepCols != nil {
			if w, ok := p.RepCols[r]; ok {
				col += w
				continue
			}
		}
		col += text.CellWidth(r)
	}
	return col
}

// ImageAtDocStart 查找起始字节恰好等于 docByte 的内联图片。
func (p *displayProjection) ImageAtDocStart(docByte int) (inlineImageSpan, bool) {
	if p == nil {
		return inlineImageSpan{}, false
	}
	for _, img := range p.Images {
		if img.DocStart == docByte {
			return img, true
		}
	}
	return inlineImageSpan{}, false
}

// ImageAtDocEnd 查找结束字节恰好等于 docByte 的内联图片。
func (p *displayProjection) ImageAtDocEnd(docByte int) (inlineImageSpan, bool) {
	if p == nil {
		return inlineImageSpan{}, false
	}
	for _, img := range p.Images {
		if img.DocEnd == docByte {
			return img, true
		}
	}
	return inlineImageSpan{}, false
}

// ImageCoveringDocSpan 查找恰好覆盖 [startB, endB] 的单张内联图片。
func (p *displayProjection) ImageCoveringDocSpan(startB, endB int) (inlineImageSpan, bool) {
	if p == nil || startB >= endB {
		return inlineImageSpan{}, false
	}
	for _, img := range p.Images {
		if img.DocStart == startB && img.DocEnd == endB {
			return img, true
		}
	}
	return inlineImageSpan{}, false
}

func (a *App) currentProjLayoutOpts() projLayoutOpts {
	opts := defaultProjLayoutOpts()
	if a.lastCellWidth > 0 {
		opts.cellWidth = a.lastCellWidth
	}
	if a.lastLineHeight > 0 {
		opts.lineHeight = a.lastLineHeight
	}
	if a.lastContentWidth > 0 {
		opts.maxContentW = a.lastContentWidth
	}
	if a.imgResizeActive {
		opts.resizeTokenStart = a.imgResizeDocStart
		opts.resizeWidth = a.imgResizeWidth
	}
	if a.imgCache != nil {
		opts.imageDims = func(path string) (int, int, bool) {
			return a.imgCache.dimensions(a, path)
		}
	}
	return opts
}

// ensureProjection 返回与当前 a.doc 内容及排版/缩放参数严格同步的缓存 displayProjection。
func (a *App) ensureProjection() *displayProjection {
	val := a.doc.String()
	if a.index == nil || a.index.Text != val {
		a.index = blockengine.Parse(val, a.index)
		a.lastText = val
	}
	opts := a.currentProjLayoutOpts()
	if a.proj == nil || a.proj.SourceText != val || !a.proj.matchesLayout(opts) {
		a.proj = buildDisplayProjection(a.doc, a.index, opts, a.proj)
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
		if pb.EffectiveLanguage != "" {
			lang = pb.EffectiveLanguage
		} else {
			lang = pb.Language
		}
	}
	return a.highlightLineWithLang(lang, line, dst)
}
