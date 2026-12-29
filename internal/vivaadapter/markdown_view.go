package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/markdown"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
)

// IsActiveBlockMarkdownRendered 判断当前激活块是否应显示 Markdown 渲染结果视图。
// 规则：Markdown 块默认展示渲染结果；当该块在 mdSourceMode 中标记为 true 时展示源码编辑器。
func (a *App) IsActiveBlockMarkdownRendered() bool {
	if a.index == nil || a.activeBlock < 0 || a.activeBlock >= len(a.index.Blocks) {
		return false
	}
	// 组合输入期间保持源码编辑画布不卸载，避免中断中文 IME。
	if _, composing := a.doc.Composition(); composing {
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

func (a *App) renderMarkdownBlockView(b blockengine.Block, blockIdx int) {
	bg := blockSurfaceColor(a.darkTheme, blockIdx)
	hairline := blockHairlineColor(a.darkTheme)
	content := a.index.BlockContent(b)
	nodes := markdown.Parse(content)

	ui.Column().Fill().Background(bg).Children(func() {
		// 极简纯图标顶部栏（粘贴图片 / 切换源码）
		ui.Row().FillWidth().Height(28).PadX(12).Gap(4).Items(ui.Center).Children(func() {
			ui.Spacer()
			if chromeIconButton(iconImage, "粘贴图片", "粘贴图片或图文混合内容 (⌘V)", false,
				a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
				clipText, _ := a.clipboardRead.Text()
				if !a.PasteImageOrMixed(clipText) {
					a.statusNotice = "剪贴板中未检测到图片"
				}
			}
			if chromeIconButton(iconCode, "编辑源码", "切换到 Markdown 源码 (⌘E)", false,
				a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
				a.ToggleMarkdownMode()
			}
		})

		ui.Scroll().Fill().Children(func() {
			ui.Column().FillWidth().PadX(28).PadY(20).Gap(10).Children(func() {
				if len(nodes) == 0 {
					ui.Text("当前 Markdown 块为空，按 ⌘E 或点击右上角「编辑源码」开始输入，或按 ⌘V 直接粘贴图片。").
						FontSize(13).Muted()
				}
				for ni, node := range nodes {
					ui.KeyInt(ni)
					switch node.Kind {
					case markdown.NodeHeading:
						a.renderMDHeading(node, hairline)
					case markdown.NodeParagraph:
						a.renderMDParagraph(node)
					case markdown.NodeImage:
						a.renderMDImage(node.Alt, node.URL)
					case markdown.NodeListItem:
						a.renderMDListItem(blockIdx, node)
					case markdown.NodeBlockquote:
						a.renderMDBlockquote(node)
					case markdown.NodeCodeBlock:
						a.renderMDCodeBlock(node)
					case markdown.NodeDivider:
						ui.Divider()
					case markdown.NodeTable:
						a.renderMDTable(node)
					}
				}

				// 底部简洁块跳转图标栏（保持单文档多块连续工作流）
				if len(a.index.Blocks) > 1 {
					ui.Spacer().Height(8)
					ui.Divider()
					ui.Row().FillWidth().PadY(4).Gap(4).Items(ui.Center).Children(func() {
						ui.Spacer()
						if blockIdx > 0 {
							if chromeIconButton(iconArrowUp, "上一块", "跳转到上一块 (⌘↑)", false,
								a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
								a.NavigateBlock(-1)
							}
						}
						if blockIdx+1 < len(a.index.Blocks) {
							if chromeIconButton(iconArrowDown, "下一块", "跳转到下一块 (⌘↓)", false,
								a.theme.MutedForeground, a.theme.Muted, a.theme.Border).Clicked() {
								a.NavigateBlock(1)
							}
						}
					})
				}
			})
		})
	})
}

func (a *App) renderMDHeading(node markdown.Node, hairline gfx.Color) {
	var size float32
	switch node.Level {
	case 1:
		size = 22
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
	// 检查是否含特殊样式，用紧凑行内 Row 呈现（短文字精排，长文自动折行兜底）。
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
					ui.Row().PadX(5).PadY(1).Radius(4).Background(a.theme.Muted).Children(func() {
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
			ui.Row().Width(float32(bmp.Width)+8).Pad(4).Radius(6).Background(a.theme.Card).Children(func() {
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

func (a *App) renderMDListItem(blockIdx int, node markdown.Node) {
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
		a.renderMDInlineSpans(node.Spans, 14)
	})
}

func (a *App) renderMDBlockquote(node markdown.Node) {
	ui.Row().FillWidth().Gap(10).Background(a.theme.Card).Radius(4).PadY(6).PadX(8).Children(func() {
		ui.Column().Width(3).FillHeight().Background(a.theme.Accent)
		ui.Wrap(node.Raw).FontSize(13).Color(a.theme.MutedForeground)
	})
}

func (a *App) renderMDCodeBlock(node markdown.Node) {
	ui.Column().FillWidth().Gap(4).Pad(10).Radius(6).Background(a.theme.Card).Children(func() {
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
