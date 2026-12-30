package vivaadapter

import (
	"fmt"
	"strings"

	"github.com/left56/znote/internal/editorcore"
	"github.com/left56/znote/internal/langservice"
	"github.com/left56/znote/internal/persistence"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
)

// 可重绑定的命令 ID 常量（覆盖命令面板全部功能及 Heynote 默认快捷键）。
const (
	// 通用与视图
	ActionCommandPalette = "command_palette"
	ActionBufferPicker   = "buffer_picker"
	ActionLanguagePicker = "language_picker"
	ActionSettings       = "settings"
	ActionToggleSidebar  = "toggle_sidebar"
	ActionBufferExplorer = "buffer_explorer"
	ActionTogglePin      = "toggle_pin"
	ActionThemeSystem    = "theme_system"
	ActionToggleTheme    = "toggle_theme"
	ActionZoomIn         = "zoom_in"
	ActionZoomOut        = "zoom_out"
	ActionZoomReset      = "zoom_reset"
	ActionZoomImgIn      = "zoom_img_in"
	ActionZoomImgOut     = "zoom_img_out"

	// 缓冲区与标签页
	ActionNewBuffer    = "new_buffer"
	ActionCloseTab     = "close_tab"
	ActionReopenTab    = "reopen_tab"
	ActionNextTab      = "next_tab"
	ActionPrevTab      = "prev_tab"
	ActionTab1         = "tab_1"
	ActionTab2         = "tab_2"
	ActionTab3         = "tab_3"
	ActionTab4         = "tab_4"
	ActionTab5         = "tab_5"
	ActionTab6         = "tab_6"
	ActionTab7         = "tab_7"
	ActionTab8         = "tab_8"
	ActionTab9         = "tab_9"
	ActionTabLast      = "tab_last"
	ActionNewFolder    = "new_folder"
	ActionRenameBuffer = "rename_buffer"
	ActionSaveNow      = "save_now"

	// 搜索
	ActionFind         = "find"
	ActionFindNext     = "find_next"
	ActionFindPrev     = "find_prev"
	ActionReplace      = "replace"
	ActionGlobalSearch = "global_search"

	// 选区与多光标
	ActionSelectAll        = "select_all"
	ActionSelectNextMatch  = "select_next_match"
	ActionSelectAllMatches = "select_all_matches"
	ActionSplitLineCursors = "split_line_cursors"
	ActionCursorAbove      = "cursor_above"
	ActionCursorBelow      = "cursor_below"

	// 编辑与文本转换
	ActionMoveLineUp         = "move_line_up"
	ActionMoveLineDown       = "move_line_down"
	ActionDupLineUp          = "dup_line_up"
	ActionDupLineDown        = "dup_line_down"
	ActionDeleteLine         = "delete_line"
	ActionToggleComment      = "toggle_comment"
	ActionToggleBlockComment = "toggle_block_comment"
	ActionToggleCheckbox     = "toggle_checkbox"
	ActionInsertDateTime     = "insert_datetime"
	ActionPasteImage         = "paste_image"
	ActionCopyImage          = "copy_image"
	ActionMinifyJSON         = "minify_json"
	ActionSortAsc            = "sort_asc"
	ActionSortDesc           = "sort_desc"
	ActionDedupLines         = "dedup_lines"
	ActionReverseLines       = "reverse_lines"
	ActionRemoveEmptyLines   = "remove_empty_lines"
	ActionTrimLines          = "trim_lines"
	ActionJoinLines          = "join_lines"
	ActionCycleCase          = "cycle_case"
	ActionBase64Encode       = "base64_encode"
	ActionBase64Decode       = "base64_decode"
	ActionURLEncode          = "url_encode"
	ActionURLDecode          = "url_decode"

	// 块操作
	ActionBlockAfter    = "block_after"
	ActionBlockBefore   = "block_before"
	ActionBlockEnd      = "block_end"
	ActionBlockStart    = "block_start"
	ActionBlockSplit    = "block_split"
	ActionBlockDelete   = "block_delete"
	ActionBlockPrev     = "block_prev"
	ActionBlockNext     = "block_next"
	ActionMoveBlockUp   = "move_block_up"
	ActionMoveBlockDown = "move_block_down"
	ActionMoveBlock     = "move_block"
	ActionFormatBlock   = "format_block"
	ActionDupBlock      = "dup_block"
	ActionClearBlock    = "clear_block"
	ActionCopyBlock     = "copy_block"
	ActionDetectLang    = "detect_lang"
)

// KeyBindingSpec 描述一项可自定义快捷键的命令。
type KeyBindingSpec struct {
	ID           string
	Title        string
	Category     string
	DefaultCombo string
}

