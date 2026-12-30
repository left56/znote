package persistence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	workspaceFileName = "workspace.json"
	buffersDirName    = "buffers"
	assetsDirName     = "assets"

	// DefaultFontFamily 是应用内置并默认启用的等宽字体族名。
	DefaultFontFamily = "Maple Mono NF CN"
	// SystemFontFamily 表示显式选用操作系统默认等宽字体。
	SystemFontFamily = "system"
	// ClassicFontFamily 表示显式选用传统终端等宽字体。
	ClassicFontFamily = "classic"
)

// Folder 表示侧边栏中用于组织缓冲区的文件夹。
type Folder struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parent_id,omitempty"`
	Expanded bool   `json:"expanded"`
	Order    int    `json:"order"`
}

// BufferMeta 描述单个笔记缓冲区的元数据（正文独立保存为纯 UTF-8 .heynote.txt）。
type BufferMeta struct {
	ID               string         `json:"id"`
	Title            string         `json:"title"`
	FolderID         string         `json:"folder_id,omitempty"`
	FileName         string         `json:"file_name"`
	CursorByteOffset int            `json:"cursor_byte_offset"`
	ScrollY          float32        `json:"scroll_y"`
	BlockCursors     map[string]int `json:"block_cursors,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

// WorkspaceIndex 是多缓冲区与文件夹工作区的总索引文件（workspace.json）。
type WorkspaceIndex struct {
	Version              int          `json:"version"`
	ActiveBufferID       string       `json:"active_buffer_id"`
	OpenTabs             []string     `json:"open_tabs,omitempty"`
	Folders              []Folder     `json:"folders"`
	Buffers              []BufferMeta `json:"buffers"`
	DarkTheme            bool         `json:"dark_theme"`
	Wrap                 bool         `json:"wrap"`
	ShowSidebar          bool         `json:"show_sidebar"`
	DefaultLanguage      string       `json:"default_language,omitempty"`
	FontFamily           string       `json:"font_family,omitempty"`
	FontSize             float32      `json:"font_size,omitempty"`
	ShowLineNumbers      *bool        `json:"show_line_numbers,omitempty"`
	ShowWhitespace       *bool        `json:"show_whitespace,omitempty"`
	ShowIndentGuides     *bool        `json:"show_indent_guides,omitempty"`
	ShowEOL              *bool        `json:"show_eol,omitempty"`
	ShowColorPreviews    *bool        `json:"show_color_previews,omitempty"`
	HighlightCurrentLine *bool        `json:"highlight_current_line,omitempty"`
	MatchBrackets        *bool        `json:"match_brackets,omitempty"`
	CursorBlinkMs        *int         `json:"cursor_blink_ms,omitempty"`
	CaretWidth           float32      `json:"caret_width,omitempty"`
	ShowTabs             *bool        `json:"show_tabs,omitempty"`
	TabWidth             int          `json:"tab_width,omitempty"`
	UseSpaces            *bool        `json:"use_spaces,omitempty"`
	AutoIndent           *bool        `json:"auto_indent,omitempty"`
	AutosaveDelayMs      int          `json:"autosave_delay_ms,omitempty"`
	AutoCloseBrackets    *bool        `json:"auto_close_brackets,omitempty"`
	AutoDetectOnPaste    *bool        `json:"auto_detect_on_paste,omitempty"`
	CleanExit            bool         `json:"clean_exit"`
	NextSeq              int          `json:"next_seq"`
}

func boolPtr(v bool) *bool { return &v }
func intPtr(v int) *int    { return &v }

func (ws *WorkspaceStore) normalizePreferences() {
	if strings.TrimSpace(ws.index.DefaultLanguage) == "" {
		ws.index.DefaultLanguage = "auto"
	}
	if strings.TrimSpace(ws.index.FontFamily) == "" {
		ws.index.FontFamily = DefaultFontFamily
	}
	if ws.index.FontSize <= 0 {
		ws.index.FontSize = 14
	} else if ws.index.FontSize < 10 {
		ws.index.FontSize = 10
	} else if ws.index.FontSize > 32 {
		ws.index.FontSize = 32
	}
	if ws.index.ShowLineNumbers == nil {
		ws.index.ShowLineNumbers = boolPtr(true)
	}
	if ws.index.ShowWhitespace == nil {
		ws.index.ShowWhitespace = boolPtr(false)
	}
	if ws.index.ShowIndentGuides == nil {
		ws.index.ShowIndentGuides = boolPtr(false)
	}
	if ws.index.ShowEOL == nil {
		ws.index.ShowEOL = boolPtr(false)
	}
	if ws.index.ShowColorPreviews == nil {
		ws.index.ShowColorPreviews = boolPtr(true)
	}
	if ws.index.HighlightCurrentLine == nil {
		ws.index.HighlightCurrentLine = boolPtr(true)
	}
	if ws.index.MatchBrackets == nil {
		ws.index.MatchBrackets = boolPtr(true)
	}
	if ws.index.CursorBlinkMs == nil {
		ws.index.CursorBlinkMs = intPtr(1000)
	} else if *ws.index.CursorBlinkMs < 0 {
		ws.index.CursorBlinkMs = intPtr(0)
	}
	if ws.index.CaretWidth <= 0 {
		ws.index.CaretWidth = 2
	} else if ws.index.CaretWidth < 1 {
		ws.index.CaretWidth = 1
	} else if ws.index.CaretWidth > 4 {
		ws.index.CaretWidth = 4
	}
	if ws.index.ShowTabs == nil {
		ws.index.ShowTabs = boolPtr(true)
	}
	if ws.index.TabWidth <= 0 {
		ws.index.TabWidth = 4
	} else if ws.index.TabWidth < 2 {
		ws.index.TabWidth = 2
	} else if ws.index.TabWidth > 8 {
		ws.index.TabWidth = 8
	}
	if ws.index.UseSpaces == nil {
		ws.index.UseSpaces = boolPtr(false)
	}
	if ws.index.AutoIndent == nil {
		ws.index.AutoIndent = boolPtr(true)
	}
	if ws.index.AutosaveDelayMs <= 0 {
		ws.index.AutosaveDelayMs = 800
	} else if ws.index.AutosaveDelayMs < 200 {
		ws.index.AutosaveDelayMs = 200
	} else if ws.index.AutosaveDelayMs > 10000 {
		ws.index.AutosaveDelayMs = 10000
	}
	if ws.index.AutoCloseBrackets == nil {
		ws.index.AutoCloseBrackets = boolPtr(true)
	}
	if ws.index.AutoDetectOnPaste == nil {
		ws.index.AutoDetectOnPaste = boolPtr(true)
	}
}

// WorkspaceStore 管理文件夹、多缓冲区及粘贴的图片资源（assets/）。
// 当 dir 为空时自动运行在纯内存模式，便于测试和无落盘预览。
type WorkspaceStore struct {
	dir        string
	index      WorkspaceIndex
	memBuffers map[string]string
	memAssets  map[string][]byte
}

// NewWorkspaceStore 打开或初始化多缓冲区工作区存储；若存在旧版单文件 scratchpad.heynote.txt 则自动迁移。
func NewWorkspaceStore(dir, defaultContent string, defaultDark bool) (*WorkspaceStore, error) {
	ws := &WorkspaceStore{
		dir:        dir,
		memBuffers: make(map[string]string),
		memAssets:  make(map[string][]byte),
	}

	if dir == "" {
		now := time.Now()
		bufID := "buf-1"
		ws.index = WorkspaceIndex{
			Version:        1,
			ActiveBufferID: bufID,
			OpenTabs:       []string{bufID},
			Folders:        []Folder{{ID: "folder-1", Name: "日常笔记", Expanded: true, Order: 0}},
			Buffers: []BufferMeta{{
				ID:        bufID,
				Title:     "草稿本",
				FolderID:  "folder-1",
				FileName:  bufID + ".heynote.txt",
				CreatedAt: now,
				UpdatedAt: now,
			}},
			DarkTheme:   defaultDark,
			Wrap:        true,
			ShowSidebar: true,
			CleanExit:   true,
			NextSeq:     2,
		}
		ws.memBuffers[bufID] = defaultContent
		ws.normalizePreferences()
		return ws, nil
	}

	for _, sub := range []string{dir, filepath.Join(dir, buffersDirName), filepath.Join(dir, assetsDirName)} {
		if err := os.MkdirAll(sub, 0o755); err != nil {
			return nil, fmt.Errorf("创建工作区目录失败: %w", err)
		}
	}

	indexPath := filepath.Join(dir, workspaceFileName)
	data, err := os.ReadFile(indexPath)
	if err == nil {
		if err := json.Unmarshal(data, &ws.index); err == nil && len(ws.index.Buffers) > 0 {
			if ws.findBufferIndex(ws.index.ActiveBufferID) < 0 {
				ws.index.ActiveBufferID = ws.index.Buffers[0].ID
			}
			ws.ensureOpenTabs()
			ws.normalizePreferences()
			return ws, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取工作区索引失败: %w", err)
	}

	// 兼容迁移旧版单文档 scratchpad.heynote.txt
	initialContent := defaultContent
	var initialCursor int
	dark := defaultDark
	wrap := true
	sidebar := true
	legacyStore, legacyErr := NewStore(dir)
	if legacyErr == nil {
		if loaded, lerr := legacyStore.Load(); lerr == nil && loaded.Exists {
			initialContent = loaded.Content
			initialCursor = loaded.State.CursorByteOffset
			dark = loaded.State.DarkTheme
			wrap = loaded.State.Wrap
			sidebar = loaded.State.ShowSidebar
		}
	}

	now := time.Now()
	bufID := "buf-1"
	ws.index = WorkspaceIndex{
		Version:        1,
		ActiveBufferID: bufID,
		OpenTabs:       []string{bufID},
		Folders:        []Folder{{ID: "folder-1", Name: "日常笔记", Expanded: true, Order: 0}},
		Buffers: []BufferMeta{{
			ID:               bufID,
			Title:            "草稿本",
			FolderID:         "folder-1",
			FileName:         bufID + ".heynote.txt",
			CursorByteOffset: initialCursor,
			CreatedAt:        now,
			UpdatedAt:        now,
		}},
		DarkTheme:   dark,
		Wrap:        wrap,
		ShowSidebar: sidebar,
		CleanExit:   true,
		NextSeq:     2,
	}
	ws.normalizePreferences()
	if err := ws.SaveBufferContent(bufID, initialContent); err != nil {
		return nil, err
	}
	if err := ws.SaveIndex(); err != nil {
		return nil, err
	}
	return ws, nil
}

// Dir 返回磁盘数据目录（内存模式为空字符串）。
func (ws *WorkspaceStore) Dir() string { return ws.dir }

// Index 返回当前工作区索引指针。
func (ws *WorkspaceStore) Index() *WorkspaceIndex { return &ws.index }

// ActiveBuffer 返回当前激活缓冲区的元数据拷贝。
func (ws *WorkspaceStore) ActiveBuffer() (BufferMeta, bool) {
	i := ws.findBufferIndex(ws.index.ActiveBufferID)
	if i < 0 {
		if len(ws.index.Buffers) == 0 {
			return BufferMeta{}, false
		}
		return ws.index.Buffers[0], true
	}
	return ws.index.Buffers[i], true
}

// BufferByID 按 ID 获取缓冲区元数据指针。
func (ws *WorkspaceStore) BufferByID(id string) *BufferMeta {
	i := ws.findBufferIndex(id)
	if i < 0 {
		return nil
	}
	return &ws.index.Buffers[i]
}

func (ws *WorkspaceStore) findBufferIndex(id string) int {
	for i := range ws.index.Buffers {
		if ws.index.Buffers[i].ID == id {
			return i
		}
	}
	return -1
}

// ensureOpenTabs 规范化打开的标签列表：过滤无效/重复项，若为空则回填全部缓冲区，并确保包含当前激活项。
func (ws *WorkspaceStore) ensureOpenTabs() {
	seen := make(map[string]bool, len(ws.index.OpenTabs))
	cleaned := make([]string, 0, len(ws.index.OpenTabs))
	for _, id := range ws.index.OpenTabs {
		if id == "" || seen[id] || ws.findBufferIndex(id) < 0 {
			continue
		}
		seen[id] = true
		cleaned = append(cleaned, id)
	}
	if len(cleaned) == 0 {
		for _, b := range ws.index.Buffers {
			if !seen[b.ID] {
				seen[b.ID] = true
				cleaned = append(cleaned, b.ID)
			}
		}
	}
	if ws.index.ActiveBufferID != "" && ws.findBufferIndex(ws.index.ActiveBufferID) >= 0 && !seen[ws.index.ActiveBufferID] {
		cleaned = append(cleaned, ws.index.ActiveBufferID)
	}
	ws.index.OpenTabs = cleaned
}

// OpenTab 确保指定缓冲区出现在已打开标签列表中（若尚不存在则追加并落盘）。
func (ws *WorkspaceStore) OpenTab(bufferID string) error {
	if ws.BufferByID(bufferID) == nil {
		return fmt.Errorf("未找到缓冲区: %s", bufferID)
	}
	ws.ensureOpenTabs()
	for _, id := range ws.index.OpenTabs {
		if id == bufferID {
			return nil
		}
	}
	ws.index.OpenTabs = append(ws.index.OpenTabs, bufferID)
	return ws.SaveIndex()
}

// CloseTab 仅从打开的标签列表中移除指定标签，绝不删除缓冲区或磁盘文件。
// 若关闭的是当前激活标签，自动切换至相邻标签并返回新的激活 ID。
func (ws *WorkspaceStore) CloseTab(bufferID string) (string, error) {
	ws.ensureOpenTabs()
	if len(ws.index.OpenTabs) <= 1 {
		return ws.index.ActiveBufferID, errors.New("至少保留一个打开的标签")
	}
	idx := -1
	for i, id := range ws.index.OpenTabs {
		if id == bufferID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ws.index.ActiveBufferID, nil
	}
	ws.index.OpenTabs = append(ws.index.OpenTabs[:idx], ws.index.OpenTabs[idx+1:]...)
	if ws.index.ActiveBufferID == bufferID {
		nextIdx := min(idx, len(ws.index.OpenTabs)-1)
		ws.index.ActiveBufferID = ws.index.OpenTabs[nextIdx]
	}
	if err := ws.SaveIndex(); err != nil {
		return ws.index.ActiveBufferID, err
	}
	return ws.index.ActiveBufferID, nil
}

func (ws *WorkspaceStore) findFolderIndex(id string) int {
	for i := range ws.index.Folders {
		if ws.index.Folders[i].ID == id {
			return i
		}
	}
	return -1
}

func (ws *WorkspaceStore) allocID(prefix string) string {
	ws.index.NextSeq++
	return fmt.Sprintf("%s-%d", prefix, ws.index.NextSeq)
}

func (ws *WorkspaceStore) bufferPath(meta BufferMeta) string {
	return filepath.Join(ws.dir, buffersDirName, meta.FileName)
}

// SaveIndex 原子写入 workspace.json。
func (ws *WorkspaceStore) SaveIndex() error {
	if ws.dir == "" {
		return nil
	}
	encoded, err := json.MarshalIndent(ws.index, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化工作区索引失败: %w", err)
	}
	return atomicWriteFile(filepath.Join(ws.dir, workspaceFileName), encoded, 0o644)
}

// LoadBufferContent 读取指定缓冲区正文。
func (ws *WorkspaceStore) LoadBufferContent(id string) (string, error) {
	if ws.dir == "" {
		return ws.memBuffers[id], nil
	}
	meta := ws.BufferByID(id)
	if meta == nil {
		return "", fmt.Errorf("未找到缓冲区: %s", id)
	}
	data, err := os.ReadFile(ws.bufferPath(*meta))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("读取缓冲区正文失败: %w", err)
	}
	return string(data), nil
}

// SaveBufferContent 原子保存指定缓冲区正文并刷新更新时间。
func (ws *WorkspaceStore) SaveBufferContent(id, content string) error {
	meta := ws.BufferByID(id)
	if meta == nil {
		return fmt.Errorf("未找到缓冲区: %s", id)
	}
	meta.UpdatedAt = time.Now()
	if ws.dir == "" {
		ws.memBuffers[id] = content
		return nil
	}
	return atomicWriteFile(ws.bufferPath(*meta), []byte(content), 0o644)
}

// CreateFolder 新建文件夹并落盘索引。
func (ws *WorkspaceStore) CreateFolder(name, parentID string) (Folder, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "新建文件夹"
	}
	f := Folder{
		ID:       ws.allocID("folder"),
		Name:     name,
		ParentID: parentID,
		Expanded: true,
		Order:    len(ws.index.Folders),
	}
	ws.index.Folders = append(ws.index.Folders, f)
	if err := ws.SaveIndex(); err != nil {
		return Folder{}, err
	}
	return f, nil
}

// RenameFolder 重命名文件夹。
func (ws *WorkspaceStore) RenameFolder(id, newName string) error {
	i := ws.findFolderIndex(id)
	if i < 0 {
		return fmt.Errorf("未找到文件夹: %s", id)
	}
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return errors.New("文件夹名称不能为空")
	}
	ws.index.Folders[i].Name = newName
	return ws.SaveIndex()
}

// ToggleFolderExpanded 切换文件夹展开状态。
func (ws *WorkspaceStore) ToggleFolderExpanded(id string) error {
	i := ws.findFolderIndex(id)
	if i < 0 {
		return nil
	}
	ws.index.Folders[i].Expanded = !ws.index.Folders[i].Expanded
	return ws.SaveIndex()
}

// DeleteFolder 删除文件夹并将其中缓冲区平滑移回根目录，不丢失任何笔记内容。
func (ws *WorkspaceStore) DeleteFolder(id string) error {
	i := ws.findFolderIndex(id)
	if i < 0 {
		return nil
	}
	for bi := range ws.index.Buffers {
		if ws.index.Buffers[bi].FolderID == id {
			ws.index.Buffers[bi].FolderID = ""
		}
	}
	for fi := range ws.index.Folders {
		if ws.index.Folders[fi].ParentID == id {
			ws.index.Folders[fi].ParentID = ""
		}
	}
	ws.index.Folders = append(ws.index.Folders[:i], ws.index.Folders[i+1:]...)
	return ws.SaveIndex()
}

// CreateBuffer 新建缓冲区并写入初始内容（为空时采用隐式默认 Markdown 块，避免顶部多余空行）。
func (ws *WorkspaceStore) CreateBuffer(title, folderID, initialContent string) (BufferMeta, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		title = fmt.Sprintf("未命名笔记 %d", len(ws.index.Buffers)+1)
	}
	now := time.Now()
	id := ws.allocID("buf")
	meta := BufferMeta{
		ID:        id,
		Title:     title,
		FolderID:  folderID,
		FileName:  id + ".heynote.txt",
		CreatedAt: now,
		UpdatedAt: now,
	}
	ws.index.Buffers = append(ws.index.Buffers, meta)
	ws.ensureOpenTabs()
	ws.index.OpenTabs = append(ws.index.OpenTabs, id)
	if err := ws.SaveBufferContent(id, initialContent); err != nil {
		return BufferMeta{}, err
	}
	if err := ws.SaveIndex(); err != nil {
		return BufferMeta{}, err
	}
	return meta, nil
}

// RenameBuffer 重命名缓冲区。
func (ws *WorkspaceStore) RenameBuffer(id, newTitle string) error {
	meta := ws.BufferByID(id)
	if meta == nil {
		return fmt.Errorf("未找到缓冲区: %s", id)
	}
	newTitle = strings.TrimSpace(newTitle)
	if newTitle == "" {
		return errors.New("缓冲区标题不能为空")
	}
	meta.Title = newTitle
	meta.UpdatedAt = time.Now()
	return ws.SaveIndex()
}

// MoveBufferToFolder 将缓冲区移动到指定文件夹（空字符串表示根目录）。
func (ws *WorkspaceStore) MoveBufferToFolder(bufferID, folderID string) error {
	meta := ws.BufferByID(bufferID)
	if meta == nil {
		return fmt.Errorf("未找到缓冲区: %s", bufferID)
	}
	if folderID != "" && ws.findFolderIndex(folderID) < 0 {
		return fmt.Errorf("未找到目标文件夹: %s", folderID)
	}
	meta.FolderID = folderID
	meta.UpdatedAt = time.Now()
	return ws.SaveIndex()
}

// DeleteBuffer 删除缓冲区（至少保留 1 个缓冲区），并移除对应磁盘正文文件。
func (ws *WorkspaceStore) DeleteBuffer(id string) error {
	if len(ws.index.Buffers) <= 1 {
		return errors.New("至少保留一个缓冲区")
	}
	i := ws.findBufferIndex(id)
	if i < 0 {
		return nil
	}
	meta := ws.index.Buffers[i]
	ws.index.Buffers = append(ws.index.Buffers[:i], ws.index.Buffers[i+1:]...)
	tabIdx := -1
	for ti, tid := range ws.index.OpenTabs {
		if tid == id {
			tabIdx = ti
			ws.index.OpenTabs = append(ws.index.OpenTabs[:ti], ws.index.OpenTabs[ti+1:]...)
			break
		}
	}
	if ws.index.ActiveBufferID == id {
		if len(ws.index.OpenTabs) > 0 {
			nextTab := 0
			if tabIdx >= 0 {
				nextTab = min(tabIdx, len(ws.index.OpenTabs)-1)
			}
			ws.index.ActiveBufferID = ws.index.OpenTabs[nextTab]
		} else {
			nextIdx := min(i, len(ws.index.Buffers)-1)
			ws.index.ActiveBufferID = ws.index.Buffers[nextIdx].ID
		}
	}
	ws.ensureOpenTabs()
	if ws.dir == "" {
		delete(ws.memBuffers, id)
	} else {
		_ = os.Remove(ws.bufferPath(meta))
	}
	return ws.SaveIndex()
}

// AppendBlockToBuffer 将序列化后的块（如 ∞∞∞go\n...）追加到目标缓冲区末尾。
func (ws *WorkspaceStore) AppendBlockToBuffer(targetBufferID, rawBlock string) error {
	cur, err := ws.LoadBufferContent(targetBufferID)
	if err != nil {
		return err
	}
	var updated string
	switch {
	case strings.TrimSpace(cur) == "":
		updated = rawBlock
	case strings.HasSuffix(cur, "\n"):
		updated = cur + rawBlock
	default:
		updated = cur + "\n" + rawBlock
	}
	if err := ws.SaveBufferContent(targetBufferID, updated); err != nil {
		return err
	}
	return ws.SaveIndex()
}

// SaveAsset 按 SHA-256 内容去重保存图片等附件到 assets/ 目录，返回相对路径（如 "assets/a1b2c3d4e5f60708.png"）。
func (ws *WorkspaceStore) SaveAsset(data []byte, ext string) (string, error) {
	if len(data) == 0 {
		return "", errors.New("附件数据为空")
	}
	ext = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	if ext == "" {
		ext = "png"
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:8]) + "." + ext
	relPath := filepath.ToSlash(filepath.Join(assetsDirName, name))

	if ws.dir == "" {
		cp := make([]byte, len(data))
		copy(cp, data)
		ws.memAssets[relPath] = cp
		return relPath, nil
	}
	target := filepath.Join(ws.dir, assetsDirName, name)
	if _, err := os.Stat(target); err == nil {
		return relPath, nil
	}
	if err := atomicWriteFile(target, data, 0o644); err != nil {
		return "", fmt.Errorf("保存图片附件失败: %w", err)
	}
	return relPath, nil
}

// ReadAsset 按相对路径（assets/...）或绝对路径读取图片附件字节。
func (ws *WorkspaceStore) ReadAsset(path string) ([]byte, error) {
	norm := filepath.ToSlash(strings.TrimSpace(path))
	if ws.dir == "" {
		if b, ok := ws.memAssets[norm]; ok {
			return b, nil
		}
		if filepath.IsAbs(path) {
			return os.ReadFile(path)
		}
		return nil, os.ErrNotExist
	}
	if filepath.IsAbs(path) {
		return os.ReadFile(path)
	}
	return os.ReadFile(filepath.Join(ws.dir, filepath.FromSlash(norm)))
}
