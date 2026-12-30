package vivaadapter

import (
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/langservice"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// ModalKind 描述当前打开的全局弹窗类型。
type ModalKind uint8

const (
	ModalNone ModalKind = iota
	ModalCommandPalette
	ModalBufferPicker
	ModalLanguagePicker
	ModalMoveBlock
	ModalNewFolder
	ModalRenameBuffer
	ModalRenameFolder
	ModalSettings
)

type paletteItem struct {
	actionID string
	title    string
	subtitle string
	shortcut string
	action   func()
}

// ActiveModal 返回当前打开的弹窗类型（供测试断言）。
func (a *App) ActiveModal() ModalKind { return a.activeModal }

// OpenModal 打开指定弹窗并清空搜索词与选中索引。
func (a *App) OpenModal(kind ModalKind) {
	a.activeModal = kind
	a.modalOpen = kind != ModalNone
	a.modalQuery = ""
	a.modalSelected = 0
	if kind == ModalRenameBuffer && a.workspace != nil {
		if active, ok := a.workspace.ActiveBuffer(); ok {
			a.modalTargetID = active.ID
			a.modalQuery = active.Title
		}
	}
	a.modalLastQuery = a.modalQuery
	a.modalScrollReveal = true
}

// OpenRenameBufferModal 打开重命名指定缓冲区的弹窗并预填标题。
func (a *App) OpenRenameBufferModal(bufferID string) {
	a.activeModal = ModalRenameBuffer
	a.modalOpen = true
	a.modalTargetID = bufferID
	a.modalSelected = 0
	a.modalQuery = ""
	if a.workspace != nil {
		if meta := a.workspace.BufferByID(bufferID); meta != nil {
			a.modalQuery = meta.Title
		}
	}
	a.modalLastQuery = a.modalQuery
	a.modalScrollReveal = false
}

// OpenRenameFolderModal 打开重命名指定文件夹的弹窗并预填名称。
func (a *App) OpenRenameFolderModal(folderID string) {
	a.activeModal = ModalRenameFolder
	a.modalOpen = true
	a.modalTargetID = folderID
	a.modalSelected = 0
	a.modalQuery = ""
	if a.workspace != nil {
		for _, f := range a.workspace.Index().Folders {
			if f.ID == folderID {
				a.modalQuery = f.Name
				break
			}
		}
	}
	a.modalLastQuery = a.modalQuery
	a.modalScrollReveal = false
}

// CloseModal 关闭当前弹窗。
func (a *App) CloseModal() {
	a.activeModal = ModalNone
	a.modalOpen = false
	a.modalQuery = ""
	a.modalLastQuery = ""
	a.modalTargetID = ""
	a.modalSelected = 0
	a.modalScrollReveal = false
	a.recordingBindingAction = ""
}

// SetModalQuery 设置弹窗筛选关键词（供测试驱动）。
// 在笔记选择器（⌘+P）中以 '>' 开头输入时自动切换至命令面板（对齐 Heynote 官方文档）。
func (a *App) SetModalQuery(q string) {
	if a.activeModal == ModalBufferPicker && strings.HasPrefix(q, ">") {
		a.activeModal = ModalCommandPalette
		a.modalQuery = strings.TrimLeft(strings.TrimPrefix(q, ">"), " ")
		a.modalLastQuery = a.modalQuery
		a.modalSelected = 0
		a.modalScrollReveal = true
		return
	}
	a.modalQuery = q
	a.modalLastQuery = a.modalQuery
	a.modalSelected = 0
	a.modalScrollReveal = true
}

func (a *App) commandPaletteItems() []paletteItem {
	cmd := func(actionID string) paletteItem {
		id := actionID
		spec, _ := keyBindingSpecByID(id)
		return paletteItem{
			actionID: id,
			title:    a.T(spec.Title),
			shortcut: a.KeyBindingDisplay(id),
			action:   func() { a.executeKeyBindingAction(id) },
		}
	}
	return []paletteItem{
		cmd(ActionBlockAfter),
		cmd(ActionBlockBefore),
		cmd(ActionBlockEnd),
		cmd(ActionBlockStart),
		cmd(ActionBlockSplit),
		cmd(ActionDupBlock),
		cmd(ActionMoveBlockUp),
		cmd(ActionMoveBlockDown),
		cmd(ActionClearBlock),
		cmd(ActionCopyBlock),
		cmd(ActionLanguagePicker),
		cmd(ActionDetectLang),
		cmd(ActionFormatBlock),
		cmd(ActionMinifyJSON),
		cmd(ActionToggleCheckbox),
		cmd(ActionToggleComment),
		cmd(ActionToggleBlockComment),
		cmd(ActionInsertDateTime),
		cmd(ActionMoveLineUp),
		cmd(ActionMoveLineDown),
		cmd(ActionDupLineUp),
		cmd(ActionDupLineDown),
		cmd(ActionDeleteLine),
		cmd(ActionSortAsc),
		cmd(ActionSortDesc),
		cmd(ActionDedupLines),
		cmd(ActionReverseLines),
		cmd(ActionRemoveEmptyLines),
		cmd(ActionTrimLines),
		cmd(ActionJoinLines),
		cmd(ActionCycleCase),
		cmd(ActionBase64Encode),
		cmd(ActionBase64Decode),
		cmd(ActionURLEncode),
		cmd(ActionURLDecode),
		cmd(ActionPasteImage),
		cmd(ActionZoomImgIn),
		cmd(ActionZoomImgOut),
		cmd(ActionCopyImage),
		cmd(ActionBlockDelete),
		cmd(ActionBlockNext),
		cmd(ActionBlockPrev),
		cmd(ActionNewBuffer),
		cmd(ActionBufferPicker),
		cmd(ActionMoveBlock),
		cmd(ActionCloseTab),
		cmd(ActionReopenTab),
		cmd(ActionNextTab),
		cmd(ActionPrevTab),
		cmd(ActionGlobalSearch),
		cmd(ActionFind),
		cmd(ActionFindNext),
		cmd(ActionFindPrev),
		cmd(ActionReplace),
		cmd(ActionNewFolder),
		cmd(ActionRenameBuffer),
		cmd(ActionSelectAll),
		cmd(ActionSelectNextMatch),
		cmd(ActionSelectAllMatches),
		cmd(ActionSplitLineCursors),
		cmd(ActionCursorAbove),
		cmd(ActionCursorBelow),
		cmd(ActionZoomIn),
		cmd(ActionZoomOut),
		cmd(ActionZoomReset),
		cmd(ActionTogglePin),
		cmd(ActionSettings),
		cmd(ActionThemeSystem),
		cmd(ActionToggleTheme),
		cmd(ActionBufferExplorer),
		cmd(ActionToggleSidebar),
		cmd(ActionSaveNow),
	}
}

func (a *App) currentModalItems() []paletteItem {
	q := strings.ToLower(strings.TrimSpace(a.modalQuery))
	match := func(fields ...string) bool {
		if q == "" {
			return true
		}
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), q) {
				return true
			}
		}
		return false
	}

	var out []paletteItem
	switch a.activeModal {
	case ModalCommandPalette:
		for _, it := range a.commandPaletteItems() {
			if match(it.title, it.shortcut) {
				out = append(out, it)
			}
		}

	case ModalLanguagePicker:
		curLang := ""
		if a.index != nil && a.activeBlock >= 0 && a.activeBlock < len(a.index.Blocks) {
			curLang = a.index.Blocks[a.activeBlock].Language
		}
		for _, lang := range blockengine.SupportedLanguages {
			l := lang
			if !langservice.MatchesQuery(l, a.modalQuery) {
				continue
			}
			name := langservice.DisplayName(l)
			sub := l
			if l == curLang {
				sub = l + a.T("modal.current_suffix")
			}
			out = append(out, paletteItem{
				title:    name,
				subtitle: sub,
				action: func() {
					a.ChangeActiveBlockLanguage(l)
				},
			})
		}

	case ModalBufferPicker:
		if a.workspace != nil {
			for _, buf := range a.workspace.Index().Buffers {
				b := buf
				folderName := a.T("common.root")
				for _, f := range a.workspace.Index().Folders {
					if f.ID == b.FolderID {
						folderName = f.Name
						break
					}
				}
				if match(b.Title, folderName) {
					out = append(out, paletteItem{
						title:    b.Title,
						subtitle: folderName,
						action: func() {
							a.SwitchBuffer(b.ID)
						},
					})
				}
			}
			if trimmed := strings.TrimSpace(a.modalQuery); trimmed != "" {
				out = append(out, paletteItem{
					title:    a.Tf("modal.new_buf_create", trimmed),
					subtitle: a.T("modal.new_buf_create_sub"),
					action:   func() { a.CreateBuffer(trimmed) },
				})
			}
		}

	case ModalMoveBlock:
		if a.workspace != nil {
			activeID := a.workspace.Index().ActiveBufferID
			for _, buf := range a.workspace.Index().Buffers {
				if buf.ID == activeID {
					continue
				}
				b := buf
				if match(b.Title) {
					out = append(out, paletteItem{
						title:    b.Title,
						subtitle: a.T("modal.move_here_sub"),
						action:   func() { a.MoveActiveBlockToBuffer(b.ID) },
					})
				}
			}
			newTitle := strings.TrimSpace(a.modalQuery)
			if newTitle == "" {
				newTitle = a.Tf("modal.new_note_default", len(a.workspace.Index().Buffers)+1)
			}
			out = append(out, paletteItem{
				title:    a.Tf("modal.move_new_title", newTitle),
				subtitle: a.T("modal.move_new_sub"),
				action:   func() { a.MoveActiveBlockToNewBuffer(newTitle) },
			})
		}
	}
	return out
}