// DefaultKeyBindingSpecs 返回全部支持重绑定的快捷键列表（按设置界面展示顺序）。
// 默认快捷键严格对齐 Heynote 官方 macOS 键位表；命令面板多出的扩展功能默认留空（未绑定）。
func DefaultKeyBindingSpecs() []KeyBindingSpec {
	return []KeyBindingSpec{
		// 通用与视图
		{ID: ActionCommandPalette, Title: "act.command_palette", Category: "cat.general", DefaultCombo: "Mod+Shift+P"},
		{ID: ActionBufferPicker, Title: "act.buffer_picker", Category: "cat.general", DefaultCombo: "Mod+P"},
		{ID: ActionLanguagePicker, Title: "act.language_picker", Category: "cat.general", DefaultCombo: "Mod+L"},
		{ID: ActionToggleSidebar, Title: "act.toggle_sidebar", Category: "cat.view", DefaultCombo: "Mod+Shift+S"},
		{ID: ActionBufferExplorer, Title: "cmd.sidebar_buffers", Category: "cat.view", DefaultCombo: "Mod+Shift+E"},
		{ID: ActionSettings, Title: "act.settings", Category: "cat.general", DefaultCombo: ""},
		{ID: ActionTogglePin, Title: "act.toggle_pin", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionThemeSystem, Title: "cmd.theme_system", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionToggleTheme, Title: "cmd.toggle_theme", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionZoomIn, Title: "cmd.zoom_font_in", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionZoomOut, Title: "cmd.zoom_font_out", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionZoomReset, Title: "cmd.zoom_font_reset", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionZoomImgIn, Title: "cmd.zoom_img_in", Category: "cat.view", DefaultCombo: ""},
		{ID: ActionZoomImgOut, Title: "cmd.zoom_img_out", Category: "cat.view", DefaultCombo: ""},

		// 缓冲区与标签页
		{ID: ActionNewBuffer, Title: "act.new_buffer", Category: "cat.buffer", DefaultCombo: "Mod+N"},
		{ID: ActionMoveBlock, Title: "act.move_block", Category: "cat.buffer", DefaultCombo: "Mod+S"},
		{ID: ActionCloseTab, Title: "act.close_tab", Category: "cat.buffer", DefaultCombo: "Mod+W"},
		{ID: ActionReopenTab, Title: "act.reopen_tab", Category: "cat.buffer", DefaultCombo: "Mod+Shift+T"},
		{ID: ActionNextTab, Title: "act.next_tab", Category: "cat.buffer", DefaultCombo: "Ctrl+Tab"},
		{ID: ActionPrevTab, Title: "act.prev_tab", Category: "cat.buffer", DefaultCombo: "Ctrl+Shift+Tab"},
		{ID: ActionTab1, Title: "act.tab_1", Category: "cat.buffer", DefaultCombo: "Mod+1"},
		{ID: ActionTab2, Title: "act.tab_2", Category: "cat.buffer", DefaultCombo: "Mod+2"},
		{ID: ActionTab3, Title: "act.tab_3", Category: "cat.buffer", DefaultCombo: "Mod+3"},
		{ID: ActionTab4, Title: "act.tab_4", Category: "cat.buffer", DefaultCombo: "Mod+4"},
		{ID: ActionTab5, Title: "act.tab_5", Category: "cat.buffer", DefaultCombo: "Mod+5"},
		{ID: ActionTab6, Title: "act.tab_6", Category: "cat.buffer", DefaultCombo: "Mod+6"},
		{ID: ActionTab7, Title: "act.tab_7", Category: "cat.buffer", DefaultCombo: "Mod+7"},
		{ID: ActionTab8, Title: "act.tab_8", Category: "cat.buffer", DefaultCombo: "Mod+8"},
		{ID: ActionTab9, Title: "act.tab_9", Category: "cat.buffer", DefaultCombo: "Mod+9"},
		{ID: ActionTabLast, Title: "act.tab_last", Category: "cat.buffer", DefaultCombo: "Mod+0"},
		{ID: ActionNewFolder, Title: "cmd.new_folder", Category: "cat.buffer", DefaultCombo: ""},
		{ID: ActionRenameBuffer, Title: "cmd.rename_buffer", Category: "cat.buffer", DefaultCombo: ""},
		{ID: ActionSaveNow, Title: "act.save_now", Category: "cat.buffer", DefaultCombo: ""},

		// 搜索
		{ID: ActionFind, Title: "act.find", Category: "cat.search", DefaultCombo: "Mod+F"},
		{ID: ActionFindNext, Title: "act.find_next", Category: "cat.search", DefaultCombo: "Mod+G"},
		{ID: ActionFindPrev, Title: "act.find_prev", Category: "cat.search", DefaultCombo: "Mod+Shift+G"},
		{ID: ActionGlobalSearch, Title: "act.global_search", Category: "cat.search", DefaultCombo: "Mod+Shift+F"},
		{ID: ActionReplace, Title: "act.replace", Category: "cat.search", DefaultCombo: ""},

		// 选区与多光标
		{ID: ActionSelectAll, Title: "cmd.select_all", Category: "cat.multicursor", DefaultCombo: "Mod+A"},
		{ID: ActionSelectNextMatch, Title: "act.select_next_match", Category: "cat.multicursor", DefaultCombo: "Mod+D"},
		{ID: ActionSelectAllMatches, Title: "act.select_all_matches", Category: "cat.multicursor", DefaultCombo: "Mod+Shift+L"},
		{ID: ActionCursorAbove, Title: "act.cursor_above", Category: "cat.multicursor", DefaultCombo: "Mod+Alt+Up"},
		{ID: ActionCursorBelow, Title: "act.cursor_below", Category: "cat.multicursor", DefaultCombo: "Mod+Alt+Down"},
		{ID: ActionSplitLineCursors, Title: "act.split_line_cursors", Category: "cat.multicursor", DefaultCombo: ""},

		// 编辑与文本转换
		{ID: ActionMoveLineUp, Title: "act.move_line_up", Category: "cat.editing", DefaultCombo: "Alt+Up"},
		{ID: ActionMoveLineDown, Title: "act.move_line_down", Category: "cat.editing", DefaultCombo: "Alt+Down"},
		{ID: ActionDupLineUp, Title: "act.dup_line_up", Category: "cat.editing", DefaultCombo: "Alt+Shift+Up"},
		{ID: ActionDupLineDown, Title: "act.dup_line_down", Category: "cat.editing", DefaultCombo: "Alt+Shift+Down"},
		{ID: ActionDeleteLine, Title: "act.delete_line", Category: "cat.editing", DefaultCombo: "Mod+Shift+K"},
		{ID: ActionToggleCheckbox, Title: "act.toggle_checkbox", Category: "cat.editing", DefaultCombo: "Mod+Shift+Space"},
		{ID: ActionToggleComment, Title: "act.toggle_comment", Category: "cat.editing", DefaultCombo: "Mod+/"},
		{ID: ActionToggleBlockComment, Title: "act.toggle_block_comment", Category: "cat.editing", DefaultCombo: "Alt+Shift+A"},
		{ID: ActionInsertDateTime, Title: "act.insert_datetime", Category: "cat.editing", DefaultCombo: "Alt+Shift+D"},
		{ID: ActionPasteImage, Title: "cmd.paste_image", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionCopyImage, Title: "act.copy_image", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionMinifyJSON, Title: "cmd.minify_json", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionSortAsc, Title: "cmd.sort_asc", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionSortDesc, Title: "cmd.sort_desc", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionDedupLines, Title: "cmd.dedup", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionReverseLines, Title: "cmd.reverse", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionRemoveEmptyLines, Title: "cmd.remove_empty", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionTrimLines, Title: "cmd.trim_lines", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionJoinLines, Title: "cmd.join_lines", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionCycleCase, Title: "act.cycle_case", Category: "cat.editing", DefaultCombo: "Mod+Shift+U"},
		{ID: ActionBase64Encode, Title: "cmd.b64_enc", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionBase64Decode, Title: "cmd.b64_dec", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionURLEncode, Title: "cmd.url_enc", Category: "cat.editing", DefaultCombo: ""},
		{ID: ActionURLDecode, Title: "cmd.url_dec", Category: "cat.editing", DefaultCombo: ""},

		// 块操作
		{ID: ActionBlockAfter, Title: "act.block_after", Category: "cat.block", DefaultCombo: "Mod+Enter"},
		{ID: ActionBlockBefore, Title: "act.block_before", Category: "cat.block", DefaultCombo: "Alt+Enter"},
		{ID: ActionBlockEnd, Title: "act.block_end", Category: "cat.block", DefaultCombo: "Mod+Shift+Enter"},
		{ID: ActionBlockStart, Title: "act.block_start", Category: "cat.block", DefaultCombo: "Alt+Shift+Enter"},
		{ID: ActionBlockSplit, Title: "act.block_split", Category: "cat.block", DefaultCombo: "Mod+Alt+Enter"},
		{ID: ActionBlockDelete, Title: "act.block_delete", Category: "cat.block", DefaultCombo: "Mod+Shift+D"},
		{ID: ActionBlockPrev, Title: "act.block_prev", Category: "cat.block", DefaultCombo: "Mod+Up"},
		{ID: ActionBlockNext, Title: "act.block_next", Category: "cat.block", DefaultCombo: "Mod+Down"},
		{ID: ActionMoveBlockUp, Title: "cmd.move_block_up", Category: "cat.block", DefaultCombo: "Mod+Alt+Shift+Up"},
		{ID: ActionMoveBlockDown, Title: "cmd.move_block_down", Category: "cat.block", DefaultCombo: "Mod+Alt+Shift+Down"},
		{ID: ActionFormatBlock, Title: "act.format_block", Category: "cat.block", DefaultCombo: "Alt+Shift+F"},
		{ID: ActionDupBlock, Title: "cmd.dup_block", Category: "cat.block", DefaultCombo: ""},
		{ID: ActionClearBlock, Title: "cmd.clear_block", Category: "cat.block", DefaultCombo: ""},
		{ID: ActionCopyBlock, Title: "cmd.copy_block", Category: "cat.block", DefaultCombo: ""},
		{ID: ActionDetectLang, Title: "cmd.detect_lang", Category: "cat.block", DefaultCombo: ""},
	}
}

