package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text/find"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/codeeditor"
	"github.com/vivaui/viva/window"
)

// 查找/替换浮动卡片内部稳定控件 ID（映射至 findCanvas.Parts()）。
const (
	findPartQuery = iota
	findPartReplace
	findPartToggleReplace
	findPartScope
	findPartCase
	findPartWholeWord
	findPartRegexp
	findPartPrev
	findPartNext
	findPartClose
	findPartReplaceOne
	findPartReplaceAll
)

const (
	findCardPadX       = float32(6)
	findCardPadY       = float32(8)
	findCardRowH       = float32(30)
	findCardRowGap     = float32(4)
	findCardToggleW    = float32(22)
	findCardGap        = float32(6)
	findCardActionBtn  = float32(24)
	findCardActionGap  = float32(4)
	findCardRightColW  = findCardActionBtn*3 + findCardActionGap*2 // 80px: ↑ ↓ ×
	findCardInlineBtn  = float32(22)
	findCardInlineGap  = float32(2)
	findCardInlinePadR = float32(4)
)

// FindOverlayHeight 返回当前查找/替换卡片的总高度（单行 46px / 双行 80px）。
func (a *App) FindOverlayHeight() float32 {
	if a.findReplacing {
		return findCardPadY*2 + findCardRowH*2 + findCardRowGap
	}
	return findCardPadY*2 + findCardRowH
}

// FindInputRects 返回最近一帧渲染的 Find 与 Replace 输入框矩形（供测试断言严格左对齐同宽）。
func (a *App) FindInputRects() (findRect, replaceRect gfx.Rect) {
	return a.lastFindRect, a.lastReplaceRect
}

func (a *App) initFindCanvas() {
	a.findCanvas.Role = gfx.RoleGroup
	a.findCanvas.Draw = a.drawFindOverlay
	a.findCanvas.Key = a.onFindOverlayKey
	a.findCanvas.Pointer = a.onFindOverlayPointer
	a.findCanvas.Text = a.onFindOverlayText
}

// renderFloatingFindOverlay 在编辑区右上角挂载 1:1 复刻 VS Code / 参考截图样式的查找替换卡片。
func (a *App) renderFloatingFindOverlay() {
	baseRect := a.editorPaneRect
	if baseRect.Width <= 0 || baseRect.Height <= 0 {
		baseRect = gfx.Rect{X: 216, Y: 37, Width: 944, Height: 677}
	}
	cardW := min(float32(436), max(float32(320), baseRect.Width-24))
	cardH := a.FindOverlayHeight()
	bounds := gfx.Rect{
		X:      baseRect.X + baseRect.Width - cardW - 14,
		Y:      baseRect.Y + 4,
		Width:  cardW,
		Height: cardH,
	}
	ui.Overlay(ui.OverlaySpec{Band: ui.LayerPaneChrome, Bounds: bounds}).Children(func() {
		codeeditor.CanvasView("FindOverlay", &a.findCanvas).Fill()
	})
}