func (a *App) handleModalKey(event gfx.KeyEvent) bool {
	if a.activeModal == ModalNone || event.Release {
		return false
	}
	switch event.Key {
	case gfx.KeyEscape:
		a.CloseModal()
		return true
	case gfx.KeyDown:
		items := a.currentModalItems()
		if len(items) > 0 {
			a.modalSelected = (a.modalSelected + 1) % len(items)
			a.modalScrollReveal = true
		}
		return true
	case gfx.KeyUp:
		items := a.currentModalItems()
		if len(items) > 0 {
			a.modalSelected = (a.modalSelected - 1 + len(items)) % len(items)
			a.modalScrollReveal = true
		}
		return true
	case gfx.KeyPageDown:
		items := a.currentModalItems()
		if len(items) > 0 {
			a.modalSelected = min(len(items)-1, a.modalSelected+8)
			a.modalScrollReveal = true
		}
		return true
	case gfx.KeyPageUp:
		items := a.currentModalItems()
		if len(items) > 0 {
			a.modalSelected = max(0, a.modalSelected-8)
			a.modalScrollReveal = true
		}
		return true
	case gfx.KeyEnter:
		return a.ConfirmModal()
	}
	return false
}

// ConfirmModal 执行当前弹窗选中项或确认文本输入。
func (a *App) ConfirmModal() bool {
	switch a.activeModal {
	case ModalNewFolder:
		name := strings.TrimSpace(a.modalQuery)
		a.CloseModal()
		if name != "" {
			a.CreateFolder(name)
		}
		return true
	case ModalRenameBuffer:
		title := strings.TrimSpace(a.modalQuery)
		targetID := a.modalTargetID
		a.CloseModal()
		if title != "" && a.workspace != nil {
			if targetID != "" {
				a.RenameBufferByID(targetID, title)
			} else {
				a.RenameActiveBuffer(title)
			}
		}
		return true
	case ModalRenameFolder:
		name := strings.TrimSpace(a.modalQuery)
		targetID := a.modalTargetID
		a.CloseModal()
		if name != "" && targetID != "" && a.workspace != nil {
			a.RenameFolderByID(targetID, name)
		}
		return true
	default:
		items := a.currentModalItems()
		if len(items) == 0 {
			return false
		}
		idx := max(0, min(a.modalSelected, len(items)-1))
		action := items[idx].action
		a.CloseModal()
		if action != nil {
			action()
		}
		return true
	}
}