func keyBindingSpecByID(id string) (KeyBindingSpec, bool) {
	for _, s := range DefaultKeyBindingSpecs() {
		if s.ID == id {
			return s, true
		}
	}
	return KeyBindingSpec{}, false
}

// KeyCombo 表示归一化后的快捷键组合（区分 macOS Command/Meta 与 Control）。
type KeyCombo struct {
	Mod   bool // ⌘ (Command / Meta)
	Ctrl  bool // ⌃ (Control)
	Alt   bool // ⌥ (Option / Alt)
	Shift bool // ⇧ (Shift)
	Key   string
}

// Canonical 返回稳定序列化字符串（例如 "Mod+Shift+P"、"Ctrl+Tab"、"Mod+Alt+Shift+Up"）。
func (c KeyCombo) Canonical() string {
	var parts []string
	if c.Mod {
		parts = append(parts, "Mod")
	}
	if c.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if c.Alt {
		parts = append(parts, "Alt")
	}
	if c.Shift {
		parts = append(parts, "Shift")
	}
	if c.Key != "" {
		parts = append(parts, c.Key)
	}
	return strings.Join(parts, "+")
}

// Display 返回适合 macOS 界面展示的快捷键文案（例如 "⌘+⇧+P"、"⌃+Tab"、"⌥+Enter"）。
func (c KeyCombo) Display() string {
	var parts []string
	if c.Mod {
		parts = append(parts, "⌘")
	}
	if c.Ctrl {
		parts = append(parts, "⌃")
	}
	if c.Alt {
		parts = append(parts, "⌥")
	}
	if c.Shift {
		parts = append(parts, "⇧")
	}
	switch c.Key {
	case "Up":
		parts = append(parts, "↑")
	case "Down":
		parts = append(parts, "↓")
	case "Left":
		parts = append(parts, "←")
	case "Right":
		parts = append(parts, "→")
	case "Backspace":
		parts = append(parts, "⌫")
	case "Delete":
		parts = append(parts, "⌦")
	case "":
	default:
		parts = append(parts, c.Key)
	}
	return strings.Join(parts, "+")
}

