package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/markdown"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
)

// IsActiveBlockMarkdownRendered 判断当前激活块是否处于 Markdown 渲染模式。
// 规则：Markdown 块默认展示渲染结果；当该块在 mdSourceMode 中标记为 true 时展示纯源码。
func (a *App) IsActiveBlockMarkdownRendered() bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[a.activeBlock]
	if b.Language != blockengine.LangMarkdown {
		return false
	}
	if a.mdSourceMode != nil && a.mdSourceMode[b.ID] {
		return false
	}
	return true
}

// ToggleMarkdownMode 切换当前 Markdown 块在「渲染结果」与「源码」之间的展示模式（⌘+E）。
func (a *App) ToggleMarkdownMode() bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[a.activeBlock]
	if b.Language != blockengine.LangMarkdown {
		a.statusNotice = "当前块不是 Markdown 块"
		return false
	}
	if a.mdSourceMode == nil {
		a.mdSourceMode = make(map[string]bool)
	}
	nextSource := !a.mdSourceMode[b.ID]
	a.mdSourceMode[b.ID] = nextSource
	a.mdLiveEditBlockID = ""
	a.resetMixedSliceHeights()
	if nextSource {
		a.focusEditorPending = true
		a.statusNotice = "已切换到 Markdown 源码模式"
	} else {
		a.statusNotice = "已切换到 Markdown 渲染视图"
	}
	return true
}

// SetMarkdownSourceMode 显式设置指定块是否展示 Markdown 源码。
func (a *App) SetMarkdownSourceMode(blockID string, source bool) {
	if a.mdSourceMode == nil {
		a.mdSourceMode = make(map[string]bool)
	}
	a.mdSourceMode[blockID] = source
	if a.mdLiveEditBlockID == blockID {
		a.mdLiveEditBlockID = ""
	}
	a.resetMixedSliceHeights()
	if source {
		if b, idx := a.index.BlockByID(blockID); b != nil {
			caretB := a.doc.ByteOffset(a.doc.Caret())
			if caretB < b.ContentStart || caretB > b.ContentEnd {
				r := a.doc.RuneIndex(b.ContentStart)
				a.doc.SetSelection(text.Range{Start: r, End: r})
			}
			a.activeBlock = idx
		}
		a.focusEditorPending = true
	}
}

// StartMarkdownLiveEdit 在渲染态 Markdown 块中原地进入指定文档行的实时编辑态。
func (a *App) StartMarkdownLiveEdit(blockIdx, docLine int) bool {
	if a.index == nil || blockIdx < 0 || blockIdx >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[blockIdx]
	if b.Language != blockengine.LangMarkdown {
		return false
	}
	if docLine < b.ContentStartLine {
		docLine = b.ContentStartLine
	}
	if docLine > b.EndLine {
		docLine = b.EndLine
	}
	val := a.doc.String()
	_, lineEndB := editorcore.LineByteRange(val, docLine)
	lineEndB = max(b.ContentStart, min(lineEndB, b.ContentEnd))
	r := a.doc.RuneIndex(lineEndB)
	a.doc.SetSelection(text.Range{Start: r, End: r})
	a.activeBlock = blockIdx
	a.mdLiveEditBlockID = b.ID
	a.focusEditorPending = true
	a.syncDocumentState()
	return true
}

// ExitMarkdownLiveEdit 退出当前 Markdown 块的原地实时编辑态，整块恢复渲染展示。
func (a *App) ExitMarkdownLiveEdit() {
	a.mdLiveEditBlockID = ""
}

// IsMarkdownLiveEditing 报告指定块当前是否正处于渲染态原地实时编辑模式。
func (a *App) IsMarkdownLiveEditing(blockID string) bool {
	return a.mdLiveEditBlockID != "" && a.mdLiveEditBlockID == blockID
}

// MarkdownEyeButtons 返回最近一帧中源码态 Markdown 块右上角眼睛按钮热区列表（供测试校验）。
func (a *App) MarkdownEyeButtons() []gfx.Rect {
	out := make([]gfx.Rect, len(a.mdToggleBtns))
	for i, b := range a.mdToggleBtns {
		out[i] = b.rect
	}
	return out
}

// ToggleMarkdownCheckboxAtLine 点击渲染视图中的任务复选框时直接回写底层文档。
func (a *App) ToggleMarkdownCheckboxAtLine(blockIdx, relLine int) bool {
	if a.index == nil || blockIdx < 0 || blockIdx >= len(a.index.Blocks) {
		return false
	}
	b := a.index.Blocks[blockIdx]
	content := a.index.BlockContent(b)
	updated, ok := markdown.ToggleCheckbox(content, relLine)
	if !ok {
		return false
	}
	sr := a.doc.RuneIndex(b.ContentStart)
	er := a.doc.RuneIndex(b.ContentEnd)
	a.doc.ReplaceRange(text.Range{Start: sr, End: er}, updated)
	a.markDocumentChanged()
	return true
}

