package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/blockengine"
	"github.com/left56/znote/internal/editorcore"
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
// 在笔记选择器（⌘+P）中以 '>' 开头输入时自动切换至命令面板（对齐 Heynote 官方文档）。
func (a *App) SetModalQuery(q string) {
	if a.activeModal == ModalBufferPicker && strings.HasPrefix(q, ">") {
		a.activeModal = ModalCommandPalette
		a.modalQuery = strings.TrimLeft(strings.TrimPrefix(q, ">"), " ")
		a.modalSelected = 0
		return
	}
	a.modalQuery = q
	a.modalSelected = 0
}

func (a *App) commandPaletteItems() []paletteItem {
	return []paletteItem{
		{title: "在当前块下方添加新块", shortcut: "⌘+Enter", action: func() { a.CreateBlockAfterActive("") }},
		{title: "在当前块上方添加新块", shortcut: "⌥+Enter", action: func() { a.CreateBlockBeforeActive("") }},
		{title: "在缓冲区末尾添加新块", shortcut: "⌘+⇧+Enter", action: func() { a.CreateBlockAtEnd("") }},
		{title: "在缓冲区开头添加新块", shortcut: "⌥+⇧+Enter", action: func() { a.CreateBlockAtStart("") }},
		{title: "在光标位置拆分当前块", shortcut: "⌘+⌥+Enter", action: func() { a.SplitActiveBlockAtCaret() }},
		{title: "复制当前块（在下方创建副本）", action: func() { a.DuplicateActiveBlock() }},
		{title: "上移当前块", action: func() { a.MoveActiveBlock(-1) }},
		{title: "下移当前块", action: func() { a.MoveActiveBlock(1) }},
		{title: "清空当前块内容", action: func() { a.ClearActiveBlock() }},
		{title: "复制当前块纯内容", action: func() { a.CopyActiveBlockContent() }},
		{title: "更改块语言", shortcut: "⌘+L", action: func() { a.OpenModal(ModalLanguagePicker) }},
		{title: "自动检测当前块语言", action: func() { a.DetectActiveBlockLanguage() }},
		{title: "格式化当前块", shortcut: "⌥+⇧+F", action: func() { a.FormatActiveBlock() }},
		{title: "压缩 JSON 为单行", action: func() {
			a.ApplyTextTransform("压缩 JSON", langservice.MinifyJSON)
		}},
		{title: "切换待办复选框", shortcut: "⌘+⇧+X", action: func() { a.ToggleMarkdownCheckboxActive() }},
		{title: "行升序排列", action: func() {
			a.ApplyTextTransform("行升序排列", func(s string) (string, error) { return editorcore.SortLines(s, false), nil })
		}},
		{title: "行降序排列", action: func() {
			a.ApplyTextTransform("行降序排列", func(s string) (string, error) { return editorcore.SortLines(s, true), nil })
		}},
		{title: "去除重复行", action: func() {
			a.ApplyTextTransform("去除重复行", func(s string) (string, error) { return editorcore.DeduplicateLines(s), nil })
		}},
		{title: "反转行顺序", action: func() {
			a.ApplyTextTransform("反转行顺序", func(s string) (string, error) { return editorcore.ReverseLines(s), nil })
		}},
		{title: "删除空白行", action: func() {
			a.ApplyTextTransform("删除空白行", func(s string) (string, error) { return editorcore.RemoveEmptyLines(s), nil })
		}},
		{title: "去除每行首尾空白", action: func() {
			a.ApplyTextTransform("去除首尾空白", func(s string) (string, error) { return editorcore.TrimLines(s), nil })
		}},
		{title: "合并多行为单行", action: func() {
			a.ApplyTextTransform("合并为单行", func(s string) (string, error) { return editorcore.JoinLines(s, " "), nil })
		}},
		{title: "转换为大写 (UPPERCASE)", action: func() {
			a.ApplyTextTransform("转大写", func(s string) (string, error) { return editorcore.TransformCase(s, editorcore.CaseUpper), nil })
		}},
		{title: "转换为小写 (lowercase)", action: func() {
			a.ApplyTextTransform("转小写", func(s string) (string, error) { return editorcore.TransformCase(s, editorcore.CaseLower), nil })
		}},
		{title: "转换为词首大写 (Title Case)", action: func() {
			a.ApplyTextTransform("词首大写", func(s string) (string, error) { return editorcore.TransformCase(s, editorcore.CaseTitle), nil })
		}},
		{title: "Base64 编码", action: func() {
			a.ApplyTextTransform("Base64 编码", func(s string) (string, error) { return editorcore.Base64Encode(s), nil })
		}},
		{title: "Base64 解码", action: func() {
			a.ApplyTextTransform("Base64 解码", editorcore.Base64Decode)
		}},
		{title: "URL 编码", action: func() {
			a.ApplyTextTransform("URL 编码", func(s string) (string, error) { return editorcore.URLEncode(s), nil })
		}},
		{title: "URL 解码", action: func() {
			a.ApplyTextTransform("URL 解码", editorcore.URLDecode)
		}},
		{title: "粘贴图片（自动切换图文块）", action: func() {
			clip, _ := a.clipboardRead.Text()
			if !a.PasteImageOrMixed(clip) {
				a.statusNotice = "剪贴板中未检测到图片"
			}
		}},
		{title: "放大选中图片", shortcut: "⌘+=", action: func() {
			if info, ok := a.SelectedImage(); ok {
				a.ResizeSelectedImage(info.WidthPx + 40)
			}
		}},
		{title: "缩小选中图片", shortcut: "⌘+-", action: func() {
			if info, ok := a.SelectedImage(); ok {
				a.ResizeSelectedImage(info.WidthPx - 40)
			}
		}},
		{title: "复制选中图片原图到剪贴板", shortcut: "⌘+⇧+C", action: func() { a.CopySelectedImagePNG() }},
		{title: "删除当前块", shortcut: "⌘+⇧+⌫", action: func() { a.DeleteActiveBlock() }},
		{title: "跳转到下一个块", shortcut: "⌘+↓", action: func() { a.NavigateBlock(1) }},
		{title: "跳转到上一个块", shortcut: "⌘+↑", action: func() { a.NavigateBlock(-1) }},
		{title: "创建新的笔记缓冲区", shortcut: "⌘+N", action: func() { a.CreateBuffer("") }},
		{title: "打开笔记选择器", shortcut: "⌘+P", action: func() { a.OpenModal(ModalBufferPicker) }},
		{title: "将当前块移动到另一个（或新）缓冲区", shortcut: "⌘+S", action: func() { a.OpenModal(ModalMoveBlock) }},
		{title: "全局跨缓冲区搜索", shortcut: "⌘+⇧+F", action: func() { a.SetShowSidebar(true); a.SetSidebarTab(SidebarTabSearch) }},
		{title: "新建文件夹", action: func() { a.OpenModal(ModalNewFolder) }},
		{title: "重命名当前缓冲区", action: func() { a.OpenModal(ModalRenameBuffer) }},
		{title: "查找 / 替换（默认当前块）", shortcut: "⌘+F", action: func() { a.openFindBar(false) }},
		{title: "全选当前块（再按一次全选全文）", shortcut: "⌘+A", action: func() { a.SelectAll() }},
		{title: "在上方添加额外光标", shortcut: "⌘+⌥+↑", action: func() { a.AddCursorVertical(true) }},
		{title: "在下方添加额外光标", shortcut: "⌘+⌥+↓", action: func() { a.AddCursorVertical(false) }},
		{title: "向上复制当前行", shortcut: "⌥+⇧+↑", action: func() { a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesUp) }},
		{title: "向下复制当前行", shortcut: "⌥+⇧+↓", action: func() { a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesDown) }},
		{title: "放大字号", shortcut: "⌘+=", action: func() { a.ZoomFont(1) }},
		{title: "缩小字号", shortcut: "⌘+-", action: func() { a.ZoomFont(-1) }},
		{title: "重置字号", shortcut: "⌘+0", action: func() { a.ResetFontSize() }},
		{title: "打开偏好设置", shortcut: "⌘+,", action: func() { a.OpenModal(ModalSettings) }},
		{title: "切换暗色 / 亮色主题", action: func() { a.SetDarkTheme(!a.darkTheme) }},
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
				sub = l + " · 当前"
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
	case ModalSettings:
		title = "偏好设置"
	}

	if a.activeModal == ModalSettings {
		closed := ui.Modal(&a.modalOpen, title, ui.ModalSpec{Width: 460}, func() {
			a.renderSettingsModalBody()
		}, func() {
			if ui.Button("完成").Small().Clicked() {
				a.CloseModal()
			}
		})
		if closed || !a.modalOpen {
			a.CloseModal()
		}
		return
	}

	closed := ui.Modal(&a.modalOpen, title, ui.ModalSpec{Width: 480}, func() {
		ui.Column().FillWidth().Gap(8).Children(func() {
			ui.TextField(&a.modalQuery, title, placeholder).FillWidth()
			if a.activeModal == ModalBufferPicker && strings.HasPrefix(a.modalQuery, ">") {
				a.SetModalQuery(a.modalQuery)
			}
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

func (a *App) renderSettingsModalBody() {
	toggleRow := func(label, desc string, on bool, toggle func()) {
		ui.Row().FillWidth().PadY(6).Items(ui.Center).Children(func() {
			ui.Column().Fill().Gap(1).Children(func() {
				ui.Text(label).FontSize(13).Weight(gfx.WeightMedium).Color(a.theme.Foreground)
				ui.Text(desc).FontSize(11).Muted()
			})
			btnText := "已关闭"
			if on {
				btnText = "已开启"
			}
			btn := ui.Button(btnText).XSmall()
			if !on {
				btn = btn.Outline()
			}
			if btn.Clicked() {
				toggle()
			}
		})
	}

	defaultLangChoices := []string{
		blockengine.LangMarkdown,
		blockengine.LangText,
		blockengine.LangMath,
		blockengine.LangJSON,
		blockengine.LangGo,
		blockengine.LangPython,
		blockengine.LangJavaScript,
	}

	ui.Column().FillWidth().Gap(6).Children(func() {
		toggleRow("暗色主题", "在松炭暗底与松纸亮底间切换", a.darkTheme, func() {
			a.SetDarkTheme(!a.darkTheme)
		})
		ui.Divider()
		ui.Row().FillWidth().PadY(6).Items(ui.Center).Gap(6).Children(func() {
			ui.Column().Fill().Gap(1).Children(func() {
				ui.Text("编辑器字号").FontSize(13).Weight(gfx.WeightMedium).Color(a.theme.Foreground)
				ui.Text("快捷键 ⌘+= / ⌘+- / ⌘+0").FontSize(11).Muted()
			})
			if ui.Button("-").XSmall().Outline().Clicked() {
				a.ZoomFont(-1)
			}
			ui.Textf("%.0fpx", a.FontSize()).FontSize(12).Mono().Color(a.theme.Foreground)
			if ui.Button("+").XSmall().Outline().Clicked() {
				a.ZoomFont(1)
			}
			if ui.Button("重置").XSmall().Ghost().Clicked() {
				a.ResetFontSize()
			}
		})
		ui.Divider()
		ui.Row().FillWidth().PadY(6).Items(ui.Center).Gap(6).Children(func() {
			ui.Column().Fill().Gap(1).Children(func() {
				ui.Text("默认新块语言").FontSize(13).Weight(gfx.WeightMedium).Color(a.theme.Foreground)
				ui.Text("当前: " + langservice.DisplayName(a.DefaultLanguage())).FontSize(11).Muted()
			})
			if ui.Button("切换").XSmall().Outline().Clicked() {
				cur := a.DefaultLanguage()
				next := defaultLangChoices[0]
				for i, c := range defaultLangChoices {
					if c == cur {
						next = defaultLangChoices[(i+1)%len(defaultLangChoices)]
						break
					}
				}
				a.SetDefaultLanguage(next)
			}
		})
		ui.Divider()
		toggleRow("自动折行", "长行超出窗口宽度时自动换行显示", a.wrap, func() {
			a.SetWrap(!a.wrap)
		})
		toggleRow("自动闭合括号与引号", "输入 ( [ { \" ' 时自动补全成对符号", a.autoCloseBrackets, func() {
			a.SetAutoCloseBrackets(!a.autoCloseBrackets)
		})
		toggleRow("空块粘贴自动识别语言", "粘贴代码或 JSON 到空默认块时自动切换语言", a.autoDetectOnPaste, func() {
			a.SetAutoDetectOnPaste(!a.autoDetectOnPaste)
		})
	})
}