func normalizeKeyName(raw string) string {
	// 必须在 TrimSpace 之前识别空格键。
	if raw == " " {
		return "Space"
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// 处理 macOS Option 键组合产生的常见特殊字符。
	switch raw {
	case "ƒ", "Ï":
		return "F"
	case "ˆ":
		return "I"
	case "∫":
		return "B"
	case "∑":
		return "W"
	case "¬":
		return "L"
	case "π":
		return "P"
	case "ß":
		return "S"
	case "∂", "Î":
		return "D"
	case "Å":
		return "A"
	case "÷":
		return "/"
	case "≈":
		return "X"
	case "ç":
		return "C"
	case "˜":
		return "N"
	case "+":
		return "="
	}
	lower := strings.ToLower(raw)
	switch lower {
	case "enter", "return":
		return "Enter"
	case "backspace":
		return "Backspace"
	case "delete":
		return "Delete"
	case "up", "arrowup":
		return "Up"
	case "down", "arrowdown":
		return "Down"
	case "left", "arrowleft":
		return "Left"
	case "right", "arrowright":
		return "Right"
	case "home":
		return "Home"
	case "end":
		return "End"
	case "pageup":
		return "PageUp"
	case "pagedown":
		return "PageDown"
	case "tab":
		return "Tab"
	case "space":
		return "Space"
	case "escape", "esc":
		return "Escape"
	}
	if strings.HasPrefix(lower, "f") && len(lower) >= 2 && len(lower) <= 3 {
		isDigits := true
		for i := 1; i < len(lower); i++ {
			if lower[i] < '0' || lower[i] > '9' {
				isDigits = false
				break
			}
		}
		if isDigits {
			return strings.ToUpper(lower)
		}
	}
	if len(raw) == 1 {
		ch := raw[0]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			return strings.ToUpper(raw)
		}
		if (ch >= '0' && ch <= '9') || strings.ContainsRune(",=-/[]'.;", rune(ch)) {
			return raw
		}
	}
	return ""
}