// renderInlineMarkdownBlock 在统一混合文档流中渲染单个 Markdown 块：
// - 左侧保留与代码块对齐的 44px 空白槽与 1px 竖分隔线，保持整页边框贯通；
// - 右上角提供眼睛图标一键切到源码模式（旁置轻巧粘贴图片图标）；
// - 支持原地实时编辑（点击任意节点就地替换为嵌入式编辑切片，其余节点保持富文本渲染）。
func (a *App) renderInlineMarkdownBlock(b blockengine.Block, blockIdx int, slicePoolIdx *int) {
	bg := blockSurfaceColor(a.darkTheme, blockIdx)
	hairline := blockHairlineColor(a.darkTheme)
	gutterDiv := gutterDividerColor(a.darkTheme)
	content := a.index.BlockContent(b)
	nodes := markdown.Parse(content)

	// 计算原地实时编辑区间（相对于当前块正文的 0-based 行号）
	liveEditing := a.mdLiveEditBlockID == b.ID && a.activeBlock == blockIdx
	liveRelStart, liveRelEnd := -1, -1
	if liveEditing {
		caretB := a.doc.ByteOffset(a.doc.Caret())
		caretDocLine := editorcore.PositionAt(a.doc.String(), caretB).Line
		caretRel := max(0, caretDocLine-b.ContentStartLine)
		matched := false
		for _, nd := range nodes {
			if caretRel >= nd.LineIndex && caretRel <= nd.EndLine {
				liveRelStart = nd.LineIndex
				liveRelEnd = nd.EndLine
				matched = true
				break
			}
		}
		if !matched {
			liveRelStart = caretRel
			liveRelEnd = caretRel
		}
	}

	renderLiveSlice := func(relStart, relEnd int) {
		s := a.ensureMixedSlice(*slicePoolIdx)
		*slicePoolIdx++
		s.kind = sliceMarkdownLive
		s.startBlock = blockIdx
		s.endBlock = blockIdx
		s.liveStartLine = b.ContentStartLine + relStart
		s.liveEndLine = b.ContentStartLine + relEnd
		sliceVal, ok := a.syncSliceBounds(s)
		if !ok {
			return
		}
		h := s.measuredHeight
		if h <= 0 {
			h = s.estimatedHeight(sliceVal)
		}
		codeeditor.CanvasView("MarkdownLiveEditor", &s.canvas).FillWidth().Height(h)
	}

	_, activeBorder, _ := activeSidebarRowColors(a.darkTheme)
	activeBg, _, _ := activeSidebarRowColors(a.darkTheme)

	ui.Row().FillWidth().Background(bg).Children(func() {
		// 与代码块 44px 行号槽完全对齐的左侧空白槽与 1px 竖分隔线
		ui.Row().Width(43).FillHeight()
		ui.Row().Width(1).FillHeight().Background(gutterDiv)

		// 右侧内容区（自然高度流式排布，不嵌套内部 Scroll）
		ui.Column().FillWidth().PadSides(8, 12, 12, 14).Gap(6).Children(func() {
			// 块右上角极简图标栏：粘贴图片 + 眼睛（切换渲染/源码模式）
			ui.Row().FillWidth().Height(22).Gap(4).Items(ui.Center).Children(func() {
				ui.Spacer()
				if chromeIconButton(iconImage, "粘贴图片", "粘贴图片或图文混合内容 (⌘V)", false,
					a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
					// 保证粘贴落在当前 Markdown 块
					a.activeBlock = blockIdx
					clipText, _ := a.clipboardRead.Text()
					if !a.PasteImageOrMixed(clipText) {
						a.statusNotice = "剪贴板中未检测到图片"
					}
				}
				if chromeIconButton(iconEye, "切换源码模式", "切换为 Markdown 源码 (⌘E)", true,
					activeBorder, activeBg, activeBorder).Clicked() {
					a.SetMarkdownSourceMode(b.ID, true)
				}
			})

			if len(nodes) == 0 {
				if liveEditing {
					renderLiveSlice(liveRelStart, liveRelEnd)
				} else {
					emptyHint := ui.Row().FillWidth().PadY(4).Hit(ui.ID(), "编辑空 Markdown 块")
					if emptyHint.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, b.ContentStartLine)
					}
					emptyHint.Children(func() {
						ui.Text("空 Markdown 块（点击直接编辑，⌘V 粘贴图片）").FontSize(13).Muted()
					})
				}
				return
			}

			liveRendered := false
			for ni, node := range nodes {
				ui.KeyInt(ni)
				// 若光标落在当前节点之前的空行，先插入该空行的原地编辑切片
				if liveEditing && !liveRendered && liveRelEnd < node.LineIndex {
					renderLiveSlice(liveRelStart, liveRelEnd)
					liveRendered = true
				}
				// 若当前节点被原地编辑区间命中，则就地替换成嵌入式实时编辑器
				if liveEditing && !liveRendered && node.LineIndex <= liveRelEnd && node.EndLine >= liveRelStart {
					renderLiveSlice(liveRelStart, liveRelEnd)
					liveRendered = true
					continue
				}

				targetDocLine := b.ContentStartLine + node.LineIndex
				switch node.Kind {
				case markdown.NodeHeading:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑标题")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDHeading(node, hairline)
					})
				case markdown.NodeParagraph:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑段落")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDParagraph(node)
					})
				case markdown.NodeImage:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑图片语法")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDImage(node.Alt, node.URL)
					})
				case markdown.NodeListItem:
					a.renderMDListItem(blockIdx, b.ContentStartLine, node)
				case markdown.NodeBlockquote:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑引用")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDBlockquote(node)
					})
				case markdown.NodeCodeBlock:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑代码围栏")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDCodeBlock(node)
					})
				case markdown.NodeDivider:
					wrap := ui.Row().FillWidth().PadY(4).Hit(ui.ID(), "编辑分割线")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						ui.Divider()
					})
				case markdown.NodeTable:
					wrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑表格")
					if wrap.Clicked() {
						a.StartMarkdownLiveEdit(blockIdx, targetDocLine)
					}
					wrap.Children(func() {
						a.renderMDTable(node)
					})
				}
			}

			// 若光标落在最后一个节点之后的空行，在末尾渲染原地编辑切片
			if liveEditing && !liveRendered {
				renderLiveSlice(liveRelStart, liveRelEnd)
			}
		})
	})
}