func (a *App) modalFooterSummary(shown int, scrollable bool) string {
	hasQuery := strings.TrimSpace(a.modalQuery) != ""
	switch a.activeModal {
	case ModalLanguagePicker:
		total := len(blockengine.SupportedLanguages)
		if !hasQuery {
			if scrollable {
				return a.Tf("modal.sum_lang_scroll", total)
			}
			return a.Tf("modal.sum_lang", total)
		}
		return a.Tf("modal.sum_lang_match", shown, total)
	case ModalCommandPalette:
		total := len(a.commandPaletteItems())
		if !hasQuery {
			if scrollable {
				return a.Tf("modal.sum_cmd_scroll", total)
			}
			return a.Tf("modal.sum_cmd", total)
		}
		return a.Tf("modal.sum_cmd_match", shown, total)
	default:
		if scrollable {
			return a.Tf("modal.sum_item_scroll", shown)
		}
		return a.Tf("modal.sum_item", shown)
	}
}

func (a *App) renderActiveModal() {
	if a.activeModal == ModalNone {
		return
	}
	var title, placeholder string
	switch a.activeModal {
	case ModalCommandPalette:
		title = a.T("modal.command_palette")
		placeholder = a.T("modal.command_palette_ph")
	case ModalBufferPicker:
		title = a.T("modal.buffer_picker")
		placeholder = a.T("modal.buffer_picker_ph")
	case ModalLanguagePicker:
		title = a.T("modal.language_picker")
		placeholder = a.T("modal.language_picker_ph")
	case ModalMoveBlock:
		title = a.T("modal.move_block")
		placeholder = a.T("modal.move_block_ph")
	case ModalNewFolder:
		title = a.T("modal.new_folder")
		placeholder = a.T("modal.new_folder_ph")
	case ModalRenameBuffer:
		title = a.T("modal.rename_buffer")
		placeholder = a.T("modal.rename_buffer_ph")
	case ModalRenameFolder:
		title = a.T("modal.rename_folder")
		placeholder = a.T("modal.rename_folder_ph")
	case ModalSettings:
		title = a.T("settings.title")
	}

	if a.activeModal == ModalSettings {
		a.renderSettingsModal()
		return
	}

	isInputOnly := a.activeModal == ModalNewFolder || a.activeModal == ModalRenameBuffer || a.activeModal == ModalRenameFolder
	const (
		modalListBorder    float32 = 1
		modalRowHeight     float32 = 32
		modalRowGap        float32 = 2
		modalRowStride     float32 = modalRowHeight + modalRowGap
		modalListPadY      float32 = 4
		modalListMaxHeight float32 = 328 // 328 - 2(border) - 8(pad) = 318px 可视区：完整显示 9 行（306px）并露出第 10 行一截提示可滚动
	)
	listBg := a.theme.Background

	closed := ui.Modal(&a.modalOpen, title, ui.ModalSpec{Width: 480}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			ui.TextField(&a.modalQuery, title, placeholder).FillWidth()
			if a.activeModal == ModalBufferPicker && strings.HasPrefix(a.modalQuery, ">") {
				a.SetModalQuery(a.modalQuery)
			}
			if a.modalQuery != a.modalLastQuery {
				a.modalLastQuery = a.modalQuery
				a.modalSelected = 0
				a.modalScrollReveal = true
			}
			if isInputOnly {
				return
			}
			items := a.currentModalItems()
			if len(items) == 0 {
				ui.Row().FillWidth().Height(72).Radius(6).
					Background(listBg).Border(1, a.theme.Border).
					Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text(a.T("common.empty")).FontSize(12).Muted()
				})
				return
			}
			if a.modalSelected >= len(items) {
				a.modalSelected = len(items) - 1
			}
			naturalHeight := float32(len(items))*modalRowStride - modalRowGap + modalListPadY*2 + modalListBorder*2
			scrollable := naturalHeight > modalListMaxHeight
			listHeight := min(naturalHeight, modalListMaxHeight)

			scrollArea := ui.Scroll().
				Height(listHeight).
				FillWidth().
				AlwaysScrollbars().
				ScrollbarSize(8).
				Bars(components.ScrollBarStyle{Inset: 3, MinThumb: 32}).
				Background(listBg).
				Border(modalListBorder, a.theme.Border).
				Radius(6)
			if a.modalScrollReveal {
				a.modalScrollReveal = false
				st := scrollArea.ScrollState()
				itemTop := modalListPadY + float32(a.modalSelected)*modalRowStride
				itemBottom := itemTop + modalRowHeight
				viewH := listHeight
				if st.Viewport > 0 {
					viewH = st.Viewport
				}
				if itemTop < st.Offset {
					st.ScrollTo(max(0, itemTop-modalListPadY))
				} else if itemBottom > st.Offset+viewH {
					st.ScrollTo(itemBottom + modalListPadY - viewH)
				}
			}

			rightPad := float32(4)
			if scrollable {
				rightPad = 14
			}
			scrollArea.Children(func() {
				ui.Column().FillWidth().
					PadTop(modalListPadY).PadBottom(modalListPadY).
					PadLeft(4).PadRight(rightPad).
					Gap(modalRowGap).Children(func() {
					activeBg, activeBorder, activeFg := activeSidebarRowColors(a.darkTheme)
					hoverBg := modalRowHoverColor(a.darkTheme)
					for i, item := range items {
						idx := i
						it := item
						ui.KeyInt(idx)
						row := ui.Row().FillWidth().Height(modalRowHeight).PadX(10).Gap(8).Radius(5).Items(ui.Center)
						fg := a.theme.Foreground
						if idx == a.modalSelected {
							row = row.Background(activeBg).Border(1, activeBorder)
							fg = activeFg
						} else {
							row = row.Hover(ui.Look{}.Background(hoverBg))
						}
						row = row.Hit(ui.ID(), it.title)
						if row.Clicked() {
							a.CloseModal()
							if it.action != nil {
								it.action()
							}
						}
						row.Children(func() {
							ui.Text(it.title).FontSize(13).Color(fg)
							if it.subtitle != "" {
								ui.Text(it.subtitle).FontSize(11).Muted()
							}
							ui.Spacer()
							if it.shortcut != "" {
								ui.Row().PadX(6).PadY(2).Radius(4).Background(a.theme.Card).Border(1, a.theme.Border).Children(func() {
									ui.Text(it.shortcut).FontSize(10).Mono().Muted()
								})
							}
						})
					}
				})
			})
		})
	}, func() {
		if isInputOnly {
			if ui.Button(a.T("common.cancel")).Small().Ghost().Clicked() {
				a.CloseModal()
			}
			if ui.Button(a.T("common.ok")).Small().Clicked() {
				a.ConfirmModal()
			}
			return
		}
		shown := len(a.currentModalItems())
		naturalH := float32(shown)*modalRowStride - modalRowGap + modalListPadY*2 + modalListBorder*2
		scrollable := shown > 0 && naturalH > modalListMaxHeight
		ui.Row().Grow(1).FillWidth().Items(ui.Center).Gap(8).Children(func() {
			ui.Text(a.modalFooterSummary(shown, scrollable)).FontSize(11).Muted()
			ui.Spacer()
			ui.Text(a.T("modal.footer_hints")).FontSize(11).Muted()
		})
	})
	if closed || !a.modalOpen {
		a.CloseModal()
	}
}