// ParseKeyCombo 解析归一化快捷键字符串（如 "Mod+Shift+P"、"Ctrl+Tab"、"Alt+Enter"）。
func ParseKeyCombo(s string) (KeyCombo, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return KeyCombo{}, false
	}
	var c KeyCombo
	// 处理末尾为 "+" 的特殊情况
	rawParts := strings.Split(s, "+")
	if strings.HasSuffix(s, "++") {
		rawParts = strings.Split(s[:len(s)-2], "+")
		rawParts = append(rawParts, "=")
	}
	for _, p := range rawParts {
		tok := strings.TrimSpace(p)
		switch strings.ToLower(tok) {
		case "mod", "cmd", "command", "meta":
			c.Mod = true
		case "ctrl", "control":
			c.Ctrl = true
		case "alt", "opt", "option":
			c.Alt = true
		case "shift":
			c.Shift = true
		default:
			key := normalizeKeyName(tok)
			if key == "" {
				return KeyCombo{}, false
			}
			c.Key = key
		}
	}
	if c.Key == "" {
		return KeyCombo{}, false
	}
	isFn := strings.HasPrefix(c.Key, "F") && len(c.Key) >= 2
	if !c.Mod && !c.Ctrl && !c.Alt && !isFn {
		return KeyCombo{}, false
	}
	return c, true
}

// KeyComboFromEvent 从 Viva gfx.KeyEvent 提取归一化快捷键组合。
func KeyComboFromEvent(event gfx.KeyEvent) (KeyCombo, bool) {
	if event.Release {
		return KeyCombo{}, false
	}
	mod := event.Modifiers&gfx.ModifierMeta != 0
	ctrl := event.Modifiers&gfx.ModifierControl != 0
	alt := event.Modifiers&gfx.ModifierAlt != 0
	shift := event.Modifiers&gfx.ModifierShift != 0

	var key string
	switch event.Key {
	case gfx.KeyEnter:
		key = "Enter"
	case gfx.KeyBackspace:
		key = "Backspace"
	case gfx.KeyDelete:
		key = "Delete"
	case gfx.KeyUp:
		key = "Up"
	case gfx.KeyDown:
		key = "Down"
	case gfx.KeyLeft:
		key = "Left"
	case gfx.KeyRight:
		key = "Right"
	case gfx.KeyHome:
		key = "Home"
	case gfx.KeyEnd:
		key = "End"
	case gfx.KeyPageUp:
		key = "PageUp"
	case gfx.KeyPageDown:
		key = "PageDown"
	case gfx.KeyTab:
		key = "Tab"
	case gfx.KeySpace:
		key = "Space"
	case gfx.KeyF1:
		key = "F1"
	case gfx.KeyF2:
		key = "F2"
	case gfx.KeyF3:
		key = "F3"
	case gfx.KeyF4:
		key = "F4"
	case gfx.KeyF5:
		key = "F5"
	case gfx.KeyF6:
		key = "F6"
	case gfx.KeyF7:
		key = "F7"
	case gfx.KeyF8:
		key = "F8"
	case gfx.KeyF9:
		key = "F9"
	case gfx.KeyF10:
		key = "F10"
	case gfx.KeyF11:
		key = "F11"
	case gfx.KeyF12:
		key = "F12"
	default:
		key = normalizeKeyName(event.Text)
	}
	if key == "" {
		return KeyCombo{}, false
	}
	isFn := strings.HasPrefix(key, "F") && len(key) >= 2
	if !mod && !ctrl && !alt && !isFn {
		return KeyCombo{}, false
	}
	return KeyCombo{Mod: mod, Ctrl: ctrl, Alt: alt, Shift: shift, Key: key}, true
}

func (a *App) initKeyBindings() {
	a.keyBindings = make(map[string]string, len(DefaultKeyBindingSpecs()))
	for _, spec := range DefaultKeyBindingSpecs() {
		a.keyBindings[spec.ID] = spec.DefaultCombo
	}
	for id, combo := range a.appConfig.KeyBindings {
		if _, ok := keyBindingSpecByID(id); !ok {
			continue
		}
		if combo == "" {
			a.keyBindings[id] = ""
			continue
		}
		if parsed, ok := ParseKeyCombo(combo); ok {
			a.keyBindings[id] = parsed.Canonical()
		}
	}
}

// KeyBindingSpecs 返回可重绑快捷键元数据列表。
func (a *App) KeyBindingSpecs() []KeyBindingSpec {
	return DefaultKeyBindingSpecs()
}

// KeyBinding 返回指定动作当前绑定的归一化快捷键字符串（空表示已解除绑定）。
func (a *App) KeyBinding(actionID string) string {
	if a.keyBindings == nil {
		if spec, ok := keyBindingSpecByID(actionID); ok {
			return spec.DefaultCombo
		}
		return ""
	}
	return a.keyBindings[actionID]
}