func (a *App) drawFindOverlay(d *ui.DrawContext) {
	if d.Canvas == nil || d.Rect.Width <= 0 || d.Rect.Height <= 0 {
		return
	}
	canvas := d.Canvas
	theme := *d.Theme
	bounds := d.Rect
	parts := a.findCanvas.Parts()

	queryID := parts.At(findPartQuery)
	replaceID := parts.At(findPartReplace)
	toggleID := parts.At(findPartToggleReplace)
	scopeID := parts.At(findPartScope)
	caseID := parts.At(findPartCase)
	wordID := parts.At(findPartWholeWord)
	regexID := parts.At(findPartRegexp)
	prevID := parts.At(findPartPrev)
	nextID := parts.At(findPartNext)
	closeID := parts.At(findPartClose)
	replOneID := parts.At(findPartReplaceOne)
	replAllID := parts.At(findPartReplaceAll)

	if a.focusFindPending && !queryID.IsZero() {
		a.focusFindPending = false
		canvas.RequestFocusOnce(queryID)
	}

	// 外壳：柔和浅灰/深松灰底 + 阴影 + 1px 细腻边框
	cardBg := sidebarSurfaceColor(a.darkTheme)
	if !a.darkTheme {
		cardBg = gfx.RGB(240, 243, 241)
	} else {
		cardBg = gfx.RGB(29, 36, 32)
	}
	canvas.Elevate(bounds, 6, gfx.ShadowMD)
	canvas.RoundedBorder(bounds, 6, 1, theme.Border, cardBg)

	// 左侧展开/收起箭头列（垂直居中于整个卡片）
	toggleRect := gfx.Rect{
		X:      bounds.X + findCardPadX,
		Y:      bounds.Y + (bounds.Height-findCardActionBtn)/2,
		Width:  findCardToggleW,
		Height: findCardActionBtn,
	}
	a.drawFindActionIcon(canvas, toggleID, toggleRect,
		map[bool]gfx.Icon{true: iconChevronDown, false: iconChevronRight}[a.findReplacing],
		a.T("find.toggle_replace"), true)

	// 中间对齐输入框列（Find 与 Replace 严格同 X、同宽 inputW）
	inputX := toggleRect.X + toggleRect.Width + findCardGap
	rightColX := bounds.X + bounds.Width - findCardPadX - findCardRightColW
	inputW := max(float32(120), rightColX-findCardGap-inputX)

	findRect := gfx.Rect{X: inputX, Y: bounds.Y + findCardPadY, Width: inputW, Height: findCardRowH}
	a.lastFindRect = findRect

	findFocused := canvas.Focused() == queryID
	findBorderCol := theme.Input
	findBorderW := float32(1)
	if a.findErr != nil {
		findBorderCol = theme.Danger
		findBorderW = 1.5
	} else if findFocused {
		findBorderCol = theme.Accent
		findBorderW = 2
	}
	canvas.RoundedBorder(findRect, 5, findBorderW, findBorderCol, theme.Background)

	// Find 输入框内部右侧 4 个紧凑行内开关：查找范围 | Aa | ab | .*
	inlineTotalW := findCardInlineBtn*4 + findCardInlineGap*3 + findCardInlinePadR
	inlineX := findRect.X + findRect.Width - inlineTotalW
	inlineY := findRect.Y + (findRect.Height-findCardInlineBtn)/2

	scopeRect := gfx.Rect{X: inlineX, Y: inlineY, Width: findCardInlineBtn, Height: findCardInlineBtn}
	caseRect := gfx.Rect{X: scopeRect.X + findCardInlineBtn + findCardInlineGap, Y: inlineY, Width: findCardInlineBtn, Height: findCardInlineBtn}
	wordRect := gfx.Rect{X: caseRect.X + findCardInlineBtn + findCardInlineGap, Y: inlineY, Width: findCardInlineBtn, Height: findCardInlineBtn}
	regexRect := gfx.Rect{X: wordRect.X + findCardInlineBtn + findCardInlineGap, Y: inlineY, Width: findCardInlineBtn, Height: findCardInlineBtn}

	// 可选极简计数（仅在有查询词且剩余宽度充足时显示在开关左侧）
	countReserved := float32(0)
	var countText string
	var countColor gfx.Color
	if !a.findSession.Empty() && inputW >= 245 {
		sel := a.doc.Selection()
		cur := find.Index(a.findMatches, a.doc.ByteOffset(sel.Start), a.doc.ByteOffset(sel.End)) + 1
		total := len(a.findMatches)
		switch {
		case a.findErr != nil:
			countText = "!"
			countColor = theme.Danger
		case total == 0:
			countText = "0/0"
			countColor = theme.Danger
		default:
			countText = fmt.Sprintf("%d/%d", cur, total)
			if a.findTruncated {
				countText += "+"
			}
			countColor = theme.MutedForeground
		}
		cs := gfx.TextStyle{Size: 10.5, Color: countColor}
		cw := canvas.TextWidthStyle(countText, cs)
		countReserved = cw + 6
		countRect := gfx.Rect{
			X:      inlineX - countReserved,
			Y:      findRect.Y,
			Width:  cw + 2,
			Height: findRect.Height,
		}
		canvas.LabelAligned(countText, countRect, cs, gfx.AlignRight)
	}

	// Find 文本输入内容（严格止于计数和 4 个行内开关之前）
	findContentW := max(float32(48), inlineX-countReserved-(findRect.X+8)-2)
	findContent := gfx.Rect{
		X:      findRect.X + 8,
		Y:      findRect.Y,
		Width:  findContentW,
		Height: findRect.Height,
	}
	qVal := a.findSession.Query.String()
	qSel := a.findSession.Query.Selection()
	qSnap := components.InputSnapshot{
		ID:             queryID,
		Label:          a.T("find.label"),
		Value:          qVal,
		Placeholder:    a.T("find.placeholder"),
		Focused:        findFocused,
		HideEditorText: true,
		ShowCaret:      findFocused,
		Caret:          a.findSession.Query.ByteOffset(a.findSession.Query.Caret()),
		SelectionStart: a.findSession.Query.ByteOffset(qSel.Start),
		SelectionEnd:   a.findSession.Query.ByteOffset(qSel.End),
	}
	if comp, ok := a.findSession.Query.Composition(); ok {
		qSnap.CompositionStart = a.findSession.Query.ByteOffset(comp.Start)
		qSnap.CompositionEnd = a.findSession.Query.ByteOffset(comp.End)
	}
	components.PaintInputContent(canvas, theme, findRect, findContent, qSnap)

	// 绘制 4 个行内开关（1:1 复刻截图风格：激活态淡松绿底 + 1px 松绿描边）
	a.drawFindInlineIconToggle(canvas, theme, scopeID, scopeRect, iconScopeBlock,
		a.findScope == FindScopeCurrentBlock, a.T("find.scope_tip"))
	a.drawFindInlineTextToggle(canvas, theme, caseID, caseRect, "Aa",
		a.findSession.Options.CaseSensitive, a.T("find.case_tip"))
	a.drawFindInlineIconToggle(canvas, theme, wordID, wordRect, iconWholeWord,
		a.findSession.Options.WholeWord, a.T("find.word_tip"))
	a.drawFindInlineIconToggle(canvas, theme, regexID, regexRect, iconRegexp,
		a.findSession.Options.Regexp, a.T("find.regex_tip"))

	// 右侧第 1 行操作按钮：↑ ↓ ×
	row1BtnY := findRect.Y + (findRect.Height-findCardActionBtn)/2
	hasMatches := len(a.findMatches) > 0
	prevRect := gfx.Rect{X: rightColX, Y: row1BtnY, Width: findCardActionBtn, Height: findCardActionBtn}
	nextRect := gfx.Rect{X: prevRect.X + findCardActionBtn + findCardActionGap, Y: row1BtnY, Width: findCardActionBtn, Height: findCardActionBtn}
	closeRect := gfx.Rect{X: nextRect.X + findCardActionBtn + findCardActionGap, Y: row1BtnY, Width: findCardActionBtn, Height: findCardActionBtn}
	a.drawFindActionIcon(canvas, prevID, prevRect, iconArrowUp, a.T("find.prev_tip"), hasMatches)
	a.drawFindActionIcon(canvas, nextID, nextRect, iconArrowDown, a.T("find.next_tip"), hasMatches)
	a.drawFindActionIcon(canvas, closeID, closeRect, iconClose, a.T("find.close_tip"), true)

	// 第 2 行：Replace 输入框（与 Find 严格左对齐、同宽）+ 右侧 Replace One / All 图标
	if a.findReplacing {
		replRect := gfx.Rect{X: inputX, Y: findRect.Y + findCardRowH + findCardRowGap, Width: inputW, Height: findCardRowH}
		a.lastReplaceRect = replRect

		replFocused := canvas.Focused() == replaceID
		replBorderCol := theme.Input
		replBorderW := float32(1)
		if replFocused {
			replBorderCol = theme.Accent
			replBorderW = 2
		}
		canvas.RoundedBorder(replRect, 5, replBorderW, replBorderCol, theme.Background)

		replContent := gfx.Rect{
			X:      replRect.X + 8,
			Y:      replRect.Y,
			Width:  max(float32(48), replRect.Width-16),
			Height: replRect.Height,
		}
		rVal := a.findSession.Replacement.String()
		rSel := a.findSession.Replacement.Selection()
		rSnap := components.InputSnapshot{
			ID:             replaceID,
			Label:          a.T("replace.label"),
			Value:          rVal,
			Placeholder:    a.T("replace.placeholder"),
			Focused:        replFocused,
			HideEditorText: true,
			ShowCaret:      replFocused,
			Caret:          a.findSession.Replacement.ByteOffset(a.findSession.Replacement.Caret()),
			SelectionStart: a.findSession.Replacement.ByteOffset(rSel.Start),
			SelectionEnd:   a.findSession.Replacement.ByteOffset(rSel.End),
		}
		if comp, ok := a.findSession.Replacement.Composition(); ok {
			rSnap.CompositionStart = a.findSession.Replacement.ByteOffset(comp.Start)
			rSnap.CompositionEnd = a.findSession.Replacement.ByteOffset(comp.End)
		}
		components.PaintInputContent(canvas, theme, replRect, replContent, rSnap)

		row2BtnY := replRect.Y + (replRect.Height-findCardActionBtn)/2
		r1Rect := gfx.Rect{X: rightColX, Y: row2BtnY, Width: findCardActionBtn, Height: findCardActionBtn}
		r2Rect := gfx.Rect{X: r1Rect.X + findCardActionBtn + findCardActionGap, Y: row2BtnY, Width: findCardActionBtn, Height: findCardActionBtn}
		a.drawFindActionIcon(canvas, replOneID, r1Rect, iconReplaceOne, a.T("find.replace_one_tip"), hasMatches)
		a.drawFindActionIcon(canvas, replAllID, r2Rect, iconReplaceAll, a.T("find.replace_all_tip"), hasMatches)
	} else {
		a.lastReplaceRect = gfx.Rect{}
	}
}

