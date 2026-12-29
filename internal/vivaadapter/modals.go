package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/langservice"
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
)

type paletteItem struct {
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
}

// CloseModal 关闭当前弹窗。
func (a *App) CloseModal() {
	a.activeModal = ModalNone
	a.modalOpen = false
	a.modalQuery = ""
	a.modalTargetID = ""
	a.modalSelected = 0
}

// SetModalQuery 设置弹窗筛选关键词（供测试驱动）。
func (a *App) SetModalQuery(q string) {
	a.modalQuery = q
	a.modalSelected = 0
}

func (a *App) commandPaletteItems() []paletteItem {
	return []paletteItem{
		{title: "在当前块下方添加新块", shortcut: "⌘+Enter", action: func() { a.CreateBlockAfterActive(blockengine.DefaultLanguage) }},
		{title: "在当前块上方添加新块", shortcut: "⌥+Enter", action: func() { a.CreateBlockBeforeActive(blockengine.DefaultLanguage) }},
		{title: "在缓冲区末尾添加新块", shortcut: "⌘+⇧+Enter", action: func() { a.CreateBlockAtEnd(blockengine.DefaultLanguage) }},
		{title: "在缓冲区开头添加新块", shortcut: "⌥+⇧+Enter", action: func() { a.CreateBlockAtStart(blockengine.DefaultLanguage) }},
		{title: "在光标位置拆分当前块", shortcut: "⌘+⌥+Enter", action: func() { a.SplitActiveBlockAtCaret() }},
		{title: "更改块语言", shortcut: "⌘+L", action: func() { a.OpenModal(ModalLanguagePicker) }},
		{title: "自动检测当前块语言", action: func() { a.DetectActiveBlockLanguage() }},
		{title: "格式化当前块", shortcut: "⌥+⇧+F", action: func() { a.FormatActiveBlock() }},
		{title: "切换 Markdown 渲染 / 源码", shortcut: "⌘+E", action: func() { a.ToggleMarkdownMode() }},
		{title: "粘贴图片或图文混合内容", action: func() {
			clip, _ := a.clipboardRead.Text()
			if !a.PasteImageOrMixed(clip) {
				a.statusNotice = "剪贴板中未检测到图片"
			}
		}},
		{title: "删除当前块", shortcut: "⌘+⇧+⌫", action: func() { a.DeleteActiveBlock() }},
		{title: "跳转到下一个块", shortcut: "⌘+↓", action: func() { a.NavigateBlock(1) }},
		{title: "跳转到上一个块", shortcut: "⌘+↑", action: func() { a.NavigateBlock(-1) }},
		{title: "创建新的笔记缓冲区", shortcut: "⌘+N", action: func() { a.CreateBuffer("") }},
		{title: "打开笔记选择器", shortcut: "⌘+P", action: func() { a.OpenModal(ModalBufferPicker) }},
		{title: "将当前块移动到另一个（或新）缓冲区", shortcut: "⌘+S", action: func() { a.OpenModal(ModalMoveBlock) }},
		{title: "新建文件夹", action: func() { a.OpenModal(ModalNewFolder) }},
		{title: "重命名当前缓冲区", action: func() { a.OpenModal(ModalRenameBuffer) }},
		{title: "查找 / 替换（默认当前块）", shortcut: "⌘+F", action: func() { a.openFindBar(false) }},
		{title: "全选当前块（再按一次全选全文）", shortcut: "⌘+A", action: func() { a.SelectAll() }},
		{title: "在上方添加额外光标", shortcut: "⌘+⌥+↑", action: func() { a.AddCursorVertical(true) }},
		{title: "在下方添加额外光标", shortcut: "⌘+⌥+↓", action: func() { a.AddCursorVertical(false) }},
		{title: "切换暗色 / 亮色主题", action: func() { a.SetDarkTheme(!a.darkTheme) }},
		{title: "切换侧边栏到全局搜索", action: func() { a.SetShowSidebar(true); a.SetSidebarTab(SidebarTabSearch) }},
		{title: "切换侧边栏到缓冲区列表", action: func() { a.SetShowSidebar(true); a.SetSidebarTab(SidebarTabBuffers) }},
		{title: "显示 / 隐藏左侧导航栏", shortcut: "⌘+B", action: func() { a.SetShowSidebar(!a.showSidebar) }},
		{title: "显示 / 隐藏性能诊断面板", shortcut: "⌘+⇧+B", action: func() { a.showDiagnostics = !a.showDiagnostics }},
		{title: "立即保存工作区", shortcut: "⌘+⇧+S", action: func() { _ = a.SaveNow() }},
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
		for _, lang := range blockengine.SupportedLanguages {
			l := lang
			name := langservice.DisplayName(l)
			if match(name, l) {
				out = append(out, paletteItem{
					title:    name,
					subtitle: l,
					action: func() {
						a.ChangeActiveBlockLanguage(l)
						// 若切换成 Markdown 且内容为空，默认进入源码以便输入。
						if l == blockengine.LangMarkdown && a.index != nil && a.activeBlock < len(a.index.Blocks) {
							b := a.index.Blocks[a.activeBlock]
							if strings.TrimSpace(a.index.BlockContent(b)) == "" {
								a.SetMarkdownSourceMode(b.ID, true)
							}
						}
					},
				})
			}
		}

	case ModalBufferPicker:
		if a.workspace != nil {
			for _, buf := range a.workspace.Index().Buffers {
				b := buf
				folderName := "根目录"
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
					title:    fmt.Sprintf("新建缓冲区「%s」", trimmed),
					subtitle: "回车直接创建并切换",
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
						subtitle: "移动到此缓冲区末尾",
						action:   func() { a.MoveActiveBlockToBuffer(b.ID) },
					})
				}
			}
			newTitle := strings.TrimSpace(a.modalQuery)
			if newTitle == "" {
				newTitle = fmt.Sprintf("新笔记 %d", len(a.workspace.Index().Buffers)+1)
			}
			out = append(out, paletteItem{
				title:    fmt.Sprintf("移动到新缓冲区「%s」", newTitle),
				subtitle: "自动创建并移入当前块",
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
		}
		return true
	case gfx.KeyUp:
		items := a.currentModalItems()
		if len(items) > 0 {
			a.modalSelected = (a.modalSelected - 1 + len(items)) % len(items)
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

func (a *App) renderActiveModal() {
	if a.activeModal == ModalNone {
		return
	}
	var title, placeholder string
	switch a.activeModal {
	case ModalCommandPalette:
		title = "命令面板"
		placeholder = "搜索命令或快捷键…"
	case ModalBufferPicker:
		title = "笔记选择器"
		placeholder = "搜索缓冲区或输入新标题创建…"
	case ModalLanguagePicker:
		title = "更改块语言"
		placeholder = "搜索语言（如 markdown / go / math / html）…"
	case ModalMoveBlock:
		title = "移动当前块到缓冲区"
		placeholder = "选择目标缓冲区或输入新缓冲区名称…"
	case ModalNewFolder:
		title = "新建文件夹"
		placeholder = "输入文件夹名称…"
	case ModalRenameBuffer:
		title = "重命名缓冲区"
		placeholder = "输入新的笔记标题…"
	case ModalRenameFolder:
		title = "重命名文件夹"
		placeholder = "输入新的文件夹名称…"
	}

	closed := ui.Modal(&a.modalOpen, title, ui.ModalSpec{Width: 480}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			ui.TextField(&a.modalQuery, title, placeholder).FillWidth()
			if a.activeModal == ModalNewFolder || a.activeModal == ModalRenameBuffer || a.activeModal == ModalRenameFolder {
				return
			}
			items := a.currentModalItems()
			if len(items) == 0 {
				ui.Text("无匹配项").FontSize(12).Muted()
				return
			}
			if a.modalSelected >= len(items) {
				a.modalSelected = len(items) - 1
			}
			ui.Scroll().Height(280).FillWidth().Children(func() {
				ui.Column().FillWidth().Gap(2).Children(func() {
					activeBg, activeBorder, activeFg := activeSidebarRowColors(a.darkTheme)
					for i, item := range items {
						idx := i
						it := item
						ui.KeyInt(idx)
						row := ui.Row().FillWidth().Height(32).PadX(10).Gap(8).Radius(5).Items(ui.Center)
						fg := a.theme.Foreground
						if idx == a.modalSelected {
							row = row.Background(activeBg).Border(1, activeBorder)
							fg = activeFg
						} else {
							row = row.Background(a.theme.Popover)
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
		if a.activeModal == ModalNewFolder || a.activeModal == ModalRenameBuffer || a.activeModal == ModalRenameFolder {
			if ui.Button("取消").Small().Ghost().Clicked() {
				a.CloseModal()
			}
			if ui.Button("确定").Small().Clicked() {
				a.ConfirmModal()
			}
		}
	})
	if closed || !a.modalOpen {
		a.CloseModal()
	}
}