// KeyBindingDisplay 返回适合界面显示的快捷键文案（如 "⌘+⇧+P"）。
func (a *App) KeyBindingDisplay(actionID string) string {
	raw := a.KeyBinding(actionID)
	if raw == "" {
		return ""
	}
	if c, ok := ParseKeyCombo(raw); ok {
		return c.Display()
	}
	return raw
}

// SetKeyBinding 更新动作快捷键；若与其它动作冲突会自动解除旧动作绑定并返回冲突动作标题。
func (a *App) SetKeyBinding(actionID, combo string) (replacedTitle string, err error) {
	if _, ok := keyBindingSpecByID(actionID); !ok {
		return "", fmt.Errorf("未知快捷键动作: %s", actionID)
	}
	if a.keyBindings == nil {
		a.initKeyBindings()
	}
	canonical := ""
	if strings.TrimSpace(combo) != "" {
		parsed, ok := ParseKeyCombo(combo)
		if !ok {
			return "", fmt.Errorf("无效快捷键组合: %s", combo)
		}
		canonical = parsed.Canonical()
		for _, spec := range DefaultKeyBindingSpecs() {
			if spec.ID == actionID {
				continue
			}
			if a.keyBindings[spec.ID] == canonical {
				a.keyBindings[spec.ID] = ""
				replacedTitle = a.T(spec.Title)
				a.appConfig.KeyBindings[spec.ID] = ""
			}
		}
	}
	a.keyBindings[actionID] = canonical
	if a.appConfig.KeyBindings == nil {
		a.appConfig.KeyBindings = make(map[string]string)
	}
	spec, _ := keyBindingSpecByID(actionID)
	if canonical == spec.DefaultCombo {
		delete(a.appConfig.KeyBindings, actionID)
	} else {
		a.appConfig.KeyBindings[actionID] = canonical
	}
	a.saveAppConfig()
	if replacedTitle != "" {
		a.statusNotice = fmt.Sprintf("已重绑快捷键（已解除「%s」的冲突绑定）", replacedTitle)
	} else if canonical == "" {
		a.statusNotice = fmt.Sprintf("已清除「%s」的快捷键", a.T(spec.Title))
	} else {
		a.statusNotice = fmt.Sprintf("已将「%s」设为 %s", a.T(spec.Title), a.KeyBindingDisplay(actionID))
	}
	return replacedTitle, nil
}

// ResetKeyBinding 将单个动作恢复为默认快捷键。
func (a *App) ResetKeyBinding(actionID string) {
	spec, ok := keyBindingSpecByID(actionID)
	if !ok {
		return
	}
	_, _ = a.SetKeyBinding(actionID, spec.DefaultCombo)
}

// ResetAllKeyBindings 将全部快捷键恢复为默认值。
func (a *App) ResetAllKeyBindings() {
	a.appConfig.KeyBindings = make(map[string]string)
	a.initKeyBindings()
	a.saveAppConfig()
	a.statusNotice = "已恢复全部默认快捷键"
}

func (a *App) matchKeyBinding(combo KeyCombo, candidates []string) string {
	canon := combo.Canonical()
	for _, id := range candidates {
		if a.KeyBinding(id) == canon {
			return id
		}
	}
	return ""
}

func (a *App) matchAnyKeyBinding(combo KeyCombo) string {
	canon := combo.Canonical()
	for _, spec := range DefaultKeyBindingSpecs() {
		if a.KeyBinding(spec.ID) == canon {
			return spec.ID
		}
	}
	return ""
}