func (a *App) drawFindInlineIconToggle(canvas *gfx.Canvas, theme gfx.Theme, id gfx.ID, rect gfx.Rect, icon gfx.Icon, active bool, label string) {
	st := canvas.StateOf(id)
	fg := theme.MutedForeground
	if active {
		activeBg, activeBorder, _ := activeSidebarRowColors(a.darkTheme)
		canvas.RoundedBorder(rect, 3, 1, activeBorder, activeBg)
		fg = theme.Foreground
	} else if st.Hovered || st.Pressed {
		canvas.Rounded(rect, 3, theme.Hover)
		fg = theme.Foreground
	}
	iconRect := gfx.Rect{X: rect.X + 4, Y: rect.Y + 4, Width: 14, Height: 14}
	canvas.DrawIcon(icon, iconRect, fg)
	if !id.IsZero() {
		canvas.HitWithOptions(id, rect, label, gfx.HitOptions{
			Role:      gfx.RoleButton,
			Cursor:    gfx.PointerCursorHand,
			SkipFocus: true,
		})
	}
}

func (a *App) drawFindInlineTextToggle(canvas *gfx.Canvas, theme gfx.Theme, id gfx.ID, rect gfx.Rect, text string, active bool, label string) {
	st := canvas.StateOf(id)
	fg := theme.MutedForeground
	if active {
		activeBg, activeBorder, _ := activeSidebarRowColors(a.darkTheme)
		canvas.RoundedBorder(rect, 3, 1, activeBorder, activeBg)
		fg = theme.Foreground
	} else if st.Hovered || st.Pressed {
		canvas.Rounded(rect, 3, theme.Hover)
		fg = theme.Foreground
	}
	canvas.LabelCenter(text, rect, gfx.TextStyle{
		Size:   11,
		Weight: gfx.WeightMedium,
		Color:  fg,
	})
	if !id.IsZero() {
		canvas.HitWithOptions(id, rect, label, gfx.HitOptions{
			Role:      gfx.RoleButton,
			Cursor:    gfx.PointerCursorHand,
			SkipFocus: true,
		})
	}
}