func (a *App) renderMDHeading(node markdown.Node, hairline gfx.Color) {
	var size float32
	switch node.Level {
	case 1:
		size = 21
	case 2:
		size = 18
	case 3:
		size = 16
	default:
		size = 14
	}
	ui.Column().FillWidth().Gap(4).Children(func() {
		ui.Wrap(node.Raw).FontSize(size).Weight(gfx.WeightBold).Color(a.theme.Foreground)
		if node.Level <= 2 {
			ui.Row().FillWidth().Height(1).Background(hairline)
		}
	})
}

func (a *App) renderMDParagraph(node markdown.Node) {
	hasImage := false
	for _, sp := range node.Spans {
		if sp.Kind == markdown.SpanImage {
			hasImage = true
			break
		}
	}
	if !hasImage {
		a.renderMDInlineSpans(node.Spans, 14)
		return
	}
	// 图文混排段落：按顺序流式呈现文字与内嵌图片
	var textBuf []markdown.InlineSpan
	flush := func() {
		if len(textBuf) > 0 {
			a.renderMDInlineSpans(textBuf, 14)
			textBuf = textBuf[:0]
		}
	}
	for si, sp := range node.Spans {
		if sp.Kind == markdown.SpanImage {
			flush()
			ui.KeyInt(si)
			a.renderMDImage(sp.Text, sp.URL)
		} else {
			textBuf = append(textBuf, sp)
		}
	}
	flush()
}

func (a *App) renderMDInlineSpans(spans []markdown.InlineSpan, fontSize float32) {
	// 仅含普通文本时使用自动折行 Wrap，保证长段落自然换行。
	if len(spans) == 1 && spans[0].Kind == markdown.SpanText {
		ui.Wrap(spans[0].Text).FontSize(fontSize).Color(a.theme.Foreground)
		return
	}
	totalLen := 0
	for _, sp := range spans {
		totalLen += len([]rune(sp.Text))
	}
	if totalLen <= 68 {
		ui.Row().FillWidth().Gap(3).Items(ui.Center).Children(func() {
			for i, sp := range spans {
				ui.KeyInt(i)
				switch sp.Kind {
				case markdown.SpanBold:
					ui.Text(sp.Text).FontSize(fontSize).Weight(gfx.WeightBold).Color(a.theme.Foreground)
				case markdown.SpanItalic:
					ui.Text(sp.Text).FontSize(fontSize).Color(a.theme.Foreground)
				case markdown.SpanCode:
					ui.Row().PadX(5).PadY(1).Radius(4).Background(a.theme.Muted).Border(1, a.theme.Border).Children(func() {
						ui.Text(sp.Text).FontSize(fontSize - 1).Mono().Color(a.theme.Foreground)
					})
				case markdown.SpanLink:
					ui.Text(sp.Text).FontSize(fontSize).Color(a.theme.Accent)
				default:
					ui.Text(sp.Text).FontSize(fontSize).Color(a.theme.Foreground)
				}
			}
		})
		return
	}
	var sb strings.Builder
	for _, sp := range spans {
		sb.WriteString(sp.Text)
	}
	ui.Wrap(sb.String()).FontSize(fontSize).Color(a.theme.Foreground)
}