func (a *App) executeKeyBindingAction(actionID string) gfx.EventResult {
	handled := gfx.EventResult{Handled: true, Repaint: true}
	switch actionID {
	// 通用与视图
	case ActionCommandPalette:
		a.OpenModal(ModalCommandPalette)
		return handled
	case ActionBufferPicker:
		a.OpenModal(ModalBufferPicker)
		return handled
	case ActionLanguagePicker:
		a.OpenModal(ModalLanguagePicker)
		return handled
	case ActionSettings:
		a.OpenModal(ModalSettings)
		return handled
	case ActionToggleSidebar:
		a.showSidebar = !a.showSidebar
		a.savePrefs()
		return handled
	case ActionBufferExplorer:
		a.SetShowSidebar(true)
		a.SetSidebarTab(SidebarTabBuffers)
		return handled
	case ActionTogglePin:
		_ = a.SetAlwaysOnTop(!a.appConfig.AlwaysOnTop)
		return handled
	case ActionThemeSystem:
		a.SetThemeMode(persistence.ThemeModeSystem)
		return handled
	case ActionToggleTheme:
		a.SetDarkTheme(!a.darkTheme)
		return handled
	case ActionZoomIn:
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx + 40)
		} else {
			a.ZoomFont(1)
		}
		return handled
	case ActionZoomOut:
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx - 40)
		} else {
			a.ZoomFont(-1)
		}
		return handled
	case ActionZoomReset:
		if info, ok := a.SelectedImage(); ok {
			resetW := clampInt(info.OrigW, 120, 320)
			if info.OrigW > 0 {
				resetW = clampInt(info.OrigW, 48, 680)
			}
			a.ResizeSelectedImage(resetW)
		} else {
			a.ResetFontSize()
		}
		return handled
	case ActionZoomImgIn:
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx + 40)
		}
		return handled
	case ActionZoomImgOut:
		if info, ok := a.SelectedImage(); ok {
			a.ResizeSelectedImage(info.WidthPx - 40)
		}
		return handled

	// 缓冲区与标签页
	case ActionNewBuffer:
		a.CreateBuffer("")
		return handled
	case ActionCloseTab:
		if a.workspace != nil && len(a.OpenTabs()) > 1 {
			if cur, ok := a.workspace.ActiveBuffer(); ok {
				a.CloseTab(cur.ID)
				return handled
			}
		}
		return gfx.EventResult{}
	case ActionReopenTab:
		if a.ReopenClosedTab() {
			return handled
		}
		return gfx.EventResult{}
	case ActionNextTab:
		if a.SwitchTabRelative(1) {
			return handled
		}
		return gfx.EventResult{}
	case ActionPrevTab:
		if a.SwitchTabRelative(-1) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab1:
		if a.SwitchToTabIndex(0) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab2:
		if a.SwitchToTabIndex(1) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab3:
		if a.SwitchToTabIndex(2) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab4:
		if a.SwitchToTabIndex(3) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab5:
		if a.SwitchToTabIndex(4) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab6:
		if a.SwitchToTabIndex(5) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab7:
		if a.SwitchToTabIndex(6) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab8:
		if a.SwitchToTabIndex(7) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTab9:
		if a.SwitchToTabIndex(8) {
			return handled
		}
		return gfx.EventResult{}
	case ActionTabLast:
		if a.SwitchToTabIndex(-1) {
			return handled
		}
		return gfx.EventResult{}
	case ActionNewFolder:
		a.OpenModal(ModalNewFolder)
		return handled
	case ActionRenameBuffer:
		a.OpenModal(ModalRenameBuffer)
		return handled
	case ActionSaveNow:
		_ = a.SaveNow()
		return handled

	// 搜索
	case ActionFind:
		a.openFindBar(false)
		return handled
	case ActionFindNext:
		if !a.showFind {
			a.openFindBar(false)
		} else {
			a.findStep(true)
		}
		return handled
	case ActionFindPrev:
		if !a.showFind {
			a.openFindBar(false)
		} else {
			a.findStep(false)
		}
		return handled
	case ActionReplace:
		a.openFindBar(true)
		return handled
	case ActionGlobalSearch:
		a.SetShowSidebar(true)
		a.SetSidebarTab(SidebarTabSearch)
		return handled

	// 选区与多光标
	case ActionSelectAll:
		if a.showFind && !a.editorFocused {
			return gfx.EventResult{}
		}
		if a.SelectAll() {
			return handled
		}
		return gfx.EventResult{}
	case ActionSelectNextMatch:
		scopeS, scopeE := a.activeBlockByteBounds()
		if editorcore.AddNextOccurrenceInRange(a.backend, scopeS, scopeE, true) {
			a.syncDocumentState()
			return handled
		}
		return gfx.EventResult{}
	case ActionSelectAllMatches:
		scopeS, scopeE := a.activeBlockByteBounds()
		if n := editorcore.AddAllOccurrencesInRange(a.backend, scopeS, scopeE); n > 0 {
			a.syncDocumentState()
			return handled
		}
		return gfx.EventResult{}
	case ActionSplitLineCursors:
		if editorcore.SplitSelectionIntoLineCursors(a.backend) {
			a.syncDocumentState()
			return handled
		}
		return gfx.EventResult{}
	case ActionCursorAbove:
		if a.AddCursorVertical(true) {
			return handled
		}
	case ActionCursorBelow:
		if a.AddCursorVertical(false) {
			return handled
		}

	// 编辑与文本转换
	case ActionMoveLineUp:
		if a.applyBlockScopedCodeCommand(components.CodeEditorMoveLinesUp) {
			return handled
		}
	case ActionMoveLineDown:
		if a.applyBlockScopedCodeCommand(components.CodeEditorMoveLinesDown) {
			return handled
		}
	case ActionDupLineUp:
		if a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesUp) {
			return handled
		}
	case ActionDupLineDown:
		if a.applyBlockScopedCodeCommand(components.CodeEditorDuplicateLinesDown) {
			return handled
		}
	case ActionDeleteLine:
		if a.applyBlockScopedCodeCommand(components.CodeEditorDeleteLines) {
			return handled
		}
	case ActionToggleComment:
		if a.applyBlockScopedCodeCommand(components.CodeEditorToggleComment) {
			return handled
		}
	case ActionToggleBlockComment:
		if a.ToggleBlockComment() {
			return handled
		}
	case ActionToggleCheckbox:
		a.ToggleMarkdownCheckboxActive()
		return handled
	case ActionInsertDateTime:
		a.InsertDateTime()
		return handled
	case ActionPasteImage:
		clip, _ := a.clipboardRead.Text()
		if !a.PasteImageOrMixed(clip) {
			a.statusNotice = "No image in clipboard"
		}
		return handled
	case ActionCopyImage:
		a.CopySelectedImagePNG()
		return handled
	case ActionMinifyJSON:
		a.ApplyTextTransform(a.T("cmd.minify_json"), langservice.MinifyJSON)
		return handled
	case ActionSortAsc:
		a.ApplyTextTransform(a.T("cmd.sort_asc"), func(s string) (string, error) { return editorcore.SortLines(s, false), nil })
		return handled
	case ActionSortDesc:
		a.ApplyTextTransform(a.T("cmd.sort_desc"), func(s string) (string, error) { return editorcore.SortLines(s, true), nil })
		return handled
	case ActionDedupLines:
		a.ApplyTextTransform(a.T("cmd.dedup"), func(s string) (string, error) { return editorcore.DeduplicateLines(s), nil })
		return handled
	case ActionReverseLines:
		a.ApplyTextTransform(a.T("cmd.reverse"), func(s string) (string, error) { return editorcore.ReverseLines(s), nil })
		return handled
	case ActionRemoveEmptyLines:
		a.ApplyTextTransform(a.T("cmd.remove_empty"), func(s string) (string, error) { return editorcore.RemoveEmptyLines(s), nil })
		return handled
	case ActionTrimLines:
		a.ApplyTextTransform(a.T("cmd.trim_lines"), func(s string) (string, error) { return editorcore.TrimLines(s), nil })
		return handled
	case ActionJoinLines:
		a.ApplyTextTransform(a.T("cmd.join_lines"), func(s string) (string, error) { return editorcore.JoinLines(s, " "), nil })
		return handled
	case ActionCycleCase:
		a.CycleActiveCase()
		return handled
	case ActionBase64Encode:
		a.ApplyTextTransform(a.T("cmd.b64_enc"), func(s string) (string, error) { return editorcore.Base64Encode(s), nil })
		return handled
	case ActionBase64Decode:
		a.ApplyTextTransform(a.T("cmd.b64_dec"), editorcore.Base64Decode)
		return handled
	case ActionURLEncode:
		a.ApplyTextTransform(a.T("cmd.url_enc"), func(s string) (string, error) { return editorcore.URLEncode(s), nil })
		return handled
	case ActionURLDecode:
		a.ApplyTextTransform(a.T("cmd.url_dec"), editorcore.URLDecode)
		return handled

	// 块操作
	case ActionBlockAfter:
		a.CreateBlockAfterActive(a.DefaultLanguage())
		return handled
	case ActionBlockBefore:
		a.CreateBlockBeforeActive(a.DefaultLanguage())
		return handled
	case ActionBlockEnd:
		a.CreateBlockAtEnd(a.DefaultLanguage())
		return handled
	case ActionBlockStart:
		a.CreateBlockAtStart(a.DefaultLanguage())
		return handled
	case ActionBlockSplit:
		a.SplitActiveBlockAtCaret()
		return handled
	case ActionBlockDelete:
		a.DeleteActiveBlock()
		return handled
	case ActionBlockPrev:
		a.NavigateBlock(-1)
		return handled
	case ActionBlockNext:
		a.NavigateBlock(1)
		return handled
	case ActionMoveBlockUp:
		a.MoveActiveBlock(-1)
		return handled
	case ActionMoveBlockDown:
		a.MoveActiveBlock(1)
		return handled
	case ActionMoveBlock:
		a.OpenModal(ModalMoveBlock)
		return handled
	case ActionFormatBlock:
		a.FormatActiveBlock()
		return handled
	case ActionDupBlock:
		a.DuplicateActiveBlock()
		return handled
	case ActionClearBlock:
		a.ClearActiveBlock()
		return handled
	case ActionCopyBlock:
		a.CopyActiveBlockContent()
		return handled
	case ActionDetectLang:
		a.DetectActiveBlockLanguage()
		return handled
	}
	return gfx.EventResult{}
}

func globalHotkeyDisplay(cfgKey string, meta, shift, ctrl, alt bool) string {
	var parts []string
	if meta {
		parts = append(parts, "⌘")
	}
	if ctrl {
		parts = append(parts, "⌃")
	}
	if alt {
		parts = append(parts, "⌥")
	}
	if shift {
		parts = append(parts, "⇧")
	}
	k := strings.ToUpper(strings.TrimSpace(cfgKey))
	if k == "" {
		k = "H"
	}
	parts = append(parts, k)
	return strings.Join(parts, "+")
}