func (a *App) drawFindActionIcon(canvas *gfx.Canvas, id gfx.ID, rect gfx.Rect, icon gfx.Icon, label string, enabled bool) {
	st := canvas.StateOf(id)
	fg := a.theme.Foreground
	if !enabled {
		fg = a.theme.MutedForeground
		fg.Alpha *= 0.45
	} else if st.Hovered || st.Pressed {
		canvas.Rounded(rect, 4, a.theme.Hover)
	}
	iconRect := gfx.Rect{X: rect.X + 4, Y: rect.Y + 4, Width: 16, Height: 16}
	canvas.DrawIcon(icon, iconRect, fg)
	if !id.IsZero() {
		canvas.HitWithOptions(id, rect, label, gfx.HitOptions{
			Role:      gfx.RoleButton,
			Cursor:    gfx.PointerCursorHand,
			Disabled:  !enabled,
			SkipFocus: true,
		})
	}
}

func (a *App) onFindOverlayText(ctx window.TextInputContext) *window.TextInput {
	parts := a.findCanvas.Parts()
	if ctx.ID == parts.At(findPartReplace) {
		return &window.TextInput{Editor: &a.findSession.Replacement}
	}
	return &window.TextInput{Editor: &a.findSession.Query}
}

func (a *App) onFindOverlayKey(event gfx.KeyEvent) gfx.EventResult {
	if event.Release {
		return gfx.EventResult{}
	}
	// 放行 Alt+B 切换当前块/跨块作用域
	if event.Modifiers&gfx.ModifierAlt != 0 && event.Modifiers&(gfx.ModifierMeta|gfx.ModifierControl) == 0 &&
		(strings.ToLower(event.Text) == "b" || event.Text == "∫") {
		if a.findScope == FindScopeCurrentBlock {
			a.SetFindScope(FindScopeAllBlocks)
		} else {
			a.SetFindScope(FindScopeCurrentBlock)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	switch event.Key {
	case gfx.KeyEscape:
		a.showFind = false
		a.focusEditorPending = true
		a.syncDocumentState()
		return gfx.EventResult{Handled: true, Repaint: true}
	case gfx.KeyEnter:
		if event.Modifiers&gfx.ModifierShift != 0 {
			a.findStep(false)
		} else {
			a.findStep(true)
		}
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

func (a *App) onFindOverlayPointer(event gfx.PointerEvent) gfx.EventResult {
	if event.Kind != gfx.PointerDown || event.Button != gfx.PointerButtonPrimary {
		return gfx.EventResult{}
	}
	parts := a.findCanvas.Parts()
	switch event.Target {
	case parts.At(findPartToggleReplace):
		a.findReplacing = !a.findReplacing
	case parts.At(findPartScope):
		if a.findScope == FindScopeCurrentBlock {
			a.findScope = FindScopeAllBlocks
		} else {
			a.findScope = FindScopeCurrentBlock
		}
	case parts.At(findPartCase):
		a.findSession.Options.CaseSensitive = !a.findSession.Options.CaseSensitive
	case parts.At(findPartWholeWord):
		a.findSession.Options.WholeWord = !a.findSession.Options.WholeWord
	case parts.At(findPartRegexp):
		a.findSession.Options.Regexp = !a.findSession.Options.Regexp
	case parts.At(findPartPrev):
		a.findStep(false)
	case parts.At(findPartNext):
		a.findStep(true)
	case parts.At(findPartClose):
		a.showFind = false
		a.focusEditorPending = true
	case parts.At(findPartReplaceOne):
		a.findReplaceCurrent()
	case parts.At(findPartReplaceAll):
		if count := a.findReplaceAll(); count > 0 {
			a.statusNotice = a.T("find.replaced_all")
		}
	default:
		return gfx.EventResult{}
	}
	a.syncFindState()
	return gfx.EventResult{Handled: true, Repaint: true}
}