func (a *App) renderMDImage(alt, url string) {
	if a.imgCache == nil {
		a.imgCache = newImageBitmapCache()
	}
	bmp, ok := a.imgCache.get(a, url)
	ui.Column().Gap(4).PadY(4).Children(func() {
		if ok {
			ui.Row().Width(float32(bmp.Width)+8).Pad(4).Radius(6).Background(a.theme.Card).Border(1, a.theme.Border).Children(func() {
				ui.Image(bmp).Width(float32(bmp.Width)).Height(float32(bmp.Height))
			})
			if alt != "" && alt != "image" {
				ui.Text(alt).FontSize(11).Muted()
			}
			return
		}
		ui.Row().PadX(10).PadY(8).Radius(6).Gap(6).Items(ui.Center).Background(a.theme.Card).Children(func() {
			ui.Text("图片").FontSize(11).Weight(gfx.WeightSemibold).Muted()
			label := alt
			if label == "" {
				label = url
			} else {
				label = fmt.Sprintf("%s (%s)", alt, url)
			}
			ui.Text(label).FontSize(12).Muted()
		})
	})
}

func (a *App) renderMDListItem(blockIdx, blockStartLine int, node markdown.Node) {
	indent := float32(node.Level * 18)
	ui.Row().FillWidth().Gap(8).Items(ui.Center).PadX(indent).Children(func() {
		if node.HasCheck {
			checked := node.Checked
			label := "☐"
			color := a.theme.MutedForeground
			if checked {
				label = "☑"
				color = a.theme.Accent
			}
			box := ui.Row().Width(20).Height(20).Items(ui.Center).Hit(ui.ID(), "切换待办状态")
			if box.Clicked() {
				a.ToggleMarkdownCheckboxAtLine(blockIdx, node.LineIndex)
			}
			box.Children(func() {
				ui.Text(label).FontSize(14).Color(color)
			})
		} else if node.Ordered {
			ui.Textf("%d.", node.OrderNum).FontSize(13).Mono().Muted()
		} else {
			ui.Text("•").FontSize(14).Color(a.theme.MutedForeground)
		}
		// 点击列表文字区域原地进入编辑态（不影响复选框独立点击）
		textWrap := ui.Column().FillWidth().Hit(ui.ID(), "编辑列表项")
		if textWrap.Clicked() {
			a.StartMarkdownLiveEdit(blockIdx, blockStartLine+node.LineIndex)
		}
		textWrap.Children(func() {
			a.renderMDInlineSpans(node.Spans, 14)
		})
	})
}

func (a *App) renderMDBlockquote(node markdown.Node) {
	ui.Row().FillWidth().Gap(10).Background(a.theme.Card).Radius(4).PadY(6).PadX(8).Children(func() {
		ui.Column().Width(3).FillHeight().Background(a.theme.Accent)
		ui.Wrap(node.Raw).FontSize(13).Color(a.theme.MutedForeground)
	})
}

func (a *App) renderMDCodeBlock(node markdown.Node) {
	ui.Column().FillWidth().Gap(4).Pad(10).Radius(6).Background(a.theme.Card).Border(1, a.theme.Border).Children(func() {
		if node.Language != "" {
			ui.Text(langservice.DisplayName(node.Language)).FontSize(10).Weight(gfx.WeightMedium).Muted()
		}
		lines := strings.Split(node.Raw, "\n")
		for li, line := range lines {
			ui.KeyInt(li)
			ui.Text(line).FontSize(12).Mono().Color(a.theme.Foreground)
		}
	})
}

func (a *App) renderMDTable(node markdown.Node) {
	ui.Column().FillWidth().Radius(6).Background(a.theme.Card).Pad(6).Gap(4).Children(func() {
		ui.Row().FillWidth().Gap(12).PadX(6).PadY(4).Children(func() {
			for ci, h := range node.Headers {
				ui.KeyInt(ci)
				ui.Text(h).FontSize(12).Weight(gfx.WeightSemibold).Color(a.theme.Foreground).FillWidth()
			}
		})
		ui.Divider()
		for ri, row := range node.Rows {
			ui.KeyInt(ri)
			rowBg := a.theme.Card
			if ri%2 == 1 {
				rowBg = a.theme.Muted
			}
			ui.Row().FillWidth().Gap(12).PadX(6).PadY(3).Radius(3).Background(rowBg).Children(func() {
				for ci, cell := range row {
					ui.KeyInt(ci)
					ui.Text(cell).FontSize(12).Color(a.theme.Foreground).FillWidth()
				}
			})
		}
	})
}
